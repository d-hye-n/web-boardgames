package island

import (
	"encoding/json"
	"fmt"
	"sort"

	"webboardgames/internal/game"
)

func act(typ string, v any) (game.Action, bool) {
	if v == nil {
		return game.Action{Type: typ}, true
	}
	raw, _ := json.Marshal(v)
	return game.Action{Type: typ, Payload: raw}, true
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
	prod := g.production(seat)
	weight := [NumRes]float64{Wood: 1.1, Brick: 1.1, Sheep: 0.8, Wheat: 1.05, Ore: 1.0}
	val := 0.0
	seen := map[int]bool{}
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
	spot = -1
	type node struct {
		v    int
		path []int
	}
	start := map[int]bool{}
	var queue []node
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
	seen := map[int]bool{}
	for v := range start {
		queue = append(queue, node{v: v})
		seen[v] = true
	}
	sort.Slice(queue, func(i, j int) bool { return queue[i].v < queue[j].v })
	for len(queue) > 0 {
		n := queue[0]
		queue = queue[1:]
		if g.canSettleAt(n.v) && (len(n.path) > 0 || g.touchesOwnRoad(seat, n.v)) {
			// Each extra road costs about one settlement's worth of turns.
			if s := g.spotValue(seat, n.v) - 2.5*float64(len(n.path)); spot < 0 || s > val {
				spot, val, path = n.v, s, n.path
			}
		}
		if len(n.path) >= reach || (g.owner[n.v] >= 0 && g.owner[n.v] != seat) {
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
			queue = append(queue, node{v: w, path: append(append([]int{}, n.path...), ei)})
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
	var opts []goal
	if p.Cities > 0 {
		best, bv := -1, -1.0
		for _, v := range g.legalCities(seat) {
			if val := g.spotValue(seat, v); val > bv {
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
	weight := map[string]float64{"city": 2.4, "settlement": 2.2, "road": 1.3, "dev": 1.0}
	best, bs := opts[0], -1.0
	for _, o := range opts {
		_, d := deficit(p.Res, o.cost)
		s := weight[o.kind] / float64(1+d)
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
	if g.phase == PhaseDiscard {
		if g.discard[s] > 0 {
			return act("discard", map[string]any{"cards": bundleMap(g.discardPlan(s))})
		}
		return game.Action{}, false
	}
	if g.offer != nil && s != g.offer.From {
		if g.offer.Responses[s].Status == RespPending {
			return g.botRespond(s)
		}
		return game.Action{}, false
	}
	if s != g.turn {
		return game.Action{}, false
	}
	switch g.phase {
	case PhaseSetupSettle:
		return act("place_settlement", map[string]int{"vertex": g.setupSpot(s)})
	case PhaseSetupRoad:
		return act("place_road", map[string]int{"edge": g.setupRoad(s)})
	case PhaseRoll:
		if g.playable(s, DevKnight) && g.robberHurts(s) {
			return act("play_dev", map[string]string{"card": DevKnight})
		}
		return act("roll", nil)
	case PhaseRobber:
		return act("move_robber", map[string]int{"tile": g.robberTile(s)})
	case PhaseSteal:
		return act("steal", map[string]string{"playerId": g.players[g.stealTarget()].ID})
	case PhaseRoadBuild:
		return act("build_road", map[string]int{"edge": g.roadToward(s)})
	case PhaseMain:
		return g.botMain(s)
	}
	return game.Action{}, false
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

func (g *Game) botRespond(seat int) (game.Action, bool) {
	o := g.offer
	leader := g.publicPoints(o.From) >= WinPoints-3
	// We give what they want and get what they give.
	if !leader && g.tradeGain(seat, o.Want, o.Give) > 0 {
		return act("respond", map[string]any{"accept": true})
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
					return act("respond", map[string]any{"give": bundleMap(myGive), "want": bundleMap(o.Give)})
				}
			}
		}
	}
	return act("respond", map[string]any{"accept": false})
}

func (g *Game) botMain(s int) (game.Action, bool) {
	p := g.players[s]
	if o := g.offer; o != nil {
		for i, r := range o.Responses {
			if (r.Status == RespAccept || r.Status == RespCounter) && g.tradeGain(s, r.Give, r.Want) > 0 &&
				g.players[i].has(r.Want) {
				return act("confirm_trade", map[string]string{"playerId": g.players[i].ID})
			}
		}
		for _, r := range o.Responses {
			if r.Status == RespPending {
				return game.Action{}, false // wait for the answers
			}
		}
		return act("cancel_offer", nil)
	}

	gl := g.planGoal(s)
	if g.playable(s, DevKnight) && (g.robberHurts(s) || (p.Knights >= 2 && g.armyHolder != s)) {
		return act("play_dev", map[string]string{"card": DevKnight})
	}
	if g.playable(s, DevRoads) && gl.kind == "road" {
		return act("play_dev", map[string]string{"card": DevRoads})
	}
	missing, short := deficit(p.Res, gl.cost)
	if g.playable(s, DevPlenty) && short > 0 && short <= 2 {
		var want []string
		for r, n := range missing {
			for i := 0; i < n; i++ {
				want = append(want, resKeys[r])
			}
		}
		if len(want) == 1 {
			want = append(want, want[0])
		}
		a, b := mustRes(want[0]), mustRes(want[1])
		// Asking for two of one resource needs two of it in the bank.
		if g.bank[a] > 0 && g.bank[b] > 0 && (a != b || g.bank[a] > 1) {
			return act("play_dev", map[string]string{"card": DevPlenty, "res": want[0], "res2": want[1]})
		}
	}
	if g.playable(s, DevMonopo) && short > 0 {
		for r, n := range missing {
			if n > 0 {
				return act("play_dev", map[string]string{"card": DevMonopo, "res": resKeys[r]})
			}
		}
	}

	if short == 0 && gl.kind != "" {
		switch gl.kind {
		case "city":
			return act("build_city", map[string]int{"vertex": gl.where})
		case "settlement":
			return act("build_settlement", map[string]int{"vertex": gl.where})
		case "road":
			return act("build_road", map[string]int{"edge": gl.where})
		case "dev":
			return act("buy_dev", nil)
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
					return act("bank_trade", map[string]string{"res": resKeys[give], "get": resKeys[r]})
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
						return act("offer", map[string]any{"give": bundleMap(gv), "want": bundleMap(wt), "to": to})
					}
				}
			}
		}
	}

	// Holding too many cards invites the robber: spend on something useful.
	if p.cards() > DiscardAbove {
		if p.has(costDev) && len(g.devDeck) > 0 {
			return act("buy_dev", nil)
		}
		if p.has(costRoad) && p.Roads > 0 {
			if e := g.roadToward(s); e >= 0 {
				return act("build_road", map[string]int{"edge": e})
			}
		}
	}
	return act("end_turn", nil)
}

func mustRes(k string) int {
	r, _ := resIndex(k)
	return r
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
			return act("cancel_offer", nil)
		}
		return act("respond", map[string]any{"accept": false})
	}
	if g.phase == PhaseMain && s == g.turn {
		return act("end_turn", nil)
	}
	return g.BotAction(playerID)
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
func (g *Game) mayHold(seat, r int) []string {
	var out []string
	for i, p := range g.players {
		if i == seat {
			continue
		}
		t := g.track[i]
		open := g.cfg.HandView == game.HandOpen
		if (open && p.Res[r] > 0) || (!open && (t.Known[r] > 0 || t.Unknown > 0)) {
			out = append(out, p.ID)
		}
	}
	return out
}
