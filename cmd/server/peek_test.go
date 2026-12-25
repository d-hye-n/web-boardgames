package main

import (
	"net/http/httptest"
	"testing"

	"webboardgames/internal/room"
)

type heard struct{ types []any }

func (h *heard) SendJSON(v any) error {
	h.types = append(h.types, v.(map[string]any)["type"])
	return nil
}
func (h *heard) Close() error { return nil }

// Only the owner's key, over HTTPS, opens a room to peek into.
func TestPeekNeedsTheKey(t *testing.T) {
	mgr := room.NewManager()
	defer mgr.Close()
	c := mgr.NewClient(quiet{}, "")
	mgr.HandleMessage(c, room.IncomingMessage{Type: "create_room", Nickname: "A", GameID: "yacht"})
	code := mgr.ListRooms()[0].Code
	for _, x := range []struct {
		key, given, proto, kind string
		want                    any
	}{
		{"secret", "secret", "https", "peek_room", "room_state"},
		{"secret", "wrong", "https", "peek_room", "error"},
		{"secret", "", "https", "peek_room", "error"},
		{"", "", "https", "peek_room", "error"},
		{"secret", "secret", "http", "peek_room", "error"},
		{"secret", "secret", "https", "join_room", "welcome"}, // ignored
	} {
		out := &heard{}
		p := mgr.NewClient(out, "")
		r := httptest.NewRequest("GET", "/ws?peek", nil)
		r.Header.Set("X-Forwarded-Proto", x.proto)
		peekMessage(mgr, p, out, r, room.IncomingMessage{Type: x.kind, Code: code, Key: x.given}, x.key)
		if got := out.types[len(out.types)-1]; got != x.want {
			t.Errorf("%+v: got %v", x, got)
		}
		mgr.Disconnect(p)
	}
}
