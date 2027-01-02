package yacht

import (
	"encoding/json"
	"errors"
	"fmt"
	mrand "math/rand"
	"slices"
	"strings"
	"time"

	"webboardgames/internal/game"
)

// 아수라장: everyone draws a silver, a gold and a prism card before their 1st,
// 5th and 9th turn. The cards are in augments.go.

const (
	mayhemID   = "yacht-mayhem" // counted as a game of its own
	offerSize  = 3
	pickTime   = 15 * time.Second // from the start of the player's own turn
	openerTime = 15 * time.Second // more for whoever starts the match: nobody played before them
	easyTarget = 55
	extraRolls = 6
)

// Options are the room's settings for Yacht Dice.
type Options struct {
	Mayhem bool `json:"mayhem"`
}

// NormalizeOptions parses room options.
func NormalizeOptions(raw json.RawMessage) (json.RawMessage, error) {
	var o Options
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &o); err != nil {
			return nil, errors.New("잘못된 설정입니다")
		}
	}
	return json.Marshal(o)
}

// owned is a card a player has.
type owned struct {
	swapped bool // came out of a 전환 card
	def     *Augment
	uses    int // presses left
	gone    bool
}

func (o owned) active() bool { return !o.gone }

type offer struct {
	tier     int
	cards    []*Augment
	rerolled []bool
}

// seat is what one player brings into the next turn.
type seat struct {
	augs    []owned
	seen    map[string]bool // never offered again in this match
	took    map[string]bool // chosen, or what a swap turned into
	offer   *offer
	bonus   int // rolls more in the next turn (액땜, 기세)
	carry   int // rolls brought along (이월)
	keep    int // the die brought along (킵), 0: none
	last    int // the score of the turn before, for 딴돈의 절반
	streak  int
	golden  Category // 황금 칸
	choose  bool     // 황금 칸 has no box yet
	noHeavy bool     // 묵직한 주사위 is switched off
	yacht   bool     // the Yacht box holds a yacht
	flat    int      // points beside the sheet
}

func (s *seat) copy() seat {
	c := *s
	c.augs = slices.Clone(s.augs)
	return c
}

// has returns the card while it does something.
func (s *seat) has(id string) *owned {
	for i := range s.augs {
		if s.augs[i].def.ID == id && s.augs[i].active() {
			return &s.augs[i]
		}
	}
	return nil
}

func (s *seat) waiting() bool { return s.offer != nil || s.choose }

// swap is the last time someone took a card, for the screen.
type pickNews struct {
	Seq      int      `json:"seq"`
	PlayerID string   `json:"playerId"`
	Picked   string   `json:"picked"`
	Got      []string `json:"got"`
}

type mayhem struct {
	seats []*seat
	rng   *mrand.Rand
	now   func() time.Time

	// The running turn.
	rolls     int // so far
	rollsMax  int
	altered   bool // a die was turned by hand: no more rolls
	joked     bool // 조커 is used up for this turn
	allIn     bool
	double    bool
	keepIdx   int // die marked for 킵, -1: none
	six       bool
	sixth     int
	sixthHeld bool
	start     *seat // as it was when the turn began, for 되감기
	pickBy    time.Time

	extra bool   // the turns of 연장전 after the last round
	done  []bool // extra turn played

	news pickNews
}

func newMayhem(g *Game) (*mayhem, error) {
	m := &mayhem{rng: mrand.New(mrand.NewSource(game.NewSeed())), now: time.Now, keepIdx: -1, done: make([]bool, len(g.players))}
	for _, p := range g.players {
		if p.IsBot {
			return nil, errors.New("아수라장은 사람끼리만 할 수 있습니다. 봇을 빼 주세요")
		}
		m.seats = append(m.seats, &seat{seen: map[string]bool{}, took: map[string]bool{}})
	}
	return m, nil
}

// begin deals the first cards; g.mayhem must be set.
func (m *mayhem) begin(g *Game) {
	for i := range g.players {
		m.deal(g, i, TierSilver)
	}
	m.startTurn(g)
	m.pickBy = m.pickBy.Add(openerTime)
}

// ==================== CARDS ====================

// draw takes n random cards a player can use and has not seen yet.
func (m *mayhem) draw(g *Game, i, n int, fits func(*Augment) bool) []*Augment {
	s := m.seats[i]
	var pool []*Augment
	for k := range Augments {
		a := &Augments[k]
		if !s.seen[a.ID] && fits(a) && (a.Fits == nil || a.Fits(g, g.players[i])) {
			pool = append(pool, a)
		}
	}
	m.rng.Shuffle(len(pool), func(a, b int) { pool[a], pool[b] = pool[b], pool[a] })
	pool = pool[:min(n, len(pool))]
	for _, a := range pool {
		s.seen[a.ID] = true
	}
	return pool
}

