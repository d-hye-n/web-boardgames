package blinddice

import (
	"math"
	"math/rand"
	"testing"

	"webboardgames/internal/game"
	"webboardgames/internal/game/blinddice/eq"
)

func TestEqScoreMatchesEngine(t *testing.T) {
	var d [5]int
	var rec func(i int)
	rec = func(i int) {
		if i == 5 {
			c := eq.CountsOf(d[:])
			for slot, m := range Categories {
				if got, want := eq.Score(c, slot), Score(d, m.ID); got != want {
					t.Fatalf("%v %s: solver %d, engine %d", d, m.ID, got, want)
				}
			}
			return
		}
		for f := 1; f <= 6; f++ {
			d[i] = f
			rec(i + 1)
		}
	}
	rec(0)
}

func TestSolveMatrixKnownGames(t *testing.T) {
	// Rock-paper-scissors: value 0, uniform play.
	v, x, y := eq.SolveMatrix([][]float64{{0, -1, 1}, {1, 0, -1}, {-1, 1, 0}})
	if math.Abs(v) > 1e-9 {
		t.Fatalf("RPS value %v", v)
	}
	for i := range x {
		if math.Abs(x[i]-1.0/3) > 1e-9 || math.Abs(y[i]-1.0/3) > 1e-9 {
			t.Fatalf("RPS strategies %v %v", x, y)
		}
	}
	// Saddle point.
	if v, _, _ := eq.SolveMatrix([][]float64{{3, 5}, {1, 2}}); v != 3 {
		t.Fatalf("saddle value %v, want 3", v)
	}
	// Random games: neither side can gain by deviating.
	rng := rand.New(rand.NewSource(7))
	for k := 0; k < 300; k++ {
		m, n := 1+rng.Intn(21), 1+rng.Intn(21)
		a := make([][]float64, m)
		for i := range a {
			a[i] = make([]float64, n)
			for j := range a[i] {
				a[i][j] = float64(rng.Intn(80))
			}
		}
		v, x, y := eq.SolveMatrix(a)
		for j := 0; j < n; j++ {
			s := 0.0
			for i := 0; i < m; i++ {
				s += x[i] * a[i][j]
			}
			if s < v-1e-6 {
				t.Fatalf("game %d: column %d holds the row player to %.4f < value %.4f", k, j, s, v)
			}
		}
		for i := 0; i < m; i++ {
			s := 0.0
			for j := 0; j < n; j++ {
				s += y[j] * a[i][j]
			}
			if s > v+1e-6 {
				t.Fatalf("game %d: row %d earns %.4f > value %.4f", k, i, s, v)
			}
		}
	}
}

// The shipped table must be what the current solver produces.
func TestEmbeddedEquilibriumMatchesSolver(t *testing.T) {
	if testing.Short() {
		t.Skip("solves the whole game")
	}
	fresh, shipped := eq.Solve(), equilibrium()
	for mask := 0; mask < 1<<eq.NumSlots; mask++ {
		for _, tr := range []bool{false, true} {
			s := eq.State{Mask: mask, TripleUsed: tr}
			if a, b := fresh.Value(s), shipped.Value(s); math.Abs(a-b) > 1e-3 {
				t.Fatalf("%+v: solved %.4f, shipped %.4f", s, a, b)
			}
		}
	}
}

// playMatch runs one bot-vs-bot game and returns the two totals.
func playMatch(t *testing.T, levels [2]string, rng *rand.Rand) [2]int {
	t.Helper()
	players := []game.PlayerInfo{
		{ID: "a", Name: "A", IsBot: true, BotLevel: levels[0]},
		{ID: "b", Name: "B", IsBot: true, BotLevel: levels[1], Seat: 1},
	}
	g, err := newWithRoller(players, func() int { return rng.Intn(6) + 1 })
	if err != nil {
		t.Fatal(err)
	}
	g.rng = rand.New(rand.NewSource(rng.Int63()))
	for steps := 0; !g.IsFinished(); steps++ {
		if steps > 500 {
			t.Fatal("match did not finish")
		}
		for _, id := range g.ActivePlayerIDs() {
			act, ok := g.BotAction(id)
			if !ok {
				t.Fatalf("bot %s had no move in phase %s", id, g.phase)
			}
			if _, err := g.ApplyAction(id, act); err != nil {
				t.Fatalf("bot %s move %s rejected: %v", id, act.Type, err)
			}
		}
	}
	return [2]int{g.players[0].Total, g.players[1].Total}
}

func TestHardBotBeatsEasyBot(t *testing.T) {
	const n = 400
	rng := rand.New(rand.NewSource(11))
	wins, losses, diff := 0, 0, 0
	for i := 0; i < n; i++ {
		levels := [2]string{game.BotHard, game.BotEasy}
		hardSeat := 0
		if i%2 == 1 { // alternate who starts
			levels, hardSeat = [2]string{game.BotEasy, game.BotHard}, 1
		}
		s := playMatch(t, levels, rng)
		d := s[hardSeat] - s[1-hardSeat]
		diff += d
		switch {
		case d > 0:
			wins++
		case d < 0:
			losses++
		}
	}
	t.Logf("hard vs easy over %d games: %d wins, %d losses, mean margin %+.1f", n, wins, losses, float64(diff)/n)
	if wins <= losses*3/2 || diff <= 0 {
		t.Fatalf("hard bot should clearly beat easy: %d-%d, margin %d", wins, losses, diff)
	}
}

func TestEqTipCoversEveryPhase(t *testing.T) {
	rng := rand.New(rand.NewSource(3))
	g, err := newWithRoller([]game.PlayerInfo{{ID: "a", Name: "A"}, {ID: "b", Name: "B", IsBot: true, Seat: 1}},
		func() int { return rng.Intn(6) + 1 })
	if err != nil {
		t.Fatal(err)
	}
	for _, phase := range []string{PhaseFix, PhasePick, PhaseScore} {
		if g.phase != phase {
			t.Fatalf("expected phase %s, got %s", phase, g.phase)
		}
		tip := g.eqTip("a")
		if tip == nil || tip.Title == "" || tip.Detail == "" {
			t.Fatalf("%s: main player should get a tip, got %+v", phase, tip)
		}
		if phase == PhasePick {
			if rt := g.eqTip("b"); rt == nil || len(rt.SuggestFaces) == 0 {
				t.Fatalf("rival should get a blocking tip, got %+v", rt)
			}
		}
		for _, id := range g.ActivePlayerIDs() {
			act, _ := g.BotAction(id)
			if _, err := g.ApplyAction(id, act); err != nil {
				t.Fatal(err)
			}
		}
	}
}
