package yacht

import "webboardgames/internal/game"

// LastScore records the most recently filled cell for highlighting.
type LastScore struct {
	PlayerID string   `json:"playerId"`
	Category Category `json:"category"`
	Points   int      `json:"points"`
	Parts    []Part   `json:"parts,omitempty"` // what cards added, in 아수라장
}

// Snapshot is the state serialized to clients.
type Snapshot struct {
	GameID           string           `json:"gameId"`
	Ruleset          string           `json:"ruleset"`
	RulesetLabel     string           `json:"rulesetLabel"`
	Phase            string           `json:"phase"` // "playing" | "finished"
	Round            int              `json:"round"`
	TotalRounds      int              `json:"totalRounds"`
	CurrentPlayerID  string           `json:"currentPlayerId"`
	CurrentTurnIdx   int              `json:"currentTurnIdx"`
	RollsLeft        int              `json:"rollsLeft"`
	RollCount        int              `json:"rollCount"`
	HasRolled        bool             `json:"hasRolled"`
	Dice             []int            `json:"dice"`
	Held             []bool           `json:"held"`
	Players          []PlayerScore    `json:"players"`
	Categories       []CategoryMeta   `json:"categories"`
	PotentialScores  map[Category]int `json:"potentialScores,omitempty"`
	LastScore        *LastScore       `json:"lastScore,omitempty"`
	Tip              *Tip             `json:"tip,omitempty"`
	Standings        []game.Standing  `json:"standings,omitempty"`
	UpperBonusTarget int              `json:"upperBonusTarget"`
	UpperBonusPoints int              `json:"upperBonusPoints"`
	IsMyTurn         bool             `json:"isMyTurn"`
	YachtBonusPoints int              `json:"yachtBonusPoints"`
	YachtBonusDue    bool             `json:"yachtBonusDue"` // the current dice earn the extra-yacht bonus
	Mayhem           *MayhemView      `json:"mayhem,omitempty"`
}

// Snapshot serializes the current state for a viewer.
func (g *Game) Snapshot(viewerID string, showTips bool) any {
	players := make([]PlayerScore, len(g.players))
	for i, p := range g.players {
		cp := make(map[Category]*int, len(p.Scores))
		for k, v := range p.Scores {
			if v != nil {
				val := *v
				cp[k] = &val
			} else {
				cp[k] = nil
			}
		}
		players[i] = PlayerScore{
			ID:            p.ID,
			Name:          p.Name,
			IsBot:         p.IsBot,
			Scores:        cp,
			UpperSubtotal: p.UpperSubtotal,
			UpperBonus:    p.UpperBonus,
			LowerSubtotal: p.LowerSubtotal,
			Total:         p.Total,
			FilledCount:   p.FilledCount,
			YachtCount:    p.YachtCount,
			YachtBonus:    p.YachtBonus,
			AugmentPoints: p.AugmentPoints,
		}
	}

	cats := CategoriesForRuleset(g.ruleset)
	bonusTarget, bonusPts := UpperBonusTarget, UpperBonusPoints
	yachtBonusPts := YachtBonusPoints
	if g.ruleset == RulesetClassic {
		bonusTarget, bonusPts, yachtBonusPts = 0, 0, 0
	}

	curID := g.CurrentTurnPlayerID()
	snap := Snapshot{
		GameID:           GameID,
		Ruleset:          g.ruleset,
		YachtBonusPoints: yachtBonusPts,
		RulesetLabel:     RulesetLabel(g.ruleset),
		Phase:            "playing",
		Round:            g.round,
		TotalRounds:      len(cats),
		CurrentPlayerID:  curID,
		CurrentTurnIdx:   g.turnIdx,
		RollsLeft:        g.rollsLeft,
		RollCount:        g.rollCount,
		HasRolled:        g.hasRolled,
		Dice:             g.allDice(),
		Held:             g.allHeld(),
		Players:          players,
		Categories:       cats,
		LastScore:        g.lastScore,
		UpperBonusTarget: bonusTarget,
		UpperBonusPoints: bonusPts,
		IsMyTurn:         !g.finished && curID == viewerID,
	}

	if g.mayhem != nil {
		snap.Mayhem = g.mayhem.view(g, viewerID)
	}

	if g.finished {
		snap.Phase = "finished"
		snap.Standings = g.Standings()
		return snap
	}

	if g.mayhem != nil {
		if g.hasRolled {
			snap.PotentialScores = g.mayhem.potentials(g, snap.Mayhem)
		}
		return snap
	}

	cur := g.players[g.turnIdx]
	if g.hasRolled {
		pot := make(map[Category]int, len(cats))
		for _, meta := range cats {
			if cur.Scores[meta.ID] == nil {
				pot[meta.ID] = ScoreCategoryWithRuleset(g.dice, meta.ID, g.ruleset)
			}
		}
		snap.PotentialScores = pot
		snap.YachtBonusDue = yachtBonusDue(cur, g.dice, g.ruleset)
	}

	if showTips && snap.IsMyTurn {
		tip := optimalTip(cur, g.dice, g.hasRolled, g.rollsLeft, g.ruleset)
		snap.Tip = &tip
	}

	return snap
}
