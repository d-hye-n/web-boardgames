package island

import (
	"fmt"
	"strconv"

	"webboardgames/internal/game"
)

// tally counts things for the review after the match. The hard bot's copies of
// the game have none, so thinking does not add to it.
type tally struct {
	rolls   [13]int // by sum
	points  [][]int // by seat: points at the start of each turn, and at the end
	got     [][NumRes]int
	blocked []int // cards the robber kept from the seat
	stole   []int
	lost    []int
	dropped []int // discarded on a 7
}

func newTally(n int) *tally {
	return &tally{points: make([][]int, n), got: make([][NumRes]int, n), blocked: make([]int, n),
		stole: make([]int, n), lost: make([]int, n), dropped: make([]int, n)}
}

func (g *Game) tallyPoints() {
	if g.tally == nil {
		return
	}
	for i := range g.players {
		g.tally.points[i] = append(g.tally.points[i], g.VictoryPoints(i))
	}
}

// tallyRoll counts a roll and what the robber's tile would have paid.
func (g *Game) tallyRoll(sum int) {
	if g.tally == nil {
		return
	}
	g.tally.rolls[sum]++
	t := g.board.Tiles[g.board.Robber]
	if t.Number != sum || t.Res < 0 {
		return
	}
	for _, v := range t.Verts {
		if o := g.owner[v]; o >= 0 {
			g.tally.blocked[o]++
			if g.city[v] {
				g.tally.blocked[o]++
			}
		}
	}
}

// Stats implements game.StatsProvider.
func (g *Game) Stats() []game.Stat {
	t := g.tally
	if t == nil {
		return nil
	}
	total := 0
	for _, n := range t.rolls {
		total += n
	}
	dice := game.Stat{Kind: game.StatBars, Title: "주사위 합", XName: "합", Unit: "번",
		Note: fmt.Sprintf("모두 %d번 굴렸습니다. 점선은 평균적인 운일 때의 횟수입니다.", total)}
	var counts []int
	for sum := 2; sum <= 12; sum++ {
		dice.Labels = append(dice.Labels, strconv.Itoa(sum))
		counts = append(counts, t.rolls[sum])
		dice.Expect = append(dice.Expect, float64(total*(6-abs(7-sum)))/36)
	}
	dice.Series = []game.StatSeries{{Name: "나온 횟수", Values: game.Floats(counts)}}

	points := game.Stat{Kind: game.StatLines, Title: "점수 변화", XName: "턴", Unit: "점",
		Note: "숨겨 둔 승리 점수 카드도 산 때부터 더했습니다."}
	got := game.Stat{Kind: game.StatTable, Title: "주사위로 얻은 자원", Labels: []string{"플레이어"}}
	got.Labels = append(got.Labels, resLabel[:]...)
	got.Labels = append(got.Labels, "합계")
	robber := game.Stat{Kind: game.StatTable, Title: "도적",
		Labels: []string{"플레이어", "빼앗음", "빼앗김", "못 받음", "버림"},
		Note:   "못 받음은 도적이 막아 받지 못한 자원, 버림은 7이 나와 버린 자원입니다."}
	for i, p := range g.players {
		points.Series = append(points.Series, game.StatSeries{Name: p.Name, Values: game.Floats(t.points[i])})
		row, sum := []string{p.Name}, 0
		for _, n := range t.got[i] {
			row = append(row, strconv.Itoa(n))
			sum += n
		}
		got.Rows = append(got.Rows, append(row, strconv.Itoa(sum)))
		robber.Rows = append(robber.Rows, []string{p.Name, strconv.Itoa(t.stole[i]), strconv.Itoa(t.lost[i]),
			strconv.Itoa(t.blocked[i]), strconv.Itoa(t.dropped[i])})
	}
	for i := range points.Series[0].Values {
		points.Labels = append(points.Labels, strconv.Itoa(i+1))
	}
	return []game.Stat{points, dice, got, robber}
}
