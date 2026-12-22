package room

import "testing"

// Bots are bot1, bot2, …; a freed number is used again, a taken name is not.
func TestBotNames(t *testing.T) {
	mgr := NewManager()
	defer mgr.Close()
	conn := &fakeConn{}
	five := 5
	host := mgr.NewClient(conn, "tok_names")
	mgr.HandleMessage(host, IncomingMessage{Type: "create_room", Nickname: "Bot2", GameID: "yacht", MaxPlayers: &five})
	add := func() { mgr.HandleMessage(host, IncomingMessage{Type: "add_bot"}) }
	check := func(want ...string) {
		t.Helper()
		s, _ := conn.lastRoom()
		var got []string
		for _, p := range s.Players {
			got = append(got, p.Name)
		}
		if len(got) != len(want) {
			t.Fatalf("players %v, want %v", got, want)
		}
		for i := range want {
			if got[i] != want[i] {
				t.Fatalf("players %v, want %v", got, want)
			}
		}
	}
	add()
	add()
	add()
	check("Bot2", "bot1", "bot3", "bot4")
	s, _ := conn.lastRoom()
	mgr.HandleMessage(host, IncomingMessage{Type: "remove_bot", BotID: s.Players[1].ID})
	add()
	check("Bot2", "bot3", "bot4", "bot1")
}
