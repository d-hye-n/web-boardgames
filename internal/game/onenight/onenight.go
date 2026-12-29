package onenight

import (
	"encoding/json"
	"errors"
	"fmt"
	mrand "math/rand"
	"sort"
	"time"

	"webboardgames/internal/game"
)

// Phases.
const (
	PhaseDeal  = "deal"  // everyone looks at their card
	PhaseNight = "night" // dusk (vampire mode) and night role steps
	PhaseDay   = "day"   // discussion
	PhaseVote  = "vote"  // one simultaneous vote
	PhaseDone  = "done"
)

// dealSeconds is how long players get to read their card.
var dealSeconds = 12

// Step floor: a night step never ends sooner than this, whether or not anyone
// holds the role, so step length does not reveal center cards.
var (
	stepFloorMin = 4 * time.Second
	stepFloorMax = 8 * time.Second
)

// Card is one physical card. As is set when a doppelganger, copycat or
// investigator turns the card into another role; whoever holds it at the end
// is that role.
type Card struct {
	Role string
	As   string
}

func (c Card) eff() string {
	if c.As != "" {
		return c.As
	}
	return c.Role
}

// Player is one seat's server-side state.
type Player struct {
	ID       string
	Name     string
	Seat     int
	Dealt    string // role on the card dealt at the start
	Wake     string // role this seat acts as at night (copycat changes it)
	Dop      string // doppelganger: the role copied
	Mark     string // current mark (vampire mode)
	SeenMark string // the mark the player last saw (mark check, pickpocket)
	Artifact string
	Feared   bool // held the fear mark at the mark check: no night actions
	Clues    []Clue

	Ready      bool // deal phase
	VoteReady  bool // day phase: wants to vote now
	ChangedDay bool // day phase: made the discussion longer or shorter, once each
	Vote       int  // seat voted for, -1 none
	Voted      bool
	Dead       bool
	DeathCause string // vote | hunter | love
	Winner     bool
}

// Clue is a private piece of information shown only to its owner.
type Clue struct {
	Text string `json:"text"`
}

// Game is one match of 하룻밤 늑대인간.
type Game struct {
	players []*Player
	n       int
	cards   []Card
	pos     []int // position -> card index: seats 0..n-1, center n..n+2, alpha slot n+3
	hasSlot bool
	opts    Options
	rng     *mrand.Rand
	now     func() time.Time

	phase    string
	vampMode bool
	plan     []Step
	stepIdx  int
	marked   bool // mark check done

	acts      map[int]*actState
	order     []int // actor seats of the current step in seat order
	vampPicks map[int]int

	deadline time.Time // current phase or step deadline
	floor    time.Time // night step: earliest end
	waiting  bool      // night step: everyone done, waiting for the floor
	timerSeq int

	shields     map[int]bool   // seats whose card is shielded
	faceUp      map[int]string // seat -> role shown face up by the revealer
	auraSeen    map[int]bool   // seats that viewed or moved a card (aura seer)
	awakeWolves []int
	awakeVamps  []int
	vampTarget  int
	artPool     []string

	log   []string // public
	beats []Beat   // everything that happened, sent when the game ends

	finished  bool
	winReason string
	epic      bool
	results   []SeatResult
}

// SeatResult is one seat's end-of-game summary.
type SeatResult struct {
	Seat     int    `json:"seat"`
	Dealt    string `json:"dealt"`
	Final    string `json:"final"`
	Team     string `json:"team"`
	Mark     string `json:"mark,omitempty"`
	Artifact string `json:"artifact,omitempty"`
	Vote     int    `json:"vote"`
	Votes    int    `json:"votes"`
	Dead     bool   `json:"dead"`
	Cause    string `json:"cause,omitempty"`
	Winner   bool   `json:"winner"`
	Traitor  bool   `json:"traitor,omitempty"`
}

