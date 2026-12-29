package tabula

import (
	"encoding/json"
	"errors"
	"fmt"
	mrand "math/rand"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"webboardgames/internal/game"
)

// Phases.
const (
	PhaseNight    = "night"
	PhaseWitch    = "witch"
	PhaseHunter   = "hunter"
	PhaseDay      = "day"
	PhaseNominate = "nominate"
	PhaseDefense  = "defense"
	PhaseVote     = "vote"
	PhaseDone     = "done"
)

// Player holds one seat's full server-side state.
type Player struct {
	ID            string
	Name          string
	Seat          int
	Role          string
	InitialRole   string
	Alive         bool
	DeathDay      int
	DeathCause    string // "wolf" | "lynch" | "seer" | "witch" | "hunter" | "lover" | "twofaced" | "portrait" | "skull"
	ElderShield   bool
	WitchHealLeft bool
	WitchPoisLeft bool
	HunterFired   bool
	LastGuard     int // seat index guarded on previous night, -1 if none
	Lover         int // seat index of linked lover, -1 if none
	Clues         []Clue

	Revealed    bool   // role shown to everyone (notary/portrait/avenger/dead-alive)
	Will        string // notary games: current will, editable while alive
	SealedWill  string // will as it stood at death
	WillSealed  bool
	Trigger     bool // portrait/avenger: use the death power when it comes
	PowerUsed   bool // necro/twofaced/portrait one-shot powers
	DevilMarked bool // devil was targeted by the pack at least once
}

// maxWillRunes caps a will's length.
const maxWillRunes = 200

// Clue is a private night result shown only to its owner (and after game end).
type Clue struct {
	Day  int    `json:"day"`
	Text string `json:"text"`
}

// PublicLogEntry is visible to everyone (and spectators).
type PublicLogEntry struct {
	Day  int    `json:"day"`
	Text string `json:"text"`
}

// Game implements 늑대인간 마을 (Lupus in Tabula-inspired social deduction).
type Game struct {
	players   []*Player
	opts      Options
	rng       *mrand.Rand
	phase     string
	day       int // starts at 1 (Night 1 -> Day 1 -> Night 2 -> ...)
	phaseSeq  int // increments on every phase transition for PhaseTimerSpec
	finished  bool
	winTeam   string
	winReason string
	winners   map[int]bool

	// Night actions (reset each night).
	wolfVotes    map[int]int // wolfSeat -> targetSeat
	seerTargets  map[int]int // seerSeat -> targetSeat (mytho may become a 2nd seer)
	guardTarget  int         // -1 if none
	owlTarget    int         // -1 if none
	shamanTarget int         // -1 if none
	cupidPair    [2]int      // [-1, -1] if not picked yet
	mythoTarget  int         // -1 if none
	witchHealed  bool
	witchPoison  int // -1 if none
	witchDone    bool
	wolfVictim   int // computed entering witch/resolution phase
	darkTarget   int // dark seer's pick, -1 if none
	santaTarget  int // Santa card holder's pick, -1 if none
	portraitPick int // first-night portrait placement, -1 if none
	skullPick    int // skull placement (night 1) or pass, -1 if none
	necroChosen  bool
	necroUse     bool
	twoChosen    bool
	twoTarget    int // -1 = passed / none

	// Public tokens on the table (seat or -1).
	santaHolder    int
	portraitHolder int
	skullHolder    int
	notaryDone     bool // notary died: wills are no longer collected

	// Day / voting state.
	lastLynched     int // seat index of previous day's executed player, -1 if none
	owlMarked       int // seat forced into next day's runoff, -1 if none
	skipReady       map[int]bool
	changedDay      map[int]bool // who made today's discussion longer or shorter
	dayEnds         time.Time
	nominations     map[int]int // voterSeat -> targetSeat
	candidates      []int       // runoff candidate seats
	votes           map[int]int // voterSeat -> targetSeat (-1 = abstain)
	pendingHunters  []int       // seats waiting to take a revenge shot
	hunterAfterNext string      // phase to enter once pendingHunters empties

	// History.
	publicLog []PublicLogEntry
	review    []ReviewEntry // secret actions and votes, shown once the game is over
	// pendingLogs holds death-cascade lines until the death headline is logged.
	pendingLogs []string
}

