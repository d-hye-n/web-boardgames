// Package seti is 세티 프로젝트, a game about looking for life beyond Earth:
// launch probes, listen to stars, analyze data and meet alien species. The
// rules follow SETI (CGE) with its space agencies expansion.
//
// Everything a player can do is an option with an id. The table shows them,
// bots weigh them and tests walk through them, so none of the three can know a
// move the others do not. An action puts effects on a queue; the queue runs
// until an effect needs a decision.
package seti

import (
	"encoding/json"
	"errors"
	"fmt"
	mrand "math/rand"
	"slices"
	"sort"
	"strings"

	"webboardgames/internal/game"
)

const (
	GameID     = "seti"
	MinPlayers = 1
	MaxPlayers = 4

	maxData    = 6
	maxPub     = 10
	handLimit  = 4
	rowSize    = 3
	lastRound  = 5
	topSpaces  = 6
	techCopies = 4
	logLines   = 120

	nobody  = -1
	neutral = -2

	rivalID = "seti-rival"
)

// Phases.
const (
	PhaseSetup = "setup" // everyone at once
	PhasePlay  = "play"
	PhaseDone  = "done"
)

// Options are the lobby settings.
type Options struct {
	Cards    bool `json:"cards"`    // the expansion's 42 cards
	Species  bool `json:"species"`  // its three species
	Agencies bool `json:"agencies"` // agencies and quick starts, four rounds
	Neutral  bool `json:"neutral"`  // neutral quick starts for one or two players
	Level    int  `json:"level"`    // the rival of a solo game, 1-5
}

func DefaultOptions() Options { return Options{Cards: true, Species: true, Level: 2} }

// NormalizeOptions parses and clamps room options.
func NormalizeOptions(raw json.RawMessage) (json.RawMessage, error) {
	o := DefaultOptions()
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &o); err != nil {
			return nil, errors.New("잘못된 게임 설정입니다")
		}
	}
	if o.Level < 1 || o.Level > 5 {
		o.Level = 2
	}
	return json.Marshal(o)
}

func init() {
	def, _ := NormalizeOptions(nil)
	game.Register(game.Definition{
		ID:               GameID,
		Order:            12,
		Name:             "SETI Project",
		Subtitle:         "세티 프로젝트",
		Description:      "탐사선을 쏘아 올리고, 별의 신호를 듣고, 모은 데이터를 분석해 외계 생명체의 흔적을 찾는 전략 게임입니다. 돌아가는 태양계의 흐름을 타고 행성에 닿으세요. 게임마다 다른 외계종이 숨어 있고, 우주 기관 확장까지 들어 있어요. 혼자서는 라이벌 연구소와 겨룹니다. (‘세티: 외계의 지성체를 찾아서’에서 영감을 받은 비영리 팬메이드, 공식 제품 아님)",
		MinPlayers:       MinPlayers,
		MaxPlayers:       MaxPlayers,
		SupportsBot:      true,
		BotLevels:        true,
		Duration:         "60~150분",
		Tags:             []string{"전략", "카드", "혼자 가능"},
		DefaultOptions:   def,
		NormalizeOptions: NormalizeOptions,
		Factory: func(players []game.PlayerInfo, cfg game.Config) (game.Game, error) {
			return New(players, cfg)
		},
	})
}

// capsule carries a Mascamite specimen like a probe.
type capsule struct {
	At   cell
	Item int // specimen
	Card int // whose mission it is for
}

// mission is a card in front of a player that is not finished.
type mission struct {
	Card int
	Done uint8 // circles covered
}

// message arrives when its owner's score gets there.
type message struct {
	At   int
	Card int // -1: one of the species' own messages
}

