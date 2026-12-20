package yacht

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"sort"

	"webboardgames/internal/game"
)

const (
	GameID = "yacht"

	NumDice          = 5
	MaxRollsPerTurn  = 3
	UpperBonusTarget = 63
	UpperBonusPoints = 35

	RulesetClubhouse = "clubhouse" // 아소비 대전 51 기준 (기본)
	RulesetClassic   = "classic"   // 클래식 Yacht 기준
)

// NormalizeRuleset returns a supported ruleset identifier, defaulting to clubhouse.
func NormalizeRuleset(ruleset string) string {
	if ruleset == RulesetClassic {
		return RulesetClassic
	}
	return RulesetClubhouse
}

// RulesetLabel returns the Korean display label for a ruleset.
func RulesetLabel(ruleset string) string {
	if NormalizeRuleset(ruleset) == RulesetClassic {
		return "클래식 룰"
	}
	return "아소비 51 룰"
}

// Category identifies a Yacht Dice scoring row.
type Category string

const (
	CatAces        Category = "aces"
	CatDeuces      Category = "deuces"
	CatThrees      Category = "threes"
	CatFours       Category = "fours"
	CatFives       Category = "fives"
	CatSixes       Category = "sixes"
	CatChoice      Category = "choice"
	CatFourOfAKind Category = "four_of_a_kind"
	CatFullHouse   Category = "full_house"
	CatSmallStr    Category = "small_straight"
	CatLargeStr    Category = "large_straight"
	CatYacht       Category = "yacht"
)

// CategoryMeta defines static UI/rule metadata for each scoring slot.
type CategoryMeta struct {
	ID      Category `json:"id"`
	Label   string   `json:"label"`
	Short   string   `json:"short"`
	Section string   `json:"section"` // "upper" or "lower"
	Rule    string   `json:"rule"`
	Max     int      `json:"max"`
}

// AllCategories lists all 12 Yacht Dice categories in display order.
var AllCategories = []CategoryMeta{
	{ID: CatAces, Label: "Aces (1)", Short: "1", Section: "upper", Rule: "1의 눈 합계", Max: 5},
	{ID: CatDeuces, Label: "Deuces (2)", Short: "2", Section: "upper", Rule: "2의 눈 합계", Max: 10},
	{ID: CatThrees, Label: "Threes (3)", Short: "3", Section: "upper", Rule: "3의 눈 합계", Max: 15},
	{ID: CatFours, Label: "Fours (4)", Short: "4", Section: "upper", Rule: "4의 눈 합계", Max: 20},
	{ID: CatFives, Label: "Fives (5)", Short: "5", Section: "upper", Rule: "5의 눈 합계", Max: 25},
	{ID: CatSixes, Label: "Sixes (6)", Short: "6", Section: "upper", Rule: "6의 눈 합계", Max: 30},
	{ID: CatChoice, Label: "Choice", Short: "CH", Section: "lower", Rule: "주사위 5개 눈의 총합", Max: 30},
	{ID: CatFourOfAKind, Label: "4 of a Kind", Short: "4K", Section: "lower", Rule: "같은 눈 4개 이상이면 5개 총합", Max: 30},
	{ID: CatFullHouse, Label: "Full House", Short: "FH", Section: "lower", Rule: "같은 눈 3개 + 2개로 묶이면 5개 총합 (5개 동일 포함, 최대 30점)", Max: 30},
	{ID: CatSmallStr, Label: "S. Straight", Short: "SS", Section: "lower", Rule: "연속된 눈 4개 이상 (15점 고정)", Max: 15},
	{ID: CatLargeStr, Label: "L. Straight", Short: "LS", Section: "lower", Rule: "연속된 눈 5개 (30점 고정)", Max: 30},
	{ID: CatYacht, Label: "Yacht", Short: "YT", Section: "lower", Rule: "주사위 5개가 모두 같은 눈 (50점 고정)", Max: 50},
}

