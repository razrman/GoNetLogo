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
"min-pxcor","max-pxcor","min-pycor","max-pycor","n"
"-1","1","-1","1","3"
"TURTLES"
"who","color","heading","xcor","ycor","shape","label","label-color","breed","hidden?","size","pen-size","pen-mode"
"0","15","90","0","0","circle","","0","{all-turtles}","false","1","1","up"
"PATCHES"
"pxcor","pycor","pcolor","plabel","plabel-color"
"0","0","15","hi","0"
`
	src := `<?xml version="1.0"?>
<model version="NetLogo 7.0.0">
  <code><![CDATA[
extensions [ import-a resource bitmap ]
globals [ n pic ]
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
	if len(vm.World.Turtles().Agents) != 1 {
		t.Fatalf("turtles %d", len(vm.World.Turtles().Agents))
	}
	mid := vm.World.GetPatch(0, 0)
	if mid == nil || mid.PColor != 15 || mid.Label.S != "hi" {
		t.Fatalf("patch %+v", mid)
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
