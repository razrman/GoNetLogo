package models

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestLibraryMatchesUpstream walks models/library and checks every file
// against library.sha256. That manifest was generated from the NetLogo
// Models Library at commit bf0626a89358b48494066862843a91f36f2556cf.
// A changed, added, or missing file fails the test. GoNetLogo models
// belong in models/gnl.
func TestLibraryMatchesUpstream(t *testing.T) {
	want := readUpstreamManifest(t, "library.sha256")
	got := map[string]string{}
	err := filepath.WalkDir("library", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		if !d.Type().IsRegular() {
			t.Errorf("%s is not a regular file", path)
			return nil
		}
		rel, err := filepath.Rel("library", path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		sum, err := fileSHA256(path)
		if err != nil {
			return err
		}
		if _, dup := got[rel]; dup {
			t.Errorf("duplicate path %s", rel)
		}
		got[rel] = sum
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	for rel, sum := range want {
		have, ok := got[rel]
		if !ok {
			t.Errorf("missing upstream file %s", rel)
			continue
		}
		if have != sum {
			t.Errorf("%s sha256 %s, upstream manifest %s", rel, have, sum)
		}
	}
	for rel := range got {
		if _, ok := want[rel]; !ok {
			t.Errorf("models/library/%s is not in the upstream manifest; put GoNetLogo files in models/gnl", rel)
		}
	}
	if len(want) == 0 {
		t.Fatal("upstream manifest is empty")
	}
}

func readUpstreamManifest(t *testing.T, name string) map[string]string {
	t.Helper()
	f, err := os.Open(name)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	out := map[string]string{}
	sc := bufio.NewScanner(f)
	// Beatbox and a few curricular models are large, but a manifest line is one path.
	sc.Buffer(make([]byte, 64*1024), 1024*1024)
	lineNo := 0
	for sc.Scan() {
		lineNo++
		line := sc.Text()
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		sum, rel, ok := strings.Cut(line, "  ")
		if !ok || len(sum) != sha256.Size*2 || rel == "" || strings.Contains(rel, "\\") {
			t.Fatalf("%s:%d: want sha256sum form", name, lineNo)
		}
		if _, err := hex.DecodeString(sum); err != nil {
			t.Fatalf("%s:%d: %v", name, lineNo, err)
		}
		if _, dup := out[rel]; dup {
			t.Fatalf("%s:%d: duplicate %s", name, lineNo, rel)
		}
		out[rel] = sum
	}
	if err := sc.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

func fileSHA256(path string) (string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:]), nil
}
