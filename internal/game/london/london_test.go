package london

import (
	mrand "math/rand"
	"strconv"
	"testing"

	"webboardgames/internal/game"
)

func names(n int, bot bool) []game.PlayerInfo {
	var out []game.PlayerInfo
	for i := 0; i < n; i++ {
		out = append(out, game.PlayerInfo{ID: "p" + strconv.Itoa(i), Name: "P" + strconv.Itoa(i), Seat: i, IsBot: bot})
	}
	return out
}

func newGame(t testing.TB, n int, seed int64, opts string) *Game {
	t.Helper()
	g, err := newWithRng(names(n, false), game.Config{Options: []byte(opts)}, mrand.New(mrand.NewSource(seed)))
	if err != nil {
		t.Fatal(err)
	}
	return g
}

func TestComponentCounts(t *testing.T) {
	want := [numKinds]int{Cotton: 11, Brass: 11, Pottery: 5, Coal: 7, Iron: 4, Brewery: 7}
	for k, n := range want {
		if len(mat[k]) != n {
			t.Errorf("%s has %d tiles, want %d", kindKeys[k], len(mat[k]), n)
		}
		for i := 1; i < len(mat[k]); i++ {
			if mat[k][i].Level < mat[k][i-1].Level {
				t.Errorf("%s pile is not in level order", kindKeys[k])
			}
		}
	}
	for n, size := range map[int]int{2: 40, 3: 54, 4: 64} {
		deck := buildDeck(n)
		if len(deck) != size {
			t.Errorf("%d players: %d cards, want %d", n, len(deck), size)
		}
		spaces := 0
		for _, p := range ports {
			if n >= p.MinPlayers {
				spaces += p.Spaces
			}
		}
		if got := len(buyerTiles(n)); got != spaces {
			t.Errorf("%d players: %d buyers for %d spaces", n, got, spaces)
		}
	}
	boat, rail := 0, 0
	for _, d := range linkDefs {
		if d.Boat {
			boat++
		}
		if d.Rail {
			rail++
		}
	}
	if boat != 31 || rail != 38 {
		t.Errorf("%d boat and %d rail roads, want 31 and 38", boat, rail)
	}
}

func TestIncomeTrack(t *testing.T) {
	for space, want := range map[int]int{0: -10, 10: 0, 11: 1, 12: 1, 13: 2, 30: 10, 31: 11, 33: 11, 34: 12, 60: 20, 61: 21, 64: 21, 65: 22, 96: 29, 97: 30, 99: 30} {
		if got := incomeLevel(space); got != want {
			t.Errorf("space %d pays %d, want %d", space, got, want)
		}
	}
	for l := -10; l <= 30; l++ {
		top := topSpace(l)
		if incomeLevel(top) != l || top < incomeTop && incomeLevel(top+1) != l+1 {
			t.Errorf("top space of level %d is %d", l, top)
		}
	}
}

func TestMarketPrices(t *testing.T) {
	// Buying the coal market out from its opening stock.
	want := []int{1, 2, 2, 3, 3, 4, 4, 5, 5, 6, 6, 7, 7, 8, 8}
	n := coalStart
	for i, w := range want {
		if got := buyPrice(coalSpaces, n); got != w {
			t.Errorf("coal cube %d costs %d, want %d", i+1, got, w)
		}
		n = max(0, n-1)
	}
	if got := buyPrice(ironSpaces, ironStart); got != 2 {
		t.Errorf("the first iron costs %d, want 2", got)
	}
	if got := buyPrice(ironSpaces, 0); got != 6 {
		t.Errorf("iron from an empty market costs %d, want 6", got)
	}
	if a, b, c := sellPrice(coalSpaces, 0), sellPrice(coalSpaces, 13), sellPrice(coalSpaces, 14); a != 7 || b != 1 || c != 0 {
		t.Errorf("coal sells for %d, %d, %d, want 7, 1, 0", a, b, c)
	}
}

