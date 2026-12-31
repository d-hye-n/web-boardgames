package main

import (
	"crypto/subtle"
	"embed"
	"encoding/json"
	"errors"
	"flag"
	"io/fs"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/gorilla/websocket"

	"webboardgames/internal/game"
	_ "webboardgames/internal/game/blackjack"
	_ "webboardgames/internal/game/blinddice"
	_ "webboardgames/internal/game/bwduel"
	_ "webboardgames/internal/game/hitstay"
	_ "webboardgames/internal/game/island"
	_ "webboardgames/internal/game/kamchatka"
	_ "webboardgames/internal/game/london"
	_ "webboardgames/internal/game/mancala"
	_ "webboardgames/internal/game/numcode"
	_ "webboardgames/internal/game/onenight"
	_ "webboardgames/internal/game/robots"
	_ "webboardgames/internal/game/secrethitler"
	_ "webboardgames/internal/game/seti"
	_ "webboardgames/internal/game/splendor"
	_ "webboardgames/internal/game/tabula"
	_ "webboardgames/internal/game/vegas"
	_ "webboardgames/internal/game/wallgo"
	_ "webboardgames/internal/game/yacht"
	"webboardgames/internal/room"
	"webboardgames/internal/usage"
)

//go:embed all:web
var embeddedWeb embed.FS

// version is set at build time with -ldflags "-X main.version=<commit>".
var version = "dev"

var upgrader = websocket.Upgrader{
	ReadBufferSize:  4096,
	WriteBufferSize: 4096,
	CheckOrigin: func(r *http.Request) bool {
		origin := r.Header.Get("Origin")
		if origin == "" {
			return true
		}
		// Match host header for same-origin protection while working over IP/port.
		return strings.Contains(origin, r.Host) ||
			strings.HasPrefix(origin, "http://localhost") ||
			strings.HasPrefix(origin, "http://127.0.0.1")
	},
}

// ownerStatus is 200 for whoever has the key, and only over HTTPS: Caddy says
// in X-Forwarded-Proto how the visitor came. Without a key set nobody is the
// owner.
func ownerStatus(r *http.Request, given, key string) int {
	switch {
	case key == "":
		return http.StatusNotFound
	case r.Header.Get("X-Forwarded-Proto") == "http":
		return http.StatusForbidden
	case subtle.ConstantTimeCompare([]byte(given), []byte(key)) != 1:
		return http.StatusUnauthorized
	}
	return http.StatusOK
}

// peekMessage handles a message on a connection opened with ?peek, which can
// only watch rooms, and only with the owner's key.
func peekMessage(mgr *room.Manager, c *room.Client, out room.ClientConn, r *http.Request, msg room.IncomingMessage, key string) {
	if msg.Type != "peek_room" {
		return
	}
	err := errors.New("운영자만 볼 수 있습니다")
	if ownerStatus(r, msg.Key, key) == http.StatusOK {
		err = mgr.Peek(c, msg.Code, msg.PlayerID)
	}
	if err != nil {
		_ = out.SendJSON(map[string]any{"type": "error", "message": err.Error()})
	}
}

// usageHandler shows the counts and the open rooms to the owner.
func usageHandler(u *usage.Store, mgr *room.Manager, key string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		given := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		if code := ownerStatus(r, given, key); code != http.StatusOK {
			http.Error(w, http.StatusText(code), code)
			return
		}
		names := map[string]string{}
		for _, def := range game.List() {
			names[def.ID] = def.Subtitle
			for id, name := range def.Modes {
				names[id] = name
			}
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"usage": u.Report(), "rooms": mgr.ListRooms(), "names": names, "version": version,
		})
	}
}

