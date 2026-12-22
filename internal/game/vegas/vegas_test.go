package vegas

import (
	"encoding/json"
	"fmt"
	mrand "math/rand"
	"os"
	"reflect"
	"runtime"
	"strconv"
	"sync"
	"testing"
	"time"

	"webboardgames/internal/game"
)

func players(n int, level string) []game.PlayerInfo {
	out := make([]game.PlayerInfo, n)
	for i := range out {
		out[i] = game.PlayerInfo{ID: string(rune('a' + i)), Name: string(rune('A' + i)), IsBot: level != "", BotLevel: level, Seat: i}
	}
	return out
}

func newGame(t testing.TB, n int, level string, seed int64, o Options) *Game {
	t.Helper()
	g, err := newWithSeed(players(n, level), seed, o)
	if err != nil {
		t.Fatal(err)
	}
	return g
}

func act(typ string, payload any) game.Action {
	b, _ := json.Marshal(payload)
	return game.Action{Type: typ, Payload: b}
}

func do(t testing.TB, g *Game, id string, a game.Action) game.ActionResult {
	t.Helper()
	res, err := g.ApplyAction(id, a)
	if err != nil {
		t.Fatalf("%s: %v", a.Type, err)
	}
	return res
}

func TestPlayerLimits(t *testing.T) {
	for _, n := range []int{1, 6} {
		if _, err := newWithSeed(players(n, ""), 1, Options{}); err == nil {
			t.Errorf("%d players accepted", n)
		}
	}
}

func TestOptions(t *testing.T) {
	raw, err := NormalizeOptions(json.RawMessage(`{"neutral":true,"junk":1}`))
	if err != nil || string(raw) != `{"neutral":true,"biggie":false}` {
		t.Errorf("got %s, %v", raw, err)
	}
	if _, err := NormalizeOptions(json.RawMessage(`[]`)); err == nil {
		t.Error("bad options accepted")
	}
}

