// Package london implements 런던 상회, a 2-4 player game of rival merchant
// houses building works, coal yards and breweries across London, joining them
// first by boat and then by rail, and selling their goods in the ports.
// A non-commercial fan-made game that follows the rules of the board game
// Brass: Birmingham; no official names, texts or art are used.
package london

import (
	"encoding/json"
	"errors"
	"fmt"
	mrand "math/rand"
	"sort"

	"webboardgames/internal/game"
)

const (
	GameID     = "london"
	MinPlayers = 2
	MaxPlayers = 4
	maxUndo    = 10 // per turn, so that a timed turn cannot be stretched forever
)

// Options are the lobby settings.
type Options struct {
	// Length is "full" (both eras) or "short" (the boat era only).
	Length string `json:"length"`
}

func parseOptions(raw json.RawMessage) Options {
	o := Options{Length: "full"}
	if len(raw) > 0 {
		_ = json.Unmarshal(raw, &o)
	}
	if o.Length != "short" {
		o.Length = "full"
	}
	return o
}

// NormalizeOptions fills in anything missing or unknown.
func NormalizeOptions(raw json.RawMessage) (json.RawMessage, error) {
	return json.Marshal(parseOptions(raw))
}

type player struct {
	ID    string
	Name  string
	IsBot bool
	Level string // of a bot
}

// saved is the table before an action, for taking it back.
type saved struct {
	t   table
	log int
}

// Game is the engine. Guarded by the owning room's mutex.
type Game struct {
	t       *table
	players []player
	rng     *mrand.Rand
	botRng  *mrand.Rand // apart from rng, so that thinking does not change the cards
	sink    *sink
	log     []game.Event
	logCut  int // events dropped from the front of log
	past    []saved
	undone  int
	step    int // counts applied actions, so that clients can tell news from repeats
	last    lastMove
	tally   tally
}

// lastMove is what the table should look at after an action.
type lastMove struct {
	Seat  int8
	Type  string
	Slots []int8
	Links []int8
}

// New creates a match.
func New(players []game.PlayerInfo, cfg game.Config) (*Game, error) {
	return newWithRng(players, cfg, mrand.New(mrand.NewSource(game.NewSeed())))
}

func newWithRng(players []game.PlayerInfo, cfg game.Config, rng *mrand.Rand) (*Game, error) {
	if len(players) < MinPlayers || len(players) > MaxPlayers {
		return nil, fmt.Errorf("런던 상회는 %d-%d명이 플레이합니다", MinPlayers, MaxPlayers)
	}
	g := &Game{rng: rng, botRng: mrand.New(mrand.NewSource(rng.Int63())), sink: &sink{}, last: lastMove{Seat: -1}}
	for i, p := range players {
		g.players = append(g.players, player{ID: p.ID, Name: p.Name, IsBot: p.IsBot,
			Level: p.BotLevel})
		g.sink.ids[i], g.sink.names[i] = p.ID, p.Name
	}
	g.t = newTable(len(players), parseOptions(cfg.Options).Length == "short", rng)
	g.t.Log = g.sink
	g.tally.record(g.t)
	return g, nil
}

func init() {
	game.Register(game.Definition{
		ID:               GameID,
		Order:            13,
		Name:             "London Merchants",
		Subtitle:         "런던 상회",
		Description:      "산업혁명기 런던에 공장과 석탄장, 양조장을 짓고 거래소에 물건을 파는 경영 전략 게임입니다. 운하 시대가 끝나면 지도가 비워지고 철도 시대가 열려요. 내 석탄장의 석탄을 남이 쓰면 내 수입이 오르는, 얽히고설킨 경제가 재미의 핵심입니다. (브라스: 버밍엄에서 영감을 받은 비영리 팬메이드, 공식 제품 아님)",
		MinPlayers:       MinPlayers,
		MaxPlayers:       MaxPlayers,
		SupportsBot:      true,
		BotLevels:        true,
		BotNormal:        true,
		Duration:         "40-90분",
		Tags:             []string{"전략", "경영", "2-4인"},
		DefaultOptions:   func() json.RawMessage { b, _ := NormalizeOptions(nil); return b }(),
		NormalizeOptions: NormalizeOptions,
		Factory: func(players []game.PlayerInfo, cfg game.Config) (game.Game, error) {
			return New(players, cfg)
		},
	})
}

// ---------- game.Game plumbing ----------

func (g *Game) ID() string       { return GameID }
func (g *Game) IsFinished() bool { return g.t.Phase == phaseOver }

func (g *Game) CurrentTurnPlayerID() string {
	if g.IsFinished() {
		return ""
	}
	return g.players[g.t.cur()].ID
}

