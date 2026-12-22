package kamchatka

import "math/bits"

// Scoring cards: each animal has seven, A to G (E to G came with the
// expansion), and the family and intermediate cards replace all five.
const (
	cardA = iota
	cardB
	cardC
	cardD
	cardE
	cardF
	cardG
	CardLetters
	cardFamily = CardLetters
	cardMiddle = CardLetters + 1
)

// pay looks up the points for n in a table that starts at 1 and whose last
// entry goes for everything above.
func pay(n int, table ...int) int {
	if n <= 0 {
		return 0
	}
	return table[min(n, len(table))-1]
}

// exact is pay for tables that say nothing about larger numbers.
func exact(n int, table ...int) int {
	if n > len(table) {
		return 0
	}
	return pay(n, table...)
}

// animalScore is what an animal earns under a card.
func (b *board) animalScore(a, card int) int {
	switch card {
	case cardFamily, cardMiddle:
		sum := 0
		for left := b.on[a]; left != 0; {
			g := flood(first(left), b.on[a], &b.near)
			left &^= g
			if card == cardFamily {
				sum += pay(count(g), 2, 5, 9)
			} else {
				sum += pay(count(g), 0, 5, 8, 12)
			}
		}
		return sum
	}
	if b.on[a] == 0 {
		return 0
	}
	switch a {
	case Bear:
		return b.bears(card)
	case Deer:
		return b.deer(card)
	case Salmon:
		return b.salmon(card)
	case Eagle:
		return b.eagles(card)
	default:
		return b.foxes(card)
	}
}

// ---- bears: groups that keep away from each other ----

func (b *board) bears(card int) int {
	bears := b.on[Bear]
	sum, groups, sizes := 0, 0, 0
	for left := bears; left != 0; {
		g := flood(first(left), bears, &b.near)
		left &^= g
		n := count(g)
		switch card {
		case cardA:
			if n == 2 {
				groups++
			}
		case cardB:
			if n == 3 {
				sum += 10
			}
		case cardC:
			sum += exact(n, 2, 5, 8)
			if n <= 3 {
				sizes |= 1 << n
			}
		case cardD:
			sum += exact(n, 0, 5, 8, 13)
		case cardE: // alone, at the edge of the landscape
			if n == 1 && count(b.near[first(g)]) < 6 {
				sum += 3
			}
		case cardF: // three or more, next to all the other animals
			if n >= 3 {
				next, all := b.around(g), true
				for a := Bear + 1; a < Animals; a++ {
					all = all && b.on[a]&next != 0
				}
				if all {
					sum += 12
				}
			}
		case cardG:
			if n == 2 && g&b.has[Forest] != 0 {
				groups++
			}
		}
	}
	switch card {
	case cardA:
		return pay(groups, 4, 11, 19, 27)
	case cardC:
		if sizes == 1<<1|1<<2|1<<3 {
			sum += 3
		}
	case cardG:
		return pay(groups, 5, 12, 20, 29)
	}
	return sum
}

// ---- deer: formations, each deer in one of them ----

// piece is a group that could score, for best.
type piece struct {
	cells set
	worth int
}

// packing finds the most valuable way to split a set into pieces that do not
// share cells. Cells may be left out.
type packing struct {
	items []piece
	memo  map[set]int
}

func (p *packing) add(cells set, worth int) {
	if worth > 0 {
		p.items = append(p.items, piece{cells, worth})
	}
}

func (p *packing) best(left set) int {
	if left == 0 {
		return 0
	}
	big := count(left) > 7
	if big {
		if v, ok := p.memo[left]; ok {
			return v
		}
	}
	low := left & -left
	top := p.best(left &^ low) // this one stays out
	for _, c := range p.items {
		if c.cells&low != 0 && c.cells&^left == 0 {
			top = max(top, c.worth+p.best(left&^c.cells))
		}
	}
	if big {
		if p.memo == nil {
			p.memo = map[set]int{}
		}
		p.memo[left] = top
	}
	return top
}

