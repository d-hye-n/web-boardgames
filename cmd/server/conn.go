package main

import (
	"encoding/json"
	"errors"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

const (
	sendQueue    = 64 // messages a browser may fall behind before it is cut off
	writeTimeout = 10 * time.Second
	pingEvery    = 30 * time.Second
)

var (
	errConnClosed = errors.New("connection closed")
	errConnBehind = errors.New("connection too far behind")
)

// wsConn sends to one browser through its own queue. Rooms send while they are
// locked, so a stalled browser must never make the sender wait. One that falls
// too far behind is cut off; it reconnects and gets the current state.
type wsConn struct {
	conn  *websocket.Conn
	queue chan []byte
	done  chan struct{}
	once  sync.Once
}

func newWSConn(conn *websocket.Conn) *wsConn {
	w := &wsConn{conn: conn, queue: make(chan []byte, sendQueue), done: make(chan struct{})}
	go w.writeLoop()
	return w
}

// SendJSON queues v without waiting for the network. It encodes v right away:
// v may share data with the room, which changes once the caller unlocks it.
func (w *wsConn) SendJSON(v any) error {
	raw, err := json.Marshal(v)
	if err != nil {
		return err
	}
	select {
	case <-w.done:
		return errConnClosed
	default:
	}
	select {
	case w.queue <- raw:
		return nil
	default:
		_ = w.Close()
		return errConnBehind
	}
}

// Close also ends the read loop of the connection.
func (w *wsConn) Close() error {
	var err error
	w.once.Do(func() {
		close(w.done)
		err = w.conn.Close()
	})
	return err
}

// writeLoop is the only writer of the connection.
func (w *wsConn) writeLoop() {
	defer w.Close()
	ping := time.NewTicker(pingEvery)
	defer ping.Stop()
	for {
		kind, raw := websocket.TextMessage, []byte(nil)
		select {
		case <-w.done:
			return
		case raw = <-w.queue:
		case <-ping.C:
			kind = websocket.PingMessage
		}
		_ = w.conn.SetWriteDeadline(time.Now().Add(writeTimeout))
		if err := w.conn.WriteMessage(kind, raw); err != nil {
			return
		}
	}
}
