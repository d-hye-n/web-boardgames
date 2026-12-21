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
// hidden tiles, ties broken at random.
func (g *Game) bestGuess(seat int) (pick, bool) {
	bs := g.beliefs(seat)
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
	return best, best.p > 0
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

// jokerSlot puts a drawn joker where the table would least suspect one:
// for every gap, how likely the public would then think that slot is a joker.
func (g *Game) jokerSlot(seat int) int {
	row := g.players[seat].Row
	base := g.viewFor(-1)
	base.rows = base.rows[:len(g.players)] // drop the drawn tile's own row
	best, bestP, ties := 0, 2.0, 0
	for k := 0; k <= len(row); k++ {
		v := base
		v.rows = append([][]slotInfo(nil), base.rows...)
		mine := append([]slotInfo(nil), base.rows[seat][:k]...)
		mine = append(mine, slotInfo{color: colorOf(g.drawn), tile: -1, places: len(row) + 1})
		mine = append(mine, base.rows[seat][k:]...)
		v.rows[seat] = mine
		q := infer(v)[seat][k][JokerNum]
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

// BotAction implements game.Game. The bot guesses the most likely tile from
// the inference in infer.go, keeps going while a guess is likely enough to
// be right, hides a drawn joker where it looks most like a number, and in a
// penalty gives away the tile the table was surest of anyway.
func (g *Game) BotAction(playerID string) (game.Action, bool) {
	seat := g.seatOf(playerID)
	if seat < 0 || seat != g.turn || g.phase == PhaseDone {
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
		t, ok := g.bestGuess(seat)
		if !ok {
			if g.phase == PhaseDecide {
				return act("stop", nil), true
			}
			if t, ok = g.anyGuess(seat); !ok {
				return game.Action{}, false
			}
		}
		if g.phase == PhaseDecide {
			// Riskier when a hit knocks someone out or I am nearly out myself.
			need := 0.5
			if g.hiddenCount(t.seat) == 1 || g.hiddenCount(seat) <= 1 {
				need = 0.35
			}
			if t.p < need {
				return act("stop", nil), true
			}
		}
		p := map[string]int{"target": t.seat, "index": t.index, "num": t.num}
		if g.drawn >= 0 && isJoker(g.drawn) && g.slot < 0 {
			p["slot"] = g.jokerSlot(seat)
		}
		return act("guess", p), true
	case PhasePenalty:
		pub := g.beliefs(-1)
		row := g.players[seat].Row
		bestI, bestP := -1, -1.0
		for i, id := range row {
			if g.revealed[id] {
				continue
			}
			if q := pub[seat][i][numOf(id)]; q > bestP {
				bestI, bestP = i, q
			}
		}
		if bestI < 0 {
			return game.Action{}, false
		}
		return act("reveal", map[string]int{"index": bestI}), true
	}
	return game.Action{}, false
}

// TimeoutAction implements game.TimeoutHandler: the bot's move.
func (g *Game) TimeoutAction(playerID string) (game.Action, bool) {
	if g.phase == PhaseDecide {
		return act("stop", nil), true
	}
	return g.BotAction(playerID)
}

func act(t string, payload any) game.Action {
	a := game.Action{Type: t}
	if payload != nil {
		a.Payload, _ = json.Marshal(payload)
	}
	return a
}
