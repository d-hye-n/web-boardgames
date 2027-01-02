package robots

import (
	"encoding/json"
	"fmt"
	mrand "math/rand"
	"strings"
	"testing"
	"time"

	"webboardgames/internal/game"
)

type clock struct{ t time.Time }

func (c *clock) now() time.Time { return c.t }

func players(n int) []game.PlayerInfo {
	out := make([]game.PlayerInfo, n)
	for i := range out {
		out[i] = game.PlayerInfo{ID: fmt.Sprintf("p%d", i), Name: fmt.Sprintf("유저%d", i), Seat: i}
	}
	return out
}

func newGame(t *testing.T, n int, opts Options, seed int64) (*Game, *clock) {
	t.Helper()
	raw, _ := json.Marshal(opts)
	c := &clock{t: time.Unix(1_700_000_000, 0)}
	g, err := newWithRng(players(n), game.Config{Options: raw}, mrand.New(mrand.NewSource(seed)), c.now)
	if err != nil {
		t.Fatal(err)
	}
	skipReady(g)
	return g, c
}

// skipReady ends the pre-round countdown, if any.
func skipReady(g *Game) {
	for g.phase == PhaseReady {
		g.OnPhaseTimeout()
	}
}

func do(t *testing.T, g *Game, seat int, typ string, payload any) game.ActionResult {
	t.Helper()
	b, _ := json.Marshal(payload)
	res, err := g.ApplyAction(g.players[seat].ID, game.Action{Type: typ, Payload: b})
	if err != nil {
		t.Fatalf("%s by %d: %v", typ, seat, err)
	}
	return res
}

func emptyBoard() *Board { return &Board{} } // only the outer edge

func cellXYs(c int) string {
	if c < 0 {
		return "none"
	}
	x, y := cellXY(c)
	return fmt.Sprintf("(%d,%d)", x, y)
}

func TestSlideWallsRobotsAndDiagonals(t *testing.T) {
	b := emptyBoard()
	none := func(int) bool { return false }
	if got := b.stop(xyCell(3, 3), 0, Right, none, nil); got != xyCell(15, 3) {
		t.Fatalf("slide to the edge: %s", cellXYs(got))
	}
	b.setWall(xyCell(9, 3), Right)
	if got := b.stop(xyCell(3, 3), 0, Right, none, nil); got != xyCell(9, 3) {
		t.Fatalf("stop at a wall: %s", cellXYs(got))
	}
	robotAt := func(c int) func(int) bool { return func(x int) bool { return x == c } }
	if got := b.stop(xyCell(3, 3), 0, Right, robotAt(xyCell(6, 3)), nil); got != xyCell(5, 3) {
		t.Fatalf("stop before a robot: %s", cellXYs(got))
	}
	if got := b.stop(xyCell(15, 3), 0, Right, none, nil); got != -1 {
		t.Fatal("no move against the edge")
	}
	// "/" at (6,5): a red robot moving right turns up; blue (its color) passes.
	b2 := emptyBoard()
	c := xyCell(6, 5)
	b2.diag[c], b2.diagCol[c] = DiagSlash, 2
	var path []int
	if got := b2.stop(xyCell(1, 5), 0, Right, none, &path); got != xyCell(6, 0) {
		t.Fatalf("deflected up to the top edge, got %s", cellXYs(got))
	}
	if path[4] != c {
		t.Fatalf("path passes the diagonal: %v", path)
	}
	if got := b2.stop(xyCell(1, 5), 2, Right, none, nil); got != xyCell(15, 5) {
		t.Fatalf("same color passes straight, got %s", cellXYs(got))
	}
	b2.diag[c] = DiagBack // "\" turns a robot moving right downwards
	if got := b2.stop(xyCell(1, 5), 0, Right, none, nil); got != xyCell(6, 15) {
		t.Fatalf("\\ deflects down, got %s", cellXYs(got))
	}
	if got := b2.stop(xyCell(1, 5), 0, Right, robotAt(xyCell(6, 6)), nil); got != c {
		t.Fatalf("blocked right after the bend it stops on the diagonal, got %s", cellXYs(got))
	}
}

