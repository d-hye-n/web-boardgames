package room

import (
	"testing"
	"time"

	"webboardgames/internal/game"
)

// lingerGame has a bot that moves twice; its first move asks for a pause.
type lingerGame struct {
	badBotGame
	moved []time.Time
}

func (g *lingerGame) ApplyAction(string, game.Action) (game.ActionResult, error) {
	g.moved = append(g.moved, time.Now())
	g.done = len(g.moved) == 3
	return game.ActionResult{Finished: g.done, Linger: 3 * (len(g.moved) % 2)}, nil
}

func TestBotWaitsWhileAResultLingers(t *testing.T) {
	g := &lingerGame{}
	game.Register(game.Definition{ID: "linger", MinPlayers: 2, MaxPlayers: 2, SupportsBot: true,
		Factory: func(ps []game.PlayerInfo, _ game.Config) (game.Game, error) {
			for _, p := range ps {
				g.ids = append(g.ids, p.ID)
			}
			return g, nil
		}})
	mgr := NewManager()
	defer mgr.Close()
	mgr.shuffle = joinOrder
	const delay = 40 * time.Millisecond
	mgr.botDelay = delay
	conn := &fakeConn{}
	c := mgr.NewClient(conn, "tok")
	mgr.HandleMessage(c, IncomingMessage{Type: "create_room", Nickname: "민수", GameID: "linger"})
	mgr.HandleMessage(c, IncomingMessage{Type: "add_bot"})
	mgr.HandleMessage(c, IncomingMessage{Type: "start_game"})
	waitFor(t, "the end of the match", func() bool { s, _ := conn.lastRoom(); return s.Status == "finished" })
	if long, usual := g.moved[1].Sub(g.moved[0]), g.moved[2].Sub(g.moved[1]); long < 4*delay || usual < delay || usual > 3*delay {
		t.Fatalf("waited %v after the lingering move and %v after the other", long, usual)
	}
}
