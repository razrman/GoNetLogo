package session

import (
	"strings"
	"testing"

	"gonetlogo/pkg/nl"
)

func TestSessionMousePaintsAndInspects(t *testing.T) {
	s := newSession()
	defer s.Close()
	if err := s.LoadModel("fire.nlogo"); err != nil {
		t.Fatal(err)
	}
	s.SetMouse(true, true, 0, 0)
	if _, err := s.RunCommand("ask patch mouse-xcor mouse-ycor [ set pcolor red ]"); err != nil {
		t.Fatal(err)
	}
	got, err := s.RunCommand("[pcolor] of patch 0 0")
	if err != nil {
		t.Fatal(err)
	}
	if got != "15" {
		t.Fatalf("pcolor %q", got)
	}
	before, err := s.RunCommand("[pcolor] of patch 1 1")
	if err != nil {
		t.Fatal(err)
	}
	s.SetMouse(false, true, 1, 1)
	if _, err := s.RunCommand("if mouse-down? [ ask patch mouse-xcor mouse-ycor [ set pcolor blue ] ]"); err != nil {
		t.Fatal(err)
	}
	got, err = s.RunCommand("[pcolor] of patch 1 1")
	if err != nil {
		t.Fatal(err)
	}
	if got != before {
		t.Fatalf("mouse-up changed pcolor from %q to %q", before, got)
	}
	if _, err := s.RunCommand("crt 1"); err != nil {
		t.Fatal(err)
	}
	if err := s.Inspect(nl.InspectRef{Kind: "turtle", Who: 0}, false); err != nil {
		t.Fatal(err)
	}
	frame := s.Frame()
	if len(frame.Inspections) != 1 || frame.Inspections[0].Title != "turtle 0" || frame.Inspections[0].Dead {
		t.Fatalf("frame inspections %+v", frame.Inspections)
	}
	if err := s.StopInspecting(nl.InspectRef{Kind: "turtle", Who: 0}); err != nil {
		t.Fatal(err)
	}
	if len(s.Frame().Inspections) != 0 {
		t.Fatal("inspector stayed open")
	}
	if _, err := s.RunCommand("inspect patch 0 0"); err != nil {
		t.Fatal(err)
	}
	frame = s.Frame()
	if len(frame.Inspections) != 1 || !strings.HasPrefix(frame.Inspections[0].Title, "patch 0 0") {
		t.Fatalf("primitive inspect %+v", frame.Inspections)
	}
	if err := s.Inspect(nl.InspectRef{Kind: "turtle", Who: 0}, true); err != nil {
		t.Fatal(err)
	}
	frame = s.Frame()
	if len(frame.Inspections) != 2 || !frame.Inspections[1].Focused {
		t.Fatalf("separate inspect %+v", frame.Inspections)
	}
}