func TestGeneratedBoards(t *testing.T) {
	none := func(int) bool { return false }
	for seed := int64(0); seed < 300; seed++ {
		rng := mrand.New(mrand.NewSource(seed))
		diag := seed%2 == 0
		b := generate(rng, 5, diag)
		if len(b.Targets) != 17 {
			t.Fatalf("seed %d: %d targets", seed, len(b.Targets))
		}
		pairs := map[[2]int]bool{}
		cells := map[int]bool{}
		wild := 0
		for _, tg := range b.Targets {
			if tg.Color == AnyColor {
				wild++
			} else if pairs[[2]int{tg.Color, tg.Symbol}] {
				t.Fatalf("seed %d: duplicate color/shape", seed)
			}
			pairs[[2]int{tg.Color, tg.Symbol}] = true
			cells[tg.Cell] = true
			if isCenter(tg.Cell) {
				t.Fatal("target in the center")
			}
		}
		if wild != 1 {
			t.Fatalf("seed %d: %d wildcards", seed, wild)
		}
		if diag && len(b.Diags) != 8 || !diag && len(b.Diags) != 0 {
			t.Fatalf("seed %d: %d diagonals", seed, len(b.Diags))
		}
		for _, d := range b.Diags {
			if cells[d.Cell] {
				t.Fatal("diagonal on a target")
			}
		}
		if b.hasLoop(5) {
			t.Fatalf("seed %d: loop", seed)
		}
		for _, p := range placeRobots(rng, b, 5) {
			if cells[p] || isCenter(p) || b.diag[p] != DiagNone {
				t.Fatal("robot on a target, diagonal or the center")
			}
		}
		for c := 0; c < Cells; c++ {
			for d := 0; d < 4 && !isCenter(c); d++ {
				if to := b.stop(c, 0, d, none, nil); to >= 0 && isCenter(to) {
					t.Fatal("slid into the center")
				}
			}
		}
	}
}

func TestLoopDetected(t *testing.T) {
	b := emptyBoard()
	// Four deflectors in a rectangle send a robot round forever.
	set := func(x, y, k int) { b.diag[xyCell(x, y)], b.diagCol[xyCell(x, y)] = int8(k), 4 }
	set(2, 2, DiagSlash) // up → right
	set(5, 2, DiagBack)  // right → down
	set(5, 5, DiagSlash) // down → left
	set(2, 5, DiagBack)  // left → up
	if !b.hasLoop(1) {
		t.Fatal("expected a loop")
	}
	if got := b.stop(xyCell(3, 2), 0, Right, func(int) bool { return false }, nil); got < 0 {
		t.Fatal("a looping slide still ends")
	}
}

// bfs is a brute-force shortest search to check the solver.
func bfs(b *Board, start []int, t Target, limit int) int {
	type node struct {
		pos []int
		d   int
	}
	reached := func(p []int) bool {
		for r, c := range p {
			if c == t.Cell && (t.Color == AnyColor || t.Color == r) {
				return true
			}
		}
		return false
	}
	seen := map[string]bool{fmt.Sprint(start): true}
	q := []node{{start, 0}}
	for len(q) > 0 {
		n := q[0]
		q = q[1:]
		if reached(n.pos) {
			return n.d
		}
		if n.d == limit {
			continue
		}
		for r := range n.pos {
			occ := func(c int) bool {
				for o, p := range n.pos {
					if o != r && p == c {
						return true
					}
				}
				return false
			}
			for d := 0; d < 4; d++ {
				to := b.stop(n.pos[r], r, d, occ, nil)
				if to < 0 {
					continue
				}
				np := append([]int(nil), n.pos...)
				np[r] = to
				if k := fmt.Sprint(np); !seen[k] {
					seen[k] = true
					q = append(q, node{np, n.d + 1})
				}
			}
		}
	}
	return -1
}

