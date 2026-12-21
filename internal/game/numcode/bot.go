package numcode

import (
	"encoding/json"
	"slices"

	"webboardgames/internal/game"
)

type pick struct {
	seat, index, num int
	p                float64
}

// bestGuess is the single most likely (tile, number) among the opponents'
// hidden tiles, ties broken at random. The easy bot sees cruder odds, aims
// at the tile it is surest about but then names a number drawn by its odds
// instead of the likeliest one.
func (g *Game) bestGuess(seat int, hard bool) (pick, bool) {
	bs := g.beliefsAs(seat, hard)
	best, ties := pick{p: -1}, 0
	for p, pl := range g.players {
		if p == seat || pl.Out {
			continue
		}
		for i, id := range pl.Row {
			if g.revealed[id] {
				continue
			}
			for n := 0; n < numKinds; n++ {
				q := bs[p][i][n]
				if q <= 0 || (n == JokerNum && !g.opts.Jokers) {
					continue
				}
				switch {
				case q > best.p+1e-9:
					best, ties = pick{p, i, n, q}, 1
				case q > best.p-1e-9:
					ties++
					if g.rng.Intn(ties) == 0 {
						best = pick{p, i, n, q}
					}
				}
			}
		}
	}
	if best.p <= 0 {
		return best, false
	}
	if !hard {
		r := g.rng.Float64()
		for n, q := range bs[best.seat][best.index] {
			if r -= q; r < 0 {
				best.num, best.p = n, q
				break
			}
		}
	}
	return best, true
}

// anyGuess is a fallback that only respects colours and wrong guesses.
func (g *Game) anyGuess(seat int) (pick, bool) {
	var opts []pick
	for p, pl := range g.players {
		if p == seat || pl.Out {
			continue
		}
		for i, id := range pl.Row {
			if g.revealed[id] {
				continue
			}
			for n := 0; n <= g.maxGuess(); n++ {
				if !slices.Contains(g.wrong[id], n) {
					opts = append(opts, pick{p, i, n, 0})
				}
			}
		}
	}
	if len(opts) == 0 {
		return pick{}, false
	}
	return opts[g.rng.Intn(len(opts))], true
}

// leastSuspect returns the k for which the table would think slot at(k) of
// row(k) is least likely a joker (ties at random).
func (g *Game) leastSuspect(seat, choices int, row func(k int) ([]slotInfo, int)) int {
	base := g.viewFor(-1, true)
	base.rows = base.rows[:len(g.players)] // drop a drawn tile's own row
	best, bestP, ties := 0, 2.0, 0
	for k := 0; k < choices; k++ {
		v := base
		v.rows = append([][]slotInfo(nil), base.rows...)
		mine, at := row(k)
		v.rows[seat] = mine
		q := infer(v)[seat][at][JokerNum]
		switch {
		case q < bestP-1e-9:
			best, bestP, ties = k, q, 1
		case q < bestP+1e-9:
			ties++
			if g.rng.Intn(ties) == 0 {
				best = k
			}
		}
	}
	return best
}

// jokerSlot picks the gap for a drawn joker.
func (g *Game) jokerSlot(seat int) int {
	row := g.players[seat].Row
	if !g.players[seat].Hard {
		return g.rng.Intn(len(row) + 1)
	}
	public := g.viewFor(-1, true).rows[seat]
	return g.leastSuspect(seat, len(row)+1, func(k int) ([]slotInfo, int) {
		mine := append([]slotInfo(nil), public[:k]...)
		mine = append(mine, slotInfo{color: colorOf(g.drawn), tile: -1, places: len(row) + 1})
		return append(mine, public[k:]...), k
	})
}

