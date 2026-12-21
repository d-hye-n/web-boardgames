package numcode

// Exact-ish inference of hidden tiles.
//
// For one row the hidden tiles can be enumerated with a small DP: walking
// left to right, the state is (smallest sort key the next numbered tile may
// take, which jokers this row already used). Forward and backward sums give,
// for every slot, the weight of all row assignments that put tile t there,
// i.e. its probability under "every consistent assignment is equally
// likely". Rows are coupled only by "a tile is in one place", handled with a
// few mean-field passes (each row sees the others' probabilities as
// "probably taken elsewhere").
//
// The easy bot uses the same DP with cruder weights: it ignores who named
// what, treats every hidden slot as an equally likely joker spot and does
// not couple rows.
//
// Public facts used besides colours, order and reveals:
//   - wrong guesses on a slot (hard: that number is out);
//   - a player's own guesses: nobody names a tile they hold, so a tile the
//     owner guessed while holding this slot is unlikely (soft weight);
//   - a joker's place was a free choice among the gaps of the row at that
//     time (weight 1/places — a numbered tile's place is forced).

const (
	softGuessWeight = 0.15
	numKinds        = MaxNum + 2 // 0..11 and JokerNum
	keyStates       = NumNumbers + 1
	mfPasses        = 4
)

type slotInfo struct {
	color  int
	open   bool
	tile   int    // when open
	not    uint32 // numbers ruled out (bit n)
	soft   uint32 // numbers the owner named while holding it
	places int    // 0 = dealt (never a joker), else gaps it could go to
}

type inferView struct {
	rows   [][]slotInfo
	seen   [NumTiles]bool // tiles whose place the viewer knows
	jokers bool
	alone  bool // rows are not coupled (easy)
}

// probs[i][n] = chance that slot i of a row shows number n (JokerNum = joker).
type rowProbs [][numKinds]float64

// guessRec remembers who named which tile and what they held then.
type guessRec struct {
	seat int
	tile int
	held uint32 // bit per tile id in the guesser's row or hand
}

func (g *Game) slotOf(p, id int) slotInfo {
	s := slotInfo{color: colorOf(id), open: g.revealed[id], tile: id, places: g.places[id]}
	if !s.open {
		s.tile = -1
	}
	for _, n := range g.wrong[id] {
		s.not |= 1 << n
	}
	for _, r := range g.guesses {
		if r.seat == p && r.held&(1<<id) != 0 {
			s.soft |= 1 << numOf(r.tile)
		}
	}
	return s
}

// viewFor builds what seat `viewer` (-1 = the public) knows. Rows are in
// seat order; the viewer's own row is left empty. When someone else holds a
// drawn tile it is added as a last one-slot row so it takes its share.
// hard=false gives the easy bot's cruder view.
func (g *Game) viewFor(viewer int, hard bool) inferView {
	v := inferView{jokers: g.opts.Jokers, alone: !hard}
	for id := 0; id < NumTiles; id++ {
		v.seen[id] = g.revealed[id]
	}
	if viewer >= 0 {
		for _, id := range g.players[viewer].Row {
			v.seen[id] = true
		}
		if viewer == g.turn && g.drawn >= 0 {
			v.seen[g.drawn] = true
		}
	}
	for p, pl := range g.players {
		var row []slotInfo
		if p != viewer {
			for _, id := range pl.Row {
				s := g.slotOf(p, id)
				if !hard {
					s.soft, s.places = 0, len(pl.Row)
				}
				row = append(row, s)
			}
		}
		v.rows = append(v.rows, row)
	}
	if g.drawn >= 0 && viewer != g.turn {
		v.rows = append(v.rows, []slotInfo{{color: colorOf(g.drawn), tile: -1, places: 1}})
	}
	return v
}

