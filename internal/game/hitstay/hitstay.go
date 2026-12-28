// Package hitstay is 히트 스테이 (Hit & Stay), a betting game for 2–7 players
// inspired by the HIT, STAY main match of the show 데블스 플랜.
//
// An eight-sided die sets the limit of the round, 5–12. Everyone gets three
// cards and turns one of them up. The players bet, take more cards face up for
// as long as they like, and bet again; whoever comes closest to the limit
// without passing it takes the pot. Nobody can bet more than the poorest player
// still in the round has, so there are no side pots.
//
// The arithmetic is in odds.go, the bots in bot.go.
package hitstay

import (
	"encoding/json"
	"errors"
	"fmt"
	mrand "math/rand"
	"slices"
	"strings"
	"time"

	"webboardgames/internal/game"
)

const (
	GameID     = "hitstay"
	MinPlayers = 2
	MaxPlayers = 7

	handSize = 3
	minLimit = 5
	maxLimit = 12
)

// Phases of a round.
const (
	PhaseOpen = "open" // everyone picks the card to turn up
	PhaseBet1 = "bet1"
	PhaseDraw = "draw"
	PhaseBet2 = "bet2"
	PhaseShow = "show"
	PhaseDone = "done"
)

const (
	showPause = 20 * time.Second // after a showdown
	foldPause = 8 * time.Second  // after everyone else folded
)

// deckOf is how many cards of each value there are.
var deckOf = map[int]int{-1: 7, 1: 7, 2: 6, 3: 5, 4: 4, 5: 3, 6: 2, 7: 1}

// Options are the lobby settings.
type Options struct {
	Rounds int `json:"rounds"` // 0 = until one player is left
	Chips  int `json:"chips"`
}

// NormalizeOptions parses room options.
func NormalizeOptions(raw json.RawMessage) (json.RawMessage, error) {
	o := Options{Rounds: 20}
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &o); err != nil {
			return nil, errors.New("잘못된 게임 설정입니다")
		}
	}
	if !slices.Contains([]int{0, 10, 20}, o.Rounds) {
		o.Rounds = 20
	}
	if !slices.Contains([]int{20, 30, 50}, o.Chips) {
		o.Chips = 30
	}
	b, _ := json.Marshal(o)
	return b, nil
}

func parseOptions(raw json.RawMessage) (o Options) {
	norm, err := NormalizeOptions(raw)
	if err != nil {
		norm, _ = NormalizeOptions(nil)
	}
	_ = json.Unmarshal(norm, &o)
	return o
}

// rise is after how many rounds the ante goes up.
func (o Options) rise() int {
	if o.Rounds == 10 {
		return 5
	}
	return 10
}

// How a round ended for a seat.
const (
	ResultWin  = "win"
	ResultDraw = "draw"
	ResultLose = "lose"
	ResultOver = "over"
	ResultFold = "fold"
)

type seat struct {
	ID    string
	Name  string
	IsBot bool
	Level string // bots only

	Chips  int
	Out    bool
	OutAt  int   // the round it went out in
	Cards  []int // the first three were dealt, the others were hits
	Open   int   // which of the first three is turned up, -1 = not chosen
	Folded bool
	Stayed bool
	Bet    int     // this betting round
	Paid   int     // this round, the ante included
	Acted  bool    // has answered the last raise
	Press  float64 // raises compared to the pot, first betting round
	Press2 float64 // the same, second one
	Did    string  // last move, for the seat
	Result string
	Net    int
	Ready  bool

	tally tally
}

func sum(cards []int) (t int) {
	for _, c := range cards {
		t += c
	}
	return t
}

func (p *seat) live() bool { return !p.Out && !p.Folded }

// Game is the engine.
type Game struct {
	players []*seat
	opts    Options
	rng     *mrand.Rand
	clock   func() time.Time
	phase   string
	round   int // from 1
	limit   int
	ante    int
	pot     int
	first   int // the seat that starts, one further every round
	turn    int // -1 when nobody in particular is to move
	deck    []int
	shown   bool // the hidden cards of those still in are open
	wakeAt  time.Time
	seq     int
	say     string
	log     []string
}

