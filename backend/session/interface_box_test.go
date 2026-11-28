package session

import (
	"strings"
	"testing"
)

func TestFrameCarriesInterfaceBoxes(t *testing.T) {
	s := newSession()
	defer s.Close()
	if err := s.LoadModelSource("placed.nlogo", placedWidgetModel()); err != nil {
		t.Fatal(err)
	}
	frame := s.Frame()
	if frame.World.ViewX != 280 || frame.World.ViewY != 10 || frame.World.ViewWidth != 312 || frame.World.ViewHeight != 312 {
		t.Fatalf("view box %+v", frame.World)
	}
	var buttonX, buttonW int
	for _, w := range frame.Widgets {
		if w.Kind == "button" && w.Display == "setup" {
			buttonX, buttonW = w.X, w.Width
		}
	}
	if buttonX != 16 || buttonW != 94 {
		t.Fatalf("button box %d %d", buttonX, buttonW)
	}
	spec, err := s.WidgetYAML()
	if err != nil {
		t.Fatal(err)
	}
	edited := strings.Replace(spec, "x: 16\n", "x: 40\n", 1)
	if _, err := s.SetWidgetYAML(edited); err != nil {
		t.Fatal(err)
	}
	moved := 0
	for _, w := range s.Frame().Widgets {
		if w.Kind == "button" && w.Display == "setup" {
			moved = w.X
		}
	}
	if moved != 40 {
		t.Fatalf("button x after yaml %d", moved)
	}
}

func TestViewYAMLMovesAndResizesTheWorld(t *testing.T) {
	s := newSession()
	defer s.Close()
	if err := s.LoadModelSource("placed.nlogo", placedWidgetModel()); err != nil {
		t.Fatal(err)
	}
	if _, err := s.RunCommand("crt 1"); err != nil {
		t.Fatal(err)
	}
	spec, err := s.WidgetYAML()
	if err != nil || !strings.Contains(spec, "kind: view") || !strings.HasPrefix(spec, "- kind: view\n") {
		t.Fatalf("spec %v\n%s", err, spec)
	}
	moved := strings.Replace(spec, "x: 280\n", "x: 300\n", 1)
	if _, err := s.SetWidgetYAML(moved); err != nil {
		t.Fatal(err)
	}
	frame := s.Frame()
	if frame.World.ViewX != 300 {
		t.Fatalf("view x %d", frame.World.ViewX)
	}
	if len(frame.World.Turtles) != 1 {
		t.Fatal("moving the view removed turtles")
	}
	sized := strings.Replace(spec, "patchSize: 12", "patchSize: 8", 1)
	if _, err := s.SetWidgetYAML(sized); err != nil {
		t.Fatal(err)
	}
	frame = s.Frame()
	if frame.World.PatchSize != 8 || len(frame.World.Turtles) != 1 {
		t.Fatalf("patch size %v turtles %d", frame.World.PatchSize, len(frame.World.Turtles))
	}
	// The saved document still has x: 280 because sized was built from the
	// original spec. Bounds below start from the current document.
	current, err := s.WidgetYAML()
	if err != nil {
		t.Fatal(err)
	}
	bad := strings.Replace(current, "minPxcor: -12", "minPxcor: 2", 1)
	if _, err := s.SetWidgetYAML(bad); err == nil || !strings.Contains(err.Error(), "view") || !strings.Contains(err.Error(), "origin") {
		t.Fatalf("origin %v", err)
	}
	if len(s.Frame().World.Turtles) != 1 {
		t.Fatal("rejected bounds removed turtles")
	}
	resized := strings.Replace(current, "maxPxcor: 12", "maxPxcor: 8", 1)
	if _, err := s.SetWidgetYAML(resized); err != nil {
		t.Fatal(err)
	}
	frame = s.Frame()
	if frame.World.MaxPxcor != 8 || len(frame.World.Turtles) != 0 {
		t.Fatalf("resized max %d turtles %d", frame.World.MaxPxcor, len(frame.World.Turtles))
	}
}

