package london

import (
	mrand "math/rand"
	"testing"

	"webboardgames/internal/game"
)

// A table for rule tests: seat 0 to move, plenty of money, every card in hand
// replaced by what the test needs.
func ruleTable(n int, rail bool, hand ...int8) *table {
	t := newTable(n, false, mrand.New(mrand.NewSource(1)))
	t.Rail, t.Round, t.Actions = rail, 3, 2
	for i := range t.Seats[:n] {
		t.Order[i] = int8(i)
		t.Seats[i].Money = 100
	}
	t.Seats[0].NHand = int8(copy(t.Seats[0].Hand[:], hand))
	for i := range t.Buyers {
		t.Buyers[i].Set, t.Buyers[i].Jar = 0, false
	}
	return t
}

// slotFor finds a town's nth space that takes a kind.
func slotFor(node, kind, nth int8) int8 {
	for _, s := range slotsOf[node] {
		if slotDefs[s].takes(kind) {
			if nth == 0 {
				return s
			}
			nth--
		}
	}
	panic("no such space")
}

func link(a, b int8) int8 {
	for i, d := range linkDefs {
		if d.Nodes&(1<<a) != 0 && d.Nodes&(1<<b) != 0 {
			return int8(i)
		}
	}
	panic("no such road")
}

// put places a building as if it had been built earlier; idx is its tile.
func (t *table) put(seat, node, kind, nth, idx, cubes int8) int8 {
	s := slotFor(node, kind, nth)
	t.Slots[s] = built{Seat: seat, Kind: kind, Idx: idx, Cubes: cubes, Flipped: cubes == 0 && !isGoods(kind)}
	t.Seats[seat].Next[kind] = max(t.Seats[seat].Next[kind], idx+1)
	return s
}

func buildMove(card, kind, slot int8) move {
	m := newMove(mvBuild)
	m.Card, m.Kind, m.Slot = card, kind, slot
	return m
}

func roadMove(card int8, links ...int8) move {
	m := newMove(mvRoad)
	m.Card = card
	copy(m.Links[:], links)
	return m
}

func must(t *testing.T, tb *table, m move) {
	t.Helper()
	if err := tb.do(m); err != nil {
		t.Fatalf("%s refused: %v", m.typeName(), err)
	}
}

func refuse(t *testing.T, tb *table, m move, why string) {
	t.Helper()
	before := *tb
	if err := tb.do(m); err == nil {
		t.Fatalf("allowed: %s", why)
	}
	if *tb != before {
		t.Fatalf("a refused move changed the table: %s", why)
	}
}

func TestCoalComesFromTheNearestMine(t *testing.T) {
	tb := ruleTable(3, false, Southwark, Southwark)
	// Southwark-City-Whitechapel-Limehouse; the mine in Limehouse is 3 away, the
	// one in Kensington 2.
	for _, l := range []int8{link(Southwark, City), link(City, Whitechapel), link(Whitechapel, Limehouse), link(City, Kensington)} {
		tb.Links[l] = 1
	}
	far := tb.put(0, Limehouse, Coal, 0, 1, 3)
	near := tb.put(1, Kensington, Coal, 0, 1, 1)
	tb.Seats[0].Next[Cotton] = 3 // costs one coal

	m := buildMove(Southwark, Cotton, slotFor(Southwark, Cotton, 0))
	m.CoalAt[0] = far
	refuse(t, tb, m, "coal from a mine that is not the nearest")
	m.CoalAt[0] = srcAuto
	income := tb.Seats[1].Income
	must(t, tb, m)
	if b := tb.Slots[near]; !b.Flipped || b.Cubes != 0 || tb.Seats[1].Income != income+7 {
		t.Fatalf("the rival's emptied mine did not pay: %+v, income %d", b, tb.Seats[1].Income)
	}
	if tb.Seats[0].Money != 100-14 {
		t.Fatalf("coal from a mine is free, but the build cost %d", 100-tb.Seats[0].Money)
	}
}

