package onenight

import (
	"errors"

	"webboardgames/internal/game"
)

// Chat channels.
const (
	ChanPublic = "public"
	ChanShame  = "shame" // a player under the cloak of shame: seen by all, sees only own
	ChanSpec   = "spec"  // spectators during play
)

func (g *Game) talkPhase() bool { return g.phase == PhaseDay || g.phase == PhaseVote }

// ChatChannels implements game.ChatPolicy.
func (g *Game) ChatChannels(senderID string, isSpectator bool) []game.ChatChannel {
	if g.finished {
		return []game.ChatChannel{{ID: ChanPublic, Label: "전체"}}
	}
	seat := g.seatOf(senderID)
	if isSpectator || seat < 0 {
		return []game.ChatChannel{{ID: ChanSpec, Label: "관전"}}
	}
	if !g.talkPhase() {
		return nil
	}
	switch g.players[seat].Artifact {
	case ArtMute:
		return nil
	case ArtShame:
		return []game.ChatChannel{{ID: ChanShame, Label: "전체"}}
	}
	return []game.ChatChannel{{ID: ChanPublic, Label: "전체"}}
}

// ChatSend implements game.ChatPolicy.
func (g *Game) ChatSend(senderID string, isSpectator bool, requested string) (string, error) {
	chans := g.ChatChannels(senderID, isSpectator)
	if len(chans) == 0 {
		if g.phase == PhaseDeal || g.phase == PhaseNight {
			return "", errors.New("밤에는 말할 수 없습니다")
		}
		return "", errors.New("침묵의 가면 때문에 말할 수 없습니다")
	}
	if requested == "" {
		return chans[0].ID, nil
	}
	for _, c := range chans {
		if c.ID == requested {
			return c.ID, nil
		}
	}
	return "", errors.New("그 채널은 지금 닫혀 있습니다. 메시지를 보내지 않았습니다")
}

// ChatVisible implements game.ChatPolicy.
func (g *Game) ChatVisible(viewerID string, isSpectator bool, channel string) bool {
	if g.finished || channel == "" {
		return true
	}
	seat := g.seatOf(viewerID)
	spec := isSpectator || seat < 0
	switch channel {
	case ChanSpec:
		return spec
	case ChanShame:
		return true
	case ChanPublic:
		return spec || g.players[seat].Artifact != ArtShame
	}
	return false
}

// ReactionsAllowed implements game.ChatPolicy.
func (g *Game) ReactionsAllowed(senderID string, isSpectator bool) bool {
	if g.finished {
		return true
	}
	seat := g.seatOf(senderID)
	if isSpectator || seat < 0 || !g.talkPhase() {
		return false
	}
	return g.players[seat].Artifact != ArtMute
}

// PlayerView is one seat as the viewer may see it.
type PlayerView struct {
	Seat      int    `json:"seat"`
	ID        string `json:"id"`
	Name      string `json:"name"`
	Shield    bool   `json:"shield,omitempty"`
	Artifact  bool   `json:"artifact,omitempty"`  // an artifact lies on the card
	FaceUp    string `json:"faceUp,omitempty"`    // role left face up by the revealer
	Ready     bool   `json:"ready,omitempty"`     // deal phase
	VoteReady bool   `json:"voteReady,omitempty"` // day phase
	Voted     bool   `json:"voted,omitempty"`
}

// StepView is the publicly announced current night step.
type StepView struct {
	Label string `json:"label"`
	Dusk  bool   `json:"dusk,omitempty"`
	Index int    `json:"index"`
	Total int    `json:"total"`
}

