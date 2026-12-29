package tabula

import (
	"errors"

	"webboardgames/internal/game"
)

// Chat channels.
const (
	ChanPublic = "public"
	ChanWolf   = "wolf"
	ChanLovers = "lovers"
	ChanGhost  = "ghost"
)

func (g *Game) isDayChatPhase() bool {
	return g.phase == PhaseDay || g.phase == PhaseDefense || g.phase == PhaseNominate || g.phase == PhaseVote
}

// ChatChannels implements game.ChatPolicy.
func (g *Game) ChatChannels(senderID string, isSpectator bool) []game.ChatChannel {
	if g.finished {
		return []game.ChatChannel{{ID: ChanPublic, Label: "전체"}}
	}
	if isSpectator {
		return []game.ChatChannel{{ID: ChanGhost, Label: "유령(관전)"}}
	}
	seat := g.seatOf(senderID)
	if seat >= 0 && !g.players[seat].Alive && g.isVoter(seat) {
		// A revealed dead-alive keeps the day's public chat, but never the
		// ghosts' (that would feed the living what the dead know).
		if g.isDayChatPhase() {
			return []game.ChatChannel{{ID: ChanPublic, Label: "전체"}}
		}
		return nil
	}
	if seat < 0 || !g.players[seat].Alive {
		return []game.ChatChannel{{ID: ChanGhost, Label: "유령"}}
	}
	p := g.players[seat]
	if g.isDayChatPhase() {
		return []game.ChatChannel{{ID: ChanPublic, Label: "전체"}}
	}
	var out []game.ChatChannel
	if g.phase == PhaseNight && isWolfTeam(p.Role) {
		out = append(out, game.ChatChannel{ID: ChanWolf, Label: "늑대"})
	}
	if g.phase == PhaseNight && p.Lover >= 0 {
		out = append(out, game.ChatChannel{ID: ChanLovers, Label: "연인"})
	}
	return out
}

// ChatSend implements game.ChatPolicy.
func (g *Game) ChatSend(senderID string, isSpectator bool, requested string) (string, error) {
	chans := g.ChatChannels(senderID, isSpectator)
	if len(chans) == 0 {
		return "", errors.New("지금은 채팅을 보낼 수 없는 시간입니다")
	}
	if requested == "" {
		return chans[0].ID, nil
	}
	for _, c := range chans {
		if c.ID == requested {
			return c.ID, nil
		}
	}
	// Never reroute: a wolf message typed at night and arriving after dawn
	// must not land in public chat.
	return "", errors.New("그 채널은 지금 닫혀 있습니다. 메시지를 보내지 않았습니다")
}

// ChatVisible implements game.ChatPolicy.
// Spectators see ONLY public and ghost chat during play (never wolf/lovers).
// Living players NEVER see ghost chat.
func (g *Game) ChatVisible(viewerID string, isSpectator bool, channel string) bool {
	if g.finished || channel == "" || channel == ChanPublic {
		return true
	}
	if isSpectator {
		return channel == ChanGhost
	}
	seat := g.seatOf(viewerID)
	if seat < 0 {
		return channel == ChanGhost
	}
	p := g.players[seat]
	switch channel {
	case ChanGhost:
		return !p.Alive && !g.isVoter(seat)
	case ChanWolf:
		return isWolfTeam(p.Role)
	case ChanLovers:
		return p.Lover >= 0
	default:
		return false
	}
}

// ReactionsAllowed implements game.ChatPolicy.
// Only living players during day phases may send reactions (prevents secret signaling).
func (g *Game) ReactionsAllowed(senderID string, isSpectator bool) bool {
	if g.finished {
		return true
	}
	if isSpectator {
		return false
	}
	seat := g.seatOf(senderID)
	return seat >= 0 && g.isVoter(seat) && g.isDayChatPhase()
}

// PlayerView is one player's sanitized view in Snapshot.
type PlayerView struct {
	Seat        int    `json:"seat"`
	ID          string `json:"id"`
	Name        string `json:"name"`
	Alive       bool   `json:"alive"`
	DeathDay    int    `json:"deathDay,omitempty"`
	Role        string `json:"role,omitempty"`
	RoleName    string `json:"roleName,omitempty"`
	RoleIcon    string `json:"roleIcon,omitempty"`
	Team        string `json:"team,omitempty"`
	IsCandidate bool   `json:"isCandidate,omitempty"`
	VoteCount   int    `json:"voteCount,omitempty"`
	Winner      bool   `json:"winner,omitempty"`
}

// WolfPick shows wolves what each pack member chose tonight.
type WolfPick struct {
	Name   string `json:"name"`
	Target int    `json:"target"`
}

