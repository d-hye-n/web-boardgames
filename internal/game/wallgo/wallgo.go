// Package wallgo is 벽바둑 (Wall Go), the territory game of the Netflix show
// "The Devil's Plan": move one of your pieces up to two steps, then build a wall
// on a side of it. When walls keep all players apart, the most land wins.
//
// The rules are those of the show: two players have four pieces each, two of
// them on given places; three players (or four, beyond the show) have two each
// and may each break one wall per match. The shape option is 벽바둑 2 of season 3:
// square pieces go straight, round ones turn. Standing still and only building
// is allowed in both.
package wallgo

import (
	"encoding/json"
	"errors"
	"fmt"
	"math/bits"
	mrand "math/rand"
	"slices"

	"webboardgames/internal/game"
)

const GameID = "wallgo"

type seat struct {
	ID    string
	Name  string
	IsBot bool
	Level string
}

// Options are the lobby settings.
type Options struct {
	Shapes bool `json:"shapes"` // square and round pieces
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

// Move is one turn of the match. Walls are numbered as in board.go.
type Move struct {
	Seat  int   `json:"seat"`
	From  int   `json:"from"` // -1: a piece was placed
	To    int   `json:"to"`
	Round bool  `json:"round,omitempty"`
	Break int   `json:"break"` // -1: none
	Wall  int   `json:"wall"`  // -1: placed
	Land  []int `json:"land"`  // closed land of every seat afterwards
}

// Game is the engine. Seats are in turn order.
type Game struct {
	p      []*seat
	shapes bool
	start  pos
	pos    pos
	done   bool
	moves  []Move
	first  [][]int // cells each seat reaches first, after every move
	log    []string
	rng    *mrand.Rand

	tipAt int // number of moves the tip was worked out for
	tip   move
}

func init() {
	game.Register(game.Definition{
		ID:          GameID,
		Order:       18,
		Name:        "Wall Go",
		Subtitle:    "벽바둑",
		Description: "말을 두 칸까지 옮기고 벽을 하나 세웁니다. 벽으로 모두가 갈라지면 끝! 내 말이 있는 땅이 가장 넓은 사람이 이겨요. 7×7 판에서 벌이는 땅따먹기.",
		MinPlayers:  2,
		MaxPlayers:  maxSeat,
		SupportsBot: true,
		BotLevels:   true,
		BotNormal:   true,
		Duration:    "10-20분",
		Tags:        []string{"전략", "수읽기", "땅따먹기"},
		Factory: func(players []game.PlayerInfo, cfg game.Config) (game.Game, error) {
			var o Options
			if raw, err := NormalizeOptions(cfg.Options); err == nil {
				_ = json.Unmarshal(raw, &o)
			}
			return newWithSeed(players, game.NewSeed(), o)
		},
		NormalizeOptions: NormalizeOptions,
		DefaultOptions:   json.RawMessage(`{"shapes":false}`),
	})
}

func newWithSeed(players []game.PlayerInfo, seed int64, o Options) (*Game, error) {
	if len(players) < 2 || len(players) > maxSeat {
		return nil, errors.New("벽바둑은 2-4명이 하는 게임입니다")
	}
	g := &Game{rng: mrand.New(mrand.NewSource(seed)), tipAt: -1, shapes: o.Shapes}
	for _, pi := range players {
		s := &seat{ID: pi.ID, Name: pi.Name, IsBot: pi.IsBot, Level: game.BotNormal}
		if pi.IsBot && pi.BotLevel != game.BotNormal {
			s.Level = game.NormalizeBotLevel(pi.BotLevel)
		}
		g.p = append(g.p, s)
	}
	g.start = start(len(players), o.Shapes)
	g.pos = g.start
	g.count()
	g.logf("게임 시작! %s님부터 말을 놓습니다.", g.p[0].Name)
	return g, nil
}

func (g *Game) logf(format string, a ...any) { g.log = append(g.log, fmt.Sprintf(format, a...)) }

func (g *Game) seatOf(id string) int {
	return slices.IndexFunc(g.p, func(s *seat) bool { return s.ID == id })
}

// count notes how many cells each seat reaches before all others.
func (g *Game) count() {
	var at [maxSeat][Cells + 1]uint64
	var last [maxSeat]int
	for s := range g.p {
		last[s] = g.pos.times(s, &at[s])
	}
	row := make([]int, len(g.p))
	for s := range g.p {
		var mine uint64
		for t := 0; t <= Cells; t++ {
			var others uint64
			for o := range g.p {
				if o != s {
					others |= at[o][min(t, last[o])]
				}
			}
			mine |= at[s][min(t, last[s])] &^ others
		}
		row[s] = bits.OnesCount64(mine)
	}
	g.first = append(g.first, row)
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
	return g.p[g.pos.turn].ID
}

// Standings implements game.Game: the most land, then the largest single piece
// of it. Equal in both share a rank.
func (g *Game) Standings() []game.Standing {
	type row struct{ seat, all, largest int }
	rows := make([]row, len(g.p))
	for s := range g.p {
		all, largest := g.pos.land(s)
		if !g.done {
			all = g.pos.closed(s)
		}
		rows[s] = row{s, all, largest}
	}
	slices.SortStableFunc(rows, func(a, b row) int {
		if a.all != b.all {
			return b.all - a.all
		}
		return b.largest - a.largest
	})
	out := make([]game.Standing, len(rows))
	for i, r := range rows {
		rank := i + 1
		if i > 0 && rows[i-1].all == r.all && rows[i-1].largest == r.largest {
			rank = out[i-1].Rank
		}
		out[i] = game.Standing{Rank: rank, PlayerID: g.p[r.seat].ID, Name: g.p[r.seat].Name, Score: r.all}
	}
	return out
}

// parse turns an action into a legal move, or says why it is none.
func (g *Game) parse(a game.Action) (move, error) {
	var m move
	bad := errors.New("잘못된 요청입니다")
	var v struct {
		From  *int `json:"from"`
		To    *int `json:"to"`
		Wall  *int `json:"wall"`
		Break *int `json:"break"`
		Round bool `json:"round"`
	}
	if err := json.Unmarshal(a.Payload, &v); err != nil || v.To == nil || *v.To < 0 || *v.To >= Cells {
		return m, bad
	}
	placing := g.pos.placed < g.pos.total
	switch a.Type {
	case "place":
		if !placing {
			return m, errors.New("말을 놓는 때가 아닙니다")
		}
		if g.pos.occupied()>>uint(*v.To)&1 != 0 {
			return m, errors.New("이미 말이 있는 칸입니다")
		}
		if sq, rd := g.pos.kinds(); v.Round && !rd || !v.Round && !sq {
			return m, errors.New("이미 놓은 모양의 말입니다")
		}
		return move{from: -1, to: int8(*v.To), brk: noWall, wall: noWall, round: v.Round}, nil
	case "move":
		if placing {
			return m, errors.New("먼저 말을 놓아야 합니다")
		}
		if v.From == nil || v.Wall == nil || *v.From < 0 || *v.From >= Cells || *v.Wall < 0 || *v.Wall >= 2*Cells {
			return m, bad
		}
		m = move{from: int8(*v.From), to: int8(*v.To), brk: noWall, wall: wall(*v.Wall)}
		if v.Break != nil && *v.Break >= 0 {
			if *v.Break >= 2*Cells {
				return m, bad
			}
			if !g.pos.mayBreak(int(g.pos.turn)) {
				return m, errors.New("벽 부수기를 쓸 수 없습니다")
			}
			m.brk = wall(*v.Break)
		}
		if g.pos.own[g.pos.turn]>>uint(m.from)&1 == 0 {
			return m, errors.New("내 말이 아닙니다")
		}
		if !slices.Contains(g.pos.moves(nil), m) {
			return m, errors.New("그렇게는 움직일 수 없습니다")
		}
		return m, nil
	}
	return m, fmt.Errorf("알 수 없는 액션: %s", a.Type)
}

// ApplyAction implements game.Game: "place" {to, round} while pieces are
// placed, then "move" {from, to, wall, break}.
func (g *Game) ApplyAction(playerID string, a game.Action) (game.ActionResult, error) {
	var res game.ActionResult
	if g.done {
		return res, errors.New("이미 끝난 게임입니다")
	}
	s := g.seatOf(playerID)
	if s < 0 {
		return res, errors.New("이 게임의 참가자가 아닙니다")
	}
	if s != int(g.pos.turn) {
		return res, errors.New("지금은 내 차례가 아닙니다")
	}
	m, err := g.parse(a)
	if err != nil {
		return res, err
	}
	round := g.pos.round>>uint(max(m.from, 0))&1 != 0
	if m.from < 0 {
		round = m.round
	}
	before := g.pos.closed(s)
	g.pos.do(m)
	mv := Move{Seat: s, From: int(m.from), To: int(m.to), Round: round, Break: int(m.brk), Wall: int(m.wall)}
	for i := range g.p {
		mv.Land = append(mv.Land, g.pos.closed(i))
	}
	g.moves = append(g.moves, mv)
	g.count()

	name := g.p[s].Name
	text := fmt.Sprintf("%s님이 벽을 세웠습니다", name)
	switch {
	case m.from < 0:
		text = fmt.Sprintf("%s님이 말을 놓았습니다", name)
	case m.brk != noWall:
		text = fmt.Sprintf("🔨 %s님이 벽을 부수고 지나갔습니다!", name)
	case mv.Land[s] > before:
		text = fmt.Sprintf("%s님이 땅 %d칸을 확정했습니다", name, mv.Land[s])
	}
	g.logf("%s", text)
	res.Events = []game.Event{{Kind: "wall", PlayerID: g.p[s].ID, Text: text, Highlight: m.brk != noWall}}
	res.Linger = 1 // people first see the piece go and the wall rise
	if g.pos.over() {
		g.done, res.Finished = true, true
		st := g.Standings()
		text := fmt.Sprintf("🏆 %s님 승리! (%d칸)", st[0].Name, st[0].Score)
		if st[1].Rank == 1 {
			text = fmt.Sprintf("🤝 무승부 (%d칸)", st[0].Score)
		} else if st[1].Score == st[0].Score {
			text = fmt.Sprintf("🏆 %s님 승리! (%d칸 동점, 가장 큰 땅이 더 넓음)", st[0].Name, st[0].Score)
		}
		g.logf("%s", text)
		res.Events = append(res.Events, game.Event{Kind: "finish", Text: text, Highlight: true})
		return res, nil
	}
	for g.pos.stuck() {
		text := fmt.Sprintf("%s님은 벽을 세울 곳이 없어 쉽니다", g.p[g.pos.turn].Name)
		g.logf("%s", text)
		res.Events = append(res.Events, game.Event{Kind: "info", Text: text})
		g.pos.turn = (g.pos.turn + 1) % g.pos.n
	}
	return res, nil
}

// PlayerView is one seat.
type PlayerView struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	IsBot    bool   `json:"isBot"`
	Seat     int    `json:"seat"`
	Land     int    `json:"land"`  // closed land
	First    int    `json:"first"` // cells reached before all others
	CanBreak bool   `json:"canBreak"`
}

