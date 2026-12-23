package london

import (
	"fmt"
	mrand "math/rand"
	"os"
	"runtime"
	"strconv"
	"sync"
	"testing"
	"time"
)

type brain struct {
	w     weights
	width int
}

// playOut lets brains play a whole match and returns the final table.
func playOut(n int, seed int64, short bool, brains []brain, spy func(*table, move)) *table {
	rng := mrand.New(mrand.NewSource(seed))
	t := newTable(n, short, rng)
	for t.Phase != phaseOver {
		if t.Phase == phaseBreak {
			t.startRail(rng)
			continue
		}
		b := brains[t.cur()]
		var m move
		if b.width < 0 {
			m = t.easy(&b.w, rng)
		} else {
			m = t.choose(&b.w, b.width)
		}
		if spy != nil {
			spy(t, m)
		}
		if t.do(m) != nil {
			if err := t.do(t.idleMove(t.cur())); err != nil {
				panic(err)
			}
		}
	}
	return t
}

// parallel uses a quarter of the cores: this once switched a laptop off.
func parallel(n int, f func(i int)) {
	var wg sync.WaitGroup
	sem := make(chan struct{}, max(1, runtime.NumCPU()/4))
	for i := 0; i < n; i++ {
		wg.Add(1)
		sem <- struct{}{}
		go func() {
			defer func() { <-sem; wg.Done() }()
			f(i)
		}()
	}
	wg.Wait()
}

// TestBotScores prints how the bot scores against itself (TUNE=1).
func TestBotScores(t *testing.T) {
	if os.Getenv("TUNE") == "" {
		t.Skip("set TUNE=1")
	}
	games, _ := strconv.Atoi(os.Getenv("GAMES"))
	games = max(games, 40)
	width, _ := strconv.Atoi(os.Getenv("WIDTH"))
	for n := 2; n <= 4; n++ {
		var mu sync.Mutex
		var vp, best, roads0, works0, roads1, works1, income float64
		moves := map[string]float64{}
		start := time.Now()
		parallel(games, func(i int) {
			bs := make([]brain, n)
			for k := range bs {
				bs[k] = brain{bestWeights, width}
			}
			local := map[string]float64{}
			end := playOut(n, int64(i), false, bs, func(tb *table, m move) {
				key := m.typeName()
				if m.Type == mvBuild {
					key += "-" + kindKeys[m.Kind]
				}
				if tb.Rail {
					key += "-rail"
				}
				local[key]++
			})
			mu.Lock()
			defer mu.Unlock()
			for k, v := range local {
				moves[k] += v
			}
			top := 0.0
			for s := 0; s < n; s++ {
				v := float64(end.Seats[s].VP)
				vp += v
				top = max(top, v)
				roads0 += float64(end.Scores[0][s].Roads)
				works0 += float64(end.Scores[0][s].Works)
				roads1 += float64(end.Scores[1][s].Roads)
				works1 += float64(end.Scores[1][s].Works)
				income += float64(incomeLevel(int(end.Seats[s].Income)))
			}
			best += top
		})
		k := float64(games * n)
		fmt.Printf("%dp: mean %.1f best %.1f | boat roads %.1f works %.1f | rail roads %.1f works %.1f | income %.1f | %v\n",
			n, vp/k, best/float64(games), roads0/k, works0/k, roads1/k, works1/k, income/k, time.Since(start).Round(time.Millisecond))
		for key, v := range moves {
			fmt.Printf("   %s %.1f", key, v/k)
		}
		fmt.Println()
	}
}

func (w *weights) fields() []*float64 {
	return []*float64{&w.Cash, &w.CashFull, &w.Income, &w.Goods, &w.Step, &w.CoalBoat, &w.CoalRail, &w.IronUse,
		&w.JarUse, &w.Alone, &w.NextEra, &w.RoadHope, &w.RoadOpen, &w.Pile, &w.Spare, &w.Sites, &w.Card, &w.Rival,
		&w.Coal, &w.Broke}
}