func TestMarketCoalNeedsAPort(t *testing.T) {
	tb := ruleTable(2, false, Southwark, Southwark)
	tb.Seats[0].Next[Cotton] = 3
	m := buildMove(Southwark, Cotton, slotFor(Southwark, Cotton, 0))
	refuse(t, tb, m, "coal with no road to a mine or a port")
	tb.Links[link(Southwark, City)] = 1
	tb.Links[link(City, Paddington)] = 1
	tb.Coal = 5 // the next one costs 5
	must(t, tb, m)
	if spent := 100 - tb.Seats[0].Money; spent != 14+5 || tb.Coal != 4 {
		t.Fatalf("spent %d with %d coal left, want 19 and 4", spent, tb.Coal)
	}
	// A port without buyers is a market all the same.
	tb = ruleTable(2, false, Lewisham)
	tb.Seats[0].Next[Cotton] = 3
	tb.Links[link(Lewisham, Woolwich)] = 1
	must(t, tb, buildMove(Lewisham, Cotton, slotFor(Lewisham, Cotton, 0)))
}

func TestIronNeedsNoRoad(t *testing.T) {
	tb := ruleTable(3, false, Shoreditch, Shoreditch)
	works := tb.put(1, Lewisham, Iron, 0, 0, 2)
	m := newMove(mvDevelop)
	m.Card, m.Dev = Shoreditch, [2]int8{Cotton, Cotton}
	must(t, tb, m)
	if tb.Seats[0].Money != 100 || !tb.Slots[works].Flipped || tb.Seats[0].Next[Cotton] != 2 {
		t.Fatalf("developing: money %d, works %+v, pile at %d", tb.Seats[0].Money, tb.Slots[works], tb.Seats[0].Next[Cotton])
	}
	must(t, tb, m) // now from the market: the two dearest of what is left
	if spent := 100 - tb.Seats[0].Money; spent != 4 || tb.Iron != ironStart-2 {
		t.Fatalf("two iron from the market cost %d, want 4", spent)
	}
}

func TestLampPotteryCannotBeDeveloped(t *testing.T) {
	tb := ruleTable(2, false, City)
	m := newMove(mvDevelop)
	m.Card, m.Dev[0] = City, Pottery
	refuse(t, tb, m, "developing a level 1 kiln")
	tb.Seats[0].Next[Pottery] = 1
	m.Dev[1] = Pottery
	refuse(t, tb, m, "developing levels 2 and 3 together")
	m.Dev[1] = -1
	must(t, tb, m)
}

func TestOneBuildingPerTownInTheBoatEra(t *testing.T) {
	tb := ruleTable(2, false, City, City)
	tb.put(0, City, Iron, 0, 0, 4)
	refuse(t, tb, buildMove(City, Cotton, slotFor(City, Cotton, 0)), "a second building in a town by boat")
	tb.Rail = true
	tb.Seats[0].Next[Cotton] = 3
	tb.Links[link(City, Paddington)] = 0
	must(t, tb, buildMove(City, Cotton, slotFor(City, Cotton, 0)))
}

func TestOwnSpaceComesFirst(t *testing.T) {
	tb := ruleTable(2, false, City, City)
	shared := slotFor(City, Brass, 0)
	if slotDefs[shared].single() {
		t.Fatal("the test expects the shared space first")
	}
	tb.Links[link(City, Paddington)] = 1
	refuse(t, tb, buildMove(City, Brass, shared), "a shared space while one for the kind alone is free")
	must(t, tb, buildMove(City, Brass, slotFor(City, Brass, 1)))
	tb.put(1, City, Brass, 2, 0, 0)
	tb.Slots[slotFor(City, Brass, 1)] = built{Seat: 1, Kind: Brass}
	must(t, tb, buildMove(City, Brass, shared))
}

func TestOverbuilding(t *testing.T) {
	tb := ruleTable(2, true, Shoreditch, Shoreditch, Shoreditch)
	s := tb.put(1, Shoreditch, Coal, 0, 1, 2)
	tb.Seats[0].Next[Coal] = 3 // level 3
	m := buildMove(Shoreditch, Coal, s)
	refuse(t, tb, m, "replacing a rival's mine while there is coal")
	tb.Slots[s].Cubes, tb.Slots[s].Flipped = 0, true
	refuse(t, tb, m, "replacing a rival's mine while the market has coal")
	tb.Coal = 0
	must(t, tb, m)
	if b := tb.Slots[s]; b.Seat != 0 || b.Cubes != 4 {
		t.Fatalf("after replacing: %+v", b)
	}
	// One's own: a higher level of the same kind, at any time.
	tb = ruleTable(2, false, Shoreditch, Shoreditch)
	s = tb.put(0, Shoreditch, Coal, 0, 1, 2)
	refuse(t, tb, buildMove(Shoreditch, Coal, s), "replacing a mine with one of the same level")
	tb.Seats[0].Next[Coal] = 3
	must(t, tb, buildMove(Shoreditch, Coal, s))
	// A rival's goods never.
	tb = ruleTable(2, true, Greenwich)
	s = tb.put(1, Greenwich, Pottery, 0, 1, 0)
	tb.Seats[0].Next[Pottery] = 2
	refuse(t, tb, buildMove(Greenwich, Pottery, s), "replacing a rival's kiln")
}

