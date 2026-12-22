package splendor

import (
	"math/rand"
	"reflect"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"webboardgames/internal/game"
)

func hardVsEasy(t testing.TB, n, hardSeat int, seed int64) (won bool, slowest time.Duration) {
	ps := players(n)
	for i := range ps {
		ps[i].IsBot = true
	}
	ps[hardSeat].BotLevel = game.BotHard
	g, err := newWithRng(ps, game.Config{}, rand.New(rand.NewSource(seed)))
	if err != nil {
		t.Error(err)
		return
	}
	for i := 0; i < 3000 && !g.finished; i++ {
		id := g.CurrentTurnPlayerID()
		start := time.Now()
		a, ok := g.BotAction(id)
		slowest = max(slowest, time.Since(start))
		if !ok {
			t.Errorf("seed %d: no move for %s in %s", seed, id, g.phase)
			return
		}
		if _, err := g.ApplyAction(id, a); err != nil {
			t.Errorf("seed %d: %s refused: %v", seed, a.Type, err)
			return
		}
	}
	if !g.finished {
		t.Errorf("seed %d: game did not finish", seed)
		return
	}
	return g.Standings()[0].PlayerID == ps[hardSeat].ID, slowest
}

func TestHardBeatsEasy(t *testing.T) {
	const games = 200
	for _, c := range []struct {
		n    int
		want float64
	}{{2, 0.60}, {3, 0.45}, {4, 0.35}} { // equal strength: 0.50, 0.33, 0.25
		var wins, next atomic.Int64
		var wg sync.WaitGroup
		for w := 0; w < max(1, runtime.NumCPU()/2); w++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for i := int(next.Add(1)) - 1; i < games; i = int(next.Add(1)) - 1 {
					if won, _ := hardVsEasy(t, c.n, i%c.n, int64(9000+i)); won {
						wins.Add(1)
					}
				}
			}()
		}
		wg.Wait()
		rate := float64(wins.Load()) / games
		t.Logf("%d players: hard wins %.1f%%", c.n, rate*100)
		if rate < c.want {
			t.Errorf("%d players: hard wins only %.1f%%", c.n, rate*100)
		}
	}
}

// Thinking must not change the match, and must not depend on hidden cards.
func TestHardBotOnlyUsesWhatItSees(t *testing.T) {
	ps := players(3)
	ps[0].IsBot, ps[0].BotLevel = true, game.BotHard
	build := func(swap bool) *Game {
		g, _ := newWithRng(ps, game.Config{}, rand.New(rand.NewSource(4)))
		d := g.decks[2]
		if swap {
			d[0], d[1] = d[1], d[0]
		}
		g.players[1].Reserved = []*Card{d[0]}
		g.decks[2] = d[1:]
		return g
	}
	g := build(false)
	before := g.Snapshot(ps[0].ID, false)
	deck := append([]*Card(nil), g.decks[2]...)
	g.BotAction(ps[0].ID)
	if !reflect.DeepEqual(before, g.Snapshot(ps[0].ID, false)) || !reflect.DeepEqual(deck, g.decks[2]) {
		t.Fatal("choosing a move changed the match")
	}

	seen := map[int]bool{}
	rng := rand.New(rand.NewSource(1))
	for i := 0; i < 300; i++ {
		c := g.redeal(0, rng)
		held := c.players[1].Reserved
		if len(held) != 1 || held[0].Tier != 3 || len(c.decks[2]) != len(deck) {
			t.Fatal("redeal changed what is public")
		}
		seen[held[0].ID] = true
	}
	if len(seen) < 10 {
		t.Fatalf("the reserved card is barely shuffled: %d different cards", len(seen))
	}
}

func BenchmarkHardMatch(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_, slow := hardVsEasy(b, 4, 0, int64(i))
		b.ReportMetric(float64(slow.Microseconds())/1000, "slowest-ms")
	}
}
