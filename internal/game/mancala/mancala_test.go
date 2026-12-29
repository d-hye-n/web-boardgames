package mancala

import (
	"encoding/json"
	"flag"
	mrand "math/rand"
	"testing"
	"time"

	"webboardgames/internal/game"
)

var compare = flag.Int("compare", 0, "matches for each pair of bots in TestCompareBots")

func TestSowing(t *testing.T) {
	for _, c := range []struct {
		name      string
		b         board
		seat, pit int
		want      board
		captured  int
		extra     bool
		over      bool
	}{
		{"ends in the store", newBoard(), 0, 2, board{4, 4, 0, 5, 5, 5, 1, 4, 4, 4, 4, 4, 4, 0}, 0, true, false},
		{"goes round the corner", newBoard(), 1, 5, board{5, 5, 5, 4, 4, 4, 0, 4, 4, 4, 4, 4, 0, 1}, 0, false, false},
		{"skips the other store", board{1, 0, 0, 0, 0, 8, 0, 1, 1, 1, 1, 1, 1, 5}, 0, 5, board{2, 0, 0, 0, 0, 0, 1, 2, 2, 2, 2, 2, 2, 5}, 0, false, false},
		{"captures across", board{1, 0, 0, 0, 0, 1, 0, 2, 0, 0, 0, 7, 0, 0}, 0, 0, board{0, 0, 0, 0, 0, 1, 8, 2, 0, 0, 0, 0, 0, 0}, 8, false, false},
		{"captures for seat 1", board{0, 0, 3, 0, 1, 0, 0, 0, 0, 1, 0, 0, 2, 0}, 1, 2, board{0, 0, 0, 0, 1, 0, 0, 0, 0, 0, 0, 0, 2, 4}, 4, false, false},
		{"nothing across, the last stone goes home", board{1, 0, 0, 0, 0, 1, 0, 2, 0, 0, 0, 0, 0, 0}, 0, 0, board{0, 0, 0, 0, 0, 1, 1, 2, 0, 0, 0, 0, 0, 0}, 1, false, false},
		{"thirteen come home and capture", board{0, 0, 13, 0, 0, 0, 0, 0, 0, 0, 3, 0, 0, 0}, 0, 2, board{1, 1, 0, 1, 1, 1, 6, 1, 1, 1, 0, 1, 1, 0}, 5, false, false},
		{"the rest goes to its owner", board{0, 0, 0, 0, 0, 1, 10, 0, 3, 0, 0, 2, 0, 9}, 0, 5, board{6: 11, 13: 14}, 0, true, true},
	} {
		b := c.b
		r, over := b.move(c.seat, c.pit)
		if b != c.want || r.Captured != c.captured || r.Extra != c.extra || over != c.over {
			t.Errorf("%s: got %v %+v over=%v, want %v", c.name, b, r, over, c.want)
		}
	}
}

func match(t *testing.T, levels [2]string, seed int64) *Game {
	t.Helper()
	g, err := newWithSeed([]game.PlayerInfo{{ID: "a", Name: "A", IsBot: true, BotLevel: levels[0]}, {ID: "b", Name: "B", IsBot: true, BotLevel: levels[1]}}, seed, Options{Fair: seed%2 == 1})
	if err != nil {
		t.Fatal(err)
	}
	for !g.done {
		id := g.CurrentTurnPlayerID()
		a, ok := g.BotAction(id)
		if !ok {
			t.Fatal("no bot move")
		}
		if _, err := g.ApplyAction(id, a); err != nil {
			t.Fatal(err)
		}
		sum := 0
		for _, n := range g.board {
			sum += int(n)
		}
		if sum != total || len(g.moves) > 300 {
			t.Fatalf("%d stones after %d moves", sum, len(g.moves))
		}
	}
	return g
}

func TestMatches(t *testing.T) {
	for seed := int64(0); seed < 40; seed++ {
		g := match(t, [2]string{game.BotEasy, game.BotNormal}, seed)
		if st := g.Standings(); st[0].Score+st[1].Score != total || st[0].Score < st[1].Score {
			t.Fatalf("standings %+v", st)
		}
		// The moves alone rebuild the board, which is how the page replays them.
		b := g.start
		for _, m := range g.moves {
			if r, _ := b.move(m.Seat, m.Pit); r.Captured != m.Captured {
				t.Fatalf("replayed %+v as %+v", m, r)
			}
		}
		if b != g.board {
			t.Fatalf("replay ends in %v, match in %v", b, g.board)
		}
		if s := g.Stats(); len(s) != 2 || len(s[0].Series[0].Values) != len(g.moves)+1 {
			t.Fatal("stats do not cover the match")
		}
	}
}

