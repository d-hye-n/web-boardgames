package room

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"webboardgames/internal/game"
	"webboardgames/internal/game/secrethitler"
)

// awayRoom is a running five-player match; the grace periods are the test's.
func awayRoom(t *testing.T, grace time.Duration) (*Manager, *Room, []*Client, []*fakeConn) {
	t.Helper()
	mgr := NewManager()
	t.Cleanup(mgr.Close)
	conn := &fakeConn{}
	host := mgr.NewClient(conn, "tok_0")
	mgr.HandleMessage(host, IncomingMessage{Type: "create_room", Nickname: "p0", GameID: "secrethitler"})
	snap, _ := conn.lastRoom()
	r := mgr.getRoom(snap.Code)
	r.mu.Lock()
	r.awayGrace, r.awayStep, r.shuffle = grace, time.Millisecond, joinOrder
	r.mu.Unlock()
	cs, conns := []*Client{host}, []*fakeConn{conn}
	for _, n := range []string{"p1", "p2", "p3", "p4"} {
		c, cn := join(mgr, "tok_"+n, snap.Code, n)
		mgr.HandleMessage(c, IncomingMessage{Type: "toggle_ready"})
		cs, conns = append(cs, c), append(conns, cn)
	}
	mgr.HandleMessage(host, IncomingMessage{Type: "start_game"})
	return mgr, r, cs, conns
}

func view(t *testing.T, r *Room) (v secrethitler.View, away []Away) {
	t.Helper()
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.engine.Snapshot("", false).(secrethitler.View), append([]Away(nil), r.away...)
}

// toVote brings the match to the vote, where everyone owes an action.
func toVote(t *testing.T, mgr *Manager, r *Room, cs []*Client) {
	t.Helper()
	v, _ := view(t, r)
	b, _ := json.Marshal(map[string]int{"seat": (v.President + 1) % 5})
	mgr.HandleMessage(cs[v.President], IncomingMessage{Type: "game_action", Action: game.Action{Type: "nominate", Payload: b}})
	if v, _ = view(t, r); v.Phase != secrethitler.PhaseVote {
		t.Fatalf("phase = %s", v.Phase)
	}
}

func waitFor(t *testing.T, what string, ok func() bool) {
	t.Helper()
	for end := time.Now().Add(3 * time.Second); time.Now().Before(end); time.Sleep(2 * time.Millisecond) {
		if ok() {
			return
		}
	}
	t.Fatalf("timed out waiting: %s", what)
}

func TestAwayPlayerIsMovedForAfterGrace(t *testing.T) {
	mgr, r, cs, _ := awayRoom(t, 40*time.Millisecond)
	toVote(t, mgr, r, cs)
	mgr.Disconnect(cs[3])
	if _, away := view(t, r); len(away) != 1 || away[0].Name != "p3" {
		t.Fatalf("away = %+v", away)
	}
	waitFor(t, "p3's vote", func() bool { v, _ := view(t, r); return v.Players[3].Voted })
	// Only the one who is gone: the others think as long as they like.
	time.Sleep(60 * time.Millisecond)
	v, away := view(t, r)
	for i, p := range v.Players {
		if p.Voted != (i == 3) {
			t.Errorf("seat %d voted = %v", i, p.Voted)
		}
	}
	if len(away) != 0 {
		t.Errorf("still waiting for %+v", away)
	}
	r.mu.Lock()
	last := r.chat[len(r.chat)-1].Text
	r.mu.Unlock()
	if !strings.Contains(last, "p3님이 자리에 없어") {
		t.Errorf("chat = %q", last)
	}
}

func TestAwayPlayerComesBackInTime(t *testing.T) {
	mgr, r, cs, _ := awayRoom(t, 150*time.Millisecond)
	toVote(t, mgr, r, cs)
	code := cs[3].RoomCode
	mgr.Disconnect(cs[3])
	_, before := view(t, r)
	// Chat from the others does not move the clock.
	mgr.HandleMessage(cs[1], IncomingMessage{Type: "chat", Text: "잠깐"})
	mgr.HandleMessage(cs[1], IncomingMessage{Type: "game_action", Action: game.Action{Type: "vote", Payload: []byte(`{"yes":true}`)}})
	if _, after := view(t, r); len(after) != 1 || after[0].Deadline != before[0].Deadline {
		t.Fatalf("deadline moved: %+v → %+v", before, after)
	}
	join(mgr, "tok_p3", code, "p3")
	if _, away := view(t, r); len(away) != 0 {
		t.Fatalf("away after coming back: %+v", away)
	}
	time.Sleep(220 * time.Millisecond)
	if v, _ := view(t, r); v.Players[3].Voted {
		t.Fatal("moved for someone who came back")
	}
}

