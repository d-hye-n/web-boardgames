package blackjack

// Expected values. Everything here counts in units of the hand's bet and is
// worked out from the composition of the cards nobody has seen yet, the idea of
// Bordeu & Castro, "Optimal Blackjack Betting Strategies Through Dynamic
// Programming and Expected Utility Theory" (arXiv:2505.00724). One shortcut:
// within one calculation the chances of the next cards stay fixed, and the
// calculation is done again after every card that really falls. A split counts
// as two hands that are not split again.

// counts is how many cards of each value there are: [0] aces … [9] tens.
type counts [10]int

func (c *counts) total() (n int) {
	for _, k := range c {
		n += k
	}
	return n
}

// freshShoe is a full shoe of n decks.
func freshShoe(n int) counts {
	c := counts{}
	for v := range c {
		c[v] = 4 * n
	}
	c[9] = 16 * n
	return c
}

// add puts a card of value index v on a hand worth t.
func add(t int, soft bool, v int) (int, bool) {
	t += v + 1
	if v == 0 && !soft && t+10 <= 21 {
		return t + 10, true
	}
	if soft && t > 21 {
		return t - 10, false
	}
	return t, soft
}

// rules is what the dealer level and the number of decks decide.
type rules struct {
	Free      bool // the dealer hits and stands as they like
	H17       bool // hits a soft 17
	Surrender bool
	Double21  bool // a blackjack pays 2:1 instead of 3:2
	Decks     int
}

// natural is what a blackjack returns, the bet included.
func (r rules) natural(bet int) int {
	if r.Double21 {
		return 3 * bet
	}
	return bet * 5 / 2
}

// state is a hand total on the way to 21.
type state struct {
	t    int
	soft bool
}

// order lists the totals so that every card leads to an earlier entry or a bust.
var order = func() (o []state) {
	for t := 21; t >= 12; t-- {
		o = append(o, state{t, false})
	}
	for t := 21; t >= 11; t-- {
		o = append(o, state{t, true})
	}
	for t := 11; t >= 0; t-- {
		o = append(o, state{t, false})
	}
	return o
}()

// table holds one number per total and softness; [22] is a bust.
type table [2][23]float64

func at(t int, soft bool) (int, int) {
	if t > 21 {
		return 0, 22
	}
	if soft {
		return 1, t
	}
	return 0, t
}

// next[s][t][v] is where a card of value v leads, precomputed for the loops.
var next = func() (n [2][22][10][2]uint8) {
	for _, st := range order {
		s, t := at(st.t, st.soft)
		for v := range 10 {
			s2, t2 := at(add(st.t, st.soft, v))
			n[s][t][v] = [2]uint8{uint8(s2), uint8(t2)}
		}
	}
	return n
}()

func (tb *table) after(s, t int, p *[10]float64) (x float64) {
	for v := range 10 {
		n := next[s][t][v]
		x += p[v] * tb[n[0]][n[1]]
	}
	return x
}

// field is the money on the hands the dealer still has to beat, by their total.
type field [22]float64

// take is what the dealer wins from the field by stopping at each total.
func (f *field) take() (x [23]float64) {
	all, below := 0.0, 0.0
	for _, w := range f {
		all += w
	}
	for d := range 22 {
		// wins against totals below d, loses to those above
		x[d] = below - (all - below - f[d])
		below += f[d]
	}
	x[22] = -all
	return x
}

// draws reports for every total whether the dealer takes another card. The free
// dealer takes one when that wins the house more on average.
func (r rules) draws(p *[10]float64, take *[23]float64) (hit [2][22]bool) {
	if !r.Free {
		for t := range 22 {
			hit[0][t] = t < 17
			hit[1][t] = t < 17 || t == 17 && r.H17
		}
		return hit
	}
	var tb table
	tb[0][22] = take[22]
	for _, st := range order {
		s, t := at(st.t, st.soft)
		more := tb.after(s, t, p)
		tb[s][t] = take[t]
		if more > take[t]+1e-9 {
			tb[s][t], hit[s][t] = more, true
		}
	}
	return hit
}

