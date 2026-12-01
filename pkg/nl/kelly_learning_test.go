package nl

import (
	"math"
	"strconv"
	"strings"
	"testing"
)

// Learning bets heads at learning-bet, then freezes a Laplace estimate and
// switches to the favored side. p-heads is the coin only.
func TestKellyLearningPhase(t *testing.T) {
	m := loadModel(t, "library/gonetlogotest/Kelly Criterion.nlogox")
	if strings.Count(m.Code, "p-heads") != 1 || !strings.Contains(m.Code, "random-float 1 < p-heads") {
		t.Fatalf("p-heads should be read only to flip the coin, code has %d", strings.Count(m.Code, "p-heads"))
	}
	if strings.Contains(m.Code, "wait ") {
		t.Fatal("model waits")
	}
	assertKellyWidgets(t, m)
	assertNoInterfaceOverlap(t, m)

	vm, err := m.NewVM(1)
	if err != nil {
		t.Fatal(err)
	}
	mustSet(t, vm, "set p-heads 0.25")
	mustSet(t, vm, "set learning-flips 100")
	mustSet(t, vm, "set learning-bet 0.05")
	mustSet(t, vm, "set fixed-fraction 0.1")
	// A $100 bank betting 5% on heads against a 0.25 coin often goes broke
	// before 100 flips, and all-broke? stops the run. A larger bank lets
	// learning finish so the frozen side can be checked.
	mustSet(t, vm, "set initial-bankroll 10000")
	mustCall(t, vm, "setup")
	if got := mustEval(t, vm, "phase"); got != "learning, betting heads" {
		t.Fatalf("phase %q", got)
	}
	if got := mustEval(t, vm, "chosen-side"); got != "betting heads" {
		t.Fatalf("side %q", got)
	}
	if mustEval(t, vm, "learned?") != "false" {
		t.Fatal("froze before any flips")
	}

	start := kellyNum(t, vm, "kelly-bank")
	learnWager := kellyNum(t, vm, "ceiling (learning-bet * kelly-bank)")
	mustCall(t, vm, "go")
	if math.Abs(math.Abs(kellyNum(t, vm, "kelly-bank")-start)-learnWager) > 1e-6 {
		t.Fatalf("learning stake: bank %v -> %v, wager %v", start, kellyNum(t, vm, "kelly-bank"), learnWager)
	}
	assertBanksEqual(t, vm)
	last := mustEval(t, vm, "last-result")
	if !strings.Contains(last, " - learning, bet won") && !strings.Contains(last, " - learning, bet lost") {
		t.Fatalf("last flip %q", last)
	}
	if mustEval(t, vm, "phase") != "learning, betting heads" {
		t.Fatalf("phase after one flip %q", mustEval(t, vm, "phase"))
	}
	if mustEval(t, vm, "win-count + loss-count") != mustEval(t, vm, "ticks") {
		t.Fatal("learning flip was not counted as a bet")
	}

	for i := 0; i < 98; i++ {
		mustCall(t, vm, "go")
	}
	if kellyNum(t, vm, "ticks") != 99 || mustEval(t, vm, "learned?") != "false" {
		t.Fatalf("ticks %v learned %s", kellyNum(t, vm, "ticks"), mustEval(t, vm, "learned?"))
	}
	assertBanksEqual(t, vm)

	mustCall(t, vm, "go") // 100th learning flip, then freeze
	if kellyNum(t, vm, "ticks") != 100 {
		t.Fatalf("ticks %v", kellyNum(t, vm, "ticks"))
	}
	if mustEval(t, vm, "learned?") != "true" || mustEval(t, vm, "phase") != "betting" {
		t.Fatalf("learned %s phase %q", mustEval(t, vm, "learned?"), mustEval(t, vm, "phase"))
	}
	if got := mustEval(t, vm, "chosen-side"); got != "betting tails" {
		t.Fatalf("side %q", got)
	}
	if mustEval(t, vm, "bet-on-heads?") != "false" {
		t.Fatal("still betting heads after learning")
	}
	last = mustEval(t, vm, "last-result")
	if !strings.Contains(last, "learning") {
		t.Fatalf("100th flip should still be a learning bet, got %q", last)
	}
	assertBanksEqual(t, vm)
	pHat := kellyNum(t, vm, "p-hat")
	want := kellyNum(t, vm, "(heads-count + 1) / (heads-count + tails-count + 2)")
	if math.Abs(pHat-want) > 1e-9 || pHat <= 0 || pHat >= 1 || pHat >= 0.5 {
		t.Fatalf("p-hat %v laplace %v", pHat, want)
	}
	if kellyNum(t, vm, "betting-rounds") != 0 {
		t.Fatalf("betting rounds %v", kellyNum(t, vm, "betting-rounds"))
	}

	kellyWager := kellyNum(t, vm, "ceiling (kelly-fraction * kelly-bank)")
	halfWager := kellyNum(t, vm, "ceiling ((kelly-fraction / 2) * half-bank)")
	doubleWager := kellyNum(t, vm, "ceiling ((min (list 1 (2 * kelly-fraction))) * double-bank)")
	fixedWager := kellyNum(t, vm, "ceiling (fixed-fraction * fixed-bank)")
	learnAgain := kellyNum(t, vm, "ceiling (learning-bet * kelly-bank)")
	if kellyWager == learnAgain {
		t.Fatalf("kelly wager %v still equals the learning stake", kellyWager)
	}
	beforeK := kellyNum(t, vm, "kelly-bank")
	beforeH := kellyNum(t, vm, "half-bank")
	beforeD := kellyNum(t, vm, "double-bank")
	beforeF := kellyNum(t, vm, "fixed-bank")
	if beforeK < 1 {
		t.Fatalf("bankroll collapsed during learning: %v", beforeK)
	}

	mustCall(t, vm, "go")
	if math.Abs(math.Abs(kellyNum(t, vm, "kelly-bank")-beforeK)-kellyWager) > 1e-6 ||
		math.Abs(math.Abs(kellyNum(t, vm, "half-bank")-beforeH)-halfWager) > 1e-6 ||
		math.Abs(math.Abs(kellyNum(t, vm, "double-bank")-beforeD)-doubleWager) > 1e-6 ||
		math.Abs(math.Abs(kellyNum(t, vm, "fixed-bank")-beforeF)-fixedWager) > 1e-6 {
		t.Fatalf("post-learning stakes kelly %v->%v (%v) half %v->%v (%v) double %v->%v (%v) fixed %v->%v (%v)",
			beforeK, kellyNum(t, vm, "kelly-bank"), kellyWager,
			beforeH, kellyNum(t, vm, "half-bank"), halfWager,
			beforeD, kellyNum(t, vm, "double-bank"), doubleWager,
			beforeF, kellyNum(t, vm, "fixed-bank"), fixedWager)
	}
	if strings.Contains(mustEval(t, vm, "last-result"), "learning") {
		t.Fatalf("betting flip labeled %q", mustEval(t, vm, "last-result"))
	}
	if math.Abs(kellyNum(t, vm, "p-hat")-pHat) > 1e-12 {
		t.Fatal("p-hat moved on the first betting flip")
	}
	if mustEval(t, vm, "chosen-side") != "betting tails" || mustEval(t, vm, "phase") != "betting" {
		t.Fatalf("phase %q side %q", mustEval(t, vm, "phase"), mustEval(t, vm, "chosen-side"))
	}

	for i := 0; i < 199; i++ {
		mustCall(t, vm, "go")
	}
	if kellyNum(t, vm, "ticks") != 300 || kellyNum(t, vm, "betting-rounds") != 200 {
		t.Fatalf("ticks %v betting rounds %v", kellyNum(t, vm, "ticks"), kellyNum(t, vm, "betting-rounds"))
	}
	if math.Abs(kellyNum(t, vm, "p-hat")-pHat) > 1e-12 || mustEval(t, vm, "chosen-side") != "betting tails" {
		t.Fatalf("estimate drifted: p-hat %v side %q", kellyNum(t, vm, "p-hat"), mustEval(t, vm, "chosen-side"))
	}
	if mustEval(t, vm, "win-count + loss-count") != "300" {
		t.Fatalf("wins+losses %s", mustEval(t, vm, "win-count + loss-count"))
	}
	for _, expr := range []string{
		"kelly-fraction",
		"growth-rate kelly-fraction",
		"growth-rate (kelly-fraction / 2)",
		"growth-rate (min (list 1 (2 * kelly-fraction)))",
		"growth-rate fixed-fraction",
		"growth-rate learning-bet",
	} {
		kellyNum(t, vm, expr)
	}

	// No sample: p-hat stays 1/2, f* is 0, and the first flip is already a bet.
	vm0, err := m.NewVM(1)
	if err != nil {
		t.Fatal(err)
	}
	mustSet(t, vm0, "set learning-flips 0")
	mustSet(t, vm0, "set p-heads 0.25")
	mustSet(t, vm0, "set fixed-fraction 0.1")
	mustCall(t, vm0, "setup")
	if mustEval(t, vm0, "phase") != "betting" || mustEval(t, vm0, "chosen-side") != "betting heads" {
		t.Fatalf("zero learning: phase %q side %q", mustEval(t, vm0, "phase"), mustEval(t, vm0, "chosen-side"))
	}
	if kellyNum(t, vm0, "p-hat") != 0.5 || kellyNum(t, vm0, "kelly-fraction") != 0 {
		t.Fatalf("p-hat %v f* %v", kellyNum(t, vm0, "p-hat"), kellyNum(t, vm0, "kelly-fraction"))
	}
	kellyBefore := kellyNum(t, vm0, "kelly-bank")
	fixedBefore := kellyNum(t, vm0, "fixed-bank")
	mustCall(t, vm0, "go")
	if kellyNum(t, vm0, "kelly-bank") != kellyBefore {
		t.Fatal("f* = 0 changed the Kelly bank")
	}
	if kellyNum(t, vm0, "fixed-bank") == fixedBefore {
		t.Fatal("fixed strategy did not bet after learning was skipped")
	}
	if strings.Contains(mustEval(t, vm0, "last-result"), "learning") {
		t.Fatalf("zero learning labeled %q", mustEval(t, vm0, "last-result"))
	}
	if kellyNum(t, vm0, "ticks") != 1 || kellyNum(t, vm0, "betting-rounds") != 1 {
		t.Fatalf("ticks %v rounds %v", kellyNum(t, vm0, "ticks"), kellyNum(t, vm0, "betting-rounds"))
	}
}