func init() {
	game.Register(game.Definition{
		ID:               GameID,
		Order:            6,
		Name:             "One Night Werewolf",
		Subtitle:         "하룻밤 늑대인간",
		Description:      "밤 한 번 동안 카드가 몰래 뒤바뀌고, 아침 토론 뒤 단 한 번의 투표로 끝나는 3-12인 늑대인간 게임입니다. 기본판·데이브레이크·뱀파이어·보너스 팩 직업 44종을 카드 단위로 골라 넣을 수 있습니다. (한밤의 늑대인간에서 영감을 받은 비영리 팬메이드, 공식 제품 아님)",
		MinPlayers:       MinPlayers,
		MaxPlayers:       MaxPlayers,
		SupportsBot:      false,
		Duration:         "10-15분",
		Tags:             []string{"늑대인간", "심리전", "카드 교환", "3-12인"},
		DefaultOptions:   defaultOptionsJSON(),
		NormalizeOptions: NormalizeOptions,
		Factory: func(players []game.PlayerInfo, cfg game.Config) (game.Game, error) {
			return New(players, cfg)
		},
	})
}

// New creates a match with crypto-seeded randomness.
func New(players []game.PlayerInfo, cfg game.Config) (*Game, error) {
	return newWithRng(players, cfg, mrand.New(mrand.NewSource(game.NewSeed())), time.Now)
}

func newWithRng(players []game.PlayerInfo, cfg game.Config, rng *mrand.Rand, now func() time.Time) (*Game, error) {
	n := len(players)
	if n < MinPlayers || n > MaxPlayers {
		return nil, fmt.Errorf("하룻밤 늑대인간은 %d~%d명까지 플레이할 수 있습니다", MinPlayers, MaxPlayers)
	}
	opts := parseOptions(cfg.Options)
	deck, err := buildDeck(n, opts, rng)
	if err != nil {
		return nil, err
	}

	g := &Game{
		n:          n,
		opts:       opts,
		rng:        rng,
		now:        now,
		vampMode:   vampireMode(opts.Cards),
		shields:    map[int]bool{},
		faceUp:     map[int]string{},
		auraSeen:   map[int]bool{},
		vampTarget: -1,
		artPool:    artifactPool(opts.Cards),
	}
	for _, r := range deck {
		g.cards = append(g.cards, Card{Role: r})
	}
	if opts.Cards[RoleAlphaWolf] > 0 {
		g.hasSlot = true
		g.cards = append(g.cards, Card{Role: RoleWerewolf})
	}
	g.pos = make([]int, len(g.cards))
	for i := range g.pos {
		g.pos[i] = i
	}
	for i, info := range players {
		r := deck[i]
		mark := ""
		if g.vampMode {
			mark = MarkClarity
		}
		g.players = append(g.players, &Player{
			ID: info.ID, Name: info.Name, Seat: i, Dealt: r, Wake: r, Mark: mark, Vote: -1,
		})
	}
	g.plan = buildPlan(opts.Cards, g.vampMode)

	g.phase = PhaseDeal
	g.deadline = now().Add(time.Duration(dealSeconds) * time.Second)
	for _, p := range g.players {
		m := roleMeta(p.Dealt)
		p.addClue(fmt.Sprintf("🃏 내 카드: %s — %s", roleName(p.Dealt), m.Desc))
	}
	g.addLog("🃏 카드를 나눠 받았습니다. 내 카드를 확인하세요.")
	if g.vampMode {
		g.addLog("🌆 뱀파이어 카드가 있어 황혼 단계·표식·정상결전 규칙이 적용됩니다.")
	}
	return g, nil
}

func (p *Player) addClue(text string) {
	p.Clues = append(p.Clues, Clue{Text: text})
}

func (g *Game) addLog(text string) {
	g.log = append(g.log, text)
	if len(g.log) > 120 {
		g.log = g.log[len(g.log)-120:]
	}
}

// cardAt is the card currently at a position.
func (g *Game) cardAt(pos int) Card { return g.cards[g.pos[pos]] }

func (g *Game) centerPositions() []int {
	out := []int{g.n, g.n + 1, g.n + 2}
	if g.hasSlot {
		out = append(out, g.n+3)
	}
	return out
}

func (g *Game) isCenter(pos int) bool {
	return pos >= g.n && pos < len(g.pos)
}

func (g *Game) posLabel(pos int) string {
	switch {
	case pos >= 0 && pos < g.n:
		return g.players[pos].Name
	case pos == g.n+3:
		return "늑대 자리 카드"
	case pos >= g.n && pos < g.n+3:
		return fmt.Sprintf("가운데 %d번", pos-g.n+1)
	}
	return "?"
}

