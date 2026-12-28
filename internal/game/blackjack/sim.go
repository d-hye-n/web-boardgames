package blackjack

import (
	mrand "math/rand"
	"math/rand/v2"
	"slices"
	"sync"
)

// Rounds played out at random, for what expected value alone does not answer:
// how much to bet to come first, and how to play the last hand.

type simHand struct {
	cards   int
	t       int
	soft    bool
	pair    int // value index while it is a pair, else -1
	bet     int
	split   bool
	done    bool
	natural bool
	gaveUp  bool
}

func (h *simHand) take(v int) {
	h.pair = -1
	if h.cards == 1 && (h.t == v+1 || v == 0 && h.t == 11) {
		h.pair = v
	}
	h.t, h.soft = add(h.t, h.soft, v)
	h.cards++
	h.done = h.done || h.t >= 21
	h.natural = h.cards == 2 && h.t == 21 && !h.split
}

type simPlayer struct {
	hands []simHand
	chips int // not on the table
}

type simShoe struct {
	left counts
	n    int
	rng  *rand.Rand
}

func (s *simShoe) draw() int {
	if s.n == 0 {
		s.left = freshShoe(1)
		s.n = 52
	}
	r := s.rng.IntN(s.n)
	for v, k := range s.left {
		if r < k {
			s.remove(v)
			return v
		}
		r -= k
	}
	panic("blackjack: shoe count is off")
}

func (s *simShoe) remove(v int) {
	s.left[v]--
	s.n--
}

// hole draws the dealer's hidden card, knowing it makes no blackjack.
func (s *simShoe) hole(up int) int {
	bad := -1
	switch up {
	case 0:
		bad = 9
	case 9:
		bad = 0
	}
	if bad < 0 || s.left[bad] == s.n {
		return s.draw()
	}
	for {
		v := s.draw()
		if v != bad {
			return v
		}
		s.left[v]++
		s.n++
	}
}

// do makes one move with hand i.
func (p *simPlayer) do(s *simShoe, i int, move string) {
	h := &p.hands[i]
	switch move {
	case "stand":
		h.done = true
	case "hit":
		h.take(s.draw())
	case "double":
		p.chips -= h.bet
		h.bet *= 2
		h.done = true
		h.take(s.draw())
	case "surrender":
		h.done, h.gaveUp = true, true
	case "split":
		p.chips -= h.bet
		one := simHand{bet: h.bet, split: true}
		one.take(h.pair)
		one.done = one.t == 11 // aces get one card each
		two := one
		one.take(s.draw())
		two.take(s.draw())
		p.hands[i] = one
		p.hands = append(p.hands, two)
	}
}

// finish plays what is left of a player's hands by the chart.
func (p *simPlayer) finish(s *simShoe, c *chart, up int) {
	for i := 0; i < len(p.hands); i++ {
		for !p.hands[i].done {
			h := &p.hands[i]
			o := can{}
			if h.cards == 2 {
				rich := p.chips >= h.bet
				o = can{Double: rich, Split: rich && h.pair >= 0 && len(p.hands) < maxHands, Surrender: c.Surrender && !h.split}
			}
			p.do(s, i, c.move(up, h.t, h.soft, h.pair, o))
		}
	}
}

// dealer finishes the dealer's hand against everything on the table.
func (s *simShoe) dealer(r rules, up, hole int, ps []simPlayer) int {
	var f field
	any := false
	for i := range ps {
		for _, h := range ps[i].hands {
			if h.t <= 21 && !h.gaveUp && !h.natural {
				f[h.t] += float64(h.bet)
				any = true
			}
		}
	}
	t, soft := add(0, false, up)
	t, soft = add(t, soft, hole)
	if !any {
		return t
	}
	var hit [2][22]bool
	if r.Free {
		var p [10]float64
		for v, k := range s.left {
			p[v] = float64(k) / float64(max(s.n, 1))
		}
		take := f.take()
		hit = r.draws(&p, &take)
	}
	for t < 21 {
		if r.Free {
			if a, b := at(t, soft); !hit[a][b] {
				break
			}
		} else if t > 17 || t == 17 && !(soft && r.H17) {
			break
		}
		t, soft = add(t, soft, s.draw())
	}
	return t
}

// back is what a hand returns against a dealer without a blackjack.
func (h *simHand) back(r rules, dealer int) int {
	switch {
	case h.gaveUp:
		return h.bet / 2
	case h.t > 21:
		return 0
	case h.natural:
		return r.natural(h.bet)
	case dealer > 21 || h.t > dealer:
		return 2 * h.bet
	case h.t == dealer:
		return h.bet
	}
	return 0
}

