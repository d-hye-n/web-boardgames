// Package mancala is 만칼라, the old family of sowing games, in its best known
// modern form (Kalah): six pits and a store each, four stones in a pit.
//
// A turn empties one of the own pits and sows the stones one by one,
// counter-clockwise, into the pits and the own store but never into the other
// store. Ending in the own store gives another turn; ending in an own empty pit
// takes that stone and those across, if any (as in the patent, US 2720362, and
// in "Solving Kalah"). When one side is empty the other player
// keeps what is left, and most stones win.
package mancala

import (
	"encoding/json"
	"errors"
	"fmt"
	mrand "math/rand"

	"webboardgames/internal/game"
)

const GameID = "mancala"

type seat struct {
	ID    string
	Name  string
	IsBot bool
	Level string
}

// Options are the lobby settings.
type Options struct {
	// Fair starts from one of fairStarts instead of four stones in every pit.
	Fair bool `json:"fair"`
}

// NormalizeOptions parses room options.
func NormalizeOptions(raw json.RawMessage) (json.RawMessage, error) {
	var o Options
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &o); err != nil {
			return nil, errors.New("잘못된 설정입니다")
		}
	}
	return json.Marshal(o)
}

// Move is one move of the match.
type Move struct {
	Seat     int  `json:"seat"`
	Pit      int  `json:"pit"`
	Gain     int  `json:"gain"` // stones that went into the own store
	Captured int  `json:"captured,omitempty"`
	Extra    bool `json:"extra,omitempty"`
	Swept    int  `json:"swept,omitempty"` // stones left when the match ended, for their owner
}

// Game is the engine.
type Game struct {
	p     [2]*seat
	start board
	board board
	turn  int
	first int
	done  bool
	moves []Move
	score [][2]int // the stores after every move, the start first
	kept  [2]int   // stones left on the own side at the end
	log   []string
	rng   *mrand.Rand

	tipAt int // number of moves the tip was worked out for
	tip   int
}

func init() {
	game.Register(game.Definition{
		ID:          GameID,
		Order:       17,
		Name:        "Mancala",
		Subtitle:    "만칼라",
		Description: "구멍 하나의 돌을 모두 집어 한 알씩 뿌리는 1대1 전통 놀이입니다. 마지막 돌이 내 창고에 들어가면 한 번 더, 내 빈 구멍에 떨어지면 맞은편 돌까지 가져와요. 돌 48개 중 더 많이 모으면 승리.",
		MinPlayers:  2,
		MaxPlayers:  2,
		SupportsBot: true,
		BotLevels:   true,
		BotNormal:   true,
		Duration:    "5-10분",
		Tags:        []string{"전략", "수읽기", "1대1"},
		Factory: func(players []game.PlayerInfo, cfg game.Config) (game.Game, error) {
			var o Options
			if raw, err := NormalizeOptions(cfg.Options); err == nil {
				_ = json.Unmarshal(raw, &o)
			}
			return newWithSeed(players, game.NewSeed(), o)
		},
		NormalizeOptions: NormalizeOptions,
		DefaultOptions:   json.RawMessage(`{"fair":false}`),
	})
}

func newWithSeed(players []game.PlayerInfo, seed int64, o Options) (*Game, error) {
	if len(players) != 2 {
		return nil, errors.New("만칼라는 2명이 하는 1대1 게임입니다")
	}
	g := &Game{rng: mrand.New(mrand.NewSource(seed)), tipAt: -1}
	for i, pi := range players {
		s := &seat{ID: pi.ID, Name: pi.Name, IsBot: pi.IsBot, Level: game.BotNormal}
		if pi.IsBot && pi.BotLevel != game.BotNormal {
			s.Level = game.NormalizeBotLevel(pi.BotLevel)
		}
		g.p[i] = s
	}
	g.first = g.rng.Intn(2)
	g.turn = g.first
	g.start = newBoard()
	if o.Fair {
		g.start = fairBoard(g.rng.Intn(len(fairStarts)), g.first)
	}
	g.board = g.start
	g.score = [][2]int{{g.stones(0), g.stones(1)}}
	g.logf("게임 시작! %s님이 먼저 합니다.", g.p[g.first].Name)
	return g, nil
}

func (g *Game) logf(format string, a ...any) { g.log = append(g.log, fmt.Sprintf(format, a...)) }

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
func (g *Game) IsFinished() bool { return g.done }

// CurrentTurnPlayerID implements game.Game.
func (g *Game) CurrentTurnPlayerID() string {
	if g.done {
		return ""
	}
	return g.p[g.turn].ID
}

func (g *Game) stones(s int) int { return int(g.board[store(s)]) }

// Standings implements game.Game (a draw shares rank 1).
func (g *Game) Standings() []game.Standing {
	a, b := 0, 1
	if g.stones(1) > g.stones(0) {
		a, b = 1, 0
	}
	rank := 2
	if g.stones(a) == g.stones(b) {
		rank = 1
	}
	return []game.Standing{
		{Rank: 1, PlayerID: g.p[a].ID, Name: g.p[a].Name, Score: g.stones(a)},
		{Rank: rank, PlayerID: g.p[b].ID, Name: g.p[b].Name, Score: g.stones(b)},
	}
}