// cardLabel names the card lying there: "… 카드".
func (g *Game) cardLabel(pos int) string {
	if pos == g.n+3 {
		return g.posLabel(pos)
	}
	return g.posLabel(pos) + " 카드"
}

func (g *Game) swap(a, b int) {
	g.pos[a], g.pos[b] = g.pos[b], g.pos[a]
}

func (g *Game) seatOf(id string) int {
	for _, p := range g.players {
		if p.ID == id {
			return p.Seat
		}
	}
	return -1
}

func (g *Game) left(seat int) int  { return (seat - 1 + g.n) % g.n }
func (g *Game) right(seat int) int { return (seat + 1) % g.n }

func (g *Game) ID() string       { return GameID }
func (g *Game) IsFinished() bool { return g.finished }
func (g *Game) BotAction(string) (game.Action, bool) {
	return game.Action{}, false
}

func (g *Game) CurrentTurnPlayerID() string {
	if ids := g.ActivePlayerIDs(); len(ids) > 0 {
		return ids[0]
	}
	return ""
}

// ActivePlayerIDs: who owes an action now.
func (g *Game) ActivePlayerIDs() []string {
	if g.finished {
		return nil
	}
	var out []string
	switch g.phase {
	case PhaseDeal:
		for _, p := range g.players {
			if !p.Ready {
				out = append(out, p.ID)
			}
		}
	case PhaseNight:
		for _, s := range g.order {
			if a := g.acts[s]; a != nil && !a.done {
				out = append(out, g.players[s].ID)
			}
		}
	case PhaseVote:
		for _, p := range g.players {
			if !p.Voted {
				out = append(out, p.ID)
			}
		}
	}
	return out
}

// PhaseTimerSpec implements game.PhaseTimer.
func (g *Game) PhaseTimerSpec() (string, time.Duration) {
	if g.finished {
		return "", 0
	}
	end := g.deadline
	if g.phase == PhaseNight && g.waiting {
		end = g.floor
	}
	dur := end.Sub(g.now())
	if dur < 10*time.Millisecond {
		dur = 10 * time.Millisecond
	}
	return fmt.Sprintf("%s:%d:%d", g.phase, g.stepIdx, g.timerSeq), dur
}

// OnPhaseTimeout implements game.PhaseTimer.
func (g *Game) OnPhaseTimeout() (game.ActionResult, bool) {
	if g.finished {
		return game.ActionResult{}, false
	}
	switch g.phase {
	case PhaseDeal:
		g.startNight()
	case PhaseNight:
		if !g.waiting {
			g.autoFinishStep()
		}
		g.nextStep()
	case PhaseDay:
		g.startVote()
	case PhaseVote:
		g.resolve()
	default:
		return game.ActionResult{}, false
	}
	return game.ActionResult{Finished: g.finished}, true
}

func (g *Game) setDeadline(d time.Duration) {
	g.deadline = g.now().Add(d)
	g.timerSeq++
}

func (g *Game) startDay() {
	if g.vampMode && !g.marked {
		g.markCheck()
	}
	g.phase = PhaseDay
	g.order, g.acts = nil, nil
	g.waiting = false
	g.setDeadline(time.Duration(g.opts.DayTimer) * time.Second)
	for _, p := range g.players {
		if p.Artifact != "" {
			p.addClue(fmt.Sprintf("🏺 내 카드 위의 유물: %s", artifactNames[p.Artifact]))
		}
	}
	g.addLog("☀️ 아침이 밝았습니다. 토론하세요! (과반이 동의하면 바로 투표)")
}

func (g *Game) startVote() {
	g.phase = PhaseVote
	g.setDeadline(time.Duration(g.opts.VoteTimer) * time.Second)
	g.addLog("🗳️ 투표 시간입니다. 죽일 사람을 한 명 고르세요.")
}

// Standings: winners first.
func (g *Game) Standings() []game.Standing {
	out := make([]game.Standing, len(g.players))
	for i, p := range g.players {
		score := 0
		if p.Winner {
			score = 1
		}
		out[i] = game.Standing{PlayerID: p.ID, Name: p.Name, Score: score}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Score > out[j].Score })
	for i := range out {
		if out[i].Score == 1 {
			out[i].Rank = 1
		} else {
			out[i].Rank = 2
		}
	}
	return out
}

