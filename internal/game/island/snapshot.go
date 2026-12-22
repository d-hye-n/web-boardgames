package island

import "webboardgames/internal/game"

type tileView struct {
	X      int    `json:"x"`
	Y      int    `json:"y"`
	Res    string `json:"res"` // resource key or "desert"
	Number int    `json:"number"`
}

type vertView struct {
	X     int  `json:"x"`
	Y     int  `json:"y"`
	Owner int  `json:"owner"` // seat or -1
	City  bool `json:"city,omitempty"`
}

type edgeView struct {
	A     int `json:"a"`
	B     int `json:"b"`
	Owner int `json:"owner"`
}

type harborView struct {
	Res   string `json:"res"` // resource key or "any"
	Ratio int    `json:"ratio"`
	A     int    `json:"a"`
	B     int    `json:"b"`
}

type boardView struct {
	Tiles   []tileView   `json:"tiles"`
	Verts   []vertView   `json:"verts"`
	Edges   []edgeView   `json:"edges"`
	Harbors []harborView `json:"harbors"`
	Robber  int          `json:"robber"`
}

// PlayerView is what everyone sees of a seat.
type PlayerView struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	IsBot     bool   `json:"isBot"`
	Seat      int    `json:"seat"`
	Cards     int    `json:"cards"`
	DevCards  int    `json:"devCards"`
	Knights   int    `json:"knights"`
	Points    int    `json:"points"` // public; hidden victory cards show at the end
	RoadLen   int    `json:"roadLen"`
	Army      bool   `json:"army"`
	Road      bool   `json:"longestRoad"`
	Roads     int    `json:"roadsLeft"`
	Settles   int    `json:"settlementsLeft"`
	Cities    int    `json:"citiesLeft"`
	Discard   int    `json:"discard,omitempty"` // cards still to drop after a 7
	Responded string `json:"response,omitempty"`
	// Hand is every card, shown when the room plays with open hands.
	// Otherwise Known/Unknown is what the table can tell from public play.
	Hand    map[string]int `json:"hand,omitempty"`
	Known   map[string]int `json:"known,omitempty"`
	Unknown int            `json:"unknown,omitempty"`
	// Dev lists the unplayed development cards, only once the game is over.
	Dev []string `json:"dev,omitempty"`
}

type devView struct {
	Kind     string `json:"kind"`
	Label    string `json:"label"`
	Playable bool   `json:"playable"`
	New      bool   `json:"new"` // bought this turn
}

type meView struct {
	Seat         int            `json:"seat"`
	Res          map[string]int `json:"res"`
	Dev          []devView      `json:"dev"`
	HiddenPoints int            `json:"hiddenPoints"`
	Ratios       map[string]int `json:"ratios"`
}

type responseView struct {
	PlayerID string         `json:"playerId"`
	Status   string         `json:"status"`
	Auto     bool           `json:"auto,omitempty"`
	Give     map[string]int `json:"give,omitempty"`
	Want     map[string]int `json:"want,omitempty"`
}

type offerView struct {
	ID        int            `json:"id"`
	FromID    string         `json:"fromId"`
	Give      map[string]int `json:"give"`
	Want      map[string]int `json:"want"`
	Responses []responseView `json:"responses"`
}

// Snapshot is the per-viewer state.
type Snapshot struct {
	GameID     string          `json:"gameId"`
	Phase      string          `json:"phase"`
	TurnID     string          `json:"turnId"`
	TurnNo     int             `json:"turnNo"`
	Active     []string        `json:"active"`
	IsMyTurn   bool            `json:"isMyTurn"` // I owe an action
	Dice       [2]int          `json:"dice"`
	Rolled     bool            `json:"rolled"`
	RollSeq    int             `json:"rollSeq"`
	Board      boardView       `json:"board"`
	Players    []PlayerView    `json:"players"`
	Me         *meView         `json:"me,omitempty"`
	Settle     []int           `json:"legalSettlements,omitempty"`
	Roads      []int           `json:"legalRoads,omitempty"`
	Cities     []int           `json:"legalCities,omitempty"`
	Victims    []string        `json:"victims,omitempty"`
	FreeRoads  int             `json:"freeRoads,omitempty"`
	Offer      *offerView      `json:"offer,omitempty"`
	OffersLeft int             `json:"offersLeft"`
	Bank       map[string]int  `json:"bank"`
	DevLeft    int             `json:"devLeft"`
	Log        []game.Event    `json:"log"`
	Tip        *Tip            `json:"tip,omitempty"`
	WinnerID   string          `json:"winnerId,omitempty"`
	Standings  []game.Standing `json:"standings,omitempty"`
}

