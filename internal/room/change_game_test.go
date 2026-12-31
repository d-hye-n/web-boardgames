package room

import (
	"testing"

	_ "webboardgames/internal/game/bwduel"
	_ "webboardgames/internal/game/island"
	_ "webboardgames/internal/game/london"
	_ "webboardgames/internal/game/tabula"
	_ "webboardgames/internal/game/vegas"
	_ "webboardgames/internal/game/yacht"
)

func seatNames(s RoomSnapshot) (seated, watching string) {
	for _, p := range s.Players {
		seated += p.Name + " "
	}
	for _, p := range s.Spectators {
		watching += p.Name + " "
	}
	return
}

func hasMsg(c *fakeConn, kind string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, m := range c.msgs {
		if m["type"] == kind {
			return true
		}
	}
	return false
}

func TestChangeGameWithTooManyPeople(t *testing.T) {
	mgr := NewManager()
	defer mgr.Close()
	conn := &fakeConn{}
	host := mgr.NewClient(conn, "tok_h")
	mgr.HandleMessage(host, IncomingMessage{Type: "create_room", Nickname: "방장", GameID: "yacht"})
	snap, _ := conn.lastRoom()
	code := snap.Code
	a, aConn := join(mgr, "tok_a", code, "가")
	b, _ := join(mgr, "tok_b", code, "나")
	mgr.HandleMessage(host, IncomingMessage{Type: "add_bot"})
	mgr.HandleMessage(a, IncomingMessage{Type: "toggle_ready"})

	// Guests cannot change the game.
	mgr.HandleMessage(a, IncomingMessage{Type: "change_game", GameID: "tabula"})
	if snap, _ = conn.lastRoom(); snap.GameID != "yacht" {
		t.Fatal("a guest changed the game")
	}

	// Three people, two seats: nothing changes until the host agrees.
	mgr.HandleMessage(host, IncomingMessage{Type: "change_game", GameID: "bwduel"})
	if snap, _ = conn.lastRoom(); snap.GameID != "yacht" || !hasMsg(conn, "confirm_change_game") {
		t.Fatalf("game=%s, want a question first", snap.GameID)
	}
	mgr.HandleMessage(host, IncomingMessage{Type: "change_game", GameID: "bwduel", Confirm: true})
	snap, _ = aConn.lastRoom()
	if s, w := seatNames(snap); snap.GameID != "bwduel" || snap.MaxPlayers != 2 || s != "방장 가 " || w != "나 " {
		t.Fatalf("game=%s max=%d seated=%q watching=%q", snap.GameID, snap.MaxPlayers, s, w)
	}
	if snap.Players[1].Ready {
		t.Fatal("ready for another game carried over")
	}

	// Taking turns: full, so someone has to stand up first.
	mgr.HandleMessage(b, IncomingMessage{Type: "set_seat", PlayerID: b.ID})
	if snap, _ = conn.lastRoom(); len(snap.Players) != 2 || len(snap.Spectators) != 1 {
		t.Fatal("sat down in a full room")
	}
	mgr.HandleMessage(b, IncomingMessage{Type: "set_seat", PlayerID: a.ID, Watch: true})
	if snap, _ = conn.lastRoom(); len(snap.Players) != 2 {
		t.Fatal("a guest moved someone else")
	}
	mgr.HandleMessage(host, IncomingMessage{Type: "set_seat", PlayerID: a.ID, Watch: true})
	mgr.HandleMessage(host, IncomingMessage{Type: "set_seat", PlayerID: b.ID})
	snap, _ = conn.lastRoom()
	if s, w := seatNames(snap); s != "방장 나 " || w != "가 " {
		t.Fatalf("seated=%q watching=%q", s, w)
	}
	mgr.HandleMessage(b, IncomingMessage{Type: "toggle_ready"})
	mgr.HandleMessage(host, IncomingMessage{Type: "start_game"})
	if snap, _ = aConn.lastRoom(); snap.Status != "playing" || !snap.IsSpectator {
		t.Fatalf("status=%s spectator=%v", snap.Status, snap.IsSpectator)
	}
	mgr.HandleMessage(host, IncomingMessage{Type: "change_game", GameID: "yacht"})
	if snap, _ = conn.lastRoom(); snap.GameID != "bwduel" {
		t.Fatal("game changed during a match")
	}
}

