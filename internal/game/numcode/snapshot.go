package numcode

import (
	"webboardgames/internal/game"
)

// TileView is one tile as a viewer sees it.
type TileView struct {
	Color    int   `json:"color"`
	Num      int   `json:"num"` // -1 = hidden from this viewer
	Revealed bool  `json:"revealed"`
	Not      []int `json:"not,omitempty"`   // numbers already guessed wrong
	Maybe    []int `json:"maybe,omitempty"` // tip: numbers still possible for me
	Pct      []int `json:"pct,omitempty"`   // tip: their chances (%), same order
}

// PlayerView is one seat.
type PlayerView struct {
	ID     string     `json:"id"`
	Name   string     `json:"name"`
	IsBot  bool       `json:"isBot"`
	Seat   int        `json:"seat"`
	Tiles  []TileView `json:"tiles"`
	Hidden int        `json:"hidden"`
	Out    bool       `json:"out"`
}

// StandingView adds a label for the result screen.
type StandingView struct {
	game.Standing
	ScoreLabel string `json:"scoreLabel"`
}

// GuessReview is one guess with the tile's true number.
type GuessReview struct {
	Seat   int `json:"seat"`
	Target int `json:"target"`
	Color  int `json:"color"`
	Num    int `json:"num"`
	Real   int `json:"real"`
}

// Snapshot is the per-viewer state.
type Snapshot struct {
	GameID    string         `json:"gameId"`
	Phase     string         `json:"phase"`
	Turn      int            `json:"turn"`
	MySeat    int            `json:"mySeat"`
	Players   []PlayerView   `json:"players"`
	PoolBlack int            `json:"poolBlack"`
	PoolWhite int            `json:"poolWhite"`
	Drawn     *TileView      `json:"drawn,omitempty"` // colour public, number only for its owner
	NeedSlot  bool           `json:"needSlot"`        // I hold a drawn joker and stopping/placing needs its gap
	Jokers    bool           `json:"jokers"`
	Hold      []TileView     `json:"hold,omitempty"` // arrange phase: my dealt jokers to place
	Last      *Guess         `json:"last,omitempty"`
	Streak    int            `json:"streak"`
	Log       []string       `json:"log"`
	Finished  bool           `json:"finished"`
	Review    []GuessReview  `json:"review,omitempty"`
	Standings []StandingView `json:"standings,omitempty"`
}

// Snapshot implements game.Game.
func (g *Game) Snapshot(viewerID string, showTips bool) any {
	me := g.seatOf(viewerID)
	done := g.phase == PhaseDone
	s := Snapshot{
		GameID: GameID, Phase: g.phase, Turn: g.turn, MySeat: me,
		PoolBlack: g.poolCount(Black), PoolWhite: g.poolCount(White),
		Last: g.last, Streak: g.streak, Log: append([]string{}, g.log...), Finished: done,
		Jokers: g.opts.Jokers,
	}
	var know []rowProbs
	arranging := g.phase == PhaseArrange
	if showTips && me >= 0 && !done && !arranging {
		know = g.beliefs(me)
	}
	for i, p := range g.players {
		pv := PlayerView{ID: p.ID, Name: p.Name, IsBot: p.IsBot, Seat: i, Out: p.Out, Hidden: g.hiddenCount(i) + len(p.Hold), Tiles: []TileView{}}
		if arranging && i != me {
			// Rows are shown once everyone has placed their jokers: an
			// unplaced joker would give itself away.
			s.Players = append(s.Players, pv)
			continue
		}
		if arranging {
			for _, id := range p.Hold {
				s.Hold = append(s.Hold, TileView{Color: colorOf(id), Num: numOf(id)})
			}
		}
		for k, id := range p.Row {
			tv := TileView{Color: colorOf(id), Num: -1, Revealed: g.revealed[id], Not: append([]int(nil), g.wrong[id]...)}
			if tv.Revealed || i == me || done {
				tv.Num = numOf(id)
			}
			if know != nil && i != me && !tv.Revealed {
				tv.Maybe, tv.Pct = maybeOf(know[i][k])
			}
			pv.Tiles = append(pv.Tiles, tv)
		}
		s.Players = append(s.Players, pv)
	}
	if g.drawn >= 0 {
		d := TileView{Color: colorOf(g.drawn), Num: -1, Revealed: g.revealed[g.drawn]}
		if me == g.turn || d.Revealed {
			d.Num = numOf(g.drawn)
		}
		if me == g.turn {
			s.NeedSlot = isJoker(g.drawn) && (g.phase == PhaseDecide || g.phase == PhasePlace)
		}
		s.Drawn = &d
	}
	if done {
		s.Review = g.review
		for _, st := range g.Standings() {
			label := "🏆 생존"
			if st.Rank > 1 {
				label = "탈락"
			}
			s.Standings = append(s.Standings, StandingView{Standing: st, ScoreLabel: label})
		}
	}
	return s
}

// maybeOf lists the numbers (JokerNum last) a slot can still be, with their
// chances in whole percent.
func maybeOf(p [numKinds]float64) (nums, pct []int) {
	for n := 0; n < numKinds; n++ {
		if p[n] > 1e-6 {
			nums = append(nums, n)
			pct = append(pct, int(p[n]*100+0.5))
		}
	}
	return nums, pct
}