// witchPhaseSeconds is the fixed dawn (witch) phase length.
var witchPhaseSeconds = 20

func init() {
	game.Register(game.Definition{
		ID:               GameID,
		Order:            5,
		Name:             "Werewolf Village",
		Subtitle:         "늑대인간 마을",
		Description:      "밤에는 늑대와 능력자들이 움직이고, 낮에는 토론과 투표로 정체를 추리하는 5-16인 마피아·늑대인간 게임입니다. 시작 전 29개 직업과 산타 카드를 자유롭게 켜고 끌 수 있습니다. (타뷸라의 늑대에서 영감을 받은 비영리 팬메이드, 공식 제품 아님)",
		MinPlayers:       MinPlayers,
		MaxPlayers:       MaxPlayers,
		SupportsBot:      false,
		Duration:         "15-30분",
		Tags:             []string{"마피아", "심리전", "토론", "5-16인"},
		DefaultOptions:   defaultOptionsJSON(),
		NormalizeOptions: NormalizeOptions,
		Factory: func(players []game.PlayerInfo, cfg game.Config) (game.Game, error) {
			return New(players, cfg)
		},
	})
}

// New creates a new Tabula match using crypto-seeded randomness.
func New(players []game.PlayerInfo, cfg game.Config) (*Game, error) {
	return newWithRng(players, cfg, mrand.New(mrand.NewSource(game.NewSeed())))
}

func newWithRng(players []game.PlayerInfo, cfg game.Config, rng *mrand.Rand) (*Game, error) {
	if len(players) < MinPlayers || len(players) > MaxPlayers {
		return nil, fmt.Errorf("늑대인간 마을은 %d~%d명까지 플레이할 수 있습니다", MinPlayers, MaxPlayers)
	}
	opts := parseOptions(cfg.Options)
	deck, err := buildDeck(len(players), opts, rng)
	if err != nil {
		return nil, err
	}
	rng.Shuffle(len(deck), func(i, j int) { deck[i], deck[j] = deck[j], deck[i] })

	ps := make([]*Player, len(players))
	for i, info := range players {
		r := deck[i]
		ps[i] = &Player{
			ID:            info.ID,
			Name:          info.Name,
			Seat:          i,
			Role:          r,
			InitialRole:   r,
			Alive:         true,
			ElderShield:   r == RoleElder,
			WitchHealLeft: r == RoleWitch,
			WitchPoisLeft: r == RoleWitch,
			LastGuard:     -1,
			Lover:         -1,
			Trigger:       true,
		}
	}

	g := &Game{
		players:      ps,
		opts:         opts,
		rng:          rng,
		day:          1,
		phase:        PhaseNight,
		phaseSeq:     1,
		lastLynched:  -1,
		owlMarked:    -1,
		wolfVictim:   -1,
		cupidPair:    [2]int{-1, -1},
		winners:      map[int]bool{},
		skipReady:    map[int]bool{},
		changedDay:   map[int]bool{},
		nominations:  map[int]int{},
		votes:        map[int]int{},
		wolfVotes:    map[int]int{},
		seerTargets:  map[int]int{},
		guardTarget:  -1,
		owlTarget:    -1,
		shamanTarget: -1,
		mythoTarget:  -1,
		witchPoison:  -1,
		darkTarget:   -1,
		santaTarget:  -1,
		portraitPick: -1,
		skullPick:    -1,
		twoTarget:    -1,

		santaHolder:    -1,
		portraitHolder: -1,
		skullHolder:    -1,
	}
	if opts.Santa {
		g.santaHolder = rng.Intn(len(ps))
	}
	g.seedInitialClues()
	if opts.FirstNightAttack {
		g.addPublicLog("🌕 첫째 날 밤이 시작되었습니다. 오늘 밤부터 늑대가 습격합니다.")
	} else {
		g.addPublicLog("🌕 첫째 날 밤이 시작되었습니다. 늑대는 서로의 얼굴을 확인합니다. (습격 없음)")
	}
	if g.santaHolder >= 0 {
		g.addPublicLog(fmt.Sprintf("🎅 산타 카드는 %s님이 먼저 갖습니다.", ps[g.santaHolder].Name))
	}
	if opts.possible(RoleNotary) {
		if g.inDeck(RoleNotary) && !g.rolesDrawn() {
			g.addPublicLog("📜 이번 판에는 공증인이 있습니다. 유언장을 미리 써 두세요.")
		} else {
			g.addPublicLog("📜 이번 판에는 공증인이 있을 수 있습니다. 유언장을 미리 써 두세요.")
		}
	}
	return g, nil
}

