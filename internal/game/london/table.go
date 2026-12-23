package london

import (
	"errors"
	"fmt"
	"math/bits"

	"webboardgames/internal/game"
)

const (
	maxSeats  = 4
	handSize  = 8
	numRoads  = 14 // per player and era
	startCash = 17
	loanCash  = 30
	loanSteps = 3 // income levels
	boatCost  = 3
	railCost  = 5
	railTwo   = 15
	maxBuyers = 9
)

// Phases of a table.
const (
	phaseAct   = iota // choosing an action
	phaseSell         // selling: more goods, or done
	phaseEnd          // actions used up; can still be taken back
	phaseDebt         // someone must sell off buildings to pay the income they owe
	phaseBreak        // the boat era was just scored
	phaseOver
)

// built is what stands on a building space.
type built struct {
	Seat    int8 // -1: empty
	Kind    int8
	Idx     int8 // into mat[Kind]
	Cubes   int8 // coal, iron or jars left on it
	Flipped bool
}

func (b built) spec() *spec { return &mat[b.Kind][b.Idx] }

// buyer is a trader waiting in a port.
type buyer struct {
	Node int8
	Set  uint8 // goods they take, 0 for nobody
	Jar  bool
}

type seatState struct {
	Money  int16
	Income int16 // space on the income track
	VP     int16
	Spent  int16 // this round, for the turn order
	Debt   int16
	Roads  int8
	Next   [numKinds]int8 // first tile left in each pile
	Hand   [handSize]int8
	NHand  int8
}

// table is the whole position. It holds no pointers but the log, so a plain
// copy is a new position: every move is tried on a copy, and bots look ahead
// on theirs.
type table struct {
	N       int8
	Rail    bool
	Short   bool // the boat era only
	Phase   int8
	Round   int8 // from 1 in each era
	Pos     int8 // whose turn it is: Order[Pos]
	Actions int8 // left this turn
	Order   [maxSeats]int8
	Seats   [maxSeats]seatState
	Slots   [numSlots]built
	Links   [numLinks]int8 // owner, -1 for nobody
	Coal    int8           // cubes in the market
	Iron    int8
	Buyers  [maxBuyers]buyer
	NBuyers int8
	Deck    [64]int8 // top card last
	NDeck   int8
	Pile    [numCards]int8 // discarded this era, face down cards included
	Scores  [2][maxSeats]eraScore
	Gifts   [maxSeats]int16 // points from ports' jars
	Log     *sink
}

type eraScore struct {
	Roads, Works, Bonus int16
}

// sink collects what a move did, for the log. Nil in the copies bots play on.
type sink struct {
	names  [maxSeats]string
	ids    [maxSeats]string
	events []game.Event
}

func (t *table) say(kind string, seat int8, hl bool, format string, args ...any) {
	if t.Log == nil {
		return
	}
	ev := game.Event{Kind: kind, Text: fmt.Sprintf(format, args...), Highlight: hl}
	if seat >= 0 {
		ev.PlayerID = t.Log.ids[seat]
	}
	t.Log.events = append(t.Log.events, ev)
}

func (t *table) name(seat int8) string {
	if t.Log == nil {
		return ""
	}
	return t.Log.names[seat]
}

func (t *table) cur() int8 {
	if t.Phase == phaseDebt {
		for _, s := range t.Order[:t.N] {
			if t.Seats[s].Debt > 0 {
				return s
			}
		}
	}
	return t.Order[t.Pos]
}

func (t *table) jarsHere() int8 { // a new brewery's jars
	if t.Rail {
		return 2
	}
	return 1
}

func (t *table) rounds() int { return 12 - int(t.N) }

// ---------- roads and reach ----------

// spread returns how many roads away every place is from the start set, -1
// where no road (of anyone) leads.
func (t *table) spread(from uint32) (dist [numNodes]int8) {
	for i := range dist {
		dist[i] = -1
	}
	for m := from; m != 0; m &= m - 1 {
		dist[bits.TrailingZeros32(m)] = 0
	}
	seen := from
	for d := int8(1); ; d++ {
		next := uint32(0)
		for i, o := range t.Links {
			if o >= 0 && linkDefs[i].Nodes&seen != 0 {
				next |= linkDefs[i].Nodes
			}
		}
		next &^= seen
		if next == 0 {
			return dist
		}
		seen |= next
		for m := next; m != 0; m &= m - 1 {
			dist[bits.TrailingZeros32(m)] = d
		}
	}
}

