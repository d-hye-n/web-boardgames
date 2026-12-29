package mancala

import (
	"strconv"

	"webboardgames/internal/game"
)

// Stats implements game.StatsProvider.
func (g *Game) Stats() []game.Stat {
	line := game.Stat{Kind: game.StatLines, Title: "창고의 돌", XName: "수", Unit: "개"}
	for i := range g.score {
		line.Labels = append(line.Labels, strconv.Itoa(i))
	}
	table := game.Stat{Kind: game.StatTable, Title: "플레이 기록",
		Labels: []string{"플레이어", "둔 수", "한 번 더", "잡기", "가장 크게 잡은 돌", "끝에 남아 가져간 돌"}}
	for s, p := range g.p {
		var moves, extra, takes, biggest int
		for _, m := range g.moves {
			if m.Seat != s {
				continue
			}
			moves++
			if m.Extra {
				extra++
			}
			if m.Captured > 1 {
				takes++
				biggest = max(biggest, m.Captured)
			}
		}
		values := make([]float64, len(g.score))
		for i, v := range g.score {
			values[i] = float64(v[s])
		}
		line.Series = append(line.Series, game.StatSeries{Name: p.Name, Values: values})
		table.Rows = append(table.Rows, []string{p.Name, strconv.Itoa(moves), strconv.Itoa(extra), strconv.Itoa(takes), strconv.Itoa(biggest), strconv.Itoa(g.kept[s])})
	}
	return []game.Stat{line, table}
}
