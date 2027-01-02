package game

import (
	"encoding/json"
	"errors"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"
)

// PlayerInfo describes a participant passed into a game engine at start time.
type PlayerInfo struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	IsBot bool   `json:"isBot"`
	Seat  int    `json:"seat"`
	// BotLevel is BotEasy, BotNormal or BotHard for bots of games that offer levels.
	BotLevel string `json:"botLevel,omitempty"`
}

// Bot strength levels a game may offer (Definition.BotLevels).
const (
	BotEasy   = "easy"
	BotNormal = "normal" // only where Definition.BotNormal is set
	BotHard   = "hard"
)

// NormalizeBotLevel maps anything unknown (including "") to BotEasy.
func NormalizeBotLevel(level string) string {
	if level == BotHard {
		return BotHard
	}
	return BotEasy
}

// BotLevel is the level a bot plays this game at when the wanted one is asked for.
func (d Definition) BotLevel(want string) string {
	switch {
	case !d.BotLevels:
		return ""
	case want == BotNormal && d.BotNormal:
		return BotNormal
	}
	return NormalizeBotLevel(want)
}

// HasTurnTimer reports whether the host can pick this turn limit (0: none).
func (d Definition) HasTurnTimer(sec int) bool {
	if sec == 0 {
		return true
	}
	if len(d.TurnTimers) == 0 {
		return sec == 30 || sec == 60 || sec == 90
	}
	return slices.Contains(d.TurnTimers, sec)
}

// Config carries room-level options supplied when a game starts.
type Config struct {
	ShowTips  bool   `json:"showTips"`
	TurnTimer int    `json:"turnTimer"` // seconds, 0 = unlimited
	Ruleset   string `json:"ruleset,omitempty"`
	// HandView says how much of other hands to show in games that hide them:
	// HandCount (sizes only), HandTracked (what public play revealed, the
	// default) or HandOpen (every card).
	HandView string `json:"handView,omitempty"`
	// Options carries game-specific lobby settings (e.g. toggled roles).
	Options json.RawMessage `json:"options,omitempty"`
}

const (
	HandCount   = "count"
	HandTracked = "tracked"
	HandOpen    = "open"
)

// NormalizeHandView maps unknown values to the default.
func NormalizeHandView(v string) string {
	if v == HandCount || v == HandOpen {
		return v
	}
	return HandTracked
}

// Action is a player move sent from the client (or bot).
type Action struct {
	Type    string          `json:"type"`
	Payload json.RawMessage `json:"payload,omitempty"`
}

// Event describes a human-friendly update emitted by a game move.
type Event struct {
	Kind      string `json:"kind"` // roll, hold, score, yacht, finish, info
	PlayerID  string `json:"playerId,omitempty"`
	Text      string `json:"text"`
	Highlight bool   `json:"highlight,omitempty"`
}

// ActionResult is returned after applying an action.
type ActionResult struct {
	Events   []Event `json:"events,omitempty"`
	Finished bool    `json:"finished"`
	// Linger is how many extra bot delays the next bot move waits, so that
	// people see this result to its end: rolling dice take a while to stop.
	Linger int `json:"-"`
	// KeepClock: this happened beside the running turn, whose timers go on.
	KeepClock bool `json:"-"`
}

// Moded is optionally implemented by games with a mode so different that it is
// counted as a game of its own. The ID is one of Definition.Modes, or "".
type Moded interface {
	ModeID() string
}

// CardInfo is a card as the rules page lists it.
type CardInfo struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Desc string `json:"desc"`
	Tier int    `json:"tier"`
}

// CardUse is one card a player came across during a match.
type CardUse struct {
	Name   string
	Picked bool // and not only seen
	Won    bool // the player won the match
}

// CardCounter is optionally implemented by games that want to know which of
// their cards are liked and which ones win.
type CardCounter interface {
	CardUses() []CardUse
}

// Standing represents a player's final ranking entry.
type Standing struct {
	Rank     int    `json:"rank"`
	PlayerID string `json:"playerId"`
	Name     string `json:"name"`
	Score    int    `json:"score"`
}

// Game is the contract every board game implements.
// Engines are guarded by the owning room's mutex.
type Game interface {
	ID() string
	Snapshot(viewerID string, showTips bool) any
	ApplyAction(playerID string, action Action) (ActionResult, error)
	CurrentTurnPlayerID() string
	IsFinished() bool
	Standings() []Standing
	// BotAction returns the next move for the current turn if it belongs to a bot.
	BotAction(playerID string) (Action, bool)
}

// MultiActor is optionally implemented by games where several players may owe
// an action at once (e.g. simultaneous secret picks). Without it, only
// CurrentTurnPlayerID is considered active.
type MultiActor interface {
	ActivePlayerIDs() []string
}

// BotThinker is implemented by games whose bots may need a good part of a
// second for a move. PrepareBot runs with the room locked and must be quick: it
// copies what the bot needs and returns the slow part, which the room runs
// unlocked. A nil result means BotAction answers at once.
type BotThinker interface {
	PrepareBot(playerID string) func() (Action, bool)
}

