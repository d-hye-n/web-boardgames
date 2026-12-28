// Package blackjack is 블랙잭 (Blackjack) for 1–7 players against the house.
//
// Everyone starts with the same chips and plays the same number of hands; the
// most chips at the end win, alone it is about how many are left. Bets are
// placed secretly at the same time, then the usual rules apply: insurance,
// double down, split and, with the kind dealer, late surrender. The last hand
// has no betting limit.
//
// The dealer comes in three strengths. The strongest one is not bound to 17:
// they look at the hands on the table and stop or draw as it pays the house. In
// return a blackjack pays 2:1 there.
//
// The arithmetic is in ev.go, simulated rounds in sim.go, the bots in bot.go.
package blackjack

import (
	"encoding/json"
	"errors"
	"fmt"
	mrand "math/rand"
	"slices"
	"time"

	"webboardgames/internal/game"
)

const (
	GameID     = "blackjack"
	MinPlayers = 1
	MaxPlayers = 7

	StartChips = 1000
	Loan       = 500 // lent once to whoever cannot bet any more, taken off the score
	MinBet     = 50
	MaxBet     = 500 // not on the last hand
	BetStep    = 10
	maxHands   = 4 // per seat, by splitting
)

const (
	PhaseBet       = "bet"
	PhaseInsurance = "insurance"
	PhasePlay      = "play"
	PhaseDealer    = "dealer"
	PhasePayout    = "payout"
	PhaseDone      = "done"
)

// Dealer levels.
const (
	LevelKind   = "kind"
	LevelCasino = "casino"
	LevelMaster = "master"
)

type level struct {
	Name string
	r    rules
}

func (l level) rules(decks int) rules {
	l.r.Decks = decks
	return l.r
}

var levels = map[string]level{
	LevelKind:   {"순한 딜러", rules{Surrender: true}},
	LevelCasino: {"카지노 딜러", rules{H17: true}},
	LevelMaster: {"승부사 딜러", rules{Free: true, Double21: true}},
}

const (
	dealerPause = 1100 * time.Millisecond // between two dealer cards
	payoutPause = 12 * time.Second
)

// Options are the lobby settings.
type Options struct {
	Dealer string `json:"dealer"`
	Hands  int    `json:"hands"`
	Decks  int    `json:"decks"`
}

