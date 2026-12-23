package seti

import (
	"cmp"
	"encoding/json"
	mrand "math/rand"
	"slices"
	"strings"
	"sync"
	"time"

	"webboardgames/internal/game"
)

// Bots try every option on a copy of the game, answer the questions it raises
// and keep the one that leaves them best off. The hard bot plays on for a few
// turns from the best ones before it decides. Hidden things are shuffled in the
// copy first, so a trial cannot look at them.

const (
	easyTrials = 300 // copies for one decision
	hardTrials = 8000
	tipTrials  = 500
	hardWide   = 5                      // options the hard bot plays on from
	hardTurns  = 2                      // turns it plays on
	hardMixes  = 4                      // times the hidden things are mixed for it
	mixTime    = 250 * time.Millisecond // no new mix after this, for slow servers
	maxAnswers = 12                     // questions answered in one trial
	easyNoise  = 5.0
)

// trialCopy is a copy with everything the player cannot see mixed up.
func (g *Game) trialCopy(p int, rng *mrand.Rand) *Game {
	c := g.clone(rng)
	mix := func(xs []int) []int {
		xs = slices.Clone(xs)
		c.shuffle(xs)
		return xs
	}
	c.Deck = mix(c.Deck)
	var used []int
	for i := range c.Aliens {
		c.Aliens[i].Deck = mix(c.Aliens[i].Deck)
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
	c.ExertDeck = mix(c.ExertDeck)
	return c
}

// brain weighs options for one player.
type brain struct {
	g      *Game
	p      int
	rng    *mrand.Rand
	trials int
	deep   bool // answer the questions of a trial with care
	w      *weights
	wide   int // options looked at further
	turns  int // turns played on for each
	mixes  int // how often the hidden things are mixed
}

// options lists what the player can do, answers first.
func (b *brain) options(g *Game) (list []opt, answer bool) {
	q, free := g.choices(b.p)
	if q != nil {
		return q.Opts, true
	}
	return free, false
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
			t.resolve(b.p, o.ID, true)
			if v := t.worth(b.p, b.w); id == "" || v > best {
				best, id = v, o.ID
			}
		}
		if id == "" {
			id = q.Opts[0].ID
		}
		c.resolve(b.p, id, true)
	}
}

// try is an option with what it leads to.
type try struct {
	id string
	v  float64
	g  *Game // the copy after it, nil if nothing was tried
}

// rate tries the options of a position whose hidden things are already mixed.
func (b *brain) rate(base *Game, list []opt, answer bool) []try {
	now := base.worth(b.p, b.w)
	out := make([]try, 0, len(list))
	for _, o := range list {
		t := try{id: o.ID, v: now}
		switch o.ID {
		case "end":
			t.v += 0.05 // do not fiddle for nothing
		case "pass":
			t.v += b.w.Pass
			if base.Round == lastRound {
				t.v = base.worthWith(b.p, 0, b.w)
			}
		default:
			if b.trials <= 0 && len(out) > 0 {
				continue
			}
			b.trials--
			c := base.clone(b.rng)
			c.resolve(b.p, o.ID, answer)
			b.settleTrial(c)
			t.v, t.g = c.worth(b.p, b.w), c
		}
		out = append(out, t)
	}
	return out
}

func (b *brain) best(noise float64) (string, bool) {
	list, answer := b.options(b.g)
	if len(list) == 0 {
		return "", false
	}
	base := b.g.trialCopy(b.p, b.rng)
	tries := b.rate(base, list, answer)
	if len(tries) == 0 {
		return "", false
	}
	if noise > 0 {
		for i := range tries {
			if !small(tries[i].id) {
				tries[i].v += b.rng.Float64() * noise
			}
		}
	}
	slices.SortStableFunc(tries, func(x, y try) int { return cmp.Compare(y.v, x.v) })
	if b.turns > 0 && b.g.Phase == PhasePlay && len(tries) > 1 {
		tries = tries[:min(len(tries), b.wide)]
		had, began := b.trials, time.Now()
		for i := range tries {
			tries[i].v = b.playOn(base, tries[i])
		}
		cost := had - b.trials
		// Luck plays a part, so the hidden things are mixed anew and it all
		// happens again.
		for n := 1; n < b.mixes && b.trials > cost*5/4 && time.Since(began) < mixTime; n++ {
			base = b.g.trialCopy(b.p, b.rng)
			for i := range tries {
				again := b.rate(base, []opt{{ID: tries[i].id}}, answer)
				tries[i].v += (b.playOn(base, again[0]) - tries[i].v) / float64(n+1)
			}
		}
		slices.SortStableFunc(tries, func(x, y try) int { return cmp.Compare(y.v, x.v) })
	}
	return tries[0].id, true
}

