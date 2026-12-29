package mancala

import (
	"encoding/json"
	mrand "math/rand"

	"webboardgames/internal/game"
)

// The bots look ahead with alpha-beta and differ in how far. Easy often plays
// anything and else what gains most now.
//
// The search follows Irving, Donkers and Uiterwijk, "Solving Kalah" (ICGA
// Journal 23(3), 2000): iterative deepening; a table of positions that leaves
// the stores out, because stones in them never come back; moves ordered by that
// table, then second turns, captures and right to left; and a cut wherever the
// stones left cannot change the result. A line that is not played out counts
// the difference of the stores. Counting the stones on each side as well, or
// not letting second turns use up depth, played no better or worse.
const (
	normalDepth = 3
	maxDepth    = 60
	hardNodes   = 300_000
	tipNodes    = 25_000
	easyRandom  = 0.35

	inf = 1000
)

const (
	exactly = iota
	atLeast
	atMost
	done = 100 // depth of a value that will not change by looking further
)

type entry struct {
	key   uint64
	value int16
	depth int8
	kind  int8
	pit   int8
}

type search struct {
	nodes, limit int
	stopped      bool
	cut          bool // some line was not played out
	table        []entry
}

func newSearch(nodes int) *search {
	size := 1 << 10
	for size < nodes/8 && size < 1<<16 {
		size *= 2
	}
	return &search{limit: nodes, table: make([]entry, size)}
}

// key packs the pits and who is to move; false for the rare board with a pit
// too full for that.
func (b *board) key(seat int) (uint64, bool) {
	k := uint64(seat) + 2 // never 0
	for s := 0; s < 2; s++ {
		for p := 0; p < Pits; p++ {
			n := b[spot(s, p)]
			if n > 31 {
				return 0, false
			}
			k = k<<5 | uint64(n)
		}
	}
	return k, true
}

// best is how many more stones than the other seat can still win from here.
func (s *search) best(b *board, seat, depth, alpha, beta int) int {
	if s.nodes++; s.nodes > s.limit {
		s.stopped = true
	}
	if depth <= 0 || s.stopped {
		s.cut = true
		return 0
	}
	most := total - int(b[store(0)]) - int(b[store(1)])
	if most <= alpha {
		return most
	}
	if -most >= beta {
		return -most
	}

	key, ok := b.key(seat)
	var e *entry
	hint := -1
	if ok {
		e = &s.table[(key*0x9E3779B97F4A7C15)>>32&uint64(len(s.table)-1)]
		if e.key == key {
			hint = int(e.pit)
			if int(e.depth) >= depth {
				v := int(e.value)
				if e.kind == exactly || e.kind == atLeast && v >= beta || e.kind == atMost && v <= alpha {
					s.cut = s.cut || e.depth != done
					return v
				}
			}
		}
	}
	before := s.cut
	s.cut = false
	low, top, pick := alpha, -inf, 0
	var order [Pits]int
	for _, pit := range order[:s.order(b, seat, hint, &order)] {
		if v := s.after(b, seat, pit, depth, alpha, beta); v > top {
			top, pick = v, pit
		}
		if alpha = max(alpha, top); alpha >= beta {
			break
		}
	}
	if ok && !s.stopped {
		*e = entry{key: key, value: int16(top), depth: int8(depth), pit: int8(pick)}
		if !s.cut {
			e.depth = done
		}
		if top >= beta {
			e.kind = atLeast
		} else if top <= low {
			e.kind = atMost
		}
	}
	s.cut = s.cut || before
	return top
}

// order lists the pits to try, the most promising first.
func (s *search) order(b *board, seat, hint int, out *[Pits]int) int {
	n := 0
	var rest, takes [Pits]int
	r, t := 0, 0
	if hint >= 0 {
		out[0], n = hint, 1
	}
	for pit := Pits - 1; pit >= 0; pit-- {
		stones := int(b[spot(seat, pit)])
		if stones == 0 || pit == hint {
			continue
		}
		to := pit + stones
		switch {
		case to == Pits:
			out[n] = pit
			n++
		case to < Pits && b[spot(seat, to)] == 0 && b[2*Pits-spot(seat, to)] > 0:
			takes[t] = pit
			t++
		default:
			rest[r] = pit
			r++
		}
	}
	n += copy(out[n:], takes[:t])
	return n + copy(out[n:], rest[:r])
}

// after is best for a move of seat.
func (s *search) after(b *board, seat, pit, depth, alpha, beta int) int {
	c := *b
	r, over := c.move(seat, pit)
	own, other := store(seat), store(1-seat)
	won := int(c[own]-b[own]) - int(c[other]-b[other])
	switch {
	case over:
		return won
	case r.Extra:
		return won + s.best(&c, seat, depth-1, alpha-won, beta-won)
	}
	return won - s.best(&c, 1-seat, depth-1, won-beta, won-alpha)
}

func legal(b board, seat int) []int {
	var out []int
	for pit := Pits - 1; pit >= 0; pit-- {
		if b[spot(seat, pit)] > 0 {
			out = append(out, pit)
		}
	}
	return out
}

// think looks deeper and deeper until it has seen `nodes` positions or reached
// the depth. With rng, equally good moves are picked at random.
func think(b board, seat, nodes, depth int, rng *mrand.Rand) int {
	return newSearch(nodes).think(b, seat, depth, rng)
}

func (s *search) think(b board, seat, depth int, rng *mrand.Rand) int {
	order := legal(b, seat)
	if rng != nil {
		rng.Shuffle(len(order), func(i, j int) { order[i], order[j] = order[j], order[i] })
	}
	for d := 1; d <= depth && len(order) > 1; d++ {
		s.cut = false
		at, top := 0, -inf
		for i, pit := range order {
			v := s.after(&b, seat, pit, d, top, inf)
			if s.stopped {
				return order[0] // the best of the last full depth
			}
			if v > top {
				at, top = i, v
			}
		}
		pit := order[at]
		copy(order[1:at+1], order[:at])
		order[0] = pit
		if !s.cut {
			break
		}
	}
	return order[0]
}

func pick(b board, seat int, level string, rng *mrand.Rand) int {
	switch level {
	case game.BotHard:
		return think(b, seat, hardNodes, maxDepth, rng)
	case game.BotNormal:
		return think(b, seat, hardNodes, normalDepth, rng)
	}
	if rng.Float64() < easyRandom {
		can := legal(b, seat)
		return can[rng.Intn(len(can))]
	}
	return think(b, seat, hardNodes, 1, rng)
}

func sowAction(pit int) game.Action {
	raw, _ := json.Marshal(map[string]int{"pit": pit})
	return game.Action{Type: "sow", Payload: raw}
}

// BotAction implements game.Game.
func (g *Game) BotAction(playerID string) (game.Action, bool) {
	if f := g.PrepareBot(playerID); f != nil {
		return f()
	}
	return game.Action{}, false
}

// PrepareBot implements game.BotThinker.
func (g *Game) PrepareBot(playerID string) func() (game.Action, bool) {
	s := g.seatOf(playerID)
	if s < 0 || g.done || s != g.turn {
		return nil
	}
	b, level, rng := g.board, g.p[s].Level, mrand.New(mrand.NewSource(g.rng.Int63()))
	return func() (game.Action, bool) { return sowAction(pick(b, s, level, rng)), true }
}

// TimeoutAction implements game.TimeoutHandler: a normal move for people.
func (g *Game) TimeoutAction(playerID string) (game.Action, bool) { return g.BotAction(playerID) }
