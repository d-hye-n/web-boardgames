package splendor

import (
	mrand "math/rand"
	"sort"

	"webboardgames/internal/game"
)

// The hard bot lists a handful of sensible moves, plays each one out several
// times with every seat following the easy bot's rule, and keeps the move with
// the best average result. What the bot cannot see (deck order and the cards
// other players hold in reserve) is dealt again at random for every playout.

const (
	// hardSims is how many playouts each candidate move gets. With these values
	// the slowest move took ~8 ms on a PC and ~90 ms on the E2.Micro server.
	hardSims = 10
	// hardDepth is how many rounds a playout looks ahead.
	hardDepth = 6
	// hardTargets is how many cards the candidate token moves aim at.
	hardTargets = 5
)

// redeal copies the game as seat sees it: hidden cards are shuffled together
// and dealt again. The copy shares only read-only data with the original.
func (g *Game) redeal(seat int, rng *mrand.Rand) *Game {
	c := *g
	c.rng, c.hardBots, c.pointsBy = rng, nil, nil
	c.pendingNoble = append([]int(nil), g.pendingNoble...)
	c.nobles = append([]*Noble(nil), g.nobles...)
	for t := range g.decks {
		c.decks[t] = append([]*Card(nil), g.decks[t]...)
		c.board[t] = append([]*Card(nil), g.board[t]...)
	}
	c.players = make([]*PlayerState, len(g.players))
	for i, p := range g.players {
		q := *p
		q.Reserved = append([]*Card(nil), p.Reserved...)
		c.players[i] = &q
		if i != seat {
			for _, card := range q.Reserved {
				c.decks[card.Tier-1] = append(c.decks[card.Tier-1], card)
			}
		}
	}
	for _, d := range c.decks {
		rng.Shuffle(len(d), func(i, j int) { d[i], d[j] = d[j], d[i] })
	}
	for i, p := range c.players {
		if i == seat {
			continue
		}
		for k, card := range p.Reserved { // only the tier is public
			d := c.decks[card.Tier-1]
			p.Reserved[k] = d[len(d)-1]
			c.decks[card.Tier-1] = d[:len(d)-1]
		}
	}
	return &c
}

// candidates lists the moves worth comparing: the easy bot's own choice, every
// purchase, and taking tokens for (or reserving) the most promising cards.
func (g *Game) candidates() []game.Action {
	p := g.cur()
	var out []game.Action
	seen := map[string]bool{}
	add := func(a game.Action, ok bool) {
		if key := a.Type + string(a.Payload); ok && !seen[key] {
			seen[key] = true
			out = append(out, a)
		}
	}
	add(g.easyAction())

	type aim struct {
		card  *Card
		value float64
	}
	var aims []aim
	mine := map[int]bool{}
	for _, c := range p.Reserved {
		mine[c.ID] = true
	}
	for _, c := range g.visibleAndReserved(p) {
		if _, _, ok := p.payFor(c); ok {
			add(mk("buy", map[string]any{"cardId": c.ID}))
		} else if turns := g.turnsToAfford(p, c); turns >= 0 {
			aims = append(aims, aim{c, float64(c.Points*3+2) / float64(turns+1)})
		}
	}
	sort.SliceStable(aims, func(i, j int) bool { return aims[i].value > aims[j].value })
	for i, a := range aims[:min(len(aims), hardTargets)] {
		if i < 2 && len(p.Reserved) < MaxReserved && !mine[a.card.ID] {
			add(mk("reserve", map[string]any{"cardId": a.card.ID}))
		}
		def, _ := cardDeficit(p, a.card)
		var pick []string
		taken := [nColors]bool{}
		for col := 0; col < nColors; col++ {
			if def[col] >= 2 && g.bank[col] >= 4 {
				add(mk("take_two", map[string]any{"color": colorKeys[col]}))
			}
			if def[col] > 0 && g.bank[col] > 0 && len(pick) < 3 {
				pick, taken[col] = append(pick, colorKeys[col]), true
			}
		}
		for col := 0; col < nColors && len(pick) < 3; col++ {
			if !taken[col] && g.bank[col] > 0 {
				pick = append(pick, colorKeys[col])
			}
		}
		if len(pick) > 0 {
			sort.Strings(pick) // the same three colors are one candidate
			add(mk("take_gems", map[string]any{"colors": pick}))
		}
	}
	return out
}

// hardAction picks the current seat's move in the action phase.
func (g *Game) hardAction() (game.Action, bool) {
	seat := g.turnIdx
	cands := g.candidates()
	if len(cands) == 0 {
		return game.Action{}, false
	}
	if len(cands) == 1 {
		return cands[0], true
	}
	best, bestValue := 0, -1.0
	for i, a := range cands {
		value := 0.0
		for s := 0; s < hardSims; s++ {
			v, ok := g.redeal(seat, g.rng).playout(seat, a)
			if !ok {
				value = -1 // not legal: never pick it
				break
			}
			value += v
		}
		if value > bestValue {
			best, bestValue = i, value
		}
	}
	return cands[best], true
}

// playout makes the move, plays hardDepth rounds and rates the result for the
// seat from 0 (lost) to 1 (won). It reports false if the move is not legal.
func (g *Game) playout(seat int, a game.Action) (float64, bool) {
	me := g.players[seat]
	if _, err := g.ApplyAction(me.ID, a); err != nil {
		return 0, false
	}
	for end := g.round + hardDepth; !g.finished && g.round < end; {
		id := g.CurrentTurnPlayerID()
		next, ok := g.BotAction(id)
		if !ok {
			break
		}
		if _, err := g.ApplyAction(id, next); err != nil {
			break
		}
	}
	if g.finished {
		for _, st := range g.Standings() {
			if st.PlayerID == me.ID && st.Rank == 1 {
				return 1, true
			}
		}
		return 0, true
	}
	// Unfinished: compare with the best rival. A card is worth about half a
	// point for the discount it gives.
	worth := func(p *PlayerState) float64 { return float64(p.Points) + 0.5*float64(p.Cards) }
	rival := 0.0
	for i, p := range g.players {
		if i != seat {
			rival = max(rival, worth(p))
		}
	}
	return min(max(0.5+(worth(me)-rival)/20, 0), 1), true
}
