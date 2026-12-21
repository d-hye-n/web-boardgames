package room

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode/utf8"

	"webboardgames/internal/game"
)

const (
	roomCodeAlphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	maxChatHistory   = 60
	maxNicknameRunes = 16
	maxChatRunes     = 200
)

var botNames = []string{"보미(봇)", "루카(봇)", "하나(봇)", "모모(봇)", "테오(봇)", "유나(봇)", "코코(봇)", "제이(봇)"}

// ClientConn abstracts a connected WebSocket client so room logic stays testable.
type ClientConn interface {
	SendJSON(v any) error
	Close() error
}

// Client represents a connected session.
type Client struct {
	ID       string
	Token    string
	Nickname string
	RoomCode string
	Conn     ClientConn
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
	BotLevel  string `json:"botLevel,omitempty"`
	client    *Client
}

// ChatMessage is a room chat entry.
type ChatMessage struct {
	ID        int64  `json:"id"`
	SenderID  string `json:"senderId"`
	Name      string `json:"name"`
	Text      string `json:"text"`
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
	TipsLocked   bool          `json:"tipsLocked,omitempty"`
	TurnTimer    int           `json:"turnTimer"`
	Ruleset      string        `json:"ruleset"`
	HandView     string        `json:"handView,omitempty"`
	TurnDeadline int64         `json:"turnDeadline,omitempty"`
	MyID         string        `json:"myId"`
	IsSpectator  bool          `json:"isSpectator"`
	Players      []Member      `json:"players"`
	Spectators   []Member      `json:"spectators"`
	Chat         []ChatMessage `json:"chat"`
	Game         any           `json:"game,omitempty"`
}

// Room holds the state for a single online room.
type Room struct {
	mu           sync.Mutex
	code         string
	gameDef      game.Definition
	status       string // "lobby" | "playing" | "finished"
	hostID       string
	maxPlayers   int
	showTips     bool
	turnTimer    int
	ruleset      string
	handView     string
	turnDeadline int64
	members      []*Member
	chat         []ChatMessage
	engine       game.Game
	generation   uint64
	lastActive   time.Time
	botDelay     time.Duration
	timerCancel  chan struct{}
	chatSeq      int64
	// turnStep changes on every reschedule so bot steps queued for an earlier
	// game state do nothing.
	turnStep uint64
	// timedActive lists who owed an action when the running turn timer started.
	timedActive []string
}

// Manager coordinates all active rooms.
type Manager struct {
	mu       sync.RWMutex
	rooms    map[string]*Room
	clients  map[string]*Client // token -> client
	botDelay time.Duration
	seq      atomic.Int64
	stopCh   chan struct{}
}

// NewManager creates a room manager with background stale-room cleanup.
func NewManager() *Manager {
	m := &Manager{
		rooms:    map[string]*Room{},
		clients:  map[string]*Client{},
		botDelay: 650 * time.Millisecond,
		stopCh:   make(chan struct{}),
	}
	go m.cleanupLoop()
	return m
}

// Close stops background housekeeping.
func (m *Manager) Close() {
	close(m.stopCh)
}

func (m *Manager) cleanupLoop() {
	ticker := time.NewTicker(2 * time.Minute)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			m.pruneStaleRooms(2 * time.Hour)
		case <-m.stopCh:
			return
		}
	}
}

func (m *Manager) pruneStaleRooms(maxIdle time.Duration) {
	now := time.Now()
	m.mu.Lock()
	defer m.mu.Unlock()
	for code, r := range m.rooms {
		r.mu.Lock()
		anyOnline := false
		for _, mem := range r.members {
			if !mem.IsBot && mem.Connected {
				anyOnline = true
				break
			}
		}
		idle := now.Sub(r.lastActive) > maxIdle
		r.mu.Unlock()
		if !anyOnline && idle {
			r.stopTimerLocked()
			delete(m.rooms, code)
		}
	}
}

// NewClient registers a connected WebSocket client (reusing token if provided).
func (m *Manager) NewClient(conn ClientConn, token string) *Client {
	if token == "" || len(token) > 64 {
		token = randomHex(16)
	}
	c := &Client{
		ID:    "u_" + randomHex(6),
		Token: token,
		Conn:  conn,
	}
	m.mu.Lock()
	m.clients[token] = c
	m.mu.Unlock()
	c.send(map[string]any{
		"type":     "welcome",
		"clientId": c.ID,
		"token":    c.Token,
	})
	return c
}

