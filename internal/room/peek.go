package room

import (
	"errors"
	"strings"
)

// Peek lets the site's owner watch a room without being in it: a peeker is no
// member, so it takes no seat, is on no list and nobody is told. It sees what the
// member with the ID as sees, or without one what a spectator sees. The caller has checked that c is the owner, and must not pass
// messages of c to HandleMessage.
func (m *Manager) Peek(c *Client, code, as string) error {
	m.stopPeek(c)
	r := m.getRoom(strings.ToUpper(strings.TrimSpace(code)))
	if r == nil {
		return errors.New("해당 코드의 방을 찾을 수 없습니다")
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.closed {
		return errors.New("해당 코드의 방을 찾을 수 없습니다")
	}
	if r.peekers == nil {
		r.peekers = map[*Client]string{}
	}
	r.peekers[c] = as
	c.peeking = r
	r.sendStateLocked([]*Member{r.peekerLocked(c)})
	return nil
}

func (m *Manager) stopPeek(c *Client) {
	r := c.peeking
	if r == nil {
		return
	}
	r.mu.Lock()
	c.peeking = nil
	delete(r.peekers, c)
	r.mu.Unlock()
}

// peekerLocked is a stand-in for the member whose view c gets.
func (r *Room) peekerLocked(c *Client) *Member {
	if as := r.findByIDLocked(r.peekers[c]); as != nil {
		return &Member{ID: as.ID, Spectator: as.Spectator, client: c}
	}
	return &Member{ID: c.ID, Spectator: true, client: c}
}

// listenersLocked is everyone who gets the room's messages.
func (r *Room) listenersLocked() []*Member {
	out := make([]*Member, 0, len(r.members)+len(r.peekers))
	for _, mem := range r.members {
		if !mem.IsBot && mem.Connected && mem.client != nil {
			out = append(out, mem)
		}
	}
	for c := range r.peekers {
		out = append(out, r.peekerLocked(c))
	}
	return out
}

// closeLocked marks the room as deleted and sends peekers away.
func (r *Room) closeLocked() {
	r.closed = true
	for c := range r.peekers {
		c.send(map[string]any{"type": "left_room"})
	}
	r.peekers = nil
}
