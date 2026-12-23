package london

import (
	"errors"
	"fmt"
	"strings"
)

// Move types.
const (
	mvBuild = iota
	mvRoad
	mvDevelop
	mvSell
	mvSold // stop selling
	mvLoan
	mvScout
	mvPass
	mvEnd
	mvRaze // sell off a building to pay a debt
)

// move is one step a player can take. Sources left at srcAuto are chosen by
// the engine. Build with newMove so that unused fields are out of range.
type move struct {
	Type   int8
	Card   int8
	Kind   int8 // build: what; sell: the gift tile to develop away
	Slot   int8 // build, sell, raze
	Buyer  int8 // sell
	Links  [2]int8
	Dev    [2]int8 // kinds to develop
	Extra  [2]int8 // scout: the other two cards
	CoalAt [2]int8
	IronAt [2]int8
	JarAt  [2]int8
}

func newMove(typ int8) move {
	none := [2]int8{-1, -1}
	auto := [2]int8{srcAuto, srcAuto}
	return move{Type: typ, Card: -1, Kind: -1, Slot: -1, Buyer: -1, Links: none, Dev: none, Extra: none,
		CoalAt: auto, IronAt: auto, JarAt: auto}
}

var errPhase = errors.New("지금은 할 수 없는 행동입니다")

// do plays a move, or changes nothing and says why not.
func (t *table) do(m move) error {
	next := *t
	logged := 0
	if t.Log != nil {
		logged = len(t.Log.events)
	}
	if err := next.step(m); err != nil {
		if t.Log != nil {
			t.Log.events = t.Log.events[:logged]
		}
		return err
	}
	*t = next
	return nil
}

func (t *table) step(m move) error {
	switch m.Type {
	case mvEnd:
		if t.Phase != phaseEnd {
			return errPhase
		}
		t.endTurn()
		return nil
	case mvRaze:
		if t.Phase != phaseDebt {
			return errPhase
		}
		return t.raze(m.Slot)
	case mvSell:
		return t.sell(m)
	case mvSold:
		if t.Phase != phaseSell {
			return errPhase
		}
		t.acted()
		return nil
	}
	if t.Phase != phaseAct {
		return errPhase
	}
	seat := t.cur()
	if !t.drop(seat, m.Card) {
		return errors.New("손에 없는 카드입니다")
	}
	var err error
	switch m.Type {
	case mvBuild:
		err = t.build(seat, m)
	case mvRoad:
		err = t.lay(seat, m)
	case mvDevelop:
		err = t.develop(seat, m)
	case mvLoan:
		err = t.loan(seat)
	case mvScout:
		err = t.scout(seat, m)
	case mvPass:
		t.say("pass", seat, false, "%s님이 쉬었습니다", t.name(seat))
	default:
		err = errPhase
	}
	if err != nil {
		return err
	}
	t.acted()
	return nil
}

// acted closes an action.
func (t *table) acted() {
	t.Actions--
	t.Phase = phaseAct
	if t.Actions <= 0 || t.Seats[t.cur()].NHand == 0 {
		t.Phase = phaseEnd
	}
}

// ---------- building ----------

// site says whether a seat may put its next tile of a kind on a space,
// leaving cards and costs aside.
func (t *table) site(seat, kind, slot int8) error {
	idx := t.Seats[seat].Next[kind]
	if int(idx) >= len(mat[kind]) {
		return fmt.Errorf("%s 타일이 남아 있지 않습니다", kindLabel[kind])
	}
	sp := &mat[kind][idx]
	if sp.Boat && t.Rail {
		return errors.New("1단계 건물은 철도 시대에 지을 수 없습니다. 개량으로 치우세요")
	}
	if sp.Rail && !t.Rail {
		return errors.New("철도 시대에만 지을 수 있는 건물입니다")
	}
	def := slotDefs[slot]
	if !def.takes(kind) {
		return fmt.Errorf("이 자리에는 %s 지을 수 없습니다", kindObj[kind])
	}
	old := t.Slots[slot]
	if old.Seat < 0 && !def.single() {
		for _, s := range slotsOf[def.Node] {
			if t.Slots[s].Seat < 0 && slotDefs[s].Set == 1<<kind {
				return errors.New("전용 자리가 비어 있으면 그곳부터 지어야 합니다")
			}
		}
	}
	if old.Seat >= 0 {
		if old.Kind != kind || old.spec().Level >= sp.Level {
			return errors.New("같은 종류의 더 높은 단계로만 바꿔 지을 수 있습니다")
		}
		if old.Seat != seat {
			if kind != Coal && kind != Iron {
				return errors.New("다른 사람의 건물은 석탄장과 제철소만 바꿔 지을 수 있습니다")
			}
			if !t.exhausted(kind) {
				return errors.New("지도와 시장에 그 자원이 하나도 없을 때만 남의 건물을 바꿔 지을 수 있습니다")
			}
		}
	}
	if !t.Rail && old.Seat != seat {
		for _, s := range slotsOf[def.Node] {
			if t.Slots[s].Seat == seat {
				return errors.New("운하 시대에는 한 동네에 내 건물을 하나만 둘 수 있습니다")
			}
		}
	}
	return nil
}

