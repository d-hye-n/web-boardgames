package london

import (
	"errors"
	mrand "math/rand"
)

// newTable deals the boat era.
func newTable(n int, short bool, rng *mrand.Rand) *table {
	t := &table{N: int8(n), Short: short, Coal: coalStart, Iron: ironStart, Round: 1, Actions: 1}
	for i := range t.Slots {
		t.Slots[i].Seat = -1
	}
	for i := range t.Links {
		t.Links[i] = -1
	}
	for i := range t.Seats[:n] {
		t.Seats[i] = seatState{Money: startCash, Income: incomeStart, Roads: numRoads}
	}
	for i, s := range rng.Perm(n) {
		t.Order[i] = int8(s)
	}
	tiles := buyerTiles(n)
	rng.Shuffle(len(tiles), func(i, j int) { tiles[i], tiles[j] = tiles[j], tiles[i] })
	for _, p := range ports {
		if n < p.MinPlayers {
			continue
		}
		for k := 0; k < p.Spaces; k++ {
			t.Buyers[t.NBuyers] = buyer{Node: p.Node, Set: tiles[t.NBuyers], Jar: tiles[t.NBuyers] != 0}
			t.NBuyers++
		}
	}
	t.shuffle(rng, buildDeck(n))
	for s := int8(0); s < t.N; s++ {
		for k := 0; k < handSize; k++ {
			t.draw(s)
		}
		// Everyone's ninth card starts the discards, unseen.
		t.NDeck--
		t.Pile[t.Deck[t.NDeck]]++
	}
	return t
}

func (t *table) shuffle(rng *mrand.Rand, cards []int8) {
	rng.Shuffle(len(cards), func(i, j int) { cards[i], cards[j] = cards[j], cards[i] })
	t.NDeck = int8(copy(t.Deck[:], cards))
}

func (t *table) draw(seat int8) {
	if t.NDeck > 0 && t.Seats[seat].NHand < handSize {
		t.NDeck--
		t.gain(seat, t.Deck[t.NDeck])
	}
}

func (t *table) handsEmpty() bool {
	if t.NDeck > 0 {
		return false
	}
	for _, s := range t.Seats[:t.N] {
		if s.NHand > 0 {
			return false
		}
	}
	return true
}

func (t *table) endTurn() {
	seat := t.Order[t.Pos]
	for t.NDeck > 0 && t.Seats[seat].NHand < handSize {
		t.draw(seat)
	}
	if t.Pos+1 < t.N {
		t.Pos++
		t.startTurn()
		return
	}
	t.endRound()
}

func (t *table) startTurn() {
	t.Phase = phaseAct
	t.Actions = 2
	if !t.Rail && t.Round == 1 {
		t.Actions = 1
	}
}

// endRound sets the new order, least spent first, and pays everyone.
func (t *table) endRound() {
	last := t.handsEmpty()
	for i := int8(1); i < t.N; i++ {
		for j := i; j > 0 && t.Seats[t.Order[j]].Spent < t.Seats[t.Order[j-1]].Spent; j-- {
			t.Order[j], t.Order[j-1] = t.Order[j-1], t.Order[j]
		}
	}
	for i := range t.Seats {
		t.Seats[i].Spent = 0
	}
	if last && t.Rail {
		t.endEra() // no income after the last round
		return
	}
	for _, seat := range t.Order[:t.N] {
		s := &t.Seats[seat]
		level := incomeLevel(int(s.Income))
		s.Money += int16(level)
		if s.Money < 0 {
			s.Debt, s.Money = -s.Money, 0
			t.say("debt", seat, true, "%s님이 갚을 돈 £%d가 모자랍니다", t.name(seat), s.Debt)
		}
	}
	t.settle()
}

