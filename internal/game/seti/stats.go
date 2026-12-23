package seti

import (
	"strconv"

	"webboardgames/internal/game"
)

var sources = []string{"시작", "행성과 신호", "카드와 임무", "컴퓨터", srcAlien, srcGold, srcEnd, "진보", "목표"}

// Stats implements game.StatsProvider.
func (g *Game) Stats() []game.Stat {
	first := lastRound + 1 - (len(g.curve) - 2) // rounds played: one entry before them, one after
	line := game.Stat{Kind: game.StatLines, Title: "점수의 흐름", XName: "라운드", Unit: "점",
		Note: "마지막 점은 종료 점수까지 더한 값입니다."}
	for i := range g.curve {
		switch i {
		case 0:
			line.Labels = append(line.Labels, "시작")
		case len(g.curve) - 1:
			line.Labels = append(line.Labels, "종료")
		default:
			line.Labels = append(line.Labels, strconv.Itoa(first+i-1))
		}
	}
	from := game.Stat{Kind: game.StatTable, Title: "점수가 나온 곳", Labels: []string{"플레이어"}}
	did := game.Stat{Kind: game.StatTable, Title: "해낸 일",
		Labels: []string{"플레이어", "궤도선", "착륙선", "구역 승리", "흔적", "기술", "임무", "수입 카드"}}
	var used []string
	for _, s := range sources {
		for p := range g.P {
			if g.P[p].From[s] != 0 {
				used = append(used, s)
				break
			}
		}
	}
	from.Labels = append(append(from.Labels, used...), "합계")
	for p := range g.P {
		me := &g.P[p]
		var ys []int
		for _, c := range g.curve {
			ys = append(ys, c[p])
		}
		line.Series = append(line.Series, game.StatSeries{Name: me.Name, Values: game.Floats(ys)})
		row := []string{me.Name}
		for _, s := range used {
			row = append(row, strconv.Itoa(me.From[s]))
		}
		from.Rows = append(from.Rows, append(row, strconv.Itoa(me.Score)))
		row = []string{me.Name}
		for _, s := range []string{"orbits", "landall", "won:any", "trace:any", "tech:any", "missions", "income:all"} {
			row = append(row, strconv.Itoa(g.count(p, s, -1)))
		}
		did.Rows = append(did.Rows, row)
	}
	return []game.Stat{line, from, did}
}
