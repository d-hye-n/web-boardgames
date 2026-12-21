// Package eq solves Blind Dice as a zero-sum game on each score sheet.
//
// Only the active ("main") player's sheet changes in a half-turn, and the
// other player's secret faces only ever hurt it. Playing for the final score
// difference therefore splits into one game per sheet: the owner maximizes
// the sheet's final total, the rival minimizes it. A sheet's state between
// half-turns is the set of filled slots plus whether the once-per-game triple
// fix is spent, 2^13 states in all. Solve works backwards from full sheets and
// records each state's value with equilibrium play: the main player's best
// fix, then the simultaneous pick (a matrix game, solved exactly by linear
// programming, so both sides play optimal mixed strategies), then the best
// slot to record.
//
// Scoring is written out here so the package does not depend on the engine;
// a test in package blinddice checks both agree on every hand.
package eq

import (
	"bytes"
	"compress/gzip"
	"encoding/binary"
	"errors"
	"io"
	"math"
	"math/bits"
	"math/rand"
	"runtime"
	"sort"
	"sync"
)

// Slot indices, in the engine's display order.
const (
	SlotTotal     = 6
	SlotFullHouse = 7
	SlotStraight4 = 8
	SlotStraight5 = 9
	SlotFour      = 10
	SlotFive      = 11
	NumSlots      = 12

	fullMask  = 1<<NumSlots - 1
	numStates = 1 << (NumSlots + 1)
)

// Counts is a multiset of dice: Counts[f-1] dice show face f.
type Counts [6]int8

func (c Counts) key() int {
	k, m := 0, 1
	for _, v := range c {
		k += int(v) * m
		m *= 6
	}
	return k
}

func (c Counts) size() int {
	n := 0
	for _, v := range c {
		n += int(v)
	}
	return n
}

func (c Counts) plus(o Counts) Counts {
	for i := range c {
		c[i] += o[i]
	}
	return c
}

// Faces lists the multiset low to high.
func (c Counts) Faces() []int {
	out := []int{}
	for f, v := range c {
		for n := int8(0); n < v; n++ {
			out = append(out, f+1)
		}
	}
	return out
}

// CountsOf turns faces (1-6) into Counts.
func CountsOf(faces []int) Counts {
	var c Counts
	for _, f := range faces {
		if f >= 1 && f <= 6 {
			c[f-1]++
		}
	}
	return c
}

var (
	hands     []Counts // the 252 five-dice hands
	handIndex []int16  // key -> hand
	scoreTab  [][NumSlots]int8
	sized     [4][]Counts // multisets of 0-3 dice
	fixes     []Counts    // every possible fix: multisets of 1-3 dice
	fixIndex  []int16     // key -> fix
	rolls     []roll      // the 56 outcomes of rolling three dice
)

type roll struct {
	p     float64
	fixes []int16 // distinct non-empty sub-multisets
}

func init() {
	handIndex = make([]int16, 46656)
	fixIndex = make([]int16, 46656)
	for i := range fixIndex {
		handIndex[i], fixIndex[i] = -1, -1
	}
	for n := 0; n <= 5; n++ {
		multisets(n, func(c Counts) {
			if n <= 3 {
				sized[n] = append(sized[n], c)
			}
			if n >= 1 && n <= 3 {
				fixIndex[c.key()] = int16(len(fixes))
				fixes = append(fixes, c)
			}
			if n == 5 {
				handIndex[c.key()] = int16(len(hands))
				hands = append(hands, c)
			}
		})
	}
	scoreTab = make([][NumSlots]int8, len(hands))
	for h, c := range hands {
		for s := 0; s < NumSlots; s++ {
			scoreTab[h][s] = int8(Score(c, s))
		}
	}
	for _, c := range sized[3] {
		r := roll{p: rollProb(c)}
		var walk func(f int, cur Counts)
		walk = func(f int, cur Counts) {
			if f == 6 {
				if cur.size() > 0 {
					r.fixes = append(r.fixes, fixIndex[cur.key()])
				}
				return
			}
			for n := int8(0); n <= c[f]; n++ {
				cur[f] = n
				walk(f+1, cur)
			}
		}
		walk(0, Counts{})
		rolls = append(rolls, r)
	}
}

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

func rollProb(c Counts) float64 {
	n := c.size()
	p := float64(fact(n)) / math.Pow(6, float64(n))
	for _, v := range c {
		p /= float64(fact(int(v)))
	}
	return p
}

func fact(n int) int {
	f := 1
	for i := 2; i <= n; i++ {
		f *= i
	}
	return f
}

// DiceForFix is how many faces the main player and the rival choose after a
// fix of n dice.
func DiceForFix(n int) (mainN, oppN int) {
	switch n {
	case 1:
		return 2, 2
	case 2:
		return 1, 2
	case 3:
		return 1, 1
	}
	return 0, 0
}

