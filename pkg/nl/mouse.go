package nl

import "sync/atomic"

// mouseSample is one view-pointer update. Reporters load the pointer and
// read that sample, so mouse-down?, mouse-inside?, and the coordinates
// never come from two different updates.
type mouseSample struct {
	down   bool
	inside bool
	x, y   float64
}

// mouseState is the view pointer. The GraphQL handler writes it and the
// mouse reporters read it. Neither takes the world lock, so a forever
// button sees the pointer while it is still inside go.
type mouseState struct {
	cur atomic.Pointer[mouseSample]
}

func newMouse() *mouseState {
	m := &mouseState{}
	m.cur.Store(&mouseSample{})
	return m
}

// SetMouse records the pointer as one sample. x and y are world coordinates.
func (vm *VM) SetMouse(down, inside bool, x, y float64) {
	if vm == nil || vm.mouse == nil {
		return
	}
	vm.mouse.cur.Store(&mouseSample{down: down, inside: inside, x: x, y: y})
}

func (vm *VM) mouseSample() *mouseSample {
	if vm == nil || vm.mouse == nil {
		return nil
	}
	return vm.mouse.cur.Load()
}

func (vm *VM) mouseDown() bool {
	s := vm.mouseSample()
	return s != nil && s.down
}

func (vm *VM) mouseInside() bool {
	s := vm.mouseSample()
	return s != nil && s.inside
}

func (vm *VM) mouseX() float64 {
	s := vm.mouseSample()
	if s == nil {
		return 0
	}
	return s.x
}

func (vm *VM) mouseY() float64 {
	s := vm.mouseSample()
	if s == nil {
		return 0
	}
	return s.y
}
