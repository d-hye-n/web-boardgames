package island

import (
	"encoding/json"
	"fmt"

	"webboardgames/internal/game"
)

// move is a decided action before it is written out as JSON, so that the hard
// bot's playouts can apply it directly.
type move struct {
	typ        string
	at         int // vertex, edge or tile
	seat       int // victim or trade partner
	card       string
	res, res2  int
	give, want [NumRes]int
	to         []int
	accept     bool
}

// action writes the move the way a player's client would send it.
func (g *Game) action(m move) game.Action {
	var v any
	switch m.typ {
	case "place_settlement", "build_settlement", "build_city":
		v = map[string]int{"vertex": m.at}
	case "place_road", "build_road":
		v = map[string]int{"edge": m.at}
	case "move_robber":
		v = map[string]int{"tile": m.at}
	case "steal", "confirm_trade":
		v = map[string]string{"playerId": g.players[m.seat].ID}
	case "play_dev":
		p := map[string]string{"card": m.card}
		if m.card == DevMonopo || m.card == DevPlenty {
			p["res"] = resKeys[m.res]
		}
		if m.card == DevPlenty {
			p["res2"] = resKeys[m.res2]
		}
		v = p
	case "bank_trade":
		v = map[string]string{"res": resKeys[m.res], "get": resKeys[m.res2]}
	case "discard":
		v = map[string]any{"cards": bundleMap(m.give)}
	case "offer":
		var ids []string
		for _, s := range m.to {
			ids = append(ids, g.players[s].ID)
		}
		v = map[string]any{"give": bundleMap(m.give), "want": bundleMap(m.want), "to": ids}
	case "respond":
		if m.give != ([NumRes]int{}) {
			v = map[string]any{"give": bundleMap(m.give), "want": bundleMap(m.want)}
		} else {
			v = map[string]any{"accept": m.accept}
		}
	}
	a := game.Action{Type: m.typ}
	if v != nil {
		a.Payload, _ = json.Marshal(v)
	}
	return a
}

// do applies a move for the seat, without the JSON round trip.
func (g *Game) do(seat int, m move) error {
	var err error
	switch m.typ {
	case "discard":
		_, err = g.discardCards(seat, m.give)
	case "respond":
		_, err = g.respond(seat, m.accept, m.give, m.want)
	case "place_settlement":
		_, err = g.doSetupSettle(m.at)
	case "place_road":
		_, err = g.doSetupRoad(m.at)
	case "roll":
		_, err = g.doRoll()
	case "move_robber":
		_, err = g.doMoveRobber(m.at)
	case "steal":
		_, err = g.doSteal(m.seat)
	case "build_road":
		_, err = g.doBuildRoad(m.at)
	case "build_settlement":
		_, err = g.doBuildSettle(m.at)
	case "build_city":
		_, err = g.doBuildCity(m.at)
	case "buy_dev":
		_, err = g.doBuyDev()
	case "play_dev":
		_, err = g.doPlayDev(m.card, resKeys[m.res], resKeys[m.res2])
	case "bank_trade":
		_, err = g.doBankTrade(resKeys[m.res], resKeys[m.res2])
	case "offer":
		_, err = g.offerTrade(m.give, m.want, m.to)
	case "cancel_offer":
		_, err = g.doCancelOffer()
	case "confirm_trade":
		_, err = g.doConfirmTrade(m.seat)
	case "end_turn":
		_, err = g.doEndTurn()
	default:
		err = fmt.Errorf("unknown move %q", m.typ)
	}
	return err
}

func bundleMap(b [NumRes]int) map[string]int {
	m := map[string]int{}
	for r, n := range b {
		if n > 0 {
			m[resKeys[r]] = n
		}
	}
	return m
}

// production is the seat's expected cards per 36 rolls, by resource.
func (g *Game) production(seat int) [NumRes]float64 {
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
			t := g.board.Tiles[ti]
			if t.Res >= 0 && ti != g.board.Robber {
				out[t.Res] += float64(pips(t.Number)) * mult
			}
		}
	}
	return out
}

// spotValue rates a vertex for the seat: dice odds of its tiles, extra for
// resources the seat does not produce yet, variety, and a useful harbor.
func (g *Game) spotValue(seat, v int) float64 {
	return g.spotWith(g.production(seat), v)
}

