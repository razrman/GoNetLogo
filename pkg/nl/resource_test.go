package nl

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/png"
	"strings"
	"testing"
	"time"

	"image/color"
)

func TestResourceAndImportA(t *testing.T) {
	var buf bytes.Buffer
	img := image.NewRGBA(image.Rect(0, 0, 2, 1))
	img.SetRGBA(0, 0, color.RGBA{R: 255, A: 255})
	img.SetRGBA(1, 0, color.RGBA{G: 255, A: 255})
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	b64 := base64.StdEncoding.EncodeToString(buf.Bytes())
	world := `"export-world data"
"GLOBALS"
"min-pxcor","max-pxcor","min-pycor","max-pycor","n","buddy","items"
"-1","1","-1","1","3","{turtle 0}","[1 ""a""]"
"TURTLES"
"who","color","heading","xcor","ycor","shape","label","label-color","breed","hidden?","size","pen-size","pen-mode","instrument","pal"
"0","15","90","0","0","""circle""","""hi""","0","{all-turtles}","false","1","1","""up""","""CRASH CYMBAL 1""","{turtle 0}"
"PATCHES"
"pxcor","pycor","pcolor","plabel","plabel-color"
"0","0","15","""hi""","0"
`
	src := `<?xml version="1.0"?>
<model version="NetLogo 7.0.0">
  <code><![CDATA[
extensions [ import-a resource bitmap ]
globals [ n pic buddy items ]
turtles-own [ instrument pal ]
to setup
  import-a:pcolors resource:get "swatch"
  set pic bitmap:from-base64 resource:get "swatch"
end
to load
  import-a:world resource:get "beat"
end
to draw
  import-a:drawing resource:get "swatch"
end
]]></code>
  <widgets>
    <view minPxcor="-1" maxPxcor="1" minPycor="-1" maxPycor="1" patchSize="2" wrappingAllowedX="false" wrappingAllowedY="false"/>
  </widgets>
  <resources>
    <resource name="note" extension="txt">hello</resource>
    <resource name="swatch" extension="png">` + b64 + `</resource>
    <resource name="beat" extension="csv">` + xmlEscape(world) + `</resource>
  </resources>
</model>`
	m, err := ParseModel("tiny.nlogox", src)
	if err != nil {
		t.Fatal(err)
	}
	if len(m.Resources) != 3 || m.Resources[0].Data != "hello" {
		t.Fatalf("resources %+v", m.Resources)
	}
	vm, err := m.NewVM(1)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := vm.Call("setup"); err != nil {
		t.Fatal(err)
	}
	p := vm.World.GetPatch(-1, 1)
	if p == nil || p.PColor == 0 {
		t.Fatalf("pcolors did not paint: %+v", p)
	}
	if _, err := vm.Call("draw"); err != nil {
		t.Fatal(err)
	}
	if pix, _, _ := vm.World.DrawingInk(); pix == nil {
		t.Fatal("drawing was not imported")
	}
	if _, err := vm.Call("load"); err != nil {
		t.Fatal(err)
	}
	if n, ok := vm.World.Global("n"); !ok || n.N != 3 {
		t.Fatalf("global n %+v %v", n, ok)
	}
	buddy, ok := vm.World.Global("buddy")
	if !ok || buddy.K != KindAgent || buddy.A == nil || buddy.A.(*Turtle).Who != 0 {
		t.Fatalf("buddy %+v %v", buddy, ok)
	}
	items, ok := vm.World.Global("items")
	if !ok || items.K != KindList || len(items.L) != 2 || items.L[1].S != "a" {
		t.Fatalf("items %+v", items)
	}
	if len(vm.World.Turtles().Agents) != 1 {
		t.Fatalf("turtles %d", len(vm.World.Turtles().Agents))
	}
	tu := vm.World.Turtle(0)
	if tu == nil || tu.Shape != "circle" || tu.Label.S != "hi" || tu.Vars["instrument"].S != "CRASH CYMBAL 1" {
		t.Fatalf("turtle %+v", tu)
	}
	if pal := tu.Vars["pal"]; pal.K != KindAgent || pal.A != tu {
		t.Fatalf("pal %+v", pal)
	}
	if strings.Contains(tu.Vars["instrument"].S, `"`) {
		t.Fatalf("instrument kept quotes: %q", tu.Vars["instrument"].S)
	}
	mid := vm.World.GetPatch(0, 0)
	if mid == nil || mid.PColor != 15 || mid.Label.S != "hi" {
		t.Fatalf("patch %+v", mid)
	}
	if _, err := readLogoLiteral(vm.World, `"say \"hi\""`); err != nil {
		t.Fatal(err)
	} else if got, _ := readLogoLiteral(vm.World, `"say \"hi\""`); got.S != "say \"hi\"" {
		t.Fatalf("escaped string %q", got.S)
	}
	if _, err := readLogoLiteral(vm.World, "CRASH CYMBAL 1"); err == nil {
		t.Fatal("an unquoted word is not a NetLogo literal")
	}
	names, err := vm.ExecuteLine("resource:list")
	if err != nil || !strings.Contains(names, "note") || !strings.Contains(names, "beat") {
		t.Fatalf("list %q %v", names, err)
	}
	if _, err := vm.ExecuteLine(`resource:get "missing"`); err == nil || !strings.Contains(err.Error(), "no resource") {
		t.Fatalf("missing: %v", err)
	}
}

