package yacht

import (
	"testing"

	"webboardgames/internal/game"
)

// A timed-out turn is played by the engine itself: it rolls and fills the
// first open category, then the turn passes.
func TestTimeoutActionFinishesTurn(t *testing.T) {
	g, err := New([]game.PlayerInfo{{ID: "p1", Name: "A"}, {ID: "p2", Name: "B"}}, game.Config{})
	if err != nil {
		t.Fatal(err)
	}
	g.rollDieFn = func() int { return 3 }

	var _ game.TimeoutHandler = g
	if _, ok := g.TimeoutAction("p2"); ok {
		t.Fatal("not p2's turn, yet a timeout move was offered")
	}
	act, ok := g.TimeoutAction("p1")
	if !ok {
		t.Fatal("no timeout move for the current player")
	}
	if _, err := g.ApplyAction("p1", act); err != nil {
		t.Fatalf("timeout move failed: %v", err)
	}
	if got := g.players[0].Scores[CatAces]; got == nil || *got != 0 {
		t.Fatalf("aces = %v, want 0 recorded", got)
	}
	if g.CurrentTurnPlayerID() != "p2" {
		t.Fatalf("turn is %q, want p2", g.CurrentTurnPlayerID())
	}

	// p2 used every roll: the engine scores the dice as they are.
	for i := 0; i < MaxRollsPerTurn; i++ {
		if _, err := g.ApplyAction("p2", game.Action{Type: "roll"}); err != nil {
			t.Fatal(err)
		}
	}
	act, _ = g.TimeoutAction("p2")
	if _, err := g.ApplyAction("p2", act); err != nil {
		t.Fatalf("timeout after last roll failed: %v", err)
	}
	if got := g.players[1].Scores[CatAces]; got == nil {
		t.Fatal("p2's first open category was not filled")
	}
}
