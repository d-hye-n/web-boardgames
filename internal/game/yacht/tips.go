package yacht

import "fmt"

// Tip provides contextual strategy guidance to the active player.
type Tip struct {
	Badge       string   `json:"badge"`                 // e.g. "추천", "보너스", "기회", "방어"
	Title       string   `json:"title"`
	Detail      string   `json:"detail"`
	BestCat     Category `json:"bestCategory,omitempty"`
	SuggestHold []int    `json:"suggestHold,omitempty"` // dice indices to keep
	BonusPace   string   `json:"bonusPace,omitempty"`
}

func bonusStatus(p *PlayerScore, ruleset string) string {
	if NormalizeRuleset(ruleset) == RulesetClassic {
		return "클래식 룰: 상단 보너스 없음 — 고득점 족보에 집중하세요!"
	}
	if p.UpperBonus > 0 {
		return "상단 보너스(+35점) 확보 완료! ✅"
	}
	remaining := 0
	for _, c := range upperCategories {
		if p.Scores[c] == nil {
			remaining++
		}
	}
	need := UpperBonusTarget - p.UpperSubtotal
	if remaining == 0 {
		return "상단 칸을 모두 채웠습니다."
	}
	maxPossible := 0
	faceMap := map[Category]int{
		CatAces: 1, CatDeuces: 2, CatThrees: 3, CatFours: 4, CatFives: 5, CatSixes: 6,
	}
	for _, c := range upperCategories {
		if p.Scores[c] == nil {
			maxPossible += faceMap[c] * 5
		}
	}
	if need > maxPossible {
		return "상단 보너스 달성은 어려워졌어요. 하단 고득점 족보에 집중하세요!"
	}
	return fmt.Sprintf("상단 보너스(+35)까지 %d점 남음 (남은 칸 %d개)", need, remaining)
}

func upperCatForFace(face int) Category {
	switch face {
	case 1:
		return CatAces
	case 2:
		return CatDeuces
	case 3:
		return CatThrees
	case 4:
		return CatFours
	case 5:
		return CatFives
	default:
		return CatSixes
	}
}

// GenerateTip analyzes the current turn state under the default Clubhouse 51 ruleset.
func GenerateTip(p *PlayerScore, dice [NumDice]int, hasRolled bool, rollsLeft int) Tip {
	return GenerateTipWithRuleset(p, dice, hasRolled, rollsLeft, RulesetClubhouse)
}