// TestRandomFullGames plays random legal moves to the end and checks what
// must always hold.
func TestRandomFullGames(t *testing.T) {
	for seed := int64(0); seed < 60; seed++ {
		n := 2 + int(seed%3)
		opts := `{}`
		if seed%5 == 4 {
			opts = `{"length":"short"}`
		}
		g := newGame(t, n, seed, opts)
		rng := mrand.New(mrand.NewSource(seed + 1000))
		deck := len(buildDeck(n))
		rounds, wasRail := map[bool]int8{}, false
		for step := 0; !g.IsFinished(); step++ {
			if step > 2000 {
				t.Fatalf("seed %d: never ends", seed)
			}
			id := g.CurrentTurnPlayerID()
			legal := g.t.moves(nil)
			rng.Shuffle(len(legal), func(i, j int) { legal[i], legal[j] = legal[j], legal[i] })
			played := false
			for _, m := range legal {
				if (m.Type == mvPass || m.Type == mvLoan || m.Type == mvScout) && rng.Intn(4) > 0 && len(legal) > 3 {
					continue
				}
				if _, err := g.ApplyAction(id, m.action()); err == nil {
					played = true
					break
				}
			}
			if !played {
				a, ok := g.TimeoutAction(id)
				if !ok {
					t.Fatalf("seed %d: no way on", seed)
				}
				if _, err := g.ApplyAction(id, a); err != nil {
					t.Fatalf("seed %d: idle move refused: %v", seed, err)
				}
			}
			if g.t.Rail && !wasRail && g.t.NDeck != int8(deck-n*handSize) {
				t.Fatalf("seed %d: the rail deck has %d cards", seed, g.t.NDeck)
			}
			wasRail = g.t.Rail
			rounds[g.t.Rail] = g.t.Round
			check(t, g.t, deck)
		}
		if int(rounds[false]) != 12-n || opts == `{}` && int(rounds[true]) != 12-n {
			t.Fatalf("seed %d: %d players took %v rounds", seed, n, rounds)
		}
		if len(g.Stats()) == 0 || len(g.Standings()) != n {
			t.Fatalf("seed %d: no results", seed)
		}
	}
}

func check(t *testing.T, tb *table, deck int) {
	t.Helper()
	cards := int(tb.NDeck)
	for _, n := range tb.Pile {
		cards += int(n)
	}
	for i := range tb.Seats[:tb.N] {
		s := &tb.Seats[i]
		for _, c := range tb.hand(int8(i)) {
			if !isWild(c) {
				cards++
			}
		}
		roads := 0
		for _, o := range tb.Links {
			if o == int8(i) {
				roads++
			}
		}
		if s.Money < 0 || s.VP < 0 || s.Income < 0 || s.Income > incomeTop || int(s.Roads)+roads != numRoads {
			t.Fatalf("seat %d is off: %+v, %d roads", i, *s, roads)
		}
	}
	if cards != deck {
		t.Fatalf("%d cards in play, want %d", cards, deck)
	}
	if tb.Coal < 0 || tb.Coal > coalSpaces || tb.Iron < 0 || tb.Iron > ironSpaces {
		t.Fatalf("markets hold %d and %d", tb.Coal, tb.Iron)
	}
	perTown := map[[2]int8]int{}
	for i, b := range tb.Slots {
		if b.Seat < 0 {
			continue
		}
		if !slotDefs[i].takes(b.Kind) {
			t.Fatalf("%s stands on the wrong space", kindKeys[b.Kind])
		}
		if !isGoods(b.Kind) && b.Flipped != (b.Cubes == 0) {
			t.Fatalf("a %s with %d cubes: flipped %v", kindKeys[b.Kind], b.Cubes, b.Flipped)
		}
		perTown[[2]int8{b.Seat, slotDefs[i].Node}]++
	}
	for k, n := range perTown {
		if n > 1 && !tb.Rail {
			t.Fatalf("seat %d has %d buildings in %s in the boat era", k[0], n, nodes[k[1]].Name)
		}
	}
	for i, o := range tb.Links {
		if o >= 0 && !linkDefs[i].allowed(tb.Rail) {
			t.Fatalf("road %s in the wrong era", linkLabel(int8(i)))
		}
	}
}