// exhausted: no cube of coal or iron on the map or in the market.
func (t *table) exhausted(kind int8) bool {
	if kind == Coal && t.Coal > 0 || kind == Iron && t.Iron > 0 {
		return false
	}
	for _, b := range t.Slots {
		if b.Seat >= 0 && b.Kind == kind && b.Cubes > 0 {
			return false
		}
	}
	return true
}

// opens says whether a card lets the seat build a kind at a place. net is the
// seat's network, 0 for someone with nothing on the map, who may build
// anywhere.
func opens(card, kind, node int8, net uint32) bool {
	if card < numTowns {
		return card == node
	}
	if card == cardAnyTown {
		return node < numTowns
	}
	return cardKinds(card)&(1<<kind) != 0 && (net == 0 || net&(1<<node) != 0)
}

func (t *table) build(seat int8, m move) error {
	if m.Kind < 0 || m.Kind >= numKinds || m.Slot < 0 || m.Slot >= numSlots {
		return errors.New("지을 건물과 자리를 고르세요")
	}
	if err := t.site(seat, m.Kind, m.Slot); err != nil {
		return err
	}
	node := slotDefs[m.Slot].Node
	if !opens(m.Card, m.Kind, node, t.network(seat)) {
		return errors.New("이 카드로는 그 자리에 지을 수 없습니다")
	}
	s := &t.Seats[seat]
	sp := &mat[m.Kind][s.Next[m.Kind]]
	before := s.Spent
	if err := t.pay(seat, int(sp.Money)); err != nil {
		return err
	}
	for i := int8(0); i < sp.Coal; i++ {
		if err := t.takeCoal(seat, 1<<node, m.CoalAt[i]); err != nil {
			return err
		}
	}
	for i := int8(0); i < sp.Iron; i++ {
		if err := t.takeIron(seat, m.IronAt[i]); err != nil {
			return err
		}
	}
	over := t.Slots[m.Slot].Seat
	b := built{Seat: seat, Kind: m.Kind, Idx: s.Next[m.Kind], Cubes: sp.Cubes}
	if m.Kind == Brewery {
		b.Cubes = t.jarsHere()
	}
	t.Slots[m.Slot] = b
	s.Next[m.Kind]++
	how := "지었습니다"
	if over >= 0 {
		how = "바꿔 지었습니다"
		if over != seat {
			how = fmt.Sprintf("%s님의 건물 자리에 지었습니다", t.name(over))
		}
	}
	t.say("build", seat, false, "%s님이 %s에 %d단계 %s %s (£%d)", t.name(seat), nodes[node].Name, sp.Level, kindObj[m.Kind], how, s.Spent-before)
	if m.Kind == Iron || m.Kind == Coal && t.reach(1<<node)&portNodes != 0 {
		if won := t.stock(m.Slot); won > 0 {
			t.say("market", seat, false, "%s님이 시장에 %s을 팔아 £%d를 벌었습니다", t.name(seat), cubeLabel(m.Kind), won)
		}
		if t.Slots[m.Slot].Cubes == 0 {
			t.flip(m.Slot)
		}
	}
	return nil
}

func cubeLabel(kind int8) string {
	if kind == Coal {
		return "석탄"
	}
	return "철"
}

// ---------- roads ----------

// roadOK says whether a seat may lay a road somewhere, costs aside.
func (t *table) roadOK(seat, link int8, net uint32) error {
	if link < 0 || link >= numLinks {
		return errors.New("길을 놓을 곳을 고르세요")
	}
	switch {
	case t.Links[link] >= 0:
		return errors.New("이미 길이 있습니다")
	case !linkDefs[link].allowed(t.Rail):
		return errors.New("이 시대에는 놓을 수 없는 길입니다")
	case net != 0 && linkDefs[link].Nodes&net == 0:
		return errors.New("내 건물이나 길에 이어지는 곳에만 놓을 수 있습니다")
	case t.Seats[seat].Roads == 0:
		return errors.New("길 말을 모두 썼습니다")
	}
	return nil
}

