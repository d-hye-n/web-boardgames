package yacht

import (
	"encoding/json"
	"errors"
	"fmt"
	"sort"

	"webboardgames/internal/game"
)

const (
	GameID = "yacht"

	NumDice          = 5
	MaxRollsPerTurn  = 3
	UpperBonusTarget = 63
	UpperBonusPoints = 35
	// YachtBonusPoints is added for every yacht rolled after the Yacht box
	// already holds 50, whichever box it is written in.
	YachtBonusPoints = 50

	// actionTimeout is what the room plays for a turn whose timer ran out.
	actionTimeout = "timeout"

	RulesetClubhouse = "clubhouse" // 아소비 대전 51 기준 (기본)
	RulesetClassic   = "classic"   // 클래식 Yacht 기준
)

func init() {
	game.Register(game.Definition{
		ID:          GameID,
		Order:       1,
		Name:        "Yacht Dice",
		Subtitle:    "요트 다이스",
		Description: "주사위 5개를 최대 3번 굴려 12개의 족보 칸을 채워 최고점을 노리는 클래식 보드게임입니다.",
		MinPlayers:  1,
		MaxPlayers:  8,
		SupportsBot: true,
		BotLevels:   true,
		Duration:    "10-20분",
		Tags:        []string{"주사위", "전략", "실시간", "1-8인"},
		Factory: func(players []game.PlayerInfo, cfg game.Config) (game.Game, error) {
			return New(players, cfg)
		},
		DefaultOptions:   json.RawMessage(`{"mayhem":false}`),
		NormalizeOptions: NormalizeOptions,
		Cards:            cardList(),
		Modes:            map[string]string{mayhemID: "요트 다이스 (아수라장)"},
	})
}

// PlayerScore holds a single player's scoreboard.
type PlayerScore struct {
	ID            string            `json:"id"`
	Name          string            `json:"name"`
	IsBot         bool              `json:"isBot"`
	Scores        map[Category]*int `json:"scores"`
	UpperSubtotal int               `json:"upperSubtotal"`
	UpperBonus    int               `json:"upperBonus"`
	LowerSubtotal int               `json:"lowerSubtotal"`
	Total         int               `json:"total"`
	FilledCount   int               `json:"filledCount"`
	YachtCount    int               `json:"yachtCount"`
	YachtBonus    int               `json:"yachtBonus"`              // extra-yacht bonus total
	AugmentPoints int               `json:"augmentPoints,omitempty"` // points of cards beside the sheet
}

// Game implements the Yacht Dice engine.
type Game struct {
	players   []*PlayerScore
	playerIdx map[string]int
	turnIdx   int
	round     int
	rollsLeft int
	rollCount int
	hasRolled bool
	dice      [NumDice]int
	held      [NumDice]bool
	lastScore *LastScore
	totals    [][]int // by seat: total after each of its turns, for the review
	faces     [6]int  // dice rolled by face
	finished  bool
	rollDieFn func() int
	cfg       game.Config
	ruleset   string
	hardBots  map[string]bool // bot IDs that play the optimal strategy
	mayhem    *mayhem         // 아수라장, or nil
}

// New creates a new Yacht Dice match.
func New(players []game.PlayerInfo, cfg game.Config) (*Game, error) {
	if len(players) < 1 || len(players) > 8 {
		return nil, errors.New("요트 다이스는 1-8명까지 플레이할 수 있습니다")
	}

	ps := make([]*PlayerScore, len(players))
	idx := make(map[string]int, len(players))
	hard := map[string]bool{}
	for i, p := range players {
		if p.IsBot && game.NormalizeBotLevel(p.BotLevel) == game.BotHard {
			hard[p.ID] = true
		}
		scores := make(map[Category]*int, len(AllCategories))
		for _, c := range AllCategories {
			scores[c.ID] = nil
		}
		ps[i] = &PlayerScore{
			ID:     p.ID,
			Name:   p.Name,
			IsBot:  p.IsBot,
			Scores: scores,
		}
		idx[p.ID] = i
	}

	g := &Game{
		players:   ps,
		playerIdx: idx,
		turnIdx:   0,
		round:     1,
		rollsLeft: MaxRollsPerTurn,
		rollDieFn: game.RollDie,
		cfg:       cfg,
		ruleset:   NormalizeRuleset(cfg.Ruleset),
		hardBots:  hard,
		totals:    make([][]int, len(ps)),
	}
	var o Options
	if len(cfg.Options) > 0 {
		if err := json.Unmarshal(cfg.Options, &o); err != nil {
			return nil, errors.New("잘못된 설정입니다")
		}
	}
	// The cards are made for the clubhouse rules.
	if o.Mayhem && g.ruleset == RulesetClubhouse {
		m, err := newMayhem(g)
		if err != nil {
			return nil, err
		}
		g.mayhem = m
		m.begin(g)
	}
	return g, nil
}

// ID returns the game identifier.
func (g *Game) ID() string { return GameID }

