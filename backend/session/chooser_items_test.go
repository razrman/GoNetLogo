package session

import (
	"strings"
	"testing"
)

// A model can replace a chooser's rows while it runs. The published frame
// carries the new rows, including a list long enough for a MIDI folder,
// and picking a row runs the command registered with on-chooser.
func TestSetChooserItemsPublishesAndRunsHook(t *testing.T) {
	s := newSession()
	t.Cleanup(s.Close)
	if err := s.LoadModelSource("chooser.nlogox", chooserModel()); err != nil {
		t.Fatal(err)
	}
	if _, err := s.RunCommand(`on-chooser "song" "note"`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.RunCommand(`set-chooser-items "song" n-values 209 [ i -> (word "file-" i) ]`); err != nil {
		t.Fatal(err)
	}
	if got, err := s.RunCommand("seen"); err != nil || strings.TrimSpace(got) != "0" {
		t.Fatalf("filling the menu ran the hook: %q %v", got, err)
	}
	song := publishedChooser(t, s, "song")
	if len(song.Choices) != 209 || song.Choices[0] != "file-0" || song.Choices[208] != "file-208" {
		t.Fatalf("menu len %d first %q last %q", len(song.Choices), firstChoice(song.Choices), lastChoice(song.Choices))
	}
	if song.Current == nil || *song.Current != 0 {
		t.Fatalf("current %v", song.Current)
	}
	if err := s.SetChooser(song.Index, 208); err != nil {
		t.Fatal(err)
	}
	got, err := s.RunCommand("seen")
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(got) != "file-208" {
		t.Fatalf("hook saw %q", got)
	}
	again := publishedChooser(t, s, "song")
	if again.Current == nil || *again.Current != 208 || len(again.Choices) != 209 {
		t.Fatalf("after pick current %v len %d", again.Current, len(again.Choices))
	}
}

func publishedChooser(t *testing.T, s *Session, variable string) struct {
	Index   int
	Choices []string
	Current *int
} {
	t.Helper()
	frame := s.Session()
	for _, w := range frame.Widgets {
		if w.Variable != nil && strings.EqualFold(*w.Variable, variable) && w.Kind == "chooser" {
			return struct {
				Index   int
				Choices []string
				Current *int
			}{Index: w.Index, Choices: append([]string(nil), w.Choices...), Current: w.Current}
		}
	}
	t.Fatalf("no chooser %s", variable)
	return struct {
		Index   int
		Choices []string
		Current *int
	}{}
}

func firstChoice(items []string) string {
	if len(items) == 0 {
		return ""
	}
	return items[0]
}

func lastChoice(items []string) string {
	if len(items) == 0 {
		return ""
	}
	return items[len(items)-1]
}

func chooserModel() string {
	return `<?xml version="1.0" encoding="utf-8"?>
<model version="NetLogo 7.0.0">
  <code><![CDATA[
globals [seen]
to note
  set seen song
end
]]></code>
  <widgets>
    <view minPxcor="-1" maxPxcor="1" minPycor="-1" maxPycor="1" patchSize="10"/>
    <chooser x="0" y="0" width="160" height="50" variable="song" current="0" display="song">
      <choice type="string" value="(none)"></choice>
    </chooser>
  </widgets>
</model>`
}
