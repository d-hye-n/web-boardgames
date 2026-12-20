package blinddice

import (
	"encoding/json"
	"strings"
	"testing"

	"webboardgames/internal/game"
)

func TestScore(t *testing.T) {
	tests := []struct {
		name string
		d    [5]int
		cat  Category
		want int
	}{
		{"fives", [5]int{5, 5, 5, 1, 3}, CatFives, 15},
		{"total", [5]int{6, 6, 5, 4, 3}, CatTotal, 24},
		{"full house 3+2", [5]int{1, 1, 5, 5, 5}, CatFullHouse, 20},
		{"full house rejects 5 same", [5]int{4, 4, 4, 4, 4}, CatFullHouse, 0},
		{"straight4 plain", [5]int{2, 3, 4, 5, 5}, CatStraight4, 20},
		{"straight4 wraps 5-6-1-2 (show R1)", [5]int{2, 5, 6, 2, 1}, CatStraight4, 20},
		{"straight4 missing", [5]int{1, 1, 3, 5, 5}, CatStraight4, 0},
		{"straight5 any 5 distinct (wrap)", [5]int{4, 5, 6, 1, 2}, CatStraight5, 30},
		{"straight5 needs distinct", [5]int{1, 2, 3, 4, 4}, CatStraight5, 0},
		{"four of a kind", [5]int{2, 2, 2, 2, 6}, CatFour, 20},
		{"four counts 5 same", [5]int{3, 3, 3, 3, 3}, CatFour, 20},
		{"five dice 40", [5]int{6, 6, 6, 6, 6}, CatFive, 40},
		{"joker = straight4 (show R3)", [5]int{1, 1, 2, 5, 6}, CatFive, 20},
		{"joker = straight5", [5]int{1, 2, 3, 4, 5}, CatFive, 30},
		{"joker nothing", [5]int{1, 1, 3, 3, 5}, CatFive, 0},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := Score(tc.d, tc.cat); got != tc.want {
				t.Fatalf("Score(%v,%s)=%d want %d", tc.d, tc.cat, got, tc.want)
			}
		})
	}
}

func TestDiceForFix(t *testing.T) {
	for fixed, want := range map[int][2]int{1: {2, 2}, 2: {1, 2}, 3: {1, 1}} {
		m, o := DiceForFix(fixed)
		if m != want[0] || o != want[1] || fixed+m+o != 5 {
			t.Fatalf("fix %d -> %d/%d, want %v", fixed, m, o, want)
		}
	}
}

func TestLegalCategoriesForceSatisfiedSlot(t *testing.T) {
	sc := map[Category]*int{}
	for _, m := range Categories {
		sc[m.ID] = nil
	}
	legal := LegalCategories(sc, [5]int{1, 1, 3, 3, 5})
	for _, c := range legal {
		if c == CatFour || c == CatStraight5 {
			t.Fatalf("unsatisfied %s offered while satisfied slots exist: %v", c, legal)
		}
	}
	// Fill everything a 1,1,3,3,5 roll can satisfy; then any open slot is legal at 0.
	z := 1
	for _, c := range []Category{CatOnes, CatThrees, CatFives, CatTotal} {
		sc[c] = &z
	}
	legal = LegalCategories(sc, [5]int{1, 1, 3, 3, 5})
	if len(legal) != 8 {
		t.Fatalf("expected all 8 open slots legal at 0, got %v", legal)
	}
}

func newTestGame(t *testing.T, faces ...int) *Game {
	t.Helper()
	i := 0
	g, err := newWithRoller([]game.PlayerInfo{{ID: "a", Name: "A"}, {ID: "b", Name: "B", IsBot: true}}, func() int {
		f := faces[i%len(faces)]
		i++
		return f
	})
	if err != nil {
		t.Fatal(err)
	}
	return g
}

func act(t *testing.T, g *Game, id, typ string, payload any) (game.ActionResult, error) {
	t.Helper()
	raw, _ := json.Marshal(payload)
	return g.ApplyAction(id, game.Action{Type: typ, Payload: raw})
}