func init() {
	game.Register(game.Definition{
		ID:               GameID,
		Order:            16,
		Name:             "Hit & Stay",
		Subtitle:         "히트 스테이",
		Description:      "주사위가 정한 한계 숫자에 가장 가깝게, 하지만 넘지 않게! 카드 세 장 중 한 장만 공개하고 베팅한 뒤, 더 받거나 멈추고 다시 한 번 베팅합니다. 이미 넘었어도 티 내지 않으면 이길 수 있는 심리 베팅 게임이에요. 예능 <데블스 플랜>의 메인 매치 <HIT, STAY>에서 영감을 받았습니다. (진짜 돈은 걸지 않습니다)",
		MinPlayers:       MinPlayers,
		MaxPlayers:       MaxPlayers,
		SupportsBot:      true,
		BotLevels:        true,
		BotNormal:        true,
		Duration:         "15-40분",
		Tags:             []string{"카드", "베팅", "블러핑"},
		DefaultOptions:   func() json.RawMessage { b, _ := NormalizeOptions(nil); return b }(),
		NormalizeOptions: NormalizeOptions,
		Factory: func(players []game.PlayerInfo, cfg game.Config) (game.Game, error) {
			return New(players, cfg)
		},
	})
}

// New starts a match.
func New(players []game.PlayerInfo, cfg game.Config) (*Game, error) {
	return newWithSeed(players, game.NewSeed(), parseOptions(cfg.Options))
}

func newWithSeed(players []game.PlayerInfo, seed int64, opts Options) (*Game, error) {
	if len(players) < MinPlayers || len(players) > MaxPlayers {
		return nil, fmt.Errorf("히트 스테이는 %d-%d명까지 플레이할 수 있습니다", MinPlayers, MaxPlayers)
	}
	g := &Game{opts: opts, rng: mrand.New(mrand.NewSource(seed)), clock: time.Now}
	for _, pi := range players {
		p := &seat{ID: pi.ID, Name: pi.Name, IsBot: pi.IsBot, Chips: opts.Chips}
		if pi.IsBot {
			if p.Level = pi.BotLevel; p.Level != game.BotNormal {
				p.Level = game.NormalizeBotLevel(p.Level)
			}
		}
		p.tally.chips = []int{opts.Chips}
		g.players = append(g.players, p)
	}
	g.first = g.rng.Intn(len(g.players)) - 1
	g.startRound()
	return g, nil
}

func (g *Game) logf(format string, a ...any) {
	g.say = fmt.Sprintf(format, a...)
	g.log = append(g.log, g.say)
}

func (g *Game) startRound() {
	n := len(g.players)
	g.round++
	g.seq++
	for g.first = (g.first + 1) % n; g.players[g.first].Out; {
		g.first = (g.first + 1) % n
	}
	g.deck = g.deck[:0]
	for v := -1; v <= 7; v++ {
		for range deckOf[v] {
			g.deck = append(g.deck, v)
		}
	}
	g.rng.Shuffle(len(g.deck), func(i, j int) { g.deck[i], g.deck[j] = g.deck[j], g.deck[i] })

	g.phase, g.turn, g.pot, g.shown = PhaseOpen, -1, 0, false
	g.limit = minLimit + g.rng.Intn(maxLimit-minLimit+1)
	g.ante = 1 + (g.round-1)/g.opts.rise()
	for _, p := range g.players {
		if !p.Out {
			g.ante = min(g.ante, p.Chips)
		}
	}
	for _, p := range g.players {
		p.Cards, p.Open, p.Folded, p.Stayed, p.Bet, p.Paid, p.Acted, p.Press, p.Press2 = nil, -1, false, false, 0, 0, false, 0, 0
		p.Did, p.Result, p.Net, p.Ready = "", "", 0, false
		if !p.Out {
			p.Chips -= g.ante
			p.Paid = g.ante
			g.pot += g.ante
			p.tally.rounds++
		}
	}
	for range handSize {
		for k := range n {
			if p := g.players[(g.first+k)%n]; !p.Out {
				p.Cards = append(p.Cards, g.draw())
			}
		}
	}
	g.logf("🎲 %d라운드: 한계 숫자는 %d, 기본 칩 %d개", g.round, g.limit, g.ante)
	for i, p := range g.players {
		if p.IsBot && !p.Out {
			p.Open = g.botOpens(i)
		}
	}
	g.openWhenReady()
}

