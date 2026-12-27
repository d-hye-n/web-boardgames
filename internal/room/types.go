package room

import (
	"encoding/json"
	"sync"
	"time"

	"webboardgames/internal/game"
)

const (
	roomCodeAlphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	maxChatHistory   = 120
	maxNicknameRunes = 16
	maxChatRunes     = 200
)

// ClientConn abstracts a connected WebSocket client so room logic stays testable.
type ClientConn interface {
	SendJSON(v any) error
	Close() error
}

// Client represents a connected session. Only its own connection may use
// Token, Nickname and RoomCode: they have no lock. After a kick RoomCode still
// names the old room, so membership is what counts.
type Client struct {
	ID       string
	Token    string
	Nickname string
	RoomCode string
	Browser  string // made up by the browser, the same in all its tabs; for counting only
	Conn     ClientConn
	peeking  *Room // see Peek
	mu       sync.Mutex
}

func (c *Client) send(v any) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.Conn != nil {
		_ = c.Conn.SendJSON(v)
	}
}

// Member represents a player or spectator in a room.
type Member struct {
	ID        string `json:"id"`
	Token     string `json:"-"`
	Name      string `json:"name"`
	IsBot     bool   `json:"isBot"`
	IsHost    bool   `json:"isHost"`
	Ready     bool   `json:"ready"`
	Connected bool   `json:"connected"`
	Spectator bool   `json:"spectator"`
	Seat      int    `json:"seat"`
	// Waiting: the match is over and this person went ahead to the waiting room
	// while others still look at the result.
	Waiting  bool   `json:"waiting,omitempty"`
	BotLevel string `json:"botLevel,omitempty"`
	joinedAt time.Time
	// offlineSince is when the connection was last lost.
	offlineSince time.Time
	left         bool   // pressed "나가기" during a match, instead of losing the connection
	keptLevel    string // a bot's level, remembered while the room plays a game without levels
	client       *Client
}

// ChatMessage is a room chat entry.
type ChatMessage struct {
	ID        int64  `json:"id"`
	SenderID  string `json:"senderId"`
	Name      string `json:"name"`
	Text      string `json:"text"`
	Channel   string `json:"channel,omitempty"`
	System    bool   `json:"system,omitempty"`
	Timestamp int64  `json:"timestamp"`
}

// RoomSnapshot is sent to each client in a room.
type RoomSnapshot struct {
	Code       string `json:"code"`
	GameID     string `json:"gameId"`
	GameName   string `json:"gameName"`
	Status     string `json:"status"` // "lobby" | "playing" | "finished"
	HostID     string `json:"hostId"`
	MaxPlayers int    `json:"maxPlayers"`
	MinPlayers int    `json:"minPlayers"`
	ShowTips   bool   `json:"showTips"`
	// TipsLocked is set while more than one human holds a seat: tips are a
	// practice aid against bots and would be an unfair hint between people.
	TipsLocked   bool               `json:"tipsLocked,omitempty"`
	TurnTimer    int                `json:"turnTimer"`
	Ruleset      string             `json:"ruleset"`
	HandView     string             `json:"handView,omitempty"`
	GameOptions  json.RawMessage    `json:"gameOptions,omitempty"`
	ChatChannels []game.ChatChannel `json:"chatChannels,omitempty"`
	ChatLocked   bool               `json:"chatLocked,omitempty"`
	TurnDeadline int64              `json:"turnDeadline,omitempty"`
	// Away lists players who are gone while the table waits for them.
	Away []Away `json:"away,omitempty"`
	// HostAwayUntil is set while the host's connection is down: when (Unix ms)
	// somebody else becomes the host.
	HostAwayUntil int64         `json:"hostAwayUntil,omitempty"`
	MyID          string        `json:"myId"`
	IsSpectator   bool          `json:"isSpectator"`
	Players       []Member      `json:"players"`
	Spectators    []Member      `json:"spectators"`
	Chat          []ChatMessage `json:"chat"`
	Game          any           `json:"game,omitempty"`
	// Stats are the finished match's numbers, for the review.
	Stats []game.Stat `json:"stats,omitempty"`
	// Record counts wins since the room was made; Matches is how many counted.
	Record  []RecordEntry `json:"record,omitempty"`
	Matches int           `json:"matches,omitempty"`
}

type IncomingMessage struct {
	Type        string          `json:"type"`
	Token       string          `json:"token,omitempty"`
	Nickname    string          `json:"nickname,omitempty"`
	GameID      string          `json:"gameId,omitempty"`
	Code        string          `json:"code,omitempty"`
	MaxPlayers  *int            `json:"maxPlayers,omitempty"`
	ShowTips    *bool           `json:"showTips,omitempty"`
	TurnTimer   *int            `json:"turnTimer,omitempty"`
	Ruleset     *string         `json:"ruleset,omitempty"`
	HandView    *string         `json:"handView,omitempty"`
	GameOptions json.RawMessage `json:"gameOptions,omitempty"`
	BotID       string          `json:"botId,omitempty"`
	BotLevel    string          `json:"botLevel,omitempty"`
	PlayerID    string          `json:"playerId,omitempty"`
	Watch       bool            `json:"watch,omitempty"`   // set_seat: true to watch, false to sit
	Confirm     bool            `json:"confirm,omitempty"` // change_game: some people will have to watch
	Action      game.Action     `json:"action,omitempty"`
	Text        string          `json:"text,omitempty"`
	Channel     string          `json:"channel,omitempty"`
	Emoji       string          `json:"emoji,omitempty"`
	Key         string          `json:"key,omitempty"` // peek_room: proves it is the owner
}