func TestCardsAndNetwork(t *testing.T) {
	tb := ruleTable(2, false, cardCoal, cardAnyTown, cardAnyKind, cardBrewery)
	tb.put(0, Limehouse, Coal, 1, 0, 2)
	coal := buildMove(cardCoal, Coal, slotFor(Shoreditch, Coal, 0))
	tb.Seats[0].Next[Coal] = 1
	refuse(t, tb, coal, "an industry card outside the network")
	inn := slotFor(Poplar, Brewery, 0)
	refuse(t, tb, buildMove(cardAnyTown, Brewery, inn), "a wild town card for a country brewery")
	refuse(t, tb, buildMove(cardAnyKind, Brewery, inn), "a country brewery without a road to it")
	tb.Links[link(Limehouse, Poplar)] = 0
	pile := tb.Pile
	must(t, tb, buildMove(cardAnyKind, Brewery, inn))
	if tb.Pile != pile {
		t.Fatal("a used wild card went to the discards")
	}
	if tb.Slots[inn].Cubes != 1 {
		t.Fatalf("a brewery of the boat era has %d jars", tb.Slots[inn].Cubes)
	}

	// With nothing on the map an industry card builds anywhere.
	tb = ruleTable(2, false, cardCoal)
	must(t, tb, coal)
}

func TestNewMineSellsToThePort(t *testing.T) {
	tb := ruleTable(2, false, Kensington, Kensington)
	tb.Links[link(City, Kensington)] = 1
	tb.Coal = 10 // spaces open at 1, 1, 2, 2
	s := slotFor(Kensington, Coal, 0)
	tb.Seats[0].Next[Coal] = 1
	must(t, tb, buildMove(Kensington, Coal, s))
	if tb.Slots[s].Cubes != 3 || tb.Coal != 10 {
		t.Fatal("a mine with no road to a port sold its coal")
	}
	tb = ruleTable(2, false, Kensington, Kensington)
	tb.Links[link(City, Kensington)] = 1
	tb.Links[link(City, Paddington)] = 1
	tb.Coal = 10
	tb.Seats[0].Next[Coal] = 1
	must(t, tb, buildMove(Kensington, Coal, s))
	if b := tb.Slots[s]; !b.Flipped || tb.Coal != 13 || tb.Seats[0].Money != 100-7+2+2+1 {
		t.Fatalf("sold coal: %+v, market %d, money %d", b, tb.Coal, tb.Seats[0].Money)
	}
	if tb.Seats[0].Spent != 7 {
		t.Fatalf("earnings changed the money spent: %d", tb.Seats[0].Spent)
	}
}

func TestRailRoads(t *testing.T) {
	tb := ruleTable(2, true, City, City, City)
	tb.put(0, City, Iron, 0, 1, 4)
	tb.Coal = 4
	a, b := link(City, Paddington), link(City, Shoreditch)
	refuse(t, tb, roadMove(City, b), "a railway no coal can reach")
	refuse(t, tb, roadMove(City, a, b), "two railways without a jar")
	// A rival's brewery only has to touch the second road.
	inn := tb.put(1, Marylebone, Coal, 0, 1, 1)
	tb.Slots[inn] = built{Seat: -1}
	jar := tb.put(1, Hackney, Coal, 0, 1, 1)
	tb.Slots[jar] = built{Seat: -1}
	brew := tb.put(1, Whitechapel, Brewery, 0, 2, 2)
	refuse(t, tb, roadMove(City, a, b), "a rival's jar the second road does not reach")
	must(t, tb, roadMove(City, a, link(City, Whitechapel)))
	if tb.Slots[brew].Cubes != 1 || tb.Seats[0].Spent != 15+6+6 || tb.Coal != 2 {
		t.Fatalf("two railways: jars %d, spent %d, coal %d", tb.Slots[brew].Cubes, tb.Seats[0].Spent, tb.Coal)
	}
	refuse(t, tb, roadMove(City, link(Bermondsey, Whitechapel)), "a boat road in the rail era")
	refuse(t, tb, roadMove(City, link(Deptford, Greenwich)), "a road away from the network")
}

