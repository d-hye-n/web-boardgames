package seti

import (
	"encoding/json"
	mrand "math/rand"
	"slices"
	"strings"
	"sync"

	"webboardgames/internal/game"
)

// Bots try every option on a copy of the game, answer the questions it raises
// and keep the one that leaves them best off. Hidden things are shuffled in the
// copy first, so a trial cannot look at them.

const (
	maxTrials  = 1500 // copies for one decision
	maxAnswers = 12   // questions answered in one trial
	passWorth  = 1.2  // the card that comes with passing
	easyNoise  = 5.0
)

// trialCopy is a copy with everything the player cannot see mixed up.
func (g *Game) trialCopy(p int, rng *mrand.Rand) *Game {
	c := g.clone(rng)
	c.shuffle(c.Deck)
	var used []int
	for i := range c.Aliens {
		c.shuffle(c.Aliens[i].Deck)
		if c.Aliens[i].Found {
			used = append(used, c.Aliens[i].Kind)
		}
	}
	last := exert + 1
	if c.opts.Species {
		last = speciesCount
	}
	for i := range c.Aliens {
		if c.Aliens[i].Found {
			continue
		}
		k := rng.Intn(last)
		for slices.Contains(used, k) {
			k = rng.Intn(last)
		}
		c.Aliens[i].Kind = k
		used = append(used, k)
	}
	c.shuffle(c.ExertDeck)
	return c
}

// brain weighs options for one player.
type brain struct {
	g      *Game
	p      int
	rng    *mrand.Rand
	trials int
	deep   bool // answer the questions of a trial with care
}

// options lists what the player can do, answers first.
func (b *brain) options(g *Game) []opt {
	q, free := g.choices(b.p)
	if q != nil {
		return q.Opts
	}
	return free
}

// settleTrial answers the questions an option raised, each by its looks alone.
func (b *brain) settleTrial(c *Game) {
	for range maxAnswers {
		if c.Phase == PhaseDone || c.front(b.p) < 0 {
			return
		}
		q := c.ask(c.Q[c.front(b.p)])
		if q == nil || len(q.Opts) == 0 {
			return
		}
		best, id := 0.0, ""
		for i, o := range q.Opts {
			if !b.deep && i > 0 || b.trials <= 0 {
				break
			}
			b.trials--
			t := c.clone(b.rng)
			if !t.choose(b.p, o.ID) {
				continue
			}
			if v := t.worth(b.p); id == "" || v > best {
				best, id = v, o.ID
			}
		}
		if id == "" {
			id = q.Opts[0].ID
		}
		if !c.choose(b.p, id) {
			return
		}
	}
}

func (b *brain) best(noise float64) (string, bool) {
	list := b.options(b.g)
	if len(list) == 0 {
		return "", false
	}
	base := b.g.trialCopy(b.p, b.rng)
	now := base.worth(b.p)
	id, top := "", 0.0
	for _, o := range list {
		v := now
		switch o.ID {
		case "end":
			v += 0.05 // do not fiddle for nothing
		case "pass":
			v += passWorth
			if b.g.Round == lastRound {
				v = base.worthWith(b.p, 0)
			}
		default:
			if b.trials <= 0 && id != "" {
				continue
			}
			b.trials--
			c := base.clone(b.rng)
			if !c.choose(b.p, o.ID) {
				continue
			}
			b.settleTrial(c)
			v = c.worth(b.p)
		}
		if noise > 0 && !small(o.ID) {
			v += b.rng.Float64() * noise
		}
		if id == "" || v > top {
			id, top = o.ID, v
		}
	}
	return id, id != ""
}

// small tells free actions, which even an easy bot should not do at random.
func small(id string) bool {
	switch k, _, _ := strings.Cut(id, ":"); k {
	case "end", "mv", "data", "corner", "done", "ex", "buy", "glyph", "prep", "once":
		return true
	}
	return false
}

func (g *Game) botMove(p int, deep bool, trials int, noise float64) (game.Action, bool) {
	b := &brain{g: g, p: p, rng: mrand.New(mrand.NewSource(game.NewSeed())), trials: trials, deep: deep}
	id, ok := b.best(noise)
	if !ok {
		return game.Action{}, false
	}
	raw, _ := json.Marshal(choice{id})
	return game.Action{Type: "choose", Payload: raw}, true
}

func (g *Game) acts(playerID string) int {
	p := g.seat(playerID)
	if p < 0 || g.P[p].Rival || g.Phase == PhaseDone || !slices.Contains(g.ActivePlayerIDs(), playerID) {
		return -1
	}
	return p
}

