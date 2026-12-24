package room

import (
	"errors"
	"fmt"
	"sort"
	"strings"

	"webboardgames/internal/game"
)

// needConfirm asks the host to approve a game change that leaves some seated
// people watching.
type needConfirm struct{ watchers []string }

func (e *needConfirm) Error() string {
	return strings.Join(e.watchers, ", ") + "님은 관전하게 됩니다"
}

// changeGameLocked switches the waiting room to another game, keeping the code
// and the people. When the new game has fewer seats, bots give theirs up first
// and then whoever joined last watches; the host always keeps a seat. People who
// were watching sit down again when there is room.
func (r *Room) changeGameLocked(me *Member, msg IncomingMessage) error {
	if !me.IsHost {
		return errors.New("방장만 게임을 바꿀 수 있습니다")
	}
	if r.status != "lobby" {
		return errors.New("대기실에서만 게임을 바꿀 수 있습니다")
	}
	def, ok := game.Get(msg.GameID)
	if !ok {
		return game.ErrGameNotFound
	}
	if def.ID == r.gameDef.ID {
		return nil
	}

	var people, bots []*Member
	for _, mem := range r.members {
		if mem.IsBot {
			bots = append(bots, mem)
		} else {
			people = append(people, mem)
		}
	}
	// Who gets a seat first: the host, then people who are here, in the order
	// they joined.
	first := append([]*Member(nil), people...)
	sort.SliceStable(first, func(i, j int) bool {
		a, b := first[i], first[j]
		if a.IsHost != b.IsHost {
			return a.IsHost
		}
		if a.Connected != b.Connected {
			return a.Connected
		}
		return a.joinedAt.Before(b.joinedAt)
	})

	// Make the room at least big enough for everyone here, if the game allows it.
	seats := def.MaxPlayers
	if msg.MaxPlayers != nil {
		seats = *msg.MaxPlayers
	}
	seats = clamp(max(seats, len(people)), def.MinPlayers, def.MaxPlayers)

	sits := map[*Member]bool{}
	var moved []string
	for i, mem := range first {
		sits[mem] = i < seats
		if i >= seats && !mem.Spectator {
			moved = append(moved, mem.Name)
		}
	}
	if len(moved) > 0 && !msg.Confirm {
		return &needConfirm{watchers: moved}
	}

	free := seats - min(seats, len(people))
	if !def.SupportsBot {
		free = 0
	}
	keep := min(free, len(bots))
	for i, b := range bots {
		sits[b] = i < keep
		// A bot keeps the level it was added with, also through games that do
		// not have it.
		if b.BotLevel != "" && (b.keptLevel == "" || b.BotLevel != r.gameDef.BotLevel(b.keptLevel)) {
			b.keptLevel = b.BotLevel
		}
		b.BotLevel = def.BotLevel(b.keptLevel)
	}

	var members, watching []*Member
	for _, mem := range r.members {
		if mem.IsBot && !sits[mem] {
			continue
		}
		mem.Spectator = !sits[mem]
		mem.Ready = mem.IsBot || mem.IsHost // people agreed to the other game
		if mem.Spectator {
			watching = append(watching, mem)
		} else {
			members = append(members, mem)
		}
	}
	r.members = append(members, watching...)
	r.reseatLocked()
	r.gameDef = def
	r.maxPlayers = seats
	r.gameOptions = def.DefaultOptions
	if !def.HasTurnTimer(r.turnTimer) {
		r.turnTimer = 0
	}

	text := fmt.Sprintf("🎲 게임을 바꿨습니다: %s.", def.Subtitle)
	if n := len(bots) - keep; n > 0 {
		text += fmt.Sprintf(" 봇 %d명은 빠졌습니다.", n)
	}
	if len(moved) > 0 {
		text += fmt.Sprintf(" 자리가 부족해 %s님은 관전합니다.", strings.Join(moved, ", "))
	}
	r.addSystemChatLocked(text)
	return nil
}

// setSeatLocked moves someone between a seat and watching in the waiting room.
// The host may move anyone, others only themselves.
func (r *Room) setSeatLocked(me *Member, targetID string, watch bool) error {
	if r.status != "lobby" {
		return errors.New("대기실에서만 자리를 바꿀 수 있습니다")
	}
	if targetID != me.ID && !me.IsHost {
		return errors.New("방장만 다른 사람의 자리를 바꿀 수 있습니다")
	}
	var target *Member
	var seated []*Member
	var watching []*Member
	for _, mem := range r.members {
		if mem.ID == targetID && !mem.IsBot {
			target = mem
		} else if mem.Spectator {
			watching = append(watching, mem)
		} else {
			seated = append(seated, mem)
		}
	}
	if target == nil {
		return errors.New("플레이어를 찾을 수 없습니다")
	}
	if target.Spectator == watch {
		return nil
	}
	if watch {
		target.Spectator = true
		target.Ready = target.IsHost
		r.members = append(append(seated, watching...), target)
		r.reseatLocked()
		r.addSystemChatLocked(fmt.Sprintf("👀 %s님이 관전합니다.", target.Name))
		return nil
	}
	if !target.Connected {
		return errors.New("연결이 끊긴 사람은 앉힐 수 없습니다")
	}
	seated, left := r.seatWatchersLocked(seated, []*Member{target})
	if len(left) > 0 {
		return errors.New("자리가 꽉 찼습니다. 먼저 한 명이 관전으로 바꿔야 합니다")
	}
	target.Ready = target.IsHost
	r.members = append(seated, watching...)
	r.reseatLocked()
	return nil
}