func ofTier(tier int) func(*Augment) bool {
	return func(a *Augment) bool { return a.Tier == tier }
}

func (m *mayhem) deal(g *Game, i, tier int) {
	cards := m.draw(g, i, offerSize, ofTier(tier))
	if len(cards) == 0 {
		return
	}
	m.seats[i].offer = &offer{tier: tier, cards: cards, rerolled: make([]bool, len(cards))}
}

func (m *mayhem) reroll(g *Game, i, slot int) error {
	o := m.seats[i].offer
	if o == nil || slot < 0 || slot >= len(o.cards) {
		return errors.New("바꿀 증강이 없습니다")
	}
	if o.rerolled[slot] {
		return errors.New("이 카드는 이미 한 번 바꿨습니다")
	}
	next := m.draw(g, i, 1, ofTier(o.tier))
	if len(next) == 0 {
		return errors.New("더 나올 증강이 없습니다")
	}
	o.cards[slot], o.rerolled[slot] = next[0], true
	return nil
}

// pick takes a card of the offer. What it does begins at once.
func (m *mayhem) pick(g *Game, i, slot int) ([]game.Event, error) {
	s := m.seats[i]
	if s.offer == nil || slot < 0 || slot >= len(s.offer.cards) {
		return nil, errors.New("고를 증강이 없습니다")
	}
	card := s.offer.cards[slot]
	s.offer = nil
	p := g.players[i]
	names := []string{card.Name}
	s.took[card.ID] = true
	var got []*Augment
	for queue := []*Augment{card}; len(queue) > 0; {
		a := queue[0]
		queue = queue[1:]
		var next []*Augment
		switch a.ID {
		case augToGold:
			next = m.draw(g, i, 1, ofTier(TierGold))
		case augToPrism:
			next = m.draw(g, i, 1, ofTier(TierPrism))
		case augToChaos:
			next = m.draw(g, i, 2, func(a *Augment) bool { return !isSwap(a.ID) })
		default:
			got = append(got, a)
			continue
		}
		for _, n := range next {
			names = append(names, n.Name)
			s.took[n.ID] = true
		}
		queue = append(queue, next...)
	}
	m.news = pickNews{Seq: m.news.Seq + 1, PlayerID: p.ID, Picked: card.ID}
	text := fmt.Sprintf("🃏 %s님의 증강: %s", p.Name, names[0])
	if len(names) > 1 {
		text += " → " + strings.Join(names[1:], ", ")
	}
	events := []game.Event{{Kind: "augment", PlayerID: p.ID, Text: text}}
	for _, a := range got {
		m.news.Got = append(m.news.Got, a.ID)
		events = append(events, m.gain(g, i, a)...)
		s.augs[len(s.augs)-1].swapped = a != card
	}
	if g.turnIdx == i && !g.finished && !s.waiting() {
		m.startRolls(g)
	}
	return events, nil
}

// gain gives a player a card and does what happens at once.
func (m *mayhem) gain(g *Game, i int, a *Augment) []game.Event {
	s, p := m.seats[i], g.players[i]
	s.augs = append(s.augs, owned{def: a, uses: a.Uses})
	points := 0
	switch a.ID {
	case augAllowance:
		points = 12
	case augLoan:
		points = 60
	case augCoin:
		if points = 90; m.rng.Intn(2) == 0 {
			points = -20
		}
	case augEncore:
		points = bestBox(p)
	case augGolden:
		s.choose = true
	}
	events := g.pay(i, a, points)
	return append(events, g.countUp(i)...)
}

// pay adds points beside the sheet.
func (g *Game) pay(i int, a *Augment, points int) []game.Event {
	if points == 0 {
		return nil
	}
	p := g.players[i]
	g.mayhem.seats[i].flat += points
	p.Total += points
	p.AugmentPoints += points
	return []game.Event{{Kind: "augment", PlayerID: p.ID, Text: fmt.Sprintf("%s님 %s %+d", p.Name, a.Name, points), Highlight: true}}
}

