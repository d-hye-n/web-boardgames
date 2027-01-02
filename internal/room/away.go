package room

import (
	"errors"
	"fmt"
	"log"
	"time"

	"webboardgames/internal/game"
)

const (
	// awayGrace is how long the table waits for someone whose connection
	// dropped, counted from the drop.
	awayGrace = 3 * time.Minute
	// awayStep separates the moves of someone who has been away longer than
	// that, so the others can follow what happens.
	awayStep = 2 * time.Second
)

// Away is a disconnected player the table is waiting for.
type Away struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Deadline int64  `json:"deadline"` // Unix ms; then the room moves for them
	step     uint64
}

// scheduleAwayLocked works out who the table is waiting for although they are
// gone, and sets the clock for the first of them. It runs on every broadcast,
// so leaving, coming back and every move are all covered.
func (r *Room) scheduleAwayLocked() {
	if r.awayTimer != nil {
		r.awayTimer.Stop()
		r.awayTimer = nil
	}
	old := r.away
	r.away = nil
	r.awayGen++
	if r.closed || r.status != "playing" || r.engine == nil || r.engine.IsFinished() || !r.anyoneOnlineLocked() {
		return
	}
	if pt, ok := r.engine.(game.PhaseTimer); ok {
		if _, left := pt.PhaseTimerSpec(); left > 0 {
			return // the game moves on by its own clock
		}
	}
	if _, ok := r.engine.(game.TimeoutHandler); !ok {
		return
	}
	now := time.Now()
	soonest := now.Add(r.awayStep).UnixMilli()
	for _, id := range game.ActivePlayers(r.engine) {
		mem := r.findByIDLocked(id)
		if mem != nil && (mem.IsBot || mem.Connected) {
			continue
		}
		a := Away{ID: id, Name: r.seatNames[id], step: r.turnStep}
		if mem != nil { // else the host removed them: nobody is coming back
			a.Deadline = mem.offlineSince.Add(r.awayGrace).UnixMilli()
		}
		if a.Deadline < soonest {
			a.Deadline = soonest
			for _, o := range old { // a chat message must not push it back
				if o.ID == id && o.step == a.step && o.Deadline < soonest {
					a.Deadline = o.Deadline
				}
			}
		}
		r.away = append(r.away, a)
	}
	if len(r.away) == 0 {
		return
	}
	first := r.away[0]
	for _, a := range r.away[1:] {
		if a.Deadline < first.Deadline {
			first = a
		}
	}
	gen := r.awayGen
	r.awayTimer = time.AfterFunc(time.UnixMilli(first.Deadline).Sub(now), func() {
		r.mu.Lock()
		defer r.mu.Unlock()
		if r.awayGen != gen || r.closed || !r.anyoneOnlineLocked() {
			return
		}
		r.moveForAwayLocked(first)
	})
}

// moveForAwayLocked makes the timeout move for someone who is gone.
func (r *Room) moveForAwayLocked(a Away) bool {
	th, ok := r.engine.(game.TimeoutHandler)
	if !ok {
		return false
	}
	act, ok := th.TimeoutAction(a.ID)
	if !ok {
		return false
	}
	res, err := r.engine.ApplyAction(a.ID, act)
	if err != nil {
		log.Printf("away move rejected: game=%s action=%s: %v", r.gameDef.ID, act.Type, err)
		return false
	}
	r.addSystemChatLocked(fmt.Sprintf("⏭️ %s님이 자리에 없어 자동으로 진행했습니다.", a.Name))
	r.afterActionLocked(res)
	return true
}

// skipAwayLocked is the host's "바로 넘기기": do not wait any longer.
func (r *Room) skipAwayLocked(me *Member, id string) error {
	if !me.IsHost {
		return errors.New("방장만 바로 넘길 수 있습니다")
	}
	for _, a := range r.away {
		if a.ID == id {
			if !r.moveForAwayLocked(a) {
				return errors.New("지금은 넘길 수 없습니다")
			}
			return nil
		}
	}
	return errors.New("이미 돌아왔거나 차례가 지났습니다")
}
