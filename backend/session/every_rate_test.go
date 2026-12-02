package session

import (
	"testing"
	"time"
)

// everyModel is a tick-based forever button. go returns quickly when the
// every interval has not elapsed, and ticks when it has. 7.5 / 120 seconds
// is one tick every 62.5ms, about 16 ticks a second.
const everyModel = `globals [bpm]
to setup
  clear-all
  set bpm 120
  reset-ticks
end
to go
  every 7.5 / bpm [
    tick
  ]
end
@#$#@#$#@
GRAPHICS-WINDOW
280
10
400
130
-1
-1
12.0
1
10
1
1
1
0
0
0
1
-2
2
-2
2
1
1
1
ticks
30.0

BUTTON
16
20
80
53
setup
setup
NIL
1
T
OBSERVER
NIL
NIL
NIL
NIL
1

BUTTON
90
20
154
53
go
go
T
1
T
OBSERVER
NIL
NIL
NIL
NIL
0
@#$#@#$#@
@#$#@#$#@
`

// continuousModel ticks on every go and updates continuously, so the speed
// slider still counts each go.
const continuousModel = `globals [n]
to setup
  clear-all
  reset-ticks
end
to go
  set n n + 1
  tick
end
@#$#@#$#@
GRAPHICS-WINDOW
280
10
400
130
-1
-1
12.0
1
10
1
1
1
0
0
0
1
-2
2
-2
2
0
1
1
ticks
30.0

BUTTON
16
20
80
53
setup
setup
NIL
1
T
OBSERVER
NIL
NIL
NIL
NIL
1

BUTTON
90
20
154
53
go
go
T
1
T
OBSERVER
NIL
NIL
NIL
NIL
0
@#$#@#$#@
@#$#@#$#@
`

func TestEveryTickRateAtDefaultSpeed(t *testing.T) {
	s := newSession()
	defer s.Close()
	if s.speed != 50 {
		t.Fatalf("default speed %v, want 50", s.speed)
	}
	if err := s.useModel("every.nlogo", everyModel); err != nil {
		t.Fatal(err)
	}
	if s.vm == nil || !s.vm.UpdatesOnTicks {
		t.Fatal("model should update on ticks")
	}
	if err := s.Setup(); err != nil {
		t.Fatal(err)
	}
	go s.loop()
	start := time.Now()
	if err := s.Go(); err != nil {
		t.Fatal(err)
	}
	time.Sleep(1200 * time.Millisecond)
	elapsed := time.Since(start)
	ticks := sessionTicks(s)
	stopStarted := time.Now()
	s.Stop()
	deadline := time.Now().Add(200 * time.Millisecond)
	for s.Session().Running && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if s.Session().Running {
		t.Fatal("stop did not finish while every was waiting")
	}
	if time.Since(stopStarted) > 200*time.Millisecond {
		t.Fatalf("stop took %s", time.Since(stopStarted))
	}
	// 7.5/120 = 62.5ms, so a 1.2s run lands near 16 ticks per second.
	rate := ticks / elapsed.Seconds()
	if ticks < 14 || rate < 12 || rate > 22 {
		t.Fatalf("ticks %v in %s (%.1f/s), want about 16/s", ticks, elapsed, rate)
	}
}

func TestContinuousGoKeepsSpeedSlot(t *testing.T) {
	s := newSession()
	defer s.Close()
	if err := s.useModel("continuous.nlogo", continuousModel); err != nil {
		t.Fatal(err)
	}
	if s.vm != nil && s.vm.UpdatesOnTicks {
		t.Fatal("continuous model should not update on ticks")
	}
	if err := s.Setup(); err != nil {
		t.Fatal(err)
	}
	go s.loop()
	if err := s.Go(); err != nil {
		t.Fatal(err)
	}
	time.Sleep(300 * time.Millisecond)
	s.Stop()
	ticks := sessionTicks(s)
	// Speed 50 is one go per 30ms slot: about 10 ticks, not one per millisecond.
	if ticks < 4 || ticks > 20 {
		t.Fatalf("continuous ticks %v, want about one per 30ms slot", ticks)
	}
}
