package kamchatka

import (
	"encoding/json"
	"strings"
	"testing"

	"webboardgames/internal/game"
)

// anyone is a tile every animal may live on.
func anyone(habs ...uint8) *tile { return &tile{habs: habs, animals: 1<<Animals - 1} }

// picture builds a landscape from rows of text, drawn as on the table: one
// leading space is half a tile. B D S E F are animals, "." is a tile without
// one and "-" no tile. Every tile is of the given habitat.
func picture(hab uint8, rows ...string) *board {
	b := &board{}
	for h := range b.mark {
		b.mark[h] = none
	}
	base := 0
	for r, row := range rows {
		// Leading spaces are half tiles.
		body := strings.TrimLeft(row, " ")
		indent := len(row) - len(body)
		if r == 0 {
			base = indent
		}
		indent -= base
		for c, x := range strings.Fields(body) {
			if x == "-" {
				continue
			}
			q := c + (indent-r)/2
			if (indent-r)%2 != 0 {
				panic("row " + row + " is off the grid")
			}
			cell := b.put(anyone(hab), 0, position(q, r))
			if a := strings.Index("BDSEF", x); a >= 0 {
				b.settle(a, cell)
			}
		}
	}
	return b
}

func TestCards(t *testing.T) {
	const A, B, C, D, E, F, G = cardA, cardB, cardC, cardD, cardE, cardF, cardG
	for _, c := range []struct {
		name   string
		animal int
		want   map[int]int
		hab    uint8
		rows   []string
	}{
		{"one pair of bears", Bear, map[int]int{A: 4, B: 0, C: 5, D: 5, E: 0, F: 0, G: 5}, Forest, []string{"B B . ."}},
		{"a pair off the forest", Bear, map[int]int{A: 4, G: 0}, River, []string{"B B"}},
		{"bears in ones, twos and threes", Bear, map[int]int{A: 4, B: 10, C: 2 + 5 + 8 + 3, D: 5 + 8, G: 5}, Forest,
			[]string{"B . B B . B B B"}},
		{"four bears", Bear, map[int]int{A: 0, B: 0, C: 0, D: 13}, Forest, []string{"B B", " B B"}},
		{"four pairs and a fifth", Bear, map[int]int{A: 27, G: 29, D: 25}, Forest, []string{"B B . B B . B B . B B . B B"}},
		{"lone bears at the edge", Bear, map[int]int{E: 6}, Forest, []string{"B . B"}},
		{"a lone bear inside", Bear, map[int]int{E: 0, C: 2}, Forest, []string{" . .", ". B .", " . ."}},
		{"three bears with every neighbour", Bear, map[int]int{F: 12, B: 10}, Forest, []string{"S B B B F", " . D E"}},
		{"three bears without a fox", Bear, map[int]int{F: 0}, Forest, []string{"S B B B .", " . D E"}},

		{"one deer", Deer, map[int]int{A: 2, B: 2, C: 2, D: 2, E: 0, F: 0, G: 3}, Tundra, []string{"D ."}},
		{"a deer off the tundra", Deer, map[int]int{B: 2, G: 0}, River, []string{"D ."}},
		{"a line of five", Deer, map[int]int{A: 15, B: 12, C: 14, D: 12, E: 0, F: 0, G: 15}, Tundra, []string{"D D D D D"}},
		{"a diamond", Deer, map[int]int{A: 10, B: 13, C: 10, F: 13 - 1, G: 14}, Tundra, []string{"D D", " D D"}},
		{"a triangle", Deer, map[int]int{A: 7, B: 9, D: 7, F: 13, G: 10}, Tundra, []string{"D D", " D"}},
		{"a triangle with neighbours", Deer, map[int]int{F: 10}, Tundra, []string{" D S", "D D S", " E"}},
		{"a ring", Deer, map[int]int{A: 15, C: 18, D: 21, E: 21}, Tundra, []string{" D D", "D . D", " D D"}},
		{"half a ring", Deer, map[int]int{D: 8, E: 10, A: 7}, Tundra, []string{" D D", "- - D"}},
		{"four of a ring", Deer, map[int]int{D: 12, E: 10}, Tundra, []string{" D D", "D - D"}},
		{"nine deer", Deer, map[int]int{C: 28}, Tundra, []string{"D D D D D D D D D"}},

		{"one salmon", Salmon, map[int]int{A: 2, B: 2, C: 0, D: 0, E: 2, F: 1, G: 3}, River, []string{"S ."}},
		{"a run of three", Salmon, map[int]int{A: 8, B: 9, C: 10, D: 3 + 2, E: 0, F: 7 + 1, G: 7}, Tundra, []string{"S S S B", " F"}},
		{"a zigzag of four", Salmon, map[int]int{A: 12, C: 12, E: 13, G: 14}, River, []string{"- - S S", " S S"}},
		{"a crossing is no run", Salmon, map[int]int{A: 0, B: 0, C: 0, D: 0, E: 0, F: 0, G: 0}, River, []string{"S S S", " S"}},
		{"a triangle is a run", Salmon, map[int]int{A: 8, E: 0}, River, []string{"S S", " S"}},
		{"eight in a row", Salmon, map[int]int{A: 25, B: 17, C: 15, F: 22, G: 14 + 8}, River, []string{"S S S S S S S S"}},

		{"eagles apart", Eagle, map[int]int{A: 5, B: 5, C: 3, D: 4, E: 7, F: 0, G: 0}, River, []string{"E B E"}},
		{"eagles side by side", Eagle, map[int]int{A: 0, B: 0, C: 0, D: 0, E: 0, G: 0}, River, []string{"E E"}},
		{"three in a row, each blocking", Eagle, map[int]int{A: 8, B: 9, C: 6, D: 4, E: 0}, River, []string{"E B E B E"}},
		{"many animals between", Eagle, map[int]int{D: 9}, River, []string{"E B D S E"}},
		{"in sight of a fox", Eagle, map[int]int{F: 2}, River, []string{"E . F"}},
		{"beside a fox", Eagle, map[int]int{F: 0}, River, []string{"E F F"}},

		{"a fox with pairs", Fox, map[int]int{A: 3, B: 7, C: 2, E: 4, F: 0, G: 1}, River, []string{" B B", "S F S", " E E"}},
		{"a fox with two kinds", Fox, map[int]int{F: 4, C: 2}, River, []string{" B B", "S F ."}},
		{"a pair of foxes", Fox, map[int]int{D: 11}, River, []string{" S S B", "E F F B", " D D E"}},
		{"a lone fox makes no pair", Fox, map[int]int{D: 0}, River, []string{" S S", ". F ."}},
	} {
		b := picture(c.hab, c.rows...)
		for card, want := range c.want {
			if got := b.animalScore(c.animal, card); got != want {
				t.Errorf("%s, card %c: %d points, want %d", c.name, 'A'+card, got, want)
			}
		}
	}

	// Eagles look across holes in the landscape.
	b := picture(River, "E - - E", " . . .")
	if got := b.animalScore(Eagle, cardC); got != 3 {
		t.Errorf("across a gap: %d", got)
	}
	// Each fox scores: this one sees all five kinds, its friend two.
	b = picture(River, " B D", "S F E", " F -")
	if got := b.animalScore(Fox, cardA); got != 5+2 {
		t.Errorf("fox among five kinds: %d", got)
	}
	// Three habitats between two eagles, and only two.
	b = &board{}
	b.settle(Eagle, b.put(anyone(River), 0, position(0, 0)))
	b.put(anyone(Forest, Volcano), 0, position(1, 0))
	b.put(anyone(Tundra), 0, position(2, 0))
	b.settle(Eagle, b.put(anyone(River), 0, position(3, 0)))
	if got := b.animalScore(Eagle, cardG); got != 7 {
		t.Errorf("three habitats between eagles: %d", got)
	}
	// Family and intermediate cards.
	b = picture(River, "B . B B . B B B . B B B B")
	if f, m := b.animalScore(Bear, cardFamily), b.animalScore(Bear, cardMiddle); f != 2+5+9+9 || m != 5+8+12 {
		t.Errorf("family %d, intermediate %d", f, m)
	}
}

