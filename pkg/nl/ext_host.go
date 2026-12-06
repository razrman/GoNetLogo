package nl

import (
	"fmt"
	"image/color"
	"math"
	"os"

	"gonetlogo/pkg/nl/ext"
)

// extHost is the language seen by a Go extension package.
type extHost struct {
	vm *VM
}

func (vm *VM) extCtx() ext.Context {
	return &extHost{vm: vm}
}

func (h *extHost) TypeName(v any) string {
	val, ok := v.(Value)
	if !ok {
		return "a value"
	}
	return val.TypeName()
}

func (h *extHost) Dump(v any) string {
	val, ok := v.(Value)
	if !ok {
		return "?"
	}
	return val.Format(true)
}

func (h *extHost) Equals(a, b any) bool {
	av, aok := a.(Value)
	bv, bok := b.(Value)
	if !aok || !bok {
		return false
	}
	return av.Equals(bv)
}

func (h *extHost) Number(n float64) any { return Num(n) }
func (h *extHost) Bool(b bool) any      { return Bool(b) }
func (h *extHost) String(s string) any  { return Str(s) }
func (h *extHost) Nobody() any          { return Nobody() }

func (h *extHost) List(items []any) any {
	xs := make([]Value, len(items))
	for i, item := range items {
		xs[i] = item.(Value)
	}
	return List(xs...)
}

func (h *extHost) Wrap(kind string, obj any) any {
	return Value{K: KindExtension, ExtName: kind, Ext: obj}
}

func (h *extHost) AsNumber(v any) (float64, bool) {
	val, ok := v.(Value)
	if !ok || val.K != KindNum {
		return 0, false
	}
	return val.N, true
}

func (h *extHost) AsInt(v any) (int, bool) {
	n, ok := h.AsNumber(v)
	if !ok || math.IsNaN(n) || math.IsInf(n, 0) || n != math.Trunc(n) {
		return 0, false
	}
	if n < math.MinInt || n > math.MaxInt {
		return 0, false
	}
	return int(n), true
}

func (h *extHost) AsString(v any) (string, bool) {
	val, ok := v.(Value)
	if !ok || val.K != KindString {
		return "", false
	}
	return val.S, true
}

func (h *extHost) AsBool(v any) (bool, bool) {
	val, ok := v.(Value)
	if !ok || val.K != KindBool {
		return false, false
	}
	return val.B, true
}

func (h *extHost) AsList(v any) ([]any, bool) {
	val, ok := v.(Value)
	if !ok || val.K != KindList {
		return nil, false
	}
	out := make([]any, len(val.L))
	for i := range val.L {
		out[i] = val.L[i]
	}
	return out, true
}

func (h *extHost) IsAgentset(v any) bool {
	val, ok := v.(Value)
	return ok && val.K == KindAgentset && val.Set != nil
}

func (h *extHost) IsNobody(v any) bool {
	val, ok := v.(Value)
	return ok && val.K == KindNobody
}

func (h *extHost) Unwrap(v any, kind string) (any, bool) {
	val, ok := v.(Value)
	if !ok || val.K != KindExtension || val.ExtName != kind || val.Ext == nil {
		return nil, false
	}
	return val.Ext, true
}

func (h *extHost) ValidKey(v any) bool {
	val, ok := v.(Value)
	if !ok {
		return false
	}
	return validTableKey(val)
}

func validTableKey(v Value) bool {
	switch v.K {
	case KindNum, KindString, KindBool:
		return true
	case KindList:
		for _, e := range v.L {
			if !validTableKey(e) {
				return false
			}
		}
		return true
	default:
		return false
	}
}

func (h *extHost) Agents(set any) []any {
	val, ok := set.(Value)
	if !ok || val.K != KindAgentset || val.Set == nil {
		return nil
	}
	live := val.Set.Alive()
	out := make([]any, len(live))
	for i, a := range live {
		out[i] = a
	}
	return out
}

func (h *extHost) AgentsetLike(sample any, agents []any) any {
	kind := KindTurtle
	breed := ""
	if val, ok := sample.(Value); ok && val.K == KindAgentset && val.Set != nil {
		kind = val.Set.Kind
		breed = val.Set.Breed
	}
	ags := make([]Agent, len(agents))
	for i, a := range agents {
		ags[i] = a.(Agent)
	}
	return SetVal(&AgentSet{Kind: kind, Breed: breed, Agents: ags})
}

