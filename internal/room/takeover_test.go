package room

import (
	"encoding/json"
	"errors"
	"testing"
	"time"

	"webboardgames/internal/game"
)

// A copied tab has the same token: only the newest connection plays.
func TestOnlyTheNewestTabPlays(t *testing.T) {
	mgr := NewManager()
	defer mgr.Close()
	mgr.shuffle = joinOrder
	conn := &fakeConn{}
	old := mgr.NewClient(conn, "tok_host")
	mgr.HandleMessage(old, IncomingMessage{Type: "create_room", Nickname: "방장", GameID: "yacht"})
	snap, _ := conn.lastRoom()
	join(mgr, "tok_guest", snap.Code, "친구")
	r := mgr.getRoom(snap.Code)
	for _, mem := range r.members {
		mem.Ready = true
	}
	mgr.HandleMessage(old, IncomingMessage{Type: "start_game"})
	now, nowConn := join(mgr, "tok_host", snap.Code, "방장")
	if !hasMsg(conn, "left_room") || hasMsg(nowConn, "left_room") {
		t.Fatal("the first tab was not sent home")
	}
	rolled := func() bool {
		raw, _ := json.Marshal(r.engine.Snapshot(now.ID, false))
		var v struct {
			HasRolled bool `json:"hasRolled"`
		}
		_ = json.Unmarshal(raw, &v)
		return v.HasRolled
	}
	roll := IncomingMessage{Type: "game_action", Action: game.Action{Type: "roll"}}
	mgr.HandleMessage(old, roll)
	if rolled() {
		t.Fatal("the first tab still plays")
	}
	mgr.HandleMessage(old, IncomingMessage{Type: "leave_room"})
	if snap, _ = nowConn.lastRoom(); !snap.Players[0].Connected {
		t.Fatal("the first tab took the new one offline")
	}
	mgr.HandleMessage(now, roll)
	if !rolled() {
		t.Fatal("the new tab cannot play")
	}
}

func TestFailedRematchLeavesTheRoomAlone(t *testing.T) {
	mgr := NewManager()
	defer mgr.Close()
	host, hostConn, code := botRoom(t, mgr)
	mgr.HandleMessage(host, IncomingMessage{Type: "start_game"})
	_, conn := join(mgr, "tok_a", code, "친구")
	r := mgr.getRoom(code)
	r.mu.Lock()
	r.status = "finished"
	factory, chat, seats := r.gameDef.Factory, len(r.chat), r.seatNames
	r.gameDef.Factory = func([]game.PlayerInfo, game.Config) (game.Game, error) { return nil, errors.New("no") }
	r.mu.Unlock()

	mgr.HandleMessage(host, IncomingMessage{Type: "rematch"})
	r.mu.Lock()
	if r.status != "finished" || len(r.members) != 3 || !r.members[1].IsBot || !r.members[2].Spectator || len(r.chat) != chat || len(r.seatNames) != len(seats) {
		t.Errorf("status %s, %d members, %d chat lines, want %d", r.status, len(r.members), len(r.chat), chat)
	}
	r.gameDef.Factory = factory
	r.mu.Unlock()
	if !hasMsg(hostConn, "error") {
		t.Error("the host was not told")
	}
	mgr.HandleMessage(host, IncomingMessage{Type: "rematch"})
	if snap, _ := conn.lastRoom(); snap.Status != "playing" || snap.IsSpectator {
		t.Fatalf("no rematch after all: %s", snap.Status)
	}
}

// dueGame has something due by its own clock when the turn timer runs out.
type dueGame struct {
	badBotGame
	wait         time.Duration
	due          time.Time
	woke, forced int
}

func (g *dueGame) CurrentTurnPlayerID() string { return g.ids[0] }
func (g *dueGame) WakeAfter() time.Duration {
	if g.woke > 0 {
		return 0
	}
	return g.wait
}
func (g *dueGame) Wake() (game.ActionResult, bool) {
	if g.woke > 0 || time.Now().Before(g.due) {
		return game.ActionResult{}, false
	}
	g.woke++
	return game.ActionResult{}, true
}
func (g *dueGame) ApplyAction(string, game.Action) (game.ActionResult, error) {
	g.forced++
	return game.ActionResult{}, nil
}

// The two clocks run out together: whichever is first, the turn itself is not
// played for the person.
func TestTurnTimerLetsTheEnginesClockGoFirst(t *testing.T) {
	for what, wait := range map[string]time.Duration{"turn timer first": time.Hour, "engine first": time.Second} {
		t.Run(what, func(t *testing.T) {
			t.Parallel()
			mgr := NewManager()
			defer mgr.Close()
			_, _, code := botRoom(t, mgr)
			r := mgr.getRoom(code)
			g := &dueGame{wait: wait, due: time.Now().Add(900 * time.Millisecond)}
			r.mu.Lock()
			for _, mem := range r.members {
				g.ids = append(g.ids, mem.ID)
			}
			r.engine, r.status, r.turnTimer = g, "playing", 1
			r.scheduleTurnAutomationLocked(0)
			r.mu.Unlock()
			time.Sleep(1500 * time.Millisecond)
			r.mu.Lock()
			defer r.mu.Unlock()
			if g.woke != 1 || g.forced != 0 {
				t.Fatalf("woke %d times, %d turns played by the clock", g.woke, g.forced)
			}
			r.status = "finished"
			r.stopTimerLocked()
		})
	}
}
