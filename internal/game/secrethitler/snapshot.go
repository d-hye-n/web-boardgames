package secrethitler

import (
	"errors"

	"webboardgames/internal/game"
)

// Chat channels.
const (
	ChanPublic = "public"
	ChanGhost  = "ghost"
)

// PlayerView is one player seat as seen by a specific viewer.
type PlayerView struct {
	Seat         int    `json:"seat"`
	ID           string `json:"id"`
	Name         string `json:"name"`
	Dead         bool   `json:"dead"`
	DeathRound   int    `json:"deathRound,omitempty"`
	Investigated bool   `json:"investigated"`
	NotHitler    bool   `json:"notHitler"`
	Voted        bool   `json:"voted"`
	CanPick      bool   `json:"canPick"`
	Role         string `json:"role,omitempty"`       // only what the viewer is allowed to know
	Party        string `json:"party,omitempty"`      // matches Role when Role is visible
	KnownParty   string `json:"knownParty,omitempty"` // private Investigate Loyalty result for viewer
}

// View is the viewer-sanitized snapshot sent to the browser.
type View struct {
	Phase          string          `json:"phase"`
	Round          int             `json:"round"`
	Finished       bool            `json:"finished"`
	Winner         string          `json:"winner,omitempty"`
	WinWay         string          `json:"winWay,omitempty"`
	Reason         string          `json:"reason,omitempty"`
	IsMyTurn       bool            `json:"isMyTurn"`
	MySeat         int             `json:"mySeat"`
	Spectator      bool            `json:"isSpectator"`
	Players        []PlayerView    `json:"players"`
	President      int             `json:"president"`
	Chancellor     int             `json:"chancellor"`
	NextNormal     int             `json:"nextNormal"`
	LastPresident  int             `json:"lastPresident"`
	LastChancellor int             `json:"lastChancellor"`
	Liberal        int             `json:"liberal"`
	Fascist        int             `json:"fascist"`
	Tracker        int             `json:"tracker"`
	Powers         []string        `json:"powers"`
	Power          string          `json:"power,omitempty"`
	DeckLeft       int             `json:"deckLeft"`
	Discarded      int             `json:"discarded"`
	Fascists       int             `json:"fascists"`
	HitlerKnows    bool            `json:"hitlerKnows"`
	Hand           []string        `json:"hand,omitempty"`
	PeekCards      []string        `json:"peekCards,omitempty"`
	MyVote         int             `json:"myVote"`
	CanVeto        bool            `json:"canVeto"`
	LastVote       *VoteSummary    `json:"lastVote,omitempty"`
	Seen           []Seen          `json:"seen"`
	History        []Record        `json:"history"`
	Standings      []game.Standing `json:"standings,omitempty"`
}

func (g *Game) knowsRole(me, other int) bool {
	if g.IsFinished() || me == other {
		return true
	}
	if me < 0 {
		return false
	}
	a, b := g.players[me], g.players[other]
	switch a.role {
	case RoleFascist:
		return b.role != RoleLiberal
	case RoleHitler:
		// Official rule: Hitler knows the Fascist only in 5-6 player games.
		return b.role == RoleFascist && len(g.players) <= 6
	default:
		return false
	}
}

func (g *Game) isViewerActive(viewerID string) bool {
	for _, id := range g.ActivePlayerIDs() {
		if id == viewerID {
			return true
		}
	}
	return false
}

