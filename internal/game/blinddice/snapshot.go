package blinddice

import (
	"webboardgames/internal/game"
)

// Snapshot is the per-viewer state.
type Snapshot struct {
	GameID          string           `json:"gameId"`
	Phase           string           `json:"phase"` // fix | pick | score | finished
	Round           int              `json:"round"`
	TotalRounds     int              `json:"totalRounds"`
	MainID          string           `json:"mainId"`
	CurrentPlayerID string           `json:"currentPlayerId"`
	Rolled          [3]int           `json:"rolled"`
	FixedIdx        []int            `json:"fixedIdx"`
	FixedFaces      []int            `json:"fixedFaces"`
	MainNeed        int              `json:"mainNeed"`
	OppNeed         int              `json:"oppNeed"`
	MyNeed          int              `json:"myNeed"`
	Submitted       map[string]bool  `json:"submitted"`
	MyPicks         []int            `json:"myPicks,omitempty"`
	Dice            [5]int           `json:"dice"`
	Players         []PlayerState    `json:"players"`
	Categories      []CategoryMeta   `json:"categories"`
	Potential       map[Category]int `json:"potential,omitempty"`
	Legal           []Category       `json:"legal,omitempty"`
	History         []TurnRecord     `json:"history"`
	Active          []string         `json:"active"`
	IsMain          bool             `json:"isMain"`
	IsMyTurn        bool             `json:"isMyTurn"` // I owe an action now
	Tip             *Tip             `json:"tip,omitempty"`
	Standings       []game.Standing  `json:"standings,omitempty"`
}

// Snapshot implements game.Game. Picks stay hidden until both are in.
func (g *Game) Snapshot(viewerID string, showTips bool) any {
	ps := make([]PlayerState, 2)
	for i, p := range g.players {
		cp := *p
		cp.Scores = make(map[Category]*int, len(p.Scores))
		for k, v := range p.Scores {
			if v != nil {
				x := *v
				cp.Scores[k] = &x
			} else {
				cp.Scores[k] = nil
			}
		}
		ps[i] = cp
	}
	mainN, oppN := DiceForFix(len(g.fixedIdx))
	submitted := map[string]bool{}
	for id := range g.picks {
		submitted[id] = true
	}
	active := g.ActivePlayerIDs()
	isActive := false
	for _, a := range active {
		if a == viewerID {
			isActive = true
		}
	}
	snap := Snapshot{
		GameID: GameID, Phase: g.phase, Round: g.round, TotalRounds: TotalRounds,
		MainID: g.main().ID, CurrentPlayerID: g.CurrentTurnPlayerID(),
		Rolled: g.rolled, FixedIdx: append([]int{}, g.fixedIdx...), FixedFaces: g.fixedFaces(),
		MainNeed: mainN, OppNeed: oppN, Submitted: submitted, Dice: g.dice,
		Players: ps, Categories: Categories, History: append([]TurnRecord{}, g.history...),
		Active: active, IsMain: viewerID == g.main().ID, IsMyTurn: isActive,
	}
	if g.idx(viewerID) >= 0 && g.phase == PhasePick {
		snap.MyNeed = g.needFor(viewerID)
		snap.MyPicks = g.picks[viewerID]
	}
	if g.finished {
		snap.Phase = "finished"
		snap.Standings = g.Standings()
		return snap
	}
	if g.phase == PhaseScore {
		pot := map[Category]int{}
		for _, m := range Categories {
			if g.main().Scores[m.ID] == nil {
				pot[m.ID] = Score(g.dice, m.ID)
			}
		}
		snap.Potential = pot
		snap.Legal = LegalCategories(g.main().Scores, g.dice)
	}
	if showTips && isActive {
		snap.Tip = g.eqTip(viewerID)
	}
	return snap
}
