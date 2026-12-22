package splendor

import (
	"strconv"

	"webboardgames/internal/game"
)

// Stats implements game.StatsProvider.
func (g *Game) Stats() []game.Stat {
	points := game.Stat{Kind: game.StatLines, Title: "점수 변화", XName: "라운드", Unit: "점"}
	cards := game.Stat{Kind: game.StatTable, Title: "산 카드", Labels: []string{"플레이어"},
		Note: "예약은 끝날 때까지 사지 못하고 들고 있던 카드입니다."}
	cards.Labels = append(cards.Labels, colorLabel[:5]...)
	cards.Labels = append(cards.Labels, "합계", "귀족", "예약")
	rounds := 0
	for i, p := range g.players {
		points.Series = append(points.Series, game.StatSeries{Name: p.Name, Values: game.Floats(g.pointsBy[i])})
		rounds = max(rounds, len(g.pointsBy[i]))
		row := []string{p.Name}
		for _, n := range p.Bonuses {
			row = append(row, strconv.Itoa(n))
		}
		cards.Rows = append(cards.Rows, append(row, strconv.Itoa(p.Cards), strconv.Itoa(p.Nobles), strconv.Itoa(len(p.Reserved))))
	}
	for i := 1; i <= rounds; i++ {
		points.Labels = append(points.Labels, strconv.Itoa(i))
	}
	return []game.Stat{points, cards}
}
