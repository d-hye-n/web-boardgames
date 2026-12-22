// Package kamchatka is 캄차카 (Kamchatka), a tile and wildlife drafting puzzle
// for 1–6 players inspired by Randy Flynn's Cascadia and its Landmarks
// expansion (non-commercial fan-made, not the official product).
//
// Four pairs of a habitat tile and an animal lie open. On a turn a player
// takes one pair, adds the tile to their landscape and moves the animal in on
// a tile that suits it. After 20 turns each, five scoring cards say what the
// animals are worth; the longest corridor of each habitat counts as well.
//
// board.go holds a landscape, score.go the scoring cards, scenarios.go the
// solo goals and bot.go the computer players.
package kamchatka

import (
	"encoding/json"
	"errors"
	mrand "math/rand"
	"strings"

	"webboardgames/internal/game"
)

const (
	GameID     = "kamchatka"
	MinPlayers = 1
	MaxPlayers = 6
	Turns      = 20 // per player
	Market     = 4  // open pairs
	supplySize = 5  // pairs of one's own in the fast game
	markFrom   = 5  // a corridor this long may get a landmark
)

// Phases.
const (
	PhaseKeystone = "keystone" // landmarks: everyone picks an extra keystone
	PhasePlay     = "play"
	PhaseDone     = "done"
)

// Scoring card choices.
const (
	CardsFirst  = "first"  // A cards, for a first game
	CardsBase   = "base"   // random A–D
	CardsAll    = "all"    // random A–G
	CardsPick   = "pick"   // Options.Pick
	CardsFamily = "family" // one simple card for all animals
	CardsMiddle = "middle" // the same, a little harder
)

// Options are the lobby settings; the zero value is a first game.
type Options struct {
	Cards      string `json:"cards"`
	Pick       string `json:"pick"`       // five letters, bear to fox
	Extra      bool   `json:"extra"`      // mix in the expansion's tiles and animals
	Landmarks  bool   `json:"landmarks"`  //
	Promo      bool   `json:"promo"`      // more landmark cards
	Fast       bool   `json:"fast"`       // 15 turns plus 5 pairs of one's own
	NoMajority bool   `json:"noMajority"` // no bonus for the longest corridors
	Scenario   int    `json:"scenario"`   // 1–35, 0 = none

	// Info describes the chosen scenario to the lobby; it is written by
	// NormalizeOptions and never read.
	Info *ScenarioInfo `json:"info,omitempty"`
}

// ScenarioInfo is a scenario in words.
type ScenarioInfo struct {
	Cards string   `json:"cards"`
	Total int      `json:"total"`
	Goals []string `json:"goals"`
	Marks []string `json:"marks,omitempty"`
}

// NormalizeOptions parses room options.
func NormalizeOptions(raw json.RawMessage) (json.RawMessage, error) {
	var o Options
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &o); err != nil {
			return nil, errors.New("잘못된 게임 설정입니다")
		}
	}
	switch o.Cards {
	case CardsFirst, CardsBase, CardsAll, CardsPick, CardsFamily, CardsMiddle:
	default:
		o.Cards = CardsFirst
	}
	if len(o.Pick) != Animals || strings.Trim(o.Pick, "ABCDEFG") != "" {
		o.Pick = "AAAAA"
	}
	if o.Scenario < 0 || o.Scenario > len(scenarios) {
		o.Scenario = 0
	}
	o.Info = nil
	if o.Scenario > 0 {
		sc := &scenarios[o.Scenario-1]
		o.Info = &ScenarioInfo{Cards: sc.cards, Total: sc.total, Goals: []string{}}
		for _, g := range sc.goals {
			o.Info.Goals = append(o.Info.Goals, g.text())
		}
		if sc.landmarks() {
			o.Info.Marks = sc.marks[:]
		}
	}
	b, _ := json.Marshal(o)
	return b, nil
}

func parseOptions(raw json.RawMessage) Options {
	var o Options
	if norm, err := NormalizeOptions(raw); err == nil {
		_ = json.Unmarshal(norm, &o)
	}
	return o
}

func init() {
	game.Register(game.Definition{
		ID:               GameID,
		Order:            11,
		Name:             "Kamchatka",
		Subtitle:         "캄차카",
		Description:      "눈 내리는 캄차카에 지형 타일을 이어 붙이고 동물을 불러들이는 퍼즐 게임입니다. 불곰은 둘씩, 연어는 줄지어, 참수리는 멀찍이! 게임마다 바뀌는 점수 카드에 맞춰 나만의 생태계를 꾸며 보세요. 혼자서도 즐길 수 있고, 명소와 시나리오까지 들어 있어요. (캐스캐디아에서 영감을 받은 비영리 팬메이드, 공식 제품 아님)",
		MinPlayers:       MinPlayers,
		MaxPlayers:       MaxPlayers,
		SupportsBot:      true,
		BotLevels:        true,
		Duration:         "20~50분",
		Tags:             []string{"타일 놓기", "퍼즐", "혼자 가능"},
		DefaultOptions:   func() json.RawMessage { b, _ := NormalizeOptions(nil); return b }(),
		NormalizeOptions: NormalizeOptions,
		Factory: func(players []game.PlayerInfo, cfg game.Config) (game.Game, error) {
			return New(players, cfg)
		},
	})
}

// pair is a tile with the animal beside it.
type pair struct {
	tile   *tile
	animal int8
}

type player struct {
	ID    string
	Name  string
	IsBot bool
	Hard  bool

	land   *board
	nature int
	marks  [Habitats]int8 // landmark cards, or none

	supply []pair // fast game: pairs of one's own
	extra  bool   // fast game: may play one of them now

	last    move  // for the animation
	history []int // score after each turn
}