// playOn goes on from a tried option to the end of the turn and through some
// more turns of the player, the others sitting still, and tells the worth then.
func (b *brain) playOn(base *Game, t try) float64 {
	for left := b.turns; ; {
		if t.id == "pass" {
			return t.v
		}
		c := t.g
		if t.id == "end" {
			c = base.clone(b.rng)
			c.resolve(b.p, "end", false)
		}
		if c == nil {
			return t.v
		}
		if c.T.Ending > 0 {
			if left--; left < 0 || c.P[b.p].Passed || !b.nextOwn(c) {
				return c.worth(b.p, b.w)
			}
		}
		if b.trials <= 0 {
			return c.worth(b.p, b.w)
		}
		list, answer := b.options(c)
		tries := b.rate(c, list, answer)
		if len(tries) == 0 {
			return c.worth(b.p, b.w)
		}
		base, t = c, slices.MaxFunc(tries, func(x, y try) int { return cmp.Compare(x.v, y.v) })
	}
}

// nextOwn wraps the turn up and starts the player's next one.
func (b *brain) nextOwn(c *Game) bool {
	for c.Phase == PhasePlay && c.T.Ending > 0 {
		switch {
		case len(c.Q) == 0:
			c.wrapUp()
		case c.run(0):
		case c.Q[0].P == b.p:
			n := len(c.Q)
			b.settleTrial(c)
			if len(c.Q) >= n {
				return false
			}
		default:
			c.pick(0, c.ask(c.Q[0]).Opts[0].ID)
		}
	}
	c.Cur = b.p
	return c.Phase == PhasePlay && len(c.Q) == 0
}

// small tells free actions, which even an easy bot should not do at random.
func small(id string) bool {
	switch k, _, _ := strings.Cut(id, ":"); k {
	case "end", "mv", "data", "corner", "done", "ex", "buy", "glyph", "prep", "once":
		return true
	}
	return false
}

// botMove is the quick way: every option by its looks alone.
func (g *Game) botMove(p, trials int, noise float64) (game.Action, bool) {
	b := &brain{g: g, p: p, trials: trials}
	return b.move(noise)
}

func (b *brain) move(noise float64) (game.Action, bool) {
	b.rng, b.w = mrand.New(mrand.NewSource(game.NewSeed())), usual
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
	return g.botMove(p, easyTrials, easyNoise)
}

// PrepareBot implements game.BotThinker: the hard bot looks further.
func (g *Game) PrepareBot(playerID string) func() (game.Action, bool) {
	p := g.acts(playerID)
	if p < 0 || !g.P[p].Hard {
		return nil
	}
	c := g.clone(mrand.New(mrand.NewSource(game.NewSeed())))
	return func() (game.Action, bool) {
		b := &brain{g: c, p: p, trials: hardTrials, deep: true, wide: hardWide, turns: hardTurns, mixes: hardMixes}
		return b.move(0)
	}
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
		return g.botMove(p, 100, 0)
	}
	raw, _ := json.Marshal(choice{id})
	return game.Action{Type: "choose", Payload: raw}, true
}

// ---------- worth ----------

// weights is how a bot judges a position, in points.
type weights struct {
	Unit   map[string]float64 // what one of something is worth
	Pass   float64            // the card that comes with passing
	Last   float64            // unspent things in the last round
	Income float64            // each round of income still to come
	Tech   [2]float64         // a tech, and for each round it can still work
	Step   float64            // reaching 25, 50 and 70 points
	Open   float64            // points of a gold tile not taken yet
	End    float64            // room to grow for an end card, each round
	Goal   float64            // a mission still to do, as part of its reward
	Probe  [2]float64         // what a probe could get, and each space it is away
	Signal [2]float64         // being on a star, and its prize
	Card   [2]float64         // a card in hand, and its effect
	Task   [2]float64         // solo: a finished objective, and a task of one

	fx    sync.Map // worth of effect texts, of which there are few
	cards []float64
}

