package nl

import (
	"strings"
	"testing"
	"time"
)

func TestMousePaintsThePatchUnderThePointer(t *testing.T) {
	vm := newTestVM(t, `
to go
  if mouse-down? and mouse-inside? [
    ask patch mouse-xcor mouse-ycor [ set pcolor red ]
  ]
end
`, -5, 5, false, 1)
	if mustEval(t, vm, "mouse-down?") != "false" || mustEval(t, vm, "mouse-xcor") != "0" {
		t.Fatal("a new session reports the mouse as up at the origin")
	}
	vm.SetMouse(true, true, 1.2, -2.4)
	mustCall(t, vm, "go")
	p := vm.World.PatchAt(1.2, -2.4)
	if p == nil || p.PX != 1 || p.PY != -2 || p.PColor != 15 {
		t.Fatalf("painted patch %+v", p)
	}
	if vm.World.PatchAt(0, 0).PColor != 0 {
		t.Fatal("a different patch was painted")
	}
	vm.SetMouse(false, true, 0, 0)
	mustCall(t, vm, "go")
	if vm.World.PatchAt(0, 0).PColor != 0 {
		t.Fatal("mouse-up still painted")
	}
	vm.SetMouse(true, false, 2, 2)
	mustCall(t, vm, "go")
	if vm.World.PatchAt(2, 2).PColor != 0 {
		t.Fatal("a pointer outside the view painted")
	}
}

func TestMouseIsVisibleDuringGo(t *testing.T) {
	vm := newTestVM(t, `
globals [seen sx sy]
to go
  while [not mouse-down?] []
  set seen mouse-inside?
  set sx mouse-xcor
  set sy mouse-ycor
end
`, -2, 2, true, 1)
	done := make(chan struct{})
	go func() {
		time.Sleep(20 * time.Millisecond)
		vm.SetMouse(true, true, 3.5, -1.25)
		close(done)
	}()
	mustCall(t, vm, "go")
	<-done
	if mustEval(t, vm, "seen") != "true" || mustEval(t, vm, "sx") != "3.5" || mustEval(t, vm, "sy") != "-1.25" {
		t.Fatalf("go saw %s %s %s", mustEval(t, vm, "seen"), mustEval(t, vm, "sx"), mustEval(t, vm, "sy"))
	}
}

func TestInspectTurtleAndPatch(t *testing.T) {
	vm := newTestVM(t, `
turtles-own [energy]
to setup
  clear-all
  crt 1 [ setxy 1 2 set color blue set energy 4 ]
  ask patch 0 0 [ set pcolor green ]
end
`, -3, 3, true, 1)
	mustCall(t, vm, "setup")
	if _, err := vm.ExecuteLine("inspect turtle 0"); err != nil {
		t.Fatal(err)
	}
	report := vm.InspectionReport()
	if len(report) != 1 || report[0].Title != "turtle 0" || report[0].Dead {
		t.Fatalf("turtle %+v", report)
	}
	got := map[string]string{}
	for _, v := range report[0].Variables {
		got[v.Name] = v.Value
	}
	if got["who"] != "0" || got["xcor"] != "1" || got["ycor"] != "2" || got["energy"] != "4" || got["breed"] != "turtles" {
		t.Fatalf("turtle vars %v", got)
	}
	if _, err := vm.ExecuteLine("inspect patch 0 0"); err != nil {
		t.Fatal(err)
	}
	report = vm.InspectionReport()
	if len(report) != 1 || report[0].Title != "patch 0 0" {
		t.Fatalf("patch replaced the turtle: %+v", report)
	}
	pcolor := ""
	for _, v := range report[0].Variables {
		if v.Name == "pcolor" {
			pcolor = v.Value
		}
	}
	if pcolor != "55" {
		t.Fatalf("pcolor %q", pcolor)
	}
	if _, err := vm.ExecuteLine("inspect turtle 0"); err != nil {
		t.Fatal(err)
	}
	if _, err := vm.ExecuteLine("stop-inspecting turtle 0"); err != nil {
		t.Fatal(err)
	}
	if len(vm.InspectionReport()) != 0 {
		t.Fatal("stop-inspecting left the turtle open")
	}
	if _, err := vm.ExecuteLine("ask turtle 0 [ die ]"); err != nil {
		t.Fatal(err)
	}
	vm.Watch(InspectRef{Kind: "turtle", Who: 0})
	foundDead := false
	for _, agent := range vm.InspectionReport() {
		if agent.Ref.Kind == "turtle" && agent.Dead {
			foundDead = true
		}
	}
	if !foundDead {
		t.Fatalf("dead turtle missing from %v", vm.InspectionReport())
	}
	if _, err := vm.ExecuteLine("stop-inspecting-dead-agents"); err != nil {
		t.Fatal(err)
	}
	for _, agent := range vm.InspectionReport() {
		if agent.Dead {
			t.Fatalf("dead agent stayed open: %+v", agent)
		}
	}
	if _, err := vm.ExecuteLine("stop-inspecting patch 0 0"); err == nil || !strings.Contains(err.Error(), "not being inspected") {
		t.Fatalf("second stop: %v", err)
	}
}

func TestInspectSeparateKeepsTheOtherPopup(t *testing.T) {
	vm := newTestVM(t, `
to setup
  clear-all
  crt 2
end
`, -1, 1, true, 1)
	mustCall(t, vm, "setup")
	vm.Watch(InspectRef{Kind: "turtle", Who: 0})
	vm.WatchSeparate(InspectRef{Kind: "patch", PX: 0, PY: 0})
	report := vm.InspectionReport()
	if len(report) != 2 || report[0].Title != "turtle 0" || !strings.HasPrefix(report[1].Title, "patch 0 0") {
		t.Fatalf("separate %+v", report)
	}
	if !report[1].Focused || report[0].Focused {
		t.Fatalf("focus %+v", report)
	}
	vm.Watch(InspectRef{Kind: "turtle", Who: 1})
	report = vm.InspectionReport()
	if len(report) != 2 || report[0].Title != "turtle 0" || report[1].Title != "turtle 1" || !report[1].Focused {
		t.Fatalf("replace focused %+v", report)
	}
	vm.WatchSeparate(InspectRef{Kind: "turtle", Who: 0})
	report = vm.InspectionReport()
	if len(report) != 2 || !report[0].Focused || report[1].Focused {
		t.Fatalf("already open %+v", report)
	}
}
