package kamchatka

import "fmt"

// Scenarios set the scoring cards and ask for a score plus some goals. The
// first 15 come with the base game; 16 to 35 are the expansion's, the last ten
// of those with landmarks.
type scenario struct {
	cards string // bear, deer, salmon, eagle, fox
	total int
	goals []goal
	marks [Habitats]string // landmark cards on offer
}

// goal is one condition beside the total.
type goal struct {
	kind string
	n    int // points or number
	a, b int // animals or habitats, or how many of them
}

// Goal kinds.
const (
	goalEachAnimal   = "eachAnimal"   // n points from every animal
	goalSomeAnimals  = "someAnimals"  // n points from a kinds of animal
	goalAnimal       = "animal"       // n points from animal a
	goalAnimals      = "animals"      // n points from animals together
	goalCountEach    = "countEach"    // n of every animal
	goalCount        = "count"        // n of animal a
	goalFull         = "full"         // n times the most animal a can score
	goalEachHabitat  = "eachHabitat"  // n points from every habitat
	goalSomeHabitats = "someHabitats" // n points from a habitats
	goalHabitat      = "habitat"      // n points from habitat a
	goalHabitats     = "habitats"     // n points from habitats together
	goalApart        = "apart"        // animal a never beside animal b
	goalBeside       = "beside"       // every animal a beside an animal b
	goalOff          = "off"          // animal a never on habitat b
	goalNoTouch      = "noTouch"      // habitat a never touches habitat b
	goalNature       = "nature"       // n nature tokens left
	goalPlaced       = "placed"       // n landmarks
	goalMarks        = "marks"        // n points from landmarks together
	goalMark         = "mark"         // n points from the landmark of habitat a
	goalMarkPair     = "markPair"     // n points from the landmarks of a and b
	goalSomeMarks    = "someMarks"    // n points from each of a landmarks
)

const baseScenarios = 15