// Piece is a piece on the board.
type Piece struct {
	Seat  int  `json:"seat"`
	Cell  int  `json:"cell"`
	Round bool `json:"round,omitempty"`
}

// TipView is the move a good player would make.
type TipView struct {
	From  int  `json:"from"`
	To    int  `json:"to"`
	Break int  `json:"break"`
	Wall  int  `json:"wall"`
	Round bool `json:"round,omitempty"`
}

// Snapshot is the state; nothing in this game is hidden.
type Snapshot struct {
	GameID    string          `json:"gameId"`
	Shapes    bool            `json:"shapes"`
	Start     []Piece         `json:"start"` // pieces that stand there from the start
	Placing   bool            `json:"placing"`
	Total     int             `json:"total"` // pieces to place
	Actor     int             `json:"actor"` // seat, -1 when finished
	MySeat    int             `json:"mySeat"`
	Players   []PlayerView    `json:"players"`
	Moves     []Move          `json:"moves"`
	Tip       *TipView        `json:"tip,omitempty"`
	Log       []string        `json:"log"`
	Finished  bool            `json:"finished"`
	Standings []game.Standing `json:"standings,omitempty"`
}

// Snapshot implements game.Game.
func (g *Game) Snapshot(viewerID string, showTips bool) any {
	s := Snapshot{
		GameID: GameID, Shapes: g.shapes, Start: []Piece{}, Placing: g.pos.placed < g.pos.total, Total: int(g.pos.total),
		Actor: int(g.pos.turn), MySeat: g.seatOf(viewerID),
		Moves: append([]Move{}, g.moves...), Log: append([]string{}, g.log...), Finished: g.done,
	}
	for i, p := range g.p {
		for left := g.start.own[i]; left != 0; left &= left - 1 {
			s.Start = append(s.Start, Piece{Seat: i, Cell: bits.TrailingZeros64(left), Round: g.shapes})
		}
		s.Players = append(s.Players, PlayerView{ID: p.ID, Name: p.Name, IsBot: p.IsBot, Seat: i,
			Land: g.pos.closed(i), First: g.first[len(g.first)-1][i], CanBreak: g.pos.mayBreak(i)})
	}
	if g.done {
		s.Actor = -1
		s.Standings = g.Standings()
	} else if showTips && s.MySeat == s.Actor {
		if g.tipAt != len(g.moves) {
			g.tipAt, g.tip = len(g.moves), think(g.pos, tipNodes, maxDepth, nil)
		}
		s.Tip = &TipView{From: int(g.tip.from), To: int(g.tip.to), Break: int(g.tip.brk), Wall: int(g.tip.wall), Round: g.tip.round}
	}
	return s
}
