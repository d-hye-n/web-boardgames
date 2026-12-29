package tabula

import (
	"strings"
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
	// Shorter, and not below ten seconds; nobody's name is told.
	left := func() time.Duration { _, d := g.PhaseTimerSpec(); return d.Round(time.Second) }
	g.dayEnds = time.Now().Add(25 * time.Second)
	res, err := g.ApplyAction(g.players[3].ID, game.Action{Type: "shorten_day"})
	if err != nil || left() != 10*time.Second {
		t.Fatalf("shorter: %v, %v left", err, left())
	}
	for _, p := range g.players {
		if strings.Contains(res.Events[0].Text, p.Name) || res.Events[0].PlayerID != "" {
			t.Fatalf("told who did it: %+v", res.Events[0])
		}
	}
	if extend(3) == nil {
		t.Fatal("changed twice")
	}
	if _, err := g.ApplyAction(g.players[0].ID, game.Action{Type: "shorten_day"}); err == nil {
		t.Fatal("shortened the last ten seconds")
	}
	g.setPhase(PhaseDay)
	if err := extend(1); err != nil {
		t.Fatalf("the next day: %v", err)
	}
}
