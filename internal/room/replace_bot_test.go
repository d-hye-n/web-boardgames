package room

import (
	"encoding/json"
	"testing"
	"time"

	"webboardgames/internal/game"
	"webboardgames/internal/game/bwduel"
)

// botRoom is a full two-seat room: the host and a bot.
func botRoom(t *testing.T, mgr *Manager) (*Client, *fakeConn, string) {
	t.Helper()
	conn := &fakeConn{}
	host := mgr.NewClient(conn, "tok_h")
	mgr.HandleMessage(host, IncomingMessage{Type: "create_room", Nickname: "방장", GameID: "bwduel"})
	mgr.HandleMessage(host, IncomingMessage{Type: "add_bot"})
	snap, _ := conn.lastRoom()
	if len(snap.Players) != 2 || snap.MaxPlayers != 2 {
		t.Fatalf("players=%d max=%d", len(snap.Players), snap.MaxPlayers)
	}
	return host, conn, snap.Code
}

func join(mgr *Manager, token, code, name string) (*Client, *fakeConn) {
	conn := &fakeConn{}
	c := mgr.NewClient(conn, token)
	mgr.HandleMessage(c, IncomingMessage{Type: "join_room", Code: code, Nickname: name})
	return c, conn
}

func TestJoinFullLobbyTakesBotSeat(t *testing.T) {
	mgr := NewManager()
	defer mgr.Close()
	_, hostConn, code := botRoom(t, mgr)
	_, conn := join(mgr, "tok_a", code, "친구")
	snap, ok := conn.lastRoom()
	if !ok || snap.IsSpectator || len(snap.Players) != 2 || snap.Players[1].Name != "친구" || snap.Players[1].Seat != 1 {
		t.Fatalf("friend did not take the bot's seat: ok=%v %+v", ok, snap.Players)
	}
	// Two people now fill the room.
	if c, _ := join(mgr, "tok_b", code, "늦은이"); c.RoomCode != "" {
		t.Fatal("a room full of people let someone in")
	}
	if snap, _ = hostConn.lastRoom(); len(snap.Players) != 2 {
		t.Fatalf("players=%d", len(snap.Players))
	}
}

func TestWatcherReplacesBotAfterMatch(t *testing.T) {
	for _, next := range []string{"rematch", "return_lobby"} {
		t.Run(next, func(t *testing.T) {
			mgr := NewManager()
			defer mgr.Close()
			mgr.botDelay = time.Millisecond
			host, hostConn, code := botRoom(t, mgr)
			mgr.HandleMessage(host, IncomingMessage{Type: "start_game"})

			_, conn := join(mgr, "tok_a", code, "친구")
			snap, ok := conn.lastRoom()
			if !ok || !snap.IsSpectator || len(snap.Players) != 2 {
				t.Fatalf("friend should watch: ok=%v spectator=%v", ok, snap.IsSpectator)
			}
			// The one bot's seat is spoken for.
			if c, _ := join(mgr, "tok_b", code, "늦은이"); c.RoomCode != "" {
				t.Fatal("more watchers than seats to give")
			}

			deadline := time.Now().Add(5 * time.Second)
			for {
				snap, _ = hostConn.lastRoom()
				if snap.Status == "finished" {
					break
				}
				if time.Now().After(deadline) {
					t.Fatal("match did not finish")
				}
				g := snap.Game.(bwduel.Snapshot)
				if g.Actor == g.MySeat {
					b, _ := json.Marshal(map[string]int{"tile": g.Players[g.MySeat].Hand[0]})
					mgr.HandleMessage(host, IncomingMessage{Type: "game_action", Action: game.Action{Type: "play", Payload: b}})
				}
				time.Sleep(time.Millisecond)
			}

			mgr.HandleMessage(host, IncomingMessage{Type: next})
			snap, _ = conn.lastRoom()
			want := map[string]string{"rematch": "playing", "return_lobby": "lobby"}[next]
			if snap.Status != want || snap.IsSpectator || len(snap.Players) != 2 || len(snap.Spectators) != 0 {
				t.Fatalf("status=%s spectator=%v players=%d", snap.Status, snap.IsSpectator, len(snap.Players))
			}
			for i, p := range snap.Players {
				if p.IsBot || p.Seat != i {
					t.Fatalf("bad seat: %+v", p)
				}
			}
			if next == "rematch" {
				if g := snap.Game.(bwduel.Snapshot); g.MySeat < 0 {
					t.Fatal("friend has no hand in the new match")
				}
			}
		})
	}
}
