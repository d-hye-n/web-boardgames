package wallgo

import (
	"encoding/json"
	"math/bits"
	mrand "math/rand"
	"slices"

	"webboardgames/internal/game"
)

// The bots judge a position by who gets where first, counted in turns: walls
// and pieces are in the way. That is the idea behind good Amazons programs
// (Lieberum, "An Evaluation Function for the Game of Amazons", 2004), and
// "WallZero: Mastering the Game of WallGo with Strategic Analysis"
// (arXiv:2606.17847) found that what a player can reach is what matters most
// here too. On top of it is an alpha-beta search that looks deeper and deeper
// but only at the most promising moves of every position. With more than two
// players it expects the others to play against it.
//
// Easy looks one move ahead and is often careless, normal sees one answer,
// hard goes on until it has judged hardNodes positions.
const (
	hardNodes = 250_000
	tipNodes  = 12_000
	maxDepth  = 12
	width     = 22 // moves looked at more closely
	inf       = 1 << 20
	won       = 4000
)

// keepBreak is the worth of a wall break not used yet: a cell and a half or so.
// Without it the bots spend theirs in the first few moves.
var keepBreak = 150

// times is where a seat can be after so many turns, for every number of turns.
func (p *pos) times(seat int, out *[Cells + 1]uint64) (last int) {
	m, free := p.own[seat], ^p.occupied()
	out[0] = m
	for t := 1; ; t++ {
		k := m | p.spread(m)&free
		k |= p.spread(k) & free
		if out[t] = k; k == m {
			return t
		}
		m = k
	}
}

// shares is how much of the board each seat may expect, 100 for a cell.
func (p *pos) shares(out *[maxSeat]int) {
	var at [maxSeat][Cells + 1]uint64
	var last [maxSeat]int
	n, most := int(p.n), 0
	for s := 0; s < n; s++ {
		last[s] = p.times(s, &at[s])
		most = max(most, last[s])
	}
	get := func(s, t int) uint64 { return at[s][min(t, last[s])] }
	for s := 0; s < n; s++ {
		var first, well uint64
		var all uint64
		for t := 0; t <= most; t++ {
			var now, soon uint64
			for o := 0; o < n; o++ {
				if o != s {
					now |= get(o, t)
					soon |= get(o, t+1)
				}
			}
			mine := get(s, t)
			first |= mine &^ now
			well |= mine &^ soon
			all = now
		}
		alone := get(s, most) &^ all
		out[s] = 50*bits.OnesCount64(first) + 25*bits.OnesCount64(well|alone) + 25*bits.OnesCount64(alone)
	}
}

// judge is the worth of a position for the seat, and whether the match is over.
func (p *pos) judge(me int) (int, bool) {
	var v [maxSeat]int
	n := int(p.n)
	over := p.over()
	if over {
		for s := 0; s < n; s++ {
			all, largest := p.land(s)
			v[s] = 100*all + largest
		}
	} else {
		p.shares(&v)
		for s := 0; s < n; s++ {
			if p.mayBreak(s) {
				v[s] += keepBreak
			}
		}
	}
	top, sum := 0, 0
	for s := 0; s < n; s++ {
		if s != me {
			top = max(top, v[s])
			sum += v[s]
		}
	}
	if over {
		switch {
		case v[me] > top:
			return v[me] - top + won, true
		case v[me] < top:
			return v[me] - top - won, true
		}
		return 0, true
	}
	return v[me] - (top+sum/(n-1))/2, false
}

type child struct {
	pos  pos
	move move
	v    int32
	over bool
}

type search struct {
	me      int
	nodes   int
	limit   int
	stopped bool
	moves   [maxDepth + 1][]move
	kids    [maxDepth + 1][]child
}

