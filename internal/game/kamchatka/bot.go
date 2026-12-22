package kamchatka

import (
	"encoding/json"
	mrand "math/rand"
	"slices"
	"time"

	"webboardgames/internal/game"
)

// thinker is one player's side of the game as a bot sees it. The other
// players only matter through what is on offer.
type thinker struct {
	land    board
	cards   [Animals]int
	marks   [Habitats]int8
	nature  int
	offer   *[Habitats][]int8
	canMark bool

	// worth[a] is what animal a brings now, prospects included.
	worth [Animals]float64
}

func (g *Game) thinker(s int) *thinker {
	p := g.players[s]
	return &thinker{land: *p.land, cards: g.cards, marks: p.marks, nature: p.nature,
		offer: &g.offer, canMark: g.opts.Landmarks}
}

// option is one way to play a pair.
type option struct {
	tile, animal int // slots
	pos, rot     int
	cell         int // of the animal: a cell index, the new tile included, or none
	mark, card   int // habitat and landmark card, or none
	value        float64
}

// touchy lists the animals whose points also depend on other animals.
func (t *thinker) touchy() (out [Animals]bool) {
	out[Fox] = t.cards[Fox] != cardG && t.cards[Fox] < CardLetters
	out[Bear] = t.cards[Bear] == cardF
	out[Deer] = t.cards[Deer] == cardF
	out[Salmon] = t.cards[Salmon] == cardD || t.cards[Salmon] == cardF
	out[Eagle] = t.cards[Eagle] == cardD || t.cards[Eagle] == cardF
	return
}

// animal is an animal's points plus what is likely still to come; faith runs
// from 1 early on to 0 on the last turn.
func (t *thinker) animal(a int, faith float64) float64 {
	return float64(t.land.animalScore(a, t.cards[a])) + faith*t.hope(a)
}

// hope guesses what unfinished groups will bring.
func (t *thinker) hope(a int) float64 {
	b, card := &t.land, t.cards[a]
	if b.on[a] == 0 {
		return 0
	}
	sum := 0.0
	groups := func(f func(g set, n int)) {
		for left := b.on[a]; left != 0; {
			g := flood(first(left), b.on[a], &b.near)
			left &^= g
			f(g, count(g))
		}
	}
	// room: somewhere next to the group another one could still go.
	room := func(g set) float64 {
		next := b.around(g)
		if next&b.open[a] != 0 {
			return 1
		}
		for m := g; m != 0; m &= m - 1 {
			if count(b.near[first(m)]) < 6 {
				return 0.8
			}
		}
		return 0.1
	}
	if card >= CardLetters {
		groups(func(g set, n int) {
			if n < 3 {
				sum += room(g) * float64(n)
			}
		})
		return sum
	}
	table := func(byCard [CardLetters][5]float64) {
		groups(func(g set, n int) { sum += room(g) * byCard[card][min(n, 5)-1] })
	}
	switch a {
	case Bear:
		table([CardLetters][5]float64{
			cardA: {2.5}, cardB: {2, 5.5}, cardC: {1, 1}, cardD: {1.5, 1, 2},
			cardE: {}, cardF: {1.5, 4}, cardG: {2.2},
		})
		if card == cardF {
			groups(func(g set, n int) {
				next, kinds := b.around(g), 0
				for o := Bear + 1; o < Animals; o++ {
					if b.on[o]&next != 0 {
						kinds++
					}
				}
				if n >= 2 && kinds < 4 || n == 2 {
					sum += 1.8 * float64(kinds)
				}
			})
		}
	case Deer:
		table([CardLetters][5]float64{
			cardA: {0.7, 1, 1}, cardB: {0.7, 1, 1}, cardC: {0.5, 0.7, 0.8, 1, 1},
			cardD: {0.7, 0.8, 1, 1, 2}, cardE: {2, 5}, cardF: {2, 6}, cardG: {0.7, 1, 1},
		})
	case Salmon:
		table([CardLetters][5]float64{
			cardA: {0.7, 1, 1.2, 1.2, 1.5}, cardB: {0.7, 2.5, 1.2, 3}, cardC: {2, 5.5, 1, 1.5},
			cardD: {1.5, 4.5, 1, 1, 1}, cardE: {0.7, 1.2, 1.5, 1.5, 1.5},
			cardF: {0.7, 1.5, 1.2, 1.2, 1.5}, cardG: {0.7, 1, 1, 1.5},
		})
	case Eagle:
		if card == cardA || card == cardC {
			return 0
		}
		lone := 0
		for m := b.on[Eagle]; m != 0; m &= m - 1 {
			i := first(m)
			if b.near[i]&b.on[Eagle] != 0 {
				continue
			}
			seen := false
			for o := b.on[Eagle] &^ (1 << i); o != 0 && !seen; o &= o - 1 {
				_, seen = b.sight(i, first(o))
			}
			if !seen {
				lone++
			}
		}
		return 1.5 * float64(lone)
	case Fox:
		for m := b.on[Fox]; m != 0; m &= m - 1 {
			i := first(m)
			next := b.near[i]
			free := float64(6 - count(next&b.taken()))
			switch card {
			case cardA, cardG:
				sum += 0.25 * free
			case cardB:
				for o := range b.on {
					if o != Fox && count(b.on[o]&next) == 1 {
						sum += min(1, 0.4*free)
					}
				}
			case cardC:
				sum += 0.25 * free
			case cardD:
				if next&b.on[Fox] == 0 {
					sum += 2
				} else {
					for o := range b.on {
						if o != Fox && count(b.on[o]&next) == 1 {
							sum += 0.4
						}
					}
				}
			case cardE:
				if free > 2 {
					sum += 0.4 * (6 - free)
				}
			case cardF:
				if b.fox(i, cardA) == 1 {
					sum += 1.5
				}
			}
		}
	}
	return sum
}