// spotWith is spotValue for a known production, for loops over many spots.
func (g *Game) spotWith(prod [NumRes]float64, v int) float64 {
	weight := [NumRes]float64{Wood: 1.1, Brick: 1.1, Sheep: 0.8, Wheat: 1.05, Ore: 1.0}
	val := 0.0
	var seen [NumRes]bool
	for _, ti := range g.board.Verts[v].Tiles {
		t := g.board.Tiles[ti]
		if t.Res < 0 {
			continue
		}
		w := weight[t.Res]
		if prod[t.Res] == 0 {
			w *= 1.3
		}
		p := float64(pips(t.Number))
		if ti == g.board.Robber {
			p *= 0.3
		}
		val += p * w
		if !seen[t.Res] {
			seen[t.Res] = true
			val += 1.2
		}
	}
	if h := g.board.Verts[v].Harbor; h >= 0 {
		hb := g.board.Harbors[h]
		switch {
		case hb.Res < 0:
			val += 1.5
		case prod[hb.Res] >= 5:
			val += 2.5
		default:
			val += 0.5
		}
	}
	return val
}

// bestSpot is the best open vertex the seat could reach within `reach` new
// roads (0: already connected), with the roads it would take.
func (g *Game) bestSpot(seat, reach int) (spot int, val float64, path []int) {
	if !g.quiet || reach >= len(g.spots[0]) {
		return g.findSpot(seat, reach)
	}
	// Playouts ask far more often than anything is built or the robber moves.
	c := &g.spots[seat][reach]
	if c.rev != g.boardRev || c.rev == 0 {
		c.spot, c.val, c.path = g.findSpot(seat, reach)
		c.rev = g.boardRev
	}
	return c.spot, c.val, c.path
}

// spotMemo is a bestSpot answer, good while the board stays at rev.
type spotMemo struct {
	rev, spot int
	val       float64
	path      []int
}

func (g *Game) findSpot(seat, reach int) (spot int, val float64, path []int) {
	spot = -1
	prod := g.production(seat)
	type node struct {
		v, prev, via, dist int // prev is the queue index it was reached from
	}
	var start [64]bool // more than the board's 54 vertices
	var buf [64]node
	queue := buf[:0]
	for v, o := range g.owner {
		if o == seat {
			start[v] = true
		}
	}
	for ei, o := range g.road {
		if o == seat {
			for _, v := range []int{g.board.Edges[ei].A, g.board.Edges[ei].B} {
				if g.owner[v] < 0 || g.owner[v] == seat {
					start[v] = true
				}
			}
		}
	}
	seen := &start
	for v, ok := range start {
		if ok {
			queue = append(queue, node{v: v, prev: -1})
		}
	}
	end := -1
	for i := 0; i < len(queue); i++ {
		n := queue[i]
		if g.canSettleAt(n.v) && (n.dist > 0 || g.touchesOwnRoad(seat, n.v)) {
			// Each extra road costs about one settlement's worth of turns.
			if s := g.spotWith(prod, n.v) - 2.5*float64(n.dist); spot < 0 || s > val {
				spot, val, end = n.v, s, i
			}
		}
		if n.dist >= reach || (g.owner[n.v] >= 0 && g.owner[n.v] != seat) {
			continue
		}
		for _, ei := range g.board.Verts[n.v].Edges {
			if g.road[ei] >= 0 {
				continue
			}
			w := g.board.Edges[ei].other(n.v)
			if seen[w] {
				continue
			}
			seen[w] = true
			queue = append(queue, node{v: w, prev: i, via: ei, dist: n.dist + 1})
		}
	}
	if end >= 0 && queue[end].dist > 0 {
		path = make([]int, queue[end].dist)
		for i := end; queue[i].dist > 0; i = queue[i].prev {
			path[queue[i].dist-1] = queue[i].via
		}
	}
	return spot, val, path
}

func deficit(res, cost [NumRes]int) (missing [NumRes]int, total int) {
	for r := range cost {
		if d := cost[r] - res[r]; d > 0 {
			missing[r] = d
			total += d
		}
	}
	return
}

