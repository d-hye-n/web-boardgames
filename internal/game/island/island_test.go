package island

import (
	"encoding/json"
	"fmt"
	mrand "math/rand"
	"testing"

	"webboardgames/internal/game"
)

func players(n int, bots bool) []game.PlayerInfo {
	var out []game.PlayerInfo
	for i := 0; i < n; i++ {
		out = append(out, game.PlayerInfo{ID: fmt.Sprint("p", i), Name: fmt.Sprint("P", i), IsBot: bots, Seat: i})
	}
	return out
}

func newTestGame(t *testing.T, n int, seed int64) *Game {
	t.Helper()
	g, err := newWithRng(players(n, true), game.Config{}, mrand.New(mrand.NewSource(seed)))
	if err != nil {
		t.Fatal(err)
	}
	return g
}

func mustJSON(v any) json.RawMessage {
	raw, _ := json.Marshal(v)
	return raw
}

func do(t *testing.T, g *Game, id, typ string, payload any) {
	t.Helper()
	var raw json.RawMessage
	if payload != nil {
		raw = mustJSON(payload)
	}
	if _, err := g.ApplyAction(id, game.Action{Type: typ, Payload: raw}); err != nil {
		t.Fatalf("%s %s: %v", id, typ, err)
	}
}

func refused(t *testing.T, g *Game, id, typ string, payload any, why string) {
	t.Helper()
	if _, err := g.ApplyAction(id, game.Action{Type: typ, Payload: mustJSON(payload)}); err == nil {
		t.Fatal(why)
	}
}

// moveToHand gives a seat cards from the bank (test helper).
func (g *Game) moveToHand(seat int, b [NumRes]int) {
	for r, n := range b {
		g.bank[r] -= n
		g.players[seat].Res[r] += n
	}
}

func botStep(t *testing.T, g *Game, id string) {
	t.Helper()
	a, ok := g.BotAction(id)
	if !ok {
		t.Fatalf("bot %s has no move in phase %s", id, g.phase)
	}
	if _, err := g.ApplyAction(id, a); err != nil {
		t.Fatalf("bot %s %s %s: %v", id, a.Type, a.Payload, err)
	}
}

func setupDone(t *testing.T, g *Game) {
	t.Helper()
	for g.isSetup() {
		botStep(t, g, g.players[g.turn].ID)
	}
}

func TestBoardShape(t *testing.T) {
	for seed := int64(0); seed < 200; seed++ {
		b := newBoard(mrand.New(mrand.NewSource(seed)))
		if len(b.Tiles) != 19 || len(b.Verts) != 54 || len(b.Edges) != 72 || len(b.Harbors) != 9 {
			t.Fatalf("seed %d: %d tiles %d verts %d edges %d harbors", seed, len(b.Tiles), len(b.Verts), len(b.Edges), len(b.Harbors))
		}
		deserts, numbers := 0, map[int]int{}
		for i, tile := range b.Tiles {
			if tile.Res == Desert {
				deserts++
				if b.Robber != i || tile.Number != 0 {
					t.Fatalf("seed %d: robber must start on the numberless desert", seed)
				}
			} else {
				numbers[tile.Number]++
			}
		}
		if deserts != 1 || b.hotNumbersTouch() || numbers[7] != 0 || numbers[2] != 1 || numbers[6] != 2 {
			t.Fatalf("seed %d: deserts=%d numbers=%v hot touch=%v", seed, deserts, numbers, b.hotNumbersTouch())
		}
		harborVerts := map[int]bool{}
		kinds := map[int]int{}
		for _, h := range b.Harbors {
			kinds[h.Res]++
			e := b.Edges[h.Edge]
			for _, v := range []int{e.A, e.B} {
				if harborVerts[v] {
					t.Fatalf("seed %d: harbors share a vertex", seed)
				}
				harborVerts[v] = true
				if len(b.Verts[v].Tiles) == 3 {
					t.Fatalf("seed %d: harbor on an inland vertex", seed)
				}
			}
		}
		if len(kinds) != 6 || kinds[Desert] != 4 {
			t.Fatalf("seed %d: harbor kinds %v", seed, kinds)
		}
		for i, v := range b.Verts {
			if len(v.Adj) < 2 || len(v.Adj) > 3 || len(v.Tiles) < 1 || len(v.Tiles) > 3 || len(v.Edges) != len(v.Adj) {
				t.Fatalf("seed %d vertex %d: %d neighbours, %d tiles", seed, i, len(v.Adj), len(v.Tiles))
			}
		}
	}
}

