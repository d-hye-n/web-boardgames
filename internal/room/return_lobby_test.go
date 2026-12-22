package room

import (
	"encoding/json"
	"testing"
	"time"

	"webboardgames/internal/game"
	"webboardgames/internal/game/bwduel"
)

func TestReturnToLobbyAfterMatch(t *testing.T) {
	mgr := NewManager()
	defer mgr.Close()
	hostConn, guestConn, watchConn := &fakeConn{}, &fakeConn{}, &fakeConn{}
	host, guest, watcher := mgr.NewClient(hostConn, "tok_h"), mgr.NewClient(guestConn, "tok_g"), mgr.NewClient(watchConn, "tok_w")
	mgr.HandleMessage(host, IncomingMessage{Type: "create_room", Nickname: "방장", GameID: "bwduel"})
	snap, _ := hostConn.lastRoom()
	mgr.HandleMessage(guest, IncomingMessage{Type: "join_room", Code: snap.Code, Nickname: "손님"})
	mgr.HandleMessage(guest, IncomingMessage{Type: "toggle_ready"})
	mgr.HandleMessage(host, IncomingMessage{Type: "start_game"})

	// Not while the match runs.
	mgr.HandleMessage(host, IncomingMessage{Type: "return_lobby"})
	if snap, _ = hostConn.lastRoom(); snap.Status != "playing" {
		t.Fatalf("left a running match: %s", snap.Status)
	}

	play := func(c *Client, conn *fakeConn) {
		s, _ := conn.lastRoom()
		g, ok := s.Game.(bwduel.Snapshot)
		if !ok || g.Finished || g.Actor != g.MySeat {
			return
		}
		b, _ := json.Marshal(map[string]int{"tile": g.Players[g.MySeat].Hand[0]})
		mgr.HandleMessage(c, IncomingMessage{Type: "game_action", Action: game.Action{Type: "play", Payload: b}})
	}
	for i := 0; i < 20; i++ {
		play(host, hostConn)
		play(guest, guestConn)
	}
	if snap, _ = hostConn.lastRoom(); snap.Status != "finished" {
		t.Fatalf("status = %s, want finished", snap.Status)
	}

	// Only the host may bring everyone back.
	mgr.HandleMessage(guest, IncomingMessage{Type: "return_lobby"})
	if snap, _ = hostConn.lastRoom(); snap.Status != "finished" {
		t.Fatal("a guest moved the room")
	}

	// The guest leaves: their seat must not linger in the waiting room.
	mgr.HandleMessage(guest, IncomingMessage{Type: "leave_room"})
	mgr.HandleMessage(host, IncomingMessage{Type: "return_lobby"})
	snap, _ = hostConn.lastRoom()
	if snap.Status != "lobby" || snap.Game != nil || len(snap.Players) != 1 {
		t.Fatalf("status=%s game=%v players=%d", snap.Status, snap.Game, len(snap.Players))
	}

	// Settings, bots and new players work again, and a new match starts.
	timer := 30
	mgr.HandleMessage(host, IncomingMessage{Type: "update_settings", TurnTimer: &timer})
	mgr.HandleMessage(watcher, IncomingMessage{Type: "join_room", Code: snap.Code, Nickname: "새사람"})
	snap, _ = hostConn.lastRoom()
	if snap.TurnTimer != 30 || len(snap.Players) != 2 || snap.Players[1].Ready {
		t.Fatalf("timer=%d players=%+v", snap.TurnTimer, snap.Players)
	}
	mgr.HandleMessage(watcher, IncomingMessage{Type: "toggle_ready"})
	mgr.HandleMessage(host, IncomingMessage{Type: "start_game"})
	time.Sleep(5 * time.Millisecond)
	if snap, _ = watchConn.lastRoom(); snap.Status != "playing" {
		t.Fatalf("second match did not start: %s", snap.Status)
	}
}
