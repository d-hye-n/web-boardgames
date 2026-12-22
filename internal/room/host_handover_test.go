package room

import (
	"testing"
	"time"
)

// handoverRoom is a finished match with a host, two guests and one free seat.
func handoverRoom(t *testing.T) (mgr *Manager, cs []*Client, conns []*fakeConn) {
	t.Helper()
	mgr = NewManager()
	t.Cleanup(mgr.Close)
	code := ""
	for i, name := range []string{"방장", "둘째", "셋째"} {
		conn := &fakeConn{}
		c := mgr.NewClient(conn, "tok_"+name)
		if i == 0 {
			seats := 4
			mgr.HandleMessage(c, IncomingMessage{Type: "create_room", Nickname: name, GameID: "yacht", MaxPlayers: &seats})
			snap, _ := conn.lastRoom()
			code = snap.Code
		} else {
			mgr.HandleMessage(c, IncomingMessage{Type: "join_room", Code: code, Nickname: name})
			mgr.HandleMessage(c, IncomingMessage{Type: "toggle_ready"})
		}
		cs, conns = append(cs, c), append(conns, conn)
		time.Sleep(2 * time.Millisecond) // distinct joining times
	}
	mgr.HandleMessage(cs[0], IncomingMessage{Type: "start_game"})
	r := mgr.getRoom(code)
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.status != "playing" {
		t.Fatalf("status = %s", r.status)
	}
	r.status = "finished"
	// People change seats, so seat order is not always joining order.
	r.members = append(r.members[2:], r.members[0], r.members[1])
	r.reseatLocked()
	return mgr, cs, conns
}

func hostName(s RoomSnapshot) string {
	for _, p := range append(s.Players, s.Spectators...) {
		if p.IsHost && p.ID == s.HostID {
			return p.Name
		}
	}
	return ""
}

func find(s RoomSnapshot, name string) *Member {
	for i := range s.Players {
		if s.Players[i].Name == name {
			return &s.Players[i]
		}
	}
	return nil
}

func TestHostPassesInJoiningOrder(t *testing.T) {
	mgr, cs, conns := handoverRoom(t)
	mgr.HandleMessage(cs[0], IncomingMessage{Type: "leave_room"})
	snap, _ := conns[2].lastRoom()
	if got := hostName(snap); got != "둘째" {
		t.Fatalf("host = %q, want 둘째", got)
	}
	// The first host comes back, to the end of the line.
	mgr.HandleMessage(cs[0], IncomingMessage{Type: "join_room", Code: snap.Code, Nickname: "방장"})
	mgr.HandleMessage(cs[1], IncomingMessage{Type: "leave_room"})
	snap, _ = conns[2].lastRoom()
	if got := hostName(snap); got != "셋째" {
		t.Fatalf("host = %q, want 셋째", got)
	}
}

func TestGuestWaitsInLobby(t *testing.T) {
	mgr, cs, conns := handoverRoom(t)
	mgr.HandleMessage(cs[1], IncomingMessage{Type: "return_lobby"})
	mgr.HandleMessage(cs[1], IncomingMessage{Type: "toggle_ready"})
	snap, _ := conns[0].lastRoom()
	if snap.Status != "finished" || !find(snap, "둘째").Waiting || find(snap, "셋째").Waiting {
		t.Fatalf("status=%s players=%+v", snap.Status, snap.Players)
	}
	// Being ready ahead of time counts once the host comes.
	mgr.HandleMessage(cs[0], IncomingMessage{Type: "return_lobby"})
	snap, _ = conns[0].lastRoom()
	if snap.Status != "lobby" || find(snap, "둘째").Waiting || !find(snap, "둘째").Ready || find(snap, "셋째").Ready {
		t.Fatalf("status=%s players=%+v", snap.Status, snap.Players)
	}
}

func TestWaitingGuestBecomesHostAndRematches(t *testing.T) {
	mgr, cs, conns := handoverRoom(t)
	mgr.HandleMessage(cs[1], IncomingMessage{Type: "return_lobby"})
	mgr.HandleMessage(cs[0], IncomingMessage{Type: "leave_room"})
	mgr.HandleMessage(cs[1], IncomingMessage{Type: "rematch"})
	snap, _ := conns[1].lastRoom()
	if snap.Status != "playing" || len(snap.Players) != 2 || find(snap, "방장") != nil || find(snap, "둘째").Waiting {
		t.Fatalf("status=%s players=%+v", snap.Status, snap.Players)
	}
}

func TestRematchNeedsEnoughPeople(t *testing.T) {
	mgr, cs, _ := handoverRoom(t)
	r := mgr.getRoom(cs[0].RoomCode)
	r.mu.Lock()
	r.gameDef.MinPlayers = 3
	r.mu.Unlock()
	mgr.HandleMessage(cs[0], IncomingMessage{Type: "leave_room"})
	mgr.HandleMessage(cs[1], IncomingMessage{Type: "rematch"})
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.status != "finished" || len(r.members) != 3 {
		t.Fatalf("status=%s members=%d", r.status, len(r.members))
	}
}

func TestRematchSkipsClosedTab(t *testing.T) {
	mgr, cs, conns := handoverRoom(t)
	mgr.Disconnect(cs[0])
	mgr.HandleMessage(cs[1], IncomingMessage{Type: "rematch"})
	snap, _ := conns[1].lastRoom()
	if snap.Status != "playing" || len(snap.Players) != 2 || find(snap, "방장") != nil {
		t.Fatalf("status=%s players=%+v", snap.Status, snap.Players)
	}
}
