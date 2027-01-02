package robots

import (
	"encoding/json"
	"errors"
	"fmt"
	mrand "math/rand"
	"sort"
	"time"

	"webboardgames/internal/game"
)

const (
	GameID     = "robots"
	MinPlayers = 1
	MaxPlayers = 8

	revealSeconds = 12
	verifySeconds = 60 // classic: time to demonstrate a declared line
	maxBid        = 40
)

// Phases.
const (
	PhaseReady  = "ready"  // short countdown before the target is shown (multiplayer)
	PhaseThink  = "think"  // everyone works on their own copy of the board
	PhaseCount  = "count"  // someone submitted (classic: declared): the countdown runs
	PhaseVerify = "verify" // classic: the lowest declaration is demonstrated on the shared board
	PhaseReveal = "reveal" // the round's result is shown
	PhaseDone   = "done"
)

var colorNames = []string{"빨강", "초록", "파랑", "노랑", "흰색"}

// Options are the lobby settings.
type Options struct {
	Rounds     int  `json:"rounds"`     // targets to play
	Countdown  int  `json:"countdown"`  // seconds after the first submission
	ThinkLimit int  `json:"thinkLimit"` // seconds before an unsolved target is dropped, 0 = none
	Diagonals  bool `json:"diagonals"`  // colored deflectors
	White      bool `json:"white"`      // fifth robot with no targets, on by default
	// Classic: players only declare a move count; the lowest declaration is
	// then demonstrated on the shared board, and a failed one is void. Robots
	// move only during that demonstration. Off = everyone solves on their own
	// copy and submits the line (easy).
	Classic bool `json:"classic"`
	// StartDelay: seconds of countdown before each target is shown, so
	// everyone starts looking at the same moment (multiplayer only).
	StartDelay int `json:"startDelay"`
}

func DefaultOptions() Options {
	return Options{Rounds: 8, Countdown: 60, ThinkLimit: 300, White: true, StartDelay: 5}
}

func defaultOptionsJSON() json.RawMessage {
	b, _ := json.Marshal(DefaultOptions())
	return b
}

// NormalizeOptions parses and clamps incoming room options.
func NormalizeOptions(raw json.RawMessage) (json.RawMessage, error) {
	opts := DefaultOptions()
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &opts); err != nil {
			return nil, fmt.Errorf("잘못된 게임 설정입니다")
		}
	}
	opts.Rounds = pickAllowed(opts.Rounds, []int{5, 8, 12, 17}, 8)
	opts.Countdown = pickAllowed(opts.Countdown, []int{30, 60, 90, 120}, 60)
	opts.ThinkLimit = pickAllowed(opts.ThinkLimit, []int{0, 180, 300, 600}, 300)
	opts.StartDelay = pickAllowed(opts.StartDelay, []int{0, 3, 5, 10}, 5)
	b, _ := json.Marshal(opts)
	return b, nil
}

func parseOptions(raw json.RawMessage) Options {
	norm, err := NormalizeOptions(raw)
	if err != nil {
		return DefaultOptions()
	}
	var opts Options
	_ = json.Unmarshal(norm, &opts)
	return opts
}

func pickAllowed(v int, allowed []int, fallback int) int {
	for _, a := range allowed {
		if v == a {
			return v
		}
	}
	return fallback
}

// Player is one seat with its private copy of the board for this round.
type Player struct {
	ID    string
	Name  string
	Seat  int
	Chips []int // target indices won
	Score int   // solo points

	Moves     []Move
	Pos       []int
	LastPath  []int
	LastRobot int
	Best      int // moves of the best submission (classic: lowest declaration) this round, 0 = none
	BestMoves []Move
	BestSeq   int
	Ready     bool
}

// Reveal is the public result of a round.
type Reveal struct {
	Target   int     `json:"target"`
	Winner   int     `json:"winner"` // seat, -1 = nobody
	Count    int     `json:"count"`
	Moves    []Move  `json:"moves,omitempty"`
	Paths    [][]int `json:"paths,omitempty"` // cells passed by each move, for the replay
	Start    []int   `json:"start"`
	Par      int     `json:"par,omitempty"`      // shortest from the round start, 0 = not found
	ParMoves []Move  `json:"parMoves,omitempty"` // a shortest solution, shown in the reveal
	ParPaths [][]int `json:"parPaths,omitempty"`
	Points   int     `json:"points,omitempty"` // solo
	GaveUp   bool    `json:"gaveUp,omitempty"`
	Void     bool    `json:"void,omitempty"`
}

