package yacht

import (
	"encoding/json"
	"testing"

	"webboardgames/internal/game"
)

func TestScoreCategory(t *testing.T) {
	tests := []struct {
		name string
		dice [5]int
		cat  Category
		want int
	}{
		{"aces", [5]int{1, 1, 2, 3, 1}, CatAces, 3},
		{"sixes", [5]int{6, 6, 6, 2, 1}, CatSixes, 18},
		{"choice", [5]int{1, 2, 3, 4, 5}, CatChoice, 15},
		{"4 of a kind valid", [5]int{4, 4, 4, 4, 2}, CatFourOfAKind, 18},
		{"4 of a kind with 5 same", [5]int{6, 6, 6, 6, 6}, CatFourOfAKind, 30},
		{"4 of a kind invalid", [5]int{4, 4, 4, 2, 1}, CatFourOfAKind, 0},
		{"full house valid", [5]int{3, 3, 3, 5, 5}, CatFullHouse, 19},
		{"full house accepts 5 same", [5]int{5, 5, 5, 5, 5}, CatFullHouse, 25},
		{"full house max 30 with sixes", [5]int{6, 6, 6, 6, 6}, CatFullHouse, 30},
		{"small straight 1234", [5]int{1, 2, 3, 4, 6}, CatSmallStr, 15},
		{"small straight dupes", [5]int{2, 3, 3, 4, 5}, CatSmallStr, 15},
		{"small straight invalid", [5]int{1, 2, 4, 5, 6}, CatSmallStr, 0},
		{"large straight 23456", [5]int{6, 2, 4, 5, 3}, CatLargeStr, 30},
		{"large straight invalid", [5]int{1, 2, 3, 4, 4}, CatLargeStr, 0},
		{"yacht valid", [5]int{2, 2, 2, 2, 2}, CatYacht, 50},
		{"yacht invalid", [5]int{2, 2, 2, 2, 3}, CatYacht, 0},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := ScoreCategory(tc.dice, tc.cat); got != tc.want {
				t.Fatalf("ScoreCategory(%v, %s) = %d, want %d", tc.dice, tc.cat, got, tc.want)
			}
		})
	}
}

func TestUpperBonusBoundary(t *testing.T) {
	g, err := New([]game.PlayerInfo{{ID: "p1", Name: "Tester", Seat: 0}}, game.Config{ShowTips: true})
	if err != nil {
		t.Fatal(err)
	}
	seq := []int{
		1, 1, 1, 2, 3, // Aces = 3
		2, 2, 2, 4, 5, // Deuces = 6 (sum 9)
		3, 3, 3, 1, 2, // Threes = 9 (sum 18)
		4, 4, 4, 1, 2, // Fours = 12 (sum 30)
		5, 5, 5, 1, 2, // Fives = 15 (sum 45)
		6, 6, 6, 1, 2, // Sixes = 18 (sum 63 -> +35!)
	}
	pos := 0
	g.rollDieFn = func() int {
		v := seq[pos]
		pos++
		return v
	}

	cats := []Category{CatAces, CatDeuces, CatThrees, CatFours, CatFives, CatSixes}
	for i, cat := range cats {
		if _, err := g.ApplyAction("p1", game.Action{Type: "roll"}); err != nil {
			t.Fatalf("roll %d: %v", i, err)
		}
		payload, _ := json.Marshal(map[string]any{"category": cat})
		if _, err := g.ApplyAction("p1", game.Action{Type: "score", Payload: payload}); err != nil {
			t.Fatalf("score %s: %v", cat, err)
		}
		if i < 5 && g.players[0].UpperBonus != 0 {
			t.Fatalf("bonus triggered too early at %s", cat)
		}
	}

	if g.players[0].UpperSubtotal != 63 {
		t.Fatalf("UpperSubtotal = %d, want 63", g.players[0].UpperSubtotal)
	}
	if g.players[0].UpperBonus != 35 {
		t.Fatalf("UpperBonus = %d, want 35", g.players[0].UpperBonus)
	}
	if g.players[0].Total != 98 {
		t.Fatalf("Total = %d, want 98", g.players[0].Total)
	}
}