func TestSelling(t *testing.T) {
	tb := ruleTable(2, false, Islington, Islington)
	shop := tb.put(0, Islington, Cotton, 0, 0, 0)
	tb.Buyers[1] = buyer{Node: Camden, Set: 1 << Cotton, Jar: true}
	tb.Buyers[2] = buyer{Node: Camden, Set: 1 << Brass, Jar: true}
	m := newMove(mvSell)
	m.Card, m.Slot, m.Buyer, m.Kind = Islington, shop, 1, Brass
	refuse(t, tb, m, "selling without a road")
	tb.Links[link(Camden, Islington)] = 1
	m.Buyer = 2
	refuse(t, tb, m, "selling cotton to a buyer of brass")
	m.Buyer, m.JarAt[0] = 1, srcBuyer+2
	refuse(t, tb, m, "another buyer's jar")
	m.JarAt[0] = srcBuyer + 1
	must(t, tb, m)
	if tb.Buyers[1].Jar || !tb.Slots[shop].Flipped || tb.Seats[0].Next[Brass] != 1 || tb.Seats[0].Income != 15 {
		t.Fatalf("after the sale: %+v, brass at %d, income %d", tb.Slots[shop], tb.Seats[0].Next[Brass], tb.Seats[0].Income)
	}
	if tb.Phase != phaseAct || tb.Actions != 1 {
		t.Fatalf("with nothing left to sell the action should be over: phase %d, %d left", tb.Phase, tb.Actions)
	}

	// One card sells several; a rival's brewery helps only when joined.
	tb = ruleTable(2, false, Islington, Islington)
	a := tb.put(0, Islington, Cotton, 0, 0, 0)
	b := tb.put(0, Hackney, Cotton, 1, 1, 0)
	tb.Buyers[1] = buyer{Node: Camden, Set: anyGoods, Jar: true}
	tb.Links[link(Camden, Islington)] = 0
	inn := tb.put(1, Hoxton, Brewery, 0, 0, 1)
	m = newMove(mvSell)
	m.Card, m.Slot, m.Buyer = Islington, a, 1
	other := *tb
	must(t, tb, m)
	if tb.Phase != phaseAct {
		t.Fatal("Hackney has no road yet, so selling should be over")
	}
	tb = &other
	tb.Links[link(Hackney, Islington)] = 0
	must(t, tb, m)
	if tb.Phase != phaseSell || tb.Seats[0].NHand != 1 {
		t.Fatalf("should go on selling with the same card: phase %d, %d cards", tb.Phase, tb.Seats[0].NHand)
	}
	m.Card, m.Slot = -1, b
	must(t, tb, m)
	if !tb.Slots[inn].Flipped || tb.Actions != 1 {
		t.Fatalf("the rival's jar was not used: %+v", tb.Slots[inn])
	}
}

func TestLoans(t *testing.T) {
	tb := ruleTable(2, false, City, City, City, City)
	tb.Seats[0].Income = 14 // level 2
	m := newMove(mvLoan)
	m.Card = City
	must(t, tb, m)
	if s := tb.Seats[0]; s.Money != 130 || s.Income != 9 || s.Spent != 0 {
		t.Fatalf("after a loan: %+v", s)
	}
	tb.Seats[0].Income = 25 // level 8 -> 5, on its upper space
	must(t, tb, m)
	if got := tb.Seats[0].Income; got != 20 {
		t.Fatalf("the marker went to %d, want 20", got)
	}
	tb = ruleTable(2, false, City)
	tb.Seats[0].Income = 2
	refuse(t, tb, m, "a loan below -10")
}

func TestScouting(t *testing.T) {
	tb := ruleTable(2, false, City, Kensington, cardIron, cardCoal)
	m := newMove(mvScout)
	m.Card, m.Extra = City, [2]int8{Kensington, cardIron}
	must(t, tb, m)
	if h := tb.hand(0); len(h) != 3 || h[1] != cardAnyTown || h[2] != cardAnyKind {
		t.Fatalf("hand after scouting: %v", h)
	}
	m.Card, m.Extra = cardCoal, [2]int8{cardAnyTown, cardAnyKind}
	refuse(t, tb, m, "scouting with wild cards in hand")
}