// goal is what the seat is saving for and where.
type goal struct {
	kind  string // city, settlement, road, dev, ""
	cost  [NumRes]int
	where int // vertex or edge
}

func (g *Game) planGoal(seat int) goal {
	p := g.players[seat]
	opts := make([]goal, 0, 4)
	if p.Cities > 0 {
		best, bv := -1, -1.0
		prod := g.production(seat)
		for _, v := range g.legalCities(seat) {
			if val := g.spotWith(prod, v); val > bv {
				best, bv = v, val
			}
		}
		if best >= 0 {
			opts = append(opts, goal{"city", costCity, best})
		}
	}
	if p.Settles > 0 {
		if spot, _, path := g.bestSpot(seat, 3); spot >= 0 {
			if len(path) == 0 {
				opts = append(opts, goal{"settlement", costSettle, spot})
			} else if p.Roads > 0 {
				opts = append(opts, goal{"road", costRoad, path[0]})
			}
		}
	}
	if len(g.devDeck) > 0 {
		opts = append(opts, goal{"dev", costDev, -1})
	}
	if len(opts) == 0 {
		return goal{}
	}
	// Prefer what is nearest; ties go to the stronger build (list order).
	weight := func(kind string) float64 {
		switch kind {
		case "city":
			return 2.4
		case "settlement":
			return 2.2
		case "road":
			return 1.3
		}
		return 1.0
	}
	best, bs := opts[0], -1.0
	for _, o := range opts {
		_, d := deficit(p.Res, o.cost)
		s := weight(o.kind) / float64(1+d)
		if s > bs {
			best, bs = o, s
		}
	}
	return best
}

// spare is what the seat can give away without hurting its goal.
func spare(res, cost [NumRes]int) [NumRes]int {
	var s [NumRes]int
	for r := range res {
		if d := res[r] - cost[r]; d > 0 {
			s[r] = d
		}
	}
	return s
}

// tradeGain: how much a trade (seat gives `give`, gets `get`) shrinks its
// goal's shortfall; negative if it would cost needed cards.
func (g *Game) tradeGain(seat int, give, get [NumRes]int) int {
	p := g.players[seat]
	if !p.has(give) {
		return -99
	}
	gl := g.planGoal(seat)
	_, before := deficit(p.Res, gl.cost)
	after := p.Res
	for r := range after {
		after[r] += get[r] - give[r]
	}
	_, now := deficit(after, gl.cost)
	return before - now
}

// BotAction implements game.Game.
func (g *Game) BotAction(playerID string) (game.Action, bool) {
	s := g.seat(playerID)
	if g.finished || s < 0 {
		return game.Action{}, false
	}
	if think := g.PrepareBot(playerID); think != nil {
		return think()
	}
	m, ok := g.easyMove(s)
	if !ok {
		return game.Action{}, false
	}
	return g.action(m), true
}

// easyMove is the easy bot's rule, also the way everyone plays in the hard
// bot's playouts.
func (g *Game) easyMove(s int) (move, bool) {
	if g.phase == PhaseDiscard {
		if g.discard[s] > 0 {
			return move{typ: "discard", give: g.discardPlan(s)}, true
		}
		return move{}, false
	}
	if g.offer != nil && s != g.offer.From {
		if g.offer.Responses[s].Status == RespPending {
			return g.botRespond(s)
		}
		return move{}, false
	}
	if s != g.turn {
		return move{}, false
	}
	switch g.phase {
	case PhaseSetupSettle:
		return move{typ: "place_settlement", at: g.setupSpot(s)}, true
	case PhaseSetupRoad:
		return move{typ: "place_road", at: g.setupRoad(s)}, true
	case PhaseRoll:
		if g.playable(s, DevKnight) && g.robberHurts(s) {
			return move{typ: "play_dev", card: DevKnight}, true
		}
		return move{typ: "roll"}, true
	case PhaseRobber:
		return move{typ: "move_robber", at: g.robberTile(s)}, true
	case PhaseSteal:
		return move{typ: "steal", seat: g.stealTarget()}, true
	case PhaseRoadBuild:
		return move{typ: "build_road", at: g.roadToward(s)}, true
	case PhaseMain:
		return g.botMain(s)
	}
	return move{}, false
}