func cyclicRun(c Counts, n int) bool {
	for start := 0; start < 6; start++ {
		ok := true
		for k := 0; k < n; k++ {
			if c[(start+k)%6] == 0 {
				ok = false
				break
			}
		}
		if ok {
			return true
		}
	}
	return false
}

func combo(c Counts, slot int) int {
	maxC := int8(0)
	has2, has3 := false, false
	for _, v := range c {
		if v > maxC {
			maxC = v
		}
		has2 = has2 || v == 2
		has3 = has3 || v == 3
	}
	switch slot {
	case SlotFullHouse:
		if has2 && has3 {
			return 20
		}
	case SlotStraight4:
		if cyclicRun(c, 4) {
			return 20
		}
	case SlotStraight5:
		if cyclicRun(c, 5) {
			return 30
		}
	case SlotFour:
		if maxC >= 4 {
			return 20
		}
	}
	return 0
}

// Score is what a five-dice hand earns in a slot.
func Score(c Counts, slot int) int {
	switch {
	case slot < 6:
		return int(c[slot]) * (slot + 1)
	case slot == SlotTotal:
		s := 0
		for f, v := range c {
			s += (f + 1) * int(v)
		}
		return s
	case slot == SlotFive:
		for _, v := range c {
			if v == 5 {
				return 40
			}
		}
		best := 0
		for _, k := range []int{SlotFullHouse, SlotStraight4, SlotStraight5, SlotFour} {
			if s := combo(c, k); s > best {
				best = s
			}
		}
		return best
	}
	return combo(c, slot)
}

// State is one sheet between half-turns.
type State struct {
	Mask       int // bit s set: slot s is filled
	TripleUsed bool
}

func (s State) index() int {
	i := s.Mask
	if s.TripleUsed {
		i |= 1 << NumSlots
	}
	return i
}

// Table holds the equilibrium value of every sheet state: the points the
// sheet's owner still gets from here with both players playing optimally.
type Table struct {
	v []float64
}

// Value of a state; a full sheet is worth nothing more.
func (t *Table) Value(s State) float64 {
	if s.Mask == fullMask {
		return 0
	}
	return t.v[s.index()]
}

// legalSlots mirrors the engine: open slots the hand satisfies, or every open
// slot when none does.
func legalSlots(h int, mask int) []int {
	var sat, open []int
	for s := 0; s < NumSlots; s++ {
		if mask&(1<<s) != 0 {
			continue
		}
		open = append(open, s)
		if scoreTab[h][s] > 0 {
			sat = append(sat, s)
		}
	}
	if len(sat) > 0 {
		return sat
	}
	return open
}

// after fills dst[h]: the value of recording hand h at its best slot from
// mask, the sheet then going on with the triple flag given.
func (t *Table) after(mask int, triple bool, dst *[252]float64) {
	for h := range hands {
		best := math.Inf(-1)
		for _, s := range legalSlots(h, mask) {
			v := float64(scoreTab[h][s]) + t.Value(State{mask | 1<<s, triple})
			if v > best {
				best = v
			}
		}
		dst[h] = best
	}
}

// pickMatrix builds the simultaneous-pick payoffs after a fix: rows are the
// main player's faces, columns the rival's.
func pickMatrix(fix Counts, after *[252]float64) (rows, cols []Counts, a [][]float64) {
	mN, oN := DiceForFix(fix.size())
	rows, cols = sized[mN], sized[oN]
	a = make([][]float64, len(rows))
	for i, r := range rows {
		a[i] = make([]float64, len(cols))
		base := fix.plus(r)
		for j, c := range cols {
			a[i][j] = after[handIndex[base.plus(c).key()]]
		}
	}
	return rows, cols, a
}

// Solve computes the table. It runs for a while, so the server ships the
// result (see Encode).
func Solve() *Table {
	t := &Table{v: make([]float64, numStates)}
	byFilled := make([][]int, NumSlots)
	for mask := 0; mask < fullMask; mask++ {
		n := bits.OnesCount(uint(mask))
		byFilled[n] = append(byFilled[n], mask)
	}
	for n := NumSlots - 1; n >= 0; n-- {
		jobs := make(chan State)
		var wg sync.WaitGroup
		for w := 0; w < runtime.NumCPU(); w++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for s := range jobs {
					t.v[s.index()] = t.solveState(s)
				}
			}()
		}
		for _, mask := range byFilled[n] {
			jobs <- State{mask, false}
			jobs <- State{mask, true}
		}
		close(jobs)
		wg.Wait()
	}
	return t
}

