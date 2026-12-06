package nl

import (
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"gonetlogo/pkg/nl/ext/bitmap"
	"gonetlogo/pkg/nl/ext/sound"
)

func TestExtensionCompileErrors(t *testing.T) {
	_, err := Parse("extensions [ nope ]\nto go\nend\n")
	if err == nil || !strings.Contains(err.Error(), "unknown extension nope") {
		t.Fatalf("unknown extension: %v", err)
	}
	_, err = Parse("extensions [ table ]\nto go\n  table:nope\nend\n")
	if err == nil || !strings.Contains(err.Error(), "unknown primitive table:nope") {
		t.Fatalf("unknown primitive: %v", err)
	}
	_, err = Parse("to go\n  table:make\nend\n")
	if err == nil || !strings.Contains(err.Error(), "requires the table extension") {
		t.Fatalf("undeclared extension: %v", err)
	}
	_, err = Parse("extensions [ table ]\nto-report t\n  report table:put\nend\n")
	if err == nil || !strings.Contains(strings.ToLower(err.Error()), "command") {
		t.Fatalf("command used as reporter: %v", err)
	}
	if _, err := Parse("extensions [ palette table ]\nto go\nend\n"); err != nil {
		t.Fatalf("known extensions: %v", err)
	}
}

func TestTableExtension(t *testing.T) {
	vm := newTestVM(t, `
extensions [ table ]
globals [ dict alt ]
to setup
  set dict table:make
  table:put dict "turtle" "cute"
  table:put dict "bunny" "cutest"
  table:put dict "Turtle" "replaced"
end
to-report got [k]
  report table:get dict k
end
`, -2, 2, true, 1)
	mustCall(t, vm, "setup")
	if got := mustEval(t, vm, `got "turtle"`); got != "replaced" {
		t.Fatalf("case-insensitive replace: %s", got)
	}
	if got := mustEval(t, vm, "table:length dict"); got != "2" {
		t.Fatalf("length: %s", got)
	}
	if got := mustEval(t, vm, "table:keys dict"); got != `["turtle" "bunny"]` {
		t.Fatalf("keys: %s", got)
	}
	if got := mustEval(t, vm, "table:values dict"); got != `["replaced" "cutest"]` {
		t.Fatalf("values: %s", got)
	}
	if got := mustEval(t, vm, "table:has-key? dict \"bunny\""); got != "true" {
		t.Fatalf("has-key: %s", got)
	}
	if got := mustEval(t, vm, "table:get-or-default dict \"leopard\" \"nope\""); got != "nope" {
		t.Fatalf("default: %s", got)
	}
	if got := mustEval(t, vm, "table:has-key? dict \"leopard\""); got != "false" {
		t.Fatalf("default inserted a key: %s", got)
	}
	if got := mustEval(t, vm, "dict"); got != `{{table: "turtle" -> "replaced", "bunny" -> "cutest" }}` {
		t.Fatalf("print: %s", got)
	}
	if _, err := vm.ExecuteLine("show dict"); err != nil {
		t.Fatal(err)
	}
	lines := vm.Output()
	if len(lines) == 0 || !strings.Contains(lines[len(lines)-1], `{{table: "turtle" -> "replaced", "bunny" -> "cutest" }}`) {
		t.Fatalf("show: %v", lines)
	}
	if _, err := vm.ExecuteLine(`table:remove dict "missing"`); err == nil || !strings.Contains(err.Error(), "no value") {
		t.Fatalf("remove missing: %v", err)
	}
	mustEvalOK(t, vm, `table:remove dict "bunny"`)
	if got := mustEval(t, vm, "table:to-list dict"); got != `[["turtle" "replaced"]]` {
		t.Fatalf("to-list: %s", got)
	}
	mustEvalOK(t, vm, "table:clear dict")
	if got := mustEval(t, vm, "table:length dict"); got != "0" {
		t.Fatalf("clear: %s", got)
	}
	if got := mustEval(t, vm, "dict"); got != "{{table: }}" {
		t.Fatalf("empty print: %s", got)
	}
	if got := mustEval(t, vm, `table:to-list table:from-list [["a" 1] ["a" 2] ["b" 3]]`); got != `[["a" 2] ["b" 3]]` {
		t.Fatalf("from-list: %s", got)
	}
	if got := mustEval(t, vm, "table:to-list table:counts [1 2 2 3 3 3]"); got != "[[1 1] [2 2] [3 3]]" {
		t.Fatalf("counts: %s", got)
	}
	if got := mustEval(t, vm, "table:to-list table:group-items [0 1 2 3 4] [ n -> n mod 2 ]"); got != "[[0 [0 2 4]] [1 [1 3]]]" {
		t.Fatalf("group-items: %s", got)
	}
	if got := mustEval(t, vm, `table:get table:from-json "{\"a\":1,\"b\":[true,null]}" "b"`); got != "[true nobody]" {
		t.Fatalf("from-json: %s", got)
	}
	mustEvalOK(t, vm, `table:put dict "a" 1`)
	mustEvalOK(t, vm, `table:put dict "b" "hi"`)
	if got := mustEval(t, vm, "table:to-json dict"); got != `{"a":1,"b":"hi"}` {
		t.Fatalf("to-json: %s", got)
	}
	if _, err := vm.ExecuteLine("crt 1\ntable:put dict one-of turtles 1"); err == nil || !strings.Contains(err.Error(), "not a valid table key") {
		t.Fatalf("bad key: %v", err)
	}
	if got := mustEval(t, vm, "table:make = table:make"); got != "false" {
		t.Fatalf("distinct tables compared equal: %s", got)
	}
}