// library holds rounds played beforehand by basic strategy: what each of seven
// seats won, in halves of the bet. The seats of a round share the dealer, so
// their luck goes together the way it does at a table.
type library struct {
	chart  *chart
	fresh  float64 // the edge these rounds were played at
	rounds [][MaxPlayers]int8
}

const libraryRounds = 4096

var (
	libMu sync.Mutex
	libs  = map[rules]*library{}
)

func libraryFor(r rules) *library {
	libMu.Lock()
	defer libMu.Unlock()
	if l := libs[r]; l != nil {
		return l
	}
	l := &library{chart: chartFor(r), fresh: r.edge(freshShoe(r.Decks))}
	rng := rand.New(rand.NewPCG(1, 1))
	ps := make([]simPlayer, MaxPlayers)
	for range libraryRounds {
		s := &simShoe{left: freshShoe(max(r.Decks, 2)), rng: rng}
		s.n = s.left.total()
		up, hole := s.draw(), s.draw()
		bj := up == 0 && hole == 9 || up == 9 && hole == 0
		for i := range ps {
			ps[i] = simPlayer{hands: append(ps[i].hands[:0], simHand{bet: 2}), chips: 1000}
			ps[i].hands[0].take(s.draw())
			ps[i].hands[0].take(s.draw())
			if !bj {
				ps[i].finish(s, l.chart, up)
			}
		}
		var row [MaxPlayers]int8
		d := 21
		if !bj {
			d = s.dealer(r, up, hole, ps)
		}
		for i := range ps {
			for _, h := range ps[i].hands {
				switch {
				case bj && h.natural:
				case bj:
					row[i] -= 2
				default:
					row[i] += int8(h.back(r, d) - h.bet)
				}
			}
		}
		l.rounds = append(l.rounds, row)
	}
	libs[r] = l
	return l
}

// racer is one seat's standing between two hands.
type racer struct {
	chips    int
	borrowed bool
	out      bool
}

func (r racer) score() int {
	if r.borrowed {
		return r.chips - Loan
	}
	return r.chips
}

func (r racer) max(last bool) int {
	m := r.chips
	if !last {
		m = min(m, MaxBet)
	}
	return m / BetStep * BetStep
}

func clampBet(b, most int) int {
	return max(MinBet, min(most, (b+BetStep-1)/BetStep*BetStep))
}

// won is how much of the match a seat won: the shared first place, and a little
// for everyone it left behind.
func won(rs []racer, me int) float64 {
	mine, over, level := rs[me].score(), 0, 1
	for i, r := range rs {
		if i == me {
			continue
		}
		if s := r.score(); s > mine {
			over++
		} else if s == mine {
			level++
		}
	}
	x := 0.03 * float64(len(rs)-1-over)
	if over == 0 {
		x += 1 / float64(level)
	}
	return x
}

// usualBet is how the simulation lets a seat bet: like a sensible player who
// watches the others' chips, with some randomness.
func usualBet(rng *rand.Rand, rs []racer, i, left int) int {
	best := -1 << 30
	for j, r := range rs {
		if j != i {
			best = max(best, r.score())
		}
	}
	last := left == 1
	most := rs[i].max(last)
	gap := best - rs[i].score() // > 0 when behind
	x := rng.Float64()
	switch {
	case last && gap >= 0:
		if x < 0.65 {
			return most
		}
		return clampBet(gap+BetStep+rng.IntN(20)*BetStep, most)
	case last:
		if x < 0.5 || gap < -best { // nobody can get past
			return clampBet(MinBet, most)
		}
		return clampBet(best+gap+BetStep, most) // what doubling up would take
	case left <= 3 && gap > 0:
		return clampBet(gap/left+rng.IntN(20)*BetStep, most)
	}
	return clampBet(MinBet+rng.IntN(16)*BetStep, most)
}

func settleRacer(r *racer, bet int, half int8, last bool) {
	net := bet * int(half) / 2
	if (half >= 4 || half <= -4) && bet*2 > r.chips { // no chips to double with
		net = bet
		if half < 0 {
			net = -bet
		}
	}
	r.chips = max(0, r.chips+net)
	if r.chips < MinBet && !last {
		if r.borrowed {
			r.out = true
		} else {
			r.borrowed = true
			r.chips += Loan
		}
	}
}