// chooseBox sets the box of 황금 칸.
func (m *mayhem) chooseBox(g *Game, i int, cat Category) ([]game.Event, error) {
	s, p := m.seats[i], g.players[i]
	if !s.choose {
		return nil, errors.New("지금은 칸을 고를 수 없습니다")
	}
	if !slices.Contains(goldenBoxes, cat) || p.Scores[cat] != nil {
		return nil, errors.New("아래쪽 빈칸을 골라 주세요 (Yacht 칸 제외)")
	}
	s.golden, s.choose = cat, false
	meta, _ := categoryMeta(cat, g.ruleset)
	if g.turnIdx == i && !s.waiting() {
		m.startRolls(g)
	}
	return []game.Event{{Kind: "augment", PlayerID: p.ID, Text: fmt.Sprintf("%s님의 황금 칸: %s", p.Name, meta.Label)}}, nil
}

// settle picks at random for whoever let the time run out.
func (m *mayhem) settle(g *Game, i int) []game.Event {
	s := m.seats[i]
	var events []game.Event
	if s.offer != nil {
		events, _ = m.pick(g, i, m.rng.Intn(len(s.offer.cards)))
	}
	if s.choose {
		var open []Category
		for _, c := range goldenBoxes {
			if g.players[i].Scores[c] == nil {
				open = append(open, c)
			}
		}
		more, _ := m.chooseBox(g, i, open[m.rng.Intn(len(open))])
		events = append(events, more...)
	}
	return events
}

// Untimed implements game.Untimed: taking a card has its own clock, or none for
// someone alone, and the turn begins after it.
func (g *Game) Untimed() bool {
	return g.mayhem != nil && !g.finished && g.mayhem.seats[g.turnIdx].waiting()
}

// WakeAfter implements game.Waker: the player whose turn it is has a moment to
// take a card. Alone there is no hurry.
func (g *Game) WakeAfter() time.Duration {
	if g.mayhem == nil || g.finished || len(g.players) == 1 || !g.mayhem.seats[g.turnIdx].waiting() {
		return 0
	}
	return max(time.Millisecond, g.mayhem.pickBy.Sub(g.mayhem.now()))
}

// Wake implements game.Waker.
func (g *Game) Wake() (game.ActionResult, bool) {
	if g.mayhem == nil || g.finished || len(g.players) == 1 || !g.mayhem.seats[g.turnIdx].waiting() || g.mayhem.now().Before(g.mayhem.pickBy) {
		return game.ActionResult{}, false
	}
	return game.ActionResult{Events: g.mayhem.settle(g, g.turnIdx)}, true
}

// ==================== TURNS ====================

// leads: nobody has more points.
func (g *Game) leads(p *PlayerScore) bool {
	for _, o := range g.players {
		if o.Total > p.Total {
			return false
		}
	}
	return true
}

func (g *Game) upperTarget(p *PlayerScore) int {
	if g.mayhem != nil && g.mayhem.seats[g.playerIdx[p.ID]].has(augHomework) != nil {
		return easyTarget
	}
	return UpperBonusTarget
}

func (m *mayhem) startTurn(g *Game) {
	s := m.seats[g.turnIdx]
	m.rolls, m.rollsMax, m.start = 0, MaxRollsPerTurn, nil
	m.altered, m.joked, m.allIn, m.double, m.keepIdx = false, false, false, false, -1
	m.six, m.sixth, m.sixthHeld = s.has(augSixth) != nil, 0, false
	g.hasRolled, g.rollsLeft = false, MaxRollsPerTurn
	g.dice, g.held = [NumDice]int{}, [NumDice]bool{}
	if s.waiting() {
		m.pickBy = m.now().Add(pickTime)
		return
	}
	m.startRolls(g)
}

// startRolls works out how often the player may roll this turn.
func (m *mayhem) startRolls(g *Game) {
	s := m.seats[g.turnIdx]
	if o := s.has(augPrivate); o != nil && g.leads(g.players[g.turnIdx]) {
		o.gone = true
	}
	begin := s.copy()
	m.start = &begin
	n := MaxRollsPerTurn + s.bonus + s.carry
	s.bonus, s.carry = 0, 0
	if s.has(augPrivate) != nil {
		n++
	}
	if s.has(augRampage) != nil {
		n += 2
	}
	if s.has(augLoan) != nil {
		n--
	}
	if m.extra {
		n = extraRolls
	}
	m.six = s.has(augSixth) != nil
	m.rollsMax = max(1, n)
	g.rollsLeft = m.rollsMax
}

// allDice are the dice on the table.
func (g *Game) allDice() []int {
	d := slices.Clone(g.dice[:])
	if g.mayhem != nil && g.mayhem.six {
		d = append(d, g.mayhem.sixth)
	}
	return d
}

