package room

import (
	"fmt"
	"time"
)

// A room keeps its host this long after their connection dropped, so that a
// phone that slept or a reloaded page does not cost them the room. A match goes
// on without the host; between matches everybody waits for them.
const (
	hostGracePlaying = time.Minute
	hostGraceIdle    = 30 * time.Second
)

// ensureHostLocked passes the room on when the host is gone: to whoever has been
// here longest among the people still connected. A host who pressed "나가기" is
// gone at once, one who lost the connection only after a while. It runs on every
// broadcast, so leaving, coming back and the end of a match are all covered.
func (r *Room) ensureHostLocked() {
	if r.hostTimer != nil {
		r.hostTimer.Stop()
		r.hostTimer = nil
	}
	r.hostAwayUntil = 0
	host := r.findByIDLocked(r.hostID)
	if host == nil || !host.Connected {
		next := r.nextHostLocked()
		if next == nil {
			return // nobody is here; whoever comes first settles it
		}
		if host != nil && !host.left {
			grace := r.hostGraceIdle
			if r.status == "playing" {
				grace = r.hostGracePlaying
			}
			until := host.offlineSince.Add(grace)
			if wait := time.Until(until); wait > 0 {
				r.hostAwayUntil = until.UnixMilli()
				r.hostTimer = time.AfterFunc(wait, func() {
					r.mu.Lock()
					defer r.mu.Unlock()
					if !r.closed {
						r.broadcastLocked()
					}
				})
				return
			}
		}
		host = next
		r.hostID = host.ID
		r.addSystemChatLocked(fmt.Sprintf("👑 %s님이 방장이 되었습니다.", host.Name))
	}
	for _, mem := range r.members {
		mem.IsHost = mem == host
	}
	host.Ready = true
}

func (r *Room) nextHostLocked() *Member {
	var next *Member
	for _, mem := range r.members {
		if !mem.IsBot && mem.Connected && (next == nil || mem.joinedAt.Before(next.joinedAt)) {
			next = mem
		}
	}
	return next
}