// ActionPrompt describes the secret interactive choice a viewer owes right now.
type ActionPrompt struct {
	Kind     string `json:"kind"` // wolf|seer|dark|shaman|guard|owl|mytho|santa|portrait|skull|necro|twofaced|cupid|witch|hunter|nominate|vote
	Label    string `json:"label"`
	Targets  []int  `json:"targets"`
	Multi    int    `json:"multi,omitempty"` // 2 for cupid
	Chosen   []int  `json:"chosen,omitempty"`
	Optional bool   `json:"optional,omitempty"` // may pass (sends target -1)
	Done     bool   `json:"done,omitempty"`     // already answered tonight (pass included)
}

// Snapshot is the viewer-specific state serialized to the client.
type Snapshot struct {
	GameID         string           `json:"gameId"`
	Phase          string           `json:"phase"`
	Day            int              `json:"day"`
	Finished       bool             `json:"finished"`
	WinTeam        string           `json:"winTeam,omitempty"`
	WinReason      string           `json:"winReason,omitempty"`
	IsSpectator    bool             `json:"isSpectator"`
	MySeat         int              `json:"mySeat"`
	MyRole         *RoleMeta        `json:"myRole,omitempty"`
	MyAlive        bool             `json:"myAlive"`
	MyLoverName    string           `json:"myLoverName,omitempty"`
	MyVoter        bool             `json:"myVoter"`
	MyTrigger      *bool            `json:"myTrigger,omitempty"` // portrait/avenger: use the death power
	MyPowerUsed    bool             `json:"myPowerUsed,omitempty"`
	WillsOpen      bool             `json:"willsOpen,omitempty"`
	MyWill         string           `json:"myWill,omitempty"`
	SantaHolder    int              `json:"santaHolder"`
	PortraitHolder int              `json:"portraitHolder"`
	SkullHolder    int              `json:"skullHolder"`
	WolfTeamNames  []string         `json:"wolfTeamNames,omitempty"`
	WolfPicks      []WolfPick       `json:"wolfPicks,omitempty"`
	WitchVictim    string           `json:"witchVictim,omitempty"`
	WitchHealLeft  bool             `json:"witchHealLeft,omitempty"`
	WitchPoisLeft  bool             `json:"witchPoisLeft,omitempty"`
	SkipCount      int              `json:"skipCount"`
	SkipNeed       int              `json:"skipNeed"`
	SkipMine       bool             `json:"skipMine"`
	ChangedDay     bool             `json:"changedDay,omitempty"` // I changed today's clock already
	Candidates     []int            `json:"candidates,omitempty"`
	OwlMarked      int              `json:"owlMarked"`
	Players        []PlayerView     `json:"players"`
	Clues          []Clue           `json:"clues,omitempty"`
	PublicLog      []PublicLogEntry `json:"publicLog"`
	Prompts        []ActionPrompt   `json:"prompts,omitempty"`
	RoleCatalog    []RoleMeta       `json:"roleCatalog"`
	Options        Options          `json:"options"`
	Standings      []game.Standing  `json:"standings,omitempty"`
	Review         []ReviewEntry    `json:"review,omitempty"` // only once the game is over
}

