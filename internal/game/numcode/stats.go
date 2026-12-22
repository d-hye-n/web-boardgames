package numcode

import (
	"fmt"
	"strconv"

	"webboardgames/internal/game"
)

// Stats implements game.StatsProvider.
func (g *Game) Stats() []game.Stat {
	t := game.Stat{Kind: game.StatTable, Title: "추리 성적", Labels: []string{"플레이어", "추리", "정답", "적중률", "들킨 타일"},
		Note: "들킨 타일은 상대가 맞혀서 공개된 내 타일 수입니다."}
	for s, p := range g.players {
		tries, hits, caught := 0, 0, 0
		for _, r := range g.review {
			right := r.Num == r.Real
			if r.Seat == s {
				tries++
				if right {
					hits++
				}
			}
			if r.Target == s && right {
				caught++
			}
		}
		rate := "-"
		if tries > 0 {
			rate = fmt.Sprintf("%d%%", (hits*100+tries/2)/tries)
		}
		t.Rows = append(t.Rows, []string{p.Name, strconv.Itoa(tries), strconv.Itoa(hits), rate, strconv.Itoa(caught)})
	}
	return []game.Stat{t}
}
