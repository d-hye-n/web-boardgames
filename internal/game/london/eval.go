package london

import "math"

// weights turn a position into points. They were tuned by letting bots with
// different values play each other (tune_test.go).
type weights struct {
	Cash     float64 // points per coin when there is time to spend it
	CashFull float64 // coins after which more are worth much less
	Income   float64 // points per coin of income still to come
	Goods    float64 // chance to sell goods that can be sold at once
	Step     float64 // how fast that falls with every road or brewery still missing
	CoalBoat float64 // coal used per action around a mine, by boat
	CoalRail float64 // ... and by rail
	IronUse  float64
	JarUse   float64 // jars used per action beyond what one's goods need
	Alone    float64 // share of that for a mine no road leads to
	NextEra  float64 // how much of the rail era's points a lasting building is trusted for
	RoadHope float64 // points a road may still gain per unfinished icon beside it
	RoadOpen float64 // ... per empty space beside it
	Pile     float64 // worth of the tiles on top of the piles
	Spare    float64 // worth of a jar not needed yet
	Sites    float64 // worth of each town in the network
	Card     float64 // worth of the cards in hand
	Rival    float64 // how much of the best rival's gain counts against
	Coal     float64 // worth of having coal at hand in the rail era
	Broke    float64 // points lost per coin short of the next payment
}

var bestWeights = weights{
	Cash: 0.3, CashFull: 24, Income: 0.12, Goods: 0.92, Step: 0.45,
	CoalBoat: 0.25, CoalRail: 0.8, IronUse: 0.65, JarUse: 0.095, Alone: 0.03,
	NextEra: 0, RoadHope: 0.84, RoadOpen: 0.16, Pile: 0.25, Spare: 1,
	Sites: 0.13, Card: 0.42, Rival: 0.19, Coal: 1.2, Broke: 1.87,
}

// left counts a seat's actions still to come, in this era and in the next.
func (t *table) left(seat int8) (now, later float64) {
	r := int8(t.rounds())
	turns := 2 * float64(r-t.Round)
	if t.Phase != phaseOver && t.Phase != phaseBreak {
		for i := t.Pos; i < t.N; i++ {
			if t.Order[i] == seat {
				if i == t.Pos {
					turns += float64(max(0, t.Actions))
				} else {
					turns += 2
				}
			}
		}
	}
	if !t.Rail && !t.Short {
		later = 2 * float64(r)
	}
	return turns, later
}

// paydays is how many more times income is paid.
func (t *table) paydays() float64 {
	r := float64(t.rounds())
	n := r - float64(t.Round)
	if !t.Rail {
		n++
		if !t.Short {
			n += r - 1
		}
	}
	return n
}

// farOff is more roads than anyone would build for one sale.
const farOff = 6

// rings groups the places by how many roads are still to be built before
// goods of a kind reach a buyer: rings[d] is every place that needs at most d.
func (t *table) rings(kind int8) (rings [farOff]uint32) {
	at := uint32(0)
	for _, b := range t.Buyers[:t.NBuyers] {
		if b.Set&(1<<kind) != 0 {
			at |= 1 << b.Node
		}
	}
	for d := range rings {
		if at != 0 {
			at = t.reach(at)
		}
		rings[d] = at
		grown := at
		for i, o := range t.Links {
			if o < 0 && linkNodes[i]&at != 0 && linkDefs[i].allowed(t.Rail) {
				grown |= linkDefs[i].Nodes
			}
		}
		at = grown
	}
	return rings
}

func missing(rings *[farOff]uint32, node int8) int {
	for d, m := range rings {
		if m&(1<<node) != 0 {
			return d
		}
	}
	return 99
}

