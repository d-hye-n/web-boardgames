// Package secrethitler implements Secret Hitler (시크릿 히틀러) for 5-10 players.
// Original board game created by Mike Boxleiter, Tommy Maranges, Max Temkin,
// and Mac Schubert (https://www.secrethitler.com), licensed under Creative
// Commons Attribution-NonCommercial-ShareAlike 4.0 International (CC BY-NC-SA 4.0).
// Adapted for Korean real-time web play and distributed under CC BY-NC-SA 4.0.
package secrethitler

import (
	"encoding/json"
	"errors"
	"fmt"
	mrand "math/rand"
	"sort"

	"webboardgames/internal/game"
)

const GameID = "secrethitler"

// Secret roles. Hitler belongs to the Fascist party like any ordinary Fascist.
const (
	RoleLiberal = "liberal"
	RoleFascist = "fascist"
	RoleHitler  = "hitler"
)

// Policies and party affiliations share the same two identifiers.
const (
	PolicyLiberal = "liberal"
	PolicyFascist = "fascist"
)

// Game phases.
const (
	PhaseNominate   = "nominate"   // Presidential Candidate nominates a Chancellor Candidate
	PhaseVote       = "vote"       // Alive players simultaneously vote Ja! or Nein!
	PhasePresident  = "president"  // Sitting President discards 1 of 3 drawn Policy tiles
	PhaseChancellor = "chancellor" // Sitting Chancellor enacts 1 of 2 passed tiles (or vetoes)
	PhaseVeto       = "veto"       // Sitting President answers Chancellor's veto request
	PhasePower      = "power"      // Sitting President uses an unlocked Presidential Power
	PhaseDone       = "done"
)

// Presidential Powers granted by Fascist policy slots 1..5.
const (
	PowerInvestigate = "investigate" // Investigate Loyalty (party membership card)
	PowerSpecial     = "special"     // Call Special Election
	PowerPeek        = "peek"        // Policy Peek (top 3 tiles)
	PowerExecute     = "execute"     // Execution
)

const (
	liberalDeckCount = 6
	fascistDeckCount = 11
	liberalToWin     = 5
	fascistToWin     = 6
	hitlerWinFrom    = 3 // Fascist policies enacted before Hitler can win as Chancellor
	vetoUnlockFrom   = 5 // Fascist policies enacted before Veto Power unlocks
	trackerChaosAt   = 3 // Failed governments in a row until Chaos enacts top tile
)

// powersFor returns the Presidential Powers for Fascist policy slots 1..5.
func powersFor(n int) []string {
	switch {
	case n <= 6:
		return []string{"", "", PowerPeek, PowerExecute, PowerExecute}
	case n <= 8:
		return []string{"", PowerInvestigate, PowerSpecial, PowerExecute, PowerExecute}
	default:
		return []string{PowerInvestigate, PowerInvestigate, PowerSpecial, PowerExecute, PowerExecute}
	}
}

// fascistsFor returns the number of ordinary Fascists besides Hitler.
func fascistsFor(n int) int { return (n - 3) / 2 }

type player struct {
	id           string
	name         string
	role         string
	dead         bool
	deathRound   int
	investigated bool
	notHitler    bool // publicly proven not Hitler by becoming Chancellor at 3+ Fascist laws
}

func (p *player) party() string {
	if p.role == RoleLiberal {
		return PolicyLiberal
	}
	return PolicyFascist
}

// Seen stores private knowledge revealed only to a single player.
type Seen struct {
	Round    int      `json:"round"`
	Kind     string   `json:"kind"` // president, chancellor, veto, peek, investigate
	Policies []string `json:"policies,omitempty"`
	Passed   []string `json:"passed,omitempty"`
	Enacted  string   `json:"enacted,omitempty"`
	Seat     int      `json:"seat"`
	Party    string   `json:"party,omitempty"`
}

// Record stores one completed election (and its legislative session/power if elected).
type Record struct {
	Round             int      `json:"round"`
	President         int      `json:"president"`
	Chancellor        int      `json:"chancellor"`
	Votes             []int    `json:"votes"` // by seat: 1 Ja!, 0 Nein!, -1 dead
	Elected           bool     `json:"elected"`
	Enacted           string   `json:"enacted,omitempty"`
	ChaosPolicy       string   `json:"chaosPolicy,omitempty"`
	VetoAsked         bool     `json:"vetoAsked,omitempty"`
	Vetoed            bool     `json:"vetoed,omitempty"`
	Power             string   `json:"power,omitempty"`
	Target            int      `json:"target"` // -1 when none
	Reshuffled        bool     `json:"reshuffled,omitempty"`
	Drawn             []string `json:"drawn,omitempty"`             // revealed only after game end
	Passed            []string `json:"passed,omitempty"`            // revealed only after game end
	Peeked            []string `json:"peeked,omitempty"`            // revealed only after game end
	InvestigatedParty string   `json:"investigatedParty,omitempty"` // revealed only after game end
}

