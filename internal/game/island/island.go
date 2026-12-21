// Package island implements 개척의 섬, a 3–4 player game of settling a hex
// island: gather resources from dice rolls, build roads, settlements and
// cities, trade with the bank, harbors and each other, and race to 10 points.
// A non-commercial fan-made game inspired by the board game Catan; no
// official names, card texts or art are used.
package island

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	mrand "math/rand"
	"sort"

	"webboardgames/internal/game"
)

const (
	GameID       = "island"
	WinPoints    = 10
	BankPerRes   = 19
	MaxRoads     = 15
	MaxSettle    = 5
	MaxCities    = 4
	DiscardAbove = 7 // a 7 makes everyone holding more than this discard half
)

// Phases.
const (
	PhaseSetupSettle = "setup_settlement"
	PhaseSetupRoad   = "setup_road"
	PhaseRoll        = "roll"
	PhaseDiscard     = "discard"
	PhaseRobber      = "robber"
	PhaseSteal       = "steal"
	PhaseMain        = "main"
	PhaseRoadBuild   = "road_building" // placing free roads from a card
	PhaseDone        = "finished"
)

// Development ("개척") cards.
const (
	DevKnight  = "knight"
	DevVP      = "victory"
	DevRoads   = "road_building"
	DevMonopo  = "monopoly"
	DevPlenty  = "plenty"
	numDevKind = 5
)

var devLabel = map[string]string{
	DevKnight: "기사", DevVP: "승리 점수", DevRoads: "길 건설", DevMonopo: "독점", DevPlenty: "풍년",
}

// Building costs.
var (
	costRoad   = [NumRes]int{Wood: 1, Brick: 1}
	costSettle = [NumRes]int{Wood: 1, Brick: 1, Sheep: 1, Wheat: 1}
	costCity   = [NumRes]int{Wheat: 2, Ore: 3}
	costDev    = [NumRes]int{Sheep: 1, Wheat: 1, Ore: 1}
)

// DevCard is a card in a player's hand.
type DevCard struct {
	Kind       string
	BoughtTurn int
}

// Player is one seat's state.
type Player struct {
	ID      string
	Name    string
	IsBot   bool
	Res     [NumRes]int
	Dev     []DevCard
	Knights int // knights played
	Roads   int // pieces left
	Settles int
	Cities  int
	RoadLen int // current longest road
}

func (p *Player) cards() int {
	n := 0
	for _, v := range p.Res {
		n += v
	}
	return n
}

func (p *Player) has(cost [NumRes]int) bool {
	for i, c := range cost {
		if p.Res[i] < c {
			return false
		}
	}
	return true
}

// Game is the engine. Guarded by the owning room's mutex.
type Game struct {
	board   *Board
	players []*Player
	owner   []int  // vertex -> player index, -1
	city    []bool // vertex -> is a city
	road    []int  // edge -> player index, -1
	bank    [NumRes]int
	devDeck []string

	phase            string
	turn             int // seat whose turn it is
	turnNo           int // counts every main turn, for "bought this turn"
	setupOrder       []int
	setupStep        int
	lastSettle       int // vertex placed in setup, the road must touch it
	dice             [2]int
	rollSeq          int // counts rolls so clients can tell a new roll from a repeat
	rolled           bool
	devPlayed        bool
	freeRoads        int
	discard          map[int]int // seat -> cards still to discard
	victims          []int       // seats the robber can steal from
	afterRobberPhase string      // phase to resume after the robber (roll or main)

	armyHolder int // seat or -1
	roadHolder int

	offer          *Offer
	offerSeq       int
	offersThisTurn int
	offeredTurn    int // turnNo of the last offer made, answered or not

	track  []handInfo   // what the table knows of each hand
	hidden []hiddenMove // face-down card moves in the current action

	finished bool
	winner   int
	log      []game.Event
	rng      *mrand.Rand
	cfg      game.Config
}

// New creates a match for 3–4 players.
func New(players []game.PlayerInfo, cfg game.Config) (*Game, error) {
	seed, err := rand.Int(rand.Reader, big.NewInt(1<<62))
	if err != nil {
		return nil, err
	}
	return newWithRng(players, cfg, mrand.New(mrand.NewSource(seed.Int64())))
}

