package room

import (
	"sync"
	"testing"
	"time"

	"webboardgames/internal/game"
	"webboardgames/internal/game/blinddice"
	_ "webboardgames/internal/game/yacht"
)

type fakeConn struct {
	mu   sync.Mutex
	msgs []map[string]any
}

func (f *fakeConn) SendJSON(v any) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if m, ok := v.(map[string]any); ok {
		f.msgs = append(f.msgs, m)
	}
	return nil
}

func (f *fakeConn) Close() error { return nil }

func (f *fakeConn) lastRoom() (RoomSnapshot, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for i := len(f.msgs) - 1; i >= 0; i-- {
		if f.msgs[i]["type"] == "room_state" {
			if r, ok := f.msgs[i]["room"].(RoomSnapshot); ok {
				return r, true
			}
		}
	}
	return RoomSnapshot{}, false
}

func TestRoomFlowCreateJoinStartReconnect(t *testing.T) {
	mgr := NewManager()
	defer mgr.Close()
	mgr.botDelay = 5 * time.Millisecond

	c1Conn := &fakeConn{}
	c1 := mgr.NewClient(c1Conn, "tok1")
	maxP := 2
	showTips := true
	mgr.HandleMessage(c1, IncomingMessage{
		Type:       "create_room",
		Nickname:   "민수",
		GameID:     "yacht",
		MaxPlayers: &maxP,
		ShowTips:   &showTips,
	})

	snap1, ok := c1Conn.lastRoom()
	if !ok {
		t.Fatal("expected room_state for host")
	}
	code := snap1.Code
	if len(code) != 4 {
		t.Fatalf("code = %q, want 4 chars", code)
	}

	c2Conn := &fakeConn{}
	c2 := mgr.NewClient(c2Conn, "tok2")
	mgr.HandleMessage(c2, IncomingMessage{
		Type:     "join_room",
		Code:     code,
		Nickname: "지영",
	})

	// 3rd person is turned away when maxPlayers=2 (no free seat to wait for).
	c3Conn := &fakeConn{}
	c3 := mgr.NewClient(c3Conn, "tok3")
	mgr.HandleMessage(c3, IncomingMessage{
		Type:     "join_room",
		Code:     code,
		Nickname: "구경꾼",
	})
	if _, joined := c3Conn.lastRoom(); joined || c3.RoomCode != "" {
		t.Fatal("expected a full room to refuse the 3rd client")
	}
	if last := c3Conn.msgs[len(c3Conn.msgs)-1]; last["type"] != "error" {
		t.Fatalf("expected an error message for the refused join, got %v", last)
	}

	// Ready and start.
	mgr.HandleMessage(c2, IncomingMessage{Type: "toggle_ready"})
	mgr.HandleMessage(c1, IncomingMessage{Type: "start_game"})

	snap1, _ = c1Conn.lastRoom()
	if snap1.Status != "playing" {
		t.Fatalf("status = %s, want playing", snap1.Status)
	}

	// Host rolls dice.
	mgr.HandleMessage(c1, IncomingMessage{
		Type:   "game_action",
		Action: game.Action{Type: "roll"},
	})

	// Disconnect and reconnect with same token.
	mgr.Disconnect(c2)
	c2ReConn := &fakeConn{}
	c2Re := mgr.NewClient(c2ReConn, "tok2")
	mgr.HandleMessage(c2Re, IncomingMessage{
		Type:     "join_room",
		Code:     code,
		Nickname: "지영",
	})
	snap2Re, ok := c2ReConn.lastRoom()
	if !ok || snap2Re.Status != "playing" || snap2Re.IsSpectator {
		t.Fatalf("reconnect failed: %+v", snap2Re)
	}
}

func TestAddBotAndAutoStart(t *testing.T) {
	mgr := NewManager()
	defer mgr.Close()
	mgr.botDelay = 5 * time.Millisecond

	c1Conn := &fakeConn{}
	c1 := mgr.NewClient(c1Conn, "tok_host")
	mgr.HandleMessage(c1, IncomingMessage{
		Type:     "create_room",
		Nickname: "호스트",
		GameID:   "yacht",
	})
	mgr.HandleMessage(c1, IncomingMessage{Type: "add_bot"})
	classic := "classic"
	mgr.HandleMessage(c1, IncomingMessage{Type: "update_settings", Ruleset: &classic})
	mgr.HandleMessage(c1, IncomingMessage{Type: "start_game"})

	snap, ok := c1Conn.lastRoom()
	if !ok || snap.Status != "playing" || len(snap.Players) != 2 || snap.Ruleset != "classic" {
		t.Fatalf("unexpected room snapshot: ok=%v status=%s players=%d ruleset=%s", ok, snap.Status, len(snap.Players), snap.Ruleset)
	}
}

