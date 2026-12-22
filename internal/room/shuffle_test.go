package room

import (
	"reflect"
	"testing"

	"webboardgames/internal/game/yacht"
)

// joinOrder keeps the turn order for tests that need the host to go first.
func joinOrder(int, func(i, j int)) {}

// The turn order is drawn for every match, and the room's list stays as it is.
func TestTurnOrderIsDrawnEachMatch(t *testing.T) {
	names := func(s RoomSnapshot) (out []string) {
		for _, p := range s.Players {
			out = append(out, p.Name)
		}
		return out
	}
	for _, next := range []string{"start_game", "rematch"} {
		first := map[string]bool{}
		for i := 0; i < 60; i++ {
			mgr, cs, conns := handoverRoom(t)
			if next == "start_game" {
				mgr.HandleMessage(cs[0], IncomingMessage{Type: "return_lobby"})
				mgr.HandleMessage(cs[1], IncomingMessage{Type: "toggle_ready"})
				mgr.HandleMessage(cs[2], IncomingMessage{Type: "toggle_ready"})
			}
			mgr.HandleMessage(cs[0], IncomingMessage{Type: next})
			snap, _ := conns[0].lastRoom()
			if want := []string{"셋째", "방장", "둘째"}; snap.Status != "playing" || !reflect.DeepEqual(names(snap), want) {
				t.Fatalf("%s: status=%s room list=%v, want %v", next, snap.Status, names(snap), want)
			}
			first[snap.Game.(yacht.Snapshot).Players[0].Name] = true
		}
		if len(first) != 3 {
			t.Fatalf("%s: only these went first: %v", next, first)
		}
	}
}