func TestLandmarks(t *testing.T) {
	// Two forests of three and two tiles, apart, and one of a single tile.
	b := &board{}
	for h := range b.mark {
		b.mark[h] = none
	}
	row := func(r int, habs string, animals string) {
		for i, h := range habs {
			c := b.put(anyone(uint8(strings.IndexRune("VFTSR", h))), 0, position(i, r))
			if a := strings.IndexByte("BDSEF", animals[i]); a >= 0 {
				b.settle(a, c)
			}
		}
	}
	row(0, "FFFRFFRF", "BBE.FD.S")
	b.key = 1<<0 | 1<<1 | 1<<2 | 1<<3 | 1<<4
	want := map[int]int{
		markOne1: 2, markOne2: 1, markOne3: 1, markTwo: 1 + 1, markKinds: 2, markKeys: 6, markAll: 3, markWide: 4,
		markJoin: 0, markPlus: 0, markFew: 3, markFlat: 3, markPairs: 1, markLarge: 0,
	}
	for card, n := range want {
		if got := b.markScore(Forest, card); got != n {
			t.Errorf("landmark %c: %d, want %d", 'A'+card, got, n)
		}
	}
	if a, b, c := b.habitat(Forest, none), b.habitat(Forest, markJoin), b.habitat(Forest, markPlus); a != 3 || b != 5 || c != 5 {
		t.Errorf("corridors %d, joined %d, longer %d", a, b, c)
	}
	// The extra card is another one on every habitat.
	b = &board{}
	for h := range b.mark {
		b.mark[h] = none
	}
	row(0, "VVVTTTRRRFRR", "B.DB..S..EF.")
	b.mark[Volcano], b.mark[Tundra] = 1, 4
	for h, n := range [Habitats]int{Volcano: 2, Forest: 0, Tundra: 3, Spring: 4, River: 1} {
		if got := b.markScore(h, markGift); got != n {
			t.Errorf("extra card of %s: %d, want %d", habitatNames[h], got, n)
		}
	}
	// The unnatural kinds of card D are the ones cards A to C leave out.
	for h := range markAnimals {
		if mask(markAnimals[h][:3]...) != mask(natives[h][:]...) {
			t.Errorf("landmarks of %s", habitatNames[h])
		}
		if mask(markAnimals[h][:]...) != 1<<Animals-1 {
			t.Errorf("landmarks of %s miss an animal", habitatNames[h])
		}
	}
}

