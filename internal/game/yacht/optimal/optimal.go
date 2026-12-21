// Package optimal plays Yacht Dice for the highest expected score.
//
// It is a plain backward-induction solver (the textbook approach for
// Yahtzee-like games, written here from scratch): a game state between turns
// is which of the 12 rows are filled plus the upper-section subtotal (capped at
// 63, where the +35 bonus is earned). Solve works from full score cards back to
// the empty one and records, for every state, the points still to come with
// perfect play. Inside a turn, a small dynamic program over the 252 possible
// hands and 462 possible keeps turns those values into the best keep or row.
//
// Scores are computed here rather than imported so the package stays free of
// the engine; a test in package yacht checks both agree on every hand.
package optimal

import (
	"bytes"
	"compress/gzip"
	"encoding/binary"
	"errors"
	"io"
	"math"
	"math/bits"
	"runtime"
	"sort"
	"sync"
)

// Rules selects a ruleset.
type Rules int

const (
	// Clubhouse: 4K and FH score the dice total (FH also takes five of a kind),
	// S.Straight is any 4 in a row for 15, L.Straight any 5 in a row for 30,
	// and an upper subtotal of 63 earns +35.
	Clubhouse Rules = iota
	// Classic: 4K scores the four matching dice, FH needs exactly 3+2,
	// Little (1-5) and Big (2-6) Straights score 30, no upper bonus.
	Classic
)

// Row indices: 0-5 are the upper rows for faces 1-6.
const (
	RowChoice = 6
	Row4K     = 7
	RowFH     = 8
	RowSS     = 9
	RowLS     = 10
	RowYacht  = 11
	NumRows   = 12

	BonusTarget = 63
	BonusPoints = 35

	fullMask = 1<<NumRows - 1
	numUps   = BonusTarget + 1
)

// Counts is a multiset of dice: Counts[f-1] dice show face f.
type Counts [6]int8

// Size is the number of dice in the multiset.
func (c Counts) Size() int {
	n := 0
	for _, v := range c {
		n += int(v)
	}
	return n
}

// CountsOf turns five dice faces (1-6) into Counts.
func CountsOf(dice []int) Counts {
	var c Counts
	for _, d := range dice {
		if d >= 1 && d <= 6 {
			c[d-1]++
		}
	}
	return c
}

func (c Counts) key() int {
	k, m := 0, 1
	for _, v := range c {
		k += int(v) * m
		m *= 6
	}
	return k
}

type trans struct {
	hand int16
	p    float64
}

var (
	hands     []Counts  // the 252 five-dice hands
	handIndex []int16   // key -> hand, -1 if none
	keeps     []Counts  // the 462 keeps of 0-5 dice
	keepIndex []int16   // key -> keep, -1 if none
	keepTrans [][]trans // keep -> hands reachable by rolling the rest
	handKeeps [][]int16 // hand -> every distinct keep taken from it
	emptyKeep int
	scoreTab  [2][][NumRows]int8
)

func init() {
	handIndex = fill(make([]int16, 46656), -1)
	keepIndex = fill(make([]int16, 46656), -1)
	for n := 0; n <= 5; n++ {
		multisets(n, func(c Counts) {
			keepIndex[c.key()] = int16(len(keeps))
			keeps = append(keeps, c)
			if n == 5 {
				handIndex[c.key()] = int16(len(hands))
				hands = append(hands, c)
			}
		})
	}
	emptyKeep = int(keepIndex[Counts{}.key()])

	keepTrans = make([][]trans, len(keeps))
	for k, kc := range keeps {
		multisets(5-kc.Size(), func(roll Counts) {
			var h Counts
			for f := range h {
				h[f] = kc[f] + roll[f]
			}
			keepTrans[k] = append(keepTrans[k], trans{hand: handIndex[h.key()], p: rollProb(roll)})
		})
	}

	handKeeps = make([][]int16, len(hands))
	for h, hc := range hands {
		var walk func(f int, cur Counts)
		walk = func(f int, cur Counts) {
			if f == 6 {
				handKeeps[h] = append(handKeeps[h], keepIndex[cur.key()])
				return
			}
			for n := int8(0); n <= hc[f]; n++ {
				cur[f] = n
				walk(f+1, cur)
			}
		}
		walk(0, Counts{})
	}

	for r := range scoreTab {
		scoreTab[r] = make([][NumRows]int8, len(hands))
		for h, hc := range hands {
			for row := 0; row < NumRows; row++ {
				scoreTab[r][h][row] = int8(Score(Rules(r), hc, row))
			}
		}
	}
}

