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
	NeedSlot  bool           `json:"needSlot"`        // I drew a joker and must pick its place with my first guess
	Jokers    bool           `json:"jokers"`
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
		Jokers: g.opts.Jokers,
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
			s.NeedSlot = isJoker(g.drawn) && g.slot < 0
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

// unknownJokers counts the jokers in play whose place k does not know.
func (k knowledge) unknownJokers(g *Game) int {
	if !g.opts.Jokers {
		return 0
	}
	n := 0
	for c := Black; c <= White; c++ {
		if !k[tileID(c, JokerNum)] {
			n++
		}
	}
	return n
}

// candidates lists the numbers (JokerNum for a joker) the hidden tile at
// players[p].Row[i] can still be, for someone who knows the tiles in k: its
// colour, the order of the numbered tiles around it they can see, the tiles
// they know are elsewhere and the wrong guesses already made on it. Hidden
// tiles in between that might be jokers do not push the bounds.
func (k knowledge) candidates(g *Game, p, i int) []int {
	row := g.players[p].Row
	id := row[i]
	c := colorOf(id)
	uj := k.unknownJokers(g)
	const top = 2 * (MaxNum + 1)
	lo, hidden, found := 0, 0, false
	for j := i - 1; j >= 0; j-- {
		if k[row[j]] {
			if isJoker(row[j]) {
				continue
			}
			lo, found = sortKey(row[j]), true
			break
		}
		hidden++
	}
	inc := max(hidden-uj, 0)
	if found {
		lo += inc
	} else {
		lo = inc - 1 // that many numbered tiles before it need smaller keys
	}
	hi := top
	hidden, found = 0, false
	for j := i + 1; j < len(row); j++ {
		if k[row[j]] {
			if isJoker(row[j]) {
				continue
			}
			hi, found = sortKey(row[j]), true
			break
		}
		hidden++
	}
	inc = max(hidden-uj, 0)
	if found {
		hi -= inc
	} else {
		hi = top - inc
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
	if g.opts.Jokers && !wrong[JokerNum] && !k[tileID(c, JokerNum)] {
		out = append(out, JokerNum)
	}
	return out
}
