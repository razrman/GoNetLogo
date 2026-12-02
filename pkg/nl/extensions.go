package nl

import (
	"fmt"
	"strings"

	"gonetlogo/pkg/nl/ext"
	_ "gonetlogo/pkg/nl/ext/array"
	_ "gonetlogo/pkg/nl/ext/bitmap"
	_ "gonetlogo/pkg/nl/ext/import-a"
	_ "gonetlogo/pkg/nl/ext/midi"
	_ "gonetlogo/pkg/nl/ext/resource"
	_ "gonetlogo/pkg/nl/ext/sound"
	_ "gonetlogo/pkg/nl/ext/table"
)

// Extensions are loaded from the extensions declaration. A primitive is
// visible only after its extension is declared, the same rule NetLogo uses.
// table, array, bitmap, midi, and sound come from the registry in pkg/nl/ext.
// palette and sr stay in this package.

func knownExtension(name string) bool {
	if ext.Known(name) {
		return true
	}
	return name == "palette" || name == "sr"
}

func splitColon(name string) (string, string, bool) {
	i := strings.IndexByte(name, ':')
	if i <= 0 || i >= len(name)-1 {
		return "", "", false
	}
	return name[:i], name[i+1:], true
}

func (p *Program) hasExtension(name string) bool {
	if p == nil {
		return false
	}
	for _, e := range p.Extensions {
		if e == name {
			return true
		}
	}
	return false
}

func (p *parser) installExtensions() error {
	if p.prog == nil {
		return nil
	}
	seen := map[string]bool{}
	for _, name := range p.prog.Extensions {
		if seen[name] {
			continue
		}
		seen[name] = true
		if e, ok := ext.Get(name); ok {
			p.installRegistered(e)
			continue
		}
		switch name {
		case "palette":
			p.installPalette()
		case "sr":
			p.installSR()
		default:
			return fmt.Errorf("unknown extension %s", name)
		}
	}
	return nil
}

func (p *parser) installRegistered(e ext.Extension) {
	cmds := map[string]primSpec{}
	reps := map[string]primSpec{}
	for _, pr := range e.Prims {
		full := e.Name + ":" + pr.Name
		spec := primSpec{argc: pr.Argc}
		if pr.Kind == ext.Reporter {
			spec.prec = precNormal
		}
		if pr.RepTask && pr.Argc > 0 {
			spec.goals = make([]goal, pr.Argc)
			spec.goals[pr.Argc-1] = goalRepTask
		}
		if pr.Kind == ext.Command {
			cmds[full] = spec
		} else if pr.Argc > 0 {
			reps[full] = spec
		}
	}
	if len(cmds) > 0 {
		p.addCommands(cmds)
	}
	if len(reps) > 0 {
		p.addReporters(reps)
	}
}

// extUseError reports a compile error for a name:prim that is not usable
// here. A nil error means the caller should keep its ordinary "nothing
// named" message, which is how a reporter used as a command still fails.
func (p *parser) extUseError(t Token, asCommand bool) error {
	extName, prim, ok := splitColon(t.Lit)
	if !ok {
		return nil
	}
	if !knownExtension(extName) {
		return p.errf(t, "unknown extension %s", extName)
	}
	declared := p.prog != nil && p.prog.hasExtension(extName)
	if !declared {
		return p.errf(t, "%s requires the %s extension", strings.ToUpper(t.Text), extName)
	}
	pr, found := ext.Lookup(extName, prim)
	if !found {
		if extName == "palette" || extName == "sr" {
			return nil
		}
		return p.errf(t, "unknown primitive %s", t.Lit)
	}
	if asCommand {
		// A reporter used as a command keeps the ordinary missing-name
		// error. A real command was already accepted by lookupCmd.
		return nil
	}
	if pr.Kind == ext.Command {
		return p.errf(t, "%s is a command", strings.ToUpper(t.Text))
	}
	return nil
}

func (p *parser) addReporters(m map[string]primSpec) {
	if p.extraRep == nil {
		p.extraRep = map[string]primSpec{}
	}
	for name, spec := range m {
		p.extraRep[name] = spec
	}
}

