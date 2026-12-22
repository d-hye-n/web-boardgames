package vegas

import (
	mrand "math/rand"

	"webboardgames/internal/game"
)

// PileView is one colour's dice on a casino. Seat -1 is the neutral dice.
type PileView struct {
	Seat  int  `json:"seat"`
	Count int  `json:"count"`
	Big   bool `json:"big"`
	Power int  `json:"power"`
}

// PayView is one pile's result in the payout. Seat -1 is the neutral dice.
type PayView = payLine

// CasinoView is one casino.
type CasinoView struct {
	Num    int        `json:"num"`
	Notes  []int      `json:"notes"` // in $10,000, biggest first
	Dice   []PileView `json:"dice"`
	Payout []PayView  `json:"payout,omitempty"` // payout phase and end only
}

// PlayerView is one seat. Money is kept face down: only the owner sees it
// before the end, everyone else just the number of notes.
type PlayerView struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	IsBot bool   `json:"isBot"`
	Seat  int    `json:"seat"`
	Reg   int    `json:"reg"`
	Big   bool   `json:"big"`
	White int    `json:"white"`
	Notes int    `json:"notes"`
	Money int    `json:"money"` // -1 = hidden
	Ready bool   `json:"ready"`
}

// OptionView is a face the current player may place.
type OptionView struct {
	Casino int  `json:"casino"`
	Reg    int  `json:"reg"`
	Big    bool `json:"big"`
	White  int  `json:"white"`
	// Tips, only for the player to move.
	Expect *float64 `json:"expect,omitempty"` // expected winnings this round, in $10,000
	Best   bool     `json:"best,omitempty"`
}

// StandingView adds the money label to the shared result table.
type StandingView struct {
	game.Standing
	ScoreLabel string `json:"scoreLabel"`
}

// Snapshot is the per-viewer state.
type Snapshot struct {
	GameID    string         `json:"gameId"`
	Phase     string         `json:"phase"`
	Round     int            `json:"round"`
	Rounds    int            `json:"rounds"`
	Starter   int            `json:"starter"`
	Turn      int            `json:"turn"` // -1 outside a turn
	MySeat    int            `json:"mySeat"`
	IsMyTurn  bool           `json:"isMyTurn"`
	Seq       int            `json:"seq"`
	Options   Options        `json:"options"`
	Players   []PlayerView   `json:"players"`
	Casinos   []CasinoView   `json:"casinos"`
	Roll      []OptionView   `json:"roll"` // dice on the table, by face
	Last      *move          `json:"last,omitempty"`
	Log       []string       `json:"log"`
	Finished  bool           `json:"finished"`
	Standings []StandingView `json:"standings,omitempty"`
}

// tipValues evaluates the roll once per roll, with its own random source so
// that looking at tips never changes the game's dice.
func (g *Game) tipValues() []optionValue {
	if g.tipSeq != g.seq {
		g.tip = g.evaluate(hardSims, mrand.New(mrand.NewSource(int64(g.seq))))
		g.tipSeq = g.seq
	}
	return g.tip
}

func viewSeat(s int) int {
	if s == Neutral {
		return -1
	}
	return s
}

// Snapshot implements game.Game.
func (g *Game) Snapshot(viewerID string, showTips bool) any {
	me := g.seatOf(viewerID)
	done := g.phase == PhaseDone
	s := Snapshot{
		GameID: GameID, Phase: g.phase, Round: g.round, Rounds: Rounds, Starter: g.starter, Turn: -1,
		MySeat: me, Seq: g.seq, Options: g.opts, Roll: []OptionView{}, Last: g.last,
		Log: append([]string{}, g.log...), Finished: done,
	}
	if g.playing() {
		s.Turn = g.turn
		s.IsMyTurn = me == g.turn
	}
	for i, p := range g.players {
		pv := PlayerView{
			ID: p.ID, Name: p.Name, IsBot: p.IsBot, Seat: i, Reg: p.Reg, Big: p.Big, White: p.White,
			Notes: len(p.Notes), Money: -1, Ready: p.Ready,
		}
		if i == me || done {
			pv.Money = p.money()
		}
		s.Players = append(s.Players, pv)
	}
	for i, c := range g.casinos {
		cv := CasinoView{Num: i + 1, Notes: append([]int{}, c.Notes...), Dice: []PileView{}}
		for k, d := range c.Dice {
			if d.Count > 0 {
				cv.Dice = append(cv.Dice, PileView{Seat: viewSeat(k), Count: d.Count, Big: d.Big, Power: d.power()})
			}
		}
		for _, l := range g.payout[i] {
			l.Seat = viewSeat(l.Seat)
			cv.Payout = append(cv.Payout, l)
		}
		s.Casinos = append(s.Casinos, cv)
	}
	if g.phase == PhasePlace {
		for f := 1; f <= Faces; f++ {
			if g.rolled.count(f) > 0 {
				s.Roll = append(s.Roll, OptionView{Casino: f, Reg: g.rolled.Reg[f-1], Big: g.rolled.Big == f, White: g.rolled.White[f-1]})
			}
		}
		if showTips && s.IsMyTurn {
			tips := g.tipValues()
			best := bestOf(tips)
			for i := range s.Roll {
				m := tips[i].Money
				s.Roll[i].Expect = &m
				s.Roll[i].Best = tips[i].Face == best
			}
		}
	}
	if done {
		for _, st := range g.Standings() {
			s.Standings = append(s.Standings, StandingView{Standing: st, ScoreLabel: moneyLabel(st.Score)})
		}
	}
	return s
}