func TestHoldAndRollLimits(t *testing.T) {
	g, _ := New([]game.PlayerInfo{
		{ID: "p1", Name: "Alice", Seat: 0},
		{ID: "p2", Name: "Bob", Seat: 1},
	}, game.Config{ShowTips: true})

	val := 1
	g.rollDieFn = func() int {
		v := val
		val = (val % 6) + 1
		return v
	}

	// Cannot score before rolling.
	if _, err := g.ApplyAction("p1", scoreAction(CatChoice)); err == nil {
		t.Fatal("expected error scoring before roll")
	}
	// Wrong player cannot roll.
	if _, err := g.ApplyAction("p2", game.Action{Type: "roll"}); err == nil {
		t.Fatal("expected error for wrong turn player")
	}

	if _, err := g.ApplyAction("p1", game.Action{Type: "roll"}); err != nil {
		t.Fatal(err)
	}
	firstDice := g.dice

	// Hold die 0.
	p, _ := json.Marshal(map[string]int{"index": 0})
	if _, err := g.ApplyAction("p1", game.Action{Type: "toggle_hold", Payload: p}); err != nil {
		t.Fatal(err)
	}
	if !g.held[0] {
		t.Fatal("expected die 0 to be held")
	}

	// Second roll keeps die 0.
	if _, err := g.ApplyAction("p1", game.Action{Type: "roll"}); err != nil {
		t.Fatal(err)
	}
	if g.dice[0] != firstDice[0] {
		t.Fatalf("held die changed from %d to %d", firstDice[0], g.dice[0])
	}

	// Third roll.
	if _, err := g.ApplyAction("p1", game.Action{Type: "roll"}); err != nil {
		t.Fatal(err)
	}
	// Fourth roll must fail.
	if _, err := g.ApplyAction("p1", game.Action{Type: "roll"}); err == nil {
		t.Fatal("expected error on 4th roll")
	}
}

func TestFullGameWithBotsAndTips(t *testing.T) {
	g, err := New([]game.PlayerInfo{
		{ID: "b1", Name: "Bot 1", IsBot: true, Seat: 0},
		{ID: "b2", Name: "Bot 2", IsBot: true, Seat: 1},
		{ID: "b3", Name: "Bot 3", IsBot: true, Seat: 2},
	}, game.Config{ShowTips: true})
	if err != nil {
		t.Fatal(err)
	}

	steps := 0
	for !g.IsFinished() {
		steps++
		if steps > 500 {
			t.Fatal("bot game did not finish in 500 steps")
		}
		cur := g.CurrentTurnPlayerID()
		act, ok := g.BotAction(cur)
		if !ok {
			t.Fatalf("bot %s returned no action", cur)
		}
		if _, err := g.ApplyAction(cur, act); err != nil {
			t.Fatalf("bot %s invalid action %s: %v", cur, act.Type, err)
		}
		// Ensure tip generation never panics during active turns.
		if !g.IsFinished() {
			_ = g.Snapshot(g.CurrentTurnPlayerID(), true)
		}
	}

	standings := g.Standings()
	if len(standings) != 3 {
		t.Fatalf("standings len = %d, want 3", len(standings))
	}
	if standings[0].Rank != 1 {
		t.Fatalf("winner rank = %d, want 1", standings[0].Rank)
	}
	for _, p := range g.players {
		if p.FilledCount != 12 {
			t.Fatalf("player %s filled %d slots, want 12", p.Name, p.FilledCount)
		}
	}
}

