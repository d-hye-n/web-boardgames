// Package vegas is 더 베가스 (The Vegas), a dice majority game for 2–5 players
// inspired by Rüdiger Dorn's Las Vegas (non-commercial fan-made, not the
// official product).
//
// Six casinos, one per die face, are stocked with banknotes. On a turn a
// player rolls every die they have left, picks one of the faces rolled and
// puts all dice of that face on the matching casino. When all dice are down
// each casino pays out: players tied on dice knock each other out, then the
// most dice takes the biggest note, the next most the second one, and so on.
// The richest player after four rounds wins.
//
// Lobby options: neutral dice (white dice rolled along with your own that
// score for an imaginary extra player) and biggies (one big die per player
// that counts as two).
package vegas

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	mrand "math/rand"
	"time"

	"webboardgames/internal/game"
)

const (
	GameID     = "vegas"
	MinPlayers = 2
	MaxPlayers = 5
	Faces      = 6
	DicePer    = 8 // dice per player and round, the biggie included
	Rounds     = 4
	MinStake   = 5          // each casino gets notes until it holds at least this much
	Neutral    = MaxPlayers // the imaginary player's index next to the seats
)

// Money is counted in units of $10,000 throughout.

// noteCounts[v] is how many notes of value v the deck holds (54 in all).
var noteCounts = [10]int{0, 6, 8, 8, 6, 6, 5, 5, 5, 5}

// PayoutPause is how long the table shows a round's payout before moving on
// by itself; it moves on at once when every human has confirmed.
const PayoutPause = 25 * time.Second

// botPayoutPause is the pause when nobody but bots is seated.
const botPayoutPause = 2 * time.Second

// Phases.
const (
	PhaseRoll   = "roll"   // the current player rolls
	PhasePlace  = "place"  // ... and picks a face to place
	PhasePayout = "payout" // the round's result is on the table
	PhaseDone   = "done"
)

// Options are the lobby settings; the zero value is the basic game.
type Options struct {
	Neutral bool `json:"neutral"`
	Biggie  bool `json:"biggie"`
}

// NormalizeOptions parses room options.
func NormalizeOptions(raw json.RawMessage) (json.RawMessage, error) {
	var opts Options
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &opts); err != nil {
			return nil, errors.New("잘못된 게임 설정입니다")
		}
	}
	b, _ := json.Marshal(opts)
	return b, nil
}

func parseOptions(raw json.RawMessage) Options {
	var opts Options
	if norm, err := NormalizeOptions(raw); err == nil {
		_ = json.Unmarshal(norm, &opts)
	}
	return opts
}

type seat struct {
	ID    string
	Name  string
	IsBot bool
	Hard  bool  // bot level (humans count as hard for timeouts)
	Notes []int // banknotes won
	Reg   int   // regular dice still in hand
	Big   bool  // biggie still in hand
	White int   // neutral dice still in hand
	Ready bool  // payout phase: has seen the result
}

func (s *seat) dice() int {
	n := s.Reg + s.White
	if s.Big {
		n++
	}
	return n
}

func (s *seat) money() int {
	m := 0
	for _, v := range s.Notes {
		m += v
	}
	return m
}

// pile is one player's (or the neutral) dice on a casino.
type pile struct {
	Count int  // dice, the biggie included
	Big   bool // the biggie is among them
}

func (p pile) power() int {
	if p.Big {
		return p.Count + 1
	}
	return p.Count
}

type casino struct {
	Notes []int // biggest first
	Dice  [MaxPlayers + 1]pile
}

// roll is the dice on the table, by face (index 0 = face 1).
type roll struct {
	Reg   [Faces]int
	White [Faces]int
	Big   int // face of the biggie, 0 = not rolled
}

func (r *roll) count(face int) int {
	n := r.Reg[face-1] + r.White[face-1]
	if r.Big == face {
		n++
	}
	return n
}

// move is the last placement, for the table display.
type move struct {
	Seat   int `json:"seat"`
	Casino int `json:"casino"`
	Seq    int `json:"seq"`
}

// payLine is one pile's result at a casino. Seat Neutral is the neutral dice.
type payLine struct {
	Seat  int  `json:"seat"`
	Power int  `json:"power"`
	Tied  bool `json:"tied"`
	Note  int  `json:"note"` // 0 = nothing
}

// Game is the engine.
type Game struct {
	players    []*seat
	opts       Options
	rng        *mrand.Rand
	clock      func() time.Time
	phase      string
	round      int // from 1
	starter    int
	turn       int
	deck       []int // face down, [0] is the top
	casinos    [Faces]casino
	rolled     roll
	seq        int // counts rolls and placements
	last       *move
	payout     [Faces][]payLine // set in PhasePayout and PhaseDone
	payoutEnds time.Time
	log        []string
	tipSeq     int // cached tip: valid while seq == tipSeq
	tip        []optionValue
}

