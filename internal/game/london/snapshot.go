package london

import (
	"fmt"

	"webboardgames/internal/game"
)

// The map, the tiles and the prices never change, so the browser has its own
// copy (london-core.js); web_test.go compares the two.

type slotView struct {
	Seat    int8 `json:"seat"` // -1: empty
	Kind    int8 `json:"kind"`
	Level   int8 `json:"level"`
	Cubes   int8 `json:"cubes"`
	Flipped bool `json:"done"`
}

type buyerView struct {
	Node  int8     `json:"node"`
	Goods []string `json:"goods"` // empty: nobody
	Jar   bool     `json:"jar"`
}

// PlayerView is what everyone sees of a seat.
type PlayerView struct {
	ID     string         `json:"id"`
	Name   string         `json:"name"`
	IsBot  bool           `json:"isBot"`
	Seat   int            `json:"seat"`
	Money  int            `json:"money"`
	Income int            `json:"income"` // coins per round
	Space  int            `json:"space"`  // on the income track
	Points int            `json:"points"`
	Spent  int            `json:"spent"`
	Debt   int            `json:"debt,omitempty"`
	Cards  int            `json:"cards"`
	Wild   int            `json:"wild"`
	Roads  int            `json:"roads"`         // left to lay
	Next   [numKinds]int8 `json:"next"`          // first tile left in each pile
	Now    *scoreView     `json:"now,omitempty"` // what the era would pay right now; only one's own
}

type scoreView struct {
	Roads int `json:"roads"`
	Works int `json:"works"`
	Bonus int `json:"bonus,omitempty"`
}

type lastView struct {
	Seat  int8   `json:"seat"`
	Type  string `json:"type"`
	Slots []int8 `json:"slots"`
	Links []int8 `json:"links"`
}

type meView struct {
	Seat int8   `json:"seat"`
	Hand []int8 `json:"hand"`
}

// Everything the seat on turn can do. Coal lists the mines each cube may come
// from, in order; an empty list is the market.
type buildView struct {
	Kind  int8     `json:"kind"`
	Slot  int8     `json:"slot"`
	Cards []int8   `json:"cards"`
	Cost  int      `json:"cost"` // with coal and iron from the market
	Coal  [][]int8 `json:"coal,omitempty"`
	Earn  int      `json:"earn,omitempty"` // coal or iron sold to the market at once
	Over  int8     `json:"over"`           // whose building it replaces, or -1
}

type roadView struct {
	Links []int8   `json:"links"`
	Cost  int      `json:"cost"`
	Coal  [][]int8 `json:"coal,omitempty"`
	Jars  []int8   `json:"jars,omitempty"`
}

type saleView struct {
	Slot  int8   `json:"slot"`
	Buyer int8   `json:"buyer"`
	Beer  int8   `json:"beer"`
	Jars  []int8 `json:"jars"` // one entry per jar: a building space, or 100 + the buyer
}

type movesView struct {
	Builds  []buildView      `json:"builds"`
	Why     [numKinds]string `json:"why"` // why a kind cannot be built now
	Roads   []roadView       `json:"roads"`
	Pairs   []roadView       `json:"pairs,omitempty"`
	RoadWhy string           `json:"roadWhy,omitempty"`
	Sheds   [numKinds]int8   `json:"sheds"`   // tiles that can be developed away in a row, up to 2
	Develop []int            `json:"develop"` // cost of one and of two; missing when too dear
	Sales   []saleView       `json:"sales"`
	Loan    bool             `json:"loan"`
	Scout   bool             `json:"scout"`
	Spare   []int8           `json:"spare,omitempty"` // the hand, least useful first
	Raze    []int8           `json:"raze,omitempty"`
}