func TestMajority(t *testing.T) {
	for _, c := range []struct{ sizes, bonus []int }{
		{[]int{7}, []int{2}}, {[]int{6}, []int{0}},
		{[]int{5, 3}, []int{2, 0}}, {[]int{4, 4}, []int{1, 1}},
		{[]int{5, 4, 3}, []int{3, 1, 0}}, {[]int{5, 5, 4}, []int{2, 2, 0}}, {[]int{5, 5, 5}, []int{1, 1, 1}},
		{[]int{5, 4, 4}, []int{3, 0, 0}}, {[]int{4, 4, 4, 4, 2}, []int{1, 1, 1, 1, 0}}, {[]int{3, 6, 5, 5, 1, 1}, []int{0, 3, 0, 0, 0, 0}},
	} {
		s := make([]Score, len(c.sizes))
		for i, n := range c.sizes {
			s[i].Habitats[River] = n
		}
		addMajority(s)
		for i, n := range c.bonus {
			if s[i].Bonus[River] != n {
				t.Errorf("%v: player %d gets %d, want %d", c.sizes, i, s[i].Bonus[River], n)
			}
		}
	}
}

func TestTiles(t *testing.T) {
	if len(allTiles) != baseTiles+extraTiles {
		t.Fatalf("%d tiles", len(allTiles))
	}
	keys, homes := 0, [Animals]int{}
	for i, ti := range allTiles {
		if ti.key() {
			if keys++; i < baseTiles && len(ti.habs) != 1 {
				t.Error("a base keystone has one habitat")
			}
		}
		for a := range homes {
			homes[a] += int(ti.animals >> a & 1)
		}
		if i == baseTiles-1 && keys != 25 {
			t.Errorf("%d keystones in the base set", keys)
		}
	}
	if keys != 40 {
		t.Errorf("%d keystones", keys)
	}
	for _, n := range homes {
		if n < 53 || n > 55 {
			t.Errorf("uneven homes %v", homes)
		}
	}
}

// Undoing a tile or an animal leaves no trace.
func TestUndo(t *testing.T) {
	b := newBoard(&starters[3])
	b.settle(Salmon, 0)
	before := *b
	cell := b.put(allTiles[40], 2, position(1, 0))
	a := first(set(allTiles[40].animals))
	b.settle(a, cell)
	b.leave(a, cell)
	b.pop()
	b.pos[cell], b.tile[cell], b.rot[cell], b.near[cell] = 0, nil, 0, 0
	for h := range b.link {
		b.link[h][cell] = 0
	}
	if *b != before {
		t.Error("the landscape changed")
	}
}

func act(t *testing.T, g *Game, id, kind string, payload any) error {
	t.Helper()
	raw, _ := json.Marshal(payload)
	_, err := g.ApplyAction(id, game.Action{Type: kind, Payload: raw})
	return err
}

