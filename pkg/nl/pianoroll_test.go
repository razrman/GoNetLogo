package nl

import (
	"encoding/binary"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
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
	path := filepath.Join(t.TempDir(), "roll.mid")
	if err := os.WriteFile(path, body, 0o644); err != nil {
		t.Fatal(err)
	}
	model := loadModel(t, "library/Code Examples/Extensions Examples/sound/Pianoroll.nlogox")
	vm, err := model.NewVM(1)
	if err != nil {
		t.Fatalf("compile: %v", err)
	}
	if stopped, err := vm.Call("setup"); err != nil || stopped {
		t.Fatalf("setup stopped=%v err=%v", stopped, err)
	}
	if _, err := vm.Call("load-path", Str(path)); err != nil {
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
		if r.URL.Path != "/midifiles/A Tune.mid" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "audio/midi")
		_, _ = w.Write(body)
	}))
	defer srv.Close()

	vm := newTestVM(t, `
extensions [ midi ]
globals [ song url ]
to load
  set song midi:load url
end
`, 0, 2, false, 1)
	if _, err := vm.ExecuteLine(`set url "` + srv.URL + `/midifiles/A%20Tune.mid"`); err != nil {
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