// Snapshot is the per-viewer state.
type Snapshot struct {
	GameID    string          `json:"gameId"`
	Phase     string          `json:"phase"` // act, sell, end, debt or finished
	TurnID    string          `json:"turnId"`
	IsMyTurn  bool            `json:"isMyTurn"`
	Short     bool            `json:"short"`
	Rail      bool            `json:"rail"`
	Round     int             `json:"round"`
	Rounds    int             `json:"rounds"`
	Actions   int             `json:"actions"`
	Order     []int8          `json:"order"`
	Step      int             `json:"step"`
	Last      lastView        `json:"last"`
	Slots     []slotView      `json:"slots"`
	Links     []int8          `json:"links"`
	Coal      int             `json:"coal"`
	Iron      int             `json:"iron"`
	Buyers    []buyerView     `json:"buyers"`
	Players   []PlayerView    `json:"players"`
	DeckLeft  int             `json:"deckLeft"`
	Scores    [][]scoreView   `json:"scores"` // of the eras already counted
	Me        *meView         `json:"me,omitempty"`
	Moves     *movesView      `json:"moves,omitempty"`
	Undo      bool            `json:"undo,omitempty"`
	Tip       *Tip            `json:"tip,omitempty"`
	Log       []game.Event    `json:"log"`
	WinnerID  string          `json:"winnerId,omitempty"`
	Standings []game.Standing `json:"standings,omitempty"`
}

var phaseNames = map[int8]string{phaseAct: "act", phaseSell: "sell", phaseEnd: "end", phaseDebt: "debt", phaseOver: "finished"}

// Snapshot implements game.Game. Hands are private.
func (g *Game) Snapshot(viewerID string, showTips bool) any {
	t := g.t
	seat := g.seat(viewerID)
	snap := Snapshot{
		GameID: GameID, Phase: phaseNames[t.Phase], TurnID: g.CurrentTurnPlayerID(), Short: t.Short, Rail: t.Rail,
		Round: int(t.Round), Rounds: t.rounds(), Actions: int(t.Actions), Order: append([]int8{}, t.Order[:t.N]...),
		Step: g.step, Last: lastView{g.last.Seat, g.last.Type, append([]int8{}, g.last.Slots...), append([]int8{}, g.last.Links...)},
		Links: append([]int8{}, t.Links[:]...), Coal: int(t.Coal), Iron: int(t.Iron), DeckLeft: int(t.NDeck),
		Log: append([]game.Event{}, g.log...), Scores: [][]scoreView{},
	}
	snap.IsMyTurn = snap.TurnID == viewerID && seat >= 0
	for _, b := range t.Slots {
		v := slotView{Seat: b.Seat}
		if b.Seat >= 0 {
			v = slotView{b.Seat, b.Kind, b.spec().Level, b.Cubes, b.Flipped}
		}
		snap.Slots = append(snap.Slots, v)
	}
	for _, b := range t.Buyers[:t.NBuyers] {
		v := buyerView{Node: b.Node, Goods: []string{}, Jar: b.Jar}
		for k := Cotton; k <= Pottery; k++ {
			if b.Set&(1<<k) != 0 {
				v.Goods = append(v.Goods, kindKeys[k])
			}
		}
		snap.Buyers = append(snap.Buyers, v)
	}
	for i, p := range g.players {
		s := &t.Seats[i]
		v := PlayerView{ID: p.ID, Name: p.Name, IsBot: p.IsBot, Seat: i, Money: int(s.Money),
			Income: incomeLevel(int(s.Income)), Space: int(s.Income), Points: int(s.VP), Spent: int(s.Spent),
			Debt: int(s.Debt), Cards: int(s.NHand), Roads: int(s.Roads), Next: s.Next}
		for _, c := range t.hand(int8(i)) {
			if isWild(c) {
				v.Wild++
			}
		}
		// Between the eras and at the end the map is in the points already.
		if int8(i) == int8(seat) && t.Phase != phaseBreak && t.Phase != phaseOver {
			v.Now = &scoreView{}
			v.Now.Roads, v.Now.Works = t.worthNow(int8(i))
			if t.Short {
				v.Now.Bonus = int(t.shortBonus(int8(i)))
			}
		}
		snap.Players = append(snap.Players, v)
	}
	for era, done := range []bool{t.Rail || t.Phase == phaseOver, t.Rail && t.Phase == phaseOver} {
		if !done {
			continue
		}
		var row []scoreView
		for _, s := range t.Scores[era][:t.N] {
			row = append(row, scoreView{int(s.Roads), int(s.Works), int(s.Bonus)})
		}
		snap.Scores = append(snap.Scores, row)
	}
	if t.Phase == phaseOver {
		snap.Standings = g.Standings()
		snap.WinnerID = snap.Standings[0].PlayerID
	}
	if seat < 0 {
		return snap // spectator: public view only
	}
	snap.Me = &meView{Seat: seat, Hand: append([]int8{}, t.hand(seat)...)}
	if !snap.IsMyTurn {
		return snap
	}
	snap.Undo = len(g.past) > 0 && g.undone < maxUndo && t.Phase != phaseDebt
	quiet := *t
	quiet.Log = nil
	snap.Moves = quiet.options(seat)
	if showTips {
		snap.Tip = quiet.tip(seat)
	}
	return snap
}

