package hitstay

import (
	"encoding/json"
	"flag"
	"fmt"
	"math"
	"strings"
	"testing"
	"time"

	"webboardgames/internal/game"
)

func newGame(t testing.TB, seed int64, o Options, levels ...string) *Game {
	t.Helper()
	var ps []game.PlayerInfo
	for i, l := range levels {
		ps = append(ps, game.PlayerInfo{ID: fmt.Sprint("p", i), Name: fmt.Sprint("P", i), IsBot: l != "", BotLevel: l})
	}
	raw, _ := json.Marshal(o)
	g, err := newWithSeed(ps, seed, parseOptions(raw))
	if err != nil {
		t.Fatal(err)
	}
	now := time.Unix(0, 0)
	g.clock = func() time.Time { now = now.Add(time.Minute); return now }
	return g
}

func do(t testing.TB, g *Game, s int, kind string, r request) {
	t.Helper()
	if _, err := g.ApplyAction(g.players[s].ID, act(kind, r)); err != nil {
		t.Fatalf("P%d %s: %v", s, kind, err)
	}
}

func refuse(t testing.TB, g *Game, s int, kind string, r request) {
	t.Helper()
	if _, err := g.ApplyAction(g.players[s].ID, act(kind, r)); err == nil {
		t.Fatalf("P%d %s %+v was allowed", s, kind, r)
	}
}

// deal starts a round of people with these hands, seat 0 first and card 0 of
// everyone turned up. next are the cards to come.
func deal(t testing.TB, limit int, hands [][]int, next ...int) *Game {
	t.Helper()
	g := newGame(t, 1, Options{}, make([]string, len(hands))...)
	g.first, g.limit = 0, limit
	for i, h := range hands {
		g.players[i].Cards = h
	}
	g.deck = nil
	for i := len(next) - 1; i >= 0; i-- {
		g.deck = append(g.deck, next[i])
	}
	for i := range hands {
		do(t, g, i, "open", request{})
	}
	return g
}

func chips(g *Game) (out []int) {
	for _, p := range g.players {
		out = append(out, p.Chips)
	}
	return out
}

func want(t testing.TB, what string, got, want any) {
	t.Helper()
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("%s: got %v, want %v", what, got, want)
	}
}

func TestDeck(t *testing.T) {
	g := newGame(t, 3, Options{}, "", "", "")
	want(t, "deck", len(g.deck), 35-9)
	count := map[int]int{}
	for _, c := range g.deck {
		count[c]++
	}
	for _, p := range g.players {
		for _, c := range p.Cards {
			count[c]++
		}
	}
	want(t, "cards", count, map[int]int{-1: 7, 1: 7, 2: 6, 3: 5, 4: 4, 5: 3, 6: 2, 7: 1})
}

func TestRoundWithBettingAndHits(t *testing.T) {
	g := deal(t, 10, [][]int{{7, 2, -1}, {5, 4, 1}, {3, 3, 2}}, 2, 1, 7)
	want(t, "phase", g.phase, PhaseBet1)
	refuse(t, g, 1, "bet", request{To: 1})
	refuse(t, g, 0, "bet", request{To: 0})
	refuse(t, g, 0, "bet", request{To: 30}) // 29 are left after the ante
	do(t, g, 0, "bet", request{To: 1})
	do(t, g, 1, "bet", request{To: 4})
	refuse(t, g, 2, "bet", request{To: 3})
	do(t, g, 2, "bet", request{To: 4})
	want(t, "back to the first", g.turn, 0)
	do(t, g, 0, "bet", request{To: 4})
	want(t, "phase", g.phase, PhaseDraw)
	want(t, "pot", g.pot, 15)

	do(t, g, 0, "hit", request{}) // 8 + 2 = 10, four cards
	do(t, g, 1, "stay", request{})
	do(t, g, 2, "hit", request{}) // 8 + 1 = 9
	do(t, g, 0, "stay", request{})
	want(t, "only the last one", g.turn, 2)
	do(t, g, 2, "stay", request{})
	want(t, "phase", g.phase, PhaseBet2)
	want(t, "turn", g.turn, 0)
	for i := range 3 {
		do(t, g, i, "bet", request{To: 5})
	}
	// Both have 10: more cards win.
	want(t, "phase", g.phase, PhaseShow)
	want(t, "chips", chips(g), []int{50, 20, 20})
	for i := range 3 {
		do(t, g, i, "next", request{})
	}
	want(t, "round", g.round, 2)
	want(t, "first", g.first, 1)
}

func TestFoldWinsUnseen(t *testing.T) {
	g := deal(t, 5, [][]int{{7, 7, 7}, {3, 1, 1}}, 1)
	do(t, g, 0, "bet", request{To: 6})
	do(t, g, 1, "fold", request{})
	want(t, "chips", chips(g), []int{31, 29})
	v := g.Snapshot("p1", false).(Snapshot)
	if v.Shown || v.Players[0].Cards[1].V != 0 || v.Players[0].Total != nil {
		t.Fatalf("the winner's cards were shown: %+v", v.Players[0])
	}
}

