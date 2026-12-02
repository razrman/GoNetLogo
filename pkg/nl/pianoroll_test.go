package nl

import (
	"encoding/binary"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// The fixture is built in the test. It is not a file from the MIDI bucket.
func TestPianorollModelRunsFixture(t *testing.T) {
	body := midiFile(0, 480, midiTrack(
		midiEv{0, []byte{0xC0, 0}},
		midiEv{0, []byte{0x90, 60, 100}},
		midiEv{480, []byte{0x80, 60, 0}},
		midiEv{0, []byte{0x90, 64, 90}},
		midiEv{480, []byte{0x80, 64, 0}},
		midiEv{0, []byte{0x90, 67, 80}},
		midiEv{960, []byte{0x80, 67, 0}},
		midiEv{0, []byte{0xFF, 0x2F, 0x00}},
	))
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/assets/roll.mid" {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write(body)
	}))
	defer srv.Close()
	t.Setenv("GONETLOGO_MIDI_BASE", "")
	t.Setenv("VITE_MIDI_BASE", "")
	t.Setenv("GONETLOGO_MIDI_ALLOWED_HOSTS", srv.Listener.Addr().String())
	model := loadModel(t, "library/Code Examples/Extensions Examples/sound/Pianoroll.nlogox")
	vm, err := model.NewVM(1)
	if err != nil {
		t.Fatalf("compile: %v", err)
	}
	if stopped, err := vm.Call("setup"); err != nil || stopped {
		t.Fatalf("setup stopped=%v err=%v", stopped, err)
	}
	if _, err := vm.Call("load-path", Str(srv.URL+"/assets/roll.mid")); err != nil {
		t.Fatalf("load-path: %v", err)
	}
	if got := strings.TrimSpace(mustEval(t, vm, "note-count")); got != "3" {
		t.Fatalf("note-count %s", got)
	}
	for i := 0; i < 3; i++ {
		if _, err := vm.Call("go"); err != nil {
			t.Fatalf("go %d: %v", i, err)
		}
	}
	if got := strings.TrimSpace(mustEval(t, vm, "count bars")); got != "3" {
		t.Fatalf("bars %s", got)
	}
	var played bool
	for _, ev := range vm.SoundsSince(0) {
		if ev.Kind == "play-note-later" && ev.Note == 60 && ev.Instrument == 0 && ev.Velocity > 0 {
			played = true
		}
	}
	if !played {
		t.Fatalf("middle C was not scheduled: %+v", vm.SoundsSince(0))
	}
	if got := strings.TrimSpace(mustEval(t, vm, "ticks")); got != "3" {
		t.Fatalf("ticks %s", got)
	}
}

func TestMidiFileURLAndHTTPLoad(t *testing.T) {
	body := midiFile(0, 480, midiTrack(
		midiEv{0, []byte{0x90, 72, 64}},
		midiEv{480, []byte{0x80, 72, 0}},
		midiEv{0, []byte{0xFF, 0x2F, 0x00}},
	))
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/assets/midifiles/A Tune.mid" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "audio/midi")
		_, _ = w.Write(body)
	}))
	defer srv.Close()
	t.Setenv("GONETLOGO_MIDI_BASE", "")
	t.Setenv("VITE_MIDI_BASE", "")
	t.Setenv("GONETLOGO_MIDI_ALLOWED_HOSTS", srv.Listener.Addr().String())

	vm := newTestVM(t, `
extensions [ midi ]
globals [ song url ]
to load
  set song midi:load url
end
`, 0, 2, false, 1)
	if _, err := vm.ExecuteLine(`set url "` + srv.URL + `/assets/midifiles/A%20Tune.mid"`); err != nil {
		t.Fatal(err)
	}
	if _, err := vm.Call("load"); err != nil {
		t.Fatalf("load: %v", err)
	}
	got := strings.TrimSpace(mustEval(t, vm, `midi:file-url "midifiles" "A Tune.mid"`))
	if !strings.Contains(got, "midifiles/A%20Tune.mid") {
		t.Fatalf("file-url %q", got)
	}
	if got := strings.TrimSpace(mustEval(t, vm, "length midi:notes song")); got != "1" {
		t.Fatalf("notes %s", got)
	}
	if got := strings.TrimSpace(mustEval(t, vm, "item 2 item 0 midi:notes song")); got != "72" {
		t.Fatalf("pitch %s", got)
	}
}

