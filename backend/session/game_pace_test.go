package session

import (
	"fmt"
	"testing"
	"time"

	"gonetlogo/pkg/nl"
)

// libraryGames are the playable models under models/library. Snake and
// Breakout are not in this library. Each forever button is run at the
// default speed and must publish frames while its clock stays in real time.
var libraryGames = []struct {
	name  string
	path  string
	setup string // button or procedure that starts a round
}{
	{"Frogger", "library/Sample Models/Games/Frogger.nlogox", "setup"},
	{"Pac-Man", "library/Sample Models/Games/Pac-Man.nlogox", "new"},
	{"Tetris", "library/Sample Models/Games/Tetris.nlogox", "new"},
	{"Lunar Lander", "library/Sample Models/Games/Lunar Lander.nlogox", "setup"},
	{"Minesweeper", "library/Sample Models/Games/Minesweeper.nlogox", "setup"},
	{"Planarity", "library/Sample Models/Games/Planarity.nlogox", "setup"},
	{"Ant Adaptation", "library/Sample Models/Games/Ant Adaptation.nlogox", "setup"},
	{"Projectile Attack", "library/Sample Models/Games/Unverified/Projectile Attack.nlogox", "setup"},
	{"Pac-Man Level Editor", "library/Sample Models/Games/Unverified/Pac-Man Level Editor.nlogox", "new"},
}

func TestLibraryGamesKeepRealTime(t *testing.T) {
	for _, g := range libraryGames {
		t.Run(g.name, func(t *testing.T) {
			s := newSession()
			var stuck bool
			t.Cleanup(func() {
				if !stuck {
					s.Close()
				}
			})
			if callWithin(t, s, g.name, "load", 30*time.Second, func() error {
				return s.LoadModelFile(g.path)
			}) {
				stuck = true
				t.Fatalf("%s: load did not finish within 30s and did not stop", g.name)
			}
			if s.speed != 50 {
				t.Fatalf("speed %v, want the default 50", s.speed)
			}
			if callWithin(t, s, g.name, "setup", 15*time.Second, func() error {
				_, err := s.RunCommand(g.setup)
				return err
			}) {
				stuck = true
				t.Fatalf("%s: setup did not finish within 15s and did not stop", g.name)
			}
			wake, cancel := s.Subscribe()
			defer cancel()
			go s.loop()
			if callWithin(t, s, g.name, "go", 5*time.Second, s.Go) {
				stuck = true
				t.Fatalf("%s: go did not finish within 5s and did not stop", g.name)
			}
			runFor := 700 * time.Millisecond
			start := time.Now()
			wakes := drainWakes(wake, runFor)
			elapsed := time.Since(start)
			s.Stop()
			waitStopped(t, s, g.name)
			log := s.Session().Log
			if len(log) > 0 {
				t.Fatalf("button error: %s", log[len(log)-1])
			}
			checkGamePace(t, g.name, s, wakes, elapsed)
		})
	}
}

// callWithin runs one test step on its own goroutine. A step that is
// still inside the interpreter when the limit expires is asked to stop,
// which a while or loop notices at its next checkpoint. True means that
// request did not return, so the caller must not Close: Close would wait
// on the locks the stuck step still holds.
func callWithin(t *testing.T, s *Session, game, step string, limit time.Duration, fn func() error) bool {
	t.Helper()
	done := make(chan error, 1)
	go func() {
		var err error
		defer func() {
			if r := recover(); r != nil {
				err = fmt.Errorf("panic: %v", r)
			}
			done <- err
		}()
		err = fn()
	}()
	timer := time.NewTimer(limit)
	defer timer.Stop()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("%s: %s: %v", game, step, err)
		}
		return false
	case <-timer.C:
		if s != nil && s.vm != nil {
			s.vm.RequestHalt()
		}
	}
	select {
	case <-done:
		t.Fatalf("%s: %s did not finish within %s", game, step, limit)
	case <-time.After(2 * time.Second):
		return true
	}
	return false
}

func checkGamePace(t *testing.T, name string, s *Session, wakes int, elapsed time.Duration) {
	t.Helper()
	// One wake is the click that started go. A frozen on-ticks view never
	// publishes again, which is the bug these games hit.
	if wakes < 4 {
		t.Fatalf("%s published %d frames in %s, want the view to keep updating", name, wakes, elapsed)
	}
	ticks := sessionTicks(s)
	switch name {
	case "Frogger":
		left, ok := globalNum(s, "time-left")
		if !ok {
			t.Fatal("no time-left")
		}
		// every 0.1 is checked once per view update. At speed 50 that is
		// about every 30ms, so a 0.7s run decrements time-left by roughly 0.6.
		drop := 60 - left
		if drop < 0.3 || drop > 1.3 {
			t.Fatalf("time-left %v after %s (drop %v), want about 0.1s steps", left, elapsed, drop)
		}
	case "Pac-Man":
		// move-pacman runs immediately, then every 0.6s at difficulty 4.
		score, ok := globalNum(s, "score")
		if !ok {
			t.Fatal("no score")
		}
		if score < 0 || score > 50 {
			t.Fatalf("score %v after %s, want one step of play not a spin", score, elapsed)
		}
	case "Tetris":
		if globalBool(s, "game-over?") {
			t.Fatal("tetris ended during the opening second")
		}
	case "Lunar Lander", "Minesweeper", "Planarity", "Ant Adaptation":
		// Speed 50 is one tick per 30ms slot, and a slow go is not faster
		// than that. A non-ticking spin would pass thousands of ticks.
		rate := ticks / elapsed.Seconds()
		if ticks < 2 || rate > 80 {
			t.Fatalf("ticks %v in %s (%.1f/s), want the speed slider's pace", ticks, elapsed, rate)
		}
	case "Projectile Attack":
		// Clouds drift by wind/100 on every 0.05s, from x = 0.
		x := breedX(s, "clouds")
		if x < -6 || x > 1 {
			t.Fatalf("cloud x %v after %s, want a short every-0.05 drift", x, elapsed)
		}
	case "Pac-Man Level Editor":
		if s.vm != nil && s.vm.UpdatesOnTicks {
			t.Fatal("level editor is a continuous model")
		}
	default:
		t.Fatalf("no pace check for %s", name)
	}
}

func drainWakes(ch <-chan struct{}, d time.Duration) int {
	n := 0
	timer := time.NewTimer(d)
	defer timer.Stop()
	for {
		select {
		case <-ch:
			n++
		case <-timer.C:
			return n
		}
	}
}

func waitStopped(t *testing.T, s *Session, game string) {
	t.Helper()
	deadline := time.Now().Add(time.Second)
	for s.Session().Running && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if s.Session().Running {
		t.Fatalf("%s: stop did not finish within 1s", game)
	}
}

func globalBool(s *Session, name string) bool {
	var on bool
	s.vm.DoLocked(func() {
		v, ok := s.vm.World.Global(name)
		if !ok {
			return
		}
		b, err := v.Truth()
		if err == nil {
			on = b
		}
	})
	return on
}

func breedX(s *Session, breed string) float64 {
	var x float64
	s.vm.DoLocked(func() {
		for _, a := range s.vm.World.Turtles().Agents {
			tu, ok := a.(*nl.Turtle)
			if ok && !tu.IsDead() && tu.Breed == breed {
				x = tu.X
				return
			}
		}
	})
	return x
}
