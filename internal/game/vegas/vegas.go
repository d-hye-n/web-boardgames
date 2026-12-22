// Package vegas is 더 베가스 (The Vegas), a dice majority game for 2–8 players
// inspired by Rüdiger Dorn's Las Vegas and its Boulevard expansion
// (non-commercial fan-made, not the official product).
//
// Six casinos, one per die face, are stocked with banknotes. On a turn a
// player rolls every die they have left, picks one of the faces rolled and
// puts all dice of that face on the matching casino. When all dice are down
// each casino pays out: players tied on dice knock each other out, then the
// most dice takes the biggest note, the next most the second one, and so on.
// The richest player after four rounds wins.
//
// Everything else is a lobby option, see Options. The dice rules are in
// table.go, the action cards in cards.go.
package vegas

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
	GameID     = "vegas"
	MinPlayers = 2
	MaxPlayers = 8
	Faces      = 6
	DicePer    = 8 // dice per player and round, biggie and kickers included
	Rounds     = 4
	MinStake   = 5          // each casino gets notes until it holds at least this much
	Neutral    = MaxPlayers // the imaginary player's index next to the seats

	crowd = 6 // from this many players on, everyone gets one kicker and card instead of two
)

// Money is counted in units of $10,000 throughout.

// noteCounts[v] is how many notes of value v the deck holds (54 in all).
var noteCounts = [10]int{0, 6, 8, 8, 6, 6, 5, 5, 5, 5}

const (
	// Rainbow is a note whose worth is drawn when its casino pays out.
	Rainbow      = 0
	rainbowStake = 4 // what it counts for when the casinos are stocked
	rainbows     = 6
	richNote     = 10
	richNotes    = 5
	bonusWorth   = 5 // per level at the end
	maxLevel     = 6
)

// bonusDeck is the bonus cards: win a note of that value to go up a level.
var bonusDeck = []int{3, 3, 4, 4, 5, 5, 6, 6, 7, 7}

// PayoutPause is how long the table shows a round's payout before moving on
// by itself; it moves on at once when every human has confirmed.
const PayoutPause = 25 * time.Second

// botPayoutPause is the pause when nobody but bots is seated.
const botPayoutPause = 2 * time.Second

// Phases. All but the last two belong to the player whose turn it is.
const (
	PhaseRoll   = "roll"   // roll the dice
	PhasePlace  = "place"  // pick a face to place
	PhaseKick   = "kick"   // pick the die a kicker knocks out
	PhaseNote   = "note"   // pick a casino for a drawn note
	PhaseAfter  = "after"  // dice placed: play a card or end the turn
	PhasePayout = "payout" // the round's result is on the table
	PhaseDone   = "done"
)

// Options are the lobby settings; the zero value is the basic game.
type Options struct {
	Neutral bool `json:"neutral"` // white dice that score for an imaginary extra player
	Biggie  bool `json:"biggie"`  // one big die each that counts as two
	Kicker  bool `json:"kicker"`  // dice that knock another die out
	Slot    bool `json:"slot"`    // the seventh casino
	Rich    bool `json:"rich"`    // $100,000 notes
	Rainbow bool `json:"rainbow"` // notes of unknown worth
	Scaled  bool `json:"scaled"`  // stock the casinos by the number of players
	Bonus   bool `json:"bonus"`   // secret bonus cards
	Action  bool `json:"action"`  // action cards
	Beggar  bool `json:"beggar"`  // house rule: the least money wins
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
	Ready bool  // payout phase: has seen the result

	Level int   // bonus level, 0 without bonus cards
	Bonus []int // bonus cards this round
	Blind int   // worth of swapped notes beyond what the table would guess

	// This round only.
	Won    []int    // notes won
	Cards  []string // action cards in hand
	Turns  int      // turns finished
	Tie    bool     // wins one tie at the payout
	Reroll bool     // may roll again once every turn
	Two    bool     // must place on two casinos next turn
}