func (g *Game) draw() int {
	c := g.deck[len(g.deck)-1]
	g.deck = g.deck[:len(g.deck)-1]
	return c
}

func (g *Game) count(f func(p *seat) bool) (n int) {
	for _, p := range g.players {
		if f(p) {
			n++
		}
	}
	return n
}

func (g *Game) inRound() int { return g.count((*seat).live) }

func (g *Game) openWhenReady() {
	if g.count(func(p *seat) bool { return !p.Out && p.Open < 0 }) > 0 {
		return
	}
	g.startBet(PhaseBet1)
}

// cap is the most anyone may have bet in this betting round: what the poorest
// player still in can pay.
func (g *Game) cap() int {
	m := -1
	for _, p := range g.players {
		if p.live() && (m < 0 || p.Chips+p.Bet < m) {
			m = p.Chips + p.Bet
		}
	}
	return m
}

// high is the bet to match.
func (g *Game) high() (m int) {
	for _, p := range g.players {
		m = max(m, p.Bet)
	}
	return m
}

// from is the first seat at or after s that f holds for, or -1.
func (g *Game) from(s int, f func(p *seat) bool) int {
	n := len(g.players)
	for k := range n {
		if i := (s + k) % n; f(g.players[i]) {
			return i
		}
	}
	return -1
}

func (g *Game) startBet(phase string) {
	g.phase = phase
	g.seq++
	for _, p := range g.players {
		p.Bet, p.Acted = 0, false
		if p.live() {
			p.Did = ""
		}
	}
	if g.cap() == 0 { // somebody has nothing left to bet
		g.logf("💰 칩이 없는 사람이 있어 베팅 없이 넘어갑니다.")
		g.afterBet()
		return
	}
	g.turn = g.from(g.first, (*seat).live)
}

func (g *Game) afterBet() {
	for _, p := range g.players {
		p.Bet, p.Acted = 0, false
	}
	if g.phase == PhaseBet1 {
		g.phase = PhaseDraw
		g.seq++
		for _, p := range g.players {
			if p.live() {
				p.Did = ""
			}
		}
		g.turn = g.from(g.first, (*seat).live)
		return
	}
	g.settle()
}

// nextBet moves on after a bet or a fold.
func (g *Game) nextBet() {
	if g.inRound() == 1 {
		g.settle()
		return
	}
	next := g.from(g.turn+1, func(p *seat) bool { return p.live() && !p.Acted })
	if next < 0 {
		g.afterBet()
		return
	}
	g.turn = next
}

func (g *Game) seatOf(id string) int {
	return slices.IndexFunc(g.players, func(p *seat) bool { return p.ID == id })
}

// ID implements game.Game.
func (g *Game) ID() string { return GameID }

// IsFinished implements game.Game.
func (g *Game) IsFinished() bool { return g.phase == PhaseDone }

func (g *Game) betting() bool { return g.phase == PhaseBet1 || g.phase == PhaseBet2 }

// CurrentTurnPlayerID implements game.Game.
func (g *Game) CurrentTurnPlayerID() string {
	if g.turn < 0 {
		return ""
	}
	return g.players[g.turn].ID
}

