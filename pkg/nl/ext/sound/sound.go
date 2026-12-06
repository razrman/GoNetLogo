// Package sound is the MIDI half of NetLogo's sound extension.
//
// The primitives validate the instrument, key, drum, and velocity, then
// hand a sound event to the host. The host delivers it to the client,
// which plays it. Nothing is synthesized in the Go process.
//
// Playback primitives:
//
//	sound:play-note instrument key velocity duration
//	sound:play-note-later delay instrument key velocity duration
//	sound:play-note-expressive delay instrument key velocity duration detune mod gain channel
//	sound:play-drum drum velocity
//	sound:play-drum-later delay drum velocity
//	sound:start-note instrument key velocity
//	sound:stop-note instrument key
//	sound:stop-instrument instrument
//	sound:stop-music
//	sound:preload instrument-or-list
//	sound:control-later delay channel controller value
//	sound:set-reverb on? level
//	sound:set-vibrato on? depth
//
// play-note-expressive schedules a note on the audio clock. detune is
// cents of pitch bend, mod is the mod wheel (0–127), gain is loudness
// (1 is unity), and channel is the MIDI channel 0–15.
// play-drum-later is the delayed form of play-drum.
// preload asks the client to fetch a General MIDI bank, or the drum kit
// when the name is DRUMS or STANDARD DRUM KIT. A list preloads each entry.
// control-later schedules a channel change: controller 1 is the mod wheel,
// 7 is channel loudness (CC7 × CC11, 1 at the GM default), and 128 is
// pitch bend in cents.
// set-reverb turns the shared hall on or off. level is 0–100. The host
// remembers it and sends it again when a browser connects.
// set-vibrato scales every voice's vibrato LFO. depth 50 keeps the
// soundfont amount, 0 removes it, and 100 doubles it. Off means no LFO
// detune at all. The mod wheel still adds on top while vibrato is on.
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
			{Name: "instruments", Kind: ext.Reporter, Run: instruments},
			{Name: "drums", Kind: ext.Reporter, Run: drums},
			{Name: "play-note", Argc: 4, Kind: ext.Command, Run: playNote},
			{Name: "play-note-later", Argc: 5, Kind: ext.Command, Run: playNoteLater},
			{Name: "play-note-expressive", Argc: 9, Kind: ext.Command, Run: playNoteExpressive},
			{Name: "start-note", Argc: 3, Kind: ext.Command, Run: startNote},
			{Name: "stop-note", Argc: 2, Kind: ext.Command, Run: stopNote},
			{Name: "stop-instrument", Argc: 1, Kind: ext.Command, Run: stopInstrument},
			{Name: "stop-music", Kind: ext.Command, Run: stopMusic},
			{Name: "play-drum", Argc: 2, Kind: ext.Command, Run: playDrum},
			{Name: "play-drum-later", Argc: 3, Kind: ext.Command, Run: playDrumLater},
			{Name: "preload", Argc: 1, Kind: ext.Command, Run: preload},
			{Name: "control-later", Argc: 4, Kind: ext.Command, Run: controlLater},
			{Name: "set-reverb", Argc: 2, Kind: ext.Command, Run: setReverb},
			{Name: "set-vibrato", Argc: 2, Kind: ext.Command, Run: setVibrato},
			{Name: "play-sound", Argc: 1, Kind: ext.Command, Run: playSound},
			{Name: "play-sound-and-wait", Argc: 1, Kind: ext.Command, Run: playSound},
			{Name: "play-sound-later", Argc: 2, Kind: ext.Command, Run: playSoundLater},
			{Name: "loop-sound", Argc: 1, Kind: ext.Command, Run: playSound},
			{Name: "stop-sound", Kind: ext.Command, Run: stopSound},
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
	ctx.EmitSound("play-note", inst, note, vel, 0, dur, 0)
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
	ctx.EmitSound("start-note", inst, note, vel, 0, 0, 0)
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
	ctx.EmitSound("stop-note", inst, note, 0, 0, 0, 0)
	return nil, nil
}

func playNoteLater(ctx ext.Context, args []any) (any, error) {
	delay, err := duration(ctx, args[0], "sound:play-note-later")
	if err != nil {
		return nil, err
	}
	inst, err := instrument(ctx, args[1], "sound:play-note-later")
	if err != nil {
		return nil, err
	}
	note, err := keyNumber(ctx, args[2], "sound:play-note-later")
	if err != nil {
		return nil, err
	}
	vel, err := velocity(ctx, args[3], "sound:play-note-later")
	if err != nil {
		return nil, err
	}
	dur, err := duration(ctx, args[4], "sound:play-note-later")
	if err != nil {
		return nil, err
	}
	ctx.EmitSound("play-note-later", inst, note, vel, 0, dur, delay)
	return nil, nil
}