func TestSolverIsShortest(t *testing.T) {
	checked := 0
	for seed := int64(0); seed < 400 && checked < 60; seed++ {
		rng := mrand.New(mrand.NewSource(seed))
		b := generate(rng, 4, seed%2 == 0)
		pos := placeRobots(rng, b, 4)
		ti := rng.Intn(len(b.Targets))
		tg := b.Targets[ti]
		want := bfs(b, pos, tg, 5)
		if want <= 0 {
			continue
		}
		checked++
		got := solve(b, pos, tg)
		if got == nil || len(got) != want {
			t.Fatalf("seed %d: solver %v, brute force %d", seed, got, want)
		}
		g := &Game{board: b, robots: pos, cur: ti}
		if !g.reached(g.replay(got)) {
			t.Fatalf("seed %d: solution does not reach", seed)
		}
	}
	if checked < 30 {
		t.Fatalf("only %d boards checked", checked)
	}
}

func play(t *testing.T, g *Game, seat int, moves []Move) {
	t.Helper()
	for _, m := range moves {
		do(t, g, seat, "move", movePayload{Robot: m.Robot, Dir: m.Dir})
	}
}

// firstSolvable re-seeds until the opening target has a quick solution.
func firstSolvable(t *testing.T, n int, opts Options) (*Game, *clock, []Move) {
	t.Helper()
	for seed := int64(1); seed < 200; seed++ {
		g, c := newGame(t, n, opts, seed)
		if line := solve(g.board, g.robots, g.target()); line != nil && len(line) >= 2 {
			return g, c, line
		}
	}
	t.Fatal("no solvable opening")
	return nil, nil, nil
}

func TestMultiplayerRound(t *testing.T) {
	g, c, line := firstSolvable(t, 3, DefaultOptions())
	if _, err := g.ApplyAction("p0", game.Action{Type: "submit"}); err == nil {
		t.Fatal("cannot submit before reaching")
	}
	play(t, g, 0, line)
	snap1 := g.Snapshot("p1", false).(Snapshot)
	if fmt.Sprint(snap1.MyPos) != fmt.Sprint(g.robots) || len(snap1.MyMoves) != 0 {
		t.Fatal("p1 sees only its own copy")
	}
	do(t, g, 0, "submit", nil)
	if g.phase != PhaseCount {
		t.Fatal("first submission starts the countdown")
	}
	if snap1 = g.Snapshot("p1", false).(Snapshot); snap1.Players[0].Best != len(line) || snap1.Reveal != nil {
		t.Fatal("the count is public, the line is not")
	}
	if spec := g.Snapshot("watcher", false).(Snapshot); spec.MyPos != nil || spec.MySeat != -1 {
		t.Fatal("spectators get no private copy")
	}
	play(t, g, 1, line)
	do(t, g, 1, "submit", nil) // same count, later
	if _, err := g.ApplyAction("p0", game.Action{Type: "submit"}); err == nil {
		t.Fatal("resubmitting the same count is refused")
	}
	if key, _ := g.PhaseTimerSpec(); key != "count:1:0" {
		t.Fatalf("timer key %s", key)
	}
	c.t = c.t.Add(61 * time.Second)
	g.OnPhaseTimeout()
	if g.phase != PhaseReveal || g.reveal.Winner != 0 || len(g.players[0].Chips) != 1 {
		t.Fatalf("earliest of equal counts wins: %+v", g.reveal)
	}
	if !g.reached(g.robots) {
		t.Fatal("robots stay where the winning line left them")
	}
	snap := g.Snapshot("p2", false).(Snapshot)
	if snap.Reveal == nil || len(snap.Reveal.Moves) != len(line) || snap.MyPos != nil {
		t.Fatal("the winning line is shown at the reveal")
	}
	for i := 0; i < 3; i++ {
		do(t, g, i, "ready", nil)
	}
	if g.round != 2 || g.phase != PhaseReady {
		t.Fatal("all ready moves on (to the next countdown)")
	}
}

