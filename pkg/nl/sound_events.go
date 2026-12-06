package nl

import "time"

// SoundEvent is one MIDI event from the sound extension. The web client
// plays it. Seq is the VM's monotonic count, starting at 1.
//
// At is seconds on the VM sound clock when the event was emitted. The
// client adds Delay and maps that instant onto the audio clock, so a
// late frame does not bunch notes that were spaced apart when emitted.
// Channel is the MIDI channel, 0 when the event is not aimed at one.
// Detune is cents of pitch bend for a note, or the controller value for
// a control event. Mod is the mod wheel, 0–127. Gain is loudness, 1 at unity.
type SoundEvent struct {
	Seq        int
	Kind       string
	Instrument int
	Note       int
	Velocity   int
	Duration   float64
	Delay      float64
	Drum       int
	At         float64
	Channel    int
	Detune     float64
	Mod        float64
	Gain       float64
}

// StopMusic records the same event as sound:stop-music. The client drops
// every note it is still playing.
func (vm *VM) StopMusic() {
	if vm == nil {
		return
	}
	vm.recordSound(SoundEvent{Kind: "stop-music"})
}

func (vm *VM) recordSound(ev SoundEvent) {
	if vm == nil {
		return
	}
	vm.soundSeq++
	ev.Seq = vm.soundSeq
	if vm.soundEpoch.IsZero() {
		vm.soundEpoch = time.Now()
	}
	ev.At = time.Since(vm.soundEpoch).Seconds()
	if ev.Kind == "set-reverb" {
		vm.reverbKnown = true
		vm.reverbOn = ev.Note != 0
		vm.reverbLevel = clampPercent(ev.Velocity)
	}
	if ev.Kind == "set-vibrato" {
		vm.vibratoKnown = true
		vm.vibratoOn = ev.Note != 0
		vm.vibratoDepth = clampPercent(ev.Velocity)
	}
	vm.sounds = append(vm.sounds, ev)
	// A 0.75s lookahead plus controller traffic can burst well past a
	// couple of hundred events when a frame is late. 4096 keeps a dense
	// passage and a reschedule without dropping the notes the client
	// has not seen yet.
	const capN = 4096
	if len(vm.sounds) > capN {
		vm.sounds = append([]SoundEvent(nil), vm.sounds[len(vm.sounds)-capN:]...)
	}
}

func clampPercent(n int) int {
	if n < 0 {
		return 0
	}
	if n > 100 {
		return 100
	}
	return n
}

// Reverb reports the last sound:set-reverb. ok is false until one is sent.
func (vm *VM) Reverb() (on bool, level int, ok bool) {
	if vm == nil || !vm.reverbKnown {
		return false, 0, false
	}
	return vm.reverbOn, vm.reverbLevel, true
}

// Vibrato reports the last sound:set-vibrato. Depth 50 is the soundfont's
// own amount, 0 is none, and 100 is double. ok is false until one is sent.
func (vm *VM) Vibrato() (on bool, depth int, ok bool) {
	if vm == nil || !vm.vibratoKnown {
		return false, 0, false
	}
	return vm.vibratoOn, vm.vibratoDepth, true
}

// SoundSeq is the sequence number of the latest sound event. Zero means
// the VM has not emitted one.
func (vm *VM) SoundSeq() int {
	if vm == nil {
		return 0
	}
	return vm.soundSeq
}

// SoundsSince returns events whose sequence number is greater than seq.
func (vm *VM) SoundsSince(seq int) []SoundEvent {
	if vm == nil {
		return nil
	}
	var out []SoundEvent
	for _, ev := range vm.sounds {
		if ev.Seq > seq {
			out = append(out, ev)
		}
	}
	return out
}
