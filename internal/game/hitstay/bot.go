package hitstay

import (
	mrand "math/rand"
	"slices"

	"webboardgames/internal/game"
)

// Bots know what a player at the table knows: their own cards and those turned
// up.
//
// easy   looks at its own hand only, and likes to stay in.
// normal computes its chances against unknown hands and bets by them; about
//        one bet in three it thinks as hard as the next one.
// hard   also reads the others: who stays or raises has something. It weighs
//        folding, calling and raises of several sizes, bluffs included.

// botOpens picks the card to turn up. It decides at once: nothing is known yet.
func (g *Game) botOpens(s int) int {
	p := g.players[s]
	if p.Level != game.BotHard {
		return g.rng.Intn(handSize)
	}
	// The card that makes the two others most likely to fit scares the most.
	best, at := -1.0, 0
	q := fullPool()
	for _, c := range p.Cards {
		q.add(c, -1)
	}
	for i, c := range p.Cards {
		x := 0.0
		for s, w := range (rival{up: []int{c}}).hidden(g.limit, &q, false) {
			x += w * strength(s.gap, true)
		}
		if x += 0.08 * g.rng.Float64(); x > best {
			best, at = x, i
		}
	}
	return at
}

func (f *field) act(level string, rng *mrand.Rand) game.Action {
	if f.phase == PhaseDraw {
		return game.Action{Type: f.move(level, rng)}
	}
	if to := f.bets(level, rng); to > 0 {
		return act("bet", request{To: to})
	}
	return game.Action{Type: "fold"}
}

func (f *field) move(level string, rng *mrand.Rand) string {
	if level == game.BotEasy {
		if gap := f.mine.gap; gap >= 3 || gap < 0 && rng.Float64() < 0.35 {
			return "hit"
		}
		return "stay"
	}
	_, stay, hit := f.value(shares(f.spreads(level == game.BotHard, nil)), f.mine)
	if hit > stay+1e-9 {
		return "hit"
	}
	if f.mine.gap < 0 && f.mine.gap > -3 && hit >= stay && rng.Float64() < 0.5 {
		return "hit" // nothing to lose
	}
	return "stay"
}

func (f *field) bets(level string, rng *mrand.Rand) int {
	low := max(f.high, 1)
	cost := low - f.bet
	raise := func(part float64) int {
		return max(low, min(f.cap, low+max(1, int(part*float64(f.pot+cost)))))
	}
	switch level {
	case game.BotEasy:
		s, x := strength(f.mine.gap, f.more()), rng.Float64()
		price := float64(cost) / float64(f.pot+cost)
		switch {
		case s > 0.65 && x < 0.5, x < 0.06:
			return raise(0.2 + 0.4*rng.Float64())
		case cost <= 1 || s+0.4*x > price+0.1:
			return low
		}
		return 0
	case game.BotNormal:
		if rng.Float64() < 0.35 {
			break
		}
		eq, _, _ := f.value(shares(f.spreads(false, nil)), f.mine)
		fair := 1 / float64(len(f.rivals)+1)
		price := float64(cost) / float64(f.pot+cost)
		switch {
		case eq > min(0.8, 1.7*fair) && f.high < f.pot/2+1 && rng.Float64() < 0.75:
			return raise(0.4 + 0.4*rng.Float64())
		case eq > price+0.03:
			return low
		}
		return 0
	}
	list := f.plans(true)
	best := slices.MaxFunc(list, func(a, b plan) int {
		if a.ev < b.ev {
			return -1
		} else if a.ev > b.ev {
			return 1
		}
		return 0
	}).ev
	// Of plans about as good any may come, so that a bet does not tell the hand.
	near := list[:0]
	for _, p := range list {
		if p.ev >= best-0.04*float64(f.pot) {
			near = append(near, p)
		}
	}
	return near[rng.Intn(len(near))].to
}

// BotAction implements game.Game.
func (g *Game) BotAction(playerID string) (game.Action, bool) {
	if f := g.PrepareBot(playerID); f != nil {
		return f()
	}
	return g.TimeoutAction(playerID)
}

// PrepareBot implements game.BotThinker.
func (g *Game) PrepareBot(playerID string) func() (game.Action, bool) {
	s := g.seatOf(playerID)
	if s < 0 || s != g.turn || !g.players[s].IsBot {
		return nil
	}
	f, level, rng := g.field(s), g.players[s].Level, mrand.New(mrand.NewSource(g.rng.Int63()))
	return func() (game.Action, bool) { return f.act(level, rng), true }
}