func assertKellyWidgets(t *testing.T, m *FileModel) {
	t.Helper()
	var flips, bet *Widget
	for i := range m.Widgets {
		w := &m.Widgets[i]
		switch w.Variable {
		case "learning-flips":
			flips = w
		case "learning-bet":
			bet = w
		}
	}
	if flips == nil || flips.Min != 0 || flips.Max != 500 || flips.Value != 100 || flips.Step != 1 {
		t.Fatalf("learning-flips slider %+v", flips)
	}
	if bet == nil || bet.Min != 0 || bet.Max != 0.5 || bet.Value != 0.05 || bet.Step != 0.01 {
		t.Fatalf("learning-bet slider %+v", bet)
	}
}

func assertBanksEqual(t *testing.T, vm *VM) {
	t.Helper()
	k := kellyNum(t, vm, "kelly-bank")
	for _, name := range []string{"half-bank", "double-bank", "fixed-bank"} {
		if math.Abs(kellyNum(t, vm, name)-k) > 1e-6 {
			t.Fatalf("%s diverged during learning (%v vs %v)", name, kellyNum(t, vm, name), k)
		}
	}
}

func assertNoInterfaceOverlap(t *testing.T, m *FileModel) {
	t.Helper()
	type box struct {
		name       string
		x, y, w, h int
	}
	boxes := []box{{
		name: "view",
		x:    m.View.X, y: m.View.Y, w: m.View.W, h: m.View.H,
	}}
	for _, w := range m.Widgets {
		name := w.Display
		if name == "" {
			name = w.Variable
		}
		if name == "" {
			name = w.Kind
		}
		if w.W <= 0 || w.H <= 0 {
			t.Errorf("%s has no box (%d,%d %dx%d)", name, w.X, w.Y, w.W, w.H)
		}
		boxes = append(boxes, box{name, w.X, w.Y, w.W, w.H})
	}
	for i := 0; i < len(boxes); i++ {
		for j := i + 1; j < len(boxes); j++ {
			a, b := boxes[i], boxes[j]
			if a.x < b.x+b.w && b.x < a.x+a.w && a.y < b.y+b.h && b.y < a.y+a.h {
				t.Errorf("%s (%d,%d %dx%d) overlaps %s (%d,%d %dx%d)",
					a.name, a.x, a.y, a.w, a.h, b.name, b.x, b.y, b.w, b.h)
			}
		}
	}
}

func mustSet(t *testing.T, vm *VM, line string) {
	t.Helper()
	if _, err := vm.ExecuteLine(line); err != nil {
		t.Fatalf("%s: %v", line, err)
	}
}

func kellyNum(t *testing.T, vm *VM, expr string) float64 {
	t.Helper()
	out := strings.TrimSpace(mustEval(t, vm, expr))
	n, err := strconv.ParseFloat(out, 64)
	if err != nil {
		t.Fatalf("%s: %q: %v", expr, out, err)
	}
	return n
}