type player struct {
	ID, Name                           string
	Bot, Hard, Rival                   bool
	Score, Pub, Cr, En, Tok, Data, Exo int
	Hand                               []int
	Probes                             []cell
	Caps                               []capsule
	Orbits, Lands                      [planetCount]int
	Moons                              [moonCount]bool
	Techs                              [12]bool
	Slots                              [topSpaces]int // computer tech below a space, or -1
	Top                                int            // data in the upper row
	Low                                [topSpaces]bool
	Income                             map[string]int // never changed in place
	Tucked                             map[string]int // cards by income
	Missions                           []mission
	Ends                               []int
	DoneCards                          int
	Passed                             bool
	Gold                               [4]int // marked space of each gold tile, or -1
	GoldHit, NeutralHit, ExHit         int
	Messages                           []message
	Sent                               int
	Exert                              []int // species cards kept secret
	ExertDown                          []int
	Glyphs                             [7]int
	Security                           [3]bool // broken
	Agency                             int
	OnceUsed                           bool
	Marks                              [3]bool // filled spaces of the agency, or used tiles
	Borrowed                           int     // Turing: tech usable this turn, or -1
	Prepared, PreparedAt               int     // Futurespan
	OfferAgency, OfferQuick            []int
	From                               map[string]int // points by source, for the statistics
}

// starState is one data track.
type starState struct {
	Marks []int // seats, or neutral
	Wins  []int
}

// alien is one of the two hidden species.
type alien struct {
	Kind  int
	Found bool
	Disc  [3]int   // who marked the discovery spaces
	Over  [3][]int // overflow
	Marks [3][][]int
	Deck  []int
	Open  int // face-up card, or -1
}

// watcher waits for something to happen this turn.
type watcher struct {
	Cond, Fx string
	Card     int
}

// turn is what is remembered for one turn.
type turn struct {
	Main      bool // main action taken
	Ending    int  // 0 while the turn runs, then the step of the wrap-up
	Visited   []string
	SameRing  bool
	Completed bool
	Sling     bool
	Sail      bool
	NoAst     bool
	NoPub     bool
	Watch     []watcher
	Signals   []int // stars marked by the card or action being resolved
	TechKind  int
	TechTile  int
	Body      int // planet last landed on or left
	Sector    int
	Fate      string // where the played card goes: "", "hand" or "tuck"
	Corner    int    // card the Sentinel network may use again
	Play      int    // card being played, or -1
	Moved     int
	TraceSum  int
}

type techStack struct {
	Bonus []string // tiles left, top first
	First bool     // the two points are still there
}

// LogLine is an entry of the record.
type LogLine struct {
	Seat  int    `json:"seat"`
	Text  string `json:"text"`
	Round int    `json:"round"`
}

type Game struct {
	opts  Options
	rng   *mrand.Rand
	Phase string
	Seq   int
	Round int
	Start int
	Cur   int
	P     []player

	Angle [3]int
	Rot   int // disc that turns next
	Turns int

	Sky    [sectors]int // star in each sector
	Star   [9]starState
	Tech   [12]techStack
	Moons  [moonCount]int // owner or nobody
	FirstO [planetCount]bool
	FirstL [planetCount]int // data bonuses taken
	Aliens [2]alien

	Deck, Discard []int
	Row           []int // -1 while a gap waits to be filled
	EndPiles      [lastRound][]int
	FirstPass     bool

	GoldSide  [4]int
	GoldTaken [4]int
	Neutral   [2]int // markers waiting at 20 and 30 points

	Anomaly     [3]struct{ Sector, Face int } // by trace colour
	Pool        [2][]int                      // specimens on Jupiter and Saturn
	Shelf       []int                         // specimens on the species board
	Messages    []int                         // left to choose
	ExertDeck   []int
	ExertAt     []int
	GlyphBank   []int
	GlyphPlanet [planetCount]int
	GlyphStar   [sectors]int
	GlyphSlot   [7]int // colour decoded by each slot, or -1
	GlyphSpace  [3][2]int
	Organelles  [5]int
	Explore     []int

	Rival  *rival
	Q      []eff
	at     int
	free   bool
	T      turn
	Log    []LogLine
	events []game.Event
	quiet  bool // a bot's copy: no text
	tip    tipCache
	curve  [][]int
}