func TestWorldResizeStaysAfterAViewPositionEdit(t *testing.T) {
	s := newSession()
	defer s.Close()
	if err := s.LoadModel("fire.nlogo"); err != nil {
		t.Fatal(err)
	}
	if err := s.SetWorld(-16, 20, -14, 18, 12, false, false, nil, nil, nil, nil, nil); err != nil {
		t.Fatal(err)
	}
	spec, err := s.WidgetYAML()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(spec, "maxPxcor: 20") || !strings.Contains(spec, "maxPycor: 18") || !strings.Contains(spec, "minPxcor: -16") {
		t.Fatalf("yaml kept the old world:\n%s", spec)
	}
	if _, err := s.RunCommand("resize-world -12 24 -12 16"); err != nil {
		t.Fatal(err)
	}
	spec, err = s.WidgetYAML()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(spec, "maxPxcor: 24") || !strings.Contains(spec, "maxPycor: 16") {
		t.Fatalf("resize-world did not update the view:\n%s", spec)
	}
	edited := strings.Replace(spec, "x: 280\n", "x: 300\n", 1)
	got, err := s.SetWidgetYAML(edited)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, "maxPxcor: 24") || !strings.Contains(got, "maxPycor: 16") || !strings.Contains(got, "x: 300\n") {
		t.Fatalf("apply restored the old world:\n%s", got)
	}
	frame := s.Frame()
	if frame.World.MaxPxcor != 24 || frame.World.MaxPycor != 16 || frame.World.ViewX != 300 {
		t.Fatalf("world max %d %d view x %d", frame.World.MaxPxcor, frame.World.MaxPycor, frame.World.ViewX)
	}
}

func TestApplyAndArrangeKeepViewSize(t *testing.T) {
	s := newSession()
	defer s.Close()
	if err := s.LoadModel("fire.nlogo"); err != nil {
		t.Fatal(err)
	}
	spec, err := s.WidgetYAML()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(spec, "width: 312\n") || !strings.Contains(spec, "height: 312\n") {
		t.Fatalf("fire view is not 312:\n%s", spec[:400])
	}
	edited := strings.Replace(spec, "width: 312\n", "width: 500\n", 1)
	edited = strings.Replace(edited, "height: 312\n", "height: 420\n", 1)
	applied, err := s.SetWidgetYAML(edited)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(applied, "width: 500\n") || !strings.Contains(applied, "height: 420\n") {
		t.Fatalf("apply dropped the view size:\n%s", applied[:500])
	}
	reread, err := s.WidgetYAML()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(reread, "width: 500\n") || !strings.Contains(reread, "height: 420\n") || !strings.Contains(reread, "patchSize: 12\n") {
		t.Fatalf("reread restored the original view:\n%s", reread[:500])
	}
	// Arrange sends that document back with a new view position only.
	moved := strings.Replace(reread, "x: 280\n", "x: 40\n", 1)
	got, err := s.SetWidgetYAML(moved)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, "width: 500\n") || !strings.Contains(got, "height: 420\n") || !strings.Contains(got, "x: 40\n") {
		t.Fatalf("position save restored the view size:\n%s", got[:500])
	}
	frame := s.Frame()
	if frame.World.ViewWidth != 500 || frame.World.ViewHeight != 420 || frame.World.ViewX != 40 {
		t.Fatalf("frame view %d,%d %dx%d", frame.World.ViewX, frame.World.ViewY, frame.World.ViewWidth, frame.World.ViewHeight)
	}
}

