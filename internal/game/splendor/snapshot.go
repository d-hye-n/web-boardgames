package splendor

import "webboardgames/internal/game"

type cardView struct {
	ID     int      `json:"id"`
	Tier   int      `json:"tier"`
	Bonus  string   `json:"bonus"`
	Points int      `json:"points"`
	Cost   []costJS `json:"cost"`
	Hidden bool     `json:"hidden,omitempty"`
}

type nobleView struct {
	ID       int      `json:"id"`
	Points   int      `json:"points"`
	Requires []costJS `json:"requires"`
}

type playerView struct {
	ID            string         `json:"id"`
	Name          string         `json:"name"`
	IsBot         bool           `json:"isBot"`
	Points        int            `json:"points"`
	Cards         int            `json:"cards"`
	Nobles        int            `json:"nobles"`
	Tokens        map[string]int `json:"tokens"`
	Bonuses       map[string]int `json:"bonuses"`
	ReservedCount int            `json:"reservedCount"`
	Reserved      []cardView     `json:"reserved"` // full for the viewer, redacted otherwise
	IsCurrent     bool           `json:"isCurrent"`
}

// Snapshot is the Splendor table as one player (or spectator) sees it.
type Snapshot struct {
	GameID          string          `json:"gameId"`
	Phase           string          `json:"phase"`
	Round           int             `json:"round"`
	WinPoints       int             `json:"winPoints"`
	CurrentPlayerID string          `json:"currentPlayerId"`
	IsMyTurn        bool            `json:"isMyTurn"`
	Bank            map[string]int  `json:"bank"`
	Board           [][]*cardView   `json:"board"` // 3 tiers x 4 slots (null = empty)
	Decks           []int           `json:"decks"` // remaining per tier
	Nobles          []nobleView     `json:"nobles"`
	Players         []playerView    `json:"players"`
	CanBuy          []int           `json:"canBuy,omitempty"`      // card IDs the current viewer can afford now
	NeedGold        []int           `json:"needGold,omitempty"`    // affordable but only with gold
	DiscardNeed     int             `json:"discardNeed,omitempty"` // tokens to drop in discard phase
	MustPass        bool            `json:"mustPass,omitempty"`    // no legal move: only "pass" is allowed
	PendingNobles   []nobleView     `json:"pendingNobles,omitempty"`
	Standings       []game.Standing `json:"standings,omitempty"`
	Tip             *Tip            `json:"tip,omitempty"`
}

func tokensMap(t [6]int) map[string]int {
	m := map[string]int{}
	for c := 0; c < 6; c++ {
		m[colorKeys[c]] = t[c]
	}
	return m
}

func bonusesMap(b [5]int) map[string]int {
	m := map[string]int{}
	for c := 0; c < nColors; c++ {
		m[colorKeys[c]] = b[c]
	}
	return m
}

func toCardView(c *Card) *cardView {
	if c == nil {
		return nil
	}
	return &cardView{ID: c.ID, Tier: c.Tier, Bonus: colorKeys[c.Bonus], Points: c.Points, Cost: c.CostJS}
}

func toNobleView(n *Noble) nobleView {
	return nobleView{ID: n.ID, Points: n.Points, Requires: n.ReqJS}
}

// Snapshot implements game.Game.
func (g *Game) Snapshot(viewerID string, showTips bool) any {
	snap := Snapshot{
		GameID:          GameID,
		Phase:           g.phase,
		Round:           g.round,
		WinPoints:       WinPoints,
		CurrentPlayerID: g.CurrentTurnPlayerID(),
		Bank:            tokensMap(g.bank),
		Decks:           []int{len(g.decks[0]), len(g.decks[1]), len(g.decks[2])},
	}
	snap.IsMyTurn = !g.finished && viewerID == g.CurrentTurnPlayerID()

	for t := 0; t < 3; t++ {
		row := make([]*cardView, len(g.board[t]))
		for s, c := range g.board[t] {
			row[s] = toCardView(c)
		}
		snap.Board = append(snap.Board, row)
	}

	// Always a list (never null): the UI maps over it even after every noble is taken.
	snap.Nobles = []nobleView{}
	for _, nb := range g.nobles {
		snap.Nobles = append(snap.Nobles, toNobleView(nb))
	}

	for _, p := range g.players {
		pv := playerView{
			ID: p.ID, Name: p.Name, IsBot: p.IsBot,
			Points: p.Points, Cards: p.Cards, Nobles: p.Nobles,
			Tokens: tokensMap(p.Tokens), Bonuses: bonusesMap(p.Bonuses),
			ReservedCount: len(p.Reserved),
			IsCurrent:     !g.finished && p.ID == g.CurrentTurnPlayerID(),
		}
		if p.ID == viewerID || g.finished {
			for _, c := range p.Reserved {
				pv.Reserved = append(pv.Reserved, *toCardView(c))
			}
		} else {
			// Redact: others see only how many and which tier.
			for _, c := range p.Reserved {
				pv.Reserved = append(pv.Reserved, cardView{Tier: c.Tier, Hidden: true})
			}
		}
		snap.Players = append(snap.Players, pv)
	}

	if snap.IsMyTurn && g.phase == PhaseAction {
		cur := g.cur()
		snap.MustPass = !g.hasLegalMove(cur)
		for _, c := range g.visibleAndReserved(cur) {
			_, gold, ok := cur.payFor(c)
			if ok {
				snap.CanBuy = append(snap.CanBuy, c.ID)
				if gold > 0 {
					snap.NeedGold = append(snap.NeedGold, c.ID)
				}
			}
		}
	}
	if g.phase == PhaseDiscard && snap.IsMyTurn {
		snap.DiscardNeed = g.cur().tokenTotal() - TokenLimit
	}
	if g.phase == PhaseNoble && snap.IsMyTurn {
		for _, id := range g.pendingNoble {
			for _, nb := range g.nobles {
				if nb.ID == id {
					snap.PendingNobles = append(snap.PendingNobles, toNobleView(nb))
				}
			}
		}
	}
	if g.finished {
		snap.Standings = g.Standings()
	}
	if showTips && snap.IsMyTurn {
		snap.Tip = g.tipFor(viewerID)
	}
	return snap
}

// visibleAndReserved lists every card the player could buy right now.
func (g *Game) visibleAndReserved(p *PlayerState) []*Card {
	var out []*Card
	for t := 0; t < 3; t++ {
		for _, c := range g.board[t] {
			if c != nil {
				out = append(out, c)
			}
		}
	}
	out = append(out, p.Reserved...)
	return out
}