func (t *Table) solveState(s State) float64 {
	var same, spent [252]float64
	t.after(s.Mask, s.TripleUsed, &same)
	if !s.TripleUsed {
		t.after(s.Mask, true, &spent)
	}
	g := make([]float64, len(fixes))
	for i := range g {
		g[i] = math.NaN()
	}
	total := 0.0
	for _, r := range rolls {
		best := math.Inf(-1)
		for _, fi := range r.fixes {
			f := fixes[fi]
			if f.size() == 3 && s.TripleUsed {
				continue
			}
			if math.IsNaN(g[fi]) {
				after := &same
				if f.size() == 3 {
					after = &spent
				}
				_, _, a := pickMatrix(f, after)
				g[fi], _, _ = SolveMatrix(a)
			}
			if g[fi] > best {
				best = g[fi]
			}
		}
		total += r.p * best
	}
	return total
}

// FixOption is one way to fix dice from the rolled three.
type FixOption struct {
	Indices []int   // positions in the rolled dice
	Faces   []int   // their faces, low to high
	Value   float64 // equilibrium points still to come on this sheet
}

// FixOptions ranks every allowed fix, best first.
func (t *Table) FixOptions(s State, rolled [3]int) []FixOption {
	var same, spent [252]float64
	t.after(s.Mask, s.TripleUsed, &same)
	if !s.TripleUsed {
		t.after(s.Mask, true, &spent)
	}
	seen := map[int]bool{}
	var out []FixOption
	for m := 1; m < 8; m++ {
		var idx, faces []int
		for i := 0; i < 3; i++ {
			if m&(1<<i) != 0 {
				idx = append(idx, i)
				faces = append(faces, rolled[i])
			}
		}
		if len(idx) == 3 && s.TripleUsed {
			continue
		}
		f := CountsOf(faces)
		if seen[f.key()] {
			continue
		}
		seen[f.key()] = true
		after := &same
		if len(idx) == 3 {
			after = &spent
		}
		_, _, a := pickMatrix(f, after)
		v, _, _ := SolveMatrix(a)
		out = append(out, FixOption{Indices: idx, Faces: f.Faces(), Value: v})
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Value > out[j].Value })
	return out
}

// Mix is one side's equilibrium strategy in the pick.
type Mix struct {
	Faces [][]int
	Prob  []float64
}

// Sample draws faces from the mix.
func (m Mix) Sample(rng *rand.Rand) []int {
	x := rng.Float64()
	for i, p := range m.Prob {
		if x < p {
			return m.Faces[i]
		}
		x -= p
	}
	return m.Top(1).Faces[0] // rounding left a sliver
}

// Top lists up to n choices by probability, dropping ones under 1%.
func (m Mix) Top(n int) Mix {
	idx := make([]int, len(m.Prob))
	for i := range idx {
		idx[i] = i
	}
	sort.SliceStable(idx, func(a, b int) bool { return m.Prob[idx[a]] > m.Prob[idx[b]] })
	var out Mix
	for k, i := range idx {
		if len(out.Prob) == n || (k > 0 && m.Prob[i] < 0.01) {
			break
		}
		out.Faces = append(out.Faces, m.Faces[i])
		out.Prob = append(out.Prob, m.Prob[i])
	}
	return out
}

// Pick is the solved simultaneous pick after a fix.
type Pick struct {
	Value float64 // equilibrium points still to come on the main player's sheet
	Main  Mix
	Rival Mix
}

// PickGame solves the pick for the main player's sheet state s (before the
// fix) after fixing the given faces.
func (t *Table) PickGame(s State, fixed []int) Pick {
	f := CountsOf(fixed)
	var after [252]float64
	t.after(s.Mask, s.TripleUsed || f.size() == 3, &after)
	rows, cols, a := pickMatrix(f, &after)
	v, x, y := SolveMatrix(a)
	p := Pick{Value: v}
	for i, r := range rows {
		p.Main.Faces = append(p.Main.Faces, r.Faces())
		p.Main.Prob = append(p.Main.Prob, x[i])
	}
	for j, c := range cols {
		p.Rival.Faces = append(p.Rival.Faces, c.Faces())
		p.Rival.Prob = append(p.Rival.Prob, y[j])
	}
	return p
}

// SlotOption is one slot the main player may record.
type SlotOption struct {
	Slot   int
	Points int
	Value  float64 // points now plus the sheet's equilibrium value afterwards
}

// SlotOptions ranks the legal slots for five dice, best first. s is the
// sheet with this half-turn's triple fix already counted.
func (t *Table) SlotOptions(s State, dice [5]int) []SlotOption {
	h := int(handIndex[CountsOf(dice[:]).key()])
	var out []SlotOption
	for _, sl := range legalSlots(h, s.Mask) {
		pts := int(scoreTab[h][sl])
		out = append(out, SlotOption{Slot: sl, Points: pts, Value: float64(pts) + t.Value(State{s.Mask | 1<<sl, s.TripleUsed})})
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Value > out[j].Value })
	return out
}

