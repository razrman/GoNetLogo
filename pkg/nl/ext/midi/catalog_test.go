package midi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestFileURLEncodesSpacesAndParentheses(t *testing.T) {
	name := "Anders Enger Jensen - N64 Love (160 BPM D-maj).mid"
	got, err := joinFileURL(DefaultBase, "unclassified", name)
	if err != nil {
		t.Fatal(err)
	}
	want := DefaultBase + "midi/unclassified/Anders%20Enger%20Jensen%20-%20N64%20Love%20%28160%20BPM%20D-maj%29.mid"
	if got != want {
		t.Fatalf("url %s", got)
	}
	if withSlash("http://127.0.0.1:9/midi") != "http://127.0.0.1:9/midi/" {
		t.Fatal("slash")
	}
	if withSlash("http://127.0.0.1:9/midi/") != "http://127.0.0.1:9/midi/" {
		t.Fatal("slash kept")
	}
}

func TestEveryGroupFileURLEncodesHashAndSpaces(t *testing.T) {
	name := "My Song #1.mid"
	encoded := "My%20Song%20%231.mid"
	groups := []struct {
		folder string
		slug   string
	}{
		{"fox trot", "foxtrot"},
		{"foxtrot", "foxtrot"},
		{"midi/foxtrot", "foxtrot"},
		{"/midi/foxtrot/", "foxtrot"},
		{"jazz", "jazz"},
		{"midi/jazz", "jazz"},
		{"ragtime", "ragtime"},
		{"blues", "blues"},
		{"Joplin", "joplin"},
		{"joplin", "joplin"},
		{"midi/joplin", "joplin"},
		{"unclassified", "unclassified"},
		{"midi/unclassified", "unclassified"},
	}
	for _, g := range groups {
		got, err := joinFileURL(DefaultBase, g.folder, name)
		if err != nil {
			t.Fatalf("%s: %v", g.folder, err)
		}
		want := DefaultBase + "midi/" + g.slug + "/" + encoded
		if got != want {
			t.Fatalf("%s: %s", g.folder, got)
		}
		if strings.Contains(got, "%2F") || strings.Contains(got, "%2f") {
			t.Fatalf("%s encoded the group slash: %s", g.folder, got)
		}
	}

	real := []struct {
		folder string
		name   string
		esc    string
	}{
		{"unclassified", "Irish_medley_#10-1162-10.mid", "Irish_medley_%2310-1162-10.mid"},
		{"fox trot", "O-H-I-O (1921] - 112-2.mid", "O-H-I-O%20%281921%5D%20-%20112-2.mid"},
		{"jazz", "'Taint Nobody's Biz-ness If I Do - Fats Waller roll.mid", "%27Taint%20Nobody%27s%20Biz-ness%20If%20I%20Do%20-%20Fats%20Waller%20roll.mid"},
	}
	for _, c := range real {
		got, err := joinFileURL(DefaultBase, c.folder, c.name)
		if err != nil {
			t.Fatal(err)
		}
		slug := canonicalFolder(c.folder)
		want := DefaultBase + slug + "/" + c.esc
		if got != want {
			t.Fatalf("%s: %s", c.name, got)
		}
	}

	for _, folder := range []string{"midi/../secret", "midi/foxtrot/extra", `midi\foxtrot`, "..", ""} {
		if _, err := joinFileURL(DefaultBase, folder, "a.mid"); err == nil {
			t.Fatalf("accepted folder %q", folder)
		}
	}
}

func TestListFilesUsesManifestThenFallback(t *testing.T) {
	var manifest []byte
	var gotPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		if r.URL.Path != "/assets/midi/foxtrot/manifest.json" {
			http.NotFound(w, r)
			return
		}
		if manifest == nil {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(manifest)
	}))
	defer srv.Close()

	policy := makePolicy(DefaultBase, srv.Listener.Addr().String())
	base := srv.URL + "/assets/"
	got, err := listFilesWith(base, "fox trot", policy)
	if err != nil {
		t.Fatal(err)
	}
	if gotPath != "/assets/midi/foxtrot/manifest.json" {
		t.Fatalf("manifest path %s", gotPath)
	}
	wantFallback := fallbackFiles["midi/foxtrot"]
	if len(got) != len(wantFallback) || got[0] != wantFallback[0] || got[1] != wantFallback[1] {
		t.Fatalf("fallback %q", got)
	}

	manifest = []byte(`{"files":["Dusty.mid","A Tune.mid"]}`)
	got, err = listFilesWith(base, "midi/foxtrot", policy)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[1] != "A Tune.mid" {
		t.Fatalf("manifest %q", got)
	}

	if _, err := listFilesWith(base, "nope", policy); err == nil {
		t.Fatal("unknown folder with no manifest succeeded")
	}
	if _, err := listFilesWith(base, "../secret", policy); err == nil {
		t.Fatal("accepted a folder that leaves the prefix")
	}
	if _, err := listFilesWith(base, "midi/../secret", policy); err == nil {
		t.Fatal("accepted a midi path that leaves the prefix")
	}
}

