package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

// dial returns both ends of a fresh connection.
func dial(t *testing.T) (*wsConn, *websocket.Conn) {
	t.Helper()
	got := make(chan *wsConn, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			t.Error(err)
			return
		}
		got <- newWSConn(conn)
	}))
	t.Cleanup(srv.Close)
	browser, _, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(srv.URL, "http"), nil)
	if err != nil {
		t.Fatal(err)
	}
	server := <-got
	t.Cleanup(func() { server.Close(); browser.Close() })
	return server, browser
}

func TestSendKeepsOrder(t *testing.T) {
	server, browser := dial(t)
	for i := range sendQueue / 2 {
		if err := server.SendJSON(i); err != nil {
			t.Fatal(err)
		}
	}
	for want := range sendQueue / 2 {
		var n int
		if err := browser.ReadJSON(&n); err != nil || n != want {
			t.Fatalf("got %d, %v; want %d", n, err, want)
		}
	}
}

// A browser that stops reading must not hold up the sender, and is cut off.
func TestStalledBrowserIsCutOff(t *testing.T) {
	server, _ := dial(t) // never read from
	big := strings.Repeat("x", 1<<20)
	var slowest time.Duration
	var err error
	for i := 0; i < 1000 && err == nil; i++ {
		began := time.Now()
		err = server.SendJSON(big)
		slowest = max(slowest, time.Since(began))
	}
	if err != errConnBehind {
		t.Fatalf("err = %v, want %v", err, errConnBehind)
	}
	if slowest > writeTimeout/10 {
		t.Fatalf("a send took %v", slowest)
	}
	if err := server.SendJSON("late"); err != errConnClosed {
		t.Fatalf("after the cut: err = %v, want %v", err, errConnClosed)
	}
}

func TestSendFromManyGoroutines(t *testing.T) {
	server, browser := dial(t)
	const senders, each = 8, sendQueue / 8
	var wg sync.WaitGroup
	for range senders {
		wg.Go(func() {
			for range each {
				if err := server.SendJSON("hi"); err != nil {
					t.Error(err)
				}
			}
		})
	}
	for range senders * each {
		var s string
		if err := browser.ReadJSON(&s); err != nil || s != "hi" {
			t.Fatalf("got %q, %v", s, err)
		}
	}
	wg.Wait()
}
