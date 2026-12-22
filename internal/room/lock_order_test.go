package room

import (
	"fmt"
	"sync"
	"testing"
	"time"
)

// The last person leaving a room and the cleanup both need the manager's lock
// and the room's. Taken in different orders they wait for each other forever.
func TestLeaveDuringCleanup(t *testing.T) {
	mgr := NewManager()
	defer mgr.Close()
	stop := make(chan struct{})
	var cleanup, people sync.WaitGroup
	cleanup.Go(func() {
		for {
			select {
			case <-stop:
				return
			default:
				mgr.pruneStaleRooms(2 * time.Hour)
			}
		}
	})
	for w := range 8 {
		people.Go(func() {
			c := mgr.NewClient(&fakeConn{}, fmt.Sprintf("tok_%d", w))
			for range 300 {
				mgr.HandleMessage(c, IncomingMessage{Type: "create_room", Nickname: "손님", GameID: "yacht"})
				mgr.HandleMessage(c, IncomingMessage{Type: "leave_room"})
			}
		})
	}
	done := make(chan struct{})
	go func() { people.Wait(); close(stop); cleanup.Wait(); close(done) }()
	select {
	case <-done:
	case <-time.After(20 * time.Second):
		t.Fatal("leaving and cleanup wait for each other")
	}
	if n := len(mgr.rooms); n != 0 {
		t.Fatalf("%d empty rooms left", n)
	}
}

// Whoever joins just as the last person leaves is either in a room that
// exists or told that it is gone.
func TestJoinWhileRoomIsDeleted(t *testing.T) {
	mgr := NewManager()
	defer mgr.Close()
	for i := range 20000 {
		host := mgr.NewClient(&fakeConn{}, fmt.Sprintf("host_%d", i))
		mgr.HandleMessage(host, IncomingMessage{Type: "create_room", Nickname: "방장", GameID: "yacht"})
		code := host.RoomCode
		guest := mgr.NewClient(&fakeConn{}, fmt.Sprintf("guest_%d", i))
		var both sync.WaitGroup
		both.Go(func() { mgr.HandleMessage(host, IncomingMessage{Type: "leave_room"}) })
		both.Go(func() {
			mgr.HandleMessage(guest, IncomingMessage{Type: "join_room", Code: code, Nickname: "손님"})
		})
		both.Wait()
		if guest.RoomCode != "" && mgr.getRoom(code) == nil {
			t.Fatalf("round %d: joined a deleted room", i)
		}
		mgr.HandleMessage(guest, IncomingMessage{Type: "leave_room"})
	}
}
