package session

import (
	"strings"
	"testing"
)

func TestGoNetLogoModelsLoadBesideStockLibrary(t *testing.T) {
	root, err := ListFolder("")
	if err != nil || !root.Available {
		t.Fatalf("root %+v %v", root, err)
	}
	if len(root.Entries) < 2 || root.Entries[0].Name != "library" || root.Entries[0].Path != "library" || !root.Entries[0].Directory {
		t.Fatalf("library is not first: %+v", root.Entries)
	}
	if root.Entries[1].Name != "gnl" || root.Entries[1].Path != "gnl" || !root.Entries[1].Directory {
		t.Fatalf("gnl is not second: %+v", root.Entries)
	}

	library, err := ListFolder("library")
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range library.Entries {
		if entry.Name == "gonetlogotest" {
			t.Fatalf("stock library still lists gonetlogotest: %+v", library.Entries)
		}
	}

	gnl, err := ListFolder("gnl/gonetlogotest")
	if err != nil {
		t.Fatal(err)
	}
	sawBitmap := false
	for _, entry := range gnl.Entries {
		if entry.Path == "gnl/gonetlogotest/Bitmap Example.nlogox" && !entry.Directory {
			sawBitmap = true
		}
	}
	if !sawBitmap {
		t.Fatalf("gnl entries %+v", gnl.Entries)
	}

	s := newSession()
	t.Cleanup(s.Close)
	const bitmap = "gnl/gonetlogotest/Bitmap Example.nlogox"
	if err := s.LoadModel(bitmap); err == nil {
		t.Fatal("LoadModel opened a gnl path; that call is for embedded demos")
	}
	if err := s.LoadModelFile(bitmap); err != nil {
		t.Fatal(err)
	}
	if s.vm == nil || !strings.HasSuffix(strings.ReplaceAll(s.vm.ModelDir, "\\", "/"), "gnl/gonetlogotest") {
		t.Fatalf("model dir %q", s.vm.ModelDir)
	}
	if _, err := s.RunCommand("setup"); err != nil {
		t.Fatal(err)
	}
	got, err := s.RunCommand("bitmap:width image")
	if err != nil || strings.TrimSpace(got) != "8" {
		t.Fatalf("width %q %v", got, err)
	}

	beat := newSession()
	t.Cleanup(beat.Close)
	if err := beat.LoadModelFile("gnl/Code Examples/Extensions Examples/sound/Beatbox.nlogox"); err != nil {
		t.Fatal(err)
	}
	if beat.vm == nil || !strings.HasSuffix(strings.ReplaceAll(beat.vm.ModelDir, "\\", "/"), "gnl/Code Examples/Extensions Examples/sound") {
		t.Fatalf("beatbox dir %q", beat.vm.ModelDir)
	}
}