// NormalizeOptions parses room options.
func NormalizeOptions(raw json.RawMessage) (json.RawMessage, error) {
	var o Options
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &o); err != nil {
			return nil, errors.New("잘못된 게임 설정입니다")
		}
	}
	if _, ok := levels[o.Dealer]; !ok {
		o.Dealer = LevelCasino
	}
	if !slices.Contains([]int{10, 15, 20}, o.Hands) {
		o.Hands = 10
	}
	if !slices.Contains([]int{1, 2, 6}, o.Decks) {
		o.Decks = 6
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

// A card is 0–51: rank card%13 (0 = ace, 10–12 = J Q K), suit card/13.
func value(card int8) int { return min(int(card)%13, 9) }

func total(cards []int8) (t int, soft bool) {
	for _, c := range cards {
		t, soft = add(t, soft, value(c))
	}
	return t, soft
}

func isBlackjack(cards []int8) bool {
	t, _ := total(cards)
	return len(cards) == 2 && t == 21
}

// How a hand ended.
const (
	ResultBlackjack = "blackjack"
	ResultWin       = "win"
	ResultPush      = "push"
	ResultLose      = "lose"
	ResultBust      = "bust"
	ResultSurrender = "surrender"
)

type hand struct {
	Cards     []int8
	Bet       int
	Doubled   bool
	Split     bool // came from a split: 21 is not a blackjack
	Done      bool
	Surrender bool
	Result    string // set by the payout
	Net       int
}

func (h *hand) natural() bool { return !h.Split && isBlackjack(h.Cards) }

// live hands are the ones the dealer still has to beat.
func (h *hand) live() bool {
	t, _ := total(h.Cards)
	return t <= 21 && !h.Surrender && !h.natural()
}

type seat struct {
	ID    string
	Name  string
	IsBot bool
	Level string // bots only

	Chips    int
	Borrowed int
	Out      bool
	Bet      int // this hand's first bet, 0 = not placed yet
	Insured  int
	Asked    bool // insurance: has answered
	Hands    []hand
	Ready    bool // payout seen
	Net      int  // this hand, set by the payout

	tally tally
}

func (p *seat) score() int { return p.Chips - p.Borrowed }

// Game is the engine.
type Game struct {
	players []*seat
	opts    Options
	rules   rules
	rng     *mrand.Rand
	clock   func() time.Time
	phase   string
	hand    int // from 1
	first   int // the seat that plays first, one further every hand
	turn    int
	at      int    // the hand of that seat being played
	shoe    []int8 // the last card is the next one
	discard []int8
	dealer  []int8 // [1] is the hole card
	shown   bool   // the hole card is face up
	fresh   bool   // the shoe was shuffled for this hand
	wakeAt  time.Time
	seq     int
	say     string // what just happened, for the banner
	log     []string

	tipSeq  int // cached tips: valid while seq == tipSeq
	tip     []choice
	edgeAt  int // cached edge: valid for this hand
	edgeNow float64
	betTip  map[int]int // suggested bets this hand
}

func init() {
	game.Register(game.Definition{
		ID:               GameID,
		Order:            15,
		Name:             "Blackjack",
		Subtitle:         "블랙잭",
		Description:      "카드 합을 21에 가깝게 만들어 딜러를 이기는 게임입니다. 같은 칩으로 시작해 정해진 판수 동안 가장 많이 불린 사람이 이기고, 혼자서도 할 수 있어요. 더블 다운, 스플릿, 보험은 물론 마지막 판 올인까지! 딜러는 순한 딜러, 카지노 딜러, 그리고 모두의 패를 보고 멈출지 더 받을지 스스로 정하는 승부사 딜러 중에서 고릅니다. (진짜 돈은 걸지 않습니다)",
		MinPlayers:       MinPlayers,
		MaxPlayers:       MaxPlayers,
		SupportsBot:      true,
		BotLevels:        true,
		BotNormal:        true,
		Duration:         "10-30분",
		Tags:             []string{"카드", "확률", "솔로 가능"},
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
		return nil, fmt.Errorf("블랙잭은 %d-%d명까지 플레이할 수 있습니다", MinPlayers, MaxPlayers)
	}
	g := &Game{
		opts: opts, rules: levels[opts.Dealer].rules(opts.Decks), tipSeq: -1,
		rng: mrand.New(mrand.NewSource(seed)), clock: time.Now,
	}
	for _, pi := range players {
		p := &seat{ID: pi.ID, Name: pi.Name, IsBot: pi.IsBot, Chips: StartChips}
		if pi.IsBot {
			if p.Level = pi.BotLevel; p.Level != game.BotNormal {
				p.Level = game.NormalizeBotLevel(p.Level)
			}
		}
		p.tally.chips = []int{StartChips}
		g.players = append(g.players, p)
	}
	g.first = g.rng.Intn(len(g.players)) - 1
	g.shuffle()
	g.startHand()
	return g, nil
}

func (g *Game) logf(format string, a ...any) string {
	g.say = fmt.Sprintf(format, a...)
	g.log = append(g.log, g.say)
	return g.say
}

func (g *Game) shuffle() {
	g.shoe, g.discard = g.shoe[:0], nil
	for range g.opts.Decks {
		for c := range int8(52) {
			g.shoe = append(g.shoe, c)
		}
	}
	g.rng.Shuffle(len(g.shoe), func(i, j int) { g.shoe[i], g.shoe[j] = g.shoe[j], g.shoe[i] })
}

// cut is how many cards may be left before the shoe is shuffled again.
func (g *Game) cut() int {
	return 52 * g.opts.Decks * map[int]int{1: 50, 2: 40, 6: 25}[g.opts.Decks] / 100
}

func (g *Game) draw() int8 {
	if len(g.shoe) == 0 {
		// Many hands on a single deck: the cards of earlier hands come back, and
		// if there are none, another deck.
		g.shoe, g.discard = g.discard, nil
		if len(g.shoe) == 0 {
			for c := range int8(52) {
				g.shoe = append(g.shoe, c)
			}
		}
		g.rng.Shuffle(len(g.shoe), func(i, j int) { g.shoe[i], g.shoe[j] = g.shoe[j], g.shoe[i] })
		g.logf("🔀 카드가 떨어져 버린 카드를 섞었습니다.")
	}
	c := g.shoe[len(g.shoe)-1]
	g.shoe = g.shoe[:len(g.shoe)-1]
	return c
}

// unseen is what the players cannot know: the shoe and the hole card.
func (g *Game) unseen() (c counts) {
	for _, x := range g.shoe {
		c[value(x)]++
	}
	if len(g.dealer) > 1 && !g.shown {
		c[value(g.dealer[1])]++
	}
	return c
}

func (g *Game) last() bool { return g.hand == g.opts.Hands }

// maxBet is what a seat may bet now, in whole steps.
func (g *Game) maxBet(p *seat) int {
	m := p.Chips + p.Bet
	if !g.last() {
		m = min(m, MaxBet)
	}
	return m / BetStep * BetStep
}

func (g *Game) startHand() {
	n := len(g.players)
	for _, p := range g.players {
		for _, h := range p.Hands {
			g.discard = append(g.discard, h.Cards...)
		}
		p.Bet, p.Insured, p.Asked, p.Hands, p.Ready, p.Net = 0, 0, false, nil, false, 0
	}
	g.discard = append(g.discard, g.dealer...)
	g.dealer, g.shown = nil, false
	g.hand++
	g.seq++
	g.phase, g.turn, g.at = PhaseBet, -1, 0
	g.betTip = map[int]int{}
	for g.first = (g.first + 1) % n; g.players[g.first].Out; {
		g.first = (g.first + 1) % n
	}
	g.fresh = g.hand == 1
	if len(g.shoe) < g.cut() {
		g.shuffle()
		g.fresh = true
		g.logf("🔀 카드를 새로 섞었습니다.")
	}
	if g.last() {
		g.logf("🔥 마지막 %d번째 판! 베팅 상한이 없습니다.", g.hand)
	} else {
		g.logf("🎴 %d번째 판, 베팅하세요.", g.hand)
	}
}

func (g *Game) seatOf(id string) int {
	return slices.IndexFunc(g.players, func(p *seat) bool { return p.ID == id })
}

// ID implements game.Game.
func (g *Game) ID() string { return GameID }

// IsFinished implements game.Game.
func (g *Game) IsFinished() bool { return g.phase == PhaseDone }

// CurrentTurnPlayerID implements game.Game.
func (g *Game) CurrentTurnPlayerID() string {
	if g.phase != PhasePlay {
		return ""
	}
	return g.players[g.turn].ID
}

// ActivePlayerIDs implements game.MultiActor. One bot bets for all of them, so
// that a table full of bots does not take a turn each.
func (g *Game) ActivePlayerIDs() (ids []string) {
	bot := false
	for i, p := range g.players {
		owes := false
		switch g.phase {
		case PhaseBet:
			owes = !p.Out && p.Bet == 0 && !(p.IsBot && bot)
			bot = bot || owes && p.IsBot
		case PhaseInsurance:
			owes = !p.Asked
		case PhasePlay:
			owes = i == g.turn
		case PhasePayout:
			owes = !p.Ready && !p.IsBot
		}
		if owes {
			ids = append(ids, p.ID)
		}
	}
	return ids
}

// Standings implements game.Game: most chips, loans taken off.
func (g *Game) Standings() []game.Standing {
	out := make([]game.Standing, 0, len(g.players))
	for _, p := range g.players {
		rank := 1
		for _, o := range g.players {
			if o.score() > p.score() {
				rank++
			}
		}
		out = append(out, game.Standing{Rank: rank, PlayerID: p.ID, Name: p.Name, Score: p.score()})
	}
	slices.SortStableFunc(out, func(a, b game.Standing) int { return a.Rank - b.Rank })
	return out
}

type request struct {
	Amount int   `json:"amount"`
	Take   bool  `json:"take"`
	Bets   []int `json:"bets"` // by seat: bots only
}

func act(kind string, p any) game.Action {
	b, _ := json.Marshal(p)
	return game.Action{Type: kind, Payload: b}
}

// ApplyAction implements game.Game. Moves: "bet" {amount}, "insurance" {take},
// "hit", "stand", "double", "split", "surrender", "next" (payout seen) and
// "bets" {bets}, with which one bot bets for all of them.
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
	case "bet":
		if g.phase != PhaseBet || p.Out {
			return fail("지금은 베팅할 수 없습니다")
		}
		if err := g.bet(p, r.Amount); err != nil {
			return game.ActionResult{}, err
		}
		return g.dealWhenReady(), nil
	case "bets":
		if g.phase != PhaseBet || !p.IsBot || len(r.Bets) != len(g.players) {
			return fail("지금은 베팅할 수 없습니다")
		}
		for i, o := range g.players {
			if o.IsBot && !o.Out && o.Bet == 0 {
				if err := g.bet(o, r.Bets[i]); err != nil {
					return game.ActionResult{}, err
				}
			}
		}
		return g.dealWhenReady(), nil
	case "insurance":
		if g.phase != PhaseInsurance || p.Asked {
			return fail("지금은 보험을 들 수 없습니다")
		}
		g.insure(p, r.Take)
		return g.afterInsurance(), nil
	case "next":
		if g.phase != PhasePayout {
			return fail("지금은 정산 중이 아닙니다")
		}
		p.Ready = true
		if len(g.ActivePlayerIDs()) > 0 {
			return game.ActionResult{}, nil
		}
		return g.advance(), nil
	case "hit", "stand", "double", "split", "surrender":
		if g.phase != PhasePlay || s != g.turn {
			return fail("지금은 내 차례가 아닙니다")
		}
		if !g.allowed(a.Type) {
			return fail("지금은 할 수 없는 선택입니다")
		}
		return g.play(a.Type), nil
	}
	return fail("알 수 없는 액션: " + a.Type)
}