// walk returns the cell one step on if it belongs to within, or -1.
func (b *board) walk(cell, d int, within set) int {
	j := int(b.at[int(b.pos[cell])+step[d%6]]) - 1
	if j >= 0 && within>>j&1 != 0 {
		return j
	}
	return -1
}

func (b *board) deer(card int) int {
	deer := b.on[Deer]
	if card == cardC {
		sum := 0
		for left := deer; left != 0; {
			g := flood(first(left), deer, &b.near)
			left &^= g
			sum += pay(count(g), 2, 4, 7, 10, 14, 18, 23, 28)
		}
		return sum
	}
	sum := 0
	others := b.taken()
	for left := deer; left != 0; {
		g := flood(first(left), deer, &b.near)
		left &^= g
		var p packing
		for m := g; m != 0; m &= m - 1 {
			i := first(m)
			one := set(1) << i
			switch card {
			case cardA: // straight lines of up to four
				p.add(one, 2)
				for d := 0; d < 3; d++ {
					line, at := one, i
					for n := 2; n <= 4; n++ {
						if at = b.walk(at, d, g); at < 0 {
							break
						}
						line |= 1 << at
						p.add(line, pay(n, 2, 5, 9, 13))
					}
				}
			case cardB, cardG: // one, two, a triangle, a diamond
				worth := func(cells set, n int) int {
					if card == cardB {
						return pay(n, 2, 5, 9, 13)
					}
					if cells&b.has[Tundra] == 0 {
						return 0
					}
					return pay(n, 3, 6, 10, 14)
				}
				p.add(one, worth(one, 1))
				for d := 0; d < 3; d++ {
					if j := b.walk(i, d, g); j >= 0 {
						pair := one | 1<<j
						p.add(pair, worth(pair, 2))
						if k := b.walk(i, d+1, g); k >= 0 {
							if l := b.walk(j, d+1, g); l >= 0 {
								four := pair | 1<<k | 1<<l
								p.add(four, worth(four, 4))
							}
						}
					}
				}
				b.triangles(i, g, func(three set) { p.add(three, worth(three, 3)) })
			case cardD, cardE: // arcs of a ring
				if card == cardD {
					p.add(one, 2)
				}
				for d := 0; d < 6; d++ {
					arc, at := one, i
					for n := 2; n <= 6; n++ {
						if at = b.walk(at, d+n-2, g); at < 0 {
							break
						}
						arc |= 1 << at
						if card == cardE {
							if n == 3 {
								p.add(arc, 1)
								break
							}
							continue
						}
						if n == 2 && d >= 3 || n == 6 && first(arc) != i {
							continue // found from its other end
						}
						p.add(arc, pay(n, 2, 5, 8, 12, 16, 21))
					}
				}
			case cardF: // triangles, less one point for every neighbour
				b.triangles(i, g, func(three set) { p.add(three, 13-count(b.around(three)&others)) })
			}
		}
		sum += p.best(g)
	}
	if card == cardE {
		return pay(sum, 10, 21, 33)
	}
	return sum
}

// triangles calls f for the two triangles that have cell i as their western
// corner.
func (b *board) triangles(i int, within set, f func(set)) {
	j := b.walk(i, 0, within)
	if j < 0 {
		return
	}
	for _, d := range [2]int{1, 5} {
		if k := b.walk(i, d, within); k >= 0 {
			f(1<<i | 1<<j | 1<<k)
		}
	}
}

// ---- salmon: runs, where no salmon has more than two others beside it ----

func (b *board) salmon(card int) int {
	fish := b.on[Salmon]
	others := b.taken()
	sum := 0
	for left := fish; left != 0; {
		run := flood(first(left), fish, &b.near)
		left &^= run
		if !b.isRun(run) {
			continue
		}
		n := count(run)
		switch card {
		case cardA:
			sum += pay(n, 2, 5, 8, 12, 16, 20, 25)
		case cardB:
			sum += pay(n, 2, 4, 9, 11, 17)
		case cardC:
			sum += pay(n, 0, 0, 10, 12, 15)
		case cardD:
			if n >= 3 {
				sum += n + count(b.around(run)&others)
			}
		case cardE:
			if b.zigzag(run) {
				sum += pay(n, 2, 5, 9, 13, 17, 21)
			}
		case cardF:
			sum += pay(n, 1, 3, 7, 10, 13, 17, 22) + count(b.around(run)&b.on[Bear])
		case cardG:
			sum += pay(n, 2, 4, 7, 10, 14) + count(run&b.has[River])
		}
	}
	return sum
}

