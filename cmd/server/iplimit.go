package main

import (
	"net"
	"net/http"
	"strings"
	"sync"
)

// maxPerIP is generous: a family or a phone network may share one address.
const maxPerIP = 30

// ipLimit counts the open connections of each address.
type ipLimit struct {
	mu   sync.Mutex
	open map[string]int
}

func newIPLimit() *ipLimit { return &ipLimit{open: map[string]int{}} }

// enter takes a place for ip, or reports false when it has none left. Every
// successful enter needs one leave.
func (l *ipLimit) enter(ip string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.open[ip] >= maxPerIP {
		return false
	}
	l.open[ip]++
	return true
}

func (l *ipLimit) leave(ip string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.open[ip]--; l.open[ip] <= 0 {
		delete(l.open, ip)
	}
}

// visitorIP is the address a request came from. Behind Caddy, which runs on the
// same machine, that is the last address in X-Forwarded-For. From anywhere else
// the header is the visitor's own claim and is ignored.
func visitorIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	if ip := net.ParseIP(host); ip == nil || !ip.IsLoopback() {
		return host
	}
	via := strings.Split(strings.Join(r.Header.Values("X-Forwarded-For"), ","), ",")
	if last := strings.TrimSpace(via[len(via)-1]); last != "" {
		return last
	}
	return host
}