func (s *seat) money() int {
	m := bonusWorth * s.Level
	for _, v := range s.Notes {
		m += v
	}
	return m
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

// placed is what the current player put down last this turn.
type placed struct {
	To    int // casino index
	Face  int // the number the dice show there
	Reg   int
	Big   bool
	White int
}

// Game is the engine.
type Game struct {
	table
	players    []*seat
	opts       Options
	rng        *mrand.Rand
	clock      func() time.Time
	phase      string
	round      int // from 1
	starter    int
	deck       []int // face down, [0] is the top
	seq        int   // counts everything that changes the table
	last       *move
	payout     [casinos][]payLine // set in PhasePayout and PhaseDone
	payoutEnds time.Time
	rounds     []roundTally // for the review (stats.go)
	log        []string
	tipSeq     int // cached tip: valid while seq == tipSeq
	tip        []option

	// The current turn.
	turnNo   int
	rolled   roll // dice rolled and not placed yet
	rerolled bool
	just     *placed
	second   bool // the second of two forced placements is due or done
	kicks    int  // kickers still to resolve on casino just.To
	drawn    int  // PhaseNote: the note to place
	back     string

	earlySeat, earlyAt int // a casino to pay out when that seat's turn comes; -1 = none
	twoBy              int // whose card makes the others place twice; -1 = none
}

func init() {
	game.Register(game.Definition{
		ID:               GameID,
		Order:            10,
		Name:             "The Vegas",
		Subtitle:         "더 베가스",
		Description:      "주사위를 굴려 나온 숫자의 카지노에 걸고, 가장 많이 건 사람이 큰 지폐를 가져가는 게임입니다. 단, 주사위 개수가 같으면 서로 탈락! 4라운드 동안 돈을 가장 많이 번 사람이 이깁니다. 킥 주사위, 7번째 카지노, 액션 카드 같은 확장 룰과 돈이 가장 적은 사람이 이기는 거지 룰을 골라 켤 수 있어요. (라스베가스에서 영감을 받은 비영리 팬메이드, 공식 제품 아님)",
		MinPlayers:       MinPlayers,
		MaxPlayers:       MaxPlayers,
		SupportsBot:      true,
		BotLevels:        true,
		Duration:         "20~60분",
		Tags:             []string{"주사위", "눈치 싸움", "파티"},
		DefaultOptions:   func() json.RawMessage { b, _ := json.Marshal(Options{}); return b }(),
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
		return nil, fmt.Errorf("더 베가스는 %d~%d명까지 플레이할 수 있습니다", MinPlayers, MaxPlayers)
	}
	g := &Game{opts: opts, rng: mrand.New(mrand.NewSource(seed)), clock: time.Now, tipSeq: -1}
	g.n, g.hasSlot = len(players), opts.Slot
	for _, pi := range players {
		p := &seat{
			ID: pi.ID, Name: pi.Name, IsBot: pi.IsBot,
			Hard: !pi.IsBot || game.NormalizeBotLevel(pi.BotLevel) == game.BotHard,
		}
		if opts.Bonus {
			p.Level = 1
		}
		g.players = append(g.players, p)
	}
	g.addNotes()
	g.starter = g.rng.Intn(len(g.players))
	if opts.Beggar {
		g.logf("🥣 거지 룰: 돈이 가장 적은 사람이 이깁니다.")
	}
	g.startRound()
	return g, nil
}

func moneyLabel(units int) string {
	if units == 0 {
		return "0달러"
	}
	return fmt.Sprintf("%d만 달러", units)
}

// casinoName is how the log and the events call a casino.
func casinoName(c int) string {
	if c == Slot {
		return "슬롯머신"
	}
	return fmt.Sprintf("%d번 카지노", c+1)
}

func (g *Game) logf(format string, a ...any) {
	g.log = append(g.log, fmt.Sprintf(format, a...))
}

// each is how many kickers or cards everyone gets.
func (g *Game) each() int {
	if len(g.players) >= crowd {
		return 1
	}
	return 2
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

// stake is what every casino holds at least when a round starts.
func (g *Game) stake() int {
	if g.opts.Scaled {
		return len(g.players) + 1
	}
	return MinStake
}

func (g *Game) startRound() {
	g.round++
	g.turnNo++
	g.last, g.just = nil, nil
	g.payout = [casinos][]payLine{}
	g.earlySeat, g.twoBy = -1, -1
	t := table{n: g.n, turn: g.starter, hasSlot: g.hasSlot}
	for c := range t.notes {
		if c == Slot && !g.hasSlot {
			break
		}
		for sum := 0; sum < g.stake(); {
			v := g.topNote()
			t.notes[c] = append(t.notes[c], v)
			if v == Rainbow {
				v = rainbowStake
			}
			sum += v
		}
		sortNotes(t.notes[c])
	}
	h := hand{Reg: DicePer, White: int8(g.neutralPer()), Big: g.opts.Biggie}
	if g.opts.Biggie {
		h.Reg--
	}
	if g.opts.Kicker {
		h.Kick = int8(g.each())
		h.Reg -= h.Kick
	}
	bonus := slices.Clone(bonusDeck)
	g.rng.Shuffle(len(bonus), func(i, j int) { bonus[i], bonus[j] = bonus[j], bonus[i] })
	cards := slices.Clone(cardIDs)
	g.rng.Shuffle(len(cards), func(i, j int) { cards[i], cards[j] = cards[j], cards[i] })
	for i, p := range g.players {
		t.hand[i] = h
		p.Ready, p.Won, p.Turns, p.Tie, p.Reroll, p.Two = false, nil, 0, false, false, false
		p.Bonus, p.Cards = nil, nil
		if g.opts.Bonus {
			p.Bonus, bonus = slices.Clone(bonus[:g.each()]), bonus[g.each():]
			slices.Sort(p.Bonus)
		}
		if g.opts.Action {
			p.Cards, cards = slices.Clone(cards[:g.each()]), cards[g.each():]
		}
	}
	g.table = t
	g.logf("🎰 %d라운드 시작! %s님부터 굴립니다.", g.round, g.players[g.starter].Name)
	if g.opts.Neutral && len(g.players) == 3 {
		a, b := g.rng.Intn(Faces), g.rng.Intn(Faces)
		g.at[a][Neutral].Count++
		g.at[b][Neutral].Count++
		g.logf("⚪ 중립 주사위 2개가 %d번·%d번 카지노에 먼저 놓였습니다.", a+1, b+1)
	}
	g.beginTurn(g.starter)
}

func (g *Game) beginTurn(s int) {
	g.turn, g.phase = s, PhaseRoll
	g.turnNo++
	g.rolled, g.rerolled, g.just, g.second, g.kicks = roll{}, false, nil, false, 0
	g.seq++
}

// sortNotes puts the biggest first; a rainbow sorts as what it is stocked for.
func sortNotes(notes []int) {
	worth := func(v int) int {
		if v == Rainbow {
			return rainbowStake
		}
		return v
	}
	slices.SortStableFunc(notes, func(a, b int) int { return worth(b) - worth(a) })
}

// addNotes shuffles a full set of banknotes and puts it into the empty deck.
func (g *Game) addNotes() {
	add := func(v, n int) {
		for ; n > 0; n-- {
			g.deck = append(g.deck, v)
		}
	}
	for v, n := range noteCounts {
		add(v, n)
	}
	if g.opts.Rich {
		add(richNote, richNotes)
	}
	if g.opts.Rainbow {
		add(Rainbow, rainbows)
	}
	g.rng.Shuffle(len(g.deck), func(i, j int) { g.deck[i], g.deck[j] = g.deck[j], g.deck[i] })
}

// topNote takes the top note. One set can run out with seven or eight players;
// then a new one comes in.
func (g *Game) topNote() int {
	if len(g.deck) == 0 {
		g.addNotes()
		g.logf("💵 지폐가 떨어져 새 지폐를 섞었습니다.")
	}
	v := g.deck[0]
	g.deck = g.deck[1:]
	return v
}

// drawNote takes the top note with a value; rainbows turned up on the way are
// out of the game.
func (g *Game) drawNote() int {
	for {
		if v := g.topNote(); v != Rainbow {
			return v
		}
	}
}

// revealRainbows swaps the rainbows on a casino for real notes.
func (g *Game) revealRainbows(c int) {
	if !slices.Contains(g.notes[c], Rainbow) {
		return
	}
	var notes []int
	for _, v := range g.notes[c] {
		if v == Rainbow {
			v = g.drawNote()
			g.logf("🌈 %s의 무지개 지폐는 %s였습니다.", casinoName(c), moneyLabel(v))
		}
		notes = append(notes, v)
	}
	sortNotes(notes)
	g.notes[c] = notes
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

func (g *Game) playing() bool { return g.phase != PhasePayout && g.phase != PhaseDone }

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
// shares the rank. The beggar rule turns both around.
func (g *Game) Standings() []game.Standing {
	better := func(a, b *seat) bool {
		if g.opts.Beggar {
			a, b = b, a
		}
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
		out = slices.Insert(out, at, game.Standing{Rank: rank, PlayerID: p.ID, Name: p.Name, Score: p.money()})
	}
	return out
}

// request is the payload of every action; each uses only a few fields.
type request struct {
	Card   string `json:"card"`
	Casino int    `json:"casino"` // 1-6, 7 = slot machine
	Face   int    `json:"face"`
	Seat   int    `json:"seat"` // -1 = neutral
	Big    bool   `json:"big"`
	N      int    `json:"n"`
	Note   int    `json:"note"`
}

// ApplyAction implements game.Game. Moves: "roll", "reroll", "place" {face,
// casino}, "kick" {seat, big, face}, "note" {casino}, "end", "card" {card, ...},
// "auto" (finish my turn for me: the turn timer's move) and "next" (payout
// seen).
func (g *Game) ApplyAction(playerID string, a game.Action) (game.ActionResult, error) {
	fail := func(msg string) (game.ActionResult, error) { return game.ActionResult{}, errors.New(msg) }
	done := func(ev []game.Event, err error) (game.ActionResult, error) {
		return game.ActionResult{Events: ev}, err
	}
	if g.phase == PhaseDone {
		return fail("이미 끝난 게임입니다")
	}
	s := g.seatOf(playerID)
	if s < 0 {
		return fail("이 게임의 참가자가 아닙니다")
	}
	var p request
	if len(a.Payload) > 0 {
		if err := json.Unmarshal(a.Payload, &p); err != nil {
			return fail("잘못된 요청입니다")
		}
	}
	if a.Type == "card" {
		return done(g.playCard(s, p))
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
		return done([]game.Event{g.roll()}, nil)
	case "reroll":
		if !g.canReroll() {
			return fail("지금은 다시 굴릴 수 없습니다")
		}
		g.rerolled = true
		return done([]game.Event{g.roll()}, nil)
	case "place":
		if g.phase != PhasePlace {
			return fail("먼저 주사위를 굴려야 합니다")
		}
		if p.Face == 0 {
			p.Face = p.Casino
		}
		if !g.canPlace(p.Face, p.Casino-1) {
			return fail("그곳에는 놓을 수 없습니다")
		}
		return done(g.place(p.Face, p.Casino-1, p.Face), nil)
	case "kick":
		if g.phase != PhaseKick {
			return fail("지금은 내보낼 주사위가 없습니다")
		}
		x := target{Seat: p.Seat, Big: p.Big, Face: p.Face}
		if p.Seat < 0 {
			x.Seat = Neutral
		}
		if !slices.Contains(g.targets(g.just.To, nil), x) {
			return fail("그 주사위는 내보낼 수 없습니다")
		}
		g.kicks--
		ev := []game.Event{g.kick(x)}
		return done(append(ev, g.resolveKicks()...), nil)
	case "note":
		if g.phase != PhaseNote || p.Casino < 1 || !g.open(p.Casino-1) {
			return fail("지폐를 놓을 카지노를 고르세요")
		}
		return done([]game.Event{g.placeNote(p.Casino - 1)}, nil)
	case "end":
		if g.phase != PhaseAfter {
			return fail("아직 차례를 끝낼 수 없습니다")
		}
		return done(g.endTurn(), nil)
	case "auto":
		return done(g.auto(), nil)
	}
	return fail("알 수 없는 액션: " + a.Type)
}

// open reports whether casino c is in play.
func (g *Game) open(c int) bool { return c >= 0 && c < Faces || c == Slot && g.hasSlot }

func (g *Game) roll() game.Event {
	p := g.players[g.turn]
	g.rolled = g.throw(g.rng)
	g.phase = PhasePlace
	g.seq++
	return game.Event{Kind: "dice", PlayerID: p.ID, Text: fmt.Sprintf("%s님이 주사위 %d개를 굴렸습니다", p.Name, g.hand[g.turn].dice())}
}

func (g *Game) canReroll() bool {
	return g.phase == PhasePlace && g.players[g.turn].Reroll && !g.rerolled && g.just == nil
}

// canPlace: a rolled face goes on its own casino or, if the number is free
// there, on the slot machine. The second of two placements needs another casino.
func (g *Game) canPlace(face, c int) bool {
	if face < 1 || face > Faces || g.rolled.count(face) == 0 || (g.just != nil && g.just.To == c) {
		return false
	}
	return c == face-1 || c == Slot && g.slotTakes(face)
}

// placements lists every legal placement of the dice on the table.
func (g *Game) placements() (out []option) {
	for f := 1; f <= Faces; f++ {
		for _, c := range [2]int{f - 1, Slot} {
			if g.canPlace(f, c) {
				out = append(out, option{Face: f, To: c, As: f})
			}
		}
	}
	return out
}

// place puts all rolled dice of one face on casino c, showing `as`.
func (g *Game) place(face, c, as int) []game.Event {
	p, r := g.players[g.turn], &g.rolled
	reg, white, kick, big := int(r.Reg[face-1]), int(r.White[face-1]), int(r.Kick[face-1]), int(r.Big) == face
	j := placed{To: c, Face: as, Reg: reg, Big: big, White: white}
	if g.just != nil && g.just.To == c { // more dice on the same casino
		j.Reg += g.just.Reg
		j.Big = j.Big || g.just.Big
		j.White += g.just.White
	}
	g.just = &j
	g.kicks = g.put(r, face, c, as)

	var what []string
	if reg > 0 {
		what = append(what, fmt.Sprintf("주사위 %d개", reg))
	}
	if big {
		what = append(what, "왕 주사위")
	}
	if white > 0 {
		what = append(what, fmt.Sprintf("중립 주사위 %d개", white))
	}
	if kick > 0 {
		what = append(what, fmt.Sprintf("킥 주사위 %d개", kick))
	}
	text := fmt.Sprintf("%s님 → %s: %s", p.Name, casinoName(c), strings.Join(what, ", "))
	g.logf("%s", text)
	g.seq++
	g.last = &move{Seat: g.turn, Casino: c + 1, Seq: g.seq}
	ev := []game.Event{{Kind: "picked", PlayerID: p.ID, Text: text}}
	return append(ev, g.resolveKicks()...)
}

// resolveKicks works off the kickers just placed. The player only has to
// choose when there is a choice; on an empty casino a kicker does nothing.
func (g *Game) resolveKicks() (ev []game.Event) {
	for g.kicks > 0 {
		xs := g.targets(g.just.To, nil)
		if len(xs) > 1 {
			g.phase = PhaseKick
			g.seq++
			return ev
		}
		g.kicks--
		if len(xs) == 1 {
			ev = append(ev, g.kick(xs[0]))
		}
	}
	return append(ev, g.placedAll()...)
}

func (g *Game) kick(x target) game.Event {
	g.remove(g.just.To, x)
	g.seq++
	whose := "중립"
	if x.Seat != Neutral {
		whose = g.players[x.Seat].Name + "님의"
	}
	die := "주사위"
	if x.Big {
		die = "왕 주사위"
	}
	text := fmt.Sprintf("🦵 %s님이 %s에서 %s %s를 내보냈습니다", g.players[g.turn].Name, casinoName(g.just.To), whose, die)
	g.logf("%s.", text)
	return game.Event{Kind: "picked", PlayerID: g.players[g.turn].ID, Text: text, Highlight: true}
}

// placedAll follows a finished placement: a second one if forced, a pause if
// there is a card to play now, or the end of the turn.
func (g *Game) placedAll() []game.Event {
	p := g.players[g.turn]
	if p.Two && !g.second && len(g.placements()) > 0 {
		g.second = true
		g.phase = PhasePlace
		g.seq++
		return nil
	}
	g.phase = PhaseAfter
	for _, c := range p.Cards {
		if afterCards[c] && g.canPlay(g.turn, c) {
			g.seq++
			return nil
		}
	}
	return g.endTurn()
}

// endTurn passes on to the next player with dice. Seats without dice still
// come up, for cards that wait for their owner's next turn.
func (g *Game) endTurn() (ev []game.Event) {
	me := g.turn
	g.players[me].Turns++
	g.players[me].Two = false
	g.rolled, g.just = roll{}, nil
	for i := 1; i <= g.n; i++ {
		k := (me + i) % g.n
		if g.earlySeat == k {
			ev = append(ev, g.scoreEarly())
		}
		if g.twoBy == k {
			g.twoBy = -1
			for _, p := range g.players {
				p.Two = false
			}
		}
		if g.hand[k].dice() > 0 {
			g.beginTurn(k)
			return ev
		}
	}
	return append(ev, g.payOut())
}

// score pays out casino c. The neutral dice's winnings go under the deck; the
// notes nobody won stay.
func (g *Game) score(c, tieSeat int) []payLine {
	k := g.strength(c)
	open := k
	if tieSeat >= 0 {
		open = breakTie(k, tieSeat)
	}
	won := share(g.notes[c], open)
	piles := g.piles(c)
	var lines []payLine
	taken := 0
	for s := range k {
		if k[s] == 0 {
			continue
		}
		l := payLine{Seat: s, Power: piles[s].power(), Note: won[s]}
		for o := range k {
			l.Tied = l.Tied || (o != s && k[o] == k[s] && s != tieSeat)
		}
		if l.Note > 0 {
			taken++
			if s == Neutral {
				g.deck = append(g.deck, l.Note)
			} else {
				p := g.players[s]
				p.Notes = append(p.Notes, l.Note)
				p.Won = append(p.Won, l.Note)
			}
		}
		lines = append(lines, l)
	}
	slices.SortStableFunc(lines, func(a, b payLine) int {
		if a.Tied != b.Tied {
			if a.Tied {
				return 1
			}
			return -1
		}
		return k[b.Seat] - k[a.Seat]
	})
	g.notes[c] = slices.Clone(g.notes[c][taken:])
	return lines
}

// piles sums the dice on casino c by owner.
func (g *Game) piles(c int) (out [MaxPlayers + 1]pile) {
	if c != Slot {
		return g.at[c]
	}
	for _, row := range g.slot {
		p := &out[row.Seat]
		p.Count += row.Own.Count
		p.Big = p.Big || row.Own.Big
		out[Neutral].Count += row.White
	}
	return out
}

// tieSpot finds the casino where winning a tie is worth most to the seat.
func (g *Game) tieSpot(s int) int {
	best, at := 0, -1
	for c := range g.notes {
		k := g.strength(c)
		if k[s] == 0 {
			continue
		}
		if gain := share(g.notes[c], breakTie(k, s))[s] - share(g.notes[c], k)[s]; gain > best {
			best, at = gain, c
		}
	}
	return at
}

// payOut scores the round and opens the payout phase. Notes nobody won go
// under the deck.
func (g *Game) payOut() game.Event {
	for c := range g.notes {
		g.revealRainbows(c)
	}
	tieSeat, tieAt := -1, -1
	for s, p := range g.players {
		if p.Tie {
			if tieAt = g.tieSpot(s); tieAt >= 0 {
				tieSeat = s
				g.logf("🃏 %s님이 %s의 동점을 이겼습니다.", p.Name, casinoName(tieAt))
			}
		}
	}
	shown := g.notes
	for c := range g.notes {
		ts := -1
		if c == tieAt {
			ts = tieSeat
		}
		g.payout[c] = g.score(c, ts)
		g.deck = append(g.deck, g.notes[c]...)
	}
	g.notes = shown // the table keeps showing what was at stake
	g.tallyRound()
	for _, p := range g.players {
		for _, v := range p.Bonus {
			if p.Level < maxLevel && slices.Contains(p.Won, v) {
				p.Level++
				g.logf("🎁 %s님이 보너스 카드(%s)를 맞혔습니다. 보너스 %d단계!", p.Name, moneyLabel(v), p.Level)
			}
		}
	}
	g.phase = PhasePayout
	g.seq++
	humans := false
	for _, p := range g.players {
		p.Ready = p.IsBot && !slices.Contains(p.Cards, CardSwap)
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
	if g.opts.Beggar {
		text = fmt.Sprintf("🥣 가장 가난한 %s님 승리! (%s)", st[0].Name, moneyLabel(st[0].Score))
	}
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
// so someone away costs the table one timer, not several.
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

// auto finishes the current turn without playing any cards.
func (g *Game) auto() (ev []game.Event) {
	for no := g.turnNo; g.playing() && g.turnNo == no; {
		switch g.phase {
		case PhaseRoll:
			ev = append(ev, g.roll())
		case PhasePlace:
			o := g.choosePlace(true)
			ev = append(ev, g.place(o.Face, o.To, o.Face)...)
		case PhaseKick:
			x := g.chooseKick(true)
			g.kicks--
			ev = append(ev, g.kick(x))
			ev = append(ev, g.resolveKicks()...)
		case PhaseNote:
			ev = append(ev, g.placeNote(g.chooseNote()))
		default:
			ev = append(ev, g.endTurn()...)
		}
	}
	return ev
}