// CurrentTurnPlayerID returns the active player's ID, or "" if finished.
func (g *Game) CurrentTurnPlayerID() string {
	if g.finished || len(g.players) == 0 {
		return ""
	}
	return g.players[g.turnIdx].ID
}

// IsFinished reports whether all rounds have completed.
func (g *Game) IsFinished() bool { return g.finished }

// Standings computes sorted rankings with tie-aware ranks.
func (g *Game) Standings() []game.Standing {
	list := make([]game.Standing, len(g.players))
	for i, p := range g.players {
		list[i] = game.Standing{
			PlayerID: p.ID,
			Name:     p.Name,
			Score:    p.Total,
		}
	}
	sort.Slice(list, func(i, j int) bool {
		if list[i].Score != list[j].Score {
			return list[i].Score > list[j].Score
		}
		return list[i].Name < list[j].Name
	})
	for i := range list {
		if i > 0 && list[i].Score == list[i-1].Score {
			list[i].Rank = list[i-1].Rank
		} else {
			list[i].Rank = i + 1
		}
	}
	return list
}

func (g *Game) finishEvent() game.Event {
	st := g.Standings()
	who := "1위: " + st[0].Name
	if tie := game.TieText(st); tie != "" {
		who = tie
	}
	return game.Event{Kind: "finish", PlayerID: st[0].PlayerID, Highlight: true,
		Text: fmt.Sprintf("🎊 게임 종료! %s (%d점)", who, st[0].Score)}
}

// ApplyAction processes roll, hold, and score moves.
func (g *Game) ApplyAction(playerID string, action game.Action) (game.ActionResult, error) {
	if g.finished {
		return game.ActionResult{}, errors.New("이미 종료된 게임입니다")
	}
	if g.mayhem != nil {
		return g.mayhem.apply(g, playerID, action)
	}
	cur := g.players[g.turnIdx]
	if cur.ID != playerID {
		return game.ActionResult{}, errors.New("지금은 당신의 차례가 아닙니다")
	}

	switch action.Type {
	case "roll":
		return g.applyRoll(cur)
	case "toggle_hold":
		var p struct {
			Index int `json:"index"`
		}
		if err := json.Unmarshal(action.Payload, &p); err != nil {
			return game.ActionResult{}, errors.New("잘못된 고정 요청입니다")
		}
		return g.applyToggleHold(cur, p.Index)
	case "set_holds":
		var p struct {
			Held [NumDice]bool `json:"held"`
		}
		if err := json.Unmarshal(action.Payload, &p); err != nil {
			return game.ActionResult{}, errors.New("잘못된 고정 요청입니다")
		}
		return g.applySetHolds(p.Held)
	case "score":
		var p struct {
			Category Category `json:"category"`
		}
		if err := json.Unmarshal(action.Payload, &p); err != nil {
			return game.ActionResult{}, errors.New("잘못된 점수 기록 요청입니다")
		}
		return g.applyScore(cur, p.Category)
	case actionTimeout:
		return g.applyTimeout(cur)
	default:
		return game.ActionResult{}, fmt.Errorf("알 수 없는 액션: %s", action.Type)
	}
}

// TimeoutAction implements game.TimeoutHandler for the current player.
func (g *Game) TimeoutAction(playerID string) (game.Action, bool) {
	if g.finished || g.CurrentTurnPlayerID() != playerID {
		return game.Action{}, false
	}
	return game.Action{Type: actionTimeout}, true
}

// applyTimeout finishes a timed-out turn: roll once more if a roll is left
// (keeping held dice), then record the first open category in display order.
func (g *Game) applyTimeout(cur *PlayerScore) (game.ActionResult, error) {
	_, _ = g.applyRoll(cur) // no rolls left or all dice held: score as is
	if !g.hasRolled {
		return game.ActionResult{}, errors.New("주사위를 굴리지 못했습니다")
	}
	for _, c := range CategoriesForRuleset(g.ruleset) {
		if cur.Scores[c.ID] == nil {
			return g.applyScore(cur, c.ID)
		}
	}
	return game.ActionResult{}, errors.New("기록할 점수 칸이 없습니다")
}

func (g *Game) applyRoll(cur *PlayerScore) (game.ActionResult, error) {
	if g.rollsLeft <= 0 {
		return game.ActionResult{}, errors.New("더 이상 굴릴 수 없습니다. 점수 칸을 선택하세요")
	}
	allHeld := g.hasRolled
	for i := 0; i < NumDice; i++ {
		if !g.hasRolled || !g.held[i] {
			g.dice[i] = g.rollDieFn()
			g.faces[g.dice[i]-1]++
			g.held[i] = false
			allHeld = false
		}
	}
	if allHeld {
		return game.ActionResult{}, errors.New("모든 주사위가 고정되어 있습니다. 고정을 해제한 뒤 굴려주세요")
	}
	g.hasRolled = true
	g.rollsLeft--
	g.rollCount++

	evText := fmt.Sprintf("%s님이 주사위를 굴렸습니다 (남은 기회 %d회)", cur.Name, g.rollsLeft)
	highlight := false
	if ScoreCategory(g.dice, CatYacht) == 50 {
		evText = fmt.Sprintf("🎉 %s님이 YACHT 눈을 굴렸습니다!", cur.Name)
		highlight = true
	}

	// The dice roll for about a second, and the score after the last roll clears
	// them away: a bot must leave time to read them.
	linger := 1
	if g.rollsLeft == 0 {
		linger = 2
	}
	return game.ActionResult{
		Events: []game.Event{{
			Kind:      "roll",
			PlayerID:  cur.ID,
			Text:      evText,
			Highlight: highlight,
		}},
		Linger: linger,
	}, nil
}

