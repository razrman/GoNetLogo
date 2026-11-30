package nl

import (
	"fmt"
	"sync"
)

// InspectRef is one turtle or patch the inspector is showing.
// Kind is "turtle" or "patch". Who is the turtle id. PX, PY, and PZ
// are the patch coordinates.
type InspectRef struct {
	Kind       string
	Who        int
	PX, PY, PZ int
}

type inspected struct {
	mu    sync.Mutex
	order []InspectRef
}

func newInspected() *inspected { return &inspected{} }

// InspectedVar is one name and its current text in the inspector.
type InspectedVar struct {
	Name  string
	Value string
}

// InspectedAgent is a snapshot of one open inspector.
type InspectedAgent struct {
	Ref       InspectRef
	Title     string
	Dead      bool
	Variables []InspectedVar
}

func (vm *VM) inspect(v Value) error {
	ref, err := vm.inspectRef(v)
	if err != nil {
		return err
	}
	vm.watch(ref)
	return nil
}

func (vm *VM) stopInspecting(v Value) error {
	ref, err := vm.inspectRef(v)
	if err != nil {
		return err
	}
	if vm.inspected == nil || !vm.inspected.remove(ref) {
		return fmt.Errorf("that agent is not being inspected")
	}
	return nil
}

func (vm *VM) stopInspectingDead() {
	if vm == nil || vm.inspected == nil || vm.World == nil {
		return
	}
	vm.inspected.mu.Lock()
	defer vm.inspected.mu.Unlock()
	kept := make([]InspectRef, 0, len(vm.inspected.order))
	for _, ref := range vm.inspected.order {
		if vm.inspectDeadLocked(ref) {
			continue
		}
		kept = append(kept, ref)
	}
	vm.inspected.order = kept
}

// Watch opens the inspector on one agent. A later inspect replaces it.
func (vm *VM) Watch(ref InspectRef) {
	vm.watch(ref)
}

// Unwatch closes one inspector. Missing agents are ignored.
func (vm *VM) Unwatch(ref InspectRef) {
	if vm == nil || vm.inspected == nil {
		return
	}
	vm.inspected.remove(ref)
}

func (vm *VM) watch(ref InspectRef) {
	if vm == nil || vm.inspected == nil {
		return
	}
	vm.inspected.add(ref)
}

// InspectionReport is the open inspectors. The caller must not hold the
// world lock; this method takes it to read agent variables.
func (vm *VM) InspectionReport() []InspectedAgent {
	if vm == nil || vm.World == nil {
		return []InspectedAgent{}
	}
	vm.World.mu.Lock()
	defer vm.World.mu.Unlock()
	return vm.InspectionReportLocked()
}

// InspectionReportLocked reads agents. The caller holds the world lock.
func (vm *VM) InspectionReportLocked() []InspectedAgent {
	if vm == nil || vm.inspected == nil {
		return []InspectedAgent{}
	}
	vm.inspected.mu.Lock()
	order := append([]InspectRef(nil), vm.inspected.order...)
	vm.inspected.mu.Unlock()
	out := make([]InspectedAgent, 0, len(order))
	for _, ref := range order {
		out = append(out, vm.snapshotInspectLocked(ref))
	}
	return out
}

// add keeps a single inspector. A click or another inspect replaces it.
func (list *inspected) add(ref InspectRef) {
	list.mu.Lock()
	defer list.mu.Unlock()
	if len(list.order) == 1 && inspectSame(list.order[0], ref) {
		return
	}
	list.order = []InspectRef{ref}
}

func (list *inspected) remove(ref InspectRef) bool {
	list.mu.Lock()
	defer list.mu.Unlock()
	for i, have := range list.order {
		if !inspectSame(have, ref) {
			continue
		}
		list.order = append(list.order[:i], list.order[i+1:]...)
		return true
	}
	return false
}

func inspectSame(a, b InspectRef) bool {
	if a.Kind != b.Kind {
		return false
	}
	if a.Kind == "turtle" {
		return a.Who == b.Who
	}
	return a.PX == b.PX && a.PY == b.PY && a.PZ == b.PZ
}