func blindSnap(t *testing.T, c *fakeConn) blinddice.Snapshot {
	t.Helper()
	snap, ok := c.lastRoom()
	if !ok || snap.Game == nil {
		t.Fatalf("no game snapshot")
	}
	g, ok := snap.Game.(blinddice.Snapshot)
	if !ok {
		t.Fatalf("unexpected game snapshot type %T", snap.Game)
	}
	return g
}

func waitBlind(t *testing.T, c *fakeConn, cond func(blinddice.Snapshot) bool) blinddice.Snapshot {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if g := blindSnap(t, c); cond(g) {
			return g
		}
		time.Sleep(5 * time.Millisecond)
	}
	g := blindSnap(t, c)
	t.Fatalf("condition not reached; phase=%s active=%v", g.Phase, g.Active)
	return g
}

// The bot must answer in the simultaneous pick phase while the human is main,
// and act as main on its own half-turn.
func TestBlindDiceSimultaneousPickWithBot(t *testing.T) {
	mgr := NewManager()
	defer mgr.Close()
	mgr.shuffle = joinOrder
	mgr.botDelay = 5 * time.Millisecond

	conn := &fakeConn{}
	c := mgr.NewClient(conn, "tok_blind")
	mgr.HandleMessage(c, IncomingMessage{Type: "create_room", Nickname: "나", GameID: "blinddice"})
	mgr.HandleMessage(c, IncomingMessage{Type: "add_bot"})
	mgr.HandleMessage(c, IncomingMessage{Type: "start_game"})

	g := blindSnap(t, conn)
	if g.Phase != blinddice.PhaseFix || !g.IsMain || !g.IsMyTurn {
		t.Fatalf("human should start as main in fix phase: %+v", g)
	}
	mgr.HandleMessage(c, IncomingMessage{Type: "game_action", Action: game.Action{Type: "fix", Payload: []byte(`{"indices":[0]}`)}})
	// Bot (opponent) picks on its own; human still owes picks.
	g = waitBlind(t, conn, func(s blinddice.Snapshot) bool { return s.Phase == blinddice.PhasePick && len(s.Active) == 1 })
	if g.Active[0] != c.ID {
		t.Fatalf("only the human should still owe picks, active=%v", g.Active)
	}
	mgr.HandleMessage(c, IncomingMessage{Type: "game_action", Action: game.Action{Type: "pick", Payload: []byte(`{"faces":[6,6]}`)}})
	g = waitBlind(t, conn, func(s blinddice.Snapshot) bool { return s.Phase == blinddice.PhaseScore })
	mgr.HandleMessage(c, IncomingMessage{Type: "game_action", Action: game.Action{Type: "score", Payload: []byte(`{"category":"` + string(g.Legal[0]) + `"}`)}})

	// Bot's half-turn: it fixes and picks; then waits for the human's opponent picks.
	g = waitBlind(t, conn, func(s blinddice.Snapshot) bool {
		return !s.IsMain && s.Phase == blinddice.PhasePick && s.IsMyTurn && s.MyNeed > 0
	})
	faces := `[1]`
	if g.MyNeed == 2 {
		faces = `[1,1]`
	}
	mgr.HandleMessage(c, IncomingMessage{Type: "game_action", Action: game.Action{Type: "pick", Payload: []byte(`{"faces":` + faces + `}`)}})
	// Bot scores and the turn returns to the human (round 2).
	waitBlind(t, conn, func(s blinddice.Snapshot) bool { return s.IsMain && s.Round == 2 && s.Phase == blinddice.PhaseFix })
}

