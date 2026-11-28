package session

import (
	"strings"
	"testing"

	"gonetlogo/pkg/nl"
)

func TestDownloadRoundTripEachFormat(t *testing.T) {
	cases := []struct {
		name    string
		file    string
		source  string
		ext     string
		threeD  bool
		newCode string
	}{
		{
			name:    "nlogo",
			file:    "view.nlogo",
			source:  classicWidgetModel("go", "100"),
			ext:     ".nlogo",
			newCode: "to go\n  tick\n  tick\nend\n",
		},
		{
			name:    "nlogox",
			file:    "view.nlogox",
			source:  xmlWidgetModel("go", "100"),
			ext:     ".nlogox",
			newCode: "to go\n  tick\n  tick\nend\n",
		},
		{
			name:    "nlogo3d",
			file:    "cube.nlogo3d",
			source:  classic3DModel(),
			ext:     ".nlogo3d",
			threeD:  true,
			newCode: "to setup\n  ca\n  crt 1\nend\n",
		},
		{
			name:    "nlogox3d",
			file:    "cube.nlogox3d",
			source:  xml3DModel(),
			ext:     ".nlogox3d",
			threeD:  true,
			newCode: "to setup\n  ca\n  crt 1\nend\n",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s := newSession()
			defer s.Close()
			if err := s.LoadModelSource(tc.file, tc.source); err != nil {
				t.Fatal(err)
			}
			before, err := s.ModelFile()
			if err != nil {
				t.Fatal(err)
			}
			if err := s.SetCode("to go\n  this is not netlogo\nend\n"); err == nil {
				t.Fatal("expected a compile error")
			}
			if got, err := s.ModelFile(); err != nil || got.Source != before.Source {
				t.Fatalf("failed compile changed the file: %v", err)
			}
			if err := s.SetCode(tc.newCode); err != nil {
				t.Fatal(err)
			}
			spec, err := s.WidgetYAML()
			if err != nil {
				t.Fatal(err)
			}
			moved := strings.Replace(spec, "x: 0\n", "x: 40\n", 1)
			if moved == spec {
				moved = strings.Replace(spec, "x: 16\n", "x: 40\n", 1)
			}
			if _, err := s.SetWidgetYAML(moved); err != nil {
				t.Fatal(err)
			}
			file, err := s.ModelFile()
			if err != nil {
				t.Fatal(err)
			}
			wantName := downloadFilename(tc.file, s.ID(), tc.threeD, nl.ModelTextIsXML(tc.source))
			if file.Filename != wantName {
				t.Fatalf("filename %q, want %q", file.Filename, wantName)
			}
			if !strings.HasSuffix(file.Filename, tc.ext) {
				t.Fatalf("extension %q", file.Filename)
			}
			reloaded := newSession()
			defer reloaded.Close()
			if err := reloaded.LoadModelSource(file.Filename, file.Source); err != nil {
				t.Fatal(err)
			}
			second, err := reloaded.ModelFile()
			if err != nil {
				t.Fatal(err)
			}
			againName := downloadFilename(file.Filename, reloaded.ID(), tc.threeD, nl.ModelTextIsXML(file.Source))
			if second.Filename != againName {
				t.Fatalf("reloaded filename %q, want %q", second.Filename, againName)
			}
			if strings.Count(strings.TrimSuffix(second.Filename, tc.ext), "-"+sessionFileTag(reloaded.ID())) != 1 {
				t.Fatalf("session tag repeated in %q", second.Filename)
			}
			again, err := nl.ParseModel(file.Filename, file.Source)
			if err != nil {
				t.Fatalf("reload: %v\n%s", err, file.Source)
			}
			if again.Code != tc.newCode {
				t.Fatalf("code %q", again.Code)
			}
			if again.Is3D != tc.threeD {
				t.Fatalf("3d %v", again.Is3D)
			}
			if !tc.threeD && !strings.Contains(again.Info, "KEEP-INFO") {
				t.Fatalf("info %q", again.Info)
			}
			found := false
			for _, w := range again.Widgets {
				if w.X == 40 {
					found = true
				}
			}
			if again.View.X != 40 && !found {
				t.Fatalf("position did not survive: view %+v widgets %+v", again.View, again.Widgets)
			}
		})
	}
}

