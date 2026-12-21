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

// TestRandomGames plays many games with random moves, undos, submissions,
// give-ups and timeouts, checking invariants and privacy after every step.
func TestRandomGames(t *testing.T) {
	games := 250
	if testing.Short() {
		games = 60
	}
	stats := map[string]int{}
	for gi := 0; gi < games; gi++ {
		rng := mrand.New(mrand.NewSource(int64(gi)))
		n := 1 + rng.Intn(MaxPlayers)
		opts := Options{Rounds: []int{5, 8}[rng.Intn(2)], Countdown: 30, ThinkLimit: 180, Diagonals: rng.Intn(2) == 0, White: rng.Intn(3) != 0, Classic: gi%2 == 1, StartDelay: []int{0, 5}[gi%4/2]}
		raw, _ := json.Marshal(opts)
		c := &clock{t: time.Unix(1_700_000_000, 0)}
		g, err := newWithRng(players(n), game.Config{Options: raw}, rng, c.now)
		if err != nil {
			t.Fatal(err)
		}
		known := map[int][]Move{} // classic: lines declarers actually have, this round
		knownRound := 0
		for step := 0; step < 3000 && !g.finished; step++ {
			if g.round != knownRound {
				known, knownRound = map[int][]Move{}, g.round
			}
			check(t, g, gi)
			if rng.Intn(40) == 0 {
				c.t = c.t.Add(time.Duration(30+rng.Intn(300)) * time.Second)
				if g.PhaseTimerSpecLeft() <= 0 {
					g.OnPhaseTimeout()
					stats["timeouts"]++
				}
				continue
			}
			seat := rng.Intn(n)
			p := g.players[seat]
			var a game.Action
			switch k := rng.Intn(20); {
			case k < 12:
				b, _ := json.Marshal(movePayload{Robot: rng.Intn(len(g.robots)), Dir: rng.Intn(4)})
				a = game.Action{Type: "move", Payload: b}
			case k < 14:
				a = game.Action{Type: "undo"}
			case k == 14:
				a = game.Action{Type: "reset"}
			case k < 18 && opts.Classic:
				b, _ := json.Marshal(bidPayload{Count: 1 + rng.Intn(12)})
				a = game.Action{Type: "bid", Payload: b}
			case k < 18:
				a = game.Action{Type: "submit"}
			default:
				a = game.Action{Type: "ready"}
			}
			// Classic: sometimes declare a real count, and let the demonstrator
			// play a real line now and then.
			if opts.Classic && (g.phase == PhaseThink || g.phase == PhaseCount) && rng.Intn(30) == 0 {
				if line := solve(g.board, g.robots, g.target()); line != nil {
					b, _ := json.Marshal(bidPayload{Count: len(line) + rng.Intn(2)})
					a = game.Action{Type: "bid", Payload: b}
					known[seat] = line
				}
			}
			if v := g.verifier(); v >= 0 && len(g.vMoves) == 0 && rng.Intn(3) == 0 {
				vp := g.players[v]
				if line := known[v]; line != nil && len(line) <= vp.Best {
					for _, m := range line {
						b, _ := json.Marshal(movePayload{Robot: m.Robot, Dir: m.Dir})
						if _, err := g.ApplyAction(vp.ID, game.Action{Type: "move", Payload: b}); err != nil {
							t.Fatalf("game %d: demonstration refused: %v", gi, err)
						}
					}
					stats["demonstrated"]++
					continue
				}
			}
			// Sometimes play a real solution so rounds get won.
			if !opts.Classic && (g.phase == PhaseThink || g.phase == PhaseCount) && rng.Intn(60) == 0 {
				if line := solve(g.board, g.robots, g.target()); line != nil {
					g.ApplyAction(p.ID, game.Action{Type: "reset"})
					for _, m := range line {
						b, _ := json.Marshal(movePayload{Robot: m.Robot, Dir: m.Dir})
						if _, err := g.ApplyAction(p.ID, game.Action{Type: "move", Payload: b}); err != nil {
							t.Fatalf("game %d: solver line refused: %v", gi, err)
						}
					}
					a = game.Action{Type: "submit"}
				}
			}
			if _, err := g.ApplyAction(p.ID, a); err == nil {
				stats[a.Type]++
			}
		}
		if !g.finished {
			t.Fatalf("game %d did not finish", gi)
		}
		stats["games"]++
		if g.solo {
			stats["solo"]++
		}
	}
	t.Logf("stats: %v", stats)
	if stats["submit"] == 0 || stats["solo"] == 0 || stats["bid"] == 0 || stats["demonstrated"] == 0 {
		t.Fatalf("simulation missed a path: %v", stats)
	}
}