func (h *extHost) RunReporter(task any, self any, args []any) (any, error) {
	v, ok := task.(Value)
	if !ok || v.K != KindTask || v.Task == nil || v.Task.IsCommand {
		return nil, fmt.Errorf("expected a reporter")
	}
	in := make([]Value, len(args))
	for i := range args {
		in[i] = args[i].(Value)
	}
	if len(in) == 0 && self != nil && len(v.Task.Params) == 1 && v.Task.Params[0] != "?" {
		in = []Value{AgentVal(self.(Agent))}
	}
	run := func() Value {
		return h.vm.callTaskRep(v.Task, in, Pos{})
	}
	if self != nil {
		return h.vm.withAgent(self.(Agent), run), nil
	}
	return run(), nil
}

func (h *extHost) ReadFile(path string) ([]byte, error) {
	if h.vm == nil {
		return nil, fmt.Errorf("file i/o is not available")
	}
	full := h.vm.resolvePath(path)
	b, err := os.ReadFile(full)
	if err != nil {
		return nil, fmt.Errorf("cannot read %q: %s", path, err.Error())
	}
	return b, nil
}

func (h *extHost) WriteFile(path string, data []byte) error {
	if h.vm == nil {
		return fmt.Errorf("file i/o is not available")
	}
	full := h.vm.resolvePath(path)
	if err := os.WriteFile(full, data, 0o644); err != nil {
		return fmt.Errorf("cannot write %q: %s", path, err.Error())
	}
	return nil
}

func (h *extHost) WorldBounds() (int, int, int, int) {
	w := h.vm.World
	return w.MinPxcor, w.MaxPxcor, w.MinPycor, w.MaxPycor
}

func (h *extHost) SetPatchColor(px, py, r, g, b int, netLogo bool) {
	w := h.vm.World
	var p *Patch
	if w.threeD {
		p = w.GetPatch3(px, py, w.MaxPzcor)
	} else {
		p = w.GetPatch(px, py)
	}
	if p == nil {
		return
	}
	if netLogo {
		p.PColor = ApproximateRGB(clampByte(r), clampByte(g), clampByte(b))
		p.HasRGB = false
		return
	}
	p.RGB = color.RGBA{R: uint8(clampByte(r)), G: uint8(clampByte(g)), B: uint8(clampByte(b)), A: 255}
	p.HasRGB = true
}

func (h *extHost) BlitDrawing(w, ht int, rgba []byte, x, y int) error {
	if h.vm == nil || h.vm.World == nil {
		return fmt.Errorf("bitmap:copy-to-drawing found no world")
	}
	return h.vm.World.blitInk(w, ht, rgba, x, y)
}

func (h *extHost) RenderView() (int, int, []byte, error) {
	if h.vm == nil || h.vm.World == nil {
		return 0, 0, nil, fmt.Errorf("no world")
	}
	img := h.vm.World.renderForBitmap(patchPixels(h.vm.World.PatchSize))
	if img == nil {
		return 0, 0, nil, fmt.Errorf("no view")
	}
	b := img.Bounds()
	w, ht := b.Dx(), b.Dy()
	out := make([]byte, w*ht*4)
	for y := 0; y < ht; y++ {
		copy(out[y*w*4:(y+1)*w*4], img.Pix[y*img.Stride:y*img.Stride+w*4])
	}
	return w, ht, out, nil
}

func (h *extHost) PatchSize() float64 {
	if h.vm == nil || h.vm.World == nil {
		return 0
	}
	return h.vm.World.PatchSize
}

func (h *extHost) Resource(name string) (string, bool) {
	if h.vm == nil {
		return "", false
	}
	return h.vm.resource(name)
}

func (h *extHost) ResourceNames() []string {
	if h.vm == nil {
		return nil
	}
	return h.vm.resourceNames()
}

func (h *extHost) ImportWorld(text string) error {
	if h.vm == nil || h.vm.World == nil {
		return fmt.Errorf("import-a:world found no world")
	}
	return h.vm.importWorld(text)
}

func (h *extHost) EmitSound(kind string, instrument, note, velocity, drum int, duration, delay float64) {
	h.EmitPerformance(kind, instrument, note, velocity, drum, 0, duration, delay, 0, 0, 1)
}

func (h *extHost) EmitPerformance(kind string, instrument, note, velocity, drum, channel int, duration, delay, detune, mod, gain float64) {
	if h.vm == nil {
		return
	}
	if channel < 0 {
		channel = 0
	}
	if channel > 15 {
		channel = 15
	}
	h.vm.recordSound(SoundEvent{
		Kind:       kind,
		Instrument: instrument,
		Note:       note,
		Velocity:   velocity,
		Drum:       drum,
		Duration:   duration,
		Delay:      delay,
		Channel:    channel,
		Detune:     detune,
		Mod:        mod,
		Gain:       gain,
	})
}
