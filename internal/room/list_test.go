package room

import (
	"testing"
	"time"
)

func TestListRoomsShowsLiveRoomsWaitingFirst(t *testing.T) {
	mgr := NewManager()
	defer mgr.Close()
	mgr.botDelay = 5 * time.Millisecond

	// A: running Gem Guild match (host + bot) with one late spectator.
	aConn := &fakeConn{}
	a := mgr.NewClient(aConn, "tok_list_a")
	mgr.HandleMessage(a, IncomingMessage{Type: "create_room", Nickname: "에이", GameID: "splendor"})
	mgr.HandleMessage(a, IncomingMessage{Type: "add_bot"})
	mgr.HandleMessage(a, IncomingMessage{Type: "start_game"})
	aSnap, _ := aConn.lastRoom()
	watcher := mgr.NewClient(&fakeConn{}, "tok_list_w")
	mgr.HandleMessage(watcher, IncomingMessage{Type: "join_room", Code: aSnap.Code, Nickname: "구경"})

	// B: waiting yacht room, created later.
	bConn := &fakeConn{}
	b := mgr.NewClient(bConn, "tok_list_b")
	mgr.HandleMessage(b, IncomingMessage{Type: "create_room", Nickname: "비", GameID: "yacht"})
	bSnap, _ := bConn.lastRoom()

	// C: everyone left the browser; the room lingers until pruned but is not listed.
	c := mgr.NewClient(&fakeConn{}, "tok_list_c")
	mgr.HandleMessage(c, IncomingMessage{Type: "create_room", Nickname: "씨", GameID: "yacht"})
	mgr.Disconnect(c)

	got := mgr.ListRooms()
	if len(got) != 2 {
		t.Fatalf("listed %d rooms, want 2 (abandoned room hidden): %+v", len(got), got)
	}
	if got[0].Code != bSnap.Code || got[0].Status != "lobby" || got[0].Players != 1 || got[0].HostName != "비" || got[0].GameName != "요트 다이스" {
		t.Errorf("first row should be the waiting room: %+v", got[0])
	}
	want := RoomSummary{Code: aSnap.Code, GameID: "splendor", GameName: "보석 길드", HostName: "에이", Players: 2, Bots: 1, MaxPlayers: 4, Spectators: 1, Status: "playing"}
	if got[1] != want {
		t.Errorf("running room row = %+v, want %+v", got[1], want)
	}
}