func New(players []game.PlayerInfo, cfg game.Config) (*Game, error) {
	return newWithSeed(players, game.NewSeed(), cfg.Options)
}

func newWithSeed(infos []game.PlayerInfo, seed int64, raw json.RawMessage) (*Game, error) {
	if len(infos) < MinPlayers || len(infos) > MaxPlayers {
		return nil, fmt.Errorf("세티 프로젝트는 %d-%d명이 할 수 있습니다", MinPlayers, MaxPlayers)
	}
	g := &Game{opts: DefaultOptions(), rng: mrand.New(mrand.NewSource(seed)), Phase: PhaseSetup, Round: 1}
	if norm, err := NormalizeOptions(raw); err == nil {
		_ = json.Unmarshal(norm, &g.opts)
	}
	for _, in := range infos {
		g.P = append(g.P, player{ID: in.ID, Name: in.Name, Bot: in.IsBot, Hard: in.BotLevel == game.BotHard})
	}
	if len(infos) == 1 {
		g.P = append(g.P, player{ID: rivalID, Name: "라이벌 연구소", Rival: true})
	}
	g.setup()
	g.advance()
	return g, nil
}

func (g *Game) shuffle(xs []int) {
	g.rng.Shuffle(len(xs), func(i, j int) { xs[i], xs[j] = xs[j], xs[i] })
}

func upTo(n int) []int {
	out := make([]int, n)
	for i := range out {
		out[i] = i
	}
	return out
}

func (g *Game) setup() {
	n := len(g.P)
	g.Start = g.rng.Intn(n)
	g.Cur = g.Start
	g.T = freshTurn()
	if g.opts.Agencies {
		g.Round = 2
	}

	// The sky: four tiles of two sectors each, and the discs as they fall.
	for i, t := range g.rng.Perm(4) {
		g.Sky[wrap(2*i-1)], g.Sky[2*i] = 2*t, 2*t+1
	}
	for d := range g.Angle {
		g.Angle[d] = g.rng.Intn(sectors)
	}

	g.Deck = slices.Clone(basePool)
	if g.opts.Cards {
		g.Deck = append(g.Deck, agencyPool...)
	}
	g.shuffle(g.Deck)
	for i := range g.Moons {
		g.Moons[i] = nobody
	}
	for i := range g.Tech {
		b := []string{"vp*3", "pub", "en", "pick"}
		g.rng.Shuffle(len(b), func(i, j int) { b[i], b[j] = b[j], b[i] })
		g.Tech[i] = techStack{b, true}
	}
	for i := range g.GoldSide {
		g.GoldSide[i] = g.rng.Intn(2)
	}
	switch n {
	case 2:
		g.Neutral = [2]int{2, 2}
	case 3:
		g.Neutral = [2]int{1, 1}
	}
	kinds := g.rng.Perm(exert + 1)
	if g.opts.Species {
		kinds = g.rng.Perm(speciesCount)
	}
	for i := range g.Aliens {
		g.Aliens[i] = alien{Kind: kinds[i], Disc: [3]int{nobody, nobody, nobody}, Open: -1}
	}

	hand := 5
	if g.opts.Agencies {
		hand = 4
	}
	orgs, quicks := g.rng.Perm(len(agencies)), g.rng.Perm(len(quickStarts))
	for k := range n {
		i := (g.Start + k) % n
		p := &g.P[i]
		p.Score = k + 1
		p.Pub = 4
		p.Agency, p.Borrowed, p.Prepared = -1, -1, -1
		p.Gold = [4]int{-1, -1, -1, -1}
		for c := range p.Slots {
			p.Slots[c] = -1
		}
		p.Income, p.Tucked, p.From = map[string]int{}, map[string]int{}, map[string]int{"시작": k + 1}
		if p.Rival {
			continue
		}
		p.Hand = g.take(hand)
		if g.opts.Agencies {
			p.Pub = 0
			p.OfferAgency, orgs = slices.Clone(orgs[:2]), orgs[2:]
			p.OfferQuick, quicks = slices.Clone(quicks[:3]), quicks[3:]
			g.Q = append(g.Q, eff{K: "setagency", P: i, N: 1, Card: -1}, eff{K: "setquick", P: i, N: 2, Card: -1})
		} else {
			p.Cr, p.En = 4, 3
			p.Income = map[string]int{"cr": 3, "en": 2, "card": 1}
			g.Q = append(g.Q, eff{K: "income", P: i, N: 1, Card: -1})
		}
	}
	for r := g.Round; r < lastRound; r++ {
		g.EndPiles[r] = g.take(n + 1)
	}
	g.Row = g.take(rowSize)
	if g.P[n-1].Rival {
		g.newRival()
	}
	if g.opts.Agencies && g.opts.Neutral && n == 2 {
		for _, q := range quicks[:4] {
			g.markQuick(neutral, quickStarts[q])
		}
	}
	g.note(-1, "🛰️ 세티 프로젝트를 시작합니다. 선은 %s", g.P[g.Start].Name)
}