// ClassicCategories lists all 12 categories under classic Yacht rules.
var ClassicCategories = []CategoryMeta{
	{ID: CatAces, Label: "Ones (1)", Short: "1", Section: "upper", Rule: "1의 눈 합계", Max: 5},
	{ID: CatDeuces, Label: "Twos (2)", Short: "2", Section: "upper", Rule: "2의 눈 합계", Max: 10},
	{ID: CatThrees, Label: "Threes (3)", Short: "3", Section: "upper", Rule: "3의 눈 합계", Max: 15},
	{ID: CatFours, Label: "Fours (4)", Short: "4", Section: "upper", Rule: "4의 눈 합계", Max: 20},
	{ID: CatFives, Label: "Fives (5)", Short: "5", Section: "upper", Rule: "5의 눈 합계", Max: 25},
	{ID: CatSixes, Label: "Sixes (6)", Short: "6", Section: "upper", Rule: "6의 눈 합계", Max: 30},
	{ID: CatChoice, Label: "Choice", Short: "CH", Section: "lower", Rule: "주사위 5개 눈의 총합", Max: 30},
	{ID: CatFourOfAKind, Label: "4 of a Kind", Short: "4K", Section: "lower", Rule: "같은 눈 4개 이상이면 그 4개의 합 (최대 24점)", Max: 24},
	{ID: CatFullHouse, Label: "Full House", Short: "FH", Section: "lower", Rule: "같은 눈 3개 + 다른 눈 2개일 때 총합 (5개 동일 제외)", Max: 28},
	{ID: CatSmallStr, Label: "Little Straight", Short: "LS", Section: "lower", Rule: "정확히 1, 2, 3, 4, 5 (30점 고정)", Max: 30},
	{ID: CatLargeStr, Label: "Big Straight", Short: "BS", Section: "lower", Rule: "정확히 2, 3, 4, 5, 6 (30점 고정)", Max: 30},
	{ID: CatYacht, Label: "Yacht", Short: "YT", Section: "lower", Rule: "주사위 5개가 모두 같은 눈 (50점 고정)", Max: 50},
}

// CategoriesForRuleset returns category definitions matching the given ruleset.
func CategoriesForRuleset(ruleset string) []CategoryMeta {
	if NormalizeRuleset(ruleset) == RulesetClassic {
		return ClassicCategories
	}
	return AllCategories
}

func categoryMeta(cat Category, ruleset string) (CategoryMeta, bool) {
	for _, c := range CategoriesForRuleset(ruleset) {
		if c.ID == cat {
			return c, true
		}
	}
	return CategoryMeta{}, false
}

var upperCategories = []Category{CatAces, CatDeuces, CatThrees, CatFours, CatFives, CatSixes}