// checkInvariants: every resource card is in the bank or a hand, pieces on the
// board match what each player has left, and the distance rule holds.
func checkInvariants(t *testing.T, g *Game) {
	t.Helper()
	for r := 0; r < NumRes; r++ {
		total := g.bank[r]
		for _, p := range g.players {
			if p.Res[r] < 0 {
				t.Fatalf("%s has %d %s", p.Name, p.Res[r], resKeys[r])
			}
			total += p.Res[r]
		}
		if total != BankPerRes {
			t.Fatalf("%s: %d cards in play, want %d", resKeys[r], total, BankPerRes)
		}
	}
	for i, p := range g.players {
		settles, cities, roads := 0, 0, 0
		for v, o := range g.owner {
			if o == i {
				if g.city[v] {
					cities++
				} else {
					settles++
				}
			}
		}
		for _, o := range g.road {
			if o == i {
				roads++
			}
		}
		if settles+p.Settles != MaxSettle || cities+p.Cities != MaxCities || roads+p.Roads != MaxRoads {
			t.Fatalf("%s pieces: %d+%d settlements, %d+%d cities, %d+%d roads", p.Name, settles, p.Settles, cities, p.Cities, roads, p.Roads)
		}
	}
	// The public record never claims a card the player does not hold, and
	// it always adds up to the real hand size.
	for i, p := range g.players {
		h := g.track[i]
		if h.Unknown < 0 || h.total() != p.cards() {
			t.Fatalf("%s: record %+v for a hand of %d", p.Name, h, p.cards())
		}
		for r := 0; r < NumRes; r++ {
			if h.Known[r] > p.Res[r] {
				t.Fatalf("%s: record says at least %d %s, holds %d", p.Name, h.Known[r], resKeys[r], p.Res[r])
			}
		}
	}
	for v, o := range g.owner {
		if o < 0 {
			continue
		}
		for _, a := range g.board.Verts[v].Adj {
			if g.owner[a] >= 0 {
				t.Fatalf("buildings on neighbouring vertices %d and %d", v, a)
			}
		}
	}
}

// playBots runs a bot-only game to the end.
func playBots(t *testing.T, g *Game) int {
	t.Helper()
	actions := 0
	for !g.IsFinished() {
		if actions > 30000 || g.turnNo > 400 {
			t.Fatalf("game did not finish (phase %s, turn %d, points %v)", g.phase, g.turnNo, pointsOf(g))
		}
		moved := false
		for _, id := range g.ActivePlayerIDs() {
			a, ok := g.BotAction(id)
			if !ok {
				continue
			}
			if _, err := g.ApplyAction(id, a); err != nil {
				t.Fatalf("turn %d phase %s: bot %s %s %s rejected: %v", g.turnNo, g.phase, id, a.Type, a.Payload, err)
			}
			actions++
			moved = true
			checkInvariants(t, g)
			break // the active set may have changed
		}
		if !moved {
			t.Fatalf("nobody could move: phase %s active %v", g.phase, g.ActivePlayerIDs())
		}
	}
	return actions
}

func pointsOf(g *Game) []int {
	var out []int
	for i := range g.players {
		out = append(out, g.VictoryPoints(i))
	}
	return out
}

func TestBotGamesFinish(t *testing.T) {
	turns, actions, wins := 0, 0, map[int]int{}
	const games = 200
	for k := 0; k < games; k++ {
		g := newTestGame(t, 3+k%2, int64(k))
		actions += playBots(t, g)
		if g.VictoryPoints(g.winner) < WinPoints {
			t.Fatalf("winner has %d points", g.VictoryPoints(g.winner))
		}
		if len(g.Standings()) != len(g.players) {
			t.Fatal("standings must list everyone")
		}
		turns += g.turnNo
		wins[g.winner]++
	}
	t.Logf("%d games, average %.1f turns, %.0f actions, wins by seat %v", games, float64(turns)/games, float64(actions)/games, wins)
}