func freshTurn() turn {
	return turn{TechKind: -1, TechTile: -1, Body: -1, Sector: -1, Corner: -1, Play: -1}
}

// take draws cards, shuffling the discards back in when the deck runs out.
func (g *Game) take(n int) []int {
	out := make([]int, 0, n)
	for range n {
		if len(g.Deck) == 0 {
			if len(g.Discard) == 0 {
				break
			}
			g.Deck, g.Discard = slices.Clone(g.Discard), nil // copies share the old one
			g.shuffle(g.Deck)
		}
		out = append(out, g.Deck[0])
		g.Deck = g.Deck[1:]
	}
	return out
}

func (g *Game) refill() {
	for i, c := range g.Row {
		if c >= 0 {
			continue
		}
		if d := g.take(1); len(d) == 1 {
			g.Row[i] = d[0]
		}
	}
}

// toss puts a card away; species cards leave the game.
func (g *Game) toss(c int) {
	if deckCards[c].Alien < 0 {
		g.Discard = append(g.Discard, c)
	}
}

func (g *Game) note(seat int, format string, args ...any) {
	if g.quiet {
		return
	}
	text := fmt.Sprintf(format, args...)
	g.Log = append(g.Log, LogLine{seat, text, g.Round})
	if len(g.Log) > logLines {
		g.Log = g.Log[len(g.Log)-logLines:]
	}
	ev := game.Event{Kind: "info", Text: text}
	if seat >= 0 {
		ev.PlayerID = g.P[seat].ID
		ev.Text = g.P[seat].Name + ": " + text
	}
	g.events = append(g.events, ev)
}

// ---------- queue ----------

// push puts effects before everything that waits, in the given order.
func (g *Game) push(es ...eff) {
	for i := range es {
		es[i].Free = es[i].Free || g.free
	}
	g.Q = slices.Insert(g.Q, min(g.at, len(g.Q)), es...)
}

// grant queues the effects of a text for a player.
func (g *Game) grant(p, card int, fx string) {
	es := parseFx(fx)
	for i := range es {
		es[i].P, es[i].Card = p, card
	}
	g.push(es...)
}

func (g *Game) grantSub(p, card int, sub string) {
	g.grant(p, card, strings.ReplaceAll(sub, ",", " "))
}

// front finds the effect a player has to decide on, or -1. During the setup
// everyone works on their own; afterwards only the first effect counts.
func (g *Game) front(p int) int {
	if g.Phase == PhaseSetup {
		return slices.IndexFunc(g.Q, func(e eff) bool { return e.P == p })
	}
	if len(g.Q) > 0 && g.Q[0].P == p {
		return 0
	}
	return -1
}

