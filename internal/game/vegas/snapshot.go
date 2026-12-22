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

// SlotView is the dice of one number on the slot machine.
type SlotView struct {
	Face  int  `json:"face"`
	Seat  int  `json:"seat"`
	Count int  `json:"count"` // the owner's, the biggie included
	Big   bool `json:"big"`
	White int  `json:"white"`
}

// CasinoView is one casino.
type CasinoView struct {
	Num    int        `json:"num"`   // 7 = slot machine
	Notes  []int      `json:"notes"` // in $10,000, biggest first; 0 = rainbow
	Slot   []SlotView `json:"slot,omitempty"`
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
	Kick  int    `json:"kick"`
	Notes int    `json:"notes"`
	Money int    `json:"money"` // -1 = hidden
	Level int    `json:"level"` // bonus level
	Cards int    `json:"cards"` // action cards left
	Two   bool   `json:"two"`   // has to place twice next turn
	Ready bool   `json:"ready"`
}

// CardView is one of the viewer's action cards.
type CardView struct {
	ID       string `json:"id"`
	Playable bool   `json:"playable"`
}

// TargetView is a die a kicker can knock out, or one of mine to take back.
type TargetView struct {
	Casino int  `json:"casino"`
	Seat   int  `json:"seat"`
	Big    bool `json:"big"`
	Face   int  `json:"face"`
}

// PlacedView is what the current player just placed and may take back.
type PlacedView struct {
	Casino int  `json:"casino"`
	Reg    int  `json:"reg"`
	Big    bool `json:"big"`
}

// OptionView is a face the current player may place.
type OptionView struct {
	Face  int   `json:"face"`
	Reg   int   `json:"reg"`
	Big   bool  `json:"big"`
	White int   `json:"white"`
	Kick  int   `json:"kick"`
	To    []int `json:"to"` // casinos it may go to
	// Tips, only for the player to move: expected winnings this round for each
	// casino in To, in $10,000, and the best one (0 = none of this face).
	Expect []float64 `json:"expect,omitempty"`
	Best   int       `json:"best,omitempty"`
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
	Stake     int            `json:"stake"`
	Options   Options        `json:"options"`
	Players   []PlayerView   `json:"players"`
	Casinos   []CasinoView   `json:"casinos"`
	Roll      []OptionView   `json:"roll"` // dice on the table, by face
	CanReroll bool           `json:"canReroll"`
	Kicks     []TargetView   `json:"kicks,omitempty"`  // PhaseKick: what can go
	Drawn     int            `json:"drawn,omitempty"`  // PhaseNote: the note to place
	Placed    *PlacedView    `json:"placed,omitempty"` // PhaseAfter
	EarlyAt   int            `json:"earlyAt,omitempty"`
	EarlySeat int            `json:"earlySeat"`
	Cards     []CardView     `json:"cards,omitempty"` // mine
	Bonus     []int          `json:"bonus,omitempty"` // mine
	Won       []int          `json:"won,omitempty"`   // mine, this round
	Mine      []TargetView   `json:"mine,omitempty"`  // my dice on the table, while CardSkip can take one back
	Last      *move          `json:"last,omitempty"`
	Log       []string       `json:"log"`
	Finished  bool           `json:"finished"`
	Standings []StandingView `json:"standings,omitempty"`
}