func (g *Game) allHeld() []bool {
	h := slices.Clone(g.held[:])
	if g.mayhem != nil && g.mayhem.six {
		h = append(h, g.mayhem.sixthHeld)
	}
	return h
}

func (g *Game) setDie(i, v int) {
	if i < NumDice {
		g.dice[i] = v
	} else {
		g.mayhem.sixth = v
	}
}

func (g *Game) setHeld(i int, on bool) {
	if i < NumDice {
		g.held[i] = on
	} else {
		g.mayhem.sixthHeld = on
	}
}

// most is how many dice show the same face.
func most(dice []int) int {
	var n [7]int
	best := 0
	for _, d := range dice {
		n[d]++
		if d > 0 {
			best = max(best, n[d])
		}
	}
	return best
}

func (m *mayhem) roll(g *Game) (game.ActionResult, error) {
	cur, s := g.players[g.turnIdx], m.seats[g.turnIdx]
	if g.rollsLeft <= 0 {
		return game.ActionResult{}, errors.New("더 이상 굴릴 수 없습니다. 점수 칸을 선택하세요")
	}
	first := !g.hasRolled
	held := g.allHeld()
	if !first && !slices.Contains(held, false) {
		return game.ActionResult{}, errors.New("모든 주사위가 고정되어 있습니다. 고정을 해제한 뒤 굴려주세요")
	}
	heavy := s.has(augHeavy) != nil && !s.noHeavy
	for i := range held {
		if first {
			g.setHeld(i, false)
			if i == 0 && s.keep > 0 {
				g.setDie(0, s.keep)
				g.setHeld(0, true)
				continue
			}
		} else if held[i] {
			continue
		}
		v := g.rollDieFn()
		if heavy && i >= len(held)-2 {
			v = 4 + (v-1)%3
		}
		g.setDie(i, v)
		g.faces[v-1]++
	}
	g.hasRolled = true
	g.rollsLeft--
	g.rollCount++
	m.rolls++
	if first {
		s.keep = 0
		if m.allIn {
			s.has(augAllIn).uses--
		}
	}

	ev := game.Event{Kind: "roll", PlayerID: cur.ID, Text: fmt.Sprintf("%s님이 주사위를 굴렸습니다 (남은 기회 %d회)", cur.Name, g.rollsLeft)}
	if most(g.allDice()) >= 5 {
		ev.Text, ev.Highlight = fmt.Sprintf("🎉 %s님이 YACHT 눈을 굴렸습니다!", cur.Name), true
	}
	events := []game.Event{ev}
	if o := s.has(augJackpot); first && o != nil && most(g.allDice()) >= 3 {
		events = append(events, g.pay(g.turnIdx, o.def, 40)...)
	}
	linger := 1
	if g.rollsLeft == 0 {
		linger = 2
	}
	return game.ActionResult{Events: events, Linger: linger}, nil
}

func (m *mayhem) hold(g *Game, set func(held []bool) bool) error {
	if !g.hasRolled {
		return errors.New("먼저 주사위를 굴려야 고정할 수 있습니다")
	}
	if g.rollsLeft <= 0 {
		return errors.New("굴리기 기회를 모두 사용했습니다. 점수 칸을 선택하세요")
	}
	held := g.allHeld()
	if !set(held) {
		return errors.New("유효하지 않은 주사위 위치입니다")
	}
	for i, on := range held {
		g.setHeld(i, on)
	}
	return nil
}

