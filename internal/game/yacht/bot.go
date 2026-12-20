package yacht

import (
	"encoding/json"

	"webboardgames/internal/game"
)

// BotAction chooses the next action for a bot on its turn.
func (g *Game) BotAction(playerID string) (game.Action, bool) {
	if g.finished || g.CurrentTurnPlayerID() != playerID {
		return game.Action{}, false
	}
	cur := g.players[g.turnIdx]
	if !cur.IsBot {
		return game.Action{}, false
	}

	// First roll of turn.
	if !g.hasRolled {
		return game.Action{Type: "roll"}, true
	}

	// Lock in immediate high-value hands.
	if cur.Scores[CatYacht] == nil && ScoreCategory(g.dice, CatYacht) == 50 {
		return scoreAction(CatYacht), true
	}
	if cur.Scores[CatLargeStr] == nil && ScoreCategory(g.dice, CatLargeStr) == 30 {
		return scoreAction(CatLargeStr), true
	}

	// If rolls remain, apply tip-suggested holds and roll if not all held.
	if g.rollsLeft > 0 {
		tip := GenerateTip(cur, g.dice, g.hasRolled, g.rollsLeft)
		if tip.BestCat == CatFullHouse && cur.Scores[CatFullHouse] == nil && ScoreCategory(g.dice, CatFullHouse) >= 22 {
			return scoreAction(CatFullHouse), true
		}

		var desired [NumDice]bool
		if len(tip.SuggestHold) > 0 {
			for _, idx := range tip.SuggestHold {
				if idx >= 0 && idx < NumDice {
					desired[idx] = true
				}
			}
		} else {
			// Keep 5s and 6s as fallback.
			for i, d := range g.dice {
				if d >= 5 {
					desired[i] = true
				}
			}
		}

		allHeld := true
		for _, h := range desired {
			if !h {
				allHeld = false
				break
			}
		}
		if allHeld {
			return scoreAction(chooseBestScoreCategory(cur, g.dice)), true
		}

		if desired != g.held {
			payload, _ := json.Marshal(map[string]any{"held": desired})
			return game.Action{Type: "set_holds", Payload: payload}, true
		}
		return game.Action{Type: "roll"}, true
	}

	// No rolls left: pick best category.
	return scoreAction(chooseBestScoreCategory(cur, g.dice)), true
}

func scoreAction(cat Category) game.Action {
	payload, _ := json.Marshal(map[string]any{"category": cat})
	return game.Action{Type: "score", Payload: payload}
}
