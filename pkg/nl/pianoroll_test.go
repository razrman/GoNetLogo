package nl

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"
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
		switch r.URL.Path {
		case "/assets/midi/foxtrot/manifest.json":
			_, _ = w.Write([]byte(`{"files":["roll.mid"]}`))
		case "/assets/midi/foxtrot/roll.mid":
			_, _ = w.Write(body)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	t.Setenv("GONETLOGO_MIDI_BASE", srv.URL+"/assets/")
	t.Setenv("VITE_MIDI_BASE", "")
	t.Setenv("GONETLOGO_MIDI_ALLOWED_HOSTS", "")
	model := loadModel(t, "gnl/Pianoroll.nlogox")
	vm, err := model.NewVM(1)
	if err != nil {
		t.Fatalf("compile: %v", err)
	}
	if stopped, err := vm.Call("setup"); err != nil || stopped {
		t.Fatalf("setup stopped=%v err=%v", stopped, err)
	}
	if _, err := vm.Call("load-path", Str(srv.URL+"/assets/midi/foxtrot/roll.mid")); err != nil {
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
	if got := strings.TrimSpace(mustEval(t, vm, "track-summary")); got != "red  T0  ACOUSTIC GRAND PIANO  ch 0  3 notes" {
		t.Fatalf("track summary %q", got)
	}
	if got := strings.TrimSpace(mustEval(t, vm, "edit-track")); got != "T0 ACOUSTIC GRAND PIANO (only track)" {
		t.Fatalf("only track %q", got)
	}
	if _, err := vm.ExecuteLine(`set instrument "ELECTRIC GRAND PIANO"`); err != nil {
		t.Fatal(err)
	}
	if _, err := vm.Call("choose-instrument"); err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(mustEval(t, vm, "track-summary")); got != "red  T0  ELECTRIC GRAND PIANO (file: ACOUSTIC GRAND PIANO)  ch 0  3 notes" {
		t.Fatalf("instrument summary %q", got)
	}
}

func TestPianorollTrackVoices(t *testing.T) {
	body := midiFile(1, 480,
		midiTrack(
			midiEv{0, []byte{0xFF, 0x2F, 0x00}},
		),
		midiTrack(
			midiEv{0, []byte{0xC0, 0}},
			midiEv{0, []byte{0x90, 60, 80}},
			midiEv{480, []byte{0x80, 60, 0}},
			midiEv{0, []byte{0xFF, 0x2F, 0x00}},
		),
		midiTrack(
			midiEv{0, []byte{0xC1, 40}},
			midiEv{0, []byte{0x91, 67, 80}},
			midiEv{480, []byte{0x81, 67, 0}},
			midiEv{0, []byte{0xFF, 0x2F, 0x00}},
		),
	)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/assets/midi/foxtrot/manifest.json":
			_, _ = w.Write([]byte(`{"files":["duo.mid"]}`))
		case "/assets/midi/foxtrot/duo.mid":
			_, _ = w.Write(body)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	t.Setenv("GONETLOGO_MIDI_BASE", srv.URL+"/assets/")
	t.Setenv("VITE_MIDI_BASE", "")
	t.Setenv("GONETLOGO_MIDI_ALLOWED_HOSTS", "")

	model := loadModel(t, "gnl/Pianoroll.nlogox")
	vm, err := model.NewVM(1)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := vm.Call("setup"); err != nil {
		t.Fatal(err)
	}
	over := vm.ChooserOverlays()["edit-track"]
	if len(over.Items) != 2 || over.Items[0] != "T1 ACOUSTIC GRAND PIANO" || over.Items[1] != "T2 VIOLIN" {
		t.Fatalf("track menu %+v", over)
	}
	summary := strings.TrimSpace(mustEval(t, vm, "track-summary"))
	want := "orange  T1  ACOUSTIC GRAND PIANO  ch 0  1 notes\nyellow  T2  VIOLIN  ch 1  1 notes"
	if summary != want {
		t.Fatalf("file programs %q", summary)
	}
	if _, err := vm.ExecuteLine(`set track-instrument "TRUMPET"`); err != nil {
		t.Fatal(err)
	}
	if _, err := vm.Call("choose-track-instrument"); err != nil {
		t.Fatal(err)
	}
	summary = strings.TrimSpace(mustEval(t, vm, "track-summary"))
	if !strings.Contains(summary, "orange  T1  TRUMPET (file: ACOUSTIC GRAND PIANO)  ch 0  1 notes") || !strings.Contains(summary, "yellow  T2  VIOLIN  ch 1  1 notes") {
		t.Fatalf("track override %q", summary)
	}
	if _, err := vm.ExecuteLine(`set instrument "FLUTE"`); err != nil {
		t.Fatal(err)
	}
	if _, err := vm.Call("choose-instrument"); err != nil {
		t.Fatal(err)
	}
	summary = strings.TrimSpace(mustEval(t, vm, "track-summary"))
	if !strings.Contains(summary, "orange  T1  TRUMPET (file: ACOUSTIC GRAND PIANO)") || !strings.Contains(summary, "yellow  T2  FLUTE (file: VIOLIN)") {
		t.Fatalf("global instrument %q", summary)
	}
	if _, err := vm.ExecuteLine(`set edit-track "T2 VIOLIN"`); err != nil {
		t.Fatal(err)
	}
	if _, err := vm.Call("choose-edit-track"); err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(mustEval(t, vm, "track-instrument")); got != "from file" {
		t.Fatalf("track 1 override shown %q", got)
	}
	if _, err := vm.ExecuteLine(`set track-instrument "VIOLA"`); err != nil {
		t.Fatal(err)
	}
	if _, err := vm.Call("choose-track-instrument"); err != nil {
		t.Fatal(err)
	}
	summary = strings.TrimSpace(mustEval(t, vm, "track-summary"))
	if !strings.Contains(summary, "yellow  T2  VIOLA (file: VIOLIN)") || !strings.Contains(summary, "orange  T1  TRUMPET") || strings.Contains(summary, "T0 ") {
		t.Fatalf("second track %q", summary)
	}
}

func TestMidiFileURLAndHTTPLoad(t *testing.T) {
	body := midiFile(0, 480, midiTrack(
		midiEv{0, []byte{0x90, 72, 64}},
		midiEv{480, []byte{0x80, 72, 0}},
		midiEv{0, []byte{0xFF, 0x2F, 0x00}},
	))
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/assets/midi/jazz/A Tune.mid" {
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
	if _, err := vm.ExecuteLine(`set url "` + srv.URL + `/assets/midi/jazz/A%20Tune.mid"`); err != nil {
		t.Fatal(err)
	}
	if _, err := vm.Call("load"); err != nil {
		t.Fatalf("load: %v", err)
	}
	got := strings.TrimSpace(mustEval(t, vm, `midi:file-url "jazz" "A Tune.mid"`))
	if !strings.Contains(got, "midi/jazz/A%20Tune.mid") || strings.Contains(got, "midi%2F") {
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
	note := midiFile(0, 480, midiTrack(
		midiEv{0, []byte{0x90, 60, 80}},
		midiEv{480, []byte{0x80, 60, 0}},
		midiEv{0, []byte{0xFF, 0x2F, 0x00}},
	))
	rolls := []string{"Dardanella - R23-8.mid", "A Little Bit Bad (1926) - R89-2.mid"}
	files := make([]string, 209)
	files[0] = "Silver.mid"
	for i := 1; i < len(files); i++ {
		files[i] = "roll-" + strconv.Itoa(i) + ".mid"
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/assets/midi/foxtrot/manifest.json":
			_, _ = w.Write(manifestJSON(rolls))
		case "/assets/midi/jazz/manifest.json":
			_, _ = w.Write(manifestJSON(files))
		case "/assets/midi/foxtrot/Dardanella - R23-8.mid", "/assets/midi/jazz/Silver.mid":
			_, _ = w.Write(note)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	t.Setenv("GONETLOGO_MIDI_BASE", srv.URL+"/assets/")
	t.Setenv("VITE_MIDI_BASE", "")
	t.Setenv("GONETLOGO_MIDI_ALLOWED_HOSTS", "")

	model := loadModel(t, "gnl/Pianoroll.nlogox")
	vm, err := model.NewVM(1)
	if err != nil {
		t.Fatalf("compile: %v", err)
	}
	if _, err := vm.Call("setup"); err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(mustEval(t, vm, "song-file")); got != "Dardanella - R23-8.mid" {
		t.Fatalf("first fox trot %q", got)
	}
	if got := strings.TrimSpace(mustEval(t, vm, "loaded?")); got != "true" {
		t.Fatalf("loaded %s output %q", got, vm.Output())
	}
	over := vm.ChooserOverlays()["song-file"]
	if len(over.Items) != 2 || over.Items[0] != "Dardanella - R23-8.mid" || over.Current != 0 {
		t.Fatalf("fox trot menu %+v", over)
	}
	if got := strings.TrimSpace(mustEval(t, vm, "folder")); got != "fox trot" {
		t.Fatalf("default folder %q", got)
	}
	if _, err := vm.ExecuteLine(`set folder "jazz"`); err != nil {
		t.Fatal(err)
	}
	if _, err := vm.Call("choose-folder"); err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(mustEval(t, vm, "song-file")); got != "Silver.mid" {
		t.Fatalf("file after folder change %q output %q", got, vm.Output())
	}
	over = vm.ChooserOverlays()["song-file"]
	if len(over.Items) != 209 || over.Items[0] != "Silver.mid" || over.Items[208] != "roll-208.mid" || over.Current != 0 {
		t.Fatalf("midifile menu len %d first %q last %q current %d", len(over.Items), first(over.Items), last(over.Items), over.Current)
	}
	if got := strings.TrimSpace(mustEval(t, vm, "loaded?")); got != "true" {
		t.Fatalf("loaded after switch %s", got)
	}
}

func TestPianorollSchedulesAheadWithoutDoubling(t *testing.T) {
	// 120 bpm. Notes at 0, 0.4s, and 2s. A drum on channel 9 at 0.5s.
	// Sustain on this track should mark the summary.
	body := midiFile(0, 480, midiTrack(
		midiEv{0, []byte{0xB0, 64, 127}},
		midiEv{0, []byte{0x90, 60, 100}},
		midiEv{192, []byte{0x80, 60, 0}},
		midiEv{0, []byte{0x90, 64, 90}},
		midiEv{192, []byte{0x80, 64, 0}},
		midiEv{0, []byte{0x99, 38, 110}},
		midiEv{48, []byte{0x89, 38, 0}},
		midiEv{720, []byte{0x90, 67, 80}},
		midiEv{480, []byte{0x80, 67, 0}},
		midiEv{0, []byte{0xB0, 64, 0}},
		midiEv{0, []byte{0xFF, 0x2F, 0x00}},
	))
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/assets/midi/foxtrot/manifest.json":
			_, _ = w.Write([]byte(`{"files":["ahead.mid"]}`))
		case "/assets/midi/foxtrot/ahead.mid":
			_, _ = w.Write(body)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	t.Setenv("GONETLOGO_MIDI_BASE", srv.URL+"/assets/")
	t.Setenv("VITE_MIDI_BASE", "")
	t.Setenv("GONETLOGO_MIDI_ALLOWED_HOSTS", "")
	model := loadModel(t, "gnl/PianorollV2.nlogox")
	vm, err := model.NewVM(1)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := vm.Call("setup"); err != nil {
		t.Fatalf("setup: %v\n%s", err, vm.Output())
	}
	var reverb, vibrato bool
	for _, ev := range vm.SoundsSince(0) {
		if ev.Kind == "set-reverb" && ev.Note == 1 && ev.Velocity == 30 {
			reverb = true
		}
		if ev.Kind == "set-vibrato" && ev.Note == 1 && ev.Velocity == 50 {
			vibrato = true
		}
	}
	if !reverb || !vibrato {
		t.Fatalf("setup did not arm reverb and vibrato: %+v", vm.SoundsSince(0))
	}
	if _, err := vm.Call("load-path", Str(srv.URL+"/assets/midi/foxtrot/ahead.mid")); err != nil {
		t.Fatalf("load: %v\n%s", err, vm.Output())
	}
	var preloaded, drums bool
	for _, ev := range vm.SoundsSince(0) {
		if ev.Kind == "preload" && ev.Instrument == 0 {
			preloaded = true
		}
		if ev.Kind == "preload" && ev.Drum == -1 {
			drums = true
		}
	}
	if !preloaded || !drums {
		t.Fatal("song did not preload piano and drums")
	}
	summary := strings.TrimSpace(mustEval(t, vm, "track-summary"))
	if !strings.Contains(summary, "[sustain]") {
		t.Fatalf("track summary missing pedal marker: %q", summary)
	}
	menu := vm.ChooserOverlays()["edit-track"].Items
	if len(menu) != 1 || !strings.Contains(menu[0], "[sustain]") {
		t.Fatalf("track menu %+v", menu)
	}
	seq := vm.SoundSeq()
	if _, err := vm.Call("go"); err != nil {
		t.Fatalf("go: %v\n%s", err, vm.Output())
	}
	var early, late, drumDelay float64
	var sawDrum bool
	for _, ev := range vm.SoundsSince(seq) {
		switch ev.Kind {
		case "play-note-expressive":
			if ev.Note == 67 {
				late++
			} else {
				early++
			}
		case "play-drum-later":
			sawDrum = true
			drumDelay = ev.Delay
		}
	}
	if early < 2 || late != 0 {
		t.Fatalf("horizon early %v late %v events %+v", early, late, vm.SoundsSince(seq))
	}
	if !sawDrum || drumDelay < 0.2 {
		t.Fatalf("drum delay %v", drumDelay)
	}
	seq = vm.SoundSeq()
	if _, err := vm.Call("go"); err != nil {
		t.Fatal(err)
	}
	for _, ev := range vm.SoundsSince(seq) {
		if ev.Kind == "play-note-expressive" && (ev.Note == 60 || ev.Note == 64) {
			t.Fatalf("note emitted twice: %+v", ev)
		}
	}
}

func TestPianorollV2RepeatedPitchStaysContinuous(t *testing.T) {
	// Sixteen middle C eighth notes, 0.25s apart, each 0.2s long. A 0.75s
	// lookahead used to schedule the later C and cancel the earlier one
	// before it sounded, so the roll went silent between bursts.
	var evs []midiEv
	for i := 0; i < 16; i++ {
		on := 48
		if i == 0 {
			on = 0
		}
		evs = append(evs,
			midiEv{on, []byte{0x90, 60, 100}},
			midiEv{192, []byte{0x80, 60, 0}},
		)
	}
	evs = append(evs, midiEv{0, []byte{0xFF, 0x2F, 0x00}})
	body := midiFile(0, 480, midiTrack(evs...))
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/assets/midi/foxtrot/manifest.json":
			_, _ = w.Write([]byte(`{"files":["repeat.mid"]}`))
		case "/assets/midi/foxtrot/repeat.mid":
			_, _ = w.Write(body)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	t.Setenv("GONETLOGO_MIDI_BASE", srv.URL+"/assets/")
	t.Setenv("VITE_MIDI_BASE", "")
	t.Setenv("GONETLOGO_MIDI_ALLOWED_HOSTS", "")
	model := loadModel(t, "gnl/PianorollV2.nlogox")
	vm, err := model.NewVM(1)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := vm.Call("setup"); err != nil {
		t.Fatalf("setup: %v\n%s", err, vm.Output())
	}
	if _, err := vm.Call("load-path", Str(srv.URL+"/assets/midi/foxtrot/repeat.mid")); err != nil {
		t.Fatalf("load: %v\n%s", err, vm.Output())
	}
	type hit struct{ start, dur float64 }
	var hits []hit
	seq := vm.SoundSeq()
	for song := 0.0; song <= 4.2; song += 0.05 {
		if _, err := vm.ExecuteLine(fmt.Sprintf("set song-time %.4f", song)); err != nil {
			t.Fatal(err)
		}
		if _, err := vm.Call("play-due"); err != nil {
			t.Fatalf("play-due at %v: %v\n%s", song, err, vm.Output())
		}
		for _, ev := range vm.SoundsSince(seq) {
			if ev.Kind != "play-note-expressive" || ev.Note != 60 {
				continue
			}
			if ev.Duration > 0.25 {
				t.Fatalf("duration %.3f includes the wait (song %.2f delay %.3f)", ev.Duration, song, ev.Delay)
			}
			hits = append(hits, hit{start: song + ev.Delay, dur: ev.Duration})
		}
		seq = vm.SoundSeq()
	}
	if len(hits) != 16 {
		t.Fatalf("got %d notes, want 16: %+v", len(hits), hits)
	}
	for i, hit := range hits {
		want := float64(i) * 0.25
		if math.Abs(hit.start-want) > 0.02 {
			t.Fatalf("note %d starts at %.3f, want %.2f", i, hit.start, want)
		}
		if i > 0 {
			gap := hit.start - hits[i-1].start
			if gap > 0.3 || gap < 0.2 {
				t.Fatalf("gap %.3f between notes %d and %d", gap, i-1, i)
			}
		}
	}
}

func TestPianorollStopsAtEnd(t *testing.T) {
	body := midiFile(0, 480, midiTrack(
		midiEv{0, []byte{0x90, 60, 80}},
		midiEv{480, []byte{0x80, 60, 0}},
		midiEv{0, []byte{0xFF, 0x2F, 0x00}},
	))
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/assets/midi/foxtrot/manifest.json":
			_, _ = w.Write([]byte(`{"files":["short.mid"]}`))
		case "/assets/midi/foxtrot/short.mid":
			_, _ = w.Write(body)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	t.Setenv("GONETLOGO_MIDI_BASE", srv.URL+"/assets/")
	t.Setenv("VITE_MIDI_BASE", "")
	t.Setenv("GONETLOGO_MIDI_ALLOWED_HOSTS", "")

	model := loadModel(t, "gnl/Pianoroll.nlogox")
	vm, err := model.NewVM(1)
	if err != nil {
		t.Fatalf("compile: %v", err)
	}
	if stopped, err := vm.Call("setup"); err != nil || stopped {
		t.Fatalf("setup stopped=%v err=%v", stopped, err)
	}
	if got := strings.TrimSpace(mustEval(t, vm, "song-end")); got != "0.5" {
		t.Fatalf("song-end %s", got)
	}
	if _, err := vm.ExecuteLine("set song-time song-end"); err != nil {
		t.Fatal(err)
	}
	if _, err := vm.ExecuteLine("set playing? true"); err != nil {
		t.Fatal(err)
	}
	if _, err := vm.ExecuteLine("set restart? false"); err != nil {
		t.Fatal(err)
	}
	if _, err := vm.ExecuteLine("set at-end? false"); err != nil {
		t.Fatal(err)
	}
	stopped, err := vm.Call("go")
	if err != nil {
		t.Fatal(err)
	}
	if !stopped {
		t.Fatal("go at the end of the roll did not stop")
	}
	if got := strings.TrimSpace(mustEval(t, vm, "at-end?")); got != "true" {
		t.Fatalf("at-end? %s", got)
	}
	if got := strings.TrimSpace(mustEval(t, vm, "playing?")); got != "false" {
		t.Fatalf("playing? %s", got)
	}
	stopped, err = vm.Call("go")
	if err != nil {
		t.Fatal(err)
	}
	if stopped {
		t.Fatal("play after the end stopped instead of restarting")
	}
	if got := strings.TrimSpace(mustEval(t, vm, "at-end?")); got != "false" {
		t.Fatalf("at-end? after restart %s", got)
	}
	songTime := strings.TrimSpace(mustEval(t, vm, "song-time"))
	if songTime != "0" {
		t.Fatalf("song-time after restart %s", songTime)
	}
}

func TestPianorollFitsEveryMidiPitch(t *testing.T) {
	// Pitch is xcor = note - 21, so MIDI 0 and 127 sit on the side patches.
	// A note whose start is exactly the look-ahead horizon used to map to
	// max-pycor + 0.5, which is outside the world. A long note reaches
	// past that edge and has to be clipped there.
	// 480 ticks per quarter and the default 120 BPM make 960 ticks one second.
	// The MIDI 44 note starts at exactly 5 seconds, the default look-ahead.
	body := midiFile(0, 480, midiTrack(
		midiEv{0, []byte{0x90, 0, 80}},
		midiEv{0, []byte{0x90, 10, 90}},
		midiEv{0, []byte{0x90, 127, 70}},
		midiEv{480, []byte{0x80, 0, 0}},
		midiEv{0, []byte{0x80, 127, 0}},
		midiEv{4800 - 480, []byte{0x90, 44, 100}},
		midiEv{960, []byte{0x80, 44, 0}},
		midiEv{7680 - 5760, []byte{0x80, 10, 0}},
		midiEv{0, []byte{0xFF, 0x2F, 0x00}},
	))
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/assets/midi/foxtrot/manifest.json":
			_, _ = w.Write([]byte(`{"files":["wide.mid"]}`))
		case "/assets/midi/foxtrot/wide.mid":
			_, _ = w.Write(body)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	t.Setenv("GONETLOGO_MIDI_BASE", srv.URL+"/assets/")
	t.Setenv("VITE_MIDI_BASE", "")
	t.Setenv("GONETLOGO_MIDI_ALLOWED_HOSTS", "")

	model := loadModel(t, "gnl/PianorollV2.nlogox")
	v := model.View
	if v.MinPxcor != -21 || v.MaxPxcor != 110 || v.MinPycor != 0 || v.MaxPycor != 68 || v.PatchSize != 5 || v.W != 660 || v.H != 345 {
		t.Fatalf("world %+v", v)
	}
	if v.MaxPxcor-v.MinPxcor+1 > 256 || v.MaxPycor-v.MinPycor+1 > 256 {
		t.Fatalf("world exceeds MaxWorldSide: %+v", v)
	}
	vm, err := model.NewVM(1)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := vm.Call("setup"); err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(mustEval(t, vm, "look-ahead")); got != "5" {
		t.Fatalf("look-ahead %s", got)
	}
	if _, err := vm.Call("load-path", Str(srv.URL+"/assets/midi/foxtrot/wide.mid")); err != nil {
		t.Fatalf("load-path: %v", err)
	}
	for i := 0; i < 5; i++ {
		if _, err := vm.Call("go"); err != nil {
			t.Fatalf("go %d: %v", i, err)
		}
	}
	// The note at t = 5 sits on the horizon. Draw it there, then shrink
	// the look-ahead so an already spawned bar would be computed above
	// the new top.
	if _, err := vm.ExecuteLine("set song-time 0"); err != nil {
		t.Fatal(err)
	}
	if _, err := vm.Call("refresh-roll"); err != nil {
		t.Fatalf("horizon: %v\n%s", err, vm.Output())
	}
	if got := strings.TrimSpace(mustEval(t, vm, "count bars with [xcor = -21]")); got != "1" {
		t.Fatalf("MIDI 0 bars %s", got)
	}
	if got := strings.TrimSpace(mustEval(t, vm, "count bars with [xcor = 23]")); got != "1" {
		t.Fatalf("MIDI 44 bars %s output %q", got, vm.Output())
	}
	if got := strings.TrimSpace(mustEval(t, vm, "count bars with [xcor = 106]")); got != "1" {
		t.Fatalf("MIDI 127 bars %s", got)
	}
	if got := strings.TrimSpace(mustEval(t, vm, "count bars with [xcor = -11]")); got != "1" {
		t.Fatalf("MIDI 10 bars %s", got)
	}
	if got := strings.TrimSpace(mustEval(t, vm, "max [ycor] of bars >= max-pycor + 0.5")); got != "false" {
		t.Fatalf("a bar crossed the top edge: %s", got)
	}
	top := strings.TrimSpace(mustEval(t, vm, "max [ycor] of bars"))
	if _, err := vm.ExecuteLine("set look-ahead 2"); err != nil {
		t.Fatal(err)
	}
	if _, err := vm.Call("refresh-roll"); err != nil {
		t.Fatalf("short look-ahead: %v (top was %s)", err, top)
	}
	// MIDI 2 is D, a white key. MIDI 1 is C#, black on the upper rows.
	// The bottom row of every key stays white, including MIDI 127.
	white := strings.TrimSpace(mustEval(t, vm, "[pcolor] of patch -19 3"))
	black := strings.TrimSpace(mustEval(t, vm, "[pcolor] of patch -20 3"))
	if black != "0" || white == "0" {
		t.Fatalf("keyboard colors D %s C# %s", white, black)
	}
	high := strings.TrimSpace(mustEval(t, vm, "[pcolor] of patch 106 0"))
	if high == "0" {
		t.Fatalf("MIDI 127 key pcolor %s", high)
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

func TestPianorollGroupsFromManifest(t *testing.T) {
	note := midiFile(0, 480, midiTrack(
		midiEv{0, []byte{0x90, 60, 80}},
		midiEv{480, []byte{0x80, 60, 0}},
		midiEv{0, []byte{0xFF, 0x2F, 0x00}},
	))
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/assets/midi/manifest.json":
			_, _ = w.Write([]byte(`{"groups":[{"slug":"waltz","label":"Waltz"},{"slug":"foxtrot","label":"fox trot"}]}`))
		case "/assets/midi/waltz/manifest.json":
			_, _ = w.Write([]byte(`{"files":["waltz.mid"]}`))
		case "/assets/midi/waltz/waltz.mid":
			_, _ = w.Write(note)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	t.Setenv("GONETLOGO_MIDI_BASE", srv.URL+"/assets/")
	t.Setenv("VITE_MIDI_BASE", "")
	t.Setenv("GONETLOGO_MIDI_ALLOWED_HOSTS", "")

	model := loadModel(t, "gnl/Pianoroll.nlogox")
	vm, err := model.NewVM(1)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := vm.Call("setup"); err != nil {
		t.Fatalf("setup: %v\n%s", err, vm.Output())
	}
	if got := strings.TrimSpace(mustEval(t, vm, "folder")); got != "Waltz" {
		t.Fatalf("default folder %q output %q", got, vm.Output())
	}
	over := vm.ChooserOverlays()["folder"]
	if len(over.Items) != 2 || over.Items[0] != "Waltz" || over.Items[1] != "fox trot" || over.Current != 0 {
		t.Fatalf("folder menu %+v", over)
	}
	if got := strings.TrimSpace(mustEval(t, vm, "song-file")); got != "waltz.mid" {
		t.Fatalf("file %q output %q", got, vm.Output())
	}
	if got := strings.TrimSpace(mustEval(t, vm, "midi-folder")); got != "midi/waltz" {
		t.Fatalf("slug %q", got)
	}
}

func manifestJSON(files []string) []byte {
	body, err := json.Marshal(map[string][]string{"files": files})
	if err != nil {
		panic(err)
	}
	return body
}

func first(items []string) string {
	if len(items) == 0 {
		return ""
	}
	return items[0]
}

func last(items []string) string {
	if len(items) == 0 {
		return ""
	}
	return items[len(items)-1]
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

func TestPianorollV3SchedulesAheadWithoutDoubling(t *testing.T) {
	// 120 bpm. Notes at 0, 0.4s, and 1.2s. A drum on channel 9 at 0.5s.
	// Sustain on this track should mark the summary.
	body := midiFile(0, 480, midiTrack(
		midiEv{0, []byte{0xB0, 64, 127}},
		midiEv{0, []byte{0x90, 60, 100}},
		midiEv{192, []byte{0x80, 60, 0}},
		midiEv{0, []byte{0x90, 64, 90}},
		midiEv{192, []byte{0x80, 64, 0}},
		midiEv{0, []byte{0x99, 38, 110}},
		midiEv{48, []byte{0x89, 38, 0}},
		midiEv{720, []byte{0x90, 67, 80}},
		midiEv{480, []byte{0x80, 67, 0}},
		midiEv{0, []byte{0xB0, 64, 0}},
		midiEv{0, []byte{0xFF, 0x2F, 0x00}},
	))
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/assets/midi/foxtrot/manifest.json":
			_, _ = w.Write([]byte(`{"files":["ahead.mid"]}`))
		case "/assets/midi/foxtrot/ahead.mid":
			_, _ = w.Write(body)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	t.Setenv("GONETLOGO_MIDI_BASE", srv.URL+"/assets/")
	t.Setenv("VITE_MIDI_BASE", "")
	t.Setenv("GONETLOGO_MIDI_ALLOWED_HOSTS", "")
	model := loadModel(t, "gnl/PianorollV3.nlogox")
	vm, err := model.NewVM(1)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := vm.Call("setup"); err != nil {
		t.Fatalf("setup: %v\n%s", err, vm.Output())
	}
	var reverb, vibrato bool
	for _, ev := range vm.SoundsSince(0) {
		if ev.Kind == "set-reverb" && ev.Note == 1 && ev.Velocity == 30 {
			reverb = true
		}
		if ev.Kind == "set-vibrato" && ev.Note == 1 && ev.Velocity == 50 {
			vibrato = true
		}
	}
	if !reverb || !vibrato {
		t.Fatalf("setup did not arm reverb and vibrato: %+v", vm.SoundsSince(0))
	}
	if _, err := vm.Call("load-path", Str(srv.URL+"/assets/midi/foxtrot/ahead.mid")); err != nil {
		t.Fatalf("load: %v\n%s", err, vm.Output())
	}
	var preloaded, drums bool
	for _, ev := range vm.SoundsSince(0) {
		if ev.Kind == "preload" && ev.Instrument == 0 {
			preloaded = true
		}
		if ev.Kind == "preload" && ev.Drum == -1 {
			drums = true
		}
	}
	if !preloaded || !drums {
		t.Fatal("song did not preload piano and drums")
	}
	summary := strings.TrimSpace(mustEval(t, vm, "track-summary"))
	if !strings.Contains(summary, "[sustain]") {
		t.Fatalf("track summary missing pedal marker: %q", summary)
	}
	menu := vm.ChooserOverlays()["edit-track"].Items
	if len(menu) != 1 || !strings.Contains(menu[0], "[sustain]") {
		t.Fatalf("track menu %+v", menu)
	}
	seq := vm.SoundSeq()
	if _, err := vm.Call("go"); err != nil {
		t.Fatalf("go: %v\n%s", err, vm.Output())
	}
	var early, late, drumDelay float64
	var sawDrum bool
	for _, ev := range vm.SoundsSince(seq) {
		switch ev.Kind {
		case "play-note-expressive":
			if ev.Note == 67 {
				late++
			} else {
				early++
			}
		case "play-drum-later":
			sawDrum = true
			drumDelay = ev.Delay
		}
	}
	// The 1.5s audio buffer reaches the note at 1.2s on the first go.
	if early < 2 || late != 1 {
		t.Fatalf("horizon early %v late %v events %+v", early, late, vm.SoundsSince(seq))
	}
	if !sawDrum || drumDelay < 0.2 {
		t.Fatalf("drum delay %v", drumDelay)
	}
	seq = vm.SoundSeq()
	if _, err := vm.Call("go"); err != nil {
		t.Fatal(err)
	}
	for _, ev := range vm.SoundsSince(seq) {
		if ev.Kind == "play-note-expressive" && (ev.Note == 60 || ev.Note == 64 || ev.Note == 67) {
			t.Fatalf("note emitted twice: %+v", ev)
		}
	}
}

func TestPianorollV3RepeatedPitchStaysContinuous(t *testing.T) {
	// Sixteen middle C eighth notes, 0.25s apart, each 0.2s long. A 0.75s
	// lookahead used to schedule the later C and cancel the earlier one
	// before it sounded, so the roll went silent between bursts.
	var evs []midiEv
	for i := 0; i < 16; i++ {
		on := 48
		if i == 0 {
			on = 0
		}
		evs = append(evs,
			midiEv{on, []byte{0x90, 60, 100}},
			midiEv{192, []byte{0x80, 60, 0}},
		)
	}
	evs = append(evs, midiEv{0, []byte{0xFF, 0x2F, 0x00}})
	body := midiFile(0, 480, midiTrack(evs...))
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/assets/midi/foxtrot/manifest.json":
			_, _ = w.Write([]byte(`{"files":["repeat.mid"]}`))
		case "/assets/midi/foxtrot/repeat.mid":
			_, _ = w.Write(body)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	t.Setenv("GONETLOGO_MIDI_BASE", srv.URL+"/assets/")
	t.Setenv("VITE_MIDI_BASE", "")
	t.Setenv("GONETLOGO_MIDI_ALLOWED_HOSTS", "")
	model := loadModel(t, "gnl/PianorollV3.nlogox")
	vm, err := model.NewVM(1)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := vm.Call("setup"); err != nil {
		t.Fatalf("setup: %v\n%s", err, vm.Output())
	}
	if _, err := vm.Call("load-path", Str(srv.URL+"/assets/midi/foxtrot/repeat.mid")); err != nil {
		t.Fatalf("load: %v\n%s", err, vm.Output())
	}
	type hit struct{ start, dur float64 }
	var hits []hit
	seq := vm.SoundSeq()
	for song := 0.0; song <= 4.2; song += 0.05 {
		if _, err := vm.ExecuteLine(fmt.Sprintf("set song-time %.4f", song)); err != nil {
			t.Fatal(err)
		}
		if _, err := vm.Call("play-due"); err != nil {
			t.Fatalf("play-due at %v: %v\n%s", song, err, vm.Output())
		}
		for _, ev := range vm.SoundsSince(seq) {
			if ev.Kind != "play-note-expressive" || ev.Note != 60 {
				continue
			}
			if ev.Duration > 0.25 {
				t.Fatalf("duration %.3f includes the wait (song %.2f delay %.3f)", ev.Duration, song, ev.Delay)
			}
			hits = append(hits, hit{start: song + ev.Delay, dur: ev.Duration})
		}
		seq = vm.SoundSeq()
	}
	if len(hits) != 16 {
		t.Fatalf("got %d notes, want 16: %+v", len(hits), hits)
	}
	for i, hit := range hits {
		want := float64(i) * 0.25
		if math.Abs(hit.start-want) > 0.02 {
			t.Fatalf("note %d starts at %.3f, want %.2f", i, hit.start, want)
		}
		if i > 0 {
			gap := hit.start - hits[i-1].start
			if gap > 0.3 || gap < 0.2 {
				t.Fatalf("gap %.3f between notes %d and %d", gap, i-1, i)
			}
		}
	}
}

func TestPianorollV3FitsEightyEightKeys(t *testing.T) {
	// The keyboard is the 88 piano keys, MIDI 21 (A0) to 108 (C8), with
	// xcor = note - 21. MIDI 0, 10, and 127 are outside it: they still
	// play, but they get no bar and must not cause an out-of-world error.
	// A note whose start is exactly the look-ahead horizon used to map to
	// max-pycor + 0.5, which is outside the world. A long note reaches
	// past that edge and has to be clipped there.
	// 480 ticks per quarter and the default 120 BPM make 960 ticks one second.
	// The MIDI 44 note starts at exactly 5 seconds, the default look-ahead.
	body := midiFile(0, 480, midiTrack(
		midiEv{0, []byte{0x90, 0, 80}},
		midiEv{0, []byte{0x90, 10, 90}},
		midiEv{0, []byte{0x90, 127, 70}},
		midiEv{480, []byte{0x80, 0, 0}},
		midiEv{0, []byte{0x80, 127, 0}},
		midiEv{4800 - 480, []byte{0x90, 44, 100}},
		midiEv{960, []byte{0x80, 44, 0}},
		midiEv{7680 - 5760, []byte{0x80, 10, 0}},
		midiEv{0, []byte{0xFF, 0x2F, 0x00}},
	))
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/assets/midi/foxtrot/manifest.json":
			_, _ = w.Write([]byte(`{"files":["wide.mid"]}`))
		case "/assets/midi/foxtrot/wide.mid":
			_, _ = w.Write(body)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	t.Setenv("GONETLOGO_MIDI_BASE", srv.URL+"/assets/")
	t.Setenv("VITE_MIDI_BASE", "")
	t.Setenv("GONETLOGO_MIDI_ALLOWED_HOSTS", "")

	model := loadModel(t, "gnl/PianorollV3.nlogox")
	v := model.View
	if v.MinPxcor != 0 || v.MaxPxcor != 87 || v.MinPycor != -6 || v.MaxPycor != 68 || v.PatchSize != 5 || v.W != 440 || v.H != 375 {
		t.Fatalf("world %+v", v)
	}
	if v.MaxPxcor-v.MinPxcor+1 > 256 || v.MaxPycor-v.MinPycor+1 > 256 {
		t.Fatalf("world exceeds MaxWorldSide: %+v", v)
	}
	vm, err := model.NewVM(1)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := vm.Call("setup"); err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(mustEval(t, vm, "look-ahead")); got != "5" {
		t.Fatalf("look-ahead %s", got)
	}
	if _, err := vm.Call("load-path", Str(srv.URL+"/assets/midi/foxtrot/wide.mid")); err != nil {
		t.Fatalf("load-path: %v", err)
	}
	for i := 0; i < 5; i++ {
		if _, err := vm.Call("go"); err != nil {
			t.Fatalf("go %d: %v", i, err)
		}
	}
	// The note at t = 5 sits on the horizon. Draw it there, then shrink
	// the look-ahead so an already spawned bar would be computed above
	// the new top.
	if _, err := vm.ExecuteLine("set song-time 0"); err != nil {
		t.Fatal(err)
	}
	if _, err := vm.Call("refresh-roll"); err != nil {
		t.Fatalf("horizon: %v\n%s", err, vm.Output())
	}
	if got := strings.TrimSpace(mustEval(t, vm, "count bars with [xcor < 0]")); got != "0" {
		t.Fatalf("bars left of A0: %s", got)
	}
	if got := strings.TrimSpace(mustEval(t, vm, "count bars with [xcor = 23]")); got != "1" {
		t.Fatalf("MIDI 44 bars %s output %q", got, vm.Output())
	}
	if got := strings.TrimSpace(mustEval(t, vm, "count bars with [xcor > 87]")); got != "0" {
		t.Fatalf("bars right of C8: %s", got)
	}
	if got := strings.TrimSpace(mustEval(t, vm, "count bars")); got != "1" {
		t.Fatalf("bars %s, want only the MIDI 44 bar", got)
	}
	if got := strings.TrimSpace(mustEval(t, vm, "max [ycor] of bars >= max-pycor + 0.5")); got != "false" {
		t.Fatalf("a bar crossed the top edge: %s", got)
	}
	top := strings.TrimSpace(mustEval(t, vm, "max [ycor] of bars"))
	if _, err := vm.ExecuteLine("set look-ahead 2"); err != nil {
		t.Fatal(err)
	}
	if _, err := vm.Call("refresh-roll"); err != nil {
		t.Fatalf("short look-ahead: %v (top was %s)", err, top)
	}
	// MIDI 23 (B0) is a white key at x 2. MIDI 22 (A#0) is black on the upper rows.
	// The bottom row of every key stays white, including MIDI 108 (C8) at x 87.
	white := strings.TrimSpace(mustEval(t, vm, "[pcolor] of patch 2 3"))
	black := strings.TrimSpace(mustEval(t, vm, "[pcolor] of patch 1 3"))
	if black != "0" || white == "0" {
		t.Fatalf("keyboard colors D %s C# %s", white, black)
	}
	high := strings.TrimSpace(mustEval(t, vm, "[pcolor] of patch 87 0"))
	if high == "0" {
		t.Fatalf("MIDI 108 key pcolor %s", high)
	}
	// The pedals are labelled on the floor below the keys.
	for _, want := range []struct {
		x     int
		label string
	}{{22, "Soft"}, {43, "Sostenuto"}, {65, "Sustain"}} {
		got := strings.TrimSpace(mustEval(t, vm, fmt.Sprintf("[plabel] of patch %d min-pycor", want.x)))
		if got != want.label {
			t.Fatalf("pedal label at x %d: %q, want %q", want.x, got, want.label)
		}
	}
}

func TestPianorollV3AudioBufferAndSingleTimerRead(t *testing.T) {
	// 120 bpm. Notes at 0 and 1.2s. With the old 0.75s audio buffer the
	// second note was not scheduled on the first go; with 1.5s it is.
	body := midiFile(0, 480, midiTrack(
		midiEv{0, []byte{0x90, 60, 100}},
		midiEv{96, []byte{0x80, 60, 0}},
		midiEv{1056, []byte{0x90, 67, 80}},
		midiEv{96, []byte{0x80, 67, 0}},
		midiEv{4800, []byte{0xFF, 0x2F, 0x00}},
	))
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/assets/midi/foxtrot/manifest.json":
			_, _ = w.Write([]byte(`{"files":["buffer.mid"]}`))
		case "/assets/midi/foxtrot/buffer.mid":
			_, _ = w.Write(body)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	t.Setenv("GONETLOGO_MIDI_BASE", srv.URL+"/assets/")
	t.Setenv("VITE_MIDI_BASE", "")
	t.Setenv("GONETLOGO_MIDI_ALLOWED_HOSTS", "")
	model := loadModel(t, "gnl/PianorollV3.nlogox")
	vm, err := model.NewVM(1)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := vm.Call("setup"); err != nil {
		t.Fatalf("setup: %v\n%s", err, vm.Output())
	}
	if got := strings.TrimSpace(mustEval(t, vm, "play-horizon")); got != "1.5" {
		t.Fatalf("play-horizon %s, want 1.5", got)
	}
	if _, err := vm.Call("load-path", Str(srv.URL+"/assets/midi/foxtrot/buffer.mid")); err != nil {
		t.Fatalf("load: %v\n%s", err, vm.Output())
	}
	seq := vm.SoundSeq()
	if _, err := vm.Call("go"); err != nil {
		t.Fatalf("go: %v\n%s", err, vm.Output())
	}
	var sawLater bool
	for _, ev := range vm.SoundsSince(seq) {
		if ev.Kind == "play-note-expressive" && ev.Note == 67 {
			sawLater = true
			if math.Abs(ev.Delay-1.2) > 0.05 {
				t.Fatalf("note at 1.2s scheduled with delay %.3f", ev.Delay)
			}
		}
	}
	if !sawLater {
		t.Fatalf("note at 1.2s not scheduled within the 1.5s audio buffer: %+v", vm.SoundsSince(seq))
	}

	// song-time must follow the wall clock: each go reads timer once, so
	// no slice of time is dropped between computing dt and moving the mark.
	for i := 0; i < 20; i++ {
		time.Sleep(5 * time.Millisecond)
		if _, err := vm.Call("go"); err != nil {
			t.Fatal(err)
		}
	}
	song, err := strconv.ParseFloat(strings.TrimSpace(mustEval(t, vm, "song-time")), 64)
	if err != nil {
		t.Fatal(err)
	}
	mark, err := strconv.ParseFloat(strings.TrimSpace(mustEval(t, vm, "clock-mark")), 64)
	if err != nil {
		t.Fatal(err)
	}
	// The mark is the timer value read by the latest go. With tempo 1,
	// song-time advances exactly as the mark does, so the gap between
	// them stays constant across ticks unless time is dropped.
	gap0 := mark - song
	for i := 0; i < 20; i++ {
		time.Sleep(5 * time.Millisecond)
		if _, err := vm.Call("go"); err != nil {
			t.Fatal(err)
		}
		song, _ = strconv.ParseFloat(strings.TrimSpace(mustEval(t, vm, "song-time")), 64)
		mark, _ = strconv.ParseFloat(strings.TrimSpace(mustEval(t, vm, "clock-mark")), 64)
		if math.Abs((mark-song)-gap0) > 1e-6 {
			t.Fatalf("song-time drifted from the clock: gap %.9f, want %.9f", mark-song, gap0)
		}
	}
}

func TestPianorollV3PedalsBelowKeyboardAndOutOfRangeNotes(t *testing.T) {
	// Notes below A0 (MIDI 21) and above C8 (MIDI 108) plus a sustain
	// press from 0.5s to 1.5s and a soft press from 1s to 2s.
	body := midiFile(0, 480, midiTrack(
		midiEv{0, []byte{0x90, 5, 90}},
		midiEv{0, []byte{0x90, 21, 90}},
		midiEv{0, []byte{0x90, 108, 90}},
		midiEv{0, []byte{0x90, 120, 90}},
		midiEv{480, []byte{0xB0, 64, 127}},
		midiEv{480, []byte{0xB0, 67, 127}},
		midiEv{480, []byte{0xB0, 64, 0}},
		midiEv{480, []byte{0x80, 5, 0}},
		midiEv{0, []byte{0x80, 21, 0}},
		midiEv{0, []byte{0x80, 108, 0}},
		midiEv{0, []byte{0x80, 120, 0}},
		midiEv{480, []byte{0xB0, 67, 0}},
		midiEv{960, []byte{0xFF, 0x2F, 0x00}},
	))
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/assets/midi/foxtrot/manifest.json":
			_, _ = w.Write([]byte(`{"files":["edges.mid"]}`))
		case "/assets/midi/foxtrot/edges.mid":
			_, _ = w.Write(body)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	t.Setenv("GONETLOGO_MIDI_BASE", srv.URL+"/assets/")
	t.Setenv("VITE_MIDI_BASE", "")
	t.Setenv("GONETLOGO_MIDI_ALLOWED_HOSTS", "")
	model := loadModel(t, "gnl/PianorollV3.nlogox")
	vm, err := model.NewVM(1)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := vm.Call("setup"); err != nil {
		t.Fatalf("setup: %v\n%s", err, vm.Output())
	}
	if _, err := vm.Call("load-path", Str(srv.URL+"/assets/midi/foxtrot/edges.mid")); err != nil {
		t.Fatalf("load: %v\n%s", err, vm.Output())
	}
	pedals := strings.TrimSpace(mustEval(t, vm, "song-pedals"))
	if !strings.Contains(pedals, "sustain") || !strings.Contains(pedals, "soft") {
		t.Fatalf("song-pedals %s", pedals)
	}
	seq := vm.SoundSeq()
	for _, song := range []float64{0, 0.6, 1.2, 1.6, 2.5} {
		if _, err := vm.ExecuteLine(fmt.Sprintf("set song-time %.2f", song)); err != nil {
			t.Fatal(err)
		}
		if _, err := vm.Call("refresh-roll"); err != nil {
			t.Fatalf("refresh-roll at %.2f: %v\n%s", song, err, vm.Output())
		}
		if _, err := vm.Call("play-due"); err != nil {
			t.Fatalf("play-due at %.2f: %v\n%s", song, err, vm.Output())
		}
	}
	if got := strings.TrimSpace(mustEval(t, vm, "count bars with [xcor < 0 or xcor > 87]")); got != "0" {
		t.Fatalf("bars outside the 88 keys: %s", got)
	}
	played := map[int]bool{}
	for _, ev := range vm.SoundsSince(seq) {
		if ev.Kind == "play-note-expressive" {
			played[ev.Note] = true
		}
	}
	for _, n := range []int{5, 21, 108, 120} {
		if !played[n] {
			t.Errorf("note %d was not scheduled to play", n)
		}
	}

	// Pedal colors: yellow (45) while down, brass (43) while up.
	colorAt := func(song float64, x int) string {
		if _, err := vm.ExecuteLine(fmt.Sprintf("set song-time %.2f", song)); err != nil {
			t.Fatal(err)
		}
		if _, err := vm.Call("refresh-roll"); err != nil {
			t.Fatalf("refresh-roll: %v\n%s", err, vm.Output())
		}
		return strings.TrimSpace(mustEval(t, vm, fmt.Sprintf("[pcolor] of patch %d -3", x)))
	}
	if got := colorAt(0.2, 65); got != "43" {
		t.Errorf("sustain before press: %s", got)
	}
	if got := colorAt(1.0, 65); got != "45" {
		t.Errorf("sustain while down: %s", got)
	}
	if got := colorAt(0.9, 22); got != "43" {
		t.Errorf("soft before press: %s", got)
	}
	if got := colorAt(1.2, 22); got != "45" {
		t.Errorf("soft while down: %s", got)
	}
	if got := colorAt(1.6, 65); got != "43" {
		t.Errorf("sustain after release: %s", got)
	}
	if got := colorAt(1.2, 43); got != "43" {
		t.Errorf("sostenuto unused: %s", got)
	}
}