func TestSetupSnakeOrderAndStartingResources(t *testing.T) {
	g := newTestGame(t, 3, 5)
	first := g.turn
	var order []int
	for g.isSetup() {
		if g.phase == PhaseSetupSettle {
			order = append(order, g.turn)
		}
		botStep(t, g, g.players[g.turn].ID)
	}
	want := []int{first, (first + 1) % 3, (first + 2) % 3, (first + 2) % 3, (first + 1) % 3, first}
	if fmt.Sprint(order) != fmt.Sprint(want) {
		t.Fatalf("setup order %v, want %v", order, want)
	}
	if g.phase != PhaseRoll || g.turn != first {
		t.Fatalf("after setup: phase %s turn %d", g.phase, g.turn)
	}
	for _, p := range g.players {
		if c := p.cards(); c < 1 || c > 3 {
			t.Fatalf("%s starts with %d cards, want 1-3 from the second settlement", p.Name, c)
		}
	}
	checkInvariants(t, g)
}

func TestSetupRejectsBadSpots(t *testing.T) {
	g := newTestGame(t, 3, 9)
	id := g.players[g.turn].ID
	v := 0
	do(t, g, id, "place_settlement", map[string]int{"vertex": v})
	far := -1
	for ei, e := range g.board.Edges {
		if e.A != v && e.B != v {
			far = ei
			break
		}
	}
	refused(t, g, id, "place_road", map[string]int{"edge": far}, "road must touch the settlement just placed")
	do(t, g, id, "place_road", map[string]int{"edge": g.board.Verts[v].Edges[0]})
	next := g.players[g.turn].ID
	refused(t, g, id, "place_settlement", map[string]int{"vertex": 30}, "not your turn")
	refused(t, g, next, "place_settlement", map[string]int{"vertex": g.board.Verts[v].Adj[0]}, "distance rule: no settlement next to another")
}

func TestSevenDiscardAndRobber(t *testing.T) {
	g := newTestGame(t, 3, 11)
	setupDone(t, g)
	other := (g.turn + 1) % 3
	g.moveToHand(other, [NumRes]int{Wood: 3, Brick: 3, Ore: 3})
	for tries := 0; ; tries++ {
		if tries > 500 {
			t.Fatal("never rolled a 7")
		}
		g.phase = PhaseRoll
		g.rolled = false
		do(t, g, g.players[g.turn].ID, "roll", nil)
		if g.dice[0]+g.dice[1] == 7 {
			break
		}
	}
	if g.phase != PhaseDiscard || g.discard[other] != g.players[other].cards()/2 {
		t.Fatalf("phase %s discard %v", g.phase, g.discard)
	}
	for _, id := range g.ActivePlayerIDs() {
		if g.discard[g.seat(id)] == 0 {
			t.Fatalf("%s is active but owes no discard", id)
		}
	}
	refused(t, g, g.players[other].ID, "discard", map[string]any{"cards": map[string]int{"wood": 1}}, "discarding the wrong number must fail")
	for len(g.discard) > 0 {
		botStep(t, g, g.ActivePlayerIDs()[0])
	}
	if g.phase != PhaseRobber {
		t.Fatalf("after discards phase %s", g.phase)
	}
	refused(t, g, g.players[g.turn].ID, "move_robber", map[string]int{"tile": g.board.Robber}, "robber must move to a different tile")
	for g.phase == PhaseRobber || g.phase == PhaseSteal {
		botStep(t, g, g.players[g.turn].ID)
	}
	if g.phase != PhaseMain {
		t.Fatalf("after the robber phase %s", g.phase)
	}
	checkInvariants(t, g)
}

func emptyHands(g *Game) {
	for i := range g.players {
		g.players[i].Res = [NumRes]int{}
	}
	g.bank = [NumRes]int{BankPerRes, BankPerRes, BankPerRes, BankPerRes, BankPerRes}
}

