package room

import (
	"testing"

	"webboardgames/internal/game"
)

// endedGame is a finished match with the given ranks.
type endedGame struct {
	badBotGame
	ranks []game.Standing
}

func (g *endedGame) Standings() []game.Standing { return g.ranks }

func TestRecordCountsWinsOverMatches(t *testing.T) {
	mgr := NewManager()
	defer mgr.Close()
	conn := &fakeConn{}
	host := mgr.NewClient(conn, "tok_rec_host")
	mgr.HandleMessage(host, IncomingMessage{Type: "create_room", Nickname: "민수", GameID: "yacht"})
	guest := mgr.NewClient(&fakeConn{}, "tok_rec_guest")
	snap, _ := conn.lastRoom()
	mgr.HandleMessage(guest, IncomingMessage{Type: "join_room", Code: snap.Code, Nickname: "지은"})
	mgr.HandleMessage(host, IncomingMessage{Type: "add_bot", BotLevel: "hard"})
	r := mgr.getRoom(snap.Code)

	play := func(ranks ...int) {
		r.mu.Lock()
		defer r.mu.Unlock()
		g := &endedGame{}
		i := 0
		for _, m := range r.members {
			if i < len(ranks) {
				g.ranks = append(g.ranks, game.Standing{Rank: ranks[i], PlayerID: m.ID, Name: m.Name})
				i++
			}
		}
		r.engine = g
		r.recordMatchLocked()
		r.engine = nil
		r.broadcastLocked()
	}
	check := func(what string, matches int, want map[string][2]int) {
		t.Helper()
		s, _ := conn.lastRoom()
		if s.Matches != matches || len(s.Record) != len(want) {
			t.Fatalf("%s: %d matches, record %+v", what, s.Matches, s.Record)
		}
		for _, e := range s.Record {
			if w := want[e.Name]; e.Wins != w[0] || e.Games != w[1] {
				t.Errorf("%s: %s has %d wins of %d, want %v", what, e.Name, e.Wins, e.Games, w)
			}
		}
	}
	s, _ := conn.lastRoom()
	botName := s.Players[2].Name

	play(1, 2, 3)
	play(1, 1, 3) // a shared win, or a winning team
	play(1, 1, 1) // a draw
	play(1)       // alone: does not count
	check("after three", 3, map[string][2]int{"민수": {2, 3}, "지은": {1, 3}, botName: {0, 3}})
	if s, _ := conn.lastRoom(); s.Record[0].Name != "민수" || s.Record[0].ID != s.MyID || s.Record[2].BotLevel != "hard" {
		t.Errorf("order or identity: %+v", s.Record)
	}

	// Leaving and coming back in a new connection keeps the wins; another game too.
	mgr.HandleMessage(guest, IncomingMessage{Type: "leave_room"})
	check("while away", 3, map[string][2]int{"민수": {2, 3}, "지은": {1, 3}, botName: {0, 3}})
	mgr.HandleMessage(host, IncomingMessage{Type: "change_game", GameID: "vegas"})
	again := mgr.NewClient(&fakeConn{}, "tok_rec_guest")
	mgr.HandleMessage(again, IncomingMessage{Type: "join_room", Code: snap.Code, Nickname: "지은이"})
	check("back again", 3, map[string][2]int{"민수": {2, 3}, "지은이": {1, 3}, botName: {0, 3}})
}
