package blackjack

import (
	"encoding/json"
	"flag"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"webboardgames/internal/game"
)

func seats(levels ...string) (ps []game.PlayerInfo) {
	for i, l := range levels {
		ps = append(ps, game.PlayerInfo{ID: fmt.Sprint("p", i), Name: fmt.Sprint("P", i), IsBot: l != "", BotLevel: l})
	}
	return ps
}

func newGame(t testing.TB, seed int64, o Options, levels ...string) *Game {
	raw, _ := json.Marshal(o)
	g, err := newWithSeed(seats(levels...), seed, parseOptions(raw))
	if err != nil {
		t.Fatal(err)
	}
	now := time.Unix(0, 0)
	g.clock = func() time.Time { now = now.Add(time.Minute); return now }
	return g
}

// stack puts cards on top of the shoe, by value 1–10, in the order they come.
func (g *Game) stack(vals ...int) {
	for i := len(vals) - 1; i >= 0; i-- {
		g.shoe = append(g.shoe, int8(vals[i]-1))
	}
}

func do(t testing.TB, g *Game, id, kind string, p any) {
	t.Helper()
	if _, err := g.ApplyAction(id, act(kind, p)); err != nil {
		t.Fatalf("%s %s: %v", id, kind, err)
	}
}

func dealer(g *Game) {
	for g.phase == PhaseDealer {
		g.Wake()
	}
}

func TestPayouts(t *testing.T) {
	type mv = []string
	for _, c := range []struct {
		name   string
		dealer string
		cards  []int // mine, dealer, mine, dealer, then as drawn
		moves  mv
		insure bool
		net    int
	}{
		{"win", LevelCasino, []int{10, 10, 10, 9}, mv{"stand"}, false, 100},
		{"push", LevelCasino, []int{10, 10, 9, 9}, mv{"stand"}, false, 0},
		{"bust", LevelCasino, []int{10, 10, 6, 6, 10}, mv{"hit"}, false, -100},
		{"dealer bust", LevelCasino, []int{10, 10, 3, 6, 10}, mv{"stand"}, false, 100},
		{"blackjack", LevelCasino, []int{1, 10, 10, 9}, nil, false, 150},
		{"blackjack 2:1", LevelMaster, []int{1, 10, 10, 9}, nil, false, 200},
		{"both blackjack", LevelCasino, []int{1, 10, 10, 1}, nil, false, 0},
		{"dealer blackjack", LevelCasino, []int{10, 10, 10, 1}, nil, false, -100},
		{"insured", LevelCasino, []int{10, 1, 10, 10}, nil, true, 0},
		{"insured for nothing", LevelCasino, []int{10, 1, 10, 9}, mv{"stand"}, true, -50},
		{"double", LevelCasino, []int{6, 6, 5, 10, 10, 10}, mv{"double"}, false, 200},
		{"surrender", LevelKind, []int{10, 10, 6, 10}, mv{"surrender"}, false, -50},
		{"split", LevelCasino, []int{8, 6, 8, 10, 10, 3, 10, 10}, mv{"stand", "double"}, false, 300}, // 18, 11 doubled to 21, dealer busts
		{"split aces", LevelCasino, []int{1, 10, 1, 7, 10, 5}, nil, false, 0},                        // 21 wins 1:1, 16 loses
		{"hits soft 17", LevelCasino, []int{10, 6, 8, 1, 10, 10}, mv{"stand"}, false, 100},           // 17 → 17 hard, stops below 18
		{"stands on soft 17", LevelKind, []int{10, 6, 8, 1, 4}, mv{"stand"}, false, 100},
		{"draws past 17", LevelMaster, []int{10, 10, 9, 8, 3}, mv{"stand"}, false, -100},
		{"stops when ahead", LevelMaster, []int{10, 10, 3, 4, 10}, mv{"stand"}, false, -100},
	} {
		g := newGame(t, 1, Options{Dealer: c.dealer}, "")
		g.stack(c.cards...)
		do(t, g, "p0", "bet", request{Amount: 100})
		if g.phase == PhaseInsurance {
			do(t, g, "p0", "insurance", request{Take: c.insure})
		}
		if strings.HasPrefix(c.name, "split") {
			do(t, g, "p0", "split", nil)
		}
		for _, m := range c.moves {
			do(t, g, "p0", m, nil)
		}
		dealer(g)
		if g.phase != PhasePayout || g.players[0].Net != c.net || g.players[0].Chips != StartChips+c.net {
			t.Errorf("%s: phase %s, net %d (want %d), chips %d; %v", c.name, g.phase, g.players[0].Net, c.net, g.players[0].Chips, g.log)
		}
	}
}

