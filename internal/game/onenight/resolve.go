package onenight

import (
	"fmt"
	"sort"
	"strings"
)

// final is one seat's identity once the night is over.
type final struct {
	card       string // role on the card held (after transformations)
	ability    string // card role, or the role an artifact turned it into
	team       string
	wolf       bool // counts as a werewolf
	vamp       bool // counts as a vampire
	traitor    bool
	vampMarked bool
}

func (g *Game) finals() []final {
	out := make([]final, g.n)
	for _, p := range g.players {
		f := final{card: g.cardAt(p.Seat).eff()}
		f.ability = f.card
		art := artifactRole(p.Artifact)
		if art != "" {
			f.ability = art
		}
		f.vampMarked = art == "" && p.Mark == MarkVampire
		f.wolf = !f.vampMarked && isWerewolfRole(f.ability)
		f.vamp = f.vampMarked || isVampireRole(f.ability)
		f.traitor = p.Mark == MarkTraitor || p.Artifact == ArtDagger
		out[p.Seat] = f
	}
	// The cursed turns werewolf if any werewolf voted for them.
	for s := range out {
		if out[s].ability != RoleCursed || out[s].vampMarked {
			continue
		}
		for _, v := range g.players {
			if v.Voted && v.Vote == s && out[v.Seat].wolf {
				out[s].wolf = true
			}
		}
	}
	anyVamp := false
	for _, f := range out {
		anyVamp = anyVamp || f.vamp
	}
	for s := range out {
		f := &out[s]
		switch {
		case f.wolf:
			f.team = TeamWolf
		case f.vamp:
			f.team = TeamVampire
		case f.ability == RoleMinion || f.ability == RoleSquire:
			f.team = TeamWolf
		case f.ability == RoleServant:
			if anyVamp {
				f.team = TeamVampire
			} else {
				f.team = TeamVillage
			}
		case f.ability == RoleTanner || f.ability == RoleApprenticeTanner:
			f.team = TeamTanner
		case f.ability == RoleAssassin || f.ability == RoleApprenticeAssassin:
			f.team = TeamAssassin
		default:
			f.team = TeamVillage
		}
	}
	return out
}

// resolve counts the votes, kills, chains hunters and lovers, and scores.
func (g *Game) resolve() {
	fs := g.finals()
	n := g.n
	votes := make([]int, n)
	for _, p := range g.players {
		if p.Voted && p.Vote >= 0 {
			votes[p.Vote]++
		}
	}
	anyWolf, anyVamp := false, false
	for _, f := range fs {
		anyWolf = anyWolf || f.wolf
		anyVamp = anyVamp || f.vamp
	}
	g.epic = anyWolf && anyVamp

	protected := make([]bool, n)
	for _, p := range g.players {
		if p.Voted && fs[p.Seat].ability == RoleBodyguard {
			protected[p.Vote] = true
		}
	}
	immune := func(s int) bool {
		if protected[s] || fs[s].ability == RolePrince {
			return true
		}
		if fs[s].ability == RoleMaster {
			for _, v := range g.players {
				if v.Voted && v.Vote == s && fs[v.Seat].vamp {
					return true
				}
			}
		}
		return false
	}

	kill := func(s int, cause string) {
		if !g.players[s].Dead {
			g.players[s].Dead = true
			g.players[s].DeathCause = cause
		}
	}

	// Candidates: seats with votes who can die by vote, highest first.
	var cands []int
	for s := 0; s < n; s++ {
		if votes[s] > 0 && !immune(s) {
			cands = append(cands, s)
		}
	}
	sort.SliceStable(cands, func(i, j int) bool { return votes[cands[i]] > votes[cands[j]] })
	group := func(from int) []int {
		if from >= len(cands) {
			return nil
		}
		v := votes[cands[from]]
		var out []int
		for i := from; i < len(cands) && votes[cands[i]] == v; i++ {
			out = append(out, cands[i])
		}
		return out
	}
	allOne := true
	for s := 0; s < n; s++ {
		allOne = allOne && votes[s] == 1
	}
	if g.epic {
		if allOne {
			for _, s := range cands {
				kill(s, "vote")
			}
		} else if top := group(0); len(top) > 0 {
			for _, s := range top {
				kill(s, "vote")
			}
			if len(top) == 1 {
				for _, s := range group(1) {
					kill(s, "vote")
				}
			}
		}
	} else if top := group(0); len(top) > 0 && votes[top[0]] >= 2 {
		for _, s := range top {
			kill(s, "vote")
		}
	}

	// Hunters and lovers, until nothing changes.
	for changed := true; changed; {
		changed = false
		for _, p := range g.players {
			if p.Dead && fs[p.Seat].ability == RoleHunter && p.Voted {
				t := p.Vote
				if !g.players[t].Dead && !immune(t) {
					kill(t, "hunter")
					changed = true
				}
			}
		}
		loverDead := false
		for _, p := range g.players {
			loverDead = loverDead || (p.Dead && p.Mark == MarkLove)
		}
		if loverDead {
			for _, p := range g.players {
				if !p.Dead && p.Mark == MarkLove {
					kill(p.Seat, "love")
					changed = true
				}
			}
		}
	}

	g.score(fs)
	g.finishLog(fs, votes)
}

