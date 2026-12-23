package london

import (
	mrand "math/rand"
	"time"
)

// The hard bot plays its best few turns out to the end, against rivals who
// move like the easy bot, over different guesses at the cards it cannot see.
const (
	hardWidth = 10                     // first actions looked at with a second one
	hardLines = 6                      // turns played out
	hardMin   = 6                      // playouts of each before a line may be dropped
	hardMax   = 40                     // playouts of each, at most
	hardTime  = 400 * time.Millisecond // of thinking for one action
)

// guess deals the cards a seat cannot see anew: the deck, the other hands and
// the cards discarded face down.
func (t *table) guess(seat int8, rng *mrand.Rand) {
	var pool []int8
	pool = append(pool, t.Deck[:t.NDeck]...)
	for i := int8(0); i < t.N; i++ {
		if i == seat {
			continue
		}
		for _, c := range t.hand(i) {
			if !isWild(c) { // scouting is done in the open
				pool = append(pool, c)
			}
		}
	}
	rng.Shuffle(len(pool), func(i, j int) { pool[i], pool[j] = pool[j], pool[i] })
	take := func() int8 {
		c := pool[len(pool)-1]
		pool = pool[:len(pool)-1]
		return c
	}
	for i := int8(0); i < t.N; i++ {
		if i == seat {
			continue
		}
		for k, c := range t.hand(i) {
			if !isWild(c) {
				t.Seats[i].Hand[k] = take()
			}
		}
	}
	for i := range t.Deck[:t.NDeck] {
		t.Deck[i] = take()
	}
}

// playout plays the table to its end and returns how far the seat gets.
func (t *table) playout(seat int8, rng *mrand.Rand, w *weights) float64 {
	t.Log = nil
	for t.Phase != phaseOver {
		if t.Phase == phaseBreak {
			t.startRail(rng)
			continue
		}
		if t.Phase == phaseAct && t.greedy(w) {
			continue
		}
		if t.do(t.idleMove(t.cur())) != nil {
			break
		}
	}
	best := int16(-1)
	for i := int8(0); i < t.N; i++ {
		if i != seat {
			best = max(best, t.Seats[i].VP)
		}
	}
	mine := t.Seats[seat].VP
	v := float64(mine) - 0.4*float64(best)
	if mine > best {
		v += 6
	}
	return v
}

// think is choose for the hard bot. It stops at the deadline; stop may end it
// sooner (tests count playouts instead of time).
func (t *table) think(w *weights, rng *mrand.Rand, deadline time.Time, most int) move {
	if t.Phase == phaseEnd || t.Phase == phaseDebt {
		return t.idleMove(t.cur())
	}
	seat := t.cur()
	lines := t.plan(w, hardWidth)
	if len(lines) == 0 {
		return t.idleMove(seat)
	}
	if len(lines) > hardLines {
		lines = lines[:hardLines]
	}
	if len(lines) == 1 || t.Phase == phaseSell {
		return lines[0].first
	}
	sum := make([]float64, len(lines))
	n := make([]int, len(lines))
	alive := make([]bool, len(lines))
	for i := range alive {
		alive[i] = true
	}
	mean := func(i int) float64 {
		// The plain look ahead counts like a few playouts: it is steadier.
		return (sum[i]/float64(max(1, n[i])))*float64(n[i])/float64(n[i]+3) + (lines[i].v-lines[0].v)*0.5
	}
	for round := 1; round <= most; round++ {
		// Every line meets the same guess, so that luck cancels out.
		seed := rng.Int63()
		for i := range lines {
			if !alive[i] {
				continue
			}
			if time.Now().After(deadline) {
				round = most
				break
			}
			r := mrand.New(mrand.NewSource(seed))
			sim := lines[i].t
			sim.guess(seat, r)
			sum[i] += sim.playout(seat, r, w)
			n[i]++
		}
		if round >= hardMin && round%3 == 0 {
			top := best(lines, alive, mean)
			for i := range lines {
				if alive[i] && mean(i) < mean(top)-14/float64(round/3) {
					alive[i] = false
				}
			}
		}
	}
	return lines[best(lines, alive, mean)].first
}

func best(lines []line, alive []bool, mean func(int) float64) int {
	top := -1
	for i := range lines {
		if alive[i] && (top < 0 || mean(i) > mean(top)) {
			top = i
		}
	}
	return top
}