func init() {
	game.Register(game.Definition{
		ID:               GameID,
		Order:            10,
		Name:             "The Vegas",
		Subtitle:         "더 베가스",
		Description:      "주사위를 굴려 나온 숫자의 카지노에 걸고, 가장 많이 건 사람이 큰 지폐를 가져가는 게임입니다. 단, 주사위 개수가 같으면 서로 탈락! 4라운드 동안 돈을 가장 많이 번 사람이 이깁니다. 중립 주사위와 2개로 치는 큰 주사위를 켤 수 있어요. (라스베가스에서 영감을 받은 비영리 팬메이드, 공식 제품 아님)",
		MinPlayers:       MinPlayers,
		MaxPlayers:       MaxPlayers,
		SupportsBot:      true,
		BotLevels:        true,
		Duration:         "20~30분",
		Tags:             []string{"주사위", "눈치 싸움", "파티"},
		DefaultOptions:   json.RawMessage(`{"neutral":false,"biggie":false}`),
		NormalizeOptions: NormalizeOptions,
		Factory: func(players []game.PlayerInfo, cfg game.Config) (game.Game, error) {
			return New(players, cfg)
		},
	})
}

func cryptoSeed() int64 {
	n, err := rand.Int(rand.Reader, big.NewInt(1<<62))
	if err != nil {
		return time.Now().UnixNano()
	}
	return n.Int64()
}

// New starts a match.
func New(players []game.PlayerInfo, cfg game.Config) (*Game, error) {
	return newWithSeed(players, cryptoSeed(), parseOptions(cfg.Options))
}

func newWithSeed(players []game.PlayerInfo, seed int64, opts Options) (*Game, error) {
	if len(players) < MinPlayers || len(players) > MaxPlayers {
		return nil, fmt.Errorf("더 베가스는 %d~%d명까지 플레이할 수 있습니다", MinPlayers, MaxPlayers)
	}
	g := &Game{opts: opts, rng: mrand.New(mrand.NewSource(seed)), clock: time.Now, tipSeq: -1}
	for _, pi := range players {
		g.players = append(g.players, &seat{
			ID: pi.ID, Name: pi.Name, IsBot: pi.IsBot,
			Hard: !pi.IsBot || game.NormalizeBotLevel(pi.BotLevel) == game.BotHard,
		})
	}
	for v, n := range noteCounts {
		for ; n > 0; n-- {
			g.deck = append(g.deck, v)
		}
	}
	g.rng.Shuffle(len(g.deck), func(i, j int) { g.deck[i], g.deck[j] = g.deck[j], g.deck[i] })
	g.starter = g.rng.Intn(len(g.players))
	g.startRound()
	return g, nil
}

func moneyLabel(units int) string {
	if units == 0 {
		return "0달러"
	}
	return fmt.Sprintf("%d만 달러", units)
}

func (g *Game) logf(format string, a ...any) {
	g.log = append(g.log, fmt.Sprintf(format, a...))
}

// neutralPer is how many white dice each player gets: 4 with two players, 2
// otherwise (with three, two more are rolled onto the casinos up front).
func (g *Game) neutralPer() int {
	switch {
	case !g.opts.Neutral:
		return 0
	case len(g.players) == 2:
		return 4
	}
	return 2
}

