package robots

// The solo par comes from an iterative-deepening A* search. Its heuristic is
// the number of slides a robot needs to reach the target when it may stop on
// any cell it passes and other robots are ignored: never more than the real
// count, so the first solution found is a shortest one. (Approach after the
// A*/IDA* solvers described in Lireer/ricochet-robot-solver; code is our own.)

// Move is one slide.
type Move struct {
	Robot int `json:"robot"`
	Dir   int `json:"dir"`
}

const (
	maxDepth     = 20
	unreachable  = 255
	solverBudget = 1_500_000 // node expansions; keeps a solo round start under a second
)

type solver struct {
	b      *Board
	n      int
	target int
	color  int // AnyColor: any robot
	h      [][Cells]uint8
	pos    []int
	occ    [Cells]bool
	tt     map[uint64]uint8
	nodes  int
	path   []Move
}

// solve returns a shortest solution, or nil if none is found within the budget.
func solve(b *Board, robots []int, t Target) []Move {
	s := &solver{b: b, n: len(robots), target: t.Cell, color: t.Color}
	s.pos = append([]int(nil), robots...)
	for _, p := range robots {
		s.occ[p] = true
	}
	s.h = make([][Cells]uint8, s.n)
	for c := 0; c < s.n; c++ {
		if t.Color == AnyColor || t.Color == c {
			s.h[c] = relaxedDistances(b, c, t.Cell)
		}
	}
	if s.goal() {
		return []Move{}
	}
	bound := s.heur()
	for bound <= maxDepth {
		s.tt = map[uint64]uint8{}
		next, found := s.search(0, bound)
		if found {
			return s.path
		}
		if s.nodes > solverBudget || next >= unreachable {
			return nil
		}
		bound = next
	}
	return nil
}

// relaxedDistances: slides from each cell to the target for one color, where
// a slide may stop on any cell it passes (reverse BFS from the target).
func relaxedDistances(b *Board, color, target int) [Cells]uint8 {
	var dist [Cells]uint8
	for i := range dist {
		dist[i] = unreachable
	}
	rev := make([][]int, Cells)
	none := func(int) bool { return false }
	for c := 0; c < Cells; c++ {
		if isCenter(c) {
			continue
		}
		for d := 0; d < 4; d++ {
			var path []int
			b.stop(c, color, d, none, &path)
			for _, v := range path {
				rev[v] = append(rev[v], c)
			}
		}
	}
	dist[target] = 0
	queue := []int{target}
	for len(queue) > 0 {
		v := queue[0]
		queue = queue[1:]
		for _, u := range rev[v] {
			if dist[u] == unreachable {
				dist[u] = dist[v] + 1
				queue = append(queue, u)
			}
		}
	}
	return dist
}

func (s *solver) goal() bool {
	if s.color != AnyColor {
		return s.pos[s.color] == s.target
	}
	for _, p := range s.pos {
		if p == s.target {
			return true
		}
	}
	return false
}

func (s *solver) heur() int {
	if s.color != AnyColor {
		return int(s.h[s.color][s.pos[s.color]])
	}
	best := unreachable
	for c, p := range s.pos {
		if v := int(s.h[c][p]); v < best {
			best = v
		}
	}
	return best
}

func (s *solver) key() uint64 {
	var k uint64
	for _, p := range s.pos {
		k = k<<8 | uint64(p)
	}
	return k
}

// search returns (smallest f over the bound, found).
func (s *solver) search(g, bound int) (int, bool) {
	h := s.heur()
	if h >= unreachable {
		return unreachable, false
	}
	if f := g + h; f > bound {
		return f, false
	}
	if s.goal() {
		return g, true
	}
	s.nodes++
	if s.nodes > solverBudget {
		return unreachable, false
	}
	k := s.key()
	if seen, ok := s.tt[k]; ok && int(seen) <= g {
		return unreachable, false
	}
	s.tt[k] = uint8(g)
	occupied := func(c int) bool { return s.occ[c] }
	min := unreachable
	for r := 0; r < s.n; r++ {
		from := s.pos[r]
		for d := 0; d < 4; d++ {
			s.occ[from] = false // a diagonal may route the robot back over its start
			to := s.b.stop(from, r, d, occupied, nil)
			if to < 0 {
				s.occ[from] = true
				continue
			}
			s.occ[to] = true
			s.pos[r] = to
			s.path = append(s.path, Move{Robot: r, Dir: d})
			t, found := s.search(g+1, bound)
			if found {
				return t, true
			}
			s.path = s.path[:len(s.path)-1]
			s.pos[r] = from
			s.occ[to], s.occ[from] = false, true
			if t < min {
				min = t
			}
			if s.nodes > solverBudget {
				return unreachable, false
			}
		}
	}
	return min, false
}

// solvableWithin reports whether the target can be reached in at most depth
// slides: a plain depth-limited search (5 robots × 4 directions, so depth 2 is
// a few hundred positions), used to keep trivial rounds out of the deck.
func solvableWithin(b *Board, robots []int, t Target, depth int) bool {
	pos := append([]int(nil), robots...)
	var rec func(d int) bool
	rec = func(d int) bool {
		for r, p := range pos {
			if p == t.Cell && (t.Color == AnyColor || t.Color == r) {
				return true
			}
		}
		if d == 0 {
			return false
		}
		for r := range pos {
			from := pos[r]
			occupied := func(c int) bool {
				for o, q := range pos {
					if o != r && q == c {
						return true
					}
				}
				return false
			}
			for dir := 0; dir < 4; dir++ {
				to := b.stop(from, r, dir, occupied, nil)
				if to < 0 || to == from {
					continue
				}
				pos[r] = to
				ok := rec(d - 1)
				pos[r] = from
				if ok {
					return true
				}
			}
		}
		return false
	}
	return rec(depth)
}