func TestPianorollFolderSwitch(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/assets/pianorolls/manifest.json":
			_, _ = w.Write([]byte(`{"files":["Dusty.mid","Dardanella - R23-8.mid"]}`))
		case "/assets/midifiles/manifest.json":
			_, _ = w.Write([]byte(`{"files":["Silver.mid","N64.mid","Third.mid","Fourth.mid"]}`))
		default:
			w.WriteHeader(http.StatusForbidden)
		}
	}))
	defer srv.Close()
	t.Setenv("GONETLOGO_MIDI_BASE", srv.URL+"/assets/")
	t.Setenv("VITE_MIDI_BASE", "")
	t.Setenv("GONETLOGO_MIDI_ALLOWED_HOSTS", "")

	model := loadModel(t, "library/Code Examples/Extensions Examples/sound/Pianoroll.nlogox")
	vm, err := model.NewVM(1)
	if err != nil {
		t.Fatalf("compile: %v", err)
	}
	if _, err := vm.Call("setup"); err != nil {
		t.Fatal(err)
	}
	if _, err := vm.ExecuteLine("set file-index 80"); err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(mustEval(t, vm, "shown-file")); got != "Dusty.mid" {
		t.Fatalf("first pianoroll %q", got)
	}
	if got := strings.TrimSpace(mustEval(t, vm, "file-index")); got != "0" {
		t.Fatalf("index reset %s", got)
	}
	if _, err := vm.ExecuteLine("set file-index 1"); err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(mustEval(t, vm, "shown-file")); got != "Dardanella - R23-8.mid" {
		t.Fatalf("second pianoroll %q", got)
	}
	if _, err := vm.ExecuteLine(`set folder "midifiles"`); err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(mustEval(t, vm, "shown-file")); got != "Silver.mid" {
		t.Fatalf("midifile after switch %q", got)
	}
	if got := strings.TrimSpace(mustEval(t, vm, "file-index")); got != "0" {
		t.Fatalf("index after switch %s", got)
	}
	if _, err := vm.ExecuteLine(`set file-name "Dusty.mid"`); err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(mustEval(t, vm, "shown-file")); got != "Dusty.mid is not in midifiles" {
		t.Fatalf("monitor %q", got)
	}
	if _, err := vm.Call("load-song"); err != nil {
		t.Fatal(err)
	}
	if out := strings.Join(vm.Output(), "\n"); !strings.Contains(out, "Dusty.mid is not in midifiles") {
		t.Fatalf("load output %q", vm.Output())
	}
	if got := strings.TrimSpace(mustEval(t, vm, "loaded?")); got != "false" {
		t.Fatalf("loaded %s", got)
	}
	if _, err := vm.ExecuteLine(`set file-name ""`); err != nil {
		t.Fatal(err)
	}
	if _, err := vm.ExecuteLine("set file-index 10"); err != nil {
		t.Fatal(err)
	}
	if _, err := vm.Call("list-files"); err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(mustEval(t, vm, "file-index")); got != "3" {
		t.Fatalf("clamped index %s", got)
	}
	if got := strings.TrimSpace(mustEval(t, vm, "shown-file")); got != "Fourth.mid" {
		t.Fatalf("clamped name %q", got)
	}
}

func TestMidiLoadRefusesUnsafeSources(t *testing.T) {
	t.Setenv("GONETLOGO_MIDI_BASE", "")
	t.Setenv("VITE_MIDI_BASE", "")
	t.Setenv("GONETLOGO_MIDI_ALLOWED_HOSTS", "")
	vm := newTestVM(t, `
extensions [ midi ]
to-report load-src [s]
  report midi:load s
end
`, 0, 1, false, 1)
	refused := []string{
		"http://169.254.169.254/latest/meta-data",
		"https://169.254.169.254/latest/meta-data",
		"http://169.254.169.254/assets/latest",
		"https://example.com/assets/x.mid",
		"http://app.sapienexmachina.si/assets/x.mid",
		"https://app.sapienexmachina.si/secret.mid",
		"/etc/passwd",
		"../../secret.mid",
	}
	for _, src := range refused {
		if _, err := vm.CallReporter("load-src", Str(src)); err == nil {
			t.Errorf("midi:load accepted %s", src)
		}
	}
}

type midiEv struct {
	delta int
	data  []byte
}

func midiFile(format, ppq int, tracks ...[]byte) []byte {
	hdr := make([]byte, 14)
	copy(hdr, "MThd")
	binary.BigEndian.PutUint32(hdr[4:8], 6)
	binary.BigEndian.PutUint16(hdr[8:10], uint16(format))
	binary.BigEndian.PutUint16(hdr[10:12], uint16(len(tracks)))
	binary.BigEndian.PutUint16(hdr[12:14], uint16(ppq))
	out := append([]byte{}, hdr...)
	for _, tr := range tracks {
		out = append(out, tr...)
	}
	return out
}

func midiTrack(events ...midiEv) []byte {
	var body []byte
	for _, e := range events {
		body = append(body, midiVLQ(e.delta)...)
		body = append(body, e.data...)
	}
	out := []byte("MTrk")
	var n [4]byte
	binary.BigEndian.PutUint32(n[:], uint32(len(body)))
	out = append(out, n[:]...)
	return append(out, body...)
}

func midiVLQ(n int) []byte {
	var buf [4]byte
	buf[3] = byte(n & 0x7F)
	i := 3
	for n >>= 7; n > 0; n >>= 7 {
		i--
		buf[i] = byte(n&0x7F) | 0x80
	}
	return append([]byte{}, buf[i:]...)
}