func TestTableGroupAgents(t *testing.T) {
	vm := newTestVM(t, `
extensions [ table ]
to setup
  clear-all
  crt 3
  ask turtle 0 [ set color red ]
  ask turtle 1 [ set color red ]
  ask turtle 2 [ set color blue ]
end
`, -2, 2, true, 1)
	mustCall(t, vm, "setup")
	if got := mustEval(t, vm, "count table:get table:group-agents turtles [ color ] red"); got != "2" {
		t.Fatalf("red group: %s", got)
	}
	if got := mustEval(t, vm, "count table:get table:group-agents turtles [ color ] blue"); got != "1" {
		t.Fatalf("blue group: %s", got)
	}
	got := mustEval(t, vm, "table:group-agents turtles [ color ]")
	if !strings.Contains(got, "{{table:") || !strings.Contains(got, "agentset") {
		t.Fatalf("group print: %s", got)
	}
}

func TestArrayExtension(t *testing.T) {
	vm := newTestVM(t, `
extensions [ array ]
globals [ a b ]
to setup
  set a array:from-list [10 20 30]
  set b a
  array:set b 1 99
end
`, -1, 1, true, 1)
	mustCall(t, vm, "setup")
	if got := mustEval(t, vm, "array:length a"); got != "3" {
		t.Fatalf("length: %s", got)
	}
	if got := mustEval(t, vm, "array:item a 1"); got != "99" {
		t.Fatalf("shared set: %s", got)
	}
	if got := mustEval(t, vm, "array:to-list a"); got != "[10 99 30]" {
		t.Fatalf("to-list: %s", got)
	}
	if got := mustEval(t, vm, "a"); got != "{{array: 10 99 30}}" {
		t.Fatalf("print: %s", got)
	}
	if _, err := vm.ExecuteLine("show a"); err != nil {
		t.Fatal(err)
	}
	if lines := vm.Output(); len(lines) == 0 || !strings.Contains(lines[len(lines)-1], "{{array: 10 99 30}}") {
		t.Fatalf("show: %v", lines)
	}
	if _, err := vm.ExecuteLine("array:item a 3"); err == nil || !strings.Contains(err.Error(), "out of range") {
		t.Fatalf("bounds: %v", err)
	}
	if _, err := vm.ExecuteLine("array:set a -1 1"); err == nil || !strings.Contains(err.Error(), "out of range") {
		t.Fatalf("negative: %v", err)
	}
	if got := mustEval(t, vm, "array:from-list []"); got != "{{array: }}" {
		t.Fatalf("empty: %s", got)
	}
}

