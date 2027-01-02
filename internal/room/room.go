package room

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	"webboardgames/internal/game"
	"webboardgames/internal/usage"
)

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
	gameOptions  json.RawMessage
	turnDeadline int64
	members      []*Member
	chat         []ChatMessage
	engine       game.Game
	generation   uint64
	lastActive   time.Time
	botDelay     time.Duration
	shuffle      func(n int, swap func(i, j int)) // turn order of a new match
	timerCancel  chan struct{}
	chatSeq      int64
	// turnStep changes on every reschedule so bot steps queued for an earlier
	// game state do nothing.
	turnStep uint64
	// timedActive lists who owed an action when the running turn timer started.
	timedActive []string
	// timedPhase identifies the running PhaseTimer phase so simultaneous clicks
	// do not reset the clock.
	timedPhase string
	record     map[string]*RecordEntry // by recordKey (record.go)
	matches    int
	// Waiting for people whose connection dropped (away.go).
	away      []Away
	awayTimer *time.Timer
	awayGen   uint64
	awayGrace time.Duration
	awayStep  time.Duration
	seatNames map[string]string // of the running match, by player ID
	// Waiting for the host whose connection dropped (host.go).
	hostTimer        *time.Timer
	hostAwayUntil    int64 // Unix ms; then the next one becomes host. 0: not waiting
	hostGracePlaying time.Duration
	hostGraceIdle    time.Duration

	peekers map[*Client]string // the owner, unseen, and whose view they get (peek.go)
	closed  bool               // no longer in Manager.rooms; nobody may join

	usage     *usage.Store
	startedAt time.Time // the running match
	people    int       // seated in it when it began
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
		if r.gameDef.HasTurnTimer(*msg.TurnTimer) {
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
	if len(msg.GameOptions) > 0 && r.gameDef.NormalizeOptions != nil {
		norm, err := r.gameDef.NormalizeOptions(msg.GameOptions)
		if err != nil {
			return err
		}
		r.gameOptions = norm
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
	botName := r.freeBotNameLocked()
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
		bot.BotLevel = r.gameDef.BotLevel(level)
		switch bot.BotLevel {
		case game.BotHard:
			joined = fmt.Sprintf("%s(어려움)이(가) 참가했습니다.", botName)
		case game.BotNormal:
			joined = fmt.Sprintf("%s(보통)이(가) 참가했습니다.", botName)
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
	count := r.playerCountLocked()
	if count < r.gameDef.MinPlayers {
		return fmt.Errorf("최소 %d명이 필요합니다", r.gameDef.MinPlayers)
	}
	for _, mem := range r.members {
		if !mem.Spectator && !mem.IsBot && !mem.Connected {
			return fmt.Errorf("%s님의 연결이 끊겨 있습니다. 기다리거나 내보낸 뒤 시작해 주세요", mem.Name)
		}
	}
	// Check non-host human readiness (skip if solo).
	if count > 1 {
		for _, mem := range r.members {
			if !mem.Spectator && !mem.IsBot && !mem.IsHost && !mem.Ready {
				return fmt.Errorf("%s님이 아직 준비되지 않았습니다", mem.Name)
			}
		}
	}
	return r.launchNewMatchLocked()
}

func (r *Room) rematchLocked(me *Member) error {
	if !me.IsHost {
		return errors.New("방장만 다시 하기를 시작할 수 있습니다")
	}
	if r.status != "finished" {
		return errors.New("게임이 끝난 후에만 다시 시작할 수 있습니다")
	}
	var seated []*Member
	var rest []*Member
	people := 0
	for _, mem := range r.members {
		switch {
		case !mem.IsBot && !mem.Connected:
			continue // nobody would play this seat
		case !mem.Spectator:
			seated = append(seated, mem)
		default:
			rest = append(rest, mem)
		}
		people++
	}
	if people < r.gameDef.MinPlayers {
		return fmt.Errorf("최소 %d명이 필요합니다. 대기실에서 인원을 채워 주세요", r.gameDef.MinPlayers)
	}
	// The new number of people may not fit the chosen options: then the room
	// stays as it was.
	members, chat, chatSeq := r.members, r.chat, r.chatSeq
	was := make([]Member, len(members))
	for i, mem := range members {
		was[i] = *mem
	}
	seated, remainingSpectators := r.seatWatchersLocked(seated, rest)
	for _, mem := range seated {
		mem.Ready = true
	}
	r.members = append(seated, remainingSpectators...)
	r.reseatLocked()
	r.addSystemChatLocked("🔄 새 게임이 시작되었습니다!")
	if err := r.launchNewMatchLocked(); err != nil {
		for i, mem := range members {
			*mem = was[i]
		}
		r.members, r.chat, r.chatSeq = members, chat, chatSeq
		return err
	}
	return nil
}

// seatWatchersLocked gives connected watchers a seat between matches: free seats
// first, then the seats of bots, last bot first. It returns the seated members
// and the watchers still without a seat.
func (r *Room) seatWatchersLocked(seated, watching []*Member) (sat, left []*Member) {
	for _, w := range watching {
		if !w.Connected {
			left = append(left, w)
			continue
		}
		if len(seated) < r.maxPlayers {
			w.Spectator = false
			seated = append(seated, w)
			continue
		}
		i := lastBot(seated)
		if i < 0 {
			left = append(left, w)
			continue
		}
		r.addSystemChatLocked(fmt.Sprintf("%s님이 %s 자리에 앉았습니다.", w.Name, seated[i].Name))
		w.Spectator = false
		seated[i] = w
	}
	return seated, left
}

// lastBot is the index of the last bot in the list, or -1.
func lastBot(members []*Member) int {
	for i := len(members) - 1; i >= 0; i-- {
		if members[i].IsBot {
			return i
		}
	}
	return -1
}

// goToLobbyLocked is the "대기실로" button after a match. The host takes the
// whole room back; anyone else goes ahead alone and waits there.
func (r *Room) goToLobbyLocked(me *Member) error {
	if me.IsHost {
		return r.returnToLobbyLocked(me)
	}
	if r.status != "finished" {
		return errors.New("게임이 끝난 후에만 대기실로 돌아갈 수 있습니다")
	}
	if !me.Waiting {
		me.Waiting = true
		me.Ready = false
	}
	return nil
}

// returnToLobbyLocked takes everyone back to the waiting room after a match, so
// settings, bots and players can change before the next one. People who left are
// dropped, and watchers take the free seats and then those of bots.
func (r *Room) returnToLobbyLocked(me *Member) error {
	if !me.IsHost {
		return errors.New("방장만 대기실로 돌아갈 수 있습니다")
	}
	if r.status != "finished" {
		return errors.New("게임이 끝난 후에만 대기실로 돌아갈 수 있습니다")
	}
	r.openLobbyLocked("🚪 대기실로 돌아왔습니다. 설정을 바꾸고 다시 시작할 수 있어요.")
	return nil
}

// giveUpLocked ends a match that nobody else is playing, alone or against bots.
// It leaves no record: the match has no result.
func (r *Room) giveUpLocked(me *Member) error {
	if r.status != "playing" {
		return errors.New("게임이 진행 중일 때만 기권할 수 있습니다")
	}
	if me.Spectator {
		return errors.New("관전 중에는 기권할 수 없습니다")
	}
	if r.seatedHumansLocked() != 1 {
		return errors.New("혼자 하거나 봇하고만 할 때 기권할 수 있습니다")
	}
	r.openLobbyLocked(fmt.Sprintf("🏳️ %s님이 기권해서 대기실로 돌아왔습니다.", me.Name))
	return nil
}

// openLobbyLocked drops the match and seats everyone in the waiting room. The
// new generation makes bots and timers still at work on the match stop.
func (r *Room) openLobbyLocked(notice string) {
	var seated, watching []*Member
	for _, mem := range r.members {
		switch {
		case !mem.IsBot && !mem.Connected:
		case mem.Spectator:
			watching = append(watching, mem)
		default:
			seated = append(seated, mem)
		}
	}
	seated, watching = r.seatWatchersLocked(seated, watching)
	r.members = append(seated, watching...)
	for _, mem := range r.members {
		// Whoever went ahead may have said they are ready.
		mem.Ready = mem.IsBot || mem.IsHost || (mem.Waiting && mem.Ready)
		mem.Waiting = false
	}
	r.reseatLocked()
	r.stopTimerLocked()
	r.engine = nil
	r.status = "lobby"
	r.generation++
	r.timedActive = nil
	r.timedPhase = ""
	r.turnDeadline = 0
	r.addSystemChatLocked(notice)
}

func (r *Room) launchNewMatchLocked() error {
	// Draw the turn order for this match; the room's own list keeps its order.
	players := r.activePlayersInfoLocked()
	r.shuffle(len(players), func(i, j int) { players[i], players[j] = players[j], players[i] })
	names := make(map[string]string, len(players))
	for i := range players {
		players[i].Seat = i
		names[players[i].ID] = players[i].Name
	}
	eng, err := r.gameDef.Factory(players, game.Config{
		ShowTips:  r.showTips,
		TurnTimer: r.turnTimer,
		Ruleset:   r.ruleset,
		HandView:  r.handView,
		Options:   r.gameOptions,
	})
	if err != nil {
		return err
	}
	r.engine, r.seatNames = eng, names
	r.status = "playing"
	r.startedAt, r.people = time.Now(), 0
	var browsers []string
	for _, mem := range r.members {
		mem.Waiting = false
		if mem.IsBot || mem.Spectator {
			continue
		}
		r.people++
		if mem.client != nil {
			browsers = append(browsers, mem.client.Browser)
		}
	}
	r.usage.MatchStarted(r.usageIDLocked(), browsers)
	r.generation++
	r.timedActive = nil
	r.timedPhase = ""
	r.turnDeadline = 0
	r.addSystemChatLocked(fmt.Sprintf("🎲 %s 게임 시작! (%d명)", r.gameDef.Subtitle, len(players)))
	r.scheduleTurnAutomationLocked(0)
	return nil
}

// usageIDLocked is what the running match is counted as.
func (r *Room) usageIDLocked() string {
	if m, ok := r.engine.(game.Moded); ok && m.ModeID() != "" {
		return m.ModeID()
	}
	return r.gameDef.ID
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
		r.recordMatchLocked()
		r.usage.MatchFinished(r.usageIDLocked(), r.people, time.Since(r.startedAt))
		if cc, ok := r.engine.(game.CardCounter); ok {
			for _, c := range cc.CardUses() {
				r.usage.Card(r.usageIDLocked(), c.Name, c.Picked, c.Won)
			}
		}
		r.turnDeadline = 0
		r.timedPhase = ""
		r.stopTimerLocked()
	} else if !res.KeepClock {
		r.scheduleTurnAutomationLocked(res.Linger)
	}
	r.broadcastLocked()
}

// scheduleTurnAutomationLocked sets up what happens next without anyone acting:
// bot moves, which wait linger delays longer than usual, and the turn timer.
func (r *Room) scheduleTurnAutomationLocked(linger int) {
	if r.status != "playing" || r.engine == nil || r.engine.IsFinished() {
		r.stopTimerLocked()
		r.timedActive = nil
		r.timedPhase = ""
		r.turnDeadline = 0
		return
	}
	if pt, ok := r.engine.(game.PhaseTimer); ok {
		r.schedulePhaseTimerLocked(pt)
		return
	}
	r.stopTimerLocked()
	r.turnStep++
	prevTimed, prevDeadline := r.timedActive, r.turnDeadline
	r.timedActive = nil
	r.timedPhase = ""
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
		delay := r.botDelay * time.Duration(1+linger)
		go func() {
			time.Sleep(delay)
			r.mu.Lock()
			defer r.mu.Unlock()
			current := func() bool {
				return r.generation == gen && r.turnStep == step && r.status == "playing" && r.engine != nil && isActive(botID)
			}
			if !current() {
				return
			}
			began := time.Now()
			act, ok := r.botMoveLocked(botID, current)
			if !ok {
				return
			}
			thought := time.Since(began)
			res, err := r.engine.ApplyAction(botID, act)
			r.usage.BotMove(thought, err == nil)
			if err != nil {
				// Nothing else would move this turn on: bots have no turn timer.
				// Fall back to the safe timeout move so the match does not freeze.
				log.Printf("bot move rejected: game=%s action=%s: %v", r.gameDef.ID, act.Type, err)
				th, ok := r.engine.(game.TimeoutHandler)
				if !ok {
					return
				}
				if act, ok = th.TimeoutAction(botID); !ok {
					return
				}
				if res, err = r.engine.ApplyAction(botID, act); err != nil {
					log.Printf("bot fallback rejected: game=%s action=%s: %v", r.gameDef.ID, act.Type, err)
					return
				}
			}
			r.afterActionLocked(res)
		}()
	}
	if w, ok := r.engine.(game.Waker); ok {
		if d := w.WakeAfter(); d > 0 {
			go func() {
				time.Sleep(d)
				r.mu.Lock()
				defer r.mu.Unlock()
				if r.generation != gen || r.turnStep != step || r.status != "playing" || r.engine == nil {
					return
				}
				if res, ok := w.Wake(); ok {
					r.afterActionLocked(res)
				} else {
					r.scheduleTurnAutomationLocked(0) // not yet: ask again
				}
			}()
		}
	}
	if len(humans) == 0 {
		r.turnDeadline = 0
		return
	}

	// Optional turn timer for human turns.
	un, ok := r.engine.(game.Untimed)
	if r.turnTimer > 0 && !(ok && un.Untimed()) {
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
				if r.generation != gen || r.turnStep != step || r.status != "playing" || r.engine == nil {
					return
				}
				if w, ok := r.engine.(game.Waker); ok {
					// Both clocks ran out together: what was due on the
					// engine's own goes first and the turn gets a new one.
					if res, ok := w.Wake(); ok {
						r.afterActionLocked(res)
						return
					}
				}
				r.addSystemChatLocked("⏰ 제한 시간이 끝나 자동으로 진행합니다.")
				th, ok := r.engine.(game.TimeoutHandler)
				if !ok {
					return
				}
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
			}
		}()
	} else {
		r.turnDeadline = 0
	}
}