// BotAction implements game.Game with the easy bot.
func (g *Game) BotAction(playerID string) (game.Action, bool) {
	p := g.acts(playerID)
	if p < 0 {
		return game.Action{}, false
	}
	return g.botMove(p, false, maxTrials/5, easyNoise)
}

// PrepareBot implements game.BotThinker: the hard bot looks further.
func (g *Game) PrepareBot(playerID string) func() (game.Action, bool) {
	p := g.acts(playerID)
	if p < 0 || !g.P[p].Hard {
		return nil
	}
	c := g.clone(mrand.New(mrand.NewSource(game.NewSeed())))
	return func() (game.Action, bool) { return c.botMove(p, true, maxTrials, 0) }
}

// TimeoutAction implements game.TimeoutHandler: whoever runs out of time stops
// as soon as the rules allow.
func (g *Game) TimeoutAction(playerID string) (game.Action, bool) {
	p := g.acts(playerID)
	if p < 0 {
		return game.Action{}, false
	}
	q, free := g.choices(p)
	id := ""
	if q == nil {
		for _, o := range free {
			if o.ID == "end" || o.ID == "pass" {
				id = o.ID
			}
		}
	} else {
		for _, o := range q.Opts {
			if o.ID == "skip" {
				id = o.ID
			}
		}
	}
	if id == "" {
		return g.botMove(p, false, 100, 0)
	}
	raw, _ := json.Marshal(choice{id})
	return game.Action{Type: "choose", Payload: raw}, true
}

// ---------- worth ----------

// unit is roughly what one of something is worth in points.
var unit = map[string]float64{
	"vp": 1, "cr": 2.2, "en": 2, "pub": 1.1, "data": 1.3, "card": 1.9, "pick": 2.2, "tok": 2, "exo": 2.5,
	"move": 1.6, "acard": 2.6, "trace": 7, "tech": 6, "launch": 3.5, "scan": 6, "orbit": 9, "land": 11, "ol": 11,
	"income": 6, "self": 6, "sig": 2.4, "gl": 1.6, "org": 3, "minor": 2, "major": 7, "sample": 6, "look": 4,
	"probesigs": 5, "sling": 1, "sail": 2, "daily": 2, "rowall": 5, "rowcorners": 4, "payad": 2, "triple": 3,
}

// fxWorths remembers the worth of effect texts, of which there are few: bots
// ask for the same ones all the time, from several rooms at once.
var fxWorths sync.Map

func fxWorth(fx string) float64 {
	if v, ok := fxWorths.Load(fx); ok {
		return v.(float64)
	}
	v := effsWorth(parseFx(fx))
	fxWorths.Store(fx, v)
	return v
}

func effsWorth(es []eff) float64 {
	v := 0.0
	for _, e := range es {
		switch {
		case e.K == "either":
			best := 0.0
			for _, a := range strings.Split(e.Sub, "/") {
				best = max(best, effsWorth(subFx(a)))
			}
			v += best
		case e.Sub != "":
			v += 0.6 * effsWorth(subFx(e.Sub))
		default:
			v += unit[e.K] * float64(e.N)
		}
	}
	return v
}

// cardWorth is what holding a card is good for.
var cardWorths []float64

// rateCards runs once the tables are read.
func rateCards() {
	for i := range deckCards {
		cardWorths = append(cardWorths, guessCard(&deckCards[i]))
	}
}

func guessCard(c *card) float64 {
	v := fxWorth(c.Fx) - unit["cr"]*float64(c.Cost)
	for _, x := range c.Circles {
		v += 0.5 * fxWorth(x.fx)
	}
	v += 0.5 * fxWorth(c.Reward)
	if c.End != "" {
		v += 3
	}
	return min(5, max(unit["card"], 1.2+0.5*v))
}

func (g *Game) worth(p int) float64 {
	scale := 1.0
	if g.Round == lastRound {
		scale = 0.6
		if g.P[p].Passed {
			scale = 0
		}
	}
	return g.worthWith(p, scale)
}

