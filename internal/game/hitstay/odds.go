package hitstay

import (
	"math"
	"slices"
)

// Odds without simulation. A hand is its gap to the limit and its number of
// cards; what a player will do next is a table of habits, and with it the
// distribution of where every hand ends can be computed exactly. Cards still to
// come are drawn from what the viewer has not seen, as if each were put back.

const (
	maxCards = 16 // more never happens: ahead caps the extra ones
	maxGap   = 24 // limit 12 with a hand of -7 is 19
	minGap   = -40
	ranks    = 1 + (maxGap+1)*maxCards
	ahead    = 7 // extra cards looked at
)

// pool is how many cards of each value, -1 to 7, are unseen; index value+1.
type pool struct {
	n   [9]float64
	all float64
}

func (q *pool) add(v int, k float64) { q.n[v+1] += k; q.all += k }

func fullPool() (q pool) {
	for v, k := range deckOf {
		q.add(v, float64(k))
	}
	return q
}

// hits is how readily a usual player takes another card at this gap.
func hits(gap int) float64 {
	switch {
	case gap > 6:
		return 0.97
	case gap >= 0:
		return [...]float64{0.01, 0.08, 0.15, 0.35, 0.6, 0.85, 0.95}[gap]
	case gap == -1:
		return 0.65
	case gap == -2:
		return 0.5
	}
	return 0.3
}

// strength is how good a hand feels to its owner, 0–1.
func strength(gap int, more bool) float64 {
	if more {
		switch {
		case gap > 6:
			return 0.35
		case gap >= 0:
			return [...]float64{0.95, 0.72, 0.58, 0.46, 0.42, 0.42, 0.4}[gap]
		case gap >= -2:
			return [...]float64{0.3, 0.2}[-gap-1]
		}
		return 0.08
	}
	switch {
	case gap > 5:
		return 0.06
	case gap >= 0:
		return [...]float64{0.96, 0.68, 0.46, 0.3, 0.18, 0.1}[gap]
	}
	return 0.03
}

// state is a hand: gap and cards. Gaps below minGap do not matter any more.
type state struct{ gap, cards int }

func rankState(s state) int {
	if s.gap < 0 {
		return 0
	}
	return 1 + (maxGap-min(s.gap, maxGap))*maxCards + min(s.cards, maxCards-1)
}

// spread is a distribution over ranks; gone is the chance of having folded.
type spread struct {
	p    []float64
	gone float64
}

// ends plays hands on by habit for up to steps cards and adds where they stop.
func ends(out []float64, at map[state]float64, q *pool, steps int) {
	for k := 0; len(at) > 0; k++ {
		next := map[state]float64{}
		for s, w := range at {
			h := hits(s.gap)
			if k >= steps || w < 1e-6 {
				h = 0
			}
			out[rankState(s)] += w * (1 - h)
			if h == 0 {
				continue
			}
			for v := -1; v <= 7; v++ {
				if c := q.n[v+1]; c > 0 {
					next[state{max(s.gap-v, minGap), s.cards + 1}] += w * h * c / q.all
				}
			}
		}
		at = next
	}
}

// rival is what is known about an opponent.
type rival struct {
	up     []int // the card turned up, then the hits in order
	stayed bool
	press  float64 // how hard they raised before the extra cards
	press2 float64 // and after them
	owes   int
}

// hidden lists the states a rival may be in, weighted. With read their moves so
// far count: who stays has something, and so has who raises.
func (r rival) hidden(limit int, q *pool, read bool) map[state]float64 {
	at := map[state]float64{}
	all := 0.0
	for a := -1; a <= 7; a++ {
		for b := a; b <= 7; b++ {
			w := q.n[a+1] * q.n[b+1]
			if a == b {
				w = q.n[a+1] * (q.n[a+1] - 1) / 2
			}
			if w <= 0 {
				continue
			}
			gap := limit - a - b - r.up[0]
			if read {
				if r.press > 0 {
					w *= math.Pow(0.18+strength(gap, true), 2.5*min(r.press, 1.5))
				}
				for _, v := range r.up[1:] {
					w *= 0.05 + hits(gap)
					gap -= v
				}
				if r.stayed {
					w *= 1.05 - hits(gap)
				}
				if r.press2 > 0 {
					w *= math.Pow(0.15+strength(gap, false), 2.8*min(r.press2, 1.5))
				}
			} else {
				for _, v := range r.up[1:] {
					gap -= v
				}
			}
			at[state{gap, handSize - 1 + len(r.up)}] += w
			all += w
		}
	}
	for s := range at {
		at[s] /= all
	}
	return at
}

// field is what a player to move knows, copied out of the game.
type field struct {
	limit  int
	phase  string
	mine   state
	stayed bool
	pool   pool
	rivals []rival
	pot    int
	bet    int // mine in this betting round
	high   int
	cap    int
	deck   int
	first  bool // nobody has bet yet
}

func (g *Game) field(s int) *field {
	me := g.players[s]
	f := &field{limit: g.limit, phase: g.phase, mine: state{g.limit - sum(me.Cards), len(me.Cards)}, stayed: me.Stayed, pool: fullPool(),
		pot: g.pot, bet: me.Bet, high: g.high(), cap: g.cap(), deck: len(g.deck)}
	f.first = f.high == 0
	for _, c := range me.Cards {
		f.pool.add(c, -1)
	}
	for i, p := range g.players {
		if i == s || p.Out || p.Open < 0 {
			continue
		}
		up := append([]int{p.Cards[p.Open]}, p.Cards[handSize:]...)
		for _, c := range up {
			f.pool.add(c, -1)
		}
		if p.live() {
			f.rivals = append(f.rivals, rival{up: up, stayed: p.Stayed, press: p.Press, press2: p.Press2, owes: f.high - p.Bet})
		}
	}
	return f
}

