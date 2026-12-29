package room

import (
	"testing"
	"time"

	"webboardgames/internal/game"
)

func TestGiveUpOnlyWithoutOtherPeople(t *testing.T) {
	mgr := NewManager()
	defer mgr.Close()
	hostConn, guestConn, watchConn := &fakeConn{}, &fakeConn{}, &fakeConn{}
	host, guest, watcher := mgr.NewClient(hostConn, "tok_h"), mgr.NewClient(guestConn, "tok_g"), mgr.NewClient(watchConn, "tok_w")
	status := func() string {
		s, _ := hostConn.lastRoom()
		return s.Status
	}
	giveUp := func(c *Client) { mgr.HandleMessage(c, IncomingMessage{Type: "give_up"}) }

	mgr.HandleMessage(host, IncomingMessage{Type: "create_room", Nickname: "방장", GameID: "bwduel"})
	snap, _ := hostConn.lastRoom()
	mgr.HandleMessage(host, IncomingMessage{Type: "add_bot"})
	mgr.HandleMessage(host, IncomingMessage{Type: "start_game"})
	mgr.HandleMessage(watcher, IncomingMessage{Type: "join_room", Code: snap.Code, Nickname: "구경"})
	if giveUp(watcher); status() != "playing" {
		t.Fatal("a watcher ended the match")
	}
	giveUp(host)
	// The watcher takes the bot's seat, as after any match.
	snap, _ = hostConn.lastRoom()
	if snap.Status != "lobby" || snap.Game != nil || snap.Matches != 0 || len(snap.Players) != 2 {
		t.Fatalf("status=%s game=%v matches=%d players=%d", snap.Status, snap.Game, snap.Matches, len(snap.Players))
	}

	// Two people: neither may end it, even once the other has left.
	mgr.HandleMessage(watcher, IncomingMessage{Type: "leave_room"})
	mgr.HandleMessage(guest, IncomingMessage{Type: "join_room", Code: snap.Code, Nickname: "손님"})
	mgr.HandleMessage(guest, IncomingMessage{Type: "toggle_ready"})
	mgr.HandleMessage(host, IncomingMessage{Type: "start_game"})
	if status() != "playing" {
		t.Fatal("the second match did not start")
	}
	giveUp(guest)
	if giveUp(host); status() != "playing" {
		t.Fatal("ended a match between two people")
	}
}

// A bot may be thinking when the match is dropped: its move must go nowhere,
// not even into the next match.
func TestGiveUpWhileABotThinks(t *testing.T) {
	first := &slowBotGame{started: make(chan struct{}), finish: make(chan struct{})}
	second := &slowBotGame{started: make(chan struct{}), finish: make(chan struct{})}
	defer close(second.finish)
	next := []*slowBotGame{first, second}
	game.Register(game.Definition{ID: "slow-bot-give-up", MinPlayers: 2, MaxPlayers: 2, SupportsBot: true,
		Factory: func(ps []game.PlayerInfo, _ game.Config) (game.Game, error) {
			g := next[0]
			next = next[1:]
			for _, p := range ps {
				g.ids = append(g.ids, p.ID)
			}
			return g, nil
		}})
	mgr := NewManager()
	defer mgr.Close()
	mgr.shuffle = joinOrder
	mgr.botDelay = time.Millisecond
	conn := &fakeConn{}
	c := mgr.NewClient(conn, "tok")
	mgr.HandleMessage(c, IncomingMessage{Type: "create_room", Nickname: "민수", GameID: "slow-bot-give-up"})
	mgr.HandleMessage(c, IncomingMessage{Type: "add_bot"})
	mgr.HandleMessage(c, IncomingMessage{Type: "start_game"})
	<-first.started
	mgr.HandleMessage(c, IncomingMessage{Type: "give_up"})
	if s, _ := conn.lastRoom(); s.Status != "lobby" {
		t.Fatalf("status %q after giving up", s.Status)
	}
	mgr.HandleMessage(c, IncomingMessage{Type: "start_game"})
	close(first.finish)
	<-second.started // the new match's bot thinks once the old one is done
	time.Sleep(20 * time.Millisecond)
	if s, _ := conn.lastRoom(); s.Status != "playing" {
		t.Fatalf("the dropped match's bot changed the new one: %q", s.Status)
	}
}