func TestShorterResubmissionWins(t *testing.T) {
	g, _, line := firstSolvable(t, 2, DefaultOptions())
	// p1 first plays a longer line: undo-free detour on another robot.
	tc := g.target().Color
	var long []Move
	for r := 0; r < 4 && long == nil; r++ {
		if r == tc {
			continue
		}
		for d := 0; d < 4 && long == nil; d++ {
			pos := append([]int(nil), g.robots...)
			if _, ok := g.apply(pos, Move{Robot: r, Dir: d}); !ok {
				continue
			}
			cand := append([]Move{{Robot: r, Dir: d}}, line...)
			pos, valid := append([]int(nil), g.robots...), true
			for _, m := range cand {
				if _, ok := g.apply(pos, m); !ok {
					valid = false
				}
			}
			if valid && g.reached(pos) {
				long = cand
			}
		}
	}
	if long == nil {
		t.Skip("no detour keeps the line valid")
	}
	play(t, g, 1, long)
	do(t, g, 1, "submit", nil)
	play(t, g, 0, line)
	do(t, g, 0, "submit", nil)
	do(t, g, 0, "ready", nil)
	do(t, g, 1, "ready", nil)
	if g.phase != PhaseReveal || g.reveal.Winner != 0 {
		t.Fatalf("fewer moves win even when later: %+v", g.reveal)
	}
	// p1 can still improve until the end: a shorter resubmission is accepted.
}

func TestUndoReset(t *testing.T) {
	g, _ := newGame(t, 2, DefaultOptions(), 3)
	start := fmt.Sprint(g.robots)
	moved := 0
	for r := 0; r < 4 && moved < 2; r++ {
		for d := 0; d < 4 && moved < 2; d++ {
			b, _ := json.Marshal(movePayload{Robot: r, Dir: d})
			if _, err := g.ApplyAction("p0", game.Action{Type: "move", Payload: b}); err == nil {
				moved++
			}
		}
	}
	after := fmt.Sprint(g.players[0].Pos)
	do(t, g, 0, "undo", nil)
	if len(g.players[0].Moves) != 1 || fmt.Sprint(g.players[0].Pos) == after {
		t.Fatal("undo drops one move")
	}
	do(t, g, 0, "reset", nil)
	if len(g.players[0].Moves) != 0 || fmt.Sprint(g.players[0].Pos) != start {
		t.Fatal("reset goes back to the round start")
	}
	if fmt.Sprint(g.robots) != start {
		t.Fatal("public robots never move while solving")
	}
}

func TestVoidRound(t *testing.T) {
	g, c := newGame(t, 2, DefaultOptions(), 5)
	c.t = c.t.Add(301 * time.Second)
	g.OnPhaseTimeout()
	if g.phase != PhaseReveal || !g.reveal.Void {
		t.Fatal("unsolved target is dropped after the think limit")
	}
	g.OnPhaseTimeout()
	skipReady(g)
	do(t, g, 0, "ready", nil)
	do(t, g, 1, "ready", nil)
	if g.phase != PhaseReveal || !g.reveal.Void || g.round != 2 {
		t.Fatal("everyone giving up drops the target")
	}
}

func TestSoloScoring(t *testing.T) {
	g, _ := newGame(t, 1, Options{Rounds: 5}, 9)
	if !g.solo || len(g.par) == 0 {
		t.Fatal("solo has a par")
	}
	if key, _ := g.PhaseTimerSpec(); key != "" {
		t.Fatal("solo thinking has no clock")
	}
	par := g.par
	play(t, g, 0, par)
	do(t, g, 0, "submit", nil)
	if g.phase != PhaseReveal || g.reveal.Points != 3 || g.players[0].Score != 3 || g.reveal.Par != len(par) {
		t.Fatalf("par earns 3: %+v", g.reveal)
	}
	do(t, g, 0, "ready", nil)
	if g.round != 2 {
		t.Fatal("next round")
	}
	do(t, g, 0, "ready", nil) // give up
	if !g.reveal.GaveUp || g.reveal.Points != 0 || len(g.reveal.ParMoves) != g.reveal.Par {
		t.Fatal("giving up shows the answer and scores nothing")
	}
	if !g.reached(g.robots) {
		t.Fatal("after giving up the robots follow the shown answer")
	}
}

func TestGameEnds(t *testing.T) {
	g, c := newGame(t, 2, Options{Rounds: 5}, 13)
	for i := 0; i < 20 && !g.finished; i++ {
		c.t = c.t.Add(10 * time.Minute)
		g.OnPhaseTimeout()
	}
	if !g.finished || g.round != 5 {
		t.Fatalf("finished=%v round=%d", g.finished, g.round)
	}
	if st := g.Standings(); len(st) != 2 || st[0].Rank != 1 || st[1].Rank != 1 {
		t.Fatalf("no chips: shared first place, %+v", st)
	}
}