type Game struct {
	players []*Player
	opts    Options
	rng     *mrand.Rand
	now     func() time.Time
	solo    bool

	board    *Board
	robots   []int // public positions at the start of the round
	deck     []int // remaining target indices
	round    int
	total    int
	cur      int // current target index
	par      []Move
	phase    string
	deadline time.Time
	seq      int
	reveal   *Reveal
	reveals  []*Reveal // every round so far, for the review after the game
	log      []string
	finished bool

	// Classic demonstration: declarers in order (lowest count, earliest
	// first), the one at verifyIdx moving the shared copy.
	verifyQ     []int
	verifyIdx   int
	vPos        []int
	vMoves      []Move
	vLastPath   []int
	vLastRobot  int
	verifiedWin *Player
}

func init() {
	game.Register(game.Definition{
		ID:               GameID,
		Order:            7,
		Name:             "Sliding Robots",
		Subtitle:         "미끄럼 로봇",
		Description:      "벽에 부딪힐 때까지 미끄러지는 로봇을 움직여 목표 칸에 가장 적은 수로 보내는 퍼즐 레이스입니다. 각자 자기 판에서 직접 풀어 보고 제출하며, 혼자 하면 최단 수와 비교해 점수를 받습니다. 판은 매번 새로 만들어집니다. (리코셰 로봇에서 영감을 받은 비영리 팬메이드, 공식 제품 아님)",
		MinPlayers:       MinPlayers,
		MaxPlayers:       MaxPlayers,
		SupportsBot:      false,
		Duration:         "15-30분",
		Tags:             []string{"퍼즐", "동시 진행", "1인 가능", "1-8인"},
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
	if len(players) < MinPlayers || len(players) > MaxPlayers {
		return nil, fmt.Errorf("미끄럼 로봇은 %d~%d명까지 플레이할 수 있습니다", MinPlayers, MaxPlayers)
	}
	opts := parseOptions(cfg.Options)
	n := 4
	if opts.White {
		n = 5
	}
	g := &Game{opts: opts, rng: rng, now: now, solo: len(players) == 1}
	g.board = generate(rng, n, opts.Diagonals)
	g.robots = placeRobots(rng, g.board, n)
	g.deck = rng.Perm(len(g.board.Targets))
	g.total = opts.Rounds
	if g.total > len(g.deck) {
		g.total = len(g.deck)
	}
	for i, info := range players {
		g.players = append(g.players, &Player{ID: info.ID, Name: info.Name, Seat: i})
	}
	if g.solo {
		g.addLog("🤖 혼자 하기: 제출하면 최단 수와 비교해 점수를 받습니다.")
	}
	g.nextRound()
	return g, nil
}

func (g *Game) addLog(s string) {
	g.log = append(g.log, s)
	if len(g.log) > 100 {
		g.log = g.log[len(g.log)-100:]
	}
}

func (g *Game) target() Target { return g.board.Targets[g.cur] }

// reached reports whether the target is satisfied by these robot positions.
func (g *Game) reached(pos []int) bool {
	t := g.target()
	for r, p := range pos {
		if p == t.Cell && (t.Color == AnyColor || t.Color == r) {
			return true
		}
	}
	return false
}

func targetLabel(t Target) string {
	shapes := []string{"●", "▲", "■", "★", "🌈"}
	if t.Color == AnyColor {
		return "🌈 아무 로봇"
	}
	return fmt.Sprintf("%s %s", colorNames[t.Color], shapes[t.Symbol])
}

// minPar: a round whose target can be reached in fewer slides than this is
// not dealt (1–2 move rounds are over before anyone has looked).
const minPar = 3

// reshuffleTries bounds how often the robots are re-placed when every target
// left in the deck is too easy from where they stand.
const reshuffleTries = 30

// nextRound draws the next target. A target that is already reached or
// solvable in under minPar slides goes to the back of the deck (the robots
// will have moved by the time it comes up again); solo, one with no solution
// within the solver budget is dropped. If every target left is too easy, the
// robots are re-placed; after reshuffleTries an easy one is played anyway.
func (g *Game) nextRound() {
	g.reveal = nil
	if g.round >= g.total {
		g.finish()
		return
	}
	for try := 0; len(g.deck) > 0 && try <= 2*reshuffleTries; try++ {
		if try > 0 {
			g.robots = placeRobots(g.rng, g.board, len(g.robots))
		}
		allowEasy := try > reshuffleTries
		if g.drawTarget(allowEasy) {
			g.startRound()
			return
		}
	}
	g.finish()
}

// drawTarget makes one pass over the deck and sets g.cur (and the solo par)
// to the first playable target, removing it from the deck.
func (g *Game) drawTarget(allowEasy bool) bool {
	for n := len(g.deck); n > 0 && len(g.deck) > 0; n-- {
		c := g.deck[0]
		g.deck = g.deck[1:]
		g.cur = c
		if g.reached(g.robots) || (!allowEasy && solvableWithin(g.board, g.robots, g.target(), minPar-1)) {
			g.deck = append(g.deck, c)
			continue
		}
		if g.solo {
			g.par = solve(g.board, g.robots, g.target())
			if g.par == nil {
				continue
			}
		}
		return true
	}
	return false
}

// startRound opens the drawn target for everyone.
// With a start delay (multiplayer) the target stays hidden for a short
// countdown first.
func (g *Game) startRound() {
	g.round++
	g.verifyQ, g.verifyIdx, g.verifiedWin = nil, 0, nil
	g.vPos, g.vMoves, g.vLastPath, g.vLastRobot = nil, nil, nil, -1
	for _, p := range g.players {
		p.Moves, p.LastPath, p.BestMoves = nil, nil, nil
		p.Pos = append([]int(nil), g.robots...)
		p.Best, p.BestSeq, p.LastRobot = 0, 0, -1
		p.Ready = false
	}
	if !g.solo && g.opts.StartDelay > 0 {
		g.phase = PhaseReady
		g.deadline = g.now().Add(time.Duration(g.opts.StartDelay) * time.Second)
		return
	}
	g.beginThink()
}

// beginThink shows the target and starts the clock.
func (g *Game) beginThink() {
	g.phase = PhaseThink
	g.deadline = time.Time{}
	if !g.solo && g.opts.ThinkLimit > 0 {
		g.deadline = g.now().Add(time.Duration(g.opts.ThinkLimit) * time.Second)
	}
	g.addLog(fmt.Sprintf("🎯 %d라운드: %s", g.round, targetLabel(g.target())))
}

func (g *Game) finish() {
	g.phase = PhaseDone
	g.finished = true
	g.deadline = time.Time{}
	st := g.Standings()
	if len(st) > 0 {
		if g.solo {
			g.addLog(fmt.Sprintf("🏁 끝! 총 %d점", st[0].Score))
		} else if tie := game.TieText(st); tie != "" {
			g.addLog(fmt.Sprintf("🏁 끝! %s (칩 %d개)", tie, st[0].Score))
		} else {
			g.addLog(fmt.Sprintf("🏁 끝! %s님이 칩 %d개로 1등", st[0].Name, st[0].Score))
		}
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

type movePayload struct {
	Robot int `json:"robot"`
	Dir   int `json:"dir"`
}

type bidPayload struct {
	Count int `json:"count"`
}

func (g *Game) ApplyAction(playerID string, a game.Action) (game.ActionResult, error) {
	if g.finished {
		return game.ActionResult{}, errors.New("게임이 끝났습니다")
	}
	s := g.seatOf(playerID)
	if s < 0 {
		return game.ActionResult{}, errors.New("참가자가 아닙니다")
	}
	p := g.players[s]
	solving := g.phase == PhaseThink || g.phase == PhaseCount
	switch a.Type {
	case "move":
		if g.phase == PhaseVerify {
			var m movePayload
			if err := json.Unmarshal(a.Payload, &m); err != nil || m.Robot < 0 || m.Robot >= len(g.vPos) || m.Dir < 0 || m.Dir > 3 {
				return game.ActionResult{}, errors.New("잘못된 이동입니다")
			}
			return g.verifyMove(s, Move{Robot: m.Robot, Dir: m.Dir})
		}
		if g.opts.Classic {
			return game.ActionResult{}, errors.New("클래식 모드에서는 검증할 때만 로봇을 움직일 수 있습니다")
		}
		if !solving {
			return game.ActionResult{}, errors.New("지금은 움직일 수 없습니다")
		}
		var m movePayload
		if err := json.Unmarshal(a.Payload, &m); err != nil || m.Robot < 0 || m.Robot >= len(p.Pos) || m.Dir < 0 || m.Dir > 3 {
			return game.ActionResult{}, errors.New("잘못된 이동입니다")
		}
		if len(p.Moves) >= 60 {
			return game.ActionResult{}, errors.New("너무 많이 움직였습니다. 되돌리거나 처음부터 다시 해 보세요")
		}
		path, ok := g.apply(p.Pos, Move{Robot: m.Robot, Dir: m.Dir})
		if !ok {
			return game.ActionResult{}, errors.New("그 방향으로는 움직일 수 없습니다")
		}
		p.Moves = append(p.Moves, Move{Robot: m.Robot, Dir: m.Dir})
		p.LastPath, p.LastRobot = path, m.Robot
		return game.ActionResult{}, nil
	case "bid":
		if !g.opts.Classic || !solving {
			return game.ActionResult{}, errors.New("지금은 선언할 수 없습니다")
		}
		var b bidPayload
		if err := json.Unmarshal(a.Payload, &b); err != nil || b.Count < 1 || b.Count > maxBid {
			return game.ActionResult{}, fmt.Errorf("1~%d수 사이로 선언하세요", maxBid)
		}
		return g.bid(p, b.Count)
	case "undo", "reset":
		if g.opts.Classic {
			return game.ActionResult{}, errors.New("클래식 모드에서는 되돌리기가 없습니다")
		}
		if !solving {
			return game.ActionResult{}, errors.New("지금은 되돌릴 수 없습니다")
		}
		keep := 0
		if a.Type == "undo" && len(p.Moves) > 0 {
			keep = len(p.Moves) - 1
		}
		p.Moves = p.Moves[:keep]
		p.Pos = g.replay(p.Moves)
		p.LastPath, p.LastRobot = nil, -1
		return game.ActionResult{}, nil
	case "submit":
		if g.opts.Classic || !solving {
			return game.ActionResult{}, errors.New("지금은 제출할 수 없습니다")
		}
		return g.submit(p)
	case "ready":
		return g.ready(p)
	}
	return game.ActionResult{}, errors.New("알 수 없는 행동입니다")
}

// apply slides one robot on pos in place and returns the cells it passed.
func (g *Game) apply(pos []int, m Move) ([]int, bool) {
	from := pos[m.Robot]
	occupied := func(c int) bool {
		for r, p := range pos {
			if r != m.Robot && p == c {
				return true
			}
		}
		return false
	}
	var path []int
	to := g.board.stop(from, m.Robot, m.Dir, occupied, &path)
	if to < 0 {
		return nil, false
	}
	pos[m.Robot] = to
	return path, true
}

// paths returns the cells each move passes, played from the round start.
func (g *Game) paths(moves []Move) [][]int {
	pos := append([]int(nil), g.robots...)
	out := make([][]int, 0, len(moves))
	for _, m := range moves {
		p, _ := g.apply(pos, m)
		out = append(out, p)
	}
	return out
}

func (g *Game) replay(moves []Move) []int {
	pos := append([]int(nil), g.robots...)
	for _, m := range moves {
		g.apply(pos, m)
	}
	return pos
}

func (g *Game) submit(p *Player) (game.ActionResult, error) {
	if !g.reached(p.Pos) {
		return game.ActionResult{}, errors.New("아직 목표에 도착하지 않았습니다")
	}
	n := len(p.Moves)
	if p.Best > 0 && n >= p.Best {
		return game.ActionResult{}, fmt.Errorf("이미 %d수로 제출했습니다. 더 적은 수로만 다시 낼 수 있습니다", p.Best)
	}
	g.seq++
	p.Best, p.BestSeq = n, g.seq
	p.BestMoves = append([]Move(nil), p.Moves...)
	if g.solo {
		g.resolve(false)
		return game.ActionResult{Events: []game.Event{{Kind: "info", PlayerID: p.ID, Text: fmt.Sprintf("%d수로 도착!", n)}}}, nil
	}
	g.addLog(fmt.Sprintf("✋ %s님 %d수 제출", p.Name, n))
	ev := game.Event{Kind: "info", PlayerID: p.ID, Text: fmt.Sprintf("%s님 %d수!", p.Name, n), Highlight: true}
	if g.phase == PhaseThink {
		g.phase = PhaseCount
		g.deadline = g.now().Add(time.Duration(g.opts.Countdown) * time.Second)
		for _, q := range g.players {
			q.Ready = false
		}
		g.addLog(fmt.Sprintf("⏳ %d초 안에 더 짧은 길을 찾아 내세요", g.opts.Countdown))
	}
	return game.ActionResult{Events: []game.Event{ev}}, nil
}

// ready: think = give up (all → round dropped; solo → show the answer),
// count = stop waiting (all → result now; classic: demonstration),
// verify = the demonstrator gives up, reveal = next round.
func (g *Game) ready(p *Player) (game.ActionResult, error) {
	if g.phase == PhaseVerify {
		if p.Seat != g.verifier() {
			return game.ActionResult{}, errors.New("지금은 다른 사람이 검증 중입니다")
		}
		g.failVerify("포기")
		return game.ActionResult{Finished: g.finished}, nil
	}
	switch g.phase {
	case PhaseThink, PhaseCount, PhaseReveal:
	default:
		return game.ActionResult{}, errors.New("지금은 할 수 없습니다")
	}
	if g.solo && g.phase == PhaseThink {
		g.resolve(true)
		return game.ActionResult{}, nil
	}
	p.Ready = !p.Ready
	for _, q := range g.players {
		if !q.Ready {
			return game.ActionResult{}, nil
		}
	}
	switch g.phase {
	case PhaseThink:
		g.resolve(true)
	case PhaseCount:
		g.endCount()
	case PhaseReveal:
		g.nextRound()
	}
	return game.ActionResult{Finished: g.finished}, nil
}

// endCount closes the countdown: classic goes to the demonstrations.
func (g *Game) endCount() {
	if g.opts.Classic {
		g.startVerify()
		return
	}
	g.resolve(false)
}

// bid records a declaration (classic). The first one starts the countdown;
// solo goes straight to the demonstration.
func (g *Game) bid(p *Player, n int) (game.ActionResult, error) {
	if p.Best > 0 && n >= p.Best {
		return game.ActionResult{}, fmt.Errorf("이미 %d수로 선언했습니다. 더 적은 수로만 다시 선언할 수 있습니다", p.Best)
	}
	g.seq++
	p.Best, p.BestSeq = n, g.seq
	if g.solo {
		g.startVerify()
		return game.ActionResult{}, nil
	}
	g.addLog(fmt.Sprintf("📣 %s님 %d수 선언", p.Name, n))
	ev := game.Event{Kind: "info", PlayerID: p.ID, Text: fmt.Sprintf("%s님 %d수 선언!", p.Name, n), Highlight: true}
	if g.phase == PhaseThink {
		g.phase = PhaseCount
		g.deadline = g.now().Add(time.Duration(g.opts.Countdown) * time.Second)
		for _, q := range g.players {
			q.Ready = false
		}
		g.addLog(fmt.Sprintf("⏳ %d초 안에 더 적은 수를 선언할 수 있습니다", g.opts.Countdown))
	}
	return game.ActionResult{Events: []game.Event{ev}}, nil
}

// verifier is the seat demonstrating now, -1 outside the demonstration.
func (g *Game) verifier() int {
	if g.phase != PhaseVerify || g.verifyIdx >= len(g.verifyQ) {
		return -1
	}
	return g.verifyQ[g.verifyIdx]
}

// startVerify lines up the declarers, lowest count first (earliest on a tie).
func (g *Game) startVerify() {
	g.verifyQ, g.verifyIdx = nil, 0
	for _, p := range g.players {
		if p.Best > 0 {
			g.verifyQ = append(g.verifyQ, p.Seat)
		}
	}
	sort.SliceStable(g.verifyQ, func(i, j int) bool {
		a, b := g.players[g.verifyQ[i]], g.players[g.verifyQ[j]]
		return a.Best < b.Best || (a.Best == b.Best && a.BestSeq < b.BestSeq)
	})
	if len(g.verifyQ) == 0 {
		g.resolve(true)
		return
	}
	g.beginVerifier()
}

func (g *Game) beginVerifier() {
	p := g.players[g.verifyQ[g.verifyIdx]]
	g.phase = PhaseVerify
	g.vPos = append([]int(nil), g.robots...)
	g.vMoves, g.vLastPath, g.vLastRobot = nil, nil, -1
	g.deadline = time.Time{}
	if !g.solo {
		g.deadline = g.now().Add(verifySeconds * time.Second)
	}
	for _, q := range g.players {
		q.Ready = false
	}
	g.addLog(fmt.Sprintf("🧪 %s님 %d수 검증 시작", p.Name, p.Best))
}

// verifyMove plays one slide of the demonstration on the shared board: the
// target reached within the declared count wins; using up the count without
// reaching it fails. No undo.
func (g *Game) verifyMove(seat int, m Move) (game.ActionResult, error) {
	if seat != g.verifier() {
		return game.ActionResult{}, errors.New("지금은 다른 사람이 검증 중입니다")
	}
	p := g.players[seat]
	path, ok := g.apply(g.vPos, m)
	if !ok {
		return game.ActionResult{}, errors.New("그 방향으로는 움직일 수 없습니다")
	}
	g.vMoves = append(g.vMoves, m)
	g.vLastPath, g.vLastRobot = path, m.Robot
	if g.reached(g.vPos) {
		n := len(g.vMoves)
		p.Best, p.BestMoves = n, append([]Move(nil), g.vMoves...)
		g.verifiedWin = p
		g.resolve(false)
		return game.ActionResult{Finished: g.finished}, nil
	}
	if len(g.vMoves) >= p.Best {
		g.failVerify(fmt.Sprintf("%d수 안에 도착하지 못함", p.Best))
	}
	return game.ActionResult{Finished: g.finished}, nil
}

// failVerify voids the current declaration and hands the board, back at the
// round start, to the next declarer; with none left the round is void.
func (g *Game) failVerify(why string) {
	p := g.players[g.verifier()]
	g.addLog(fmt.Sprintf("❌ %s님 %d수 검증 실패 (%s)", p.Name, p.Best, why))
	p.Best = 0
	g.verifyIdx++
	if g.verifyIdx < len(g.verifyQ) {
		g.beginVerifier()
		return
	}
	g.resolve(g.solo)
}

// resolve ends the round: the fewest moves win (earliest on a tie). The
// winning line moves the robots for the next round.
func (g *Game) resolve(gaveUp bool) {
	rv := &Reveal{Target: g.cur, Winner: -1, Start: append([]int(nil), g.robots...)}
	if g.solo {
		p := g.players[0]
		rv.Par, rv.ParMoves, rv.ParPaths = len(g.par), g.par, g.paths(g.par)
		if gaveUp || p.Best == 0 {
			rv.GaveUp = true
			g.robots = g.replay(g.par)
			if g.opts.Classic {
				g.addLog(fmt.Sprintf("📖 최단 %d수 풀이를 보여 드립니다", len(g.par)))
			} else {
				g.addLog(fmt.Sprintf("🏳️ 포기 — 최단 %d수 풀이를 보여 드립니다", len(g.par)))
			}
		} else {
			rv.Winner, rv.Count, rv.Moves, rv.Paths = 0, p.Best, p.BestMoves, g.paths(p.BestMoves)
			switch d := p.Best - len(g.par); {
			case d <= 0:
				rv.Points = 3
			case d == 1:
				rv.Points = 2
			default:
				rv.Points = 1
			}
			p.Score += rv.Points
			p.Chips = append(p.Chips, g.cur)
			g.robots = g.replay(p.BestMoves)
			g.addLog(fmt.Sprintf("✅ %d수 (최단 %d수) +%d점", p.Best, len(g.par), rv.Points))
		}
	} else {
		var win *Player
		if g.opts.Classic {
			win = g.verifiedWin // only a demonstrated line counts
		} else {
			for _, p := range g.players {
				if p.Best > 0 && (win == nil || p.Best < win.Best || (p.Best == win.Best && p.BestSeq < win.BestSeq)) {
					win = p
				}
			}
		}
		// The shortest line, shown with the result; the budget keeps it light.
		// Paths are taken from the round start, before the robots move.
		if par := solve(g.board, g.robots, g.target()); len(par) > 0 {
			rv.Par, rv.ParMoves, rv.ParPaths = len(par), par, g.paths(par)
		}
		if win == nil {
			rv.Void = true
			g.addLog("🌫️ 아무도 풀지 못해 이 목표는 넘어갑니다" + parNote(rv.Par))
		} else {
			rv.Winner, rv.Count, rv.Moves, rv.Paths = win.Seat, win.Best, win.BestMoves, g.paths(win.BestMoves)
			win.Chips = append(win.Chips, g.cur)
			g.robots = g.replay(win.BestMoves)
			g.addLog(fmt.Sprintf("🏆 %s님 %d수로 %s 칩 획득", win.Name, win.Best, targetLabel(g.target())) + parNote(rv.Par))
		}
	}
	g.reveal = rv
	g.reveals = append(g.reveals, rv)
	g.phase = PhaseReveal
	g.deadline = time.Time{}
	if !g.solo {
		g.deadline = g.now().Add(revealSeconds * time.Second)
	}
	for _, p := range g.players {
		p.Ready = false
	}
}

func (g *Game) ID() string       { return GameID }
func (g *Game) IsFinished() bool { return g.finished }

func (g *Game) BotAction(string) (game.Action, bool) { return game.Action{}, false }

func (g *Game) CurrentTurnPlayerID() string { return "" }

// ActivePlayerIDs: everyone still working (or not yet ready to move on).
func (g *Game) ActivePlayerIDs() []string {
	if g.finished {
		return nil
	}
	if v := g.verifier(); v >= 0 {
		return []string{g.players[v].ID}
	}
	if g.phase == PhaseReady {
		return nil
	}
	var out []string
	for _, p := range g.players {
		if !p.Ready {
			out = append(out, p.ID)
		}
	}
	return out
}

func (g *Game) PhaseTimerSpec() (string, time.Duration) {
	if g.finished || g.deadline.IsZero() {
		return "", 0
	}
	left := g.deadline.Sub(g.now())
	if left < time.Millisecond {
		left = time.Millisecond
	}
	return fmt.Sprintf("%s:%d:%d", g.phase, g.round, g.verifyIdx), left
}

// TimeoutAction implements game.TimeoutHandler. Without a think limit no clock
// runs, so someone who is gone gives the target up; or the others never could.
func (g *Game) TimeoutAction(playerID string) (game.Action, bool) {
	s := g.seatOf(playerID)
	if g.solo || g.phase != PhaseThink || !g.deadline.IsZero() || s < 0 || g.players[s].Ready {
		return game.Action{}, false
	}
	return game.Action{Type: "ready"}, true
}

func (g *Game) OnPhaseTimeout() (game.ActionResult, bool) {
	if g.finished {
		return game.ActionResult{}, false
	}
	switch g.phase {
	case PhaseReady:
		g.beginThink()
	case PhaseThink:
		g.resolve(true)
	case PhaseCount:
		g.endCount()
	case PhaseVerify:
		g.failVerify("시간 초과")
	case PhaseReveal:
		g.nextRound()
	default:
		return game.ActionResult{}, false
	}
	return game.ActionResult{Finished: g.finished}, true
}

// Standings rank by chips (solo: points); ties share a rank.
func (g *Game) Standings() []game.Standing {
	out := make([]game.Standing, 0, len(g.players))
	for _, p := range g.players {
		score := len(p.Chips)
		if g.solo {
			score = p.Score
		}
		out = append(out, game.Standing{PlayerID: p.ID, Name: p.Name, Score: score})
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Score > out[j].Score })
	for i := range out {
		out[i].Rank = i + 1
		if i > 0 && out[i].Score == out[i-1].Score {
			out[i].Rank = out[i-1].Rank
		}
	}
	return out
}

func parNote(par int) string {
	if par == 0 {
		return ""
	}
	return fmt.Sprintf(" (최단 %d수)", par)
}
