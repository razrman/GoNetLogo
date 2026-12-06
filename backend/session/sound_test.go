package session

import (
	"testing"
	"time"
)

func TestSwitchingModelsAndClosingStopsMusic(t *testing.T) {
	s := newSession()
	t.Cleanup(s.Close)

	if err := s.LoadModelSource("a.nlogox", soundModel(true)); err != nil {
		t.Fatal(err)
	}
	opened, seq := s.SoundEventsSince(0)
	if len(opened) != 1 || opened[0].Kind != "stop-music" {
		t.Fatalf("opening a model: %+v", opened)
	}
	if _, err := s.RunCommand("sing"); err != nil {
		t.Fatal(err)
	}
	sung, seq := s.SoundEventsSince(seq)
	if len(sung) != 1 || sung[0].Kind != "start-note" || sung[0].Note != 60 {
		t.Fatalf("sing: %+v", sung)
	}
	if err := s.LoadModelSource("b.nlogox", soundModel(false)); err != nil {
		t.Fatal(err)
	}
	switched, seq := s.SoundEventsSince(seq)
	if len(switched) != 1 || switched[0].Kind != "stop-music" {
		t.Fatalf("switching models: %+v", switched)
	}
	s.Close()
	closed, _ := s.SoundEventsSince(seq)
	if len(closed) != 1 || closed[0].Kind != "stop-music" {
		t.Fatalf("closing the session: %+v", closed)
	}
}

func TestSoundPublishesBetweenFrames(t *testing.T) {
	s := newSession()
	t.Cleanup(s.Close)
	wake, cancel := s.Subscribe()
	defer cancel()
	if err := s.LoadModelSource("a.nlogox", soundModel(false)); err != nil {
		t.Fatal(err)
	}
	select {
	case <-wake:
	case <-time.After(time.Second):
		t.Fatal("load did not wake")
	}
	s.mu.Lock()
	s.pub.Produce(1)
	now := time.Now()
	if !s.pub.Publish(now, time.Second) {
		s.mu.Unlock()
		t.Fatal("visual publish refused")
	}
	s.noteSoundBroadcastLocked()
	s.mu.Unlock()
	select {
	case <-wake:
	default:
	}
	s.mu.Lock()
	s.vm.DoLocked(func() { s.vm.StopMusic() })
	s.publishDueLocked(now.Add(time.Millisecond))
	s.mu.Unlock()
	select {
	case <-wake:
	case <-time.After(time.Second):
		t.Fatal("a sound event waited for the frame cap")
	}
}

func TestReverbIsReplayedForAFreshSubscriber(t *testing.T) {
	s := newSession()
	t.Cleanup(s.Close)
	if err := s.LoadModelSource("a.nlogox", soundModel(false)); err != nil {
		t.Fatal(err)
	}
	if _, err := s.RunCommand("sound:set-reverb true 40"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.RunCommand("repeat 4200 [ sound:play-drum 38 10 ]"); err != nil {
		t.Fatal(err)
	}
	events, _ := s.SoundEventsSince(0)
	if len(events) == 0 || events[len(events)-1].Kind != "set-reverb" || events[len(events)-1].Note != 1 || events[len(events)-1].Velocity != 40 {
		t.Fatalf("fresh cursor tail %+v (len %d)", events[len(events)-1], len(events))
	}
	if len(events) > 4096+2 {
		t.Fatalf("buffer kept %d events", len(events))
	}
}

func soundModel(sing bool) string {
	body := ""
	if sing {
		body = "to sing\n  sound:start-note \"TRUMPET\" 60 80\nend\n"
	}
	return `<?xml version="1.0"?>
<model version="NetLogo 7.0.0">
  <code><![CDATA[
extensions [ sound ]
` + body + `]]></code>
  <widgets>
    <view minPxcor="-1" maxPxcor="1" minPycor="-1" maxPycor="1" patchSize="10"/>
  </widgets>
</model>`
}