var scenarios = []scenario{
	{cards: "AAAAA", total: 80},
	{cards: "BBBBB", total: 80},
	{cards: "CCCCC", total: 80},
	{cards: "DDDDD", total: 85},
	{cards: "CDBBB", total: 85, goals: []goal{{goalFull, 3, Fox, 0}}},
	{cards: "DBCCB", total: 85, goals: []goal{{kind: goalCountEach, n: 4}}},
	{cards: "BCCDC", total: 90, goals: []goal{{goalAnimal, 20, Eagle, 0}}},
	{cards: "CBBAD", total: 90, goals: []goal{{kind: goalNature, n: 5}, {goalApart, 0, Bear, Deer}}},
	{cards: "CADCB", total: 90, goals: []goal{{kind: goalEachAnimal, n: 10}, {kind: goalEachHabitat, n: 5}}},
	{cards: "CBDBB", total: 95, goals: []goal{{kind: goalAnimals, n: 60}, {goalSomeHabitats, 7, 3, 0}}},
	{cards: "BAACA", total: 95, goals: []goal{{goalAnimal, 30, Bear, 0}, {goalNoTouch, 0, Forest, River}}},
	{cards: "ABAAC", total: 95, goals: []goal{{goalFull, 1, Salmon, 0}, {goalOff, 0, Deer, Forest}, {goalSomeHabitats, 12, 1, 0}}},
	{cards: "DCCBC", total: 100, goals: []goal{{goalFull, 1, Deer, 0}, {goalCount, 5, Eagle, 0}, {goalBeside, 0, Eagle, Deer}}},
	{cards: "ACBAD", total: 100, goals: []goal{{goalNoTouch, 0, Volcano, Tundra}, {goalNoTouch, 0, Spring, River}, {kind: goalHabitats, n: 35}}},
	{cards: "ADADA", total: 100, goals: []goal{{kind: goalNature, n: 5}, {goalSomeHabitats, 7, 3, 0}, {goalSomeAnimals, 20, 2, 0}}},

	{cards: "GDDAE", total: 85},
	{cards: "CGFDB", total: 85},
	{cards: "ECGFA", total: 85},
	{cards: "AFCGF", total: 90, goals: []goal{{kind: goalCountEach, n: 3}}},
	{cards: "DAEEG", total: 90, goals: []goal{{goalFull, 1, Salmon, 0}}},
	{cards: "FEGBE", total: 90, goals: []goal{{goalApart, 0, Fox, Deer}}},
	{cards: "GEEGD", total: 95, goals: []goal{{goalHabitat, 10, Spring, 0}, {goalSomeAnimals, 20, 2, 0}}},
	{cards: "FGAEG", total: 95, goals: []goal{{goalFull, 3, Fox, 0}, {goalSomeHabitats, 7, 2, 0}}},
	{cards: "EFGGG", total: 95, goals: []goal{{goalBeside, 0, Eagle, Fox}, {goalNoTouch, 0, River, Volcano}, {goalCount, 4, Bear, 0}}},
	{cards: "GGFFF", total: 100, goals: []goal{{kind: goalAnimals, n: 60}, {goalHabitat, 10, Tundra, 0}, {goalOff, 0, Fox, Forest}}},

	{cards: "CBAEG", total: 85, goals: []goal{{kind: goalMarks, n: 5}},
		marks: [Habitats]string{"AF", "BG", "CH", "DI", "EJ"}},
	{cards: "BCFGA", total: 85, goals: []goal{{goalMark, 4, Forest, 0}},
		marks: [Habitats]string{"CI", "DH", "DF", "LJ", "FG"}},
	{cards: "EGBBD", total: 90, goals: []goal{{kind: goalPlaced, n: 3}, {goalHabitat, 12, River, 0}},
		marks: [Habitats]string{"HG", "CL", "BE", "CK", "BI"}},
	{cards: "AFGDB", total: 95, goals: []goal{{kind: goalMarks, n: 8}, {kind: goalEachAnimal, n: 10}},
		marks: [Habitats]string{"EL", "FI", "AK", "FG", "DH"}},
	{cards: "GDECF", total: 95, goals: []goal{{goalMarkPair, 7, River, Spring}, {goalFull, 1, Deer, 0}},
		marks: [Habitats]string{"DJ", "AK", "GL", "AE", "AL"}},
	{cards: "EGCAE", total: 100, goals: []goal{{kind: goalPlaced, n: 4}, {kind: goalHabitats, n: 35}},
		marks: [Habitats]string{"BK", "EJ", "IJ", "BH", "CK"}},
	{cards: "FAGFC", total: 100, goals: []goal{{goalSomeMarks, 4, 2, 0}, {goalNoTouch, 0, Tundra, Spring}},
		marks: [Habitats]string{"IG", "HE", "DK", "FG", "BJ"}},
	{cards: "FEDGF", total: 105, goals: []goal{{goalSomeMarks, 5, 2, 0}, {kind: goalNature, n: 5}, {goalApart, 0, Eagle, Salmon}},
		marks: [Habitats]string{"CE", "LD", "FG", "CH", "DK"}},
	{cards: "DFEFG", total: 110, goals: []goal{{kind: goalPlaced, n: 5}, {kind: goalEachAnimal, n: 10}, {goalSomeHabitats, 10, 1, 0}},
		marks: [Habitats]string{"AL", "FG", "BJ", "DI", "EF"}},
	{cards: "GEFEE", total: 115, goals: []goal{{kind: goalMarks, n: 15}, {goalSomeAnimals, 15, 3, 0}, {goalNoTouch, 0, River, Forest}},
		marks: [Habitats]string{"DF", "BA", "CL", "EK", "HG"}},
}

func (s *scenario) landmarks() bool { return s.marks[0] != "" }

// Names used in goals and the log.
var (
	animalNames  = [Animals]string{"불곰", "순록", "연어", "참수리", "여우"}
	habitatNames = [Habitats]string{"화산", "침엽수림", "툰드라", "온천", "강"}
)

