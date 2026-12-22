package splendor

import (
	"errors"
	mrand "math/rand"
	"sort"

	"webboardgames/internal/game"
)

const (
	GameID         = "splendor"
	WinPoints      = 15
	MaxReserved    = 3
	TokenLimit     = 10
	visiblePerTier = 4
)

// Phases of a turn.
const (
	PhaseAction  = "action"  // player chooses one of the four main actions
	PhaseDiscard = "discard" // player holds >10 tokens and must drop some
	PhaseNoble   = "noble"   // player qualifies for 2+ nobles and must pick one
	PhaseDone    = "finished"
)

// PlayerState is one player's board.
type PlayerState struct {
	ID       string  `json:"id"`
	Name     string  `json:"name"`
	IsBot    bool    `json:"isBot"`
	Tokens   [6]int  `json:"-"`
	Bonuses  [5]int  `json:"-"`
	Points   int     `json:"points"`
	Reserved []*Card `json:"-"`
	Cards    int     `json:"cards"` // purchased count (tiebreaker)
	Nobles   int     `json:"nobles"`
}

func (p *PlayerState) tokenTotal() int {
	s := 0
	for _, v := range p.Tokens {
		s += v
	}
	return s
}

// Game is the Splendor engine. Guarded by the owning room's mutex.
type Game struct {
	players      []*PlayerState
	bank         [6]int
	decks        [3][]*Card // draw piles (remaining)
	board        [3][]*Card // face-up cards, length 4 each (nil = empty slot)
	nobles       []*Noble   // available tiles
	turnIdx      int
	startSeat    int
	phase        string
	round        int
	finished     bool
	endTriggered bool
	pendingNoble []int // noble IDs the current player may choose from
	rng          *mrand.Rand
	cfg          game.Config
	pointsBy     [][]int         // by seat: points after each of its turns, for the review; nil in copies
	hardBots     map[string]bool // bots that look ahead (hard.go)
}

// New creates a Splendor match for 2–4 players.
func New(players []game.PlayerInfo, cfg game.Config) (*Game, error) {
	return newWithRng(players, cfg, mrand.New(mrand.NewSource(game.NewSeed())))
}

func newWithRng(players []game.PlayerInfo, cfg game.Config, rng *mrand.Rand) (*Game, error) {
	n := len(players)
	if n < 2 || n > 4 {
		return nil, errors.New("보석 길드는 2~4명이 플레이합니다")
	}
	supply := map[int]int{2: 4, 3: 5, 4: 7}[n]
	g := &Game{phase: PhaseAction, round: 1, rng: rng, cfg: cfg, hardBots: map[string]bool{},
		pointsBy: make([][]int, n)}
	for c := 0; c < nColors; c++ {
		g.bank[c] = supply
	}
	g.bank[Gold] = 5
	for _, p := range players {
		if p.IsBot && game.NormalizeBotLevel(p.BotLevel) == game.BotHard {
			g.hardBots[p.ID] = true
		}
		g.players = append(g.players, &PlayerState{ID: p.ID, Name: p.Name, IsBot: p.IsBot})
	}

	decks := buildDeck()
	for t := 0; t < 3; t++ {
		d := decks[t]
		rng.Shuffle(len(d), func(i, j int) { d[i], d[j] = d[j], d[i] })
		g.board[t] = make([]*Card, visiblePerTier)
		for s := 0; s < visiblePerTier && len(d) > 0; s++ {
			g.board[t][s] = d[0]
			d = d[1:]
		}
		g.decks[t] = d
	}

	allNobles := buildNobles()
	rng.Shuffle(len(allNobles), func(i, j int) { allNobles[i], allNobles[j] = allNobles[j], allNobles[i] })
	g.nobles = allNobles[:n+1]
	return g, nil
}

func init() {
	game.Register(game.Definition{
		ID:          GameID,
		Order:       3,
		Name:        "Gem Guild",
		Subtitle:    "보석 길드",
		Description: "보석 토큰을 모아 개발 카드를 사고, 영구 할인(보너스)과 명성 점수를 쌓아 15점에 먼저 도달하는 엔진 빌딩 게임입니다. 귀족의 방문으로 추가 점수를 노리세요.",
		MinPlayers:  2,
		MaxPlayers:  4,
		SupportsBot: true,
		BotLevels:   true,
		Duration:    "20~40분",
		Tags:        []string{"전략", "엔진빌딩", "2~4인"},
		Factory: func(players []game.PlayerInfo, cfg game.Config) (game.Game, error) {
			return New(players, cfg)
		},
	})
}

// ---- game.Game interface ----

func (g *Game) ID() string       { return GameID }
func (g *Game) IsFinished() bool { return g.finished }

func (g *Game) CurrentTurnPlayerID() string {
	if g.finished {
		return ""
	}
	return g.players[g.turnIdx].ID
}

func (g *Game) idx(id string) int {
	for i, p := range g.players {
		if p.ID == id {
			return i
		}
	}
	return -1
}

func (g *Game) cur() *PlayerState { return g.players[g.turnIdx] }

// Standings: most points, then fewest purchased cards.
func (g *Game) Standings() []game.Standing {
	list := make([]*PlayerState, len(g.players))
	copy(list, g.players)
	sort.SliceStable(list, func(i, j int) bool {
		if list[i].Points != list[j].Points {
			return list[i].Points > list[j].Points
		}
		return list[i].Cards < list[j].Cards
	})
	out := make([]game.Standing, len(list))
	for i, p := range list {
		rank := i + 1
		if i > 0 && p.Points == list[i-1].Points && p.Cards == list[i-1].Cards {
			rank = out[i-1].Rank
		}
		out[i] = game.Standing{Rank: rank, PlayerID: p.ID, Name: p.Name, Score: p.Points}
	}
	return out
}
