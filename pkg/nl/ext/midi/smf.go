// Package midi reads Standard MIDI Files for the midi extension.
//
// The parser accepts format 0 and format 1. It understands running
// status, tempo meta events, note on and note off (including note-on
// with velocity 0), program changes, pitch bend, and the channel
// controllers a piano roll needs: modulation (1), volume (7),
// expression (11), sustain (64), sostenuto (66), soft (67), and the
// pitch-bend range RPN (0). Time is seconds from the start of the file.
// Format 2 and SMPTE division are refused: player-piano rolls and
// ordinary scores use ticks per quarter note.
//
// Sustain and sostenuto change note durations. A key released while
// the damper is down lasts until the damper comes up. Sostenuto holds
// only the keys that were already down when it was pressed. Soft,
// volume, expression, modulation, and pitch bend are recorded on the
// note and as a timed control list so the client can schedule them.
package midi

import (
	"encoding/binary"
	"fmt"
	"sort"
)

// Note is one sounding note. Start and Duration are seconds. Duration
// already includes sustain and sostenuto: a note held by a pedal lasts
// until that pedal releases it. Track and Channel are zero-based.
// Program is the General MIDI program in effect at the attack, 0 through
// 127. Channel 9 is the drum kit.
//
// Bend is the pitch bend at the attack, in cents. Mod is the mod wheel,
// 0–127. Level is CC7/100 × CC11/127 (1 at the General MIDI defaults).
// Soft is 1, or about 0.72 while the soft pedal is down at the attack.
type Note struct {
	Start    float64
	Duration float64
	Pitch    int
	Velocity int
	Track    int
	Channel  int
	Program  int
	Bend     float64
	Mod      int
	Level    float64
	Soft     float64
}

// Track is one SMF track. Channel is the channel that has the most notes.
// Program is the program those notes use most often. A track with no
// notes reports program 0 and channel 0. Pedals names the pedals this
// track itself transmits, in the order sustain, soft, sostenuto.
type Track struct {
	Index   int
	Notes   int
	Program int
	Channel int
	DrumKit bool
	Pedals  []string
}

// Channel is one MIDI channel across every track.
type Channel struct {
	Index   int
	Notes   int
	Program int
	DrumKit bool
}

// Control is one channel change after the attack of a song. Kind is
// "bend" (cents), "mod" (0–127), or "level" (CC7 × CC11, 1 at the defaults).
type Control struct {
	Time    float64
	Channel int
	Track   int
	Kind    string
	Value   float64
}

// PedalSpan is one press of sustain, soft, or sostenuto. End is the
// release, or the end of the file when the pedal is still down.
type PedalSpan struct {
	Start   float64
	End     float64
	Channel int
	Track   int
	Kind    string
}

// Song is a parsed Standard MIDI File, notes sorted by start time.
type Song struct {
	Format   int
	PPQ      int
	Notes    []Note
	Tracks   []Track
	Channels []Channel
	Controls []Control
	Pedals   []PedalSpan
}

type rawEvent struct {
	tick  int
	track int
	seq   int
	kind  int
	ch    int
	a     int
	b     int
}

const (
	kindTempo = iota
	kindProgram
	kindControl
	kindBend
	kindNoteOff
	kindNoteOn
)

