package room_test

import (
	"encoding/json"
	"sync"
	"testing"

	_ "webboardgames/internal/game/tabula"
	"webboardgames/internal/room"
)

type memConn struct {
	mu   sync.Mutex
	msgs []map[string]any
}

func (c *memConn) SendJSON(v any) error {
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		return err
	}
	c.mu.Lock()
	c.msgs = append(c.msgs, m)
	c.mu.Unlock()
	return nil
}

func (c *memConn) Close() error { return nil }

func (c *memConn) lastRoom(t *testing.T) map[string]any {
	t.Helper()
	c.mu.Lock()
	defer c.mu.Unlock()
	for i := len(c.msgs) - 1; i >= 0; i-- {
		if c.msgs[i]["type"] == "room_state" {
			return c.msgs[i]["room"].(map[string]any)
		}
	}
	t.Fatal("no room_state message received")
	return nil
}

func (c *memConn) count(idx int, typ string) int {
	c.mu.Lock()
	defer c.mu.Unlock()
	n := 0
	for _, m := range c.msgs[idx:] {
		if m["type"] == typ {
			n++
		}
	}
	return n
}

func (c *memConn) len() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.msgs)
}

func TestTabulaRoomChatIsolationAndSpectatorPrivacy(t *testing.T) {
	m := room.NewManager()
	defer m.Close()

	conns := make([]*memConn, 6)
	clients := make([]*room.Client, 6)
	for i := 0; i < 6; i++ {
		conns[i] = &memConn{}
		clients[i] = m.NewClient(conns[i], "")
	}

	opts, _ := json.Marshal(map[string]any{
		"wolfCount": 1,
		"roles":     map[string]bool{"seer": true, "medium": true},
	})
	m.HandleMessage(clients[0], room.IncomingMessage{
		Type:        "create_room",
		Nickname:    "호스트",
		GameID:      "tabula",
		GameOptions: opts,
	})
	code := conns[0].lastRoom(t)["code"].(string)
	for i := 1; i < 5; i++ {
		m.HandleMessage(clients[i], room.IncomingMessage{
			Type:     "join_room",
			Code:     code,
			Nickname: "유저" + string(rune('1'+i)),
		})
		m.HandleMessage(clients[i], room.IncomingMessage{Type: "toggle_ready"})
	}
	m.HandleMessage(clients[0], room.IncomingMessage{Type: "start_game"})

	// Late arrival becomes spectator.
	m.HandleMessage(clients[5], room.IncomingMessage{
		Type:     "join_room",
		Code:     code,
		Nickname: "관전자",
	})
	specRoom := conns[5].lastRoom(t)
	if specRoom["isSpectator"] != true {
		t.Fatal("expected late joiner to be spectator")
	}

	wolfIdx, nonWolfIdx := -1, -1
	for i := 0; i < 5; i++ {
		gm := conns[i].lastRoom(t)["game"].(map[string]any)
		mr := gm["myRole"].(map[string]any)
		if mr["team"] == "wolf" && mr["id"] != "minion" {
			wolfIdx = i
		} else if nonWolfIdx < 0 {
			nonWolfIdx = i
		}
	}
	if wolfIdx < 0 || nonWolfIdx < 0 {
		t.Fatalf("expected wolf and non-wolf players, got wolf=%d nonWolf=%d", wolfIdx, nonWolfIdx)
	}

	// Wolf sends secret night chat -> neither spectator nor non-wolf sees it.
	beforeSpec := conns[5].len()
	beforeVillager := conns[nonWolfIdx].len()
	beforeWolf := conns[wolfIdx].len()
	m.HandleMessage(clients[wolfIdx], room.IncomingMessage{
		Type:    "chat",
		Text:    "비밀 늑대 작전",
		Channel: "wolf",
	})
	if conns[wolfIdx].count(beforeWolf, "chat") != 1 {
		t.Fatal("wolf should receive own wolf chat")
	}
	if conns[5].count(beforeSpec, "chat") != 0 {
		t.Fatal("spectator must NOT receive wolf chat")
	}
	if conns[nonWolfIdx].count(beforeVillager, "chat") != 0 {
		t.Fatal("non-wolf must NOT receive wolf chat")
	}

	// Non-wolf cannot chat or react at night.
	beforeErr := conns[nonWolfIdx].len()
	m.HandleMessage(clients[nonWolfIdx], room.IncomingMessage{Type: "chat", Text: "밤 채팅"})
	if conns[nonWolfIdx].count(beforeErr, "error") != 1 {
		t.Fatal("expected error for villager night chat")
	}
	beforeReact := conns[nonWolfIdx].len()
	m.HandleMessage(clients[nonWolfIdx], room.IncomingMessage{Type: "reaction", Emoji: "😱"})
	if conns[nonWolfIdx].count(beforeReact, "error") != 1 {
		t.Fatal("expected error for night reaction")
	}

	// Spectator sends ghost chat -> living wolf must NOT receive it.
	beforeWolf = conns[wolfIdx].len()
	beforeSpec = conns[5].len()
	m.HandleMessage(clients[5], room.IncomingMessage{Type: "chat", Text: "관전 유령 채팅"})
	if conns[5].count(beforeSpec, "chat") != 1 {
		t.Fatal("spectator should receive own ghost chat")
	}
	if conns[wolfIdx].count(beforeWolf, "chat") != 0 {
		t.Fatal("living wolf must NOT receive ghost chat")
	}
}
