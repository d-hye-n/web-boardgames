package room

import "sort"

// RoomSummary is one row of the public room list on the home screen.
type RoomSummary struct {
	Code       string `json:"code"`
	GameID     string `json:"gameId"`
	GameName   string `json:"gameName"`
	HostName   string `json:"hostName"`
	Players    int    `json:"players"` // seated, bots included
	Bots       int    `json:"bots"`
	MaxPlayers int    `json:"maxPlayers"`
	Spectators int    `json:"spectators"` // connected watchers waiting for the next match
	Status     string `json:"status"`     // "lobby" | "playing" | "finished"
}

var statusOrder = map[string]int{"lobby": 0, "playing": 1, "finished": 2}

// ListRooms returns every room that still has a connected person, waiting
// rooms first and then the most recently active.
func (m *Manager) ListRooms() []RoomSummary {
	m.mu.RLock()
	rooms := make([]*Room, 0, len(m.rooms))
	for _, r := range m.rooms {
		rooms = append(rooms, r)
	}
	m.mu.RUnlock()

	type row struct {
		sum    RoomSummary
		active int64
	}
	rows := make([]row, 0, len(rooms))
	for _, r := range rooms {
		r.mu.Lock()
		s := RoomSummary{
			Code:       r.code,
			GameID:     r.gameDef.ID,
			GameName:   r.gameDef.Subtitle,
			MaxPlayers: r.maxPlayers,
			Status:     r.status,
		}
		online := false
		for _, mem := range r.members {
			if !mem.IsBot && mem.Connected {
				online = true
			}
			if mem.IsHost {
				s.HostName = mem.Name
			}
			switch {
			case mem.Spectator:
				if mem.Connected {
					s.Spectators++
				}
			case mem.IsBot:
				s.Players++
				s.Bots++
			default:
				s.Players++
			}
		}
		active := r.lastActive.UnixNano()
		r.mu.Unlock()
		if online {
			rows = append(rows, row{s, active})
		}
	}
	sort.Slice(rows, func(i, j int) bool {
		oi, oj := statusOrder[rows[i].sum.Status], statusOrder[rows[j].sum.Status]
		if oi != oj {
			return oi < oj
		}
		return rows[i].active > rows[j].active
	})
	out := make([]RoomSummary, len(rows))
	for i, rw := range rows {
		out[i] = rw.sum
	}
	return out
}
