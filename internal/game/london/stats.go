package london

import (
	"strconv"

	"webboardgames/internal/game"
)

// tally keeps numbers for the review after the match.
type tally struct {
	rounds []tallyRound
}

type tallyRound struct {
	label  string
	rail   bool
	income [maxSeats]int
	points [maxSeats]int // with what the map is worth so far
}

func (y *tally) record(t *table) {
	r := tallyRound{label: strconv.Itoa(len(y.rounds) + 1), rail: t.Rail}
	if t.Phase == phaseOver {
		r.label = "끝"
	}
	for i := range t.Seats[:t.N] {
		r.income[i] = incomeLevel(int(t.Seats[i].Income))
		r.points[i] = int(t.Seats[i].VP)
		if t.Phase != phaseOver {
			roads, works := t.worthNow(int8(i))
			r.points[i] += roads + works
		}
	}
	y.rounds = append(y.rounds, r)
}

// Stats implements game.StatsProvider.
func (g *Game) Stats() []game.Stat {
	points := game.Stat{Kind: game.StatTable, Title: "점수 내역",
		Labels: []string{"플레이어", "운하", "운하 시대 건물", "철도", "철도 시대 건물", "거래소 덤", "합계"}}
	if g.t.Short {
		points.Labels = []string{"플레이어", "운하", "건물", "마무리", "거래소 덤", "합계"}
		points.Note = "마무리는 돈 £4마다 1점(최대 15점), 수입만큼의 점수, 2단계 이상 건물의 점수를 한 번 더 더한 것입니다."
	}
	lines := game.Stat{Kind: game.StatLines, Title: "점수 흐름", XName: "라운드", Unit: "점",
		Note: "그 라운드가 시작될 때 바로 결산했다면 얻었을 점수입니다."}
	purse := game.Stat{Kind: game.StatTable, Title: "수입", Labels: []string{"플레이어", "운하 끝", "철도 끝"},
		Note: "시대가 끝났을 때 라운드마다 들어오던 돈입니다."}
	if g.t.Short {
		purse.Labels = purse.Labels[:2]
	}
	last := len(g.tally.rounds) - 1
	boat := last // where the boat era had just ended
	for i, r := range g.tally.rounds {
		lines.Labels = append(lines.Labels, r.label)
		if r.rail && i < boat {
			boat = i
		}
	}
	for i, p := range g.players {
		a, b := g.t.Scores[0][i], g.t.Scores[1][i]
		row := []string{p.Name}
		cells := []int16{a.Roads, a.Works, b.Roads, b.Works}
		if g.t.Short {
			cells = []int16{a.Roads, a.Works, a.Bonus}
		}
		for _, v := range append(cells, g.t.Gifts[i], g.t.Seats[i].VP) {
			row = append(row, strconv.Itoa(int(v)))
		}
		points.Rows = append(points.Rows, row)
		var values []int
		for _, r := range g.tally.rounds {
			values = append(values, r.points[i])
		}
		lines.Series = append(lines.Series, game.StatSeries{Name: p.Name, Values: game.Floats(values)})
		incomes := []string{p.Name, strconv.Itoa(g.tally.rounds[boat].income[i])}
		if !g.t.Short {
			incomes = append(incomes, strconv.Itoa(g.tally.rounds[last].income[i]))
		}
		purse.Rows = append(purse.Rows, incomes)
	}
	return []game.Stat{points, lines, purse}
}