// usual was found by letting bots play each other and the rival, some 26,000 games.
var usual = &weights{
	Unit: map[string]float64{
		"vp": 1, "cr": 2.6, "en": 2.57, "pub": 1.41, "data": 1.03, "card": 1.92, "pick": 3.15, "tok": 1.91, "exo": 2.5,
		"move": 1.42, "acard": 2.68, "trace": 6.58, "tech": 4.88, "launch": 4.31, "scan": 5.49, "orbit": 9, "land": 7.48, "ol": 7.48,
		"income": 6.38, "self": 6.38, "sig": 2.12, "gl": 1.6, "org": 3, "minor": 2, "major": 7, "sample": 6, "look": 4,
		"probesigs": 5, "sling": 1, "sail": 2, "daily": 2, "rowall": 5, "rowcorners": 4, "payad": 2, "triple": 3,
		"top": 1.28,
	},
	Pass: 1.15, Last: 0.49, Income: 1.46, Tech: [2]float64{0.87, 1.29}, Step: 5.96, Open: 0.96, End: 1.84, Goal: 0.43,
	Probe: [2]float64{0.98, 2.59}, Signal: [2]float64{0.95, 0.72}, Card: [2]float64{0.99, 0.34}, Task: [2]float64{4.81, 1.14},
}

func (w *weights) fxWorth(fx string) float64 {
	if v, ok := w.fx.Load(fx); ok {
		return v.(float64)
	}
	v := w.effsWorth(parseFx(fx))
	w.fx.Store(fx, v)
	return v
}

func (w *weights) effsWorth(es []eff) float64 {
	v := 0.0
	for _, e := range es {
		switch {
		case e.K == "either":
			best := 0.0
			for _, a := range strings.Split(e.Sub, "/") {
				best = max(best, w.effsWorth(subFx(a)))
			}
			v += best
		case e.Sub != "":
			v += 0.6 * w.effsWorth(subFx(e.Sub))
		default:
			v += w.Unit[e.K] * float64(e.N)
		}
	}
	return v
}

// rateCards runs once the tables are read.
func (w *weights) rateCards() {
	w.cards = nil
	for i := range deckCards {
		w.cards = append(w.cards, w.guessCard(&deckCards[i]))
	}
}

// guessCard is what holding a card is good for.
func (w *weights) guessCard(c *card) float64 {
	v := w.fxWorth(c.Fx) - w.Unit["cr"]*float64(c.Cost)
	for _, x := range c.Circles {
		v += 0.5 * w.fxWorth(x.fx)
	}
	v += 0.5 * w.fxWorth(c.Reward)
	if c.End != "" {
		v += 3
	}
	return min(5, max(w.Unit["card"], w.Card[0]+w.Card[1]*v))
}

func (g *Game) worth(p int, w *weights) float64 {
	scale := 1.0
	if g.Round == lastRound {
		scale = w.Last
		if g.P[p].Passed {
			scale = 0
		}
	}
	return g.worthWith(p, scale, w)
}