// GenerateTipWithRuleset analyzes the current turn state and returns a practical Korean tip.
func GenerateTipWithRuleset(p *PlayerScore, dice [NumDice]int, hasRolled bool, rollsLeft int, ruleset string) Tip {
	ruleset = NormalizeRuleset(ruleset)
	isClassic := ruleset == RulesetClassic
	pace := bonusStatus(p, ruleset)

	if !hasRolled {
		detail := "1턴에 최대 3번 굴릴 수 있어요. 마음에 드는 주사위는 눌러서 고정(Hold)하고 나머지만 다시 굴리세요."
		if isClassic {
			detail = "클래식 룰입니다. Little(1-5)/Big(2-6) Straight는 정확히 맞춰야 30점, 4K는 같은 눈 4개 합계예요."
		}
		return Tip{
			Badge:     "시작",
			Title:     "먼저 주사위를 굴려보세요!",
			Detail:    detail,
			BonusPace: pace,
		}
	}

	var counts [7]int
	for _, d := range dice {
		counts[d]++
	}

	// Best face by count (tie-break higher value).
	bestFace, bestCount := 1, 0
	for f := 6; f >= 1; f-- {
		if counts[f] > bestCount {
			bestCount = counts[f]
			bestFace = f
		}
	}

	// Immediate jackpot checks!
	if p.Scores[CatYacht] == nil && ScoreCategoryWithRuleset(dice, CatYacht, ruleset) == 50 {
		return Tip{
			Badge:     "대박!",
			Title:     "YACHT 완성! 바로 기록하세요!",
			Detail:    "5개가 모두 같은 눈입니다! 다시 굴리지 말고 Yacht 칸에 50점을 확정하세요.",
			BestCat:   CatYacht,
			BonusPace: pace,
		}
	}

	if isClassic {
		if p.Scores[CatSmallStr] == nil && ScoreCategoryWithRuleset(dice, CatSmallStr, ruleset) == 30 {
			return Tip{
				Badge:     "추천",
				Title:     "Little Straight(30점) 완성!",
				Detail:    "1, 2, 3, 4, 5가 정확히 나왔습니다. 바로 30점을 확정하세요!",
				BestCat:   CatSmallStr,
				BonusPace: pace,
			}
		}
		if p.Scores[CatLargeStr] == nil && ScoreCategoryWithRuleset(dice, CatLargeStr, ruleset) == 30 {
			return Tip{
				Badge:     "추천",
				Title:     "Big Straight(30점) 완성!",
				Detail:    "2, 3, 4, 5, 6이 정확히 나왔습니다. 바로 30점을 확정하세요!",
				BestCat:   CatLargeStr,
				BonusPace: pace,
			}
		}
	} else if p.Scores[CatLargeStr] == nil && ScoreCategoryWithRuleset(dice, CatLargeStr, ruleset) == 30 {
		return Tip{
			Badge:     "추천",
			Title:     "L. Straight(30점) 완성!",
			Detail:    "연속된 숫자 5개가 나왔습니다. L. Straight 칸에 바로 기록하는 게 가장 안전하고 효율적이에요.",
			BestCat:   CatLargeStr,
			BonusPace: pace,
		}
	}

	// When re-rolls remain, suggest holding strategy.
	if rollsLeft > 0 {
		if bestCount == 4 && (p.Scores[CatYacht] == nil || p.Scores[CatFourOfAKind] == nil || p.Scores[upperCatForFace(bestFace)] == nil) {
			hold := indicesWithFace(dice, bestFace)
			target := "Yacht 또는 4 of a Kind"
			if p.Scores[CatYacht] == nil {
				target = "Yacht(50점)"
			}
			return Tip{
				Badge:       "기회",
				Title:       fmt.Sprintf("%d 눈이 4개! 고정하고 노려보세요", bestFace),
				Detail:      fmt.Sprintf("%d 네 개를 고정하고 나머지 1개를 다시 굴리면 %s 확률이 높습니다.", bestFace, target),
				SuggestHold: hold,
				BonusPace:   pace,
			}
		}

		// Full house ready: keep it unless pushing Yacht.
		if p.Scores[CatFullHouse] == nil && ScoreCategoryWithRuleset(dice, CatFullHouse, ruleset) > 0 {
			pts := ScoreCategoryWithRuleset(dice, CatFullHouse, ruleset)
			return Tip{
				Badge:       "추천",
				Title:       fmt.Sprintf("Full House(%d점) 완성!", pts),
				Detail:      "그대로 기록해도 좋고, 3개짜리 눈을 고정해서 4 of a Kind·Yacht를 노려볼 수도 있어요.",
				BestCat:     CatFullHouse,
				SuggestHold: indicesWithFace(dice, bestFace),
				BonusPace:   pace,
			}
		}

		// Small straight draw -> push Large Straight.
		if !isClassic && p.Scores[CatLargeStr] == nil && hasConsecutive(counts, 4) {
			hold := straightHoldIndices(dice, 4)
			return Tip{
				Badge:       "기회",
				Title:       "L. Straight(30점) 한 장 남았어요!",
				Detail:      "연속된 4개를 고정하고 나머지 1개를 굴려보세요. 실패해도 S. Straight(15점)를 챙길 수 있습니다.",
				SuggestHold: hold,
				BestCat:     CatSmallStr,
				BonusPace:   pace,
			}
		}

		// Classic straight draw.
		if isClassic && (p.Scores[CatSmallStr] == nil || p.Scores[CatLargeStr] == nil) && hasConsecutive(counts, 4) {
			hold := straightHoldIndices(dice, 4)
			return Tip{
				Badge:       "기회",
				Title:       "스트레이트(30점) 한 장 남았어요!",
				Detail:      "연속된 4개를 고정하고 나머지 1개를 굴려 Little(1-5) 또는 Big(2-6) Straight를 노려보세요.",
				SuggestHold: hold,
				BonusPace:   pace,
			}
		}

		// Three of a kind!
		if bestCount == 3 {
			hold := indicesWithFace(dice, bestFace)
			if !isClassic && bestFace >= 4 && p.Scores[upperCatForFace(bestFace)] == nil && p.UpperBonus == 0 {
				return Tip{
					Badge:       "보너스",
					Title:       fmt.Sprintf("%d 눈 3개 고정 추천!", bestFace),
					Detail:      fmt.Sprintf("상단 보너스(+35)를 위해 %d 눈을 모으거나 Full House/4K로 확장하기 좋습니다.", bestFace),
					SuggestHold: hold,
					BestCat:     upperCatForFace(bestFace),
					BonusPace:   pace,
				}
			}
			return Tip{
				Badge:       "고정 팁",
				Title:       fmt.Sprintf("%d 눈 3개를 고정해보세요", bestFace),
				Detail:      "같은 눈 3개를 잡고 다시 굴리면 4 of a Kind, Full House, Yacht를 모두 노릴 수 있어요.",
				SuggestHold: hold,
				BonusPace:   pace,
			}
		}

		// 3-card straight draw.
		if (p.Scores[CatSmallStr] == nil || p.Scores[CatLargeStr] == nil) && hasConsecutive(counts, 3) {
			hold := straightHoldIndices(dice, 3)
			return Tip{
				Badge:       "고정 팁",
				Title:       "연속 숫자 3개가 보여요!",
				Detail:      "연속된 주사위 3개를 고정하고 굴리면 스트레이트를 노릴 수 있습니다.",
				SuggestHold: hold,
				BonusPace:   pace,
			}
		}

		// Default: keep pair of highest value or high dice.
		if bestCount == 2 && bestFace >= 4 {
			return Tip{
				Badge:       "고정 팁",
				Title:       fmt.Sprintf("높은 눈 %d 한 쌍을 고정해보세요", bestFace),
				Detail:      fmt.Sprintf("%d 눈과 4 of a Kind/Full House를 동시에 보기 좋습니다.", bestFace),
				SuggestHold: indicesWithFace(dice, bestFace),
				BonusPace:   pace,
			}
		}

		return Tip{
			Badge:     "고정 팁",
			Title:     "높은 눈(5·6) 또는 같은 눈을 모아보세요",
			Detail:    "아직 굴릴 기회가 남아있어요. 원하는 족보 방향을 잡고 주사위를 고정해 보세요.",
			BestCat:   chooseBestScoreCategoryWithRuleset(p, dice, ruleset),
			BonusPace: pace,
		}
	}

	// No rolls left: recommend the smartest scoring slot.
	best := chooseBestScoreCategoryWithRuleset(p, dice, ruleset)
	meta, _ := categoryMeta(best, ruleset)
	pts := ScoreCategoryWithRuleset(dice, best, ruleset)
	if pts == 0 {
		return Tip{
			Badge:     "방어",
			Title:     fmt.Sprintf("%s 칸에 0점으로 넘기는 걸 추천해요", meta.Label),
			Detail:    "마땅한 족보가 없을 때는 기댓값이 낮은 칸을 먼저 버려 고득점 칸을 아끼는 게 유리합니다.",
			BestCat:   best,
			BonusPace: pace,
		}
	}
	return Tip{
		Badge:     "추천",
		Title:     fmt.Sprintf("%s (+%d점) 추천!", meta.Label, pts),
		Detail:    fmt.Sprintf("남은 칸과 룰을 고려했을 때 %s에 기록하는 것이 유리합니다.", meta.Label),
		BestCat:   best,
		BonusPace: pace,
	}
}

