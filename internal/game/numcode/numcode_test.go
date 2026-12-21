package numcode

import (
	"encoding/json"
	"strings"
	"testing"

	"webboardgames/internal/game"
)

func players(n int, bots bool) []game.PlayerInfo {
	out := make([]game.PlayerInfo, n)
	for i := range out {
		out[i] = game.PlayerInfo{ID: string(rune('a' + i)), Name: string(rune('A' + i)), IsBot: bots, Seat: i}
	}
	return out
}

func do(t *testing.T, g *Game, seat int, typ string, payload any) game.ActionResult {
	t.Helper()
	res, err := g.ApplyAction(g.players[seat].ID, act(typ, payload))
	if err != nil {
		t.Fatalf("%s: %v", typ, err)
	}
	return res
}

func TestDealAndOrder(t *testing.T) {
	for n := 2; n <= 4; n++ {
		g, err := newWithSeed(players(n, false), int64(n), Options{})
		if err != nil {
			t.Fatal(err)
		}
		want := 4
		if n == 4 {
			want = 3
		}
		for _, p := range g.players {
			if len(p.Row) != want {
				t.Fatalf("%d players: hand %d, want %d", n, len(p.Row), want)
			}
			for i := 1; i < len(p.Row); i++ {
				if sortKey(p.Row[i-1]) >= sortKey(p.Row[i]) {
					t.Fatalf("row not sorted: %v", p.Row)
				}
			}
		}
		if len(g.pool) != NumNumbers-n*want || g.phase != PhaseDraw {
			t.Fatalf("pool %d phase %s", len(g.pool), g.phase)
		}
	}
	if _, err := newWithSeed(players(1, false), 1, Options{}); err == nil {
		t.Fatal("1 player accepted")
	}
}

func TestBlackBeforeWhiteOnTies(t *testing.T) {
	s := &Seat{}
	s.insert(tileID(White, 5))
	s.insert(tileID(Black, 5))
	s.insert(tileID(White, 0))
	if s.Row[0] != tileID(White, 0) || s.Row[1] != tileID(Black, 5) || s.Row[2] != tileID(White, 5) {
		t.Fatalf("row %v", s.Row)
	}
}

// rig gives both players known rows and an empty-ish pool.
func rig(t *testing.T) *Game {
	g, _ := newWithSeed(players(2, false), 7, Options{})
	g.players[0].Row = nil
	g.players[1].Row = nil
	for _, id := range []int{tileID(Black, 1), tileID(White, 4)} {
		g.players[0].insert(id)
	}
	for _, id := range []int{tileID(Black, 2), tileID(White, 9)} {
		g.players[1].insert(id)
	}
	g.pool = []int{tileID(Black, 7), tileID(White, 3)}
	g.turn = 0
	g.beginTurn()
	return g
}

func TestRightGuessThenStopHidesDrawnTile(t *testing.T) {
	g := rig(t)
	if _, err := g.ApplyAction("a", act("stop", nil)); err == nil {
		t.Fatal("stop before drawing accepted")
	}
	do(t, g, 0, "draw", map[string]int{"color": Black})
	if g.drawn != tileID(Black, 7) {
		t.Fatalf("drawn %d", g.drawn)
	}
	if _, err := g.ApplyAction("a", act("stop", nil)); err == nil {
		t.Fatal("stop before a right guess accepted")
	}
	do(t, g, 0, "guess", map[string]int{"target": 1, "index": 0, "num": 2})
	if g.phase != PhaseDecide || !g.revealed[tileID(Black, 2)] {
		t.Fatalf("phase %s", g.phase)
	}
	do(t, g, 0, "stop", nil)
	if g.turn != 1 || len(g.players[0].Row) != 3 || g.revealed[tileID(Black, 7)] {
		t.Fatalf("turn %d row %v", g.turn, g.players[0].Row)
	}
	if g.players[0].Row[2] != tileID(Black, 7) {
		t.Fatalf("drawn tile not sorted in: %v", g.players[0].Row)
	}
}

func TestWrongGuessRevealsDrawnTile(t *testing.T) {
	g := rig(t)
	do(t, g, 0, "draw", map[string]int{"color": White})
	do(t, g, 0, "guess", map[string]int{"target": 1, "index": 1, "num": 8})
	if !g.revealed[tileID(White, 3)] || g.turn != 1 {
		t.Fatal("drawn tile not revealed / turn not passed")
	}
	if got := g.wrong[tileID(White, 9)]; len(got) != 1 || got[0] != 8 {
		t.Fatalf("wrong list %v", got)
	}
	snap := g.Snapshot("a", false).(Snapshot)
	if tv := snap.Players[1].Tiles[1]; tv.Num != -1 || len(tv.Not) != 1 {
		t.Fatalf("opponent tile view %+v", tv)
	}
}