func TestBitmapExtension(t *testing.T) {
	dir := t.TempDir()
	writeRedPNG(t, filepath.Join(dir, "red.png"))
	vm := newTestVM(t, `
extensions [ bitmap ]
globals [ im g ch diff scaled view ]
to setup
  set im bitmap:import "red.png"
end
`, -1, 1, true, 1)
	vm.ModelDir = dir
	mustCall(t, vm, "setup")
	if got := mustEval(t, vm, "bitmap:width im"); got != "2" {
		t.Fatalf("width: %s", got)
	}
	if got := mustEval(t, vm, "bitmap:height im"); got != "2" {
		t.Fatalf("height: %s", got)
	}
	if got := mustEval(t, vm, "im"); !strings.Contains(got, "{{bitmap: 2 2}}") {
		t.Fatalf("print: %s", got)
	}
	if _, err := vm.ExecuteLine("show im"); err != nil {
		t.Fatal(err)
	}
	if lines := vm.Output(); len(lines) == 0 || !strings.Contains(lines[len(lines)-1], "{{bitmap: 2 2}}") {
		t.Fatalf("show: %v", lines)
	}
	mustEvalOK(t, vm, "set g bitmap:to-grayscale im")
	mustEvalOK(t, vm, "set ch bitmap:channel im 1")
	mustEvalOK(t, vm, "set diff bitmap:difference-rgb im im")
	mustEvalOK(t, vm, "set scaled bitmap:scaled im 4 1")
	if got := mustEval(t, vm, "bitmap:width scaled"); got != "4" {
		t.Fatalf("scaled width: %s", got)
	}
	if got := mustEval(t, vm, "bitmap:height scaled"); got != "1" {
		t.Fatalf("scaled height: %s", got)
	}
	ch := extBitmap(t, vm, "ch")
	r, _, _, _ := ch.At(0, 0)
	if r != 255 {
		t.Fatalf("red channel: %d", r)
	}
	green := extBitmap(t, vm, "bitmap:channel im 2")
	r, _, _, _ = green.At(0, 0)
	if r != 0 {
		t.Fatalf("green channel of a red image: %d", r)
	}
	d := extBitmap(t, vm, "diff")
	r, g, b, _ := d.At(0, 0)
	if r != 0 || g != 0 || b != 0 {
		t.Fatalf("difference with itself: %d %d %d", r, g, b)
	}
	mustEvalOK(t, vm, `bitmap:export im "out.png"`)
	if _, err := os.Stat(filepath.Join(dir, "out.png")); err != nil {
		t.Fatal(err)
	}
	mustEvalOK(t, vm, "bitmap:copy-to-pcolors im false")
	p := vm.World.GetPatch(0, 0)
	if p == nil || !p.HasRGB || p.RGB.R < 200 {
		t.Fatalf("pcolor rgb: %+v", p)
	}
	mustEvalOK(t, vm, "bitmap:copy-to-pcolors im true")
	p = vm.World.GetPatch(0, 0)
	if p == nil || p.HasRGB || p.PColor == 0 {
		t.Fatalf("netlogo pcolor: %+v", p)
	}
	mustEvalOK(t, vm, "clear-drawing")
	mustEvalOK(t, vm, "bitmap:copy-to-drawing im 0 0")
	pix, w, h := vm.World.DrawingInk()
	if w != 36 || h != 36 || len(pix) != w*h*4 || pix[0] < 200 {
		t.Fatalf("ink %dx%d len %d first %v", w, h, len(pix), pix[:min(4, len(pix))])
	}
	mustEvalOK(t, vm, "set view bitmap:from-view")
	view := extBitmap(t, vm, "view")
	if view.W != 36 || view.H != 36 {
		t.Fatalf("from-view %dx%d", view.W, view.H)
	}
	if view.Pix[0] < 200 {
		t.Fatalf("from-view did not include the drawing, first pixel %d", view.Pix[0])
	}
	mustEvalOK(t, vm, "clear-drawing")
	if _, w, _ := vm.World.DrawingInk(); w != 0 {
		t.Fatal("clear-drawing left bitmap ink")
	}
	if _, err := vm.ExecuteLine(`bitmap:import "missing.png"`); err == nil || !strings.Contains(err.Error(), "cannot read") {
		t.Fatalf("missing file: %v", err)
	}
	if _, err := vm.ExecuteLine(`bitmap:export im "out.bmp"`); err == nil || !strings.Contains(err.Error(), "does not support") {
		t.Fatalf("unsupported export: %v", err)
	}
}

