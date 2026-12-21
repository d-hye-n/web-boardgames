package bwduel

import "math"

// A stronger bot, in two optional steps:
//
//  1. Look-ahead: every candidate tile is scored by the chance of winning
//     the match afterwards, valuing the hands left with "the rest of the
//     tiles get paired at random" (computed exactly). No fixed "a big tile
//     costs this much" constant: saving big tiles matters exactly as much as
//     the remaining rounds make it matter.
//  2. Weighted worlds: instead of counting every opponent assignment that
//     fits once, each is weighted by how plausible the opponent's plays were
//     (a loser usually throws something small, a winner usually wins
//     cheaply). The weights never go below a floor, so a bluffer only
//     misleads the bot so far.

const (
	weightFloor = 0.3 // weight kept by the least plausible play
	dumpDecay   = 0.7 // per step above the smallest possible losing tile
	cheapDecay  = 0.7 // per step above the smallest possible winning tile
)

type mask uint16 // bit n = tile n (1..9)

func handMask(h [NumTiles + 1]bool) mask {
	var m mask
	for n := 1; n <= NumTiles; n++ {
		if h[n] {
			m |= 1 << n
		}
	}
	return m
}

// world groups the opponent assignments that leave the same hand (and, when
// they lead this round, the same face-down tile).
type world struct {
	opp     mask
	pending int
	w       float64
}

