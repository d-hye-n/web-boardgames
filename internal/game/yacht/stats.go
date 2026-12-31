package yacht

import (
	"fmt"
	"strconv"
	"strings"

	"webboardgames/internal/game"
)

// Stats implements game.StatsProvider.
func (g *Game) Stats() []game.Stat {
	score := game.Stat{Kind: game.StatLines, Title: "점수 변화", XName: "라운드", Unit: "점"}
	table := game.Stat{Kind: game.StatTable, Title: "점수판 요약", Labels: []string{"플레이어", "상단", "보너스", "요트", "0점 칸"}}
	rounds := 0
	for i, p := range g.players {
		score.Series = append(score.Series, game.StatSeries{Name: p.Name, Values: game.Floats(g.totals[i])})
		rounds = max(rounds, len(g.totals[i]))
		zeros := 0
		for _, v := range p.Scores {
			if v != nil && *v == 0 {
				zeros++
			}
		}
		table.Rows = append(table.Rows, []string{p.Name, strconv.Itoa(p.UpperSubtotal), strconv.Itoa(p.UpperBonus),
			strconv.Itoa(p.YachtCount), strconv.Itoa(zeros)})
	}
	for i := 1; i <= rounds; i++ {
		score.Labels = append(score.Labels, strconv.Itoa(i))
	}
	total := 0
	for _, n := range g.faces {
		total += n
	}
	dice := game.Stat{Kind: game.StatBars, Title: "나온 주사위 눈", XName: "눈", Unit: "개",
		Labels: []string{"1", "2", "3", "4", "5", "6"},
		Note:   fmt.Sprintf("모두 %d개를 굴렸습니다. 점선은 평균적인 운일 때의 개수입니다.", total),
		Series: []game.StatSeries{{Name: "나온 개수", Values: game.Floats(g.faces[:])}}}
	for range g.faces {
		dice.Expect = append(dice.Expect, float64(total)/6)
	}
	if g.mayhem != nil {
		table.Labels = append(table.Labels, "증강")
		for i, s := range g.mayhem.seats {
			var names []string
			for _, a := range s.augs {
				names = append(names, a.def.Name)
			}
			table.Rows[i] = append(table.Rows[i], strings.Join(names, ", "))
		}
	}
	return []game.Stat{score, dice, table}
}