func TestOptions(t *testing.T) {
	raw, _ := NormalizeOptions(json.RawMessage(`{"rounds":99,"countdown":7,"thinkLimit":0,"diagonals":true}`))
	var o Options
	_ = json.Unmarshal(raw, &o)
	if o.Rounds != 8 || o.Countdown != 60 || o.ThinkLimit != 0 || !o.Diagonals || !o.White {
		t.Fatalf("%+v", o)
	}
	g, _ := newGame(t, 2, o, 1)
	if len(g.robots) != 5 || len(g.board.Diags) != 8 {
		t.Fatal("white robot (default on) and diagonals")
	}
	if key, _ := g.PhaseTimerSpec(); key != "" {
		t.Fatal("no think limit, no clock")
	}
}

func TestWhiteRobotOff(t *testing.T) {
	raw, _ := NormalizeOptions(json.RawMessage(`{"white":false}`))
	var o Options
	_ = json.Unmarshal(raw, &o)
	if o.White {
		t.Fatal("the white robot can be switched off")
	}
	if g, _ := newGame(t, 2, o, 1); len(g.robots) != 4 {
		t.Fatal("four robots without the white one")
	}
	if !DefaultOptions().White {
		t.Fatal("on by default")
	}
}

// Multiplayer reveals also tell the shortest count.
func TestMultiplayerShowsPar(t *testing.T) {
	g, _, line := firstSolvable(t, 2, DefaultOptions())
	play(t, g, 0, line)
	do(t, g, 0, "submit", nil)
	do(t, g, 0, "ready", nil)
	do(t, g, 1, "ready", nil)
	rv := g.reveal
	if rv == nil || rv.Par != len(line) || len(rv.ParMoves) != rv.Par || len(rv.ParPaths) != rv.Par {
		t.Fatalf("par %d, want %d with its moves and paths: %+v", rv.Par, len(line), rv)
	}
	// The shown line is played from the round start, not from where the
	// winner left the robots.
	start := &Game{board: g.board, robots: rv.Start, cur: rv.Target}
	if !start.reached(start.replay(rv.ParMoves)) {
		t.Fatal("the shortest line shown does not reach the target from the round start")
	}
}

func TestSolvableWithinMatchesBruteForce(t *testing.T) {
	for seed := int64(0); seed < 150; seed++ {
		rng := mrand.New(mrand.NewSource(seed))
		b := generate(rng, 5, seed%2 == 0)
		pos := placeRobots(rng, b, 5)
		tg := b.Targets[rng.Intn(len(b.Targets))]
		d := bfs(b, pos, tg, 3)
		for k := 0; k <= 2; k++ {
			if got, want := solvableWithin(b, pos, tg, k), d >= 0 && d <= k; got != want {
				t.Fatalf("seed %d depth %d: %v, brute force %d", seed, k, got, d)
			}
		}
	}
}

// No round opens on a target that falls in one or two slides.
func TestNoTrivialRounds(t *testing.T) {
	rounds := 0
	for seed := int64(1); seed <= 40; seed++ {
		for _, n := range []int{1, 3} {
			g, c := newGame(t, n, Options{Rounds: 12, Countdown: 30, White: seed%2 == 0, Diagonals: seed%3 == 0}, seed)
			for !g.finished {
				if g.phase == PhaseThink {
					rounds++
					if d := bfs(g.board, g.robots, g.target(), minPar-1); d >= 0 {
						t.Fatalf("seed %d players %d round %d opens solvable in %d", seed, n, g.round, d)
					}
				}
				c.t = c.t.Add(10 * time.Minute)
				if n == 1 {
					do(t, g, 0, "ready", nil)
				} else {
					g.OnPhaseTimeout()
				}
			}
		}
	}
	if rounds < 500 {
		t.Fatalf("only %d rounds", rounds)
	}
}