func TestParseManifestBareArray(t *testing.T) {
	names, err := parseManifest([]byte(`["One.mid","Two.mid"]`))
	if err != nil || len(names) != 2 || names[0] != "One.mid" {
		t.Fatalf("%v %q", err, names)
	}
	if _, err := parseManifest([]byte(`{"files":["../x.mid"]}`)); err == nil {
		t.Fatal("accepted a path")
	}
}

func TestGroupsManifestThenFallback(t *testing.T) {
	var manifest []byte
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/assets/midi/manifest.json" {
			http.NotFound(w, r)
			return
		}
		if manifest == nil {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		_, _ = w.Write(manifest)
	}))
	defer srv.Close()
	resetGroupCache()
	t.Cleanup(resetGroupCache)
	base := srv.URL + "/assets/"
	t.Setenv("GONETLOGO_MIDI_BASE", base)
	t.Setenv("VITE_MIDI_BASE", "")
	policy := makePolicy(base, "")
	got := groupsAt(base, policy)
	if len(got) != len(midiGroups) || got[0].Slug != "foxtrot" || got[0].Label != "fox trot" {
		t.Fatalf("fallback %+v", got)
	}
	manifest = []byte(`{"groups":[{"slug":"waltz","label":"Waltz"},{"slug":"foxtrot","label":"fox trot"}]}`)
	resetGroupCache()
	got = groupsAt(base, policy)
	if len(got) != 2 || got[0].Slug != "waltz" || got[0].Label != "Waltz" || got[1].Slug != "foxtrot" {
		t.Fatalf("manifest %+v", got)
	}
	folder := canonicalFolder("Waltz")
	if folder != "midi/waltz" {
		t.Fatalf("label map %s", folder)
	}
	if _, err := parseGroups([]byte(`{"groups":[{"slug":"../x","label":"nope"}]}`)); err == nil {
		t.Fatal("accepted a bad slug")
	}
	if _, err := parseGroups([]byte(`{"groups":[]}`)); err == nil {
		t.Fatal("accepted an empty group list")
	}
}

func TestRepoGroupManifestMatchesBuiltin(t *testing.T) {
	root := repoRoot(t)
	body, err := os.ReadFile(filepath.Join(root, "assets", "midi", "manifest.json"))
	if err != nil {
		t.Fatal(err)
	}
	got, err := parseGroups(body)
	if err != nil {
		t.Fatal(err)
	}
	// The bucket may add groups after the built-in six. Those stay on
	// the menu. The built-in fallback used when the manifest cannot be
	// fetched remains the original six, in this order.
	if len(got) < len(midiGroups) {
		t.Fatalf("group count %d", len(got))
	}
	for i, g := range midiGroups {
		if got[i].Slug != g.slug || got[i].Label != g.label {
			t.Fatalf("group %d %+v want %s %s", i, got[i], g.label, g.slug)
		}
	}
}

func TestRepoManifestsMatchGroups(t *testing.T) {
	root := repoRoot(t)
	counts := map[string]int{
		"foxtrot":      134,
		"jazz":         19,
		"ragtime":      16,
		"blues":        18,
		"joplin":       14,
		"unclassified": 56,
		"classical":    40,
	}
	for _, g := range midiGroups {
		if _, ok := counts[g.slug]; !ok {
			t.Fatalf("no expected count for %s", g.slug)
		}
	}
	menu, err := os.ReadFile(filepath.Join(root, "assets", "midi", "manifest.json"))
	if err != nil {
		t.Fatal(err)
	}
	groups, err := parseGroups(menu)
	if err != nil {
		t.Fatal(err)
	}
	for _, g := range groups {
		want, ok := counts[g.Slug]
		if !ok {
			t.Fatalf("no expected count for %s", g.Slug)
		}
		path := filepath.Join(root, "assets", "midi", g.Slug, "manifest.json")
		body, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		names, err := parseManifest(body)
		if err != nil {
			t.Fatal(err)
		}
		if len(names) != want {
			t.Fatalf("%s has %d files, want %d", g.Slug, len(names), want)
		}
		have := map[string]bool{}
		for _, name := range names {
			have[name] = true
		}
		for _, name := range fallbackFiles["midi/"+g.Slug] {
			if !have[name] {
				t.Fatalf("%s fallback %q is not in the manifest", g.Slug, name)
			}
		}
		if !json.Valid(body) {
			t.Fatalf("%s manifest is not JSON", g.Slug)
		}
	}
	for _, old := range []string{"pianorolls", "midifiles"} {
		if _, err := os.Stat(filepath.Join(root, "assets", "midi", old)); !os.IsNotExist(err) {
			t.Fatalf("old folder %s still present: %v", old, err)
		}
	}
}

func repoRoot(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("caller")
	}
	return filepath.Clean(filepath.Join(filepath.Dir(file), "..", "..", "..", ".."))
}