// ActivePlayerIDs implements game.MultiActor.
func (g *Game) ActivePlayerIDs() (ids []string) {
	for i, p := range g.players {
		owes := i == g.turn
		switch g.phase {
		case PhaseOpen:
			owes = !p.Out && p.Open < 0
		case PhaseShow:
			owes = !p.Out && !p.IsBot && !p.Ready
		}
		if owes {
			ids = append(ids, p.ID)
		}
	}
	return ids
}

// Standings implements game.Game: most chips; without any, whoever lasted
// longer.
func (g *Game) Standings() []game.Standing {
	better := func(a, b *seat) bool {
		if a.Out && b.Out {
			return a.OutAt > b.OutAt
		}
		return a.Chips > b.Chips
	}
	out := make([]game.Standing, 0, len(g.players))
	for _, p := range g.players {
		rank := 1 + g.count(func(o *seat) bool { return better(o, p) })
		out = append(out, game.Standing{Rank: rank, PlayerID: p.ID, Name: p.Name, Score: p.Chips})
	}
	slices.SortStableFunc(out, func(a, b game.Standing) int { return a.Rank - b.Rank })
	return out
}

type request struct {
	Card int `json:"card"`
	To   int `json:"to"`
}

func act(kind string, p any) game.Action {
	b, _ := json.Marshal(p)
	return game.Action{Type: kind, Payload: b}
}

// ApplyAction implements game.Game. Moves: "open" {card} turns up one of the
// three cards, "bet" {to} calls or raises to that many chips in this betting
// round, "fold", "hit", "stay" and "next" (result seen).
func (g *Game) ApplyAction(playerID string, a game.Action) (game.ActionResult, error) {
	fail := func(msg string) (game.ActionResult, error) { return game.ActionResult{}, errors.New(msg) }
	s := g.seatOf(playerID)
	if s < 0 {
		return fail("이 게임의 참가자가 아닙니다")
	}
	if g.phase == PhaseDone {
		return fail("이미 끝난 게임입니다")
	}
	var r request
	if len(a.Payload) > 0 {
		if err := json.Unmarshal(a.Payload, &r); err != nil {
			return fail("잘못된 요청입니다")
		}
	}
	p := g.players[s]
	switch a.Type {
	case "open":
		if g.phase != PhaseOpen || p.Out || p.Open >= 0 {
			return fail("지금은 카드를 공개할 수 없습니다")
		}
		if r.Card < 0 || r.Card >= handSize {
			return fail("세 장 중 한 장을 고르세요")
		}
		p.Open = r.Card
		g.openWhenReady()
	case "bet", "fold":
		if !g.betting() || s != g.turn {
			return fail("지금은 베팅할 차례가 아닙니다")
		}
		if a.Type == "fold" {
			g.fold(p)
		} else if err := g.bet(p, r.To); err != nil {
			return game.ActionResult{}, err
		}
		g.nextBet()
	case "hit", "stay":
		if g.phase != PhaseDraw || s != g.turn {
			return fail("지금은 카드를 받을 차례가 아닙니다")
		}
		g.take(p, a.Type == "hit")
	case "next":
		if g.phase != PhaseShow || p.Out {
			return fail("지금은 결과를 보는 중이 아닙니다")
		}
		p.Ready = true
		if len(g.ActivePlayerIDs()) == 0 {
			return g.advance(), nil
		}
		return game.ActionResult{}, nil
	default:
		return fail("알 수 없는 액션: " + a.Type)
	}
	g.seq++
	return game.ActionResult{}, nil
}

func (g *Game) fold(p *seat) {
	p.Folded, p.Did, p.Result = true, "폴드", ResultFold
	p.tally.folds++
	g.logf("🏳️ %s님 폴드", p.Name)
}