// Snapshot implements game.Game.
func (g *Game) Snapshot(viewerID string, _ bool) any {
	me := g.seatOf(viewerID)
	next := g.nextNormal
	if g.players[next].dead {
		next = g.nextAlive(next)
	}
	v := View{
		Phase:          g.phase,
		Round:          g.round,
		Finished:       g.IsFinished(),
		Winner:         g.winner,
		WinWay:         g.winWay,
		Reason:         g.reason,
		IsMyTurn:       g.isViewerActive(viewerID),
		MySeat:         me,
		Spectator:      me < 0,
		President:      g.president,
		Chancellor:     g.chancellor,
		NextNormal:     next,
		LastPresident:  g.lastPresident,
		LastChancellor: g.lastChancellor,
		Liberal:        g.liberal,
		Fascist:        g.fascist,
		Tracker:        g.tracker,
		Powers:         append([]string(nil), g.powers...),
		Power:          g.power,
		DeckLeft:       len(g.deck),
		Discarded:      len(g.discard),
		Fascists:       fascistsFor(len(g.players)),
		HitlerKnows:    len(g.players) <= 6,
		MyVote:         -1,
		Seen:           []Seen{},
		History:        []Record{},
	}

	knownParty := map[int]string{}
	if me >= 0 {
		for _, s := range g.seen[me] {
			if s.Kind == "investigate" && s.Seat >= 0 {
				knownParty[s.Seat] = s.Party
			}
		}
		v.Seen = append(v.Seen, g.seen[me]...)
	}

	for i, p := range g.players {
		pv := PlayerView{
			Seat:         i,
			ID:           p.id,
			Name:         p.name,
			Dead:         p.dead,
			DeathRound:   p.deathRound,
			Investigated: p.investigated,
			NotHitler:    p.notHitler,
			Voted:        g.phase == PhaseVote && g.votes[i] >= 0,
		}
		switch g.phase {
		case PhaseNominate:
			pv.CanPick = g.eligible(i)
		case PhasePower:
			pv.CanPick = g.power != PowerPeek && g.canTarget(i)
		}
		if g.knowsRole(me, i) {
			pv.Role = p.role
			pv.Party = p.party()
		}
		if party, ok := knownParty[i]; ok {
			pv.KnownParty = party
		}
		v.Players = append(v.Players, pv)
	}

	if me >= 0 {
		if g.phase == PhaseVote {
			v.MyVote = g.votes[me]
		}
		if (g.phase == PhasePresident && me == g.president) || ((g.phase == PhaseChancellor || g.phase == PhaseVeto) && me == g.chancellor) {
			v.Hand = append([]string(nil), g.hand...)
		}
		if g.phase == PhasePower && g.power == PowerPeek && me == g.president && len(g.seen[me]) > 0 {
			lastSeen := g.seen[me][len(g.seen[me])-1]
			if lastSeen.Kind == "peek" {
				v.PeekCards = append([]string(nil), lastSeen.Policies...)
			}
		}
		v.CanVeto = g.phase == PhaseChancellor && me == g.chancellor && g.fascist >= vetoUnlockFrom && !g.noVeto
	}

	if g.lastVote != nil {
		v.LastVote = &VoteSummary{
			Round:      g.lastVote.Round,
			President:  g.lastVote.President,
			Chancellor: g.lastVote.Chancellor,
			Votes:      append([]int(nil), g.lastVote.Votes...),
		}
	}

	for _, r := range g.history {
		cp := r
		cp.Votes = append([]int(nil), r.Votes...)
		if !g.IsFinished() {
			cp.Drawn = nil
			cp.Passed = nil
			cp.Peeked = nil
			cp.InvestigatedParty = ""
		} else {
			cp.Drawn = append([]string(nil), r.Drawn...)
			cp.Passed = append([]string(nil), r.Passed...)
			cp.Peeked = append([]string(nil), r.Peeked...)
		}
		v.History = append(v.History, cp)
	}
	if g.IsFinished() {
		v.Standings = g.Standings()
	}
	return v
}

func (g *Game) isOutside(id string, isSpectator bool) bool {
	seat := g.seatOf(id)
	return isSpectator || seat < 0 || g.players[seat].dead
}

func (g *Game) inSilentSession(id string) bool {
	if g.phase != PhasePresident && g.phase != PhaseChancellor && g.phase != PhaseVeto {
		return false
	}
	seat := g.seatOf(id)
	return seat >= 0 && (seat == g.president || seat == g.chancellor)
}

// ChatChannels implements game.ChatPolicy.
// Sitting President and Chancellor cannot speak during Legislative Session.
func (g *Game) ChatChannels(id string, isSpectator bool) []game.ChatChannel {
	if g.IsFinished() {
		return []game.ChatChannel{{ID: ChanPublic, Label: "전체"}}
	}
	if g.isOutside(id, isSpectator) {
		return []game.ChatChannel{{ID: ChanGhost, Label: "사망·관전"}}
	}
	if g.inSilentSession(id) {
		return nil
	}
	return []game.ChatChannel{{ID: ChanPublic, Label: "전체"}}
}

// ChatSend implements game.ChatPolicy.
func (g *Game) ChatSend(id string, isSpectator bool, requested string) (string, error) {
	if !g.IsFinished() && !g.isOutside(id, isSpectator) && g.inSilentSession(id) {
		return "", errors.New("입법 회기 중에는 대통령과 수상은 대화할 수 없습니다")
	}
	chans := g.ChatChannels(id, isSpectator)
	if len(chans) == 0 {
		return "", errors.New("지금은 채팅을 보낼 수 없습니다")
	}
	ch := chans[0].ID
	if requested != "" && requested != ch {
		return "", errors.New("지금은 그 채널에 쓸 수 없습니다")
	}
	return ch, nil
}

// ChatVisible implements game.ChatPolicy.
func (g *Game) ChatVisible(id string, isSpectator bool, channel string) bool {
	if channel != ChanGhost {
		return true
	}
	return g.IsFinished() || g.isOutside(id, isSpectator)
}

// ReactionsAllowed implements game.ChatPolicy.
func (g *Game) ReactionsAllowed(id string, isSpectator bool) bool {
	if g.IsFinished() {
		return true
	}
	if g.isOutside(id, isSpectator) {
		return false
	}
	return !g.inSilentSession(id)
}
