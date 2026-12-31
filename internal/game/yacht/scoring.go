package yacht

func NormalizeRuleset(ruleset string) string {
	if ruleset == RulesetClassic {
		return RulesetClassic
	}
	return RulesetClubhouse
}

// RulesetLabel returns the Korean display label for a ruleset.
func RulesetLabel(ruleset string) string {
	if NormalizeRuleset(ruleset) == RulesetClassic {
		return "클래식 룰"
	}
	return "아소비 51 룰"
}

// Category identifies a Yacht Dice scoring row.
type Category string

const (
	CatAces        Category = "aces"
	CatDeuces      Category = "deuces"
	CatThrees      Category = "threes"
	CatFours       Category = "fours"
	CatFives       Category = "fives"
	CatSixes       Category = "sixes"
	CatChoice      Category = "choice"
	CatFourOfAKind Category = "four_of_a_kind"
	CatFullHouse   Category = "full_house"
	CatSmallStr    Category = "small_straight"
	CatLargeStr    Category = "large_straight"
	CatYacht       Category = "yacht"
)

// CategoryMeta defines static UI/rule metadata for each scoring slot.
type CategoryMeta struct {
	ID      Category `json:"id"`
	Label   string   `json:"label"`
	Short   string   `json:"short"`
	Section string   `json:"section"` // "upper" or "lower"
	Rule    string   `json:"rule"`
	Max     int      `json:"max"`
}

// AllCategories lists all 12 Yacht Dice categories in display order.
var AllCategories = []CategoryMeta{
	{ID: CatAces, Label: "Aces (1)", Short: "1", Section: "upper", Rule: "1의 눈 합계", Max: 5},
	{ID: CatDeuces, Label: "Deuces (2)", Short: "2", Section: "upper", Rule: "2의 눈 합계", Max: 10},
	{ID: CatThrees, Label: "Threes (3)", Short: "3", Section: "upper", Rule: "3의 눈 합계", Max: 15},
	{ID: CatFours, Label: "Fours (4)", Short: "4", Section: "upper", Rule: "4의 눈 합계", Max: 20},
	{ID: CatFives, Label: "Fives (5)", Short: "5", Section: "upper", Rule: "5의 눈 합계", Max: 25},
	{ID: CatSixes, Label: "Sixes (6)", Short: "6", Section: "upper", Rule: "6의 눈 합계", Max: 30},
	{ID: CatChoice, Label: "Choice", Short: "CH", Section: "lower", Rule: "주사위 5개 눈의 총합", Max: 30},
	{ID: CatFourOfAKind, Label: "4 of a Kind", Short: "4K", Section: "lower", Rule: "같은 눈 4개 이상이면 5개 총합", Max: 30},
	{ID: CatFullHouse, Label: "Full House", Short: "FH", Section: "lower", Rule: "같은 눈 3개 + 2개로 묶이면 5개 총합 (5개 동일 포함, 최대 30점)", Max: 30},
	{ID: CatSmallStr, Label: "S. Straight", Short: "SS", Section: "lower", Rule: "연속된 눈 4개 이상 (15점 고정)", Max: 15},
	{ID: CatLargeStr, Label: "L. Straight", Short: "LS", Section: "lower", Rule: "연속된 눈 5개 (30점 고정)", Max: 30},
	{ID: CatYacht, Label: "Yacht", Short: "YT", Section: "lower", Rule: "주사위 5개가 모두 같은 눈 (50점 고정)", Max: 50},
}

// ClassicCategories lists all 12 categories under classic Yacht rules.
var ClassicCategories = []CategoryMeta{
	{ID: CatAces, Label: "Ones (1)", Short: "1", Section: "upper", Rule: "1의 눈 합계", Max: 5},
	{ID: CatDeuces, Label: "Twos (2)", Short: "2", Section: "upper", Rule: "2의 눈 합계", Max: 10},
	{ID: CatThrees, Label: "Threes (3)", Short: "3", Section: "upper", Rule: "3의 눈 합계", Max: 15},
	{ID: CatFours, Label: "Fours (4)", Short: "4", Section: "upper", Rule: "4의 눈 합계", Max: 20},
	{ID: CatFives, Label: "Fives (5)", Short: "5", Section: "upper", Rule: "5의 눈 합계", Max: 25},
	{ID: CatSixes, Label: "Sixes (6)", Short: "6", Section: "upper", Rule: "6의 눈 합계", Max: 30},
	{ID: CatChoice, Label: "Choice", Short: "CH", Section: "lower", Rule: "주사위 5개 눈의 총합", Max: 30},
	{ID: CatFourOfAKind, Label: "4 of a Kind", Short: "4K", Section: "lower", Rule: "같은 눈 4개 이상이면 그 4개의 합 (최대 24점)", Max: 24},
	{ID: CatFullHouse, Label: "Full House", Short: "FH", Section: "lower", Rule: "같은 눈 3개 + 다른 눈 2개일 때 총합 (5개 동일 제외)", Max: 28},
	{ID: CatSmallStr, Label: "Little Straight", Short: "LS", Section: "lower", Rule: "정확히 1, 2, 3, 4, 5 (30점 고정)", Max: 30},
	{ID: CatLargeStr, Label: "Big Straight", Short: "BS", Section: "lower", Rule: "정확히 2, 3, 4, 5, 6 (30점 고정)", Max: 30},
	{ID: CatYacht, Label: "Yacht", Short: "YT", Section: "lower", Rule: "주사위 5개가 모두 같은 눈 (50점 고정)", Max: 50},
}