// use presses a card.
func (m *mayhem) use(g *Game, id string, index, value int) ([]game.Event, error) {
	i := g.turnIdx
	s, cur := m.seats[i], g.players[i]
	o := s.has(id)
	if o == nil {
		return nil, errors.New("지금은 쓸 수 없는 증강입니다")
	}
	said := func(what string) []game.Event {
		return []game.Event{{Kind: "augment", PlayerID: cur.ID, Text: fmt.Sprintf("%s님 %s: %s", cur.Name, o.def.Name, what)}}
	}
	turnDie := func(v int) error {
		dice := g.allDice()
		if !g.hasRolled {
			return errors.New("먼저 주사위를 굴려 주세요")
		}
		if index < 0 || index >= len(dice) || v < 1 || v > 6 || v == dice[index] {
			return errors.New("그 눈으로는 바꿀 수 없습니다")
		}
		dice[index] = v
		if most(dice) >= 5 {
			return errors.New("이 증강으로 요트를 만들 수는 없습니다")
		}
		g.setDie(index, v)
		m.altered = true
		g.rollsLeft = 0
		return nil
	}
	switch id {
	case augFinger:
		if o.uses <= 0 {
			return nil, errors.New("이미 다 썼습니다")
		}
		if value != 1 && value != -1 {
			return nil, errors.New("눈을 1만 바꿀 수 있습니다")
		}
		if index < 0 || index >= len(g.allDice()) {
			return nil, errors.New("유효하지 않은 주사위 위치입니다")
		}
		was := g.allDice()[index]
		if err := turnDie(was + value); err != nil {
			return nil, err
		}
		o.uses--
		return said(fmt.Sprintf("%d → %d", was, was+value)), nil
	case augJoker:
		if m.joked {
			return nil, errors.New("조커는 한 턴에 한 번입니다")
		}
		if err := turnDie(value); err != nil {
			return nil, err
		}
		m.joked = true
		return said(fmt.Sprintf("주사위 하나를 %d로", value)), nil
	case augWrist:
		if o.uses <= 0 {
			return nil, errors.New("이미 다 썼습니다")
		}
		if !g.hasRolled || g.rollsLeft > 0 {
			return nil, errors.New("다 굴린 뒤에 쓸 수 있습니다")
		}
		if m.altered {
			return nil, errors.New("눈을 바꾼 턴에는 더 굴릴 수 없습니다")
		}
		o.uses--
		g.rollsLeft++
		m.rollsMax++
		return said("굴리기 +1"), nil
	case augRewind:
		if o.uses <= 0 {
			return nil, errors.New("이미 다 썼습니다")
		}
		if !g.hasRolled {
			return nil, errors.New("굴린 뒤에 쓸 수 있습니다")
		}
		left := o.uses - 1
		cur.AugmentPoints += m.start.flat - s.flat
		cur.Total += m.start.flat - s.flat
		back := m.start.copy()
		back.noHeavy = s.noHeavy
		*s = back
		s.has(augRewind).uses = left
		m.startTurn(g)
		return []game.Event{{Kind: "augment", PlayerID: cur.ID, Text: fmt.Sprintf("⏪ %s님이 턴을 되감았습니다 (%d번 남음)", cur.Name, left)}}, nil
	case augHeavy:
		if g.hasRolled {
			return nil, errors.New("굴리기 전에만 바꿀 수 있습니다")
		}
		s.noHeavy = !s.noHeavy
		return nil, nil
	case augAllIn:
		if g.hasRolled {
			return nil, errors.New("굴리기 전에만 선언할 수 있습니다")
		}
		if o.uses <= 0 {
			return nil, errors.New("이미 다 썼습니다")
		}
		m.allIn = !m.allIn
		if m.allIn {
			return said("선언!"), nil
		}
		return nil, nil
	case augDouble:
		if o.uses <= 0 {
			return nil, errors.New("이미 썼습니다")
		}
		m.double = !m.double
		return nil, nil
	case augKeep:
		if !g.hasRolled || index < 0 || index >= len(g.allDice()) {
			return nil, errors.New("가져갈 주사위를 골라 주세요")
		}
		if m.keepIdx == index {
			index = -1
		}
		m.keepIdx = index
		return nil, nil
	}
	return nil, errors.New("누르는 증강이 아닙니다")
}

// ==================== POINTS ====================

// Part is what one card added to a box.
type Part struct {
	ID     string `json:"id"`
	Points int    `json:"points"`
}

// boxValue is what the dice are worth in a box.
type boxValue struct {
	Points int    `json:"points"` // the number that gets written
	Parts  []Part `json:"parts,omitempty"`
	Yacht  bool   `json:"yacht,omitempty"` // an extra yacht, paid beside the sheet
	zero   bool   // nothing to write, before 넘어져도 본전
	yacht  bool   // five of a kind in the Yacht box
	double bool   // 곱빼기 went into it
}

// boxValue finds the best five dice for a box. In the turn of 연장전 no box is
// filled, so what belongs to a box or the last round does not count.
func (g *Game) boxValue(i int, cat Category) boxValue {
	dice := g.allDice()
	if len(dice) == NumDice {
		return g.fiveValue(i, cat, g.dice)
	}
	var best boxValue
	for skip := range dice {
		var five [NumDice]int
		copy(five[:], slices.Delete(slices.Clone(dice), skip, skip+1))
		v := g.fiveValue(i, cat, five)
		if skip == 0 || v.worth() > best.worth() {
			best = v
		}
	}
	return best
}

func (v boxValue) worth() int {
	if v.Yacht {
		return v.Points + YachtBonusPoints
	}
	return v.Points
}