// PhaseTimerSpecLeft is the remaining time, or a huge value without a clock.
func (g *Game) PhaseTimerSpecLeft() time.Duration {
	key, d := g.PhaseTimerSpec()
	if key == "" {
		return time.Hour
	}
	if g.deadline.Sub(g.now()) <= 0 {
		return 0
	}
	return d
}

func check(t *testing.T, g *Game, gi int) {
	t.Helper()
	// Robots never share a cell, sit in the center, and the public set never
	// changes while solving.
	seen := map[int]bool{}
	for _, c := range g.robots {
		if seen[c] || isCenter(c) {
			t.Fatalf("game %d: bad public robots %v", gi, g.robots)
		}
		seen[c] = true
	}
	if v := g.verifier(); v >= 0 {
		if fmt.Sprint(g.replay(g.vMoves)) != fmt.Sprint(g.vPos) || len(g.vMoves) >= g.players[v].Best || g.reached(g.vPos) {
			t.Fatalf("game %d: demonstration state off: %v / declared %d", gi, g.vMoves, g.players[v].Best)
		}
	} else if g.phase == PhaseVerify {
		t.Fatalf("game %d: verify phase without a demonstrator", gi)
	}
	for _, p := range g.players {
		if g.opts.Classic && len(p.Moves) > 0 {
			t.Fatalf("game %d: classic player moved a private copy", gi)
		}
		if !g.opts.Classic && (g.phase == PhaseThink || g.phase == PhaseCount) {
			if fmt.Sprint(g.replay(p.Moves)) != fmt.Sprint(p.Pos) {
				t.Fatalf("game %d: %s copy drifted from its moves", gi, p.Name)
			}
			if p.Best > 0 && !g.reached(g.replay(p.BestMoves)) {
				t.Fatalf("game %d: accepted a line that misses", gi)
			}
		}
	}
	for _, p := range g.players {
		snap := g.Snapshot(p.ID, false).(Snapshot)
		for _, other := range snap.Players {
			_ = other
		}
		if !g.opts.Classic && (g.phase == PhaseThink || g.phase == PhaseCount) && fmt.Sprint(snap.MyPos) != fmt.Sprint(p.Pos) {
			t.Fatalf("game %d: snapshot shows another copy", gi)
		}
		if snap.Reveal != nil && g.phase != PhaseReveal {
			t.Fatalf("game %d: reveal outside the reveal phase", gi)
		}
		raw, err := json.Marshal(snap)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(raw), ":null") {
			t.Fatalf("game %d: null in snapshot JSON: %s", gi, raw)
		}
	}
	spec := g.Snapshot("spectator", false).(Snapshot)
	if spec.MyPos != nil || len(spec.MyMoves) != 0 || spec.LastPath != nil {
		t.Fatalf("game %d: spectator sees a private copy", gi)
	}
	if g.phase == PhaseReveal && g.reveal != nil && !g.reveal.Void && !g.reveal.GaveUp {
		if !g.reachedFrom(g.reveal.Start, g.reveal.Moves) {
			t.Fatalf("game %d: shown line does not reach", gi)
		}
	}
}

func (g *Game) reachedFrom(start []int, moves []Move) bool {
	pos := append([]int(nil), start...)
	for _, m := range moves {
		g.apply(pos, m)
	}
	t := g.board.Targets[g.reveal.Target]
	for r, p := range pos {
		if p == t.Cell && (t.Color == AnyColor || t.Color == r) {
			return true
		}
	}
	return false
}
