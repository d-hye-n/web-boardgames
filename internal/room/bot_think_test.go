package room

import (
	"testing"
	"time"

	"webboardgames/internal/game"
)

// slowBotGame has a bot that thinks until the test lets it finish.
type slowBotGame struct {
	badBotGame
	started, finish chan struct{}
}

func (g *slowBotGame) PrepareBot(string) func() (game.Action, bool) {
	return func() (game.Action, bool) {
		close(g.started)
		<-g.finish
		return game.Action{Type: "pass"}, true
	}
}

func TestRoomStaysOpenWhileABotThinks(t *testing.T) {
	g := &slowBotGame{started: make(chan struct{}), finish: make(chan struct{})}
	game.Register(game.Definition{ID: "slow-bot", MinPlayers: 2, MaxPlayers: 2, SupportsBot: true,
		Factory: func(ps []game.PlayerInfo, _ game.Config) (game.Game, error) {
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
	mgr.HandleMessage(c, IncomingMessage{Type: "create_room", Nickname: "민수", GameID: "slow-bot"})
	mgr.HandleMessage(c, IncomingMessage{Type: "add_bot"})
	mgr.HandleMessage(c, IncomingMessage{Type: "start_game"})
	<-g.started

	done := make(chan struct{})
	go func() {
		mgr.HandleMessage(c, IncomingMessage{Type: "chat", Text: "안녕"})
		mgr.ListRooms()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		close(g.finish)
		t.Fatal("the room was locked while the bot was thinking")
	}
	if s, _ := conn.lastRoom(); s.Status != "playing" {
		t.Fatalf("status %q while thinking", s.Status)
	}
	close(g.finish)
	for end := time.Now().Add(3 * time.Second); time.Now().Before(end); time.Sleep(5 * time.Millisecond) {
		if s, _ := conn.lastRoom(); s.Status == "finished" {
			return
		}
	}
	t.Fatal("the bot's move was never played")
}
