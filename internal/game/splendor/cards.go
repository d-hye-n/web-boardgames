package splendor

// Gem colors. The five standard colors are 0..4; Gold (joker) is 5.
const (
	White = iota // 다이아몬드
	Blue         // 사파이어
	Green        // 에메랄드
	Red          // 루비
	Black        // 오닉스
	Gold         // 황금(조커)
)

const nColors = 5 // standard gem colors (excludes gold)

// colorKeys maps a gem index to the string the frontend uses.
var colorKeys = [6]string{"white", "blue", "green", "red", "black", "gold"}

// colorLabel is the Korean label for messages.
var colorLabel = [6]string{"다이아", "사파이어", "에메랄드", "루비", "오닉스", "황금"}

// Card is one development card.
type Card struct {
	ID     int      `json:"id"`
	Tier   int      `json:"tier"`  // 1..3
	Bonus  int      `json:"bonus"` // gem index 0..4 (permanent discount)
	Points int      `json:"points"`
	Cost   [5]int   `json:"-"`
	CostJS []costJS `json:"cost"` // non-zero costs, for the UI
}

type costJS struct {
	Color string `json:"color"`
	Count int    `json:"count"`
}

// Noble is a tile earned by owning enough bonuses.
type Noble struct {
	ID       int      `json:"id"`
	Points   int      `json:"points"`
	Requires [5]int   `json:"-"`
	ReqJS    []costJS `json:"requires"`
}

// cardPattern defines a card relative to its bonus color, so every color gets
// a rotated copy and the deck stays color-symmetric. offset i means color
// (bonus+i)%5. amount is the token cost at that color.
type cardPattern struct {
	points  int
	offsets map[int]int
}

// Tier 1: 8 cards per color (7 worth 0 points, 1 worth 1 point), small costs.
var tier1Patterns = []cardPattern{
	{0, map[int]int{2: 1, 3: 1, 4: 1}},
	{0, map[int]int{1: 1, 2: 2, 3: 1}},
	{0, map[int]int{1: 2, 3: 2}},
	{0, map[int]int{2: 3}},
	{0, map[int]int{1: 1, 2: 1, 3: 1, 4: 1}},
	{0, map[int]int{1: 2, 2: 1, 4: 1}},
	{0, map[int]int{3: 2, 4: 1}},
	{1, map[int]int{2: 4}}, // 한 색 4개 → 1점 (고전 패턴)
}

// Tier 2: 6 cards per color, points 1/1/2/2/3/3, medium costs.
var tier2Patterns = []cardPattern{
	{1, map[int]int{2: 2, 3: 3}},
	{1, map[int]int{3: 3, 4: 2}},
	{2, map[int]int{1: 5}}, // 한 색 5개 → 2점
	{2, map[int]int{2: 4, 3: 1, 4: 1}},
	{3, map[int]int{2: 6}}, // 한 색 6개 → 3점
	{3, map[int]int{1: 3, 3: 5}},
}

// Tier 3: 4 cards per color, points 3/4/4/5, high costs.
var tier3Patterns = []cardPattern{
	{3, map[int]int{1: 3, 3: 3, 4: 5}},
	{4, map[int]int{2: 7}}, // 한 색 7개 → 4점
	{4, map[int]int{1: 3, 2: 6, 3: 3}},
	{5, map[int]int{1: 3, 2: 7}}, // 7+3 → 5점
}

// noblePatterns define the 10 noble tiles relative to a base color.
// "pair" = 4+4 of two colors; "triple" = 3+3+3 of three colors.
type noblePattern struct {
	amount int
	count  int // how many consecutive colors (2 or 3)
}

var noblePatterns = []noblePattern{
	{4, 2}, {4, 2}, {4, 2}, {4, 2}, {4, 2},
	{3, 3}, {3, 3}, {3, 3}, {3, 3}, {3, 3},
}

func rot(base, off int) int { return (base + off) % nColors }

func costToJS(cost [5]int) []costJS {
	out := []costJS{}
	for c := 0; c < nColors; c++ {
		if cost[c] > 0 {
			out = append(out, costJS{Color: colorKeys[c], Count: cost[c]})
		}
	}
	return out
}

// buildDeck returns all 90 development cards grouped by tier (index 0 = tier 1).
func buildDeck() [3][]*Card {
	var decks [3][]*Card
	id := 1
	tiers := [3][]cardPattern{tier1Patterns, tier2Patterns, tier3Patterns}
	for ti, patterns := range tiers {
		for bonus := 0; bonus < nColors; bonus++ {
			for _, p := range patterns {
				var cost [5]int
				for off, amt := range p.offsets {
					cost[rot(bonus, off)] = amt
				}
				c := &Card{
					ID:     id,
					Tier:   ti + 1,
					Bonus:  bonus,
					Points: p.points,
					Cost:   cost,
				}
				c.CostJS = costToJS(cost)
				decks[ti] = append(decks[ti], c)
				id++
			}
		}
	}
	return decks
}

// buildNobles returns the 10 noble tiles.
func buildNobles() []*Noble {
	nobles := make([]*Noble, 0, len(noblePatterns))
	for i, p := range noblePatterns {
		var req [5]int
		base := i % nColors
		for k := 0; k < p.count; k++ {
			req[rot(base, k)] = p.amount
		}
		n := &Noble{ID: 100 + i, Points: 3, Requires: req}
		for c := 0; c < nColors; c++ {
			if req[c] > 0 {
				n.ReqJS = append(n.ReqJS, costJS{Color: colorKeys[c], Count: req[c]})
			}
		}
		nobles = append(nobles, n)
	}
	return nobles
}
