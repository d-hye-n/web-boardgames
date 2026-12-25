package room

import (
	"reflect"
	"testing"

	"webboardgames/internal/game/bwduel"
)

// The owner sees the room as a spectator would, and nobody in it can tell.
func TestPeekIsUnseen(t *testing.T) {
	mgr := NewManager()
	defer mgr.Close()
	host := &fakeConn{}
	c := mgr.NewClient(host, "host")
	mgr.HandleMessage(c, IncomingMessage{Type: "create_room", Nickname: "A", GameID: "yacht"})
	before, _ := host.lastRoom()
	list, told := mgr.ListRooms(), len(host.msgs)

	eye := &fakeConn{}
	p := mgr.NewClient(eye, "")
	if mgr.Peek(p, "none", "") == nil {
		t.Error("peeked into a room that does not exist")
	}
	if err := mgr.Peek(p, before.Code, ""); err != nil {
		t.Fatal(err)
	}
	if v, ok := eye.lastRoom(); !ok || !v.IsSpectator || len(v.Players) != 1 {
		t.Fatalf("%v %+v", ok, v)
	}
	if len(host.msgs) != told || !reflect.DeepEqual(mgr.ListRooms(), list) {
		t.Error("the peeker shows")
	}

	mgr.HandleMessage(c, IncomingMessage{Type: "start_game"})
	mgr.HandleMessage(c, IncomingMessage{Type: "chat", Text: "hi"})
	v, _ := eye.lastRoom()
	h, _ := host.lastRoom()
	if v.Status != "playing" || v.Game == nil || !hasMsg(eye, "chat") {
		t.Errorf("the peeker does not follow: %+v", v)
	}
	if len(h.Spectators) != 0 || len(h.Players) != 1 {
		t.Errorf("the peeker shows: %+v", h)
	}

	seen := len(eye.msgs)
	mgr.Disconnect(p)
	mgr.HandleMessage(c, IncomingMessage{Type: "chat", Text: "bye"})
	if len(eye.msgs) != seen {
		t.Error("still told after leaving")
	}
}

// A peeker does not keep an empty room open, and is sent away with it.
func TestPeekEndsWithTheRoom(t *testing.T) {
	mgr := NewManager()
	defer mgr.Close()
	host, eye := &fakeConn{}, &fakeConn{}
	c, p := mgr.NewClient(host, "host"), mgr.NewClient(eye, "")
	mgr.HandleMessage(c, IncomingMessage{Type: "create_room", Nickname: "A", GameID: "yacht"})
	v, _ := host.lastRoom()
	if err := mgr.Peek(p, v.Code, ""); err != nil {
		t.Fatal(err)
	}
	mgr.HandleMessage(c, IncomingMessage{Type: "leave_room"})
	if !hasMsg(eye, "left_room") || mgr.getRoom(v.Code) != nil {
		t.Error("the room stayed")
	}
	mgr.Disconnect(p)
}

// The owner may look through a player's eyes.
func TestPeekAsPlayer(t *testing.T) {
	mgr := NewManager()
	defer mgr.Close()
	host, eye := &fakeConn{}, &fakeConn{}
	c, p := mgr.NewClient(host, "host"), mgr.NewClient(eye, "")
	mgr.HandleMessage(c, IncomingMessage{Type: "create_room", Nickname: "A", GameID: "bwduel"})
	mgr.HandleMessage(c, IncomingMessage{Type: "add_bot"})
	mgr.HandleMessage(c, IncomingMessage{Type: "start_game"})
	peek := func(as string) RoomSnapshot {
		t.Helper()
		if err := mgr.Peek(p, mgr.ListRooms()[0].Code, as); err != nil {
			t.Fatal(err)
		}
		v, _ := eye.lastRoom()
		return v
	}
	told := len(host.msgs)
	if v := peek(c.ID); v.MyID != c.ID || v.IsSpectator || v.Game.(bwduel.Snapshot).MySeat < 0 {
		t.Errorf("not the player's view: %+v", v)
	}
	if v := peek("nobody"); !v.IsSpectator || v.Game.(bwduel.Snapshot).MySeat >= 0 {
		t.Errorf("not a spectator's view: %+v", v)
	}
	for _, m := range host.msgs[told:] {
		if m["type"] != "room_state" { // the bot may have moved
			continue
		}
		if s := m["room"].(RoomSnapshot); s.MyID != c.ID || len(s.Spectators) > 0 {
			t.Error("the peeker shows")
		}
	}
}
