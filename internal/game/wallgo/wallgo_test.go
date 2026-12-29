package wallgo

import (
	"encoding/json"
	"flag"
	"fmt"
	mrand "math/rand"
	"testing"
	"time"

	"webboardgames/internal/game"
)

var compare = flag.Int("compare", 0, "matches per pair of bot levels to print")

func players(n int, levels ...string) []game.PlayerInfo {
	out := make([]game.PlayerInfo, n)
	for i := range out {
		out[i] = game.PlayerInfo{ID: fmt.Sprintf("p%d", i), Name: fmt.Sprintf("P%d", i), Seat: i}
		if len(levels) > 0 {
			out[i].IsBot, out[i].BotLevel = true, levels[i%len(levels)]
		}
	}
	return out
}

func newGame(t *testing.T, n int, shapes bool) *Game {
	t.Helper()
	g, err := newWithSeed(players(n), 1, Options{Shapes: shapes})
	if err != nil {
		t.Fatal(err)
	}
	return g
}

// cell reads "D4" as the show writes it: column A-G, row 1 at the bottom.
func cell(s string) int { return (Size-int(s[1]-'0'))*Size + int(s[0]-'A') }

func act(t *testing.T, g *Game, seat int, typ string, v map[string]any) error {
	t.Helper()
	raw, _ := json.Marshal(v)
	_, err := g.ApplyAction(g.p[seat].ID, game.Action{Type: typ, Payload: raw})
	return err
}

func side(c string, s int) int {
	w, ok := wallAt(cell(c), s)
	if !ok {
		return -1
	}
	return int(w)
}

// The first moves of the second round of the show, on the show's start.
func TestShowOpening(t *testing.T) {
	g := newGame(t, 2, false)
	for i, c := range []string{"E4", "B4", "D4", "D5"} {
		if err := act(t, g, []int{0, 1, 1, 0}[i], "place", map[string]any{"to": cell(c)}); err != nil {
			t.Fatalf("place %s: %v", c, err)
		}
	}
	for i, m := range []struct {
		from, to string
		wall     int
	}{{"F2", "D2", West}, {"F6", "F4", West}, {"B6", "B5", South}, {"B4", "C5", West}, {"B5", "C6", South}, {"F4", "E5", South}, {"C6", "E6", South}, {"E5", "F6", West}, {"D2", "D3", West}, {"F6", "E5", West}, {"E4", "E4", West}} {
		if err := act(t, g, i%2, "move", map[string]any{"from": cell(m.from), "to": cell(m.to), "wall": side(m.to, m.wall)}); err != nil {
			t.Fatalf("move %d %s-%s: %v", i+1, m.from, m.to, err)
		}
	}
	if g.done {
		t.Fatal("over too early")
	}
}

func TestPlacingOrder(t *testing.T) {
	for n, want := range map[int][]int{2: {0, 1, 1, 0}, 3: {0, 1, 2, 2, 1, 0}, 4: {0, 1, 2, 3, 3, 2, 1, 0}} {
		g := newGame(t, n, false)
		c := 21
		for i, s := range want {
			if int(g.pos.turn) != s {
				t.Fatalf("%d players: piece %d is placed by %d, want %d", n, i, g.pos.turn, s)
			}
			for g.pos.occupied()>>c&1 != 0 {
				c++
			}
			if err := act(t, g, s, "place", map[string]any{"to": c}); err != nil {
				t.Fatal(err)
			}
		}
		if g.pos.placed < g.pos.total || g.pos.turn != 0 {
			t.Fatalf("%d players: play does not begin with the first", n)
		}
	}
}

// three is a match of three with pieces in the corners and the middle.
func three(t *testing.T, shapes bool) *Game {
	g := newGame(t, 3, shapes)
	for i, c := range []string{"D4", "A1", "G1", "G7", "A7", "D1"} {
		if err := act(t, g, []int{0, 1, 2, 2, 1, 0}[i], "place", map[string]any{"to": cell(c), "round": shapes && i > 2}); err != nil {
			t.Fatal(err)
		}
	}
	return g
}

