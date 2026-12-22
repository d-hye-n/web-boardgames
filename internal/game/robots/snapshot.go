package robots

import (
	"time"

	"webboardgames/internal/game"
)

// PlayerView is what everyone may see about a seat: chips and the best
// submitted count, never the moves before the reveal.
type PlayerView struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Seat   int    `json:"seat"`
	Chips  []int  `json:"chips"`
	Score  int    `json:"score"`
	Best   int    `json:"best,omitempty"`
	Ready  bool   `json:"ready"`
	Leader bool   `json:"leader,omitempty"`
}

// BoardView is the static board.
type BoardView struct {
	Size    int        `json:"size"`
	WallE   []int      `json:"wallE"`
	WallS   []int      `json:"wallS"`
	Diags   []Diagonal `json:"diags"`
	Targets []Target   `json:"targets"`
}

type Snapshot struct {
	Phase     string          `json:"phase"`
	Solo      bool            `json:"solo"`
	Round     int             `json:"round"`
	Total     int             `json:"total"`
	Board     BoardView       `json:"board"`
	Robots    []int           `json:"robots"` // public positions at round start
	Target    int             `json:"target"`
	Players   []PlayerView    `json:"players"`
	Log       []string        `json:"log"`
	Reveal    *Reveal         `json:"reveal,omitempty"`
	Rounds    []*Reveal       `json:"rounds,omitempty"` // every round, once the game is over
	Countdown int             `json:"countdown"`
	Finished  bool            `json:"finished"`
	Standings []game.Standing `json:"standings,omitempty"`
	Classic   bool            `json:"classic"`

	// Classic demonstration on the shared board (everyone sees it live).
	Verifier        int    `json:"verifier"` // seat, -1 = none
	VerifyBid       int    `json:"verifyBid,omitempty"`
	VerifyPos       []int  `json:"verifyPos,omitempty"`
	VerifyMoves     []Move `json:"verifyMoves"`
	VerifyLastPath  []int  `json:"verifyLastPath,omitempty"`
	VerifyLastRobot int    `json:"verifyLastRobot"`

	// Viewer's own copy (players only).
	MySeat    int    `json:"mySeat"`
	MyPos     []int  `json:"myPos,omitempty"`
	MyMoves   []Move `json:"myMoves"`
	LastPath  []int  `json:"lastPath,omitempty"`
	LastRobot int    `json:"lastRobot"`
	Reached   bool   `json:"reached"`
	MyBest    int    `json:"myBest,omitempty"`
	MyReady   bool   `json:"myReady"`
	TimeLeft  int    `json:"timeLeft"` // seconds, 0 = no clock
}

func (g *Game) Snapshot(viewerID string, _ bool) any {
	east, south := g.board.wallLists()
	s := Snapshot{
		Phase:     g.phase,
		Solo:      g.solo,
		Round:     g.round,
		Total:     g.total,
		Board:     BoardView{Size: Size, WallE: nonNil(east), WallS: nonNil(south), Diags: append([]Diagonal{}, g.board.Diags...), Targets: g.board.Targets},
		Robots:    append([]int(nil), g.robots...),
		Target:    g.cur,
		Log:       append([]string{}, g.log...),
		Reveal:    g.reveal,
		Countdown: g.opts.Countdown,
		Finished:  g.finished,
		Classic:   g.opts.Classic,
		MySeat:    -1,
		MyMoves:   []Move{},
		LastRobot: -1,

		Verifier:        g.verifier(),
		VerifyMoves:     []Move{},
		VerifyLastRobot: -1,
	}
	if v := g.verifier(); v >= 0 {
		s.VerifyBid = g.players[v].Best
		s.VerifyPos = append([]int(nil), g.vPos...)
		s.VerifyMoves = append([]Move{}, g.vMoves...)
		s.VerifyLastPath = append([]int(nil), g.vLastPath...)
		s.VerifyLastRobot = g.vLastRobot
	}
	if g.phase == PhaseReady {
		s.Target = -1 // hidden until the countdown ends
	}
	if g.reveal != nil {
		// The round's start positions, so the winning line replays from there.
		s.Robots = append([]int(nil), g.reveal.Start...)
	}
	lead := 0
	for _, p := range g.players {
		if n := len(p.Chips); n > lead {
			lead = n
		}
	}
	for _, p := range g.players {
		s.Players = append(s.Players, PlayerView{
			ID: p.ID, Name: p.Name, Seat: p.Seat, Chips: append([]int{}, p.Chips...), Score: p.Score,
			Best: p.Best, Ready: p.Ready, Leader: lead > 0 && len(p.Chips) == lead,
		})
	}
	if !g.deadline.IsZero() {
		if left := g.deadline.Sub(g.now()); left > 0 {
			s.TimeLeft = int((left + time.Second - 1) / time.Second)
		}
	}
	if g.finished {
		s.Standings = g.Standings()
		s.Rounds = g.reveals
	}
	if seat := g.seatOf(viewerID); seat >= 0 {
		p := g.players[seat]
		s.MySeat = seat
		s.MyBest = p.Best
		s.MyReady = p.Ready
		if !g.opts.Classic && (g.phase == PhaseThink || g.phase == PhaseCount) {
			s.MyPos = append([]int(nil), p.Pos...)
			s.MyMoves = append([]Move{}, p.Moves...)
			s.LastPath = append([]int(nil), p.LastPath...)
			s.LastRobot = p.LastRobot
			s.Reached = g.reached(p.Pos)
		}
	}
	return s
}

// nonNil keeps empty lists as [] in JSON so the client never sees null.
func nonNil(v []int) []int {
	if v == nil {
		return []int{}
	}
	return v
}