// TimeoutHandler is optionally implemented to supply the move made for a
// player whose turn timer runs out.
type TimeoutHandler interface {
	TimeoutAction(playerID string) (Action, bool)
}

// Untimed is optionally implemented by games with moments the room's turn timer
// must leave alone; the turn gets a full one after the next action.
type Untimed interface {
	Untimed() bool
}

// TieText names those who share the first place, for the last message of a
// match: a draw if nobody is below them, "" if one player won.
func TieText(st []Standing) string {
	var names []string
	for _, s := range st {
		if s.Rank == 1 {
			names = append(names, s.Name)
		}
	}
	switch {
	case len(names) < 2:
		return ""
	case len(names) == len(st):
		return "무승부"
	}
	return "공동 우승: " + strings.Join(names, ", ")
}

// Waker is optionally implemented by turn-based games that sometimes need
// to move on by themselves after a while, with nobody acting (e.g. a short
// hidden setup). After every action the room asks WakeAfter; a positive
// duration schedules one Wake call then (dropped if anything happens first).
type Waker interface {
	WakeAfter() time.Duration
	Wake() (ActionResult, bool)
}

// PhaseTimer is optionally implemented by games with phase-based countdowns
// (e.g. day discussion, voting, night) instead of the room's single turnTimer.
type PhaseTimer interface {
	// PhaseTimerSpec returns an identifier for the current timed phase and its
	// duration. While phaseKey stays unchanged, the running clock is kept.
	// Return duration <= 0 to disable the timer for the current phase.
	PhaseTimerSpec() (phaseKey string, duration time.Duration)
	// OnPhaseTimeout advances the game when the current phase clock expires.
	OnPhaseTimeout() (ActionResult, bool)
}

// ChatChannel describes a chat channel available to a viewer right now.
type ChatChannel struct {
	ID    string `json:"id"`
	Label string `json:"label"`
}

// ChatPolicy is optionally implemented by games that partition chat into
// private channels (e.g. wolf night chat, ghost chat) or restrict reactions.
type ChatPolicy interface {
	ChatSend(senderID string, isSpectator bool, requested string) (channel string, err error)
	ChatVisible(viewerID string, isSpectator bool, channel string) bool
	ChatChannels(senderID string, isSpectator bool) []ChatChannel
	ReactionsAllowed(senderID string, isSpectator bool) bool
}

// ActivePlayers returns who owes an action now.
func ActivePlayers(g Game) []string {
	if m, ok := g.(MultiActor); ok {
		return m.ActivePlayerIDs()
	}
	if id := g.CurrentTurnPlayerID(); id != "" {
		return []string{id}
	}
	return nil
}

// Definition describes a game in the catalog so the lobby can render options generically.
type Definition struct {
	ID string `json:"id"`
	// Order sets the lobby position (lower first): games are listed in the
	// order they were built. Give a new game the next number.
	Order       int    `json:"-"`
	Name        string `json:"name"`
	Subtitle    string `json:"subtitle"`
	Description string `json:"description"`
	MinPlayers  int    `json:"minPlayers"`
	MaxPlayers  int    `json:"maxPlayers"`
	SupportsBot bool   `json:"supportsBot"`
	// BotLevels: the host can pick 쉬움/어려움 when adding a bot.
	BotLevels bool `json:"botLevels,omitempty"`
	// BotNormal: there is a 보통 between the two.
	BotNormal bool `json:"botNormal,omitempty"`
	// TurnTimers are the turn limits the host can pick, in seconds; empty means
	// 30, 60 and 90. No limit is always possible.
	TurnTimers       []int                                                `json:"turnTimers,omitempty"`
	Duration         string                                               `json:"duration"`
	Tags             []string                                             `json:"tags"`
	DefaultOptions   json.RawMessage                                      `json:"defaultOptions,omitempty"`
	NormalizeOptions func(raw json.RawMessage) (json.RawMessage, error)   `json:"-"`
	Cards            []CardInfo                                           `json:"cards,omitempty"` // every card of the game, for its rules page
	Modes            map[string]string                                    `json:"-"`               // names by Moded ID, for the usage page
	Factory          func(players []PlayerInfo, cfg Config) (Game, error) `json:"-"`
}

var (
	registryMu sync.RWMutex
	registry   = map[string]Definition{}
)

// ErrGameNotFound is returned when an unknown game ID is requested.
var ErrGameNotFound = errors.New("지원하지 않는 게임입니다")

// Register adds a game definition to the global registry.
func Register(def Definition) {
	registryMu.Lock()
	defer registryMu.Unlock()
	registry[def.ID] = def
}

// Get returns a registered game definition by ID.
func Get(id string) (Definition, bool) {
	registryMu.RLock()
	defer registryMu.RUnlock()
	def, ok := registry[id]
	return def, ok
}

// List returns all registered game definitions sorted by Order, then ID.
func List() []Definition {
	registryMu.RLock()
	defer registryMu.RUnlock()
	out := make([]Definition, 0, len(registry))
	for _, d := range registry {
		out = append(out, d)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Order != out[j].Order {
			return out[i].Order < out[j].Order
		}
		return out[i].ID < out[j].ID
	})
	return out
}