func TestTradeOfferCounterConfirm(t *testing.T) {
	g := newTestGame(t, 3, 21)
	setupDone(t, g)
	g.phase = PhaseMain
	g.rolled = true
	me, a, b := g.turn, (g.turn+1)%3, (g.turn+2)%3
	emptyHands(g)
	g.moveToHand(me, [NumRes]int{Wood: 2, Ore: 0})
	g.moveToHand(a, [NumRes]int{Ore: 1})
	g.moveToHand(b, [NumRes]int{Ore: 2, Sheep: 1})
	id := func(s int) string { return g.players[s].ID }

	refused(t, g, id(me), "offer", map[string]any{"give": map[string]int{"wood": 3}, "want": map[string]int{"ore": 1}}, "cannot offer cards you lack")
	do(t, g, id(me), "offer", map[string]any{"give": map[string]int{"wood": 1}, "want": map[string]int{"ore": 1}})
	if len(g.ActivePlayerIDs()) != 3 {
		t.Fatalf("everyone owes something while an offer is open: %v", g.ActivePlayerIDs())
	}
	refused(t, g, id(me), "build_road", map[string]int{"edge": 0}, "no building while an offer is open")
	do(t, g, id(a), "respond", map[string]any{"accept": false})
	// b counters from its own side: gives 1 ore, wants 2 wood.
	do(t, g, id(b), "respond", map[string]any{"give": map[string]int{"ore": 1}, "want": map[string]int{"wood": 2}})
	refused(t, g, id(me), "confirm_trade", map[string]string{"playerId": id(a)}, "cannot trade with someone who refused")
	do(t, g, id(me), "confirm_trade", map[string]string{"playerId": id(b)})
	if g.players[me].Res[Wood] != 0 || g.players[me].Res[Ore] != 1 || g.players[b].Res[Wood] != 2 || g.players[b].Res[Ore] != 1 {
		t.Fatalf("after trade me=%v b=%v", g.players[me].Res, g.players[b].Res)
	}
	if g.offer != nil {
		t.Fatal("offer should close after the trade")
	}
	checkInvariants(t, g)

	// Only b holds sheep: a is passed automatically and b's refusal closes it.
	do(t, g, id(me), "offer", map[string]any{"give": map[string]int{"ore": 1}, "want": map[string]int{"sheep": 1}})
	if r := g.offer.Responses[a]; r.Status != RespReject || !r.Auto {
		t.Fatalf("a lacks sheep and should be passed automatically: %+v", r)
	}
	if len(g.ActivePlayerIDs()) != 2 {
		t.Fatalf("only the proposer and b owe an action: %v", g.ActivePlayerIDs())
	}
	refused(t, g, id(a), "respond", map[string]any{"accept": false}, "an automatic pass cannot be answered again")
	do(t, g, id(b), "respond", map[string]any{"accept": false})
	if g.offer != nil {
		t.Fatal("offer refused by all should close")
	}
	// Nobody holds wheat: the offer closes at once.
	do(t, g, id(me), "offer", map[string]any{"give": map[string]int{"ore": 1}, "want": map[string]int{"wheat": 1}})
	if g.offer != nil || g.offersThisTurn != 2 {
		t.Fatalf("an offer nobody can take should close at once and not count (used %d)", g.offersThisTurn)
	}
	do(t, g, id(me), "offer", map[string]any{"give": map[string]int{"ore": 1}, "want": map[string]int{"wood": 1}})
	do(t, g, id(me), "cancel_offer", nil)
	if g.offer != nil {
		t.Fatal("cancel should close the offer")
	}
	// Ending the turn withdraws an open offer.
	do(t, g, id(me), "offer", map[string]any{"give": map[string]int{"ore": 1}, "want": map[string]int{"wood": 1}})
	do(t, g, id(me), "end_turn", nil)
	if g.offer != nil || g.turn == me {
		t.Fatal("end_turn should close the offer and pass the turn")
	}
}

func TestBankTradeUsesHarbor(t *testing.T) {
	g := newTestGame(t, 3, 4)
	setupDone(t, g)
	g.phase = PhaseMain
	g.rolled = true
	s := g.turn
	hv := -1
	for _, h := range g.board.Harbors {
		if h.Res == Wood {
			hv = g.board.Edges[h.Edge].A
		}
	}
	for _, v := range append([]int{hv}, g.board.Verts[hv].Adj...) {
		if o := g.owner[v]; o >= 0 {
			if g.city[v] {
				g.players[o].Cities++
			} else {
				g.players[o].Settles++
			}
			g.owner[v] = -1
			g.city[v] = false
		}
	}
	g.owner[hv] = s
	g.players[s].Settles--
	if g.ratio(s, Wood) != 2 || g.ratio(s, Ore) < 3 {
		t.Fatalf("ratios wood=%d ore=%d", g.ratio(s, Wood), g.ratio(s, Ore))
	}
	emptyHands(g)
	g.moveToHand(s, [NumRes]int{Wood: 2, Brick: 2})
	refused(t, g, g.players[s].ID, "bank_trade", map[string]string{"res": "brick", "get": "ore"}, "2 brick is not enough without a brick harbor")
	do(t, g, g.players[s].ID, "bank_trade", map[string]string{"res": "wood", "get": "ore"})
	if g.players[s].Res[Wood] != 0 || g.players[s].Res[Ore] != 1 {
		t.Fatalf("after 2:1 trade: %v", g.players[s].Res)
	}
	checkInvariants(t, g)
}