func TestTurnRules(t *testing.T) {
	g, err := newWithSeed(table(2, game.BotEasy), 5, Options{Cards: CardsFirst})
	if err != nil {
		t.Fatal(err)
	}
	p := g.players[0]
	take := func(tile, animal int, l lay) error { return act(t, g, "p0", "take", takePayload{tile, animal, l}) }
	free := lay{Q: 1, R: 0}
	if act(t, g, "p1", "take", takePayload{0, 0, free}) == nil {
		t.Error("played out of turn")
	}
	if take(0, 1, free) == nil {
		t.Error("a mixed pair without a nature token")
	}
	for _, l := range []lay{{Q: 0, R: 0}, {Q: 5, R: 5}, {Q: 99, R: 0}, {Q: 1, R: 0, Rot: 6}} {
		if take(0, 0, l) == nil {
			t.Errorf("tile accepted at %+v", l)
		}
	}
	g.market[0].animal = Bear
	p.land.open[Bear] = 0
	if take(0, 0, lay{Q: 1, R: 0, Settle: &Spot{0, 0}}) == nil {
		t.Error("the animal moved in where it may not")
	}
	if take(0, 0, lay{Q: 1, R: 0, Mark: &Claim{0, 0}}) == nil {
		t.Error("a landmark without the expansion")
	}
	if p.land.n != 3 || g.cur != 0 || g.left != 40 {
		t.Fatal("a refused move changed something")
	}

	// Three alike may go once a turn.
	for i, a := range []int8{Bear, Bear, Fox, Bear} {
		g.market[i].animal = a
	}
	if err := act(t, g, "p0", "wipe", nil); err != nil {
		t.Fatal(err)
	}
	for i, a := range []int8{Bear, Bear, Fox, Bear} {
		g.market[i].animal = a
	}
	if act(t, g, "p0", "wipe", nil) == nil {
		t.Error("wiped twice in a turn")
	}
	if act(t, g, "p0", "nature_wipe", map[string][]int{"slots": {1}}) == nil {
		t.Error("wiped without a nature token")
	}

	// A nature token buys a free choice; a keystone pays one back.
	p.nature = 1
	key := 0
	for m := p.land.key; m != 0; m &= m - 1 {
		key = first(m)
	}
	a := first(set(p.land.tile[key].animals))
	p.land.open[a] |= 1 << key
	g.market[2].animal = int8(a)
	at := spot(int(p.land.pos[key]))
	if err := take(0, 2, lay{Q: 1, R: 0, Settle: &at}); err != nil {
		t.Fatal(err)
	}
	if p.nature != 1 {
		t.Errorf("%d nature tokens, want 1 spent and 1 earned", p.nature)
	}
	if g.cur != 1 || g.wiped {
		t.Error("the turn did not pass on")
	}
}

// Four alike are replaced without asking.
func TestCrowd(t *testing.T) {
	g, _ := newWithSeed(table(2, game.BotEasy), 5, Options{})
	for i := range g.market {
		g.market[i].animal = Fox
	}
	g.crowd(nil)
	same := true
	for _, m := range g.market {
		same = same && m.animal == g.market[0].animal
	}
	if same {
		t.Error("still four alike")
	}
}

// Solo: the last pair leaves and the others move up.
func TestSlide(t *testing.T) {
	g, _ := newWithSeed(table(1, game.BotEasy), 5, Options{})
	for i, a := range []int8{Bear, Deer, Salmon, Eagle} {
		g.market[i].animal = a
	}
	old := g.market
	if err := act(t, g, "p0", "take", takePayload{1, 1, lay{Q: 1, R: 0}}); err != nil {
		t.Fatal(err)
	}
	if g.market[2] != old[0] || g.market[3] != old[2] {
		t.Error("the market did not slide")
	}
	if len(g.stack) != 43-6 {
		t.Errorf("%d tiles left", len(g.stack))
	}
}

func TestLandmarkClaim(t *testing.T) {
	g, _ := newWithSeed(table(2, game.BotEasy), 7, Options{Landmarks: true})
	if g.phase != PhaseKeystone || g.cur != 1 || len(g.keys) != 2 {
		t.Fatal("no keystones to choose from")
	}
	for i := 1; i >= 0; i-- {
		if err := act(t, g, g.players[i].ID, "keystone", map[string]int{"tile": 0, "q": 1, "r": 0}); err != nil {
			t.Fatal(err)
		}
	}
	if g.phase != PhasePlay || g.cur != 0 {
		t.Fatal("the game did not begin")
	}
	p := g.players[0]
	b := newBoard(&starters[3]) // a river on top
	p.land = b
	for i := 1; i < 4; i++ {
		b.put(anyone(River), 0, position(i, 0))
	}
	g.market[0].tile = anyone(River)
	card := int(g.offer[River][0])
	if act(t, g, "p0", "take", takePayload{0, 0, lay{Q: 4, R: 0, Mark: &Claim{Volcano, int(g.offer[Volcano][0])}}}) == nil {
		t.Error("a volcano landmark on a river")
	}
	here := &Spot{4, 0}
	if act(t, g, "p0", "take", takePayload{0, 0, lay{Q: 4, R: 0, Settle: here, Mark: &Claim{River, card}}}) == nil {
		t.Error("an animal moved in on the landmark")
	}
	if err := act(t, g, "p0", "take", takePayload{0, 0, lay{Q: 4, R: 0, Mark: &Claim{River, card}}}); err != nil {
		t.Fatal(err)
	}
	if p.marks[River] != int8(card) || len(g.offer[River]) != 1 || b.mark[River] != 6 {
		t.Error("the landmark is not there")
	}
	// Only one per habitat.
	g.cur = 0
	g.market[0].tile = anyone(River)
	if act(t, g, "p0", "take", takePayload{0, 0, lay{Q: 5, R: 0, Mark: &Claim{River, int(g.offer[River][0])}}}) == nil {
		t.Error("a second landmark on rivers")
	}
}

