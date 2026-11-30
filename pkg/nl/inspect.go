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
	focus int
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
	Focused   bool
	Variables []InspectedVar
}

func (vm *VM) inspect(v Value) error {
	ref, err := vm.inspectRef(v)
	if err != nil {
		return err
	}
	vm.Watch(ref)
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
	var focus InspectRef
	haveFocus := vm.inspected.focus >= 0 && vm.inspected.focus < len(vm.inspected.order)
	if haveFocus {
		focus = vm.inspected.order[vm.inspected.focus]
	}
	kept := make([]InspectRef, 0, len(vm.inspected.order))
	for _, ref := range vm.inspected.order {
		if vm.inspectDeadLocked(ref) {
			continue
		}
		kept = append(kept, ref)
	}
	vm.inspected.order = kept
	vm.inspected.focus = len(kept) - 1
	if haveFocus {
		if i := inspectIndex(kept, focus); i >= 0 {
			vm.inspected.focus = i
		}
	}
	if vm.inspected.focus < 0 {
		vm.inspected.focus = 0
	}
}

// Watch opens the inspector on one agent. A later inspect replaces the
// focused popup. An agent that is already open is focused instead.
func (vm *VM) Watch(ref InspectRef) {
	vm.openInspect(ref, false)
}

// WatchSeparate opens another inspector. A right-click uses this so the
// popup already on screen stays put. An agent that is already open is
// focused instead of copied.
func (vm *VM) WatchSeparate(ref InspectRef) {
	vm.openInspect(ref, true)
}

// Unwatch closes one inspector. Missing agents are ignored.
func (vm *VM) Unwatch(ref InspectRef) {
	if vm == nil || vm.inspected == nil {
		return
	}
	vm.inspected.remove(ref)
}

func (vm *VM) openInspect(ref InspectRef, separate bool) {
	if vm == nil || vm.inspected == nil {
		return
	}
	vm.inspected.open(ref, separate)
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
	focus := vm.inspected.focus
	vm.inspected.mu.Unlock()
	out := make([]InspectedAgent, 0, len(order))
	for i, ref := range order {
		agent := vm.snapshotInspectLocked(ref)
		agent.Focused = i == focus
		out = append(out, agent)
	}
	return out
}

// open keeps one popup per agent. separate appends a popup. Otherwise the
// focused popup changes agent. An agent that is already open is focused.
func (list *inspected) open(ref InspectRef, separate bool) {
	list.mu.Lock()
	defer list.mu.Unlock()
	if i := inspectIndex(list.order, ref); i >= 0 {
		list.focus = i
		return
	}
	if separate || len(list.order) == 0 {
		list.order = append(list.order, ref)
		list.focus = len(list.order) - 1
		return
	}
	if list.focus < 0 || list.focus >= len(list.order) {
		list.focus = len(list.order) - 1
	}
	list.order[list.focus] = ref
}

func (list *inspected) remove(ref InspectRef) bool {
	list.mu.Lock()
	defer list.mu.Unlock()
	i := inspectIndex(list.order, ref)
	if i < 0 {
		return false
	}
	list.order = append(list.order[:i], list.order[i+1:]...)
	switch {
	case len(list.order) == 0:
		list.focus = 0
	case i < list.focus:
		list.focus--
	case list.focus >= len(list.order):
		list.focus = len(list.order) - 1
	}
	return true
}

func inspectIndex(order []InspectRef, ref InspectRef) int {
	for i, have := range order {
		if inspectSame(have, ref) {
			return i
		}
	}
	return -1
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
