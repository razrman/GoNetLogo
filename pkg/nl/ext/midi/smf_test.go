package midi

import (
	"encoding/binary"
	"math"
	"strings"
	"testing"
)

func TestParseFormat0RunningStatusTempoAndProgram(t *testing.T) {
	// 120 bpm, 480 ticks per quarter. A quarter note is half a second.
	// The second note omits its status byte. A tempo meta sits between
	// the two pairs, which clears running status, so the third note
	// carries the status again. The program change selects violin.
	body := file(0, 480,
		track(
			ev{0, []byte{0xC0, 40}},
			ev{0, []byte{0x90, 60, 100}},
			ev{0, []byte{64, 80}},
			ev{480, []byte{60, 0}},
			ev{0, []byte{64, 0}},
			ev{0, metaTempo(250000)},
			ev{0, []byte{0x90, 67, 90}},
			ev{480, []byte{0x80, 67, 0}},
			ev{0, eot()},
		),
	)
	song, err := Parse(body)
	if err != nil {
		t.Fatal(err)
	}
	if song.Format != 0 || song.PPQ != 480 {
		t.Fatalf("format %d ppq %d", song.Format, song.PPQ)
	}
	if len(song.Notes) != 3 {
		t.Fatalf("notes %d", len(song.Notes))
	}
	want := []Note{
		{Start: 0, Duration: 0.5, Pitch: 60, Velocity: 100, Track: 0, Channel: 0, Program: 40},
		{Start: 0, Duration: 0.5, Pitch: 64, Velocity: 80, Track: 0, Channel: 0, Program: 40},
		{Start: 0.5, Duration: 0.25, Pitch: 67, Velocity: 90, Track: 0, Channel: 0, Program: 40},
	}
	for i, n := range want {
		assertNote(t, song.Notes[i], n)
	}
	if song.Tracks[0].Notes != 3 || song.Tracks[0].Program != 40 || ProgramName(0, song.Tracks[0].Program) != "VIOLIN" {
		t.Fatalf("track %+v", song.Tracks[0])
	}
	if len(song.Channels) != 1 || song.Channels[0].Index != 0 || song.Channels[0].Notes != 3 {
		t.Fatalf("channels %+v", song.Channels)
	}
}

func TestParseSustainExtendsTheNote(t *testing.T) {
	body := file(0, 480,
		track(
			ev{0, []byte{0xB0, 64, 127}},
			ev{0, []byte{0x90, 60, 100}},
			ev{480, []byte{0x80, 60, 0}},
			ev{480, []byte{0xB0, 64, 0}},
			ev{0, eot()},
		),
	)
	song, err := Parse(body)
	if err != nil {
		t.Fatal(err)
	}
	if len(song.Notes) != 1 {
		t.Fatalf("notes %+v", song.Notes)
	}
	assertNote(t, song.Notes[0], Note{Start: 0, Duration: 1, Pitch: 60, Velocity: 100, Program: 0})
}

func TestParseFormat1MergesTracks(t *testing.T) {
	body := file(1, 480,
		track(
			ev{0, metaTempo(500000)},
			ev{0, eot()},
		),
		track(
			ev{0, []byte{0x91, 48, 70}},
			ev{960, []byte{0x81, 48, 0}},
			ev{0, eot()},
		),
		track(
			ev{480, []byte{0x90, 72, 110}},
			ev{480, []byte{0x80, 72, 0}},
			ev{0, eot()},
		),
	)
	song, err := Parse(body)
	if err != nil {
		t.Fatal(err)
	}
	if len(song.Tracks) != 3 || song.Tracks[0].Notes != 0 || song.Tracks[1].Notes != 1 || song.Tracks[2].Notes != 1 {
		t.Fatalf("tracks %+v", song.Tracks)
	}
	if song.Tracks[1].Channel != 1 || song.Tracks[2].Channel != 0 {
		t.Fatalf("channels %+v %+v", song.Tracks[1], song.Tracks[2])
	}
	if len(song.Notes) != 2 {
		t.Fatalf("notes %+v", song.Notes)
	}
	assertNote(t, song.Notes[0], Note{Start: 0, Duration: 1, Pitch: 48, Velocity: 70, Track: 1, Channel: 1})
	assertNote(t, song.Notes[1], Note{Start: 0.5, Duration: 0.5, Pitch: 72, Velocity: 110, Track: 2, Channel: 0})
}

