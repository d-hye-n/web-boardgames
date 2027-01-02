// Package island implements 개척의 섬, a 3–4 player game of settling a hex
// island: gather resources from dice rolls, build roads, settlements and
// cities, trade with the bank, harbors and each other, and race to 10 points.
// A non-commercial fan-made game inspired by the board game Catan; no
// official names, card texts or art are used.
package island

import (
	"encoding/json"
	"errors"
	"fmt"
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
	hardBots map[string]bool // bots that look ahead (hard.go)
	botRng   *mrand.Rand     // for hardBots, so that thinking does not change the dice
	spots    [4][5]spotMemo  // bestSpot answers by seat and reach (playouts only)
	boardRev int             // counts builds and robber moves, for spots
	tally    *tally          // for the review; nil in copies (stats.go)
	quiet    bool            // a playout copy (hard.go): no event texts, no hand tracking
	cfg      game.Config
}

// New creates a match for 3–4 players.
func New(players []game.PlayerInfo, cfg game.Config) (*Game, error) {
	return newWithRng(players, cfg, mrand.New(mrand.NewSource(game.NewSeed())))
}

func newWithRng(players []game.PlayerInfo, cfg game.Config, rng *mrand.Rand) (*Game, error) {
	if len(players) < 3 || len(players) > 4 {
		return nil, errors.New("개척의 섬은 3-4명이 플레이합니다")
	}
	g := &Game{board: newBoard(rng), rng: rng, cfg: cfg, armyHolder: -1, roadHolder: -1, winner: -1,
		discard: map[int]int{}}
	for _, p := range players {
		g.players = append(g.players, &Player{ID: p.ID, Name: p.Name, IsBot: p.IsBot,
			Roads: MaxRoads, Settles: MaxSettle, Cities: MaxCities})
	}
	for _, p := range players {
		if p.IsBot && game.NormalizeBotLevel(p.BotLevel) == game.BotHard {
			if g.hardBots == nil {
				g.hardBots, g.botRng = map[string]bool{}, mrand.New(mrand.NewSource(rng.Int63()))
			}
			g.hardBots[p.ID] = true
		}
	}
	g.track = make([]handInfo, len(g.players))
	g.tally = newTally(len(g.players))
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
		Order:       4,
		Name:        "Island Pioneers",
		Subtitle:    "개척의 섬",
		Description: "육각 타일 섬에서 자원을 모으고 길·마을·도시를 지어 먼저 10점을 얻는 3-4인 개척 게임입니다. 은행·항구 교환과 플레이어 간 협상 거래가 핵심이에요.",
		MinPlayers:  3,
		MaxPlayers:  4,
		SupportsBot: true,
		BotLevels:   true,
		Duration:    "40-60분",
		Tags:        []string{"전략", "거래", "3-4인"},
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

// Standings: whoever got to 10 points on their own turn is first, even if that
// move gave the longest road and more points to someone else.
func (g *Game) Standings() []game.Standing {
	var out []game.Standing
	for i, p := range g.players {
		out = append(out, game.Standing{PlayerID: p.ID, Name: p.Name, Score: g.VictoryPoints(i)})
	}
	won := func(s game.Standing) bool { return g.finished && s.PlayerID == g.players[g.winner].ID }
	sort.SliceStable(out, func(i, j int) bool {
		if a, b := won(out[i]), won(out[j]); a || b {
			return a && !b
		}
		return out[i].Score > out[j].Score
	})
	for i := range out {
		if i > 0 && out[i].Score == out[i-1].Score && !won(out[i-1]) {
			out[i].Rank = out[i-1].Rank
		} else {
			out[i].Rank = i + 1
		}
	}
	return out
}

func (g *Game) event(kind string, seat int, highlight bool, format string, args ...any) game.Event {
	if g.quiet {
		return game.Event{}
	}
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
		Offer    int            `json:"offer"` // the one being answered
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
		if p.Offer != 0 && g.offer != nil && p.Offer != g.offer.ID {
			return game.ActionResult{}, errors.New("그 사이 제안이 바뀌었습니다. 새 제안을 보고 답해 주세요")
		}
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
	g.boardRev++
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
	g.boardRev++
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
	g.tallyPoints()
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
	return g.finishIfWon(evs) // a road cut by someone else may have brought the points
}

// finishIfWon ends the game once the player on turn reaches 10 points.
func (g *Game) finishIfWon(evs []game.Event) (game.ActionResult, error) {
	if g.VictoryPoints(g.turn) >= WinPoints {
		g.finished = true
		g.winner = g.turn
		g.phase = PhaseDone
		g.offer = nil
		g.tallyPoints()
		evs = append(evs, g.event("finish", g.turn, true, "🏆 %s님이 %d점으로 승리했습니다!", g.cur().Name, g.VictoryPoints(g.turn)))
	}
	return g.result(evs...)
}
