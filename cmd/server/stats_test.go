package main

import (
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"webboardgames/internal/game"
)

// Every game with stats plays a bot match; its charts must be well formed and
// the last point of each player's line must be the final score.
func TestStatsMatchTheResult(t *testing.T) {
	for _, def := range game.List() {
		if !def.SupportsBot {
			continue
		}
		t.Run(def.ID, func(t *testing.T) {
			t.Parallel()
			var ps []game.PlayerInfo
			for i := 0; i < max(def.MinPlayers, 2); i++ {
				ps = append(ps, game.PlayerInfo{ID: fmt.Sprint("p", i), Name: fmt.Sprint("P", i), IsBot: true, Seat: i})
			}
			g, err := def.Factory(ps, game.Config{Options: def.DefaultOptions})
			if err != nil {
				t.Fatal(err)
			}
			sp, ok := g.(game.StatsProvider)
			if !ok {
				t.Skip("no stats")
			}
			for i := 0; !g.IsFinished(); i++ {
				if i > 20000 {
					t.Fatal("match does not end")
				}
				moved := false
				for _, id := range game.ActivePlayers(g) {
					if a, ok := g.BotAction(id); ok {
						if _, err := g.ApplyAction(id, a); err != nil {
							t.Fatal(err)
						}
						moved = true
						break
					}
				}
				if !moved {
					w, ok := g.(game.Waker)
					if !ok {
						t.Fatal("stuck")
					}
					time.Sleep(w.WakeAfter())
					w.Wake()
				}
			}
			score := map[string]int{}
			for _, s := range g.Standings() {
				score[s.Name] = s.Score
			}
			stats := sp.Stats()
			if len(stats) == 0 {
				t.Fatal("no stats")
			}
			for _, s := range stats {
				if s.Title == "" || len(s.Labels) == 0 {
					t.Errorf("%q: missing title or labels", s.Title)
				}
				for _, r := range s.Rows {
					if len(r) != len(s.Labels) {
						t.Errorf("%s: row %v does not fit %v", s.Title, r, s.Labels)
					}
				}
				if (s.Kind == game.StatTable) != (len(s.Rows) > 0) {
					t.Errorf("%s: kind %s with %d rows", s.Title, s.Kind, len(s.Rows))
				}
				if s.Expect != nil && len(s.Expect) != len(s.Labels) {
					t.Errorf("%s: %d expected values for %d labels", s.Title, len(s.Expect), len(s.Labels))
				}
				for _, line := range s.Series {
					if len(line.Values) == 0 || len(line.Values) > len(s.Labels) {
						t.Errorf("%s: %d values for %d labels", s.Title, len(line.Values), len(s.Labels))
						continue
					}
					if last := line.Values[len(line.Values)-1]; s.Kind == game.StatLines && int(last) != score[line.Name] {
						t.Errorf("%s: %s ends at %v, final score %d", s.Title, line.Name, last, score[line.Name])
					}
				}
			}
			raw, _ := json.Marshal(stats)
			t.Logf("%d bytes", len(raw))
		})
	}
}
