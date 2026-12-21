// Package bwduel is 흑백 숫자 대결 (Black & White Duel), a 1-on-1 bluffing
// game inspired by '구룡투' from the TV show 더 지니어스 (non-commercial
// fan-made, not an official product).
//
// Each player holds tiles 1–9: odd numbers are black, even numbers white.
// Every round the leader plays a tile face down; the other player sees only
// its colour and answers with a tile of their own. The higher number wins the
// round, but the numbers stay secret: only the result is announced. The
// winner leads the next round. First to 5 wins (or the most after 9 rounds).
package bwduel

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	mrand "math/rand"

	"webboardgames/internal/game"
)

const (
	GameID    = "bwduel"
	NumTiles  = 9
	WinTarget = 5
)

// Phases.
const (
	PhaseLead   = "lead"
	PhaseFollow = "follow"
	PhaseDone   = "done"
)

// Colours: odd numbers are black, even numbers white.
const (
	Black = 0
	White = 1
)

func colorOf(n int) int {
	if n%2 == 1 {
		return Black
	}
	return White
}

func colorName(c int) string {
	if c == Black {
		return "흑"
	}
	return "백"
}

// Round is one played round.
type Round struct {
	Leader int    `json:"leader"`
	Tiles  [2]int `json:"tiles"`  // by seat
	Winner int    `json:"winner"` // seat, -1 = draw
}

type seat struct {
	ID    string
	Name  string
	IsBot bool
	Hard  bool               // bot level: look-ahead with weighted inference (brain.go)
	Hand  [NumTiles + 1]bool // Hand[n]: still holds tile n
	Wins  int
}

// Game is the engine.
type Game struct {
	p        [2]*seat
	phase    string
	leader   int
	leadTile int
	history  []Round
	log      []string
	rng      *mrand.Rand
}