func stopInstrument(ctx ext.Context, args []any) (any, error) {
	inst, err := instrument(ctx, args[0], "sound:stop-instrument")
	if err != nil {
		return nil, err
	}
	ctx.EmitSound("stop-instrument", inst, 0, 0, 0, 0, 0)
	return nil, nil
}

func stopMusic(ctx ext.Context, _ []any) (any, error) {
	ctx.EmitSound("stop-music", 0, 0, 0, 0, 0, 0)
	return nil, nil
}

func playNoteExpressive(ctx ext.Context, args []any) (any, error) {
	const prim = "sound:play-note-expressive"
	delay, err := duration(ctx, args[0], prim)
	if err != nil {
		return nil, err
	}
	inst, err := instrument(ctx, args[1], prim)
	if err != nil {
		return nil, err
	}
	note, err := keyNumber(ctx, args[2], prim)
	if err != nil {
		return nil, err
	}
	vel, err := velocity(ctx, args[3], prim)
	if err != nil {
		return nil, err
	}
	dur, err := duration(ctx, args[4], prim)
	if err != nil {
		return nil, err
	}
	detune, err := cents(ctx, args[5], prim)
	if err != nil {
		return nil, err
	}
	mod, err := velocity(ctx, args[6], prim)
	if err != nil {
		return nil, err
	}
	gain, err := gainLevel(ctx, args[7], prim)
	if err != nil {
		return nil, err
	}
	ch, err := channelNumber(ctx, args[8], prim)
	if err != nil {
		return nil, err
	}
	ctx.EmitPerformance("play-note-expressive", inst, note, vel, 0, ch, dur, delay, detune, float64(mod), gain)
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
	ctx.EmitSound("play-drum", 0, 0, vel, drum, 0, 0)
	return nil, nil
}

func playDrumLater(ctx ext.Context, args []any) (any, error) {
	delay, err := duration(ctx, args[0], "sound:play-drum-later")
	if err != nil {
		return nil, err
	}
	drum, err := drumNumber(ctx, args[1], "sound:play-drum-later")
	if err != nil {
		return nil, err
	}
	vel, err := velocity(ctx, args[2], "sound:play-drum-later")
	if err != nil {
		return nil, err
	}
	ctx.EmitSound("play-drum-later", 0, 0, vel, drum, 0, delay)
	return nil, nil
}

func preload(ctx ext.Context, args []any) (any, error) {
	return preloadValue(ctx, args[0])
}

func preloadValue(ctx ext.Context, v any) (any, error) {
	if items, ok := ctx.AsList(v); ok {
		for _, item := range items {
			if _, err := preloadValue(ctx, item); err != nil {
				return nil, err
			}
		}
		return nil, nil
	}
	if s, ok := ctx.AsString(v); ok {
		if drumKitName(s) {
			ctx.EmitSound("preload", 0, 0, 0, -1, 0, 0)
			return nil, nil
		}
		n, ok := InstrumentNumber(s)
		if !ok {
			return nil, fmt.Errorf("sound:preload: no instrument named %s", ctx.Dump(v))
		}
		ctx.EmitSound("preload", n, 0, 0, 0, 0, 0)
		return nil, nil
	}
	n, err := midi7(ctx, v, "sound:preload", "an instrument")
	if err != nil {
		return nil, err
	}
	ctx.EmitSound("preload", n, 0, 0, 0, 0, 0)
	return nil, nil
}

func controlLater(ctx ext.Context, args []any) (any, error) {
	const prim = "sound:control-later"
	delay, err := duration(ctx, args[0], prim)
	if err != nil {
		return nil, err
	}
	ch, err := channelNumber(ctx, args[1], prim)
	if err != nil {
		return nil, err
	}
	ctrl, err := controllerNumber(ctx, args[2], prim)
	if err != nil {
		return nil, err
	}
	value, err := cents(ctx, args[3], prim)
	if err != nil {
		return nil, err
	}
	ctx.EmitPerformance("control", ctrl, 0, 0, 0, ch, 0, delay, value, 0, 1)
	return nil, nil
}

