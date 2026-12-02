package nl

import (
	"strings"
	"testing"
	"time"
)

func TestLayoutCircleShufflesAgentset(t *testing.T) {
	moved := 0
	for seed := int64(1); seed <= 40; seed++ {
		vm := newTestVM(t, `
to place
  create-turtles 8
  layout-circle turtles 5
end
to place-sorted
  create-turtles 8
  layout-circle (sort turtles) 5
end
`, -10, 10, false, seed)
		mustCall(t, vm, "place")
		if strings.TrimSpace(mustEval(t, vm, "[heading] of turtle 0")) != "0" {
			moved++
		}
	}
	if moved == 0 {
		t.Fatal("layout-circle turtles kept who order for every seed")
	}
	vm := newTestVM(t, `
to place-sorted
  create-turtles 8
  layout-circle (sort turtles) 5
end
`, -10, 10, false, 1)
	mustCall(t, vm, "place-sorted")
	if got := strings.TrimSpace(mustEval(t, vm, "[heading] of turtle 0")); got != "0" {
		t.Fatalf("layout-circle of a sorted list put turtle 0 at heading %s", got)
	}
}

// Planarity builds a crossing-free graph and then scrambles it with
// layout-circle until some edges cross. A stable who-order circle never
// changes, so that loop does not end for some seeds.
func TestPlanaritySetupFinishes(t *testing.T) {
	model := loadModel(t, "library/Sample Models/Games/Planarity.nlogox")
	for seed := int64(1); seed <= 40; seed++ {
		vm, err := model.NewVM(seed)
		if err != nil {
			t.Fatal(err)
		}
		done := make(chan error, 1)
		go func() {
			_, callErr := vm.Call("setup")
			done <- callErr
		}()
		select {
		case err := <-done:
			if err != nil {
				t.Fatalf("seed %d: %v", seed, err)
			}
		case <-time.After(2 * time.Second):
			vm.RequestHalt()
			select {
			case <-done:
			case <-time.After(time.Second):
			}
			t.Fatalf("seed %d: setup did not finish within 2s", seed)
		}
	}
}
