package nl

import (
	"math"
	"sync/atomic"
)

// mouseState is the view pointer. The GraphQL handler writes it and the
// mouse reporters read it. Neither takes the world lock, so a forever
// button sees the pointer while it is still inside go.
type mouseState struct {
	down   atomic.Bool
	inside atomic.Bool
	x      atomic.Uint64
	y      atomic.Uint64
}

func newMouse() *mouseState { return &mouseState{} }

// SetMouse records the pointer. x and y are world coordinates.
func (vm *VM) SetMouse(down, inside bool, x, y float64) {
	if vm == nil || vm.mouse == nil {
		return
	}
	vm.mouse.down.Store(down)
	vm.mouse.inside.Store(inside)
	vm.mouse.x.Store(math.Float64bits(x))
	vm.mouse.y.Store(math.Float64bits(y))
}

func (vm *VM) mouseDown() bool {
	return vm != nil && vm.mouse != nil && vm.mouse.down.Load()
}

func (vm *VM) mouseInside() bool {
	return vm != nil && vm.mouse != nil && vm.mouse.inside.Load()
}

func (vm *VM) mouseX() float64 {
	if vm == nil || vm.mouse == nil {
		return 0
	}
	return math.Float64frombits(vm.mouse.x.Load())
}

func (vm *VM) mouseY() float64 {
	if vm == nil || vm.mouse == nil {
		return 0
	}
	return math.Float64frombits(vm.mouse.y.Load())
}
