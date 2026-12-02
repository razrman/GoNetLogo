package nl

import (
	"strings"
	"testing"
)

// The Sound Workbench "Play C-major scale" button is a command list, not a
// procedure. NetLogo allows let there. The button's source is run unchanged;
// duration is set to 0 so wait does not stretch the test.
func TestSoundWorkbenchScaleButtonLets(t *testing.T) {
	m := loadModel(t, "library/Code Examples/Extensions Examples/sound/Sound Workbench.nlogox")
	vm, err := m.NewVM(1)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := vm.Call("startup"); err != nil {
		t.Fatal(err)
	}
	vm.World.SetGlobal("duration", Num(0))
	var source, agent string
	for _, w := range m.Widgets {
		if w.Kind == "button" && w.Display == "Play C-major scale" {
			source, agent = w.Source, w.Agent
		}
	}
	if strings.TrimSpace(source) == "" || !strings.Contains(source, "let tmp tone") {
		t.Fatalf("scale button source missing:\n%s", source)
	}
	before, _ := vm.World.Global("tone")
	stmts, err := CompileButton(vm.Prog, source, agent)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := vm.RunCompiled(stmts); err != nil {
		t.Fatal(err)
	}
	after, _ := vm.World.Global("tone")
	if after.Format(false) != before.Format(false) {
		t.Fatalf("tone %s, want the saved %s", after.Format(false), before.Format(false))
	}
	var notes []int
	for _, ev := range vm.SoundsSince(0) {
		if ev.Kind != "play-note" {
			t.Fatalf("sound %s", ev.Kind)
		}
		notes = append(notes, ev.Note)
	}
	want := []int{60, 62, 64, 65, 67, 69, 71, 72}
	if len(notes) != len(want) {
		t.Fatalf("notes %v, want %v", notes, want)
	}
	for i := range want {
		if notes[i] != want[i] {
			t.Fatalf("notes %v, want %v", notes, want)
		}
	}
}

func TestCommandCenterLet(t *testing.T) {
	vm := NewVM(mustParse(t, "globals [tone]\nto go\nend\n"), nil)
	vm.World.SetGlobal("tone", Num(65))
	if _, err := vm.ExecuteLine("let tmp tone\nset tone 60\nset tone tmp"); err != nil {
		t.Fatal(err)
	}
	got, _ := vm.World.Global("tone")
	if got.Format(false) != "65" {
		t.Fatalf("tone %s", got.Format(false))
	}
	if _, err := vm.ExecuteLine("let x 1\nlet x 2"); err == nil || !strings.Contains(err.Error(), "already a local variable") {
		t.Fatalf("second let: %v", err)
	}
}