func (p *parser) addCommands(m map[string]primSpec) {
	if p.extraCmd == nil {
		p.extraCmd = map[string]primSpec{}
	}
	for name, spec := range m {
		p.extraCmd[name] = spec
	}
}

func (p *parser) addInfix(m map[string]infixSpec) {
	if p.extraInfix == nil {
		p.extraInfix = map[string]infixSpec{}
	}
	for name, spec := range m {
		p.extraInfix[name] = spec
	}
}

func isExtZeroArg(prog *Program, name string) bool {
	if prog == nil {
		return false
	}
	if prog.hasExtension("palette") && paletteZero[name] {
		return true
	}
	if prog.hasExtension("sr") && srZero[name] {
		return true
	}
	extName, prim, ok := splitColon(name)
	if !ok || !prog.hasExtension(extName) {
		return false
	}
	pr, ok := ext.Lookup(extName, prim)
	return ok && pr.Kind == ext.Reporter && pr.Argc == 0
}

func isExtCommand(prog *Program, name string) bool {
	if prog == nil {
		return false
	}
	if prog.hasExtension("palette") {
		if _, ok := paletteCommands[name]; ok {
			return true
		}
	}
	if prog.hasExtension("sr") {
		if _, ok := srCommands[name]; ok {
			return true
		}
	}
	extName, prim, ok := splitColon(name)
	if !ok || !prog.hasExtension(extName) {
		return false
	}
	pr, found := ext.Lookup(extName, prim)
	return found && pr.Kind == ext.Command
}

func (vm *VM) callRegistered(name string, args []Value) (any, bool, error) {
	extName, prim, ok := splitColon(name)
	if !ok {
		return nil, false, nil
	}
	pr, ok := ext.Lookup(extName, prim)
	if !ok {
		return nil, false, nil
	}
	if vm.Prog == nil || !vm.Prog.hasExtension(extName) {
		return nil, true, fmt.Errorf("%s requires the %s extension", strings.ToUpper(name), extName)
	}
	in := make([]any, len(args))
	for i := range args {
		in[i] = args[i]
	}
	out, err := pr.Run(vm.extCtx(), in)
	return out, true, err
}

func extValue(name string, out any, err error) (Value, error) {
	if err != nil {
		return Value{}, err
	}
	v, ok := out.(Value)
	if !ok {
		return Value{}, fmt.Errorf("%s did not report a value", name)
	}
	return v, nil
}

func (vm *VM) extCommand(name string, args []Value, pos Pos) (error, bool) {
	switch {
	case len(name) >= 8 && name[:8] == "palette:":
		return vm.paletteCommand(name, args, pos)
	case len(name) >= 3 && name[:3] == "sr:":
		return vm.srCommand(name, args, pos)
	}
	if _, ok, err := vm.callRegistered(name, args); ok {
		return err, true
	}
	return nil, false
}

func (vm *VM) extReporter(name string, args []Value, pos Pos) (Value, bool, error) {
	switch {
	case len(name) >= 8 && name[:8] == "palette:":
		v, err := vm.paletteReporter(name, args, pos)
		return v, true, err
	case len(name) >= 3 && name[:3] == "sr:":
		v, err := vm.srReporter(name, args, pos)
		return v, true, err
	}
	out, ok, err := vm.callRegistered(name, args)
	if !ok {
		return Value{}, false, nil
	}
	v, err := extValue(name, out, err)
	return v, true, err
}

func (vm *VM) extZero(name string, pos Pos) (Value, bool, error) {
	if paletteZero[name] && vm.Prog != nil && vm.Prog.hasExtension("palette") {
		v, err := vm.paletteZero(name, pos)
		return v, true, err
	}
	if srZero[name] && vm.Prog != nil && vm.Prog.hasExtension("sr") {
		v, err := vm.srZero(name, pos)
		return v, true, err
	}
	out, ok, err := vm.callRegistered(name, nil)
	if !ok {
		return Value{}, false, nil
	}
	v, err := extValue(name, out, err)
	return v, true, err
}