func (g *Game) bet(p *seat, to int) error {
	high, most := g.high(), g.cap()
	switch {
	case to < max(high, 1):
		return fmt.Errorf("적어도 %d개는 걸어야 합니다", max(high, 1))
	case to > most:
		return fmt.Errorf("칩이 가장 적은 사람에 맞춰 %d개까지만 걸 수 있습니다", most)
	}
	add := to - p.Bet
	size := float64(to-high) / float64(g.pot+high-p.Bet)
	switch {
	case to == high:
		p.Did = "콜"
		g.logf("💰 %s님 콜 (+%d)", p.Name, add)
	case high == 0:
		p.Did = fmt.Sprintf("베팅 %d", to)
		g.logf("💰 %s님 %d개로 베팅 시작", p.Name, to)
	default:
		p.Did = fmt.Sprintf("레이즈 %d", to)
		g.logf("🔺 %s님 %d개로 레이즈", p.Name, to)
	}
	if to > high {
		for _, o := range g.players {
			o.Acted = false
		}
		if to > 1 || high > 0 { // the one chip to open with says nothing
			p.tally.raises++
			if g.phase == PhaseBet1 {
				p.Press += size
			} else {
				p.Press2 += size
			}
		}
	}
	p.Chips -= add
	p.Bet, p.Paid = to, p.Paid+add
	p.Acted = true
	g.pot += add
	return nil
}

func (g *Game) take(p *seat, hit bool) {
	if hit {
		c := g.draw()
		p.Cards = append(p.Cards, c)
		p.Did = "히트"
		p.tally.hits++
		g.logf("🃏 %s님 히트: %d", p.Name, c)
	} else {
		p.Stayed, p.Did = true, "스테이"
		g.logf("✋ %s님 스테이", p.Name)
	}
	for _, o := range g.players {
		if o.live() && !o.Stayed && g.lost(o) {
			o.Stayed, o.Did = true, "자동 스테이"
			g.logf("✋ %s님은 한계 안으로 돌아올 수 없어 자동 스테이", o.Name)
		}
	}
	next := g.from(g.turn+1, func(p *seat) bool { return p.live() && !p.Stayed })
	if next >= 0 && len(g.deck) > 0 {
		g.turn = next
		return
	}
	if next >= 0 {
		g.logf("🃏 카드가 다 떨어졌습니다.")
	}
	g.startBet(PhaseBet2)
}

// lost reports whether the open cards alone show that a hand cannot get back
// under the limit, even if every -1 not seen yet were in it. It tells nobody
// anything new, and stops people from drawing the whole deck for nothing.
func (g *Game) lost(p *seat) bool {
	seen, left := p.Cards[p.Open]+sum(p.Cards[handSize:]), deckOf[-1]
	for _, o := range g.players {
		for j, c := range o.Cards {
			if c == -1 && (j == o.Open || j >= handSize) {
				left--
			}
		}
	}
	return seen-left > g.limit
}

// rankOf orders hands: 0 is over the limit, then closer is better and among
// equals more cards.
func rankOf(limit, total, cards int) int {
	if total > limit {
		return 0
	}
	return 1 + (maxGap-(limit-total))*maxCards + cards
}

