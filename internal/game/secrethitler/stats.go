package secrethitler

import (
	"fmt"
	"strings"

	"webboardgames/internal/game"
)

func roleLabel(role string) string {
	switch role {
	case RoleLiberal:
		return "자유주의자"
	case RoleFascist:
		return "파시스트"
	case RoleHitler:
		return "히틀러"
	default:
		return role
	}
}

func policyShortList(policies []string) string {
	if len(policies) == 0 {
		return "-"
	}
	parts := make([]string, len(policies))
	for i, p := range policies {
		if p == PolicyLiberal {
			parts[i] = "자유"
		} else {
			parts[i] = "파시"
		}
	}
	return strings.Join(parts, "·")
}

// Stats implements game.StatsProvider, exposing player summaries and full legislative truth.
func (g *Game) Stats() []game.Stat {
	n := len(g.players)
	presCount := make([]int, n)
	chancCount := make([]int, n)
	jaCount := make([]int, n)
	voteTotal := make([]int, n)
	libEnacted := make([]int, n)
	fasEnacted := make([]int, n)

	for _, r := range g.history {
		for seat, v := range r.Votes {
			if seat < n && v >= 0 {
				voteTotal[seat]++
				if v == 1 {
					jaCount[seat]++
				}
			}
		}
		if r.Elected {
			presCount[r.President]++
			chancCount[r.Chancellor]++
			switch r.Enacted {
			case PolicyLiberal:
				libEnacted[r.Chancellor]++
			case PolicyFascist:
				fasEnacted[r.Chancellor]++
			}
		}
	}

	summary := game.Stat{
		Kind:   game.StatTable,
		Title:  "플레이어별 요약",
		Labels: []string{"플레이어", "역할", "대통령 선출", "수상 선출", "Ja! 투표", "제정한 법률", "상태"},
	}
	for i, p := range g.players {
		status := "생존"
		if p.dead {
			status = fmt.Sprintf("%d라운드 처형", p.deathRound)
		}
		summary.Rows = append(summary.Rows, []string{
			p.name,
			roleLabel(p.role),
			fmt.Sprintf("%d회", presCount[i]),
			fmt.Sprintf("%d회", chancCount[i]),
			fmt.Sprintf("%d/%d", jaCount[i], voteTotal[i]),
			fmt.Sprintf("자유 %d · 파시 %d", libEnacted[i], fasEnacted[i]),
			status,
		})
	}

	truth := game.Stat{
		Kind:   game.StatTable,
		Title:  "입법 진실 기록",
		Labels: []string{"라운드", "정부 (대통령 → 수상)", "뽑은 3장", "넘긴 2장", "결과"},
		Note:   "게임이 끝난 뒤에만 모든 정부의 실제 뽑은 법률과 넘긴 법률이 공개됩니다.",
	}
	for _, r := range g.history {
		if !r.Elected && r.ChaosPolicy == "" {
			continue
		}
		gov := fmt.Sprintf("%s → %s", g.name(r.President), g.name(r.Chancellor))
		result := ""
		switch {
		case r.ChaosPolicy == PolicyLiberal:
			result = "혼란: 자유주의 제정"
		case r.ChaosPolicy == PolicyFascist:
			result = "혼란: 파시스트 제정"
		case r.Vetoed:
			result = "거부권 (2장 폐기)"
		case r.Enacted == PolicyLiberal:
			result = "자유주의 제정"
		case r.Enacted == PolicyFascist:
			result = "파시스트 제정"
		default:
			result = "정부 출범 (종료)"
		}
		truth.Rows = append(truth.Rows, []string{
			fmt.Sprintf("%dR", r.Round),
			gov,
			policyShortList(r.Drawn),
			policyShortList(r.Passed),
			result,
		})
	}

	return []game.Stat{summary, truth}
}