func newWithRng(players []game.PlayerInfo, cfg game.Config, rng *mrand.Rand) (*Game, error) {
	if len(players) < 3 || len(players) > 4 {
		return nil, errors.New("개척의 섬은 3~4명이 플레이합니다")
	}
	g := &Game{board: newBoard(rng), rng: rng, cfg: cfg, armyHolder: -1, roadHolder: -1, winner: -1,
		discard: map[int]int{}}
	for _, p := range players {
		g.players = append(g.players, &Player{ID: p.ID, Name: p.Name, IsBot: p.IsBot,
			Roads: MaxRoads, Settles: MaxSettle, Cities: MaxCities})
	}
	g.track = make([]handInfo, len(g.players))
	g.owner = make([]int, len(g.board.Verts))
	g.city = make([]bool, len(g.board.Verts))
	for i := range g.owner {
		g.owner[i] = -1
	}
	g.road = make([]int, len(g.board.Edges))
	for i := range g.road {
		g.road[i] = -1
	}
	for i := range g.bank {
		g.bank[i] = BankPerRes
	}
	for kind, n := range map[string]int{DevKnight: 14, DevVP: 5, DevRoads: 2, DevMonopo: 2, DevPlenty: 2} {
		for i := 0; i < n; i++ {
			g.devDeck = append(g.devDeck, kind)
		}
	}
	sort.Strings(g.devDeck) // map order is random; sort before the seeded shuffle
	rng.Shuffle(len(g.devDeck), func(i, j int) { g.devDeck[i], g.devDeck[j] = g.devDeck[j], g.devDeck[i] })

	// Random first player, then snake order for the two setup rounds.
	start := rng.Intn(len(players))
	n := len(players)
	for i := 0; i < n; i++ {
		g.setupOrder = append(g.setupOrder, (start+i)%n)
	}
	for i := n - 1; i >= 0; i-- {
		g.setupOrder = append(g.setupOrder, (start+i)%n)
	}
	g.turn = start
	g.phase = PhaseSetupSettle
	return g, nil
}

func init() {
	game.Register(game.Definition{
		ID:          GameID,
		Name:        "Island Pioneers",
		Subtitle:    "개척의 섬",
		Description: "육각 타일 섬에서 자원을 모으고 길·마을·도시를 지어 먼저 10점을 얻는 3~4인 개척 게임입니다. 은행·항구 교환과 플레이어 간 협상 거래가 핵심이에요.",
		MinPlayers:  3,
		MaxPlayers:  4,
		SupportsBot: true,
		Duration:    "40~60분",
		Tags:        []string{"전략", "거래", "3~4인"},
		Factory: func(players []game.PlayerInfo, cfg game.Config) (game.Game, error) {
			return New(players, cfg)
		},
	})
}

// ---------- game.Game plumbing ----------

func (g *Game) ID() string       { return GameID }
func (g *Game) IsFinished() bool { return g.finished }

func (g *Game) CurrentTurnPlayerID() string {
	if g.finished {
		return ""
	}
	return g.players[g.turn].ID
}

// ActivePlayerIDs: discards are simultaneous, and while a trade offer is open
// the other players owe an answer alongside the proposer.
func (g *Game) ActivePlayerIDs() []string {
	if g.finished {
		return nil
	}
	if g.phase == PhaseDiscard {
		var out []string
		for i, p := range g.players {
			if g.discard[i] > 0 {
				out = append(out, p.ID)
			}
		}
		return out
	}
	out := []string{g.players[g.turn].ID}
	if g.phase == PhaseMain && g.offer != nil {
		for i, p := range g.players {
			if i != g.turn && g.offer.Responses[i].Status == RespPending {
				out = append(out, p.ID)
			}
		}
	}
	return out
}

func (g *Game) seat(id string) int {
	for i, p := range g.players {
		if p.ID == id {
			return i
		}
	}
	return -1
}

func (g *Game) cur() *Player { return g.players[g.turn] }

