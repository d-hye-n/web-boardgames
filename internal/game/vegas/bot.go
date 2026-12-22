package vegas

import (
	"cmp"
	"encoding/json"
	"math"
	"math/bits"
	mrand "math/rand"
	"slices"
	"time"

	"webboardgames/internal/game"
)

// Hard bots play the rest of the round out many times for every move they
// could make (all players following a quick greedy rule) and keep the move
// with the best average. Easy bots use the greedy rule itself with noise.

// The playouts a hard bot spends per candidate on average. Money kept is a much
// noisier signal than money won, so the beggar rule needs more of them.
var (
	richSims   = 80
	beggarSims = 320
	maxSims    = 2400 // for all candidates of one move together
	quickSims  = 600  // ... when the room has to wait: tips and timeouts
)

// thinkCap is about how long one move may take on a slow server.
const thinkCap = 600 * time.Millisecond

// easyNoise is the random swing (in $10,000) added to an easy bot's values.
const easyNoise = 2.0

// unseenNote is what a note nobody has seen is worth on average.
const unseenNote = 5

// style is what the greedy rule cares about, in $10,000.
type style struct {
	goal  float64 // what a won unit is worth: 1, or -1 when the poorest wins
	cost  float64 // per die spent
	crowd float64 // others' gains, shared among all players
}

var (
	richStyle   = style{goal: 1, cost: 0.4, crowd: 1}
	beggarStyle = style{goal: -1, cost: 0.4, crowd: 1}
)

func (g *Game) style() style {
	if g.opts.Beggar {
		return beggarStyle
	}
	return richStyle
}

// option is a move for the dice on the table.
type option struct {
	Face, To, As int
	Card         string  // the card it takes, if any
	N            int     // CardBack: dice to take back
	Big          bool    // ... and the biggie
	Money        float64 // expected winnings this round, in $10,000
	Value        float64 // what the bot maximises
}

// board is the table for playouts: rainbows count as an average note.
func (g *Game) board() table {
	t := g.table
	for c, notes := range t.notes {
		if slices.Contains(notes, Rainbow) {
			notes = slices.Clone(notes)
			for i, v := range notes {
				if v == Rainbow {
					notes[i] = unseenNote
				}
			}
			slices.SortFunc(notes, func(a, b int) int { return b - a })
			t.notes[c] = notes
		}
	}
	return t
}

// gain rates a change in what casino c pays, for the player to move.
func (t *table) gain(before, after keys, st style) (v float64) {
	for i := 0; i < t.n; i++ {
		d := st.goal * float64(after[i]-before[i])
		if i == t.turn {
			v += d
		} else {
			v -= st.crowd * d / float64(t.n)
		}
	}
	return v
}

// bestKick picks the die on casino c whose loss helps the player most.
func (t *table) bestKick(c int, st style) (best target, ok bool) {
	var buf [2 * (MaxPlayers + 1)]target
	xs := t.targets(c, buf[:0])
	if len(xs) == 0 {
		return best, false
	}
	if len(xs) == 1 {
		return xs[0], true
	}
	before, bestV := t.pay(c), math.Inf(-1)
	for _, x := range xs {
		u := *t
		u.remove(c, x)
		v := u.gain(before, u.pay(c), st)
		if x.Seat == t.turn {
			v += st.cost // the die is not spent
		}
		if v > bestV {
			best, bestV = x, v
		}
	}
	return best, true
}

// play puts a face down and resolves its kickers greedily.
func (t *table) play(r *roll, face, c, as int, st style) {
	for k := t.put(r, face, c, as); k > 0; k-- {
		if x, ok := t.bestKick(c, st); ok {
			t.remove(c, x)
		}
	}
}

// greedy picks the placement that helps most if the round ended now.
func (t *table) greedy(r *roll, opts []option, rng *mrand.Rand, noise float64, st style) (best option, after table) {
	bestV := math.Inf(-1)
	for _, o := range opts {
		u, dice := *t, *r
		u.play(&dice, o.Face, o.To, o.As, st)
		v := noise*rng.Float64() - st.cost*float64(r.count(o.Face)) + u.gain(t.pay(o.To), u.pay(o.To), st)
		if v > bestV {
			best, bestV, after = o, v, u
		}
	}
	return best, after
}

