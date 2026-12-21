package numcode

import (
	"math"
	mrand "math/rand"
	"testing"

	"webboardgames/internal/game"
)

// bruteRow enumerates every filling of a single row's hidden slots and
// returns the weighted marginals, for checking the DP.
func bruteRow(v inferView, row []slotInfo) rowProbs {
	out := make(rowProbs, len(row))
	pick := make([]int, len(row))
	total := 0.0
	var rec func(i, last, mask int, w float64)
	rec = func(i, last, mask int, w float64) {
		if i == len(row) {
			total += w
			for k, n := range pick {
				out[k][n] += w
			}
			return
		}
		s := row[i]
		if s.open {
			pick[i] = numOf(s.tile)
			if isJoker(s.tile) {
				rec(i+1, last, mask|1<<s.color, w)
			} else if sortKey(s.tile) >= last {
				rec(i+1, sortKey(s.tile)+1, mask, w)
			}
			return
		}
		for n := 0; n < numKinds; n++ {
			id := tileID(s.color, n)
			if v.seen[id] || s.not&(1<<n) != 0 {
				continue
			}
			ww := w
			if s.soft&(1<<n) != 0 {
				ww *= softGuessWeight
			}
			pick[i] = n
			if n == JokerNum {
				if !v.jokers || s.places == 0 || mask&(1<<s.color) != 0 {
					continue
				}
				rec(i+1, last, mask|1<<s.color, ww/float64(s.places))
			} else if k := sortKey(id); k >= last {
				rec(i+1, k+1, mask, ww)
			}
		}
	}
	rec(0, 0, 0, 1)
	for i := range out {
		for n := range out[i] {
			out[i][n] /= total
		}
	}
	return out
}

func TestInferMatchesBruteForce(t *testing.T) {
	rng := mrand.New(mrand.NewSource(7))
	for trial := 0; trial < 400; trial++ {
		v := inferView{jokers: trial%3 != 0}
		// A true row: some numbers, maybe jokers at random places.
		perm := rng.Perm(NumNumbers)
		size := 3 + rng.Intn(4)
		truth := append([]int(nil), perm[:size]...)
		sortRow(truth)
		if v.jokers {
			for c := Black; c <= White; c++ {
				if rng.Intn(2) == 0 {
					at := rng.Intn(len(truth) + 1)
					truth = append(truth[:at], append([]int{tileID(c, JokerNum)}, truth[at:]...)...)
				}
			}
		}
		// Some other tiles the viewer knows about.
		for _, id := range perm[size : size+rng.Intn(6)] {
			v.seen[id] = true
		}
		var row []slotInfo
		for _, id := range truth {
			s := slotInfo{color: colorOf(id), tile: -1}
			if isJoker(id) || rng.Intn(2) == 0 {
				s.places = 2 + rng.Intn(5)
			}
			if rng.Intn(4) == 0 {
				s.open, s.tile = true, id
				v.seen[id] = true
			}
			for k := 0; k < 2; k++ {
				if n := rng.Intn(numKinds); n != numOf(id) {
					if rng.Intn(2) == 0 {
						s.not |= 1 << n
					} else {
						s.soft |= 1 << n
					}
				}
			}
			row = append(row, s)
		}
		v.rows = [][]slotInfo{row}
		got := infer(v)[0]
		want := bruteRow(v, row)
		for i := range row {
			for n := 0; n < numKinds; n++ {
				if math.Abs(got[i][n]-want[i][n]) > 1e-9 {
					t.Fatalf("trial %d slot %d num %d: dp %.6f brute %.6f", trial, i, n, got[i][n], want[i][n])
				}
			}
			if !row[i].open && got[i][numOf(truth[i])] <= 0 {
				t.Fatalf("trial %d: truth excluded at %d", trial, i)
			}
		}
	}
}

func sortRow(r []int) {
	for i := 1; i < len(r); i++ {
		for j := i; j > 0 && sortKey(r[j]) < sortKey(r[j-1]); j-- {
			r[j], r[j-1] = r[j-1], r[j]
		}
	}
}