func (t *thinker) refresh(faith float64) {
	for a := range t.worth {
		t.worth[a] = t.animal(a, faith)
	}
}

// spots values every place an animal could go to, new tile excluded.
func (t *thinker) settleGain(a, cell int, touchy *[Animals]bool, faith float64) float64 {
	t.land.settle(a, cell)
	gain := t.animal(a, faith) - t.worth[a]
	for o := range t.worth {
		if o != a && touchy[o] {
			gain += t.animal(o, faith) - t.worth[o]
		}
	}
	t.land.leave(a, cell)
	if t.land.key>>cell&1 != 0 {
		gain += 1.3 // a nature token is a point, and a little freedom
	}
	return gain
}

// spread is what a player's habitats look like before a tile goes down: the
// corridor every cell belongs to.
type spread struct {
	part [Habitats][maxCells]set
	big  [Habitats]int
	open []int // free positions next to the landscape
}

func (t *thinker) spread(s *spread) {
	b := &t.land
	for h := 0; h < Habitats; h++ {
		s.big[h] = 0
		for left := b.has[h]; left != 0; {
			c := b.corridor(h, first(left))
			left &^= c
			for m := c; m != 0; m &= m - 1 {
				s.part[h][first(m)] = c
			}
			s.big[h] = max(s.big[h], count(c))
		}
	}
	s.open = s.open[:0]
	for i := 0; i < b.n; i++ {
		if count(b.near[i]) == 6 {
			continue
		}
		for _, d := range step {
			if p := int(b.pos[i]) + d; b.at[p] == 0 && !slices.Contains(s.open, p) {
				s.open = append(s.open, p)
			}
		}
	}
}

// laid is a place for a tile with its value.
type laid struct {
	pos, rot int
	value    float64
	long     [3]int // corridor lengths by the tile's habitats
}