// options appends the plain placements of a roll.
func (t *table) options(r *roll, out []option) []option {
	for f := 1; f <= Faces; f++ {
		if r.count(f) == 0 {
			continue
		}
		out = append(out, option{Face: f, To: f - 1, As: f})
		if t.slotTakes(f) {
			out = append(out, option{Face: f, To: Slot, As: f})
		}
	}
	return out
}

// finish plays the round to its end.
func (t *table) finish(rng *mrand.Rand, st style) {
	var buf [2 * Faces]option
	for t.next() {
		r := t.throw(rng)
		_, *t = t.greedy(&r, t.options(&r, buf[:0]), rng, 1, st)
	}
}

// dice64 is a small random source. Playouts reseed it all the time, which is
// slow with the standard one.
type dice64 uint64

func (d *dice64) Seed(seed int64) { *d = dice64(seed) }
func (d *dice64) Int63() int64    { return int64(d.Uint64() >> 1) }
func (d *dice64) Uint64() uint64 { // splitmix64
	*d += 0x9e3779b97f4a7c15
	z := uint64(*d)
	z = (z ^ z>>30) * 0xbf58476d1ce4e5b9
	z = (z ^ z>>27) * 0x94d049bb133111eb
	return z ^ z>>31
}

// outcome plays the round out once from t, where the seat to move has just
// finished its turn. It returns the seat's winnings and how good that is.
func (g *Game) outcome(t *table, bank *[MaxPlayers]int, rng *mrand.Rand, st style) (money int, value float64) {
	me := g.turn
	t.finish(rng, st)
	var won [MaxPlayers]int
	var hit [richNote + 1]bool
	for c := range t.notes {
		p := t.pay(c)
		for k := range won {
			won[k] += p[k]
		}
		hit[p[me]] = true
	}
	money = won[me]
	for _, v := range g.players[me].Bonus {
		if hit[v] {
			won[me] += bonusWorth
		}
	}
	others, top := 0, math.Inf(-1) // top: the best rival's total
	for k := 0; k < t.n; k++ {
		if k != me {
			others += won[k]
			top = max(top, st.goal*float64(bank[k]+won[k]))
		}
	}
	value = st.goal * (float64(won[me]) - float64(others)/float64(t.n-1))
	if g.round == Rounds { // only winning the game matters now
		value *= 0.02
		if mine := st.goal * float64(bank[me]+won[me]); mine > top {
			value += 10
		} else if mine == top {
			value += 5
		}
	}
	return money, value
}

// compare fills in the options' money and value. after(i, rng) is the table
// once option i is done. The playouts go in rounds: the weaker half drops out
// after each, so the close calls get most of them, and within a round every
// option meets the same dice.
func (g *Game) compare(opts []option, limit int, rng *mrand.Rand, after func(i int, rng *mrand.Rand) table) {
	st := g.style()
	var bank [MaxPlayers]int
	for i, p := range g.players {
		bank[i] = p.money() - p.Blind // what the table can know
	}
	bank[g.turn] = g.players[g.turn].money()

	per := richSims
	if g.opts.Beggar {
		per = beggarSims
	}
	budget := min(per*len(opts), limit)
	rounds := max(1, bits.Len(uint(len(opts)-1)))
	left := make([]int, len(opts))
	sums := make([]option, len(opts))
	for i := range left {
		left[i] = i
	}
	seed, n, start := rng.Uint64(), 0, time.Now()
	var src dice64
	fast := mrand.New(&src)
	for k := 0; k < rounds; k++ {
		// The rounds take about equally long: stop when the next one would not fit.
		if spent := time.Since(start); k > 0 && spent+spent/time.Duration(k) > thinkCap {
			break
		}
		sims := max(1, budget/rounds/len(left))
		for _, i := range left {
			for j := n; j < n+sims; j++ {
				src = dice64(seed + uint64(j)*0xd1342543de82ef95)
				t := after(i, fast)
				money, value := g.outcome(&t, &bank, fast, st)
				sums[i].Money += float64(money)
				sums[i].Value += value
			}
			opts[i].Money = sums[i].Money / float64(n+sims)
			opts[i].Value = sums[i].Value / float64(n+sims)
		}
		n += sims
		slices.SortStableFunc(left, func(a, b int) int { return cmp.Compare(opts[b].Value, opts[a].Value) })
		if len(left) > 2 {
			left = left[:(len(left)+1)/2]
		}
	}
	// Only the finalists were played out equally often.
	for i := range opts {
		if !slices.Contains(left, i) {
			opts[i].Value = math.Inf(-1)
		}
	}
}