func TestTurnFlowHiddenPicksAndReveal(t *testing.T) {
	g := newTestGame(t, 2, 4, 5)
	if _, err := act(t, g, "b", "fix", map[string]any{"indices": []int{2}}); err == nil {
		t.Fatal("opponent must not fix")
	}
	if _, err := act(t, g, "a", "fix", map[string]any{"indices": []int{2}}); err != nil {
		t.Fatal(err)
	}
	if _, err := act(t, g, "a", "pick", map[string]any{"faces": []int{5}}); err == nil {
		t.Fatal("main must pick exactly 2 faces after fixing 1")
	}
	if _, err := act(t, g, "a", "pick", map[string]any{"faces": []int{5, 5}}); err != nil {
		t.Fatal(err)
	}
	// Opponent's view must not leak the main player's picks.
	raw, _ := json.Marshal(g.Snapshot("b", true))
	if strings.Contains(string(raw), `"myPicks":[5,5]`) {
		t.Fatal("opponent snapshot leaks main picks")
	}
	snapB := g.Snapshot("b", true).(Snapshot)
	if !snapB.Submitted["a"] || snapB.MyNeed != 2 || !snapB.IsMyTurn {
		t.Fatalf("bad opponent view: %+v", snapB)
	}
	res, err := act(t, g, "b", "pick", map[string]any{"faces": []int{1, 3}})
	if err != nil {
		t.Fatal(err)
	}
	if g.phase != PhaseScore || g.dice != [5]int{5, 5, 5, 1, 3} || res.Events[0].Kind != "reveal" {
		t.Fatalf("reveal wrong: phase=%s dice=%v", g.phase, g.dice)
	}
	if _, err := act(t, g, "a", "score", map[string]any{"category": CatFour}); err == nil {
		t.Fatal("unsatisfied slot must be refused while satisfied ones exist")
	}
	if _, err := act(t, g, "a", "score", map[string]any{"category": CatFives}); err != nil {
		t.Fatal(err)
	}
	if *g.players[0].Scores[CatFives] != 15 || g.main().ID != "b" || g.phase != PhaseFix {
		t.Fatal("turn did not pass to B")
	}
}

func TestTripleFixOncePerGame(t *testing.T) {
	g := newTestGame(t, 2, 5, 6)
	play := func(main, other string, cat Category) {
		if _, err := act(t, g, main, "fix", map[string]any{"indices": []int{0, 1, 2}}); err != nil {
			t.Fatalf("%s triple: %v", main, err)
		}
		act(t, g, main, "pick", map[string]any{"faces": []int{3}})
		act(t, g, other, "pick", map[string]any{"faces": []int{4}})
		if _, err := act(t, g, main, "score", map[string]any{"category": cat}); err != nil {
			t.Fatal(err)
		}
	}
	play("a", "b", CatStraight5)
	play("b", "a", CatStraight5)
	if _, err := act(t, g, "a", "fix", map[string]any{"indices": []int{0, 1, 2}}); err == nil {
		t.Fatal("second triple fix must be refused")
	}
}

func TestBotVsBotFullGame(t *testing.T) {
	g, _ := New([]game.PlayerInfo{{ID: "a", Name: "A", IsBot: true}, {ID: "b", Name: "B", IsBot: true}}, game.Config{})
	for steps := 0; !g.IsFinished(); steps++ {
		if steps > 2000 {
			t.Fatal("game did not finish")
		}
		for _, id := range g.ActivePlayerIDs() {
			_ = g.Snapshot(id, true) // tips must not panic
			a, ok := g.BotAction(id)
			if !ok {
				t.Fatalf("no bot action for %s in %s", id, g.phase)
			}
			if _, err := g.ApplyAction(id, a); err != nil {
				t.Fatalf("bot action rejected: %v", err)
			}
		}
	}
	for _, p := range g.players {
		if p.FilledCount != 12 {
			t.Fatalf("%s filled %d slots", p.ID, p.FilledCount)
		}
	}
	if len(g.history) != 24 {
		t.Fatalf("history %d", len(g.history))
	}
}

func TestOppBotCountersDoublePair(t *testing.T) {
	// Main fixed two 3s (strategy note: never feed a 3 back).
	sc := map[Category]*int{}
	for _, m := range Categories {
		sc[m.ID] = nil
	}
	opts := oppOptions(sc, []int{3, 3})
	best := opts[0]
	for _, o := range opts {
		if o.value < best.value {
			best = o
		}
	}
	for _, f := range best.faces {
		if f == 3 {
			t.Fatalf("opponent bot fed a 3 to a double-3 fix: %v", best.faces)
		}
	}
}

func TestTieStandings(t *testing.T) {
	g := newTestGame(t, 1, 2, 3)
	if st := g.Standings(); st[0].Rank != 1 || st[1].Rank != 1 {
		t.Fatalf("0:0 should be a shared 1st: %+v", st)
	}
}
