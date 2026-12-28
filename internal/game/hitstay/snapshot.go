package hitstay

import (
	"fmt"
	"math"
	"slices"

	"webboardgames/internal/game"
)

// CardView is one card. V is 0 for a card the viewer may not see: no card has
// that value.
type CardView struct {
	V    int  `json:"v"`
	Open bool `json:"open,omitempty"` // everyone sees it
	Hit  bool `json:"hit,omitempty"`
}

// PlayerView is one seat.
type PlayerView struct {
	ID     string     `json:"id"`
	Name   string     `json:"name"`
	IsBot  bool       `json:"isBot"`
	Seat   int        `json:"seat"`
	Chips  int        `json:"chips"`
	Out    bool       `json:"out"`
	Cards  []CardView `json:"cards"`
	Picked bool       `json:"picked"` // has chosen the card to turn up
	Folded bool       `json:"folded"`
	Stayed bool       `json:"stayed"`
	Bet    int        `json:"bet"`
	Paid   int        `json:"paid"`
	Did    string     `json:"did"`
	Seen   int        `json:"seen"`            // sum of the open cards
	Total  *int       `json:"total,omitempty"` // of all cards, if the viewer sees them
	Result string     `json:"result,omitempty"`
	Net    int        `json:"net"`
	Ready  bool       `json:"ready"`
}

// TipView is the chance to win, in percent, if the hand is played on well.
type TipView struct {
	Win  float64 `json:"win"`
	Fair float64 `json:"fair"` // what calling costs of the pot: worth it above this
	Stay float64 `json:"stay"` // draw phase
	Hit  float64 `json:"hit"`
	Safe float64 `json:"safe"` // the next card does not pass the limit
}

// StandingView adds the chips label to the shared result table.
type StandingView struct {
	game.Standing
	ScoreLabel string `json:"scoreLabel"`
}

// Snapshot is the per-viewer state.
type Snapshot struct {
	GameID    string         `json:"gameId"`
	Phase     string         `json:"phase"`
	Round     int            `json:"round"`
	Rounds    int            `json:"rounds"` // 0 = no end
	Rise      int            `json:"rise"`
	Options   Options        `json:"options"`
	Limit     int            `json:"limit"`
	Ante      int            `json:"ante"`
	Pot       int            `json:"pot"`
	High      int            `json:"high"`
	Cap       int            `json:"cap"`
	Players   []PlayerView   `json:"players"`
	First     int            `json:"first"`
	Turn      int            `json:"turn"`
	MySeat    int            `json:"mySeat"`
	IsMyTurn  bool           `json:"isMyTurn"`
	Seq       int            `json:"seq"`
	DeckLeft  int            `json:"deckLeft"`
	Shown     bool           `json:"shown"`
	Tip       *TipView       `json:"tip,omitempty"`
	Say       string         `json:"say"`
	Log       []string       `json:"log"`
	Finished  bool           `json:"finished"`
	Standings []StandingView `json:"standings,omitempty"`
}

func percent(x float64) float64 { return math.Round(1000*x) / 10 }

func (g *Game) tip(s int) *TipView {
	f := g.field(s)
	best, stay, hit := f.value(shares(f.spreads(true, nil)), f.mine)
	t := &TipView{Win: percent(best), Stay: percent(stay), Hit: percent(hit)}
	if g.betting() {
		cost := float64(max(f.high, 1) - f.bet)
		t.Fair = percent(cost / (float64(f.pot) + cost))
	}
	for v := -1; v <= 7; v++ {
		if v <= f.mine.gap {
			t.Safe += f.pool.n[v+1] / f.pool.all
		}
	}
	t.Safe = percent(t.Safe)
	return t
}

// Snapshot implements game.Game.
func (g *Game) Snapshot(viewerID string, showTips bool) any {
	me := g.seatOf(viewerID)
	s := Snapshot{
		GameID: GameID, Phase: g.phase, Round: g.round, Rounds: g.opts.Rounds, Rise: g.opts.rise(), Options: g.opts, Limit: g.limit, Ante: g.ante, Pot: g.pot,
		High: g.high(), Cap: max(0, g.cap()), First: g.first, Turn: g.turn, MySeat: me, IsMyTurn: me >= 0 && me == g.turn, Seq: g.seq,
		DeckLeft: len(g.deck), Shown: g.shown, Say: g.say, Log: slices.Clone(g.log), Finished: g.phase == PhaseDone,
	}
	for i, p := range g.players {
		pv := PlayerView{ID: p.ID, Name: p.Name, IsBot: p.IsBot, Seat: i, Chips: p.Chips, Out: p.Out, Cards: []CardView{}, Picked: p.Open >= 0,
			Folded: p.Folded, Stayed: p.Stayed, Bet: p.Bet, Paid: p.Paid, Did: p.Did, Result: p.Result, Net: p.Net, Ready: p.Ready || p.IsBot || p.Out}
		all := true
		for j, c := range p.Cards {
			// The picks are turned over together.
			open := j >= handSize || j == p.Open && g.phase != PhaseOpen || g.shown && !p.Folded
			v := CardView{V: c, Open: open, Hit: j >= handSize}
			if open {
				pv.Seen += c
			} else if i != me {
				v.V, all = 0, false
			}
			pv.Cards = append(pv.Cards, v)
		}
		if all && len(p.Cards) > 0 {
			t := sum(p.Cards)
			pv.Total = &t
		}
		s.Players = append(s.Players, pv)
	}
	if showTips && me >= 0 && g.players[me].live() && (g.betting() || g.phase == PhaseDraw) {
		s.Tip = g.tip(me)
	}
	if s.Finished {
		for _, st := range g.Standings() {
			s.Standings = append(s.Standings, StandingView{Standing: st, ScoreLabel: fmt.Sprintf("칩 %d개", st.Score)})
		}
	}
	return s
}
