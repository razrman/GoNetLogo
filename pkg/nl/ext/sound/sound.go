// Package sound is the MIDI half of NetLogo's sound extension.
//
// The primitives validate the instrument, key, drum, and velocity, then
// hand a sound event to the host. The host delivers it to the client,
// which plays it. Nothing is synthesized in the Go process.
package sound

import (
	"fmt"
	"math"
	"strings"

	"gonetlogo/pkg/nl/ext"
)

func init() {
	ext.Register(ext.Extension{
		Name: "sound",
		Prims: []ext.Prim{
			{Name: "play-note", Argc: 4, Kind: ext.Command, Run: playNote},
			{Name: "start-note", Argc: 3, Kind: ext.Command, Run: startNote},
			{Name: "stop-note", Argc: 2, Kind: ext.Command, Run: stopNote},
			{Name: "stop-music", Kind: ext.Command, Run: stopMusic},
			{Name: "play-drum", Argc: 2, Kind: ext.Command, Run: playDrum},
		},
	})
}

func playNote(ctx ext.Context, args []any) (any, error) {
	inst, err := instrument(ctx, args[0], "sound:play-note")
	if err != nil {
		return nil, err
	}
	note, err := keyNumber(ctx, args[1], "sound:play-note")
	if err != nil {
		return nil, err
	}
	vel, err := velocity(ctx, args[2], "sound:play-note")
	if err != nil {
		return nil, err
	}
	dur, err := duration(ctx, args[3], "sound:play-note")
	if err != nil {
		return nil, err
	}
	ctx.EmitSound("play-note", inst, note, vel, 0, dur)
	return nil, nil
}

func startNote(ctx ext.Context, args []any) (any, error) {
	inst, err := instrument(ctx, args[0], "sound:start-note")
	if err != nil {
		return nil, err
	}
	note, err := keyNumber(ctx, args[1], "sound:start-note")
	if err != nil {
		return nil, err
	}
	vel, err := velocity(ctx, args[2], "sound:start-note")
	if err != nil {
		return nil, err
	}
	ctx.EmitSound("start-note", inst, note, vel, 0, 0)
	return nil, nil
}

func stopNote(ctx ext.Context, args []any) (any, error) {
	inst, err := instrument(ctx, args[0], "sound:stop-note")
	if err != nil {
		return nil, err
	}
	note, err := keyNumber(ctx, args[1], "sound:stop-note")
	if err != nil {
		return nil, err
	}
	ctx.EmitSound("stop-note", inst, note, 0, 0, 0)
	return nil, nil
}

func stopMusic(ctx ext.Context, _ []any) (any, error) {
	ctx.EmitSound("stop-music", 0, 0, 0, 0, 0)
	return nil, nil
}

func playDrum(ctx ext.Context, args []any) (any, error) {
	drum, err := drumNumber(ctx, args[0], "sound:play-drum")
	if err != nil {
		return nil, err
	}
	vel, err := velocity(ctx, args[1], "sound:play-drum")
	if err != nil {
		return nil, err
	}
	ctx.EmitSound("play-drum", 0, 0, vel, drum, 0)
	return nil, nil
}

func instrument(ctx ext.Context, v any, prim string) (int, error) {
	if s, ok := ctx.AsString(v); ok {
		n, ok := InstrumentNumber(s)
		if !ok {
			return 0, fmt.Errorf("%s: no instrument named %s", prim, ctx.Dump(v))
		}
		return n, nil
	}
	return midi7(ctx, v, prim, "an instrument")
}

func keyNumber(ctx ext.Context, v any, prim string) (int, error) {
	return midi7(ctx, v, prim, "a key")
}

func velocity(ctx ext.Context, v any, prim string) (int, error) {
	return midi7(ctx, v, prim, "a velocity")
}

func drumNumber(ctx ext.Context, v any, prim string) (int, error) {
	if s, ok := ctx.AsString(v); ok {
		n, ok := DrumNumber(s)
		if !ok {
			return 0, fmt.Errorf("%s: no drum named %s", prim, ctx.Dump(v))
		}
		return n, nil
	}
	return midi7(ctx, v, prim, "a drum")
}

// midi7 truncates a number toward zero and clamps it to a MIDI byte.
// NetLogo's sound extension does this for keys, velocities, and drum numbers,
// so a formula such as 80 - 120 / speed is a note instead of an error.
func midi7(ctx ext.Context, v any, prim, what string) (int, error) {
	n, ok := ctx.AsNumber(v)
	if !ok || math.IsNaN(n) || math.IsInf(n, 0) {
		return 0, fmt.Errorf("%s expected %s number, got %s", prim, what, ctx.TypeName(v))
	}
	i := int(n)
	if i < 0 {
		return 0, nil
	}
	if i > 127 {
		return 127, nil
	}
	return i, nil
}

// duration reports seconds. A negative or non-finite value plays nothing.
func duration(ctx ext.Context, v any, prim string) (float64, error) {
	n, ok := ctx.AsNumber(v)
	if !ok {
		return 0, fmt.Errorf("%s expected a duration in seconds, got %s", prim, ctx.TypeName(v))
	}
	if math.IsNaN(n) || math.IsInf(n, 0) || n < 0 {
		return 0, nil
	}
	return n, nil
}

// InstrumentCount is the number of General MIDI instrument names.
func InstrumentCount() int { return len(instrumentNames) }

// InstrumentNumber maps a General MIDI instrument name to its program
// number, 0 through 127. Matching ignores case and extra spaces.
func InstrumentNumber(name string) (int, bool) {
	key := canon(name)
	for i, n := range instrumentNames {
		if canon(n) == key {
			return i, true
		}
	}
	return 0, false
}

// DrumNumber maps a drum name to its General MIDI percussion note.
func DrumNumber(name string) (int, bool) {
	key := canon(name)
	if n, ok := drumAlias[key]; ok {
		return n, true
	}
	return 0, false
}

func canon(s string) string {
	return strings.Join(strings.Fields(strings.ToLower(s)), " ")
}