// thinking lets one bot at a time do a long calculation, over all rooms: the
// server has few cores and the rooms must stay responsive.
var thinking = make(chan struct{}, 1)

// botMoveLocked asks the engine for the bot's move. A long calculation runs
// with the room unlocked, so chat, leaving and the room list do not wait for
// it; if the match moved on meanwhile, its answer is dropped.
func (r *Room) botMoveLocked(botID string, current func() bool) (game.Action, bool) {
	bt, ok := r.engine.(game.BotThinker)
	if !ok {
		return r.engine.BotAction(botID)
	}
	think := bt.PrepareBot(botID)
	if think == nil {
		return r.engine.BotAction(botID)
	}
	var act game.Action
	func() {
		r.mu.Unlock()
		defer r.mu.Lock()
		thinking <- struct{}{}
		defer func() { <-thinking }()
		// The wait may have been long enough for the match to move on.
		r.mu.Lock()
		live := current()
		r.mu.Unlock()
		if live {
			act, ok = think()
		} else {
			ok = false
		}
	}()
	return act, ok && current()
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

func (r *Room) schedulePhaseTimerLocked(pt game.PhaseTimer) {
	key, dur := pt.PhaseTimerSpec()
	if dur <= 0 || key == "" {
		r.stopTimerLocked()
		r.timedPhase = ""
		r.turnDeadline = 0
		return
	}
	now := time.Now()
	if key == r.timedPhase && r.turnDeadline > now.UnixMilli() && r.timerCancel != nil {
		return
	}
	r.stopTimerLocked()
	r.timedPhase = key
	r.turnDeadline = now.Add(dur).UnixMilli()
	gen := r.generation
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
			if r.generation != gen || r.timedPhase != key || r.status != "playing" || r.engine == nil {
				return
			}
			r.timedPhase = ""
			if res, ok := pt.OnPhaseTimeout(); ok {
				r.afterActionLocked(res)
			}
		}
	}()
}

