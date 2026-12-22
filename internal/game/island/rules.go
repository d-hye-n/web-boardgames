package island

import (
	"webboardgames/internal/game"
)

func (g *Game) VictoryPoints(seat int) int {
	return g.publicPoints(seat) + g.hiddenPoints(seat)
}

func (g *Game) publicPoints(seat int) int {
	p := g.players[seat]
	pts := (MaxSettle - p.Settles) + 2*(MaxCities-p.Cities)
	if g.armyHolder == seat {
		pts += 2
	}
	if g.roadHolder == seat {
		pts += 2
	}
	return pts
}

func (g *Game) hiddenPoints(seat int) int {
	n := 0
	for _, d := range g.players[seat].Dev {
		if d.Kind == DevVP {
			n++
		}
	}
	return n
}

// ---------- placement rules ----------

// canSettleAt: empty and no building on a neighbouring vertex.
func (g *Game) canSettleAt(v int) bool {
	if v < 0 || v >= len(g.owner) || g.owner[v] >= 0 {
		return false
	}
	for _, a := range g.board.Verts[v].Adj {
		if g.owner[a] >= 0 {
			return false
		}
	}
	return true
}

func (g *Game) touchesOwnRoad(seat, v int) bool {
	for _, ei := range g.board.Verts[v].Edges {
		if g.road[ei] == seat {
			return true
		}
	}
	return false
}

// canRoadAt: empty edge joined to the seat's building, or to its road through
// a vertex no opponent has built on.
func (g *Game) canRoadAt(seat, ei int) bool {
	if ei < 0 || ei >= len(g.road) || g.road[ei] >= 0 {
		return false
	}
	e := g.board.Edges[ei]
	for _, v := range []int{e.A, e.B} {
		if g.owner[v] == seat {
			return true
		}
		if g.owner[v] >= 0 {
			continue
		}
		for _, other := range g.board.Verts[v].Edges {
			if other != ei && g.road[other] == seat {
				return true
			}
		}
	}
	return false
}

// LegalSettlements lists where the seat may build a settlement now.
func (g *Game) legalSettlements(seat int) []int {
	var out []int
	for v := range g.owner {
		if g.canSettleAt(v) && (g.isSetup() || g.touchesOwnRoad(seat, v)) {
			out = append(out, v)
		}
	}
	return out
}

func (g *Game) legalRoads(seat int) []int {
	var out []int
	for ei := range g.road {
		if g.phase == PhaseSetupRoad {
			e := g.board.Edges[ei]
			if g.road[ei] < 0 && (e.A == g.lastSettle || e.B == g.lastSettle) {
				out = append(out, ei)
			}
			continue
		}
		if g.canRoadAt(seat, ei) {
			out = append(out, ei)
		}
	}
	return out
}

func (g *Game) legalCities(seat int) []int {
	var out []int
	for v, o := range g.owner {
		if o == seat && !g.city[v] {
			out = append(out, v)
		}
	}
	return out
}

func (g *Game) isSetup() bool {
	return g.phase == PhaseSetupSettle || g.phase == PhaseSetupRoad
}

func (g *Game) updateArmy() []game.Event {
	p := g.cur()
	if p.Knights < 3 || g.armyHolder == g.turn {
		return nil
	}
	if g.armyHolder >= 0 && g.players[g.armyHolder].Knights >= p.Knights {
		return nil
	}
	g.armyHolder = g.turn
	return []game.Event{g.event("award", g.turn, true, "%s님이 최강 기사단(+2점)을 차지했습니다", p.Name)}
}

// updateLongestRoad recomputes every road and moves the +2 award: a holder
// keeps it on a tie; if the holder is overtaken by a single player it moves;
// if the top is tied without the holder, nobody holds it.
func (g *Game) updateLongestRoad() []game.Event {
	best := 0
	for i, p := range g.players {
		p.RoadLen = g.longestRoad(i)
		if p.RoadLen > best {
			best = p.RoadLen
		}
	}
	prev := g.roadHolder
	if best < 5 {
		g.roadHolder = -1
	} else if prev >= 0 && g.players[prev].RoadLen == best {
		// keeps it
	} else {
		var top []int
		for i, p := range g.players {
			if p.RoadLen == best {
				top = append(top, i)
			}
		}
		if len(top) == 1 {
			g.roadHolder = top[0]
		} else {
			g.roadHolder = -1
		}
	}
	if g.roadHolder == prev {
		return nil
	}
	if g.roadHolder < 0 {
		return []game.Event{g.event("award", -1, true, "최장 교역로 주인이 사라졌습니다")}
	}
	return []game.Event{g.event("award", g.roadHolder, true, "%s님이 최장 교역로(+2점, %d칸)를 차지했습니다", g.players[g.roadHolder].Name, best)}
}

// longestRoad is the longest trail of the seat's roads; an opponent's
// building on a vertex breaks it.
func (g *Game) longestRoad(seat int) int {
	var used [96]bool // more than the board's 72 edges
	best := 0
	var dfs func(v, length int)
	dfs = func(v, length int) {
		if length > best {
			best = length
		}
		if length > 0 && g.owner[v] >= 0 && g.owner[v] != seat {
			return
		}
		for _, ei := range g.board.Verts[v].Edges {
			if used[ei] || g.road[ei] != seat {
				continue
			}
			used[ei] = true
			dfs(g.board.Edges[ei].other(v), length+1)
			used[ei] = false
		}
	}
	for ei, o := range g.road {
		if o == seat {
			e := g.board.Edges[ei]
			dfs(e.A, 0)
			dfs(e.B, 0)
		}
	}
	return best
}
