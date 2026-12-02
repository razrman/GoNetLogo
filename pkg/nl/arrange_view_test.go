package nl

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWriteXMLWidgetsKeepsAViewThatIsNotFirst(t *testing.T) {
	const section = `<widgets>
    <button x="10" y="10" width="80" height="40">setup</button>
    <view x="300" y="10" width="340" height="340" minPxcor="-10" maxPxcor="10" minPycor="-10" maxPycor="10" patchSize="16" wrappingAllowedX="false" wrappingAllowedY="false"></view>
    <switch x="10" y="60" width="130" height="40" variable="sound?" on="true"></switch>
  </widgets>`
	view := ViewSpec{
		X: 20, Y: 20, W: 300, H: 300, PatchSize: 16, FontSize: 10,
		MinPxcor: -10, MaxPxcor: 10, MinPycor: -10, MaxPycor: 10, Set: true,
	}
	widgets := []Widget{
		{Kind: "button", X: 10, Y: 10, W: 80, H: 40, Source: "setup", Display: "setup", Agent: "observer"},
		{Kind: "switch", X: 10, Y: 60, W: 130, H: 40, Variable: "sound?", Display: "sound?", On: true},
	}
	next, err := writeXMLWidgets(section, view, widgets, []int{0, 1})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(next, "<view") != 1 || !strings.Contains(next, `variable="sound?"`) {
		t.Fatalf("middle view:\n%s", next)
	}
	if _, err := rewriteXMLView(next, view); err != nil {
		t.Fatalf("geometry: %v", err)
	}

	first := `<widgets>
    <view x="1" y="2" width="340" height="340" minPxcor="-10" maxPxcor="10" minPycor="-10" maxPycor="10" patchSize="16"></view>
    <button x="10" y="10" width="80" height="40">setup</button>
  </widgets>`
	kept, err := writeXMLWidgets(first, view, widgets[:1], []int{0})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(kept, "<view") != 1 {
		t.Fatalf("leading view duplicated:\n%s", kept)
	}
	last := `<widgets>
    <button x="10" y="10" width="80" height="40">setup</button>
    <view x="1" y="2" width="340" height="340" minPxcor="-10" maxPxcor="10" minPycor="-10" maxPycor="10" patchSize="16"></view>
  </widgets>`
	tail, err := writeXMLWidgets(last, view, widgets[:1], []int{0})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(tail, "<view") != 1 {
		t.Fatalf("trailing view duplicated:\n%s", tail)
	}
}

func TestLibraryModelsKeepALateView(t *testing.T) {
	var late int
	kelly := false
	var err error
	for _, root := range []string{
		filepath.Join("..", "..", "models", "library"),
		filepath.Join("..", "..", "models", "gnl"),
	} {
		err = filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			switch strings.ToLower(filepath.Ext(path)) {
			case ".nlogox", ".nlogox3d":
			default:
				return nil
			}
			raw, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			text := string(raw)
			viewAt := strings.Index(strings.ToLower(text), "<view")
			if viewAt < 0 {
				return nil
			}
			widgetAt := indexAnyFold(text, []string{"<button", "<slider", "<switch", "<monitor", "<chooser", "<input", "<note", "<plot", "<output"})
			if widgetAt < 0 || viewAt < widgetAt {
				return nil
			}
			late++
			m, err := ParseModel(filepath.Base(path), text)
			if err != nil {
				t.Errorf("%s: parse: %v", path, err)
				return nil
			}
			from := make([]int, len(m.Widgets))
			for i := range from {
				from[i] = i
			}
			next, err := WriteWidgets(text, m.View, m.Widgets, from)
			if err != nil {
				if strings.Contains(err.Error(), "no view") || strings.Contains(path, "Kelly Criterion") {
					t.Errorf("%s: write: %v", path, err)
				}
				return nil
			}
			if !strings.Contains(strings.ToLower(next), "<view") {
				t.Errorf("%s: arrange removed the view", path)
				return nil
			}
			if _, err := RewriteViewGeometry(next, m.View); err != nil {
				t.Errorf("%s: geometry: %v", path, err)
			}
			if strings.Contains(path, "Kelly Criterion") {
				kelly = true
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	if late == 0 {
		t.Fatal("no library model has a view after another widget")
	}
	if !kelly {
		t.Fatal("Kelly Criterion was not checked")
	}
}

func indexAnyFold(s string, needles []string) int {
	lower := strings.ToLower(s)
	best := -1
	for _, needle := range needles {
		at := strings.Index(lower, needle)
		if at >= 0 && (best < 0 || at < best) {
			best = at
		}
	}
	return best
}