// Parse reads a format 0 or format 1 Standard MIDI File.
func Parse(data []byte) (*Song, error) {
	if len(data) < 14 || string(data[0:4]) != "MThd" {
		return nil, fmt.Errorf("midi: not a Standard MIDI File")
	}
	hlen := int(binary.BigEndian.Uint32(data[4:8]))
	if hlen < 6 || 8+hlen > len(data) {
		return nil, fmt.Errorf("midi: header is truncated")
	}
	format := int(binary.BigEndian.Uint16(data[8:10]))
	ntrks := int(binary.BigEndian.Uint16(data[10:12]))
	division := int(binary.BigEndian.Uint16(data[12:14]))
	if format != 0 && format != 1 {
		return nil, fmt.Errorf("midi: format %d is not supported", format)
	}
	if division&0x8000 != 0 || division == 0 {
		return nil, fmt.Errorf("midi: SMPTE time division is not supported")
	}
	pos := 8 + hlen
	var events []rawEvent
	seq := 0
	maxTick := 0
	for t := 0; t < ntrks; t++ {
		if pos+8 > len(data) || string(data[pos:pos+4]) != "MTrk" {
			return nil, fmt.Errorf("midi: track %d is missing", t)
		}
		tlen := int(binary.BigEndian.Uint32(data[pos+4 : pos+8]))
		pos += 8
		if tlen < 0 || pos+tlen > len(data) {
			return nil, fmt.Errorf("midi: track %d is truncated", t)
		}
		end := pos + tlen
		tick := 0
		status := byte(0)
		for pos < end {
			delta, n, err := readVLQ(data[pos:end])
			if err != nil {
				return nil, fmt.Errorf("midi: track %d: %w", t, err)
			}
			pos += n
			tick += delta
			if tick > maxTick {
				maxTick = tick
			}
			if pos >= end {
				return nil, fmt.Errorf("midi: track %d ended inside an event", t)
			}
			b := data[pos]
			if b >= 0xF0 {
				status = 0
				if b == 0xFF {
					pos++
					if pos >= end {
						return nil, fmt.Errorf("midi: track %d meta event is truncated", t)
					}
					mtype := data[pos]
					pos++
					ln, n, err := readVLQ(data[pos:end])
					if err != nil {
						return nil, fmt.Errorf("midi: track %d: %w", t, err)
					}
					pos += n
					if pos+ln > end {
						return nil, fmt.Errorf("midi: track %d meta event is truncated", t)
					}
					payload := data[pos : pos+ln]
					pos += ln
					if mtype == 0x2F {
						break
					}
					if mtype == 0x51 && len(payload) == 3 {
						us := int(payload[0])<<16 | int(payload[1])<<8 | int(payload[2])
						if us > 0 {
							events = append(events, rawEvent{tick: tick, track: t, seq: seq, kind: kindTempo, a: us})
							seq++
						}
					}
					continue
				}
				if b == 0xF0 || b == 0xF7 {
					pos++
					ln, n, err := readVLQ(data[pos:end])
					if err != nil {
						return nil, fmt.Errorf("midi: track %d: %w", t, err)
					}
					pos += n
					if pos+ln > end {
						return nil, fmt.Errorf("midi: track %d sysex is truncated", t)
					}
					pos += ln
					continue
				}
				return nil, fmt.Errorf("midi: track %d has system byte %02X", t, b)
			}
			var st byte
			if b&0x80 != 0 {
				st = b
				status = b
				pos++
			} else {
				if status < 0x80 || status >= 0xF0 {
					return nil, fmt.Errorf("midi: track %d has running status with no previous status", t)
				}
				st = status
			}
			need := 2
			if st&0xF0 == 0xC0 || st&0xF0 == 0xD0 {
				need = 1
			}
			if pos+need > end {
				return nil, fmt.Errorf("midi: track %d event is truncated", t)
			}
			a := int(data[pos])
			bb := 0
			if need == 2 {
				bb = int(data[pos+1])
			}
			pos += need
			ch := int(st & 0x0F)
			switch st & 0xF0 {
			case 0x90:
				if bb == 0 {
					events = append(events, rawEvent{tick: tick, track: t, seq: seq, kind: kindNoteOff, ch: ch, a: a})
				} else {
					events = append(events, rawEvent{tick: tick, track: t, seq: seq, kind: kindNoteOn, ch: ch, a: a, b: bb})
				}
				seq++
			case 0x80:
				events = append(events, rawEvent{tick: tick, track: t, seq: seq, kind: kindNoteOff, ch: ch, a: a})
				seq++
			case 0xB0:
				events = append(events, rawEvent{tick: tick, track: t, seq: seq, kind: kindControl, ch: ch, a: a, b: bb})
				seq++
			case 0xC0:
				events = append(events, rawEvent{tick: tick, track: t, seq: seq, kind: kindProgram, ch: ch, a: a})
				seq++
			case 0xE0:
				events = append(events, rawEvent{tick: tick, track: t, seq: seq, kind: kindBend, ch: ch, a: a, b: bb})
				seq++
			}
		}
		pos = end
	}
	return buildSong(format, division, ntrks, maxTick, events), nil
}