func classicGame(t *testing.T, n int) (*Game, *clock, []Move) {
	t.Helper()
	opts := DefaultOptions()
	opts.Classic = true
	g, c, line := firstSolvable(t, n, opts)
	return g, c, line
}

func refused(t *testing.T, g *Game, seat int, typ string, payload any, why string) {
	t.Helper()
	b, _ := json.Marshal(payload)
	if _, err := g.ApplyAction(g.players[seat].ID, game.Action{Type: typ, Payload: b}); err == nil {
		t.Fatal(why)
	}
}

func TestClassicDeclareThenDemonstrate(t *testing.T) {
	g, c, line := classicGame(t, 3)
	m := movePayload{Robot: line[0].Robot, Dir: line[0].Dir}
	refused(t, g, 0, "move", m, "no moving before the demonstration")
	refused(t, g, 0, "submit", nil, "no submitting in classic")
	if snap := g.Snapshot("p0", false).(Snapshot); snap.MyPos != nil || !snap.Classic {
		t.Fatal("classic sends no private copy")
	}
	do(t, g, 1, "bid", bidPayload{Count: len(line) + 2})
	if g.phase != PhaseCount {
		t.Fatal("the first declaration starts the countdown")
	}
	refused(t, g, 1, "bid", bidPayload{Count: len(line) + 2}, "a new declaration must be lower")
	do(t, g, 0, "bid", bidPayload{Count: len(line)})
	c.t = c.t.Add(61 * time.Second)
	g.OnPhaseTimeout()
	if g.phase != PhaseVerify || g.verifier() != 0 {
		t.Fatalf("lowest declaration demonstrates first: phase %s verifier %d", g.phase, g.verifier())
	}
	if ids := g.ActivePlayerIDs(); len(ids) != 1 || ids[0] != "p0" {
		t.Fatalf("only the demonstrator acts: %v", ids)
	}
	refused(t, g, 1, "move", m, "only the demonstrator moves")
	refused(t, g, 0, "undo", nil, "no undo in the demonstration")
	play(t, g, 0, line[:1])
	if snap := g.Snapshot("watcher", false).(Snapshot); len(snap.VerifyMoves) != 1 || snap.VerifyBid != len(line) || snap.Verifier != 0 {
		t.Fatalf("everyone sees the demonstration: %+v", snap.VerifyMoves)
	}
	play(t, g, 0, line[1:])
	if g.phase != PhaseReveal || g.reveal.Winner != 0 || len(g.players[0].Chips) != 1 || !g.reached(g.robots) {
		t.Fatalf("a successful demonstration wins and the robots stay: %+v", g.reveal)
	}
}

func TestClassicFailedDemonstrationIsVoid(t *testing.T) {
	g, c, line := classicGame(t, 2)
	do(t, g, 0, "bid", bidPayload{Count: 1}) // impossible: openings need 3+
	do(t, g, 1, "bid", bidPayload{Count: len(line)})
	c.t = c.t.Add(61 * time.Second)
	g.OnPhaseTimeout()
	if g.verifier() != 0 {
		t.Fatal("the 1-move declaration goes first")
	}
	// One slide that does not reach the target uses up the declaration.
	start := append([]int(nil), g.robots...)
	moved := false
	for r := 0; r < len(start) && !moved; r++ {
		for d := 0; d < 4 && !moved; d++ {
			pos := append([]int(nil), start...)
			if _, ok := g.apply(pos, Move{Robot: r, Dir: d}); ok && !g.reached(pos) {
				do(t, g, 0, "move", movePayload{Robot: r, Dir: d})
				moved = true
			}
		}
	}
	if g.verifier() != 1 || g.players[0].Best != 0 || fmt.Sprint(g.vPos) != fmt.Sprint(start) {
		t.Fatalf("failed: next declarer from the round start (verifier %d)", g.verifier())
	}
	c.t = c.t.Add(61 * time.Second)
	if key, _ := g.PhaseTimerSpec(); key != "verify:1:1" {
		t.Fatalf("timer key %s", key)
	}
	g.OnPhaseTimeout()
	if g.phase != PhaseReveal || !g.reveal.Void || fmt.Sprint(g.robots) != fmt.Sprint(start) {
		t.Fatalf("all failed: void round, robots back: %+v", g.reveal)
	}
}