// places ranks the ways to lay a tile, best first, at most keep of them.
func (t *thinker) places(ti *tile, s *spread, keep int, faith float64, out []laid) []laid {
	b := &t.land
	turns := 6
	if len(ti.habs) == 1 {
		turns = 1
	}
	out = out[:0]
	for _, pos := range s.open {
		var side6 [6]int8 // neighbour's habitat on each edge, or none
		var cell6 [6]int
		around := 0
		for d := range step {
			side6[d] = none
			if j := int(b.at[pos+step[d]]) - 1; j >= 0 {
				side6[d] = int8(b.tile[j].edge(d+3, int(b.rot[j])))
				cell6[d] = j
				around++
			}
		}
		for rot := 0; rot < turns; rot++ {
			var joined [3]set
			match := 0
			for d := range step {
				if side6[d] == none {
					continue
				}
				k := ((d - rot + 6) % 6) * len(ti.habs) / 6
				if h := int(ti.habs[k]); int(side6[d]) == h {
					joined[k] |= s.part[h][cell6[d]]
					match++
				}
			}
			l := laid{pos: pos, rot: rot}
			for k, h := range ti.habs {
				n := count(joined[k]) + 1
				l.long[k] = n
				if grown := n - s.big[h]; grown > 0 {
					l.value += float64(grown)
				} else {
					l.value += faith * 0.3 * float64(n) / float64(s.big[h]+1)
				}
			}
			l.value += faith * (0.12*float64(match) + 0.1*float64(around))
			// Keep the best few, sorted.
			if len(out) == keep && l.value <= out[keep-1].value {
				continue
			}
			i := len(out)
			if i < keep {
				out = append(out, l)
			} else {
				i--
			}
			for ; i > 0 && out[i-1].value < l.value; i-- {
				out[i] = out[i-1]
			}
			out[i] = l
		}
	}
	return out
}

// tileWorth is what a tile offers besides its corridors.
func tileWorth(ti *tile, faith float64) float64 {
	if ti.key() {
		return 0.8 * faith
	}
	return 0.25 * faith * float64(count(set(ti.animals)))
}

// markValue guesses what a landmark card will have paid by the end.
func (t *thinker) markValue(h, card int, left float64) float64 {
	b := &t.land
	switch card {
	case markJoin:
		_, second, _, _, _ := b.corridors(h)
		return float64(second) + 0.03*left
	case markPlus:
		return 2.4
	case markGift:
		now := float64(b.markScore(h, card))
		switch h {
		case Volcano:
			return min(5, now+0.15*left)
		case Tundra:
			return 2.8
		case River:
			return now + 0.1*left
		}
		return 3.8
	case markFew:
		return max(0, float64(b.markScore(h, card))-0.12*left)
	case markFlat:
		return 3
	case markAll:
		return float64(b.markScore(h, card)) + 0.12*left
	case markKinds:
		return min(5, float64(b.markScore(h, card))+0.15*left)
	case markTwo:
		return float64(b.markScore(h, card)) + 0.2*left
	case markLarge:
		return min(5, float64(b.markScore(h, card))+0.1*left)
	default:
		return float64(b.markScore(h, card)) + 0.12*left
	}
}

// search holds the buffers of best.
type search struct {
	spread spread
	places [Market][]laid
	list   []option
}

