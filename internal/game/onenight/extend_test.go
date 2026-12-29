package onenight

import (
	"testing"
	"time"

	"webboardgames/internal/game"
)

func TestEachPlayerExtendsTheDayOnce(t *testing.T) {
	g, _ := fixed(t, []string{RoleVillager, RoleVillager, RoleVillager}, []string{RoleWerewolf, RoleTanner, RoleHunter})
	extend := func(seat int) error {
		_, err := g.ApplyAction(g.players[seat].ID, game.Action{Type: "extend_day"})
		return err
	}
	if extend(0) == nil {
		t.Fatal("extended before the day")
	}
	g.startDay()
	key, before := g.PhaseTimerSpec()
	if err := extend(0); err != nil {
		t.Fatal(err)
	}
	if newKey, after := g.PhaseTimerSpec(); newKey == key || after-before != 30*time.Second {
		t.Fatalf("key %s -> %s, clock moved by %v", key, newKey, after-before)
	}
	if extend(0) == nil {
		t.Fatal("extended twice")
	}
	if err := extend(1); err != nil {
		t.Fatal(err)
	}
}
