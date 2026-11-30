package nl

import "testing"

// GasLab With Sound keeps single-particle-speed? on. go then plays
// 80 - 120 / three-speed, which is not an integer, before tick-advance.
func TestGasLabWithSoundAdvances(t *testing.T) {
	m := loadModel(t, "library/Code Examples/Extensions Examples/sound/GasLab With Sound.nlogox")
	vm, err := m.NewVM(1)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := vm.Call("setup"); err != nil {
		t.Fatalf("setup: %v", err)
	}
	delta, ok := vm.World.Global("tick-delta")
	if !ok || delta.N <= 0 {
		t.Fatalf("tick-delta after setup: %+v ok=%v", delta, ok)
	}
	on, ok := vm.World.Global("single-particle-speed?")
	if !ok || !on.B {
		t.Fatalf("single-particle-speed? %+v", on)
	}
	before := turtleSpots(vm)
	for i := 0; i < 4; i++ {
		stopped, err := vm.Call("go")
		if err != nil {
			t.Fatalf("go %d: %v", i, err)
		}
		if stopped {
			t.Fatalf("go %d stopped", i)
		}
	}
	ticks, err := vm.World.Ticks()
	if err != nil || ticks <= 0 {
		t.Fatalf("ticks %v err %v", ticks, err)
	}
	if !moved(before, turtleSpots(vm)) {
		t.Fatal("particles did not move")
	}
}

func turtleSpots(vm *VM) map[int][2]float64 {
	out := map[int][2]float64{}
	for _, a := range vm.World.Turtles().Alive() {
		t := a.(*Turtle)
		out[t.Who] = [2]float64{t.X, t.Y}
	}
	return out
}

func moved(before, after map[int][2]float64) bool {
	for who, p := range before {
		q, ok := after[who]
		if ok && (q[0] != p[0] || q[1] != p[1]) {
			return true
		}
	}
	return false
}
