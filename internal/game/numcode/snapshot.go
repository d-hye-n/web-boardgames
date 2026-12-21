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
	Last      *Guess         `json:"last,omitempty"`
	Streak    int            `json:"streak"`
	Log       []string       `json:"log"`
	Finished  bool           `json:"finished"`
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
	}
	var know knowledge
	if showTips && me >= 0 && !done {
		know = g.knowledgeOf(me)
	}
	for i, p := range g.players {
		pv := PlayerView{ID: p.ID, Name: p.Name, IsBot: p.IsBot, Seat: i, Out: p.Out, Hidden: g.hiddenCount(i), Tiles: []TileView{}}
		for k, id := range p.Row {
			tv := TileView{Color: colorOf(id), Num: -1, Revealed: g.revealed[id], Not: append([]int(nil), g.wrong[id]...)}
			if tv.Revealed || i == me || done {
				tv.Num = numOf(id)
			}
			if know != nil && i != me && !tv.Revealed {
				tv.Maybe = know.candidates(g, i, k)
			}
			pv.Tiles = append(pv.Tiles, tv)
		}
		s.Players = append(s.Players, pv)
	}
	if g.drawn >= 0 {
		d := TileView{Color: colorOf(g.drawn), Num: -1}
		if me == g.turn {
			d.Num = numOf(g.drawn)
		}
		s.Drawn = &d
	}
	if done {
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

// knowledge is the set of tiles whose place a seat knows.
type knowledge map[int]bool

func (g *Game) knowledgeOf(seat int) knowledge {
	k := knowledge{}
	for id := 0; id < NumTiles; id++ {
		if g.revealed[id] {
			k[id] = true
		}
	}
	if seat >= 0 {
		for _, id := range g.players[seat].Row {
			k[id] = true
		}
		if seat == g.turn && g.drawn >= 0 {
			k[g.drawn] = true
		}
	}
	return k
}

// candidates lists the numbers the hidden tile at players[p].Row[i] can still
// be, for someone who knows the tiles in k: its colour, the row order around
// the nearest tiles they can see, the tiles they know are elsewhere and the
// wrong guesses already made on it.
func (k knowledge) candidates(g *Game, p, i int) []int {
	row := g.players[p].Row
	id := row[i]
	c := colorOf(id)
	lo, hi := -1, 2*(MaxNum+1)
	for j := i - 1; j >= 0; j-- {
		if k[row[j]] {
			lo = sortKey(row[j]) + (i - j - 1)
			break
		}
	}
	if lo < 0 {
		lo = i - 1 // i tiles before it need i distinct smaller keys
	}
	for j := i + 1; j < len(row); j++ {
		if k[row[j]] {
			hi = sortKey(row[j]) - (j - i - 1)
			break
		}
	}
	if hi == 2*(MaxNum+1) {
		hi = 2*(MaxNum+1) - (len(row) - i - 1)
	}
	wrong := map[int]bool{}
	for _, n := range g.wrong[id] {
		wrong[n] = true
	}
	var out []int
	for n := 0; n <= MaxNum; n++ {
		t := tileID(c, n)
		key := sortKey(t)
		if key <= lo || key >= hi || wrong[n] || (k[t] && t != id) {
			continue
		}
		if k[t] && t == id {
			continue // it is known only when revealed, which callers skip
		}
		out = append(out, n)
	}
	return out
}
