package session

import (
	"fmt"
	"strings"

	"gonetlogo/backend/graph/model"
	"gonetlogo/pkg/nl"
)

// SetMouse stores the view pointer. A forever button reads it on the next
// mouse-down?, mouse-inside?, mouse-xcor, or mouse-ycor without waiting
// for this call to finish.
func (s *Session) SetMouse(down, inside bool, x, y float64) {
	if s == nil {
		return
	}
	s.mu.Lock()
	vm := s.vm
	s.mu.Unlock()
	if vm == nil {
		return
	}
	vm.SetMouse(down, inside, x, y)
}

// Inspect opens the agent inspector and publishes a frame when the model
// is not inside a button. A running forever button publishes the same
// list on its next frame.
func (s *Session) Inspect(ref nl.InspectRef, separate bool) error {
	return s.changeInspect(ref, true, separate)
}

// StopInspecting closes one inspector.
func (s *Session) StopInspecting(ref nl.InspectRef) error {
	return s.changeInspect(ref, false, false)
}

func (s *Session) changeInspect(ref nl.InspectRef, open, separate bool) error {
	ref.Kind = strings.ToLower(strings.TrimSpace(ref.Kind))
	if ref.Kind != "turtle" && ref.Kind != "patch" {
		return fmt.Errorf("inspect kind must be turtle or patch")
	}
	s.mu.Lock()
	vm := s.vm
	s.mu.Unlock()
	if vm == nil {
		return fmt.Errorf("no model is loaded")
	}
	if open {
		if separate {
			vm.WatchSeparate(ref)
		} else {
			vm.Watch(ref)
		}
	} else {
		vm.Unwatch(ref)
	}
	s.mu.Lock()
	if !s.busy {
		s.broadcastLocked()
	}
	s.mu.Unlock()
	return nil
}

// inspectionsLocked is the inspector snapshot for a frame.
// Caller holds the world lock.
func (s *Session) inspectionsLocked() []model.Inspection {
	if s == nil || s.vm == nil {
		return []model.Inspection{}
	}
	report := s.vm.InspectionReportLocked()
	out := make([]model.Inspection, 0, len(report))
	for _, agent := range report {
		item := model.Inspection{
			Kind:      agent.Ref.Kind,
			Title:     agent.Title,
			Dead:      agent.Dead,
			Focused:   agent.Focused,
			Variables: make([]model.InspectionVar, 0, len(agent.Variables)),
		}
		if agent.Ref.Kind == "turtle" {
			who := agent.Ref.Who
			item.Who = &who
		} else {
			px, py, pz := agent.Ref.PX, agent.Ref.PY, agent.Ref.PZ
			item.Pxcor, item.Pycor, item.Pzcor = &px, &py, &pz
		}
		for _, v := range agent.Variables {
			item.Variables = append(item.Variables, model.InspectionVar{Name: v.Name, Value: v.Value})
		}
		out = append(out, item)
	}
	return out
}
