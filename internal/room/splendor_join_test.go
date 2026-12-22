package room

import (
	"testing"
	"time"

	"webboardgames/internal/game"
	"webboardgames/internal/game/splendor"
)

// Someone who opens the invite link while a 2-player match runs in a 4-seat
// room must come in as a spectator (seats are fixed once the engine starts),
// see opponents' reserved cards face down, and be unable to act.
func TestSplendorMidGameJoinIsSpectator(t *testing.T) {
	mgr := NewManager()
	defer mgr.Close()
	mgr.shuffle = joinOrder
	mgr.botDelay = 5 * time.Millisecond

	hostConn := &fakeConn{}
	host := mgr.NewClient(hostConn, "tok_sp_host")
	mgr.HandleMessage(host, IncomingMessage{Type: "create_room", Nickname: "방장", GameID: "splendor"})
	mgr.HandleMessage(host, IncomingMessage{Type: "add_bot"})
	mgr.HandleMessage(host, IncomingMessage{Type: "start_game"})

	snap, ok := hostConn.lastRoom()
	if !ok || snap.Status != "playing" || snap.MaxPlayers != 4 || len(snap.Players) != 2 {
		t.Fatalf("expected a running 2-player match in a 4-seat room, got status=%s max=%d players=%d", snap.Status, snap.MaxPlayers, len(snap.Players))
	}
	// Host (seat 0) blind-reserves so there is a secret card to leak.
	mgr.HandleMessage(host, IncomingMessage{Type: "game_action", Action: game.Action{Type: "reserve", Payload: []byte(`{"tier":1,"blind":true}`)}})

	lateConn := &fakeConn{}
	late := mgr.NewClient(lateConn, "tok_sp_late")
	mgr.HandleMessage(late, IncomingMessage{Type: "join_room", Code: snap.Code, Nickname: "난입"})

	ls, ok := lateConn.lastRoom()
	if !ok || !ls.IsSpectator || ls.Status != "playing" || len(ls.Players) != 2 || len(ls.Spectators) != 1 {
		t.Fatalf("late joiner should be a spectator of the running match: ok=%v spectator=%v status=%s players=%d spectators=%d",
			ok, ls.IsSpectator, ls.Status, len(ls.Players), len(ls.Spectators))
	}
	g, ok := ls.Game.(splendor.Snapshot)
	if !ok {
		t.Fatalf("spectator got game snapshot %T", ls.Game)
	}
	if g.IsMyTurn || len(g.CanBuy) != 0 || g.Tip != nil {
		t.Fatalf("spectator must not get turn/buy/tip info: %+v", g)
	}
	hostView := g.Players[0]
	if hostView.ReservedCount != 1 || len(hostView.Reserved) != 1 || !hostView.Reserved[0].Hidden || hostView.Reserved[0].ID != 0 {
		t.Fatalf("host's reserved card must be face down for the spectator: %+v", hostView.Reserved)
	}

	// A spectator's action is refused and changes nothing.
	lateConn.mu.Lock()
	before := len(lateConn.msgs)
	lateConn.mu.Unlock()
	mgr.HandleMessage(late, IncomingMessage{Type: "game_action", Action: game.Action{Type: "take_gems", Payload: []byte(`{"colors":["white","blue","green"]}`)}})
	lateConn.mu.Lock()
	gotErr := false
	for _, m := range lateConn.msgs[before:] {
		if m["type"] == "error" {
			gotErr = true
		}
	}
	lateConn.mu.Unlock()
	if !gotErr {
		t.Fatal("spectator game_action should be answered with an error")
	}
	if after, _ := lateConn.lastRoom(); len(after.Players) != 2 || !after.IsSpectator {
		t.Fatalf("spectator action must not seat them: players=%d spectator=%v", len(after.Players), after.IsSpectator)
	}

	// Host + bot + 1 waiting in 4 seats: the bot will give up its seat, so two
	// more watchers fit, then the room is closed.
	second := mgr.NewClient(&fakeConn{}, "tok_sp_late2")
	mgr.HandleMessage(second, IncomingMessage{Type: "join_room", Code: snap.Code, Nickname: "난입2"})
	if second.RoomCode != snap.Code {
		t.Fatal("second watcher should still fit (4 seats)")
	}
	{
		extra := mgr.NewClient(&fakeConn{}, "tok_sp_late_bot")
		mgr.HandleMessage(extra, IncomingMessage{Type: "join_room", Code: snap.Code, Nickname: "봇자리"})
		if extra.RoomCode != snap.Code {
			t.Fatal("the bot's seat should be open to a watcher")
		}
	}
	thirdConn := &fakeConn{}
	third := mgr.NewClient(thirdConn, "tok_sp_late3")
	mgr.HandleMessage(third, IncomingMessage{Type: "join_room", Code: snap.Code, Nickname: "난입3"})
	if _, joined := thirdConn.lastRoom(); joined || third.RoomCode != "" {
		t.Fatal("no free seat left: one more watcher must be refused")
	}
	// A watcher who closed the tab gives the seat back.
	mgr.Disconnect(second)
	mgr.HandleMessage(third, IncomingMessage{Type: "join_room", Code: snap.Code, Nickname: "난입3"})
	if third.RoomCode != snap.Code {
		t.Fatal("seat freed by a disconnected watcher should be usable")
	}
}
