package tabula

import (
	"strings"
	"testing"
)

func TestReviewIsSecretUntilTheEnd(t *testing.T) {
	opts := DefaultOptions()
	opts.FirstNightAttack = true
	opts.SeerFirstNight = true
	opts.Roles = map[string]bool{RoleSeer: true, RoleBodyguard: true}
	opts.WolfCount = 1
	g := newTestGame(t, []string{RoleWolf, RoleSeer, RoleBodyguard, RoleVillager, RoleVillager, RoleVillager}, opts)
	for _, a := range []struct {
		seat   int
		kind   string
		target int
	}{{0, "wolf", 3}, {1, "seer", 0}, {2, "guard", 3}} {
		if _, err := g.applyNightTarget(a.seat, a.kind, a.target); err != nil {
			t.Fatal(err)
		}
	}
	if s := g.Snapshot(g.players[1].ID, false).(Snapshot); len(s.Review) != 0 {
		t.Fatal("review leaked during the game")
	}
	g.finished = true
	s := g.Snapshot(g.players[1].ID, false).(Snapshot)
	var all []string
	for _, e := range s.Review {
		all = append(all, e.Text)
	}
	text := strings.Join(all, "\n")
	for _, want := range []string{"습격 선택", "보호", "조사: 늑대", "보디가드가 막음"} {
		if !strings.Contains(text, want) {
			t.Errorf("review misses %q:\n%s", want, text)
		}
	}
}