// Disconnect marks a client offline inside its current room.
func (m *Manager) Disconnect(c *Client) {
	if c == nil {
		return
	}
	code := c.RoomCode
	if code == "" {
		return
	}
	r := m.getRoom(code)
	if r == nil {
		return
	}
	r.mu.Lock()
	changed := false
	for _, mem := range r.members {
		if mem.Token == c.Token && mem.client == c {
			mem.Connected = false
			mem.client = nil
			changed = true
			if r.status == "lobby" {
				mem.Ready = false
			}
		}
	}
	if changed {
		r.lastActive = time.Now()
		r.ensureHostLocked()
		r.broadcastLocked()
	}
	r.mu.Unlock()
}

// IncomingMessage is the envelope sent by clients over WebSocket.
type IncomingMessage struct {
	Type       string      `json:"type"`
	Token      string      `json:"token,omitempty"`
	Nickname   string      `json:"nickname,omitempty"`
	GameID     string      `json:"gameId,omitempty"`
	Code       string      `json:"code,omitempty"`
	MaxPlayers *int        `json:"maxPlayers,omitempty"`
	ShowTips   *bool       `json:"showTips,omitempty"`
	TurnTimer  *int        `json:"turnTimer,omitempty"`
	Ruleset    *string     `json:"ruleset,omitempty"`
	HandView   *string     `json:"handView,omitempty"`
	BotID      string      `json:"botId,omitempty"`
	BotLevel   string      `json:"botLevel,omitempty"`
	PlayerID   string      `json:"playerId,omitempty"`
	Action     game.Action `json:"action,omitempty"`
	Text       string      `json:"text,omitempty"`
	Emoji      string      `json:"emoji,omitempty"`
}

// HandleMessage routes one incoming client message.
func (m *Manager) HandleMessage(c *Client, msg IncomingMessage) {
	var err error
	switch msg.Type {
	case "ping":
		c.send(map[string]any{"type": "pong"})
		return
	case "hello":
		// Allows client to supply a persisted sessionStorage token right after connect.
		if msg.Token != "" && len(msg.Token) <= 64 {
			m.mu.Lock()
			delete(m.clients, c.Token)
			c.Token = msg.Token
			m.clients[c.Token] = c
			m.mu.Unlock()
			c.send(map[string]any{
				"type":     "welcome",
				"clientId": c.ID,
				"token":    c.Token,
			})
		}
		return
	case "create_room":
		err = m.createRoom(c, msg)
	case "join_room":
		err = m.joinRoom(c, msg)
	case "leave_room":
		m.leaveRoom(c)
		return
	case "update_settings":
		err = m.withRoom(c, func(r *Room, me *Member) error {
			return r.updateSettingsLocked(me, msg)
		})
	case "toggle_ready":
		err = m.withRoom(c, func(r *Room, me *Member) error {
			if r.status != "lobby" {
				return errors.New("게임 중에는 준비 상태를 바꿀 수 없습니다")
			}
			if me.Spectator {
				return errors.New("관전자는 준비할 수 없습니다")
			}
			me.Ready = !me.Ready
			return nil
		})
	case "add_bot":
		err = m.withRoom(c, func(r *Room, me *Member) error {
			return r.addBotLocked(me, msg.BotLevel)
		})
	case "remove_bot":
		err = m.withRoom(c, func(r *Room, me *Member) error {
			return r.removeBotLocked(me, msg.BotID)
		})
	case "kick_player":
		err = m.withRoom(c, func(r *Room, me *Member) error {
			return r.kickLocked(me, msg.PlayerID)
		})
	case "start_game":
		err = m.withRoom(c, func(r *Room, me *Member) error {
			return r.startGameLocked(me)
		})
	case "game_action":
		err = m.applyGameAction(c, msg.Action)
	case "rematch":
		err = m.withRoom(c, func(r *Room, me *Member) error {
			return r.rematchLocked(me)
		})
	case "chat":
		err = m.handleChat(c, msg.Text)
	case "reaction":
		err = m.handleReaction(c, msg.Emoji)
	default:
		err = fmt.Errorf("알 수 없는 요청입니다: %s", msg.Type)
	}

	if err != nil {
		c.send(map[string]any{
			"type":    "error",
			"message": err.Error(),
		})
	}
}

func (m *Manager) getRoom(code string) *Room {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.rooms[strings.ToUpper(strings.TrimSpace(code))]
}

