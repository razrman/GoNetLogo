package session

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const (
	ownerA = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	ownerB = "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
)

func TestCopyBaseStripsOneWindowsSuffix(t *testing.T) {
	base, n := copyBase("Fire")
	if base != "Fire" || n != 0 {
		t.Fatalf("Fire -> %q %d", base, n)
	}
	base, n = copyBase("Foo (2)")
	if base != "Foo" || n != 2 {
		t.Fatalf("Foo (2) -> %q %d", base, n)
	}
	base, n = copyBase("Foo (2) (1)")
	if base != "Foo (2)" || n != 1 {
		t.Fatalf("nested -> %q %d", base, n)
	}
}

func TestSaveObjectKeyRejectsTraversal(t *testing.T) {
	if _, err := saveObjectKey("../"+ownerB, "Fire.nlogox"); err == nil {
		t.Fatal("owner traversal was accepted")
	}
	if _, err := saveObjectKey(ownerA, "../Fire.nlogox"); err == nil {
		t.Fatal("name traversal was accepted")
	}
	key, err := saveObjectKey(ownerA, "Fire (1).nlogox")
	if err != nil || key != "users/"+ownerA+"/Fire (1).nlogox" {
		t.Fatalf("key %q %v", key, err)
	}
}

func TestSaveOwnedNamesPathsAndIsolation(t *testing.T) {
	dir := t.TempDir()
	saves := t.TempDir()
	t.Setenv("MODELS_DIR", dir)
	t.Setenv("GONETLOGO_MODELS_DIR", "")
	t.Setenv("GONETLOGO_SAVES_DIR", saves)
	t.Setenv("GONETLOGO_SAVES_BUCKET", "")
	SetSaveStore(nil)
	t.Cleanup(func() { SetSaveStore(nil) })

	lib := filepath.Join(dir, "library", "Sample Models")
	if err := os.MkdirAll(lib, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "gnl"), 0o755); err != nil {
		t.Fatal(err)
	}
	fire := tinyModel(`print "swatch.png" print "beats/a.csv"`)
	if err := os.WriteFile(filepath.Join(lib, "Fire.nlogox"), []byte(fire), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(lib, "swatch.png"), []byte("png-bytes"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(lib, "Foo (2).nlogox"), []byte(tinyModel("")), 0o644); err != nil {
		t.Fatal(err)
	}
	shippedRoll := tinyModel(`print "shipped"`)
	if err := os.WriteFile(filepath.Join(dir, "gnl", "Pianoroll.nlogox"), []byte(shippedRoll), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "gnl", "Fire (1).nlogox"), []byte("shipped-fire"), 0o644); err != nil {
		t.Fatal(err)
	}
	nested := filepath.Join(lib, "beats")
	if err := os.MkdirAll(nested, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(nested, "a.csv"), []byte("beat"), 0o644); err != nil {
		t.Fatal(err)
	}

	s := newSession()
	t.Cleanup(s.Close)
	if err := s.LoadModelFile("library/Sample Models/Fire.nlogox"); err != nil {
		t.Fatal(err)
	}
	first, err := s.SaveOwned(ownerA)
	if err != nil {
		t.Fatal(err)
	}
	if first.Name != "Fire (2).nlogox" || first.Path != "mine/Fire (2).nlogox" {
		t.Fatalf("first save %+v", first)
	}
	if s.modelName != "Fire (2).nlogox" || s.ownedFile != "Fire (2).nlogox" || s.modelDir != nil {
		t.Fatalf("session name %q owned %q dir %v", s.modelName, s.ownedFile, s.modelDir)
	}
	body, err := os.ReadFile(filepath.Join(saves, "users", ownerA, "Fire (2).nlogox"))
	if err != nil || string(body) != fire {
		t.Fatalf("saved body %q %v", body, err)
	}
	libBody, err := os.ReadFile(filepath.Join(lib, "Fire.nlogox"))
	if err != nil || string(libBody) != fire {
		t.Fatal("library file changed")
	}
	shippedBody, err := os.ReadFile(filepath.Join(dir, "gnl", "Fire (1).nlogox"))
	if err != nil || string(shippedBody) != "shipped-fire" {
		t.Fatal("shipped gnl file changed")
	}
	if len(first.Copied) != 1 || first.Copied[0] != "swatch.png" {
		t.Fatalf("copied %+v", first.Copied)
	}
	png, err := os.ReadFile(filepath.Join(saves, "users", ownerA, "swatch.png"))
	if err != nil || string(png) != "png-bytes" {
		t.Fatalf("swatch %q %v", png, err)
	}
	if len(first.Skipped) != 1 || first.Skipped[0] != "beats/a.csv" {
		t.Fatalf("skipped %+v", first.Skipped)
	}
	if _, err := os.Stat(filepath.Join(saves, "users", ownerA, "beats")); !os.IsNotExist(err) {
		t.Fatal("saves gained a subdirectory")
	}

	again, err := s.SaveOwned(ownerA)
	if err != nil {
		t.Fatalf("in place: %v", err)
	}
	if again.Path != "mine/Fire (2).nlogox" {
		t.Fatalf("in place path %s", again.Path)
	}
	if _, err := os.Stat(filepath.Join(saves, "users", ownerA, "Fire (3).nlogox")); !os.IsNotExist(err) {
		t.Fatal("in-place save created another copy")
	}

	second := newSession()
	t.Cleanup(second.Close)
	if err := second.LoadModelFile("library/Sample Models/Fire.nlogox"); err != nil {
		t.Fatal(err)
	}
	next, err := second.SaveOwned(ownerA)
	if err != nil {
		t.Fatal(err)
	}
	if next.Name != "Fire (3).nlogox" {
		t.Fatalf("second copy %s", next.Name)
	}

	other := newSession()
	t.Cleanup(other.Close)
	if err := other.LoadOwned(ownerB, "Fire (2).nlogox"); err == nil {
		t.Fatal("other user opened the save")
	}
	mine, err := ListFolder("mine", ownerB)
	if err != nil || len(mine.Entries) != 0 {
		t.Fatalf("other listing %+v %v", mine, err)
	}
	root, err := ListFolder("", ownerA)
	if err != nil {
		t.Fatal(err)
	}
	sawMine := false
	for _, entry := range root.Entries {
		if entry.Path == "mine" && entry.Directory {
			sawMine = true
		}
	}
	if !sawMine {
		t.Fatalf("root %+v", root.Entries)
	}
	listed, err := ListFolder("mine", ownerA)
	if err != nil {
		t.Fatal(err)
	}
	gotNames := map[string]bool{}
	for _, entry := range listed.Entries {
		gotNames[entry.Name] = true
		if entry.Name == "swatch.png" {
			t.Fatal("companion was listed as a model")
		}
	}
	if !gotNames["Fire (2).nlogox"] || !gotNames["Fire (3).nlogox"] {
		t.Fatalf("mine %+v", listed.Entries)
	}

	reopened := newSession()
	t.Cleanup(reopened.Close)
	if err := reopened.LoadOwned(ownerA, "Fire (2).nlogox"); err != nil {
		t.Fatal(err)
	}
	if reopened.vm == nil || reopened.vm.ModelDir == "" {
		t.Fatal("owned model has no companion directory")
	}
	gotPNG, err := os.ReadFile(filepath.Join(reopened.vm.ModelDir, "swatch.png"))
	if err != nil || string(gotPNG) != "png-bytes" {
		t.Fatalf("reopened swatch %q %v", gotPNG, err)
	}
	updated, err := reopened.SaveOwned(ownerA)
	if err != nil || updated.Name != "Fire (2).nlogox" {
		t.Fatalf("reopened save %+v %v", updated, err)
	}

	foo := newSession()
	t.Cleanup(foo.Close)
	if err := foo.LoadModelFile("library/Sample Models/Foo (2).nlogox"); err != nil {
		t.Fatal(err)
	}
	numbered, err := foo.SaveOwned(ownerA)
	if err != nil {
		t.Fatal(err)
	}
	if numbered.Name != "Foo (3).nlogox" {
		t.Fatalf("numbered %s", numbered.Name)
	}
	if _, err := os.Stat(filepath.Join(saves, "users", ownerA, "Foo (2) (1).nlogox")); !os.IsNotExist(err) {
		t.Fatal("created a nested copy suffix")
	}

	roll := newSession()
	t.Cleanup(roll.Close)
	if err := os.WriteFile(filepath.Join(lib, "Pianoroll.nlogox"), []byte(tinyModel("")), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := roll.LoadModelFile("gnl/Pianoroll.nlogox"); err != nil {
		t.Fatal(err)
	}
	kept, err := roll.SaveOwned(ownerA)
	if err != nil {
		t.Fatal(err)
	}
	if kept.Name != "Pianoroll (1).nlogox" {
		t.Fatalf("pianoroll %s", kept.Name)
	}
	if got, _ := os.ReadFile(filepath.Join(dir, "gnl", "Pianoroll.nlogox")); string(got) != shippedRoll {
		t.Fatal("shipped gnl file was overwritten")
	}
	if _, err := os.Stat(filepath.Join(dir, "gnl", "Pianoroll (1).nlogox")); !os.IsNotExist(err) {
		t.Fatal("a copy was written into shipped gnl")
	}

	if _, err := ListFolder("mine", "../"+ownerB); err == nil {
		t.Fatal("traversal owner listed a folder")
	}
}

func tinyModel(code string) string {
	if strings.TrimSpace(code) == "" {
		code = "clear-all"
	}
	return `<?xml version="1.0"?>
<model version="NetLogo 7.0.0">
  <code><![CDATA[
to setup
  ` + code + `
end
]]></code>
  <widgets>
    <view minPxcor="-1" maxPxcor="1" minPycor="-1" maxPycor="1" patchSize="10"/>
  </widgets>
</model>`
}