func (g *Game) fiveValue(i int, cat Category, dice [NumDice]int) boxValue {
	m := g.mayhem
	s, p := m.seats[i], g.players[i]
	face := slices.Index(upperCategories, cat) + 1 // 0 in the lower section
	var n [7]int
	sum, pairs := 0, 0
	for _, d := range dice {
		n[d]++
		sum += d
	}
	for f := 1; f <= 6; f++ {
		if n[f] >= 2 {
			pairs++
		}
	}
	same := most(dice[:])

	var out boxValue
	add := func(id string, points int) {
		if points != 0 && s.has(id) != nil {
			out.Points += points
			out.Parts = append(out.Parts, Part{id, points})
		}
	}

	// The hand itself, and what multiplies it.
	hand := ScoreCategoryWithRuleset(dice, cat, g.ruleset)
	out.yacht = cat == CatYacht && hand > 0
	out.Points = hand
	switch {
	case cat == CatFourOfAKind && hand == 0 && same == 3:
		add(augCheat, sum)
	case cat == CatFullHouse && hand == 0 && pairs == 2:
		add(augDuplex, sum)
	case cat == CatSmallStr && hand > 0:
		add(augShortcut, 15)
	case cat == CatLargeStr && hand > 0:
		add(augOneWay, 30)
	}
	hit := out.Points > 0
	if !m.extra {
		if cat == s.golden {
			add(augGolden, 2*out.Points)
		}
		if p.FilledCount == len(AllCategories)-1 {
			add(augFinale, 2*out.Points)
		}
		if m.double && slices.Contains(goldenBoxes, cat) {
			before := out.Points
			add(augDouble, before)
			out.double = out.Points > before
		}
	}
	multiplied := out.Points

	// What comes on top.
	if hit {
		switch cat {
		case CatChoice:
			add(augChoice, 13)
		case CatFourOfAKind:
			add(augCheat, 3)
			add(augQuads, 30)
		case CatFullHouse:
			add(augDuplex, 5)
			add(augHouse, 25)
		}
		if face > 0 && n[face] >= 3 {
			add(augHonor, 6)
		}
		if same == 4 {
			add(augAlmost, 4)
		}
		if odd := n[1] + n[3] + n[5]; odd == 0 || odd == NumDice {
			add(augPicky, 3)
		}
		if m.rolls == 1 && !m.altered {
			add(augMacho, 4)
		}
		add(augOnes, 2*n[1])
		add(augSixes, 5*n[6])
		if !m.altered {
			add(augLeave, 3*g.rollsLeft)
		}
	}
	if !m.extra {
		if face > 0 {
			add(augStudent, 1)
		}
		if face >= 1 && face <= 3 {
			add(augJunior, 2)
		}
	}
	add(augHalf, s.last/2)
	if out.Points > 0 {
		add(augCombo, min(s.streak+1, 3))
	}
	if out.Points >= 20 {
		add(augSpender, 10)
	}
	if m.allIn {
		if out.Points >= 20 {
			add(augAllIn, multiplied)
		} else {
			out.Points, out.Parts, out.double = 0, nil, false
		}
	}
	if out.zero = out.Points == 0; out.zero {
		if o := s.has(augCushion); o != nil && o.uses > 0 {
			add(augCushion, 8)
		}
	}
	out.Yacht = s.yacht && same == NumDice && !m.extra
	return out
}