// run resolves the effect at index i if it needs no decision. It reports
// whether it did.
func (g *Game) run(i int) bool {
	e := g.Q[i]
	ask := g.ask(e)
	if ask != nil {
		switch {
		case len(ask.Opts) == 0:
			g.Q = slices.Delete(g.Q, i, i+1)
			return true
		case len(ask.Opts) == 1 && ask.Auto:
			g.pick(i, ask.Opts[0].ID)
			return true
		}
		return false
	}
	g.Q = slices.Delete(g.Q, i, i+1)
	g.at, g.free = i, e.Free
	g.do(e)
	g.at, g.free = 0, false
	return true
}

// pick answers the effect at index i.
func (g *Game) pick(i int, id string) {
	e := g.Q[i]
	g.Q = slices.Delete(g.Q, i, i+1)
	g.at, g.free = i, e.Free
	g.chosen(e, id)
	g.at, g.free = 0, false
}

// advance resolves everything that needs no decision and moves the turn on.
func (g *Game) advance() {
	for g.Phase != PhaseDone {
		if g.Phase == PhaseSetup {
			busy := false
			for p := range g.P {
				for i := g.front(p); i >= 0 && g.run(i); i = g.front(p) {
					busy = true
				}
			}
			if len(g.Q) > 0 {
				return
			}
			if !busy {
				g.Phase = PhasePlay
				g.curve = append(g.curve, g.scores())
				g.note(-1, "── %d라운드 ──", g.Round)
			}
			continue
		}
		if len(g.Q) > 0 {
			if !g.run(0) {
				return
			}
			continue
		}
		if g.quiet && g.T.Ending > 0 {
			return // a trial ends with the turn
		}
		if !g.settle() {
			return
		}
	}
}

func (g *Game) scores() []int {
	out := make([]int, len(g.P))
	for i := range g.P {
		out[i] = g.P[i].Score
	}
	return out
}

// settle does what comes when the queue is empty: full stars after the main
// action, then the end of the turn step by step. False means the player acts.
func (g *Game) settle() bool {
	p := g.Cur
	if g.Rival != nil {
		g.checkGoals()
	}
	if g.P[p].Rival && g.T.Ending == 0 && !g.T.Main {
		g.rivalTurn()
		return true
	}
	if g.T.Main {
		var full []string
		for s := range g.Star {
			if len(g.Star[s].Marks) >= stars[s].Size {
				full = append(full, fmt.Sprint(s))
			}
		}
		if len(full) > 0 {
			g.push(eff{K: "complete", P: p, N: 1, Card: -1})
			return true
		}
	}
	if g.T.Ending == 0 {
		if g.P[p].Rival {
			g.T.Ending = 1
			return true
		}
		if g.T.Main && !g.quiet && len(g.moves(p)) == 1 {
			g.T.Ending = 1 // nothing left but to stop
			return true
		}
		return false
	}
	g.wrapUp()
	return true
}

// order lists the seats from a player on.
func (g *Game) order(from int) []int {
	out := make([]int, len(g.P))
	for i := range out {
		out[i] = (from + i) % len(g.P)
	}
	return out
}

var goldSteps = []int{25, 50, 70}
var neutralSteps = []int{20, 30}

// wrapUp takes one step of the end of a turn.
func (g *Game) wrapUp() {
	g.at = 0
	switch g.T.Ending {
	case 1: // finished missions that nobody would turn down
		g.T.Ending++
		if !g.P[g.Cur].Rival {
			for _, m := range g.P[g.Cur].Missions {
				c := &deckCards[m.Card]
				if c.Cond != "" && !strings.Contains(c.Reward, "useexo") && g.holds(g.Cur, c.Cond, m.Card) {
					g.finish(g.Cur, m.Card)
					g.T.Ending = 1
					return
				}
			}
		}
	case 2: // gold milestones
		for _, i := range g.order(g.Cur) {
			if p := &g.P[i]; p.GoldHit < len(goldSteps) && p.Score >= goldSteps[p.GoldHit] {
				p.GoldHit++
				g.note(i, "🏅 %d점 금색 업적", goldSteps[p.GoldHit-1])
				if p.Rival {
					g.rivalGold(i)
				} else {
					g.push(eff{K: "gold", P: i, N: 1, Card: -1})
				}
				return
			}
		}
		g.T.Ending++
	case 3: // neutral milestones
		for _, i := range g.order(g.Cur) {
			p := &g.P[i]
			if p.NeutralHit < len(neutralSteps) && p.Score >= neutralSteps[p.NeutralHit] {
				k := p.NeutralHit
				p.NeutralHit++
				if g.Neutral[k] > 0 && g.markNeutral() {
					g.Neutral[k]--
				}
				return
			}
		}
		g.T.Ending++
	case 4:
		if !g.speciesSteps() {
			g.T.Ending++
		}
	case 5:
		if !g.discover() {
			g.T.Ending++
		}
	default:
		g.nextTurn()
	}
}

