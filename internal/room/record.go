package room

import (
	"sort"
)

// RecordEntry is one player's wins in this room, over every game played there.
type RecordEntry struct {
	ID       string `json:"id,omitempty"` // the member, while in the room
	Name     string `json:"name"`
	IsBot    bool   `json:"isBot,omitempty"`
	BotLevel string `json:"botLevel,omitempty"`
	Wins     int    `json:"wins"`
	Games    int    `json:"games"`
}

// recordKey finds a member again: people by their session, so leaving and
// coming back keeps the wins, and bots by name and level.
func recordKey(m *Member) string {
	if m.IsBot {
		return "bot:" + m.Name + ":" + m.BotLevel
	}
	return "human:" + m.Token
}

// recordMatchLocked adds the finished match. Everyone on rank 1 won, except
// when nobody is below them: that is a draw. Playing alone does not count.
func (r *Room) recordMatchLocked() {
	if r.engine == nil {
		return
	}
	standings := r.engine.Standings()
	if len(standings) < 2 || len(r.seatNames) == 1 { // one seat: SETI ranks its rival too
		return
	}
	draw := true
	for _, st := range standings {
		draw = draw && st.Rank == 1
	}
	if r.record == nil {
		r.record = map[string]*RecordEntry{}
	}
	r.matches++
	for _, st := range standings {
		mem := r.findByIDLocked(st.PlayerID)
		if mem == nil {
			continue
		}
		e := r.record[recordKey(mem)]
		if e == nil {
			e = &RecordEntry{IsBot: mem.IsBot}
			r.record[recordKey(mem)] = e
		}
		e.Name, e.BotLevel = mem.Name, mem.BotLevel
		e.Games++
		if st.Rank == 1 && !draw {
			e.Wins++
		}
	}
}

// recordLocked lists the record, most wins first. Session tokens stay out.
func (r *Room) recordLocked() []RecordEntry {
	here := map[string]*Member{}
	for _, m := range r.members {
		here[recordKey(m)] = m
	}
	out := make([]RecordEntry, 0, len(r.record))
	for key, e := range r.record {
		cp := *e
		if m := here[key]; m != nil {
			cp.ID, cp.Name = m.ID, m.Name
		}
		out = append(out, cp)
	}
	sort.Slice(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if a.Wins != b.Wins {
			return a.Wins > b.Wins
		}
		if a.Games != b.Games {
			return a.Games < b.Games
		}
		return a.Name < b.Name
	})
	return out
}
