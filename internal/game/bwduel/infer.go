package bwduel

// inference is what one seat can work out about the other's tiles from the
// public colours, the round results and its own tiles. Every assignment of
// numbers to the opponent's played tiles that fits is counted once.
type inference struct {
	worlds  int
	past    [][NumTiles + 1]int // per history round: worlds where the opponent's tile was n
	pending [NumTiles + 1]int   // the opponent's face-down lead this round
	holds   [NumTiles + 1]int   // worlds where the opponent still holds n
}

func (g *Game) infer(me int) inference {
	opp := 1 - me
	inf := inference{past: make([][NumTiles + 1]int, len(g.history))}
	pendingColor := -1
	if g.phase == PhaseFollow && g.leader == opp {
		pendingColor = colorOf(g.leadTile)
	}
	var used [NumTiles + 1]bool
	pick := make([]int, len(g.history))
	var rec func(r int)
	rec = func(r int) {
		if r == len(g.history) {
			if pendingColor < 0 {
				inf.count(pick, 0, used)
				return
			}
			for n := 1; n <= NumTiles; n++ {
				if !used[n] && colorOf(n) == pendingColor {
					used[n] = true
					inf.count(pick, n, used)
					used[n] = false
				}
			}
			return
		}
		h := g.history[r]
		mine, theirs := h.Tiles[me], h.Tiles[opp]
		for n := 1; n <= NumTiles; n++ {
			if used[n] || colorOf(n) != colorOf(theirs) {
				continue
			}
			switch {
			case h.Winner == opp && n <= mine,
				h.Winner == me && n >= mine,
				h.Winner < 0 && n != mine:
				continue
			}
			used[n] = true
			pick[r] = n
			rec(r + 1)
			used[n] = false
		}
	}
	rec(0)
	return inf
}

func (inf *inference) count(pick []int, pending int, used [NumTiles + 1]bool) {
	inf.worlds++
	for r, n := range pick {
		inf.past[r][n]++
	}
	inf.pending[pending]++
	for n := 1; n <= NumTiles; n++ {
		if !used[n] {
			inf.holds[n]++
		}
	}
}

// possible lists the numbers with a non-zero count.
func possible(c [NumTiles + 1]int) []int {
	out := []int{}
	for n := 1; n <= NumTiles; n++ {
		if c[n] > 0 {
			out = append(out, n)
		}
	}
	return out
}