// ApplyAction routes one player action.
func (g *Game) ApplyAction(playerID string, action game.Action) (game.ActionResult, error) {
	if g.finished {
		return game.ActionResult{}, errors.New("게임이 이미 끝났습니다")
	}
	seat := g.seatOf(playerID)
	if seat < 0 {
		return game.ActionResult{}, errors.New("플레이어를 찾을 수 없습니다")
	}
	p := g.players[seat]
	switch action.Type {
	case "ready":
		if g.phase != PhaseDeal {
			return game.ActionResult{}, errors.New("지금은 준비할 단계가 아닙니다")
		}
		p.Ready = true
		for _, o := range g.players {
			if !o.Ready {
				return game.ActionResult{}, nil
			}
		}
		g.startNight()
	case "night":
		var payload struct {
			Choice  string `json:"choice"`
			Targets []int  `json:"targets"`
		}
		if err := json.Unmarshal(action.Payload, &payload); err != nil {
			return game.ActionResult{}, errors.New("잘못된 요청입니다")
		}
		if g.phase != PhaseNight {
			return game.ActionResult{}, errors.New("지금은 밤이 아닙니다")
		}
		a := g.acts[seat]
		if a == nil || a.done {
			return game.ActionResult{}, errors.New("지금은 행동할 차례가 아닙니다")
		}
		if err := g.act(a, payload.Choice, payload.Targets); err != nil {
			return game.ActionResult{}, err
		}
		g.checkStepDone()
	case "vote_ready":
		if g.phase != PhaseDay {
			return game.ActionResult{}, errors.New("지금은 토론 시간이 아닙니다")
		}
		p.VoteReady = !p.VoteReady
		if g.voteReadyCount() > g.n/2 {
			g.startVote()
		}
	case "extend_day", "shorten_day":
		if g.phase != PhaseDay {
			return game.ActionResult{}, errors.New("토론 시간에만 바꿀 수 있습니다")
		}
		if p.ChangedDay {
			return game.ActionResult{}, errors.New("시간은 한 번만 바꿀 수 있습니다")
		}
		// The table hears that the clock changed, never who did it.
		msg := "⏱ 토론 시간이 30초 늘었습니다."
		if action.Type == "shorten_day" {
			spare := g.deadline.Sub(g.now()) - 10*time.Second // that much is always left
			if spare <= 0 {
				return game.ActionResult{}, errors.New("남은 시간이 너무 짧아 줄일 수 없습니다")
			}
			g.deadline = g.deadline.Add(-min(30*time.Second, spare))
			msg = "⏱ 토론 시간이 줄었습니다."
		} else {
			g.deadline = g.deadline.Add(30 * time.Second)
		}
		p.ChangedDay = true
		g.timerSeq++
		return game.ActionResult{Events: []game.Event{{Kind: "info", Text: msg}}}, nil
	case "vote":
		var payload struct {
			Target int `json:"target"`
		}
		if err := json.Unmarshal(action.Payload, &payload); err != nil {
			return game.ActionResult{}, errors.New("잘못된 요청입니다")
		}
		if g.phase != PhaseVote {
			return game.ActionResult{}, errors.New("지금은 투표 시간이 아닙니다")
		}
		if payload.Target < 0 || payload.Target >= g.n || payload.Target == seat {
			return game.ActionResult{}, errors.New("다른 사람 한 명에게 투표하세요")
		}
		p.Vote = payload.Target
		p.Voted = true
		for _, o := range g.players {
			if !o.Voted {
				return game.ActionResult{}, nil
			}
		}
		g.resolve()
	default:
		return game.ActionResult{}, fmt.Errorf("알 수 없는 행동입니다: %s", action.Type)
	}
	return game.ActionResult{Finished: g.finished}, nil
}

func (g *Game) voteReadyCount() int {
	c := 0
	for _, p := range g.players {
		if p.VoteReady {
			c++
		}
	}
	return c
}

func joinNames(names []string) string {
	s := ""
	for i, n := range names {
		if i > 0 {
			s += ", "
		}
		s += n
	}
	return s
}