func (b *board) isRun(group set) bool {
	for m := group; m != 0; m &= m - 1 {
		if count(b.near[first(m)]&group) > 2 {
			return false
		}
	}
	return true
}

// zigzag: the run turns one way, then the other, at every salmon.
func (b *board) zigzag(run set) bool {
	if count(run) < 3 {
		return true
	}
	at := -1
	for m := run; m != 0; m &= m - 1 {
		if i := first(m); count(b.near[i]&run) == 1 {
			at = i
			break
		}
	}
	if at < 0 {
		return false // a closed loop
	}
	seen, d1, d2 := set(1)<<at, -1, -1 // directions of the last two steps
	for seen != run {
		next := b.near[at] & run &^ seen
		j := first(next)
		d, _ := b.aligned(at, j)
		if d2 < 0 {
			if d1 >= 0 && (d-d1+6)%6 != 1 && (d1-d+6)%6 != 1 {
				return false
			}
		} else if d != d2 {
			return false
		}
		d2, d1 = d1, d
		seen |= next
		at = j
	}
	return true
}

// ---- eagles: alone in the sky, but in sight of each other ----

// sight reports whether two eagles see each other: on a line, not side by
// side, no eagle in between.
func (b *board) sight(i, j int) (between set, ok bool) {
	if b.near[i]>>j&1 != 0 {
		return 0, false
	}
	between, ok = b.between(i, j)
	return between, ok && between&b.on[Eagle] == 0
}

func (b *board) eagles(card int) int {
	eagles := b.on[Eagle]
	switch card {
	case cardA:
		n := 0
		for m := eagles; m != 0; m &= m - 1 {
			if b.near[first(m)]&eagles == 0 {
				n++
			}
		}
		return pay(n, 2, 5, 8, 11, 14, 18, 22, 26)
	case cardF:
		n := 0
		for m := eagles; m != 0; m &= m - 1 {
			if b.seesFox(first(m)) {
				n++
			}
		}
		return pay(n, 2, 5, 8, 10, 16, 18, 25)
	}
	var sees [maxCells]set
	var p packing
	lines := 0
	for m := eagles; m != 0; m &= m - 1 {
		i := first(m)
		for o := m & (m - 1); o != 0; o &= o - 1 {
			j := first(o)
			mid, ok := b.sight(i, j)
			if !ok {
				continue
			}
			lines++
			sees[i] |= 1 << j
			sees[j] |= 1 << i
			n := 0
			switch card {
			case cardD:
				for a := range b.on {
					if a != Eagle && b.on[a]&mid != 0 {
						n++
					}
				}
				p.add(1<<i|1<<j, pay(n, 4, 7, 9))
			case cardG:
				for h := range b.has {
					if b.has[h]&mid != 0 {
						n++
					}
				}
				if n >= 3 {
					p.add(1<<i|1<<j, 1)
				}
			}
		}
	}
	n := 0
	switch card {
	case cardB:
		for m := eagles; m != 0; m &= m - 1 {
			if i := first(m); sees[i] != 0 && b.near[i]&eagles == 0 {
				n++
			}
		}
		return pay(n, 0, 5, 9, 12, 16, 20, 24, 28)
	case cardC:
		return 3 * lines
	case cardE:
		for m := eagles; m != 0; m &= m - 1 {
			i := first(m)
			if count(sees[i]) == 1 && count(sees[first(sees[i])]) == 1 {
				n++
			}
		}
		return 7 * (n / 2)
	case cardD:
		return p.best(eagles)
	default:
		return pay(p.best(eagles), 7, 14, 22, 30)
	}
}

// seesFox: a fox on a line from the eagle, not side by side with it, with no
// other fox or eagle in the way.
func (b *board) seesFox(i int) bool {
	stop := b.on[Fox] | b.on[Eagle]
	for m := b.on[Fox] &^ b.near[i]; m != 0; m &= m - 1 {
		if mid, ok := b.between(i, first(m)); ok && mid&stop == 0 {
			return true
		}
	}
	return false
}