func TestSettle(t *testing.T) {
	d := func(counts ...int) (out [MaxPlayers + 1]pile) {
		for i, c := range counts {
			out[i].Count = c
		}
		return out
	}
	won := func(lines []payLine) map[int]int {
		m := map[int]int{}
		for _, l := range lines {
			if l.Note > 0 {
				m[l.Seat] = l.Note
			}
		}
		return m
	}
	big := d(2, 3)
	big[0].Big = true // counts 3: ties with seat 1
	for _, c := range []struct {
		name  string
		notes []int
		dice  [MaxPlayers + 1]pile
		want  map[int]int
	}{
		{"tie in the middle drops out", []int{8, 3, 1}, d(5, 3, 3, 1), map[int]int{0: 8, 3: 3}},
		{"everyone tied", []int{4, 4}, d(2, 1, 2, 1), map[int]int{}},
		{"lone die beats a tie", []int{9}, d(5, 5, 1), map[int]int{2: 9}},
		{"more players than notes", []int{7}, d(3, 2, 1), map[int]int{0: 7}},
		{"biggie counts two", []int{6}, big, map[int]int{}},
		{"neutral wins like a player", []int{8, 3}, d(1, 0, 0, 0, 0, 2), map[int]int{Neutral: 8, 0: 3}},
	} {
		if got := won(settle(c.notes, c.dice)); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}

// The playouts' fast pay must agree with settle.
func TestPayMatchesSettle(t *testing.T) {
	rng := mrand.New(mrand.NewSource(1))
	for i := 0; i < 20000; i++ {
		var notes [Faces][]int
		for v, n := 9, rng.Intn(5); n > 0; n-- {
			notes[0] = append(notes[0], v)
			v -= rng.Intn(2)
		}
		s := sim{n: MaxPlayers, notes: &notes}
		var dice [MaxPlayers + 1]pile
		for k := range dice {
			dice[k].Count = rng.Intn(5)
			s.power[0][k] = int8(dice[k].power())
		}
		var want [MaxPlayers + 1]int
		for _, l := range settle(notes[0], dice) {
			want[l.Seat] = l.Note
		}
		if got := s.pay(0); got != want {
			t.Fatalf("notes %v dice %v: pay %v, settle %v", notes[0], dice, got, want)
		}
	}
}

func TestPlaceTakesAllDiceOfTheFace(t *testing.T) {
	g := newGame(t, 2, "", 1, Options{Neutral: true, Biggie: true})
	id := g.CurrentTurnPlayerID()
	other := g.players[1-g.turn].ID
	if _, err := g.ApplyAction(id, act("place", map[string]int{"casino": 1})); err == nil {
		t.Error("placed before rolling")
	}
	if _, err := g.ApplyAction(other, act("roll", nil)); err == nil {
		t.Error("rolled out of turn")
	}
	do(t, g, id, act("roll", nil))
	if _, err := g.ApplyAction(id, act("roll", nil)); err == nil {
		t.Error("rolled twice")
	}
	me := g.turn
	g.rolled = roll{Reg: [Faces]int{3, 0, 4}, White: [Faces]int{1, 3}, Big: 1}
	if _, err := g.ApplyAction(id, act("place", map[string]int{"casino": 6})); err == nil {
		t.Error("placed a face that was not rolled")
	}
	do(t, g, id, act("place", map[string]int{"casino": 1}))
	c := g.casinos[0]
	if c.Dice[me] != (pile{Count: 4, Big: true}) || c.Dice[me].power() != 5 || c.Dice[Neutral].Count != 1 {
		t.Errorf("casino 1: %+v", c.Dice)
	}
	if p := g.players[me]; p.Reg != 4 || p.Big || p.White != 3 {
		t.Errorf("hand: %+v", p)
	}
	if g.turn != 1-me || g.phase != PhaseRoll {
		t.Errorf("turn %d phase %s", g.turn, g.phase)
	}
}

func TestNeutralDiceCounts(t *testing.T) {
	for n, want := range map[int]int{2: 8, 3: 8, 4: 8, 5: 10} {
		g := newGame(t, n, "", 3, Options{Neutral: true})
		total := 0
		for _, p := range g.players {
			total += p.White
		}
		for _, c := range g.casinos {
			total += c.Dice[Neutral].Count
		}
		if total != want {
			t.Errorf("%d players: %d neutral dice, want %d", n, total, want)
		}
	}
}

// A player whose turn comes up with no dice left is skipped.
func TestSkipsPlayersWithoutDice(t *testing.T) {
	g := newGame(t, 3, "", 1, Options{})
	me := g.turn
	g.players[(me+1)%3].Reg = 0
	do(t, g, g.CurrentTurnPlayerID(), act("auto", nil))
	if g.turn != (me+2)%3 {
		t.Errorf("turn %d after %d", g.turn, me)
	}
}

func TestStandingsTieBreak(t *testing.T) {
	g := newGame(t, 4, "", 1, Options{})
	g.players[0].Notes = []int{5}
	g.players[1].Notes = []int{9, 1}
	g.players[2].Notes = []int{4, 3, 3}
	g.players[3].Notes = []int{5, 5}
	var got []string
	for _, s := range g.Standings() {
		got = append(got, fmt.Sprint(s.Rank, s.Name))
	}
	if want := []string{"1C", "2B", "2D", "4A"}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestPayoutWaitsForHumansOrTheClock(t *testing.T) {
	now := time.Unix(1000, 0)
	toPayout := func() *Game {
		g := newGame(t, 3, "", 5, Options{})
		g.players[2].IsBot = true
		g.clock = func() time.Time { return now }
		for g.playing() {
			do(t, g, g.CurrentTurnPlayerID(), act("auto", nil))
		}
		return g
	}
	g := toPayout()
	if ids := g.ActivePlayerIDs(); g.phase != PhasePayout || len(ids) != 2 {
		t.Fatalf("phase %s, waiting for %v", g.phase, ids)
	}
	first := g.starter
	do(t, g, "a", act("next", nil))
	if g.phase != PhasePayout {
		t.Fatal("moved on before everyone confirmed")
	}
	do(t, g, "b", act("next", nil))
	if g.phase != PhaseRoll || g.round != 2 || g.turn != (first+1)%3 {
		t.Errorf("phase %s round %d turn %d", g.phase, g.round, g.turn)
	}

	g = toPayout()
	if _, ok := g.Wake(); ok || g.WakeAfter() != PayoutPause {
		t.Error("woke early")
	}
	now = now.Add(PayoutPause)
	if _, ok := g.Wake(); !ok || g.round != 2 {
		t.Error("the clock did not start the next round")
	}
}

// Random whole games with every player count and option: no stall, all 54
// notes and all dice accounted for, no money or tip shown to the wrong viewer.
func TestRandomFullGames(t *testing.T) {
	for i := 0; i < 600; i++ {
		rng := mrand.New(mrand.NewSource(int64(i)))
		n := MinPlayers + rng.Intn(MaxPlayers-MinPlayers+1)
		o := Options{Neutral: rng.Intn(2) == 0, Biggie: rng.Intn(2) == 0}
		g := newGame(t, n, "", int64(i), o)
		steps := 0
		for !g.IsFinished() {
			if steps++; steps > 2000 {
				t.Fatalf("game %d stalled in %s", i, g.phase)
			}
			checkState(t, g, n, i%20 == 0 && steps%25 == 0)
			ids := g.ActivePlayerIDs()
			id := ids[rng.Intn(len(ids))]
			switch g.phase {
			case PhaseRoll:
				do(t, g, id, act("roll", nil))
			case PhasePlace:
				f := 1 + rng.Intn(Faces)
				for g.rolled.count(f) == 0 {
					f = f%Faces + 1
				}
				do(t, g, id, act("place", map[string]int{"casino": f}))
			case PhasePayout:
				do(t, g, id, act("next", nil))
			}
		}
		if s := g.Snapshot("a", false).(Snapshot); len(s.Standings) != n || s.Players[n-1].Money < 0 {
			t.Fatalf("game %d: the end must show everything: %+v", i, s.Players)
		}
	}
}

func checkState(t *testing.T, g *Game, n int, tips bool) {
	t.Helper()
	notes := len(g.deck)
	dice := 0
	for _, p := range g.players {
		notes += len(p.Notes)
		dice += p.dice()
	}
	for _, c := range g.casinos {
		if g.playing() {
			notes += len(c.Notes)
		}
		for _, d := range c.Dice {
			dice += d.Count
		}
	}
	want := n * DicePer
	if g.opts.Neutral {
		want += max(8, 2*n)
	}
	if notes != 54 || dice != want {
		t.Fatalf("%d notes, %d dice (want 54, %d)", notes, dice, want)
	}
	for v := -1; v < n; v++ {
		id := "watcher"
		if v >= 0 {
			id = g.players[v].ID
		}
		s := g.Snapshot(id, tips).(Snapshot)
		for k, p := range s.Players {
			if (p.Money >= 0) != (k == v) {
				t.Fatalf("viewer %d sees seat %d's money as %d", v, k, p.Money)
			}
		}
		for _, r := range s.Roll {
			if (r.Expect != nil) != (tips && v == g.turn) {
				t.Fatalf("viewer %d, turn %d: tip %v", v, g.turn, r.Expect)
			}
		}
	}
}

// Asking for tips must not change what the dice do next.
func TestTipsDoNotTouchTheDice(t *testing.T) {
	a, b := newGame(t, 3, "", 9, Options{}), newGame(t, 3, "", 9, Options{})
	for i := 0; i < 10; i++ {
		id := a.CurrentTurnPlayerID()
		do(t, a, id, act("roll", nil))
		do(t, b, id, act("roll", nil))
		a.Snapshot(id, true)
		if a.rolled != b.rolled {
			t.Fatal("dice differ after a tip")
		}
		f := 1
		for a.rolled.count(f) == 0 {
			f++
		}
		do(t, a, id, act("place", map[string]int{"casino": f}))
		do(t, b, id, act("place", map[string]int{"casino": f}))
	}
}

// match plays a bot game and returns each seat's share of the win.
func match(levels []string, seed int64, o Options) []float64 {
	ps := players(len(levels), game.BotEasy)
	for i := range ps {
		ps[i].BotLevel = levels[i]
	}
	g, err := newWithSeed(ps, seed, o)
	if err != nil {
		panic(err)
	}
	for !g.IsFinished() {
		if g.phase == PhasePayout {
			g.advance()
			continue
		}
		id := g.CurrentTurnPlayerID()
		a, ok := g.BotAction(id)
		if !ok {
			panic("bot has no move")
		}
		if _, err := g.ApplyAction(id, a); err != nil {
			panic(err) // runs off the test goroutine
		}
	}
	st := g.Standings()
	top := 0
	for _, s := range st {
		if s.Rank == 1 {
			top++
		}
	}
	out := make([]float64, len(levels))
	for _, s := range st[:top] {
		out[g.seatOf(s.PlayerID)] = 1 / float64(top)
	}
	return out
}

// One hard bot against easy ones must win clearly more than its fair share.
// VEGAS_COMPARE=<games> prints the table for all player counts.
func TestHardBeatsEasy(t *testing.T) {
	games, counts := 60, []int{2, 4}
	if v, _ := strconv.Atoi(os.Getenv("VEGAS_COMPARE")); v > 0 {
		games, counts = v, []int{2, 3, 4, 5}
	}
	workers := max(1, runtime.NumCPU()/2)
	for _, o := range []Options{{}, {Neutral: true, Biggie: true}} {
		for _, n := range counts {
			share := make([]float64, games)
			var wg sync.WaitGroup
			for w := 0; w < workers; w++ {
				wg.Add(1)
				go func() {
					defer wg.Done()
					for i := w; i < games; i += workers {
						levels := make([]string, n)
						levels[i%n] = game.BotHard
						share[i] = match(levels, int64(i), o)[i%n]
					}
				}()
			}
			wg.Wait()
			wins := 0.0
			for _, v := range share {
				wins += v
			}
			rate := wins / float64(games)
			t.Logf("%+v %d players: hard wins %.1f%% (even = %.1f%%)", o, n, 100*rate, 100/float64(n))
			if rate <= 1/float64(n) {
				t.Errorf("hard bot is no better than easy with %d players", n)
			}
		}
	}
}

func BenchmarkHardMove(b *testing.B) {
	g := newGame(b, 5, game.BotHard, 1, Options{Neutral: true, Biggie: true})
	g.roll()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		g.choose(g.turn)
	}
}