func (m *Manager) createRoom(c *Client, msg IncomingMessage) error {
	name := cleanNickname(msg.Nickname)
	def, ok := game.Get(msg.GameID)
	if !ok {
		return game.ErrGameNotFound
	}
	if c.RoomCode != "" {
		m.leaveRoom(c)
	}

	maxP := def.MaxPlayers
	if msg.MaxPlayers != nil {
		maxP = clamp(*msg.MaxPlayers, def.MinPlayers, def.MaxPlayers)
	}
	showTips := false
	if msg.ShowTips != nil {
		showTips = *msg.ShowTips
	}
	turnTimer := 0
	if msg.TurnTimer != nil {
		if *msg.TurnTimer == 30 || *msg.TurnTimer == 60 || *msg.TurnTimer == 90 {
			turnTimer = *msg.TurnTimer
		}
	}
	ruleset := "clubhouse"
	if msg.Ruleset != nil && *msg.Ruleset == "classic" {
		ruleset = "classic"
	}
	handView := game.HandTracked
	if msg.HandView != nil {
		handView = game.NormalizeHandView(*msg.HandView)
	}

	code := m.uniqueRoomCode()
	c.Nickname = name
	c.RoomCode = code

	me := &Member{
		ID:        c.ID,
		Token:     c.Token,
		Name:      name,
		IsHost:    true,
		Ready:     true,
		Connected: true,
		Seat:      0,
		client:    c,
	}
	r := &Room{
		code:       code,
		gameDef:    def,
		status:     "lobby",
		hostID:     me.ID,
		maxPlayers: maxP,
		showTips:   showTips,
		turnTimer:  turnTimer,
		ruleset:    ruleset,
		handView:   handView,
		members:    []*Member{me},
		lastActive: time.Now(),
		botDelay:   m.botDelay,
	}
	r.addSystemChatLocked(fmt.Sprintf("%s님이 방(%s)을 만들었습니다.", name, code))

	m.mu.Lock()
	m.rooms[code] = r
	m.mu.Unlock()

	r.mu.Lock()
	r.broadcastLocked()
	r.mu.Unlock()
	return nil
}

