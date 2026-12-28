package blackjack

import (
	"fmt"
	"math"
	mrand "math/rand"
	"slices"

	"webboardgames/internal/game"
)

// HandView is one hand on the table.
type HandView struct {
	Cards   []int8 `json:"cards"` // 0–51, -1 = face down
	Total   int    `json:"total"`
	Soft    bool   `json:"soft"`
	Bet     int    `json:"bet,omitempty"`
	Doubled bool   `json:"doubled,omitempty"`
	Natural bool   `json:"natural,omitempty"`
	Done    bool   `json:"done,omitempty"`
	GaveUp  bool   `json:"gaveUp,omitempty"`
	Result  string `json:"result,omitempty"` // payout and end only
	Net     int    `json:"net,omitempty"`
}

// PlayerView is one seat.
type PlayerView struct {
	ID       string     `json:"id"`
	Name     string     `json:"name"`
	IsBot    bool       `json:"isBot"`
	Seat     int        `json:"seat"`
	Chips    int        `json:"chips"`
	Borrowed int        `json:"borrowed"`
	Score    int        `json:"score"` // chips on the table included
	Out      bool       `json:"out"`
	Placed   bool       `json:"placed"`
	Bet      int        `json:"bet"` // 0 while it is secret
	Insured  int        `json:"insured"`
	Asked    bool       `json:"asked"`
	Hands    []HandView `json:"hands"`
	Net      int        `json:"net"`
	Ready    bool       `json:"ready"`
	Trail    []int      `json:"trail"` // score after every hand, the start first
}

// MoveView is one button of the player to move.
type MoveView struct {
	Act  string `json:"act"`
	Cost int    `json:"cost,omitempty"` // chips it adds to the table
	// Tips: chips this wins on average, and whether nothing is better.
	EV   *float64 `json:"ev,omitempty"`
	Best bool     `json:"best,omitempty"`
}

// CountView is the card counting tip.
type CountView struct {
	Edge float64 `json:"edge"` // percent of the bet, next hand
	True float64 `json:"true"` // Hi-Lo true count
	Ten  float64 `json:"ten"`  // chance of a ten next
	Bet  int     `json:"bet"`  // a good bet, bet phase only
}

// StandingView adds the chips label to the shared result table.
type StandingView struct {
	game.Standing
	ScoreLabel string `json:"scoreLabel"`
}

// Snapshot is the per-viewer state.
type Snapshot struct {
	GameID     string         `json:"gameId"`
	Phase      string         `json:"phase"`
	Hand       int            `json:"hand"`
	Hands      int            `json:"hands"`
	Options    Options        `json:"options"`
	DealerName string         `json:"dealerName"`
	Dealer     HandView       `json:"dealer"`
	Players    []PlayerView   `json:"players"`
	First      int            `json:"first"`
	Turn       int            `json:"turn"` // -1 outside the play
	At         int            `json:"at"`
	MySeat     int            `json:"mySeat"`
	IsMyTurn   bool           `json:"isMyTurn"`
	Seq        int            `json:"seq"`
	Moves      []MoveView     `json:"moves,omitempty"` // of the hand in play; everyone sees them
	MinBet     int            `json:"minBet"`
	MaxBet     int            `json:"maxBet"` // mine, bet phase
	ShoeLeft   int            `json:"shoeLeft"`
	ShoeAll    int            `json:"shoeAll"`
	Cut        int            `json:"cut"`
	Fresh      bool           `json:"fresh"`
	Count      *CountView     `json:"count,omitempty"`
	Say        string         `json:"say"`
	Log        []string       `json:"log"`
	Finished   bool           `json:"finished"`
	Standings  []StandingView `json:"standings,omitempty"`
}

func viewHand(h *hand) HandView {
	t, soft := total(h.Cards)
	return HandView{Cards: h.Cards, Total: t, Soft: soft, Bet: h.Bet, Doubled: h.Doubled, Natural: h.natural(), Done: h.Done, GaveUp: h.Surrender, Result: h.Result, Net: h.Net}
}

func round1(x float64) float64 { return math.Round(x*10) / 10 }