func TestFast(t *testing.T) {
	g, _ := newWithSeed(table(2, game.BotEasy), 9, Options{Fast: true})
	if g.left != 30 || len(g.players[0].supply) != 5 {
		t.Fatal("wrong setup")
	}
	extra := supplyPayload{0, lay{Q: 1, R: 0}}
	if act(t, g, "p0", "supply", extra) == nil {
		t.Error("an extra pair before the first turn")
	}
	if err := act(t, g, "p0", "take", takePayload{0, 0, lay{Q: 1, R: 0}}); err != nil {
		t.Fatal(err)
	}
	extra.Q = 2
	if err := act(t, g, "p0", "supply", extra); err != nil {
		t.Fatal(err)
	}
	extra.Q = 3
	if act(t, g, "p0", "supply", extra) == nil {
		t.Error("two extra pairs between turns")
	}
	if len(g.players[0].history) != 1 || g.cur != 1 {
		t.Error("the extra pair counted as a turn")
	}
}

func TestScenarios(t *testing.T) {
	for i, s := range scenarios {
		if strings.Trim(s.cards, "ABCDEFG") != "" || len(s.cards) != Animals {
			t.Errorf("scenario %d: cards %q", i+1, s.cards)
		}
		if s.landmarks() != (i >= 25) {
			t.Errorf("scenario %d: landmarks", i+1)
		}
		for _, o := range s.goals {
			if strings.Contains(o.text(), "%!") {
				t.Errorf("scenario %d: %s", i+1, o.text())
			}
			if o.kind == goalFull {
				full := map[int]string{Fox: "ABCEFG", Salmon: "ABCEFG", Deer: "CD"}[o.a]
				if !strings.Contains(full, s.cards[o.a:o.a+1]) {
					t.Errorf("scenario %d: no way to check %s", i+1, o.text())
				}
			}
		}
	}
	ring := picture(Tundra, " D D", "D . D", " D D")
	if n := ring.full(Deer, cardD); n != 1 {
		t.Errorf("%d closed rings", n)
	}
	b := picture(River, "F D . E E")
	met := func(g goal) bool { return g.met(b, &[Animals]int{}, &Score{}) }
	if met(goal{goalApart, 0, Fox, Deer}) || !met(goal{goalApart, 0, Fox, Eagle}) {
		t.Error("apart")
	}
	if !met(goal{goalBeside, 0, Fox, Deer}) || met(goal{goalBeside, 0, Eagle, Deer}) {
		t.Error("beside")
	}
	if met(goal{goalOff, 0, Fox, River}) || !met(goal{goalOff, 0, Fox, Forest}) {
		t.Error("off")
	}
	b.put(anyone(Forest), 0, position(5, 0))
	if met(goal{goalNoTouch, 0, River, Forest}) || !met(goal{goalNoTouch, 0, River, Volcano}) {
		t.Error("touch")
	}
}

// The rulebook: 20 tiles per player and 3 more, 43 when alone, and a keystone
// each with landmarks.
func TestTileCount(t *testing.T) {
	for n := 1; n <= MaxPlayers; n++ {
		for _, o := range []Options{{}, {Landmarks: true}, {Fast: true}, {Landmarks: true, Fast: true}} {
			g, err := newWithSeed(table(n, game.BotEasy), int64(n), o)
			if err != nil {
				t.Fatal(err)
			}
			got := len(g.stack) + Market + len(g.keys)
			for _, p := range g.players {
				got += len(p.supply)
			}
			want := 20*max(2, n) + 3
			if o.Landmarks {
				want += n
			}
			if got != want {
				t.Errorf("%d players, %+v: %d tiles, want %d", n, o, got, want)
			}
		}
	}
}
