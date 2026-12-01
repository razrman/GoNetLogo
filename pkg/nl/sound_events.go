package nl

// SoundEvent is one MIDI event from the sound extension. The web client
// plays it. Seq is the VM's monotonic count, starting at 1.
type SoundEvent struct {
	Seq        int
	Kind       string
	Instrument int
	Note       int
	Velocity   int
	Duration   float64
	Delay      float64
	Drum       int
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
	vm.sounds = append(vm.sounds, ev)
	const capN = 256
	if len(vm.sounds) > capN {
		vm.sounds = append([]SoundEvent(nil), vm.sounds[len(vm.sounds)-capN:]...)
	}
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