func TestDevCardTiming(t *testing.T) {
	g := newTestGame(t, 3, 8)
	setupDone(t, g)
	g.phase = PhaseMain
	g.rolled = true
	s := g.turn
	g.devDeck = append(g.devDeck, DevKnight) // drawn from the end or the start
	g.devDeck = append([]string{DevKnight}, g.devDeck...)
	g.moveToHand(s, costDev)
	do(t, g, g.players[s].ID, "buy_dev", nil)
	if len(g.players[s].Dev) != 1 || g.players[s].Dev[0].Kind != DevKnight {
		t.Fatalf("bought %v", g.players[s].Dev)
	}
	if g.playable(s, DevKnight) {
		t.Fatal("a card bought this turn cannot be played")
	}
	for i := 0; i < 3; i++ {
		g.phase = PhaseMain
		g.rolled = true
		do(t, g, g.players[g.turn].ID, "end_turn", nil)
	}
	if g.turn != s || g.phase != PhaseRoll || !g.playable(s, DevKnight) {
		t.Fatalf("knight should be playable before rolling next turn (turn %d phase %s)", g.turn, g.phase)
	}
	do(t, g, g.players[s].ID, "play_dev", map[string]string{"card": DevKnight})
	if g.phase != PhaseRobber || g.afterRobberPhase != PhaseRoll || g.players[s].Knights != 1 {
		t.Fatalf("knight before rolling: phase %s, resumes %s", g.phase, g.afterRobberPhase)
	}
}

func TestMonopolyAndPlenty(t *testing.T) {
	g := newTestGame(t, 3, 13)
	setupDone(t, g)
	g.phase = PhaseMain
	g.rolled = true
	s := g.turn
	emptyHands(g)
	g.moveToHand((s+1)%3, [NumRes]int{Wheat: 3})
	g.moveToHand((s+2)%3, [NumRes]int{Wheat: 2, Ore: 1})
	g.players[s].Dev = []DevCard{{Kind: DevMonopo, BoughtTurn: -1}, {Kind: DevPlenty, BoughtTurn: -1}}
	do(t, g, g.players[s].ID, "play_dev", map[string]string{"card": DevMonopo, "res": "wheat"})
	if g.players[s].Res[Wheat] != 5 || g.players[(s+2)%3].Res[Ore] != 1 {
		t.Fatalf("after monopoly %v", g.players[s].Res)
	}
	refused(t, g, g.players[s].ID, "play_dev", map[string]string{"card": DevPlenty, "res": "ore", "res2": "ore"}, "only one card per turn")
	checkInvariants(t, g)
}

func TestLongestRoad(t *testing.T) {
	g := newTestGame(t, 3, 2)
	path := g.chain(6)
	if len(path) != 6 {
		t.Fatal("no 6-edge path found")
	}
	for _, ei := range path {
		g.road[ei] = 0
		g.players[0].Roads--
	}
	g.updateLongestRoad()
	if g.players[0].RoadLen != 6 || g.roadHolder != 0 {
		t.Fatalf("road length %d holder %d", g.players[0].RoadLen, g.roadHolder)
	}
	if g.publicPoints(0) != 2 {
		t.Fatalf("longest road should be worth 2, got %d", g.publicPoints(0))
	}
	// Seat 1 settles where path[2] and path[3] meet, cutting the chain 3+3.
	e2, e3 := g.board.Edges[path[2]], g.board.Edges[path[3]]
	v := e2.A
	if v != e3.A && v != e3.B {
		v = e2.B
	}
	g.owner[v] = 1
	g.players[1].Settles--
	g.updateLongestRoad()
	if g.players[0].RoadLen != 3 || g.roadHolder != -1 {
		t.Fatalf("after the cut: length %d holder %d", g.players[0].RoadLen, g.roadHolder)
	}
}