// settle ends the round: the best hand, or whoever is the only one left, takes
// the pot.
func (g *Game) settle() {
	g.phase, g.turn = PhaseShow, -1
	g.seq++
	best, winners := -1, []int{}
	contested := g.inRound() > 1
	g.shown = contested
	n := len(g.players)
	for k := range n {
		i := (g.first + k) % n
		p := g.players[i]
		if !p.live() {
			continue
		}
		r := rankOf(g.limit, sum(p.Cards), len(p.Cards))
		if r > best {
			best, winners = r, winners[:0]
		}
		if r == best {
			winners = append(winners, i)
		}
	}
	// What cannot be shared goes to those who play first.
	share, rest := g.pot/len(winners), g.pot%len(winners)
	won := map[int]int{}
	for k, i := range winners {
		won[i] = share
		if k < rest {
			won[i]++
		}
		g.players[i].Chips += won[i]
	}
	var names []string
	for i, p := range g.players {
		if p.Out {
			p.tally.chips = append(p.tally.chips, 0)
			continue
		}
		p.Bet = 0
		p.Net = won[i] - p.Paid
		over := sum(p.Cards) > g.limit
		switch {
		case p.Folded:
			p.Result = ResultFold
		case won[i] > 0 || slices.Contains(winners, i):
			p.Result = ResultWin
			if len(winners) > 1 {
				p.Result = ResultDraw
			}
			names = append(names, p.Name)
		case over:
			p.Result = ResultOver
		default:
			p.Result = ResultLose
		}
		p.tally.settle(p, contested, over, g.pot)
	}
	who := strings.Join(names, ", ")
	switch {
	case !contested:
		g.logf("🏆 모두 폴드해 %s님이 칩 %d개를 가져갑니다", who, g.pot)
	case best == 0:
		g.logf("💥 남은 사람이 모두 한계를 넘어 칩 %d개를 나눕니다 (%s)", g.pot, who)
	case len(winners) > 1:
		g.logf("🤝 무승부! %s님이 칩 %d개를 나눕니다", who, g.pot)
	default:
		w := g.players[winners[0]]
		g.logf("🏆 %s님이 %d(%d장)로 칩 %d개를 가져갑니다", w.Name, sum(w.Cards), len(w.Cards), g.pot)
	}
	for _, p := range g.players {
		if !p.Out && p.Chips == 0 {
			p.Out, p.OutAt = true, g.round
			g.log = append(g.log, fmt.Sprintf("💀 %s님이 칩을 모두 잃어 탈락했습니다", p.Name))
		}
	}
	d := foldPause
	if contested {
		d = showPause
	}
	if !g.people() {
		d = 0
	}
	g.wakeAt = g.clock().Add(d)
}

// people reports whether a person is still playing.
func (g *Game) people() bool {
	return g.count(func(p *seat) bool { return !p.IsBot && !p.Out }) > 0
}

func (g *Game) advance() game.ActionResult {
	in := g.count(func(p *seat) bool { return !p.Out })
	// Nobody has to sit and watch the bots finish.
	left := g.people() || g.count(func(p *seat) bool { return !p.IsBot }) == 0
	if in > 1 && left && (g.opts.Rounds == 0 || g.round < g.opts.Rounds) {
		g.startRound()
		return game.ActionResult{}
	}
	g.phase = PhaseDone
	g.seq++
	st := g.Standings()
	text := fmt.Sprintf("🏆 %s님 승리! (칩 %d개)", st[0].Name, st[0].Score)
	if st[1].Rank == 1 {
		text = fmt.Sprintf("🤝 공동 우승 (칩 %d개)", st[0].Score)
	}
	g.logf("%s", text)
	return game.ActionResult{Events: []game.Event{{Kind: "finish", Text: text, Highlight: true}}, Finished: true}
}

// WakeAfter implements game.Waker: the result moves on after a while.
func (g *Game) WakeAfter() time.Duration {
	if g.phase != PhaseShow {
		return 0
	}
	return max(g.wakeAt.Sub(g.clock()), time.Millisecond)
}

// Wake implements game.Waker.
func (g *Game) Wake() (game.ActionResult, bool) {
	if g.phase != PhaseShow || g.clock().Before(g.wakeAt) {
		return game.ActionResult{}, false
	}
	return g.advance(), true
}

// TimeoutAction implements game.TimeoutHandler: the move that risks least.
func (g *Game) TimeoutAction(playerID string) (game.Action, bool) {
	s := g.seatOf(playerID)
	if s < 0 || !slices.Contains(g.ActivePlayerIDs(), playerID) {
		return game.Action{}, false
	}
	p := g.players[s]
	switch g.phase {
	case PhaseOpen:
		return act("open", request{Card: g.rng.Intn(handSize)}), true
	case PhaseBet1, PhaseBet2:
		if g.high()-p.Bet > 1 {
			return game.Action{Type: "fold"}, true
		}
		return act("bet", request{To: max(g.high(), 1)}), true
	case PhaseDraw:
		return game.Action{Type: "stay"}, true
	}
	return game.Action{Type: "next"}, true
}