func (g *Game) bet(p *seat, amount int) error {
	switch {
	case amount%BetStep != 0:
		return fmt.Errorf("베팅은 %d칩 단위입니다", BetStep)
	case amount < MinBet:
		return fmt.Errorf("최소 베팅은 %d칩입니다", MinBet)
	case amount > g.maxBet(p):
		return fmt.Errorf("지금은 %d칩까지 걸 수 있습니다", g.maxBet(p))
	}
	p.Chips += p.Bet - amount
	p.Bet = amount
	return nil
}

func (g *Game) dealWhenReady() game.ActionResult {
	for _, p := range g.players {
		if !p.Out && p.Bet == 0 {
			return game.ActionResult{}
		}
	}
	g.seq++
	for _, p := range g.players {
		if !p.Out {
			p.Hands = []hand{{Bet: p.Bet}}
			p.tally.hands++
			p.tally.wagered += p.Bet
			p.tally.biggest = max(p.tally.biggest, p.Bet)
		}
	}
	for range 2 {
		for i := range g.players {
			if p := g.players[(g.first+i)%len(g.players)]; !p.Out {
				p.Hands[0].Cards = append(p.Hands[0].Cards, g.draw())
			}
		}
		g.dealer = append(g.dealer, g.draw())
	}
	up := cardLabel(g.dealer[0])
	for _, p := range g.players {
		if !p.Out {
			p.Hands[0].Done = p.Hands[0].natural()
			t, _ := total(p.Hands[0].Cards)
			note := fmt.Sprint(t)
			if p.Hands[0].Done {
				note = "블랙잭!"
			}
			g.log = append(g.log, fmt.Sprintf("%s: %d칩, %s (%s)", p.Name, p.Bet, cardLabels(p.Hands[0].Cards), note))
		}
	}
	g.logf("딜러가 보여 준 카드는 %s입니다.", up)
	ev := []game.Event{{Kind: "deal", Text: g.say}}
	if value(g.dealer[0]) == 0 {
		g.phase = PhaseInsurance
		for _, p := range g.players {
			switch {
			case p.Out || p.Chips < p.Bet/2:
				p.Asked = true
			case p.IsBot:
				g.insure(p, g.botInsures(p))
			}
		}
	}
	res := g.afterInsurance()
	res.Events = append(ev, res.Events...)
	res.Linger = 1
	return res
}

