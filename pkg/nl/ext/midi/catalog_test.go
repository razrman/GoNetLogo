package midi

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestFileURLEncodesSpacesAndParentheses(t *testing.T) {
	got, err := joinFileURL(DefaultBase, "midifiles", "Anders Enger Jensen - N64 Love (160 BPM D-maj).mid")
	if err != nil {
		t.Fatal(err)
	}
	want := DefaultBase + "midifiles/Anders%20Enger%20Jensen%20-%20N64%20Love%20%28160%20BPM%20D-maj%29.mid"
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

func TestListFilesUsesManifestThenFallback(t *testing.T) {
	var manifest []byte
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/assets/pianorolls/manifest.json" {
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
	got, err := listFilesWith(base, "pianorolls", policy)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0] != "Dardanella - R23-8.mid" || got[1] != "Dusty.mid" {
		t.Fatalf("fallback %q", got)
	}

	manifest = []byte(`{"files":["Dusty.mid","A Tune.mid"]}`)
	got, err = listFilesWith(base, "pianorolls", policy)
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
