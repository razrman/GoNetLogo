package session

import (
	"gonetlogo/backend/graph/model"
	"gonetlogo/pkg/nl"
)

// SoundEventsSince returns sound-extension events newer than seq.
// A cursor past the VM's counter means the model was replaced, so the
// events of the new VM are returned from the start.
func (s *Session) SoundEventsSince(seq int) ([]model.SoundEvent, int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	events := []model.SoundEvent{}
	next := seq
	if s.vm == nil {
		return events, next
	}
	s.vm.DoLocked(func() {
		fresh := seq == 0 || s.vm.SoundSeq() < seq
		if s.vm.SoundSeq() < seq {
			seq = 0
		}
		next = s.vm.SoundSeq()
		for _, ev := range s.vm.SoundsSince(seq) {
			events = append(events, soundEventModel(ev))
		}
		// A subscriber that connects after set-reverb still hears the
		// current hall. The ring may have dropped the original event.
		if fresh {
			if on, level, ok := s.vm.Reverb(); ok {
				note := 0
				if on {
					note = 1
				}
				events = append(events, model.SoundEvent{
					Kind:     "set-reverb",
					Note:     note,
					Velocity: level,
					Gain:     1,
				})
			}
			if on, depth, ok := s.vm.Vibrato(); ok {
				note := 0
				if on {
					note = 1
				}
				events = append(events, model.SoundEvent{
					Kind:     "set-vibrato",
					Note:     note,
					Velocity: depth,
					Gain:     1,
				})
			}
		}
	})
	return events, next
}

func soundEventModel(ev nl.SoundEvent) model.SoundEvent {
	return model.SoundEvent{
		Kind:       ev.Kind,
		Instrument: ev.Instrument,
		Note:       ev.Note,
		Velocity:   ev.Velocity,
		Duration:   ev.Duration,
		Delay:      ev.Delay,
		Drum:       ev.Drum,
		At:         ev.At,
		Channel:    ev.Channel,
		Detune:     ev.Detune,
		Mod:        ev.Mod,
		Gain:       ev.Gain,
	}
}