func TestBetsAndSecrets(t *testing.T) {
	g := newGame(t, 1, Options{}, "", "")
	for _, a := range []int{0, 40, 55, 510, -100} {
		if _, err := g.ApplyAction("p0", act("bet", request{Amount: a})); err == nil {
			t.Errorf("bet of %d accepted", a)
		}
	}
	do(t, g, "p0", "bet", request{Amount: 300})
	do(t, g, "p0", "bet", request{Amount: 200}) // still open: may change
	if g.players[0].Chips != 800 {
		t.Errorf("chips %d", g.players[0].Chips)
	}
	s := g.Snapshot("p1", false).(Snapshot)
	if p := s.Players[0]; !p.Placed || p.Bet != 0 || p.Chips != 1000 || p.Score != 1000 {
		t.Errorf("the bet shows: %+v", p)
	}
	if _, err := g.ApplyAction("p1", act("bets", request{Bets: []int{50, 50}})); err == nil {
		t.Error("a person may not bet for the bots")
	}
	g.stack(10, 10, 9, 10, 10, 5)
	do(t, g, "p1", "bet", request{Amount: 50})
	s = g.Snapshot("p1", true).(Snapshot)
	if s.Dealer.Cards[1] != -1 || s.Dealer.Total == 14 {
		t.Errorf("the hole card shows: %+v", s.Dealer)
	}
	if s.Players[0].Bet != 200 {
		t.Error("bets are open once the cards are dealt")
	}
	g = newGame(t, 1, Options{Hands: 10}, "")
	g.hand = 10
	if m := g.maxBet(g.players[0]); m != 1000 {
		t.Errorf("last hand: at most %d", m)
	}
}

func TestLoanAndOut(t *testing.T) {
	g := newGame(t, 1, Options{}, "", "")
	g.players[0].Chips = 60
	play := func() {
		do(t, g, "p0", "bet", request{Amount: g.maxBet(g.players[0])})
		do(t, g, "p1", "bet", request{Amount: 50})
		for g.phase == PhaseInsurance || g.phase == PhasePlay {
			for _, id := range g.ActivePlayerIDs() {
				a, _ := g.TimeoutAction(id)
				if id == "p0" && g.phase == PhasePlay {
					a = game.Action{Type: "hit"} // until it is over
				}
				do(t, g, id, a.Type, nil)
			}
		}
		dealer(g)
	}
	for i := 0; i < 50 && g.players[0].Borrowed == 0; i++ {
		g.players[0].Chips = 60
		play()
		g.advance()
		g.hand = 1
	}
	if p := g.players[0]; p.Borrowed != Loan || p.Out || p.score() < 0 {
		t.Fatalf("no loan: %+v", p)
	}
	for i := 0; i < 50 && !g.players[0].Out; i++ {
		g.players[0].Chips = 60
		play()
		if !g.players[0].Out {
			g.advance()
			g.hand = 1
		}
	}
	if !g.players[0].Out {
		t.Fatal("never out")
	}
	do(t, g, "p1", "next", nil)
	if !g.IsFinished() || g.Standings()[0].PlayerID != "p1" {
		t.Errorf("the last one in wins: %v %v", g.phase, g.Standings())
	}
}

// playOut runs a match and returns the scores.
func playOut(t testing.TB, g *Game, spent map[string]time.Duration) []int {
	for i := 0; !g.IsFinished(); i++ {
		if i > 20000 {
			t.Fatal("the match does not end")
		}
		ids := g.ActivePlayerIDs()
		if len(ids) == 0 {
			if _, ok := g.Wake(); !ok {
				t.Fatalf("stuck in %s", g.phase)
			}
			continue
		}
		id := ids[0]
		was := time.Now()
		a, ok := g.BotAction(id)
		if spent != nil {
			k := g.phase + " " + g.players[g.seatOf(id)].Level
			spent[k] = max(spent[k], time.Since(was))
		}
		if !ok {
			t.Fatalf("no move for %s in %s", id, g.phase)
		}
		if _, err := g.ApplyAction(id, a); err != nil {
			t.Fatalf("%s %s: %v", id, a.Type, err)
		}
		if n := len(g.shoe) + len(g.discard) + len(g.dealer); g.opts.Decks == 6 {
			for _, p := range g.players {
				for _, h := range p.Hands {
					n += len(h.Cards)
				}
			}
			if n != 312 {
				t.Fatalf("%d cards", n)
			}
		}
	}
	var out []int
	for _, p := range g.players {
		if p.Chips < 0 {
			t.Fatalf("negative chips: %+v", p)
		}
		out = append(out, p.score())
	}
	return out
}