// ---- foxes: what lives next door ----

func (b *board) foxes(card int) int {
	foxes := b.on[Fox]
	if card == cardD {
		var p packing
		for m := foxes; m != 0; m &= m - 1 {
			i := first(m)
			for o := b.near[i] & foxes &^ (1<<(i+1) - 1); o != 0; o &= o - 1 {
				pair := set(1)<<i | 1<<first(o)
				p.add(pair, pay(b.pairs(b.around(pair)), 5, 7, 9, 11))
			}
		}
		return p.best(foxes)
	}
	sum := 0
	for m := foxes; m != 0; m &= m - 1 {
		sum += b.fox(first(m), card)
	}
	return sum
}

// pairs counts the animals, foxes aside, found at least twice in a set.
func (b *board) pairs(in set) int {
	n := 0
	for a := range b.on {
		if a != Fox && count(b.on[a]&in) >= 2 {
			n++
		}
	}
	return n
}

// fox is one fox's points on every card but D.
func (b *board) fox(i, card int) int {
	next := b.near[i]
	kinds, most := 0, 0
	for a := range b.on {
		n := count(b.on[a] & next)
		if n > 0 {
			kinds++
		}
		if a != Fox {
			most = max(most, n)
		}
	}
	switch card {
	case cardA:
		return kinds
	case cardB:
		return pay(b.pairs(next), 3, 5, 7)
	case cardC:
		return most
	case cardE:
		return pay(count(next&b.taken()), 0, 0, 0, 2, 2, 4)
	case cardF:
		if kinds == 2 {
			return 4
		}
		return 0
	default:
		var habs uint8
		for m := next; m != 0; m &= m - 1 {
			j := first(m)
			d, _ := b.aligned(j, i)
			habs |= 1 << b.tile[j].edge(d, int(b.rot[j]))
		}
		return bits.OnesCount8(habs)
	}
}

// ---- landmarks ----

// Landmark cards. Every habitat has its own twelve; the last three came as a
// promotional extra.
const (
	markOne1  = iota // A, B, C: a point per animal of one kind on the habitat
	markOne2         //
	markOne3         //
	markTwo          // D: a point per animal of the other two kinds
	markKinds        // E: a point per kind of animal in the largest corridor
	markKeys         // F: 3 points per pair of occupied keystones
	markAll          // G: a point per corridor
	markWide         // H: 2 points per corridor of two tiles or more
	markJoin         // I: the two largest corridors count as one
	markPlus         // J: the largest corridor counts as two tiles longer
	markFew          // K: 6 points, less one per corridor
	markFlat         // L: 3 points
	MarkCards
	markPairs = MarkCards     // P2: a point per pair of one kind on the habitat
	markLarge = MarkCards + 1 // P3: points for the size of the largest corridor
	markGift  = MarkCards + 2 // P1: something else on every habitat
	allMarks  = MarkCards + 3
)

// markAnimals are the kinds that cards A to C count, and D the two others.
var markAnimals = [Habitats][Animals]int{
	Volcano: {Eagle, Bear, Deer, Fox, Salmon},
	Forest:  {Bear, Deer, Fox, Salmon, Eagle},
	Tundra:  {Deer, Fox, Salmon, Bear, Eagle},
	Spring:  {Fox, Salmon, Eagle, Bear, Deer},
	River:   {Salmon, Eagle, Bear, Deer, Fox},
}