func TestDownloadFilename(t *testing.T) {
	const id = "0123456789a3cfgk" // the interface mark shows the last five: 3cfgk
	cases := []struct {
		name  string
		model string
		id    string
		is3D  bool
		xml   bool
		want  string
	}{
		{name: "fire", model: "fire.nlogo", id: id, want: "fire-3cfgk.nlogo"},
		{name: "library path", model: `models\library\Fire.nlogo`, id: id, want: "fire-3cfgk.nlogo"},
		{name: "spaces", model: "Wolf Sheep Predation.nlogox", id: id, xml: true, want: "wolf-sheep-predation-3cfgk.nlogox"},
		{name: "already tagged", model: "fire-3cfgk.nlogo", id: id, want: "fire-3cfgk.nlogo"},
		{name: "already tagged different case", model: "Fire-3CFGK.NLOGO", id: id, want: "fire-3cfgk.nlogo"},
		{name: "tag only in the middle", model: "fire-3cfgk-notes.nlogo", id: id, want: "fire-3cfgk-notes-3cfgk.nlogo"},
		{name: "different session", model: "fire-3cfgk.nlogo", id: "0123456789aabcde", want: "fire-3cfgk-abcde.nlogo"},
		{name: "classic 3d", model: "cube.nlogo3d", id: id, is3D: true, want: "cube-3cfgk.nlogo3d"},
		{name: "xml 3d", model: "cube.nlogox3d", id: id, is3D: true, xml: true, want: "cube-3cfgk.nlogox3d"},
		{name: "missing extension", model: "fire", id: id, want: "fire-3cfgk.nlogo"},
		{name: "xml without extension", model: "fire", id: id, xml: true, want: "fire-3cfgk.nlogox"},
		{name: "short id", model: "fire.nlogo", id: "ab", want: "fire-ab.nlogo"},
		{name: "no session id", model: "fire.nlogo", want: "fire.nlogo"},
		{name: "punctuation", model: "Hello, World!.nlogo", id: id, want: "hello-world-3cfgk.nlogo"},
		{name: "empty name", model: "   ", id: id, want: "model-3cfgk.nlogo"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := downloadFilename(tc.model, tc.id, tc.is3D, tc.xml)
			if got != tc.want {
				t.Fatalf("filename %q, want %q", got, tc.want)
			}
		})
	}
	if got := sessionFileTag("0123456789abcdef"); got != "bcdef" {
		t.Fatalf("tag %q", got)
	}
}

func classic3DModel() string {
	view := []string{
		"GRAPHICS-WINDOW", "0", "0", "100", "100", "-1", "-1", "12.0", "1", "10", "1", "1", "1", "0", "1", "1", "1",
		"-3", "3", "-2", "2", "-1", "4", "1", "1", "1", "ticks", "30.0",
	}
	return "to setup\n  ca\nend\n" + "@#$#@#$#@" + "\n" + strings.Join(view, "\n") + "\n" + "@#$#@#$#@" + "\n" + "@#$#@#$#@" + "\n" + "@#$#@#$#@" + "\nNetLogo 3D 6.4.0\n" + "@#$#@#$#@" + "\n"
}

func xml3DModel() string {
	return `<?xml version="1.0" encoding="utf-8"?>
<model version="NetLogo 3D 7.0.0">
  <code><![CDATA[to setup
  ca
end
]]></code>
  <widgets>
    <view3d x="0" y="0" width="100" height="100" minPxcor="-3" maxPxcor="3" minPycor="-2" maxPycor="2" minPzcor="-1" maxPzcor="4" patchSize="12" wrappingAllowedX="true" wrappingAllowedY="true" wrappingAllowedZ="true"/>
  </widgets>
  <info>KEEP-INFO</info>
</model>`
}