func TestRefusals(t *testing.T) {
	g, _ := newWithSeed([]game.PlayerInfo{{ID: "a"}, {ID: "b"}}, 1, Options{})
	on, off := g.CurrentTurnPlayerID(), g.p[1-g.turn].ID
	for _, c := range []struct{ id, kind, payload string }{
		{off, "sow", `{"pit":0}`}, {"c", "sow", `{"pit":0}`}, {on, "sow", `{"pit":6}`}, {on, "sow", `{"pit":-1}`},
		{on, "sow", `{}`}, {on, "sow", `x`}, {on, "hop", `{"pit":0}`},
	} {
		if _, err := g.ApplyAction(c.id, game.Action{Type: c.kind, Payload: json.RawMessage(c.payload)}); err == nil {
			t.Errorf("accepted %+v", c)
		}
	}
	if _, err := g.ApplyAction(on, sowAction(2)); err != nil || g.CurrentTurnPlayerID() != on {
		t.Fatalf("no second turn after ending in the store: %v", err)
	}
	if _, err := g.ApplyAction(on, sowAction(2)); err == nil {
		t.Error("sowed an empty pit")
	}
}

func TestTipOnlyOnOwnTurn(t *testing.T) {
	g, _ := newWithSeed([]game.PlayerInfo{{ID: "a"}, {ID: "b"}}, 1, Options{})
	on, off := g.CurrentTurnPlayerID(), g.p[1-g.turn].ID
	if s := g.Snapshot(on, true).(Snapshot); s.Tip == nil || g.board[spot(g.turn, *s.Tip)] == 0 {
		t.Error("no usable tip")
	}
	if g.Snapshot(on, false).(Snapshot).Tip != nil || g.Snapshot(off, true).(Snapshot).Tip != nil || g.Snapshot("w", true).(Snapshot).Tip != nil {
		t.Error("tip shown to the wrong person")
	}
}

// exact plays every line to the end, without pruning.
func exact(b board, seat int) int {
	top := -inf
	for _, pit := range legal(b, seat) {
		c := b
		r, over := c.move(seat, pit)
		v := 0
		switch {
		case over:
			v = int(c[store(seat)]) - int(c[store(1-seat)])
		case r.Extra:
			v = exact(c, seat)
		default:
			v = -exact(c, 1-seat)
		}
		top = max(top, v)
	}
	return top
}

func TestHardPlaysEndgamesPerfectly(t *testing.T) {
	rng := mrand.New(mrand.NewSource(7))
	for n := 0; n < 80; n++ {
		var b board
		for k := 0; k < 7; k++ {
			b[spot(rng.Intn(2), rng.Intn(Pits))]++
		}
		if b.empty(0) || b.empty(1) {
			continue
		}
		c := b
		r, over := c.move(0, pick(b, 0, game.BotHard, rng))
		got := int(c[store(0)]) - int(c[store(1)])
		if !over && r.Extra {
			got = exact(c, 0)
		} else if !over {
			got = -exact(c, 1)
		}
		if want := exact(b, 0); got != want {
			t.Errorf("%v: got %d, best is %d", b, got, want)
		}
	}
}

// The values of whole games with one and two stones in a pit, from "Solving
// Kalah", table 9.
func TestSolvesSmallGames(t *testing.T) {
	for stones, want := range map[int8]int{1: 2, 2: 10} {
		b := newBoard()
		for i := range b {
			if b[i] > 0 {
				b[i] = stones
			}
		}
		b[store(0)] = total/2 - 6*stones
		b[store(1)] = b[store(0)]
		s := newSearch(50_000_000)
		if got := s.best(&b, 0, maxDepth, -inf, inf); got != want || s.cut {
			t.Errorf("%d stones a pit: %d (cut short: %v), the paper says %d", stones, got, s.cut, want)
		}
	}
}

func TestFairStarts(t *testing.T) {
	for n := range fairStarts {
		for first := 0; first < 2; first++ {
			b, sum, moved := fairBoard(n, first), 0, 0
			for i, c := range b {
				sum += int(c)
				moved += max(0, int(c-newBoard()[i]))
			}
			if sum != total || moved < 1 || moved > 2 {
				t.Fatalf("start %d: %v", n, b)
			}
		}
	}
	if a, b := fairBoard(3, 0), fairBoard(3, 1); a[store(1)] != 1 || b[store(0)] != 1 {
		t.Error("a start is not turned round for the other first player")
	}
}

// go test ./internal/game/mancala -run Compare -compare 200 -v
func TestCompareBots(t *testing.T) {
	if *compare == 0 {
		t.Skip("set -compare")
	}
	for _, pair := range [][2]string{{game.BotNormal, game.BotEasy}, {game.BotHard, game.BotNormal}} {
		pair := pair
		t.Run(pair[0]+" v "+pair[1], func(t *testing.T) {
			t.Parallel()
			won, drawn, first, uneven := 0, 0, 0, 0
			var slow time.Duration
			for i := 0; i < *compare; i++ {
				g := match(t, pair, int64(i))
				d := g.stones(0) - g.stones(1)
				if d > 0 {
					won++
				} else if d == 0 {
					drawn++
				}
				// Only from the usual start.
				if i%2 == 0 {
					uneven++
					if d != 0 && (d > 0) == (g.first == 0) {
						first++
					}
				}
			}
			at := time.Now()
			think(newBoard(), 0, hardNodes, maxDepth, nil)
			slow = time.Since(at)
			t.Logf("%s wins %.0f%%, draws %.0f%%; first player wins %.0f%% of the usual starts; one hard move %v", pair[0],
				100*float64(won)/float64(*compare), 100*float64(drawn)/float64(*compare), 100*float64(first)/float64(uneven), slow)
		})
	}
}
