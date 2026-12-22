package onenight

import (
	"fmt"
	"strings"
)

// Beat is one moment of the match with the table as it lay right after it.
// Beats are sent only when the game is over; the screen plays them one by one,
// moving the cards from where the beat before left them.
type Beat struct {
	Kind    string   `json:"kind"` // deal | wake | act | mark | vote | turned | saved | death | end
	Icon    string   `json:"icon"`
	Text    string   `json:"text"`
	Seats   []int    `json:"seats,omitempty"` // who did it
	At      []int    `json:"at,omitempty"`    // positions it was done to
	Pos     []int    `json:"pos"`             // position -> card
	Roles   []string `json:"roles"`           // card -> role it counts as
	Marks   []string `json:"marks,omitempty"` // seat -> mark (vampire mode)
	Arts    []string `json:"arts"`            // seat -> artifact name, or ""
	Shields []int    `json:"shields,omitempty"`
}

// beat keeps one moment. text starts with an icon and a space.
func (g *Game) beat(kind string, seats, at []int, text string) {
	b := Beat{Kind: kind, Seats: append([]int(nil), seats...), At: append([]int(nil), at...), Pos: append([]int(nil), g.pos...)}
	b.Icon, b.Text, _ = strings.Cut(text, " ")
	for _, c := range g.cards {
		b.Roles = append(b.Roles, c.eff())
	}
	for _, p := range g.players {
		if g.vampMode {
			b.Marks = append(b.Marks, p.Mark)
		}
		b.Arts = append(b.Arts, artifactNames[p.Artifact])
		if g.shields[p.Seat] {
			b.Shields = append(b.Shields, p.Seat)
		}
	}
	g.beats = append(g.beats, b)
}

// record keeps what one player did at night, and to which positions.
func (g *Game) record(seat int, at []int, text string) {
	g.beat("act", []int{seat}, at, text)
}

// learn tells an actor something and keeps it as what they did.
func (g *Game) learn(a *actState, at []int, text string) {
	p := g.players[a.seat]
	p.addClue(text)
	icon, rest, _ := strings.Cut(text, " ")
	g.record(a.seat, at, fmt.Sprintf("%s %s(%s): %s", icon, p.Name, roleMeta(a.role).Name, rest))
}

// recordIdle keeps that a player had a turn and did nothing with it.
func (g *Game) recordIdle(a *actState, why string) {
	m := roleMeta(a.role)
	g.record(a.seat, nil, fmt.Sprintf("%s %s(%s): %s", m.Icon, g.players[a.seat].Name, m.Name, why))
}

func (g *Game) names(seats []int) string {
	var out []string
	for _, s := range seats {
		out = append(out, g.players[s].Name)
	}
	return joinNames(out)
}

// recordGroup keeps who woke up together.
func (g *Game) recordGroup(role string) {
	if len(g.order) == 0 {
		return
	}
	m := roleMeta(role)
	text := fmt.Sprintf("%s %s들이 서로를 확인: %s", m.Icon, m.Name, g.names(g.order))
	if len(g.order) == 1 {
		text = fmt.Sprintf("%s 혼자 깨어난 %s: %s", m.Icon, m.Name, g.names(g.order))
	}
	var asleep []int
	if role == RoleWerewolf {
		if asleep = g.dreamWolves(-1); len(asleep) > 0 {
			text += " · 잠자는 늑대인간: " + g.names(asleep)
		}
	}
	g.beat("wake", g.order, asleep, text)
}