func (g *Game) seedInitialClues() {
	var wolves []string
	var masons []string
	for _, p := range g.players {
		if isWolfTeam(p.Role) {
			wolves = append(wolves, p.Name)
		}
		if p.Role == RoleMason {
			masons = append(masons, p.Name)
		}
	}
	if len(wolves) > 1 {
		for _, p := range g.players {
			if isWolfTeam(p.Role) {
				var mates []string
				for _, o := range g.players {
					if o.Seat != p.Seat && isWolfTeam(o.Role) {
						mates = append(mates, o.Name)
					}
				}
				p.addClue(1, fmt.Sprintf("🐺 동료 늑대: %s", joinNames(mates)))
			}
		}
	}
	for _, p := range g.players {
		if p.Role == RoleWerecow && len(wolves) > 0 {
			p.addClue(1, fmt.Sprintf("🐄 늑대 무리: %s (늑대는 당신을 모릅니다)", joinNames(wolves)))
		}
	}
	if len(masons) >= 2 {
		for _, p := range g.players {
			if p.Role == RoleMason {
				var mates []string
				for _, o := range g.players {
					if o.Seat != p.Seat && o.Role == RoleMason {
						mates = append(mates, o.Name)
					}
				}
				p.addClue(1, fmt.Sprintf("🤝 동료 프리메이슨: %s", joinNames(mates)))
			}
		}
	}
}

func (p *Player) addClue(day int, text string) {
	p.Clues = append(p.Clues, Clue{Day: day, Text: text})
}

func (g *Game) addPublicLog(text string) {
	g.publicLog = append(g.publicLog, PublicLogEntry{Day: g.day, Text: text})
	if len(g.publicLog) > 60 {
		g.publicLog = g.publicLog[len(g.publicLog)-60:]
	}
}

// flushPendingLogs logs queued death-cascade lines after the death headline.
func (g *Game) flushPendingLogs() {
	for _, l := range g.pendingLogs {
		g.addPublicLog(l)
	}
	g.pendingLogs = nil
}

// inDeck reports whether the role was dealt this game.
func (g *Game) inDeck(role string) bool {
	for _, p := range g.players {
		if p.InitialRole == role {
			return true
		}
	}
	return false
}

// willsOpen reports whether wills are being collected.
func (g *Game) willsOpen() bool {
	return !g.notaryDone && g.opts.possible(RoleNotary)
}

// rolesDrawn reports whether some switched-on role may have been left out.
func (g *Game) rolesDrawn() bool {
	for id, on := range g.opts.Roles {
		if on && !g.inDeck(id) {
			return true
		}
	}
	return false
}

// isVoter: the living, plus a revealed dead-alive who keeps talking and voting.
func (g *Game) isVoter(seat int) bool {
	p := g.players[seat]
	return p.Alive || (p.Role == RoleDeadAlive && p.Revealed)
}

func (g *Game) voterCount() int {
	n := 0
	for _, p := range g.players {
		if g.isVoter(p.Seat) {
			n++
		}
	}
	return n
}

func (g *Game) applySetWill(seat int, text string) (game.ActionResult, error) {
	p := g.players[seat]
	if !g.willsOpen() {
		return game.ActionResult{}, errors.New("이번 판에는 유언장을 받지 않습니다")
	}
	if !p.Alive {
		return game.ActionResult{}, errors.New("살아 있을 때만 유언장을 고칠 수 있습니다")
	}
	text = strings.TrimSpace(text)
	if utf8.RuneCountInString(text) > maxWillRunes {
		return game.ActionResult{}, fmt.Errorf("유언장은 %d자까지 쓸 수 있습니다", maxWillRunes)
	}
	p.Will = text
	return game.ActionResult{}, nil
}

