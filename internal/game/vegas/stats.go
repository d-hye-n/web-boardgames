package vegas

import (
	"strconv"

	"webboardgames/internal/game"
)

// roundTally is one round's result by seat, for the review.
type roundTally struct {
	won  [MaxPlayers]int // money
	tied [MaxPlayers]int // dice on casinos where a tie knocked the seat out
}

func (g *Game) tallyRound() {
	var t roundTally
	for i, lines := range g.payout {
		for _, l := range lines {
			if l.Seat == Neutral {
				continue
			}
			if l.Tied {
				t.tied[l.Seat] += int(g.piles(i)[l.Seat].Count)
			}
		}
	}
	for s, p := range g.players { // early payouts included
		for _, v := range p.Won {
			t.won[s] += v
		}
	}
	g.rounds = append(g.rounds, t)
}

// Stats implements game.StatsProvider.
func (g *Game) Stats() []game.Stat {
	money := game.Stat{Kind: game.StatLines, Title: "번 돈", XName: "라운드", Unit: "만 달러"}
	table := game.Stat{Kind: game.StatTable, Title: "라운드별로 번 돈 (만 달러)", Labels: []string{"플레이어"},
		Note: "날린 주사위는 동점으로 탈락한 카지노에 놓았던 주사위 수입니다."}
	for r := range g.rounds {
		money.Labels = append(money.Labels, strconv.Itoa(r+1))
		table.Labels = append(table.Labels, strconv.Itoa(r+1)+"R")
	}
	if g.opts.Bonus {
		table.Labels = append(table.Labels, "보너스")
	}
	table.Labels = append(table.Labels, "합계", "지폐", "날린 주사위")
	for s, p := range g.players {
		row, line, sum, tied := []string{p.Name}, []int{}, 0, 0
		for _, t := range g.rounds {
			sum += t.won[s]
			tied += t.tied[s]
			line = append(line, sum)
			row = append(row, strconv.Itoa(t.won[s]))
		}
		money.Series = append(money.Series, game.StatSeries{Name: p.Name, Values: game.Floats(line)})
		if g.opts.Bonus {
			row = append(row, strconv.Itoa(bonusWorth*p.Level))
			sum += bonusWorth * p.Level
		}
		table.Rows = append(table.Rows, append(row, strconv.Itoa(sum), strconv.Itoa(len(p.Notes)), strconv.Itoa(tied)))
	}
	return []game.Stat{money, table}
}