// reach is every place the start set is joined to, itself included.
func (t *table) reach(from uint32) uint32 {
	var laid [numLinks]uint32
	n := 0
	for i, o := range t.Links {
		if o >= 0 {
			laid[n] = linkNodes[i]
			n++
		}
	}
	for grown := true; grown; {
		grown = false
		for i := 0; i < n; {
			if laid[i]&from == 0 {
				i++
				continue
			}
			from |= laid[i]
			grown = true
			n--
			laid[i] = laid[n]
		}
	}
	return from
}

// network is where a seat has a building or a road's end.
func (t *table) network(seat int8) uint32 {
	var m uint32
	for i, b := range t.Slots {
		if b.Seat == seat {
			m |= 1 << slotDefs[i].Node
		}
	}
	for i, o := range t.Links {
		if o == seat {
			m |= linkDefs[i].Nodes
		}
	}
	return m
}

// ---------- coal, iron and jars ----------

// Where a cube or a jar comes from: a building space, or one of these.
const (
	srcAuto   int8 = -2 // let the engine choose
	srcMarket int8 = -1
	srcBuyer  int8 = 100 // + index: the jar beside a buyer
)

var (
	errNoCoal    = errors.New("석탄이 닿지 않습니다. 길로 이어진 석탄장이나 거래소가 있어야 합니다")
	errPoor      = errors.New("돈이 모자랍니다")
	errNoJar     = errors.New("쓸 수 있는 맥주가 모자랍니다")
	errBadSource = errors.New("그곳의 자원은 지금 쓸 수 없습니다")
)

// better orders sources of equal standing: one's own first, since emptying a
// building is what makes it pay, then the one nearest to empty.
func (t *table) better(seat, a, b int8) bool {
	if b < 0 {
		return true
	}
	x, y := t.Slots[a], t.Slots[b]
	if (x.Seat == seat) != (y.Seat == seat) {
		return x.Seat == seat
	}
	if x.Cubes != y.Cubes {
		if x.Seat == seat {
			return x.Cubes < y.Cubes
		}
		return x.Cubes > y.Cubes // do not finish a rival's for them
	}
	return a < b
}

// coalChoices lists the mines the next cube may come from: the nearest ones
// with coal left. Empty means the market, if a port is in reach.
func (t *table) coalChoices(from uint32) (mines []int8, port bool) {
	dist := t.spread(from)
	best := int8(127)
	for i, b := range t.Slots {
		if b.Seat < 0 || b.Kind != Coal || b.Cubes == 0 {
			continue
		}
		d := dist[slotDefs[i].Node]
		if d < 0 || d > best {
			continue
		}
		if d < best {
			best, mines = d, mines[:0]
		}
		mines = append(mines, int8(i))
	}
	for n := firstPrt; n < numNodes; n++ {
		port = port || dist[n] >= 0
	}
	return mines, port
}

func (t *table) pay(seat int8, n int) error {
	s := &t.Seats[seat]
	if int(s.Money) < n {
		return errPoor
	}
	s.Money -= int16(n)
	s.Spent += int16(n)
	return nil
}

// use takes one cube or jar off a building and turns it over when empty.
func (t *table) use(slot int8) {
	b := &t.Slots[slot]
	b.Cubes--
	if b.Cubes == 0 {
		t.flip(slot)
	}
}

func (t *table) flip(slot int8) {
	b := &t.Slots[slot]
	b.Flipped = true
	sp := b.spec()
	t.raise(b.Seat, int(sp.Income))
	t.say("flip", b.Seat, true, "%s님의 %s %s 완성! 수입 +%d칸", t.name(b.Seat), nodes[slotDefs[slot].Node].Name, kindLabel[b.Kind], sp.Income)
}

func (t *table) raise(seat int8, spaces int) {
	s := &t.Seats[seat]
	s.Income = int16(min(incomeTop, int(s.Income)+spaces))
}

// takeCoal uses one coal at a place or road, from the wanted source.
func (t *table) takeCoal(seat int8, at uint32, want int8) error {
	mines, port := t.coalChoices(at)
	if len(mines) == 0 {
		if want >= 0 {
			return errBadSource
		}
		if !port {
			return errNoCoal
		}
		if err := t.pay(seat, buyPrice(coalSpaces, int(t.Coal))); err != nil {
			return err
		}
		t.Coal = max(0, t.Coal-1)
		return nil
	}
	pick := int8(-1)
	for _, m := range mines {
		if m == want {
			pick = m
			break
		}
		if want < 0 && t.better(seat, m, pick) {
			pick = m
		}
	}
	if pick < 0 {
		return errBadSource
	}
	t.use(pick)
	return nil
}

