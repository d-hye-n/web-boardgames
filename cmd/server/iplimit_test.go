package main

import (
	"net/http/httptest"
	"testing"
)

func TestIPLimit(t *testing.T) {
	l := newIPLimit()
	for i := range maxPerIP {
		if !l.enter("a") {
			t.Fatalf("connection %d refused", i+1)
		}
	}
	if l.enter("a") {
		t.Fatal("one connection too many was let in")
	}
	if !l.enter("b") {
		t.Fatal("another address was refused")
	}
	l.leave("a")
	if !l.enter("a") {
		t.Fatal("a freed place was not given again")
	}
	for range maxPerIP {
		l.leave("a")
	}
	l.leave("b")
	if len(l.open) != 0 {
		t.Fatalf("addresses left behind: %v", l.open)
	}
}

func TestVisitorIP(t *testing.T) {
	for _, c := range []struct{ remote, header, want string }{
		{"127.0.0.1:5000", "203.0.113.7", "203.0.113.7"},
		{"[::1]:5000", "203.0.113.7", "203.0.113.7"},
		{"127.0.0.1:5000", "198.51.100.1, 203.0.113.7", "203.0.113.7"},
		{"127.0.0.1:5000", "", "127.0.0.1"},
		{"203.0.113.7:5000", "198.51.100.1", "203.0.113.7"}, // not through Caddy: a made-up header
	} {
		r := httptest.NewRequest("GET", "/ws", nil)
		r.RemoteAddr = c.remote
		if c.header != "" {
			r.Header.Set("X-Forwarded-For", c.header)
		}
		if got := visitorIP(r); got != c.want {
			t.Errorf("from %s with %q: %q, want %q", c.remote, c.header, got, c.want)
		}
	}
}