func main() {
	defaultAddr := os.Getenv("ADDR")
	if defaultAddr == "" {
		defaultAddr = ":8080"
	}
	addr := flag.String("addr", defaultAddr, "HTTP listen address")
	webDir := flag.String("web-dir", os.Getenv("WEB_DIR"), "serve the web UI from this folder instead of the embedded copy, so UI files can be replaced without a restart")
	flag.Parse()

	counts := usage.Open(os.Getenv("USAGE_FILE"))
	mgr := room.NewManager()
	mgr.Count(counts)
	defer mgr.Close()

	mux := http.NewServeMux()

	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"ok": true, "version": version})
	})

	mux.HandleFunc("/api/games", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"games": game.List(),
		})
	})

	// Open rooms for the home-screen list (polled by the browser).
	mux.HandleFunc("/api/rooms", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"rooms": mgr.ListRooms(),
		})
	})

	ownerKey := os.Getenv("STATS_KEY")
	mux.HandleFunc("/api/usage", usageHandler(counts, mgr, ownerKey))

	places := newIPLimit()
	mux.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		ip := visitorIP(r)
		if !places.enter(ip) {
			http.Error(w, "too many connections", http.StatusTooManyRequests)
			return
		}
		defer places.leave(ip)
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		out := newWSConn(conn)
		defer out.Close()

		conn.SetReadLimit(16 * 1024)
		_ = conn.SetReadDeadline(time.Now().Add(90 * time.Second))
		conn.SetPongHandler(func(string) error {
			return conn.SetReadDeadline(time.Now().Add(90 * time.Second))
		})

		token := r.URL.Query().Get("token")
		client := mgr.NewClient(out, token)
		defer mgr.Disconnect(client)
		client.Browser = r.URL.Query().Get("browser")
		peeking := r.URL.Query().Has("peek") // the owner watching is no visitor
		if !peeking {
			counts.Connect(client.Browser)
			defer counts.Disconnect()
		}

		count := 0
		start := time.Now()
		for {
			_, raw, err := conn.ReadMessage()
			if err != nil {
				return
			}
			if time.Since(start) > time.Second {
				count = 0
				start = time.Now()
			}
			count++
			if count > 20 {
				continue
			}
			_ = conn.SetReadDeadline(time.Now().Add(90 * time.Second))

			var msg room.IncomingMessage
			if err := json.Unmarshal(raw, &msg); err != nil {
				_ = out.SendJSON(map[string]any{
					"type":    "error",
					"message": "잘못된 메시지 형식입니다",
				})
				continue
			}
			if peeking {
				peekMessage(mgr, client, out, r, msg, ownerKey)
				continue
			}
			began := time.Now()
			mgr.HandleMessage(client, msg)
			if msg.Type != "ping" {
				counts.Request(time.Since(began))
			}
		}
	})

	var webFS fs.FS
	if *webDir != "" {
		if st, err := os.Stat(*webDir); err != nil || !st.IsDir() {
			log.Fatalf("web dir %q is not a folder: %v", *webDir, err)
		}
		webFS = os.DirFS(*webDir)
		log.Printf("serving web UI from %s", *webDir)
	} else {
		sub, err := fs.Sub(embeddedWeb, "web")
		if err != nil {
			log.Fatalf("embed web fs: %v", err)
		}
		webFS = sub
	}
	mgr.Reactions(func(emoji string) bool { return hasReaction(webFS, emoji) })
	fileServer := http.FileServer(http.FS(webFS))
	// no-cache makes browsers revalidate on every load, so a replaced UI file shows up on the next refresh.
	mux.Handle("/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-cache")
		fileServer.ServeHTTP(w, r)
	}))

	srv := &http.Server{
		Addr:              *addr,
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
	}

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	go func() {
		log.Printf("🎲 Boardgame Hub listening on http://localhost%s (addr=%s)", formatLocalAddr(*addr), *addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()

	<-stop
	log.Println("shutting down...")
	_ = srv.Close()
	counts.Close()
}

func formatLocalAddr(addr string) string {
	if strings.HasPrefix(addr, ":") {
		return addr
	}
	return ""
}