func (r *Room) activeChatPolicyLocked() game.ChatPolicy {
	if r.status != "playing" || r.engine == nil {
		return nil
	}
	if cp, ok := r.engine.(game.ChatPolicy); ok {
		return cp
	}
	return nil
}

func (r *Room) stopTimerLocked() {
	if r.timerCancel != nil {
		close(r.timerCancel)
		r.timerCancel = nil
	}
}

func (r *Room) broadcastLocked() {
	r.ensureHostLocked()
	r.scheduleAwayLocked()
	r.sendStateLocked(r.listenersLocked())
}

// sendStateLocked sends each of them the room as they may see it.
func (r *Room) sendStateLocked(to []*Member) {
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
	record := r.recordLocked()
	var stats []game.Stat
	if sp, ok := r.engine.(game.StatsProvider); ok && r.status == "finished" {
		stats = sp.Stats()
	}
	cp := r.activeChatPolicyLocked()
	for _, mem := range to {
		// Watchers never get tips: they could pass them to the one human player.
		tips := r.showTips && !tipsLocked && !mem.Spectator
		visibleChat := chatCopy
		var channels []game.ChatChannel
		chatLocked := false
		if cp != nil {
			filtered := make([]ChatMessage, 0, len(chatCopy))
			for _, cm := range chatCopy {
				if cm.System && cm.Channel == "" || cp.ChatVisible(mem.ID, mem.Spectator, cm.Channel) {
					filtered = append(filtered, cm)
				}
			}
			visibleChat = filtered
			channels = cp.ChatChannels(mem.ID, mem.Spectator)
			chatLocked = len(channels) == 0
		}
		snap := RoomSnapshot{
			Code:          r.code,
			GameID:        r.gameDef.ID,
			GameName:      r.gameDef.Subtitle,
			Status:        r.status,
			HostID:        r.hostID,
			MaxPlayers:    r.maxPlayers,
			MinPlayers:    r.gameDef.MinPlayers,
			ShowTips:      tips,
			TipsLocked:    tipsLocked,
			TurnTimer:     r.turnTimer,
			Ruleset:       r.ruleset,
			HandView:      r.handView,
			GameOptions:   r.gameOptions,
			ChatChannels:  channels,
			ChatLocked:    chatLocked,
			TurnDeadline:  r.turnDeadline,
			Away:          r.away,
			HostAwayUntil: r.hostAwayUntil,
			MyID:          mem.ID,
			IsSpectator:   mem.Spectator,
			Players:       players,
			Spectators:    spectators,
			Chat:          visibleChat,
			Stats:         stats,
			Record:        record,
			Matches:       r.matches,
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
	for _, mem := range r.listenersLocked() {
		mem.client.send(payload)
	}
}

func (r *Room) broadcastEventFilteredLocked(payload any, allow func(*Member) bool) {
	for _, mem := range r.listenersLocked() {
		if allow(mem) {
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

// memberOfLocked is the member this connection plays as. A connection whose seat
// was taken over by a newer one with the same token has none.
func (r *Room) memberOfLocked(c *Client) *Member {
	for _, mem := range r.members {
		if !mem.IsBot && mem.Token == c.Token && mem.client == c {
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

// freeBotNameLocked is bot1, bot2, …: the first one nobody here is called.
func (r *Room) freeBotNameLocked() string {
	taken := map[string]bool{}
	for _, mem := range r.members {
		taken[strings.ToLower(mem.Name)] = true
	}
	for i := 1; ; i++ {
		if name := fmt.Sprintf("bot%d", i); !taken[name] {
			return name
		}
	}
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
