package blackjack

import (
	mrand "math/rand"
	"math/rand/v2"
	"slices"

	"webboardgames/internal/game"
)

// Bots know what a player at the table knows: every card that was turned up,
// never the hole card or the order of the shoe.
//
// easy   plays like a first visit to a casino: afraid to bust, fond of
//        insurance, bets by mood.
// normal knows basic strategy by heart and bets the same until the end is near.
// hard   counts the cards: it plays by the expected value on the cards left,
//        bets what wins the match most often in simulated matches, and plays
//        the last hand for the first place instead of for chips.

const (
	betSims  = 1500
	playSims = 1200
)

// sight is what a bot thinks about, copied out of the game.
type sight struct {
	rules  rules
	rng    *mrand.Rand
	phase  string
	rs     []racer
	left   int
	shoe   counts
	choice []choice
	level  []string
	end    *endgame
	t      int
	soft   bool
	pair   int
	open   can
	up     int
	me     int
}

// racers is the standing before the bets of this hand: those are secret.
func (g *Game) racers() []racer {
	rs := make([]racer, len(g.players))
	for i, p := range g.players {
		rs[i] = racer{chips: p.Chips + p.Bet, borrowed: p.Borrowed > 0, out: p.Out}
	}
	return rs
}

// values judges the hand in play on the cards left.
func (g *Game) values() []choice {
	if g.tipSeq == g.seq {
		return g.tip
	}
	h := &g.players[g.turn].Hands[g.at]
	m := newModel(g.rules, g.unseen(), value(g.dealer[0]))
	if g.rules.Free {
		m.others, _ = g.standing(h)
	}
	t, soft := total(h.Cards)
	pair := -1
	c := g.open()
	if c.Split {
		pair = value(h.Cards[0])
	}
	g.tip = m.choices(m.values(float64(h.Bet)), t, soft, pair, c)
	g.tipSeq = g.seq
	return g.tip
}

func (g *Game) look(s int) *sight {
	v := &sight{rules: g.rules, rng: mrand.New(mrand.NewSource(g.rng.Int63())), phase: g.phase, me: s,
		left: g.opts.Hands - g.hand + 1, shoe: g.unseen()}
	for _, p := range g.players {
		l := p.Level
		if !p.IsBot || p.Out || p.Bet > 0 {
			l = ""
		}
		v.level = append(v.level, l)
	}
	if g.phase == PhaseBet {
		v.rs = g.racers()
		return v
	}
	h := &g.players[s].Hands[g.at]
	v.t, v.soft = total(h.Cards)
	v.open, v.pair, v.up = g.open(), -1, value(g.dealer[0])
	if len(h.Cards) == 2 && value(h.Cards[0]) == value(h.Cards[1]) {
		v.pair = value(h.Cards[0])
	}
	v.choice = slices.Clone(g.values())
	v.level[s] = g.players[s].Level
	if g.last() && len(g.players) > 1 {
		e := &endgame{rules: g.rules, unseen: v.shoe, up: v.up, me: s, at: g.at}
		for i, p := range g.players {
			sp := simPlayer{chips: p.Chips}
			for _, h := range p.Hands {
				x := simHand{cards: len(h.Cards), pair: -1, bet: h.Bet, split: h.Split, done: h.Done, natural: h.natural(), gaveUp: h.Surrender}
				x.t, x.soft = total(h.Cards)
				if len(h.Cards) == 2 && value(h.Cards[0]) == value(h.Cards[1]) {
					x.pair = value(h.Cards[0])
				}
				sp.hands = append(sp.hands, x)
			}
			e.ps = append(e.ps, sp)
			e.debt = append(e.debt, p.Borrowed)
			if j := (s + i + 1) % len(g.players); j != g.first && (j-g.first+len(g.players))%len(g.players) > (s-g.first+len(g.players))%len(g.players) {
				e.order = append(e.order, j)
			}
		}
		v.end = e
	}
	return v
}

func (v *sight) act() game.Action {
	if v.phase == PhaseBet {
		bets := make([]int, len(v.rs))
		for i, l := range v.level {
			if l != "" {
				bets[i] = v.bet(i, l)
			}
		}
		return act("bets", request{Bets: bets})
	}
	return game.Action{Type: v.move()}
}

func (v *sight) bet(i int, l string) int {
	last := v.left == 1
	most := v.rs[i].max(last)
	switch l {
	case game.BotHard:
		lib := libraryFor(v.rules)
		b, _ := lib.raceBet(v.rng, v.rs, i, v.left, v.rules.edge(v.shoe), betSims)
		return b
	case game.BotNormal:
		if v.left <= 2 {
			return usualBet(rand.New(rand.NewPCG(v.rng.Uint64(), 0)), v.rs, i, v.left)
		}
		return clampBet(100, most)
	}
	b := MinBet + v.rng.Intn(16)*BetStep
	if v.rng.Float64() < 0.12 {
		b = 300 + v.rng.Intn(21)*BetStep
	}
	return clampBet(b, most)
}

func (v *sight) move() string {
	switch v.level[v.me] {
	case game.BotHard:
		if v.end != nil {
			v.end.chart = libraryFor(v.rules).chart
			return v.end.play(v.rng, v.choice, playSims)
		}
		return bestOf(v.choice).Act
	case game.BotNormal:
		return chartFor(v.rules).move(v.up, v.t, v.soft, v.pair, v.open)
	}
	x := v.rng.Float64()
	switch {
	case v.open.Split && (v.pair == 0 || v.pair == 7) && x < 0.5, v.open.Split && x < 0.12:
		return "split"
	case v.open.Double && !v.soft && (v.t == 10 || v.t == 11) && x < 0.5:
		return "double"
	case v.t >= 17:
		return "stand"
	case !v.soft && v.t >= 12 && x < 0.4: // rather the dealer than me
		return "stand"
	}
	return "hit"
}

// botInsures decides at once: only cards decide it, and only counting helps.
func (g *Game) botInsures(p *seat) bool {
	switch p.Level {
	case game.BotHard:
		c := g.unseen()
		return 3*c[9] > c.total()
	case game.BotEasy:
		return g.rng.Intn(2) == 0
	}
	return false
}

// BotAction implements game.Game.
func (g *Game) BotAction(playerID string) (game.Action, bool) {
	if !slices.Contains(g.ActivePlayerIDs(), playerID) {
		return game.Action{}, false
	}
	s := g.seatOf(playerID)
	if g.phase != PhaseBet && g.phase != PhasePlay {
		return g.TimeoutAction(playerID)
	}
	return g.look(s).act(), true
}

// PrepareBot implements game.BotThinker: hard bots simulate with the room
// unlocked.
func (g *Game) PrepareBot(playerID string) func() (game.Action, bool) {
	s := g.seatOf(playerID)
	if s < 0 || !slices.Contains(g.ActivePlayerIDs(), playerID) || g.phase != PhaseBet && g.phase != PhasePlay {
		return nil
	}
	v := g.look(s)
	return func() (game.Action, bool) { return v.act(), true }
}
