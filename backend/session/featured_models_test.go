package session

import (
	"strings"
	"testing"
)

func TestFeaturedModelsListAndRun(t *testing.T) {
	names, err := NewStore().Models()
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		"library/gonetlogotest/Bitmap Example.nlogox",
		"library/gonetlogotest/Kelly Criterion.nlogox",
	}
	for i, name := range want {
		if i >= len(names) || names[i] != name {
			t.Fatalf("models %v, want %s first", names, want)
		}
	}
	for _, name := range names {
		if strings.HasPrefix(name, "library/") && !strings.HasPrefix(name, featuredModelDir+"/") {
			t.Fatalf("featured list includes %s", name)
		}
	}

	listing, err := ListFolder("library")
	if err != nil {
		t.Fatal(err)
	}
	sawFolder := false
	for _, entry := range listing.Entries {
		if entry.Directory && entry.Name == "gonetlogotest" {
			sawFolder = true
		}
	}
	if !sawFolder {
		t.Fatalf("library entries %+v", listing.Entries)
	}

	s := newSession()
	t.Cleanup(s.Close)
	if err := s.LoadModel(want[0]); err != nil {
		t.Fatal(err)
	}
	if s.vm == nil || !strings.HasSuffix(strings.ReplaceAll(s.vm.ModelDir, "\\", "/"), "library/gonetlogotest") {
		t.Fatalf("model dir %q", s.vm.ModelDir)
	}
	if _, err := s.RunCommand("setup"); err != nil {
		t.Fatal(err)
	}
	got, err := s.RunCommand("bitmap:width image")
	if err != nil || strings.TrimSpace(got) != "8" {
		t.Fatalf("width %q %v", got, err)
	}
}