func (g *Game) boardView() boardView {
	b := boardView{Robber: g.board.Robber}
	for _, t := range g.board.Tiles {
		res := "desert"
		if t.Res >= 0 {
			res = resKeys[t.Res]
		}
		b.Tiles = append(b.Tiles, tileView{X: 2*t.Q + t.R, Y: 3 * t.R, Res: res, Number: t.Number})
	}
	for i, v := range g.board.Verts {
		b.Verts = append(b.Verts, vertView{X: v.X, Y: v.Y, Owner: g.owner[i], City: g.city[i]})
	}
	for i, e := range g.board.Edges {
		b.Edges = append(b.Edges, edgeView{A: e.A, B: e.B, Owner: g.road[i]})
	}
	for _, h := range g.board.Harbors {
		res := "any"
		if h.Res >= 0 {
			res = resKeys[h.Res]
		}
		e := g.board.Edges[h.Edge]
		b.Harbors = append(b.Harbors, harborView{Res: res, Ratio: h.Ratio, A: e.A, B: e.B})
	}
	return b
}

// Snapshot implements game.Game. Hands and development cards are private.
func (g *Game) Snapshot(viewerID string, showTips bool) any {
	seat := g.seat(viewerID)
	snap := Snapshot{
		GameID: GameID, Phase: g.phase, TurnID: g.players[g.turn].ID, TurnNo: g.turnNo,
		Active: g.ActivePlayerIDs(), Dice: g.dice, Rolled: g.rolled, RollSeq: g.rollSeq, Board: g.boardView(),
		FreeRoads: g.freeRoads, OffersLeft: MaxOffersPerTurn - g.offersThisTurn,
		Bank: bundleMapAll(g.bank), DevLeft: len(g.devDeck), Log: append([]game.Event{}, g.log...),
	}
	for _, a := range snap.Active {
		if a == viewerID {
			snap.IsMyTurn = true
		}
	}
	for i, p := range g.players {
		pv := PlayerView{
			ID: p.ID, Name: p.Name, IsBot: p.IsBot, Seat: i, Cards: p.cards(), DevCards: len(p.Dev),
			Knights: p.Knights, Points: g.publicPoints(i), RoadLen: p.RoadLen,
			Army: g.armyHolder == i, Road: g.roadHolder == i,
			Roads: p.Roads, Settles: p.Settles, Cities: p.Cities, Discard: g.discard[i],
		}
		if g.finished {
			pv.Points = g.VictoryPoints(i)
			for _, d := range p.Dev {
				pv.Dev = append(pv.Dev, devLabel[d.Kind])
			}
		}
		if g.offer != nil && i != g.offer.From && g.offer.Responses[i].Status != RespNone {
			pv.Responded = g.offer.Responses[i].Status
		}
		switch {
		case g.finished || g.cfg.HandView == game.HandOpen:
			pv.Hand = bundleMapAll(p.Res)
		case game.NormalizeHandView(g.cfg.HandView) == game.HandTracked:
			pv.Known, pv.Unknown = bundleMap(g.track[i].Known), g.track[i].Unknown
		}
		snap.Players = append(snap.Players, pv)
	}
	if g.offer != nil {
		o := g.offer
		ov := &offerView{ID: o.ID, FromID: g.players[o.From].ID, Give: bundleMap(o.Give), Want: bundleMap(o.Want)}
		for i, r := range o.Responses {
			if i == o.From || r.Status == RespNone {
				continue
			}
			rv := responseView{PlayerID: g.players[i].ID, Status: r.Status, Auto: r.Auto}
			if r.Status == RespCounter {
				rv.Give, rv.Want = bundleMap(r.Give), bundleMap(r.Want)
			}
			ov.Responses = append(ov.Responses, rv)
		}
		snap.Offer = ov
	}
	if g.phase == PhaseSteal {
		for _, v := range g.victims {
			snap.Victims = append(snap.Victims, g.players[v].ID)
		}
	}
	if g.finished {
		snap.WinnerID = g.players[g.winner].ID
		snap.Standings = g.Standings()
		return snap
	}
	if seat < 0 {
		return snap // spectator: public view only
	}
	p := g.players[seat]
	me := &meView{Seat: seat, Res: bundleMapAll(p.Res), HiddenPoints: g.hiddenPoints(seat), Ratios: map[string]int{}}
	for r := 0; r < NumRes; r++ {
		me.Ratios[resKeys[r]] = g.ratio(seat, r)
	}
	for _, d := range p.Dev {
		me.Dev = append(me.Dev, devView{Kind: d.Kind, Label: devLabel[d.Kind],
			Playable: d.BoughtTurn < g.turnNo && g.playable(seat, d.Kind), New: d.BoughtTurn == g.turnNo})
	}
	snap.Me = me
	if seat == g.turn {
		switch g.phase {
		case PhaseSetupSettle:
			snap.Settle = g.legalSettlements(seat)
		case PhaseSetupRoad, PhaseRoadBuild:
			snap.Roads = g.legalRoads(seat)
		case PhaseMain:
			if g.offer == nil {
				if p.Settles > 0 {
					snap.Settle = g.legalSettlements(seat)
				}
				if p.Roads > 0 {
					snap.Roads = g.legalRoads(seat)
				}
				if p.Cities > 0 {
					snap.Cities = g.legalCities(seat)
				}
			}
		}
		if showTips {
			snap.Tip = g.tipFor(seat)
		}
	}
	return snap
}

func bundleMapAll(b [NumRes]int) map[string]int {
	m := map[string]int{}
	for r, n := range b {
		m[resKeys[r]] = n
	}
	return m
}
