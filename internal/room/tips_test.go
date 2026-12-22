package room

import (
	"testing"
	"time"

	"webboardgames/internal/game"
	"webboardgames/internal/game/yacht"

	_ "webboardgames/internal/game/island"
)

var rollAction = game.Action{Type: "roll"}

// Tips are a practice aid against bots: once a second person takes a seat they
// are switched off for everyone, and they come back when that person leaves.
func TestTipsOnlyWhenOneHumanIsSeated(t *testing.T) {
	mgr := NewManager()
	defer mgr.Close()
	mgr.shuffle = joinOrder
	mgr.botDelay = 5 * time.Millisecond

	on := true
	hostConn := &fakeConn{}
	host := mgr.NewClient(hostConn, "tok_tip_host")
	mgr.HandleMessage(host, IncomingMessage{Type: "create_room", Nickname: "방장", GameID: "yacht", ShowTips: &on})
	mgr.HandleMessage(host, IncomingMessage{Type: "add_bot"})

	snap, _ := hostConn.lastRoom()
	if !snap.ShowTips || snap.TipsLocked {
		t.Fatalf("host alone with a bot should have tips: showTips=%v locked=%v", snap.ShowTips, snap.TipsLocked)
	}

	guestConn := &fakeConn{}
	guest := mgr.NewClient(guestConn, "tok_tip_guest")
	mgr.HandleMessage(guest, IncomingMessage{Type: "join_room", Code: snap.Code, Nickname: "손님"})
	for name, c := range map[string]*fakeConn{"host": hostConn, "guest": guestConn} {
		s, _ := c.lastRoom()
		if s.ShowTips || !s.TipsLocked {
			t.Fatalf("%s: two humans seated must lock tips: showTips=%v locked=%v", name, s.ShowTips, s.TipsLocked)
		}
	}

	// The host's setting survives the lock: the guest leaving brings tips back.
	mgr.HandleMessage(guest, IncomingMessage{Type: "leave_room"})
	if s, _ := hostConn.lastRoom(); !s.ShowTips || s.TipsLocked {
		t.Fatalf("tips should return once the host is the only human: showTips=%v locked=%v", s.ShowTips, s.TipsLocked)
	}

	// In play, the engine builds a tip for the lone human's own turn.
	mgr.HandleMessage(host, IncomingMessage{Type: "start_game"})
	mgr.HandleMessage(host, IncomingMessage{Type: "game_action", Action: rollAction})
	s, _ := hostConn.lastRoom()
	g, ok := s.Game.(yacht.Snapshot)
	if !ok || !g.IsMyTurn || g.Tip == nil {
		t.Fatalf("host's own turn against a bot should carry a tip: ok=%v myTurn=%v tip=%v", ok, g.IsMyTurn, g.Tip)
	}
}

// Two people in a running match: neither sees a tip on their own turn, and a
// player dropping out mid-game (seat kept) does not unlock them.
func TestTipsStayLockedWhenAPlayerDropsMidGame(t *testing.T) {
	mgr := NewManager()
	defer mgr.Close()
	mgr.shuffle = joinOrder
	mgr.botDelay = 5 * time.Millisecond

	on := true
	hostConn := &fakeConn{}
	host := mgr.NewClient(hostConn, "tok_tip2_host")
	mgr.HandleMessage(host, IncomingMessage{Type: "create_room", Nickname: "방장", GameID: "yacht", ShowTips: &on})
	snap, _ := hostConn.lastRoom()
	guest := mgr.NewClient(&fakeConn{}, "tok_tip2_guest")
	mgr.HandleMessage(guest, IncomingMessage{Type: "join_room", Code: snap.Code, Nickname: "손님"})
	mgr.HandleMessage(guest, IncomingMessage{Type: "toggle_ready"})
	mgr.HandleMessage(host, IncomingMessage{Type: "start_game"})

	s, _ := hostConn.lastRoom()
	if s.Status != "playing" {
		t.Fatalf("match should be running, got %s", s.Status)
	}
	if !s.Game.(yacht.Snapshot).IsMyTurn {
		t.Fatal("host should move first")
	}
	mgr.HandleMessage(host, IncomingMessage{Type: "game_action", Action: rollAction})
	s, _ = hostConn.lastRoom()
	if g := s.Game.(yacht.Snapshot); s.ShowTips || g.Tip != nil {
		t.Fatalf("no tips between two people: showTips=%v tip=%v", s.ShowTips, g.Tip)
	}

	mgr.HandleMessage(guest, IncomingMessage{Type: "leave_room"})
	s, _ = hostConn.lastRoom()
	if g := s.Game.(yacht.Snapshot); s.ShowTips || !s.TipsLocked || g.Tip != nil {
		t.Fatalf("a dropped player keeps the seat, so tips stay off: showTips=%v locked=%v tip=%v", s.ShowTips, s.TipsLocked, g.Tip)
	}
}

// plainBots registers a game whose bots have no levels.
func plainBots(id string) {
	game.Register(game.Definition{ID: id, MinPlayers: 2, MaxPlayers: 4, SupportsBot: true})
}

// The host picks a level per bot; games without levels ignore it.
func TestAddBotLevel(t *testing.T) {
	plainBots("plain-add")
	mgr := NewManager()
	defer mgr.Close()

	conn := &fakeConn{}
	host := mgr.NewClient(conn, "tok_lvl_host")
	mgr.HandleMessage(host, IncomingMessage{Type: "create_room", Nickname: "방장", GameID: "yacht"})
	mgr.HandleMessage(host, IncomingMessage{Type: "add_bot", BotLevel: "hard"})
	mgr.HandleMessage(host, IncomingMessage{Type: "add_bot"})
	snap, _ := conn.lastRoom()
	if len(snap.Players) != 3 || snap.Players[1].BotLevel != game.BotHard || snap.Players[2].BotLevel != game.BotEasy {
		t.Fatalf("yacht bots should be hard then easy: %+v", snap.Players)
	}

	conn2 := &fakeConn{}
	host2 := mgr.NewClient(conn2, "tok_lvl_host2")
	mgr.HandleMessage(host2, IncomingMessage{Type: "create_room", Nickname: "방장", GameID: "plain-add"})
	mgr.HandleMessage(host2, IncomingMessage{Type: "add_bot", BotLevel: "hard"})
	snap2, _ := conn2.lastRoom()
	if len(snap2.Players) != 2 || snap2.Players[1].BotLevel != "" {
		t.Fatalf("this game has no bot levels: %+v", snap2.Players)
	}
}