func (g *Game) insure(p *seat, take bool) {
	p.Asked = true
	if take {
		p.Insured = p.Bet / 2
		p.Chips -= p.Insured
		g.log = append(g.log, fmt.Sprintf("🛡️ %s님이 보험 %d칩을 들었습니다.", p.Name, p.Insured))
	}
}

// afterInsurance goes on once everyone has answered: the dealer looks at the
// hole card first.
func (g *Game) afterInsurance() game.ActionResult {
	if g.phase == PhaseInsurance && len(g.ActivePlayerIDs()) > 0 {
		return game.ActionResult{}
	}
	g.seq++
	if isBlackjack(g.dealer) {
		return g.startDealer()
	}
	if value(g.dealer[0]) == 0 {
		g.logf("딜러는 블랙잭이 아닙니다.")
	}
	g.phase, g.turn, g.at = PhasePlay, g.first, -1
	return g.nextHand()
}

// nextHand moves on to the next hand that still needs its player.
func (g *Game) nextHand() game.ActionResult {
	for range len(g.players) + 1 {
		p := g.players[g.turn]
		for g.at++; g.at < len(p.Hands); g.at++ {
			if !p.Hands[g.at].Done {
				return game.ActionResult{}
			}
		}
		g.turn, g.at = (g.turn+1)%len(g.players), -1
		if g.turn == g.first {
			break
		}
	}
	return g.startDealer()
}

