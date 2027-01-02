package room

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	mrand "math/rand"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode/utf8"

	"webboardgames/internal/game"
	"webboardgames/internal/usage"
)

// maxRooms keeps a flood of rooms from using up the server's memory.
const maxRooms = 300

type Manager struct {
	mu       sync.RWMutex
	rooms    map[string]*Room
	botDelay time.Duration
	shuffle  func(n int, swap func(i, j int))
	usage    *usage.Store
	reaction func(emoji string) bool
	seq      atomic.Int64
	stopCh   chan struct{}
}

// NewManager creates a room manager with background stale-room cleanup.
func NewManager() *Manager {
	m := &Manager{
		rooms:    map[string]*Room{},
		botDelay: 650 * time.Millisecond,
		shuffle:  mrand.Shuffle,
		stopCh:   make(chan struct{}),
	}
	go m.cleanupLoop()
	return m
}

// Count makes the manager report matches to u. Call it before any client joins.
func (m *Manager) Count(u *usage.Store) { m.usage = u }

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

// dropAbandonedLocked deletes the room that has been without people the longest,
// and reports whether there was one. The caller holds m.mu.
func (m *Manager) dropAbandonedLocked() bool {
	var oldest *Room
	var since time.Time
	for _, r := range m.rooms {
		r.mu.Lock()
		if !r.anyoneOnlineLocked() && (oldest == nil || r.lastActive.Before(since)) {
			oldest, since = r, r.lastActive
		}
		r.mu.Unlock()
	}
	if oldest == nil {
		return false
	}
	oldest.mu.Lock()
	defer oldest.mu.Unlock()
	if oldest.anyoneOnlineLocked() { // came back just now
		return false
	}
	oldest.stopTimerLocked()
	oldest.closeLocked()
	delete(m.rooms, oldest.code)
	return true
}

func (r *Room) anyoneOnlineLocked() bool {
	for _, mem := range r.members {
		if !mem.IsBot && mem.Connected {
			return true
		}
	}
	return false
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
		if !anyOnline && now.Sub(r.lastActive) > maxIdle {
			r.stopTimerLocked()
			r.closeLocked()
			delete(m.rooms, code)
		}
		r.mu.Unlock()
	}
}

// NewClient greets a connected WebSocket client (reusing token if provided).
func (m *Manager) NewClient(conn ClientConn, token string) *Client {
	if token == "" || len(token) > 64 {
		token = randomHex(16)
	}
	c := &Client{
		ID:    "u_" + randomHex(6),
		Token: token,
		Conn:  conn,
	}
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
	m.stopPeek(c)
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
			mem.offlineSince = time.Now()
			mem.client = nil
			changed = true
			if r.status == "lobby" || mem.Waiting {
				mem.Ready = false
			}
		}
	}
	if changed {
		r.lastActive = time.Now()
		r.broadcastLocked()
	}
	r.mu.Unlock()
}