func TestEmptyPoolWrongGuessRevealsOwnTileAndCanKnockOut(t *testing.T) {
	g := rig(t)
	g.pool = nil
	g.beginTurn()
	if g.phase != PhaseGuess {
		t.Fatalf("phase %s", g.phase)
	}
	g.revealed[tileID(Black, 1)] = true
	do(t, g, 0, "guess", map[string]int{"target": 1, "index": 0, "num": 5})
	if g.phase != PhasePenalty {
		t.Fatalf("phase %s", g.phase)
	}
	if _, err := g.ApplyAction("a", act("reveal", map[string]int{"index": 0})); err == nil {
		t.Fatal("revealing an already open tile accepted")
	}
	res := do(t, g, 0, "reveal", map[string]int{"index": 1})
	if !res.Finished || g.phase != PhaseDone || !g.players[0].Out {
		t.Fatalf("not finished: %+v", res)
	}
	st := g.Standings()
	if st[0].PlayerID != "b" || st[1].PlayerID != "a" {
		t.Fatalf("standings %+v", st)
	}
}

func TestGuessingOutTheLastOpponentWins(t *testing.T) {
	g := rig(t)
	do(t, g, 0, "draw", map[string]int{"color": Black})
	do(t, g, 0, "guess", map[string]int{"target": 1, "index": 0, "num": 2})
	res := do(t, g, 0, "guess", map[string]int{"target": 1, "index": 1, "num": 9})
	if !res.Finished || g.Standings()[0].PlayerID != "a" {
		t.Fatal("game did not end with a win")
	}
	if _, err := g.ApplyAction("a", act("stop", nil)); err == nil {
		t.Fatal("action after the end accepted")
	}
}

func TestRejects(t *testing.T) {
	g := rig(t)
	if _, err := g.ApplyAction("b", act("draw", map[string]int{"color": 0})); err == nil {
		t.Fatal("out of turn accepted")
	}
	do(t, g, 0, "draw", map[string]int{"color": Black})
	for _, p := range []map[string]int{
		{"target": 0, "index": 0, "num": 1},  // own row
		{"target": 1, "index": 5, "num": 1},  // no such tile
		{"target": 1, "index": 0, "num": 12}, // out of range
	} {
		if _, err := g.ApplyAction("a", act("guess", p)); err == nil {
			t.Fatalf("bad guess %v accepted", p)
		}
	}
	if _, err := g.ApplyAction("a", act("draw", map[string]int{"color": White})); err == nil {
		t.Fatal("second draw accepted")
	}
}

// The true number must always be among the candidates, for every viewer.
func TestCandidatesNeverExcludeTheTruth(t *testing.T) {
	for seed := int64(0); seed < 300; seed++ {
		n := 2 + int(seed%3)
		g, _ := newWithSeed(players(n, true), seed, Options{Jokers: seed%2 == 0})
		for step := 0; step < 400 && g.phase != PhaseDone; step++ {
			for v := -1; v < n; v++ {
				k := g.knowledgeOf(v)
				for p, pl := range g.players {
					if p == v {
						continue
					}
					for i, id := range pl.Row {
						if g.revealed[id] {
							continue
						}
						found := false
						for _, x := range k.candidates(g, p, i) {
							if x == numOf(id) {
								found = true
							}
						}
						if !found {
							t.Fatalf("seed %d viewer %d: tile %s at %d/%d excluded", seed, v, tileName(id), p, i)
						}
					}
				}
			}
			a, ok := g.BotAction(g.players[g.turn].ID)
			if !ok {
				t.Fatalf("seed %d: bot has no move in %s", seed, g.phase)
			}
			if _, err := g.ApplyAction(g.players[g.turn].ID, a); err != nil {
				t.Fatalf("seed %d: bot move %s rejected: %v", seed, a.Type, err)
			}
		}
		if g.phase != PhaseDone {
			t.Fatalf("seed %d: bots did not finish", seed)
		}
		st := g.Standings()
		if len(st) != n || st[0].Score == 0 {
			t.Fatalf("seed %d: standings %+v", seed, st)
		}
	}
}

