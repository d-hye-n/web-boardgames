package blinddice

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
	GameID      = "blinddice"
	NumRolled   = 3
	TotalRounds = 12
)

// Phases of a half-turn.
const (
	PhaseFix   = "fix"   // main player keeps 1–3 of the rolled dice
	PhasePick  = "pick"  // both players secretly choose faces
	PhaseScore = "score" // main player records a category
)

// PlayerState is one player's sheet.
type PlayerState struct {
	ID          string            `json:"id"`
	Name        string            `json:"name"`
	IsBot       bool              `json:"isBot"`
	Scores      map[Category]*int `json:"scores"`
	Total       int               `json:"total"`
	TripleUsed  bool              `json:"tripleUsed"`
	FilledCount int               `json:"filledCount"`
}

// TurnRecord is a revealed half-turn for the history log.
type TurnRecord struct {
	Round     int      `json:"round"`
	MainID    string   `json:"mainId"`
	Rolled    [3]int   `json:"rolled"`
	Fixed     []int    `json:"fixed"`
	MainPicks []int    `json:"mainPicks"`
	OppPicks  []int    `json:"oppPicks"`
	Dice      [5]int   `json:"dice"`
	Category  Category `json:"category,omitempty"`
	Points    int      `json:"points"`
}

// Game is the Yacht Duel (blinddice) engine.
type Game struct {
	players   [2]*PlayerState
	mainIdx   int
	round     int
	phase     string
	rolled    [3]int
	fixedIdx  []int
	picks     map[string][]int
	dice      [5]int
	history   []TurnRecord
	finished  bool
	rollDieFn func() int
	hardBots  map[string]bool // bots that play the equilibrium strategy
	rng       *mrand.Rand     // the hard bots' mixing
}

// New creates a match for exactly two players.
func New(players []game.PlayerInfo, _ game.Config) (*Game, error) {
	return newWithRoller(players, cryptoRollDie)
}

func newWithRoller(players []game.PlayerInfo, roll func() int) (*Game, error) {
	if len(players) != 2 {
		return nil, errors.New("요트 듀얼은 2명이 플레이하는 1대1 게임입니다")
	}
	g := &Game{round: 1, rollDieFn: roll, picks: map[string][]int{}, hardBots: map[string]bool{},
		rng: mrand.New(mrand.NewSource(cryptoSeed()))}
	for i, p := range players {
		if p.IsBot && game.NormalizeBotLevel(p.BotLevel) == game.BotHard {
			g.hardBots[p.ID] = true
		}
		sc := make(map[Category]*int, len(Categories))
		for _, m := range Categories {
			sc[m.ID] = nil
		}
		g.players[i] = &PlayerState{ID: p.ID, Name: p.Name, IsBot: p.IsBot, Scores: sc}
	}
	g.startHalfTurn()
	return g, nil
}

func init() {
	game.Register(game.Definition{
		ID:          GameID,
		Order:       2,
		Name:        "Yacht Duel",
		Subtitle:    "요트 듀얼",
		Description: "굴린 주사위 중 일부를 고정하고, 나머지 눈은 두 사람이 몰래 정해 동시에 공개하는 1대1 심리전 주사위 게임입니다.",
		MinPlayers:  2,
		MaxPlayers:  2,
		SupportsBot: true,
		BotLevels:   true,
		Duration:    "15~25분",
		Tags:        []string{"주사위", "심리전", "1대1"},
		Factory: func(players []game.PlayerInfo, cfg game.Config) (game.Game, error) {
			return New(players, cfg)
		},
	})
}

func cryptoSeed() int64 {
	n, err := rand.Int(rand.Reader, big.NewInt(1<<62))
	if err != nil {
		return 1
	}
	return n.Int64()
}

func cryptoRollDie() int {
	n, err := rand.Int(rand.Reader, big.NewInt(6))
	if err != nil {
		return 1
	}
	return int(n.Int64()) + 1
}

func (g *Game) startHalfTurn() {
	for i := range g.rolled {
		g.rolled[i] = g.rollDieFn()
	}
	g.phase = PhaseFix
	g.fixedIdx = nil
	g.picks = map[string][]int{}
	g.dice = [5]int{}
}

func (g *Game) main() *PlayerState { return g.players[g.mainIdx] }
func (g *Game) opp() *PlayerState  { return g.players[1-g.mainIdx] }

func (g *Game) idx(id string) int {
	for i, p := range g.players {
		if p.ID == id {
			return i
		}
	}
	return -1
}