// VoteSummary retains the most recent election ballots for seat display.
type VoteSummary struct {
	Round      int   `json:"round"`
	President  int   `json:"president"`
	Chancellor int   `json:"chancellor"`
	Votes      []int `json:"votes"`
}

// Game represents a single match of Secret Hitler.
type Game struct {
	players []*player
	rng     *mrand.Rand
	powers  []string

	phase          string
	round          int
	president      int
	chancellor     int // nominated or sitting, -1 if none
	nextNormal     int // next seat in standard clockwise rotation after Special Election
	lastPresident  int // term limit, -1 if reset
	lastChancellor int
	votes          []int // -1 not yet voted, 0 Nein!, 1 Ja!
	lastVote       *VoteSummary

	deck    []string
	discard []string
	hand    []string
	noVeto  bool // true after President refuses Veto in current session

	liberal int
	fascist int
	tracker int
	power   string

	seen    [][]Seen
	history []Record
	winner  string
	winWay  string
	reason  string
}

func init() {
	game.Register(game.Definition{
		ID:          GameID,
		Order:       14,
		Name:        "Secret Hitler",
		Subtitle:    "시크릿 히틀러",
		Description: "1932년 독일 의회에서 자유주의자들이 숨어든 파시스트와 히틀러를 막아내는 5-10인 정체 숨기기 추리 게임입니다. 대통령과 수상을 투표로 세우고 은밀히 처리된 법률과 대통령 권한으로 진실을 가려냅니다. (원작: Secret Hitler · CC BY-NC-SA 4.0)",
		MinPlayers:  5,
		MaxPlayers:  10,
		SupportsBot: false,
		TurnTimers:  []int{180, 300}, // people talk before they nominate and vote
		Duration:    "30-45분",
		Tags:        []string{"정체 숨기기", "심리전", "토론", "5-10인"},
		Factory: func(players []game.PlayerInfo, _ game.Config) (game.Game, error) {
			return newGame(players, mrand.New(mrand.NewSource(game.NewSeed())))
		},
	})
}

func newGame(infos []game.PlayerInfo, rng *mrand.Rand) (*Game, error) {
	n := len(infos)
	if n < 5 || n > 10 {
		return nil, errors.New("시크릿 히틀러는 5-10명이 할 수 있습니다")
	}
	roles := []string{RoleHitler}
	for range fascistsFor(n) {
		roles = append(roles, RoleFascist)
	}
	for len(roles) < n {
		roles = append(roles, RoleLiberal)
	}
	rng.Shuffle(n, func(i, j int) { roles[i], roles[j] = roles[j], roles[i] })

	g := &Game{
		rng:            rng,
		powers:         powersFor(n),
		chancellor:     -1,
		lastPresident:  -1,
		lastChancellor: -1,
		seen:           make([][]Seen, n),
	}
	for i, info := range infos {
		g.players = append(g.players, &player{
			id:   info.ID,
			name: info.Name,
			role: roles[i],
		})
	}
	for range liberalDeckCount {
		g.deck = append(g.deck, PolicyLiberal)
	}
	for range fascistDeckCount {
		g.deck = append(g.deck, PolicyFascist)
	}
	g.shuffleDeck()
	g.president = rng.Intn(n)
	g.nextNormal = g.nextAlive(g.president)
	g.startRound()
	return g, nil
}

func (g *Game) shuffleDeck() {
	g.deck = append(g.deck, g.discard...)
	g.discard = nil
	g.rng.Shuffle(len(g.deck), func(i, j int) { g.deck[i], g.deck[j] = g.deck[j], g.deck[i] })
}

// ensureDeck keeps at least 3 tiles in the draw pile before peeking, chaos or a new round.
func (g *Game) ensureDeck() []game.Event {
	if len(g.deck) >= 3 {
		return nil
	}
	g.shuffleDeck()
	if len(g.history) > 0 {
		g.last().Reshuffled = true
	}
	return []game.Event{event("🔀 법률 덱이 3장 미만이라 버린 더미와 합쳐 새로 섞었습니다.", false)}
}