// model is the table one decision is judged on.
type model struct {
	rules
	unseen counts
	up     int // the dealer's card, a value index
	others field
	p      [10]float64 // chance of each value to come next
	hole   [10]float64 // chance of the hole card, knowing it makes no blackjack
	fixed  *[23]float64
}

// newModel: unseen includes the dealer's hole card.
func newModel(r rules, unseen counts, up int) *model {
	m := &model{rules: r, unseen: unseen, up: up}
	n := float64(max(unseen.total(), 1))
	rest := n
	if up == 0 {
		rest -= float64(unseen[9])
	} else if up == 9 {
		rest -= float64(unseen[0])
	}
	for v, k := range unseen {
		m.p[v] = float64(k) / n
		if up == 0 && v == 9 || up == 9 && v == 0 || rest <= 0 {
			continue
		}
		m.hole[v] = float64(k) / rest
	}
	return m
}

// ends is how often the dealer ends on each total, [22] for a bust.
func (m *model) ends(hit *[2][22]bool) (out [23]float64) {
	var at0 table // chance to pass through a total
	t0, s0 := add(0, false, m.up)
	for v, q := range m.hole {
		s, t := at(add(t0, s0, v))
		at0[s][t] += q
	}
	for i := len(order) - 1; i >= 0; i-- { // cards only lead towards the front
		s, t := at(order[i].t, order[i].soft)
		q := at0[s][t]
		if q == 0 {
			continue
		}
		if !hit[s][t] {
			out[t] += q
			continue
		}
		for v := range 10 {
			n := next[s][t][v]
			at0[n[0]][n[1]] += q * m.p[v]
		}
	}
	out[22] = at0[0][22]
	return out
}

func versus(out *[23]float64, t int) (x float64) {
	x = out[22]
	for d, q := range out[:22] {
		if d < t {
			x += q
		} else if d > t {
			x -= q
		}
	}
	return x
}

// stand is what stopping on each total is worth with w chips on the hand; a
// free dealer looks at the hand before deciding.
func (m *model) stand(w float64) *[23]float64 {
	if m.fixed != nil {
		return m.fixed
	}
	x := &[23]float64{22: -1}
	if !m.Free {
		hit := m.draws(&m.p, nil)
		out := m.ends(&hit)
		for t := range 22 {
			x[t] = versus(&out, t)
		}
		m.fixed = x
		return x
	}
	for t := 2; t < 22; t++ {
		f := m.others
		f[t] += w
		take := f.take()
		hit := m.draws(&m.p, &take)
		out := m.ends(&hit)
		x[t] = versus(&out, t)
	}
	return x
}

// choice is one thing to do with a hand and what it is worth.
type choice struct {
	Act string
	EV  float64
}

// can says which special moves are open for a hand.
type can struct{ Double, Split, Surrender bool }

// values are the worth of a hand by total when it is played well from there.
type values struct {
	stand, twice *[23]float64
	best         table
}

func (m *model) values(w float64) *values {
	x := &values{stand: m.stand(w), twice: m.stand(2 * w)}
	x.best[0][22] = -1
	for _, st := range order {
		s, t := at(st.t, st.soft)
		x.best[s][t] = max(x.stand[t], x.best.after(s, t, &m.p))
	}
	return x
}

func (m *model) double(x *values, t int, soft bool) (ev float64) {
	for v, q := range m.p {
		_, n := at(add(t, soft, v))
		ev += 2 * q * x.twice[n]
	}
	return ev
}

// choices values every move for a hand; pair is the value index of a pair.
func (m *model) choices(x *values, t int, soft bool, pair int, c can) []choice {
	s, _ := at(t, soft)
	out := []choice{{"stand", x.stand[t]}, {"hit", x.best.after(s, t, &m.p)}}
	if c.Double {
		out = append(out, choice{"double", m.double(x, t, soft)})
	}
	if c.Split {
		one, ev := 0.0, 0.0
		t1, s1 := add(0, false, pair)
		for v, q := range m.p {
			t2, s2 := add(t1, s1, v)
			if pair == 0 {
				one = x.stand[t2]
			} else {
				i, _ := at(t2, s2)
				one = max(x.best[i][t2], m.double(x, t2, s2))
			}
			ev += 2 * q * one
		}
		out = append(out, choice{"split", ev})
	}
	if c.Surrender {
		out = append(out, choice{"surrender", -0.5})
	}
	return out
}