func indicesWithFace(dice [NumDice]int, face int) []int {
	out := make([]int, 0, NumDice)
	for i, d := range dice {
		if d == face {
			out = append(out, i)
		}
	}
	return out
}

func straightHoldIndices(dice [NumDice]int, minRun int) []int {
	var present [7]bool
	for _, d := range dice {
		present[d] = true
	}
	bestStart, bestLen := 0, 0
	for start := 1; start <= 6; start++ {
		if !present[start] {
			continue
		}
		l := 0
		for f := start; f <= 6 && present[f]; f++ {
			l++
		}
		if l >= bestLen {
			bestLen = l
			bestStart = start
		}
	}
	if bestLen < minRun {
		return nil
	}
	used := map[int]bool{}
	out := make([]int, 0, bestLen)
	for i, d := range dice {
		if d >= bestStart && d < bestStart+bestLen && !used[d] {
			used[d] = true
			out = append(out, i)
		}
	}
	return out
}

// chooseBestScoreCategoryWithRuleset evaluates open slots with a simple heuristic favoring bonus & sacrifice order.
func chooseBestScoreCategoryWithRuleset(p *PlayerScore, dice [NumDice]int, ruleset string) Category {
	ruleset = NormalizeRuleset(ruleset)
	isClassic := ruleset == RulesetClassic
	bestCat := CatChoice
	bestVal := -1000.0
	found := false

	sacrificePenalty := map[Category]float64{
		CatAces:        1,
		CatYacht:       2.5,
		CatDeuces:      3.5,
		CatFourOfAKind: 4.5,
		CatThrees:      5.5,
		CatLargeStr:    6.5,
		CatFullHouse:   7.5,
		CatFours:       8.0,
		CatSmallStr:    8.5,
		CatFives:       9.5,
		CatSixes:       10.5,
		CatChoice:      12.0,
	}
	if isClassic {
		sacrificePenalty[CatSmallStr] = 6.0
		sacrificePenalty[CatLargeStr] = 6.0
	}

	for _, meta := range CategoriesForRuleset(ruleset) {
		if p.Scores[meta.ID] != nil {
			continue
		}
		pts := ScoreCategoryWithRuleset(dice, meta.ID, ruleset)
		val := float64(pts)

		if pts == 0 {
			val = -sacrificePenalty[meta.ID]
		} else {
			if !isClassic && meta.Section == "upper" && p.UpperBonus == 0 {
				// Bonus incentive when hitting at least 3 of the face.
				face := map[Category]int{
					CatAces: 1, CatDeuces: 2, CatThrees: 3, CatFours: 4, CatFives: 5, CatSixes: 6,
				}[meta.ID]
				if pts >= face*3 {
					val += 6
				}
				if p.UpperSubtotal+pts >= UpperBonusTarget {
					val += 28
				}
			}
			// Slightly discourage burning Choice for a low roll early.
			if meta.ID == CatChoice && pts < 22 {
				val -= 4
			}
			if meta.ID == CatYacht && pts == 50 {
				val += 20
			}
			if meta.ID == CatLargeStr && pts == 30 {
				val += 10
			}
			if isClassic && meta.ID == CatSmallStr && pts == 30 {
				val += 10
			} else if !isClassic && meta.ID == CatSmallStr && pts == 15 {
				val += 4
			}
		}

		if !found || val > bestVal {
			found = true
			bestVal = val
			bestCat = meta.ID
		}
	}

	return bestCat
}