// options lists good ways to play the market, the best first. With free the
// tile and the animal may come from different slots.
func (t *thinker) options(m *[Market]pair, free bool, keep, left int, sr *search) []option {
	faith := min(1, float64(left-1)/7)
	t.refresh(faith)
	touchy := t.touchy()
	t.spread(&sr.spread)
	b := &t.land

	// Animals: the best place on the landscape as it is.
	type home struct {
		cell int
		gain float64
	}
	var homes [Animals]home
	var known [Animals]bool
	find := func(a int) home {
		if !known[a] {
			known[a] = true
			homes[a] = home{none, 0}
			for o := b.open[a]; o != 0; o &= o - 1 {
				c := first(o)
				if g := t.settleGain(a, c, &touchy, faith); homes[a].cell == none && g > 0 || g > homes[a].gain {
					homes[a] = home{c, g}
				}
			}
		}
		return homes[a]
	}

	sr.list = sr.list[:0]
	for i := range m {
		ti := m[i].tile
		if ti == nil {
			continue
		}
		sr.places[i] = t.places(ti, &sr.spread, keep, faith, sr.places[i])
		base := tileWorth(ti, faith)
		for _, l := range sr.places[i] {
			cell := b.put(ti, l.rot, l.pos)
			// A landmark on the new tile: worth it when it beats moving in there.
			mark, card, markGain := none, none, 0.0
			if t.canMark {
				for k, h := range ti.habs {
					if l.long[k] < markFrom || t.marks[h] != none {
						continue
					}
					for _, c := range t.offer[h] {
						if v := t.markValue(int(h), int(c), float64(left-1)); v > markGain {
							mark, card, markGain = int(h), int(c), v
						}
					}
				}
				markGain -= 0.9 * faith // one home less
			}
			for j := range m {
				a := int(m[j].animal)
				if a == none || j != i && !free {
					continue
				}
				o := option{tile: i, animal: j, pos: l.pos, rot: l.rot, cell: none, mark: none, card: none, value: l.value + base}
				if j != i {
					o.value -= 1.3
				}
				old := homeOn(find, b, cell, a)
				o.cell = old.cell
				gain := old.gain
				if b.open[a]>>cell&1 != 0 {
					if g := t.settleGain(a, cell, &touchy, faith); g > gain {
						o.cell, gain = cell, g
					}
				}
				if mark != none && markGain > 0 && (o.cell != cell || markGain+old.gain > gain) {
					o.mark, o.card = mark, card
					if o.cell == cell {
						o.cell, gain = old.cell, old.gain
					}
					gain += markGain
				}
				o.value += gain
				sr.list = append(sr.list, o)
			}
			b.pop()
		}
	}
	slices.SortFunc(sr.list, func(x, y option) int {
		switch {
		case x.value > y.value:
			return -1
		case x.value < y.value:
			return 1
		}
		return 0
	})
	return sr.list
}

// homeOn asks find with the new tile hidden, so its answer holds for every
// place the tile could go.
func homeOn[H any](find func(int) H, b *board, cell, a int) H {
	open := b.open
	for i := range b.open {
		b.open[i] &^= 1 << cell
	}
	h := find(a)
	b.open = open
	return h
}

// play carries out an option.
func (t *thinker) play(m *[Market]pair, o option) {
	cell := t.land.put(m[o.tile].tile, o.rot, o.pos)
	if o.tile != o.animal {
		t.nature--
	}
	if o.mark != none {
		t.land.mark[o.mark] = int8(cell)
		t.land.block(cell)
		t.marks[o.mark] = int8(o.card)
		t.nature += giftNature(o.mark, o.card)
	}
	if o.cell != none {
		t.land.settle(int(m[o.animal].animal), o.cell)
		if t.land.key>>o.cell&1 != 0 {
			t.nature++
		}
	}
}

// ---- the bots ----

// skill is how well a bot plays.
type skill int

const (
	easy  skill = iota // looks at the points of this move, and not too closely
	quick              // the best move at first sight: tips and timeouts
	hard               // plays the rest of the game in its head
)

// easyBlur is how many points the easy bot misjudges a move by at most.
const easyBlur = 12

// Thinking time of the hard bot, and how it is spent.
var (
	hardTime    = 350 * time.Millisecond
	hardOptions = 10
	hardGames   = 60 // simulated games per option at most
)

// choice is what a bot does: an option, or new animals first.
type choice struct {
	option
	kind  string // take, wipe, nature_wipe
	slots []int
}

// unseen is what may still turn up, from a player's point of view.
type unseen struct {
	tiles []*tile
	bag   [Animals]int
}

func (g *Game) unseen() unseen {
	return unseen{append([]*tile(nil), g.stack...), g.bag}
}