// Snapshot implements game.Game with strict privacy for spectators and players.
func (g *Game) Snapshot(viewerID string, _ bool) any {
	seat := g.seatOf(viewerID)
	isSpec := seat < 0
	var me *Player
	if !isSpec {
		me = g.players[seat]
	}

	// Tally visible votes/nominations only when resolved or to show voter counts.
	players := make([]PlayerView, len(g.players))
	for i, p := range g.players {
		pv := PlayerView{
			Seat:        p.Seat,
			ID:          p.ID,
			Name:        p.Name,
			Alive:       p.Alive,
			DeathDay:    p.DeathDay,
			IsCandidate: (g.phase == PhaseDefense || g.phase == PhaseVote) && len(g.candidates) > 0 && g.isCandidate(p.Seat),
			Winner:      g.finished && g.winners[p.Seat],
		}
		showRole := g.finished || (me != nil && p.Seat == me.Seat) || (g.opts.RevealOnDeath && !p.Alive) || p.Revealed
		if showRole {
			m := roleMeta(p.Role)
			pv.Role = m.ID
			pv.RoleName = m.Name
			pv.RoleIcon = m.Icon
			pv.Team = m.Team
		}
		players[i] = pv
	}

	snap := Snapshot{
		GameID:         GameID,
		Phase:          g.phase,
		Day:            g.day,
		Finished:       g.finished,
		WinTeam:        g.winTeam,
		WinReason:      g.winReason,
		IsSpectator:    isSpec,
		MySeat:         seat,
		OwlMarked:      g.owlMarked,
		SantaHolder:    g.santaHolder,
		PortraitHolder: g.portraitHolder,
		SkullHolder:    g.skullHolder,
		WillsOpen:      g.willsOpen(),
		SkipCount:      len(g.skipReady),
		SkipNeed:       g.voterCount()/2 + 1,
		Candidates:     g.candidates,
		Players:        players,
		PublicLog:      g.publicLog,
		RoleCatalog:    AllRoles,
		Options:        g.opts,
	}

	if g.finished {
		snap.Standings = g.Standings()
		snap.Review = g.review
	}
	if me != nil {
		m := roleMeta(me.Role)
		snap.MyRole = &m
		snap.MyAlive = me.Alive
		snap.MyVoter = g.isVoter(me.Seat)
		snap.MyWill = me.Will
		if me.Role == RolePortrait || me.Role == RoleAvenger {
			on := me.Trigger
			snap.MyTrigger = &on
		}
		snap.MyPowerUsed = me.PowerUsed
		snap.SkipMine = g.skipReady[me.Seat]
		snap.ChangedDay = g.changedDay[me.Seat]
		snap.Clues = me.Clues
		if me.Lover >= 0 {
			snap.MyLoverName = g.players[me.Lover].Name
		}
		if isWolfTeam(me.Role) {
			for _, o := range g.players {
				if isWolfTeam(o.Role) {
					snap.WolfTeamNames = append(snap.WolfTeamNames, o.Name)
				}
			}
			if g.phase == PhaseNight {
				for _, o := range g.players {
					if t, ok := g.wolfVotes[o.Seat]; ok && isWolfTeam(o.Role) {
						snap.WolfPicks = append(snap.WolfPicks, WolfPick{Name: o.Name, Target: t})
					}
				}
			}
		}
		if me.Role == RoleWitch {
			snap.WitchHealLeft = me.WitchHealLeft
			snap.WitchPoisLeft = me.WitchPoisLeft
			if g.phase == PhaseWitch && me.WitchHealLeft && g.wolfVictim >= 0 {
				snap.WitchVictim = g.players[g.wolfVictim].Name
			}
		}
		snap.Prompts = g.buildPrompts(me)
	}
	return snap
}