// open lists what the hand in play may do besides hitting and standing.
func (g *Game) open() (c can) {
	p := g.players[g.turn]
	h := &p.Hands[g.at]
	if len(h.Cards) != 2 {
		return c
	}
	rich := p.Chips >= h.Bet
	a, b := value(h.Cards[0]), value(h.Cards[1])
	return can{
		Double:    rich,
		Split:     rich && a == b && len(p.Hands) < maxHands,
		Surrender: g.rules.Surrender && !h.Split,
	}
}

func (g *Game) allowed(kind string) bool {
	c := g.open()
	switch kind {
	case "double":
		return c.Double
	case "split":
		return c.Split
	case "surrender":
		return c.Surrender
	}
	return true
}

func (g *Game) play(kind string) game.ActionResult {
	p := g.players[g.turn]
	h := &p.Hands[g.at]
	p.tally.judge(g.values(), kind, h.Bet)
	g.seq++
	ev := game.Event{Kind: "card", PlayerID: p.ID}
	hit := func(h *hand) string {
		c := g.draw()
		h.Cards = append(h.Cards, c)
		t, _ := total(h.Cards)
		h.Done = h.Done || t >= 21
		if t > 21 {
			p.tally.busts++
			return fmt.Sprintf("%s → %d 버스트!", cardLabel(c), t)
		}
		return fmt.Sprintf("%s → %d", cardLabel(c), t)
	}
	switch kind {
	case "hit":
		g.logf("%s님 히트: %s", p.Name, hit(h))
	case "stand":
		h.Done = true
		t, _ := total(h.Cards)
		g.logf("%s님 스탠드 (%d)", p.Name, t)
		ev.Kind = "info"
	case "double":
		p.Chips -= h.Bet
		p.tally.wagered += h.Bet
		h.Bet *= 2
		p.tally.biggest = max(p.tally.biggest, h.Bet)
		h.Doubled, h.Done = true, true
		g.logf("💰 %s님 더블 다운! %s", p.Name, hit(h))
	case "split":
		p.Chips -= h.Bet
		p.tally.wagered += h.Bet
		aces := value(h.Cards[0]) == 0
		two := hand{Cards: []int8{h.Cards[1]}, Bet: h.Bet, Split: true, Done: aces}
		h.Cards, h.Split, h.Done = h.Cards[:1:1], true, aces
		a, b := hit(h), hit(&two)
		p.Hands = slices.Insert(p.Hands, g.at+1, two)
		g.logf("✂️ %s님 스플릿: %s · %s", p.Name, a, b)
	case "surrender":
		h.Surrender, h.Done = true, true
		g.logf("🏳️ %s님 서렌더, 절반만 잃습니다.", p.Name)
		ev.Kind = "info"
	}
	ev.Text = g.say
	res := game.ActionResult{}
	if p.Hands[g.at].Done {
		res = g.nextHand()
	}
	res.Events = append([]game.Event{ev}, res.Events...)
	return res
}

