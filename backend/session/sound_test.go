package session

import "testing"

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