func (g *Game) seat(id string) int8 {
	for i, p := range g.players {
		if p.ID == id {
			return int8(i)
		}
	}
	return -1
}

// Standings: most points, then the higher income, then the most money.
func (g *Game) Standings() []game.Standing {
	seats := make([]int, len(g.players))
	for i := range seats {
		seats[i] = i
	}
	cmp := func(a, b int) int { return g.t.compare(int8(a), int8(b)) }
	sort.SliceStable(seats, func(i, j int) bool { return cmp(seats[i], seats[j]) > 0 })
	out := make([]game.Standing, 0, len(seats))
	for i, s := range seats {
		st := game.Standing{Rank: i + 1, PlayerID: g.players[s].ID, Name: g.players[s].Name, Score: int(g.t.Seats[s].VP)}
		if i > 0 && cmp(seats[i-1], s) == 0 {
			st.Rank = out[i-1].Rank
		}
		out = append(out, st)
	}
	return out
}

// compare is positive when seat a is ahead of seat b.
func (t *table) compare(a, b int8) int {
	x, y := t.Seats[a], t.Seats[b]
	if d := int(x.VP - y.VP); d != 0 {
		return d
	}
	if d := incomeLevel(int(x.Income)) - incomeLevel(int(y.Income)); d != 0 {
		return d
	}
	return int(x.Money - y.Money)
}

// request is every action's payload.
type request struct {
	Card  *int8    `json:"card"`
	Kind  string   `json:"kind"`
	Slot  *int8    `json:"slot"`
	Buyer *int8    `json:"buyer"`
	Links []int8   `json:"links"`
	Kinds []string `json:"kinds"`
	Cards []int8   `json:"cards"`
	Coal  []int8   `json:"coal"`
	Iron  []int8   `json:"iron"`
	Jars  []int8   `json:"jars"`
}

var moveTypes = map[string]int8{
	"build": mvBuild, "road": mvRoad, "develop": mvDevelop, "sell": mvSell, "sell_done": mvSold,
	"loan": mvLoan, "scout": mvScout, "pass": mvPass, "end_turn": mvEnd, "raze": mvRaze,
}

func (m move) typeName() string {
	for k, v := range moveTypes {
		if v == m.Type {
			return k
		}
	}
	return ""
}

func parseMove(a game.Action) (move, error) {
	typ, ok := moveTypes[a.Type]
	if !ok {
		return move{}, fmt.Errorf("알 수 없는 행동: %s", a.Type)
	}
	m := newMove(typ)
	var r request
	if len(a.Payload) > 0 {
		if err := json.Unmarshal(a.Payload, &r); err != nil {
			return m, errors.New("잘못된 요청입니다")
		}
	}
	for _, f := range []struct {
		to   *int8
		from *int8
	}{{&m.Card, r.Card}, {&m.Slot, r.Slot}, {&m.Buyer, r.Buyer}} {
		if f.from != nil {
			*f.to = *f.from
		}
	}
	m.Kind = kindOf(r.Kind)
	copy(m.Links[:], r.Links)
	copy(m.Extra[:], r.Cards)
	copy(m.CoalAt[:], r.Coal)
	copy(m.IronAt[:], r.Iron)
	copy(m.JarAt[:], r.Jars)
	for i, k := range r.Kinds {
		if i < len(m.Dev) {
			m.Dev[i] = kindOf(k)
		}
	}
	return m, nil
}

// action is the reverse of parseMove.
func (m move) action() game.Action {
	r := request{}
	if m.Card >= 0 {
		r.Card = &m.Card
	}
	if m.Slot >= 0 {
		r.Slot = &m.Slot
	}
	if m.Buyer >= 0 {
		r.Buyer = &m.Buyer
	}
	if m.Kind >= 0 {
		r.Kind = kindKeys[m.Kind]
	}
	for _, l := range m.Links {
		if l >= 0 {
			r.Links = append(r.Links, l)
		}
	}
	for _, k := range m.Dev {
		if k >= 0 {
			r.Kinds = append(r.Kinds, kindKeys[k])
		}
	}
	for _, c := range m.Extra {
		if c >= 0 {
			r.Cards = append(r.Cards, c)
		}
	}
	r.Coal, r.Iron, r.Jars = m.CoalAt[:], m.IronAt[:], m.JarAt[:]
	b, _ := json.Marshal(r)
	return game.Action{Type: m.typeName(), Payload: b}
}