func TestChangeGameSeatsAndBots(t *testing.T) {
	mgr := NewManager()
	defer mgr.Close()
	host, conn, code := botRoom(t, mgr)
	mgr.HandleMessage(host, IncomingMessage{Type: "set_seat", PlayerID: host.ID, Watch: true})
	mgr.HandleMessage(host, IncomingMessage{Type: "set_seat", PlayerID: host.ID})

	// A bigger game: the bot stays, there is room for others.
	four := 4
	mgr.HandleMessage(host, IncomingMessage{Type: "change_game", GameID: "yacht", MaxPlayers: &four})
	snap, _ := conn.lastRoom()
	if snap.MaxPlayers != 4 || len(snap.Players) != 2 {
		t.Fatalf("max=%d players=%d", snap.MaxPlayers, len(snap.Players))
	}
	// Five people do not fit the asked four seats, but the game has eight.
	for _, n := range []string{"가", "나", "다"} {
		join(mgr, "tok_"+n, code, n)
	}
	// A game without bots: the bot goes, options are the new game's.
	mgr.HandleMessage(host, IncomingMessage{Type: "change_game", GameID: "tabula"})
	snap, _ = conn.lastRoom()
	if len(snap.Players) != 4 || len(snap.Spectators) != 0 || len(snap.GameOptions) == 0 {
		t.Fatalf("players=%d options=%s", len(snap.Players), snap.GameOptions)
	}
	// Down to two seats and back: everyone sits again.
	mgr.HandleMessage(host, IncomingMessage{Type: "change_game", GameID: "bwduel", Confirm: true})
	two := 2
	mgr.HandleMessage(host, IncomingMessage{Type: "change_game", GameID: "yacht", MaxPlayers: &two})
	snap, _ = conn.lastRoom()
	if snap.MaxPlayers != 4 || len(snap.Players) != 4 || len(snap.Spectators) != 0 || string(snap.GameOptions) != `{"mayhem":false}` {
		t.Fatalf("max=%d players=%d watching=%d options=%s", snap.MaxPlayers, len(snap.Players), len(snap.Spectators), snap.GameOptions)
	}
}

func TestChangeGameKeepsBotLevel(t *testing.T) {
	plainBots("plain-change")
	mgr := NewManager()
	defer mgr.Close()
	conn := &fakeConn{}
	host := mgr.NewClient(conn, "tok_h")
	mgr.HandleMessage(host, IncomingMessage{Type: "create_room", Nickname: "방장", GameID: "yacht"})
	mgr.HandleMessage(host, IncomingMessage{Type: "add_bot", BotLevel: "hard"})
	mgr.HandleMessage(host, IncomingMessage{Type: "add_bot", BotLevel: "easy"})
	// One game has no levels; the bots get theirs back afterwards.
	for _, step := range []struct{ id, first, second string }{
		{"vegas", "hard", "easy"}, {"island", "hard", "easy"}, {"plain-change", "", ""}, {"yacht", "hard", "easy"},
	} {
		mgr.HandleMessage(host, IncomingMessage{Type: "change_game", GameID: step.id})
		snap, _ := conn.lastRoom()
		if snap.GameID != step.id || len(snap.Players) != 3 {
			t.Fatalf("game=%s players=%d", snap.GameID, len(snap.Players))
		}
		if a, b := snap.Players[1].BotLevel, snap.Players[2].BotLevel; a != step.first || b != step.second {
			t.Errorf("%s: levels %q, %q; want %q, %q", step.id, a, b, step.first, step.second)
		}
	}
	// Two seats: the first bot stays, as hard as before.
	mgr.HandleMessage(host, IncomingMessage{Type: "change_game", GameID: "blinddice"})
	snap, _ := conn.lastRoom()
	if snap.GameID != "blinddice" || len(snap.Players) != 2 || snap.Players[1].BotLevel != "hard" {
		t.Errorf("secret dice: game=%s players=%+v", snap.GameID, snap.Players)
	}
}

// Only London has a normal level. The bot is an easy one elsewhere and normal
// again when the room comes back.
func TestChangeGameKeepsNormalBot(t *testing.T) {
	plainBots("plain-normal")
	mgr := NewManager()
	defer mgr.Close()
	conn := &fakeConn{}
	host := mgr.NewClient(conn, "tok_h")
	mgr.HandleMessage(host, IncomingMessage{Type: "create_room", Nickname: "방장", GameID: "london"})
	mgr.HandleMessage(host, IncomingMessage{Type: "add_bot", BotLevel: "normal"})
	for _, step := range []struct{ id, want string }{
		{"london", "normal"}, {"yacht", "easy"}, {"plain-normal", ""}, {"vegas", "easy"}, {"london", "normal"},
	} {
		if snap, _ := conn.lastRoom(); snap.GameID != step.id {
			mgr.HandleMessage(host, IncomingMessage{Type: "change_game", GameID: step.id})
		}
		snap, _ := conn.lastRoom()
		if snap.GameID != step.id || len(snap.Players) != 2 || snap.Players[1].BotLevel != step.want {
			t.Fatalf("%s: game=%s players=%+v, want level %q", step.id, snap.GameID, snap.Players, step.want)
		}
	}
	// A game without a normal level does not take one.
	mgr.HandleMessage(host, IncomingMessage{Type: "change_game", GameID: "yacht"})
	mgr.HandleMessage(host, IncomingMessage{Type: "add_bot", BotLevel: "normal"})
	if snap, _ := conn.lastRoom(); len(snap.Players) != 3 || snap.Players[2].BotLevel != "easy" {
		t.Errorf("yacht: players=%+v", snap.Players)
	}
}
