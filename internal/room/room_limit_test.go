package room

import (
	"fmt"
	"testing"
	"time"
)

func TestRoomLimit(t *testing.T) {
	mgr := NewManager()
	defer mgr.Close()
	create := func(i int) (*Client, *fakeConn) {
		conn := &fakeConn{}
		c := mgr.NewClient(conn, fmt.Sprintf("tok_%d", i))
		mgr.HandleMessage(c, IncomingMessage{Type: "create_room", Nickname: "방장", GameID: "yacht"})
		return c, conn
	}
	var people []*Client
	for i := range maxRooms {
		c, _ := create(i)
		people = append(people, c)
	}

	// Every room has someone in it, so none may go.
	late, conn := create(maxRooms)
	if _, ok := conn.lastRoom(); ok || late.RoomCode != "" || len(mgr.rooms) != maxRooms {
		t.Fatalf("room %d was made: code %q, %d rooms", maxRooms+1, late.RoomCode, len(mgr.rooms))
	}

	// Two rooms are left in the middle of a match and wait for their people.
	// The one left first makes way.
	first, second := people[7], people[3]
	firstCode, secondCode := first.RoomCode, second.RoomCode
	for _, c := range []*Client{first, second} {
		mgr.HandleMessage(c, IncomingMessage{Type: "start_game"})
		mgr.HandleMessage(c, IncomingMessage{Type: "leave_room"})
		time.Sleep(20 * time.Millisecond)
	}
	mgr.HandleMessage(late, IncomingMessage{Type: "create_room", Nickname: "방장", GameID: "yacht"})
	if _, ok := conn.lastRoom(); !ok || mgr.getRoom(late.RoomCode) == nil {
		t.Fatal("no room although an empty one could make way")
	}
	if mgr.getRoom(firstCode) != nil || mgr.getRoom(secondCode) == nil || len(mgr.rooms) != maxRooms {
		t.Fatalf("wrong room went: first %v, second %v, %d rooms", mgr.getRoom(firstCode) != nil, mgr.getRoom(secondCode) != nil, len(mgr.rooms))
	}
}