func (g *Game) nextAlive(seat int) int {
	for {
		seat = (seat + 1) % len(g.players)
		if !g.players[seat].dead {
			return seat
		}
	}
}

func (g *Game) aliveCount() int {
	n := 0
	for _, p := range g.players {
		if !p.dead {
			n++
		}
	}
	return n
}

func (g *Game) startRound() {
	g.round++
	g.phase = PhaseNominate
	g.chancellor = -1
	g.hand = nil
	g.noVeto = false
	g.power = ""
	g.votes = make([]int, len(g.players))
	for i := range g.votes {
		g.votes[i] = -1
	}
}

// advancePresident moves the placard along the standard clockwise order.
func (g *Game) advancePresident() {
	for g.players[g.nextNormal].dead {
		g.nextNormal = g.nextAlive(g.nextNormal)
	}
	g.president = g.nextNormal
	g.nextNormal = g.nextAlive(g.president)
	g.startRound()
}

// eligible reports whether seat may be nominated as Chancellor Candidate.
func (g *Game) eligible(seat int) bool {
	if seat < 0 || seat >= len(g.players) || seat == g.president || g.players[seat].dead {
		return false
	}
	if seat == g.lastChancellor {
		return false
	}
	// With 5 or fewer players remaining, only the last elected Chancellor is term-limited.
	return seat != g.lastPresident || g.aliveCount() <= 5
}

func (g *Game) last() *Record { return &g.history[len(g.history)-1] }

func (g *Game) name(seat int) string { return g.players[seat].name }

func (g *Game) note(seat int, s Seen) {
	s.Round = g.round
	g.seen[seat] = append(g.seen[seat], s)
}

func (g *Game) finish(winner, winWay, reason string) {
	g.phase = PhaseDone
	g.winner = winner
	g.winWay = winWay
	g.reason = reason
}

func event(text string, highlight bool) game.Event {
	return game.Event{Kind: "info", Text: text, Highlight: highlight}
}

