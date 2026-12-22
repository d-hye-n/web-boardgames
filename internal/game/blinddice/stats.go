package blinddice

import (
	"strconv"

	"webboardgames/internal/game"
)

// Stats implements game.StatsProvider.
func (g *Game) Stats() []game.Stat {
	score := game.Stat{Kind: game.StatLines, Title: "점수 변화", XName: "라운드", Unit: "점"}
	picks := game.Stat{Kind: game.StatTable, Title: "상대 차례에 낸 눈",
		Labels: []string{"플레이어", "1", "2", "3", "4", "5", "6"},
		Note:   "상대를 방해하려고 어떤 눈을 몇 번 냈는지입니다."}
	for i, p := range g.players {
		var faces [6]int
		for _, r := range g.history {
			if r.MainID != p.ID {
				for _, f := range r.OppPicks {
					faces[f-1]++
				}
			}
		}
		row := []string{p.Name}
		for _, n := range faces {
			row = append(row, strconv.Itoa(n))
		}
		picks.Rows = append(picks.Rows, row)
		score.Series = append(score.Series, game.StatSeries{Name: p.Name, Values: game.Floats(g.totals[i])})
	}
	for i := range g.totals[0] {
		score.Labels = append(score.Labels, strconv.Itoa(i+1))
	}
	return []game.Stat{score, picks}
}