func readVLQ(b []byte) (int, int, error) {
	n := 0
	for i := 0; i < len(b) && i < 4; i++ {
		n = (n << 7) | int(b[i]&0x7F)
		if b[i]&0x80 == 0 {
			return n, i + 1, nil
		}
	}
	if len(b) == 0 {
		return 0, 0, fmt.Errorf("variable-length quantity is truncated")
	}
	return 0, 0, fmt.Errorf("variable-length quantity is too long")
}

type tempoPoint struct {
	tick int
	uspq int
}

func buildSong(format, ppq, ntrks, endTick int, events []rawEvent) *Song {
	sortEvents(events)
	tempos := []tempoPoint{{tick: 0, uspq: 500000}}
	for _, e := range events {
		if e.kind != kindTempo {
			continue
		}
		if len(tempos) > 0 && tempos[len(tempos)-1].tick == e.tick {
			tempos[len(tempos)-1].uspq = e.a
			continue
		}
		tempos = append(tempos, tempoPoint{tick: e.tick, uspq: e.a})
	}
	secAt := func(tick int) float64 {
		sec := 0.0
		prev := 0
		us := 500000
		for _, p := range tempos {
			if p.tick >= tick {
				break
			}
			if p.tick > prev {
				sec += float64(p.tick-prev) * float64(us) / float64(ppq) / 1e6
				prev = p.tick
			}
			us = p.uspq
		}
		sec += float64(tick-prev) * float64(us) / float64(ppq) / 1e6
		return sec
	}

	type sounding struct {
		start   float64
		vel     int
		track   int
		program int
		bend    float64
		mod     int
		level   float64
		soft    float64
		// released is a key-up. sustainHold and sostenutoHold keep it sounding.
		released      bool
		sustainHold   bool
		sostenutoHold bool
	}
	type chState struct {
		program   int
		sustain   bool
		sostenuto bool
		soft      bool
		cc7       int
		cc11      int
		mod       int
		bend      int
		bendSemi  int
		bendCent  int
		rpnMSB    int
		rpnLSB    int
		on        map[int]*sounding
		openPedal map[string]*PedalSpan
		last      map[string]float64
	}
	chs := make([]chState, 16)
	for i := range chs {
		chs[i] = chState{
			cc7:       100,
			cc11:      127,
			bend:      8192,
			bendSemi:  2,
			rpnMSB:    127,
			rpnLSB:    127,
			on:        map[int]*sounding{},
			openPedal: map[string]*PedalSpan{},
			last:      map[string]float64{"bend": 0, "mod": 0, "level": 1},
		}
	}
	var notes []Note
	var controls []Control
	var pedals []PedalSpan
	trackPedal := make([]map[string]bool, ntrks)
	for i := range trackPedal {
		trackPedal[i] = map[string]bool{}
	}
	markPedal := func(track int, kind string) {
		if track >= 0 && track < len(trackPedal) {
			trackPedal[track][kind] = true
		}
	}
	bendCents := func(st *chState) float64 {
		return float64(st.bend-8192) / 8192.0 * float64(st.bendSemi*100+st.bendCent)
	}
	channelLevel := func(st *chState) float64 {
		return float64(st.cc7) / 100.0 * float64(st.cc11) / 127.0
	}
	softFactor := func(st *chState) float64 {
		if st.soft {
			return 0.72
		}
		return 1
	}
	emit := func(st *chState, ch, track int, kind string, value, when float64) {
		if prev, ok := st.last[kind]; ok && prev == value {
			return
		}
		st.last[kind] = value
		controls = append(controls, Control{Time: when, Channel: ch, Track: track, Kind: kind, Value: value})
	}
	pedalDown := func(st *chState, ch, track int, kind string, down bool, when float64) {
		markPedal(track, kind)
		open := st.openPedal[kind]
		if down && open == nil {
			st.openPedal[kind] = &PedalSpan{Start: when, Channel: ch, Track: track, Kind: kind}
			return
		}
		if !down && open != nil {
			open.End = when
			if open.End < open.Start {
				open.End = open.Start
			}
			pedals = append(pedals, *open)
			delete(st.openPedal, kind)
		}
	}
	var endNote func(ch, pitch int, when float64)
	endNote = func(ch, pitch int, when float64) {
		s := chs[ch].on[pitch]
		if s == nil {
			return
		}
		dur := when - s.start
		if dur > 0 && pitch >= 0 && pitch <= 127 && s.vel > 0 {
			notes = append(notes, Note{
				Start:    s.start,
				Duration: dur,
				Pitch:    pitch,
				Velocity: s.vel,
				Track:    s.track,
				Channel:  ch,
				Program:  s.program,
				Bend:     s.bend,
				Mod:      s.mod,
				Level:    s.level,
				Soft:     s.soft,
			})
		}
		delete(chs[ch].on, pitch)
	}
	for _, e := range events {
		if e.kind == kindTempo {
			continue
		}
		when := secAt(e.tick)
		st := &chs[e.ch]
		switch e.kind {
		case kindProgram:
			if e.a >= 0 && e.a <= 127 {
				st.program = e.a
			}
		case kindBend:
			st.bend = e.a + e.b*128
			if st.bend < 0 {
				st.bend = 0
			}
			if st.bend > 16383 {
				st.bend = 16383
			}
			emit(st, e.ch, e.track, "bend", bendCents(st), when)
		case kindControl:
			switch e.a {
			case 1:
				st.mod = clamp7(e.b)
				emit(st, e.ch, e.track, "mod", float64(st.mod), when)
			case 7:
				st.cc7 = clamp7(e.b)
				emit(st, e.ch, e.track, "level", channelLevel(st), when)
			case 11:
				st.cc11 = clamp7(e.b)
				emit(st, e.ch, e.track, "level", channelLevel(st), when)
			case 64:
				down := e.b >= 64
				pedalDown(st, e.ch, e.track, "sustain", down, when)
				if st.sustain && !down {
					for pitch, s := range st.on {
						if s.sustainHold {
							s.sustainHold = false
							if s.released && !s.sostenutoHold {
								endNote(e.ch, pitch, when)
							}
						}
					}
				}
				st.sustain = down
			case 66:
				down := e.b >= 64
				pedalDown(st, e.ch, e.track, "sostenuto", down, when)
				if !st.sostenuto && down {
					for _, s := range st.on {
						if !s.released {
							s.sostenutoHold = true
						}
					}
				}
				if st.sostenuto && !down {
					for pitch, s := range st.on {
						if s.sostenutoHold {
							s.sostenutoHold = false
							if s.released && !s.sustainHold {
								endNote(e.ch, pitch, when)
							}
						}
					}
				}
				st.sostenuto = down
			case 67:
				down := e.b >= 64
				pedalDown(st, e.ch, e.track, "soft", down, when)
				st.soft = down
			case 100:
				st.rpnLSB = clamp7(e.b)
			case 101:
				st.rpnMSB = clamp7(e.b)
			case 6:
				if st.rpnMSB == 0 && st.rpnLSB == 0 {
					st.bendSemi = clamp7(e.b)
					emit(st, e.ch, e.track, "bend", bendCents(st), when)
				}
			case 38:
				if st.rpnMSB == 0 && st.rpnLSB == 0 {
					st.bendCent = clamp7(e.b)
					emit(st, e.ch, e.track, "bend", bendCents(st), when)
				}
			}
		case kindNoteOff:
			s := st.on[e.a]
			if s == nil {
				continue
			}
			s.released = true
			if st.sustain {
				s.sustainHold = true
			}
			if s.sustainHold || s.sostenutoHold {
				continue
			}
			endNote(e.ch, e.a, when)
		case kindNoteOn:
			if prev := st.on[e.a]; prev != nil {
				endNote(e.ch, e.a, when)
			}
			st.on[e.a] = &sounding{
				start:   when,
				vel:     e.b,
				track:   e.track,
				program: st.program,
				bend:    bendCents(st),
				mod:     st.mod,
				level:   channelLevel(st),
				soft:    softFactor(st),
			}
		}
	}
	endSec := secAt(endTick)
	for ch := range chs {
		for pitch := range chs[ch].on {
			endNote(ch, pitch, endSec)
		}
		for _, open := range chs[ch].openPedal {
			if open == nil {
				continue
			}
			open.End = endSec
			if open.End < open.Start {
				open.End = open.Start
			}
			pedals = append(pedals, *open)
		}
	}
	sortNotes(notes)
	sort.SliceStable(pedals, func(i, j int) bool {
		if pedals[i].Start != pedals[j].Start {
			return pedals[i].Start < pedals[j].Start
		}
		return pedals[i].Kind < pedals[j].Kind
	})
	song := &Song{Format: format, PPQ: ppq, Notes: notes, Tracks: make([]Track, ntrks), Controls: controls, Pedals: pedals}
	for i := range song.Tracks {
		song.Tracks[i].Index = i
	}
	type progKey struct{ ch, prog int }
	trackProg := make([]map[progKey]int, ntrks)
	chProg := make([]map[int]int, 16)
	chNotes := make([]int, 16)
	for i := range trackProg {
		trackProg[i] = map[progKey]int{}
	}
	for i := range chProg {
		chProg[i] = map[int]int{}
	}
	for _, n := range notes {
		if n.Track >= 0 && n.Track < ntrks {
			song.Tracks[n.Track].Notes++
			trackProg[n.Track][progKey{n.Channel, n.Program}]++
		}
		chNotes[n.Channel]++
		chProg[n.Channel][n.Program]++
	}
	for i := range song.Tracks {
		bestN := 0
		bestCh := 0
		bestProg := 0
		for key, n := range trackProg[i] {
			if n > bestN || (n == bestN && (key.ch < bestCh || (key.ch == bestCh && key.prog < bestProg))) {
				bestN = n
				bestCh = key.ch
				bestProg = key.prog
			}
		}
		song.Tracks[i].Channel = bestCh
		song.Tracks[i].Program = bestProg
		song.Tracks[i].DrumKit = bestN > 0 && bestCh == 9
		song.Tracks[i].Pedals = pedalNames(trackPedal[i])
	}
	for ch := 0; ch < 16; ch++ {
		if chNotes[ch] == 0 {
			continue
		}
		bestN := 0
		bestProg := 0
		for prog, n := range chProg[ch] {
			if n > bestN || (n == bestN && prog < bestProg) {
				bestN = n
				bestProg = prog
			}
		}
		song.Channels = append(song.Channels, Channel{
			Index:   ch,
			Notes:   chNotes[ch],
			Program: bestProg,
			DrumKit: ch == 9,
		})
	}
	return song
}