// CategoriesForRuleset returns category definitions matching the given ruleset.
func CategoriesForRuleset(ruleset string) []CategoryMeta {
	if NormalizeRuleset(ruleset) == RulesetClassic {
		return ClassicCategories
	}
	return AllCategories
}

func categoryMeta(cat Category, ruleset string) (CategoryMeta, bool) {
	for _, c := range CategoriesForRuleset(ruleset) {
		if c.ID == cat {
			return c, true
		}
	}
	return CategoryMeta{}, false
}

var upperCategories = []Category{CatAces, CatDeuces, CatThrees, CatFours, CatFives, CatSixes}

func ScoreCategory(dice [NumDice]int, cat Category) int {
	return ScoreCategoryWithRuleset(dice, cat, RulesetClubhouse)
}

// ScoreCategoryWithRuleset calculates points for the given dice, category, and ruleset.
func ScoreCategoryWithRuleset(dice [NumDice]int, cat Category, ruleset string) int {
	ruleset = NormalizeRuleset(ruleset)
	var counts [7]int
	sum := 0
	for _, d := range dice {
		if d >= 1 && d <= 6 {
			counts[d]++
		}
		sum += d
	}

	switch cat {
	case CatAces:
		return counts[1] * 1
	case CatDeuces:
		return counts[2] * 2
	case CatThrees:
		return counts[3] * 3
	case CatFours:
		return counts[4] * 4
	case CatFives:
		return counts[5] * 5
	case CatSixes:
		return counts[6] * 6
	case CatChoice:
		return sum
	case CatFourOfAKind:
		for f := 1; f <= 6; f++ {
			if counts[f] >= 4 {
				if ruleset == RulesetClassic {
					return f * 4
				}
				return sum
			}
		}
		return 0
	case CatFullHouse:
		has3, has2, has5 := false, false, false
		for f := 1; f <= 6; f++ {
			if counts[f] == 5 {
				has5 = true
			}
			if counts[f] == 3 {
				has3 = true
			}
			if counts[f] == 2 {
				has2 = true
			}
		}
		if has3 && has2 {
			return sum
		}
		if ruleset == RulesetClubhouse && has5 {
			return sum
		}
		return 0
	case CatSmallStr:
		if ruleset == RulesetClassic {
			if counts[1] == 1 && counts[2] == 1 && counts[3] == 1 && counts[4] == 1 && counts[5] == 1 {
				return 30
			}
			return 0
		}
		if hasConsecutive(counts, 4) {
			return 15
		}
		return 0
	case CatLargeStr:
		if ruleset == RulesetClassic {
			if counts[2] == 1 && counts[3] == 1 && counts[4] == 1 && counts[5] == 1 && counts[6] == 1 {
				return 30
			}
			return 0
		}
		if hasConsecutive(counts, 5) {
			return 30
		}
		return 0
	case CatYacht:
		for f := 1; f <= 6; f++ {
			if counts[f] == 5 {
				return 50
			}
		}
		return 0
	default:
		return 0
	}
}

func hasConsecutive(counts [7]int, need int) bool {
	run := 0
	for f := 1; f <= 6; f++ {
		if counts[f] > 0 {
			run++
			if run >= need {
				return true
			}
		} else {
			run = 0
		}
	}
	return false
}

// isYacht reports five equal dice.
func isYacht(dice [NumDice]int) bool {
	for _, d := range dice {
		if d < 1 || d != dice[0] {
			return false
		}
	}
	return true
}

// yachtBonusDue: these dice are a yacht and the Yacht box already holds 50,
// so writing them anywhere (the Yacht box is full) earns YachtBonusPoints.
// Only the clubhouse rules pay it; classic Yacht has no bonuses.
func yachtBonusDue(p *PlayerScore, dice [NumDice]int, ruleset string) bool {
	v := p.Scores[CatYacht]
	return NormalizeRuleset(ruleset) == RulesetClubhouse && isYacht(dice) && v != nil && *v == 50
}

func (p *PlayerScore) recompute(ruleset string) {
	upper, lower, filled := 0, 0, 0
	for _, meta := range CategoriesForRuleset(ruleset) {
		v := p.Scores[meta.ID]
		if v == nil {
			continue
		}
		filled++
		if meta.Section == "upper" {
			upper += *v
		} else {
			lower += *v
		}
	}
	bonus := 0
	if NormalizeRuleset(ruleset) == RulesetClubhouse && upper >= UpperBonusTarget {
		bonus = UpperBonusPoints
	}
	p.UpperSubtotal = upper
	p.UpperBonus = bonus
	p.LowerSubtotal = lower
	p.Total = upper + bonus + lower + p.YachtBonus + p.AugmentPoints
	p.FilledCount = filled
}
