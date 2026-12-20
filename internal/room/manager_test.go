package room

import (
	"sync"
	"testing"
	"time"

	"webboardgames/internal/game"
	_ "webboardgames/internal/game/yacht"
)

type fakeConn struct {
	mu   sync.Mutex
	msgs []map[string]any
}

func (f *fakeConn) SendJSON(v any) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if m, ok := v.(map[string]any); ok {
		f.msgs = append(f.msgs, m)
	}
	return nil
}

func (f *fakeConn) Close() error { return nil }

func (f *fakeConn) lastRoom() (RoomSnapshot, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for i := len(f.msgs) - 1; i >= 0; i-- {
		if f.msgs[i]["type"] == "room_state" {
			if r, ok := f.msgs[i]["room"].(RoomSnapshot); ok {
				return r, true
			}
		}
	}
	return RoomSnapshot{}, false
}

func TestRoomFlowCreateJoinStartReconnect(t *testing.T) {
	mgr := NewManager()
	defer mgr.Close()
	mgr.botDelay = 5 * time.Millisecond

	c1Conn := &fakeConn{}
	c1 := mgr.NewClient(c1Conn, "tok1")
	maxP := 2
	showTips := true
	mgr.HandleMessage(c1, IncomingMessage{
		Type:       "create_room",
		Nickname:   "민수",
		GameID:     "yacht",
		MaxPlayers: &maxP,
		ShowTips:   &showTips,
	})

	snap1, ok := c1Conn.lastRoom()
	if !ok {
		t.Fatal("expected room_state for host")
	}
	code := snap1.Code
	if len(code) != 4 {
		t.Fatalf("code = %q, want 4 chars", code)
	}

	c2Conn := &fakeConn{}
	c2 := mgr.NewClient(c2Conn, "tok2")
	mgr.HandleMessage(c2, IncomingMessage{
		Type:     "join_room",
		Code:     code,
		Nickname: "지영",
	})

	// 3rd player becomes spectator when maxPlayers=2.
	c3Conn := &fakeConn{}
	c3 := mgr.NewClient(c3Conn, "tok3")
	mgr.HandleMessage(c3, IncomingMessage{
		Type:     "join_room",
		Code:     code,
		Nickname: "구경꾼",
	})
	snap3, _ := c3Conn.lastRoom()
	if !snap3.IsSpectator {
		t.Fatal("expected 3rd client to join as spectator")
	}

	// Ready and start.
	mgr.HandleMessage(c2, IncomingMessage{Type: "toggle_ready"})
	mgr.HandleMessage(c1, IncomingMessage{Type: "start_game"})

	snap1, _ = c1Conn.lastRoom()
	if snap1.Status != "playing" {
		t.Fatalf("status = %s, want playing", snap1.Status)
	}

	// Host rolls dice.
	mgr.HandleMessage(c1, IncomingMessage{
		Type:   "game_action",
		Action: game.Action{Type: "roll"},
	})

	// Disconnect and reconnect with same token.
	mgr.Disconnect(c2)
	c2ReConn := &fakeConn{}
	c2Re := mgr.NewClient(c2ReConn, "tok2")
	mgr.HandleMessage(c2Re, IncomingMessage{
		Type:     "join_room",
		Code:     code,
		Nickname: "지영",
	})
	snap2Re, ok := c2ReConn.lastRoom()
	if !ok || snap2Re.Status != "playing" || snap2Re.IsSpectator {
		t.Fatalf("reconnect failed: %+v", snap2Re)
	}
}

func TestAddBotAndAutoStart(t *testing.T) {
	mgr := NewManager()
	defer mgr.Close()
	mgr.botDelay = 5 * time.Millisecond

	c1Conn := &fakeConn{}
	c1 := mgr.NewClient(c1Conn, "tok_host")
	mgr.HandleMessage(c1, IncomingMessage{
		Type:     "create_room",
		Nickname: "호스트",
		GameID:   "yacht",
	})
	mgr.HandleMessage(c1, IncomingMessage{Type: "add_bot"})
	classic := "classic"
	mgr.HandleMessage(c1, IncomingMessage{Type: "update_settings", Ruleset: &classic})
	mgr.HandleMessage(c1, IncomingMessage{Type: "start_game"})

	snap, ok := c1Conn.lastRoom()
	if !ok || snap.Status != "playing" || len(snap.Players) != 2 || snap.Ruleset != "classic" {
		t.Fatalf("unexpected room snapshot: ok=%v status=%s players=%d ruleset=%s", ok, snap.Status, len(snap.Players), snap.Ruleset)
	}
}
