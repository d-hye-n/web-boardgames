package mancala

const (
	Pits   = 6 // on each side
	Stones = 4 // in each pit at the start
	spots  = 2*Pits + 2
	total  = 2 * Pits * Stones
)

// board counts the stones, counter-clockwise: pits 0-5 and the store (6) of
// seat 0, then pits 7-12 and the store (13) of seat 1.
type board [spots]int8

// fairBoard is one of fairStarts for this first player.
func fairBoard(n, first int) board {
	var b board
	for i, c := range fairStarts[n] {
		b[(i+first*(Pits+1))%spots] = int8(c - '0')
	}
	return b
}

func newBoard() board {
	var b board
	for i := range b {
		if i != store(0) && i != store(1) {
			b[i] = Stones
		}
	}
	return b
}

func store(seat int) int     { return seat*(Pits+1) + Pits }
func spot(seat, pit int) int { return seat*(Pits+1) + pit }

// sown is what one move did.
type sown struct {
	Captured int    // stones taken, the last one sown included
	Extra    bool   // it ended in the own store: the same player goes on
	Swept    [2]int // stones left when the match ended, for their owners
}

func (b *board) empty(seat int) bool {
	for p := 0; p < Pits; p++ {
		if b[spot(seat, p)] > 0 {
			return false
		}
	}
	return true
}

// move sows a pit that has stones. over tells that the match has ended.
func (b *board) move(seat, pit int) (r sown, over bool) {
	at := spot(seat, pit)
	n := b[at]
	b[at] = 0
	mine, theirs := store(seat), store(1-seat)
	for ; n > 0; n-- {
		if at++; at == spots {
			at = 0
		}
		if at == theirs {
			if at++; at == spots {
				at = 0
			}
		}
		b[at]++
	}
	r.Extra = at == mine
	if first := spot(seat, 0); at >= first && at < first+Pits && b[at] == 1 {
		// The pit across: the two add up to 12. It may be empty; the last stone
		// goes to the store all the same.
		across := 2*Pits - at
		r.Captured = int(b[across]) + 1
		b[mine] += b[across] + 1
		b[across], b[at] = 0, 0
	}
	if !b.empty(0) && !b.empty(1) {
		return r, false
	}
	for s := 0; s < 2; s++ {
		for p := 0; p < Pits; p++ {
			i := spot(s, p)
			r.Swept[s] += int(b[i])
			b[store(s)] += b[i]
			b[i] = 0
		}
	}
	return r, true
}