// particle picks the Korean particle for a word by its last syllable.
func particle(word, afterConsonant, afterVowel string) string {
	r := []rune(word)
	if last := r[len(r)-1]; last >= '가' && last <= '힣' && (last-'가')%28 != 0 {
		return word + afterConsonant
	}
	return word + afterVowel
}

func (g goal) text() string {
	an := func(i int) string { return animalNames[i] }
	hab := func(i int) string { return habitatNames[i] }
	switch g.kind {
	case goalEachAnimal:
		return fmt.Sprintf("모든 동물에서 각각 %d점 이상", g.n)
	case goalSomeAnimals:
		return fmt.Sprintf("동물 %d종에서 각각 %d점 이상", g.a, g.n)
	case goalAnimal:
		return fmt.Sprintf("%s에서 %d점 이상", an(g.a), g.n)
	case goalAnimals:
		return fmt.Sprintf("동물 점수 합계 %d점 이상", g.n)
	case goalCountEach:
		return fmt.Sprintf("모든 동물을 %d마리 이상씩 놓기", g.n)
	case goalCount:
		return fmt.Sprintf("%s %d마리 이상 놓기", an(g.a), g.n)
	case goalFull:
		switch g.a {
		case Salmon:
			return fmt.Sprintf("점수표 최대 길이의 연어 떼 %d개", g.n)
		case Deer:
			return fmt.Sprintf("점수표 최고점 순록 무리 %d개", g.n)
		}
		return fmt.Sprintf("최고점을 받는 %s %d마리", an(g.a), g.n)
	case goalEachHabitat:
		return fmt.Sprintf("모든 지형에서 각각 %d점 이상", g.n)
	case goalSomeHabitats:
		return fmt.Sprintf("지형 %d종에서 각각 %d점 이상", g.a, g.n)
	case goalHabitat:
		return fmt.Sprintf("%s 지형에서 %d점 이상", hab(g.a), g.n)
	case goalHabitats:
		return fmt.Sprintf("지형 점수 합계 %d점 이상", g.n)
	case goalApart:
		return fmt.Sprintf("%s 옆에 %s 두지 않기", an(g.a), particle(an(g.b), "을", "를"))
	case goalBeside:
		return fmt.Sprintf("모든 %s 옆에 %s 두기", an(g.a), particle(an(g.b), "을", "를"))
	case goalOff:
		return fmt.Sprintf("%s 지형에 %s 두지 않기", hab(g.b), particle(an(g.a), "을", "를"))
	case goalNoTouch:
		return fmt.Sprintf("%s 맞닿게 놓지 않기", particle(particle(hab(g.a), "과", "와")+" "+hab(g.b), "을", "를"))
	case goalNature:
		return fmt.Sprintf("눈꽃 %d개 이상 남기기", g.n)
	case goalPlaced:
		return fmt.Sprintf("명소 %d개 이상 세우기", g.n)
	case goalMarks:
		return fmt.Sprintf("명소 점수 합계 %d점 이상", g.n)
	case goalMark:
		return fmt.Sprintf("%s 명소에서 %d점 이상", hab(g.a), g.n)
	case goalMarkPair:
		return fmt.Sprintf("%s %s 명소에서 합계 %d점 이상", particle(hab(g.a), "과", "와"), hab(g.b), g.n)
	default: // goalSomeMarks
		return fmt.Sprintf("명소 %d개에서 각각 %d점 이상", g.a, g.n)
	}
}