func (m *Manager) joinRoom(c *Client, msg IncomingMessage) error {
	code := strings.ToUpper(strings.TrimSpace(msg.Code))
	if code == "" {
		return errors.New("방 코드를 입력해주세요")
	}
	r := m.getRoom(code)
	if r == nil {
		return errors.New("해당 코드의 방을 찾을 수 없습니다")
	}
	name := cleanNickname(msg.Nickname)

	if c.RoomCode != "" && c.RoomCode != code {
		m.leaveRoom(c)
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	// Reconnect existing session by token.
	for _, mem := range r.members {
		if !mem.IsBot && mem.Token == c.Token {
			mem.Connected = true
			mem.client = c
			if name != "" && r.status == "lobby" {
				mem.Name = name
			}
			c.ID = mem.ID
			c.Nickname = mem.Name
			c.RoomCode = code
			r.lastActive = time.Now()
			r.ensureHostLocked()
			r.broadcastLocked()
			return nil
		}
	}

	// Newcomers need a free seat. In the lobby they take it now; once a match
	// runs they watch and are seated at the next rematch. Connected spectators
	// already hold free seats, so the room is closed when seats run out.
	seated := r.playerCountLocked()
	waiting := 0
	for _, mem := range r.members {
		if mem.Spectator && mem.Connected {
			waiting++
		}
	}
	if seated+waiting >= r.maxPlayers {
		return errors.New("방이 가득 찼습니다")
	}
	asSpectator := r.status != "lobby"

	c.Nickname = name
	c.RoomCode = code
	mem := &Member{
		ID:        c.ID,
		Token:     c.Token,
		Name:      name,
		Connected: true,
		Spectator: asSpectator,
		Ready:     false,
		Seat:      seated,
		client:    c,
	}
	r.members = append(r.members, mem)
	r.lastActive = time.Now()
	if asSpectator {
		r.addSystemChatLocked(fmt.Sprintf("%s님이 관전으로 입장했습니다.", name))
	} else {
		r.addSystemChatLocked(fmt.Sprintf("%s님이 입장했습니다.", name))
	}
	r.ensureHostLocked()
	r.broadcastLocked()
	return nil
}

func (m *Manager) leaveRoom(c *Client) {
	code := c.RoomCode
	if code == "" {
		c.send(map[string]any{"type": "left_room"})
		return
	}
	c.RoomCode = ""
	r := m.getRoom(code)
	if r == nil {
		c.send(map[string]any{"type": "left_room"})
		return
	}

	r.mu.Lock()
	idx := -1
	for i, mem := range r.members {
		if mem.Token == c.Token {
			idx = i
			break
		}
	}
	if idx >= 0 {
		leaving := r.members[idx]
		if r.status == "lobby" || leaving.Spectator {
			r.members = append(r.members[:idx], r.members[idx+1:]...)
			r.addSystemChatLocked(fmt.Sprintf("%s님이 퇴장했습니다.", leaving.Name))
		} else {
			leaving.Connected = false
			leaving.client = nil
			r.addSystemChatLocked(fmt.Sprintf("%s님이 자리를 비웠습니다.", leaving.Name))
		}
		r.reseatLocked()
		r.ensureHostLocked()
	}

	humanConnected := false
	for _, mem := range r.members {
		if !mem.IsBot && mem.Connected {
			humanConnected = true
			break
		}
	}
	r.lastActive = time.Now()
	if humanConnected {
		r.broadcastLocked()
	} else if r.status == "lobby" {
		r.stopTimerLocked()
		m.mu.Lock()
		delete(m.rooms, code)
		m.mu.Unlock()
	}
	r.mu.Unlock()

	c.send(map[string]any{"type": "left_room"})
}

func (m *Manager) withRoom(c *Client, fn func(r *Room, me *Member) error) error {
	if c.RoomCode == "" {
		return errors.New("먼저 방에 입장해주세요")
	}
	r := m.getRoom(c.RoomCode)
	if r == nil {
		c.RoomCode = ""
		return errors.New("방이 존재하지 않습니다")
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	me := r.findByTokenLocked(c.Token)
	if me == nil {
		return errors.New("방 멤버 정보를 찾을 수 없습니다")
	}
	if err := fn(r, me); err != nil {
		return err
	}
	r.lastActive = time.Now()
	r.broadcastLocked()
	return nil
}

func (m *Manager) applyGameAction(c *Client, act game.Action) error {
	if c.RoomCode == "" {
		return errors.New("방에 입장해 있지 않습니다")
	}
	r := m.getRoom(c.RoomCode)
	if r == nil {
		return errors.New("방을 찾을 수 없습니다")
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.status != "playing" || r.engine == nil {
		return errors.New("진행 중인 게임이 없습니다")
	}
	me := r.findByTokenLocked(c.Token)
	if me == nil || me.Spectator {
		return errors.New("관전자는 플레이할 수 없습니다")
	}

	res, err := r.engine.ApplyAction(me.ID, act)
	if err != nil {
		return err
	}
	r.afterActionLocked(res)
	return nil
}

func (m *Manager) handleChat(c *Client, text string) error {
	text = strings.TrimSpace(text)
	if text == "" {
		return nil
	}
	if utf8.RuneCountInString(text) > maxChatRunes {
		text = string([]rune(text)[:maxChatRunes])
	}
	r := m.getRoom(c.RoomCode)
	if r == nil {
		return errors.New("방에 입장해 있지 않습니다")
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	me := r.findByTokenLocked(c.Token)
	if me == nil {
		return errors.New("방 멤버가 아닙니다")
	}
	msg := r.pushChatLocked(ChatMessage{
		SenderID:  me.ID,
		Name:      me.Name,
		Text:      text,
		Timestamp: time.Now().UnixMilli(),
	})
	r.lastActive = time.Now()
	r.broadcastEventLocked(map[string]any{
		"type":    "chat",
		"message": msg,
	})
	return nil
}

func (m *Manager) handleReaction(c *Client, emoji string) error {
	allowed := map[string]bool{"🎲": true, "🔥": true, "😱": true, "👏": true, "😂": true, "😭": true, "🎉": true}
	if !allowed[emoji] {
		return errors.New("지원하지 않는 리액션입니다")
	}
	r := m.getRoom(c.RoomCode)
	if r == nil {
		return nil
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	me := r.findByTokenLocked(c.Token)
	if me == nil {
		return nil
	}
	r.broadcastEventLocked(map[string]any{
		"type":     "reaction",
		"id":       m.seq.Add(1),
		"fromId":   me.ID,
		"fromName": me.Name,
		"emoji":    emoji,
	})
	return nil
}

func (r *Room) updateSettingsLocked(me *Member, msg IncomingMessage) error {
	if !me.IsHost {
		return errors.New("방장만 설정을 변경할 수 있습니다")
	}
	if r.status != "lobby" {
		return errors.New("대기실에만 설정을 변경할 수 있습니다")
	}
	if msg.MaxPlayers != nil {
		newMax := clamp(*msg.MaxPlayers, r.gameDef.MinPlayers, r.gameDef.MaxPlayers)
		if newMax < r.playerCountLocked() {
			return errors.New("현재 인원보다 최대 인원을 작게 설정할 수 없습니다")
		}
		r.maxPlayers = newMax
	}
	if msg.ShowTips != nil {
		r.showTips = *msg.ShowTips
	}
	if msg.TurnTimer != nil {
		switch *msg.TurnTimer {
		case 0, 30, 60, 90:
			r.turnTimer = *msg.TurnTimer
		}
	}
	if msg.HandView != nil {
		r.handView = game.NormalizeHandView(*msg.HandView)
	}
	if msg.Ruleset != nil {
		switch *msg.Ruleset {
		case "clubhouse", "classic":
			r.ruleset = *msg.Ruleset
		}
	}
	return nil
}

func (r *Room) addBotLocked(me *Member, level string) error {
	if !me.IsHost {
		return errors.New("방장만 AI 봇을 추가할 수 있습니다")
	}
	if !r.gameDef.SupportsBot {
		return errors.New("이 게임은 AI 봇을 지원하지 않습니다")
	}
	if r.status != "lobby" {
		return errors.New("대기실에서만 봇을 추가할 수 있습니다")
	}
	if r.playerCountLocked() >= r.maxPlayers {
		return errors.New("최대 인원에 도달했습니다")
	}
	botName := botNames[r.countBotsLocked()%len(botNames)]
	bot := &Member{
		ID:        "bot_" + randomHex(4),
		Name:      botName,
		IsBot:     true,
		Ready:     true,
		Connected: true,
		Seat:      r.playerCountLocked(),
	}
	joined := fmt.Sprintf("%s이(가) 참가했습니다.", botName)
	if r.gameDef.BotLevels {
		bot.BotLevel = game.NormalizeBotLevel(level)
		if bot.BotLevel == game.BotHard {
			joined = fmt.Sprintf("%s(어려움)이(가) 참가했습니다.", botName)
		}
	}
	r.members = append(r.members, bot)
	r.addSystemChatLocked(joined)
	return nil
}

func (r *Room) removeBotLocked(me *Member, botID string) error {
	if !me.IsHost {
		return errors.New("방장만 AI 봇을 제거할 수 있습니다")
	}
	if r.status != "lobby" {
		return errors.New("대기실에서만 봇을 제거할 수 있습니다")
	}
	for i, mem := range r.members {
		if mem.IsBot && mem.ID == botID {
			r.members = append(r.members[:i], r.members[i+1:]...)
			r.reseatLocked()
			return nil
		}
	}
	return errors.New("해당 AI 봇을 찾을 수 없습니다")
}

func (r *Room) kickLocked(me *Member, targetID string) error {
	if !me.IsHost {
		return errors.New("방장만 내보낼 수 있습니다")
	}
	if targetID == me.ID {
		return errors.New("자기 자신은 내보낼 수 없습니다")
	}
	for i, mem := range r.members {
		if mem.ID == targetID {
			if r.status != "lobby" && !mem.Spectator && mem.Connected {
				return errors.New("게임 중에는 접속 중인 플레이어를 내보낼 수 없습니다")
			}
			c := mem.client
			r.members = append(r.members[:i], r.members[i+1:]...)
			r.reseatLocked()
			r.addSystemChatLocked(fmt.Sprintf("%s님이 방에서 제외되었습니다.", mem.Name))
			if c != nil {
				c.RoomCode = ""
				c.send(map[string]any{"type": "left_room"})
				c.send(map[string]any{"type": "error", "message": "방장에 의해 방에서 나갔습니다."})
			}
			return nil
		}
	}
	return errors.New("플레이어를 찾을 수 없습니다")
}

func (r *Room) startGameLocked(me *Member) error {
	if !me.IsHost {
		return errors.New("방장만 게임을 시작할 수 있습니다")
	}
	if r.status != "lobby" {
		return errors.New("이미 게임이 진행 중입니다")
	}
	players := r.activePlayersInfoLocked()
	if len(players) < r.gameDef.MinPlayers {
		return fmt.Errorf("최소 %d명이 필요합니다", r.gameDef.MinPlayers)
	}
	// Check non-host human readiness (skip if solo).
	if len(players) > 1 {
		for _, mem := range r.members {
			if !mem.Spectator && !mem.IsBot && !mem.IsHost && mem.Connected && !mem.Ready {
				return fmt.Errorf("%s님이 아직 준비되지 않았습니다", mem.Name)
			}
		}
	}
	return r.launchNewMatchLocked(players)
}

func (r *Room) rematchLocked(me *Member) error {
	if !me.IsHost {
		return errors.New("방장만 다시 하기를 시작할 수 있습니다")
	}
	if r.status != "finished" {
		return errors.New("게임이 끝난 후에만 다시 시작할 수 있습니다")
	}
	// Rotate seated players so starting player changes.
	var seated []*Member
	var rest []*Member
	for _, mem := range r.members {
		if !mem.Spectator {
			seated = append(seated, mem)
		} else {
			rest = append(rest, mem)
		}
	}
	if len(seated) > 1 {
		seated = append(seated[1:], seated[0])
	}
	// Promote spectators if room has slots.
	var remainingSpectators []*Member
	for _, sp := range rest {
		if len(seated) < r.maxPlayers && sp.Connected {
			sp.Spectator = false
			sp.Ready = true
			seated = append(seated, sp)
		} else {
			remainingSpectators = append(remainingSpectators, sp)
		}
	}
	r.members = append(seated, remainingSpectators...)
	r.reseatLocked()
	players := make([]game.PlayerInfo, len(seated))
	for i, mem := range seated {
		players[i] = game.PlayerInfo{ID: mem.ID, Name: mem.Name, IsBot: mem.IsBot, Seat: i, BotLevel: mem.BotLevel}
	}
	r.addSystemChatLocked("🔄 새 게임이 시작되었습니다!")
	return r.launchNewMatchLocked(players)
}

func (r *Room) launchNewMatchLocked(players []game.PlayerInfo) error {
	eng, err := r.gameDef.Factory(players, game.Config{
		ShowTips:  r.showTips,
		TurnTimer: r.turnTimer,
		Ruleset:   r.ruleset,
		HandView:  r.handView,
	})
	if err != nil {
		return err
	}
	r.engine = eng
	r.status = "playing"
	r.generation++
	r.timedActive = nil
	r.turnDeadline = 0
	r.addSystemChatLocked(fmt.Sprintf("🎲 %s 게임 시작! (%d명)", r.gameDef.Subtitle, len(players)))
	r.scheduleTurnAutomationLocked()
	return nil
}

func (r *Room) afterActionLocked(res game.ActionResult) {
	r.lastActive = time.Now()
	for _, ev := range res.Events {
		r.broadcastEventLocked(map[string]any{
			"type":  "event",
			"event": ev,
		})
	}
	if res.Finished {
		r.status = "finished"
		r.turnDeadline = 0
		r.stopTimerLocked()
	} else {
		r.scheduleTurnAutomationLocked()
	}
	r.broadcastLocked()
}

func (r *Room) scheduleTurnAutomationLocked() {
	r.stopTimerLocked()
	r.turnStep++
	prevTimed, prevDeadline := r.timedActive, r.turnDeadline
	r.timedActive = nil
	if r.status != "playing" || r.engine == nil || r.engine.IsFinished() {
		r.turnDeadline = 0
		return
	}
	gen := r.generation
	step := r.turnStep
	active := game.ActivePlayers(r.engine)
	isActive := func(id string) bool {
		for _, a := range game.ActivePlayers(r.engine) {
			if a == id {
				return true
			}
		}
		return false
	}

	// Schedule a step for every bot that owes an action.
	var humans []string
	for _, id := range active {
		mem := r.findByIDLocked(id)
		if mem == nil || !mem.IsBot {
			humans = append(humans, id)
			continue
		}
		botID := id
		delay := r.botDelay
		go func() {
			time.Sleep(delay)
			r.mu.Lock()
			defer r.mu.Unlock()
			if r.generation != gen || r.turnStep != step || r.status != "playing" || r.engine == nil || !isActive(botID) {
				return
			}
			act, ok := r.engine.BotAction(botID)
			if !ok {
				return
			}
			res, err := r.engine.ApplyAction(botID, act)
			if err != nil {
				return
			}
			r.afterActionLocked(res)
		}()
	}
	if len(humans) == 0 {
		r.turnDeadline = 0
		return
	}

	// Optional turn timer for human turns.
	if r.turnTimer > 0 {
		dur := time.Duration(r.turnTimer) * time.Second
		now := time.Now()
		if left := time.Duration(prevDeadline-now.UnixMilli()) * time.Millisecond; left > 0 && strictSubset(active, prevTimed) {
			// Someone else acted in a simultaneous phase: the rest keep their clock.
			dur = left
		} else {
			r.turnDeadline = now.Add(dur).UnixMilli()
		}
		r.timedActive = active
		cancel := make(chan struct{})
		r.timerCancel = cancel
		go func() {
			t := time.NewTimer(dur)
			defer t.Stop()
			select {
			case <-cancel:
				return
			case <-t.C:
				r.mu.Lock()
				defer r.mu.Unlock()
				if r.generation != gen || r.status != "playing" || r.engine == nil {
					return
				}
				r.addSystemChatLocked("⏰ 제한 시간이 끝나 자동으로 진행합니다.")
				if th, ok := r.engine.(game.TimeoutHandler); ok {
					for _, id := range humans {
						if !isActive(id) {
							continue
						}
						if act, ok := th.TimeoutAction(id); ok {
							if res, err := r.engine.ApplyAction(id, act); err == nil {
								r.afterActionLocked(res)
							}
						}
					}
					return
				}
				for _, id := range humans {
					if isActive(id) {
						r.autoFinishTurnLocked(id)
					}
				}
			}
		}()
	} else {
		r.turnDeadline = 0
	}
}

// strictSubset reports whether every id in a is in b and b has more ids.
func strictSubset(a, b []string) bool {
	if len(a) >= len(b) {
		return false
	}
	in := make(map[string]bool, len(b))
	for _, id := range b {
		in[id] = true
	}
	for _, id := range a {
		if !in[id] {
			return false
		}
	}
	return true
}

func (r *Room) autoFinishTurnLocked(playerID string) {
	// For Yacht: roll once if needed, then pick lowest/best slot via snapshot inspection or default action.
	if r.gameDef.ID == "yacht" {
		if _, err := r.engine.ApplyAction(playerID, game.Action{Type: "roll"}); err == nil {
			// continue to score
		}
		cats := []string{"aces", "deuces", "threes", "fours", "fives", "sixes", "choice", "four_of_a_kind", "full_house", "small_straight", "large_straight", "yacht"}
		for _, c := range cats {
			payload, _ := json.Marshal(map[string]string{"category": c})
			res, err := r.engine.ApplyAction(playerID, game.Action{Type: "score", Payload: payload})
			if err == nil {
				r.afterActionLocked(res)
				return
			}
		}
	}
}

func (r *Room) stopTimerLocked() {
	if r.timerCancel != nil {
		close(r.timerCancel)
		r.timerCancel = nil
	}
}

func (r *Room) broadcastLocked() {
	players := make([]Member, 0, len(r.members))
	spectators := make([]Member, 0)
	for _, mem := range r.members {
		cp := *mem
		cp.client = nil
		if cp.Spectator {
			spectators = append(spectators, cp)
		} else {
			players = append(players, cp)
		}
	}

	chatCopy := make([]ChatMessage, len(r.chat))
	copy(chatCopy, r.chat)

	tipsLocked := r.seatedHumansLocked() > 1
	for _, mem := range r.members {
		if mem.IsBot || !mem.Connected || mem.client == nil {
			continue
		}
		// Watchers never get tips: they could pass them to the one human player.
		tips := r.showTips && !tipsLocked && !mem.Spectator
		snap := RoomSnapshot{
			Code:         r.code,
			GameID:       r.gameDef.ID,
			GameName:     r.gameDef.Subtitle,
			Status:       r.status,
			HostID:       r.hostID,
			MaxPlayers:   r.maxPlayers,
			MinPlayers:   r.gameDef.MinPlayers,
			ShowTips:     tips,
			TipsLocked:   tipsLocked,
			TurnTimer:    r.turnTimer,
			Ruleset:      r.ruleset,
			HandView:     r.handView,
			TurnDeadline: r.turnDeadline,
			MyID:         mem.ID,
			IsSpectator:  mem.Spectator,
			Players:      players,
			Spectators:   spectators,
			Chat:         chatCopy,
		}
		if r.engine != nil {
			snap.Game = r.engine.Snapshot(mem.ID, tips)
		}
		mem.client.send(map[string]any{
			"type": "room_state",
			"room": snap,
		})
	}
}

func (r *Room) broadcastEventLocked(payload any) {
	for _, mem := range r.members {
		if !mem.IsBot && mem.Connected && mem.client != nil {
			mem.client.send(payload)
		}
	}
}

func (r *Room) pushChatLocked(msg ChatMessage) ChatMessage {
	r.chatSeq++
	msg.ID = r.chatSeq
	r.chat = append(r.chat, msg)
	if len(r.chat) > maxChatHistory {
		r.chat = r.chat[len(r.chat)-maxChatHistory:]
	}
	return msg
}

func (r *Room) addSystemChatLocked(text string) {
	r.pushChatLocked(ChatMessage{
		Name:      "시스템",
		Text:      text,
		System:    true,
		Timestamp: time.Now().UnixMilli(),
	})
}

func (r *Room) findByTokenLocked(token string) *Member {
	for _, mem := range r.members {
		if !mem.IsBot && mem.Token == token {
			return mem
		}
	}
	return nil
}

func (r *Room) findByIDLocked(id string) *Member {
	for _, mem := range r.members {
		if mem.ID == id {
			return mem
		}
	}
	return nil
}

func (r *Room) playerCountLocked() int {
	n := 0
	for _, mem := range r.members {
		if !mem.Spectator {
			n++
		}
	}
	return n
}

// seatedHumansLocked counts people holding a seat, connected or not, so a
// dropped player's reconnect cannot unlock tips for the other one.
func (r *Room) seatedHumansLocked() int {
	n := 0
	for _, mem := range r.members {
		if !mem.Spectator && !mem.IsBot {
			n++
		}
	}
	return n
}

func (r *Room) countBotsLocked() int {
	n := 0
	for _, mem := range r.members {
		if mem.IsBot {
			n++
		}
	}
	return n
}

func (r *Room) reseatLocked() {
	seat := 0
	for _, mem := range r.members {
		if !mem.Spectator {
			mem.Seat = seat
			seat++
		}
	}
}

func (r *Room) ensureHostLocked() {
	var host *Member
	for _, mem := range r.members {
		if mem.ID == r.hostID && !mem.IsBot && mem.Connected {
			host = mem
			break
		}
	}
	if host == nil {
		for _, mem := range r.members {
			if !mem.IsBot && !mem.Spectator && mem.Connected {
				host = mem
				break
			}
		}
	}
	if host == nil {
		for _, mem := range r.members {
			if !mem.IsBot && mem.Connected {
				host = mem
				break
			}
		}
	}
	if host != nil {
		r.hostID = host.ID
		for _, mem := range r.members {
			mem.IsHost = (mem.ID == host.ID)
			if mem.IsHost {
				mem.Ready = true
			}
		}
	}
}

func (r *Room) activePlayersInfoLocked() []game.PlayerInfo {
	out := make([]game.PlayerInfo, 0, len(r.members))
	seat := 0
	for _, mem := range r.members {
		if mem.Spectator {
			continue
		}
		out = append(out, game.PlayerInfo{
			ID:       mem.ID,
			Name:     mem.Name,
			IsBot:    mem.IsBot,
			Seat:     seat,
			BotLevel: mem.BotLevel,
		})
		seat++
	}
	return out
}

func (m *Manager) uniqueRoomCode() string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for {
		b := make([]byte, 4)
		for i := range b {
			n, err := rand.Int(rand.Reader, big.NewInt(int64(len(roomCodeAlphabet))))
			if err != nil {
				b[i] = roomCodeAlphabet[i]
				continue
			}
			b[i] = roomCodeAlphabet[n.Int64()]
		}
		code := string(b)
		if _, exists := m.rooms[code]; !exists {
			return code
		}
	}
}

func randomHex(nBytes int) string {
	b := make([]byte, nBytes)
	_, _ = rand.Read(b)
	const hex = "0123456789abcdef"
	out := make([]byte, nBytes*2)
	for i, v := range b {
		out[i*2] = hex[v>>4]
		out[i*2+1] = hex[v&0x0f]
	}
	return string(out)
}

func cleanNickname(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return "플레이어"
	}
	if utf8.RuneCountInString(s) > maxNicknameRunes {
		s = string([]rune(s)[:maxNicknameRunes])
	}
	return s
}

func clamp(v, minV, maxV int) int {
	if v < minV {
		return minV
	}
	if v > maxV {
		return maxV
	}
	return v
}