// chain finds n connected edges forming a simple path from vertex 0.
func (g *Game) chain(n int) []int {
	var found []int
	used := map[int]bool{}
	var walk func(v int, path []int) bool
	walk = func(v int, path []int) bool {
		if len(path) == n {
			found = append([]int(nil), path...)
			return true
		}
		used[v] = true
		defer delete(used, v)
		for _, ei := range g.board.Verts[v].Edges {
			if w := g.board.Edges[ei].other(v); !used[w] && walk(w, append(path, ei)) {
				return true
			}
		}
		return false
	}
	walk(0, nil)
	return found
}

func TestSnapshotHidesHands(t *testing.T) {
	g := newTestGame(t, 3, 3)
	setupDone(t, g)
	turnID := g.players[g.turn].ID
	snap := g.Snapshot(turnID, true).(Snapshot)
	if snap.Me == nil || snap.Me.Seat != g.turn || snap.Tip == nil {
		t.Fatal("a player sees their own hand and a tip")
	}
	if g.Snapshot(turnID, false).(Snapshot).Tip != nil {
		t.Fatal("no tip when tips are off")
	}
	spec := g.Snapshot("watcher", true).(Snapshot)
	if spec.Me != nil || spec.Tip != nil || len(spec.Settle)+len(spec.Roads)+len(spec.Cities) > 0 {
		t.Fatal("spectators get no hand, tips or moves")
	}
	if _, err := json.Marshal(spec); err != nil {
		t.Fatal(err)
	}
}

func TestHandTracking(t *testing.T) {
	// Across bot games, count how much of each hand the table can name.
	known, cards := 0, 0
	for k := 0; k < 40; k++ {
		g := newTestGame(t, 3+k%2, int64(1000+k))
		for !g.IsFinished() {
			moved := false
			for _, id := range g.ActivePlayerIDs() {
				if a, ok := g.BotAction(id); ok {
					if _, err := g.ApplyAction(id, a); err != nil {
						t.Fatal(err)
					}
					checkInvariants(t, g)
					for i, p := range g.players {
						known += g.track[i].total() - g.track[i].Unknown
						cards += p.cards()
					}
					moved = true
					break
				}
			}
			if !moved {
				t.Fatal("stalled")
			}
		}
	}
	t.Logf("the table can name %.0f%% of all cards in hand", 100*float64(known)/float64(cards))

	// A steal makes exactly one card unknown on each side.
	g := newTestGame(t, 3, 77)
	setupDone(t, g)
	emptyHands(g)
	for i := range g.track {
		g.track[i] = handInfo{}
	}
	s, v := g.turn, (g.turn+1)%3
	g.moveToHand(v, [NumRes]int{Wood: 2, Ore: 1})
	g.track[v] = handInfo{Known: [NumRes]int{Wood: 2, Ore: 1}}
	before := [][NumRes]int{g.players[0].Res, g.players[1].Res, g.players[2].Res}
	g.stealFrom(v)
	g.trackHands(before)
	if g.track[s].Unknown != 1 || g.track[v].total() != 2 || g.track[v].Known[Wood] != 1 || g.track[v].Known[Ore] != 0 {
		t.Fatalf("after a steal: thief %+v victim %+v", g.track[s], g.track[v])
	}
	// Spending a known card afterwards keeps the record honest.
	before = [][NumRes]int{g.players[0].Res, g.players[1].Res, g.players[2].Res}
	g.players[v].Res[Wood]--
	g.bank[Wood]++
	g.trackHands(before)
	checkInvariants(t, g)
}

func TestTargetedOfferAndOpenHands(t *testing.T) {
	g, err := newWithRng(players(4, true), game.Config{HandView: game.HandOpen}, mrand.New(mrand.NewSource(31)))
	if err != nil {
		t.Fatal(err)
	}
	setupDone(t, g)
	g.phase = PhaseMain
	g.rolled = true
	me := g.turn
	emptyHands(g)
	for i := range g.players {
		g.moveToHand(i, [NumRes]int{Wood: 1, Ore: 1})
	}
	id := func(s int) string { return g.players[s].ID }
	b, c := (me+1)%4, (me+2)%4
	do(t, g, id(me), "offer", map[string]any{"give": map[string]int{"wood": 1}, "want": map[string]int{"ore": 1}, "to": []string{id(b)}})
	if act := g.ActivePlayerIDs(); len(act) != 2 || act[1] != id(b) {
		t.Fatalf("only the chosen player answers: %v", act)
	}
	refused(t, g, id(c), "respond", map[string]any{"accept": true}, "an offer to someone else cannot be answered")
	snap := g.Snapshot(id(c), false).(Snapshot)
	if len(snap.Offer.Responses) != 1 || snap.Players[b].Hand["ore"] != 1 {
		t.Fatalf("view: responses %v, open hand %v", snap.Offer.Responses, snap.Players[b].Hand)
	}
	do(t, g, id(b), "respond", map[string]any{"accept": false})
	if g.offer != nil {
		t.Fatal("the only asked player refused: the offer closes")
	}
}