// markNeutral puts a neutral marker on the first empty discovery space.
func (g *Game) markNeutral() bool {
	for a := range g.Aliens {
		for c, who := range g.Aliens[a].Disc {
			if who == nobody {
				g.Aliens[a].Disc[c] = neutral
				g.note(-1, "⚪ 다른 연구 집단이 외계종 %d의 %s을 찾았습니다", a+1, traceName(traceKeys[c]))
				return true
			}
		}
	}
	return false
}

func (g *Game) nextTurn() {
	if g.Rival != nil {
		g.sweepGoals()
	}
	g.P[g.Cur].Borrowed = -1
	g.T = freshTurn()
	for _, i := range g.order(g.Cur)[1:] {
		if !g.P[i].Passed {
			g.Cur = i
			return
		}
	}
	if !g.P[g.Cur].Passed {
		return
	}
	g.nextRound()
}

func (g *Game) nextRound() {
	g.curve = append(g.curve, g.scores())
	if g.Rival != nil {
		g.rivalRound()
	}
	if g.Round == lastRound {
		g.finalScores()
		g.Phase = PhaseDone
		return
	}
	g.Round++
	g.FirstPass = false
	g.Start = (g.Start + 1) % len(g.P)
	g.Cur = g.Start
	g.note(-1, "── %d라운드 ──", g.Round)
	for _, i := range g.order(g.Start) {
		p := &g.P[i]
		p.Passed = false
		p.OnceUsed = false
		if p.Rival {
			continue
		}
		keys := make([]string, 0, len(p.Income))
		for k := range p.Income {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			g.gain(i, k, p.Income[k])
		}
	}
}

// ---------- game.Game ----------

func (g *Game) ID() string { return GameID }

func (g *Game) seat(id string) int {
	return slices.IndexFunc(g.P, func(p player) bool { return p.ID == id })
}

// ActivePlayerIDs implements game.MultiActor.
func (g *Game) ActivePlayerIDs() []string {
	if g.Phase == PhaseDone {
		return nil
	}
	if g.Phase == PhaseSetup {
		var out []string
		for i := range g.P {
			if g.front(i) >= 0 {
				out = append(out, g.P[i].ID)
			}
		}
		return out
	}
	return []string{g.P[g.actor()].ID}
}

// actor is who has to decide now.
func (g *Game) actor() int {
	if len(g.Q) > 0 {
		return g.Q[0].P
	}
	return g.Cur
}

func (g *Game) CurrentTurnPlayerID() string {
	ids := g.ActivePlayerIDs()
	if len(ids) == 0 {
		return ""
	}
	return ids[0]
}

func (g *Game) IsFinished() bool { return g.Phase == PhaseDone }

// choices are all options of a player now: the answers to the question on the
// table first, then what may be done besides.
func (g *Game) choices(p int) (ask *question, free []opt) {
	if g.Phase == PhaseDone {
		return nil, nil
	}
	if i := g.front(p); i >= 0 {
		ask = g.ask(g.Q[i])
		if g.Phase == PhasePlay && p == g.Cur && g.T.Ending == 0 && !g.Q[i].Free {
			free = g.freeMoves(p)
		}
		return ask, free
	}
	if g.Phase == PhasePlay && len(g.Q) == 0 && p == g.Cur {
		return nil, g.moves(p)
	}
	return nil, nil
}