func TestSnapshotHidesNumbers(t *testing.T) {
	g, _ := newWithSeed(players(3, false), 3, Options{})
	do(t, g, g.turn, "draw", map[string]int{"color": Black})
	turn := g.turn
	for v, p := range g.players {
		snap := g.Snapshot(p.ID, true).(Snapshot)
		b, _ := json.Marshal(snap)
		if strings.Contains(string(b), "null") {
			t.Fatalf("null in snapshot: %s", b)
		}
		for s, pv := range snap.Players {
			for _, tv := range pv.Tiles {
				if s != v && !tv.Revealed && tv.Num != -1 {
					t.Fatal("hidden number leaked")
				}
				if s == v && tv.Num < 0 {
					t.Fatal("own number missing")
				}
			}
		}
		if (v == turn) != (snap.Drawn.Num >= 0) {
			t.Fatalf("drawn number visible to %d: %+v", v, snap.Drawn)
		}
	}
	spec := g.Snapshot("zz", true).(Snapshot)
	if spec.MySeat != -1 || spec.Drawn.Num != -1 {
		t.Fatal("spectator sees hidden info")
	}
}

func TestJokersJoinPoolAfterDeal(t *testing.T) {
	for seed := int64(0); seed < 30; seed++ {
		g, _ := newWithSeed(players(3, false), seed, Options{Jokers: true})
		for _, p := range g.players {
			for _, id := range p.Row {
				if isJoker(id) {
					t.Fatal("joker dealt")
				}
			}
		}
		n := 0
		for _, id := range g.pool {
			if isJoker(id) {
				n++
			}
		}
		if n != 2 || len(g.pool) != NumTiles-12 {
			t.Fatalf("pool %d jokers %d", len(g.pool), n)
		}
	}
}

// Drawing a joker: the first guess must carry its place, and it lands there.
func TestDrawnJokerGoesWhereChosen(t *testing.T) {
	g := rig(t)
	g.opts.Jokers = true
	g.pool = []int{tileID(White, JokerNum)}
	do(t, g, 0, "draw", map[string]int{"color": White})
	snap := g.Snapshot("a", false).(Snapshot)
	if !snap.NeedSlot || snap.Drawn.Num != JokerNum {
		t.Fatalf("snapshot %+v", snap.Drawn)
	}
	if other := g.Snapshot("b", false).(Snapshot); other.NeedSlot || other.Drawn.Num != -1 || other.Phase != PhaseGuess {
		t.Fatal("joker draw leaks to the opponent")
	}
	if _, err := g.ApplyAction("a", act("guess", map[string]int{"target": 1, "index": 0, "num": 2})); err == nil {
		t.Fatal("guess without a joker slot accepted")
	}
	do(t, g, 0, "guess", map[string]int{"target": 1, "index": 0, "num": 2, "slot": 0})
	do(t, g, 0, "stop", nil)
	if g.players[0].Row[0] != tileID(White, JokerNum) || g.revealed[tileID(White, JokerNum)] {
		t.Fatalf("row %v", g.players[0].Row)
	}
	// A number added later goes right after the last smaller number (here:
	// none, so first), leaving the joker where it is among the numbers.
	s := g.players[0]
	s.insert(tileID(Black, 0))
	s.insert(tileID(White, 2))
	if s.Row[0] != tileID(Black, 0) || s.Row[1] != tileID(White, JokerNum) || s.Row[3] != tileID(White, 2) {
		t.Fatalf("row %v", s.Row)
	}
}

func TestGuessingAJoker(t *testing.T) {
	g := rig(t)
	g.opts.Jokers = true
	g.players[1].insertAt(1, tileID(Black, JokerNum))
	do(t, g, 0, "draw", map[string]int{"color": Black})
	k := g.knowledgeOf(0)
	m := k.candidates(g, 1, 1)
	if m[len(m)-1] != JokerNum {
		t.Fatalf("joker not a candidate: %v", m)
	}
	do(t, g, 0, "guess", map[string]int{"target": 1, "index": 1, "num": JokerNum})
	if !g.revealed[tileID(Black, JokerNum)] || g.phase != PhaseDecide {
		t.Fatal("joker guess not accepted")
	}
	g2 := rig(t)
	if _, err := g2.ApplyAction("a", act("draw", map[string]int{"color": Black})); err != nil {
		t.Fatal(err)
	}
	if _, err := g2.ApplyAction("a", act("guess", map[string]int{"target": 1, "index": 0, "num": JokerNum})); err == nil {
		t.Fatal("joker guess accepted with jokers off")
	}
}