// takeIron uses one iron, from any works on the map or else the market.
func (t *table) takeIron(seat, want int8) error {
	pick, any := int8(-1), false
	for i, b := range t.Slots {
		if b.Seat < 0 || b.Kind != Iron || b.Cubes == 0 {
			continue
		}
		any = true
		if int8(i) == want || want < 0 && t.better(seat, int8(i), pick) {
			pick = int8(i)
		}
	}
	if any {
		if pick < 0 {
			return errBadSource
		}
		t.use(pick)
		return nil
	}
	if want >= 0 {
		return errBadSource
	}
	if err := t.pay(seat, buyPrice(ironSpaces, int(t.Iron))); err != nil {
		return err
	}
	t.Iron = max(0, t.Iron-1)
	return nil
}

// jarChoices lists where a jar used at the given places may come from: one's
// own breweries anywhere, others' only along the roads. A buyer (or -1) adds
// the jar beside them.
func (t *table) jarChoices(seat int8, at uint32, buyer int8) []int8 {
	var out []int8
	if buyer >= 0 && t.Buyers[buyer].Jar {
		out = append(out, srcBuyer+buyer)
	}
	near := t.reach(at)
	for i, b := range t.Slots {
		if b.Seat < 0 || b.Kind != Brewery || b.Cubes == 0 {
			continue
		}
		if b.Seat == seat || near&(1<<slotDefs[i].Node) != 0 {
			out = append(out, int8(i))
		}
	}
	return out
}

// takeJar uses one jar and returns the buyer it came from, or -1.
func (t *table) takeJar(seat int8, at uint32, buyer, want int8) (int8, error) {
	pick := int8(-1)
	for _, c := range t.jarChoices(seat, at, buyer) {
		if c == want {
			pick = c
			break
		}
		if want >= 0 {
			continue
		}
		if c >= srcBuyer { // a port's jar comes with a gift
			pick = c
			break
		}
		if t.better(seat, c, pick) {
			pick = c
		}
	}
	switch {
	case pick < 0 && want >= 0:
		return -1, errBadSource
	case pick < 0:
		return -1, errNoJar
	case pick >= srcBuyer:
		t.Buyers[pick-srcBuyer].Jar = false
		return pick - srcBuyer, nil
	}
	t.use(pick)
	return -1, nil
}

// stock moves a new mine's or works' cubes to the market, dearest space
// first, and returns what they earned.
func (t *table) stock(slot int8) int {
	b := &t.Slots[slot]
	spaces, market := coalSpaces, &t.Coal
	if b.Kind == Iron {
		spaces, market = ironSpaces, &t.Iron
	}
	earned := 0
	for b.Cubes > 0 {
		p := sellPrice(spaces, int(*market))
		if p == 0 {
			break
		}
		earned += p
		*market++
		b.Cubes--
	}
	t.Seats[b.Seat].Money += int16(earned)
	return earned
}

// ---------- points ----------

// roadValue is what a road is worth right now to its owner.
func (t *table) roadValue(link int) int {
	v := 0
	for _, n := range linkDefs[link].Ends {
		if n >= firstPrt {
			v += portIcons
			continue
		}
		for _, s := range slotsOf[n] {
			if b := t.Slots[s]; b.Seat >= 0 && b.Flipped {
				v += int(b.spec().Link)
			}
		}
	}
	return v
}

// worthNow is what a seat would score if the era ended here.
func (t *table) worthNow(seat int8) (roads, works int) {
	for i, o := range t.Links {
		if o == seat {
			roads += t.roadValue(i)
		}
	}
	for _, b := range t.Slots {
		if b.Seat == seat && b.Flipped {
			works += int(b.spec().VP)
		}
	}
	return roads, works
}

// shortBonus is what the one-era game adds for money, income and buildings of
// level 2 and up.
func (t *table) shortBonus(seat int8) int16 {
	s := &t.Seats[seat]
	v := min(15, s.Money/4) + int16(incomeLevel(int(s.Income)))
	for _, b := range t.Slots {
		if b.Seat == seat && b.Flipped && b.spec().Level >= 2 {
			v += int16(b.spec().VP)
		}
	}
	return v
}

func (t *table) hand(seat int8) []int8 { return t.Seats[seat].Hand[:t.Seats[seat].NHand] }

// drop takes a card out of a hand; wild cards go back to their supply.
func (t *table) drop(seat, card int8) bool {
	s := &t.Seats[seat]
	for i := int8(0); i < s.NHand; i++ {
		if s.Hand[i] == card {
			copy(s.Hand[i:], s.Hand[i+1:s.NHand])
			s.NHand--
			if !isWild(card) {
				t.Pile[card]++
			}
			return true
		}
	}
	return false
}

func (t *table) gain(seat, card int8) {
	s := &t.Seats[seat]
	s.Hand[s.NHand] = card
	s.NHand++
}