// evaluate rates every placement of the dice on the table. With cards, also
// the ways the player's own cards could be used on them.
func (g *Game) evaluate(cards bool, rng *mrand.Rand) []option {
	opts, limit := g.placements(), quickSims
	if cards {
		limit = maxSims
		if g.canReroll() {
			opts = append(opts, option{Card: CardReroll})
		}
		if slices.Contains(g.players[g.turn].Cards, CardDouble) && g.canPlay(g.turn, CardDouble) {
			for _, f := range g.doubles() {
				for c := 0; c < Faces; c++ {
					if c != f-1 {
						opts = append(opts, option{Face: f, To: c, As: c + 1, Card: CardDouble})
					}
				}
			}
		}
	}
	base, st := g.board(), g.style()
	g.compare(opts, limit, rng, func(i int, rng *mrand.Rand) table {
		o, t, r := opts[i], base, g.rolled
		if o.Card == CardReroll {
			var buf [2 * Faces]option
			r = t.throw(rng)
			_, t = t.greedy(&r, t.options(&r, buf[:0]), rng, 0, st)
			return t
		}
		t.play(&r, o.Face, o.To, o.As, st)
		return t
	})
	return opts
}

func bestOf(opts []option) option {
	best := opts[0]
	for _, o := range opts {
		if o.Value > best.Value {
			best = o
		}
	}
	return best
}

// choosePlace picks a placement without using cards.
func (g *Game) choosePlace(hard bool) option {
	if hard {
		return bestOf(g.evaluate(false, g.rng))
	}
	t := g.board()
	o, _ := t.greedy(&g.rolled, g.placements(), g.rng, easyNoise, g.style())
	return o
}

// chooseKick picks the die to knock out.
func (g *Game) chooseKick(hard bool) target {
	t, st := g.board(), g.style()
	c := g.just.To
	if !hard {
		x, _ := t.bestKick(c, st)
		return x
	}
	xs := t.targets(c, nil)
	opts := make([]option, len(xs))
	for i := range opts {
		opts[i].N = i
	}
	g.compare(opts, maxSims, g.rng, func(i int, _ *mrand.Rand) table {
		u := t
		u.remove(c, xs[i])
		for k := g.kicks - 1; k > 0; k-- {
			if y, ok := u.bestKick(c, st); ok {
				u.remove(c, y)
			}
		}
		return u
	})
	return xs[bestOf(opts).N]
}

// chooseNote puts the drawn note where it helps most as things stand.
func (g *Game) chooseNote() int {
	t, st := g.board(), g.style()
	best, bestV := 0, math.Inf(-1)
	for c := range t.notes {
		if !g.open(c) {
			continue
		}
		u := t
		u.notes[c] = append(slices.Clone(t.notes[c]), g.drawn)
		slices.SortFunc(u.notes[c], func(a, b int) int { return b - a })
		if v := t.gain(t.pay(c), u.pay(c), st); v > bestV {
			best, bestV = c, v
		}
	}
	return best
}

// afterPlacing decides what to do with cards once the dice are down.
func (g *Game) afterPlacing(hard bool) (string, request) {
	me := g.players[g.turn]
	holds := func(card string) bool { return slices.Contains(me.Cards, card) && g.canPlay(g.turn, card) }
	t, st := g.board(), g.style()
	at := g.just.To
	if holds(CardEarly) {
		// Cash in on a clear lead (or have a rival stuck with the money).
		if t.gain(keys{}, t.pay(at), st) >= unseenNote {
			return "card", request{Card: CardEarly}
		}
	}
	if !hard {
		return "end", request{}
	}
	opts := []option{{}}
	if holds(CardBack) {
		reg, big := g.takeable()
		for n := 0; n <= reg; n++ {
			if n > 0 {
				opts = append(opts, option{Card: CardBack, N: n})
			}
			if big {
				opts = append(opts, option{Card: CardBack, N: n, Big: true})
			}
		}
	}
	if holds(CardTurn) {
		for f := 1; f <= Faces; f++ {
			if g.rolled.count(f) > 0 {
				opts = append(opts, option{Card: CardTurn, Face: f, To: at, As: g.just.Face})
			}
		}
	}
	if len(opts) == 1 {
		return "end", request{}
	}
	g.compare(opts, maxSims, g.rng, func(i int, _ *mrand.Rand) table {
		o, u, r := opts[i], t, g.rolled
		switch o.Card {
		case CardBack:
			for k := 0; k < o.N; k++ {
				u.remove(at, target{Seat: g.turn, Face: g.just.Face})
			}
			if o.Big {
				u.remove(at, target{Seat: g.turn, Big: true, Face: g.just.Face})
			}
		case CardTurn:
			u.play(&r, o.Face, o.To, o.As, st)
		}
		return u
	})
	switch o := bestOf(opts); o.Card {
	case CardBack:
		return "card", request{Card: CardBack, N: o.N, Big: o.Big}
	case CardTurn:
		return "card", request{Card: CardTurn, Face: o.Face}
	}
	return "end", request{}
}