func TestDraws(t *testing.T) {
	call := func(g *Game) {
		for g.phase != PhaseShow {
			p := g.turn
			if g.phase == PhaseDraw {
				do(t, g, p, "stay", request{})
			} else {
				do(t, g, p, "bet", request{To: 1})
			}
		}
	}
	// All over: the pot of nine is shared by three.
	g := deal(t, 5, [][]int{{7, 7, 7}, {3, 3, 3}, {6, 6, 6}}, 1)
	call(g)
	want(t, "all over", chips(g), []int{30, 30, 30})
	// Two equal ones share nine: the odd chip goes to who plays first.
	g = deal(t, 9, [][]int{{7, 7, 7}, {3, 3, 3}, {6, 4, -1}}, 1)
	call(g)
	want(t, "tie", chips(g), []int{27, 32, 31})
	want(t, "results", []string{g.players[0].Result, g.players[1].Result, g.players[2].Result}, []string{ResultOver, ResultDraw, ResultDraw})
}

func TestPoorestSetsTheLimit(t *testing.T) {
	g := deal(t, 9, [][]int{{3, 3, 3}, {3, 3, 2}, {2, 2, 2}}, 1)
	g.players[2].Chips = 4
	want(t, "cap", g.cap(), 4)
	refuse(t, g, 0, "bet", request{To: 5})
	do(t, g, 0, "bet", request{To: 4})
	do(t, g, 1, "bet", request{To: 4})
	do(t, g, 2, "bet", request{To: 4})
	do(t, g, 0, "stay", request{})
	do(t, g, 1, "stay", request{})
	do(t, g, 2, "stay", request{})
	// Nobody can bet against someone without chips.
	want(t, "phase", g.phase, PhaseShow)
	want(t, "out", g.players[2].Out, true)
	do(t, g, 0, "next", request{})
	do(t, g, 1, "next", request{})
	want(t, "round", g.round, 2)
	want(t, "cards of who is out", len(g.players[2].Cards), 0)

	// Once the poorest folds the others may bet more.
	g = deal(t, 9, [][]int{{3, 3, 3}, {3, 3, 2}, {2, 2, 2}}, 1)
	g.players[1].Chips = 4
	do(t, g, 0, "bet", request{To: 2})
	do(t, g, 1, "fold", request{})
	do(t, g, 2, "bet", request{To: 20})
}

func TestDeckRunsOut(t *testing.T) {
	g := deal(t, 12, [][]int{{1, 2, 2}, {3, 2, 2}}, -1)
	do(t, g, 0, "bet", request{To: 1})
	do(t, g, 1, "bet", request{To: 1})
	do(t, g, 0, "hit", request{})
	want(t, "phase", g.phase, PhaseBet2)
}

// Only open cards count: the seven in the hand of seat 0 is hidden.
func TestHopelessHandStops(t *testing.T) {
	g := deal(t, 5, [][]int{{6, 7, 7}, {-1, 2, 2}}, 5, 1, 1, 3, 2)
	do(t, g, 0, "bet", request{To: 1})
	do(t, g, 1, "bet", request{To: 1})
	do(t, g, 0, "hit", request{}) // 11 open, six -1 unseen: 5 is possible
	do(t, g, 1, "hit", request{})
	want(t, "turn", g.turn, 0)
	do(t, g, 0, "hit", request{}) // 12: over for sure
	want(t, "stayed", g.players[0].Stayed, true)
	do(t, g, 1, "hit", request{})
	want(t, "turn", g.turn, 1)
}

func TestAnteRises(t *testing.T) {
	for _, c := range []struct{ rounds, round, ante int }{{20, 10, 1}, {20, 11, 2}, {0, 31, 4}, {10, 6, 2}} {
		g := newGame(t, 1, Options{Rounds: c.rounds}, "", "")
		g.round = c.round - 1
		for _, p := range g.players {
			p.Chips = 30
		}
		g.startRound()
		want(t, fmt.Sprintf("%+v", c), g.ante, c.ante)
		g.players[1].Chips = 1
		g.startRound()
		want(t, "ante of the poorest", g.ante, 1)
	}
}

// Nobody may learn a hidden card from the state sent to them.
func TestSnapshotHidesCards(t *testing.T) {
	g := deal(t, 8, [][]int{{7, 2, -1}, {5, 4, 1}, {3, 3, 2}}, 2)
	for viewer := -1; viewer < 3; viewer++ {
		v := g.Snapshot(fmt.Sprint("p", viewer), true).(Snapshot)
		for i, p := range v.Players {
			for j, c := range p.Cards {
				if hide := i != viewer && j != 0; hide != (c.V == 0) {
					t.Fatalf("viewer %d sees %+v of seat %d", viewer, c, i)
				}
			}
			if (p.Total != nil) != (i == viewer) {
				t.Fatalf("viewer %d: total of seat %d", viewer, i)
			}
		}
	}
	// While people pick, nobody sees what was picked.
	g = newGame(t, 1, Options{}, "", "", game.BotHard)
	do(t, g, 0, "open", request{Card: 1})
	b, _ := json.Marshal(g.Snapshot("p1", true).(Snapshot).Players)
	if strings.Contains(string(b), `"open":true`) {
		t.Fatal("a pick was shown early")
	}
}

