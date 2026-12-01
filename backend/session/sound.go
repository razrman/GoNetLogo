package session

import "gonetlogo/backend/graph/model"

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
		if s.vm.SoundSeq() < seq {
			seq = 0
		}
		next = s.vm.SoundSeq()
		for _, ev := range s.vm.SoundsSince(seq) {
			events = append(events, model.SoundEvent{
				Kind:       ev.Kind,
				Instrument: ev.Instrument,
				Note:       ev.Note,
				Velocity:   ev.Velocity,
				Duration:   ev.Duration,
				Delay:      ev.Delay,
				Drum:       ev.Drum,
			})
		}
	})
	return events, next
}
