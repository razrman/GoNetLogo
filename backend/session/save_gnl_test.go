package session

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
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

func TestSaveGNLNamesAndPaths(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("MODELS_DIR", dir)
	t.Setenv("GONETLOGO_MODELS_DIR", "")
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
	if err := os.WriteFile(filepath.Join(dir, "gnl", "Pianoroll.nlogox"), []byte("keep-me"), 0o644); err != nil {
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
	first, err := s.SaveGNL()
	if err != nil {
		t.Fatal(err)
	}
	if first.Name != "Fire (1).nlogox" || first.Path != "gnl/Fire (1).nlogox" {
		t.Fatalf("first save %+v", first)
	}
	if s.modelName != "Fire (1).nlogox" || s.modelDir == nil || *s.modelDir != "gnl" {
		t.Fatalf("session name %q dir %v", s.modelName, s.modelDir)
	}
	body, err := os.ReadFile(filepath.Join(dir, "gnl", "Fire (1).nlogox"))
	if err != nil || string(body) != fire {
		t.Fatalf("saved body %q %v", body, err)
	}
	libBody, err := os.ReadFile(filepath.Join(lib, "Fire.nlogox"))
	if err != nil || string(libBody) != fire {
		t.Fatal("library file changed")
	}
	if len(first.Copied) != 1 || first.Copied[0] != "swatch.png" {
		t.Fatalf("copied %+v", first.Copied)
	}
	png, err := os.ReadFile(filepath.Join(dir, "gnl", "swatch.png"))
	if err != nil || string(png) != "png-bytes" {
		t.Fatalf("swatch %q %v", png, err)
	}
	if len(first.Skipped) != 1 || first.Skipped[0] != "beats/a.csv" {
		t.Fatalf("skipped %+v", first.Skipped)
	}
	if _, err := os.Stat(filepath.Join(dir, "gnl", "beats")); !os.IsNotExist(err) {
		t.Fatal("gnl gained a subdirectory")
	}

	again, err := s.SaveGNL()
	if err != nil {
		t.Fatalf("in place: %v", err)
	}
	if again.Path != "gnl/Fire (1).nlogox" {
		t.Fatalf("in place path %s", again.Path)
	}
	if _, err := os.Stat(filepath.Join(dir, "gnl", "Fire (2).nlogox")); !os.IsNotExist(err) {
		t.Fatal("in-place save created another copy")
	}

	second := newSession()
	t.Cleanup(second.Close)
	if err := second.LoadModelFile("library/Sample Models/Fire.nlogox"); err != nil {
		t.Fatal(err)
	}
	next, err := second.SaveGNL()
	if err != nil {
		t.Fatal(err)
	}
	if next.Name != "Fire (2).nlogox" {
		t.Fatalf("second copy %s", next.Name)
	}
	if got, _ := os.ReadFile(filepath.Join(dir, "gnl", "swatch.png")); string(got) != "png-bytes" {
		t.Fatal("existing swatch was overwritten")
	}

	foo := newSession()
	t.Cleanup(foo.Close)
	if err := foo.LoadModelFile("library/Sample Models/Foo (2).nlogox"); err != nil {
		t.Fatal(err)
	}
	numbered, err := foo.SaveGNL()
	if err != nil {
		t.Fatal(err)
	}
	if numbered.Name != "Foo (3).nlogox" {
		t.Fatalf("numbered %s", numbered.Name)
	}
	if _, err := os.Stat(filepath.Join(dir, "gnl", "Foo (2) (1).nlogox")); !os.IsNotExist(err) {
		t.Fatal("created a nested copy suffix")
	}

	roll := newSession()
	t.Cleanup(roll.Close)
	if err := os.WriteFile(filepath.Join(lib, "Pianoroll.nlogox"), []byte(tinyModel("")), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := roll.LoadModelFile("library/Sample Models/Pianoroll.nlogox"); err != nil {
		t.Fatal(err)
	}
	kept, err := roll.SaveGNL()
	if err != nil {
		t.Fatal(err)
	}
	if kept.Name != "Pianoroll (1).nlogox" {
		t.Fatalf("pianoroll %s", kept.Name)
	}
	if got, _ := os.ReadFile(filepath.Join(dir, "gnl", "Pianoroll.nlogox")); string(got) != "keep-me" {
		t.Fatal("existing gnl file was overwritten")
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