// raceBet picks the bet that wins the match most often. left counts this hand,
// edge is what the cards left are worth now.
func (l *library) raceBet(rng *mrand.Rand, rs []racer, me, left int, edge float64, n int) (int, float64) {
	last := left == 1
	most := rs[me].max(last)
	bets := []int{MinBet, 100, 150, 200, 300, 400, MaxBet, most, most / 2}
	if left <= 2 {
		mine := rs[me].score()
		for i, r := range rs {
			if i != me && !r.out {
				o := r.score()
				// Pass them if they win nothing; stay ahead if they bet it all.
				bets = append(bets, o-mine+BetStep, 2*o-mine+BetStep, mine-o-BetStep)
			}
		}
	}
	for i := range bets {
		bets[i] = clampBet(bets[i], most)
	}
	slices.Sort(bets)
	bets = slices.Compact(bets)
	// The library was played on a full shoe: turning some losses into wins (or
	// the other way round) gives it today's edge.
	shift := (edge - l.fresh) / (2 * 0.48)
	sum := make([]float64, len(bets))
	work := make([]racer, len(rs))
	seed := rng.Uint64()
	pcg := rand.NewPCG(seed, 0) // seeding it again costs nothing, unlike math/rand
	src := rand.New(pcg)
	for k := range n {
		for c, b := range bets {
			pcg.Seed(seed, uint64(k)) // the same luck for every bet
			copy(work, rs)
			for h := left; h > 0; h-- {
				row := &l.rounds[src.IntN(len(l.rounds))]
				off := src.IntN(MaxPlayers)
				flip := src.Float64()
				var stake [MaxPlayers]int
				for i := range work {
					if work[i].out {
						continue
					}
					stake[i] = usualBet(src, work, i, h)
				}
				if h == left {
					stake[me] = b
				}
				for i := range work {
					if work[i].out {
						continue
					}
					half := row[(off+i)%MaxPlayers]
					if h == left {
						if shift > 0 && half < 0 && flip < shift {
							half = 2
						} else if shift < 0 && half > 0 && flip < -shift {
							half = -2
						}
					}
					settleRacer(&work[i], stake[i], half, h == 1)
				}
			}
			sum[c] += won(work, me)
		}
	}
	best := 0
	for c := range bets {
		if sum[c] > sum[best]+1e-9 {
			best = c
		}
	}
	return bets[best], sum[best] / float64(n)
}

// endgame is the table in the middle of the last hand.
type endgame struct {
	rules  rules
	chart  *chart
	unseen counts // the hole card included
	up     int
	ps     []simPlayer
	debt   []int
	order  []int // seats still to act after this one
	me, at int
}

// play picks the move that wins the match most often. Expected value decides
// between moves that are level.
func (e *endgame) play(rng *mrand.Rand, cs []choice, n int) string {
	sum := make([]float64, len(cs))
	seed := rng.Uint64()
	pcg := rand.NewPCG(seed, 0) // seeding it again costs nothing, unlike math/rand
	src := rand.New(pcg)
	ps := make([]simPlayer, len(e.ps))
	rs := make([]racer, len(e.ps))
	for k := range n {
		for c := range cs {
			pcg.Seed(seed, uint64(k))
			s := &simShoe{left: e.unseen, rng: src}
			s.n = s.left.total()
			hole := s.hole(e.up)
			for i := range ps {
				ps[i].hands = append(ps[i].hands[:0], e.ps[i].hands...)
				ps[i].chips = e.ps[i].chips
			}
			ps[e.me].do(s, e.at, cs[c].Act)
			ps[e.me].finish(s, e.chart, e.up)
			for _, i := range e.order {
				ps[i].finish(s, e.chart, e.up)
			}
			d := s.dealer(e.rules, e.up, hole, ps)
			for i := range ps {
				rs[i] = racer{chips: ps[i].chips - e.debt[i]}
				for j := range ps[i].hands {
					rs[i].chips += ps[i].hands[j].back(e.rules, d)
				}
			}
			sum[c] += won(rs, e.me)
		}
	}
	best := 0
	margin := 0.004 * float64(n)
	for c := range cs {
		switch d := sum[c] - sum[best]; {
		case d > margin, d > -margin && cs[c].EV > cs[best].EV:
			best = c
		}
	}
	return cs[best].Act
}

var (
	chartMu sync.Mutex
	charts  = map[rules]*chart{}
)

// chartFor returns basic strategy for these rules.
func chartFor(r rules) *chart {
	chartMu.Lock()
	defer chartMu.Unlock()
	if charts[r] == nil {
		charts[r] = newChart(r)
	}
	return charts[r]
}