// score decides each seat's win.
func (g *Game) score(fs []final) {
	dead := func(s int) bool { return g.players[s].Dead }
	anyWolf, anyVamp, wolfDied, vampDied, tannerDied, nobodyDied := false, false, false, false, false, true
	helpers, helperDied, villagers := false, false, false
	for s, f := range fs {
		anyWolf = anyWolf || f.wolf
		anyVamp = anyVamp || f.vamp
		if dead(s) {
			nobodyDied = false
			wolfDied = wolfDied || f.wolf
			vampDied = vampDied || f.vamp
			tannerDied = tannerDied || (f.team == TeamTanner && f.ability == RoleTanner)
		}
		if f.team == TeamWolf && !f.wolf {
			helpers = true
			helperDied = helperDied || dead(s)
		}
		villagers = villagers || f.team == TeamVillage
	}

	var villageWin, wolfWin, vampWin bool
	switch {
	case g.epic && !villagers:
		wolfWin = !wolfDied && !tannerDied
		vampWin = !vampDied && !tannerDied
	case g.epic:
		villageWin = wolfDied && vampDied
		wolfWin = vampDied && !wolfDied && !tannerDied
		vampWin = wolfDied && !vampDied && !tannerDied
	case anyWolf || anyVamp:
		villageWin = wolfDied || vampDied
		wolfWin = anyWolf && !wolfDied && !tannerDied
		vampWin = anyVamp && !vampDied && !tannerDied
	case helpers:
		// Only a minion or squire among the players.
		villageWin = nobodyDied || helperDied
		wolfWin = !nobodyDied && !helperDied && !tannerDied
	default:
		villageWin = nobodyDied
	}

	teamWin := map[string]bool{TeamVillage: villageWin, TeamWolf: wolfWin, TeamVampire: vampWin}
	assassinMarkDied := false
	for _, p := range g.players {
		assassinMarkDied = assassinMarkDied || (p.Dead && p.Mark == MarkAssassin)
	}
	for s, f := range fs {
		p := g.players[s]
		win := teamWin[f.team]
		switch f.ability {
		case RoleTanner:
			if f.team == TeamTanner {
				win = dead(s)
			}
		case RoleApprenticeTanner:
			if f.team == TeamTanner {
				hasTanner, tDied := false, false
				for o, of := range fs {
					if o != s && of.team == TeamTanner && of.ability == RoleTanner {
						hasTanner = true
						tDied = tDied || dead(o)
					}
				}
				if hasTanner {
					win = tDied
				} else {
					win = dead(s)
				}
			}
		case RoleAssassin:
			if f.team == TeamAssassin {
				win = assassinMarkDied
			}
		case RoleApprenticeAssassin:
			if f.team == TeamAssassin {
				hasA, aDied := false, false
				for o, of := range fs {
					if o != s && of.team == TeamAssassin && of.ability == RoleAssassin {
						hasA = true
						aDied = aDied || dead(o)
					}
				}
				if hasA {
					win = aDied
				} else {
					win = assassinMarkDied
				}
			}
		}
		if f.traitor && f.team != TeamTanner && f.team != TeamAssassin {
			mates, mateDied := 0, false
			for o, of := range fs {
				if o != s && of.team == f.team {
					mates++
					mateDied = mateDied || dead(o)
				}
			}
			if mates > 0 {
				win = !dead(s) && mateDied
			}
		}
		if p.Voted && g.players[p.Vote].Mark == MarkDisease {
			win = false
		}
		p.Winner = win
	}

	g.results = nil
	votes := make([]int, g.n)
	for _, p := range g.players {
		if p.Voted {
			votes[p.Vote]++
		}
	}
	for s, f := range fs {
		p := g.players[s]
		v := -1
		if p.Voted {
			v = p.Vote
		}
		g.results = append(g.results, SeatResult{
			Seat: s, Dealt: p.Dealt, Final: f.card, Team: f.team, Mark: p.Mark, Artifact: p.Artifact,
			Vote: v, Votes: votes[s], Dead: p.Dead, Cause: p.DeathCause, Winner: p.Winner, Traitor: f.traitor,
		})
	}
	g.phase = PhaseDone
	g.finished = true
	g.order, g.acts = nil, nil

	var winTeams []string
	label := map[string]string{TeamVillage: "마을 팀", TeamWolf: "늑대 팀", TeamVampire: "뱀파이어 팀"}
	for _, t := range []string{TeamVillage, TeamWolf, TeamVampire} {
		if teamWin[t] && hasTeam(fs, t) {
			winTeams = append(winTeams, label[t])
		}
	}
	var solo []string
	for s, f := range fs {
		if g.players[s].Winner && (f.team == TeamTanner || f.team == TeamAssassin || (f.traitor && f.team != TeamTanner && f.team != TeamAssassin)) {
			solo = append(solo, g.players[s].Name)
		}
	}
	switch {
	case len(winTeams) > 0 && len(solo) > 0:
		g.winReason = fmt.Sprintf("🏆 %s 승리 · 단독 승리: %s", strings.Join(winTeams, ", "), joinNames(solo))
	case len(winTeams) > 0:
		g.winReason = fmt.Sprintf("🏆 %s 승리!", strings.Join(winTeams, ", "))
	case len(solo) > 0:
		g.winReason = fmt.Sprintf("🏆 단독 승리: %s", joinNames(solo))
	default:
		g.winReason = "아무도 이기지 못했습니다"
	}
}

func hasTeam(fs []final, team string) bool {
	for _, f := range fs {
		if f.team == team {
			return true
		}
	}
	return false
}

func (g *Game) finishLog(fs []final, votes []int) {
	var parts []string
	for s, v := range votes {
		if v > 0 {
			parts = append(parts, fmt.Sprintf("%s %d표", g.players[s].Name, v))
		}
	}
	g.addLog("🗳️ 투표 결과: " + strings.Join(parts, ", "))
	if g.epic {
		g.addLog("⚔️ 늑대인간과 뱀파이어가 모두 있어 정상결전 규칙으로 처형했습니다.")
	}
	cause := map[string]string{"vote": "처형", "hunter": "사냥꾼의 화살", "love": "사랑의 표식"}
	any := false
	for s, p := range g.players {
		if p.Dead {
			any = true
			g.addLog(fmt.Sprintf("💀 %s 사망 (%s) — %s", p.Name, cause[p.DeathCause], roleName(fs[s].card)))
		}
	}
	if !any {
		g.addLog("🕊️ 아무도 죽지 않았습니다.")
	}
	g.addLog(g.winReason)
}