func (g *Game) setupSpot(seat int) int {
	best, bv := -1, -1.0
	for _, v := range g.legalSettlements(seat) {
		if val := g.spotValue(seat, v); val > bv {
			best, bv = v, val
		}
	}
	return best
}

// setupRoad points the free road at the best spot two steps away.
func (g *Game) setupRoad(seat int) int {
	best, bv := -1, -1e9
	for _, ei := range g.legalRoads(seat) {
		u := g.board.Edges[ei].other(g.lastSettle)
		val := -1.0
		for _, w := range g.board.Verts[u].Adj {
			if w != g.lastSettle && g.canSettleAt(w) {
				if sv := g.spotValue(seat, w); sv > val {
					val = sv
				}
			}
		}
		if val > bv {
			best, bv = ei, val
		}
	}
	return best
}

// roadToward picks the next road on the way to the best reachable spot.
func (g *Game) roadToward(seat int) int {
	if _, _, path := g.bestSpot(seat, 4); len(path) > 0 && g.canRoadAt(seat, path[0]) {
		return path[0]
	}
	legal := g.legalRoads(seat)
	if len(legal) == 0 {
		return -1
	}
	return legal[0]
}

func (g *Game) robberHurts(seat int) bool {
	for _, v := range g.board.Tiles[g.board.Robber].Verts {
		if g.owner[v] == seat {
			return true
		}
	}
	return false
}

// robberTile blocks the most production of the leaders, never our own.
func (g *Game) robberTile(seat int) int {
	best, bv := -1, -1e9
	for ti, t := range g.board.Tiles {
		if ti == g.board.Robber {
			continue
		}
		val := 0.0
		for _, v := range t.Verts {
			o := g.owner[v]
			if o < 0 {
				continue
			}
			mult := 1.0
			if g.city[v] {
				mult = 2
			}
			if o == seat {
				val -= 100
				continue
			}
			val += float64(pips(t.Number)) * mult * (1 + float64(g.publicPoints(o))/4)
			if g.players[o].cards() > 0 {
				val += 0.5
			}
		}
		if val > bv {
			best, bv = ti, val
		}
	}
	return best
}

func (g *Game) stealTarget() int {
	best := g.victims[0]
	for _, v := range g.victims {
		if g.publicPoints(v) > g.publicPoints(best) ||
			(g.publicPoints(v) == g.publicPoints(best) && g.players[v].cards() > g.players[best].cards()) {
			best = v
		}
	}
	return best
}

// discardPlan drops cards the goal does not need first.
func (g *Game) discardPlan(seat int) [NumRes]int {
	p := g.players[seat]
	need := g.discard[seat]
	gl := g.planGoal(seat)
	left := p.Res
	var drop [NumRes]int
	for need > 0 {
		pick, pv := -1, -1e9
		for r := 0; r < NumRes; r++ {
			if left[r] == 0 {
				continue
			}
			v := float64(left[r]-gl.cost[r]) + float64(r)*0.01
			if v > pv {
				pick, pv = r, v
			}
		}
		left[pick]--
		drop[pick]++
		need--
	}
	return drop
}

func (g *Game) botRespond(seat int) (move, bool) {
	o := g.offer
	leader := g.publicPoints(o.From) >= WinPoints-3
	// We give what they want and get what they give.
	if !leader && g.tradeGain(seat, o.Want, o.Give) > 0 {
		return move{typ: "respond", accept: true}, true
	}
	// Counter: take what they offer but pay with a card we can spare.
	p := g.players[seat]
	gl := g.planGoal(seat)
	sp := spare(p.Res, gl.cost)
	if !leader {
		gives := 0
		for _, n := range o.Give {
			gives += n
		}
		for r := 0; r < NumRes; r++ {
			if sp[r] >= gives && o.Give[r] == 0 {
				var myGive [NumRes]int
				myGive[r] = gives
				if g.tradeGain(seat, myGive, o.Give) > 0 {
					return move{typ: "respond", give: myGive, want: o.Give}, true
				}
			}
		}
	}
	return move{typ: "respond"}, true
}