// ApplyAction implements game.Game.
func (g *Game) ApplyAction(id string, a game.Action) (game.ActionResult, error) {
	fail := func(text string) (game.ActionResult, error) { return game.ActionResult{}, errors.New(text) }
	if g.IsFinished() {
		return fail("이미 끝난 게임입니다")
	}
	seat := g.seatOf(id)
	if seat < 0 {
		return fail("이 게임의 참가자가 아닙니다")
	}
	if g.players[seat].dead {
		return fail("처형되어 더는 참여할 수 없습니다")
	}
	var in struct {
		Seat  *int  `json:"seat"`
		Index *int  `json:"index"`
		Yes   *bool `json:"yes"`
	}
	if len(a.Payload) > 0 {
		if err := json.Unmarshal(a.Payload, &in); err != nil {
			return fail("잘못된 요청입니다")
		}
	}

	var evs []game.Event
	switch a.Type {
	case "nominate":
		if g.phase != PhaseNominate || seat != g.president {
			return fail("지금은 대통령 후보만 수상을 지명할 수 있습니다")
		}
		if in.Seat == nil || !g.eligible(*in.Seat) {
			return fail("수상으로 지명할 수 없는 사람입니다")
		}
		g.chancellor = *in.Seat
		g.phase = PhaseVote
		evs = append(evs, event(fmt.Sprintf("%s 대통령이 %s님을 수상 후보로 지명했습니다.", g.name(seat), g.name(g.chancellor)), false))

	case "vote":
		if g.phase != PhaseVote {
			return fail("지금은 투표 시간이 아닙니다")
		}
		if g.votes[seat] >= 0 {
			// Disallowing vote changes keeps ActivePlayerIDs shrinking so the room timer never resets.
			return fail("이미 투표를 마쳤습니다")
		}
		if in.Yes == nil {
			return fail("Ja!(찬성)와 Nein!(반대) 중에 고르세요")
		}
		if *in.Yes {
			g.votes[seat] = 1
		} else {
			g.votes[seat] = 0
		}
		if len(g.ActivePlayerIDs()) == 0 {
			evs = g.countVotes()
		}

	case "discard":
		if g.phase != PhasePresident || seat != g.president {
			return fail("지금은 대통령이 법률을 버릴 차례가 아닙니다")
		}
		if in.Index == nil || *in.Index < 0 || *in.Index >= len(g.hand) {
			return fail("버릴 법률 타일을 고르세요")
		}
		drawn := append([]string(nil), g.hand...)
		g.discard = append(g.discard, drawn[*in.Index])
		passed := make([]string, 0, 2)
		for i, pol := range drawn {
			if i != *in.Index {
				passed = append(passed, pol)
			}
		}
		g.hand = passed
		g.last().Passed = append([]string(nil), passed...)
		g.note(seat, Seen{
			Kind:     "president",
			Policies: drawn,
			Passed:   append([]string(nil), passed...),
			Seat:     g.chancellor,
		})
		g.phase = PhaseChancellor
		evs = append(evs, event(fmt.Sprintf("%s 대통령이 법률 1장을 버리고 2장을 %s 수상에게 넘겼습니다.", g.name(seat), g.name(g.chancellor)), false))

	case "enact":
		if g.phase != PhaseChancellor || seat != g.chancellor {
			return fail("지금은 수상이 법률을 제정할 차례가 아닙니다")
		}
		if in.Index == nil || *in.Index < 0 || *in.Index >= len(g.hand) {
			return fail("제정할 법률 타일을 고르세요")
		}
		received := append([]string(nil), g.hand...)
		law := received[*in.Index]
		g.discard = append(g.discard, received[1-*in.Index])
		g.note(seat, Seen{
			Kind:     "chancellor",
			Policies: received,
			Enacted:  law,
			Seat:     g.president,
		})
		g.hand = nil
		g.last().Enacted = law
		evs = g.enactPolicy(law, true)

	case "veto":
		if g.phase != PhaseChancellor || seat != g.chancellor || g.fascist < vetoUnlockFrom || g.noVeto {
			return fail("지금은 거부권을 요청할 수 없습니다")
		}
		g.last().VetoAsked = true
		g.phase = PhaseVeto
		evs = append(evs, event(fmt.Sprintf("✋ %s 수상이 거부권(Veto)을 요청했습니다. %s 대통령의 결정을 기다립니다.", g.name(seat), g.name(g.president)), true))

	case "veto_reply":
		if g.phase != PhaseVeto || seat != g.president {
			return fail("지금은 거부권에 답할 차례가 아닙니다")
		}
		if in.Yes == nil {
			return fail("거부권 동의 여부를 고르세요")
		}
		if !*in.Yes {
			g.noVeto = true
			g.phase = PhaseChancellor
			evs = append(evs, event(fmt.Sprintf("%s 대통령이 거부권을 거절했습니다. 수상이 법률 하나를 제정해야 합니다.", g.name(seat)), true))
			break
		}
		received := append([]string(nil), g.hand...)
		g.note(g.chancellor, Seen{
			Kind:     "veto",
			Policies: received,
			Seat:     g.president,
		})
		g.discard = append(g.discard, received...)
		g.hand = nil
		g.last().Vetoed = true
		evs = append(evs, event("✋ 대통령이 거부권에 동의해 법률 2장을 모두 버렸습니다.", true))
		// Reshuffle before advancing the tracker so Chaos always draws from >= 3 tiles.
		evs = append(evs, g.ensureDeck()...)
		evs = append(evs, g.advanceTracker()...)

	case "power":
		if g.phase != PhasePower || seat != g.president {
			return fail("지금은 대통령 권한을 사용할 차례가 아닙니다")
		}
		return g.usePower(seat, in.Seat)

	default:
		return fail("알 수 없는 행동입니다")
	}

	return game.ActionResult{Events: evs, Finished: g.IsFinished()}, nil
}