// Snapshot is the viewer-specific state.
type Snapshot struct {
	GameID      string          `json:"gameId"`
	Phase       string          `json:"phase"`
	Finished    bool            `json:"finished"`
	WinReason   string          `json:"winReason,omitempty"`
	Epic        bool            `json:"epic,omitempty"`
	IsSpectator bool            `json:"isSpectator"`
	MySeat      int             `json:"mySeat"`
	MyCard      *RoleMeta       `json:"myCard,omitempty"` // the card dealt to me
	MyMark      string          `json:"myMark,omitempty"` // the mark I last saw
	MyArtifact  string          `json:"myArtifact,omitempty"`
	MyTimer     bool            `json:"myTimer"` // show the countdown to me
	Players     []PlayerView    `json:"players"`
	CenterCount int             `json:"centerCount"`
	HasSlot     bool            `json:"hasSlot,omitempty"`
	Deck        []string        `json:"deck"` // every selected card, public
	VampireMode bool            `json:"vampireMode,omitempty"`
	Step        *StepView       `json:"step,omitempty"`
	Prompt      *Prompt         `json:"prompt,omitempty"`
	Clues       []Clue          `json:"clues,omitempty"`
	Log         []string        `json:"log"`
	ReadyCount  int             `json:"readyCount"`
	ReadyNeed   int             `json:"readyNeed"`
	MyVote      int             `json:"myVote"`
	MyReady     bool            `json:"myReady,omitempty"`
	ChangedDay  bool            `json:"changedDay,omitempty"` // I changed the day's clock already
	Results     []SeatResult    `json:"results,omitempty"`
	Center      []string        `json:"center,omitempty"` // final center cards (game over)
	Replay      []Beat          `json:"replay,omitempty"`
	RoleCatalog []RoleMeta      `json:"roleCatalog"`
	Options     Options         `json:"options"`
	Standings   []game.Standing `json:"standings,omitempty"`
}

// Snapshot implements game.Game.
func (g *Game) Snapshot(viewerID string, _ bool) any {
	seat := g.seatOf(viewerID)
	isSpec := seat < 0
	snap := Snapshot{
		GameID:      GameID,
		Phase:       g.phase,
		Finished:    g.finished,
		WinReason:   g.winReason,
		Epic:        g.finished && g.epic,
		IsSpectator: isSpec,
		MySeat:      seat,
		CenterCount: 3,
		HasSlot:     g.hasSlot,
		VampireMode: g.vampMode,
		Log:         g.log,
		MyVote:      -1,
		RoleCatalog: AllRoles,
		Options:     g.opts,
	}
	for _, r := range AllRoles {
		for i := 0; i < g.opts.Cards[r.ID]; i++ {
			snap.Deck = append(snap.Deck, r.ID)
		}
	}
	for _, p := range g.players {
		pv := PlayerView{
			Seat: p.Seat, ID: p.ID, Name: p.Name,
			Shield:   g.shields[p.Seat],
			Artifact: p.Artifact != "" && (g.phase != PhaseNight || g.finished),
			FaceUp:   g.faceUp[p.Seat],
			Ready:    p.Ready,
		}
		if g.phase == PhaseDay {
			pv.VoteReady = p.VoteReady
		}
		if g.phase == PhaseVote {
			pv.Voted = p.Voted
		}
		// The artifact is placed at night: show it from the morning on.
		if g.phase == PhaseNight {
			pv.Artifact = false
		}
		snap.Players = append(snap.Players, pv)
		if p.Ready {
			snap.ReadyCount++
		}
	}
	snap.ReadyNeed = g.n
	if g.phase == PhaseDay {
		snap.ReadyCount = g.voteReadyCount()
		snap.ReadyNeed = g.n/2 + 1
	}
	if g.phase == PhaseNight && g.stepIdx >= 0 && g.stepIdx < len(g.plan) {
		st := g.plan[g.stepIdx]
		snap.Step = &StepView{Label: stepLabel(st), Dusk: st.Dusk, Index: g.stepIdx + 1, Total: len(g.plan)}
	}
	switch g.phase {
	case PhaseDeal, PhaseDay, PhaseVote:
		snap.MyTimer = true
	}
	if !isSpec {
		me := g.players[seat]
		m := roleMeta(me.Dealt)
		snap.MyCard = &m
		snap.Clues = me.Clues
		snap.MyReady = me.Ready
		if g.marked {
			snap.MyMark = me.SeenMark
		}
		if g.phase != PhaseNight && me.Artifact != "" {
			snap.MyArtifact = artifactNames[me.Artifact]
		}
		if me.Voted {
			snap.MyVote = me.Vote
		}
		if g.phase == PhaseDay {
			snap.MyReady = me.VoteReady
			snap.ChangedDay = me.ChangedDay
		}
		if a := g.acts[seat]; g.phase == PhaseNight && a != nil && !a.done {
			snap.Prompt = g.prompt(a)
			snap.MyTimer = snap.Prompt != nil
		}
	}
	if g.finished {
		snap.Results = g.results
		for _, pos := range g.centerPositions() {
			snap.Center = append(snap.Center, g.cardAt(pos).eff())
		}
		snap.Replay = g.beats
		snap.Standings = g.Standings()
	}
	return snap
}