func (g *Game) botMain(s int) (move, bool) {
	p := g.players[s]
	if o := g.offer; o != nil {
		for i, r := range o.Responses {
			if (r.Status == RespAccept || r.Status == RespCounter) && g.tradeGain(s, r.Give, r.Want) > 0 &&
				g.players[i].has(r.Want) {
				return move{typ: "confirm_trade", seat: i}, true
			}
		}
		for _, r := range o.Responses {
			if r.Status == RespPending {
				return move{}, false // wait for the answers
			}
		}
		return move{typ: "cancel_offer"}, true
	}

	gl := g.planGoal(s)
	if g.playable(s, DevKnight) && (g.robberHurts(s) || (p.Knights >= 2 && g.armyHolder != s)) {
		return move{typ: "play_dev", card: DevKnight}, true
	}
	if g.playable(s, DevRoads) && gl.kind == "road" {
		return move{typ: "play_dev", card: DevRoads}, true
	}
	missing, short := deficit(p.Res, gl.cost)
	if g.playable(s, DevPlenty) && short > 0 && short <= 2 {
		a, b := -1, -1
		for r, n := range missing {
			for i := 0; i < n; i++ {
				if a < 0 {
					a = r
				}
				b = r
			}
		}
		// Asking for two of one resource needs two of it in the bank.
		if g.bank[a] > 0 && g.bank[b] > 0 && (a != b || g.bank[a] > 1) {
			return move{typ: "play_dev", card: DevPlenty, res: a, res2: b}, true
		}
	}
	if g.playable(s, DevMonopo) && short > 0 {
		for r, n := range missing {
			if n > 0 {
				return move{typ: "play_dev", card: DevMonopo, res: r}, true
			}
		}
	}

	if short == 0 && gl.kind != "" {
		switch gl.kind {
		case "city":
			return move{typ: "build_city", at: gl.where}, true
		case "settlement":
			return move{typ: "build_settlement", at: gl.where}, true
		case "road":
			return move{typ: "build_road", at: gl.where}, true
		case "dev":
			return move{typ: "buy_dev"}, true
		}
	}

	// Bank or harbor: turn spare cards into a missing one.
	if short > 0 {
		sp := spare(p.Res, gl.cost)
		for r, n := range missing {
			if n == 0 || g.bank[r] == 0 {
				continue
			}
			for give := 0; give < NumRes; give++ {
				if give != r && sp[give] >= g.ratio(s, give) {
					return move{typ: "bank_trade", res: give, res2: r}, true
				}
			}
		}
		// Ask the table once a turn: one spare card for one missing.
		if g.offeredTurn != g.turnNo {
			for r, n := range missing {
				if n == 0 {
					continue
				}
				for give := 0; give < NumRes; give++ {
					if give != r && sp[give] > 0 {
						to := g.mayHold(s, r)
						if len(to) == 0 {
							break // nobody can have it: try the next missing resource
						}
						var gv, wt [NumRes]int
						gv[give], wt[r] = 1, 1
						return move{typ: "offer", give: gv, want: wt, to: to}, true
					}
				}
			}
		}
	}

	// Holding too many cards invites the robber: spend on something useful.
	if p.cards() > DiscardAbove {
		if p.has(costDev) && len(g.devDeck) > 0 {
			return move{typ: "buy_dev"}, true
		}
		if p.has(costRoad) && p.Roads > 0 {
			if e := g.roadToward(s); e >= 0 {
				return move{typ: "build_road", at: e}, true
			}
		}
	}
	return move{typ: "end_turn"}, true
}

// TimeoutAction plays for a human whose timer ran out: answers "no" to
// offers, withdraws their own, and otherwise does what a bot would, ending
// the turn instead of building in the main phase.
func (g *Game) TimeoutAction(playerID string) (game.Action, bool) {
	s := g.seat(playerID)
	if s < 0 || g.finished {
		return game.Action{}, false
	}
	if g.offer != nil {
		if s == g.offer.From {
			return game.Action{Type: "cancel_offer"}, true
		}
		return g.action(move{typ: "respond"}), true
	}
	if g.phase == PhaseMain && s == g.turn {
		return game.Action{Type: "end_turn"}, true
	}
	m, ok := g.easyMove(s)
	if !ok {
		return game.Action{}, false
	}
	return g.action(m), true
}