func (vm *VM) inspectRef(v Value) (InspectRef, error) {
	switch v.K {
	case KindAgent:
		switch a := v.A.(type) {
		case *Turtle:
			if a == nil || a.dead {
				return InspectRef{}, fmt.Errorf("that turtle is dead")
			}
			return InspectRef{Kind: "turtle", Who: a.Who}, nil
		case *Patch:
			if a == nil {
				return InspectRef{}, fmt.Errorf("inspect expected a turtle or patch")
			}
			return InspectRef{Kind: "patch", PX: a.PX, PY: a.PY, PZ: a.PZ}, nil
		default:
			return InspectRef{}, fmt.Errorf("inspect expected a turtle or patch, got %s", v.TypeName())
		}
	case KindNobody:
		return InspectRef{}, fmt.Errorf("inspect expected a turtle or patch, got nobody")
	default:
		return InspectRef{}, fmt.Errorf("inspect expected a turtle or patch, got %s", v.TypeName())
	}
}

func (vm *VM) inspectDeadLocked(ref InspectRef) bool {
	if ref.Kind == "turtle" {
		t := vm.World.turtles[ref.Who]
		return t == nil || t.dead
	}
	return vm.World.PatchAtPcor3(ref.PX, ref.PY, ref.PZ) == nil
}

func (vm *VM) snapshotInspectLocked(ref InspectRef) InspectedAgent {
	agent := InspectedAgent{Ref: ref, Variables: []InspectedVar{}}
	if ref.Kind == "turtle" {
		agent.Title = fmt.Sprintf("turtle %d", ref.Who)
		t := vm.World.turtles[ref.Who]
		if t == nil || t.dead {
			agent.Dead = true
			return agent
		}
		agent.Variables = vm.turtleInspectVars(t)
		return agent
	}
	agent.Title = patchTitle(vm.World, ref.PX, ref.PY, ref.PZ)
	p := vm.World.PatchAtPcor3(ref.PX, ref.PY, ref.PZ)
	if p == nil {
		agent.Dead = true
		return agent
	}
	agent.Variables = vm.patchInspectVars(p)
	return agent
}

func patchTitle(w *World, px, py, pz int) string {
	if w != nil && w.Is3D() {
		return fmt.Sprintf("patch %d %d %d", px, py, pz)
	}
	return fmt.Sprintf("patch %d %d", px, py)
}

func (vm *VM) turtleInspectVars(t *Turtle) []InspectedVar {
	names := []string{"who", "color", "heading", "xcor", "ycor"}
	if vm.World.Is3D() {
		names = append(names, "zcor", "pitch", "roll")
	}
	names = append(names, "shape", "label", "label-color", "breed", "hidden?", "size", "pen-size", "pen-mode")
	seen := map[string]bool{}
	for _, name := range names {
		seen[name] = true
	}
	for _, name := range vm.World.turtlesOwn {
		if !seen[name] {
			names = append(names, name)
			seen[name] = true
		}
	}
	if t.Breed != "" {
		for _, name := range vm.World.breedOwn[t.Breed] {
			if !seen[name] {
				names = append(names, name)
				seen[name] = true
			}
		}
	}
	out := make([]InspectedVar, 0, len(names))
	for _, name := range names {
		if name == "breed" {
			breed := t.Breed
			if breed == "" {
				breed = "turtles"
			}
			out = append(out, InspectedVar{Name: name, Value: breed})
			continue
		}
		v, ok, err := vm.getTurtleVar(t, name)
		if err != nil || !ok {
			continue
		}
		out = append(out, InspectedVar{Name: name, Value: v.Format(false)})
	}
	return out
}

func (vm *VM) patchInspectVars(p *Patch) []InspectedVar {
	names := []string{"pxcor", "pycor"}
	if vm.World.Is3D() {
		names = append(names, "pzcor")
	}
	names = append(names, "pcolor", "plabel", "plabel-color")
	seen := map[string]bool{}
	for _, name := range names {
		seen[name] = true
	}
	for _, name := range vm.World.patchesOwn {
		if !seen[name] {
			names = append(names, name)
			seen[name] = true
		}
	}
	out := make([]InspectedVar, 0, len(names))
	for _, name := range names {
		v, ok, err := vm.getPatchVar(p, name)
		if err != nil || !ok {
			continue
		}
		out = append(out, InspectedVar{Name: name, Value: v.Format(false)})
	}
	return out
}
