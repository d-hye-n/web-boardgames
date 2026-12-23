package london

import (
	"encoding/json"
	mrand "math/rand"
	"sync"
	"testing"

	"webboardgames/internal/game"
)

// TestSnapshotsHideCards deals everything a viewer cannot see again and checks
// that nothing on their screen changes, the tip and the list of moves included.
func TestSnapshotsHideCards(t *testing.T) {
	for seed := int64(0); seed < 6; seed++ {
		n := 2 + int(seed%3)
		g := newGame(t, n, seed, `{}`)
		rng := mrand.New(mrand.NewSource(seed))
		w := bestWeights
		for step := 0; !g.IsFinished(); step++ {
			if step%5 == 0 {
				for viewer := -1; viewer < n; viewer++ {
					id := "nobody"
					if viewer >= 0 {
						id = g.players[viewer].ID
					}
					before := screenOf(t, g, id)
					kept := *g.t
					if redeal(g.t, viewer, rng); *g.t == kept && g.t.NDeck > 2 {
						t.Fatal("the cards were not dealt again")
					}
					after := screenOf(t, g, id)
					*g.t = kept
					if before != after {
						t.Fatalf("seed %d, step %d: viewer %d can tell hidden cards apart\n%s\n%s", seed, step, viewer, before, after)
					}
				}
			}
			try := *g.t
			try.Log = nil
			if _, err := g.ApplyAction(g.CurrentTurnPlayerID(), try.easy(&w, rng).action()); err != nil {
				t.Fatal(err)
			}
		}
	}
}

func screenOf(t *testing.T, g *Game, id string) string {
	t.Helper()
	raw, err := json.Marshal(g.Snapshot(id, true))
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

// redeal shuffles the deck, the discards and everyone else's hand together.
// Wild cards stay: everybody saw them being taken.
func redeal(t *table, viewer int, rng *mrand.Rand) {
	var at []*int8
	for i := range t.Deck[:t.NDeck] {
		at = append(at, &t.Deck[i])
	}
	for s := range t.Seats[:t.N] {
		if s == viewer {
			continue
		}
		hand := t.hand(int8(s))
		for i := range hand {
			if !isWild(hand[i]) {
				at = append(at, &hand[i])
			}
		}
	}
	rng.Shuffle(len(at), func(i, j int) { *at[i], *at[j] = *at[j], *at[i] })
}

// TestBotsFinishGames lets the bots of a real match play each other: every
// move must be legal, and the better bot must win nearly always.
func TestBotsFinishGames(t *testing.T) {
	wins, games := 0, 10
	for seed := int64(0); seed < int64(games); seed++ {
		n := 2 + int(seed%3)
		ps := names(n, true)
		best := int(seed) % n
		for i := range ps {
			ps[i].BotLevel = game.BotEasy
		}
		ps[best].BotLevel = game.BotHard
		cfg := game.Config{}
		if seed%4 == 3 {
			cfg.Options = []byte(`{"length":"short"}`)
		}
		g, err := newWithRng(ps, cfg, mrand.New(mrand.NewSource(seed)))
		if err != nil {
			t.Fatal(err)
		}
		for step := 0; !g.IsFinished(); step++ {
			id := g.CurrentTurnPlayerID()
			a, ok := g.BotAction(id)
			if !ok || step > 1000 {
				t.Fatalf("seed %d: stuck after %d steps", seed, step)
			}
			if _, err := g.ApplyAction(id, a); err != nil {
				t.Fatalf("seed %d: %s refused: %v", seed, a.Type, err)
			}
		}
		if g.Standings()[0].PlayerID == ps[best].ID {
			wins++
		}
	}
	if wins < games*7/10 {
		t.Errorf("the hard bot won %d of %d games", wins, games)
	}
}

// TestHardBotThinks checks the slow way of choosing, which works on a copy.
func TestHardBotThinks(t *testing.T) {
	ps := names(3, true)
	for i := range ps {
		ps[i].BotLevel = game.BotHard
	}
	g, err := newWithRng(ps, game.Config{}, mrand.New(mrand.NewSource(5)))
	if err != nil {
		t.Fatal(err)
	}
	id := g.CurrentTurnPlayerID()
	kept := *g.t
	think := g.PrepareBot(id)
	if think == nil {
		t.Fatal("a hard bot has nothing to think about")
	}
	a, ok := think()
	if *g.t != kept {
		t.Fatal("thinking changed the table")
	}
	if !ok {
		t.Fatal("no move")
	}
	if _, err := g.ApplyAction(id, a); err != nil {
		t.Fatal(err)
	}
}

// TestNormalBotIsBetweenTheOthers has normal bots play easy ones through the
// interface the room uses.
func TestNormalBotIsBetweenTheOthers(t *testing.T) {
	wins := map[string]int{}
	var mu sync.Mutex
	const games = 60
	parallel(games*2, func(i int) {
		ps := names(2, true)
		me, other := i/2%2, game.BotEasy
		if i%2 == 1 {
			other = "plan" // what the hard bot falls back on
		}
		ps[me].BotLevel = game.BotNormal
		ps[1-me].BotLevel = map[string]string{game.BotEasy: game.BotEasy, "plan": game.BotHard}[other]
		g, err := newWithRng(ps, game.Config{}, mrand.New(mrand.NewSource(int64(i))))
		if err != nil {
			t.Error(err)
			return
		}
		for step := 0; !g.IsFinished(); step++ {
			id := g.CurrentTurnPlayerID()
			a, ok := g.BotAction(id)
			if !ok || step > 1000 {
				t.Errorf("game %d: stuck after %d steps", i, step)
				return
			}
			if _, err := g.ApplyAction(id, a); err != nil {
				t.Errorf("game %d: %s refused: %v", i, a.Type, err)
				return
			}
		}
		if g.Standings()[0].PlayerID == ps[me].ID {
			mu.Lock()
			wins[other]++
			mu.Unlock()
		}
	})
	if e, p := wins[game.BotEasy], wins["plan"]; e <= games/2 || p >= games/2 {
		t.Errorf("of %d games each, the normal bot won %d against easy and %d against hard", games, e, p)
	}
}