func TestParseDrumsAndHangingNote(t *testing.T) {
	body := file(0, 480,
		track(
			ev{0, []byte{0x99, 36, 120}},
			ev{480, eot()},
		),
	)
	song, err := Parse(body)
	if err != nil {
		t.Fatal(err)
	}
	if len(song.Notes) != 1 || song.Notes[0].Channel != 9 || song.Notes[0].Duration != 0.5 {
		t.Fatalf("notes %+v", song.Notes)
	}
	if !song.Tracks[0].DrumKit || ProgramName(9, 0) != "STANDARD DRUM KIT" {
		t.Fatalf("track %+v", song.Tracks[0])
	}
}

func TestParseSostenutoPitchBendAndExpression(t *testing.T) {
	// 120 bpm, 480 ppq. A quarter note is 0.5s.
	// Sostenuto captures the C that is already down and ignores the E
	// played after the pedal. Pitch bend up by half the default range is
	// +100 cents. RPN 0 then widens the range to 7 semitones. CC7 drops
	// the channel level. The soft pedal marks the G.
	body := file(0, 480,
		track(
			ev{0, []byte{0x90, 60, 100}},
			ev{1, []byte{0xB0, 66, 127}},
			ev{479, []byte{0x80, 60, 0}},
			ev{0, []byte{0x90, 64, 80}},
			ev{480, []byte{0x80, 64, 0}},
			ev{0, []byte{0xB0, 66, 0}},
			ev{1, []byte{0xB0, 101, 0}},
			ev{0, []byte{0xB0, 100, 0}},
			ev{0, []byte{0xB0, 6, 7}},
			ev{1, []byte{0xE0, 0x00, 0x60}},
			ev{0, []byte{0xB0, 7, 50}},
			ev{0, []byte{0xB0, 67, 127}},
			ev{0, []byte{0x90, 67, 90}},
			ev{480, []byte{0x80, 67, 0}},
			ev{0, eot()},
		),
	)
	song, err := Parse(body)
	if err != nil {
		t.Fatal(err)
	}
	if len(song.Notes) != 3 {
		t.Fatalf("notes %+v", song.Notes)
	}
	// C is held by sostenuto until the pedal release at 1.0s.
	assertNote(t, song.Notes[0], Note{Start: 0, Duration: 1, Pitch: 60, Velocity: 100, Level: 1, Soft: 1})
	assertNote(t, song.Notes[1], Note{Start: 0.5, Duration: 0.5, Pitch: 64, Velocity: 80, Level: 1, Soft: 1})
	if song.Notes[2].Pitch != 67 || song.Notes[2].Soft < 0.7 || song.Notes[2].Soft > 0.75 {
		t.Fatalf("soft note %+v", song.Notes[2])
	}
	if math.Abs(song.Notes[2].Level-0.5) > 1e-9 {
		t.Fatalf("level %+v", song.Notes[2])
	}
	if math.Abs(song.Notes[2].Bend-350) > 1 {
		t.Fatalf("wide bend %+v", song.Notes[2])
	}
	var sawSost, sawSoft bool
	for _, p := range song.Pedals {
		if p.Kind == "sostenuto" && math.Abs(p.End-1) < 1e-9 {
			sawSost = true
		}
		if p.Kind == "soft" {
			sawSoft = true
		}
	}
	if !sawSost || !sawSoft {
		t.Fatalf("pedals %+v", song.Pedals)
	}
	if len(song.Tracks[0].Pedals) != 2 || song.Tracks[0].Pedals[0] != "soft" || song.Tracks[0].Pedals[1] != "sostenuto" {
		t.Fatalf("track pedals %+v", song.Tracks[0].Pedals)
	}
	bend, mod, level, soft := song.ExpressionAt(1.6, 0)
	if math.Abs(bend-350) > 1 || mod != 0 || math.Abs(level-0.5) > 1e-9 || soft < 0.7 {
		t.Fatalf("at 1.2s bend %v mod %d level %v soft %v", bend, mod, level, soft)
	}
}