func (u *unseen) animal(rng *mrand.Rand) int8 {
	total := 0
	for _, n := range u.bag {
		total += n
	}
	if total == 0 {
		return none
	}
	k := rng.Intn(total)
	for a, n := range u.bag {
		if k -= n; k < 0 {
			return int8(a)
		}
	}
	return none
}

// think picks a move for the player whose turn it is.
func (t *thinker) think(market [Market]pair, u unseen, left int, triple []int, how skill, until time.Time, rng *mrand.Rand) choice {
	var sr search
	best := choice{kind: "take"}
	if how == easy {
		top := -1e9
		for _, o := range t.options(&market, false, 3, 1, &sr) {
			if v := o.value + easyBlur*rng.Float64(); v > top {
				best.option, top = o, v
			}
		}
		return best
	}
	keep := 3
	if how == hard {
		keep = 6
	}
	free := t.nature > 0
	list := slices.Clone(t.options(&market, free, keep, left, &sr))
	best.option = list[0]

	// New animals: what would the market be worth on average?
	average := func(slots []int) float64 {
		sum := 0.0
		const tries = 6
		for i := 0; i < tries; i++ {
			m := market
			for _, s := range slots {
				m[s].animal = u.animal(rng)
			}
			sum += t.options(&m, free, 2, left, &sr)[0].value
		}
		return sum / tries
	}
	if triple != nil && average(triple) > best.value+0.3 {
		return choice{kind: "wipe"}
	}
	if t.nature > 0 && triple == nil {
		all := []int{0, 1, 2, 3}
		if average(all) > best.value+1.8 {
			return choice{kind: "nature_wipe", slots: all}
		}
	}
	if how == hard && left > 1 {
		best.option = t.simulate(&market, list, u, left, until, rng)
	}
	return best
}

// simulate plays the rest of the game many times after each of the best
// options, with quick moves, and takes the one that ends up best.
func (t *thinker) simulate(market *[Market]pair, list []option, u unseen, left int, until time.Time, rng *mrand.Rand) option {
	// At most three ways to play any one pair, so that the choice stays wide.
	var tried []option
	var per [Market][Market]int
	for _, o := range list {
		if per[o.tile][o.animal] < 3 && o.value > list[0].value-7 {
			per[o.tile][o.animal]++
			if tried = append(tried, o); len(tried) == hardOptions {
				break
			}
		}
	}
	if len(tried) == 1 {
		return tried[0]
	}
	after := make([]thinker, len(tried))
	for i, o := range tried {
		after[i] = *t
		after[i].play(market, o)
	}
	sums := make([]float64, len(tried))
	var sr search
	deals := make([][Market]pair, left-1)
	games := 0
	for ; games < hardGames && (games < 2 || time.Now().Before(until)); games++ {
		// Every option meets the same luck.
		for i := range deals {
			for j := range deals[i] {
				deals[i][j].animal = u.animal(rng)
				if len(u.tiles) > 0 {
					deals[i][j].tile = u.tiles[rng.Intn(len(u.tiles))]
				} else {
					deals[i][j].tile = market[j].tile
				}
			}
		}
		for i := range after {
			w := after[i]
			for k := range deals {
				w.play(&deals[k], w.options(&deals[k], w.nature > 1, 1, left-1-k, &sr)[0])
			}
			s := w.land.ownScore(&w.cards, &w.marks, w.nature)
			sums[i] += float64(s.Total)
		}
	}
	top := 0
	for i := range sums {
		// The first guess still counts for a little.
		if sums[i]/float64(games)+0.15*tried[i].value > sums[top]/float64(games)+0.15*tried[top].value {
			top = i
		}
	}
	return tried[top]
}

func spot(pos int) Spot {
	q, r := coords(pos)
	return Spot{q, r}
}

// lay turns an option into a request; land is the landscape before it.
func (o option) lay(land *board) lay {
	at := spot(o.pos)
	l := lay{Q: at.Q, R: at.R, Rot: o.rot}
	if o.cell != none {
		s := at
		if o.cell < land.n {
			s = spot(int(land.pos[o.cell]))
		}
		l.Settle = &s
	}
	if o.mark != none {
		l.Mark = &Claim{o.mark, o.card}
	}
	return l
}