// SolveMatrix solves the zero-sum game where the row player receives a[i][j]
// and maximizes: the game's value and both optimal mixed strategies.
func SolveMatrix(a [][]float64) (v float64, x, y []float64) {
	m, n := len(a), len(a[0])
	x, y = make([]float64, m), make([]float64, n)

	// A pure saddle point needs no LP (common when one pick dominates).
	maximin, bi := math.Inf(-1), 0
	for i := range a {
		lo := math.Inf(1)
		for _, w := range a[i] {
			lo = math.Min(lo, w)
		}
		if lo > maximin {
			maximin, bi = lo, i
		}
	}
	minimax, bj := math.Inf(1), 0
	lo := math.Inf(1)
	for j := 0; j < n; j++ {
		hi := math.Inf(-1)
		for i := 0; i < m; i++ {
			hi = math.Max(hi, a[i][j])
			lo = math.Min(lo, a[i][j])
		}
		if hi < minimax {
			minimax, bj = hi, j
		}
	}
	if minimax-maximin < 1e-9 {
		x[bi], y[bj] = 1, 1
		return maximin, x, y
	}

	// Column player's LP on the shifted, all-positive matrix B:
	// maximize sum q subject to B q <= 1, q >= 0. Then the value of B is
	// 1/sum q, y = q/sum q, and the row duals give x.
	shift := 1 - lo
	w := n + m + 1
	tab := make([][]float64, m+1)
	for i := 0; i < m; i++ {
		tab[i] = make([]float64, w)
		for j := 0; j < n; j++ {
			tab[i][j] = a[i][j] + shift
		}
		tab[i][n+i] = 1
		tab[i][w-1] = 1
	}
	tab[m] = make([]float64, w)
	for j := 0; j < n; j++ {
		tab[m][j] = -1
	}
	basis := make([]int, m)
	for i := range basis {
		basis[i] = n + i
	}
	const eps = 1e-12
	for iter := 0; ; iter++ {
		enter := -1
		if iter < 200 {
			most := -eps
			for j := 0; j < w-1; j++ {
				if tab[m][j] < most {
					most, enter = tab[m][j], j
				}
			}
		} else { // Bland's rule: no cycling
			for j := 0; j < w-1; j++ {
				if tab[m][j] < -eps {
					enter = j
					break
				}
			}
		}
		if enter < 0 {
			break
		}
		leave, best := -1, math.Inf(1)
		for i := 0; i < m; i++ {
			if tab[i][enter] > eps {
				r := tab[i][w-1] / tab[i][enter]
				if r < best-1e-15 || (r <= best+1e-15 && leave >= 0 && basis[i] < basis[leave]) {
					best, leave = r, i
				}
			}
		}
		if leave < 0 {
			break // cannot happen: B is positive, so the LP is bounded
		}
		pv := tab[leave][enter]
		for j := range tab[leave] {
			tab[leave][j] /= pv
		}
		for i := 0; i <= m; i++ {
			if i == leave || tab[i][enter] == 0 {
				continue
			}
			f := tab[i][enter]
			for j := range tab[i] {
				tab[i][j] -= f * tab[leave][j]
			}
		}
		basis[leave] = enter
	}
	sum := tab[m][w-1]
	for i, b := range basis {
		if b < n {
			y[b] = tab[i][w-1] / sum
		}
	}
	for i := 0; i < m; i++ {
		x[i] = math.Max(0, tab[m][n+i]) / sum
	}
	normalize(x)
	normalize(y)
	return 1/sum - shift, x, y
}

func normalize(p []float64) {
	s := 0.0
	for _, v := range p {
		s += v
	}
	if s > 0 {
		for i := range p {
			p[i] /= s
		}
	}
}

// Encode writes the table as gzip'd little-endian float32s.
func (t *Table) Encode(w io.Writer) error {
	zw := gzip.NewWriter(w)
	buf := make([]byte, 4*len(t.v))
	for i, v := range t.v {
		binary.LittleEndian.PutUint32(buf[4*i:], math.Float32bits(float32(v)))
	}
	if _, err := zw.Write(buf); err != nil {
		return err
	}
	return zw.Close()
}

// Decode reads a table written by Encode.
func Decode(data []byte) (*Table, error) {
	zr, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	raw, err := io.ReadAll(zr)
	if err != nil {
		return nil, err
	}
	if len(raw) != 4*numStates {
		return nil, errors.New("eq: table size mismatch")
	}
	t := &Table{v: make([]float64, numStates)}
	for i := range t.v {
		t.v[i] = float64(math.Float32frombits(binary.LittleEndian.Uint32(raw[4*i:])))
	}
	return t, nil
}

// StartValue is the equilibrium total of a fresh sheet.
func (t *Table) StartValue() float64 { return t.Value(State{}) }
