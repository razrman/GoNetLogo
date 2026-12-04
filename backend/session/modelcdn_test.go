package session

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestModelsCDNConfig(t *testing.T) {
	off := modelsCDNConfigFrom(func(string) string { return "" })
	if off.enabled {
		t.Fatal("local default enabled the CDN")
	}
	prod := modelsCDNConfigFrom(func(k string) string {
		if k == "GONETLOGO_PRODUCTION" {
			return "1"
		}
		return ""
	})
	if !prod.enabled || prod.base != DefaultModelsCDN {
		t.Fatalf("production config %+v", prod)
	}
	disabled := modelsCDNConfigFrom(func(k string) string {
		if k == "GONETLOGO_PRODUCTION" {
			return "true"
		}
		if k == "GONETLOGO_MODELS_CDN" {
			return "off"
		}
		return ""
	})
	if disabled.enabled {
		t.Fatal("off did not disable production")
	}
	custom := modelsCDNConfigFrom(func(k string) string {
		if k == "GONETLOGO_MODELS_CDN" {
			return "http://127.0.0.1:9/assets"
		}
		return ""
	})
	if !custom.enabled || custom.base != "http://127.0.0.1:9/assets/" {
		t.Fatalf("custom %+v", custom)
	}
	if ModelsCDNSummary() == "" {
		t.Fatal("summary")
	}
}