// A bot that is main must still wait botDelay between its pick (reveal) and its
// score, even if the human submitted their pick in between. Stale bot steps
// scheduled before the human acted used to fire early.
func TestBlindDiceBotKeepsDelayAfterHumanPick(t *testing.T) {
	mgr := NewManager()
	defer mgr.Close()
	const delay = 250 * time.Millisecond
	mgr.shuffle = joinOrder
	mgr.botDelay = 5 * time.Millisecond

	conn := &fakeConn{}
	c := mgr.NewClient(conn, "tok_blind_delay")
	mgr.HandleMessage(c, IncomingMessage{Type: "create_room", Nickname: "나", GameID: "blinddice"})
	mgr.HandleMessage(c, IncomingMessage{Type: "add_bot"})
	mgr.HandleMessage(c, IncomingMessage{Type: "start_game"})

	// Human's half-turn, played fast.
	mgr.HandleMessage(c, IncomingMessage{Type: "game_action", Action: game.Action{Type: "fix", Payload: []byte(`{"indices":[0]}`)}})
	waitBlind(t, conn, func(s blinddice.Snapshot) bool { return s.Phase == blinddice.PhasePick && len(s.Active) == 1 })
	mgr.HandleMessage(c, IncomingMessage{Type: "game_action", Action: game.Action{Type: "pick", Payload: []byte(`{"faces":[6,6]}`)}})
	g := waitBlind(t, conn, func(s blinddice.Snapshot) bool { return s.Phase == blinddice.PhaseScore })

	// From here on the bot plays at a human-visible pace.
	mgr.mu.Lock()
	for _, r := range mgr.rooms {
		r.mu.Lock()
		r.botDelay = delay
		r.mu.Unlock()
	}
	mgr.mu.Unlock()
	mgr.HandleMessage(c, IncomingMessage{Type: "game_action", Action: game.Action{Type: "score", Payload: []byte(`{"category":"` + string(g.Legal[0]) + `"}`)}})

	// Bot fixes; pick phase opens with both owing. Human answers quickly.
	g = waitBlind(t, conn, func(s blinddice.Snapshot) bool { return !s.IsMain && s.Phase == blinddice.PhasePick && s.IsMyTurn })
	time.Sleep(40 * time.Millisecond)
	faces := `[1]`
	if g.MyNeed == 2 {
		faces = `[1,1]`
	}
	mgr.HandleMessage(c, IncomingMessage{Type: "game_action", Action: game.Action{Type: "pick", Payload: []byte(`{"faces":` + faces + `}`)}})

	waitBlind(t, conn, func(s blinddice.Snapshot) bool { return !s.IsMain && s.Phase == blinddice.PhaseScore })
	revealAt := time.Now()
	deadline := revealAt.Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if s := blindSnap(t, conn); s.Phase != blinddice.PhaseScore {
			if gap := time.Since(revealAt); gap < delay-60*time.Millisecond {
				t.Fatalf("bot scored %v after reveal, want about %v", gap, delay)
			}
			return
		}
		time.Sleep(2 * time.Millisecond)
	}
	t.Fatalf("bot never scored")
}

// When one player submits a simultaneous pick, the other's turn timer must not
// restart from full.
func TestBlindDiceTimerNotResetByOpponentPick(t *testing.T) {
	mgr := NewManager()
	defer mgr.Close()
	mgr.shuffle = joinOrder
	mgr.botDelay = 150 * time.Millisecond

	conn := &fakeConn{}
	c := mgr.NewClient(conn, "tok_blind_timer")
	timer := 30
	mgr.HandleMessage(c, IncomingMessage{Type: "create_room", Nickname: "나", GameID: "blinddice", TurnTimer: &timer})
	mgr.HandleMessage(c, IncomingMessage{Type: "add_bot"})
	mgr.HandleMessage(c, IncomingMessage{Type: "start_game"})
	mgr.HandleMessage(c, IncomingMessage{Type: "game_action", Action: game.Action{Type: "fix", Payload: []byte(`{"indices":[0]}`)}})

	snap, _ := conn.lastRoom()
	before := snap.TurnDeadline
	if before == 0 {
		t.Fatalf("expected a turn deadline in pick phase")
	}
	waitBlind(t, conn, func(s blinddice.Snapshot) bool { return s.Phase == blinddice.PhasePick && len(s.Active) == 1 })
	snap, _ = conn.lastRoom()
	if snap.TurnDeadline != before {
		t.Fatalf("deadline moved from %d to %d after the bot's pick", before, snap.TurnDeadline)
	}
}

func TestJoinWithTakenNicknameGetsNumberSuffix(t *testing.T) {
	mgr := NewManager()
	defer mgr.Close()
	maxP := 4
	hostConn := &fakeConn{}
	host := mgr.NewClient(hostConn, "tok-a")
	mgr.HandleMessage(host, IncomingMessage{Type: "create_room", Nickname: "플레이어", GameID: "yacht", MaxPlayers: &maxP})
	snap, _ := hostConn.lastRoom()
	for _, tok := range []string{"tok-b", "tok-c"} {
		cc := &fakeConn{}
		c := mgr.NewClient(cc, tok)
		mgr.HandleMessage(c, IncomingMessage{Type: "join_room", Code: snap.Code, Nickname: "플레이어"})
	}
	snap, _ = hostConn.lastRoom()
	var names []string
	for _, p := range snap.Players {
		names = append(names, p.Name)
	}
	want := []string{"플레이어", "플레이어 2", "플레이어 3"}
	if len(names) != 3 || names[0] != want[0] || names[1] != want[1] || names[2] != want[2] {
		t.Fatalf("names = %v, want %v", names, want)
	}
	// Re-joining with your own name must not rename you.
	mgr.HandleMessage(host, IncomingMessage{Type: "join_room", Code: snap.Code, Nickname: "플레이어"})
	snap, _ = hostConn.lastRoom()
	if snap.Players[0].Name != "플레이어" {
		t.Fatalf("host renamed on reconnect: %q", snap.Players[0].Name)
	}
}