// The share of the pot worked out from the spreads is what drawing hands from
// them gives.
func TestOddsMatchSimulation(t *testing.T) {
	g := deal(t, 9, [][]int{{7, 2, -1}, {5, 4, 1}, {3, 3, 2}}, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2)
	f := g.field(0)
	sps := f.spreads(false, nil)
	for i, s := range sps {
		total := s.gone
		for _, p := range s.p {
			total += p
		}
		if math.Abs(total-1) > 1e-6 {
			t.Fatalf("rival %d: %f", i, total)
		}
	}
	sh := shares(sps)
	const n = 200000
	mine := rankState(f.mine)
	got := 0.0
	for range n {
		best, ties := mine, 1.0
		for _, s := range sps {
			x, r := g.rng.Float64(), 0
			for r = range s.p {
				if x -= s.p[r]; x < 0 {
					break
				}
			}
			if r > best {
				best, ties = r, 0
			} else if r == mine {
				ties++
			}
		}
		if best == mine {
			got += 1 / ties
		}
	}
	if got /= n; math.Abs(got-sh[mine]) > 0.005 {
		t.Fatalf("share %f, simulated %f", sh[mine], got)
	}
}

func playOut(t testing.TB, g *Game) {
	total := len(g.players) * g.opts.Chips
	for n := 0; !g.IsFinished(); n++ {
		if n > 20000 {
			t.Fatalf("no end in round %d: %v", g.round, chips(g))
		}
		if g.phase == PhaseShow {
			g.Wake()
			continue
		}
		id := g.CurrentTurnPlayerID()
		a, ok := g.BotAction(id)
		if !ok {
			t.Fatalf("no move in %s", g.phase)
		}
		if _, err := g.ApplyAction(id, a); err != nil {
			t.Fatalf("%s %s: %v", id, a.Payload, err)
		}
		have := 0
		for _, p := range g.players {
			have += p.Chips
		}
		if g.phase != PhaseShow && g.phase != PhaseDone {
			have += g.pot
		}
		if have != total {
			t.Fatalf("%d chips of %d in %s", have, total, g.phase)
		}
	}
}

func TestBotsFinish(t *testing.T) {
	e, n, h := game.BotEasy, game.BotNormal, game.BotHard
	for i, levels := range [][]string{{e, h}, {h, h, h}, {e, n, h, h, n}, {e, e, n, n, h, h, h}} {
		for _, rounds := range []int{0, 10, 20} {
			g := newGame(t, int64(i+1), Options{Rounds: rounds, Chips: 20}, levels...)
			playOut(t, g)
			want(t, "stats", len(g.Stats()), 2)
			if rounds == 0 {
				want(t, "left", g.count(func(p *seat) bool { return !p.Out }), 1)
			}
		}
	}
}

// Everyone who could see the game leaves with the last person.
func TestEndsWhenOnlyBotsAreLeft(t *testing.T) {
	g := newGame(t, 1, Options{}, "", game.BotEasy, game.BotEasy)
	g.phase = PhaseShow
	g.players[0].Out, g.players[0].OutAt, g.players[0].Chips = true, 1, 0
	g.Wake()
	want(t, "finished", g.IsFinished(), true)
	want(t, "last", g.Standings()[2].PlayerID, "p0")
}

func TestTimeouts(t *testing.T) {
	g := newGame(t, 5, Options{Rounds: 10}, "", "", "")
	for n := 0; !g.IsFinished() && n < 5000; n++ {
		ids := g.ActivePlayerIDs()
		a, ok := g.TimeoutAction(ids[0])
		if !ok {
			t.Fatal("no timeout move")
		}
		if _, err := g.ApplyAction(ids[0], a); err != nil {
			t.Fatal(err)
		}
	}
	want(t, "finished", g.IsFinished(), true)
}

var compare = flag.Int("compare", 40, "matches per bot comparison")

// A stronger bot wins more than its share against three weaker ones.
func TestCompareBots(t *testing.T) {
	for _, c := range [][2]string{{game.BotHard, game.BotNormal}, {game.BotNormal, game.BotEasy}, {game.BotHard, game.BotEasy}} {
		wins := 0.0
		start, moves := time.Now(), 0
		for i := range *compare {
			levels := []string{c[1], c[1], c[1], c[1]}
			levels[i%4] = c[0]
			g := newGame(t, int64(1000+i), Options{}, levels...)
			playOut(t, g)
			moves += len(g.log)
			tied := g.count(func(p *seat) bool { return p.Chips == g.Standings()[0].Score })
			if g.players[i%4].Chips == g.Standings()[0].Score {
				wins += 1 / float64(tied)
			}
		}
		rate := wins / float64(*compare)
		t.Logf("%s vs 3 %s: %.0f%% (%s per move)", c[0], c[1], 100*rate, time.Since(start)/time.Duration(moves))
		if rate < 0.25 {
			t.Errorf("%s wins only %.0f%% against %s", c[0], 100*rate, c[1])
		}
	}
}
