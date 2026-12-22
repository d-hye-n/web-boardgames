package main

import (
	"crypto/subtle"
	"embed"
	"encoding/json"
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
	_ "webboardgames/internal/game/blinddice"
	_ "webboardgames/internal/game/bwduel"
	_ "webboardgames/internal/game/island"
	_ "webboardgames/internal/game/kamchatka"
	_ "webboardgames/internal/game/numcode"
	_ "webboardgames/internal/game/onenight"
	_ "webboardgames/internal/game/robots"
	_ "webboardgames/internal/game/splendor"
	_ "webboardgames/internal/game/tabula"
	_ "webboardgames/internal/game/vegas"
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

type wsConn struct {
	conn *websocket.Conn
}

func (w *wsConn) SendJSON(v any) error {
	_ = w.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
	return w.conn.WriteJSON(v)
}

func (w *wsConn) Close() error {
	return w.conn.Close()
}

// usageHandler shows the counts to whoever has the key, and only over HTTPS:
// Caddy says in X-Forwarded-Proto how the visitor came. Without a key set
// there is nothing to see.
func usageHandler(u *usage.Store, mgr *room.Manager, key string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		if key == "" {
			http.NotFound(w, r)
			return
		}
		if r.Header.Get("X-Forwarded-Proto") == "http" {
			http.Error(w, "https only", http.StatusForbidden)
			return
		}
		given := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		if subtle.ConstantTimeCompare([]byte(given), []byte(key)) != 1 {
			http.Error(w, "wrong key", http.StatusUnauthorized)
			return
		}
		names := map[string]string{}
		for _, def := range game.List() {
			names[def.ID] = def.Subtitle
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

	mux.HandleFunc("/api/usage", usageHandler(counts, mgr, os.Getenv("STATS_KEY")))

	mux.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer conn.Close()

		conn.SetReadLimit(16 * 1024)
		_ = conn.SetReadDeadline(time.Now().Add(90 * time.Second))
		conn.SetPongHandler(func(string) error {
			return conn.SetReadDeadline(time.Now().Add(90 * time.Second))
		})

		token := r.URL.Query().Get("token")
		client := mgr.NewClient(&wsConn{conn: conn}, token)
		defer mgr.Disconnect(client)
		client.Browser = r.URL.Query().Get("browser")
		counts.Connect(client.Browser)
		defer counts.Disconnect()

		done := make(chan struct{})
		defer close(done)
		go func() {
			ticker := time.NewTicker(30 * time.Second)
			defer ticker.Stop()
			for {
				select {
				case <-ticker.C:
					_ = conn.WriteControl(websocket.PingMessage, []byte{}, time.Now().Add(5*time.Second))
				case <-done:
					return
				}
			}
		}()

		for {
			_, raw, err := conn.ReadMessage()
			if err != nil {
				return
			}
			_ = conn.SetReadDeadline(time.Now().Add(90 * time.Second))

			var msg room.IncomingMessage
			if err := json.Unmarshal(raw, &msg); err != nil {
				_ = conn.WriteJSON(map[string]any{
					"type":    "error",
					"message": "잘못된 메시지 형식입니다",
				})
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
