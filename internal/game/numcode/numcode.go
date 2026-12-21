// Package numcode is 숫자 암호 (Number Code), a tile deduction game for 2–4
// players inspired by Da Vinci Code (non-commercial fan-made, not the official
// product).
//
// Each player keeps a row of black and white number tiles (0–11), sorted
// from small to large with black before white on equal numbers. On a turn a
// player draws a tile, then points at an opponent's hidden tile and names its
// number. A right guess reveals it and the player may keep guessing; a wrong
// guess reveals the tile just drawn. A player whose tiles are all revealed is
// out; the last one standing wins.
//
// With jokers (the default) one black and one white joker are shuffled into
// the pool after the deal. A joker may sit anywhere in a row: whoever draws
// one picks its place, and guessing it means naming "joker".
package numcode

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
	GameID     = "numcode"
	MinPlayers = 2
	MaxPlayers = 4
	MaxNum     = 11 // tiles are numbered 0..MaxNum in each colour
	JokerNum   = 12 // the "number" of a joker, also used to guess one
	NumNumbers = 2 * (MaxNum + 1)
	NumTiles   = NumNumbers + 2 // + one joker per colour
)

// Options are the lobby settings.
type Options struct {
	Jokers bool `json:"jokers"`
}

// DefaultOptions: jokers on.
func DefaultOptions() Options { return Options{Jokers: true} }

// NormalizeOptions parses room options.
func NormalizeOptions(raw json.RawMessage) (json.RawMessage, error) {
	opts := DefaultOptions()
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &opts); err != nil {
			return nil, errors.New("잘못된 게임 설정입니다")
		}
	}
	b, _ := json.Marshal(opts)
	return b, nil
}

func parseOptions(raw json.RawMessage) Options {
	opts := DefaultOptions()
	if norm, err := NormalizeOptions(raw); err == nil {
		_ = json.Unmarshal(norm, &opts)
	}
	return opts
}

// Tile colours.
const (
	Black = 0
	White = 1
)

// Phases of a turn.
const (
	PhaseDraw    = "draw"    // take a tile from the pool (skipped when it is empty)
	PhaseGuess   = "guess"   // the first guess of the turn is required
	PhaseDecide  = "decide"  // after a right guess: guess again or stop
	PhasePenalty = "penalty" // wrong guess with nothing drawn: reveal one of your own tiles
	PhaseDone    = "done"
)

func isJoker(id int) bool { return id >= NumNumbers }

func colorOf(id int) int {
	if isJoker(id) {
		return id - NumNumbers
	}
	return id / (MaxNum + 1)
}

func numOf(id int) int {
	if isJoker(id) {
		return JokerNum
	}
	return id % (MaxNum + 1)
}

func tileID(color, num int) int {
	if num == JokerNum {
		return NumNumbers + color
	}
	return color*(MaxNum+1) + num
}

// sortKey orders a row: by number, black before white.
func sortKey(id int) int { return numOf(id)*2 + colorOf(id) }

func colorName(c int) string {
	if c == Black {
		return "검정"
	}
	return "흰색"
}

func numName(n int) string {
	if n == JokerNum {
		return "조커"
	}
	return fmt.Sprint(n)
}

func tileName(id int) string { return fmt.Sprintf("%s %s", colorName(colorOf(id)), numName(numOf(id))) }

// Seat is one player.
type Seat struct {
	ID    string
	Name  string
	IsBot bool
	Row   []int // tile ids, sorted by sortKey
	Out   bool
}

// insert puts a numbered tile right after the last smaller numbered tile
// (jokers stay where their owner put them).
func (s *Seat) insert(id int) int {
	pos := 0
	for i, t := range s.Row {
		if !isJoker(t) && sortKey(t) < sortKey(id) {
			pos = i + 1
		}
	}
	return s.insertAt(pos, id)
}

func (s *Seat) insertAt(i, id int) int {
	s.Row = append(s.Row, 0)
	copy(s.Row[i+1:], s.Row[i:])
	s.Row[i] = id
	return i
}

// Guess is the last guess, kept for the table display.
type Guess struct {
	Seat    int  `json:"seat"`
	Target  int  `json:"target"`
	Index   int  `json:"index"`
	Num     int  `json:"num"`
	Correct bool `json:"correct"`
	Seq     int  `json:"seq"`
}

// Game is the engine.
type Game struct {
	players  []*Seat
	turn     int
	phase    string
	pool     []int // shuffled, face down
	drawn    int   // tile drawn this turn, -1 none
	slot     int   // where a drawn joker goes in the row, -1 not chosen yet
	opts     Options
	revealed [NumTiles]bool
	wrong    map[int][]int // tile id → numbers already guessed wrong (public)
	places   [NumTiles]int // 0 = dealt; else how many gaps its row had when it was placed (public)
	guesses  []guessRec    // every guess and what the guesser held then (public)
	outOrder []int         // seats in the order they went out
	last     *Guess
	seq      int
	streak   int // right guesses this turn
	log      []string
	rng      *mrand.Rand
}