func (g *Game) applyToggleHold(cur *PlayerScore, idx int) (game.ActionResult, error) {
	if !g.hasRolled {
		return game.ActionResult{}, errors.New("먼저 주사위를 굴려야 고정할 수 있습니다")
	}
	if g.rollsLeft <= 0 {
		return game.ActionResult{}, errors.New("굴리기 기회를 모두 사용했습니다. 점수 칸을 선택하세요")
	}
	if idx < 0 || idx >= NumDice {
		return game.ActionResult{}, errors.New("유효하지 않은 주사위 위치입니다")
	}
	g.held[idx] = !g.held[idx]
	return game.ActionResult{}, nil
}

func (g *Game) applySetHolds(held [NumDice]bool) (game.ActionResult, error) {
	if !g.hasRolled {
		return game.ActionResult{}, errors.New("먼저 주사위를 굴려야 고정할 수 있습니다")
	}
	if g.rollsLeft <= 0 {
		return game.ActionResult{}, errors.New("굴리기 기회를 모두 사용했습니다")
	}
	g.held = held
	return game.ActionResult{}, nil
}

func (g *Game) applyScore(cur *PlayerScore, cat Category) (game.ActionResult, error) {
	if !g.hasRolled {
		return game.ActionResult{}, errors.New("먼저 주사위를 한 번 이상 굴려주세요")
	}
	meta, ok := categoryMeta(cat, g.ruleset)
	if !ok {
		return game.ActionResult{}, errors.New("존재하지 않는 점수 칸입니다")
	}
	if cur.Scores[cat] != nil {
		return game.ActionResult{}, errors.New("이미 기록한 점수 칸입니다")
	}

	prevBonus := cur.UpperBonus
	extraYacht := yachtBonusDue(cur, g.dice, g.ruleset)
	pts := ScoreCategoryWithRuleset(g.dice, cat, g.ruleset)
	cur.Scores[cat] = &pts
	if cat == CatYacht && pts == 50 {
		cur.YachtCount++
	}
	if extraYacht {
		cur.YachtCount++
		cur.YachtBonus += YachtBonusPoints
	}
	cur.recompute(g.ruleset)
	g.totals[g.turnIdx] = append(g.totals[g.turnIdx], cur.Total)

	g.lastScore = &LastScore{
		PlayerID: cur.ID,
		Category: cat,
		Points:   pts,
	}

	events := []game.Event{}
	switch {
	case cat == CatYacht && pts == 50:
		events = append(events, game.Event{
			Kind:      "yacht",
			PlayerID:  cur.ID,
			Text:      fmt.Sprintf("🏆 %s님 YACHT!! (+50점)", cur.Name),
			Highlight: true,
		})
	case (cat == CatLargeStr || (g.ruleset == RulesetClassic && cat == CatSmallStr)) && pts == 30:
		events = append(events, game.Event{
			Kind:      "score",
			PlayerID:  cur.ID,
			Text:      fmt.Sprintf("✨ %s님 %s 달성 (+30점)", cur.Name, meta.Label),
			Highlight: true,
		})
	default:
		events = append(events, game.Event{
			Kind:     "score",
			PlayerID: cur.ID,
			Text:     fmt.Sprintf("%s님이 %s에 %d점을 기록했습니다", cur.Name, meta.Label, pts),
		})
	}

	if extraYacht {
		events = append(events, game.Event{
			Kind:      "yacht",
			PlayerID:  cur.ID,
			Text:      fmt.Sprintf("🎉 %s님 %d번째 YACHT! 보너스 +%d점", cur.Name, cur.YachtCount, YachtBonusPoints),
			Highlight: true,
		})
	}

	if prevBonus == 0 && cur.UpperBonus > 0 {
		events = append(events, game.Event{
			Kind:      "bonus",
			PlayerID:  cur.ID,
			Text:      fmt.Sprintf("🎁 %s님이 상단 보너스 +%d점을 획득했습니다!", cur.Name, UpperBonusPoints),
			Highlight: true,
		})
	}

	// Advance turn.
	g.hasRolled = false
	g.rollsLeft = MaxRollsPerTurn
	g.dice = [NumDice]int{}
	g.held = [NumDice]bool{}

	g.turnIdx++
	if g.turnIdx >= len(g.players) {
		g.turnIdx = 0
		g.round++
	}

	if g.round > len(AllCategories) {
		g.finished = true
		g.round = len(AllCategories)
		events = append(events, g.finishEvent())
	}

	return game.ActionResult{
		Events:   events,
		Finished: g.finished,
	}, nil
}