func fill(s []int16, v int16) []int16 {
	for i := range s {
		s[i] = v
	}
	return s
}

// multisets calls fn with every multiset of n dice.
func multisets(n int, fn func(Counts)) {
	var c Counts
	var rec func(f, left int)
	rec = func(f, left int) {
		if f == 5 {
			c[5] = int8(left)
			fn(c)
			return
		}
		for k := 0; k <= left; k++ {
			c[f] = int8(k)
			rec(f+1, left-k)
		}
	}
	rec(0, n)
}

// rollProb is the chance that rolling Size() fresh dice shows exactly c.
func rollProb(c Counts) float64 {
	n := c.Size()
	p := float64(factorial(n)) / math.Pow(6, float64(n))
	for _, v := range c {
		p /= float64(factorial(int(v)))
	}
	return p
}

func factorial(n int) int {
	f := 1
	for i := 2; i <= n; i++ {
		f *= i
	}
	return f
}

// Score is what a five-dice hand earns in a row.
func Score(r Rules, c Counts, row int) int {
	sum := 0
	maxSame := 0
	has2, has3, has5 := false, false, false
	for f, v := range c {
		sum += (f + 1) * int(v)
		if int(v) > maxSame {
			maxSame = int(v)
		}
		switch v {
		case 2:
			has2 = true
		case 3:
			has3 = true
		case 5:
			has5 = true
		}
	}
	run := func(from, to int) bool {
		for f := from; f <= to; f++ {
			if c[f-1] == 0 {
				return false
			}
		}
		return true
	}
	switch {
	case row < 6:
		return int(c[row]) * (row + 1)
	case row == RowChoice:
		return sum
	case row == Row4K:
		if maxSame < 4 {
			return 0
		}
		if r == Classic {
			for f, v := range c {
				if v >= 4 {
					return 4 * (f + 1)
				}
			}
		}
		return sum
	case row == RowFH:
		if (has3 && has2) || (r == Clubhouse && has5) {
			return sum
		}
		return 0
	case row == RowSS:
		if r == Classic {
			if run(1, 5) {
				return 30
			}
			return 0
		}
		if run(1, 4) || run(2, 5) || run(3, 6) {
			return 15
		}
		return 0
	case row == RowLS:
		if r == Classic {
			if run(2, 6) {
				return 30
			}
			return 0
		}
		if run(1, 5) || run(2, 6) {
			return 30
		}
		return 0
	case row == RowYacht:
		if has5 {
			return 50
		}
		return 0
	}
	return 0
}

// Table holds the between-turn state values for one ruleset.
type Table struct {
	rules Rules
	v     []float64
}

// Rules reports the ruleset the table was solved for.
func (t *Table) Rules() Rules { return t.rules }

func (t *Table) index(mask, up int) int {
	if t.rules == Classic {
		return mask
	}
	return mask*numUps + up
}

// Value is the expected points still to come, with perfect play, before the
// first roll of a turn with the given rows filled and upper subtotal.
func (t *Table) Value(mask, up int) float64 {
	if mask == fullMask {
		return 0
	}
	if up > BonusTarget {
		up = BonusTarget
	}
	return t.v[t.index(mask, up)]
}

// after is the result of scoring s points in row from (mask, up).
func (t *Table) after(mask, up, row, s int) (gain float64, next float64) {
	nu := up
	g := float64(s)
	if row < 6 && t.rules == Clubhouse {
		nu = up + s
		if nu >= BonusTarget {
			nu = BonusTarget
			if up < BonusTarget {
				g += BonusPoints
			}
		}
	}
	return g, t.Value(mask|1<<row, nu)
}

