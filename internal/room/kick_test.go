package room

import (
	"fmt"
	"testing"
)

// A kick runs on the host's connection while the kicked person's own may be
// handling a message. `go test -race` tells whether they share data.
func TestKickWhileTargetActs(t *testing.T) {
	mgr := NewManager()
	defer mgr.Close()
	host, hostConn := mgr.NewClient(&fakeConn{}, "host"), &fakeConn{}
	host.Conn = hostConn
	mgr.HandleMessage(host, IncomingMessage{Type: "create_room", Nickname: "방장", GameID: "yacht"})
	snap, _ := hostConn.lastRoom()

	for i := range 20 {
		c, conn := join(mgr, fmt.Sprintf("tok_%d", i), snap.Code, "손님")
		id := c.ID
		done := make(chan struct{})
		go func() {
			defer close(done)
			for range 20 {
				mgr.HandleMessage(c, IncomingMessage{Type: "toggle_ready"})
			}
		}()
		mgr.HandleMessage(host, IncomingMessage{Type: "kick_player", PlayerID: id})
		<-done

		now, _ := hostConn.lastRoom()
		if len(now.Players) != 1 {
			t.Fatalf("%d players after the kick, want 1", len(now.Players))
		}
		// The kicked person can still open a room of their own.
		mgr.HandleMessage(c, IncomingMessage{Type: "create_room", Nickname: "손님", GameID: "yacht"})
		if own, ok := conn.lastRoom(); !ok || own.Code == snap.Code || own.HostID != c.ID {
			t.Fatalf("kicked person could not make a room: %+v", own)
		}
	}
}
