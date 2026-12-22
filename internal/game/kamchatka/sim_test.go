package kamchatka

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"testing"
	"time"

	"webboardgames/internal/game"
)

func table(n int, level string) []game.PlayerInfo {
	out := make([]game.PlayerInfo, n)
	for i := range out {
		out[i] = game.PlayerInfo{ID: fmt.Sprint("p", i), Name: fmt.Sprint("bot", i+1), IsBot: true, Seat: i, BotLevel: level}
	}
	return out
}

// check verifies what must hold after every action.
func check(t *testing.T, g *Game) {
	t.Helper()
	var animals [Animals]int
	for a, n := range g.bag {
		if n < 0 {
			t.Fatalf("bag of %s is %d", animalNames[a], n)
		}
		animals[a] += n
	}
	for _, m := range g.market {
		if m.animal != none {
			animals[m.animal]++
		}
		if m.tile == nil && g.phase != PhaseDone {
			t.Fatal("a market slot is empty during the game")
		}
	}
	for _, p := range g.players {
		b := p.land
		if p.nature < 0 {
			t.Fatalf("nature %d", p.nature)
		}
		for a := range b.on {
			animals[a] += count(b.on[a])
			for m := b.on[a]; m != 0; m &= m - 1 {
				i := first(m)
				if b.tile[i].animals>>a&1 == 0 {
					t.Fatal("an animal lives on a tile that does not suit it")
				}
				for h, c := range b.mark {
					if int(c) == i {
						t.Fatalf("animal on the %s landmark", habitatNames[h])
					}
				}
			}
		}
		if flood(0, 1<<b.n-1, &b.near) != 1<<b.n-1 {
			t.Fatal("the landscape falls apart")
		}
		for _, q := range p.supply {
			animals[q.animal]++
		}
	}
	want := baseTokens
	if g.opts.Extra {
		want += extraTokens
	}
	for a, n := range animals {
		if len(g.players) > 1 && n != want {
			t.Fatalf("%d %s, want %d", n, animalNames[a], want)
		}
		if n > want {
			t.Fatalf("%d %s, more than %d", n, animalNames[a], want)
		}
	}
	if _, err := json.Marshal(g.Snapshot("p0", false)); err != nil {
		t.Fatal(err)
	}
}

func playOut(t *testing.T, g *Game, checks bool) {
	t.Helper()
	for step := 0; g.phase != PhaseDone; step++ {
		if step > 1000 {
			t.Fatal("the game does not end")
		}
		id := g.CurrentTurnPlayerID()
		var act game.Action
		var ok bool
		if think := g.PrepareBot(id); think != nil {
			act, ok = think()
		} else {
			act, ok = g.BotAction(id)
		}
		if !ok {
			t.Fatal("no move")
		}
		if _, err := g.ApplyAction(id, act); err != nil {
			t.Fatalf("%s %s: %v", act.Type, act.Payload, err)
		}
		if checks {
			check(t, g)
		}
	}
	turns := Turns
	for _, p := range g.players {
		tiles := 3 + turns
		if g.opts.Landmarks {
			tiles++
		}
		if g.opts.Fast {
			tiles -= len(p.supply)
		}
		if p.land.n != tiles {
			t.Fatalf("%s ends with %d tiles, want %d", p.Name, p.land.n, tiles)
		}
		if len(p.supply) != 0 {
			t.Fatalf("%s keeps %d pairs", p.Name, len(p.supply))
		}
		if last := p.history[len(p.history)-1]; last != g.scores()[g.seat(p.ID)].Total {
			t.Fatal("the last point of the line is not the final score")
		}
	}
	for _, s := range g.Stats() {
		for _, r := range s.Rows {
			if len(r) != len(s.Labels) {
				t.Fatalf("%d columns for %d labels", len(r), len(s.Labels))
			}
		}
	}
}

func TestSimulate(t *testing.T) {
	var all []Options
	for _, c := range []string{CardsFirst, CardsBase, CardsAll, CardsFamily, CardsMiddle} {
		all = append(all, Options{Cards: c}, Options{Cards: c, Landmarks: true, Promo: true}, Options{Cards: c, Fast: true, Extra: true})
	}
	all = append(all, Options{Cards: CardsPick, Pick: "GFEDC", Landmarks: true, Fast: true, NoMajority: true})
	for i := range scenarios {
		all = append(all, Options{Cards: CardsFirst, Scenario: i + 1})
	}
	for i, o := range all {
		for n := MinPlayers; n <= MaxPlayers; n++ {
			g, err := newWithSeed(table(n, game.BotEasy), int64(i*10+n), o)
			if err != nil {
				t.Fatal(err)
			}
			check(t, g)
			playOut(t, g, true)
		}
	}
}

// TestStrength prints what the bots score: KAMCHATKA_GAMES=20 go test -run Strength -v
func TestStrength(t *testing.T) {
	games, _ := strconv.Atoi(os.Getenv("KAMCHATKA_GAMES"))
	if games == 0 {
		t.Skip("set KAMCHATKA_GAMES")
	}
	type setup struct {
		name string
		o    Options
	}
	for _, s := range []setup{
		{"A", Options{Cards: CardsFirst}}, {"A-D", Options{Cards: CardsBase}}, {"A-G", Options{Cards: CardsAll}},
		{"landmarks", Options{Cards: CardsAll, Landmarks: true}}, {"family", Options{Cards: CardsFamily}},
	} {
		for _, level := range []string{game.BotEasy, game.BotHard} {
			s, level := s, level
			t.Run(s.name+"/"+level, func(t *testing.T) {
				t.Parallel()
				sum, moves, slow := 0, 0, time.Duration(0)
				var parts Score
				for i := 0; i < games; i++ {
					g, _ := newWithSeed(table(1, level), int64(1000+i), s.o)
					for g.phase != PhaseDone {
						at := time.Now()
						var act game.Action
						if th := g.PrepareBot("p0"); th != nil {
							act, _ = th()
						} else {
							act, _ = g.BotAction("p0")
						}
						slow = max(slow, time.Since(at))
						moves++
						if _, err := g.ApplyAction("p0", act); err != nil {
							t.Fatal(err)
						}
					}
					sc := g.scores()[0]
					sum += sc.Total
					for a := range sc.Animals {
						parts.Animals[a] += sc.Animals[a]
						parts.Habitats[a] += sc.Habitats[a]
						parts.Marks[a] += sc.Marks[a]
					}
					parts.Nature += sc.Nature
				}
				t.Logf("%-10s %-4s average %.1f, slowest %v; animals %v habitats %v marks %v nature %d", s.name, level,
					float64(sum)/float64(games), slow, parts.Animals, parts.Habitats, parts.Marks, parts.Nature)
			})
		}
	}
}