// work holds the per-turn buffers so a solve or an analysis allocates once.
type work struct {
	leaf, val1, val2 [252]float64
	e1, e2           [462]float64
}

// leaves fills w.leaf: the best you can do by scoring each final hand now.
func (t *Table) leaves(w *work, mask, up int) {
	sc := scoreTab[t.rules]
	var gain, next [NumRows][64]float64 // row -> score -> value; scores are < 64
	var seen [NumRows][64]bool
	for h := range hands {
		best := math.Inf(-1)
		for row := 0; row < NumRows; row++ {
			if mask&(1<<row) != 0 {
				continue
			}
			s := int(sc[h][row])
			if !seen[row][s] {
				seen[row][s] = true
				gain[row][s], next[row][s] = t.after(mask, up, row, s)
			}
			if v := gain[row][s] + next[row][s]; v > best {
				best = v
			}
		}
		w.leaf[h] = best
	}
}

// expect fills e[k]: the average of src over the hands keep k can roll into.
func expect(src *[252]float64, e *[462]float64) {
	for k, tr := range keepTrans {
		sum := 0.0
		for _, x := range tr {
			sum += x.p * src[x.hand]
		}
		e[k] = sum
	}
}

// bestKeep fills dst[h] with the best keep's value for every hand.
func bestKeep(e *[462]float64, dst *[252]float64) {
	for h, ks := range handKeeps {
		best := math.Inf(-1)
		for _, k := range ks {
			if e[k] > best {
				best = e[k]
			}
		}
		dst[h] = best
	}
}

// turn runs the in-turn program from leaf values: e1 is one roll left, e2 two.
func (w *work) turn() {
	expect(&w.leaf, &w.e1)
	bestKeep(&w.e1, &w.val1)
	expect(&w.val1, &w.e2)
	bestKeep(&w.e2, &w.val2)
}

func (w *work) startValue() float64 {
	sum := 0.0
	for _, x := range keepTrans[emptyKeep] {
		sum += x.p * w.val2[x.hand]
	}
	return sum
}

// Solve computes the full table. It takes a few seconds on a desktop, so the
// server ships pre-solved tables (see Encode) instead of calling it.
func Solve(r Rules) *Table {
	t := &Table{rules: r}
	ups := numUps
	if r == Classic {
		ups = 1
	}
	t.v = make([]float64, (fullMask+1)*ups)

	byFilled := make([][]int, NumRows+1)
	for mask := 0; mask < fullMask; mask++ {
		n := bits.OnesCount(uint(mask))
		byFilled[n] = append(byFilled[n], mask)
	}
	workers := runtime.NumCPU()
	for n := NumRows - 1; n >= 0; n-- {
		jobs := make(chan int)
		var wg sync.WaitGroup
		for i := 0; i < workers; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				w := new(work)
				for mask := range jobs {
					t.solveMask(w, mask, ups)
				}
			}()
		}
		for _, mask := range byFilled[n] {
			jobs <- mask
		}
		close(jobs)
		wg.Wait()
	}
	return t
}

func (t *Table) solveMask(w *work, mask, ups int) {
	// Once every upper row is filled the subtotal no longer matters.
	upperDone := mask&0x3f == 0x3f
	maxUp := 0
	for f := 0; f < 6; f++ {
		if mask&(1<<f) != 0 {
			maxUp += 5 * (f + 1)
		}
	}
	for up := 0; up < ups; up++ {
		if up > maxUp {
			break // unreachable: more than the filled rows could hold
		}
		if upperDone && up > 0 && up < BonusTarget {
			t.v[t.index(mask, up)] = t.v[t.index(mask, 0)]
			continue
		}
		t.leaves(w, mask, up)
		w.turn()
		t.v[t.index(mask, up)] = w.startValue()
	}
}

// Option is one way to continue a turn.
type Option struct {
	// Score is true for "stop and write Row"; otherwise keep Keep and reroll.
	Score bool
	Row   int
	Keep  Counts
	// EV is the expected points from here to the end of the game, including
	// what this turn scores.
	EV float64
}