// ID implements game.Game.
func (g *Game) ID() string { return GameID }

// IsFinished implements game.Game.
func (g *Game) IsFinished() bool { return g.finished }

// CurrentTurnPlayerID returns the main player (the one whose sheet is filled).
func (g *Game) CurrentTurnPlayerID() string {
	if g.finished {
		return ""
	}
	return g.main().ID
}

// ActivePlayerIDs lists everyone who still owes an action this phase.
func (g *Game) ActivePlayerIDs() []string {
	if g.finished {
		return nil
	}
	if g.phase == PhasePick {
		var out []string
		for _, p := range []*PlayerState{g.main(), g.opp()} {
			if _, done := g.picks[p.ID]; !done {
				out = append(out, p.ID)
			}
		}
		return out
	}
	return []string{g.main().ID}
}

// needFor returns how many faces the player must choose in the pick phase.
func (g *Game) needFor(id string) int {
	m, o := DiceForFix(len(g.fixedIdx))
	if id == g.main().ID {
		return m
	}
	return o
}

func (g *Game) isActive(id string) bool {
	for _, a := range g.ActivePlayerIDs() {
		if a == id {
			return true
		}
	}
	return false
}

// Standings implements game.Game (ties share a rank).
func (g *Game) Standings() []game.Standing {
	list := []game.Standing{}
	for _, p := range g.players {
		list = append(list, game.Standing{PlayerID: p.ID, Name: p.Name, Score: p.Total})
	}
	sort.SliceStable(list, func(i, j int) bool { return list[i].Score > list[j].Score })
	for i := range list {
		if i > 0 && list[i].Score == list[i-1].Score {
			list[i].Rank = list[i-1].Rank
		} else {
			list[i].Rank = i + 1
		}
	}
	return list
}

// ApplyAction implements game.Game.
func (g *Game) ApplyAction(playerID string, action game.Action) (game.ActionResult, error) {
	if g.finished {
		return game.ActionResult{}, errors.New("이미 종료된 게임입니다")
	}
	if g.idx(playerID) < 0 {
		return game.ActionResult{}, errors.New("이 게임의 참가자가 아닙니다")
	}
	if !g.isActive(playerID) {
		return game.ActionResult{}, errors.New("지금은 행동할 차례가 아닙니다")
	}
	switch action.Type {
	case "fix":
		var p struct {
			Indices []int `json:"indices"`
		}
		if err := json.Unmarshal(action.Payload, &p); err != nil {
			return game.ActionResult{}, errors.New("잘못된 고정 요청입니다")
		}
		return g.applyFix(playerID, p.Indices)
	case "pick":
		var p struct {
			Faces []int `json:"faces"`
		}
		if err := json.Unmarshal(action.Payload, &p); err != nil {
			return game.ActionResult{}, errors.New("잘못된 눈 선택입니다")
		}
		return g.applyPick(playerID, p.Faces)
	case "score":
		var p struct {
			Category Category `json:"category"`
		}
		if err := json.Unmarshal(action.Payload, &p); err != nil {
			return game.ActionResult{}, errors.New("잘못된 점수 기록 요청입니다")
		}
		return g.applyScore(playerID, p.Category)
	}
	return game.ActionResult{}, fmt.Errorf("알 수 없는 액션: %s", action.Type)
}

func (g *Game) applyFix(id string, indices []int) (game.ActionResult, error) {
	if g.phase != PhaseFix {
		return game.ActionResult{}, errors.New("지금은 고정 단계가 아닙니다")
	}
	if len(indices) < 1 || len(indices) > 3 {
		return game.ActionResult{}, errors.New("주사위를 1~3개 골라 고정하세요")
	}
	seen := map[int]bool{}
	for _, i := range indices {
		if i < 0 || i >= NumRolled || seen[i] {
			return game.ActionResult{}, errors.New("유효하지 않은 주사위입니다")
		}
		seen[i] = true
	}
	m := g.main()
	if len(indices) == 3 {
		if m.TripleUsed {
			return game.ActionResult{}, errors.New("3개 고정은 게임당 한 번만 쓸 수 있습니다")
		}
		m.TripleUsed = true
	}
	sorted := append([]int(nil), indices...)
	sort.Ints(sorted)
	g.fixedIdx = sorted
	g.phase = PhasePick
	return game.ActionResult{Events: []game.Event{{
		Kind:     "fix",
		PlayerID: id,
		Text:     fmt.Sprintf("%s님이 %d개를 고정했습니다 (%s)", m.Name, len(sorted), joinFaces(g.fixedFaces())),
	}}}, nil
}