// tipValues evaluates the roll once per roll, with its own random source so
// that looking at tips never changes the game's dice.
func (g *Game) tipValues() []option {
	if g.tipSeq != g.seq {
		g.tip = g.evaluate(false, mrand.New(mrand.NewSource(int64(g.seq))))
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

func viewTarget(c int, x target) TargetView {
	return TargetView{Casino: c + 1, Seat: viewSeat(x.Seat), Big: x.Big, Face: x.Face}
}

// turnView adds what the current player has to decide; everyone sees that.
func (g *Game) turnView(s *Snapshot, showTips bool) {
	switch g.phase {
	case PhaseKick:
		for _, x := range g.targets(g.just.To, nil) {
			s.Kicks = append(s.Kicks, viewTarget(g.just.To, x))
		}
	case PhaseNote:
		s.Drawn = g.drawn
	case PhaseAfter:
		reg, big := g.takeable()
		s.Placed = &PlacedView{Casino: g.just.To + 1, Reg: reg, Big: big}
	case PhasePlace:
		s.CanReroll = g.canReroll()
	}
	if g.phase != PhasePlace && g.phase != PhaseAfter {
		return
	}
	r := &g.rolled
	for f := 1; f <= Faces; f++ {
		if r.count(f) == 0 {
			continue
		}
		o := OptionView{Face: f, Reg: int(r.Reg[f-1]), Big: int(r.Big) == f, White: int(r.White[f-1]), Kick: int(r.Kick[f-1]), To: []int{}}
		if g.phase == PhasePlace {
			for _, c := range [2]int{f - 1, Slot} {
				if g.canPlace(f, c) {
					o.To = append(o.To, c+1)
				}
			}
		}
		s.Roll = append(s.Roll, o)
	}
	if g.phase != PhasePlace || !showTips || !s.IsMyTurn {
		return
	}
	tips := g.tipValues()
	best := bestOf(tips)
	for i := range s.Roll {
		o := &s.Roll[i]
		for _, t := range tips {
			if t.Face != o.Face {
				continue
			}
			o.Expect = append(o.Expect, t.Money)
			if t.Face == best.Face && t.To == best.To {
				o.Best = t.To + 1
			}
		}
	}
}

// Snapshot implements game.Game.
func (g *Game) Snapshot(viewerID string, showTips bool) any {
	me := g.seatOf(viewerID)
	done := g.phase == PhaseDone
	s := Snapshot{
		GameID: GameID, Phase: g.phase, Round: g.round, Rounds: Rounds, Starter: g.starter, Turn: -1,
		MySeat: me, Seq: g.seq, Stake: g.stake(), Options: g.opts, Roll: []OptionView{}, Last: g.last,
		EarlySeat: g.earlySeat, Log: append([]string{}, g.log...), Finished: done,
	}
	if g.earlySeat >= 0 {
		s.EarlyAt = g.earlyAt + 1
	}
	if g.playing() {
		s.Turn = g.turn
		s.IsMyTurn = me == g.turn
	}
	for i, p := range g.players {
		h := g.hand[i]
		pv := PlayerView{
			ID: p.ID, Name: p.Name, IsBot: p.IsBot, Seat: i, Reg: int(h.Reg), Big: h.Big, White: int(h.White), Kick: int(h.Kick),
			Notes: len(p.Notes), Money: -1, Level: p.Level, Cards: len(p.Cards), Two: p.Two, Ready: p.Ready,
		}
		if i == me || done {
			pv.Money = p.money()
		}
		s.Players = append(s.Players, pv)
	}
	for c := range g.notes {
		if !g.open(c) {
			continue
		}
		cv := CasinoView{Num: c + 1, Notes: append([]int{}, g.notes[c]...), Dice: []PileView{}}
		for k, d := range g.piles(c) {
			if d.Count > 0 {
				cv.Dice = append(cv.Dice, PileView{Seat: viewSeat(k), Count: int(d.Count), Big: d.Big, Power: d.power()})
			}
		}
		if c == Slot {
			for f, row := range g.slot {
				if row.Own.Count > 0 || row.White > 0 {
					cv.Slot = append(cv.Slot, SlotView{Face: f + 1, Seat: int(row.Seat), Count: int(row.Own.Count), Big: row.Own.Big, White: int(row.White)})
				}
			}
		}
		for _, l := range g.payout[c] {
			l.Seat = viewSeat(l.Seat)
			cv.Payout = append(cv.Payout, l)
		}
		s.Casinos = append(s.Casinos, cv)
	}
	g.turnView(&s, showTips)
	if me >= 0 {
		p := g.players[me]
		for _, c := range p.Cards {
			playable := g.canPlay(me, c)
			s.Cards = append(s.Cards, CardView{c, playable})
			if c == CardSkip && playable {
				for at := range g.notes {
					for _, x := range g.mine(me, at) {
						s.Mine = append(s.Mine, viewTarget(at, x))
					}
				}
			}
		}
		s.Bonus, s.Won = p.Bonus, p.Won
	}
	if done {
		for _, st := range g.Standings() {
			s.Standings = append(s.Standings, StandingView{Standing: st, ScoreLabel: moneyLabel(st.Score)})
		}
	}
	return s
}
