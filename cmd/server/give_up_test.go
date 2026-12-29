package main

import (
	"sync"
	"testing"

	"webboardgames/internal/game"
	"webboardgames/internal/room"
)

// lastState keeps the newest room state and error sent to a browser.
type lastState struct {
	mu     sync.Mutex
	status string
	err    any
}

func (l *lastState) SendJSON(v any) error {
	m, ok := v.(map[string]any)
	if !ok {
		return nil
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	switch m["type"] {
	case "room_state":
		l.status = m["room"].(room.RoomSnapshot).Status
	case "error":
		l.err = m["message"]
	}
	return nil
}
func (*lastState) Close() error { return nil }

// Every game can be given up against bots, and alone where one person can play,
// and then started again from the waiting room.
func TestEveryGameCanBeGivenUp(t *testing.T) {
	for _, d := range game.List() {
		var seats []int
		if d.SupportsBot {
			seats = append(seats, max(d.MinPlayers, 2))
		}
		if d.MinPlayers == 1 {
			seats = append(seats, 1)
		}
		for _, n := range seats {
			mgr := room.NewManager()
			conn := &lastState{}
			c := mgr.NewClient(conn, "tok")
			do := func(kind, want string) {
				t.Helper()
				mgr.HandleMessage(c, room.IncomingMessage{Type: kind, Nickname: "민수", GameID: d.ID})
				conn.mu.Lock()
				defer conn.mu.Unlock()
				if conn.status != want || conn.err != nil {
					t.Fatalf("%s with %d: %s gave %q (%v), want %q", d.ID, n, kind, conn.status, conn.err, want)
				}
			}
			do("create_room", "lobby")
			for i := 1; i < n; i++ {
				do("add_bot", "lobby")
			}
			for range 2 {
				do("start_game", "playing")
				do("give_up", "lobby")
			}
			mgr.Close()
		}
	}
}