// ApplyAction implements game.Game.
func (g *Game) ApplyAction(playerID string, action game.Action) (game.ActionResult, error) {
	if g.IsFinished() {
		return game.ActionResult{}, errors.New("이미 끝난 게임입니다")
	}
	seat := g.seat(playerID)
	if seat < 0 {
		return game.ActionResult{}, errors.New("이 게임의 참가자가 아닙니다")
	}
	if seat != g.t.cur() {
		return game.ActionResult{}, errors.New("지금은 내 차례가 아닙니다")
	}
	if action.Type == "undo" {
		return g.undo(seat)
	}
	m, err := parseMove(action)
	if err != nil {
		return game.ActionResult{}, err
	}
	before := *g.t
	g.sink.events = nil
	if err := g.t.do(m); err != nil {
		return game.ActionResult{}, err
	}
	g.last = changed(&before, g.t, seat, m)
	g.past = append(g.past, saved{before, g.logCut + len(g.log)})
	if m.Type == mvEnd || m.Type == mvRaze {
		g.endedTurn(&before)
	} else if g.players[seat].IsBot && g.t.Phase == phaseEnd {
		// Bots have no second thoughts.
		mid := *g.t
		if err := g.t.do(newMove(mvEnd)); err != nil {
			return game.ActionResult{}, err
		}
		g.endedTurn(&mid)
	}
	g.step++
	return g.finish(), nil
}

// endedTurn looks after what lies beyond the table when a turn is over.
func (g *Game) endedTurn(before *table) {
	g.past, g.undone = nil, 0
	if g.t.Phase == phaseBreak {
		g.t.startRail(g.rng)
	}
	if g.t.Round != before.Round || g.t.Rail != before.Rail || g.t.Phase == phaseOver {
		g.tally.record(g.t)
	}
	if g.t.Phase == phaseOver {
		st := g.Standings()
		win := st[0]
		if tie := game.TieText(st); tie != "" {
			g.t.say("finish", g.seat(win.PlayerID), true, "🏆 %s (%d점)", tie, win.Score)
			return
		}
		g.t.say("finish", g.seat(win.PlayerID), true, "🏆 %s님이 %d점으로 이겼습니다!", win.Name, win.Score)
	}
}

func (g *Game) undo(seat int8) (game.ActionResult, error) {
	if len(g.past) == 0 || g.t.Phase == phaseDebt {
		return game.ActionResult{}, errors.New("되돌릴 행동이 없습니다")
	}
	if g.undone >= maxUndo {
		return game.ActionResult{}, errors.New("이번 차례에는 더 되돌릴 수 없습니다")
	}
	g.undone++
	s := g.past[len(g.past)-1]
	g.past = g.past[:len(g.past)-1]
	*g.t = s.t
	g.log = g.log[:max(0, s.log-g.logCut)]
	g.last = lastMove{Seat: seat, Type: "undo"}
	g.step++
	g.sink.events = nil
	g.t.say("info", seat, false, "%s님이 행동을 되돌렸습니다", g.t.name(seat))
	return game.ActionResult{Events: g.sink.events}, nil // not worth a line in the log
}

func (g *Game) finish() game.ActionResult {
	evs := g.sink.events
	g.sink.events = nil
	g.log = append(g.log, evs...)
	if extra := len(g.log) - 80; extra > 0 {
		g.log = append([]game.Event(nil), g.log[extra:]...)
		g.logCut += extra
	}
	return game.ActionResult{Events: evs, Finished: g.IsFinished()}
}

// changed lists the places a move touched.
func changed(a, b *table, seat int8, m move) lastMove {
	l := lastMove{Seat: seat, Type: m.typeName()}
	for i := range a.Slots {
		if a.Slots[i] != b.Slots[i] {
			l.Slots = append(l.Slots, int8(i))
		}
	}
	for i := range a.Links {
		if a.Links[i] != b.Links[i] {
			l.Links = append(l.Links, int8(i))
		}
	}
	return l
}

// TimeoutAction implements game.TimeoutHandler: finish what was started, or
// give up the least useful card.
func (g *Game) TimeoutAction(playerID string) (game.Action, bool) {
	seat := g.seat(playerID)
	if g.IsFinished() || seat < 0 || seat != g.t.cur() {
		return game.Action{}, false
	}
	return g.t.idleMove(seat).action(), true
}

// idleMove is the least a seat can do to move the game on.
func (t *table) idleMove(seat int8) move {
	switch t.Phase {
	case phaseSell:
		return newMove(mvSold)
	case phaseEnd:
		return newMove(mvEnd)
	case phaseDebt:
		m := newMove(mvRaze)
		m.Slot = t.razeChoice(seat)
		return m
	}
	m := newMove(mvPass)
	m.Card = t.spareCard(seat)
	return m
}