func TestModelCatalogCDNAndFallback(t *testing.T) {
	resetModelsCDNCache()
	t.Cleanup(resetModelsCDNCache)

	cdnModel := strings.Replace(nlogoPace, "globals [pace]", "globals [pace]\n;; from-cdn", 1)
	diskModel := strings.Replace(nlogoPace, "globals [pace]", "globals [pace]\n;; from-disk", 1)
	sum := sha256.Sum256([]byte(cdnModel))
	hash := hex.EncodeToString(sum[:])
	pngSum := sha256.Sum256([]byte("cdn-png"))
	pngHash := hex.EncodeToString(pngSum[:])

	manifest := map[string]any{
		"version": "test",
		"files": []map[string]any{
			{"path": "gnl/A.nlogo", "sha256": hash, "size": len(cdnModel)},
			{"path": "gnl/swatch.png", "sha256": pngHash, "size": len("cdn-png")},
			{"path": "library/Sample Models/Fire.nlogox", "sha256": hash, "size": len(cdnModel)},
		},
	}
	raw, err := json.Marshal(manifest)
	if err != nil {
		t.Fatal(err)
	}
	mode := "cdn"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if mode == "down" {
			http.Error(w, "down", http.StatusBadGateway)
			return
		}
		switch r.URL.Path {
		case "/assets/models/manifest.json":
			_, _ = w.Write(raw)
		case "/assets/models/sha256/" + hash:
			if mode == "stale" {
				http.NotFound(w, r)
				return
			}
			_, _ = w.Write([]byte(cdnModel))
		case "/assets/models/sha256/" + pngHash:
			_, _ = w.Write([]byte("cdn-png"))
		case "/assets/models/gnl/A.nlogo":
			if mode == "stale" {
				_, _ = w.Write([]byte("not-the-model"))
				return
			}
			_, _ = w.Write([]byte(cdnModel))
		case "/assets/models/gnl/swatch.png":
			_, _ = w.Write([]byte("cdn-png"))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	dir := t.TempDir()
	t.Setenv("MODELS_DIR", dir)
	t.Setenv("GONETLOGO_MODELS_DIR", "")
	t.Setenv("GONETLOGO_PRODUCTION", "")
	t.Setenv("GONETLOGO_MODELS_CDN", srv.URL+"/assets/")
	if err := os.MkdirAll(filepath.Join(dir, "gnl"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "pace.nlogo"), []byte(nlogoPace), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "gnl", "A.nlogo"), []byte(diskModel), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "pic.png"), []byte("disk-png"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "gnl"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "gnl", "swatch.png"), []byte("disk-png"), 0o644); err != nil {
		t.Fatal(err)
	}

	root, err := ListFolder("")
	if err != nil || !root.Available {
		t.Fatalf("cdn list %+v %v", root, err)
	}
	names := map[string]bool{}
	for _, e := range root.Entries {
		names[e.Name] = e.Directory
	}
	if !names["library"] || !names["gnl"] || names["pace.nlogo"] {
		t.Fatalf("cdn root %+v", root.Entries)
	}
	gnl, err := ListFolder("gnl")
	if err != nil {
		t.Fatal(err)
	}
	if len(gnl.Entries) != 1 || gnl.Entries[0].Path != "gnl/A.nlogo" {
		t.Fatalf("gnl %+v", gnl.Entries)
	}
	if _, err := ListFolder("../secret"); err == nil {
		t.Fatal("listed a path outside the models directory")
	}

	s := newSession()
	t.Cleanup(s.Close)
	if err := s.LoadModelFile("gnl/A.nlogo"); err != nil {
		t.Fatal(err)
	}
	if s.model == nil || !strings.Contains(s.model.Code, "from-cdn") {
		t.Fatalf("code %q", s.model.Code)
	}
	if s.vm == nil || !strings.Contains(s.vm.ModelDir, "gonetlogo-cdn-models") {
		t.Fatalf("model dir %q", s.vm.ModelDir)
	}
	png, err := os.ReadFile(filepath.Join(s.vm.ModelDir, "swatch.png"))
	if err != nil || string(png) != "cdn-png" {
		t.Fatalf("companion %q %v", png, err)
	}

	f, ctype, err := OpenModelImage("gnl/swatch.png")
	if err != nil {
		t.Fatal(err)
	}
	body, err := os.ReadFile(f.Name())
	f.Close()
	if err != nil || string(body) != "cdn-png" || ctype != "image/png" {
		t.Fatalf("image %q %s %v", body, ctype, err)
	}

	mode = "stale"
	resetModelsCDNCache()
	if err := s.LoadModelFile("gnl/A.nlogo"); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(s.model.Code, "from-disk") {
		t.Fatalf("fallback code %q", s.model.Code)
	}
	if strings.Contains(s.vm.ModelDir, "gonetlogo-cdn-models") {
		t.Fatalf("disk load kept the CDN dir %q", s.vm.ModelDir)
	}

	mode = "down"
	resetModelsCDNCache()
	listed, err := ListFolder("")
	if err != nil || !listed.Available {
		t.Fatalf("disk list %+v %v", listed, err)
	}
	sawPace := false
	for _, e := range listed.Entries {
		if e.Name == "pace.nlogo" && !e.Directory {
			sawPace = true
		}
	}
	if !sawPace {
		t.Fatalf("disk root %+v", listed.Entries)
	}

	t.Setenv("GONETLOGO_MODELS_CDN", "off")
	resetModelsCDNCache()
	mode = "cdn"
	off, err := ListFolder("")
	if err != nil {
		t.Fatal(err)
	}
	sawPace = false
	for _, e := range off.Entries {
		if e.Name == "pace.nlogo" {
			sawPace = true
		}
	}
	if !sawPace {
		t.Fatalf("disabled CDN still hid the disk file: %+v", off.Entries)
	}
}

func TestModelCatalogRejectsBadManifest(t *testing.T) {
	if _, err := parseModelCatalog([]byte(`{"files":[{"path":"../x.nlogo","sha256":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa","size":1}]}`)); err == nil {
		t.Fatal("accepted a path that escapes")
	}
	if _, err := parseModelCatalog([]byte(`{"files":[{"path":"gnl/A.nlogo","sha256":"nope","size":1}]}`)); err == nil {
		t.Fatal("accepted a bad hash")
	}
	cat, err := parseModelCatalog([]byte(`{"version":"v","files":[]}`))
	if err != nil || cat == nil || len(cat.Files) != 0 {
		t.Fatalf("empty catalog %v %+v", err, cat)
	}
}
