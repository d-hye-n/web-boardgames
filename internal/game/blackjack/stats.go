package blackjack

import (
	"fmt"
	"strconv"

	"webboardgames/internal/game"
)

// tally is what one seat did, for the review.
type tally struct {
	chips    []int // score after every hand, the start first
	hands    int
	won      int // hands that made money
	even     int
	naturals int
	busts    int
	wagered  int
	biggest  int

	moves int     // decisions
	good  int     // of those, the best one or as good as that
	lost  float64 // chips the others cost on average
}

// judge compares a move with the best one for the cards left in the shoe.
func (t *tally) judge(cs []choice, kind string, bet int) {
	best := bestOf(cs).EV
	for _, c := range cs {
		if c.Act == kind {
			t.moves++
			if loss := best - c.EV; loss < 0.01 {
				t.good++
			} else {
				t.lost += loss * float64(bet)
			}
		}
	}
}

func (t *tally) settle(p *seat) {
	if p.Net > 0 {
		t.won++
	} else if p.Net == 0 {
		t.even++
	}
	t.chips = append(t.chips, p.score())
}

func (t *tally) accuracy() string {
	if t.moves == 0 {
		return "-"
	}
	return fmt.Sprintf("%d%%", (100*t.good+t.moves/2)/t.moves)
}

// Stats implements game.StatsProvider.
func (g *Game) Stats() []game.Stat {
	line := game.Stat{Kind: game.StatLines, Title: "칩 (빌린 칩은 뺌)", XName: "판", Unit: "칩"}
	for i := range g.players[0].tally.chips {
		line.Labels = append(line.Labels, strconv.Itoa(i))
	}
	table := game.Stat{Kind: game.StatTable, Title: "플레이 기록",
		Labels: []string{"플레이어", "승-무-패", "블랙잭", "버스트", "건 칩", "최대 베팅", "좋은 선택", "실수로 잃은 칩"},
		Note:   "좋은 선택은 남은 카드로 계산한 기댓값이 가장 높거나 거의 같은 선택의 비율입니다. 실수로 잃은 칩은 그 차이를 평균으로 따진 값이라 실제 결과와는 다릅니다. 베팅 금액과 보험은 따지지 않습니다."}
	for _, p := range g.players {
		t := &p.tally
		line.Series = append(line.Series, game.StatSeries{Name: p.Name, Values: game.Floats(t.chips)})
		table.Rows = append(table.Rows, []string{p.Name, fmt.Sprintf("%d-%d-%d", t.won, t.even, t.hands-t.won-t.even),
			strconv.Itoa(t.naturals), strconv.Itoa(t.busts), strconv.Itoa(t.wagered), strconv.Itoa(t.biggest), t.accuracy(), fmt.Sprintf("%.0f", t.lost)})
	}
	return []game.Stat{line, table}
}