func TestClassicRuleset(t *testing.T) {
	tests := []struct {
		name string
		dice [5]int
		cat  Category
		want int
	}{
		{"4K sums 4 matching dice only", [5]int{6, 6, 6, 6, 5}, CatFourOfAKind, 24},
		{"4K with 5 same sums 4 only", [5]int{5, 5, 5, 5, 5}, CatFourOfAKind, 20},
		{"full house strict 3+2", [5]int{6, 6, 6, 5, 5}, CatFullHouse, 28},
		{"full house rejects 5 same", [5]int{6, 6, 6, 6, 6}, CatFullHouse, 0},
		{"little straight exact 12345", [5]int{5, 3, 1, 4, 2}, CatSmallStr, 30},
		{"little straight rejects 12346", [5]int{1, 2, 3, 4, 6}, CatSmallStr, 0},
		{"little straight rejects 23456", [5]int{2, 3, 4, 5, 6}, CatSmallStr, 0},
		{"big straight exact 23456", [5]int{6, 2, 4, 5, 3}, CatLargeStr, 30},
		{"big straight rejects 12345", [5]int{1, 2, 3, 4, 5}, CatLargeStr, 0},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := ScoreCategoryWithRuleset(tc.dice, tc.cat, RulesetClassic); got != tc.want {
				t.Fatalf("classic ScoreCategory(%v, %s) = %d, want %d", tc.dice, tc.cat, got, tc.want)
			}
		})
	}

	// Verify no upper bonus even when upper sum >= 63.
	g, err := New([]game.PlayerInfo{{ID: "p1", Name: "Classic", Seat: 0}}, game.Config{ShowTips: true, Ruleset: RulesetClassic})
	if err != nil {
		t.Fatal(err)
	}
	seq := []int{
		1, 1, 1, 2, 3,
		2, 2, 2, 4, 5,
		3, 3, 3, 1, 2,
		4, 4, 4, 1, 2,
		5, 5, 5, 1, 2,
		6, 6, 6, 1, 2,
	}
	pos := 0
	g.rollDieFn = func() int { v := seq[pos]; pos++; return v }
	for _, cat := range upperCategories {
		if _, err := g.ApplyAction("p1", game.Action{Type: "roll"}); err != nil {
			t.Fatal(err)
		}
		if _, err := g.ApplyAction("p1", scoreAction(cat)); err != nil {
			t.Fatal(err)
		}
	}
	if g.players[0].UpperSubtotal != 63 {
		t.Fatalf("UpperSubtotal = %d, want 63", g.players[0].UpperSubtotal)
	}
	if g.players[0].UpperBonus != 0 || g.players[0].Total != 63 {
		t.Fatalf("classic should have no upper bonus: bonus=%d total=%d", g.players[0].UpperBonus, g.players[0].Total)
	}
	snap := g.Snapshot("p1", true).(Snapshot)
	if snap.Ruleset != RulesetClassic || snap.UpperBonusTarget != 0 || snap.UpperBonusPoints != 0 {
		t.Fatalf("unexpected classic snapshot metadata: %+v", snap)
	}

	// Complete full classic bot match.
	bg, _ := New([]game.PlayerInfo{
		{ID: "b1", Name: "B1", IsBot: true, Seat: 0},
		{ID: "b2", Name: "B2", IsBot: true, Seat: 1},
	}, game.Config{ShowTips: true, Ruleset: RulesetClassic})
	for steps := 0; !bg.IsFinished(); steps++ {
		if steps > 500 {
			t.Fatal("classic bot game did not finish")
		}
		cur := bg.CurrentTurnPlayerID()
		act, ok := bg.BotAction(cur)
		if !ok {
			t.Fatal("missing bot action")
		}
		if _, err := bg.ApplyAction(cur, act); err != nil {
			t.Fatalf("classic bot invalid action: %v", err)
		}
	}
}

