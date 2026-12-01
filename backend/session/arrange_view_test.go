package session

import (
	"strings"
	"testing"

	"gonetlogo/pkg/nl"
)

func TestKellyArrangeKeepsView(t *testing.T) {
	s := newSession()
	t.Cleanup(s.Close)
	if err := s.LoadModelFile("library/gonetlogotest/Kelly Criterion.nlogox"); err != nil {
		t.Fatal(err)
	}
	yaml, err := s.WidgetYAML()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(yaml, "x: 300\n") {
		t.Fatalf("yaml has no view at x 300:\n%s", yaml[:500])
	}
	// Arrange sends the current document back with positions on the grid.
	arranged := strings.Replace(yaml, "x: 300\n", "x: 280\n", 1)
	got, err := s.SetWidgetYAML(arranged)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, "kind: view") || !strings.Contains(got, "width: 340\n") || !strings.Contains(got, "x: 280\n") {
		t.Fatalf("arranged document lost the view:\n%s", got)
	}
	src := s.ModelSource()
	if strings.Count(src, "<view") != 1 || !strings.Contains(src, `variable="sound?"`) {
		t.Fatal("stored interface lost the view or the sound switch")
	}
	rewritten, err := nl.RewriteViewGeometry(src, s.model.View)
	if err != nil {
		t.Fatalf("layout geometry: %v", err)
	}
	if strings.Count(rewritten, "<view") != 1 {
		t.Fatal("geometry rewrite removed the view")
	}
}
