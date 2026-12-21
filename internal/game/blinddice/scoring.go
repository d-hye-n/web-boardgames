package blinddice

type Category string

const (
	CatOnes      Category = "ones"
	CatTwos      Category = "twos"
	CatThrees    Category = "threes"
	CatFours     Category = "fours"
	CatFives     Category = "fives"
	CatSixes     Category = "sixes"
	CatTotal     Category = "total"
	CatFullHouse Category = "full_house" // 2·3 dice
	CatStraight4 Category = "straight4"
	CatStraight5 Category = "straight5"
	CatFour      Category = "four"
	CatFive      Category = "five" // 5 dice or joker
)

// CategoryMeta is UI metadata for a slot.
type CategoryMeta struct {
	ID      Category `json:"id"`
	Label   string   `json:"label"`
	Section string   `json:"section"` // "number" | "combo"
	Rule    string   `json:"rule"`
}

// Categories lists the 12 slots in display order.
var Categories = []CategoryMeta{
	{CatOnes, "1", "number", "눈이 1인 주사위의 합"},
	{CatTwos, "2", "number", "눈이 2인 주사위의 합"},
	{CatThrees, "3", "number", "눈이 3인 주사위의 합"},
	{CatFours, "4", "number", "눈이 4인 주사위의 합"},
	{CatFives, "5", "number", "눈이 5인 주사위의 합"},
	{CatSixes, "6", "number", "눈이 6인 주사위의 합"},
	{CatTotal, "총합", "combo", "주사위 5개의 합"},
	{CatFullHouse, "2·3 다이스", "combo", "같은 눈 2개 + 같은 눈 3개 → 20점"},
	{CatStraight4, "4연속", "combo", "연속된 눈 4개 (6-1 연결) → 20점"},
	{CatStraight5, "5연속", "combo", "연속된 눈 5개 (6-1 연결) → 30점"},
	{CatFour, "4 다이스", "combo", "같은 눈 4개 이상 → 20점"},
	{CatFive, "5 다이스 / 조커", "combo", "같은 눈 5개 → 40점, 아니면 성립한 다른 조합 점수"},
}

var faceCat = map[Category]int{CatOnes: 1, CatTwos: 2, CatThrees: 3, CatFours: 4, CatFives: 5, CatSixes: 6}

func validCategory(c Category) bool {
	for _, m := range Categories {
		if m.ID == c {
			return true
		}
	}
	return false
}

// DiceForFix returns how many faces the main player and the opponent choose
// after the main player keeps `fixed` rolled dice.
func DiceForFix(fixed int) (mainN, oppN int) {
	switch fixed {
	case 1:
		return 2, 2
	case 2:
		return 1, 2
	case 3:
		return 1, 1
	}
	return 0, 0
}

func counts(d [5]int) [7]int {
	var c [7]int
	for _, v := range d {
		if v >= 1 && v <= 6 {
			c[v]++
		}
	}
	return c
}

// hasCyclicRun reports whether n distinct cyclically consecutive faces
// (1 and 6 are adjacent) are present.
func hasCyclicRun(c [7]int, n int) bool {
	for start := 1; start <= 6; start++ {
		ok := true
		for k := 0; k < n; k++ {
			if c[(start-1+k)%6+1] == 0 {
				ok = false
				break
			}
		}
		if ok {
			return true
		}
	}
	return false
}

// comboScore returns the base score of a combination slot (without joker).
func comboScore(d [5]int, cat Category) int {
	c := counts(d)
	maxC := 0
	for f := 1; f <= 6; f++ {
		if c[f] > maxC {
			maxC = c[f]
		}
	}
	switch cat {
	case CatFullHouse:
		has2, has3 := false, false
		for f := 1; f <= 6; f++ {
			if c[f] == 2 {
				has2 = true
			}
			if c[f] == 3 {
				has3 = true
			}
		}
		if has2 && has3 {
			return 20
		}
	case CatStraight4:
		if hasCyclicRun(c, 4) {
			return 20
		}
	case CatStraight5:
		if hasCyclicRun(c, 5) {
			return 30
		}
	case CatFour:
		if maxC >= 4 {
			return 20
		}
	}
	return 0
}

// Score returns the points the dice earn in a category.
func Score(d [5]int, cat Category) int {
	if f, ok := faceCat[cat]; ok {
		return counts(d)[f] * f
	}
	switch cat {
	case CatTotal:
		s := 0
		for _, v := range d {
			s += v
		}
		return s
	case CatFive:
		if counts(d)[d[0]] == 5 {
			return 40
		}
		// Joker: the best other combination these dice satisfy.
		best := 0
		for _, k := range []Category{CatFullHouse, CatStraight4, CatStraight5, CatFour} {
			if s := comboScore(d, k); s > best {
				best = s
			}
		}
		return best
	}
	return comboScore(d, cat)
}

// LegalCategories returns the open slots the player may fill: those the dice
// satisfy (score > 0); only when none qualifies, any open slot (for 0 points).
func LegalCategories(scores map[Category]*int, d [5]int) []Category {
	var sat, open []Category
	for _, m := range Categories {
		if scores[m.ID] != nil {
			continue
		}
		open = append(open, m.ID)
		if Score(d, m.ID) > 0 {
			sat = append(sat, m.ID)
		}
	}
	if len(sat) > 0 {
		return sat
	}
	return open
}

func (p *PlayerState) recompute() {
	t, n := 0, 0
	for _, v := range p.Scores {
		if v != nil {
			t += *v
			n++
		}
	}
	p.Total, p.FilledCount = t, n
}