// met checks a goal against a landscape and its score.
func (g goal) met(b *board, cards *[Animals]int, s *Score) bool {
	atLeast := func(values []int, need int) int {
		n := 0
		for _, v := range values {
			if v >= need {
				n++
			}
		}
		return n
	}
	sum := func(values []int) (n int) {
		for _, v := range values {
			n += v
		}
		return n
	}
	habs := make([]int, Habitats)
	for h := range habs {
		habs[h] = s.Habitats[h] + s.Bonus[h]
	}
	counts := make([]int, Animals)
	for a := range counts {
		counts[a] = count(b.on[a])
	}
	switch g.kind {
	case goalEachAnimal:
		return atLeast(s.Animals[:], g.n) == Animals
	case goalSomeAnimals:
		return atLeast(s.Animals[:], g.n) >= g.a
	case goalAnimal:
		return s.Animals[g.a] >= g.n
	case goalAnimals:
		return sum(s.Animals[:]) >= g.n
	case goalCountEach:
		return atLeast(counts, g.n) == Animals
	case goalCount:
		return counts[g.a] >= g.n
	case goalFull:
		return b.full(g.a, cards[g.a]) >= g.n
	case goalEachHabitat:
		return atLeast(habs, g.n) == Habitats
	case goalSomeHabitats:
		return atLeast(habs, g.n) >= g.a
	case goalHabitat:
		return habs[g.a] >= g.n
	case goalHabitats:
		return sum(habs) >= g.n
	case goalApart:
		return b.around(b.on[g.a])&b.on[g.b] == 0
	case goalBeside:
		for m := b.on[g.a]; m != 0; m &= m - 1 {
			if b.near[first(m)]&b.on[g.b] == 0 {
				return false
			}
		}
		return true
	case goalOff:
		return b.on[g.a]&b.has[g.b] == 0
	case goalNoTouch:
		return !b.touch(uint8(g.a), uint8(g.b))
	case goalNature:
		return s.Nature >= g.n
	case goalPlaced:
		n := 0
		for _, c := range b.mark {
			if c != none {
				n++
			}
		}
		return n >= g.n
	case goalMarks:
		return sum(s.Marks[:]) >= g.n
	case goalMark:
		return s.Marks[g.a] >= g.n
	case goalMarkPair:
		return s.Marks[g.a]+s.Marks[g.b] >= g.n
	default: // goalSomeMarks
		return atLeast(s.Marks[:], g.n) >= g.a
	}
}

// full counts how often an animal scores the most its card allows. Only the
// cards that scenarios ask about are covered.
func (b *board) full(a, card int) int {
	n := 0
	switch a {
	case Fox:
		top := map[int]int{cardA: 5, cardB: 7, cardC: 6, cardE: 4, cardF: 4, cardG: 5}[card]
		for m := b.on[Fox]; m != 0; m &= m - 1 {
			if b.fox(first(m), card) == top {
				n++
			}
		}
	case Salmon:
		size := map[int]int{cardA: 7, cardB: 5, cardC: 5, cardE: 6, cardF: 7, cardG: 5}[card]
		for left := b.on[Salmon]; left != 0; {
			run := flood(first(left), b.on[Salmon], &b.near)
			left &^= run
			if count(run) >= size && b.isRun(run) && (card != cardE || b.zigzag(run)) {
				n++
			}
		}
	case Deer:
		if card == cardC {
			for left := b.on[Deer]; left != 0; {
				g := flood(first(left), b.on[Deer], &b.near)
				left &^= g
				if count(g) >= 8 {
					n++
				}
			}
			return n
		}
		// Card D: closed rings of six.
		for m := b.on[Deer]; m != 0; m &= m - 1 {
			at, ring := first(m), set(0)
			for d := 0; d < 6 && at >= 0; d++ {
				ring |= 1 << at
				at = b.walk(at, d, b.on[Deer])
			}
			if at == first(m) && count(ring) == 6 {
				n++
			}
		}
	}
	return n
}

// touch: somewhere two tiles meet with one habitat on one side of the edge
// and the other habitat across it.
func (b *board) touch(h1, h2 uint8) bool {
	for i := 0; i < b.n; i++ {
		for d := 0; d < 3; d++ {
			j := int(b.at[int(b.pos[i])+step[d]]) - 1
			if j < 0 {
				continue
			}
			x, y := b.tile[i].edge(d, int(b.rot[i])), b.tile[j].edge(d+3, int(b.rot[j]))
			if x == h1 && y == h2 || x == h2 && y == h1 {
				return true
			}
		}
	}
	return false
}