func init() {
	game.Register(game.Definition{
		ID:          GameID,
		Order:       8,
		Name:        "Number Code",
		Subtitle:    "숫자 암호",
		Description: "검정·흰색 숫자 타일을 작은 수부터 늘어놓고, 상대의 숨은 타일 숫자를 맞혀 하나씩 공개시키는 추리 게임입니다. 틀리면 내가 뽑은 타일이 공개돼요. 마지막까지 타일을 지킨 사람이 이깁니다. (다빈치 코드에서 영감을 받은 비영리 팬메이드, 공식 제품 아님)",
		MinPlayers:  MinPlayers,
		MaxPlayers:  MaxPlayers,
		SupportsBot: true,
		Duration:    "10~20분",
		Tags:        []string{"추리", "타일", "2~4인"},
		DefaultOptions: func() json.RawMessage {
			b, _ := json.Marshal(DefaultOptions())
			return b
		}(),
		NormalizeOptions: NormalizeOptions,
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

// New deals a game.
func New(players []game.PlayerInfo, cfg game.Config) (*Game, error) {
	return newWithSeed(players, cryptoSeed(), parseOptions(cfg.Options))
}

func newWithSeed(players []game.PlayerInfo, seed int64, opts Options) (*Game, error) {
	if len(players) < MinPlayers || len(players) > MaxPlayers {
		return nil, fmt.Errorf("숫자 암호는 %d~%d명이 플레이합니다", MinPlayers, MaxPlayers)
	}
	g := &Game{rng: mrand.New(mrand.NewSource(seed)), wrong: map[int][]int{}, drawn: -1, slot: -1, opts: opts}
	g.pool = g.rng.Perm(NumNumbers) // jokers join after the deal
	hand := 4
	if len(players) == 4 {
		hand = 3
	}
	for _, p := range players {
		s := &Seat{ID: p.ID, Name: p.Name, IsBot: p.IsBot}
		for k := 0; k < hand; k++ {
			s.insert(g.pool[0])
			g.pool = g.pool[1:]
		}
		g.players = append(g.players, s)
	}
	if opts.Jokers {
		for _, j := range []int{tileID(Black, JokerNum), tileID(White, JokerNum)} {
			at := g.rng.Intn(len(g.pool) + 1)
			g.pool = append(g.pool, 0)
			copy(g.pool[at+1:], g.pool[at:])
			g.pool[at] = j
		}
	}
	g.turn = g.rng.Intn(len(players))
	g.logf("🔢 게임 시작! 각자 타일 %d개를 받았습니다. %s님부터 시작합니다.", hand, g.players[g.turn].Name)
	g.beginTurn()
	return g, nil
}

func (g *Game) logf(format string, a ...any) {
	g.log = append(g.log, fmt.Sprintf(format, a...))
	if len(g.log) > 80 {
		g.log = g.log[len(g.log)-80:]
	}
}

func (g *Game) beginTurn() {
	g.drawn = -1
	g.slot = -1
	g.streak = 0
	if len(g.pool) > 0 {
		g.phase = PhaseDraw
	} else {
		g.phase = PhaseGuess
	}
}

func (g *Game) alive() []int {
	var out []int
	for i, p := range g.players {
		if !p.Out {
			out = append(out, i)
		}
	}
	return out
}

func (g *Game) hiddenCount(seat int) int {
	n := 0
	for _, id := range g.players[seat].Row {
		if !g.revealed[id] {
			n++
		}
	}
	return n
}

func (g *Game) seatOf(id string) int {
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
func (g *Game) IsFinished() bool { return g.phase == PhaseDone }

// CurrentTurnPlayerID implements game.Game.
func (g *Game) CurrentTurnPlayerID() string {
	if g.phase == PhaseDone {
		return ""
	}
	return g.players[g.turn].ID
}

// Standings: the survivor first, then the reverse order of going out.
func (g *Game) Standings() []game.Standing {
	order := append([]int(nil), g.alive()...)
	for i := len(g.outOrder) - 1; i >= 0; i-- {
		order = append(order, g.outOrder[i])
	}
	out := make([]game.Standing, 0, len(order))
	for r, s := range order {
		p := g.players[s]
		out = append(out, game.Standing{Rank: r + 1, PlayerID: p.ID, Name: p.Name, Score: g.hiddenCount(s)})
	}
	return out
}

// ApplyAction implements game.Game.
func (g *Game) ApplyAction(playerID string, a game.Action) (game.ActionResult, error) {
	if g.phase == PhaseDone {
		return game.ActionResult{}, errors.New("이미 끝난 게임입니다")
	}
	seat := g.seatOf(playerID)
	if seat < 0 {
		return game.ActionResult{}, errors.New("이 게임의 참가자가 아닙니다")
	}
	if seat != g.turn {
		return game.ActionResult{}, errors.New("지금은 내 차례가 아닙니다")
	}
	switch a.Type {
	case "draw":
		var p struct {
			Color int `json:"color"`
		}
		if err := json.Unmarshal(a.Payload, &p); err != nil {
			return game.ActionResult{}, errors.New("잘못된 요청입니다")
		}
		return g.draw(p.Color)
	case "guess":
		var p struct {
			Target int  `json:"target"`
			Index  int  `json:"index"`
			Num    int  `json:"num"`
			Slot   *int `json:"slot"` // where a drawn joker goes, with the first guess
		}
		if err := json.Unmarshal(a.Payload, &p); err != nil {
			return game.ActionResult{}, errors.New("잘못된 요청입니다")
		}
		return g.guess(p.Target, p.Index, p.Num, p.Slot)
	case "stop":
		return g.stop()
	case "reveal":
		var p struct {
			Index int `json:"index"`
		}
		if err := json.Unmarshal(a.Payload, &p); err != nil {
			return game.ActionResult{}, errors.New("잘못된 요청입니다")
		}
		return g.revealOwn(p.Index)
	}
	return game.ActionResult{}, fmt.Errorf("알 수 없는 액션: %s", a.Type)
}

func (g *Game) poolCount(color int) int {
	n := 0
	for _, id := range g.pool {
		if colorOf(id) == color {
			n++
		}
	}
	return n
}

func (g *Game) draw(color int) (game.ActionResult, error) {
	if g.phase != PhaseDraw {
		return game.ActionResult{}, errors.New("지금은 타일을 뽑을 때가 아닙니다")
	}
	if color != Black && color != White {
		return game.ActionResult{}, errors.New("검정이나 흰색 중에 고르세요")
	}
	for i, id := range g.pool {
		if colorOf(id) == color {
			g.drawn = id
			g.pool = append(g.pool[:i], g.pool[i+1:]...)
			g.phase = PhaseGuess
			p := g.players[g.turn]
			g.logf("%s님이 %s 타일을 뽑았습니다.", p.Name, colorName(color))
			return game.ActionResult{Events: []game.Event{{Kind: "info", PlayerID: p.ID, Text: fmt.Sprintf("%s님이 %s 타일을 뽑았습니다", p.Name, colorName(color))}}}, nil
		}
	}
	return game.ActionResult{}, fmt.Errorf("더미에 %s 타일이 없습니다", colorName(color))
}

func (g *Game) maxGuess() int {
	if g.opts.Jokers {
		return JokerNum
	}
	return MaxNum
}

// placeDrawn puts the drawn tile into the current player's row.
func (g *Game) placeDrawn() {
	if g.drawn < 0 {
		return
	}
	me := g.players[g.turn]
	g.places[g.drawn] = len(me.Row) + 1
	if isJoker(g.drawn) {
		me.insertAt(min(max(g.slot, 0), len(me.Row)), g.drawn)
	} else {
		me.insert(g.drawn)
	}
	g.drawn, g.slot = -1, -1
}

func (g *Game) guess(target, index, num int, slot *int) (game.ActionResult, error) {
	if g.phase != PhaseGuess && g.phase != PhaseDecide {
		return game.ActionResult{}, errors.New("지금은 추리할 때가 아닙니다")
	}
	if g.drawn >= 0 && isJoker(g.drawn) && g.slot < 0 {
		if slot == nil || *slot < 0 || *slot > len(g.players[g.turn].Row) {
			return game.ActionResult{}, errors.New("뽑은 조커를 놓을 자리를 먼저 고르세요")
		}
	}
	if target < 0 || target >= len(g.players) || target == g.turn {
		return game.ActionResult{}, errors.New("다른 사람의 타일을 골라야 합니다")
	}
	t := g.players[target]
	if t.Out {
		return game.ActionResult{}, errors.New("이미 탈락한 사람입니다")
	}
	if index < 0 || index >= len(t.Row) {
		return game.ActionResult{}, errors.New("없는 타일입니다")
	}
	id := t.Row[index]
	if g.revealed[id] {
		return game.ActionResult{}, errors.New("이미 공개된 타일입니다")
	}
	if num < 0 || num > g.maxGuess() {
		return game.ActionResult{}, fmt.Errorf("숫자는 0~%d 사이입니다", MaxNum)
	}
	if g.drawn >= 0 && isJoker(g.drawn) && g.slot < 0 {
		g.slot = *slot
	}
	me := g.players[g.turn]
	rec := guessRec{seat: g.turn, tile: tileID(colorOf(id), num)}
	for _, h := range me.Row {
		rec.held |= 1 << h
	}
	if g.drawn >= 0 {
		rec.held |= 1 << g.drawn
	}
	g.guesses = append(g.guesses, rec)
	g.seq++
	g.last = &Guess{Seat: g.turn, Target: target, Index: index, Num: num, Seq: g.seq}
	if numOf(id) == num {
		g.last.Correct = true
		g.revealed[id] = true
		g.streak++
		g.logf("🎯 %s님이 %s님의 %s 타일을 %s(으)로 맞혔습니다!", me.Name, t.Name, colorName(colorOf(id)), numName(num))
		ev := []game.Event{{Kind: "hit", PlayerID: me.ID, Text: fmt.Sprintf("🎯 %s님 정답! %s님의 %s", me.Name, t.Name, tileName(id)), Highlight: true}}
		if g.hiddenCount(target) == 0 {
			t.Out = true
			g.outOrder = append(g.outOrder, target)
			g.logf("💥 %s님의 타일이 모두 공개되어 탈락했습니다.", t.Name)
			ev = append(ev, game.Event{Kind: "out", PlayerID: t.ID, Text: fmt.Sprintf("💥 %s님 탈락", t.Name)})
			if len(g.alive()) == 1 {
				return g.finish(ev)
			}
		}
		g.phase = PhaseDecide
		return game.ActionResult{Events: ev}, nil
	}

	g.wrong[id] = append(g.wrong[id], num)
	g.logf("❌ %s님이 %s님의 %s 타일을 %s(이)라고 했지만 틀렸습니다.", me.Name, t.Name, colorName(colorOf(id)), numName(num))
	ev := []game.Event{{Kind: "miss", PlayerID: me.ID, Text: fmt.Sprintf("❌ %s님 오답 (%s 아님)", me.Name, numName(num))}}
	if g.drawn >= 0 {
		id := g.drawn
		g.revealed[id] = true
		g.placeDrawn()
		g.logf("%s님이 뽑은 %s 타일이 공개되었습니다.", me.Name, tileName(id))
		return g.endTurn(ev)
	}
	g.phase = PhasePenalty
	return game.ActionResult{Events: ev}, nil
}

func (g *Game) stop() (game.ActionResult, error) {
	if g.phase != PhaseDecide {
		return game.ActionResult{}, errors.New("한 번은 맞혀야 멈출 수 있습니다")
	}
	me := g.players[g.turn]
	g.placeDrawn()
	g.logf("%s님이 멈추고 뽑은 타일을 숨긴 채 줄에 넣었습니다.", me.Name)
	return g.endTurn(nil)
}

func (g *Game) revealOwn(index int) (game.ActionResult, error) {
	if g.phase != PhasePenalty {
		return game.ActionResult{}, errors.New("지금은 내 타일을 공개할 때가 아닙니다")
	}
	me := g.players[g.turn]
	if index < 0 || index >= len(me.Row) || g.revealed[me.Row[index]] {
		return game.ActionResult{}, errors.New("숨겨진 내 타일 중에서 골라야 합니다")
	}
	id := me.Row[index]
	g.revealed[id] = true
	g.logf("%s님이 자기 %s 타일을 공개했습니다.", me.Name, tileName(id))
	return g.endTurn(nil)
}

// endTurn checks whether the current player went out, then passes the turn.
func (g *Game) endTurn(ev []game.Event) (game.ActionResult, error) {
	me := g.players[g.turn]
	if !me.Out && g.hiddenCount(g.turn) == 0 {
		me.Out = true
		g.outOrder = append(g.outOrder, g.turn)
		g.logf("💥 %s님의 타일이 모두 공개되어 탈락했습니다.", me.Name)
		ev = append(ev, game.Event{Kind: "out", PlayerID: me.ID, Text: fmt.Sprintf("💥 %s님 탈락", me.Name)})
		if len(g.alive()) == 1 {
			return g.finish(ev)
		}
	}
	for k := 1; k <= len(g.players); k++ {
		n := (g.turn + k) % len(g.players)
		if !g.players[n].Out {
			g.turn = n
			break
		}
	}
	g.beginTurn()
	return game.ActionResult{Events: ev}, nil
}

func (g *Game) finish(ev []game.Event) (game.ActionResult, error) {
	g.placeDrawn()
	g.phase = PhaseDone
	w := g.players[g.alive()[0]]
	g.logf("🏆 %s님이 끝까지 살아남았습니다!", w.Name)
	ev = append(ev, game.Event{Kind: "finish", PlayerID: w.ID, Text: fmt.Sprintf("🏆 %s님 승리!", w.Name), Highlight: true})
	return game.ActionResult{Events: ev, Finished: true}, nil
}