func (g *Game) fixedFaces() []int {
	out := make([]int, 0, len(g.fixedIdx))
	for _, i := range g.fixedIdx {
		out = append(out, g.rolled[i])
	}
	return out
}

func (g *Game) applyPick(id string, faces []int) (game.ActionResult, error) {
	if g.phase != PhasePick {
		return game.ActionResult{}, errors.New("지금은 눈을 고르는 단계가 아닙니다")
	}
	if len(faces) != g.needFor(id) {
		return game.ActionResult{}, fmt.Errorf("주사위 %d개의 눈을 골라야 합니다", g.needFor(id))
	}
	for _, f := range faces {
		if f < 1 || f > 6 {
			return game.ActionResult{}, errors.New("눈은 1~6 사이여야 합니다")
		}
	}
	g.picks[id] = append([]int(nil), faces...)
	if len(g.ActivePlayerIDs()) > 0 {
		return game.ActionResult{Events: []game.Event{{
			Kind:     "picked",
			PlayerID: id,
			Text:     fmt.Sprintf("%s님이 눈을 정했습니다", g.players[g.idx(id)].Name),
		}}}, nil
	}

	// Both submitted: reveal.
	mainPicks, oppPicks := g.picks[g.main().ID], g.picks[g.opp().ID]
	var d [5]int
	k := 0
	for _, f := range append(append(g.fixedFaces(), mainPicks...), oppPicks...) {
		d[k] = f
		k++
	}
	g.dice = d
	g.phase = PhaseScore
	g.history = append(g.history, TurnRecord{
		Round: g.round, MainID: g.main().ID, Rolled: g.rolled, Fixed: g.fixedFaces(),
		MainPicks: mainPicks, OppPicks: oppPicks, Dice: d,
	})
	return game.ActionResult{Events: []game.Event{{
		Kind:     "reveal",
		PlayerID: g.main().ID,
		Text:     fmt.Sprintf("공개: %s (상대가 낸 눈 %s)", joinFaces(d[:]), joinFaces(oppPicks)),
	}}}, nil
}

func (g *Game) applyScore(id string, cat Category) (game.ActionResult, error) {
	if g.phase != PhaseScore {
		return game.ActionResult{}, errors.New("지금은 점수를 기록할 단계가 아닙니다")
	}
	if !validCategory(cat) {
		return game.ActionResult{}, errors.New("존재하지 않는 점수 칸입니다")
	}
	m := g.main()
	if m.Scores[cat] != nil {
		return game.ActionResult{}, errors.New("이미 기록한 점수 칸입니다")
	}
	legal := false
	for _, c := range LegalCategories(m.Scores, g.dice) {
		if c == cat {
			legal = true
		}
	}
	if !legal {
		return game.ActionResult{}, errors.New("조건을 만족하는 칸이 있으면 그 칸 중에서 골라야 합니다")
	}
	pts := Score(g.dice, cat)
	m.Scores[cat] = &pts
	m.recompute()
	if n := len(g.history); n > 0 {
		g.history[n-1].Category = cat
		g.history[n-1].Points = pts
	}
	events := []game.Event{{
		Kind:     "score",
		PlayerID: id,
		Text:     fmt.Sprintf("%s님이 %s에 %d점을 기록했습니다", m.Name, labelOf(cat), pts),
	}}

	// Advance: seat 0 then seat 1 each round.
	if g.mainIdx == 1 {
		g.round++
	}
	g.mainIdx = 1 - g.mainIdx
	if g.round > TotalRounds {
		g.finished = true
		g.round = TotalRounds
		st := g.Standings()
		text := fmt.Sprintf("게임 종료! %s 승리 (%d : %d)", st[0].Name, st[0].Score, st[1].Score)
		if st[0].Score == st[1].Score {
			text = fmt.Sprintf("게임 종료! 무승부 (%d : %d)", st[0].Score, st[1].Score)
		}
		events = append(events, game.Event{Kind: "finish", Text: text, Highlight: true})
		return game.ActionResult{Events: events, Finished: true}, nil
	}
	g.startHalfTurn()
	return game.ActionResult{Events: events}, nil
}

func labelOf(c Category) string {
	for _, m := range Categories {
		if m.ID == c {
			return m.Label
		}
	}
	return string(c)
}

func joinFaces(f []int) string {
	s := ""
	for i, v := range f {
		if i > 0 {
			s += "·"
		}
		s += fmt.Sprint(v)
	}
	return s
}