func TestArrangeKeepsNonPositionEdits(t *testing.T) {
	s := newSession()
	defer s.Close()
	if err := s.LoadModel("fire.nlogo"); err != nil {
		t.Fatal(err)
	}
	spec, err := s.WidgetYAML()
	if err != nil {
		t.Fatal(err)
	}
	edited := spec
	for _, pair := range [][2]string{
		{"display: setup\n", "display: Setup world\n"},
		{"min: 0\n", "min: 5\n"},
		{"max: 100\n", "max: 80\n"},
		{"x: 16\n", "x: 40\n"},
	} {
		if !strings.Contains(edited, pair[0]) {
			t.Fatalf("model yaml has no %q", pair[0])
		}
		edited = strings.Replace(edited, pair[0], pair[1], 1)
	}
	if _, err := s.SetWidgetYAML(edited); err != nil {
		t.Fatal(err)
	}
	current, err := s.WidgetYAML()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(current, "display: Setup world\n") || !strings.Contains(current, "min: 5\n") || !strings.Contains(current, "max: 80\n") || !strings.Contains(current, "x: 40\n") {
		t.Fatalf("apply did not keep the edit:\n%s", current)
	}
	// Arrange sends the whole current document back with new positions.
	// A save of the model-load document would put setup, min 0, and max 100 back.
	arranged := strings.Replace(current, "x: 40\n", "x: 80\n", 1)
	arranged = strings.Replace(arranged, "y: 20\n", "y: 30\n", 1)
	arranged = strings.Replace(arranged, "width: 94\n", "width: 100\n", 1)
	got, err := s.SetWidgetYAML(arranged)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, "display: Setup world\n") || !strings.Contains(got, "min: 5\n") || !strings.Contains(got, "max: 80\n") {
		t.Fatalf("arrange restored the original widget settings:\n%s", got)
	}
	if strings.Contains(got, "display: setup\n") || strings.Contains(got, "max: 100\n") {
		t.Fatalf("arrange put the load-time settings back:\n%s", got)
	}
	if !strings.Contains(got, "x: 80\n") || !strings.Contains(got, "y: 30\n") || !strings.Contains(got, "width: 100\n") {
		t.Fatalf("arrange did not keep the new positions:\n%s", got)
	}
	again, err := s.WidgetYAML()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(again, "display: Setup world\n") || !strings.Contains(again, "max: 80\n") || !strings.Contains(again, "min: 5\n") {
		t.Fatalf("reread lost the edits:\n%s", again)
	}
}

func TestSetWidgetYAMLAfterModelSwitchKeepsTheNewWidgets(t *testing.T) {
	s := newSession()
	defer s.Close()
	if err := s.LoadModel("fire.nlogo"); err != nil {
		t.Fatal(err)
	}
	if err := s.LoadModelFile("library/3D/Sample Models/Flocking 3D Alternate.nlogox3d"); err != nil {
		t.Fatal(err)
	}
	spec, err := s.WidgetYAML()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(spec, "build-cubes") || strings.Contains(spec, "burned trees") {
		t.Fatalf("yaml is not the flocking model:\n%s", spec)
	}
	edited := strings.Replace(spec, "x: 0\n", "x: 40\n", 1)
	got, err := s.SetWidgetYAML(edited)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, "build-cubes") || strings.Contains(got, "burned trees") || strings.Contains(got, "density") {
		t.Fatalf("apply kept the previous model's widgets:\n%s", got)
	}
	frame := s.Frame()
	if !frame.World.ThreeD || frame.World.ViewX != 40 {
		t.Fatalf("view %+v threeD=%v", frame.World.ViewX, frame.World.ThreeD)
	}
	buttons := map[string]bool{}
	for _, w := range frame.Widgets {
		if w.Kind == "button" {
			buttons[w.Display] = true
		}
	}
	if !buttons["build-cubes"] || !buttons["build-wall"] || buttons["setup"] && len(frame.Widgets) < 5 {
		t.Fatalf("buttons %+v count %d", buttons, len(frame.Widgets))
	}
	if buttons["go"] && !buttons["follow turtle 0"] {
		t.Fatalf("widgets look like the fire model: %+v", buttons)
	}
}

func placedWidgetModel() string {
	view := strings.Join([]string{
		"GRAPHICS-WINDOW",
		"280", "10", "592", "322",
		"-1", "-1", "12.0", "1", "10", "1", "1", "1", "0", "0", "0", "1",
		"-12", "12", "-12", "12",
		"0", "1", "1", "ticks", "30.0",
	}, "\n")
	button := strings.Join([]string{
		"BUTTON", "16", "20", "110", "53", "setup", "setup", "NIL", "1", "T", "OBSERVER", "NIL", "NIL", "NIL", "NIL", "1",
	}, "\n")
	return strings.Join([]string{
		"to setup\n  clear-all\nend\n",
		"\n" + view + "\n\n" + button + "\n",
		"\n",
		"\n",
		"\nNetLogo 6.4.0\n",
		"\n",
	}, "@#$#@#$#@")
}