// rest sets when the game goes on by itself. With no person at the table there
// is nobody to wait for.
func (g *Game) rest(d time.Duration) {
	if !slices.ContainsFunc(g.players, func(p *seat) bool { return !p.IsBot }) {
		d = 0
	}
	g.wakeAt = g.clock().Add(d)
}

func (g *Game) startDealer() game.ActionResult {
	g.phase, g.turn = PhaseDealer, -1
	g.rest(dealerPause)
	return game.ActionResult{}
}

// standing is the money the dealer still has to beat. Hands not finished yet
// count only once their player is done with them.
func (g *Game) standing(skip *hand) (f field, any bool) {
	for _, p := range g.players {
		for i := range p.Hands {
			if h := &p.Hands[i]; h != skip && h.Done && h.live() {
				t, _ := total(h.Cards)
				f[t] += float64(h.Bet)
				any = true
			}
		}
	}
	return f, any
}

// dealerHits decides from what lies on the table and from which cards are left,
// never from their order.
func (g *Game) dealerHits() bool {
	f, any := g.standing(nil)
	if !any {
		return false
	}
	t, soft := total(g.dealer)
	if t >= 21 {
		return false
	}
	c := g.unseen()
	var p [10]float64
	for v, k := range c {
		p[v] = float64(k) / float64(max(c.total(), 1))
	}
	take := f.take()
	hit := g.rules.draws(&p, &take)
	s, n := at(t, soft)
	return hit[s][n]
}

// step is one move of the dealer: turn the hole card, draw, or pay out.
func (g *Game) step() game.ActionResult {
	g.seq++
	g.rest(dealerPause)
	name := levels[g.opts.Dealer].Name
	t, _ := total(g.dealer)
	switch {
	case !g.shown:
		g.shown = true
		if isBlackjack(g.dealer) {
			g.logf("😱 딜러 블랙잭! (%s)", cardLabels(g.dealer))
		} else {
			g.logf("딜러의 숨은 카드는 %s, 합계 %d입니다.", cardLabel(g.dealer[1]), t)
		}
	case g.dealerHits():
		c := g.draw()
		g.dealer = append(g.dealer, c)
		n, _ := total(g.dealer)
		switch {
		case n > 21:
			g.logf("💥 딜러가 %s 카드를 받아 %d, 버스트!", cardLabel(c), n)
		case g.rules.Free && t >= 17:
			g.logf("😈 %s가 %d에서 멈추지 않고 %s 카드를 받아 %d!", name, t, cardLabel(c), n)
		default:
			g.logf("딜러가 %s 카드를 받아 %d입니다.", cardLabel(c), n)
		}
	default:
		return g.settle()
	}
	return game.ActionResult{Events: []game.Event{{Kind: "deal", Text: g.say}}}
}

func (g *Game) settle() game.ActionResult {
	d, _ := total(g.dealer)
	dealerBJ := isBlackjack(g.dealer)
	g.phase = PhasePayout
	g.rest(payoutPause)
	won := 0
	for _, p := range g.players {
		if p.Out {
			p.Ready = true
			p.tally.chips = append(p.tally.chips, p.score())
			continue
		}
		for i := range p.Hands {
			h := &p.Hands[i]
			t, _ := total(h.Cards)
			back := 0
			switch {
			case h.Surrender:
				h.Result, back = ResultSurrender, h.Bet/2
			case t > 21:
				h.Result = ResultBust
			case h.natural() && !dealerBJ:
				h.Result, back = ResultBlackjack, g.rules.natural(h.Bet)
				p.tally.naturals++
			case dealerBJ && !h.natural():
				h.Result = ResultLose
			case d > 21 || t > d:
				h.Result, back = ResultWin, 2*h.Bet
			case t == d:
				h.Result, back = ResultPush, h.Bet
			default:
				h.Result = ResultLose
			}
			h.Net = back - h.Bet
			p.Net += h.Net
			p.Chips += back
		}
		if p.Insured > 0 {
			if dealerBJ {
				p.Chips += 3 * p.Insured
				p.Net += 2 * p.Insured
			} else {
				p.Net -= p.Insured
			}
		}
		if p.Net > 0 {
			won++
		}
		p.tally.settle(p)
		g.log = append(g.log, fmt.Sprintf("%s: %+d칩 (남은 칩 %d)", p.Name, p.Net, p.Chips))
		if p.Chips < MinBet && !g.last() {
			if p.Borrowed == 0 {
				p.Borrowed = Loan
				p.Chips += Loan
				g.log = append(g.log, fmt.Sprintf("🆘 %s님이 재기 칩 %d개를 빌렸습니다. 마지막에 갚습니다.", p.Name, Loan))
			} else {
				p.Out = true
				p.Ready = true
				g.log = append(g.log, fmt.Sprintf("💸 %s님이 칩을 다 잃어 탈락했습니다.", p.Name))
			}
		}
	}
	end := fmt.Sprintf("딜러 %d", d)
	if dealerBJ {
		end = "딜러 블랙잭"
	} else if d > 21 {
		end = "딜러 버스트"
	}
	switch {
	case len(g.players) == 1:
		g.say = fmt.Sprintf("%s, %+d칩", end, g.players[0].Net)
	case won == 0:
		g.say = end + ", 딴 사람이 없습니다"
	default:
		g.say = fmt.Sprintf("%s, %d명이 땄습니다", end, won)
	}
	if len(g.ActivePlayerIDs()) == 0 { // only bots are left to look at it
		g.rest(payoutPause / 3)
	}
	return game.ActionResult{Events: []game.Event{{Kind: "payout", Text: g.say}}}
}