// VictoryPoints counts everything, including hidden victory cards.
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

// Standings ranks by points (hidden ones count once the game is over).
func (g *Game) Standings() []game.Standing {
	var out []game.Standing
	for i, p := range g.players {
		out = append(out, game.Standing{PlayerID: p.ID, Name: p.Name, Score: g.VictoryPoints(i)})
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Score > out[j].Score })
	for i := range out {
		if i > 0 && out[i].Score == out[i-1].Score {
			out[i].Rank = out[i-1].Rank
		} else {
			out[i].Rank = i + 1
		}
	}
	return out
}

func (g *Game) event(kind string, seat int, highlight bool, format string, args ...any) game.Event {
	ev := game.Event{Kind: kind, Text: fmt.Sprintf(format, args...), Highlight: highlight}
	if seat >= 0 {
		ev.PlayerID = g.players[seat].ID
	}
	g.log = append(g.log, ev)
	if len(g.log) > 60 {
		g.log = g.log[len(g.log)-60:]
	}
	return ev
}

// ---------- actions ----------

// ApplyAction implements game.Game.
func (g *Game) ApplyAction(playerID string, action game.Action) (game.ActionResult, error) {
	before := make([][NumRes]int, len(g.players))
	for i, p := range g.players {
		before[i] = p.Res
	}
	res, err := g.apply(playerID, action)
	if err != nil {
		g.hidden = nil
		return res, err
	}
	g.trackHands(before)
	return res, nil
}

func (g *Game) apply(playerID string, action game.Action) (game.ActionResult, error) {
	if g.finished {
		return game.ActionResult{}, errors.New("이미 끝난 게임입니다")
	}
	s := g.seat(playerID)
	if s < 0 {
		return game.ActionResult{}, errors.New("이 게임의 참가자가 아닙니다")
	}
	var p struct {
		Vertex   *int           `json:"vertex"`
		Edge     *int           `json:"edge"`
		Tile     *int           `json:"tile"`
		PlayerID string         `json:"playerId"`
		Card     string         `json:"card"`
		Res      string         `json:"res"`
		Res2     string         `json:"res2"`
		Give     map[string]int `json:"give"`
		Want     map[string]int `json:"want"`
		Get      string         `json:"get"`
		Cards    map[string]int `json:"cards"`
		Accept   *bool          `json:"accept"`
		To       []string       `json:"to"`
	}
	if len(action.Payload) > 0 {
		if err := json.Unmarshal(action.Payload, &p); err != nil {
			return game.ActionResult{}, errors.New("잘못된 요청입니다")
		}
	}
	intOr := func(v *int) int {
		if v == nil {
			return -1
		}
		return *v
	}

	// Answers to someone else's offer and discards may come from any seat.
	switch action.Type {
	case "discard":
		return g.doDiscard(s, p.Cards)
	case "respond":
		return g.doRespond(s, p.Accept, p.Give, p.Want)
	}
	if s != g.turn {
		return game.ActionResult{}, errors.New("지금은 내 차례가 아닙니다")
	}
	switch action.Type {
	case "place_settlement":
		return g.doSetupSettle(intOr(p.Vertex))
	case "place_road":
		return g.doSetupRoad(intOr(p.Edge))
	case "roll":
		return g.doRoll()
	case "move_robber":
		return g.doMoveRobber(intOr(p.Tile))
	case "steal":
		return g.doSteal(g.seat(p.PlayerID))
	case "build_road":
		return g.doBuildRoad(intOr(p.Edge))
	case "build_settlement":
		return g.doBuildSettle(intOr(p.Vertex))
	case "build_city":
		return g.doBuildCity(intOr(p.Vertex))
	case "buy_dev":
		return g.doBuyDev()
	case "play_dev":
		return g.doPlayDev(p.Card, p.Res, p.Res2)
	case "bank_trade":
		return g.doBankTrade(p.Res, p.Get)
	case "offer":
		var to []int
		for _, id := range p.To {
			if t := g.seat(id); t >= 0 {
				to = append(to, t)
			}
		}
		return g.doOffer(p.Give, p.Want, to)
	case "cancel_offer":
		return g.doCancelOffer()
	case "confirm_trade":
		return g.doConfirmTrade(g.seat(p.PlayerID))
	case "end_turn":
		return g.doEndTurn()
	}
	return game.ActionResult{}, fmt.Errorf("알 수 없는 행동: %s", action.Type)
}

