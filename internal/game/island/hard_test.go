package island

import (
	"encoding/json"
	"math/rand"
	"os"
	"reflect"
	"runtime"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"webboardgames/internal/game"
)

func hardGame(t testing.TB, n, hardSeat int, seed int64) *Game {
	ps := players(n, true)
	ps[hardSeat].BotLevel = game.BotHard
	g, err := newWithRng(ps, game.Config{}, rand.New(rand.NewSource(seed)))
	if err != nil {
		t.Fatal(err)
	}
	return g
}

// hardVsEasy plays one match and reports the hard seat's slowest move.
func hardVsEasy(t testing.TB, n, hardSeat int, seed int64) (won bool, slowest time.Duration) {
	g := hardGame(t, n, hardSeat, seed)
	for i := 0; !g.finished; i++ {
		moved := false
		for _, id := range g.ActivePlayerIDs() {
			start := time.Now()
			a, ok := g.BotAction(id)
			slowest = max(slowest, time.Since(start))
			if !ok {
				continue
			}
			if _, err := g.ApplyAction(id, a); err != nil {
				t.Errorf("seed %d: %s %s refused: %v", seed, a.Type, a.Payload, err)
				return
			}
			moved = true
			break
		}
		if !moved || i > 5000 {
			t.Errorf("seed %d: match stuck in %s after %d moves", seed, g.phase, i)
			return
		}
	}
	return g.winner == hardSeat, slowest
}

// One hard bot against easy ones. ISLAND_COMPARE=400 plays more games for a
// table; ISLAND_CAP=60ms shows the strength on a slower server.
func TestHardBeatsEasy(t *testing.T) {
	games := 40
	if v, err := strconv.Atoi(os.Getenv("ISLAND_COMPARE")); err == nil {
		games = v
	}
	if d, err := time.ParseDuration(os.Getenv("ISLAND_CAP")); err == nil {
		old := hardTime
		hardTime = d
		defer func() { hardTime = old }()
	}
	for _, c := range []struct {
		n    int
		want float64
	}{{3, 0.42}, {4, 0.35}} { // equal strength: 0.33, 0.25; seen: about 0.7, 0.6
		var wins, next, slow atomic.Int64
		var wg sync.WaitGroup
		for w := 0; w < max(1, runtime.NumCPU()/2); w++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for i := int(next.Add(1)) - 1; i < games; i = int(next.Add(1)) - 1 {
					won, d := hardVsEasy(t, c.n, i%c.n, int64(9000+i))
					if won {
						wins.Add(1)
					}
					for old := slow.Load(); int64(d) > old && !slow.CompareAndSwap(old, int64(d)); old = slow.Load() {
					}
				}
			}()
		}
		wg.Wait()
		rate := float64(wins.Load()) / float64(games)
		t.Logf("%d players: hard wins %.1f%% of %d, slowest move %v", c.n, rate*100, games, time.Duration(slow.Load()))
		if rate < c.want {
			t.Errorf("%d players: hard wins only %.1f%%", c.n, rate*100)
		}
	}
}

// midGame plays easy moves up to a main phase where seat 1 holds hidden cards.
func midGame(t *testing.T) *Game {
	g := hardGame(t, 4, 0, 21)
	for g.turnNo < 24 || g.turn != 0 || g.phase != PhaseMain || g.offer != nil {
		moved := false
		for _, id := range g.ActivePlayerIDs() {
			if m, ok := g.easyMove(g.seat(id)); ok {
				do(t, g, id, m.typ, json.RawMessage(g.action(m).Payload))
				moved = true
				break
			}
		}
		if !moved {
			t.Fatal("stuck")
		}
	}
	return g
}

func TestThinkingLeavesTheMatchAlone(t *testing.T) {
	g := midGame(t)
	before, twin := g.clone(), midGame(t)
	log := append([]game.Event(nil), g.log...)
	if _, ok := g.BotAction(g.players[0].ID); !ok {
		t.Fatal("no move")
	}
	after := g.clone()
	before.botRng, after.botRng = nil, nil
	if !reflect.DeepEqual(before, after) || !reflect.DeepEqual(log, g.log) || g.rng.Int63() != twin.rng.Int63() {
		t.Fatal("choosing a move changed the match")
	}
}

// The bot must decide the same whatever the hidden cards really are.
func TestHardBotOnlyUsesWhatItSees(t *testing.T) {
	g := midGame(t)
	// Two cards of seat 1 were stolen unseen from the table's point of view.
	g.players[1].Res = [NumRes]int{Wood: 3}
	g.track[1] = handInfo{Known: [NumRes]int{Wood: 1}, Unknown: 2}
	g.players[2].Res = [NumRes]int{Ore: 3}
	g.track[2] = handInfo{Known: [NumRes]int{Ore: 1}, Unknown: 2}
	g.players[1].Dev = []DevCard{{Kind: DevVP}, {Kind: DevKnight}}
	for r := range g.bank {
		g.bank[r] = BankPerRes
		for _, p := range g.players {
			g.bank[r] -= p.Res[r]
		}
	}
	swapped := g.clone()
	swapped.players[1].Res = [NumRes]int{Wood: 1, Ore: 2}
	swapped.players[2].Res = [NumRes]int{Wood: 2, Ore: 1}
	last := len(swapped.devDeck) - 1
	swapped.devDeck = append([]string(nil), swapped.devDeck...)
	swapped.devDeck[0], swapped.devDeck[last] = swapped.devDeck[last], swapped.devDeck[0]

	// Same public record, so every deal draws from the same cards.
	hands := map[[NumRes]int]bool{}
	for i := 0; i < 200; i++ {
		a := g.view(0, rand.New(rand.NewSource(int64(i))))
		b := swapped.view(0, rand.New(rand.NewSource(int64(i))))
		for s := range a.players {
			if a.players[s].Res != b.players[s].Res {
				t.Fatalf("seat %d: the real hidden cards show through: %v, %v", s, a.players[s].Res, b.players[s].Res)
			}
			if a.players[s].cards() != g.players[s].cards() || len(a.players[s].Dev) != len(g.players[s].Dev) {
				t.Fatalf("seat %d: hand size changed", s)
			}
		}
		if a.players[0].Res != g.players[0].Res || !reflect.DeepEqual(a.players[0].Dev, g.players[0].Dev) {
			t.Fatal("own cards changed")
		}
		if len(a.devDeck) != len(g.devDeck) {
			t.Fatal("deck size changed")
		}
		for r := range a.bank {
			n := a.bank[r]
			for _, p := range a.players {
				n += p.Res[r]
			}
			if n != BankPerRes {
				t.Fatalf("%s: %d cards in play", resKeys[r], n)
			}
		}
		hands[a.players[1].Res] = true
	}
	if len(hands) < 2 {
		t.Fatal("unseen cards are not shuffled")
	}
	th := thinking{keep: 12, sims: 32, rounds: 1, setup: 1}
	a, _ := g.hardMove(0, th, rand.New(rand.NewSource(5)))
	b, _ := swapped.hardMove(0, th, rand.New(rand.NewSource(5)))
	if !sameMove(a, b) {
		t.Fatalf("the move depends on hidden cards: %+v, %+v", a, b)
	}
}