func TestHandViewSettings(t *testing.T) {
	for _, tc := range []struct {
		view               string
		hand, known, count bool
	}{{"", false, true, true}, {game.HandTracked, false, true, true}, {game.HandCount, false, false, true}, {game.HandOpen, true, false, true}} {
		g, _ := newWithRng(players(3, true), game.Config{HandView: tc.view}, mrand.New(mrand.NewSource(5)))
		setupDone(t, g)
		other := g.Snapshot(g.players[0].ID, false).(Snapshot).Players[1]
		if (other.Hand != nil) != tc.hand || (other.Known != nil) != tc.known || other.Cards == 0 {
			t.Fatalf("view %q: hand %v known %v cards %d", tc.view, other.Hand, other.Known, other.Cards)
		}
	}
}

// A wins by a settlement that cuts B's road and hands the longest one to C, who
// then has more points: A is still the winner.
func TestWinnerIsFirstWithFewerPoints(t *testing.T) {
	g := newTestGame(t, 3, 2)
	g.turn = 0
	for seat, settles := range map[int]int{0: 2, 2: 4} { // and four cities each
		g.players[seat].Settles, g.players[seat].Cities = MaxSettle-settles, 0
	}
	if a, c := g.VictoryPoints(0), g.VictoryPoints(2); a != 10 || c != 12 {
		t.Fatalf("points %d and %d", a, c)
	}
	if st := g.Standings(); st[0].PlayerID != "p2" {
		t.Fatalf("during the match the most points lead: %+v", st)
	}
	if _, err := g.finishIfWon(nil); err != nil || !g.finished {
		t.Fatal("not finished", err)
	}
	st := g.Standings()
	for i, id := range []string{"p0", "p2", "p1"} {
		if st[i].PlayerID != id || st[i].Rank != i+1 {
			t.Fatalf("standings %+v", st)
		}
	}
}

// Ten points that came in someone else's turn win as soon as the own one begins.
func TestTenPointsWinAtTheStartOfTheTurn(t *testing.T) {
	g := newTestGame(t, 3, 21)
	setupDone(t, g)
	g.phase, g.rolled = PhaseMain, true
	next := (g.turn + 1) % 3
	g.players[next].Cities = 0 // two settlements and four cities
	if p := g.VictoryPoints(next); p != 10 {
		t.Fatalf("%d points", p)
	}
	do(t, g, g.players[g.turn].ID, "end_turn", nil)
	if !g.finished || g.winner != next {
		t.Fatalf("finished %v, winner %d", g.finished, g.winner)
	}
}

// An answer that was on its way when the offer changed does not count.
func TestAnswerToAnOldOffer(t *testing.T) {
	g := newTestGame(t, 3, 21)
	setupDone(t, g)
	g.phase, g.rolled = PhaseMain, true
	me, a := g.turn, (g.turn+1)%3
	emptyHands(g)
	g.moveToHand(me, [NumRes]int{Wood: 2})
	g.moveToHand(a, [NumRes]int{Ore: 2})
	offer := func(ore int) int {
		do(t, g, g.players[me].ID, "offer", map[string]any{"give": map[string]int{"wood": 1}, "want": map[string]int{"ore": ore}})
		return g.offer.ID
	}
	old := offer(1)
	do(t, g, g.players[me].ID, "cancel_offer", nil)
	now := offer(2)
	refused(t, g, g.players[a].ID, "respond", map[string]any{"accept": true, "offer": old}, "the old answer took the new offer")
	do(t, g, g.players[a].ID, "respond", map[string]any{"accept": true, "offer": now})
}
