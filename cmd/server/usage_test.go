package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"webboardgames/internal/room"
	"webboardgames/internal/usage"
)

type quiet struct{}

func (quiet) SendJSON(any) error { return nil }
func (quiet) Close() error       { return nil }

// The counts are for the owner only, and a match in a room reaches them.
func TestUsage(t *testing.T) {
	counts := usage.Open("")
	defer counts.Close()
	mgr := room.NewManager()
	mgr.Count(counts)
	defer mgr.Close()

	c := mgr.NewClient(quiet{}, "")
	c.Browser = "browser-one"
	counts.Connect(c.Browser)
	mgr.HandleMessage(c, room.IncomingMessage{Type: "create_room", Nickname: "A", GameID: "kamchatka"})
	mgr.HandleMessage(c, room.IncomingMessage{Type: "start_game"})

	get := func(key, asked, proto string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("GET", "/api/usage", nil)
		if asked != "" {
			r.Header.Set("Authorization", "Bearer "+asked)
		}
		r.Header.Set("X-Forwarded-Proto", proto)
		w := httptest.NewRecorder()
		usageHandler(counts, mgr, key)(w, r)
		return w
	}
	for _, x := range []struct {
		key, asked, proto string
		code              int
	}{
		{"secret", "", "https", http.StatusUnauthorized}, {"secret", "secreT", "https", http.StatusUnauthorized},
		{"", "", "https", http.StatusNotFound}, {"secret", "secret", "http", http.StatusForbidden},
		{"secret", "secret", "https", http.StatusOK},
	} {
		if w := get(x.key, x.asked, x.proto); w.Code != x.code {
			t.Errorf("%+v: %d", x, w.Code)
		}
	}
	var out struct{ Usage usage.Report }
	if err := json.Unmarshal(get("secret", "secret", "https").Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	u := out.Usage
	if u.Visitors != 1 || u.Players != 1 || u.Days[0].Games["kamchatka"] == nil || u.Days[0].Games["kamchatka"].Started != 1 {
		t.Errorf("%+v", u)
	}
}