// settle goes on with the round once nobody owes money they can still raise.
func (t *table) settle() {
	for _, seat := range t.Order[:t.N] {
		s := &t.Seats[seat]
		if s.Debt == 0 {
			continue
		}
		for _, b := range t.Slots {
			if b.Seat == seat {
				t.Phase = phaseDebt
				return
			}
		}
		lost := min(s.Debt, s.VP)
		s.VP -= lost
		s.Debt = 0
		t.say("debt", seat, true, "%s님은 팔 건물도 없어 %d점을 잃었습니다", t.name(seat), lost)
	}
	if t.handsEmpty() {
		t.endEra()
		return
	}
	t.Round++
	t.Pos = 0
	t.startTurn()
}

// raze sells a building for half its price to pay a debt.
func (t *table) raze(slot int8) error {
	seat := t.cur()
	if slot < 0 || slot >= numSlots || t.Slots[slot].Seat != seat {
		return errors.New("정리할 내 건물을 고르세요")
	}
	b := t.Slots[slot]
	got := int16(b.spec().Money / 2)
	t.Slots[slot] = built{Seat: -1}
	s := &t.Seats[seat]
	t.say("debt", seat, true, "%s님이 %s %s 정리해 £%d를 마련했습니다", t.name(seat), nodes[slotDefs[slot].Node].Name, kindObj[b.Kind], got)
	paid := min(got, s.Debt)
	s.Debt -= paid
	s.Money += got - paid
	t.settle()
	return nil
}

// endEra counts roads, then finished buildings.
func (t *table) endEra() {
	era := 0
	if t.Rail {
		era = 1
	}
	sc := &t.Scores[era]
	for i, o := range t.Links {
		if o >= 0 {
			sc[o].Roads += int16(t.roadValue(i))
		}
	}
	for _, b := range t.Slots {
		if b.Seat >= 0 && b.Flipped {
			sc[b.Seat].Works += int16(b.spec().VP)
		}
	}
	over := t.Rail || t.Short
	if t.Short {
		// The one-era game also pays for money, income and better buildings.
		for i := range t.Seats[:t.N] {
			s := &t.Seats[i]
			sc[i].Bonus = min(15, s.Money/4) + int16(incomeLevel(int(s.Income)))
		}
		for _, b := range t.Slots {
			if b.Seat >= 0 && b.Flipped && b.spec().Level >= 2 {
				sc[b.Seat].Bonus += int16(b.spec().VP)
			}
		}
	}
	name := "운하 시대"
	if t.Rail {
		name = "철도 시대"
	}
	for _, seat := range t.Order[:t.N] {
		s, e := &t.Seats[seat], sc[seat]
		s.VP = max(0, s.VP+e.Roads+e.Works+e.Bonus)
		t.say("era", seat, true, "%s 결산: %s님 길 %d점, 건물 %d점", name, t.name(seat), e.Roads, e.Works)
	}
	if over {
		t.Phase = phaseOver
		return
	}
	t.Phase = phaseBreak
}

// startRail turns a table that has just scored the boat era over to the rail
// era and deals new hands.
func (t *table) startRail(rng *mrand.Rand) {
	for i := range t.Links {
		t.Links[i] = -1
	}
	for i, b := range t.Slots {
		if b.Seat >= 0 && b.spec().Level == 1 {
			t.Slots[i] = built{Seat: -1}
		}
	}
	for i := range t.Buyers[:t.NBuyers] {
		t.Buyers[i].Jar = t.Buyers[i].Set != 0
	}
	for i := range t.Seats[:t.N] {
		t.Seats[i].Roads = numRoads
	}
	t.Rail = true
	t.Round = 1
	t.Pos = 0
	t.startTurn()
	t.say("era", -1, true, "철도 시대가 열렸습니다. 운하와 1단계 건물이 지도에서 사라졌습니다")

	// The discards become the new deck.
	var cards []int8
	for c, n := range t.Pile {
		for ; n > 0; n-- {
			cards = append(cards, int8(c))
		}
	}
	t.Pile = [numCards]int8{}
	t.shuffle(rng, cards)
	for s := int8(0); s < t.N; s++ {
		for k := 0; k < handSize; k++ {
			t.draw(s)
		}
	}
}