// infer returns per-slot probabilities for every row of v.
func infer(v inferView) []rowProbs {
	out := make([]rowProbs, len(v.rows))
	var taken [][NumTiles]float64 // per row: P(tile is in this row)
	for pass := 0; pass < mfPasses; pass++ {
		var sum [NumTiles]float64
		for _, t := range taken {
			for id := range t {
				sum[id] += t[id]
			}
		}
		next := make([][NumTiles]float64, len(v.rows))
		changed := false
		for r, row := range v.rows {
			if len(row) == 0 {
				continue
			}
			avail := func(id int) float64 {
				if taken == nil {
					return 1
				}
				return max(1-(sum[id]-taken[r][id]), 1e-3)
			}
			p, ok := inferRow(v, row, avail)
			if !ok { // should not happen; fall back to the row alone
				p, _ = inferRow(v, row, func(int) float64 { return 1 })
			}
			out[r] = p
			for i, s := range row {
				if s.open {
					continue
				}
				for n := 0; n < numKinds; n++ {
					next[r][tileID(s.color, n)] += p[i][n]
				}
			}
			if taken != nil {
				for id := range next[r] {
					if d := next[r][id] - taken[r][id]; d > 1e-4 || d < -1e-4 {
						changed = true
					}
				}
			}
		}
		if v.alone || len(v.rows) < 2 || (taken != nil && !changed) {
			break
		}
		taken = next
	}
	return out
}

type dpTable [keyStates][4]float64

func inferRow(v inferView, row []slotInfo, avail func(int) float64) (rowProbs, bool) {
	n := len(row)
	// each calls f for every way slot i can be filled from state (last, mask).
	each := func(i, last, mask int, f func(num int, w float64, nl, nm int)) {
		s := row[i]
		if s.open {
			if isJoker(s.tile) {
				f(JokerNum, 1, last, mask|1<<s.color)
			} else if k := sortKey(s.tile); k >= last {
				f(numOf(s.tile), 1, k+1, mask)
			}
			return
		}
		weight := func(num int) float64 {
			id := tileID(s.color, num)
			if v.seen[id] || s.not&(1<<num) != 0 {
				return 0
			}
			w := avail(id)
			if s.soft&(1<<num) != 0 {
				w *= softGuessWeight
			}
			return w
		}
		for num := 0; num <= MaxNum; num++ {
			k := num*2 + s.color
			if k < last {
				continue
			}
			if w := weight(num); w > 0 {
				f(num, w, k+1, mask)
			}
		}
		if v.jokers && s.places > 0 && mask&(1<<s.color) == 0 {
			if w := weight(JokerNum); w > 0 {
				f(JokerNum, w/float64(s.places), last, mask|1<<s.color)
			}
		}
	}

	back := make([]dpTable, n+1)
	for l := range back[n] {
		for m := range back[n][l] {
			back[n][l][m] = 1
		}
	}
	for i := n - 1; i >= 0; i-- {
		for l := 0; l < keyStates; l++ {
			for m := 0; m < 4; m++ {
				sum := 0.0
				each(i, l, m, func(_ int, w float64, nl, nm int) { sum += w * back[i+1][nl][nm] })
				back[i][l][m] = sum
			}
		}
	}
	total := back[0][0][0]
	out := make(rowProbs, n)
	if total <= 0 {
		return out, false
	}
	var cur dpTable
	cur[0][0] = 1
	for i := 0; i < n; i++ {
		var next dpTable
		for l := 0; l < keyStates; l++ {
			for m := 0; m < 4; m++ {
				c := cur[l][m]
				if c == 0 {
					continue
				}
				each(i, l, m, func(num int, w float64, nl, nm int) {
					next[nl][nm] += c * w
					out[i][num] += c * w * back[i+1][nl][nm] / total
				})
			}
		}
		cur = next
	}
	return out, true
}

// beliefs is infer from a seat's point of view (-1 = public), indexed by
// seat; the viewer's own row is empty.
func (g *Game) beliefs(viewer int) []rowProbs { return g.beliefsAs(viewer, true) }

func (g *Game) beliefsAs(viewer int, hard bool) []rowProbs {
	return infer(g.viewFor(viewer, hard))[:len(g.players)]
}