// value is a guess at the points a seat will end with, up to a constant.
func (t *table) value(seat int8, w *weights) float64 {
	s := &t.Seats[seat]
	now, later := t.left(seat)
	total := now + later
	v := float64(s.VP)

	// Money buys points only while there are actions left to spend it on.
	cash := float64(s.Money)
	v += w.Cash * math.Min(1, total/6) * w.CashFull * (1 - math.Exp(-cash/w.CashFull)) * 1.3
	level := float64(incomeLevel(int(s.Income)))
	if short := -level - cash; short > 0 && t.paydays() > 0 {
		v -= w.Broke * short
	}
	// Spaces within a level count too, or the bot would not care for them.
	if lo, hi := topSpace(int(level)-1), topSpace(int(level)); s.Income > 10 {
		level += float64(int(s.Income)-lo)/float64(hi-lo) - 1
	}
	perCoin := w.Income * math.Max(0, t.paydays()-2) * math.Min(1, total/8) // the last payments come too late
	v += level * perCoin
	perSpace := perCoin
	switch {
	case s.Income >= 60:
		perSpace /= 4
	case s.Income >= 30:
		perSpace /= 3
	case s.Income >= 10:
		perSpace /= 2
	}
	if t.Short {
		v += math.Min(15, cash/4)*math.Max(0, 1-now/8) + level*0.8
	}

	net := t.network(seat)
	near := uint32(0)
	if net != 0 {
		near = t.reach(net)
	}

	// Jars at hand and jars needed.
	mine, others, need := 0.0, 0.0, 0.0
	var roads [Pottery + 1][farOff]uint32
	var known [Pottery + 1]bool
	for i, b := range t.Slots {
		if b.Seat < 0 || b.Flipped {
			continue
		}
		switch {
		case b.Kind == Brewery && b.Seat == seat:
			mine += float64(b.Cubes)
		case b.Kind == Brewery && near&(1<<slotDefs[i].Node) != 0:
			others += float64(b.Cubes) * 0.5
		case isGoods(b.Kind) && b.Seat == seat:
			need += float64(b.spec().Beer)
			if !known[b.Kind] {
				roads[b.Kind], known[b.Kind] = t.rings(b.Kind), true
			}
		}
	}
	free := mine + others
	for _, b := range t.Buyers[:t.NBuyers] {
		if b.Jar && near&(1<<b.Node) != 0 {
			free += 0.8
		}
	}

	for i, b := range t.Slots {
		if b.Seat != seat {
			continue
		}
		sp := b.spec()
		lasts := !t.Rail && !t.Short && sp.Level >= 2
		again := 0.0 // what a second scoring is worth
		if lasts {
			again = w.NextEra
		} else if t.Short && sp.Level >= 2 {
			again = 1
		}
		if b.Flipped {
			v += float64(sp.VP) * (1 + again)
			continue
		}
		// The chance to finish it in this era, and at all.
		soon, ever := 0.0, 0.0
		node := slotDefs[i].Node
		if isGoods(b.Kind) {
			steps := float64(missing(&roads[b.Kind], node))
			if gap := float64(sp.Beer) - free; gap > 0 {
				steps += math.Ceil(gap)
			} else {
				free -= float64(sp.Beer)
			}
			if now >= steps+1 {
				soon = w.Goods * math.Exp(-w.Step*steps)
			}
			ever = soon
			if lasts { // else it can still be sold in the next era
				ever += (1 - soon) * w.Goods * math.Exp(-w.Step*3)
			}
		} else {
			use, more := 0.0, 0.0
			switch b.Kind {
			case Coal:
				rate := w.CoalBoat
				if t.Rail {
					rate = w.CoalRail
				}
				if t.reach(1<<node) == 1<<node {
					rate *= w.Alone
				}
				use, more = rate*now, w.CoalRail*later*0.6
			case Iron:
				use, more = w.IronUse*now, w.IronUse*later
			case Brewery:
				use, more = w.JarUse*now, w.JarUse*later
				if t.Rail {
					use *= 1.5 // second railways
				}
				if mine > 0 {
					use += math.Min(1, need/mine) * float64(b.Cubes) * 1.5 * math.Min(1, now/2)
				}
			}
			soon = 1 - math.Exp(-use/float64(b.Cubes))
			ever = soon
			if lasts {
				ever = 1 - math.Exp(-(use+more)/float64(b.Cubes))
			}
		}
		if again > 0 && !lasts {
			ever = soon
		}
		v += float64(sp.VP)*(soon+again*ever) + float64(sp.Income)*perSpace*(soon+(ever-soon)*0.5)
	}
	v += w.Spare * math.Max(0, math.Min(3, free)) * math.Min(1, now/3)

	// Roads: what they are worth now, and what may still be built beside them.
	hope := math.Min(1, now/4)
	for i, o := range t.Links {
		if o != seat {
			continue
		}
		v += float64(t.roadValue(i))
		for _, n := range linkDefs[i].Ends {
			for _, sl := range slotsOf[n] {
				if b := t.Slots[sl]; b.Seat < 0 {
					v += w.RoadOpen * hope
				} else if !b.Flipped {
					v += w.RoadHope * hope * float64(b.spec().Link)
				}
			}
		}
	}
	for n := 0; n < numNodes; n++ {
		if net&(1<<n) != 0 {
			v += w.Sites * hope
		}
	}
	if t.Rail && near&portNodes != 0 {
		v += w.Coal * hope
	}

	// The tiles that will be built next: old ones hold the better ones back.
	for k := int8(0); k < numKinds; k++ {
		share := w.Pile * math.Min(1, total/10)
		for i := int(s.Next[k]); i < len(mat[k]) && i < int(s.Next[k])+3; i++ {
			sp := &mat[k][i]
			if sp.Boat && t.Rail {
				share *= 0.7
				continue
			}
			x := float64(sp.VP) + 0.4*float64(sp.Link) + float64(sp.Income)*perSpace*0.7 - 0.12*float64(sp.Money)
			if !t.Rail && !t.Short && sp.Level >= 2 && !sp.Rail {
				x += 0.5 * float64(sp.VP)
			}
			if x > 0 {
				v += share * x
			}
			share *= 0.6
		}
	}

	if total > 0 {
		for _, c := range t.hand(seat) {
			switch {
			case isWild(c):
				v += w.Card * 2.4
			case c == cardBrewery || c == cardIron:
				v += w.Card * 1.3
			case c >= numTowns:
				v += w.Card
			default:
				for _, sl := range slotsOf[c] {
					if t.Slots[sl].Seat < 0 {
						v += w.Card * 0.8
						break
					}
				}
			}
		}
	}
	return v
}

// outlook is a seat's value with the rivals' taken into account.
func (t *table) outlook(seat int8, w *weights) float64 {
	v := t.value(seat, w)
	if w.Rival == 0 {
		return v
	}
	best := math.Inf(-1)
	for i := int8(0); i < t.N; i++ {
		if i != seat {
			s := &t.Seats[i]
			x := float64(s.VP) + w.Income*float64(s.Income)/2*math.Max(0, t.paydays()-2)
			for _, b := range t.Slots {
				if b.Seat == i && b.Flipped {
					x += float64(b.spec().VP)
				}
			}
			best = math.Max(best, x)
		}
	}
	return v - w.Rival*best
}
