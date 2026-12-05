package session

import (
	"testing"
)

// A number input shows the global a procedure just set, the same way a
// slider knob follows its global.
func TestNumberInputFollowsGlobal(t *testing.T) {
	const src = `<?xml version="1.0" encoding="utf-8"?>
<model version="NetLogo 7.0.0">
  <code><![CDATA[to bump
  set count-box 9
end
]]></code>
  <widgets>
    <view minPxcor="-2" maxPxcor="2" minPycor="-2" maxPycor="2" patchSize="12"></view>
    <input type="number" variable="count-box">3</input>
    <button>bump</button>
  </widgets>
</model>`
	s := newSession()
	defer s.Close()
	if err := s.useModel("box.nlogox", src); err != nil {
		t.Fatal(err)
	}
	if got := inputText(t, s, "count-box"); got != "3" {
		t.Fatalf("initial input %q", got)
	}
	if _, err := s.RunCommand("bump"); err != nil {
		t.Fatal(err)
	}
	if got := inputText(t, s, "count-box"); got != "9" {
		t.Fatalf("input after bump %q", got)
	}
}

func inputText(t *testing.T, s *Session, variable string) string {
	t.Helper()
	frame := s.Frame()
	for _, w := range frame.Widgets {
		if w.Kind == "input" && w.Variable != nil && *w.Variable == variable && w.Text != nil {
			return *w.Text
		}
	}
	t.Fatalf("no input %s", variable)
	return ""
}