// Analysis is the advice for one moment of a turn.
type Analysis struct {
	Options []Option // best first
	// Chance[row] is the best possible probability of ending this turn with a
	// hand that scores in row (if you play for that row alone), or -1 when the
	// row is filled or always scores.
	Chance [NumRows]float64
}

// Best is the top option.
func (a Analysis) Best() Option { return a.Options[0] }

// Analyze ranks every option for the given hand with rollsLeft rerolls left.
func (t *Table) Analyze(mask, up int, hand Counts, rollsLeft int) Analysis {
	if up > BonusTarget {
		up = BonusTarget
	}
	h := int(handIndex[hand.key()])
	w := new(work)
	t.leaves(w, mask, up)
	w.turn()

	var a Analysis
	sc := scoreTab[t.rules]
	for row := 0; row < NumRows; row++ {
		if mask&(1<<row) != 0 {
			continue
		}
		s := int(sc[h][row])
		g, next := t.after(mask, up, row, s)
		a.Options = append(a.Options, Option{Score: true, Row: row, EV: g + next})
	}
	if rollsLeft > 0 {
		e := &w.e1
		if rollsLeft >= 2 {
			e = &w.e2
		}
		for _, k := range handKeeps[h] {
			if keeps[k].Size() == 5 {
				continue // keeping everything is the same as scoring now
			}
			a.Options = append(a.Options, Option{Keep: keeps[k], EV: e[k]})
		}
	}
	sort.SliceStable(a.Options, func(i, j int) bool { return a.Options[i].EV > a.Options[j].EV })

	for row := range a.Chance {
		a.Chance[row] = -1
	}
	for row := RowChoice + 1; row < NumRows; row++ {
		if mask&(1<<row) == 0 {
			a.Chance[row] = chance(t.rules, row, h, rollsLeft)
		}
	}
	return a
}

// StartChance is the best probability of scoring in row during a turn that
// has not been rolled yet.
func StartChance(r Rules, row int) float64 {
	var val [252]float64
	chanceTable(r, row, 2, &val)
	sum := 0.0
	for _, x := range keepTrans[emptyKeep] {
		sum += x.p * val[x.hand]
	}
	return sum
}

func chance(r Rules, row, h, rollsLeft int) float64 {
	var val [252]float64
	chanceTable(r, row, rollsLeft, &val)
	return val[h]
}

// chanceTable fills val[h]: best probability of hitting row from hand h with
// rollsLeft rerolls.
func chanceTable(r Rules, row, rollsLeft int, val *[252]float64) {
	sc := scoreTab[r]
	for h := range hands {
		if sc[h][row] > 0 {
			val[h] = 1
		} else {
			val[h] = 0
		}
	}
	var e [462]float64
	for i := 0; i < rollsLeft; i++ {
		expect(val, &e)
		bestKeep(&e, val)
	}
}

// HoldIndices picks which of the five dice to hold so the held faces equal keep.
func HoldIndices(dice []int, keep Counts) []int {
	out := make([]int, 0, 5)
	for i, d := range dice {
		if d >= 1 && d <= 6 && keep[d-1] > 0 {
			keep[d-1]--
			out = append(out, i)
		}
	}
	return out
}

// Encode writes the table as gzip'd little-endian uint16 hundredths of a point.
func (t *Table) Encode(w io.Writer) error {
	zw := gzip.NewWriter(w)
	buf := make([]byte, 2*len(t.v))
	for i, v := range t.v {
		binary.LittleEndian.PutUint16(buf[2*i:], uint16(math.Round(v*100)))
	}
	if _, err := zw.Write(buf); err != nil {
		return err
	}
	return zw.Close()
}

// Decode reads a table written by Encode.
func Decode(r Rules, data []byte) (*Table, error) {
	zr, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	raw, err := io.ReadAll(zr)
	if err != nil {
		return nil, err
	}
	want := fullMask + 1
	if r == Clubhouse {
		want *= numUps
	}
	if len(raw) != 2*want {
		return nil, errors.New("optimal: table size does not match the ruleset")
	}
	t := &Table{rules: r, v: make([]float64, want)}
	for i := range t.v {
		t.v[i] = float64(binary.LittleEndian.Uint16(raw[2*i:])) / 100
	}
	return t, nil
}