func TestMovesAndWalls(t *testing.T) {
	g := three(t, false)
	mv := func(from, to string, w int) map[string]any {
		return map[string]any{"from": cell(from), "to": cell(to), "wall": w}
	}
	for what, m := range map[string]map[string]any{
		"three steps":     mv("D4", "D7", side("D7", South)),
		"wall far away":   mv("D4", "D5", side("A3", East)),
		"not my piece":    mv("A1", "A2", side("A2", East)),
		"onto a piece":    mv("D1", "D4", side("D4", East)),
		"edge of a board": mv("D1", "D1", int(Cells+cell("D1"))),
		"no such wall":    mv("D4", "D4", 200),
	} {
		if act(t, g, 0, "move", m) == nil {
			t.Errorf("%s was allowed", what)
		}
	}
	if act(t, g, 1, "move", mv("A1", "A2", side("A2", East))) == nil {
		t.Error("moved out of turn")
	}
	if err := act(t, g, 0, "move", mv("D4", "D4", side("D4", North))); err != nil {
		t.Fatalf("standing still: %v", err)
	}
	if err := act(t, g, 1, "move", mv("A1", "B2", side("B2", East))); err != nil {
		t.Fatalf("around a corner: %v", err)
	}
	if err := act(t, g, 2, "move", mv("G1", "E1", side("E1", North))); err != nil {
		t.Fatal(err)
	}
	if act(t, g, 0, "move", mv("D4", "D5", side("D5", East))) == nil {
		t.Error("went through a wall")
	}
	if act(t, g, 0, "move", mv("D4", "D4", side("D4", North))) == nil {
		t.Error("built a wall twice")
	}
}

func TestBreakingAWall(t *testing.T) {
	g := three(t, false)
	n := side("D4", North)
	do := func(seat int, from, to string, w, brk int) error {
		return act(t, g, seat, "move", map[string]any{"from": cell(from), "to": cell(to), "wall": w, "break": brk})
	}
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	must(do(0, "D4", "D4", n, -1))
	must(do(1, "A1", "A1", side("A1", East), -1))
	must(do(2, "G1", "G1", side("G1", West), -1))
	if do(0, "D4", "D6", side("D6", East), side("D4", East)) == nil {
		t.Error("broke a wall that is not there")
	}
	must(do(0, "D4", "D6", side("D6", East), n))
	if g.pos.has(wall(n)) || g.pos.mayBreak(0) {
		t.Error("the wall still stands or can be broken again")
	}
	must(do(1, "A1", "A1", side("A1", North), -1))
	must(do(2, "G1", "G1", side("G1", North), -1))
	if do(0, "D6", "E6", side("E6", North), side("D6", East)) == nil {
		t.Error("a second break was allowed")
	}
	// Two players have no breaking.
	if h := newGame(t, 2, false); h.pos.mayBreak(0) || h.pos.mayBreak(1) {
		t.Error("two players can break walls")
	}
}

func TestShapes(t *testing.T) {
	g := three(t, true) // D4 is square, D1 round
	can := map[string]bool{}
	for _, d := range g.pos.reach(cell("D4"), false, nil) {
		can[fmt.Sprint("D4", d.to)] = true
	}
	for _, d := range g.pos.reach(cell("D1"), false, nil) {
		can[fmt.Sprint("D1", d.to)] = true
	}
	for _, c := range []struct {
		from, to string
		ok       bool
	}{{"D4", "D6", true}, {"D4", "D5", true}, {"D4", "E5", false}, {"D1", "D2", true}, {"D1", "E2", true}, {"D1", "D3", false}, {"D1", "D1", true}} {
		if can[fmt.Sprint(c.from, cell(c.to))] != c.ok {
			t.Errorf("%s to %s: want %v", c.from, c.to, c.ok)
		}
	}
	h := newGame(t, 3, true)
	_ = act(t, h, 0, "place", map[string]any{"to": 24})
	_ = act(t, h, 1, "place", map[string]any{"to": 25})
	_ = act(t, h, 2, "place", map[string]any{"to": 26})
	if act(t, h, 2, "place", map[string]any{"to": 30}) == nil {
		t.Error("placed two square pieces")
	}
}

// Land is what walls divide; empty regions are nobody's and draws are broken by
// the largest region.
func TestLandAndStandings(t *testing.T) {
	g := newGame(t, 2, false)
	p := &g.pos
	p.placed = p.total
	p.own[0], p.own[1] = 1<<cell("A7")|1<<cell("C7"), 1<<cell("G1")
	for row := 0; row < Size; row++ { // three columns | one empty | three columns
		p.e |= 1<<(row*Size+2) | 1<<(row*Size+3)
	}
	if !p.over() {
		t.Fatal("players are apart but the match goes on")
	}
	g.done = true
	if st := g.Standings(); st[0].Score != 21 || st[1].Score != 21 || st[1].Rank != 1 {
		t.Fatalf("want a draw at 21, got %+v", st)
	}
	for row := 0; row < Size; row++ { // the first player's land in two parts
		p.e |= 1 << (row * Size)
	}
	if st := g.Standings(); st[0].PlayerID != "p1" || st[1].Rank != 2 {
		t.Fatalf("the larger region should win, got %+v", st)
	}
}