func bestOf(cs []choice) choice {
	b := cs[0]
	for _, c := range cs[1:] {
		if c.EV > b.EV+1e-9 {
			b = c
		}
	}
	return b
}

// edge is what one chip bet on the next hand is worth on average, played well
// against the dealer alone.
func (r rules) edge(shoe counts) (ev float64) {
	n := float64(shoe.total())
	if n < 10 {
		return 0
	}
	for up, k := range shoe {
		if k == 0 {
			continue
		}
		pu := float64(k) / n
		c := shoe
		c[up]--
		var fast *model
		var x *values
		if r.Decks > 2 { // two cards more or less change nothing here
			fast = newModel(r, c, up)
			x = fast.values(1)
		}
		for a := range 10 {
			for b := a; b < 10; b++ {
				q := float64(c[a]) / (n - 1)
				d := c
				d[a]--
				q *= float64(d[b]) / (n - 2)
				if a != b {
					q *= 2
				}
				if q <= 0 {
					continue
				}
				d[b]--
				bj := 0.0 // the dealer's chance of a blackjack
				if up == 0 {
					bj = float64(d[9]) / (n - 3)
				} else if up == 9 {
					bj = float64(d[0]) / (n - 3)
				}
				if a == 0 && b == 9 {
					ev += pu * q * (1 - bj) * float64(r.natural(2)-2) / 2
					continue
				}
				m, y := fast, x
				if m == nil {
					m = newModel(r, d, up)
					y = m.values(1)
				}
				pair := -1
				if a == b {
					pair = a
				}
				t, soft := add(0, false, a)
				t, soft = add(t, soft, b)
				best := bestOf(m.choices(y, t, soft, pair, can{Double: true, Split: a == b, Surrender: r.Surrender}))
				ev += pu * q * ((1-bj)*best.EV - bj)
			}
		}
	}
	return ev
}

// chart is basic strategy: the best move by the dealer's card and my hand on a
// full shoe, the same table people learn by heart.
type chart struct {
	rules
	hard, soft, pair [10][22][2]string // [up][total][0 = every move open, 1 = hit or stand]
}

func newChart(r rules) *chart {
	c := &chart{rules: r}
	for up := range 10 {
		shoe := freshShoe(r.Decks)
		shoe[up]--
		m := newModel(r, shoe, up)
		x := m.values(1)
		for t := 4; t < 22; t++ {
			c.hard[up][t] = [2]string{
				bestOf(m.choices(x, t, false, -1, can{Double: true, Surrender: r.Surrender})).Act,
				bestOf(m.choices(x, t, false, -1, can{})).Act,
			}
		}
		for t := 12; t < 22; t++ {
			c.soft[up][t] = [2]string{
				bestOf(m.choices(x, t, true, -1, can{Double: true, Surrender: r.Surrender})).Act,
				bestOf(m.choices(x, t, true, -1, can{})).Act,
			}
		}
		for v := range 10 {
			t, soft := add(0, false, v)
			t, soft = add(t, soft, v)
			c.pair[up][v][0] = bestOf(m.choices(x, t, soft, v, can{Double: true, Split: true, Surrender: r.Surrender})).Act
		}
	}
	return c
}

// move looks a hand up; moves that are not open fall back to the next line.
func (c *chart) move(up, t int, soft bool, pair int, o can) string {
	if o.Split && pair >= 0 && c.pair[up][pair][0] == "split" {
		return "split"
	}
	row := &c.hard[up][t]
	if soft {
		row = &c.soft[up][t]
	}
	switch a := row[0]; {
	case a == "double" && o.Double, a == "surrender" && o.Surrender:
		return a
	}
	return row[1]
}
