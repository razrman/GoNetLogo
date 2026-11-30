package nl

import "testing"

// Models in the library that declare the sound or table extension.
// Each one is compiled, then its setup (or the procedure that stands
// in for setup) and a few steps are run.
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
		})
	}
}