func TestHostSkipsAwayPlayer(t *testing.T) {
	mgr, r, cs, conns := awayRoom(t, time.Hour)
	toVote(t, mgr, r, cs)
	mgr.HandleMessage(cs[2], IncomingMessage{Type: "leave_room"})
	id := conns[2].mustID(t)
	skip := func(by int, target string) { // refused unless the test says otherwise below
		mgr.HandleMessage(cs[by], IncomingMessage{Type: "skip_away", PlayerID: target})
	}
	skip(1, id)       // not the host
	skip(0, cs[4].ID) // still here
	v, _ := view(t, r)
	if v.Players[2].Voted || v.Players[4].Voted {
		t.Fatal("skipped someone it must not")
	}
	skip(0, id)
	if v, _ = view(t, r); !v.Players[2].Voted {
		t.Fatal("host could not skip the absent player")
	}
	skip(0, id) // twice does nothing more
	if v, _ = view(t, r); v.Phase != secrethitler.PhaseVote {
		t.Fatalf("phase = %s", v.Phase)
	}
}

func (f *fakeConn) mustID(t *testing.T) string {
	t.Helper()
	s, ok := f.lastRoom()
	if !ok {
		t.Fatal("no room state")
	}
	return s.MyID
}

// Someone the host removed is never coming back: no three-minute wait.
func TestKickedPlayerDoesNotStopTheMatch(t *testing.T) {
	mgr, r, cs, conns := awayRoom(t, time.Hour)
	toVote(t, mgr, r, cs)
	mgr.Disconnect(cs[4])
	mgr.HandleMessage(cs[0], IncomingMessage{Type: "kick_player", PlayerID: conns[4].mustID(t)})
	waitFor(t, "the removed player's vote", func() bool { v, _ := view(t, r); return v.Players[4].Voted })
}

// With nobody left the match waits as it is.
func TestEmptyRoomDoesNotPlayItself(t *testing.T) {
	mgr, r, cs, _ := awayRoom(t, 20*time.Millisecond)
	toVote(t, mgr, r, cs)
	for _, c := range cs {
		mgr.HandleMessage(c, IncomingMessage{Type: "leave_room"})
	}
	time.Sleep(60 * time.Millisecond)
	v, _ := view(t, r)
	n := 0
	for _, p := range v.Players {
		if p.Voted {
			n++
		}
	}
	if v.Phase != secrethitler.PhaseVote || n == 5 {
		t.Fatalf("empty room went on: phase=%s votes=%d", v.Phase, n)
	}
}

func TestTurnTimersPerGame(t *testing.T) {
	mgr := NewManager()
	defer mgr.Close()
	conn := &fakeConn{}
	c := mgr.NewClient(conn, "tok")
	set := func(sec int) int {
		mgr.HandleMessage(c, IncomingMessage{Type: "update_settings", TurnTimer: &sec})
		s, _ := conn.lastRoom()
		return s.TurnTimer
	}
	five := 300
	mgr.HandleMessage(c, IncomingMessage{Type: "create_room", Nickname: "나", GameID: "secrethitler", TurnTimer: &five})
	if s, _ := conn.lastRoom(); s.TurnTimer != 300 {
		t.Fatalf("created with %d", s.TurnTimer)
	}
	if got := set(30); got != 300 {
		t.Errorf("30 seconds accepted: %d", got)
	}
	if got := set(180); got != 180 {
		t.Errorf("3 minutes refused: %d", got)
	}
	mgr.HandleMessage(c, IncomingMessage{Type: "change_game", GameID: "yacht"})
	if s, _ := conn.lastRoom(); s.GameID != "yacht" || s.TurnTimer != 0 {
		t.Errorf("after the change: %s %d", s.GameID, s.TurnTimer)
	}
	if got := set(60); got != 60 {
		t.Errorf("yacht lost its 60 seconds: %d", got)
	}
}