// arrangeSlots places dealt jokers, one after the other.
func (g *Game) arrangeSlots(seat int) []int {
	s := g.players[seat]
	slots := make([]int, len(s.Hold))
	for j := range s.Hold {
		if !s.Hard {
			slots[j] = g.rng.Intn(len(s.Row) + 1)
			continue
		}
		slots[j] = g.leastSuspect(seat, len(s.Row)+1, func(k int) ([]slotInfo, int) {
			try := append([]int(nil), slots[:j+1]...)
			try[j] = k
			ids := arrangeRow(s.Row, s.Hold[:j+1], try)
			var mine []slotInfo
			at := 0
			for i, id := range ids {
				if id == s.Hold[j] {
					at = i
				}
				mine = append(mine, slotInfo{color: colorOf(id), tile: -1, places: g.places[id]})
			}
			return mine, at
		})
	}
	return slots
}

// BotAction implements game.Game. Hard: guess the likeliest tile from the
// inference in infer.go, keep going while a guess is likely enough, hide
// jokers where they look most like numbers and, in a penalty, give away the
// tile the table was surest of anyway. Easy: cruder odds, a number drawn by
// its odds, only continue when quite sure, jokers anywhere.
func (g *Game) BotAction(playerID string) (game.Action, bool) {
	seat := g.seatOf(playerID)
	if seat < 0 || g.phase == PhaseDone {
		return game.Action{}, false
	}
	me := g.players[seat]
	if g.phase == PhaseArrange {
		if len(me.Hold) == 0 {
			return game.Action{}, false // bots placed theirs at the deal
		}
		return act("arrange", map[string][]int{"slots": g.arrangeSlots(seat)}), true
	}
	if seat != g.turn {
		return game.Action{}, false
	}
	switch g.phase {
	case PhaseDraw:
		b, w := g.poolCount(Black), g.poolCount(White)
		c := Black
		if b == 0 || (w > 0 && g.rng.Intn(b+w) >= b) {
			c = White
		}
		return act("draw", map[string]int{"color": c}), true
	case PhaseGuess, PhaseDecide:
		t, ok := g.bestGuess(seat, me.Hard)
		if !ok {
			if g.phase == PhaseDecide {
				return g.stopAction(seat), true
			}
			if t, ok = g.anyGuess(seat); !ok {
				return game.Action{}, false
			}
		}
		if g.phase == PhaseDecide {
			need := 0.75
			if me.Hard {
				// Riskier when a hit knocks someone out or I am nearly out myself.
				need = 0.5
				if g.hiddenCount(t.seat) == 1 || g.hiddenCount(seat) <= 1 {
					need = 0.35
				}
			}
			if t.p < need {
				return g.stopAction(seat), true
			}
		}
		return act("guess", map[string]int{"target": t.seat, "index": t.index, "num": t.num}), true
	case PhasePlace:
		// The joker is face up already: its place tells nobody anything.
		return act("place", map[string]int{"slot": g.rng.Intn(len(me.Row) + 1)}), true
	case PhasePenalty:
		var hidden []int
		for i, id := range me.Row {
			if !g.revealed[id] {
				hidden = append(hidden, i)
			}
		}
		if len(hidden) == 0 {
			return game.Action{}, false
		}
		bestI := hidden[g.rng.Intn(len(hidden))]
		if me.Hard {
			pub := g.beliefs(-1)
			bestP := -1.0
			for _, i := range hidden {
				if q := pub[seat][i][numOf(me.Row[i])]; q > bestP {
					bestI, bestP = i, q
				}
			}
		}
		return act("reveal", map[string]int{"index": bestI}), true
	}
	return game.Action{}, false
}

// TimeoutAction implements game.TimeoutHandler: the bot's move.
func (g *Game) TimeoutAction(playerID string) (game.Action, bool) {
	if g.phase == PhaseDecide {
		return g.stopAction(g.seatOf(playerID)), true
	}
	return g.BotAction(playerID)
}

// stopAction stops guessing, choosing a gap when the drawn tile is a joker.
func (g *Game) stopAction(seat int) game.Action {
	if g.drawn >= 0 && isJoker(g.drawn) {
		return act("stop", map[string]int{"slot": g.jokerSlot(seat)})
	}
	return act("stop", nil)
}

func act(t string, payload any) game.Action {
	a := game.Action{Type: t}
	if payload != nil {
		a.Payload, _ = json.Marshal(payload)
	}
	return a
}