// score writes a box, or for 연장전 adds the best hand to the total.
func (m *mayhem) score(g *Game, cat Category) (game.ActionResult, error) {
	i := g.turnIdx
	s, cur := m.seats[i], g.players[i]
	if !g.hasRolled {
		return game.ActionResult{}, errors.New("먼저 주사위를 한 번 이상 굴려주세요")
	}
	if m.extra {
		cat = g.bestExtra(i)
	}
	meta, ok := categoryMeta(cat, g.ruleset)
	if !ok {
		return game.ActionResult{}, errors.New("존재하지 않는 점수 칸입니다")
	}
	if cur.Scores[cat] != nil && !m.extra {
		return game.ActionResult{}, errors.New("이미 기록한 점수 칸입니다")
	}
	v := g.boxValue(i, cat)
	pts := v.Points
	var events []game.Event
	if m.extra {
		m.done[i] = true
		s.flat += pts
		cur.AugmentPoints += pts
		cur.Total += pts
		cur.recordTotal(g, i)
		g.lastScore = &LastScore{PlayerID: cur.ID, Points: pts, Parts: v.Parts}
		events = append(events, game.Event{Kind: "score", PlayerID: cur.ID, Highlight: true,
			Text: fmt.Sprintf("%s님 연장전 %s +%d점", cur.Name, meta.Label, pts)})
		return m.next(g, events)
	}

	cur.Scores[cat] = &pts
	if v.yacht {
		s.yacht = true
		cur.YachtCount++
	}
	if v.Yacht {
		cur.YachtCount++
		cur.YachtBonus += YachtBonusPoints
	}
	g.lastScore = &LastScore{PlayerID: cur.ID, Category: cat, Points: pts, Parts: v.Parts}
	text := fmt.Sprintf("%s님이 %s에 %d점을 기록했습니다", cur.Name, meta.Label, pts)
	if len(v.Parts) > 0 {
		var names []string
		for _, part := range v.Parts {
			names = append(names, fmt.Sprintf("%s +%d", augmentByID[part.ID].Name, part.Points))
		}
		text += " (" + strings.Join(names, ", ") + ")"
	}
	if v.yacht {
		events = append(events, game.Event{Kind: "yacht", PlayerID: cur.ID, Text: fmt.Sprintf("🏆 %s님 YACHT!! (+%d점)", cur.Name, pts), Highlight: true})
	} else {
		events = append(events, game.Event{Kind: "score", PlayerID: cur.ID, Text: text})
	}
	if v.Yacht {
		events = append(events, game.Event{Kind: "yacht", PlayerID: cur.ID, Highlight: true,
			Text: fmt.Sprintf("🎉 %s님 %d번째 YACHT! 보너스 +%d점", cur.Name, cur.YachtCount, YachtBonusPoints)})
	}

	// What the next turn gets from this one.
	if v.zero && s.has(augRelief) != nil {
		s.bonus += 2
	}
	if pts >= 20 && s.has(augMomentum) != nil {
		s.bonus += 2
	}
	if s.has(augCarry) != nil {
		s.carry = min(g.rollsLeft, 4)
	}
	if m.keepIdx >= 0 && s.has(augKeep) != nil {
		s.keep = g.allDice()[m.keepIdx]
	}
	s.last = pts // also without 딴돈의 절반: it counts from the turn it is taken
	if s.has(augCombo) != nil {
		if s.streak++; pts == 0 {
			s.streak = 0
		}
	}
	if v.zero && pts > 0 {
		s.has(augCushion).uses--
	}
	if v.double {
		s.has(augDouble).uses--
	}
	if o := s.has(augDust); o != nil {
		g.pay(i, o.def, 1) // the sheet shows it, no need to announce it every turn
	}
	events = append(events, g.countUp(i)...)
	switch cur.FilledCount {
	case 4:
		m.deal(g, i, TierGold)
	case 8:
		m.deal(g, i, TierPrism)
	case len(AllCategories):
		if o := s.has(augClean); o != nil && spotless(cur) {
			events = append(events, g.pay(i, o.def, 70)...)
		}
		if o := s.has(augAttend); o != nil {
			events = append(events, g.pay(i, o.def, 20)...)
		}
	}
	cur.recordTotal(g, i)
	return m.next(g, events)
}

func (p *PlayerScore) recordTotal(g *Game, i int) { g.totals[i] = append(g.totals[i], p.Total) }

// bestExtra is the hand of 연장전 worth the most.
func (g *Game) bestExtra(i int) Category {
	best, most := CatChoice, -1
	for _, c := range AllCategories {
		if v := g.boxValue(i, c.ID).Points; v > most {
			best, most = c.ID, v
		}
	}
	return best
}

// next hands the dice on, to those with 연장전 when all boxes are full.
func (m *mayhem) next(g *Game, events []game.Event) (game.ActionResult, error) {
	g.turnIdx++
	if g.turnIdx >= len(g.players) && !m.extra {
		g.turnIdx = 0
		if g.round++; g.round > len(AllCategories) {
			g.round = len(AllCategories)
			m.extra = true
		}
	}
	if m.extra {
		for g.turnIdx < len(g.players) && (m.done[g.turnIdx] || m.seats[g.turnIdx].has(augExtra) == nil) {
			g.turnIdx++
		}
		if g.turnIdx >= len(g.players) {
			g.turnIdx = 0
			g.finished = true
			g.hasRolled, g.dice, g.held = false, [NumDice]int{}, [NumDice]bool{}
			m.six = false
			events = append(events, g.finishEvent())
			return game.ActionResult{Events: events, Finished: true}, nil
		}
	}
	m.startTurn(g)
	return game.ActionResult{Events: events}, nil
}