func (t *table) lay(seat int8, m move) error {
	s := &t.Seats[seat]
	before := s.Spent
	two := m.Links[1] >= 0
	cost := boatCost
	switch {
	case two && !t.Rail:
		return errors.New("운하는 한 번에 하나만 낼 수 있습니다")
	case two:
		cost = railTwo
	case t.Rail:
		cost = railCost
	}
	if err := t.pay(seat, cost); err != nil {
		return err
	}
	var where []string
	for i, link := range m.Links {
		if i == 1 && !two {
			break
		}
		if err := t.roadOK(seat, link, t.network(seat)); err != nil {
			return err
		}
		t.Links[link] = seat
		s.Roads--
		if t.Rail {
			if err := t.takeCoal(seat, linkDefs[link].Nodes, m.CoalAt[i]); err != nil {
				return err
			}
		}
		where = append(where, linkLabel(link))
	}
	if two { // the jar only has to reach the second road
		if _, err := t.takeJar(seat, linkDefs[m.Links[1]].Nodes, -1, m.JarAt[0]); err != nil {
			return err
		}
	}
	what := "운하를 냈습니다"
	if t.Rail {
		what = "철도를 놓았습니다"
	}
	t.say("road", seat, false, "%s님이 %s %s (£%d)", t.name(seat), strings.Join(where, ", "), what, s.Spent-before)
	return nil
}

func linkLabel(link int8) string {
	d := linkDefs[link]
	return nodes[d.Ends[0]].Name + "-" + nodes[d.Ends[1]].Name
}

// ---------- developing ----------

func (t *table) shed(seat, kind int8) error {
	if kind < 0 || kind >= numKinds {
		return errors.New("개량할 건물을 고르세요")
	}
	s := &t.Seats[seat]
	idx := s.Next[kind]
	if int(idx) >= len(mat[kind]) {
		return fmt.Errorf("%s 타일이 남아 있지 않습니다", kindLabel[kind])
	}
	if mat[kind][idx].Fixed {
		return fmt.Errorf("%d단계 가마는 개량으로 치울 수 없습니다", mat[kind][idx].Level)
	}
	s.Next[kind]++
	return nil
}

func (t *table) develop(seat int8, m move) error {
	s := &t.Seats[seat]
	before := s.Spent
	var what []string
	for i, kind := range m.Dev {
		if i == 1 && kind < 0 {
			break
		}
		if err := t.shed(seat, kind); err != nil {
			return err
		}
		if err := t.takeIron(seat, m.IronAt[i]); err != nil {
			return err
		}
		what = append(what, fmt.Sprintf("%d단계 %s", mat[kind][s.Next[kind]-1].Level, kindLabel[kind]))
	}
	t.say("develop", seat, false, "%s님이 개량으로 %s 타일을 치웠습니다 (£%d)", t.name(seat), strings.Join(what, ", "), s.Spent-before)
	return nil
}

// ---------- selling ----------

// canSell says whether goods can go to a buyer, jars aside.
func (t *table) canSell(seat, slot, buyer int8) error {
	if slot < 0 || slot >= numSlots || buyer < 0 || buyer >= t.NBuyers {
		return errors.New("팔 건물과 상인을 고르세요")
	}
	b, to := t.Slots[slot], t.Buyers[buyer]
	if b.Seat != seat || b.Flipped || !isGoods(b.Kind) {
		return errors.New("아직 팔지 않은 내 방직소, 공장, 가마만 팔 수 있습니다")
	}
	if to.Set&(1<<b.Kind) == 0 {
		return errors.New("그 상인은 이 물건을 사지 않습니다")
	}
	if t.reach(1<<slotDefs[slot].Node)&(1<<to.Node) == 0 {
		return errors.New("그 거래소까지 길이 이어져 있지 않습니다")
	}
	return nil
}