func sortEvents(events []rawEvent) {
	sort.SliceStable(events, func(i, j int) bool {
		return eventLess(events[i], events[j])
	})
}

func eventLess(a, b rawEvent) bool {
	if a.tick != b.tick {
		return a.tick < b.tick
	}
	if a.kind != b.kind {
		return a.kind < b.kind
	}
	return a.seq < b.seq
}

func clamp7(n int) int {
	if n < 0 {
		return 0
	}
	if n > 127 {
		return 127
	}
	return n
}

func pedalNames(flags map[string]bool) []string {
	var names []string
	for _, kind := range []string{"sustain", "soft", "sostenuto"} {
		if flags[kind] {
			names = append(names, kind)
		}
	}
	return names
}

// ExpressionAt is the bend in cents, mod wheel, channel level, and soft
// factor in effect on channel ch at time t. Soft is about 0.72 while the
// soft pedal is down and 1 otherwise.
func (s *Song) ExpressionAt(t float64, ch int) (bend float64, mod int, level, soft float64) {
	level = 1
	soft = 1
	if s == nil {
		return 0, 0, 1, 1
	}
	for _, c := range s.Controls {
		if c.Time > t {
			break
		}
		if c.Channel != ch {
			continue
		}
		switch c.Kind {
		case "bend":
			bend = c.Value
		case "mod":
			mod = int(c.Value)
		case "level":
			level = c.Value
		}
	}
	for _, p := range s.Pedals {
		if p.Channel == ch && p.Kind == "soft" && p.Start <= t && t < p.End {
			soft = 0.72
		}
	}
	return bend, mod, level, soft
}

func sortNotes(notes []Note) {
	sort.SliceStable(notes, func(i, j int) bool {
		return noteLess(notes[i], notes[j])
	})
}

func noteLess(a, b Note) bool {
	if a.Start != b.Start {
		return a.Start < b.Start
	}
	if a.Track != b.Track {
		return a.Track < b.Track
	}
	if a.Channel != b.Channel {
		return a.Channel < b.Channel
	}
	return a.Pitch < b.Pitch
}