func (g *Game) buildPrompts(p *Player) []ActionPrompt {
	if g.finished {
		return nil
	}
	var out []ActionPrompt
	livingExcept := func(exclude int) []int {
		var ts []int
		for _, o := range g.players {
			if o.Alive && o.Seat != exclude {
				ts = append(ts, o.Seat)
			}
		}
		return ts
	}
	livingNonWolves := func() []int {
		var ts []int
		for _, o := range g.players {
			if o.Alive && !isWolfTeam(o.Role) {
				ts = append(ts, o.Seat)
			}
		}
		return ts
	}

	one := func(v int, ok bool) []int {
		if ok && v >= 0 {
			return []int{v}
		}
		return nil
	}

	switch g.phase {
	case PhaseNight:
		// The necromancer's call works from the grave too.
		if g.canNecro(p) {
			var chosen []int
			if g.necroChosen && g.necroUse {
				chosen = []int{1}
			}
			out = append(out, ActionPrompt{Kind: "necro", Label: "강령술: 오늘 밤 늑대에게 죽는 사람을 되살릴까요? (게임 중 1회)", Optional: true, Chosen: chosen, Done: g.necroChosen})
		}
		if !p.Alive {
			return out
		}
		if g.nightAttackActive() && isWolfTeam(p.Role) {
			v, ok := g.wolfVotes[p.Seat]
			ts := livingNonWolves()
			label := "습격할 생존자 선택"
			if p.Role == RoleTraitorWolf {
				ts = livingExcept(p.Seat)
				label = "습격할 생존자 선택 (동료 늑대를 고르면 그 늑대가 습격당합니다)"
			}
			out = append(out, ActionPrompt{Kind: "wolf", Label: label, Targets: ts, Chosen: one(v, ok)})
		}
		if g.seerNight() && p.Role == RoleDarkSeer {
			out = append(out, ActionPrompt{Kind: "dark", Label: "늑대인지 확인할 생존자 선택", Targets: livingExcept(p.Seat), Chosen: one(g.darkTarget, true)})
		}
		if g.canSanta(p) {
			out = append(out, ActionPrompt{Kind: "santa", Label: "🎅 산타 카드: 착한 아이인지 확인할 생존자 선택", Targets: livingExcept(p.Seat), Chosen: one(g.santaTarget, true)})
		}
		if g.canPortrait(p) {
			out = append(out, ActionPrompt{Kind: "portrait", Label: "초상화를 줄 생존자 선택 (모두에게 공개)", Targets: livingExcept(p.Seat), Chosen: one(g.portraitPick, true)})
		}
		if g.canSkull(p) {
			label := "☠️ 해골 패를 넘길 생존자 선택"
			if g.day == 1 {
				label = "해골 패를 놓을 생존자 선택 (모두에게 공개)"
			}
			out = append(out, ActionPrompt{Kind: "skull", Label: label, Targets: livingExcept(p.Seat), Chosen: one(g.skullPick, true)})
		}
		if g.canTwoFaced(p) {
			out = append(out, ActionPrompt{Kind: "twofaced", Label: "🌗 처치할 생존자 선택 (게임 중 1회)", Targets: livingExcept(p.Seat), Chosen: one(g.twoTarget, g.twoChosen), Optional: true, Done: g.twoChosen})
		}
		if g.day == 1 && p.Role == RoleCupid && g.cupidPair[0] < 0 {
			out = append(out, ActionPrompt{Kind: "cupid", Label: "연인으로 연결할 2명 선택", Targets: livingExcept(-1), Multi: 2})
		}
		if g.seerNight() && isSeerLike(p.Role) {
			var chosen []int
			if v, ok := g.seerTargets[p.Seat]; ok {
				chosen = []int{v}
			}
			out = append(out, ActionPrompt{Kind: "seer", Label: "조사할 생존자 선택", Targets: livingExcept(p.Seat), Chosen: chosen})
		}
		if p.Role == RoleShamanWolf {
			var chosen []int
			if g.shamanTarget >= 0 {
				chosen = []int{g.shamanTarget}
			}
			out = append(out, ActionPrompt{Kind: "shaman", Label: "직업을 엿볼 생존자 선택", Targets: livingExcept(p.Seat), Chosen: chosen})
		}
		if g.nightAttackActive() && p.Role == RoleBodyguard {
			var ts []int
			for _, o := range g.players {
				if o.Alive && o.Seat != p.Seat && o.Seat != p.LastGuard {
					ts = append(ts, o.Seat)
				}
			}
			var chosen []int
			if g.guardTarget >= 0 {
				chosen = []int{g.guardTarget}
			}
			out = append(out, ActionPrompt{Kind: "guard", Label: "보호할 생존자 선택", Targets: ts, Chosen: chosen})
		}
		if g.day > 1 && p.Role == RoleOwl {
			var chosen []int
			if g.owlTarget >= 0 {
				chosen = []int{g.owlTarget}
			}
			out = append(out, ActionPrompt{Kind: "owl", Label: "결선 후보에 올릴 생존자 선택", Targets: livingExcept(p.Seat), Chosen: chosen})
		}
		if g.day == 2 && p.Role == RoleMytho {
			var chosen []int
			if g.mythoTarget >= 0 {
				chosen = []int{g.mythoTarget}
			}
			out = append(out, ActionPrompt{Kind: "mytho", Label: "복사할 생존자 선택", Targets: livingExcept(p.Seat), Chosen: chosen})
		}
	case PhaseWitch:
		if p.Alive && p.Role == RoleWitch && !g.witchDone {
			var ts []int
			if p.WitchPoisLeft {
				ts = livingExcept(p.Seat)
			}
			out = append(out, ActionPrompt{Kind: "witch", Label: "마녀 약 사용", Targets: ts})
		}
	case PhaseHunter:
		if len(g.pendingHunters) > 0 && g.pendingHunters[0] == p.Seat {
			out = append(out, ActionPrompt{Kind: "hunter", Label: "동반 탈락시킬 생존자 선택", Targets: livingExcept(p.Seat)})
		}
	case PhaseNominate:
		if g.isVoter(p.Seat) {
			var chosen []int
			if v, ok := g.nominations[p.Seat]; ok {
				chosen = []int{v}
			}
			out = append(out, ActionPrompt{Kind: "nominate", Label: "결선 후보로 지목할 생존자 선택", Targets: livingExcept(p.Seat), Chosen: chosen})
		}
	case PhaseVote:
		if g.canVoteNow(p.Seat) {
			var ts []int
			for _, o := range g.players {
				if o.Alive && o.Seat != p.Seat && (len(g.candidates) == 0 || g.isCandidate(o.Seat)) {
					ts = append(ts, o.Seat)
				}
			}
			var chosen []int
			if v, ok := g.votes[p.Seat]; ok {
				chosen = []int{v}
			}
			out = append(out, ActionPrompt{Kind: "vote", Label: "처형할 플레이어 투표", Targets: ts, Chosen: chosen})
		}
	}
	return out
}