// worthWith adds up a position; scale is what unspent things count for.
func (g *Game) worthWith(p int, scale float64) float64 {
	me := &g.P[p]
	rounds := float64(lastRound - g.Round)
	v := float64(me.Score)

	few := func(n, full int) float64 { // the more there is, the less one more helps
		return float64(min(n, full)) + 0.7*float64(max(0, n-full))
	}
	res := unit["cr"]*few(me.Cr, 5) + unit["en"]*few(me.En, 5) + unit["pub"]*float64(me.Pub) + unit["tok"]*few(me.Tok, 2) +
		unit["data"]*float64(me.Data) + unit["exo"]*float64(me.Exo) + 1.9*float64(me.Top)
	for i, c := range me.Hand {
		w := cardWorths[c]
		if i >= 6 {
			w *= 0.6
		}
		res += w
	}
	for c, low := range me.Low {
		if me.Slots[c] >= 0 && !low {
			res += 0.4
		}
	}
	v += scale * res

	for k, n := range me.Income {
		v += rounds * unit[k] * float64(n)
	}
	for t, has := range me.Techs {
		if has {
			v += 0.8 + (1.3+0.1*float64(t%4))*(rounds+scale)
		}
	}
	for i, s := range me.Gold {
		pts := 2.0
		if s >= 0 {
			pts = float64(goldTiles[i][g.GoldSide[i]].Pts[s])
		} else {
			pts *= 0.4
		}
		v += pts * float64(g.goldUnits(p, i))
	}
	for _, at := range goldSteps[me.GoldHit:] {
		if me.Score >= at {
			v += 8
		}
	}
	for _, c := range me.Ends {
		v += float64(g.endCard(p, c)) + 1.5*rounds
	}
	for _, m := range me.Missions {
		c := &deckCards[m.Card]
		for i, x := range c.Circles {
			if m.Done>>i&1 == 0 {
				v += 0.45 * fxWorth(x.fx) * min(1, 0.4+0.3*rounds)
			}
		}
		if c.Cond != "" {
			if g.holds(p, c.Cond, m.Card) {
				v += fxWorth(c.Reward)
			} else {
				v += 0.4 * fxWorth(c.Reward) * min(1, 0.4+0.3*rounds)
			}
		}
	}
	v += 3 * float64(len(me.Messages))
	v += scale * g.probeWorth(p)
	v += scale * g.signalWorth(p)
	v += float64(g.glyphPoints(p)) + 0.5*float64(g.count(p, "glyphset", -1))
	for _, x := range me.ExertDown {
		c := parseCond(exertians[x].Cond)
		v += float64(exertians[x].Points) * min(1, float64(g.countFor(p, c.spec, exert))/float64(c.n)) * 0.8
	}
	v -= 0.6 * float64(g.danger(p))
	return v
}

// probeWorth looks at where probes and capsules could still get to.
func (g *Game) probeWorth(p int) float64 {
	me := &g.P[p]
	v := 0.0
	var where [planetCount]cell
	var there [planetCount]bool
	for pl := range planets {
		where[pl], there[pl] = g.whereIs(pl)
	}
	rounds := float64(lastRound - g.Round)
	for _, at := range me.Probes {
		best := 0.0
		for pl := range planets {
			if pl == earth || !there[pl] {
				continue
			}
			land := fxWorth(planets[pl].Land)
			if n := g.FirstL[pl]; n < len(planets[pl].FirstData) {
				land += unit["data"] * float64(planets[pl].FirstData[n])
			}
			cost := g.landCost(p, pl)
			if me.has(techMoon) {
				for m := range moons {
					if moons[m].Planet == pl && g.Moons[m] == nobody {
						land = max(land, fxWorth(moons[m].Fx))
					}
				}
			}
			orbit := fxWorth(planets[pl].Orbit) + (rounds-3)*1.5
			if !g.FirstO[pl] {
				orbit += 3
			}
			far := distance(at, where[pl])
			if c, _ := g.top(at.R, at.S); c == 'a' && !me.has(techRocks) {
				far++
			}
			goal := max(land-2*float64(cost), orbit-unit["cr"]-unit["en"])
			if me.En < far+1 {
				goal *= 0.75 // not this round
			}
			best = max(best, 0.9*goal-2.1*float64(far))
		}
		v += best
	}
	for _, c := range me.Caps {
		v += max(1, 11-2.1*float64(distance(c.At, where[earth])))
	}
	return v
}

// signalWorth is the hope of winning stars.
func (g *Game) signalWorth(p int) float64 {
	v := 0.0
	for s := range g.Star {
		marks := g.Star[s].Marks
		if len(marks) == 0 {
			continue
		}
		mine, most := 0, 0
		by := map[int]int{}
		for _, m := range marks {
			by[m]++
		}
		for who, n := range by {
			if who == p {
				mine = n
			} else {
				most = max(most, n)
			}
		}
		if mine == 0 {
			continue
		}
		prize := fxWorth(stars[s].First)
		if len(g.Star[s].Wins) > 0 {
			prize = fxWorth(stars[s].Again)
		}
		full := float64(len(marks)) / float64(stars[s].Size)
		lead := float64(mine) / float64(mine+most)
		v += 1.1 + prize*lead*full*0.8
	}
	return v
}
