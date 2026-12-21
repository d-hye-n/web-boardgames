package numcode

import (
	"encoding/json"

	"webboardgames/internal/game"
)

type target struct {
	seat, index int
	maybe       []int
}

// bestTargets lists the hidden opponent tiles with the fewest possible numbers.
func (g *Game) bestTargets(seat int) []target {
	k := g.knowledgeOf(seat)
	var best []target
	min := MaxNum + 2
	for p, pl := range g.players {
		if p == seat || pl.Out {
			continue
		}
		for i, id := range pl.Row {
			if g.revealed[id] {
				continue
			}
			m := k.candidates(g, p, i)
			if len(m) == 0 {
				continue
			}
			switch {
			case len(m) < min:
				min = len(m)
				best = []target{{p, i, m}}
			case len(m) == min:
				best = append(best, target{p, i, m})
			}
		}
	}
	return best
}

// BotAction implements game.Game: draw the more plentiful colour, guess the
// tile it has narrowed down most, keep going only while sure.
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
		ts := g.bestTargets(seat)
		if len(ts) == 0 {
			if g.phase == PhaseDecide {
				return act("stop", nil), true
			}
			return game.Action{}, false
		}
		if g.phase == PhaseDecide {
			n := len(ts[0].maybe)
			if n > 2 || (n == 2 && g.rng.Intn(4) != 0) {
				return act("stop", nil), true
			}
		}
		t := ts[g.rng.Intn(len(ts))]
		num := t.maybe[g.rng.Intn(len(t.maybe))]
		p := map[string]int{"target": t.seat, "index": t.index, "num": num}
		if g.drawn >= 0 && isJoker(g.drawn) && g.slot < 0 {
			p["slot"] = g.rng.Intn(len(g.players[seat].Row) + 1)
		}
		return act("guess", p), true
	case PhasePenalty:
		// Give away the tile the table could guess most easily anyway.
		pub := g.knowledgeOf(-1)
		row := g.players[seat].Row
		bestI, bestN := -1, 99
		for i, id := range row {
			if g.revealed[id] {
				continue
			}
			if n := len(pub.candidates(g, seat, i)); n < bestN {
				bestI, bestN = i, n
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
