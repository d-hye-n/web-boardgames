package blackjack

import (
	"fmt"
	"math"
	"testing"
)

var (
	soft6 = levels[LevelKind].rules(6)
	hard6 = levels[LevelCasino].rules(6)
	free6 = levels[LevelMaster].rules(6)
)

func TestAdd(t *testing.T) {
	for _, c := range []struct {
		cards []int
		want  int
		soft  bool
	}{
		{[]int{0, 0}, 12, true}, {[]int{0, 9}, 21, true}, {[]int{0, 5, 9}, 17, false},
		{[]int{9, 4, 0}, 16, false}, {[]int{9, 0}, 21, true}, {[]int{0, 0, 9}, 12, false}, {[]int{9, 9, 1}, 22, false},
	} {
		n, soft := 0, false
		for _, v := range c.cards {
			n, soft = add(n, soft, v)
		}
		if n != c.want || soft != c.soft {
			t.Errorf("%v = %d %v, want %d %v", c.cards, n, soft, c.want, c.soft)
		}
	}
}

// The published basic strategy for six decks, double after split, late
// surrender where the level has it.
func TestChartIsBasicStrategy(t *testing.T) {
	type q struct {
		up, t int
		soft  bool
		pair  int
		want  string
	}
	common := []q{
		{9, 16, false, -1, "surrender"}, {5, 16, false, -1, "stand"}, {6, 16, false, -1, "hit"}, {1, 12, false, -1, "hit"}, {3, 12, false, -1, "stand"},
		{5, 11, false, -1, "double"}, {9, 11, false, -1, "double"}, {8, 10, false, -1, "double"}, {9, 10, false, -1, "hit"}, {2, 9, false, -1, "double"}, {1, 9, false, -1, "hit"},
		{4, 18, true, -1, "double"}, {8, 18, true, -1, "hit"}, {6, 18, true, -1, "stand"}, {4, 15, true, -1, "double"}, {1, 13, true, -1, "hit"},
		{9, 16, false, 7, "split"}, {5, 20, false, 9, "stand"}, {8, 12, true, 0, "split"}, {6, 18, false, 8, "stand"}, {7, 18, false, 8, "split"}, {4, 10, false, 4, "double"}, {5, 8, false, 3, "split"},
	}
	all := can{Double: true, Split: true, Surrender: true}
	c := newChart(soft6)
	for _, x := range append(common, q{0, 11, false, -1, "hit"}, q{1, 18, true, -1, "stand"}) {
		if got := c.move(x.up, x.t, x.soft, x.pair, all); got != x.want {
			t.Errorf("S17 %+v: %s", x, got)
		}
	}
	c = newChart(hard6)
	for _, x := range append(common, q{0, 11, false, -1, "double"}, q{1, 18, true, -1, "double"}) {
		if x.want == "surrender" {
			x.want = "hit" // this dealer does not allow it
		}
		if got := c.move(x.up, x.t, x.soft, x.pair, all); got != x.want {
			t.Errorf("H17 %+v: %s", x, got)
		}
	}
}

// Published house edges for these rules are about 0.36 % (S17, late surrender)
// and 0.64 % (H17); not counting a second split costs about 0.1 % more.
func TestEdge(t *testing.T) {
	for _, c := range []struct {
		r    rules
		want float64
	}{{soft6, -0.0046}, {hard6, -0.0074}} {
		if got := c.r.edge(freshShoe(6)); math.Abs(got-c.want) > 0.0005 {
			t.Errorf("%+v: edge %.4f, want %.4f", c.r, got, c.want)
		}
	}
	for l, lv := range levels {
		for _, d := range []int{1, 2, 6} {
			fmt.Printf("%-7s %d decks: edge %+.2f%%\n", l, d, 100*lv.rules(d).edge(freshShoe(d)))
		}
	}
	// Tens and aces left are good for the player.
	rich, poor := freshShoe(6), freshShoe(6)
	rich[2], rich[3], rich[4], rich[5] = 12, 12, 12, 12
	poor[0], poor[9] = 12, 72
	if a, b := hard6.edge(rich), hard6.edge(poor); a < 0.01 || b > -0.015 {
		t.Errorf("edges with a rich and a poor shoe: %.4f %.4f", a, b)
	}
}

// Against one hand the free dealer beats it whenever that is still worth it.
func TestFreeDealer(t *testing.T) {
	c := freshShoe(6)
	m := newModel(free6, c, 5)
	hits := func(f field, total int, soft bool) bool {
		take := f.take()
		h := free6.draws(&m.p, &take)
		s, n := at(total, soft)
		return h[s][n]
	}
	if !hits(field{20: 100}, 18, false) || hits(field{17: 100}, 18, false) || hits(field{13: 100}, 14, false) {
		t.Error("the free dealer should hit 18 against 20 and stop once ahead")
	}
	if hits(field{12: 500, 20: 100}, 14, false) || !hits(field{12: 100, 20: 500}, 14, false) {
		t.Error("the free dealer should follow the money")
	}
}