// more reports whether cards are still to come.
func (f *field) more() bool { return f.phase == PhaseBet1 || f.phase == PhaseDraw }

func (f *field) steps() int { return min(ahead, f.deck/(len(f.rivals)+1)) }

// spreads is where every rival will end. calls, if not nil, is the chance that
// a rival in this state does not fold.
func (f *field) spreads(read bool, calls func(gap int) float64) []spread {
	out := make([]spread, len(f.rivals))
	for i, r := range f.rivals {
		at := r.hidden(f.limit, &f.pool, read)
		sp := spread{p: make([]float64, ranks)}
		if calls != nil {
			for s, w := range at {
				c := calls(s.gap)
				at[s] = w * c
				sp.gone += w * (1 - c)
			}
		}
		if f.more() && !r.stayed {
			ends(sp.p, at, &f.pool, f.steps())
		} else {
			for s, w := range at {
				sp.p[rankState(s)] += w
			}
		}
		out[i] = sp
	}
	return out
}

// shares gives the part of the pot every rank gets on average.
func shares(rivals []spread) []float64 {
	n := len(rivals)
	below := make([]float64, n)
	for i, r := range rivals {
		below[i] = r.gone
	}
	out := make([]float64, ranks)
	for r := range out {
		ties := make([]float64, 1, n+1) // chance of k equal hands and no better one
		ties[0] = 1
		for i := range rivals {
			eq := rivals[i].p[r]
			ties = append(ties, 0)
			for k := len(ties) - 1; k >= 0; k-- {
				ties[k] *= below[i]
				if k > 0 {
					ties[k] += ties[k-1] * eq
				}
			}
			below[i] += eq
		}
		for k, p := range ties {
			out[r] += p / float64(k+1)
		}
	}
	return out
}

// value is the share of the pot a hand gets that is played on as well as
// possible, and what the two choices are worth.
func (f *field) value(sh []float64, s state) (best, stay, hit float64) {
	stay = sh[rankState(s)]
	if f.stayed || !f.more() || f.deck == 0 {
		return stay, stay, 0
	}
	type key struct {
		s state
		k int
	}
	memo := map[key]float64{}
	var v func(s state, k int) float64
	next := func(s state, k int) (t float64) {
		for c := -1; c <= 7; c++ {
			if n := f.pool.n[c+1]; n > 0 {
				t += n / f.pool.all * v(state{max(s.gap-c, minGap), s.cards + 1}, k-1)
			}
		}
		return t
	}
	v = func(s state, k int) float64 {
		x := sh[rankState(s)]
		if k == 0 || s.gap < -k {
			return x
		}
		at := key{s, k}
		if y, ok := memo[at]; ok {
			return y
		}
		x = max(x, next(s, k))
		memo[at] = x
		return x
	}
	hit = next(s, max(1, f.steps()))
	return max(stay, hit), stay, hit
}

const (
	// Bets are judged as if they were made of dearer chips: more betting comes,
	// and chips lost early are missed later. Tuned by TestCompareBots.
	callTax  = 0.3
	raiseTax = 0.5
	loose    = 0.24 // how much readier to call people are than they should be
)

// plan is one way to answer a bet.
type plan struct {
	to int // 0 = fold
	ev float64
}

// plans judges folding, calling and a few raises, in chips.
func (f *field) plans(read bool) []plan {
	list := []plan{{0, 0}}
	base := shares(f.spreads(read, nil))
	eq, _, _ := f.value(base, f.mine)
	to := max(f.high, 1)
	cost := float64(to - f.bet)
	pot := float64(f.pot) + cost
	for _, r := range f.rivals { // those behind me mostly pay as well
		pot += 0.8 * float64(max(0, r.owes))
	}
	list = append(list, plan{to, eq*pot - cost*(1+callTax)})
	var sizes []int
	for _, part := range []float64{0.35, 0.7, 1.1, 99} {
		x := to + max(1, int(math.Round(min(part*float64(f.pot+to-f.bet), 1000))))
		if x = min(x, f.cap); x > to && !slices.Contains(sizes, x) {
			sizes = append(sizes, x)
		}
	}
	for _, x := range sizes {
		add := float64(x - f.high)
		need := add / (float64(f.pot) + float64(x-f.bet) + add)
		calls := func(gap int) float64 {
			s := math.Pow(strength(gap, f.more()), 0.75+0.25*float64(len(f.rivals)))
			return 1 / (1 + math.Exp(-9*(s-need+loose)))
		}
		sps := f.spreads(read, calls)
		e, _, _ := f.value(shares(sps), f.mine)
		pot, all := float64(f.pot+x-f.bet), 1.0
		for i, r := range f.rivals {
			pot += (1 - sps[i].gone) * float64(x-f.high+r.owes)
			all *= sps[i].gone
		}
		// When everybody folds the pot is small, when they call it is large.
		ev := all*float64(f.pot) + max(0, e-all)*(pot-all*float64(f.pot+x-f.bet))/(1-all+1e-9) - (1-all)*float64(x-f.bet) - raiseTax*float64(x-f.bet)
		list = append(list, plan{x, ev})
	}
	return list
}