func xmlEscape(s string) string {
	s = strings.ReplaceAll(s, "&", "&amp;")
	s = strings.ReplaceAll(s, "<", "&lt;")
	return s
}

func TestBeatboxRuns(t *testing.T) {
	m := loadModel(t, "library/Code Examples/Extensions Examples/sound/Beatbox.nlogox")
	if len(m.Resources) < 4 {
		t.Fatalf("resources %d", len(m.Resources))
	}
	vm, err := m.NewVM(1)
	if err != nil {
		t.Fatalf("compile: %v", err)
	}
	if _, err := vm.Call("setup"); err != nil {
		t.Fatalf("setup: %v", err)
	}
	if got := len(vm.World.Turtles().Agents); got < 30 {
		t.Fatalf("drummers %d", got)
	}
	for i := 0; i < 3; i++ {
		if i > 0 {
			time.Sleep(80 * time.Millisecond)
		}
		if _, err := vm.Call("go"); err != nil {
			t.Fatalf("go %d: %v", i, err)
		}
	}
	ticks, err := vm.World.Ticks()
	if err != nil || ticks < 1 {
		t.Fatalf("ticks %v %v", ticks, err)
	}
	for _, name := range []string{"rock1", "seth1", "seth2", "seth3", "funk1", "reggae1", "bossa1", "boombap1", "shuffle1", "disco1"} {
		vm.World.SetGlobal("file", Str(name))
		if _, err := vm.Call("load-file"); err != nil {
			t.Fatalf("load %s: %v", name, err)
		}
		found := false
		for _, a := range vm.World.Turtles().Agents {
			tu, ok := a.(*Turtle)
			if !ok {
				continue
			}
			inst, ok := tu.Vars["instrument"]
			if !ok || inst.K != KindString || inst.S == "" {
				continue
			}
			if strings.Contains(inst.S, `"`) {
				t.Fatalf("%s instrument %q", name, inst.S)
			}
			if inst.S == "CRASH CYMBAL 1" {
				found = true
			}
		}
		if !found {
			t.Fatalf("%s did not load a drum named CRASH CYMBAL 1", name)
		}
		for i := 0; i < 3; i++ {
			if i > 0 {
				time.Sleep(80 * time.Millisecond)
			}
			if _, err := vm.Call("go"); err != nil {
				t.Fatalf("%s go %d: %v", name, i, err)
			}
		}
	}
}

func TestImportAResourceModelsLoad(t *testing.T) {
	paths := []string{
		"library/Code Examples/Image Resource Example.nlogox",
		"library/Sample Models/Biology/Evolution/Bug Hunt Camouflage.nlogox",
		"library/Sample Models/Biology/Evolution/Mammoths.nlogox",
		"library/Sample Models/Computer Science/Robotic Factory.nlogox",
		"library/Curricular Models/BEAGLE Evolution/HubNet Activities/Guppy Spots HubNet.nlogox",
		"library/Curricular Models/BEAGLE Evolution/HubNet Activities/Bug Hunters Camouflage HubNet.nlogox",
		"library/Curricular Models/BEAGLE Evolution/HubNet Activities/Bug Hunters Adaptations HubNet.nlogox",
	}
	for _, path := range paths {
		t.Run(path, func(t *testing.T) {
			m := loadModel(t, path)
			if _, err := m.NewVM(1); err != nil {
				t.Fatal(err)
			}
		})
	}
}
