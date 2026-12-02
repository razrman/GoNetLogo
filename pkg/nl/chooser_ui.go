package nl

import (
	"fmt"
	"strings"
)

// ChooserList is one chooser's options, as set by set-chooser-items.
// Current is the selected row. The session copies this onto the widget
// when it publishes a frame, which is how a model fills a dropdown.
type ChooserList struct {
	Items   []string
	Current int
}

func (vm *VM) setChooserItems(name string, list Value) error {
	name = strings.ToLower(strings.TrimSpace(name))
	if name == "" {
		return fmt.Errorf("set-chooser-items expected a chooser name")
	}
	if list.K != KindList {
		return fmt.Errorf("set-chooser-items expected a list of names, got %s", list.TypeName())
	}
	items := make([]string, 0, len(list.L))
	for _, v := range list.L {
		if v.K != KindString {
			return fmt.Errorf("set-chooser-items expected a list of names, got %s", v.TypeName())
		}
		text := strings.TrimSpace(v.S)
		if text != "" {
			items = append(items, text)
		}
	}
	if len(items) == 0 {
		items = []string{"(none)"}
	}
	if vm.World == nil || vm.World.globals == nil {
		return fmt.Errorf("set-chooser-items found no world")
	}
	if _, ok := vm.World.globals[name]; !ok {
		return fmt.Errorf("set-chooser-items: there is no chooser named %s", name)
	}
	cur := 0
	if g, ok := vm.World.globals[name]; ok && g.K == KindString {
		for i, item := range items {
			if strings.EqualFold(item, g.S) {
				cur = i
				break
			}
		}
	}
	if vm.choosers == nil {
		vm.choosers = map[string]ChooserList{}
	}
	vm.choosers[name] = ChooserList{Items: items, Current: cur}
	// The world lock is already held by the running command.
	vm.World.globals[name] = Str(items[cur])
	return nil
}

func (vm *VM) onChooser(variable, proc string) error {
	variable = strings.ToLower(strings.TrimSpace(variable))
	proc = strings.ToLower(strings.TrimSpace(proc))
	if variable == "" || proc == "" {
		return fmt.Errorf("on-chooser expected a chooser name and a procedure")
	}
	if vm.Prog == nil || vm.Prog.Proc(proc) == nil || vm.Prog.Proc(proc).IsReporter {
		return fmt.Errorf("on-chooser: nothing named %s has been defined", proc)
	}
	if vm.chooserHooks == nil {
		vm.chooserHooks = map[string]string{}
	}
	vm.chooserHooks[variable] = proc
	return nil
}

// ChooserHook is the command to run after the UI changes this chooser.
// The caller holds the world lock.
func (vm *VM) ChooserHook(variable string) (string, bool) {
	if vm == nil || vm.chooserHooks == nil {
		return "", false
	}
	proc, ok := vm.chooserHooks[strings.ToLower(variable)]
	return proc, ok && proc != ""
}

// ChooserOverlays is a copy of every list set by set-chooser-items.
// The caller holds the world lock.
func (vm *VM) ChooserOverlays() map[string]ChooserList {
	if vm == nil || len(vm.choosers) == 0 {
		return nil
	}
	out := make(map[string]ChooserList, len(vm.choosers))
	for name, list := range vm.choosers {
		out[name] = ChooserList{Items: append([]string(nil), list.Items...), Current: list.Current}
	}
	return out
}

// NoteChooserPick records the row the UI selected, so the next frame
// does not put back the previous row. The caller holds the world lock.
func (vm *VM) NoteChooserPick(variable string, current int) {
	if vm == nil || vm.choosers == nil {
		return
	}
	name := strings.ToLower(variable)
	list, ok := vm.choosers[name]
	if !ok || current < 0 || current >= len(list.Items) {
		return
	}
	list.Current = current
	vm.choosers[name] = list
}