func (m *Manager) HandleMessage(c *Client, msg IncomingMessage) {
	var err error
	switch msg.Type {
	case "ping":
		c.send(map[string]any{"type": "pong"})
		return
	case "hello":
		// Allows client to supply a persisted sessionStorage token right after connect.
		if msg.Token != "" && len(msg.Token) <= 64 {
			c.Token = msg.Token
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
	case "change_game":
		err = m.withRoom(c, func(r *Room, me *Member) error {
			return r.changeGameLocked(me, msg)
		})
		var ask *needConfirm
		if errors.As(err, &ask) {
			c.send(map[string]any{"type": "confirm_change_game", "gameId": msg.GameID, "watchers": ask.watchers})
			return
		}
	case "set_seat":
		err = m.withRoom(c, func(r *Room, me *Member) error {
			return r.setSeatLocked(me, msg.PlayerID, msg.Watch)
		})
	case "toggle_ready":
		err = m.withRoom(c, func(r *Room, me *Member) error {
			if r.status != "lobby" && !me.Waiting {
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
	case "skip_away":
		err = m.withRoom(c, func(r *Room, me *Member) error {
			return r.skipAwayLocked(me, msg.PlayerID)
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
	case "return_lobby":
		err = m.withRoom(c, func(r *Room, me *Member) error {
			return r.goToLobbyLocked(me)
		})
	case "give_up":
		err = m.withRoom(c, func(r *Room, me *Member) error {
			return r.giveUpLocked(me)
		})
	case "chat":
		err = m.handleChat(c, msg.Text, msg.Channel)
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
		if def.HasTurnTimer(*msg.TurnTimer) {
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
	var gameOpts json.RawMessage
	if len(def.DefaultOptions) > 0 {
		gameOpts = def.DefaultOptions
	}
	if len(msg.GameOptions) > 0 && def.NormalizeOptions != nil {
		norm, err := def.NormalizeOptions(msg.GameOptions)
		if err != nil {
			return err
		}
		gameOpts = norm
	}

	code := m.uniqueRoomCode()
	c.Nickname = name

	me := &Member{
		ID:        c.ID,
		Token:     c.Token,
		Name:      name,
		IsHost:    true,
		Ready:     true,
		Connected: true,
		Seat:      0,
		joinedAt:  time.Now(),
		client:    c,
	}
	r := &Room{
		code:             code,
		gameDef:          def,
		status:           "lobby",
		hostID:           me.ID,
		maxPlayers:       maxP,
		showTips:         showTips,
		turnTimer:        turnTimer,
		ruleset:          ruleset,
		handView:         handView,
		gameOptions:      gameOpts,
		members:          []*Member{me},
		lastActive:       time.Now(),
		botDelay:         m.botDelay,
		awayGrace:        awayGrace,
		awayStep:         awayStep,
		hostGracePlaying: hostGracePlaying,
		hostGraceIdle:    hostGraceIdle,
		shuffle:          m.shuffle,
		usage:            m.usage,
	}
	r.addSystemChatLocked(fmt.Sprintf("%s님이 방(%s)을 만들었습니다.", name, code))

	m.mu.Lock()
	if len(m.rooms) >= maxRooms && !m.dropAbandonedLocked() {
		m.mu.Unlock()
		return errors.New("지금은 방이 너무 많습니다. 잠시 후 다시 시도해 주세요")
	}
	m.rooms[code] = r
	m.mu.Unlock()
	c.RoomCode = code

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
	if r.closed { // deleted since getRoom found it
		return errors.New("해당 코드의 방을 찾을 수 없습니다")
	}

	// Reconnect existing session by token.
	for _, mem := range r.members {
		if !mem.IsBot && mem.Token == c.Token {
			if old := mem.client; old != nil && old != c {
				// A copied tab took the seat over: the first one goes home.
				old.send(map[string]any{"type": "error", "message": "다른 탭에서 이어서 하고 있습니다"})
				old.send(map[string]any{"type": "left_room"})
			}
			mem.Connected = true
			mem.left = false
			mem.client = c
			if name != "" && r.status == "lobby" {
				mem.Name = r.uniqueNameLocked(name, mem.ID)
			}
			c.ID = mem.ID
			c.Nickname = mem.Name
			c.RoomCode = code
			r.lastActive = time.Now()
			r.broadcastLocked()
			return nil
		}
	}

	// Newcomers need a free seat, and a bot's seat counts as free. In the lobby
	// they take it now; once a match runs they watch and are seated before the
	// next one. Connected spectators already have a claim on a seat, so the room
	// is closed when people alone would fill it.
	seated := r.playerCountLocked()
	waiting := 0
	for _, mem := range r.members {
		if mem.Spectator && mem.Connected {
			waiting++
		}
	}
	if r.seatedHumansLocked()+waiting >= r.maxPlayers {
		return errors.New("방이 가득 찼습니다")
	}
	asSpectator := r.status != "lobby"

	name = r.uniqueNameLocked(name, c.ID)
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
		joinedAt:  time.Now(),
		client:    c,
	}
	replaced := ""
	if i := lastBot(r.members); !asSpectator && seated >= r.maxPlayers && i >= 0 {
		replaced = r.members[i].Name
		r.members[i] = mem
		r.reseatLocked()
	} else {
		r.members = append(r.members, mem)
	}
	r.lastActive = time.Now()
	if asSpectator {
		r.addSystemChatLocked(fmt.Sprintf("%s님이 관전으로 입장했습니다. 다음 판부터 함께합니다.", name))
	} else if replaced != "" {
		r.addSystemChatLocked(fmt.Sprintf("%s님이 %s 대신 입장했습니다.", name, replaced))
	} else {
		r.addSystemChatLocked(fmt.Sprintf("%s님이 입장했습니다.", name))
	}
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

	empty := false
	r.mu.Lock()
	idx := -1
	for i, mem := range r.members {
		if mem.Token == c.Token && mem.client == c {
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
			leaving.left = true
			leaving.offlineSince = time.Now()
			leaving.Waiting = false
			leaving.joinedAt = time.Now() // back of the line if they return
			leaving.client = nil
			r.addSystemChatLocked(fmt.Sprintf("%s님이 자리를 비웠습니다.", leaving.Name))
		}
		r.reseatLocked()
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
		empty = true
	}
	r.mu.Unlock()
	if empty {
		m.mu.Lock()
		r.mu.Lock()
		online := false
		for _, mem := range r.members {
			if !mem.IsBot && mem.Connected {
				online = true
				break
			}
		}
		if !online && r.status == "lobby" {
			r.closeLocked()
			delete(m.rooms, code)
		}
		r.mu.Unlock()
		m.mu.Unlock()
	}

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
	me := r.memberOfLocked(c)
	if me == nil { // kicked, or playing on in another tab
		c.RoomCode = ""
		return errors.New("먼저 방에 입장해주세요")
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
	me := r.memberOfLocked(c)
	if me == nil {
		return errors.New("방에 입장해 있지 않습니다")
	}
	if me.Spectator {
		return errors.New("관전자는 플레이할 수 없습니다")
	}

	res, err := r.engine.ApplyAction(me.ID, act)
	if err != nil {
		return err
	}
	r.afterActionLocked(res)
	return nil
}

func (m *Manager) handleChat(c *Client, text, requestedChannel string) error {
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
	me := r.memberOfLocked(c)
	if me == nil {
		return errors.New("방 멤버가 아닙니다")
	}
	channel := ""
	cp := r.activeChatPolicyLocked()
	if cp != nil {
		ch, err := cp.ChatSend(me.ID, me.Spectator, requestedChannel)
		if err != nil {
			return err
		}
		channel = ch
	}
	msg := r.pushChatLocked(ChatMessage{
		SenderID:  me.ID,
		Name:      me.Name,
		Text:      text,
		Channel:   channel,
		Timestamp: time.Now().UnixMilli(),
	})
	r.lastActive = time.Now()
	payload := map[string]any{
		"type":    "chat",
		"message": msg,
	}
	if cp != nil {
		r.broadcastEventFilteredLocked(payload, func(mem *Member) bool {
			return cp.ChatVisible(mem.ID, mem.Spectator, channel)
		})
	} else {
		r.broadcastEventLocked(payload)
	}
	return nil
}

// Reactions sets which emojis may be sent; without it any may. Call it before
// any client joins.
func (m *Manager) Reactions(allowed func(emoji string) bool) { m.reaction = allowed }

func (m *Manager) handleReaction(c *Client, emoji string) error {
	if m.reaction != nil && !m.reaction(emoji) {
		return errors.New("지원하지 않는 리액션입니다")
	}
	r := m.getRoom(c.RoomCode)
	if r == nil {
		return nil
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	me := r.memberOfLocked(c)
	if me == nil {
		return nil
	}
	if cp := r.activeChatPolicyLocked(); cp != nil && !cp.ReactionsAllowed(me.ID, me.Spectator) {
		return errors.New("지금은 리액션을 보낼 수 없습니다")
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

// uniqueNameLocked returns name, or name with a number appended when another
// member already uses it, so players are never ambiguous (e.g. two "플레이어").
func (r *Room) uniqueNameLocked(name, selfID string) string {
	taken := func(n string) bool {
		for _, mem := range r.members {
			if mem.ID != selfID && mem.Name == n {
				return true
			}
		}
		return false
	}
	if !taken(name) {
		return name
	}
	for i := 2; ; i++ {
		if n := fmt.Sprintf("%s %d", name, i); !taken(n) {
			return n
		}
	}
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