func setReverb(ctx ext.Context, args []any) (any, error) {
	on, ok := ctx.AsBool(args[0])
	if !ok {
		return nil, fmt.Errorf("sound:set-reverb expected a boolean, got %s", ctx.TypeName(args[0]))
	}
	level, err := reverbLevel(ctx, args[1])
	if err != nil {
		return nil, err
	}
	note := 0
	if on {
		note = 1
	}
	ctx.EmitSound("set-reverb", 0, note, level, 0, 0, 0)
	return nil, nil
}

func setVibrato(ctx ext.Context, args []any) (any, error) {
	on, ok := ctx.AsBool(args[0])
	if !ok {
		return nil, fmt.Errorf("sound:set-vibrato expected a boolean, got %s", ctx.TypeName(args[0]))
	}
	depth, err := reverbLevel(ctx, args[1])
	if err != nil {
		return nil, fmt.Errorf("sound:set-vibrato expected a depth from 0 to 100, got %s", ctx.TypeName(args[1]))
	}
	note := 0
	if on {
		note = 1
	}
	ctx.EmitSound("set-vibrato", 0, note, depth, 0, 0, 0)
	return nil, nil
}

func instruments(ctx ext.Context, _ []any) (any, error) {
	return nameList(ctx, InstrumentNames()), nil
}

func drums(ctx ext.Context, _ []any) (any, error) {
	return nameList(ctx, DrumNames()), nil
}

func nameList(ctx ext.Context, names []string) any {
	items := make([]any, len(names))
	for i, name := range names {
		items[i] = ctx.String(name)
	}
	return ctx.List(items)
}

// File sounds are not played in the browser. The commands succeed
// immediately so a model that loads a sample does not block the step.
func playSound(ctx ext.Context, args []any) (any, error) {
	if _, ok := ctx.AsString(args[0]); !ok {
		return nil, fmt.Errorf("sound expected a file name, got %s", ctx.TypeName(args[0]))
	}
	return nil, nil
}

func playSoundLater(ctx ext.Context, args []any) (any, error) {
	if _, err := playSound(ctx, args[:1]); err != nil {
		return nil, err
	}
	if _, err := duration(ctx, args[1], "sound:play-sound-later"); err != nil {
		return nil, err
	}
	return nil, nil
}

func stopSound(_ ext.Context, _ []any) (any, error) {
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

func drumKitName(s string) bool {
	switch canon(s) {
	case "drums", "drum kit", "standard drum kit":
		return true
	default:
		return false
	}
}

func channelNumber(ctx ext.Context, v any, prim string) (int, error) {
	n, ok := ctx.AsNumber(v)
	if !ok || math.IsNaN(n) || math.IsInf(n, 0) {
		return 0, fmt.Errorf("%s expected a channel number, got %s", prim, ctx.TypeName(v))
	}
	i := int(n)
	if i < 0 {
		return 0, nil
	}
	if i > 15 {
		return 15, nil
	}
	return i, nil
}

func controllerNumber(ctx ext.Context, v any, prim string) (int, error) {
	n, ok := ctx.AsNumber(v)
	if !ok || math.IsNaN(n) || math.IsInf(n, 0) {
		return 0, fmt.Errorf("%s expected a controller number, got %s", prim, ctx.TypeName(v))
	}
	i := int(n)
	if i < 0 {
		return 0, nil
	}
	if i > 255 {
		return 255, nil
	}
	return i, nil
}

// cents allows a negative offset. A non-finite value is zero.
func cents(ctx ext.Context, v any, prim string) (float64, error) {
	n, ok := ctx.AsNumber(v)
	if !ok {
		return 0, fmt.Errorf("%s expected a number, got %s", prim, ctx.TypeName(v))
	}
	if math.IsNaN(n) || math.IsInf(n, 0) {
		return 0, nil
	}
	return n, nil
}

func gainLevel(ctx ext.Context, v any, prim string) (float64, error) {
	n, ok := ctx.AsNumber(v)
	if !ok {
		return 0, fmt.Errorf("%s expected a loudness, got %s", prim, ctx.TypeName(v))
	}
	if math.IsNaN(n) || math.IsInf(n, 0) || n < 0 {
		return 0, nil
	}
	if n > 4 {
		return 4, nil
	}
	return n, nil
}

func reverbLevel(ctx ext.Context, v any) (int, error) {
	n, ok := ctx.AsNumber(v)
	if !ok {
		return 0, fmt.Errorf("sound:set-reverb expected a level from 0 to 100, got %s", ctx.TypeName(v))
	}
	if math.IsNaN(n) || math.IsInf(n, 0) {
		return 0, nil
	}
	i := int(n)
	if i < 0 {
		return 0, nil
	}
	if i > 100 {
		return 100, nil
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
