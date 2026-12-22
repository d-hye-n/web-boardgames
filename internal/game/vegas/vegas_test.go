package vegas

import (
	"encoding/json"
	"fmt"
	mrand "math/rand"
	"os"
	"reflect"
	"runtime"
	"strconv"
	"strings"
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
	for _, n := range []int{1, 9} {
		if _, err := newWithSeed(players(n, ""), 1, Options{}); err == nil {
			t.Errorf("%d players accepted", n)
		}
	}
}

func TestOptions(t *testing.T) {
	raw, err := NormalizeOptions(json.RawMessage(`{"neutral":true,"junk":1}`))
	if err != nil || parseOptions(raw) != (Options{Neutral: true}) {
		t.Errorf("got %s, %v", raw, err)
	}
	if _, err := NormalizeOptions(json.RawMessage(`[]`)); err == nil {
		t.Error("bad options accepted")
	}
}

// dice puts n dice of each seat on a casino.
func dice(counts ...int8) (out [MaxPlayers + 1]pile) {
	for i, c := range counts {
		out[i].Count = c
	}
	return out
}

func TestPay(t *testing.T) {
	big := dice(2, 3)
	big[0].Big = true // counts 3: ties with seat 1
	for _, c := range []struct {
		name  string
		notes []int
		dice  [MaxPlayers + 1]pile
		want  keys
	}{
		{"tie in the middle drops out", []int{8, 3, 1}, dice(5, 3, 3, 1), keys{8, 0, 0, 3}},
		{"everyone tied", []int{4, 4}, dice(2, 1, 2, 1), keys{}},
		{"lone die beats a tie", []int{9}, dice(5, 5, 1), keys{0, 0, 9}},
		{"more players than notes", []int{7}, dice(3, 2, 1), keys{7}},
		{"biggie counts two", []int{6}, big, keys{}},
		{"neutral wins like a player", []int{8, 3}, dice(1, 0, 0, 0, 0, 2), keys{3, 0, 0, 0, 0, 8}},
	} {
		tb := table{}
		tb.at[0], tb.notes[0] = c.dice, c.notes
		if got := tb.pay(0); got != c.want {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}

// The rulebook's example: 3x3 against 4+4+1 (same count, same sum, higher die
// wins) and 6+6.
func TestSlotTieBreak(t *testing.T) {
	tb := table{hasSlot: true}
	tb.slot[2] = slotRow{Seat: 0, Own: pile{Count: 3}}
	tb.slot[5] = slotRow{Seat: 1, Own: pile{Count: 2}}
	tb.slot[3] = slotRow{Seat: 2, Own: pile{Count: 2}}
	tb.slot[0] = slotRow{Seat: 2, Own: pile{Count: 1}}
	tb.notes[Slot] = []int{9, 5, 2}
	if got := tb.pay(Slot); got != (keys{5, 2, 9}) {
		t.Errorf("got %v", got)
	}
	if tb.slotTakes(3) || !tb.slotTakes(2) {
		t.Error("a number may be used once only")
	}
}

func TestPlaceTakesAllDiceOfTheFace(t *testing.T) {
	g := newGame(t, 2, "", 1, Options{Neutral: true, Biggie: true})
	id := g.CurrentTurnPlayerID()
	other := g.players[1-g.turn].ID
	if _, err := g.ApplyAction(id, act("place", request{Face: 1, Casino: 1})); err == nil {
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
	g.rolled = roll{Reg: [Faces]int8{3, 0, 4}, White: [Faces]int8{1, 3}, Big: 1}
	for _, p := range []request{{Face: 6, Casino: 6}, {Face: 1, Casino: 2}, {Face: 1, Casino: 7}, {Face: 9, Casino: 9}, {}} {
		if _, err := g.ApplyAction(id, act("place", p)); err == nil {
			t.Errorf("accepted %+v", p)
		}
	}
	do(t, g, id, act("place", request{Face: 1, Casino: 1}))
	c := g.at[0]
	if c[me] != (pile{Count: 4, Big: true}) || c[me].power() != 5 || c[Neutral].Count != 1 {
		t.Errorf("casino 1: %+v", c)
	}
	if h := g.hand[me]; h != (hand{Reg: 4, White: 3}) {
		t.Errorf("hand: %+v", h)
	}
	if g.turn != 1-me || g.phase != PhaseRoll {
		t.Errorf("turn %d phase %s", g.turn, g.phase)
	}
}

func TestNeutralDiceCounts(t *testing.T) {
	for n, want := range map[int]int{2: 8, 3: 8, 4: 8, 5: 10, 8: 16} {
		g := newGame(t, n, "", 3, Options{Neutral: true})
		total := 0
		for _, h := range g.hand {
			total += int(h.White)
		}
		for _, c := range g.at {
			total += int(c[Neutral].Count)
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
	g.hand[(me+1)%3].Reg = 0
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

// The beggar rule turns the order around, tie-break included.
func TestBeggarStandings(t *testing.T) {
	g := newGame(t, 4, "", 1, Options{Beggar: true})
	g.players[0].Notes = []int{5, 5}
	g.players[1].Notes = []int{9, 1}
	g.players[2].Notes = []int{4, 3, 3}
	var got []string
	for _, s := range g.Standings() {
		got = append(got, fmt.Sprint(s.Rank, s.Name, s.Score))
	}
	if want := []string{"1D0", "2A10", "2B10", "4C10"}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

// In the last round the hard bot takes what keeps it poorest.
func TestBeggarBotAvoidsMoney(t *testing.T) {
	for _, beggar := range []bool{false, true} {
		g := newGame(t, 2, game.BotHard, 1, Options{Beggar: beggar})
		g.round, g.phase = Rounds, PhasePlace
		me := g.turn
		for c := 0; c < Faces; c++ {
			g.notes[c] = []int{1}
		}
		g.notes[0], g.notes[1] = []int{9}, []int{9} // the first is mine for one die
		g.at[1][1-me].Count = 5                     // the second is not
		g.hand[me].Reg, g.hand[1-me].Reg = 2, 0
		g.rolled = roll{Reg: [Faces]int8{1, 1}}
		want := 1
		if beggar {
			want = 2
		}
		if got := g.choosePlace(true); got.Face != want {
			t.Errorf("beggar %v: chose casino %d, want %d", beggar, got.Face, want)
		}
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

// randomMove picks any legal move, cards included.
func randomMove(g *Game, s int, rng *mrand.Rand) game.Action {
	me := g.players[s]
	if len(me.Cards) > 0 && rng.Intn(2) == 0 {
		c := me.Cards[rng.Intn(len(me.Cards))]
		if g.canPlay(s, c) {
			p := request{Card: c}
			switch c {
			case CardBack:
				reg, big := g.takeable()
				p.N, p.Big = rng.Intn(reg+1), big && rng.Intn(2) == 0
				if p.N == 0 {
					p.Big = big
				}
				if p.N == 0 && !p.Big {
					p.N = 1
				}
			case CardDouble:
				p.Face = g.doubles()[0]
				p.Casino = 1 + rng.Intn(Faces)
				if g.slotTakes(p.Face) && rng.Intn(3) == 0 {
					p.Casino = Slot + 1
				}
			case CardTurn:
				for p.Face = 1; g.rolled.count(p.Face) == 0; {
					p.Face++
				}
			case CardSwap:
				p.Note = me.Won[rng.Intn(len(me.Won))]
			case CardSkip:
				if c := rng.Intn(casinos); g.open(c) {
					if xs := g.mine(s, c); len(xs) > 0 {
						x := xs[rng.Intn(len(xs))]
						p.Casino, p.Big, p.Face = c+1, x.Big, x.Face
					}
				}
			}
			return act("card", p)
		}
	}
	switch g.phase {
	case PhaseRoll:
		return act("roll", nil)
	case PhasePlace:
		if g.canReroll() && rng.Intn(3) == 0 {
			return act("reroll", nil)
		}
		os := g.placements()
		o := os[rng.Intn(len(os))]
		return act("place", request{Face: o.Face, Casino: o.To + 1})
	case PhaseKick:
		xs := g.targets(g.just.To, nil)
		x := xs[rng.Intn(len(xs))]
		return act("kick", request{Seat: viewSeat(x.Seat), Big: x.Big, Face: x.Face})
	case PhaseNote:
		return act("note", request{Casino: 1 + rng.Intn(Faces)})
	case PhaseAfter:
		return act("end", nil)
	}
	return act("next", nil)
}

func randomOptions(rng *mrand.Rand) (o Options) {
	for _, b := range []*bool{&o.Neutral, &o.Biggie, &o.Kicker, &o.Slot, &o.Rich, &o.Rainbow, &o.Scaled, &o.Bonus, &o.Action, &o.Beggar} {
		*b = rng.Intn(2) == 0
	}
	return o
}

// Random whole games with every player count and option: no stall, all notes
// and dice accounted for, nothing secret shown to the wrong viewer.
func TestRandomFullGames(t *testing.T) {
	t.Parallel()
	used := map[string]int{}
	for i := 0; i < 1500; i++ {
		rng := mrand.New(mrand.NewSource(int64(i)))
		n := MinPlayers + rng.Intn(MaxPlayers-MinPlayers+1)
		o := randomOptions(rng)
		g := newGame(t, n, "", int64(i), o)
		steps := 0
		for !g.IsFinished() {
			if steps++; steps > 3000 {
				t.Fatalf("game %d stalled in %s", i, g.phase)
			}
			checkState(t, g, n, i%20 == 0 && steps%25 == 0)
			ids := g.ActivePlayerIDs()
			id := ids[rng.Intn(len(ids))]
			a := randomMove(g, g.seatOf(id), rng)
			if a.Type == "card" {
				var p request
				_ = json.Unmarshal(a.Payload, &p)
				used[p.Card]++
			}
			do(t, g, id, a)
		}
		if s := g.Snapshot("a", false).(Snapshot); len(s.Standings) != n || s.Players[n-1].Money < 0 {
			t.Fatalf("game %d: the end must show everything: %+v", i, s.Players)
		}
	}
	for _, c := range cardIDs {
		if used[c] < 20 {
			t.Errorf("card %s was played %d times", c, used[c])
		}
	}
}

func checkState(t *testing.T, g *Game, n int, tips bool) {
	t.Helper()
	notes, dice, gone := len(g.deck), 0, 0
	for s, p := range g.players {
		notes += len(p.Notes)
		dice += g.hand[s].dice()
		if g.hand[s] != (hand{Reg: max(g.hand[s].Reg, 0), White: max(g.hand[s].White, 0), Kick: max(g.hand[s].Kick, 0), Big: g.hand[s].Big}) {
			t.Fatalf("negative dice: %+v", g.hand[s])
		}
	}
	for c := range g.notes {
		if g.playing() {
			notes += len(g.notes[c])
		}
		for _, d := range g.piles(c) {
			dice += int(d.Count)
			if d.Count < 0 || d.Big && d.Count == 0 {
				t.Fatalf("bad pile %+v", d)
			}
		}
	}
	if g.phase == PhaseNote {
		notes++
	}
	want, set := n*DicePer, 54
	if g.opts.Neutral {
		want += max(8, 2*n)
	}
	if g.opts.Kicker { // used kickers and white dice knocked out are gone for the round
		gone += 2 * n * g.each()
	}
	if g.opts.Rich {
		set += richNotes
	}
	lost := 0 // rainbows turned over leave the game
	if g.opts.Rainbow {
		set += rainbows
		lost = rainbows
	}
	sets := 1
	for _, l := range g.log {
		if strings.Contains(l, "새 지폐를") {
			sets++
		}
	}
	wantNotes := set * sets
	lost *= sets
	if notes > wantNotes || notes < wantNotes-lost || dice > want || dice < want-gone {
		t.Fatalf("%s: %d notes, %d dice (want %d, %d)", g.phase, notes, dice, wantNotes, want)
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
			if (r.Expect != nil) != (tips && v == g.turn && len(r.To) > 0) {
				t.Fatalf("viewer %d, turn %d: tip %v", v, g.turn, r.Expect)
			}
		}
		if v < 0 && (s.Cards != nil || s.Bonus != nil || s.Won != nil || s.Mine != nil) {
			t.Fatal("a watcher sees a hand")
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
		o := a.placements()[0]
		do(t, a, id, act("place", request{Face: o.Face, Casino: o.To + 1}))
		do(t, b, id, act("place", request{Face: o.Face, Casino: o.To + 1}))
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
		ids := g.ActivePlayerIDs()
		if len(ids) == 0 {
			g.advance()
			continue
		}
		id := ids[0]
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
	t.Parallel()
	games, counts := 80, []int{2, 4}
	if v, _ := strconv.Atoi(os.Getenv("VEGAS_COMPARE")); v > 0 {
		games, counts = v, []int{2, 3, 4, 5, 6, 8}
	}
	workers := max(1, runtime.NumCPU()/2)
	for _, o := range []Options{{}, {Neutral: true, Biggie: true}, {Beggar: true}, {Neutral: true, Biggie: true, Beggar: true}} {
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

// set prepares a turn for seat 0 with the given cards and dice.
func set(t *testing.T, o Options, phase string, r roll, cards ...string) *Game {
	g := newGame(t, 2, "", 1, o)
	g.beginTurn(0)
	g.phase, g.rolled = phase, r
	g.players[0].Cards, g.players[1].Cards = cards, nil
	for c := range g.notes {
		if g.open(c) {
			g.notes[c] = []int{5}
		}
	}
	return g
}

func TestKicker(t *testing.T) {
	r := roll{Reg: [Faces]int8{2, 6 - 2}, Kick: [Faces]int8{1, 0, 0, 0, 0, 1}}
	g := set(t, Options{Kicker: true}, PhasePlace, r)
	g.at[0][1] = pile{Count: 3, Big: true}
	g.hand[1] = hand{}
	do(t, g, "a", act("place", request{Face: 1, Casino: 1}))
	if g.phase != PhaseKick {
		t.Fatalf("phase %s, want a choice", g.phase)
	}
	if _, err := g.ApplyAction("a", act("kick", request{Seat: -1})); err == nil {
		t.Error("kicked a die that is not there")
	}
	do(t, g, "a", act("kick", request{Seat: 1, Big: true}))
	if g.at[0][1] != (pile{Count: 2}) || g.at[0][0].Count != 2 || g.hand[1] != (hand{Big: true}) || g.hand[0].Kick != 1 {
		t.Errorf("after the kick: %+v, hands %+v", g.at[0], g.hand[:2])
	}
	if g.turn != 1 || g.phase != PhaseRoll {
		t.Error("the kicked player must be back in the game")
	}

	// On an empty casino a kicker does nothing, alone with my dice it takes one.
	g = set(t, Options{Kicker: true}, PhasePlace, r)
	do(t, g, "a", act("place", request{Face: 6, Casino: 6}))
	if g.phase != PhaseRoll || g.hand[0] != (hand{Reg: 6, Kick: 1}) {
		t.Errorf("phase %s hand %+v", g.phase, g.hand[0])
	}
	g = set(t, Options{Kicker: true}, PhasePlace, r)
	do(t, g, "a", act("place", request{Face: 1, Casino: 1}))
	if g.at[0][0].Count != 1 || g.hand[0] != (hand{Reg: 5, Kick: 1}) {
		t.Errorf("casino %+v hand %+v", g.at[0][0], g.hand[0])
	}
}

func TestStakeAndRainbow(t *testing.T) {
	for n, want := range map[int]int{2: 3, 3: 4, 4: 5, 5: 6, 8: 9} {
		if g := newGame(t, n, "", 1, Options{Scaled: true}); g.stake() != want {
			t.Errorf("%d players: stake %d, want %d", n, g.stake(), want)
		}
	}
	g := set(t, Options{Rainbow: true}, PhaseRoll, roll{})
	g.notes[0] = []int{7, Rainbow, 1}
	g.deck = []int{Rainbow, 9, 2}
	g.revealRainbows(0)
	if !reflect.DeepEqual(g.notes[0], []int{9, 7, 1}) || !reflect.DeepEqual(g.deck, []int{2}) {
		t.Errorf("notes %v deck %v", g.notes[0], g.deck)
	}
}

// With eight players one set of notes does not last: no casino may stay empty.
func TestNotesDoNotRunOut(t *testing.T) {
	g := newGame(t, MaxPlayers, "", 1, Options{Slot: true, Scaled: true})
	g.deck = g.deck[:4]
	g.startRound()
	for c, notes := range g.notes {
		sum := 0
		for _, v := range notes {
			sum += v
		}
		if sum < g.stake() {
			t.Errorf("casino %d holds %v, want %d", c+1, notes, g.stake())
		}
	}
	for _, p := range g.players {
		if h := g.hand[g.seatOf(p.ID)]; h.dice() != DicePer {
			t.Errorf("%s has %+v", p.Name, h)
		}
	}
}

// From six players on everyone gets one kicker and one card.
func TestCrowdHandouts(t *testing.T) {
	for n, want := range map[int]int{5: 2, 6: 1, 8: 1} {
		g := newGame(t, n, "", 1, allOptions)
		for s, p := range g.players {
			if h := g.hand[s]; int(h.Kick) != want || len(p.Cards) != want || len(p.Bonus) != want || h.Reg+h.Kick+1 != DicePer {
				t.Errorf("%d players: hand %+v, cards %v, bonus %v", n, h, p.Cards, p.Bonus)
			}
		}
	}
}

func TestBonusCards(t *testing.T) {
	g := set(t, Options{Bonus: true}, PhaseRoll, roll{})
	g.players[0].Bonus, g.players[1].Bonus = []int{5, 5}, []int{5, 6}
	g.at[0][0], g.at[1][0], g.at[2][1] = pile{Count: 1}, pile{Count: 1}, pile{Count: 1}
	g.payOut()
	if a, b := g.players[0], g.players[1]; a.Level != 3 || b.Level != 2 || a.money() != 25 || b.money() != 15 {
		t.Errorf("levels %d %d, money %d %d", a.Level, b.Level, a.money(), b.money())
	}
}

func TestCardTie(t *testing.T) {
	g := set(t, Options{Action: true}, PhaseRoll, roll{}, CardTie)
	do(t, g, "a", act("card", request{Card: CardTie}))
	g.at[0], g.at[1] = dice(2, 2), dice(3, 3)
	g.notes[0], g.notes[1] = []int{9, 1}, []int{4}
	g.payOut()
	if a, b := g.players[0], g.players[1]; !reflect.DeepEqual(a.Won, []int{9}) || b.Won != nil {
		t.Errorf("won %v and %v", a.Won, b.Won)
	}
}

func TestCardTwo(t *testing.T) {
	g := set(t, Options{Action: true, Slot: true}, PhaseRoll, roll{}, CardTwo)
	do(t, g, "a", act("card", request{Card: CardTwo}))
	g.endTurn()
	do(t, g, "b", act("roll", nil))
	g.rolled = roll{Reg: [Faces]int8{4, 4}}
	do(t, g, "b", act("place", request{Face: 1, Casino: 7}))
	if g.turn != 1 || g.phase != PhasePlace {
		t.Fatalf("turn %d phase %s", g.turn, g.phase)
	}
	if _, err := g.ApplyAction("b", act("place", request{Face: 2, Casino: 7})); err == nil {
		t.Error("used the same casino twice")
	}
	do(t, g, "b", act("place", request{Face: 2, Casino: 2}))
	if g.turn != 0 || g.players[1].Two || g.twoBy != -1 {
		t.Error("the card must be over")
	}
}

func TestCardBackAndTurn(t *testing.T) {
	r := roll{Reg: [Faces]int8{4, 3}, Big: 1}
	g := set(t, Options{Action: true, Biggie: true}, PhasePlace, r, CardBack, CardTurn)
	do(t, g, "a", act("place", request{Face: 1, Casino: 1}))
	if g.phase != PhaseAfter {
		t.Fatalf("phase %s", g.phase)
	}
	do(t, g, "a", act("card", request{Card: CardTurn, Face: 2}))
	if g.at[0][0] != (pile{Count: 8, Big: true}) || g.at[1][0].Count != 0 {
		t.Fatalf("turned: %+v", g.at[:2])
	}
	if _, err := g.ApplyAction("a", act("card", request{Card: CardBack, N: 8})); err == nil {
		t.Error("took back more than placed")
	}
	do(t, g, "a", act("card", request{Card: CardBack, N: 5, Big: true}))
	if g.at[0][0] != (pile{Count: 2}) || g.hand[0] != (hand{Reg: 5, Big: true}) || g.turn != 1 {
		t.Errorf("casino %+v hand %+v turn %d", g.at[0][0], g.hand[0], g.turn)
	}
}

func TestCardDouble(t *testing.T) {
	r := roll{Reg: [Faces]int8{2, 3, 1}, Kick: [Faces]int8{0, 0, 1}}
	g := set(t, Options{Action: true, Kicker: true}, PhasePlace, r, CardDouble)
	if _, err := g.ApplyAction("a", act("card", request{Card: CardDouble, Face: 2, Casino: 5})); err == nil || len(g.players[0].Cards) != 1 {
		t.Error("three dice are no double, and the card must stay")
	}
	g.at[4][1].Count = 1
	do(t, g, "a", act("card", request{Card: CardDouble, Face: 3, Casino: 5}))
	do(t, g, "a", act("kick", request{Seat: 1}))
	if g.at[4][0].Count != 1 || g.at[4][1].Count != 0 || g.hand[1].dice() != 9 {
		t.Errorf("casino 5: %+v", g.at[4])
	}
}

func TestCardEarly(t *testing.T) {
	g := set(t, Options{Action: true}, PhasePlace, roll{Reg: [Faces]int8{3, 5}}, CardEarly)
	g.notes[0] = []int{8, 2}
	do(t, g, "a", act("place", request{Face: 1, Casino: 1}))
	do(t, g, "a", act("card", request{Card: CardEarly}))
	if g.turn != 1 || g.players[0].Won != nil {
		t.Fatal("paid out at once")
	}
	do(t, g, "b", act("roll", nil))
	g.rolled = roll{Reg: [Faces]int8{0, 8}}
	do(t, g, "b", act("place", request{Face: 2, Casino: 2}))
	if !reflect.DeepEqual(g.players[0].Won, []int{8}) || !reflect.DeepEqual(g.notes[0], []int{2}) || g.at[0][0].Count != 3 {
		t.Errorf("won %v, left %v", g.players[0].Won, g.notes[0])
	}
}

func TestCardPickAndSwap(t *testing.T) {
	g := set(t, Options{Action: true, Rainbow: true}, PhaseRoll, roll{}, CardPick)
	g.notes[2] = []int{Rainbow}
	g.deck = []int{4, 9, Rainbow, 1, 6, 3}
	do(t, g, "a", act("card", request{Card: CardPick}))
	if g.phase != PhaseNote || g.drawn != 6 || !reflect.DeepEqual(g.notes[2], []int{4}) || !reflect.DeepEqual(g.deck, []int{3, 1, 9}) {
		t.Fatalf("phase %s drew %d, notes %v deck %v", g.phase, g.drawn, g.notes[2], g.deck)
	}
	do(t, g, "a", act("note", request{Casino: 3}))
	if !reflect.DeepEqual(g.notes[2], []int{6, 4}) || g.phase != PhaseRoll {
		t.Errorf("notes %v phase %s", g.notes[2], g.phase)
	}

	g.players[0].Cards = []string{CardSwap}
	g.at[0][0].Count = 1
	g.payOut()
	g.deck = []int{Rainbow, 9}
	do(t, g, "a", act("card", request{Card: CardSwap, Note: 5}))
	if p := g.players[0]; !reflect.DeepEqual(p.Notes, []int{9}) || p.Blind != 4 || g.rounds[0].won[0] != 9 {
		t.Errorf("%+v", p)
	}
	for _, l := range g.log {
		if l == moneyLabel(9) {
			t.Error("the new note is a secret")
		}
	}
}

func TestCardSkip(t *testing.T) {
	g := set(t, Options{Action: true}, PhaseRoll, roll{}, CardSkip)
	g.at[3][0].Count = 2
	g.hand[0].Reg = 6
	if _, err := g.ApplyAction("a", act("card", request{Card: CardSkip, Casino: 1})); err == nil {
		t.Error("took back a die that is not there")
	}
	do(t, g, "a", act("card", request{Card: CardSkip, Casino: 4}))
	if g.at[3][0].Count != 1 || g.hand[0].Reg != 7 || g.turn != 1 {
		t.Errorf("hand %+v turn %d", g.hand[0], g.turn)
	}
}

// Bots get through every mix of options without an illegal move.
func TestBotsWithAllOptions(t *testing.T) {
	t.Parallel()
	var wg sync.WaitGroup
	for w := 0; w < 8; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := w; i < 160; i += 8 {
				rng := mrand.New(mrand.NewSource(int64(i)))
				levels := make([]string, MinPlayers+rng.Intn(MaxPlayers-MinPlayers+1))
				for k := range levels {
					levels[k] = game.BotEasy
				}
				levels[0] = game.BotHard
				match(levels, int64(i), randomOptions(rng))
			}
		}()
	}
	wg.Wait()
}

var allOptions = Options{Neutral: true, Biggie: true, Kicker: true, Slot: true, Rich: true, Rainbow: true, Scaled: true, Bonus: true, Action: true}

func BenchmarkHardMove(b *testing.B) {
	g := newGame(b, MaxPlayers, game.BotHard, 1, allOptions)
	g.roll()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		g.evaluate(true, g.rng)
	}
}