// openingCard names a card worth playing before the roll.
func (g *Game) openingCard() string {
	me, rest := g.hand[g.turn].dice(), 0
	for i, h := range g.hand[:g.n] {
		if i != g.turn {
			rest += h.dice()
		}
	}
	for _, card := range g.players[g.turn].Cards {
		if !g.canPlay(g.turn, card) {
			continue
		}
		switch card {
		case CardReroll:
			return card
		case CardTie:
			if !g.opts.Beggar {
				return card
			}
		case CardTwo:
			if rest >= 2 {
				return card
			}
		case CardPick, CardSkip: // best late, when the table is clearer
			if me <= 2 && (card == CardPick || rest > 0) {
				return card
			}
		}
	}
	return ""
}

// decide picks the bot's next step.
func (g *Game) decide(s int) (string, request) {
	hard := g.players[s].Hard
	switch g.phase {
	case PhasePayout:
		if g.canPlay(s, CardSwap) && slices.Contains(g.players[s].Cards, CardSwap) {
			if g.opts.Beggar {
				if v := slices.Max(g.players[s].Won); v > unseenNote {
					return "card", request{Card: CardSwap, Note: v}
				}
			} else if v := slices.Min(g.players[s].Won); v < unseenNote {
				return "card", request{Card: CardSwap, Note: v}
			}
		}
		return "next", request{}
	case PhaseRoll:
		if card := g.openingCard(); card != "" {
			return "card", request{Card: card}
		}
		return "roll", request{}
	case PhaseKick:
		x := g.chooseKick(hard)
		return "kick", request{Seat: viewSeat(x.Seat), Big: x.Big, Face: x.Face}
	case PhaseNote:
		return "note", request{Casino: g.chooseNote() + 1}
	case PhaseAfter:
		return g.afterPlacing(hard)
	}
	var o option
	if hard {
		o = bestOf(g.evaluate(true, g.rng))
	} else {
		o = g.choosePlace(false)
	}
	switch o.Card {
	case CardReroll:
		return "reroll", request{}
	case CardDouble:
		return "card", request{Card: CardDouble, Face: o.Face, Casino: o.To + 1}
	}
	return "place", request{Face: o.Face, Casino: o.To + 1}
}

// BotAction implements game.Game.
func (g *Game) BotAction(playerID string) (game.Action, bool) {
	s := g.seatOf(playerID)
	if s < 0 || g.phase == PhaseDone || g.playing() && s != g.turn || g.phase == PhasePayout && g.players[s].Ready {
		return game.Action{}, false
	}
	typ, p := g.decide(s)
	b, _ := json.Marshal(p)
	return game.Action{Type: typ, Payload: b}, true
}

// PrepareBot implements game.BotThinker: a hard bot plays rounds out on a copy
// while the room goes on.
func (g *Game) PrepareBot(playerID string) func() (game.Action, bool) {
	s := g.seatOf(playerID)
	if s < 0 || s != g.turn || !g.players[s].Hard || (g.phase != PhasePlace && g.phase != PhaseKick && g.phase != PhaseAfter) {
		return nil
	}
	c := *g
	c.rng = mrand.New(mrand.NewSource(g.rng.Int63()))
	c.players = make([]*seat, len(g.players))
	for i, p := range g.players {
		cp := *p
		c.players[i] = &cp
	}
	if g.just != nil {
		j := *g.just
		c.just = &j
	}
	return func() (game.Action, bool) { return c.BotAction(playerID) }
}