// children are the moves of a position, the best first.
func (s *search) children(p *pos, depth int) []child {
	s.moves[depth] = p.moves(s.moves[depth][:0])
	kids := s.kids[depth][:0]
	for _, m := range s.moves[depth] {
		c := child{pos: *p, move: m}
		c.pos.do(m)
		v, over := c.pos.judge(s.me)
		c.v, c.over = int32(v), over
		kids = append(kids, c)
	}
	s.kids[depth] = kids
	s.nodes += len(kids)
	mine := int(p.turn) == s.me
	slices.SortStableFunc(kids, func(a, b child) int {
		if mine {
			return int(b.v - a.v)
		}
		return int(a.v - b.v)
	})
	return kids
}

// best is the worth of a position for s.me, looking depth moves ahead.
func (s *search) best(p *pos, depth, alpha, beta int) int {
	if s.nodes > s.limit {
		s.stopped = true
	}
	if s.stopped {
		return 0
	}
	for p.stuck() {
		p.turn = (p.turn + 1) % p.n
	}
	kids := s.children(p, depth)
	if depth == 1 {
		return int(kids[0].v)
	}
	mine := int(p.turn) == s.me
	top := inf
	if mine {
		top = -inf
	}
	for i := range kids[:min(len(kids), width)] {
		v := int(kids[i].v)
		if !kids[i].over {
			v = s.best(&kids[i].pos, depth-1, alpha, beta)
		}
		if mine {
			top = max(top, v)
			alpha = max(alpha, v)
		} else {
			top = min(top, v)
			beta = min(beta, v)
		}
		if alpha >= beta {
			break
		}
	}
	return top
}

// think picks a move for the seat to move.
func think(p pos, nodes, depth int, rng *mrand.Rand) move {
	s := &search{me: int(p.turn), limit: nodes}
	kids := slices.Clone(s.children(&p, 0))
	if rng != nil { // among moves that look the same, any
		rng.Shuffle(len(kids), func(i, j int) { kids[i], kids[j] = kids[j], kids[i] })
		slices.SortStableFunc(kids, func(a, b child) int { return int(b.v - a.v) })
	}
	kids = kids[:min(len(kids), 2*width)]
	for d := 1; d < depth && d <= maxDepth && len(kids) > 1; d++ {
		at, top := 0, -inf
		for i := range kids {
			v := int(kids[i].v)
			if !kids[i].over {
				q := kids[i].pos
				v = s.best(&q, d, top, inf)
			}
			if s.stopped {
				// Better than the last full depth only if the new best is known.
				return kids[at].move
			}
			if v > top {
				at, top = i, v
			}
		}
		k := kids[at]
		copy(kids[1:at+1], kids[:at])
		kids[0] = k
	}
	return kids[0].move
}

func pick(p pos, level string, rng *mrand.Rand) move {
	switch level {
	case game.BotHard:
		return think(p, hardNodes, maxDepth, rng)
	case game.BotNormal:
		return think(p, hardNodes, 2, rng)
	}
	// Easy: any of the moves that look fair at first sight.
	s := &search{me: int(p.turn)}
	kids := s.children(&p, 0)
	return kids[rng.Intn(1+len(kids)/6)].move
}

func (m move) action() game.Action {
	v := map[string]any{"to": m.to}
	kind := "place"
	if m.from < 0 {
		v["round"] = m.round
	} else {
		kind = "move"
		v["from"], v["wall"], v["break"] = m.from, m.wall, m.brk
	}
	raw, _ := json.Marshal(v)
	return game.Action{Type: kind, Payload: raw}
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
	if s < 0 || g.done || s != int(g.pos.turn) {
		return nil
	}
	p, level, rng := g.pos, g.p[s].Level, mrand.New(mrand.NewSource(g.rng.Int63()))
	return func() (game.Action, bool) { return pick(p, level, rng).action(), true }
}

// TimeoutAction implements game.TimeoutHandler: a normal move for people.
func (g *Game) TimeoutAction(playerID string) (game.Action, bool) { return g.BotAction(playerID) }