type choice struct {
	ID string `json:"id"`
}

var errNotYet = errors.New("지금은 할 수 없는 행동입니다")

func (g *Game) ApplyAction(playerID string, action game.Action) (game.ActionResult, error) {
	p := g.seat(playerID)
	if p < 0 || g.P[p].Rival {
		return game.ActionResult{}, errors.New("참가자만 할 수 있습니다")
	}
	if g.Phase == PhaseDone {
		return game.ActionResult{}, errors.New("이미 끝난 게임입니다")
	}
	var c choice
	if action.Type != "choose" || json.Unmarshal(action.Payload, &c) != nil {
		return game.ActionResult{}, errors.New("알 수 없는 행동입니다")
	}
	g.events = nil
	if !g.choose(p, c.ID) {
		return game.ActionResult{}, errNotYet
	}
	g.Seq++
	res := game.ActionResult{Events: g.events, Finished: g.Phase == PhaseDone}
	g.events = nil
	return res, nil
}

// choose takes an option if the player has it.
func (g *Game) choose(p int, id string) bool {
	has := func(list []opt) bool {
		return slices.ContainsFunc(list, func(o opt) bool { return o.ID == id })
	}
	ask, free := g.choices(p)
	switch {
	case ask != nil && has(ask.Opts):
		g.resolve(p, id, true)
	case has(free):
		g.resolve(p, id, false)
	default:
		return false
	}
	return true
}

// resolve carries out an option known to be there: an answer or a move.
func (g *Game) resolve(p int, id string, answer bool) {
	if answer {
		g.pick(g.front(p), id)
	} else {
		g.act(p, id)
	}
	g.advance()
}

// clone copies everything a bot's trial may change. The decks, the piles and
// the tech bonuses are shared: nothing ever changes them in place.
func (g *Game) clone(rng *mrand.Rand) *Game {
	c := *g
	c.rng, c.quiet, c.Log, c.events, c.curve = rng, true, nil, nil, nil
	c.P = slices.Clone(g.P)
	for i := range c.P {
		p := &c.P[i]
		p.Hand = slices.Clone(p.Hand)
		p.Probes = slices.Clone(p.Probes)
		p.Caps = slices.Clone(p.Caps)
		p.Missions = slices.Clone(p.Missions)
		p.Ends = slices.Clone(p.Ends)
		p.Messages = slices.Clone(p.Messages)
		p.Exert = slices.Clone(p.Exert)
		p.ExertDown = slices.Clone(p.ExertDown)
		p.From = nil
	}
	for i := range c.Star {
		c.Star[i].Marks = slices.Clone(c.Star[i].Marks)
		c.Star[i].Wins = slices.Clone(c.Star[i].Wins)
	}
	for i := range c.Aliens {
		a := &c.Aliens[i]
		for t := range a.Over {
			a.Over[t] = slices.Clone(a.Over[t])
			a.Marks[t] = slices.Clone(a.Marks[t])
			for s := range a.Marks[t] {
				a.Marks[t][s] = slices.Clone(a.Marks[t][s])
			}
		}
	}
	c.Discard, c.Row = slices.Clip(g.Discard), slices.Clone(g.Row)
	for i := range c.Pool {
		c.Pool[i] = slices.Clone(c.Pool[i])
	}
	c.Shelf, c.Messages = slices.Clone(g.Shelf), slices.Clone(g.Messages)
	c.ExertAt = slices.Clone(g.ExertAt)
	c.GlyphBank, c.Explore = slices.Clone(g.GlyphBank), slices.Clone(g.Explore)
	c.Q = slices.Clone(g.Q)
	c.T.Visited, c.T.Watch, c.T.Signals = slices.Clone(g.T.Visited), slices.Clone(g.T.Watch), slices.Clone(g.T.Signals)
	if g.Rival != nil {
		c.Rival = g.Rival.clone()
	}
	return &c
}