func (g *Game) advance() game.ActionResult {
	in := 0
	for _, p := range g.players {
		if !p.Out {
			in++
		}
	}
	if !g.last() && in > min(1, len(g.players)-1) {
		g.startHand()
		return game.ActionResult{}
	}
	g.phase = PhaseDone
	g.seq++
	st := g.Standings()
	text := fmt.Sprintf("🏆 %s님 승리! (%d칩)", st[0].Name, st[0].Score)
	switch {
	case len(st) == 1:
		text = fmt.Sprintf("🏁 최종 %d칩", st[0].Score)
	case st[1].Rank == 1:
		text = fmt.Sprintf("🤝 공동 우승 (%d칩)", st[0].Score)
	}
	g.logf("%s", text)
	return game.ActionResult{Events: []game.Event{{Kind: "finish", Text: text, Highlight: true}}, Finished: true}
}

// WakeAfter implements game.Waker: the dealer plays by themselves, and the
// payout moves on after a while.
func (g *Game) WakeAfter() time.Duration {
	if g.phase != PhaseDealer && g.phase != PhasePayout {
		return 0
	}
	return max(g.wakeAt.Sub(g.clock()), time.Millisecond)
}

// Wake implements game.Waker.
func (g *Game) Wake() (game.ActionResult, bool) {
	if g.WakeAfter() == 0 || g.clock().Before(g.wakeAt) {
		return game.ActionResult{}, false
	}
	if g.phase == PhaseDealer {
		return g.step(), true
	}
	return g.advance(), true
}

// TimeoutAction implements game.TimeoutHandler.
func (g *Game) TimeoutAction(playerID string) (game.Action, bool) {
	s := g.seatOf(playerID)
	if s < 0 || !slices.Contains(g.ActivePlayerIDs(), playerID) {
		return game.Action{}, false
	}
	switch g.phase {
	case PhaseBet:
		if g.players[s].IsBot {
			bets := make([]int, len(g.players))
			for i := range bets {
				bets[i] = MinBet
			}
			return act("bets", request{Bets: bets}), true
		}
		return act("bet", request{Amount: MinBet}), true
	case PhaseInsurance:
		return act("insurance", request{}), true
	case PhasePlay:
		p := g.players[s]
		if t, soft := total(p.Hands[g.at].Cards); t < 12 || soft && t < 18 {
			return game.Action{Type: "hit"}, true
		}
		return game.Action{Type: "stand"}, true
	}
	return game.Action{Type: "next"}, true
}

var (
	rankNames = [13]string{"A", "2", "3", "4", "5", "6", "7", "8", "9", "10", "J", "Q", "K"}
	suitNames = [4]string{"♠", "♥", "♦", "♣"}
)

func cardLabel(c int8) string { return suitNames[c/13] + rankNames[c%13] }

func cardLabels(cs []int8) (s string) {
	for i, c := range cs {
		if i > 0 {
			s += " "
		}
		s += cardLabel(c)
	}
	return s
}
