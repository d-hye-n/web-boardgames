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
	_, before = g.PhaseTimerSpec()
	if _, err := g.ApplyAction(g.players[1].ID, game.Action{Type: "shorten_day"}); err != nil {
		t.Fatal(err)
	}
	if _, after := g.PhaseTimerSpec(); before-after != 30*time.Second {
		t.Fatalf("shorter by %v", before-after)
	}
	if extend(1) == nil {
		t.Fatal("changed twice")
	}
}