func TestSoundExtension(t *testing.T) {
	if n := sound.InstrumentCount(); n != 128 {
		t.Fatalf("instruments: %d", n)
	}
	if got, ok := sound.InstrumentNumber("TRUMPET"); !ok || got != 56 {
		t.Fatalf("trumpet: %d %v", got, ok)
	}
	if got, ok := sound.DrumNumber("acoustic snare"); !ok || got != 38 {
		t.Fatalf("snare: %d %v", got, ok)
	}
	vm := newTestVM(t, `
extensions [ sound ]
to play
  sound:play-note "TRUMPET" 60 64 0.5
  sound:start-note "VIOLIN" 62 80
  sound:stop-note "VIOLIN" 62
  sound:play-drum "ACOUSTIC SNARE" 100
  sound:stop-music
end
`, -1, 1, true, 1)
	mustCall(t, vm, "play")
	ev := vm.SoundsSince(0)
	if len(ev) != 5 {
		t.Fatalf("events: %+v", ev)
	}
	if ev[0].Kind != "play-note" || ev[0].Instrument != 56 || ev[0].Note != 60 || ev[0].Velocity != 64 || ev[0].Duration != 0.5 {
		t.Fatalf("play-note: %+v", ev[0])
	}
	if ev[1].Kind != "start-note" || ev[1].Instrument != 40 || ev[1].Note != 62 || ev[1].Velocity != 80 {
		t.Fatalf("start-note: %+v", ev[1])
	}
	if ev[2].Kind != "stop-note" || ev[2].Instrument != 40 || ev[2].Note != 62 {
		t.Fatalf("stop-note: %+v", ev[2])
	}
	if ev[3].Kind != "play-drum" || ev[3].Drum != 38 || ev[3].Velocity != 100 {
		t.Fatalf("drum: %+v", ev[3])
	}
	if ev[4].Kind != "stop-music" {
		t.Fatalf("stop-music: %+v", ev[4])
	}
	if _, err := vm.ExecuteLine(`sound:play-note "NOT-AN-INSTRUMENT" 60 64 1`); err == nil || !strings.Contains(err.Error(), "no instrument") {
		t.Fatalf("bad instrument: %v", err)
	}
	if _, err := vm.ExecuteLine(`sound:play-note "TRUMPET" 70.9 200 -1`); err != nil {
		t.Fatalf("fractional note: %v", err)
	}
	if _, err := vm.ExecuteLine(`sound:stop-note "OBOE" -4.2`); err != nil {
		t.Fatalf("stop-note: %v", err)
	}
	if _, err := vm.ExecuteLine(`sound:play-drum "ACOUSTIC SNARE" 200.4`); err != nil {
		t.Fatalf("loud drum: %v", err)
	}
	ev = vm.SoundsSince(ev[len(ev)-1].Seq)
	if len(ev) != 3 {
		t.Fatalf("coerced events: %+v", ev)
	}
	if ev[0].Note != 70 || ev[0].Velocity != 127 || ev[0].Duration != 0 {
		t.Fatalf("play-note coercion: %+v", ev[0])
	}
	if ev[1].Note != 0 {
		t.Fatalf("stop-note coercion: %+v", ev[1])
	}
	if ev[2].Velocity != 127 || ev[2].Drum != 38 {
		t.Fatalf("drum coercion: %+v", ev[2])
	}
	if names := sound.InstrumentNames(); len(names) != 128 || names[0] != "ACOUSTIC GRAND PIANO" || names[127] != "GUNSHOT" {
		t.Fatalf("instrument names: %d %v", len(names), names)
	}
	drums := sound.DrumNames()
	if len(drums) != 47 || drums[0] != "ACOUSTIC BASS DRUM" || drums[41] != "HI WOOD BLOCK" {
		t.Fatalf("drum names: %d %v", len(drums), drums)
	}
	for i, name := range drums {
		n, ok := sound.DrumNumber(name)
		if !ok || n != 35+i {
			t.Fatalf("drum %d %q -> %d %v", i, name, n, ok)
		}
	}
	out, err := vm.ExecuteLine("item 0 sound:instruments")
	if err != nil || !strings.Contains(out, "ACOUSTIC GRAND PIANO") {
		t.Fatalf("sound:instruments: %q %v", out, err)
	}
	out, err = vm.ExecuteLine("item 41 sound:drums")
	if err != nil || !strings.Contains(out, "HI WOOD BLOCK") {
		t.Fatalf("sound:drums: %q %v", out, err)
	}
	before := time.Now()
	if _, err := vm.ExecuteLine(`sound:play-note-later 2 "TRUMPET" 60 64 0.25`); err != nil {
		t.Fatalf("play-note-later: %v", err)
	}
	if time.Since(before) > time.Second {
		t.Fatal("play-note-later blocked")
	}
	ev = vm.SoundsSince(ev[len(ev)-1].Seq)
	if len(ev) != 1 || ev[0].Kind != "play-note-later" || ev[0].Delay != 2 || ev[0].Duration != 0.25 || ev[0].Instrument != 56 {
		t.Fatalf("play-note-later event: %+v", ev)
	}
	seq := vm.SoundSeq()
	for _, line := range []string{
		`sound:play-sound "a.wav"`,
		`sound:play-sound-and-wait "a.wav"`,
		`sound:play-sound-later "a.wav" 1.5`,
		`sound:loop-sound "a.wav"`,
		`sound:stop-sound`,
	} {
		if _, err := vm.ExecuteLine(line); err != nil {
			t.Fatalf("%s: %v", line, err)
		}
	}
	if vm.SoundSeq() != seq {
		t.Fatal("file sounds emitted events")
	}
	if _, err := vm.ExecuteLine(`sound:stop-instrument "TRUMPET"`); err != nil {
		t.Fatalf("stop-instrument: %v", err)
	}
	ev = vm.SoundsSince(seq)
	if len(ev) != 1 || ev[0].Kind != "stop-instrument" || ev[0].Instrument != 56 {
		t.Fatalf("stop-instrument: %+v", ev)
	}
	if _, err := vm.ExecuteLine(`sound:play-drum-later 0.4 "ACOUSTIC SNARE" 90`); err != nil {
		t.Fatal(err)
	}
	if _, err := vm.ExecuteLine(`sound:play-note-expressive 0.2 "VIOLIN" 67 80 0.5 -12 40 0.8 1`); err != nil {
		t.Fatal(err)
	}
	if _, err := vm.ExecuteLine(`sound:control-later 0.1 1 128 150`); err != nil {
		t.Fatal(err)
	}
	if _, err := vm.ExecuteLine(`sound:preload ["TRUMPET" "DRUMS"]`); err != nil {
		t.Fatal(err)
	}
	if _, err := vm.ExecuteLine(`sound:set-reverb true 30`); err != nil {
		t.Fatal(err)
	}
	if _, err := vm.ExecuteLine(`sound:set-reverb false 140`); err != nil {
		t.Fatal(err)
	}
	ev = vm.SoundsSince(ev[len(ev)-1].Seq)
	if len(ev) < 7 {
		t.Fatalf("new primitives: %+v", ev)
	}
	if ev[0].Kind != "play-drum-later" || ev[0].Delay != 0.4 || ev[0].Drum != 38 || ev[0].Velocity != 90 {
		t.Fatalf("play-drum-later: %+v", ev[0])
	}
	if ev[1].Kind != "play-note-expressive" || ev[1].Instrument != 40 || ev[1].Note != 67 || ev[1].Detune != -12 || ev[1].Mod != 40 || ev[1].Gain != 0.8 || ev[1].Channel != 1 || ev[1].At < 0 {
		t.Fatalf("expressive: %+v", ev[1])
	}
	if ev[2].Kind != "control" || ev[2].Instrument != 128 || ev[2].Detune != 150 || ev[2].Channel != 1 || ev[2].Delay != 0.1 {
		t.Fatalf("control: %+v", ev[2])
	}
	if ev[3].Kind != "preload" || ev[3].Instrument != 56 || ev[4].Kind != "preload" || ev[4].Drum != -1 {
		t.Fatalf("preload: %+v %+v", ev[3], ev[4])
	}
	if ev[5].Kind != "set-reverb" || ev[5].Note != 1 || ev[5].Velocity != 30 {
		t.Fatalf("reverb on: %+v", ev[5])
	}
	if ev[6].Kind != "set-reverb" || ev[6].Note != 0 || ev[6].Velocity != 100 {
		t.Fatalf("reverb clamp: %+v", ev[6])
	}
	on, level, ok := vm.Reverb()
	if !ok || on || level != 100 {
		t.Fatalf("stored reverb %v %d %v", on, level, ok)
	}
}