func TestStuckSeatIsSkipped(t *testing.T) {
	g := three(t, false)
	p := &g.pos
	p.breaks = 0
	for _, c := range []string{"A1", "A7"} {
		for s := 0; s < 4; s++ {
			if w, ok := wallAt(cell(c), s); ok && !p.has(w) {
				p.flip(w)
			}
		}
	}
	if err := act(t, g, 0, "move", map[string]any{"from": cell("D4"), "to": cell("D4"), "wall": side("D4", North)}); err != nil {
		t.Fatal(err)
	}
	if g.pos.turn != 2 {
		t.Fatalf("seat %d is to move, want 2", g.pos.turn)
	}
}

func play(t *testing.T, n int, shapes bool, seed int64, levels ...string) *Game {
	t.Helper()
	g, err := newWithSeed(players(n, levels...), seed, Options{Shapes: shapes})
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; !g.done; i++ {
		id := g.CurrentTurnPlayerID()
		a, ok := g.BotAction(id)
		if !ok || i > 200 {
			t.Fatalf("no move after %d", i)
		}
		if _, err := g.ApplyAction(id, a); err != nil {
			t.Fatalf("bot move %s refused: %v", a.Payload, err)
		}
	}
	return g
}

// Whole matches with every number of players: every bot move is legal, land and
// neutral cells never exceed the board, and views and stats can be made.
func TestBotsFinishMatches(t *testing.T) {
	for n := 2; n <= maxSeat; n++ {
		for seed := int64(0); seed < 6; seed++ {
			g := play(t, n, seed%2 == 1, seed, game.BotEasy, game.BotNormal)
			sum := 0
			for _, s := range g.Standings() {
				sum += s.Score
			}
			if sum > Cells || sum < 2*n {
				t.Fatalf("%d players: %d cells of land", n, sum)
			}
			if _, err := json.Marshal(g.Snapshot("p0", true)); err != nil {
				t.Fatal(err)
			}
			if len(g.Stats()) != 2 {
				t.Fatal("no stats")
			}
		}
	}
}

func TestHardIsQuickAndStrong(t *testing.T) {
	won := 0
	for i := int64(0); i < 6; i++ {
		levels := []string{game.BotHard, game.BotEasy}
		if i%2 == 1 {
			levels[0], levels[1] = levels[1], levels[0]
		}
		if g := play(t, 2, false, i, levels...); g.Standings()[0].PlayerID == fmt.Sprintf("p%d", i%2) {
			won++
		}
	}
	if won < 5 {
		t.Fatalf("hard won %d of 6 against easy", won)
	}
}

// go test ./internal/game/wallgo -run Compare -compare 40 -v
func TestCompare(t *testing.T) {
	if *compare == 0 {
		t.Skip("only with -compare")
	}
	for _, c := range []struct {
		a, b string
		n    int
	}{{game.BotNormal, game.BotEasy, 2}, {game.BotHard, game.BotNormal, 2}, {game.BotHard, game.BotNormal, 3}} {
		wins, moves, first := 0.0, 0, 0
		at := time.Now()
		for i := 0; i < *compare; i++ {
			levels := make([]string, c.n)
			for j := range levels {
				levels[j] = c.b
			}
			levels[i%c.n] = c.a
			g := play(t, c.n, false, int64(i), levels...)
			st := g.Standings()
			moves += len(g.moves)
			if st[0].PlayerID == "p0" {
				first++
			}
			if st[1].Rank == 1 {
				wins += 0.5
			} else if st[0].PlayerID == fmt.Sprintf("p%d", i%c.n) {
				wins++
			}
		}
		t.Logf("%s against %s, %d players: %.0f%% of %d, %d moves a match, first seat won %d, %v a match", c.a, c.b, c.n, 100*wins/float64(*compare), *compare, moves / *compare, first, (time.Since(at) / time.Duration(*compare)).Round(time.Millisecond))
	}
}

func BenchmarkJudge(b *testing.B) {
	p := start(2, false)
	rng := mrand.New(mrand.NewSource(1))
	for i := 0; i < 20; i++ {
		p.do(pick(p, game.BotEasy, rng))
	}
	for i := 0; i < b.N; i++ {
		p.judge(0)
	}
}