// TestClimb looks for better weights for CLIMB seconds.
func TestClimb(t *testing.T) {
	secs, _ := strconv.Atoi(os.Getenv("CLIMB"))
	if secs == 0 {
		t.Skip("set CLIMB=seconds")
	}
	width, _ := strconv.Atoi(os.Getenv("WIDTH"))
	games, _ := strconv.Atoi(os.Getenv("GAMES"))
	games = max(games, 240)
	rng := mrand.New(mrand.NewSource(time.Now().UnixNano()))
	base := bestWeights
	// How far a set of weights gets ahead of three players with the base ones,
	// plus some credit for plain points.
	alone := os.Getenv("ALONE") != "" // rate by plain points when all use the same
	rate := func(w, base weights, from int64) float64 {
		if alone {
			base = w
		}
		out := make([]float64, games)
		parallel(games, func(i int) {
			n := 2 + i%3
			bs := make([]brain, n)
			for k := range bs {
				bs[k] = brain{base, width}
			}
			me := (i / 3) % n
			bs[me].w = w
			end := playOut(n, from+int64(i), false, bs, nil)
			others := 0.0
			for s := 0; s < n; s++ {
				if s != me {
					others += float64(end.Seats[s].VP) / float64(n-1)
				}
			}
			out[i] = float64(end.Seats[me].VP)*1.3 - others
			if alone {
				out[i] = (float64(end.Seats[me].VP) + others*float64(n-1)) / float64(n)
			}
		})
		sum := 0.0
		for _, x := range out {
			sum += x
		}
		return sum / float64(games)
	}
	from := rng.Int63n(1 << 40)
	bar := rate(base, base, from)
	fmt.Printf("start %.2f\n", bar)
	step := 0.5
	stale := 0
	for end := time.Now().Add(time.Duration(secs) * time.Second); time.Now().Before(end); {
		try := base
		f := try.fields()
		for k := 0; k < 1+rng.Intn(3); k++ {
			p := f[rng.Intn(len(f))]
			*p *= 1 + step*rng.NormFloat64()
			if *p < 0 {
				*p = 0
			}
		}
		if got := rate(try, base, from); got > bar+0.4 {
			// Not a lucky deal: the change has to hold on new cards as well.
			fresh := rng.Int63n(1 << 40)
			if a, b := rate(try, base, fresh), rate(base, base, fresh); a > b+0.4 {
				base, from, stale = try, fresh, 0
				bar = rate(base, base, from)
				fmt.Printf("%.2f %+v\n", bar, base)
				continue
			}
		}
		if stale++; stale > 40 {
			step, stale = max(0.12, step*0.8), 0
		}
	}
}

// TestWatch prints one bot match (WATCH=seed).
func TestWatch(t *testing.T) {
	if os.Getenv("WATCH") == "" {
		t.Skip("set WATCH=seed")
	}
	seed, _ := strconv.Atoi(os.Getenv("WATCH"))
	width, _ := strconv.Atoi(os.Getenv("WIDTH"))
	n := 3
	rng := mrand.New(mrand.NewSource(int64(seed)))
	tb := newTable(n, false, rng)
	tb.Log = &sink{names: [4]string{"A", "B", "C", "D"}}
	for tb.Phase != phaseOver {
		if tb.Phase == phaseBreak {
			tb.startRail(rng)
			continue
		}
		c := tb.cur()
		m := tb.choose(&bestWeights, width)
		s := tb.Seats[c]
		if m.Type != mvEnd {
			fmt.Printf("r%d %s 돈%d 수입%d 점%d ", tb.Round, tb.Log.names[c], s.Money, incomeLevel(int(s.Income)), s.VP)
		}
		tb.Log.events = nil
		if tb.do(m) != nil {
			_ = tb.do(tb.idleMove(c))
		}
		for _, e := range tb.Log.events {
			fmt.Print(" | ", e.Text)
		}
		if m.Type != mvEnd || len(tb.Log.events) > 0 {
			fmt.Println()
		}
	}
}

// TestDuel measures one thinking bot against the others (DUEL=playouts).
func TestDuel(t *testing.T) {
	most, _ := strconv.Atoi(os.Getenv("DUEL"))
	if most == 0 {
		t.Skip("set DUEL=playouts per line")
	}
	games, _ := strconv.Atoi(os.Getenv("GAMES"))
	games = max(games, 12)
	width, _ := strconv.Atoi(os.Getenv("WIDTH")) // of the others; 0 for easy bots
	for n := 2; n <= 4; n++ {
		if only := os.Getenv("SEATS"); only != "" && only != strconv.Itoa(n) {
			continue
		}
		var mu sync.Mutex
		var mine, others, wins, slow float64
		start := time.Now()
		parallel(games, func(i int) {
			rng := mrand.New(mrand.NewSource(int64(i)))
			tb := newTable(n, false, rng)
			me := int8(i % n)
			brng := mrand.New(mrand.NewSource(int64(i) + 77))
			longest := time.Duration(0)
			for tb.Phase != phaseOver {
				if tb.Phase == phaseBreak {
					tb.startRail(rng)
					continue
				}
				m := move{}
				if tb.cur() == me {
					at := time.Now()
					m = tb.think(&bestWeights, brng, time.Now().Add(time.Minute), most)
					longest = max(longest, time.Since(at))
				} else {
					m = tb.easy(&bestWeights, rng)
					if width > 0 {
						m = tb.choose(&bestWeights, width)
					}
				}
				if tb.do(m) != nil {
					_ = tb.do(tb.idleMove(tb.cur()))
				}
			}
			mu.Lock()
			defer mu.Unlock()
			mine += float64(tb.Seats[me].VP)
			top := int16(0)
			for s := int8(0); s < int8(n); s++ {
				if s != me {
					others += float64(tb.Seats[s].VP) / float64(n-1)
					top = max(top, tb.Seats[s].VP)
				}
			}
			if tb.Seats[me].VP > top {
				wins++
			}
			slow = max(slow, longest.Seconds())
		})
		k := float64(games)
		fmt.Printf("%dp: thinker %.1f, others %.1f, wins %.0f%% (fair %d%%), slowest move %.2fs | %v\n", n, mine/k, others/k, 100*wins/k, 100/n, slow, time.Since(start).Round(time.Millisecond))
	}
}
