package room

import (
	"encoding/json"
	"testing"
	"time"

	"webboardgames/internal/game"
	_ "webboardgames/internal/game/robots"
	_ "webboardgames/internal/game/seti"
)

// Someone who lost the connection in the waiting room gets no seat in a match.
func TestStartWaitsForSomeoneOffline(t *testing.T) {
	mgr := NewManager()
	defer mgr.Close()
	conn := &fakeConn{}
	host := mgr.NewClient(conn, "tok_h")
	mgr.HandleMessage(host, IncomingMessage{Type: "create_room", Nickname: "방장", GameID: "yacht"})
	snap, _ := conn.lastRoom()
	guest, _ := join(mgr, "tok_g", snap.Code, "친구")
	mgr.HandleMessage(guest, IncomingMessage{Type: "toggle_ready"})
	mgr.Disconnect(guest)
	mgr.HandleMessage(host, IncomingMessage{Type: "start_game"})
	if snap, _ = conn.lastRoom(); snap.Status != "lobby" || !hasMsg(conn, "error") {
		t.Fatalf("status %s", snap.Status)
	}
	guest, _ = join(mgr, "tok_g", snap.Code, "친구")
	mgr.HandleMessage(guest, IncomingMessage{Type: "toggle_ready"})
	mgr.HandleMessage(host, IncomingMessage{Type: "start_game"})
	if snap, _ = conn.lastRoom(); snap.Status != "playing" {
		t.Fatalf("status %s", snap.Status)
	}
}

// Without a think limit the robots have no clock: the others can give a target
// up although one of them is gone.
func TestRobotsGiveUpWithoutSomeoneGone(t *testing.T) {
	mgr := NewManager()
	defer mgr.Close()
	conn := &fakeConn{}
	host := mgr.NewClient(conn, "tok_h")
	mgr.HandleMessage(host, IncomingMessage{Type: "create_room", Nickname: "방장", GameID: "robots",
		GameOptions: json.RawMessage(`{"thinkLimit":0,"startDelay":0}`)})
	snap, _ := conn.lastRoom()
	guest, _ := join(mgr, "tok_g", snap.Code, "친구")
	mgr.HandleMessage(guest, IncomingMessage{Type: "toggle_ready"})
	r := mgr.getRoom(snap.Code)
	r.mu.Lock()
	r.awayGrace, r.awayStep = 30*time.Millisecond, time.Millisecond
	r.mu.Unlock()
	mgr.HandleMessage(host, IncomingMessage{Type: "start_game"})
	phase := func() string {
		r.mu.Lock()
		defer r.mu.Unlock()
		raw, _ := json.Marshal(r.engine.Snapshot("", false))
		var v struct {
			Phase string `json:"phase"`
		}
		_ = json.Unmarshal(raw, &v)
		return v.Phase
	}
	if p := phase(); p != "think" {
		t.Fatalf("phase %s", p)
	}
	mgr.Disconnect(guest)
	mgr.HandleMessage(host, IncomingMessage{Type: "game_action", Action: game.Action{Type: "ready"}})
	waitFor(t, "the round to be given up", func() bool { return phase() == "reveal" })
}

// SETI alone ranks a rival that is nobody: the match is not counted.
func TestSoloAgainstTheRivalIsNotCounted(t *testing.T) {
	mgr := NewManager()
	defer mgr.Close()
	conn := &fakeConn{}
	host := mgr.NewClient(conn, "tok_h")
	mgr.HandleMessage(host, IncomingMessage{Type: "create_room", Nickname: "방장", GameID: "seti"})
	mgr.HandleMessage(host, IncomingMessage{Type: "start_game"})
	snap, _ := conn.lastRoom()
	r := mgr.getRoom(snap.Code)
	r.mu.Lock()
	defer r.mu.Unlock()
	if n := len(r.engine.Standings()); n != 2 {
		t.Fatalf("%d in the standings", n)
	}
	if r.recordMatchLocked(); r.matches != 0 || len(r.record) != 0 {
		t.Fatalf("%d matches counted", r.matches)
	}
}