func init() {
	game.Register(game.Definition{
		ID:          GameID,
		Name:        "Yacht Dice",
		Subtitle:    "요트 다이스",
		Description: "주사위 5개를 최대 3번 굴려 12개의 족보 칸을 채워 최고점을 노리는 클래식 보드게임입니다.",
		MinPlayers:  1,
		MaxPlayers:  8,
		SupportsBot: true,
		Duration:    "10~20분",
		Tags:        []string{"주사위", "전략", "실시간", "1~8인"},
		Factory: func(players []game.PlayerInfo, cfg game.Config) (game.Game, error) {
			return New(players, cfg)
		},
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
}

// LastScore records the most recently filled cell for highlighting.
type LastScore struct {
	PlayerID string   `json:"playerId"`
	Category Category `json:"category"`
	Points   int      `json:"points"`
}

// Snapshot is the state serialized to clients.
type Snapshot struct {
	GameID           string           `json:"gameId"`
	Ruleset          string           `json:"ruleset"`
	RulesetLabel     string           `json:"rulesetLabel"`
	Phase            string           `json:"phase"` // "playing" | "finished"
	Round            int               `json:"round"`
	TotalRounds      int               `json:"totalRounds"`
	CurrentPlayerID  string            `json:"currentPlayerId"`
	CurrentTurnIdx   int               `json:"currentTurnIdx"`
	RollsLeft        int               `json:"rollsLeft"`
	RollCount        int               `json:"rollCount"`
	HasRolled        bool              `json:"hasRolled"`
	Dice             [NumDice]int      `json:"dice"`
	Held             [NumDice]bool     `json:"held"`
	Players          []PlayerScore     `json:"players"`
	Categories       []CategoryMeta    `json:"categories"`
	PotentialScores  map[Category]int  `json:"potentialScores,omitempty"`
	LastScore        *LastScore        `json:"lastScore,omitempty"`
	Tip              *Tip              `json:"tip,omitempty"`
	Standings        []game.Standing   `json:"standings,omitempty"`
	UpperBonusTarget int               `json:"upperBonusTarget"`
	UpperBonusPoints int               `json:"upperBonusPoints"`
	IsMyTurn         bool              `json:"isMyTurn"`
}

// Game implements the Yacht Dice engine.
type Game struct {
	players    []*PlayerScore
	playerIdx  map[string]int
	turnIdx    int
	round      int
	rollsLeft  int
	rollCount  int
	hasRolled  bool
	dice       [NumDice]int
	held       [NumDice]bool
	lastScore  *LastScore
	finished   bool
	rollDieFn  func() int
	cfg        game.Config
	ruleset    string
}

// New creates a new Yacht Dice match.
func New(players []game.PlayerInfo, cfg game.Config) (*Game, error) {
	if len(players) < 1 || len(players) > 8 {
		return nil, errors.New("요트 다이스는 1~8명까지 플레이할 수 있습니다")
	}

	ps := make([]*PlayerScore, len(players))
	idx := make(map[string]int, len(players))
	for i, p := range players {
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

	return &Game{
		players:   ps,
		playerIdx: idx,
		turnIdx:   0,
		round:     1,
		rollsLeft: MaxRollsPerTurn,
		rollDieFn: cryptoRollDie,
		cfg:       cfg,
		ruleset:   NormalizeRuleset(cfg.Ruleset),
	}, nil
}

func cryptoRollDie() int {
	n, err := rand.Int(rand.Reader, big.NewInt(6))
	if err != nil {
		return 1
	}
	return int(n.Int64()) + 1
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

// ScoreCategory calculates points using the default Clubhouse 51 ruleset.
func ScoreCategory(dice [NumDice]int, cat Category) int {
	return ScoreCategoryWithRuleset(dice, cat, RulesetClubhouse)
}

// ScoreCategoryWithRuleset calculates points for the given dice, category, and ruleset.
func ScoreCategoryWithRuleset(dice [NumDice]int, cat Category, ruleset string) int {
	ruleset = NormalizeRuleset(ruleset)
	var counts [7]int
	sum := 0
	for _, d := range dice {
		if d >= 1 && d <= 6 {
			counts[d]++
		}
		sum += d
	}

	switch cat {
	case CatAces:
		return counts[1] * 1
	case CatDeuces:
		return counts[2] * 2
	case CatThrees:
		return counts[3] * 3
	case CatFours:
		return counts[4] * 4
	case CatFives:
		return counts[5] * 5
	case CatSixes:
		return counts[6] * 6
	case CatChoice:
		return sum
	case CatFourOfAKind:
		for f := 1; f <= 6; f++ {
			if counts[f] >= 4 {
				if ruleset == RulesetClassic {
					return f * 4
				}
				return sum
			}
		}
		return 0
	case CatFullHouse:
		has3, has2, has5 := false, false, false
		for f := 1; f <= 6; f++ {
			if counts[f] == 5 {
				has5 = true
			}
			if counts[f] == 3 {
				has3 = true
			}
			if counts[f] == 2 {
				has2 = true
			}
		}
		if has3 && has2 {
			return sum
		}
		if ruleset == RulesetClubhouse && has5 {
			return sum
		}
		return 0
	case CatSmallStr:
		if ruleset == RulesetClassic {
			if counts[1] == 1 && counts[2] == 1 && counts[3] == 1 && counts[4] == 1 && counts[5] == 1 {
				return 30
			}
			return 0
		}
		if hasConsecutive(counts, 4) {
			return 15
		}
		return 0
	case CatLargeStr:
		if ruleset == RulesetClassic {
			if counts[2] == 1 && counts[3] == 1 && counts[4] == 1 && counts[5] == 1 && counts[6] == 1 {
				return 30
			}
			return 0
		}
		if hasConsecutive(counts, 5) {
			return 30
		}
		return 0
	case CatYacht:
		for f := 1; f <= 6; f++ {
			if counts[f] == 5 {
				return 50
			}
		}
		return 0
	default:
		return 0
	}
}

func hasConsecutive(counts [7]int, need int) bool {
	run := 0
	for f := 1; f <= 6; f++ {
		if counts[f] > 0 {
			run++
			if run >= need {
				return true
			}
		} else {
			run = 0
		}
	}
	return false
}

func (p *PlayerScore) recompute(ruleset string) {
	upper, lower, filled := 0, 0, 0
	for _, meta := range CategoriesForRuleset(ruleset) {
		v := p.Scores[meta.ID]
		if v == nil {
			continue
		}
		filled++
		if meta.Section == "upper" {
			upper += *v
		} else {
			lower += *v
		}
	}
	bonus := 0
	if NormalizeRuleset(ruleset) == RulesetClubhouse && upper >= UpperBonusTarget {
		bonus = UpperBonusPoints
	}
	p.UpperSubtotal = upper
	p.UpperBonus = bonus
	p.LowerSubtotal = lower
	p.Total = upper + bonus + lower
	p.FilledCount = filled
}

// ApplyAction processes roll, hold, and score moves.
func (g *Game) ApplyAction(playerID string, action game.Action) (game.ActionResult, error) {
	if g.finished {
		return game.ActionResult{}, errors.New("이미 종료된 게임입니다")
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
	default:
		return game.ActionResult{}, fmt.Errorf("알 수 없는 액션: %s", action.Type)
	}
}

func (g *Game) applyRoll(cur *PlayerScore) (game.ActionResult, error) {
	if g.rollsLeft <= 0 {
		return game.ActionResult{}, errors.New("더 이상 굴릴 수 없습니다. 점수 칸을 선택하세요")
	}
	allHeld := g.hasRolled
	for i := 0; i < NumDice; i++ {
		if !g.hasRolled || !g.held[i] {
			g.dice[i] = g.rollDieFn()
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

	return game.ActionResult{
		Events: []game.Event{{
			Kind:      "roll",
			PlayerID:  cur.ID,
			Text:      evText,
			Highlight: highlight,
		}},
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
	prevLeader := g.soleLeaderID()
	pts := ScoreCategoryWithRuleset(g.dice, cat, g.ruleset)
	cur.Scores[cat] = &pts
	if cat == CatYacht && pts == 50 {
		cur.YachtCount++
	}
	cur.recompute(g.ruleset)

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

	if prevBonus == 0 && cur.UpperBonus > 0 {
		events = append(events, game.Event{
			Kind:      "bonus",
			PlayerID:  cur.ID,
			Text:      fmt.Sprintf("🎁 %s님이 상단 보너스 +%d점을 획득했습니다!", cur.Name, UpperBonusPoints),
			Highlight: true,
		})
	}

	// Lead change: someone else held sole 1st place, now this player does.
	if len(g.players) > 1 {
		if newLeader := g.soleLeaderID(); newLeader == cur.ID && prevLeader != cur.ID {
			text := fmt.Sprintf("🔥 역전! %s님이 1위로 올라섰습니다!", cur.Name)
			if prevLeader == "" {
				text = fmt.Sprintf("🔥 %s님이 단독 1위로 치고 나갑니다!", cur.Name)
			}
			events = append(events, game.Event{
				Kind:      "lead_change",
				PlayerID:  cur.ID,
				Text:      text,
				Highlight: true,
			})
		}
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
		if g.round == len(AllCategories) {
			events = append(events, game.Event{
				Kind:      "final_round",
				Text:      "⚠️ 마지막 라운드! 남은 한 칸에 모든 걸 거세요.",
				Highlight: true,
			})
		}
	}

	if g.round > len(AllCategories) {
		g.finished = true
		g.round = len(AllCategories)
		standings := g.Standings()
		winner := standings[0]
		events = append(events, game.Event{
			Kind:      "finish",
			PlayerID:  winner.PlayerID,
			Text:      fmt.Sprintf("🎊 게임 종료! 1위: %s (%d점)", winner.Name, winner.Score),
			Highlight: true,
		})
	}

	return game.ActionResult{
		Events:   events,
		Finished: g.finished,
	}, nil
}

// soleLeaderID returns the player alone in 1st place, or "" on a tie.
func (g *Game) soleLeaderID() string {
	best, bestID, tie := -1, "", false
	for _, p := range g.players {
		switch {
		case p.Total > best:
			best, bestID, tie = p.Total, p.ID, false
		case p.Total == best:
			tie = true
		}
	}
	if tie {
		return ""
	}
	return bestID
}

// Snapshot serializes the current state for a viewer.
func (g *Game) Snapshot(viewerID string, showTips bool) any {
	players := make([]PlayerScore, len(g.players))
	for i, p := range g.players {
		cp := make(map[Category]*int, len(p.Scores))
		for k, v := range p.Scores {
			if v != nil {
				val := *v
				cp[k] = &val
			} else {
				cp[k] = nil
			}
		}
		players[i] = PlayerScore{
			ID:            p.ID,
			Name:          p.Name,
			IsBot:         p.IsBot,
			Scores:        cp,
			UpperSubtotal: p.UpperSubtotal,
			UpperBonus:    p.UpperBonus,
			LowerSubtotal: p.LowerSubtotal,
			Total:         p.Total,
			FilledCount:   p.FilledCount,
			YachtCount:    p.YachtCount,
		}
	}

	cats := CategoriesForRuleset(g.ruleset)
	bonusTarget, bonusPts := UpperBonusTarget, UpperBonusPoints
	if g.ruleset == RulesetClassic {
		bonusTarget, bonusPts = 0, 0
	}

	curID := g.CurrentTurnPlayerID()
	snap := Snapshot{
		GameID:           GameID,
		Ruleset:          g.ruleset,
		RulesetLabel:     RulesetLabel(g.ruleset),
		Phase:            "playing",
		Round:            g.round,
		TotalRounds:      len(cats),
		CurrentPlayerID:  curID,
		CurrentTurnIdx:   g.turnIdx,
		RollsLeft:        g.rollsLeft,
		RollCount:        g.rollCount,
		HasRolled:        g.hasRolled,
		Dice:             g.dice,
		Held:             g.held,
		Players:          players,
		Categories:       cats,
		LastScore:        g.lastScore,
		UpperBonusTarget: bonusTarget,
		UpperBonusPoints: bonusPts,
		IsMyTurn:         !g.finished && curID == viewerID,
	}

	if g.finished {
		snap.Phase = "finished"
		snap.Standings = g.Standings()
		return snap
	}

	cur := g.players[g.turnIdx]
	if g.hasRolled {
		pot := make(map[Category]int, len(cats))
		for _, meta := range cats {
			if cur.Scores[meta.ID] == nil {
				pot[meta.ID] = ScoreCategoryWithRuleset(g.dice, meta.ID, g.ruleset)
			}
		}
		snap.PotentialScores = pot
	}

	if showTips && snap.IsMyTurn {
		tip := GenerateTipWithRuleset(cur, g.dice, g.hasRolled, g.rollsLeft, g.ruleset)
		snap.Tip = &tip
	}

	return snap
}