// count is the tip about the cards left. Everything in it can be worked out
// from the cards that were turned up.
func (g *Game) count(s int) *CountView {
	c := g.unseen()
	n := float64(max(c.total(), 1))
	run := 0 // Hi-Lo: a card still in the shoe counts against its value
	for v, k := range c {
		if v >= 1 && v <= 5 {
			run -= k
		} else if v == 0 || v == 9 {
			run += k
		}
	}
	if g.edgeAt != g.hand || g.phase == PhaseBet && g.betTip[-1] == 0 {
		g.edgeAt, g.edgeNow = g.hand, g.rules.edge(c)
		g.betTip[-1] = 1
	}
	out := &CountView{Edge: math.Round(g.edgeNow*10000) / 100, True: round1(float64(run) / (n / 52)), Ten: round1(100 * float64(c[9]) / n)}
	if g.phase != PhaseBet || s < 0 || g.players[s].Out {
		return out
	}
	if g.betTip[s] == 0 {
		p := g.players[s]
		if len(g.players) > 1 {
			rng := mrand.New(mrand.NewSource(int64(g.hand)))
			g.betTip[s], _ = libraryFor(g.rules).raceBet(rng, g.racers(), s, g.opts.Hands-g.hand+1, g.edgeNow, 500)
		} else { // Kelly: a share of the chips as large as the edge
			g.betTip[s] = clampBet(int(g.edgeNow/1.3*float64(p.Chips+p.Bet)), g.maxBet(p))
		}
	}
	out.Bet = g.betTip[s]
	return out
}

// Snapshot implements game.Game.
func (g *Game) Snapshot(viewerID string, showTips bool) any {
	me := g.seatOf(viewerID)
	s := Snapshot{
		GameID: GameID, Phase: g.phase, Hand: g.hand, Hands: g.opts.Hands, Options: g.opts, DealerName: levels[g.opts.Dealer].Name,
		First: g.first, Turn: -1, MySeat: me, Seq: g.seq, MinBet: MinBet, ShoeLeft: len(g.shoe), ShoeAll: 52 * g.opts.Decks, Cut: g.cut(),
		Fresh: g.fresh, Say: g.say, Log: slices.Clone(g.log), Finished: g.phase == PhaseDone,
	}
	s.Dealer = viewHand(&hand{Cards: slices.Clone(g.dealer)})
	if s.Dealer.Cards == nil {
		s.Dealer.Cards = []int8{}
	}
	if len(g.dealer) > 1 && !g.shown {
		s.Dealer.Cards[1] = -1
		s.Dealer.Total, s.Dealer.Soft = total(g.dealer[:1])
		s.Dealer.Natural = false
	}
	for i, p := range g.players {
		pv := PlayerView{ID: p.ID, Name: p.Name, IsBot: p.IsBot, Seat: i, Chips: p.Chips, Borrowed: p.Borrowed, Score: p.score(), Out: p.Out,
			Placed: p.Bet > 0, Bet: p.Bet, Insured: p.Insured, Asked: p.Asked, Net: p.Net, Ready: p.Ready || p.IsBot, Trail: slices.Clone(p.tally.chips), Hands: []HandView{}}
		for j := range p.Hands {
			h := viewHand(&p.Hands[j])
			h.Cards = slices.Clone(h.Cards)
			pv.Hands = append(pv.Hands, h)
			if g.phase != PhasePayout && g.phase != PhaseDone {
				pv.Score += h.Bet
			}
		}
		if g.phase == PhaseBet {
			pv.Score += p.Bet
			if i != me { // neither the bet nor the chips may give it away
				pv.Chips += p.Bet
				pv.Bet = 0
			}
		}
		s.Players = append(s.Players, pv)
	}
	if g.phase == PhaseBet && me >= 0 {
		s.MaxBet = g.maxBet(g.players[me])
	}
	if g.phase == PhasePlay {
		s.Turn, s.At = g.turn, g.at
		s.IsMyTurn = me == g.turn
		h := &g.players[g.turn].Hands[g.at]
		c := g.open()
		tips := showTips && s.IsMyTurn
		add := func(kind string, on bool, cost int) {
			if on {
				s.Moves = append(s.Moves, MoveView{Act: kind, Cost: cost})
			}
		}
		add("hit", true, 0)
		add("stand", true, 0)
		add("double", c.Double, h.Bet)
		add("split", c.Split, h.Bet)
		add("surrender", c.Surrender, 0)
		if tips {
			cs := g.values()
			best := bestOf(cs)
			for i := range s.Moves {
				for _, x := range cs {
					if x.Act == s.Moves[i].Act {
						ev := round1(x.EV * float64(h.Bet))
						s.Moves[i].EV, s.Moves[i].Best = &ev, x.Act == best.Act
					}
				}
			}
		}
	}
	if showTips && me >= 0 && g.phase != PhaseDone {
		s.Count = g.count(me)
	}
	if s.Finished {
		for _, st := range g.Standings() {
			s.Standings = append(s.Standings, StandingView{Standing: st, ScoreLabel: fmt.Sprintf("%d칩", st.Score)})
		}
	}
	return s
}