func (g *Game) countVotes() []game.Event {
	ja := 0
	for _, v := range g.votes {
		if v == 1 {
			ja++
		}
	}
	nein := g.aliveCount() - ja
	elected := ja > nein

	votesCopy := append([]int(nil), g.votes...)
	g.lastVote = &VoteSummary{
		Round:      g.round,
		President:  g.president,
		Chancellor: g.chancellor,
		Votes:      votesCopy,
	}
	g.history = append(g.history, Record{
		Round:      g.round,
		President:  g.president,
		Chancellor: g.chancellor,
		Votes:      votesCopy,
		Elected:    elected,
		Target:     -1,
	})

	if !elected {
		evs := []game.Event{event(fmt.Sprintf("🗳️ Ja! %d표, Nein! %d표 — 정부 구성이 부결되었습니다.", ja, nein), true)}
		return append(evs, g.advanceTracker()...)
	}

	evs := []game.Event{event(fmt.Sprintf("🗳️ Ja! %d표, Nein! %d표 — %s 대통령, %s 수상의 정부가 출범했습니다.", ja, nein, g.name(g.president), g.name(g.chancellor)), true)}
	if g.fascist >= hitlerWinFrom {
		if g.players[g.chancellor].role == RoleHitler {
			g.finish(PolicyFascist, "hitler_elected", fmt.Sprintf("파시스트 법률 3장 이상 제정 후 히틀러(%s)가 수상으로 선출되어 파시스트 진영이 승리했습니다!", g.name(g.chancellor)))
			return append(evs, event(g.reason, true))
		}
		g.players[g.chancellor].notHitler = true
		evs = append(evs, event(fmt.Sprintf("✓ %s 수상이 히틀러가 아님이 확인되었습니다.", g.name(g.chancellor)), false))
	}

	// Term limits always record the last elected government, even if it later vetoes.
	g.lastPresident, g.lastChancellor = g.president, g.chancellor
	g.hand = append([]string(nil), g.deck[:3]...)
	g.deck = g.deck[3:]
	g.last().Drawn = append([]string(nil), g.hand...)
	g.noVeto = false
	g.phase = PhasePresident
	return evs
}

func (g *Game) advanceTracker() []game.Event {
	var evs []game.Event
	g.tracker++
	if g.tracker >= trackerChaosAt {
		law := g.deck[0]
		g.deck = g.deck[1:]
		g.last().ChaosPolicy = law
		g.lastPresident, g.lastChancellor = -1, -1
		evs = append(evs, event("🔥 정부가 3번 연속 무산되어 혼란이 발생했습니다! 덱 맨 위 법률을 강제 제정하고 연임 제한이 초기화됩니다.", true))
		return append(evs, g.enactPolicy(law, false)...)
	}
	g.advancePresident()
	return evs
}

func (g *Game) enactPolicy(law string, byGovernment bool) []game.Event {
	g.tracker = 0
	var evs []game.Event
	if law == PolicyLiberal {
		g.liberal++
		evs = append(evs, event(fmt.Sprintf("🕊️ 자유주의 법률이 제정되었습니다. (%d/%d)", g.liberal, liberalToWin), true))
	} else {
		g.fascist++
		evs = append(evs, event(fmt.Sprintf("💀 파시스트 법률이 제정되었습니다. (%d/%d)", g.fascist, fascistToWin), true))
	}

	switch {
	case g.liberal >= liberalToWin:
		g.finish(PolicyLiberal, "liberal_policies", "자유주의 법률 5장을 제정해 자유주의 진영이 승리했습니다!")
	case g.fascist >= fascistToWin:
		g.finish(PolicyFascist, "fascist_policies", "파시스트 법률 6장을 제정해 파시스트 진영이 승리했습니다!")
	}
	if g.IsFinished() {
		return append(evs, event(g.reason, true))
	}

	// Reshuffle before granting powers so Policy Peek always sees the new top 3 tiles.
	evs = append(evs, g.ensureDeck()...)
	if law == PolicyFascist && byGovernment {
		if p := g.powers[g.fascist-1]; p != "" {
			g.power = p
			g.phase = PhasePower
			g.last().Power = p
			if p == PowerPeek {
				top3 := append([]string(nil), g.deck[:3]...)
				g.last().Peeked = append([]string(nil), top3...)
				g.note(g.president, Seen{Kind: "peek", Policies: top3, Seat: -1})
			}
			return evs
		}
	}
	g.advancePresident()
	return evs
}

func (g *Game) canTarget(seat int) bool {
	if seat < 0 || seat >= len(g.players) || seat == g.president || g.players[seat].dead {
		return false
	}
	return g.power != PowerInvestigate || !g.players[seat].investigated
}