// move is where the last tile and animal went.
type move struct {
	Tile   int `json:"tile"`   // cell, or -1
	Animal int `json:"animal"` // cell, or -1
	Mark   int `json:"mark"`   // habitat, or -1
}

// Game is one match. Player 0 begins.
type Game struct {
	opts    Options
	rng     *mrand.Rand
	botRng  *mrand.Rand
	players []*player
	cards   [Animals]int

	stack  []*tile
	bag    [Animals]int
	market [Market]pair
	keys   []*tile          // keystones on offer
	offer  [Habitats][]int8 // landmark cards on offer

	phase string
	cur   int
	left  int  // turns to come, the current one included
	wiped bool // three of a kind were already sent away this turn

	seq  int // counts actions
	log  []LogLine
	hint *Tip // the suggestion for the current state, once asked for
}

// LogLine is one line of the game log. Seat -1 is the table.
type LogLine struct {
	Seat int    `json:"seat"`
	Text string `json:"text"`
}

// New starts a match.
func New(players []game.PlayerInfo, cfg game.Config) (*Game, error) {
	return newWithSeed(players, game.NewSeed(), parseOptions(cfg.Options))
}

func newWithSeed(infos []game.PlayerInfo, seed int64, opts Options) (*Game, error) {
	n := len(infos)
	if n < MinPlayers || n > MaxPlayers {
		return nil, errors.New("1~6명이 할 수 있습니다")
	}
	if opts.Scenario > 0 {
		opts.Landmarks = scenarios[opts.Scenario-1].landmarks()
		opts.Extra = opts.Scenario > baseScenarios
	}
	opts.Extra = opts.Extra || opts.Landmarks || n > 4
	opts.Promo = opts.Promo && opts.Landmarks && opts.Scenario == 0
	g := &Game{opts: opts, rng: mrand.New(mrand.NewSource(seed)), phase: PhasePlay}
	g.botRng = mrand.New(mrand.NewSource(g.rng.Int63()))
	g.dealCards(n)

	// Tiles and animals.
	pool, sets := allTiles[:baseTiles], len(starters)/2
	for a := range g.bag {
		g.bag[a] = baseTokens
		if opts.Extra {
			g.bag[a] += extraTokens
		}
		if opts.Fast {
			g.bag[a] -= n
		}
	}
	if opts.Extra {
		pool, sets = allTiles, len(starters)
	}
	stack := append([]*tile(nil), pool...)
	g.rng.Shuffle(len(stack), func(i, j int) { stack[i], stack[j] = stack[j], stack[i] })
	begin := g.rng.Perm(sets)
	for i, info := range infos {
		p := &player{
			ID: info.ID, Name: info.Name, IsBot: info.IsBot,
			Hard: !info.IsBot || info.BotLevel == game.BotHard,
			land: newBoard(&starters[begin[i]]),
			last: move{none, none, none},
		}
		for h := range p.marks {
			p.marks[h] = none
		}
		g.players = append(g.players, p)
	}
	if opts.Landmarks {
		// The first keystones in the stack are up for choice.
		rest := stack[:0:0]
		for _, t := range stack {
			if t.key() && len(g.keys) < n {
				g.keys = append(g.keys, t)
			} else {
				rest = append(rest, t)
			}
		}
		stack = rest
		g.rng.Shuffle(len(stack), func(i, j int) { stack[i], stack[j] = stack[j], stack[i] })
		g.phase, g.cur = PhaseKeystone, n-1
	}
	turns := Turns
	if opts.Fast {
		turns -= supplySize
		for _, p := range g.players {
			for a := 0; a < supplySize; a++ {
				p.supply = append(p.supply, pair{stack[0], int8(a)})
				stack = stack[1:]
			}
		}
	}
	g.left = turns * n
	need := Market + g.left - 1
	if n == 1 {
		// Two a turn. A few of the 43 stay unused, as in the rulebook.
		need = 43 - len(g.players[0].supply)
	}
	g.stack = stack[:need]
	for i := range g.market {
		g.market[i] = pair{g.draw(), int8(g.drawAnimal())}
	}
	g.crowd(nil)
	return g, nil
}

func (g *Game) dealCards(n int) {
	letters := "AAAAA"
	switch g.opts.Cards {
	case CardsPick:
		letters = g.opts.Pick
	case CardsBase, CardsAll:
		kinds := cardD + 1
		if g.opts.Cards == CardsAll {
			kinds = CardLetters
		}
		letters = ""
		for range g.cards {
			letters += string(rune('A' + g.rng.Intn(kinds)))
		}
	}
	if s := g.opts.Scenario; s > 0 {
		letters = scenarios[s-1].cards
	}
	for a := range g.cards {
		g.cards[a] = int(letters[a] - 'A')
		if g.opts.Scenario == 0 {
			switch g.opts.Cards {
			case CardsFamily:
				g.cards[a] = cardFamily
			case CardsMiddle:
				g.cards[a] = cardMiddle
			}
		}
	}
	if !g.opts.Landmarks {
		return
	}
	for h := range g.offer {
		if s := g.opts.Scenario; s > 0 {
			for _, c := range scenarios[s-1].marks[h] {
				g.offer[h] = append(g.offer[h], int8(c-'A'))
			}
			continue
		}
		kinds := MarkCards
		if g.opts.Promo {
			kinds = allMarks
		}
		for _, c := range g.rng.Perm(kinds)[:max(2, n)] {
			g.offer[h] = append(g.offer[h], int8(c))
		}
	}
}
