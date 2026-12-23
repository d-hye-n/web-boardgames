package london

import "sort"

// cardWorth is a rough idea of how much a card in hand can still do for a
// seat, to pick the one to throw away.
func (t *table) cardWorth(seat, card int8, net uint32) float64 {
	if card == cardAnyTown {
		return 3.6
	}
	if card == cardAnyKind {
		return 3.4
	}
	if card < numTowns {
		kinds := uint8(0)
		for _, s := range slotsOf[card] {
			for k := int8(0); k < numKinds; k++ {
				if slotDefs[s].takes(k) && kinds&(1<<k) == 0 && t.site(seat, k, s) == nil {
					kinds |= 1 << k
				}
			}
		}
		if kinds == 0 {
			return 0
		}
		w := 0.7
		for k := int8(0); k < numKinds; k++ {
			if kinds&(1<<k) != 0 {
				w += kindWorth[k] * 0.35
			}
		}
		if net != 0 && net&(1<<card) == 0 {
			w += 0.3 // the only way to build out there
		}
		return w
	}
	set, w := cardKinds(card), 0.0
	for k := int8(0); k < numKinds; k++ {
		if set&(1<<k) == 0 || int(t.Seats[seat].Next[k]) >= len(mat[k]) {
			continue
		}
		v := 0.3 * kindWorth[k]
		for s := int8(0); s < numSlots; s++ {
			if slotDefs[s].takes(k) && (net == 0 || net&(1<<slotDefs[s].Node) != 0) && t.site(seat, k, s) == nil {
				v = 0.8 + kindWorth[k]
				break
			}
		}
		w = max(w, v)
	}
	return w
}

var kindWorth = [numKinds]float64{Cotton: 0.9, Brass: 0.9, Pottery: 0.8, Coal: 0.7, Iron: 1.2, Brewery: 1.4}

// byWorth is the hand from the least useful card up.
func (t *table) byWorth(seat int8) []int8 {
	net := t.network(seat)
	hand := append([]int8(nil), t.hand(seat)...)
	var worth [numCards]float64
	var known [numCards]bool
	seen := [numCards]int{}
	for _, c := range hand {
		if !known[c] {
			worth[c], known[c] = t.cardWorth(seat, c, net), true
		}
		seen[c]++
	}
	key := func(c int8) float64 {
		if seen[c] > 1 { // spares are easier to part with
			return worth[c] * 0.7
		}
		return worth[c]
	}
	sort.Slice(hand, func(i, j int) bool {
		a, b := key(hand[i]), key(hand[j])
		if a != b {
			return a < b
		}
		return hand[i] < hand[j]
	})
	return hand
}

func (t *table) spareCard(seat int8) int8 {
	if h := t.byWorth(seat); len(h) > 0 {
		return h[0]
	}
	return -1
}

// razeChoice is the building that hurts least to sell off.
func (t *table) razeChoice(seat int8) int8 {
	best, bestV := int8(-1), 0
	for i, b := range t.Slots {
		if b.Seat != seat {
			continue
		}
		sp := b.spec()
		v := int(sp.VP) * 2
		if b.Flipped {
			v = int(sp.VP)*4 + int(sp.Link)*2
		}
		if int16(sp.Money/2) < t.Seats[seat].Debt {
			v += 6 // would not be enough by itself
		}
		if best < 0 || v < bestV {
			best, bestV = int8(i), v
		}
	}
	return best
}