func (g *Game) result(evs ...game.Event) (game.ActionResult, error) {
	return game.ActionResult{Events: evs, Finished: g.finished}, nil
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

// ---------- setup ----------

func (g *Game) doSetupSettle(v int) (game.ActionResult, error) {
	if g.phase != PhaseSetupSettle {
		return game.ActionResult{}, errors.New("지금은 마을을 놓는 단계가 아닙니다")
	}
	if !g.canSettleAt(v) {
		return game.ActionResult{}, errors.New("이웃한 교차점에 건물이 없는 빈 교차점에만 지을 수 있습니다")
	}
	p := g.cur()
	g.owner[v] = g.turn
	p.Settles--
	g.lastSettle = v
	text := fmt.Sprintf("%s님이 마을을 세웠습니다", p.Name)
	if g.setupStep >= len(g.players) { // second round: collect from the new spot
		var got []string
		for _, ti := range g.board.Verts[v].Tiles {
			t := g.board.Tiles[ti]
			if t.Res >= 0 && g.bank[t.Res] > 0 {
				g.bank[t.Res]--
				p.Res[t.Res]++
				got = append(got, resLabel[t.Res])
			}
		}
		if len(got) > 0 {
			text += fmt.Sprintf(" (+%s)", joinStr(got))
		}
	}
	g.phase = PhaseSetupRoad
	return g.result(g.event("build", g.turn, false, "%s", text))
}

func (g *Game) doSetupRoad(ei int) (game.ActionResult, error) {
	if g.phase != PhaseSetupRoad {
		return game.ActionResult{}, errors.New("지금은 길을 놓는 단계가 아닙니다")
	}
	if ei < 0 || ei >= len(g.road) || g.road[ei] >= 0 ||
		(g.board.Edges[ei].A != g.lastSettle && g.board.Edges[ei].B != g.lastSettle) {
		return game.ActionResult{}, errors.New("방금 지은 마을에 붙은 빈 길에만 놓을 수 있습니다")
	}
	g.road[ei] = g.turn
	g.cur().Roads--
	ev := g.event("build", g.turn, false, "%s님이 길을 놓았습니다", g.cur().Name)
	g.setupStep++
	if g.setupStep < len(g.setupOrder) {
		g.turn = g.setupOrder[g.setupStep]
		g.phase = PhaseSetupSettle
	} else {
		g.turn = g.setupOrder[0]
		g.startTurn()
	}
	return g.result(ev)
}

func (g *Game) startTurn() {
	g.phase = PhaseRoll
	g.rolled = false
	g.devPlayed = false
	g.offer = nil
	g.offersThisTurn = 0
	g.turnNo++
}

// ---------- rolling ----------

func (g *Game) doRoll() (game.ActionResult, error) {
	if g.phase != PhaseRoll {
		return game.ActionResult{}, errors.New("지금은 주사위를 굴릴 때가 아닙니다")
	}
	g.dice = [2]int{g.rng.Intn(6) + 1, g.rng.Intn(6) + 1}
	g.rollSeq++
	g.rolled = true
	sum := g.dice[0] + g.dice[1]
	evs := []game.Event{g.event("dice", g.turn, sum == 7, "%s님이 주사위 %d (%d+%d)", g.cur().Name, sum, g.dice[0], g.dice[1])}
	if sum == 7 {
		g.discard = map[int]int{}
		for i, p := range g.players {
			if n := p.cards(); n > DiscardAbove {
				g.discard[i] = n / 2
			}
		}
		g.afterRobberPhase = PhaseMain
		if len(g.discard) > 0 {
			g.phase = PhaseDiscard
			evs = append(evs, g.event("info", -1, false, "자원이 %d장을 넘는 사람은 절반을 버립니다", DiscardAbove))
		} else {
			g.phase = PhaseRobber
		}
		return g.result(evs...)
	}
	evs = append(evs, g.produce(sum)...)
	g.phase = PhaseMain
	return g.result(evs...)
}

// produce pays out a roll. If the bank cannot cover every claim on a resource,
// nobody receives it, unless only one player claims it (they get what is left).
func (g *Game) produce(sum int) []game.Event {
	claims := make([][NumRes]int, len(g.players))
	for ti, t := range g.board.Tiles {
		if t.Number != sum || ti == g.board.Robber || t.Res < 0 {
			continue
		}
		for _, v := range t.Verts {
			if o := g.owner[v]; o >= 0 {
				n := 1
				if g.city[v] {
					n = 2
				}
				claims[o][t.Res] += n
			}
		}
	}
	var evs []game.Event
	got := make([][]string, len(g.players))
	for r := 0; r < NumRes; r++ {
		total, claimants := 0, 0
		for i := range g.players {
			if claims[i][r] > 0 {
				total += claims[i][r]
				claimants++
			}
		}
		if total == 0 {
			continue
		}
		if total > g.bank[r] && claimants > 1 {
			evs = append(evs, g.event("info", -1, false, "은행에 %s이(가) 모자라 아무도 받지 못했습니다", resLabel[r]))
			continue
		}
		for i := range g.players {
			n := claims[i][r]
			if n > g.bank[r] {
				n = g.bank[r]
			}
			if n > 0 {
				g.bank[r] -= n
				g.players[i].Res[r] += n
				got[i] = append(got[i], fmt.Sprintf("%s %d", resLabel[r], n))
			}
		}
	}
	for i, list := range got {
		if len(list) > 0 {
			evs = append(evs, g.event("produce", i, false, "%s: %s", g.players[i].Name, joinStr(list)))
		}
	}
	return evs
}

func (g *Game) doDiscard(seat int, cards map[string]int) (game.ActionResult, error) {
	if g.phase != PhaseDiscard || g.discard[seat] == 0 {
		return game.ActionResult{}, errors.New("지금은 버릴 차례가 아닙니다")
	}
	var drop [NumRes]int
	total := 0
	for k, n := range cards {
		r, ok := resIndex(k)
		if !ok || n < 0 {
			return game.ActionResult{}, errors.New("잘못된 자원입니다")
		}
		drop[r] += n
		total += n
	}
	if total != g.discard[seat] {
		return game.ActionResult{}, fmt.Errorf("정확히 %d장을 골라 버려야 합니다", g.discard[seat])
	}
	p := g.players[seat]
	if !p.has(drop) {
		return game.ActionResult{}, errors.New("가진 것보다 많이 버릴 수 없습니다")
	}
	for r, n := range drop {
		p.Res[r] -= n
		g.bank[r] += n
	}
	delete(g.discard, seat)
	ev := g.event("discard", seat, false, "%s님이 자원 %d장을 버렸습니다: %s", p.Name, total, bundleText(drop))
	if len(g.discard) == 0 {
		g.phase = PhaseRobber
	}
	return g.result(ev)
}

// ---------- robber ----------

func (g *Game) doMoveRobber(ti int) (game.ActionResult, error) {
	if g.phase != PhaseRobber {
		return game.ActionResult{}, errors.New("지금은 도적을 옮길 때가 아닙니다")
	}
	if ti < 0 || ti >= len(g.board.Tiles) || ti == g.board.Robber {
		return game.ActionResult{}, errors.New("도적은 다른 타일로 옮겨야 합니다")
	}
	g.board.Robber = ti
	evs := []game.Event{g.event("robber", g.turn, false, "%s님이 도적을 옮겼습니다", g.cur().Name)}
	g.victims = g.robberVictims(ti)
	switch len(g.victims) {
	case 0:
		g.phase = g.afterRobberPhase
	case 1:
		evs = append(evs, g.stealFrom(g.victims[0]))
		g.phase = g.afterRobberPhase
	default:
		g.phase = PhaseSteal
	}
	return g.result(evs...)
}

func (g *Game) robberVictims(ti int) []int {
	seen := map[int]bool{}
	var out []int
	for _, v := range g.board.Tiles[ti].Verts {
		o := g.owner[v]
		if o >= 0 && o != g.turn && !seen[o] && g.players[o].cards() > 0 {
			seen[o] = true
			out = append(out, o)
		}
	}
	sort.Ints(out)
	return out
}

func (g *Game) doSteal(victim int) (game.ActionResult, error) {
	if g.phase != PhaseSteal {
		return game.ActionResult{}, errors.New("지금은 빼앗을 상대를 고를 때가 아닙니다")
	}
	ok := false
	for _, v := range g.victims {
		ok = ok || v == victim
	}
	if !ok {
		return game.ActionResult{}, errors.New("도적 타일에 건물이 있고 자원이 있는 상대만 고를 수 있습니다")
	}
	ev := g.stealFrom(victim)
	g.phase = g.afterRobberPhase
	return g.result(ev)
}

func (g *Game) stealFrom(victim int) game.Event {
	vp := g.players[victim]
	n := g.rng.Intn(vp.cards())
	for r := 0; r < NumRes; r++ {
		if n < vp.Res[r] {
			vp.Res[r]--
			g.cur().Res[r]++
			g.hidden = append(g.hidden, hiddenMove{from: victim, to: g.turn, res: r})
			break
		}
		n -= vp.Res[r]
	}
	return g.event("steal", g.turn, false, "%s님이 %s님의 자원 1장을 빼앗았습니다", g.cur().Name, vp.Name)
}

// ---------- building ----------

func (g *Game) mainOnly() error {
	if g.phase != PhaseMain {
		return errors.New("지금은 그 행동을 할 수 없습니다")
	}
	if g.offer != nil {
		return errors.New("열려 있는 거래 제안을 먼저 마무리하세요")
	}
	return nil
}

func (g *Game) pay(cost [NumRes]int) {
	p := g.cur()
	for r, c := range cost {
		p.Res[r] -= c
		g.bank[r] += c
	}
}

func (g *Game) doBuildRoad(ei int) (game.ActionResult, error) {
	free := g.phase == PhaseRoadBuild
	if !free {
		if err := g.mainOnly(); err != nil {
			return game.ActionResult{}, err
		}
	}
	p := g.cur()
	if p.Roads == 0 {
		return game.ActionResult{}, errors.New("남은 길이 없습니다")
	}
	if !free && !p.has(costRoad) {
		return game.ActionResult{}, errors.New("나무 1, 흙 1이 필요합니다")
	}
	if !g.canRoadAt(g.turn, ei) {
		return game.ActionResult{}, errors.New("내 길이나 건물에 이어지는 빈 길에만 지을 수 있습니다")
	}
	if !free {
		g.pay(costRoad)
	}
	g.road[ei] = g.turn
	p.Roads--
	evs := []game.Event{g.event("build", g.turn, false, "%s님이 길을 지었습니다", p.Name)}
	if free {
		g.freeRoads--
		if g.freeRoads == 0 || p.Roads == 0 || len(g.legalRoads(g.turn)) == 0 {
			g.freeRoads = 0
			g.phase = PhaseMain
		}
	}
	evs = append(evs, g.updateLongestRoad()...)
	return g.finishIfWon(evs)
}

func (g *Game) doBuildSettle(v int) (game.ActionResult, error) {
	if err := g.mainOnly(); err != nil {
		return game.ActionResult{}, err
	}
	p := g.cur()
	if p.Settles == 0 {
		return game.ActionResult{}, errors.New("남은 마을이 없습니다")
	}
	if !p.has(costSettle) {
		return game.ActionResult{}, errors.New("나무·흙·양털·밀이 1개씩 필요합니다")
	}
	if !g.canSettleAt(v) || !g.touchesOwnRoad(g.turn, v) {
		return game.ActionResult{}, errors.New("내 길과 이어지고 이웃 교차점이 비어 있는 곳에만 지을 수 있습니다")
	}
	g.pay(costSettle)
	g.owner[v] = g.turn
	p.Settles--
	evs := []game.Event{g.event("build", g.turn, false, "%s님이 마을을 지었습니다", p.Name)}
	evs = append(evs, g.updateLongestRoad()...) // a new settlement can cut a rival's road
	return g.finishIfWon(evs)
}

func (g *Game) doBuildCity(v int) (game.ActionResult, error) {
	if err := g.mainOnly(); err != nil {
		return game.ActionResult{}, err
	}
	p := g.cur()
	if p.Cities == 0 {
		return game.ActionResult{}, errors.New("남은 도시가 없습니다")
	}
	if !p.has(costCity) {
		return game.ActionResult{}, errors.New("밀 2, 철 3이 필요합니다")
	}
	if v < 0 || v >= len(g.owner) || g.owner[v] != g.turn || g.city[v] {
		return game.ActionResult{}, errors.New("내 마을만 도시로 바꿀 수 있습니다")
	}
	g.pay(costCity)
	g.city[v] = true
	p.Cities--
	p.Settles++
	return g.finishIfWon([]game.Event{g.event("build", g.turn, false, "%s님이 마을을 도시로 키웠습니다", p.Name)})
}

func (g *Game) doBuyDev() (game.ActionResult, error) {
	if err := g.mainOnly(); err != nil {
		return game.ActionResult{}, err
	}
	p := g.cur()
	if len(g.devDeck) == 0 {
		return game.ActionResult{}, errors.New("개척 카드가 다 떨어졌습니다")
	}
	if !p.has(costDev) {
		return game.ActionResult{}, errors.New("양털·밀·철이 1개씩 필요합니다")
	}
	g.pay(costDev)
	card := g.devDeck[0]
	g.devDeck = g.devDeck[1:]
	p.Dev = append(p.Dev, DevCard{Kind: card, BoughtTurn: g.turnNo})
	return g.finishIfWon([]game.Event{g.event("dev", g.turn, false, "%s님이 개척 카드를 샀습니다", p.Name)})
}

// playable reports whether the seat may play a card of this kind now.
func (g *Game) playable(seat int, kind string) bool {
	if kind == DevVP || seat != g.turn || g.devPlayed || g.offer != nil {
		return false
	}
	if g.phase != PhaseMain && !(g.phase == PhaseRoll && kind == DevKnight) {
		return false
	}
	for _, d := range g.players[seat].Dev {
		if d.Kind == kind && d.BoughtTurn < g.turnNo {
			return true
		}
	}
	return false
}

func (g *Game) doPlayDev(kind, res, res2 string) (game.ActionResult, error) {
	if !g.playable(g.turn, kind) {
		return game.ActionResult{}, errors.New("지금 쓸 수 있는 카드가 아닙니다 (산 차례에는 못 쓰고, 한 차례에 1장)")
	}
	p := g.cur()
	var evs []game.Event
	switch kind {
	case DevKnight:
		evs = append(evs, g.event("dev", g.turn, false, "%s님이 기사 카드를 썼습니다", p.Name))
		p.Knights++
		evs = append(evs, g.updateArmy()...)
		g.afterRobberPhase = g.phase // back to rolling, or to the main phase
		g.phase = PhaseRobber
	case DevRoads:
		if p.Roads == 0 || len(g.legalRoads(g.turn)) == 0 {
			return game.ActionResult{}, errors.New("지금은 길을 지을 곳이 없습니다")
		}
		evs = append(evs, g.event("dev", g.turn, false, "%s님이 길 건설 카드를 썼습니다 (길 2개 무료)", p.Name))
		g.freeRoads = 2
		g.phase = PhaseRoadBuild
	case DevMonopo:
		r, ok := resIndex(res)
		if !ok {
			return game.ActionResult{}, errors.New("독점할 자원을 고르세요")
		}
		total := 0
		for i, o := range g.players {
			if i != g.turn {
				total += o.Res[r]
				p.Res[r] += o.Res[r]
				o.Res[r] = 0
			}
		}
		evs = append(evs, g.event("dev", g.turn, true, "%s님이 독점! 모두의 %s %d장을 가져갔습니다", p.Name, resLabel[r], total))
	case DevPlenty:
		r1, ok1 := resIndex(res)
		r2, ok2 := resIndex(res2)
		if !ok1 || !ok2 {
			return game.ActionResult{}, errors.New("받을 자원 2개를 고르세요")
		}
		need := [NumRes]int{}
		need[r1]++
		need[r2]++
		for r, n := range need {
			if g.bank[r] < n {
				return game.ActionResult{}, fmt.Errorf("은행에 %s이(가) 부족합니다", resLabel[r])
			}
		}
		for r, n := range need {
			g.bank[r] -= n
			p.Res[r] += n
		}
		evs = append(evs, g.event("dev", g.turn, false, "%s님이 풍년 카드로 %s, %s을(를) 받았습니다", p.Name, resLabel[r1], resLabel[r2]))
	default:
		return game.ActionResult{}, errors.New("알 수 없는 카드입니다")
	}
	for i, d := range p.Dev {
		if d.Kind == kind && d.BoughtTurn < g.turnNo {
			p.Dev = append(p.Dev[:i], p.Dev[i+1:]...)
			break
		}
	}
	g.devPlayed = true
	return g.finishIfWon(evs)
}

// ---------- trading with the bank ----------

// ratio is the best bank rate for giving resource r.
func (g *Game) ratio(seat, r int) int {
	best := 4
	for v, o := range g.owner {
		if o != seat || g.board.Verts[v].Harbor < 0 {
			continue
		}
		h := g.board.Harbors[g.board.Verts[v].Harbor]
		if h.Res == r && h.Ratio < best {
			best = h.Ratio
		}
		if h.Res < 0 && h.Ratio < best {
			best = h.Ratio
		}
	}
	return best
}

func (g *Game) doBankTrade(give, get string) (game.ActionResult, error) {
	if err := g.mainOnly(); err != nil {
		return game.ActionResult{}, err
	}
	rg, ok1 := resIndex(give)
	rw, ok2 := resIndex(get)
	if !ok1 || !ok2 || rg == rw {
		return game.ActionResult{}, errors.New("주고받을 자원을 서로 다르게 고르세요")
	}
	n := g.ratio(g.turn, rg)
	p := g.cur()
	if p.Res[rg] < n {
		return game.ActionResult{}, fmt.Errorf("%s %d장이 필요합니다", resLabel[rg], n)
	}
	if g.bank[rw] == 0 {
		return game.ActionResult{}, fmt.Errorf("은행에 %s이(가) 없습니다", resLabel[rw])
	}
	p.Res[rg] -= n
	g.bank[rg] += n
	g.bank[rw]--
	p.Res[rw]++
	return g.result(g.event("trade", g.turn, false, "%s님이 %s %d장을 %s 1장으로 바꿨습니다", p.Name, resLabel[rg], n, resLabel[rw]))
}

// ---------- end of turn and scoring ----------

func (g *Game) doEndTurn() (game.ActionResult, error) {
	if g.phase != PhaseMain {
		return game.ActionResult{}, errors.New("지금은 차례를 마칠 수 없습니다")
	}
	evs := []game.Event{}
	if g.offer != nil {
		g.offer = nil
		evs = append(evs, g.event("trade", g.turn, false, "거래 제안이 취소되었습니다"))
	}
	g.turn = (g.turn + 1) % len(g.players)
	g.startTurn()
	return g.result(evs...)
}

// finishIfWon ends the game once the player on turn reaches 10 points.
func (g *Game) finishIfWon(evs []game.Event) (game.ActionResult, error) {
	if g.VictoryPoints(g.turn) >= WinPoints {
		g.finished = true
		g.winner = g.turn
		g.phase = PhaseDone
		g.offer = nil
		evs = append(evs, g.event("finish", g.turn, true, "🏆 %s님이 %d점으로 승리했습니다!", g.cur().Name, g.VictoryPoints(g.turn)))
	}
	return g.result(evs...)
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
	used := make([]bool, len(g.road))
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

func joinStr(xs []string) string {
	s := ""
	for i, x := range xs {
		if i > 0 {
			s += ", "
		}
		s += x
	}
	return s
}