func TestClassicGiveUpAndSolo(t *testing.T) {
	g, _, line := classicGame(t, 1)
	do(t, g, 0, "bid", bidPayload{Count: len(line)})
	if g.phase != PhaseVerify || g.verifier() != 0 || !g.deadline.IsZero() {
		t.Fatal("solo goes straight to an untimed demonstration")
	}
	play(t, g, 0, line)
	if g.phase != PhaseReveal || g.reveal.Points != 3 {
		t.Fatalf("solo classic scores against par: %+v", g.reveal)
	}
	g2, _, line2 := classicGame(t, 1)
	do(t, g2, 0, "bid", bidPayload{Count: len(line2)})
	do(t, g2, 0, "ready", nil) // give up the demonstration
	if g2.phase != PhaseReveal || !g2.reveal.GaveUp || g2.reveal.Points != 0 {
		t.Fatalf("a given-up demonstration shows the answer: %+v", g2.reveal)
	}
}

func TestStartCountdownHidesTarget(t *testing.T) {
	raw, _ := json.Marshal(DefaultOptions())
	c := &clock{t: time.Unix(1_700_000_000, 0)}
	g, err := newWithRng(players(3), game.Config{Options: raw}, mrand.New(mrand.NewSource(5)), c.now)
	if err != nil {
		t.Fatal(err)
	}
	if g.phase != PhaseReady {
		t.Fatalf("multiplayer rounds open with a countdown, got %s", g.phase)
	}
	snap := g.Snapshot("p0", false).(Snapshot)
	if snap.Target != -1 || snap.MyPos != nil || snap.TimeLeft != 5 {
		t.Fatalf("target hidden, nothing to move, 5s clock: %+v", snap)
	}
	for _, l := range g.log {
		if strings.Contains(l, "라운드:") {
			t.Fatal("the log must not reveal the target early")
		}
	}
	if key, _ := g.PhaseTimerSpec(); key != "ready:1:0" {
		t.Fatalf("timer key %s", key)
	}
	b, _ := json.Marshal(movePayload{Robot: 0, Dir: 0})
	if _, err := g.ApplyAction("p0", game.Action{Type: "move", Payload: b}); err == nil {
		t.Fatal("no moving during the countdown")
	}
	c.t = c.t.Add(5 * time.Second)
	g.OnPhaseTimeout()
	if g.phase != PhaseThink || g.Snapshot("p0", false).(Snapshot).Target != g.cur {
		t.Fatal("the target appears when the countdown ends")
	}
	solo, _ := newGame(t, 1, DefaultOptions(), 5)
	if solo.phase != PhaseThink {
		t.Fatal("solo has no countdown")
	}
	opts := DefaultOptions()
	opts.StartDelay = 0
	raw, _ = json.Marshal(opts)
	g0, _ := newWithRng(players(2), game.Config{Options: raw}, mrand.New(mrand.NewSource(5)), c.now)
	if g0.phase != PhaseThink {
		t.Fatal("start delay 0 = no countdown")
	}
}

// Only without a think limit does someone who is gone need to be moved for.
func TestGivingUpForSomeoneGone(t *testing.T) {
	opts := DefaultOptions()
	opts.ThinkLimit = 0
	g, _ := newGame(t, 3, opts, 5)
	skipReady(g)
	do(t, g, 0, "ready", nil)
	do(t, g, 1, "ready", nil)
	if _, ok := g.TimeoutAction(g.players[0].ID); ok {
		t.Fatal("would take the giving up back")
	}
	a, ok := g.TimeoutAction(g.players[2].ID)
	if !ok {
		t.Fatal("no move for the one who is gone")
	}
	do(t, g, 2, a.Type, nil)
	if g.phase != PhaseReveal {
		t.Fatalf("phase %s", g.phase)
	}
	opts.ThinkLimit = 120
	g, _ = newGame(t, 3, opts, 5)
	skipReady(g)
	if _, ok := g.TimeoutAction(g.players[2].ID); ok {
		t.Fatal("the clock takes care of it")
	}
}