func action(kind string, payload any) game.Action {
	raw, _ := json.Marshal(payload)
	return game.Action{Type: kind, Payload: raw}
}

// mover prepares a bot's move: quick to call, with the slow part in the
// function it returns.
func (g *Game) mover(s int, how skill) func() (game.Action, bool) {
	p := g.players[s]
	t, rng := g.thinker(s), mrand.New(mrand.NewSource(g.botRng.Int63()))
	land := *p.land
	if g.phase == PhaseKeystone {
		keys := slices.Clone(g.keys)
		return func() (game.Action, bool) {
			var sp spread
			t.spread(&sp)
			best, value, at := 0, -1.0, laid{}
			for i, k := range keys {
				if l := t.places(k, &sp, 1, 1, nil)[0]; l.value > value {
					best, value, at = i, l.value, l
				}
			}
			to := spot(at.pos)
			return action("keystone", map[string]int{"tile": best, "q": to.Q, "r": to.R, "rot": at.rot}), true
		}
	}
	left := (g.left + len(g.players) - 1) / len(g.players)
	market, u := g.market, g.unseen()
	if p.extra {
		// One of the player's own pairs goes down first.
		supply := slices.Clone(p.supply)
		return func() (game.Action, bool) {
			var m [Market]pair
			for i := range m {
				m[i] = pair{nil, none}
			}
			var sr search
			best, index := option{value: -1e9}, 0
			for i, q := range supply {
				m[0] = q
				if o := t.options(&m, false, 3, left+len(supply), &sr)[0]; o.value > best.value {
					best, index = o, i
				}
			}
			return action("supply", supplyPayload{index, best.lay(&land)}), true
		}
	}
	var triple []int
	if !g.wiped {
		triple = g.triple()
	}
	return func() (game.Action, bool) {
		c := t.think(market, u, left, triple, how, time.Now().Add(hardTime), rng)
		switch c.kind {
		case "wipe":
			return action("wipe", struct{}{}), true
		case "nature_wipe":
			return action("nature_wipe", map[string][]int{"slots": c.slots}), true
		}
		return action("take", takePayload{c.tile, c.animal, c.option.lay(&land)}), true
	}
}

// BotAction implements game.Game.
func (g *Game) BotAction(playerID string) (game.Action, bool) {
	s := g.seat(playerID)
	if s != g.cur || g.phase == PhaseDone {
		return game.Action{}, false
	}
	how := easy
	if g.players[s].Hard {
		how = quick
	}
	return g.mover(s, how)()
}

// PrepareBot implements game.BotThinker: the hard bot thinks for a while.
func (g *Game) PrepareBot(playerID string) func() (game.Action, bool) {
	s := g.seat(playerID)
	if s != g.cur || g.phase == PhaseDone || !g.players[s].Hard {
		return nil
	}
	return g.mover(s, hard)
}

// TimeoutAction implements game.TimeoutHandler: a quick sensible move.
func (g *Game) TimeoutAction(playerID string) (game.Action, bool) {
	return g.BotAction(playerID)
}

// Tip is the move the computer suggests.
type Tip struct {
	Kind   string `json:"kind"` // take, wipe, nature_wipe, keystone or supply
	Tile   int    `json:"tile"`
	Animal int    `json:"animal"`
	Index  int    `json:"index"`
	Slots  []int  `json:"slots,omitempty"` // nature_wipe
	lay
}

// tip suggests a move for a person's turn.
func (g *Game) tip(s int) *Tip {
	if g.hint != nil {
		return g.hint
	}
	act, ok := g.mover(s, quick)()
	if !ok {
		return nil
	}
	t := &Tip{Kind: act.Type}
	_ = json.Unmarshal(act.Payload, t)
	g.hint = t
	return t
}