// markScore is what a landmark card pays at the end. Cards I and J pay
// through the corridor instead, see habitat.
func (b *board) markScore(h, card int) int {
	on := func(a int) int { return count(b.on[a] & b.has[h]) }
	who := markAnimals[h]
	big, _, all, wide, largest := b.corridors(h)
	switch card {
	case markOne1, markOne2, markOne3:
		return on(who[card])
	case markTwo:
		return on(who[3]) + on(who[4])
	case markKinds:
		best := 0
		for _, c := range largest {
			n := 0
			for a := range b.on {
				if b.on[a]&c != 0 {
					n++
				}
			}
			best = max(best, n)
		}
		return best
	case markKeys:
		return 3 * (count(b.key&b.has[h]&b.taken()) / 2)
	case markAll:
		return all
	case markWide:
		return 2 * wide
	case markFew:
		return max(0, 6-all)
	case markFlat:
		return 3
	case markPairs:
		n := 0
		for a := range b.on {
			n += on(a) / 2
		}
		return n
	case markLarge:
		if big < 5 {
			return 0
		}
		return pay(big/2-1, 1, 2, 3, 4, 5)
	case markGift:
		switch h {
		case Volcano: // a point per animal around the crater
			cell := int(b.mark[h])
			if cell == none {
				cell = b.n - 1 // where it would go now
			}
			return count(b.near[cell] & b.taken())
		case Tundra: // 4 points, less one per tundra tile left empty
			empty := b.has[h] &^ b.taken()
			for _, c := range b.mark {
				if c != none {
					empty &^= 1 << c
				}
			}
			return max(0, 4-count(empty))
		case Spring:
			return 4
		case River: // a point per three river tiles, connected or not
			return count(b.has[h]) / 3
		}
		// Forest pays 3 nature tokens at once instead, see giftNature.
	}
	return 0
}

// giftNature is what a landmark card pays in nature tokens when it is taken.
func giftNature(h, card int) int {
	if h == Forest && card == markGift {
		return 3
	}
	return 0
}

// habitat is the length of the longest corridor as it scores, landmark
// bonuses included. card is the habitat's landmark card or none.
func (b *board) habitat(h, card int) int {
	switch card {
	case markJoin:
		big, second, _, _, _ := b.corridors(h)
		return big + second
	case markPlus:
		return b.largest(h) + 2
	}
	return b.largest(h)
}

// Score is one player's result, item by item.
type Score struct {
	Animals  [Animals]int  `json:"animals"`
	Habitats [Habitats]int `json:"habitats"`
	Bonus    [Habitats]int `json:"bonus"` // for the longest corridors at the table
	Marks    [Habitats]int `json:"marks"` // landmark cards
	Nature   int           `json:"nature"`
	Total    int           `json:"total"`
}

func (s *Score) add() {
	s.Total = s.Nature
	for a := range s.Animals {
		s.Total += s.Animals[a]
	}
	for h := range s.Habitats {
		s.Total += s.Habitats[h] + s.Bonus[h] + s.Marks[h]
	}
}

// ownScore is everything but the bonus for the longest corridors.
func (b *board) ownScore(cards *[Animals]int, marks *[Habitats]int8, nature int) Score {
	s := Score{Nature: nature}
	for a := range s.Animals {
		s.Animals[a] = b.animalScore(a, cards[a])
	}
	for h := range s.Habitats {
		card := int(marks[h])
		s.Habitats[h] = b.habitat(h, card)
		if card != none {
			s.Marks[h] = b.markScore(h, card)
		}
	}
	s.add()
	return s
}

// addMajority gives out the bonus for the longest corridor of each habitat.
func addMajority(scores []Score) {
	for h := 0; h < Habitats; h++ {
		if len(scores) == 1 {
			if scores[0].Habitats[h] >= 7 {
				scores[0].Bonus[h] = 2
			}
			continue
		}
		big, second, firsts, seconds := 0, 0, 0, 0
		for i := range scores {
			switch n := scores[i].Habitats[h]; {
			case n > big:
				second, seconds = big, firsts
				big, firsts = n, 1
			case n == big:
				firsts++
			case n > second:
				second, seconds = n, 1
			case n == second:
				seconds++
			}
		}
		for i := range scores {
			n, bonus := scores[i].Habitats[h], &scores[i].Bonus[h]
			switch {
			case n == big && len(scores) == 2:
				*bonus = 3 - firsts
			case n == big:
				*bonus = max(1, 4-firsts)
			case n == second && len(scores) > 2 && firsts == 1 && seconds == 1:
				*bonus = 1
			}
		}
	}
	for i := range scores {
		scores[i].add()
	}
}
