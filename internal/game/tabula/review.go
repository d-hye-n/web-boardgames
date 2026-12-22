package tabula

import (
	"fmt"
	"strings"
)

// ReviewEntry is one secret action or vote, kept for the review after the game.
type ReviewEntry struct {
	Day  int    `json:"day"`
	Kind string `json:"kind"` // night | vote
	Text string `json:"text"`
}

func (g *Game) addReview(kind, format string, a ...any) {
	g.review = append(g.review, ReviewEntry{Day: g.day, Kind: kind, Text: fmt.Sprintf(format, a...)})
}

// reviewName is a player with the role held right now (roles can change).
func (g *Game) reviewName(seat int) string {
	p := g.players[seat]
	m := roleMeta(p.Role)
	return fmt.Sprintf("%s(%s %s)", p.Name, m.Icon, m.Name)
}

func (g *Game) reviewAttack(result string) {
	g.addReview("night", "🐺 습격 대상: %s — %s", g.reviewName(g.wolfVictim), result)
}

// reviewNight records everyone's choices tonight. Called before the night is
// resolved, while every role is still the one that made the choice.
func (g *Game) reviewNight() {
	pick := func(seat, target int, verb string) {
		if seat >= 0 && target >= 0 {
			g.addReview("night", "%s → %s %s", g.reviewName(seat), g.reviewName(target), verb)
		}
	}
	if g.day == 1 && g.cupidPair[0] >= 0 {
		if s := g.roleSeatAny(RoleCupid); s >= 0 {
			g.addReview("night", "%s → %s, %s 연인으로 연결", g.reviewName(s), g.reviewName(g.cupidPair[0]), g.reviewName(g.cupidPair[1]))
		}
	}
	for _, p := range g.players {
		if t, ok := g.wolfVotes[p.Seat]; ok {
			pick(p.Seat, t, "습격 선택")
		}
	}
	pick(g.aliveRoleSeat(RoleBodyguard), g.guardTarget, "보호")
	for _, p := range g.players {
		if t, ok := g.seerTargets[p.Seat]; ok {
			pick(p.Seat, t, "조사: "+lookResult(g.players[t].Role))
		}
	}
	pick(g.aliveRoleSeat(RoleDarkSeer), g.darkTarget, "조사")
	pick(g.aliveRoleSeat(RoleShamanWolf), g.shamanTarget, "직업 확인")
	pick(g.santaHolder, g.santaTarget, "산타 카드로 확인")
	pick(g.aliveRoleSeat(RoleOwl), g.owlTarget, "결선 후보로 지목")
	pick(g.aliveRoleSeat(RoleMytho), g.mythoTarget, "복사")
	pick(g.aliveRoleSeat(RoleWitch), g.witchPoison, "독약 사용")
	if g.twoChosen {
		pick(g.aliveRoleSeat(RoleTwoFaced), g.twoTarget, "처치")
	}
}

// reviewVotes records who chose whom.
func (g *Game) reviewVotes(title string, votes map[int]int) {
	var lines []string
	for _, p := range g.players {
		t, ok := votes[p.Seat]
		if !ok {
			continue
		}
		name := "기권"
		if t >= 0 {
			name = g.players[t].Name
		}
		lines = append(lines, p.Name+" → "+name)
	}
	if len(lines) == 0 {
		lines = append(lines, "아무도 고르지 않음")
	}
	g.addReview("vote", "%s: %s", title, strings.Join(lines, " · "))
}