func TestSetVibrato(t *testing.T) {
	vm := newTestVM(t, `
extensions [ sound ]
to sing
  sound:set-vibrato true 50
  sound:set-vibrato false 140
end
`, -1, 1, true, 1)
	mustCall(t, vm, "sing")
	ev := vm.SoundsSince(0)
	if len(ev) != 2 || ev[0].Kind != "set-vibrato" || ev[0].Note != 1 || ev[0].Velocity != 50 {
		t.Fatalf("on: %+v", ev)
	}
	if ev[1].Kind != "set-vibrato" || ev[1].Note != 0 || ev[1].Velocity != 100 {
		t.Fatalf("clamp: %+v", ev[1])
	}
	on, depth, ok := vm.Vibrato()
	if !ok || on || depth != 100 {
		t.Fatalf("stored %v %d %v", on, depth, ok)
	}
	if _, err := vm.ExecuteLine(`sound:set-vibrato "no" 50`); err == nil || !strings.Contains(err.Error(), "boolean") {
		t.Fatalf("bad switch: %v", err)
	}
}

func mustEvalOK(t *testing.T, vm *VM, line string) {
	t.Helper()
	if _, err := vm.ExecuteLine(line); err != nil {
		t.Fatalf("%s: %v", line, err)
	}
}

func extBitmap(t *testing.T, vm *VM, expr string) *bitmap.Image {
	t.Helper()
	vm.World.mu.Lock()
	defer vm.World.mu.Unlock()
	e, err := ParseReporter(expr, vm.Prog)
	if err != nil {
		t.Fatal(err)
	}
	v, err := vm.evalTop(e)
	if err != nil {
		t.Fatal(err)
	}
	im, ok := v.Ext.(*bitmap.Image)
	if !ok || im == nil {
		t.Fatalf("%s is %s", expr, v.TypeName())
	}
	return im
}

func writeRedPNG(t *testing.T, path string) {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 2, 2))
	for i := 0; i < len(img.Pix); i += 4 {
		img.Pix[i] = 255
		img.Pix[i+3] = 255
	}
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
}