// countUp works out a player's sums again and tells of a new upper bonus.
func (g *Game) countUp(i int) []game.Event {
	p, s := g.players[i], g.mayhem.seats[i]
	before := p.UpperBonus
	p.recompute(g.ruleset)
	p.Total -= p.UpperBonus
	p.UpperBonus = 0
	if over := p.UpperSubtotal - g.upperTarget(p); over >= 0 {
		p.UpperBonus = UpperBonusPoints
		if s.has(augBurst) != nil {
			p.UpperBonus += UpperBonusPoints + over
		}
		if s.has(augPullUp) != nil {
			p.UpperBonus += 12
		}
	}
	p.Total += p.UpperBonus
	if before > 0 || p.UpperBonus == 0 {
		return nil
	}
	return []game.Event{{Kind: "bonus", PlayerID: p.ID, Highlight: true,
		Text: fmt.Sprintf("🎁 %s님이 상단 보너스 +%d점을 획득했습니다!", p.Name, p.UpperBonus)}}
}

// ==================== ACTIONS ====================

func (m *mayhem) apply(g *Game, playerID string, action game.Action) (game.ActionResult, error) {
	i, ok := g.playerIdx[playerID]
	if !ok {
		return game.ActionResult{}, errors.New("이 게임의 플레이어가 아닙니다")
	}
	var a struct {
		Slot     int      `json:"slot"`
		Index    int      `json:"index"`
		Value    int      `json:"value"`
		ID       string   `json:"id"`
		Category Category `json:"category"`
		Held     []bool   `json:"held"`
	}
	if len(action.Payload) > 0 {
		if err := json.Unmarshal(action.Payload, &a); err != nil {
			return game.ActionResult{}, errors.New("잘못된 요청입니다")
		}
	}

	// Cards are taken while others play: their clock goes on.
	res := game.ActionResult{KeepClock: i != g.turnIdx}
	var err error
	switch action.Type {
	case "augment_pick":
		res.Events, err = m.pick(g, i, a.Slot)
		return res, err
	case "augment_reroll":
		res.KeepClock = true
		return res, m.reroll(g, i, a.Slot)
	case "augment_box":
		res.Events, err = m.chooseBox(g, i, a.Category)
		return res, err
	}
	if i != g.turnIdx {
		return game.ActionResult{}, errors.New("지금은 당신의 차례가 아닙니다")
	}
	if action.Type == actionTimeout {
		return m.timeout(g)
	}
	if m.seats[i].waiting() {
		return game.ActionResult{}, errors.New("먼저 증강을 골라 주세요")
	}
	switch action.Type {
	case "roll":
		return m.roll(g)
	case "toggle_hold":
		return res, m.hold(g, func(held []bool) bool {
			if a.Index < 0 || a.Index >= len(held) {
				return false
			}
			held[a.Index] = !held[a.Index]
			return true
		})
	case "set_holds":
		return res, m.hold(g, func(held []bool) bool { return copy(held, a.Held) == len(held) })
	case "score":
		return m.score(g, a.Category)
	case "augment_use":
		res.Events, err = m.use(g, a.ID, a.Index, a.Value)
		return res, err
	}
	return game.ActionResult{}, fmt.Errorf("알 수 없는 액션: %s", action.Type)
}

// timeout plays the turn of someone who let the time run out or is gone.
func (m *mayhem) timeout(g *Game) (game.ActionResult, error) {
	i := g.turnIdx
	events := m.settle(g, i)
	if res, err := m.roll(g); err == nil {
		events = append(events, res.Events...)
	}
	if !g.hasRolled {
		return game.ActionResult{}, errors.New("주사위를 굴리지 못했습니다")
	}
	cat := CatChoice
	for _, c := range AllCategories {
		if g.players[i].Scores[c.ID] == nil {
			cat = c.ID
			break
		}
	}
	res, err := m.score(g, cat)
	res.Events = append(events, res.Events...)
	return res, err
}

// ModeID implements game.Moded.
func (g *Game) ModeID() string {
	if g.mayhem == nil {
		return ""
	}
	return mayhemID
}

// CardUses implements game.CardCounter.
func (g *Game) CardUses() []game.CardUse {
	if g.mayhem == nil || len(g.players) == 1 { // alone one always wins
		return nil
	}
	won := map[string]bool{}
	for _, st := range g.Standings() {
		won[st.PlayerID] = st.Rank == 1
	}
	var out []game.CardUse
	for i, s := range g.mayhem.seats {
		for id := range s.seen {
			picked := s.took[id]
			out = append(out, game.CardUse{Name: augmentByID[id].Name, Picked: picked, Won: won[g.players[i].ID]})
		}
	}
	return out
}