// ApplyAction implements game.Game. The only move is "sow" {pit}, 0-5 in the
// direction of play.
func (g *Game) ApplyAction(playerID string, a game.Action) (game.ActionResult, error) {
	var none game.ActionResult
	if g.done {
		return none, errors.New("이미 끝난 게임입니다")
	}
	s := g.seatOf(playerID)
	if s < 0 {
		return none, errors.New("이 게임의 참가자가 아닙니다")
	}
	if s != g.turn {
		return none, errors.New("지금은 내 차례가 아닙니다")
	}
	if a.Type != "sow" {
		return none, fmt.Errorf("알 수 없는 액션: %s", a.Type)
	}
	var p struct {
		Pit *int `json:"pit"`
	}
	if err := json.Unmarshal(a.Payload, &p); err != nil || p.Pit == nil || *p.Pit < 0 || *p.Pit >= Pits {
		return none, errors.New("잘못된 요청입니다")
	}
	n := int(g.board[spot(s, *p.Pit)])
	if n == 0 {
		return none, errors.New("빈 구멍은 고를 수 없습니다")
	}

	before := g.stones(s)
	r, over := g.board.move(s, *p.Pit)
	m := Move{Seat: s, Pit: *p.Pit, Gain: g.stones(s) - before - r.Swept[s], Captured: r.Captured, Extra: r.Extra && !over, Swept: r.Swept[0] + r.Swept[1]}
	g.moves = append(g.moves, m)
	g.score = append(g.score, [2]int{g.stones(0), g.stones(1)})

	name := g.p[s].Name
	text := fmt.Sprintf("%s님이 %d번 구멍의 돌 %d개를 뿌렸습니다", name, m.Pit+1, n)
	switch {
	case m.Captured == 1:
		text = fmt.Sprintf("%s님이 빈 구멍에 놓은 마지막 돌을 창고로 가져갔습니다", name)
	case m.Captured > 1:
		text = fmt.Sprintf("%s님이 맞은편까지 돌 %d개를 잡았습니다!", name, m.Captured)
	case m.Extra:
		text = fmt.Sprintf("%s님이 창고에서 끝내 한 번 더 합니다", name)
	}
	g.logf("%s", text)
	res := game.ActionResult{Events: []game.Event{{Kind: "sow", PlayerID: g.p[s].ID, Text: text}}}
	// The next bot move waits until people have seen this one: 0.13 s a stone.
	res.Linger = 1 + (n+3)/5
	if over {
		g.done, g.kept = true, r.Swept
		st := g.Standings()
		text := fmt.Sprintf("🏆 %s님 승리! (%d : %d)", st[0].Name, st[0].Score, st[1].Score)
		if st[1].Rank == 1 {
			text = fmt.Sprintf("🤝 무승부 (%d : %d)", st[0].Score, st[1].Score)
		}
		g.logf("%s", text)
		res.Finished = true
		res.Events = append(res.Events, game.Event{Kind: "finish", Text: text, Highlight: true})
		return res, nil
	}
	if !r.Extra {
		g.turn = 1 - s
	}
	return res, nil
}

// PlayerView is one seat.
type PlayerView struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	IsBot bool   `json:"isBot"`
	Seat  int    `json:"seat"`
	Store int    `json:"store"`
}

// Snapshot is the state; nothing in this game is hidden.
type Snapshot struct {
	GameID    string          `json:"gameId"`
	Board     [spots]int      `json:"board"` // see board
	Start     [spots]int      `json:"start"` // before the first move
	Actor     int             `json:"actor"` // seat, -1 when finished
	First     int             `json:"first"`
	MySeat    int             `json:"mySeat"`
	Players   []PlayerView    `json:"players"`
	Moves     []Move          `json:"moves"`
	Tip       *int            `json:"tip,omitempty"` // the pit a good player would take
	Log       []string        `json:"log"`
	Finished  bool            `json:"finished"`
	Standings []game.Standing `json:"standings,omitempty"`
}

// Snapshot implements game.Game.
func (g *Game) Snapshot(viewerID string, showTips bool) any {
	s := Snapshot{
		GameID: GameID, Actor: g.turn, First: g.first, MySeat: g.seatOf(viewerID),
		Moves: append([]Move{}, g.moves...), Log: append([]string{}, g.log...), Finished: g.done,
	}
	for i, n := range g.board {
		s.Board[i], s.Start[i] = int(n), int(g.start[i])
	}
	for i, p := range g.p {
		s.Players = append(s.Players, PlayerView{ID: p.ID, Name: p.Name, IsBot: p.IsBot, Seat: i, Store: g.stones(i)})
	}
	if g.done {
		s.Actor = -1
		s.Standings = g.Standings()
	} else if showTips && s.MySeat == g.turn {
		if g.tipAt != len(g.moves) {
			g.tipAt, g.tip = len(g.moves), think(g.board, g.turn, tipNodes, maxDepth, nil)
		}
		tip := g.tip
		s.Tip = &tip
	}
	return s
}
