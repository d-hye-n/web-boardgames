package wallgo

import (
	"strconv"

	"webboardgames/internal/game"
)

// Stats implements game.StatsProvider.
func (g *Game) Stats() []game.Stat {
	line := game.Stat{Kind: game.StatLines, Title: "먼저 닿는 칸", XName: "수", Unit: "칸"}
	for i := range g.first {
		line.Labels = append(line.Labels, strconv.Itoa(i))
	}
	table := game.Stat{Kind: game.StatTable, Title: "플레이 기록",
		Labels: []string{"플레이어", "땅", "가장 큰 땅", "세운 벽", "움직인 칸", "벽 부수기"}}
	for s, p := range g.p {
		walls, steps, broke := 0, 0, "-"
		if g.start.mayBreak(s) {
			broke = "안 씀"
		}
		for i, m := range g.moves {
			if m.Seat != s || m.From < 0 {
				continue
			}
			walls++
			dx, dy := m.From%Size-m.To%Size, m.From/Size-m.To/Size
			steps += max(dx, -dx) + max(dy, -dy)
			if m.Break >= 0 {
				broke = strconv.Itoa(i+1) + "번째 수"
			}
		}
		values := make([]float64, len(g.first))
		for i, v := range g.first {
			values[i] = float64(v[s])
		}
		line.Series = append(line.Series, game.StatSeries{Name: p.Name, Values: values})
		all, largest := g.pos.land(s)
		table.Rows = append(table.Rows, []string{p.Name, strconv.Itoa(all), strconv.Itoa(largest), strconv.Itoa(walls), strconv.Itoa(steps), broke})
	}
	return []game.Stat{line, table}
}