func TestRoundOrderAndIncome(t *testing.T) {
	tb := ruleTable(3, false, City, City)
	tb.Pos = 2
	tb.Order = [maxSeats]int8{1, 2, 0}
	tb.Phase = phaseEnd
	tb.Seats[0].Spent, tb.Seats[1].Spent, tb.Seats[2].Spent = 5, 12, 5
	tb.Seats[0].Income, tb.Seats[1].Income = 13, 8
	must(t, tb, newMove(mvEnd))
	if tb.Order != [maxSeats]int8{2, 0, 1} {
		t.Fatalf("order %v, want 2 0 1: least spent first, ties as before", tb.Order)
	}
	if tb.Seats[0].Money != 102 || tb.Seats[1].Money != 98 || tb.Round != 4 {
		t.Fatalf("money %d and %d in round %d", tb.Seats[0].Money, tb.Seats[1].Money, tb.Round)
	}
}

func TestDebts(t *testing.T) {
	tb := ruleTable(2, false, City)
	tb.Pos, tb.Phase = 1, phaseEnd
	tb.Seats[0].Income, tb.Seats[0].Money = 2, 1 // owes 8, has 1
	tb.Seats[1].Income, tb.Seats[1].Money = 4, 0 // owes 6, has nothing at all
	tb.Seats[1].VP = 4
	mine := tb.put(0, Shoreditch, Coal, 0, 0, 2)
	shop := tb.put(0, Islington, Cotton, 0, 0, 0)
	must(t, tb, newMove(mvEnd))
	if tb.Phase != phaseDebt || tb.cur() != 0 || tb.Seats[0].Debt != 7 {
		t.Fatalf("phase %d, seat %d owes %d", tb.Phase, tb.cur(), tb.Seats[0].Debt)
	}
	m := newMove(mvRaze)
	m.Slot = mine
	must(t, tb, m) // raises 2
	m.Slot = shop
	must(t, tb, m) // raises 6
	if tb.Phase != phaseAct || tb.Seats[0].Money != 1 || tb.Seats[1].VP != 0 || tb.Seats[1].Money != 0 {
		t.Fatalf("after settling: phase %d, %+v, %+v", tb.Phase, tb.Seats[0], tb.Seats[1])
	}
}

func TestEraScoring(t *testing.T) {
	tb := ruleTable(2, false)
	for i := range tb.Seats[:2] {
		tb.Seats[i].NHand = 0
	}
	tb.NDeck, tb.Pos, tb.Phase = 0, 1, phaseEnd
	tb.Links[link(City, Paddington)] = 0
	tb.Links[link(Hackney, Islington)] = 1
	works := tb.put(1, City, Iron, 0, 1, 0) // level 2: 5 points, 1 for roads
	tb.put(0, Hoxton, Brewery, 0, 0, 0)     // level 1: 4 points, 2 for roads
	open := tb.put(0, Shoreditch, Iron, 0, 0, 3)
	tb.Buyers[0] = buyer{Node: Tottenham, Set: anyGoods}
	must(t, tb, newMove(mvEnd))
	a, b := tb.Scores[0][0], tb.Scores[0][1]
	if a != (eraScore{Roads: 3, Works: 4}) || b != (eraScore{Roads: 2, Works: 5}) {
		t.Fatalf("scores %+v and %+v", a, b)
	}
	if tb.Phase != phaseBreak {
		t.Fatalf("phase %d", tb.Phase)
	}
	tb.startRail(mrand.New(mrand.NewSource(1)))
	if tb.Slots[works].Seat != 1 || tb.Slots[open].Seat != -1 || !tb.Buyers[0].Jar || tb.Buyers[1].Jar || tb.Actions != 2 {
		t.Fatal("the map was not turned over properly")
	}
	for _, o := range tb.Links {
		if o >= 0 {
			t.Fatal("boat roads stayed on the map")
		}
	}
	// The first kiln is the only level 1 that can be built by rail.
	tb.Seats[0].NHand = int8(copy(tb.Seats[0].Hand[:], []int8{Kensington, Kensington}))
	tb.Seats[0].Next, tb.Order, tb.Pos, tb.Seats[0].Money = [numKinds]int8{}, [maxSeats]int8{0, 1}, 0, 60
	refuse(t, tb, buildMove(Kensington, Coal, slotFor(Kensington, Coal, 0)), "a level 1 mine in the rail era")
	must(t, tb, buildMove(Kensington, Pottery, slotFor(Kensington, Pottery, 0)))
}

