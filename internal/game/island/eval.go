package island

import "math"

// The hard bot rates a table by each seat's chance to win: a weighted sum of
// the features below per seat, turned into chances with a softmax. The weights
// (evalWeights) were fitted on bot games by who went on to win.

const (
	fPoints  = 0              // one flag per point total: 2 or fewer, 3, ..., 9 or more
	fProd    = fPoints + 8    // expected cards per 36 rolls, by resource
	fKinds   = fProd + NumRes // different resources produced
	fMatch   = fKinds + 1     // production towards settlements, cities, cards
	fHand    = fMatch + 3     // cards in hand, up to 7
	fOver    = fHand + 1      // cards beyond 7, at risk on a 7
	fNear    = fOver + 1      // how complete a settlement, city, card, road is
	fSpot    = fNear + 4      // best open spot: ready now, or with 1-2 roads
	fDev     = fSpot + 2      // playable development cards held
	fKnights = fDev + 1       // knights played
	fArmy    = fKnights + 1   // holds the largest army
	fRoad    = fArmy + 1      // holds the longest road
	fRoadLen = fRoad + 1      // length of the longest road
	fHarbor  = fRoadLen + 1   // any harbor, and production through 2:1 harbors
	fTurn    = fHarbor + 2    // how soon this seat plays: now, next
	fLate    = fTurn + 2      // total production when the leader is close to winning
	fCities  = fLate + 1      // settlements that can still become cities
	numFeat  = fCities + 1
)

// features fills f for the seat, using the cards as dealt in this game value.
func (g *Game) features(seat int, f *[numFeat]float64) {
	*f = [numFeat]float64{}
	p := g.players[seat]
	vp := g.VictoryPoints(seat)
	f[fPoints+min(max(vp, 2), 9)-2] = 1

	prod := g.fullProduction(seat)
	total := 0.0
	for r, v := range prod {
		f[fProd+r] = v / 10
		total += v
		if v > 0 {
			f[fKinds]++
		}
	}
	f[fMatch] = min(prod[Wood], prod[Brick], prod[Sheep]+2, prod[Wheat]) / 10
	f[fMatch+1] = min(prod[Wheat]/2, prod[Ore]/3) / 3
	f[fMatch+2] = min(prod[Sheep], prod[Wheat], prod[Ore]) / 10

	n := p.cards()
	f[fHand] = float64(min(n, 7)) / 7
	f[fOver] = float64(max(n-7, 0)) / 4
	near := func(cost [NumRes]int, size int) float64 {
		_, miss := deficit(p.Res, cost)
		return float64(size-miss) / float64(size)
	}
	if p.Settles > 0 {
		f[fNear] = near(costSettle, 4)
	}
	if p.Cities > 0 && p.Settles < MaxSettle {
		f[fNear+1] = near(costCity, 5)
	}
	if len(g.devDeck) > 0 {
		f[fNear+2] = near(costDev, 3)
	}
	if p.Roads > 0 {
		f[fNear+3] = near(costRoad, 2)
	}
	if p.Settles > 0 {
		now, later := g.spotsAhead(seat, prod)
		f[fSpot], f[fSpot+1] = now/12, later/12
	}
	for _, d := range p.Dev {
		if d.Kind != DevVP {
			f[fDev]++
		}
	}
	f[fKnights] = float64(p.Knights) / 3
	if g.armyHolder == seat {
		f[fArmy] = 1
	}
	if g.roadHolder == seat {
		f[fRoad] = 1
	}
	f[fRoadLen] = float64(p.RoadLen) / 5
	for v, o := range g.owner {
		if o != seat || g.board.Verts[v].Harbor < 0 {
			continue
		}
		if h := g.board.Harbors[g.board.Verts[v].Harbor]; h.Res < 0 {
			f[fHarbor] = 1
		} else {
			f[fHarbor+1] += prod[h.Res] / 10
		}
	}
	switch (seat - g.turn + len(g.players)) % len(g.players) {
	case 0:
		f[fTurn] = 1
	case 1:
		f[fTurn+1] = 1
	}
	lead := 0
	for i := range g.players {
		lead = max(lead, g.publicPoints(i))
	}
	f[fLate] = total / 20 * float64(max(lead-5, 0)) / 4
	f[fCities] = float64(min(MaxSettle-p.Settles, p.Cities)) / 4
}

// fullProduction is production with a small discount instead of nothing for
// the tile under the robber, which will move on.
func (g *Game) fullProduction(seat int) [NumRes]float64 {
	var out [NumRes]float64
	for v, o := range g.owner {
		if o != seat {
			continue
		}
		mult := 1.0
		if g.city[v] {
			mult = 2
		}
		for _, ti := range g.board.Verts[v].Tiles {
			if t := &g.board.Tiles[ti]; t.Res >= 0 {
				n := float64(pips(t.Number)) * mult
				if ti == g.board.Robber {
					n *= 0.4
				}
				out[t.Res] += n
			}
		}
	}
	return out
}

// spotsAhead is the value of the best spot the seat can settle at once and the
// best it can reach with one or two more roads.
func (g *Game) spotsAhead(seat int, prod [NumRes]float64) (now, later float64) {
	var dist [64]int8 // roads needed + 1; 0: not reached
	queue := make([]int, 0, 54)
	for ei, o := range g.road {
		if o != seat {
			continue
		}
		e := g.board.Edges[ei]
		for _, v := range [2]int{e.A, e.B} {
			if dist[v] == 0 && (g.owner[v] < 0 || g.owner[v] == seat) {
				dist[v] = 1
				queue = append(queue, v)
			}
		}
	}
	for i := 0; i < len(queue); i++ {
		v := queue[i]
		d := dist[v]
		if g.canSettleAt(v) {
			s := g.spotWith(prod, v)
			if d == 1 {
				now = max(now, s)
			} else {
				later = max(later, s-1.5*float64(d-2))
			}
		}
		if d >= 3 || (g.owner[v] >= 0 && g.owner[v] != seat) {
			continue
		}
		for _, ei := range g.board.Verts[v].Edges {
			if g.road[ei] < 0 {
				if w := g.board.Edges[ei].other(v); dist[w] == 0 {
					dist[w] = d + 1
					queue = append(queue, w)
				}
			}
		}
	}
	return
}

// chances estimates every seat's chance to win from here.
func (g *Game) chances() [4]float64 {
	var out [4]float64
	if g.finished {
		out[g.winner] = 1
		return out
	}
	var f [numFeat]float64
	sum := 0.0
	for s := range g.players {
		g.features(s, &f)
		z := 0.0
		for i, w := range evalWeights {
			z += w * f[i]
		}
		out[s] = math.Exp(z)
		sum += out[s]
	}
	for s := range g.players {
		out[s] /= sum
	}
	return out
}