func TestParseSustainStillExtendsAndPianoKeyUpDoesNot(t *testing.T) {
	held := file(0, 480, track(
		ev{0, []byte{0x90, 60, 100}},
		ev{200, []byte{0x80, 60, 0}},
		ev{40, []byte{0xB0, 64, 127}},
		ev{240, []byte{0x90, 64, 90}},
		ev{240, []byte{0x80, 64, 0}},
		ev{240, []byte{0xB0, 64, 0}},
		ev{0, eot()},
	))
	song, err := Parse(held)
	if err != nil {
		t.Fatal(err)
	}
	// The E is released while the damper is down, so it lasts until pedal-up.
	if len(song.Notes) != 2 || math.Abs(song.Notes[1].Duration-0.5) > 1e-9 || math.Abs(song.Notes[1].Start-0.5) > 1e-9 {
		t.Fatalf("pedaled %+v", song.Notes)
	}
	// The C was released before the pedal, so its duration stays the key time.
	if math.Abs(song.Notes[0].Duration-(200.0/960.0)) > 1e-9 {
		t.Fatalf("unpedaled %+v", song.Notes[0])
	}
}

func TestParseRejectsBadFiles(t *testing.T) {
	if _, err := Parse([]byte("not midi")); err == nil {
		t.Fatal("accepted garbage")
	}
	smpte := file(0, 480, track(ev{0, eot()}))
	binary.BigEndian.PutUint16(smpte[12:14], 0xE250)
	if _, err := Parse(smpte); err == nil || !strings.Contains(err.Error(), "SMPTE") {
		t.Fatalf("smpte: %v", err)
	}
	fmt2 := file(2, 480, track(ev{0, eot()}))
	if _, err := Parse(fmt2); err == nil || !strings.Contains(err.Error(), "format 2") {
		t.Fatalf("format 2: %v", err)
	}
	// A data byte after a meta event is not running status.
	broken := file(0, 480, track(
		ev{0, []byte{0x90, 60, 100}},
		ev{10, metaTempo(500000)},
		ev{10, []byte{60, 0}},
		ev{0, eot()},
	))
	if _, err := Parse(broken); err == nil {
		t.Fatal("running status survived a meta event")
	}
}

func assertNote(t *testing.T, got, want Note) {
	t.Helper()
	if want.Level == 0 && want.Soft == 0 {
		want.Level = 1
		want.Soft = 1
	}
	if math.Abs(got.Start-want.Start) > 1e-9 || math.Abs(got.Duration-want.Duration) > 1e-9 ||
		got.Pitch != want.Pitch || got.Velocity != want.Velocity || got.Track != want.Track ||
		got.Channel != want.Channel || got.Program != want.Program ||
		math.Abs(got.Bend-want.Bend) > 1e-6 || got.Mod != want.Mod ||
		math.Abs(got.Level-want.Level) > 1e-6 || math.Abs(got.Soft-want.Soft) > 1e-6 {
		t.Fatalf("note %+v, want %+v", got, want)
	}
}

type ev struct {
	delta int
	data  []byte
}

func file(format, ppq int, tracks ...[]byte) []byte {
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

func track(events ...ev) []byte {
	var body []byte
	for _, e := range events {
		body = append(body, vlq(e.delta)...)
		body = append(body, e.data...)
	}
	out := []byte("MTrk")
	var n [4]byte
	binary.BigEndian.PutUint32(n[:], uint32(len(body)))
	out = append(out, n[:]...)
	return append(out, body...)
}

func vlq(n int) []byte {
	if n < 0 {
		panic("negative delta")
	}
	var buf [4]byte
	buf[3] = byte(n & 0x7F)
	n >>= 7
	i := 3
	for n > 0 {
		i--
		buf[i] = byte(n&0x7F) | 0x80
		n >>= 7
	}
	return append([]byte{}, buf[i:]...)
}

func metaTempo(us int) []byte {
	return []byte{0xFF, 0x51, 0x03, byte(us >> 16), byte(us >> 8), byte(us)}
}

func eot() []byte { return []byte{0xFF, 0x2F, 0x00} }