// options lists what the seat on turn can do, with prices.
func (t *table) options(seat int8) *movesView {
	v := &movesView{Builds: []buildView{}, Roads: []roadView{}, Develop: []int{}, Sales: []saleView{}}
	switch t.Phase {
	case phaseDebt:
		for i, b := range t.Slots {
			if b.Seat == seat {
				v.Raze = append(v.Raze, int8(i))
			}
		}
		return v
	case phaseAct, phaseSell:
		for slot := int8(0); slot < numSlots; slot++ {
			for i := int8(0); i < t.NBuyers; i++ {
				if t.canSell(seat, slot, i) != nil {
					continue
				}
				if jars, beer := t.jars(seat, slot, i), t.Slots[slot].spec().Beer; len(jars) >= int(beer) {
					v.Sales = append(v.Sales, saleView{slot, i, beer, append([]int8{}, jars...)})
				}
			}
		}
	}
	if t.Phase != phaseAct || t.Seats[seat].NHand == 0 {
		return v
	}
	hand := t.byWorth(seat)
	v.Spare = hand
	net := t.network(seat)
	s := &t.Seats[seat]

	for k := int8(0); k < numKinds; k++ {
		why := "지을 자리나 맞는 카드가 없습니다"
		if int(s.Next[k]) >= len(mat[k]) {
			why = "타일을 모두 썼습니다"
		} else if sp := mat[k][s.Next[k]]; sp.Boat && t.Rail {
			why = "1단계는 철도 시대에 못 짓습니다. 개량으로 치우세요"
		} else if sp.Rail && !t.Rail {
			why = "철도 시대에만 지을 수 있습니다"
		}
		found := false
		for slot := int8(0); slot < numSlots; slot++ {
			if t.site(seat, k, slot) != nil {
				continue
			}
			var cards []int8
			for _, c := range hand {
				if opens(c, k, slotDefs[slot].Node, net) && (len(cards) == 0 || !has(cards, c)) {
					cards = append(cards, c)
				}
			}
			if len(cards) == 0 {
				continue
			}
			m := newMove(mvBuild)
			m.Card, m.Kind, m.Slot = cards[0], k, slot
			next := *t
			if err := next.do(m); err != nil {
				if !found {
					why = err.Error()
				}
				continue
			}
			found = true
			sp := &mat[k][s.Next[k]]
			b := buildView{Kind: k, Slot: slot, Cards: cards, Cost: int(next.Seats[seat].Spent - s.Spent), Over: t.Slots[slot].Seat}
			b.Earn = int(next.Seats[seat].Money - s.Money + next.Seats[seat].Spent - s.Spent)
			b.Coal = t.coalPlan(seat, []uint32{1 << slotDefs[slot].Node}, int(sp.Coal))
			v.Builds = append(v.Builds, b)
		}
		if !found {
			v.Why[k] = why
		}
	}

	v.RoadWhy = "내 건물이나 길에 이어지는 빈 길이 없습니다"
	for l := int8(0); l < numLinks; l++ {
		if t.roadOK(seat, l, net) != nil {
			continue
		}
		m := newMove(mvRoad)
		m.Card, m.Links[0] = hand[0], l
		one := *t
		err := one.do(m)
		if err != nil {
			if len(v.Roads) == 0 {
				v.RoadWhy = err.Error()
			}
		} else {
			r := roadView{Links: []int8{l}, Cost: int(one.Seats[seat].Spent - s.Spent)}
			if t.Rail {
				r.Coal = t.coalPlan(seat, []uint32{linkDefs[l].Nodes}, 1)
			}
			v.Roads = append(v.Roads, r)
		}
		if !t.Rail || err != nil {
			continue
		}
		for b := int8(0); b < numLinks; b++ {
			if b == l || t.roadOK(seat, b, net|linkDefs[l].Nodes) != nil {
				continue
			}
			m.Links[1] = b
			two := *t
			if two.do(m) != nil {
				continue
			}
			laid := *t
			laid.Links[l], laid.Links[b] = seat, seat
			v.Pairs = append(v.Pairs, roadView{Links: []int8{l, b}, Cost: int(two.Seats[seat].Spent - s.Spent),
				Coal: t.coalPlan(seat, []uint32{linkDefs[l].Nodes, linkDefs[b].Nodes}, 2),
				Jars: laid.jarChoices(seat, linkDefs[b].Nodes, -1)})
		}
	}
	if len(v.Roads) > 0 {
		v.RoadWhy = ""
	}

	for k := int8(0); k < numKinds; k++ {
		for v.Sheds[k] < 2 && t.sheds(seat, k, v.Sheds[k]) {
			v.Sheds[k]++
		}
	}
	try := *t
	for i := 0; i < 2 && try.takeIron(seat, srcAuto) == nil; i++ {
		v.Develop = append(v.Develop, int(try.Seats[seat].Spent-s.Spent))
	}
	v.Loan = incomeLevel(int(s.Income))-loanSteps >= -10
	_, v.Scout = t.scoutMove(hand)
	return v
}