// baselineAction is the old style of bot: every possible number equally
// likely, guess among the tiles with the fewest options, stop unless sure.
func baselineAction(g *Game, seat int) map[string]int {
	bs := g.beliefs(seat)
	type opt struct{ p, i int }
	var best []opt
	minN := 99
	for p, pl := range g.players {
		if p == seat || pl.Out {
			continue
		}
		for i, id := range pl.Row {
			if g.revealed[id] {
				continue
			}
			n := 0
			for k := 0; k < numKinds; k++ {
				if bs[p][i][k] > 0 {
					n++
				}
			}
			if n == 0 {
				continue
			}
			if n < minN {
				minN, best = n, nil
			}
			if n == minN {
				best = append(best, opt{p, i})
			}
		}
	}
	if g.phase == PhaseDecide && minN > 1 {
		return nil
	}
	o := best[g.rng.Intn(len(best))]
	var nums []int
	for k := 0; k < numKinds; k++ {
		if bs[o.p][o.i][k] > 0 {
			nums = append(nums, k)
		}
	}
	m := map[string]int{"target": o.p, "index": o.i, "num": nums[g.rng.Intn(len(nums))]}
	if g.drawn >= 0 && isJoker(g.drawn) && g.slot < 0 {
		m["slot"] = g.rng.Intn(len(g.players[seat].Row) + 1)
	}
	return m
}

// duel plays 2-player games between two styles and returns how often
// style a won. A style is "hard", "easy" or "base" (baselineAction).
func duel(t *testing.T, a, b string, jokers bool, games int) float64 {
	level := func(s string) string {
		if s == "easy" {
			return game.BotEasy
		}
		return game.BotHard
	}
	wins := 0
	for seed := int64(0); seed < int64(games); seed++ {
		ps := players(2, true)
		as := int(seed % 2)
		ps[as].BotLevel, ps[1-as].BotLevel = level(a), level(b)
		style := map[int]string{as: a, 1 - as: b}
		g, _ := newWithSeed(ps, seed, Options{Jokers: jokers})
		for step := 0; step < 500 && g.phase != PhaseDone; step++ {
			id := g.CurrentTurnPlayerID()
			seat := g.seatOf(id)
			act1, ok := g.BotAction(id)
			if !ok {
				t.Fatalf("seed %d: no move in %s", seed, g.phase)
			}
			if style[seat] == "base" && (g.phase == PhaseGuess || g.phase == PhaseDecide) {
				if m := baselineAction(g, seat); m == nil {
					act1 = act("stop", nil)
				} else {
					act1 = act("guess", m)
				}
			}
			if _, err := g.ApplyAction(id, act1); err != nil {
				t.Fatalf("seed %d: %v", seed, err)
			}
		}
		if g.phase != PhaseDone {
			t.Fatalf("seed %d: game did not end", seed)
		}
		if !g.players[as].Out {
			wins++
		}
	}
	return float64(wins) / float64(games)
}

func TestBotLevels(t *testing.T) {
	if testing.Short() {
		t.Skip("long")
	}
	for _, jokers := range []bool{false, true} {
		hb := duel(t, "hard", "base", jokers, 300)
		eb := duel(t, "easy", "base", jokers, 300)
		he := duel(t, "hard", "easy", jokers, 300)
		t.Logf("jokers=%v: hard vs base %.0f%%, easy vs base %.0f%%, hard vs easy %.0f%%", jokers, hb*100, eb*100, he*100)
		if hb < 0.6 || he < 0.6 {
			t.Errorf("jokers=%v: hard bot too weak", jokers)
		}
	}
}

// A mid-game 4-player table: the heaviest snapshot case.
func BenchmarkBeliefs4p(b *testing.B) {
	g, _ := newWithSeed(players(4, true), 3, Options{Jokers: true})
	for step := 0; step < 30 && g.phase != PhaseDone; step++ {
		id := g.CurrentTurnPlayerID()
		a, _ := g.BotAction(id)
		g.ApplyAction(id, a)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		g.beliefs(0)
	}
}
