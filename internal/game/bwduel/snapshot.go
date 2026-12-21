package bwduel

import (
	"encoding/json"

	"webboardgames/internal/game"
)

// RoundView is one played round as a viewer sees it.
type RoundView struct {
	No     int    `json:"no"`
	Leader int    `json:"leader"`
	Colors [2]int `json:"colors"`
	Tiles  [2]int `json:"tiles"` // -1 = number hidden from this viewer
	Winner int    `json:"winner"`
	Maybe  []int  `json:"maybe,omitempty"` // tip: what the opponent's tile could have been
}

// PlayerView is one seat.
type PlayerView struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	IsBot bool   `json:"isBot"`
	Seat  int    `json:"seat"`
	Wins  int    `json:"wins"`
	Black int    `json:"black"` // tiles left by colour
	White int    `json:"white"`
	Hand  []int  `json:"hand"` // numbers, only for the owner (and everyone at the end)
}

// Prob is a number with a probability.
type Prob struct {
	N int     `json:"n"`
	P float64 `json:"p"`
}

// Tip is the viewer's deduction about the opponent.
type Tip struct {
	LeadMaybe []Prob `json:"leadMaybe,omitempty"` // the face-down lead I must answer
	Holds     []Prob `json:"holds"`               // tiles the opponent may still hold
}

// Snapshot is the per-viewer state.
type Snapshot struct {
	GameID    string          `json:"gameId"`
	Phase     string          `json:"phase"`
	Round     int             `json:"round"`
	Leader    int             `json:"leader"`
	Actor     int             `json:"actor"`
	MySeat    int             `json:"mySeat"`
	LeadColor int             `json:"leadColor"` // -1 unless a lead is waiting for an answer
	Players   []PlayerView    `json:"players"`
	History   []RoundView     `json:"history"`
	Tip       *Tip            `json:"tip,omitempty"`
	Log       []string        `json:"log"`
	Finished  bool            `json:"finished"`
	Standings []game.Standing `json:"standings,omitempty"`
}

// Snapshot implements game.Game.
func (g *Game) Snapshot(viewerID string, showTips bool) any {
	me := g.seatOf(viewerID)
	done := g.phase == PhaseDone
	s := Snapshot{
		GameID: GameID, Phase: g.phase, Round: len(g.history) + 1, Leader: g.leader, Actor: g.actor(),
		MySeat: me, LeadColor: -1, History: []RoundView{}, Log: append([]string{}, g.log...), Finished: done,
	}
	if done {
		s.Round = len(g.history)
		s.Actor = -1
		s.Standings = g.Standings()
	}
	if g.phase == PhaseFollow {
		s.LeadColor = colorOf(g.leadTile)
	}
	for i, p := range g.p {
		pv := PlayerView{ID: p.ID, Name: p.Name, IsBot: p.IsBot, Seat: i, Wins: p.Wins, Hand: []int{}}
		for n := 1; n <= NumTiles; n++ {
			if !p.Hand[n] {
				continue
			}
			if colorOf(n) == Black {
				pv.Black++
			} else {
				pv.White++
			}
			if i == me || done {
				pv.Hand = append(pv.Hand, n)
			}
		}
		s.Players = append(s.Players, pv)
	}
	var inf *inference
	if showTips && me >= 0 && !done {
		x := g.infer(me)
		inf = &x
	}
	for r, h := range g.history {
		rv := RoundView{No: r + 1, Leader: h.Leader, Winner: h.Winner, Tiles: [2]int{-1, -1}}
		for k := 0; k < 2; k++ {
			rv.Colors[k] = colorOf(h.Tiles[k])
			if k == me || done {
				rv.Tiles[k] = h.Tiles[k]
			}
		}
		if inf != nil {
			rv.Maybe = possible(inf.past[r])
		}
		s.History = append(s.History, rv)
	}
	if inf != nil && inf.worlds > 0 {
		t := &Tip{Holds: []Prob{}}
		for n := 1; n <= NumTiles; n++ {
			if inf.holds[n] > 0 {
				t.Holds = append(t.Holds, Prob{n, float64(inf.holds[n]) / float64(inf.worlds)})
			}
		}
		if s.LeadColor >= 0 && g.leader != me {
			for n := 1; n <= NumTiles; n++ {
				if inf.pending[n] > 0 {
					t.LeadMaybe = append(t.LeadMaybe, Prob{n, float64(inf.pending[n]) / float64(inf.worlds)})
				}
			}
		}
		s.Tip = t
	}
	return s
}

// Bot tuning (see TestCompareBots): a hard bot's leads are drawn with this
// softmax temperature over its winning chances (about a quarter of its leads
// are not its top pick, for a 1–4 point cost), and an easy bot plays any
// tile this often, which keeps it as strong as before but much harder for
// a reader to exploit.
const (
	hardLeadTemp = 0.04
	easyBluff    = 0.5
)

// BotAction implements game.Game. Hard bots use brain.go (look-ahead on the
// chance to win the match, plausibility-weighted inference); easy bots use
// the simple rule below, with random bluffs mixed in.
func (g *Game) BotAction(playerID string) (game.Action, bool) {
	me := g.seatOf(playerID)
	if me < 0 || g.phase == PhaseDone || me != g.actor() {
		return game.Action{}, false
	}
	tile := 0
	switch {
	case g.p[me].Hard:
		tile = g.smartTile(me, true, hardLeadTemp)
	case g.p[me].IsBot && g.rng.Float64() < easyBluff:
		var legal []int
		for n := 1; n <= NumTiles; n++ {
			if g.p[me].Hand[n] {
				legal = append(legal, n)
			}
		}
		tile = legal[g.rng.Intn(len(legal))]
	default:
		tile = g.simpleTile(me)
	}
	if tile == 0 {
		return game.Action{}, false
	}
	b, _ := json.Marshal(map[string]int{"tile": tile})
	return game.Action{Type: "play", Payload: b}, true
}

// simpleTile is the easy rule: follow by winning cheaply when likely, else
// throwing a small tile; lead by a rough chance to win minus the tile's
// worth, with noise.
func (g *Game) simpleTile(me int) int {
	inf := g.infer(me)
	best, bestV := 0, -1e9
	for t := 1; t <= NumTiles; t++ {
		if !g.p[me].Hand[t] {
			continue
		}
		var v float64
		if g.phase == PhaseFollow {
			// Win cheaply when it is safe, otherwise throw a small tile away.
			var win, tie int
			for n := 1; n <= NumTiles; n++ {
				if n < t {
					win += inf.pending[n]
				} else if n == t {
					tie += inf.pending[n]
				}
			}
			w := float64(inf.worlds)
			v = float64(win)/w + 0.4*float64(tie)/w - 0.045*float64(t)
		} else {
			// Lead: rough chance the answer is smaller, minus the tile's
			// worth, with noise so the leads are hard to read.
			var lower, all int
			for n := 1; n <= NumTiles; n++ {
				all += inf.holds[n]
				if n < t {
					lower += inf.holds[n]
				}
			}
			v = float64(lower)/float64(max(all, 1))*0.6 - 0.06*float64(t) + g.rng.Float64()*0.45
		}
		if v > bestV || (v == bestV && g.rng.Intn(2) == 0) {
			best, bestV = t, v
		}
	}
	return best
}

// TimeoutAction implements game.TimeoutHandler.
func (g *Game) TimeoutAction(playerID string) (game.Action, bool) { return g.BotAction(playerID) }