func has(list []int8, x int8) bool {
	for _, y := range list {
		if x == y {
			return true
		}
	}
	return false
}

// coalPlan lists the mines each of n cubes may come from when the engine's
// own choice is made for the ones before. at holds where each is used: one
// place for all, or the roads in the order they are laid.
func (t *table) coalPlan(seat int8, at []uint32, n int) [][]int8 {
	var out [][]int8
	try := *t
	for i := 0; i < n; i++ {
		where := at[min(i, len(at)-1)]
		if len(at) > 1 { // the road is laid before its coal is fetched
			for l, d := range linkDefs {
				if d.Nodes == where && try.Links[l] < 0 && d.allowed(t.Rail) {
					try.Links[l] = seat
				}
			}
		}
		mines, _ := try.coalChoices(where)
		out = append(out, append([]int8{}, mines...))
		if try.takeCoal(seat, where, srcAuto) != nil {
			break
		}
	}
	return out
}

// Tip suggests a move; the browser can fill it in.
type Tip struct {
	Title  string      `json:"title"`
	Detail string      `json:"detail"`
	Move   game.Action `json:"move"`
}

func (t *table) tip(seat int8) *Tip {
	if t.Phase == phaseEnd {
		return nil
	}
	m := t.choose(&bestWeights, 6)
	s := &t.Seats[seat]
	tip := &Tip{Move: m.action()}
	switch m.Type {
	case mvBuild:
		sp := &mat[m.Kind][s.Next[m.Kind]]
		node := slotDefs[m.Slot].Node
		tip.Title = fmt.Sprintf("%s에 %d단계 %s 짓기", nodes[node].Name, sp.Level, kindLabel[m.Kind])
		next := *t
		_ = next.do(m)
		switch {
		case next.Slots[m.Slot].Flipped:
			tip.Detail = fmt.Sprintf("짓자마자 시장에 다 팔려 바로 완성됩니다. 수입 +%d칸!", sp.Income)
		case m.Kind == Coal:
			tip.Detail = "석탄이 다 쓰이면 완성됩니다. 다른 사람이 가져가도 내 수입이 올라요."
		case m.Kind == Iron:
			tip.Detail = "철은 길이 없어도 모두가 가져다 쓰니 금방 완성됩니다."
		case m.Kind == Brewery:
			tip.Detail = "물건을 팔거나 철도 두 개를 놓을 때 쓸 맥주를 마련해 둡니다."
		default:
			if _, joined := next.market(seat, m.Slot); joined {
				tip.Detail = fmt.Sprintf("이 물건을 사는 거래소까지 길이 이어져 있어요. 팔면 %d점, 수입 +%d칸입니다.", sp.VP, sp.Income)
			} else {
				tip.Detail = fmt.Sprintf("거래소까지 길을 이어 팔면 %d점, 수입 +%d칸입니다.", sp.VP, sp.Income)
			}
		}
	case mvRoad:
		tip.Title = linkLabel(m.Links[0]) + " 길 놓기"
		next := *t
		_ = next.do(m)
		worth := next.roadValue(int(m.Links[0]))
		if m.Links[1] >= 0 {
			tip.Title = linkLabel(m.Links[0]) + ", " + linkLabel(m.Links[1]) + " 길 놓기"
			worth += next.roadValue(int(m.Links[1]))
		}
		tip.Detail = fmt.Sprintf("지금 결산하면 %d점짜리 길입니다. 옆 동네에 완성된 건물이 늘수록 더 커져요.", worth)
	case mvDevelop:
		tip.Title = kindLabel[m.Dev[0]] + " 개량"
		if m.Dev[1] >= 0 && m.Dev[1] != m.Dev[0] {
			tip.Title = kindLabel[m.Dev[0]] + "·" + kindLabel[m.Dev[1]] + " 개량"
		}
		tip.Detail = "낮은 단계 타일을 치워야 점수가 큰 다음 단계를 지을 수 있습니다."
	case mvSell:
		b := t.Slots[m.Slot]
		tip.Title = fmt.Sprintf("%s %s 물건을 %s에 팔기", nodes[slotDefs[m.Slot].Node].Name, kindLabel[b.Kind], nodes[t.Buyers[m.Buyer].Node].Name)
		tip.Detail = fmt.Sprintf("팔면 건물이 완성되어 결산 때 %d점, 수입은 바로 +%d칸입니다.", b.spec().VP, b.spec().Income)
	case mvSold:
		tip.Title, tip.Detail = "그만 팔기", "남은 물건은 다음에 파는 편이 낫습니다."
	case mvLoan:
		tip.Title = "빚 £30 내기"
		tip.Detail = fmt.Sprintf("가진 돈이 £%d입니다. 수입은 £3 줄지만, 일찍 빌려 건물을 지으면 금세 메워집니다.", s.Money)
	case mvScout:
		tip.Title, tip.Detail = "수소문하기", "쓸모가 적은 카드 3장을 만능 카드 2장으로 바꿉니다."
	case mvRaze:
		tip.Title = fmt.Sprintf("%s %s 정리하기", nodes[slotDefs[m.Slot].Node].Name, kindLabel[t.Slots[m.Slot].Kind])
		tip.Detail = "잃는 점수가 가장 적은 건물입니다."
	default:
		tip.Title, tip.Detail = "쉬기", "지금은 이득이 되는 행동이 없습니다."
	}
	return tip
}

// market says whether goods could be sold now, or at least have a road to a
// buyer.
func (t *table) market(seat, slot int8) (ready, joined bool) {
	b := t.Slots[slot]
	for i := int8(0); i < t.NBuyers; i++ {
		if t.canSell(seat, slot, i) != nil {
			continue
		}
		joined = true
		if len(t.jars(seat, slot, i)) >= int(b.spec().Beer) {
			return true, true
		}
	}
	return false, joined
}