func init() {
	game.Register(game.Definition{
		ID:          GameID,
		Order:       9,
		Name:        "Black & White Duel",
		Subtitle:    "흑백 숫자 대결",
		Description: "1~9 숫자 타일을 한 장씩 내서 큰 수가 이기는 1대1 심리전입니다. 홀수는 흑, 짝수는 백이라 상대가 낸 타일의 색만 보고 대응해야 하고, 숫자는 끝까지 공개되지 않아요. 먼저 5승하면 승리. (더 지니어스 '구룡투'에서 영감을 받은 비영리 팬메이드, 공식 제품 아님)",
		MinPlayers:  2,
		MaxPlayers:  2,
		SupportsBot: true,
		BotLevels:   true,
		Duration:    "5~10분",
		Tags:        []string{"심리전", "추리", "1대1"},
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

// New starts a match.
func New(players []game.PlayerInfo, _ game.Config) (*Game, error) {
	return newWithSeed(players, cryptoSeed())
}

func newWithSeed(players []game.PlayerInfo, seed int64) (*Game, error) {
	if len(players) != 2 {
		return nil, errors.New("흑백 숫자 대결은 2명이 하는 1대1 게임입니다")
	}
	g := &Game{rng: mrand.New(mrand.NewSource(seed)), phase: PhaseLead}
	for i, pi := range players {
		s := &seat{ID: pi.ID, Name: pi.Name, IsBot: pi.IsBot, Hard: pi.IsBot && game.NormalizeBotLevel(pi.BotLevel) == game.BotHard}
		for n := 1; n <= NumTiles; n++ {
			s.Hand[n] = true
		}
		g.p[i] = s
	}
	g.leader = g.rng.Intn(2)
	g.logf("⚫⚪ 게임 시작! %s님이 먼저 냅니다.", g.p[g.leader].Name)
	return g, nil
}

func (g *Game) logf(format string, a ...any) {
	g.log = append(g.log, fmt.Sprintf(format, a...))
}

func (g *Game) seatOf(id string) int {
	for i, s := range g.p {
		if s.ID == id {
			return i
		}
	}
	return -1
}

// ID implements game.Game.
func (g *Game) ID() string { return GameID }

// IsFinished implements game.Game.
func (g *Game) IsFinished() bool { return g.phase == PhaseDone }

func (g *Game) actor() int {
	if g.phase == PhaseFollow {
		return 1 - g.leader
	}
	return g.leader
}

// CurrentTurnPlayerID implements game.Game.
func (g *Game) CurrentTurnPlayerID() string {
	if g.phase == PhaseDone {
		return ""
	}
	return g.p[g.actor()].ID
}

// Standings implements game.Game (a draw shares rank 1).
func (g *Game) Standings() []game.Standing {
	a, b := 0, 1
	if g.p[1].Wins > g.p[0].Wins {
		a, b = 1, 0
	}
	rb := 2
	if g.p[a].Wins == g.p[b].Wins {
		rb = 1
	}
	return []game.Standing{
		{Rank: 1, PlayerID: g.p[a].ID, Name: g.p[a].Name, Score: g.p[a].Wins},
		{Rank: rb, PlayerID: g.p[b].ID, Name: g.p[b].Name, Score: g.p[b].Wins},
	}
}

// ApplyAction implements game.Game. The only move is "play" {tile}.
func (g *Game) ApplyAction(playerID string, a game.Action) (game.ActionResult, error) {
	if g.phase == PhaseDone {
		return game.ActionResult{}, errors.New("이미 끝난 게임입니다")
	}
	s := g.seatOf(playerID)
	if s < 0 {
		return game.ActionResult{}, errors.New("이 게임의 참가자가 아닙니다")
	}
	if s != g.actor() {
		return game.ActionResult{}, errors.New("지금은 내 차례가 아닙니다")
	}
	if a.Type != "play" {
		return game.ActionResult{}, fmt.Errorf("알 수 없는 액션: %s", a.Type)
	}
	var p struct {
		Tile int `json:"tile"`
	}
	if err := json.Unmarshal(a.Payload, &p); err != nil {
		return game.ActionResult{}, errors.New("잘못된 요청입니다")
	}
	if p.Tile < 1 || p.Tile > NumTiles || !g.p[s].Hand[p.Tile] {
		return game.ActionResult{}, errors.New("가지고 있는 타일을 내야 합니다")
	}
	g.p[s].Hand[p.Tile] = false
	if g.phase == PhaseLead {
		g.leadTile = p.Tile
		g.phase = PhaseFollow
		c := colorName(colorOf(p.Tile))
		g.logf("%d라운드: %s님이 %s 타일을 냈습니다.", len(g.history)+1, g.p[s].Name, c)
		return game.ActionResult{Events: []game.Event{{Kind: "info", PlayerID: g.p[s].ID, Text: fmt.Sprintf("%s님이 %s 타일을 냈습니다", g.p[s].Name, c)}}}, nil
	}

	r := Round{Leader: g.leader, Winner: -1}
	r.Tiles[g.leader] = g.leadTile
	r.Tiles[s] = p.Tile
	switch {
	case r.Tiles[0] > r.Tiles[1]:
		r.Winner = 0
	case r.Tiles[1] > r.Tiles[0]:
		r.Winner = 1
	}
	g.history = append(g.history, r)
	no := len(g.history)
	var ev []game.Event
	if r.Winner < 0 {
		g.logf("%d라운드: %s님은 %s 타일 — 무승부!", no, g.p[s].Name, colorName(colorOf(p.Tile)))
		ev = append(ev, game.Event{Kind: "draw", Text: fmt.Sprintf("%d라운드 무승부", no), Highlight: true})
	} else {
		w := g.p[r.Winner]
		w.Wins++
		g.leader = r.Winner
		g.logf("%d라운드: %s님은 %s 타일 — %s님 승리! (%d : %d)", no, g.p[s].Name, colorName(colorOf(p.Tile)), w.Name, g.p[0].Wins, g.p[1].Wins)
		ev = append(ev, game.Event{Kind: "win", PlayerID: w.ID, Text: fmt.Sprintf("%d라운드 %s님 승리", no, w.Name), Highlight: true})
	}
	left := NumTiles - no
	if g.p[0].Wins >= WinTarget || g.p[1].Wins >= WinTarget || left == 0 || abs(g.p[0].Wins-g.p[1].Wins) > left {
		g.phase = PhaseDone
		st := g.Standings()
		text := fmt.Sprintf("🏆 %s님 승리! (%d : %d)", st[0].Name, st[0].Score, st[1].Score)
		if st[1].Rank == 1 {
			text = fmt.Sprintf("🤝 무승부 (%d : %d)", st[0].Score, st[1].Score)
		}
		g.logf("%s", text)
		ev = append(ev, game.Event{Kind: "finish", Text: text, Highlight: true})
		return game.ActionResult{Events: ev, Finished: true}, nil
	}
	g.phase = PhaseLead
	return game.ActionResult{Events: ev}, nil
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
