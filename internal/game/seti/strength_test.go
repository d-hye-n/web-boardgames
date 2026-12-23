package seti

import (
	"encoding/json"
	"fmt"
	"os"
	"runtime"
	"strconv"
	"sync"
	"testing"
	"time"

	"webboardgames/internal/game"
)

// botGame plays one game between bots. It returns the final scores and the
// longest a bot thought.
func botGame(t *testing.T, levels []string, seed int64, options string) (*Game, time.Duration) {
	t.Helper()
	in := infos(len(levels))
	for i := range in {
		in[i].IsBot, in[i].BotLevel = true, levels[i]
	}
	g, err := newWithSeed(in, seed, json.RawMessage(options))
	if err != nil {
		t.Fatal(err)
	}
	slow := time.Duration(0)
	for !g.IsFinished() {
		id := g.CurrentTurnPlayerID()
		at := time.Now()
		var act game.Action
		var ok bool
		if think := g.PrepareBot(id); think != nil {
			act, ok = think()
		} else {
			act, ok = g.BotAction(id)
		}
		slow = max(slow, time.Since(at))
		if !ok {
			t.Error("no move")
			return g, slow
		}
		if _, err := g.ApplyAction(id, act); err != nil {
			t.Error(err)
			return g, slow
		}
	}
	return g, slow
}

// TestStrength prints how the bots do: SETI_GAMES=60 go test -run Strength -v
func TestStrength(t *testing.T) {
	games, _ := strconv.Atoi(os.Getenv("SETI_GAMES"))
	if games == 0 {
		t.Skip("set SETI_GAMES")
	}
	gate := make(chan bool, max(1, runtime.NumCPU()*3/4))
	// match plays the games of one line; one tells the two scores to compare.
	match := func(name string, one func(t *testing.T, i int) (a, b int, slow time.Duration)) {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			var mu sync.Mutex
			var wg sync.WaitGroup
			wins, sumA, sumB, slow := 0.0, 0, 0, time.Duration(0)
			for i := range games {
				wg.Add(1)
				go func() {
					defer wg.Done()
					gate <- true
					a, b, s := one(t, i)
					<-gate
					mu.Lock()
					defer mu.Unlock()
					sumA, sumB, slow = sumA+a, sumB+b, max(slow, s)
					if a > b {
						wins++
					} else if a == b {
						wins += 0.5
					}
				}()
			}
			wg.Wait()
			n := float64(games)
			t.Logf("wins %.0f%%, average %.0f to %.0f, slowest %v", 100*wins/n, float64(sumA)/n, float64(sumB)/n, slow)
		})
	}
	for _, agencies := range []bool{false, true} {
		match(fmt.Sprintf("hard-easy/agencies=%v", agencies), func(t *testing.T, i int) (int, int, time.Duration) {
			levels := []string{game.BotHard, game.BotEasy}
			if i%2 == 1 {
				levels[0], levels[1] = levels[1], levels[0]
			}
			g, slow := botGame(t, levels, int64(500+i), fmt.Sprintf(`{"cards":true,"species":true,"agencies":%v}`, agencies))
			return g.P[i%2].Score, g.P[1-i%2].Score, slow
		})
	}
	for level := 1; level <= 5; level++ {
		for _, bot := range []string{game.BotEasy, game.BotHard} {
			match(fmt.Sprintf("solo/%d/%s", level, bot), func(t *testing.T, i int) (int, int, time.Duration) {
				g, slow := botGame(t, []string{bot}, int64(900+i), fmt.Sprintf(`{"cards":true,"species":true,"level":%d}`, level))
				return g.P[1-g.Rival.Seat].Score, g.P[g.Rival.Seat].Score, slow
			})
		}
	}
}

// BenchmarkHardGame is a whole game between two hard bots.
func BenchmarkHardGame(b *testing.B) {
	for i := range b.N {
		in := infos(2)
		for k := range in {
			in[k].IsBot, in[k].BotLevel = true, game.BotHard
		}
		g, err := newWithSeed(in, int64(40+i), json.RawMessage(`{"cards":true,"species":true}`))
		if err != nil {
			b.Fatal(err)
		}
		for !g.IsFinished() {
			id := g.CurrentTurnPlayerID()
			act, ok := g.PrepareBot(id)()
			if !ok {
				b.Fatal("no move")
			}
			if _, err := g.ApplyAction(id, act); err != nil {
				b.Fatal(err)
			}
		}
	}
}