func (g *Game) startRound() {
	g.round++
	g.turn = g.starter
	g.phase = PhaseRoll
	g.rolled = roll{}
	g.last = nil
	g.payout = [Faces][]payLine{}
	for i := range g.casinos {
		c := casino{}
		for sum := 0; sum < MinStake && len(g.deck) > 0; {
			v := g.deck[0]
			g.deck = g.deck[1:]
			sum += v
			at := len(c.Notes)
			for at > 0 && c.Notes[at-1] < v {
				at--
			}
			c.Notes = append(c.Notes, 0)
			copy(c.Notes[at+1:], c.Notes[at:])
			c.Notes[at] = v
		}
		g.casinos[i] = c
	}
	for _, p := range g.players {
		p.Reg, p.Big, p.White, p.Ready = DicePer, false, g.neutralPer(), false
		if g.opts.Biggie {
			p.Reg, p.Big = DicePer-1, true
		}
	}
	g.logf("🎰 %d라운드 시작! %s님부터 굴립니다.", g.round, g.players[g.starter].Name)
	if g.opts.Neutral && len(g.players) == 3 {
		a, b := g.rng.Intn(Faces), g.rng.Intn(Faces)
		g.casinos[a].Dice[Neutral].Count++
		g.casinos[b].Dice[Neutral].Count++
		g.logf("⚪ 중립 주사위 2개가 %d번·%d번 카지노에 먼저 놓였습니다.", a+1, b+1)
	}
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

func (g *Game) playing() bool { return g.phase == PhaseRoll || g.phase == PhasePlace }

// CurrentTurnPlayerID implements game.Game.
func (g *Game) CurrentTurnPlayerID() string {
	if !g.playing() {
		return ""
	}
	return g.players[g.turn].ID
}

// ActivePlayerIDs implements game.MultiActor: during the payout everyone who
// has not confirmed yet.
func (g *Game) ActivePlayerIDs() []string {
	if g.playing() {
		return []string{g.CurrentTurnPlayerID()}
	}
	var ids []string
	if g.phase == PhasePayout {
		for _, p := range g.players {
			if !p.Ready {
				ids = append(ids, p.ID)
			}
		}
	}
	return ids
}

// Standings implements game.Game: most money, then most notes; still level
// shares the rank.
func (g *Game) Standings() []game.Standing {
	better := func(a, b *seat) bool {
		if a.money() != b.money() {
			return a.money() > b.money()
		}
		return len(a.Notes) > len(b.Notes)
	}
	out := make([]game.Standing, 0, len(g.players))
	for _, p := range g.players {
		rank, at := 1, 0
		for _, o := range g.players {
			if better(o, p) {
				rank++
			}
		}
		for at < len(out) && out[at].Rank <= rank {
			at++
		}
		out = append(out, game.Standing{})
		copy(out[at+1:], out[at:])
		out[at] = game.Standing{Rank: rank, PlayerID: p.ID, Name: p.Name, Score: p.money()}
	}
	return out
}

// ApplyAction implements game.Game. Moves: "roll", "place" {casino},
// "auto" (roll and/or place for me: the turn timer's move) and "next"
// (payout seen).
func (g *Game) ApplyAction(playerID string, a game.Action) (game.ActionResult, error) {
	fail := func(msg string) (game.ActionResult, error) { return game.ActionResult{}, errors.New(msg) }
	if g.phase == PhaseDone {
		return fail("이미 끝난 게임입니다")
	}
	s := g.seatOf(playerID)
	if s < 0 {
		return fail("이 게임의 참가자가 아닙니다")
	}
	if a.Type == "next" {
		if g.phase != PhasePayout {
			return fail("지금은 정산 중이 아닙니다")
		}
		g.players[s].Ready = true
		if len(g.ActivePlayerIDs()) > 0 {
			return game.ActionResult{}, nil
		}
		return g.advance(), nil
	}
	if !g.playing() || s != g.turn {
		return fail("지금은 내 차례가 아닙니다")
	}
	switch a.Type {
	case "roll":
		if g.phase != PhaseRoll {
			return fail("이미 굴렸습니다. 놓을 숫자를 고르세요")
		}
		return game.ActionResult{Events: []game.Event{g.roll()}}, nil
	case "place":
		if g.phase != PhasePlace {
			return fail("먼저 주사위를 굴려야 합니다")
		}
		var p struct {
			Casino int `json:"casino"`
		}
		if err := json.Unmarshal(a.Payload, &p); err != nil {
			return fail("잘못된 요청입니다")
		}
		if p.Casino < 1 || p.Casino > Faces || g.rolled.count(p.Casino) == 0 {
			return fail("굴려서 나온 숫자의 카지노에만 놓을 수 있습니다")
		}
		return game.ActionResult{Events: g.place(p.Casino)}, nil
	case "auto":
		var ev []game.Event
		if g.phase == PhaseRoll {
			ev = append(ev, g.roll())
		}
		return game.ActionResult{Events: append(ev, g.place(g.choose(s))...)}, nil
	}
	return fail("알 수 없는 액션: " + a.Type)
}

func (g *Game) roll() game.Event {
	p := g.players[g.turn]
	g.rolled = roll{}
	for i := 0; i < p.Reg; i++ {
		g.rolled.Reg[g.rng.Intn(Faces)]++
	}
	for i := 0; i < p.White; i++ {
		g.rolled.White[g.rng.Intn(Faces)]++
	}
	if p.Big {
		g.rolled.Big = 1 + g.rng.Intn(Faces)
	}
	g.phase = PhasePlace
	g.seq++
	return game.Event{Kind: "dice", PlayerID: p.ID, Text: fmt.Sprintf("%s님이 주사위 %d개를 굴렸습니다", p.Name, p.dice())}
}

// place puts all rolled dice of one face on its casino and passes the turn.
func (g *Game) place(face int) []game.Event {
	p, c := g.players[g.turn], &g.casinos[face-1]
	own, white, big := g.rolled.Reg[face-1], g.rolled.White[face-1], g.rolled.Big == face
	p.Reg -= own
	p.White -= white
	if big {
		p.Big = false
		own++
		c.Dice[g.turn].Big = true
	}
	c.Dice[g.turn].Count += own
	c.Dice[Neutral].Count += white

	what := fmt.Sprintf("주사위 %d개", own)
	if big {
		what += "(큰 주사위 포함)"
	}
	if white > 0 && own > 0 {
		what += fmt.Sprintf("와 중립 %d개", white)
	} else if white > 0 {
		what = fmt.Sprintf("중립 주사위 %d개", white)
	}
	text := fmt.Sprintf("%s님이 %d번 카지노에 %s를 놓았습니다", p.Name, face, what)
	g.logf("%s.", text)
	g.seq++
	g.last = &move{Seat: g.turn, Casino: face, Seq: g.seq}
	g.rolled = roll{}
	ev := []game.Event{{Kind: "picked", PlayerID: p.ID, Text: text}}

	for i := 1; i <= len(g.players); i++ {
		if next := (g.turn + i) % len(g.players); g.players[next].dice() > 0 {
			g.turn, g.phase = next, PhaseRoll
			return ev
		}
	}
	return append(ev, g.payOut())
}

// settle works out who gets which note at a casino, most dice first.
func settle(notes []int, dice [MaxPlayers + 1]pile) []payLine {
	var lines, tied []payLine
	for s, d := range dice {
		pw := d.power()
		if pw == 0 {
			continue
		}
		l := payLine{Seat: s, Power: pw}
		for o, od := range dice {
			l.Tied = l.Tied || (o != s && od.power() == pw)
		}
		if l.Tied {
			tied = append(tied, l)
			continue
		}
		at := len(lines)
		for at > 0 && lines[at-1].Power < pw {
			at--
		}
		lines = append(lines, payLine{})
		copy(lines[at+1:], lines[at:])
		lines[at] = l
	}
	for i := range lines {
		if i < len(notes) {
			lines[i].Note = notes[i]
		}
	}
	return append(lines, tied...)
}

// payOut scores the round and opens the payout phase. Notes nobody won, and
// the neutral dice's winnings, go under the deck.
func (g *Game) payOut() game.Event {
	for i := range g.casinos {
		c := &g.casinos[i]
		g.payout[i] = settle(c.Notes, c.Dice)
		taken := 0
		for _, l := range g.payout[i] {
			if l.Note == 0 {
				continue
			}
			taken++
			if l.Seat == Neutral {
				g.deck = append(g.deck, l.Note)
			} else {
				g.players[l.Seat].Notes = append(g.players[l.Seat].Notes, l.Note)
			}
		}
		g.deck = append(g.deck, c.Notes[taken:]...)
	}
	g.phase = PhasePayout
	humans := false
	for _, p := range g.players {
		p.Ready = p.IsBot
		humans = humans || !p.IsBot
	}
	pause := PayoutPause
	if !humans {
		pause = botPayoutPause
	}
	g.payoutEnds = g.clock().Add(pause)
	g.logf("💵 %d라운드 정산 완료.", g.round)
	return game.Event{Kind: "score", Text: fmt.Sprintf("%d라운드 정산!", g.round), Highlight: true}
}

// advance leaves the payout: next round, or the end after the last one.
func (g *Game) advance() game.ActionResult {
	if g.round < Rounds {
		g.starter = (g.starter + 1) % len(g.players)
		g.startRound()
		return game.ActionResult{}
	}
	g.phase = PhaseDone
	st := g.Standings()
	text := fmt.Sprintf("🏆 %s님 승리! (%s)", st[0].Name, moneyLabel(st[0].Score))
	if st[1].Rank == 1 {
		text = fmt.Sprintf("🤝 공동 우승 (%s)", moneyLabel(st[0].Score))
	}
	g.logf("%s", text)
	return game.ActionResult{Events: []game.Event{{Kind: "finish", Text: text, Highlight: true}}, Finished: true}
}

// WakeAfter implements game.Waker: the payout moves on by itself.
func (g *Game) WakeAfter() time.Duration {
	if g.phase != PhasePayout {
		return 0
	}
	return max(g.payoutEnds.Sub(g.clock()), time.Millisecond)
}

// Wake implements game.Waker.
func (g *Game) Wake() (game.ActionResult, bool) {
	if g.phase != PhasePayout || g.clock().Before(g.payoutEnds) {
		return game.ActionResult{}, false
	}
	return g.advance(), true
}

// TimeoutAction implements game.TimeoutHandler: play the whole turn at once,
// so someone away costs the table one timer, not two.
func (g *Game) TimeoutAction(playerID string) (game.Action, bool) {
	s := g.seatOf(playerID)
	switch {
	case s >= 0 && g.phase == PhasePayout && !g.players[s].Ready:
		return game.Action{Type: "next"}, true
	case s >= 0 && g.playing() && s == g.turn:
		return game.Action{Type: "auto"}, true
	}
	return game.Action{}, false
}