func (g *Game) usePower(seat int, target *int) (game.ActionResult, error) {
	me := g.name(seat)
	if g.power == PowerPeek {
		g.advancePresident()
		return game.ActionResult{Events: []game.Event{event(fmt.Sprintf("🗂️ %s 대통령이 덱 맨 위 법률 3장을 비밀리에 확인했습니다.", me), true)}}, nil
	}
	if target == nil || !g.canTarget(*target) {
		return game.ActionResult{}, errors.New("고를 수 없는 사람입니다")
	}
	t := *target
	p := g.players[t]
	g.last().Target = t
	var evs []game.Event
	switch g.power {
	case PowerInvestigate:
		p.investigated = true
		party := p.party() // Party membership card never reveals whether the player is Hitler.
		g.last().InvestigatedParty = party
		g.note(seat, Seen{Kind: "investigate", Seat: t, Party: party})
		evs = append(evs, event(fmt.Sprintf("🔍 %s 대통령이 %s님의 정당 당원증을 조사했습니다.", me, p.name), true))
		g.advancePresident()
	case PowerSpecial:
		evs = append(evs, event(fmt.Sprintf("🏛️ %s 대통령이 특별 선거를 소집해 %s님을 다음 대통령 후보로 지목했습니다.", me, p.name), true))
		g.president = t // g.nextNormal stays unchanged so standard rotation resumes afterward.
		g.startRound()
	case PowerExecute:
		p.dead = true
		p.deathRound = g.round
		if p.role == RoleHitler {
			g.finish(PolicyLiberal, "hitler_executed", fmt.Sprintf("🎯 %s 대통령이 히틀러(%s)를 처형하여 자유주의 진영이 승리했습니다!", me, p.name))
			evs = append(evs, event(g.reason, true))
			break
		}
		evs = append(evs, event(fmt.Sprintf("🔫 %s 대통령이 %s님을 처형했습니다. %s님은 히틀러가 아니었습니다.", me, p.name, p.name), true))
		g.advancePresident()
	}
	return game.ActionResult{Events: evs, Finished: g.IsFinished()}, nil
}

func (g *Game) seatOf(id string) int {
	for i, p := range g.players {
		if p.id == id {
			return i
		}
	}
	return -1
}

func (g *Game) ID() string       { return GameID }
func (g *Game) IsFinished() bool { return g.phase == PhaseDone }

// BotAction implements game.Game; bots are not supported for Secret Hitler.
func (g *Game) BotAction(string) (game.Action, bool) { return game.Action{}, false }

// ActivePlayerIDs implements game.MultiActor.
func (g *Game) ActivePlayerIDs() []string {
	switch g.phase {
	case PhaseDone:
		return nil
	case PhaseVote:
		var out []string
		for i, p := range g.players {
			if !p.dead && g.votes[i] < 0 {
				out = append(out, p.id)
			}
		}
		return out
	case PhaseChancellor:
		return []string{g.players[g.chancellor].id}
	default:
		return []string{g.players[g.president].id}
	}
}

// CurrentTurnPlayerID implements game.Game.
func (g *Game) CurrentTurnPlayerID() string {
	if ids := g.ActivePlayerIDs(); len(ids) > 0 {
		return ids[0]
	}
	return ""
}

// TimeoutAction implements game.TimeoutHandler with a safe legal fallback.
func (g *Game) TimeoutAction(string) (game.Action, bool) {
	act := func(kind string, payload any) (game.Action, bool) {
		b, err := json.Marshal(payload)
		return game.Action{Type: kind, Payload: b}, err == nil
	}
	pick := func(kind string, ok func(int) bool) (game.Action, bool) {
		var can []int
		for i := range g.players {
			if ok(i) {
				can = append(can, i)
			}
		}
		if len(can) == 0 {
			return game.Action{}, false
		}
		return act(kind, map[string]int{"seat": can[g.rng.Intn(len(can))]})
	}
	switch g.phase {
	case PhaseNominate:
		return pick("nominate", g.eligible)
	case PhaseVote:
		return act("vote", map[string]bool{"yes": false})
	case PhasePresident:
		return act("discard", map[string]int{"index": g.rng.Intn(len(g.hand))})
	case PhaseChancellor:
		return act("enact", map[string]int{"index": g.rng.Intn(len(g.hand))})
	case PhaseVeto:
		return act("veto_reply", map[string]bool{"yes": false})
	case PhasePower:
		if g.power == PowerPeek {
			return game.Action{Type: "power"}, true
		}
		return pick("power", g.canTarget)
	}
	return game.Action{}, false
}

// Standings implements game.Game: everyone on the winning team shares first place.
func (g *Game) Standings() []game.Standing {
	out := make([]game.Standing, 0, len(g.players))
	for _, p := range g.players {
		s := game.Standing{Rank: 2, PlayerID: p.id, Name: p.name}
		if g.winner == p.party() {
			s.Rank, s.Score = 1, 1
		}
		out = append(out, s)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Rank < out[j].Rank })
	return out
}