func TestMatches(t *testing.T) {
	seed := int64(0)
	for l := range levels {
		for _, d := range []int{1, 6} {
			for _, n := range []int{1, 2, 7} {
				seed++
				t.Run(fmt.Sprintf("%s/%d decks/%d players", l, d, n), func(t *testing.T) {
					t.Parallel()
					spent := map[string]time.Duration{}
					ls := []string{game.BotHard, game.BotEasy, game.BotNormal, game.BotEasy, game.BotNormal, game.BotEasy, game.BotEasy}[:n]
					g := newGame(t, seed, Options{Dealer: l, Decks: d}, ls...)
					playOut(t, g, spent)
					g.Stats()
					if _, err := json.Marshal(g.Snapshot("p0", true)); err != nil {
						t.Fatal(err)
					}
					t.Logf("slowest moves: %v", spent)
				})
			}
		}
	}
}

func TestTimeouts(t *testing.T) {
	g := newGame(t, 5, Options{}, "", "", "")
	for i := 0; !g.IsFinished() && i < 2000; i++ {
		ids := g.ActivePlayerIDs()
		if len(ids) == 0 {
			g.Wake()
			continue
		}
		a, ok := g.TimeoutAction(ids[0])
		if !ok {
			t.Fatal("no timeout move")
		}
		if _, err := g.ApplyAction(ids[0], a); err != nil {
			t.Fatal(err)
		}
	}
	if !g.IsFinished() {
		t.Fatal("not finished")
	}
}

var (
	compare = flag.Int("compare", 0, "matches per bot comparison")
	dealers = flag.Int("dealers", 0, "hands per dealer level")
)

// go test ./internal/game/blackjack -run Compare -compare 600 -v
func TestCompareBots(t *testing.T) {
	if *compare == 0 {
		t.Skip("-compare not set")
	}
	const me, n = 0, 4
	for _, l := range []string{LevelCasino, LevelMaster} {
		for _, c := range [][2]string{{game.BotHard, game.BotNormal}, {game.BotHard, game.BotEasy}, {game.BotNormal, game.BotEasy}, {game.BotEasy, game.BotEasy}} {
			t.Run(l+"/"+c[0]+" against three "+c[1], func(t *testing.T) {
				t.Parallel()
				wins := 0.0
				for i := range *compare {
					ls := slices.Repeat([]string{c[1]}, n)
					ls[me] = c[0]
					s := playOut(t, newGame(t, int64(1000+i), Options{Dealer: l}, ls...), nil)
					top := slices.Max(s)
					ties := 0
					for _, x := range s {
						if x == top {
							ties++
						}
					}
					if s[me] == top {
						wins += 1 / float64(ties)
					}
				}
				t.Logf("%s: %.1f%% of matches (even: 25%%)", t.Name(), 100*wins/float64(*compare))
			})
		}
	}
}

// What the house really wins from basic strategy at a full table, to check the
// expected values and the free dealer.
func TestDealerLevels(t *testing.T) {
	if *dealers == 0 {
		t.Skip("-dealers not set")
	}
	for l := range levels {
		for _, seats := range []int{1, 5} {
			g := newGame(t, 1, Options{Dealer: l}, slices.Repeat([]string{game.BotNormal}, seats)...)
			g.opts.Hands = 1 << 30
			net := 0
			for range *dealers / seats {
				for i := range g.players {
					g.players[i].Chips, g.players[i].Borrowed = 100000, 0
					if err := g.bet(g.players[i], 100); err != nil {
						t.Fatal(err)
					}
				}
				g.dealWhenReady()
				for g.phase != PhasePayout {
					if g.phase == PhaseDealer {
						g.Wake()
						continue
					}
					id := g.ActivePlayerIDs()[0]
					p := g.players[g.seatOf(id)]
					h := &p.Hands[g.at]
					tt, soft := total(h.Cards)
					pair := -1
					if o := g.open(); o.Split {
						pair = value(h.Cards[0])
					}
					g.play(chartFor(g.rules).move(value(g.dealer[0]), tt, soft, pair, g.open()))
				}
				for _, p := range g.players {
					net += p.Net
				}
				g.log = nil
				g.startHand()
			}
			t.Logf("%-7s %d at the table: %+.2f%% per bet (calculated alone: %+.2f%%)", l, seats, float64(net)/float64(*dealers/seats*seats), 100*g.rules.edge(freshShoe(6)))
		}
	}
}