// moves lists what the seat on turn can do, once per real choice: the card is
// the least useful one that will do and sources are left to the engine. It
// does not check costs, so some moves may be refused by do.
func (t *table) moves(out []move) []move {
	seat := t.cur()
	s := &t.Seats[seat]
	switch t.Phase {
	case phaseEnd:
		return append(out, newMove(mvEnd))
	case phaseDebt:
		return append(out, t.idleMove(seat))
	case phaseSell:
		return append(t.sales(out, seat, -1), newMove(mvSold))
	case phaseAct:
	default:
		return out
	}
	hand := t.byWorth(seat)
	if len(hand) == 0 {
		return out
	}
	spare := hand[0]
	net := t.network(seat)

	for k := int8(0); k < numKinds; k++ {
		if int(s.Next[k]) >= len(mat[k]) || int16(mat[k][s.Next[k]].Money) > s.Money {
			continue
		}
		for slot := int8(0); slot < numSlots; slot++ {
			if !slotDefs[slot].takes(k) || t.site(seat, k, slot) != nil {
				continue
			}
			for _, c := range hand {
				if opens(c, k, slotDefs[slot].Node, net) {
					m := newMove(mvBuild)
					m.Card, m.Kind, m.Slot = c, k, slot
					out = append(out, m)
					break
				}
			}
		}
	}

	first := len(out)
	for l := int8(0); l < numLinks; l++ {
		if t.roadOK(seat, l, net) == nil {
			m := newMove(mvRoad)
			m.Card, m.Links[0] = spare, l
			out = append(out, m)
		}
	}
	if t.Rail && s.Money >= railTwo && s.Roads >= 2 {
		singles := out[first:]
		for i := range singles {
			a := singles[i].Links[0]
			for l := int8(0); l < numLinks; l++ {
				if l == a || t.roadOK(seat, l, net|linkDefs[a].Nodes) != nil {
					continue
				}
				if net == 0 || linkDefs[l].Nodes&net != 0 && l < a {
					continue // the same pair the other way round
				}
				m := newMove(mvRoad)
				m.Card, m.Links = spare, [2]int8{a, l}
				out = append(out, m)
			}
		}
	}

	for a := int8(0); a < numKinds; a++ {
		if !t.sheds(seat, a, 0) {
			continue
		}
		m := newMove(mvDevelop)
		m.Card, m.Dev[0] = spare, a
		out = append(out, m)
		for b := a; b < numKinds; b++ {
			nth := int8(0)
			if b == a {
				nth = 1
			}
			if t.sheds(seat, b, nth) {
				m.Dev[1] = b
				out = append(out, m)
			}
		}
	}

	out = t.sales(out, seat, spare)
	if incomeLevel(int(s.Income))-loanSteps >= -10 {
		m := newMove(mvLoan)
		m.Card = spare
		out = append(out, m)
	}
	if m, ok := t.scoutMove(hand); ok {
		out = append(out, m)
	}
	m := newMove(mvPass)
	m.Card = spare
	return append(out, m)
}

// sheds: the nth tile from the top of a pile exists and may be developed.
func (t *table) sheds(seat, kind, nth int8) bool {
	i := int(t.Seats[seat].Next[kind]) + int(nth)
	return i < len(mat[kind]) && !mat[kind][i].Fixed
}

func (t *table) scoutMove(byWorth []int8) (move, bool) {
	m := newMove(mvScout)
	if len(byWorth) < 3 {
		return m, false
	}
	for _, c := range byWorth {
		if isWild(c) {
			return m, false
		}
	}
	m.Card, m.Extra = byWorth[0], [2]int8{byWorth[1], byWorth[2]}
	return m, true
}

// sales lists what can be sold now. Of a port's equal buyers only the one
// with the better jar is worth asking.
func (t *table) sales(out []move, seat, card int8) []move {
	for slot := int8(0); slot < numSlots; slot++ {
		b := t.Slots[slot]
		if b.Seat != seat || b.Flipped || !isGoods(b.Kind) {
			continue
		}
		type offer struct {
			node int8
			jar  bool
		}
		var asked [maxBuyers]offer
		n := 0
	buyers:
		for i := int8(0); i < t.NBuyers; i++ {
			o := offer{t.Buyers[i].Node, t.Buyers[i].Jar}
			for _, a := range asked[:n] {
				if a == o && t.Buyers[i].Set&(1<<b.Kind) != 0 {
					continue buyers
				}
			}
			if t.canSell(seat, slot, i) != nil || len(t.jars(seat, slot, i)) < int(b.spec().Beer) {
				continue
			}
			asked[n] = o
			n++
			m := newMove(mvSell)
			m.Card, m.Slot, m.Buyer = card, slot, i
			out = append(out, m)
		}
	}
	return out
}
