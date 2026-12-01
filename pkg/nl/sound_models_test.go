package nl

import (
	"strings"
	"testing"
)

// Models in the library that declare the sound or table extension, plus
// the models in library/gonetlogotest. Each one is compiled, then its
// setup (or the procedure that stands in for setup) and a few steps are run.
func TestSoundAndTableModels(t *testing.T) {
	models := []struct {
		name  string
		path  string
		calls []string
	}{
		{"Sound Machines", "library/Sample Models/Art/Sound Machines.nlogox", []string{"setup-dangle", "go", "go", "go"}},
		{"GenJam - Duple", "library/Sample Models/Art/GenJam - Duple.nlogox", []string{"setup", "go", "go", "go"}},
		{"Frogger", "library/Sample Models/Games/Frogger.nlogox", []string{"setup", "go", "go", "go"}},
		{"Composer", "library/Code Examples/Extensions Examples/sound/Composer.nlogox", []string{"setup", "play"}},
		{"GasLab With Sound", "library/Code Examples/Extensions Examples/sound/GasLab With Sound.nlogox", []string{"setup", "go", "go", "go"}},
		{"Musical Phrase Example", "library/Code Examples/Extensions Examples/sound/Musical Phrase Example.nlogox", []string{"beethoven"}},
		{"Sound Workbench", "library/Code Examples/Extensions Examples/sound/Sound Workbench.nlogox", []string{"startup", "play"}},
		{"Percussion Workbench", "library/Code Examples/Extensions Examples/sound/Percussion Workbench.nlogox", []string{"startup", "play"}},
		{"Table Example", "library/Code Examples/Extensions Examples/table/Table Example.nlogox", []string{"test1"}},
		{"Bitmap Example", "library/gonetlogotest/Bitmap Example.nlogox", []string{"setup", "show-gray", "show-scaled", "show-channel", "show-difference", "show-drawing", "show-view"}},
		{"Kelly Criterion", "library/gonetlogotest/Kelly Criterion.nlogox", []string{"setup", "go", "go", "go"}},
	}
	for _, m := range models {
		t.Run(m.name, func(t *testing.T) {
			model := loadModel(t, m.path)
			vm, err := model.NewVM(1)
			if err != nil {
				t.Fatalf("compile: %v", err)
			}
			for i, name := range m.calls {
				if _, err := vm.Call(name); err != nil {
					t.Fatalf("%s (%d): %v", name, i, err)
				}
			}
			if m.name == "Kelly Criterion" {
				var kinds []string
				for _, ev := range vm.SoundsSince(0) {
					kinds = append(kinds, ev.Kind)
					if ev.Kind != "play-note" && ev.Kind != "play-drum" {
						t.Fatalf("flip sound: %+v", ev)
					}
				}
				if len(kinds) == 0 {
					t.Fatal("sound? played nothing")
				}
				for _, name := range []string{"kelly-bank", "half-bank", "double-bank", "fixed-bank", "dollars-won", "dollars-lost", "win-count", "loss-count"} {
					out, err := vm.ExecuteLine(name)
					out = strings.TrimSpace(out)
					if err != nil || out == "" || strings.Contains(out, ".") {
						t.Fatalf("%s should be a whole number, got %q (%v)", name, out, err)
					}
				}
				wins, err := vm.ExecuteLine("win-count + loss-count")
				ticks, err2 := vm.ExecuteLine("ticks")
				if err != nil || err2 != nil || strings.TrimSpace(wins) != strings.TrimSpace(ticks) {
					t.Fatalf("wins+losses %q ticks %q (%v %v)", wins, ticks, err, err2)
				}
			}
			if m.name == "Bitmap Example" {
				out, err := vm.ExecuteLine("bitmap:width image")
				if err != nil || strings.TrimSpace(out) != "8" {
					t.Fatalf("imported width: %q %v", out, err)
				}
				out, err = vm.ExecuteLine("bitmap:height scaled")
				if err != nil || strings.TrimSpace(out) != "8" {
					t.Fatalf("scaled height: %q %v", out, err)
				}
			}
		})
	}
}
