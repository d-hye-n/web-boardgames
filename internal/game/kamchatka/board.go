package kamchatka

import "math/bits"

// Tiles are pointy-top hexagons in axial coordinates. Edge and direction d
// count anticlockwise from the east: E, NE, NW, W, SW, SE.
const (
	side     = 64 // coordinates run from -32 to 31
	maxCells = 32 // 3 starters, 1 keystone, 20 turns: 24 at most
)

var (
	step = [6]int{1, 1 - side, -side, -1, side - 1, side} // position offsets
	dq   = [6]int{1, 1, 0, -1, -1, 0}
	dr   = [6]int{0, -1, -1, 0, 1, 1}
)

func position(q, r int) int { return (r+side/2)*side + q + side/2 }

func coords(pos int) (q, r int) { return pos%side - side/2, pos/side - side/2 }

// set is a set of a board's cells, by index.
type set = uint32

func first(s set) int { return bits.TrailingZeros32(s) }
func count(s set) int { return bits.OnesCount32(s) }

// board is one player's landscape. Cells are numbered in the order they were
// laid, so every question about it is a matter of a few set operations: bots
// score thousands of them for one move.
type board struct {
	n    int
	at   [side * side]int8 // cell index + 1; 0 = no tile
	pos  [maxCells]int16
	tile [maxCells]*tile
	rot  [maxCells]uint8

	near [maxCells]set           // neighbouring cells
	link [Habitats][maxCells]set // neighbours joined through a habitat
	has  [Habitats]set           // tiles showing a habitat
	key  set                     // keystones
	on   [Animals]set            // where each animal lives
	open [Animals]set            // free tiles an animal could move to
	mark [Habitats]int8          // the cell of each landmark, or none
}

func newBoard(start *[3]*tile) *board {
	b := &board{}
	for h := range b.mark {
		b.mark[h] = none
	}
	b.put(start[0], 0, position(0, 0))
	b.put(start[1], 1, position(-1, 1))
	b.put(start[2], 1, position(0, 1))
	return b
}

// canPut reports whether a tile may be laid there: free, and touching another.
func (b *board) canPut(pos int) bool {
	if b.at[pos] != 0 {
		return false
	}
	for _, s := range step {
		if b.at[pos+s] != 0 {
			return true
		}
	}
	return false
}

// put lays a tile and returns its cell.
func (b *board) put(t *tile, rot, pos int) int {
	i := b.n
	bit := set(1) << i
	b.n++
	b.at[pos] = int8(i + 1)
	b.pos[i], b.tile[i], b.rot[i] = int16(pos), t, uint8(rot)
	b.near[i] = 0
	for h := range b.link {
		b.link[h][i] = 0
	}
	for d, s := range step {
		j := int(b.at[pos+s]) - 1
		if j < 0 {
			continue
		}
		b.near[i] |= 1 << j
		b.near[j] |= bit
		if h := t.edge(d, rot); h == b.tile[j].edge((d+3)%6, int(b.rot[j])) {
			b.link[h][i] |= 1 << j
			b.link[h][j] |= bit
		}
	}
	for _, h := range t.habs {
		b.has[h] |= bit
	}
	for a := range b.open {
		if t.animals>>a&1 != 0 {
			b.open[a] |= bit
		}
	}
	if t.key() {
		b.key |= bit
	}
	return i
}

// pop takes back the last tile, which must be empty.
func (b *board) pop() {
	b.n--
	i, off := b.n, ^(set(1) << b.n)
	for m := b.near[i]; m != 0; m &= m - 1 {
		j := first(m)
		b.near[j] &= off
		for h := range b.link {
			b.link[h][j] &= off
		}
	}
	for h := range b.has {
		b.has[h] &= off
	}
	for a := range b.open {
		b.open[a] &= off
	}
	b.key &= off
	b.at[b.pos[i]] = 0
}

// settle moves an animal in; it must be allowed to (see open).
func (b *board) settle(animal, cell int) {
	b.on[animal] |= 1 << cell
	b.block(cell)
}

func (b *board) block(cell int) {
	for a := range b.open {
		b.open[a] &^= 1 << cell
	}
}

// leave undoes settle.
func (b *board) leave(animal, cell int) {
	b.on[animal] &^= 1 << cell
	for a := range b.open {
		if b.tile[cell].animals>>a&1 != 0 {
			b.open[a] |= 1 << cell
		}
	}
}

// taken is every cell with an animal.
func (b *board) taken() (s set) {
	for _, m := range b.on {
		s |= m
	}
	return s
}

// flood is the part of within that hangs together with cell.
func flood(cell int, within set, near *[maxCells]set) set {
	out := set(1) << cell
	for todo := out; todo != 0; {
		add := near[first(todo)] & within &^ out
		todo = todo&(todo-1) | add
		out |= add
	}
	return out
}

// around is every neighbour of a group outside it.
func (b *board) around(group set) (s set) {
	for m := group; m != 0; m &= m - 1 {
		s |= b.near[first(m)]
	}
	return s &^ group
}

// corridor is the connected area of a habitat a cell belongs to.
func (b *board) corridor(h, cell int) set { return flood(cell, b.has[h], &b.link[h]) }

// corridors lists the sizes of the two largest areas of a habitat, how many
// there are, how many of two tiles or more, and the cells of every largest one.
func (b *board) corridors(h int) (big, second, all, wide int, largest []set) {
	for left := b.has[h]; left != 0; {
		c := b.corridor(h, first(left))
		left &^= c
		n := count(c)
		all++
		if n > 1 {
			wide++
		}
		switch {
		case n > big:
			big, second, largest = n, big, append(largest[:0], c)
		case n == big:
			second, largest = n, append(largest, c)
		case n > second:
			second = n
		}
	}
	return
}

// largest is the size of the largest area of a habitat.
func (b *board) largest(h int) int {
	big := 0
	for left := b.has[h]; left != 0; {
		c := b.corridor(h, first(left))
		left &^= c
		big = max(big, count(c))
	}
	return big
}

// aligned gives the straight line from one cell to another: the direction and
// the number of steps, or 0 steps when they are not on a line.
func (b *board) aligned(i, j int) (d, steps int) {
	q1, r1 := coords(int(b.pos[i]))
	q2, r2 := coords(int(b.pos[j]))
	q, r := q2-q1, r2-r1
	switch {
	case r == 0 && q > 0:
		return 0, q
	case q == -r && q > 0:
		return 1, q
	case q == 0 && r < 0:
		return 2, -r
	case r == 0 && q < 0:
		return 3, -q
	case q == -r && q < 0:
		return 4, r
	case q == 0 && r > 0:
		return 5, r
	}
	return 0, 0
}

// between is the tiles strictly between two aligned cells; gaps in the
// landscape are fine to look across.
func (b *board) between(i, j int) (cells set, line bool) {
	d, steps := b.aligned(i, j)
	if steps == 0 {
		return 0, false
	}
	pos := int(b.pos[i])
	for ; steps > 1; steps-- {
		pos += step[d]
		if c := b.at[pos]; c != 0 {
			cells |= 1 << (c - 1)
		}
	}
	return cells, true
}
