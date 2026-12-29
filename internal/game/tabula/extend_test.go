package tabula

import (
	"testing"
	"time"

	"webboardgames/internal/game"
)

func TestEachLivingPlayerExtendsTheDayOnce(t *testing.T) {
	g := newTestGame(t, []string{RoleWolf, RoleVillager, RoleVillager, RoleVillager, RoleVillager}, DefaultOptions())
	extend := func(seat int) error {
		_, err := g.ApplyAction(g.players[seat].ID, game.Action{Type: "extend_day"})
		return err
	}
	if extend(1) == nil {
		t.Fatal("extended the night")
	}
	g.setPhase(PhaseDay)
	g.players[4].Alive = false
	key, before := g.PhaseTimerSpec()
	if err := extend(1); err != nil {
		t.Fatal(err)
	}
	newKey, after := g.PhaseTimerSpec()
	if d := after - before; newKey == key || d < 29*time.Second || d > 30*time.Second {
		t.Fatalf("key %s -> %s, clock moved by %v", key, newKey, d)
	}
	if extend(1) == nil || extend(4) == nil {
		t.Fatal("extended twice, or by the dead")
	}
	if err := extend(2); err != nil {
		t.Fatal(err)
	}
	g.setPhase(PhaseDay)
	if err := extend(1); err != nil {
		t.Fatalf("the next day: %v", err)
	}
}