func (t *table) sell(m move) error {
	seat := t.cur()
	switch t.Phase {
	case phaseAct:
		if !t.drop(seat, m.Card) {
			return errors.New("손에 없는 카드입니다")
		}
	case phaseSell:
	default:
		return errPhase
	}
	if err := t.canSell(seat, m.Slot, m.Buyer); err != nil {
		return err
	}
	b := t.Slots[m.Slot]
	node := slotDefs[m.Slot].Node
	gift := false
	for i := int8(0); i < b.spec().Beer; i++ {
		from, err := t.takeJar(seat, 1<<node, m.Buyer, m.JarAt[i])
		if err != nil {
			return err
		}
		gift = gift || from >= 0
	}
	port := t.Buyers[m.Buyer].Node
	t.say("sell", seat, false, "%s님이 %s %s의 물건을 %s에 팔았습니다", t.name(seat), nodes[node].Name, kindLabel[b.Kind], nodes[port].Name)
	t.flip(m.Slot)
	if gift {
		if err := t.give(seat, port, m.Kind); err != nil {
			return err
		}
	}
	t.Phase = phaseSell
	if !t.anySale(seat) {
		t.acted()
	}
	return nil
}

// give pays out a port's gift; kind is the tile to develop away in Camden.
func (t *table) give(seat, port, kind int8) error {
	d := portOf(port)
	s := &t.Seats[seat]
	what := ""
	switch d.Gift {
	case giftVP:
		s.VP += int16(d.N)
		t.Gifts[seat] += int16(d.N)
		what = fmt.Sprintf("%d점", d.N)
	case giftIncome:
		t.raise(seat, d.N)
		what = fmt.Sprintf("수입 +%d칸", d.N)
	case giftMoney:
		s.Money += int16(d.N)
		what = fmt.Sprintf("£%d", d.N)
	case giftDevelop:
		if kind < 0 {
			if kind = t.giftKind(seat); kind < 0 {
				return nil // nothing left to develop
			}
		}
		if err := t.shed(seat, kind); err != nil {
			return err
		}
		what = fmt.Sprintf("%d단계 %s 개량", mat[kind][s.Next[kind]-1].Level, kindLabel[kind])
	}
	t.say("gift", seat, false, "%s님이 %s에서 덤을 받았습니다: %s", t.name(seat), nodes[port].Name, what)
	return nil
}

// giftKind is the tile given up when the player did not say: the cheapest
// goods that still hold them back, then anything.
func (t *table) giftKind(seat int8) int8 {
	best, bestV := int8(-1), 1<<30
	for k := int8(0); k < numKinds; k++ {
		i := t.Seats[seat].Next[k]
		if int(i) >= len(mat[k]) || mat[k][i].Fixed {
			continue
		}
		v := int(mat[k][i].Level)*20 + int(mat[k][i].VP)
		if !isGoods(k) {
			v += 15
		}
		if v < bestV {
			best, bestV = k, v
		}
	}
	return best
}

// anySale: the seat could sell something right now.
func (t *table) anySale(seat int8) bool {
	for s := int8(0); s < numSlots; s++ {
		b := t.Slots[s]
		if b.Seat != seat || b.Flipped || !isGoods(b.Kind) {
			continue
		}
		for i := int8(0); i < t.NBuyers; i++ {
			if t.canSell(seat, s, i) == nil && len(t.jars(seat, s, i)) >= int(b.spec().Beer) {
				return true
			}
		}
	}
	return false
}

// jars lists every single jar that could serve a sale, a source once per jar.
func (t *table) jars(seat, slot, buyer int8) []int8 {
	var out []int8
	for _, c := range t.jarChoices(seat, 1<<slotDefs[slot].Node, buyer) {
		n := int8(1)
		if c < srcBuyer {
			n = t.Slots[c].Cubes
		}
		for ; n > 0; n-- {
			out = append(out, c)
		}
	}
	return out
}

// ---------- loans and cards ----------

func (t *table) loan(seat int8) error {
	s := &t.Seats[seat]
	level := incomeLevel(int(s.Income)) - loanSteps
	if level < -10 {
		return errors.New("수입이 -10보다 낮아지는 빚은 낼 수 없습니다")
	}
	s.Income = int16(topSpace(level))
	s.Money += loanCash
	t.say("loan", seat, false, "%s님이 빚 £%d를 냈습니다. 수입 %+d", t.name(seat), loanCash, level)
	return nil
}

func (t *table) scout(seat int8, m move) error {
	if isWild(m.Card) {
		return errors.New("만능 카드가 있으면 수소문할 수 없습니다")
	}
	for _, c := range t.hand(seat) {
		if isWild(c) {
			return errors.New("만능 카드가 있으면 수소문할 수 없습니다")
		}
	}
	for _, c := range m.Extra {
		if !t.drop(seat, c) {
			return errors.New("버릴 카드 3장을 고르세요")
		}
	}
	t.gain(seat, cardAnyTown)
	t.gain(seat, cardAnyKind)
	t.say("scout", seat, false, "%s님이 수소문해 만능 카드 2장을 얻었습니다", t.name(seat))
	return nil
}