func TestShortGameEndsWithTheBoats(t *testing.T) {
	tb := ruleTable(2, false)
	tb.Short = true
	for i := range tb.Seats[:2] {
		tb.Seats[i].NHand = 0
	}
	tb.NDeck, tb.Pos, tb.Phase = 0, 1, phaseEnd
	tb.Seats[0].Money, tb.Seats[0].Income = 21, 16 // 24 after income 3
	tb.Seats[1].Money = 200
	tb.put(0, City, Iron, 0, 1, 0)
	must(t, tb, newMove(mvEnd))
	if a, b := tb.Scores[0][0], tb.Scores[0][1]; a.Bonus != 6+3+5 || b.Bonus != 15 || tb.Phase != phaseOver {
		t.Fatalf("bonuses %d and %d, phase %d", a.Bonus, b.Bonus, tb.Phase)
	}
}

func TestUndo(t *testing.T) {
	g := newGame(t, 2, 3, `{}`)
	g.t.Actions = 2
	start := *g.t
	id := g.CurrentTurnPlayerID()
	card := g.t.hand(g.t.cur())[0]
	play := func(m move) {
		t.Helper()
		if _, err := g.ApplyAction(id, m.action()); err != nil {
			t.Fatal(err)
		}
	}
	undo := game.Action{Type: "undo"}
	if _, err := g.ApplyAction(id, undo); err == nil {
		t.Fatal("took back nothing")
	}
	loan := newMove(mvLoan)
	loan.Card = card
	play(loan)
	road := roadMove(g.t.hand(g.t.cur())[0], link(City, Paddington))
	play(road)
	if g.t.Phase != phaseEnd || len(g.log) != 2 {
		t.Fatalf("phase %d, %d lines", g.t.Phase, len(g.log))
	}
	for i := 0; i < 2; i++ {
		if _, err := g.ApplyAction(id, undo); err != nil {
			t.Fatal(err)
		}
	}
	if *g.t != start || len(g.log) != 0 {
		t.Fatal("taking everything back did not restore the table")
	}
	play(loan)
	play(road)
	play(newMove(mvEnd))
	if _, err := g.ApplyAction(g.CurrentTurnPlayerID(), undo); err == nil {
		t.Fatal("took back another player's turn")
	}
}

// The points promised next to one's score are the ones the era then pays, and
// nobody is told what the others would get.
func TestForecastIsWhatTheEraPays(t *testing.T) {
	for _, opts := range []string{`{}`, `{"length":"short"}`} {
		g := newGame(t, 2, 3, opts)
		tb := g.t
		tb.put(0, City, Iron, 0, 1, 0)
		tb.put(1, Hoxton, Brewery, 0, 0, 0)
		tb.Links[0], tb.Links[3] = 0, 1
		tb.Seats[0].Money, tb.Seats[0].Income = 21, 16
		now := [2]scoreView{}
		for i := range now {
			ps := g.Snapshot(g.players[i].ID, false).(Snapshot).Players
			if ps[i].Now == nil || ps[1-i].Now != nil {
				t.Fatalf("%s: seat %d sees %+v and %+v", opts, i, ps[0].Now, ps[1].Now)
			}
			now[i] = *ps[i].Now
		}
		if now[0].Works == 0 || now[1].Roads+now[1].Works == 0 || (now[0].Bonus > 0) != tb.Short {
			t.Fatalf("%s: forecast %+v", opts, now)
		}
		tb.endEra()
		for i, n := range now {
			if s := tb.Scores[0][i]; n != (scoreView{int(s.Roads), int(s.Works), int(s.Bonus)}) {
				t.Fatalf("%s: seat %d was told %+v and got %+v", opts, i, n, s)
			}
			if left := g.Snapshot(g.players[i].ID, false).(Snapshot).Players[i].Now; left != nil {
				t.Fatalf("%s: seat %d is still promised %+v", opts, i, left)
			}
		}
	}
}