// worlds enumerates what the opponent may hold, weighted (weighted=true) or
// each fitting assignment counted once.
func (g *Game) worlds(me int, weighted bool) []world {
	opp := 1 - me
	pendingColor := -1
	if g.phase == PhaseFollow && g.leader == opp {
		pendingColor = colorOf(g.leadTile)
	}
	acc := map[[2]int]float64{}
	var used [NumTiles + 1]bool
	var rec func(r int, w float64)
	rec = func(r int, w float64) {
		if r == len(g.history) {
			var left mask
			for n := 1; n <= NumTiles; n++ {
				if !used[n] {
					left |= 1 << n
				}
			}
			if pendingColor < 0 {
				acc[[2]int{int(left), 0}] += w
				return
			}
			for n := 1; n <= NumTiles; n++ {
				if !used[n] && colorOf(n) == pendingColor {
					acc[[2]int{int(left &^ (1 << n)), n}] += w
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
			f := 1.0
			if weighted && h.Leader == me {
				f = followPlausibility(n, h, me, used)
			}
			used[n] = true
			rec(r+1, w*f)
			used[n] = false
		}
	}
	rec(0, 1)
	out := make([]world, 0, len(acc))
	for k, w := range acc {
		out = append(out, world{opp: mask(k[0]), pending: k[1], w: w})
	}
	return out
}

// followPlausibility: how natural it was for the opponent to answer my lead
// with n. Losing answers are expected to be small, winning ones just big
// enough; measured from the smallest tile of that colour that could have
// done the same job (among tiles not yet known used in this world).
func followPlausibility(n int, h Round, me int, used [NumTiles + 1]bool) float64 {
	mine := h.Tiles[me]
	c := colorOf(n)
	steps := 0
	for k := 1; k < n; k++ {
		if used[k] || colorOf(k) != c {
			continue
		}
		if (h.Winner == me && k < mine) || (h.Winner == 1-me && k > mine) {
			steps++
		}
	}
	decay := dumpDecay
	if h.Winner != me {
		decay = cheapDecay
	}
	return weightFloor + (1-weightFloor)*math.Pow(decay, float64(steps))
}

// future[d+9] = chance the rest of the match changes (my wins − theirs) by
// d when the remaining tiles are paired uniformly at random.
type future [2*NumTiles + 1]float64

type brain struct {
	memo map[uint32]*future
}

func newBrain() *brain { return &brain{memo: map[uint32]*future{}} }

func (b *brain) future(mine, opp mask) *future {
	key := uint32(mine)<<16 | uint32(opp)
	if f, ok := b.memo[key]; ok {
		return f
	}
	var my, th []int
	for n := 1; n <= NumTiles; n++ {
		if mine&(1<<n) != 0 {
			my = append(my, n)
		}
		if opp&(1<<n) != 0 {
			th = append(th, n)
		}
	}
	f := &future{}
	if len(my) != len(th) || len(my) == 0 {
		f[NumTiles] = 1
		b.memo[key] = f
		return f
	}
	// dp over which of their tiles are already paired with my first i tiles.
	k := len(th)
	dp := make([]future, 1<<k)
	dp[0][NumTiles] = 1
	for m := 0; m < 1<<k; m++ {
		i := popcount(m)
		if i >= k {
			continue
		}
		free := k - i
		for j := 0; j < k; j++ {
			if m&(1<<j) != 0 {
				continue
			}
			step := 0
			if my[i] > th[j] {
				step = 1
			} else if my[i] < th[j] {
				step = -1
			}
			for d := range dp[m] {
				if p := dp[m][d]; p > 0 {
					dp[m|1<<j][d+step] += p / float64(free)
				}
			}
		}
	}
	*f = dp[1<<k-1]
	b.memo[key] = f
	return f
}

func popcount(m int) int {
	c := 0
	for ; m > 0; m &= m - 1 {
		c++
	}
	return c
}

// matchValue: chance to win the match (draw = ½) from a score difference
// diff with these hands left.
func (b *brain) matchValue(diff int, mine, opp mask) float64 {
	f := b.future(mine, opp)
	v := 0.0
	for i, p := range f {
		switch t := diff + i - NumTiles; {
		case t > 0:
			v += p
		case t == 0:
			v += p / 2
		}
	}
	return v
}

func outcome(a, b int) int {
	switch {
	case a > b:
		return 1
	case a < b:
		return -1
	}
	return 0
}

// followModel is how the opponent is assumed to answer a lead of colour c
// from hand h: mostly the old bot's rule (win cheaply if likely, else dump
// small) judged against my remaining tiles of that colour, a little of
// anything.
func followModel(h mask, c int, myLeft mask) []float64 {
	probs := make([]float64, NumTiles+1)
	var cands []int
	for n := 1; n <= NumTiles; n++ {
		if myLeft&(1<<n) != 0 && colorOf(n) == c {
			cands = append(cands, n)
		}
	}
	best, bestV, cnt := 0, -1e9, 0
	for t := 1; t <= NumTiles; t++ {
		if h&(1<<t) == 0 {
			continue
		}
		cnt++
		win, tie := 0, 0
		for _, n := range cands {
			if n < t {
				win++
			} else if n == t {
				tie++
			}
		}
		w := float64(max(len(cands), 1))
		v := float64(win)/w + 0.4*float64(tie)/w - 0.045*float64(t)
		if v > bestV {
			best, bestV = t, v
		}
	}
	for t := 1; t <= NumTiles; t++ {
		if h&(1<<t) != 0 {
			probs[t] = 0.3 / float64(cnt)
		}
	}
	probs[best] += 0.7
	return probs
}

// smartTile picks the tile with the best match-winning chance. When leading
// with temp > 0 it picks at random, favouring good tiles (softmax over the
// winning chances with temperature temp), so its leads are hard to read.
func (g *Game) smartTile(me int, weighted bool, temp float64) int {
	b := newBrain()
	ws := g.worlds(me, weighted)
	mine := handMask(g.p[me].Hand)
	diff := g.p[me].Wins - g.p[1-me].Wins
	best, bestV := 0, -1.0
	var vals [NumTiles + 1]float64
	for t := 1; t <= NumTiles; t++ {
		if mine&(1<<t) == 0 {
			continue
		}
		left := mine &^ (1 << t)
		v, tot := 0.0, 0.0
		for _, w := range ws {
			tot += w.w
			if g.phase == PhaseFollow {
				v += w.w * b.matchValue(diff+outcome(t, w.pending), left, w.opp)
				continue
			}
			probs := followModel(w.opp, colorOf(t), mine)
			for r := 1; r <= NumTiles; r++ {
				if probs[r] > 0 {
					v += w.w * probs[r] * b.matchValue(diff+outcome(t, r), left, w.opp&^(1<<r))
				}
			}
		}
		if tot > 0 {
			v /= tot
		}
		vals[t] = v
		if v > bestV+1e-9 || (math.Abs(v-bestV) <= 1e-9 && g.rng.Intn(2) == 0) {
			best, bestV = t, v
		}
	}
	if temp > 0 && g.phase == PhaseLead {
		var w [NumTiles + 1]float64
		sum := 0.0
		for t := 1; t <= NumTiles; t++ {
			if mine&(1<<t) != 0 {
				w[t] = math.Exp((vals[t] - bestV) / temp)
				sum += w[t]
			}
		}
		r := g.rng.Float64() * sum
		for t := 1; t <= NumTiles; t++ {
			if r -= w[t]; w[t] > 0 && r < 0 {
				return t
			}
		}
	}
	return best
}