// A yacht after the Yacht box holds 50 earns +50 wherever it is written; a
// zeroed Yacht box earns nothing.
func TestExtraYachtBonus(t *testing.T) {
	for _, ruleset := range []string{RulesetClubhouse, RulesetClassic} {
		classic := ruleset == RulesetClassic
		g, err := New([]game.PlayerInfo{{ID: "p1", Name: "Solo", Seat: 0}}, game.Config{Ruleset: ruleset})
		if err != nil {
			t.Fatal(err)
		}
		g.rollDieFn = func() int { return 6 }
		turn := func(cat Category) {
			t.Helper()
			if _, err := g.ApplyAction("p1", game.Action{Type: "roll"}); err != nil {
				t.Fatal(err)
			}
			if _, err := g.ApplyAction("p1", scoreAction(cat)); err != nil {
				t.Fatal(err)
			}
		}
		if _, err := g.ApplyAction("p1", game.Action{Type: "roll"}); err != nil {
			t.Fatal(err)
		}
		if snap := g.Snapshot("p1", false).(Snapshot); snap.YachtBonusDue {
			t.Fatal("bonus due before the Yacht box is filled")
		}
		if _, err := g.ApplyAction("p1", scoreAction(CatYacht)); err != nil {
			t.Fatal(err)
		}
		p := g.players[0]
		if p.YachtBonus != 0 || p.Total != 50 {
			t.Fatalf("%s: first yacht bonus %d total %d", ruleset, p.YachtBonus, p.Total)
		}
		if _, err := g.ApplyAction("p1", game.Action{Type: "roll"}); err != nil {
			t.Fatal(err)
		}
		if snap := g.Snapshot("p1", false).(Snapshot); snap.YachtBonusDue == classic || (snap.YachtBonusPoints == 50) == classic {
			t.Fatalf("%s: second yacht flag %v points %d", ruleset, snap.YachtBonusDue, snap.YachtBonusPoints)
		}
		if _, err := g.ApplyAction("p1", scoreAction(CatChoice)); err != nil {
			t.Fatal(err)
		}
		turn(CatSixes)
		if classic {
			if p.YachtBonus != 0 || p.Total != 50+30+30 {
				t.Fatalf("classic paid a yacht bonus: %+v", p)
			}
			continue
		}
		if p.YachtBonus != 100 || p.YachtCount != 3 || p.Total != 50+30+30+100 {
			t.Fatalf("%s: bonus %d count %d total %d", ruleset, p.YachtBonus, p.YachtCount, p.Total)
		}
	}

	// Yacht box scratched with 0: later yachts get no bonus.
	g, _ := New([]game.PlayerInfo{{ID: "p1", Name: "Solo", Seat: 0}}, game.Config{})
	dice := []int{1, 2, 3, 4, 6}
	pos := 0
	g.rollDieFn = func() int { v := dice[pos%5]; pos++; return v }
	g.ApplyAction("p1", game.Action{Type: "roll"})
	if _, err := g.ApplyAction("p1", scoreAction(CatYacht)); err != nil {
		t.Fatal(err)
	}
	g.rollDieFn = func() int { return 4 }
	g.ApplyAction("p1", game.Action{Type: "roll"})
	g.ApplyAction("p1", scoreAction(CatFours))
	if g.players[0].YachtBonus != 0 || g.players[0].Total != 20 {
		t.Fatalf("zeroed Yacht box still paid a bonus: %+v", g.players[0])
	}
}

// Bots leave time to watch the dice stop, and more before the score clears them.
func TestRollMakesBotsWait(t *testing.T) {
	g, err := New([]game.PlayerInfo{{ID: "p1", Name: "A"}}, game.Config{})
	if err != nil {
		t.Fatal(err)
	}
	for i, want := range []int{1, 1, 2} {
		if res, err := g.ApplyAction("p1", game.Action{Type: "roll"}); err != nil || res.Linger != want {
			t.Fatalf("roll %d: linger %d, want %d (%v)", i+1, res.Linger, want, err)
		}
	}
	if res, err := g.ApplyAction("p1", scoreAction(CatChoice)); err != nil || res.Linger != 0 {
		t.Fatalf("score: linger %d (%v)", res.Linger, err)
	}
}