func (g *Game) applySetTrigger(seat int, on bool) (game.ActionResult, error) {
	p := g.players[seat]
	if p.Role != RolePortrait && p.Role != RoleAvenger {
		return game.ActionResult{}, errors.New("초상화의 주인과 해골의 복수자만 정할 수 있습니다")
	}
	if !p.Alive {
		return game.ActionResult{}, errors.New("이미 사망했습니다")
	}
	p.Trigger = on
	return game.ActionResult{}, nil
}

func (g *Game) ID() string       { return GameID }
func (g *Game) IsFinished() bool { return g.finished }
func (g *Game) BotAction(string) (game.Action, bool) {
	return game.Action{}, false
}

func (g *Game) CurrentTurnPlayerID() string {
	ids := g.ActivePlayerIDs()
	if len(ids) > 0 {
		return ids[0]
	}
	return ""
}

// ActivePlayerIDs returns all players currently able/expected to submit an action.
func (g *Game) ActivePlayerIDs() []string {
	if g.finished {
		return nil
	}
	var out []string
	switch g.phase {
	case PhaseNight:
		for _, s := range g.pendingNightSeats() {
			out = append(out, g.players[s].ID)
		}
	case PhaseWitch:
		if s := g.aliveRoleSeat(RoleWitch); s >= 0 && !g.witchDone {
			out = append(out, g.players[s].ID)
		}
	case PhaseHunter:
		if len(g.pendingHunters) > 0 {
			out = append(out, g.players[g.pendingHunters[0]].ID)
		}
	case PhaseNominate:
		for _, p := range g.players {
			if g.isVoter(p.Seat) {
				if _, ok := g.nominations[p.Seat]; !ok {
					out = append(out, p.ID)
				}
			}
		}
	case PhaseVote:
		for _, p := range g.players {
			if g.canVoteNow(p.Seat) {
				if _, ok := g.votes[p.Seat]; !ok {
					out = append(out, p.ID)
				}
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
	key := fmt.Sprintf("%s:%d:%d", g.phase, g.day, g.phaseSeq)
	switch g.phase {
	case PhaseNight:
		return key, time.Duration(g.opts.NightTimer) * time.Second
	case PhaseWitch:
		return key, time.Duration(witchPhaseSeconds) * time.Second
	case PhaseHunter:
		return key, 20 * time.Second
	case PhaseDay:
		// Every change is a new clock with the time that is left.
		return fmt.Sprintf("%s:%d", key, len(g.changedDay)), max(time.Until(g.dayEnds), 10*time.Millisecond)
	case PhaseNominate:
		return key, time.Duration(g.opts.VoteTimer) * time.Second
	case PhaseDefense:
		return key, 45 * time.Second
	case PhaseVote:
		return key, time.Duration(g.opts.VoteTimer) * time.Second
	default:
		return "", 0
	}
}

// OnPhaseTimeout implements game.PhaseTimer.
func (g *Game) OnPhaseTimeout() (game.ActionResult, bool) {
	if g.finished {
		return game.ActionResult{}, false
	}
	switch g.phase {
	case PhaseNight:
		return g.finishNightPhase(), true
	case PhaseWitch:
		g.witchDone = true
		return g.resolveNightDeaths(), true
	case PhaseHunter:
		return g.autoHunterTimeout(), true
	case PhaseDay:
		return g.startVotingPhase(), true
	case PhaseNominate:
		return g.resolveNominations(), true
	case PhaseDefense:
		return g.enterRunoffVote(), true
	case PhaseVote:
		return g.resolveVotes(), true
	default:
		return game.ActionResult{}, false
	}
}

func (g *Game) setPhase(p string) {
	g.phase = p
	g.phaseSeq++
	if p == PhaseDay {
		g.changedDay = map[int]bool{}
		g.dayEnds = time.Now().Add(time.Duration(g.opts.DayTimer) * time.Second)
	}
}

func (g *Game) seatOf(id string) int {
	for _, p := range g.players {
		if p.ID == id {
			return p.Seat
		}
	}
	return -1
}

func (g *Game) aliveRoleSeat(role string) int {
	for _, p := range g.players {
		if p.Alive && p.Role == role {
			return p.Seat
		}
	}
	return -1
}

func (g *Game) livingCount() int {
	n := 0
	for _, p := range g.players {
		if p.Alive {
			n++
		}
	}
	return n
}

func (g *Game) Standings() []game.Standing {
	out := make([]game.Standing, len(g.players))
	for i, p := range g.players {
		score := 0
		if g.winners[p.Seat] {
			score = 1
		}
		out[i] = game.Standing{PlayerID: p.ID, Name: p.Name, Score: score}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Score != out[j].Score {
			return out[i].Score > out[j].Score
		}
		return out[i].Name < out[j].Name
	})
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
	switch action.Type {
	case "night_target":
		var payload struct {
			Kind   string `json:"kind"` // wolf|seer|dark|guard|owl|shaman|mytho|santa|portrait|skull|necro|twofaced
			Target int    `json:"target"`
		}
		if err := json.Unmarshal(action.Payload, &payload); err != nil {
			return game.ActionResult{}, errors.New("잘못된 요청입니다")
		}
		return g.applyNightTarget(seat, payload.Kind, payload.Target)
	case "set_will":
		var payload struct {
			Text string `json:"text"`
		}
		if err := json.Unmarshal(action.Payload, &payload); err != nil {
			return game.ActionResult{}, errors.New("잘못된 요청입니다")
		}
		return g.applySetWill(seat, payload.Text)
	case "set_trigger":
		var payload struct {
			On bool `json:"on"`
		}
		if err := json.Unmarshal(action.Payload, &payload); err != nil {
			return game.ActionResult{}, errors.New("잘못된 요청입니다")
		}
		return g.applySetTrigger(seat, payload.On)
	case "cupid_link":
		var payload struct {
			Targets []int `json:"targets"`
		}
		if err := json.Unmarshal(action.Payload, &payload); err != nil {
			return game.ActionResult{}, errors.New("잘못된 요청입니다")
		}
		return g.applyCupidLink(seat, payload.Targets)
	case "witch_action":
		var payload struct {
			Heal   bool `json:"heal"`
			Poison int  `json:"poison"` // -1 = none
		}
		if err := json.Unmarshal(action.Payload, &payload); err != nil {
			return game.ActionResult{}, errors.New("잘못된 요청입니다")
		}
		return g.applyWitchAction(seat, payload.Heal, payload.Poison)
	case "hunter_shoot":
		var payload struct {
			Target int `json:"target"`
		}
		if err := json.Unmarshal(action.Payload, &payload); err != nil {
			return game.ActionResult{}, errors.New("잘못된 요청입니다")
		}
		return g.applyHunterShoot(seat, payload.Target)
	case "skip_vote":
		return g.applySkipVote(seat)
	case "extend_day":
		return g.applyChangeDay(seat, false)
	case "shorten_day":
		return g.applyChangeDay(seat, true)
	case "nominate":
		var payload struct {
			Target int `json:"target"`
		}
		if err := json.Unmarshal(action.Payload, &payload); err != nil {
			return game.ActionResult{}, errors.New("잘못된 요청입니다")
		}
		return g.applyNominate(seat, payload.Target)
	case "vote":
		var payload struct {
			Target int `json:"target"` // -1 = abstain
		}
		if err := json.Unmarshal(action.Payload, &payload); err != nil {
			return game.ActionResult{}, errors.New("잘못된 요청입니다")
		}
		return g.applyVote(seat, payload.Target)
	default:
		return game.ActionResult{}, fmt.Errorf("알 수 없는 행동입니다: %s", action.Type)
	}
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

func (g *Game) publicEvent(kind, text string, highlight bool) game.Event {
	return game.Event{Kind: kind, Text: text, Highlight: highlight}
}

func (g *Game) deathLabel(seat int) string {
	p := g.players[seat]
	if g.opts.RevealOnDeath {
		m := roleMeta(p.Role)
		return fmt.Sprintf("%s (%s %s)", p.Name, m.Icon, m.Name)
	}
	return p.Name
}
