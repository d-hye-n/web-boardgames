package hitstay

import (
	"fmt"
	"strconv"

	"webboardgames/internal/game"
)

// tally is what one seat did, for the review.
type tally struct {
	chips   []int // after every round, the start first
	rounds  int
	won     int
	shared  int
	folds   int
	raises  int
	hits    int
	bluffs  int // pots won without showing while over the limit
	biggest int // pot won
}

func (t *tally) settle(p *seat, contested, over bool, pot int) {
	t.chips = append(t.chips, p.Chips)
	switch p.Result {
	case ResultWin:
		t.won++
		t.biggest = max(t.biggest, pot)
		if !contested && over {
			t.bluffs++
		}
	case ResultDraw:
		t.shared++
	}
}

// Stats implements game.StatsProvider.
func (g *Game) Stats() []game.Stat {
	line := game.Stat{Kind: game.StatLines, Title: "칩", XName: "라운드", Unit: "개"}
	for i := range g.players[0].tally.chips {
		line.Labels = append(line.Labels, strconv.Itoa(i))
	}
	table := game.Stat{Kind: game.StatTable, Title: "플레이 기록",
		Labels: []string{"플레이어", "승리", "무승부", "폴드", "레이즈", "히트", "넘긴 패로 승리", "가장 크게 딴 판"},
		Note:   "넘긴 패로 승리는 합이 한계를 넘었는데도 나머지가 모두 폴드해 이긴 횟수입니다. 가장 크게 딴 판은 그 판에 쌓인 칩 전체입니다."}
	for _, p := range g.players {
		t := &p.tally
		line.Series = append(line.Series, game.StatSeries{Name: p.Name, Values: game.Floats(t.chips)})
		table.Rows = append(table.Rows, []string{p.Name, fmt.Sprintf("%d/%d", t.won, t.rounds), strconv.Itoa(t.shared), strconv.Itoa(t.folds),
			strconv.Itoa(t.raises), strconv.Itoa(t.hits), strconv.Itoa(t.bluffs), strconv.Itoa(t.biggest)})
	}
	return []game.Stat{line, table}
}