// worthWith adds up a position; scale is what unspent things count for.
func (g *Game) worthWith(p int, scale float64, w *weights) float64 {
	unit := w.Unit
	me := &g.P[p]
	rounds := float64(lastRound - g.Round)
	v := float64(me.Score)

	few := func(n, full int) float64 { // the more there is, the less one more helps
		return float64(min(n, full)) + 0.7*float64(max(0, n-full))
	}
	res := unit["cr"]*few(me.Cr, 5) + unit["en"]*few(me.En, 5) + unit["pub"]*float64(me.Pub) + unit["tok"]*few(me.Tok, 2) +
		unit["data"]*float64(me.Data) + unit["exo"]*float64(me.Exo) + unit["top"]*float64(me.Top)
	for i, c := range me.Hand {
		x := w.cards[c]
		if i >= 6 {
			x *= 0.6
		}
		res += x
	}
	for c, low := range me.Low {
		if me.Slots[c] >= 0 && !low {
			res += 0.4
		}
	}
	v += scale * res

	for k, n := range me.Income {
		v += w.Income * rounds * unit[k] * float64(n)
	}
	for _, has := range me.Techs {
		if has {
			v += w.Tech[0] + w.Tech[1]*(rounds+scale)
		}
	}
	for i, s := range me.Gold {
		pts := w.Open
		if s >= 0 {
			pts = float64(goldTiles[i][g.GoldSide[i]].Pts[s])
		}
		v += pts * float64(g.goldUnits(p, i))
	}
	for _, at := range goldSteps[me.GoldHit:] {
		if me.Score >= at {
			v += w.Step
		}
	}
	for _, c := range me.Ends {
		v += float64(g.endCard(p, c)) + w.End*rounds
	}
	for _, m := range me.Missions {
		c := &deckCards[m.Card]
		for i, x := range c.Circles {
			if m.Done>>i&1 == 0 {
				v += w.Goal * w.fxWorth(x.fx) * min(1, 0.4+0.3*rounds)
			}
		}
		if c.Cond != "" {
			if g.holds(p, c.Cond, m.Card) {
				v += w.fxWorth(c.Reward)
			} else {
				v += w.Goal * w.fxWorth(c.Reward) * min(1, 0.4+0.3*rounds)
			}
		}
	}
	v += 3 * float64(len(me.Messages))
	v += scale * g.probeWorth(p, w)
	v += scale * g.signalWorth(p, w)
	v += float64(g.glyphPoints(p)) + 0.5*float64(g.count(p, "glyphset", -1))
	for _, x := range me.ExertDown {
		c := parseCond(exertians[x].Cond)
		v += float64(exertians[x].Points) * min(1, float64(g.countFor(p, c.spec, exert))/float64(c.n)) * 0.8
	}
	v -= 0.6 * float64(g.danger(p))
	if g.Rival != nil {
		v += g.taskWorth(w)
	}
	return v
}

// taskWorth: an objective left open makes the rival stronger.
func (g *Game) taskWorth(w *weights) float64 {
	r := g.Rival
	left, v := len(r.Stack), 0.0
	for i := range r.Open {
		o := &r.Open[i]
		all := len(o.Done)
		n := o.left()
		if n == 0 {
			v += w.Task[0]
			continue
		}
		if objectives[o.ID].Level < 4 {
			left++
		}
		v += w.Task[1] * float64(all-n)
	}
	return v + w.Task[0]*float64(r.Done) - leftPoints*float64(left)
}

// probeWorth looks at where probes and capsules could still get to.
func (g *Game) probeWorth(p int, w *weights) float64 {
	unit := w.Unit
	me := &g.P[p]
	v := 0.0
	var where [planetCount]cell
	var there [planetCount]bool
	if len(me.Probes)+len(me.Caps) == 0 {
		return 0
	}
	for r := range rings {
		for s := range sectors {
			if pl := g.planetAt(r, s); pl >= 0 && !there[pl] {
				where[pl], there[pl] = cell{r, s}, true
			}
		}
	}
	rounds := float64(lastRound - g.Round)
	for _, at := range me.Probes {
		best := 0.0
		for pl := range planets {
			if pl == earth || !there[pl] {
				continue
			}
			land := w.fxWorth(planets[pl].Land)
			if n := g.FirstL[pl]; n < len(planets[pl].FirstData) {
				land += unit["data"] * float64(planets[pl].FirstData[n])
			}
			cost := g.landCost(p, pl)
			if me.has(techMoon) {
				for m := range moons {
					if moons[m].Planet == pl && g.Moons[m] == nobody {
						land = max(land, w.fxWorth(moons[m].Fx))
					}
				}
			}
			orbit := w.fxWorth(planets[pl].Orbit) + (rounds-3)*1.5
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
			best = max(best, w.Probe[0]*goal-w.Probe[1]*float64(far))
		}
		v += best
	}
	for _, c := range me.Caps {
		v += max(1, 11-w.Probe[1]*float64(distance(c.At, where[earth])))
	}
	return v
}

// signalWorth is the hope of winning stars.
func (g *Game) signalWorth(p int, w *weights) float64 {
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
		prize := w.fxWorth(stars[s].First)
		if len(g.Star[s].Wins) > 0 {
			prize = w.fxWorth(stars[s].Again)
		}
		full := float64(len(marks)) / float64(stars[s].Size)
		lead := float64(mine) / float64(mine+most)
		v += w.Signal[0] + prize*lead*full*w.Signal[1]
	}
	return v
}