// Tip is advice for the acting player.
type Tip struct {
	Title  string `json:"title"`
	Detail string `json:"detail"`
	Vertex *int   `json:"vertex,omitempty"`
	Edge   *int   `json:"edge,omitempty"`
	Tile   *int   `json:"tile,omitempty"`
}

func (g *Game) tipFor(seat int) *Tip {
	if seat != g.turn {
		return nil
	}
	ip := func(v int) *int { return &v }
	switch g.phase {
	case PhaseSetupSettle:
		v := g.setupSpot(seat)
		return &Tip{Title: "표시된 교차점을 추천해요", Detail: "주사위가 잘 나오는 숫자(6·8·5·9)와 여러 종류의 자원이 만나는 곳이 좋아요.", Vertex: ip(v)}
	case PhaseSetupRoad:
		return &Tip{Title: "다음 마을 자리 쪽으로 길을 놓으세요", Detail: "두 칸 떨어진 좋은 교차점을 향하게 놓으면 곧바로 확장할 수 있어요.", Edge: ip(g.setupRoad(seat))}
	case PhaseRobber:
		return &Tip{Title: "표시된 타일에 도적을 두세요", Detail: "점수가 높은 상대의 생산을 가장 많이 막고, 내 건물은 피하는 자리예요.", Tile: ip(g.robberTile(seat))}
	case PhaseRoll:
		if g.playable(seat, DevKnight) && g.robberHurts(seat) {
			return &Tip{Title: "굴리기 전에 기사를 쓰세요", Detail: "도적이 내 타일을 막고 있어요. 먼저 치우면 이번 주사위부터 자원을 받습니다."}
		}
		return &Tip{Title: "주사위를 굴리세요", Detail: "나온 합과 같은 숫자 타일에 붙은 마을은 자원 1장, 도시는 2장을 받아요. 7이면 도적이 움직입니다."}
	case PhaseMain:
		if g.offer != nil {
			return nil
		}
		p := g.players[seat]
		gl := g.planGoal(seat)
		missing, short := deficit(p.Res, gl.cost)
		label := map[string]string{"city": "도시", "settlement": "마을", "road": "길", "dev": "개척 카드"}[gl.kind]
		if gl.kind == "" {
			return &Tip{Title: "차례를 마치세요", Detail: "지금 할 만한 건설이 없어요."}
		}
		t := &Tip{}
		switch gl.kind {
		case "city", "settlement":
			t.Vertex = ip(gl.where)
		case "road":
			t.Edge = ip(gl.where)
		}
		if short == 0 {
			t.Title = map[string]string{"city": "도시로 업그레이드하세요", "settlement": "마을을 지으세요", "road": "길을 놓으세요", "dev": "개척 카드를 사세요"}[gl.kind]
			t.Detail = "필요한 자원이 다 모였어요. 표시된 자리가 가장 좋아요."
			if gl.kind == "dev" {
				t.Detail = "지을 자리가 마땅치 않을 땐 개척 카드가 점수와 기사로 이어져요."
			}
			return t
		}
		t.Title = fmt.Sprintf("목표: %s (%s 부족)", label, bundleText(missing))
		sp := spare(p.Res, gl.cost)
		for r, n := range missing {
			if n == 0 {
				continue
			}
			for give := 0; give < NumRes; give++ {
				if give != r && sp[give] >= g.ratio(seat, give) {
					t.Detail = fmt.Sprintf("남는 %s %d장을 은행(항구)에서 %s 1장으로 바꿀 수 있어요.", resLabel[give], g.ratio(seat, give), resLabel[r])
					return t
				}
			}
		}
		t.Detail = "남는 자원 1장과 부족한 자원 1장을 바꾸자고 거래를 제안해 보세요."
		return t
	}
	return nil
}

// mayHold lists the other players who could hold resource r, judged only by
// what the table can see (or every card when hands are open).
func (g *Game) mayHold(seat, r int) []int {
	var out []int
	for i, p := range g.players {
		if i == seat {
			continue
		}
		could := p.Res[r] > 0
		if g.cfg.HandView != game.HandOpen {
			could = g.track[i].Known[r] > 0 || g.track[i].Unknown > 0
		}
		if could {
			out = append(out, i)
		}
	}
	return out
}
