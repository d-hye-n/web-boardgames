package room

import (
	"errors"
	"testing"
	"time"

	"webboardgames/internal/game"
)

// badBotGame has a bot whose own move is always refused; only the timeout
// move is legal and ends the match.
type badBotGame struct {
	ids  []string
	done bool
}

func (g *badBotGame) ID() string                  { return "bad-bot" }
func (g *badBotGame) Snapshot(string, bool) any   { return nil }
func (g *badBotGame) IsFinished() bool            { return g.done }
func (g *badBotGame) Standings() []game.Standing  { return nil }
func (g *badBotGame) CurrentTurnPlayerID() string { return g.ids[1] }
func (g *badBotGame) BotAction(string) (game.Action, bool) {
	return game.Action{Type: "illegal"}, true
}
func (g *badBotGame) TimeoutAction(string) (game.Action, bool) {
	return game.Action{Type: "pass"}, true
}
func (g *badBotGame) ApplyAction(_ string, a game.Action) (game.ActionResult, error) {
	if a.Type != "pass" {
		return game.ActionResult{}, errors.New("illegal")
	}
	g.done = true
	return game.ActionResult{Finished: true}, nil
}

func TestRejectedBotMoveDoesNotFreezeTheMatch(t *testing.T) {
	game.Register(game.Definition{ID: "bad-bot", MinPlayers: 2, MaxPlayers: 2, SupportsBot: true,
		Factory: func(ps []game.PlayerInfo, _ game.Config) (game.Game, error) {
			g := &badBotGame{}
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
	mgr.HandleMessage(c, IncomingMessage{Type: "create_room", Nickname: "민수", GameID: "bad-bot"})
	mgr.HandleMessage(c, IncomingMessage{Type: "add_bot"})
	mgr.HandleMessage(c, IncomingMessage{Type: "start_game"})
	for end := time.Now().Add(3 * time.Second); time.Now().Before(end); time.Sleep(5 * time.Millisecond) {
		if s, _ := conn.lastRoom(); s.Status == "finished" {
			return
		}
	}
	s, _ := conn.lastRoom()
	t.Fatalf("match froze on the refused bot move (status %q)", s.Status)
}
