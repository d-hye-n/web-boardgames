package wallgo

import "math/bits"

// The board is 7x7, cell = row*7 + column from the top left, and everything on
// it is a set of bits. A wall lies east or south of a cell; the edge of the
// board counts as walls that are always there.
const (
	Size    = 7
	Cells   = Size * Size
	maxSeat = 4

	full = uint64(1)<<Cells - 1
)

// Sides of a cell, clockwise.
const (
	North = iota
	East
	South
	West
)

var edgeE, edgeS = func() (e, s uint64) {
	for i := 0; i < Size; i++ {
		e |= 1 << (i*Size + Size - 1)
		s |= 1 << ((Size-1)*Size + i)
	}
	return
}()

// wall numbers the walls: the one east of cell c is c, the one south of it is
// Cells+c.
type wall int8

const noWall = wall(-1)

// wallAt is the wall on a side of a cell; false on the edge of the board.
func wallAt(c, side int) (wall, bool) {
	switch side {
	case North:
		return wall(Cells + c - Size), c >= Size
	case East:
		return wall(c), c%Size < Size-1
	case South:
		return wall(Cells + c), c < Cells-Size
	}
	return wall(c - 1), c%Size > 0
}

// next is the cell on that side, which must be on the board.
func next(c, side int) int {
	return c + [4]int{-Size, 1, Size, -1}[side]
}

// pos is a position. It is small, has no pointers and is copied for every move.
type pos struct {
	e, s   uint64 // walls
	own    [maxSeat]uint64
	square uint64 // pieces that go straight (shape rules)
	round  uint64 // pieces that turn (shape rules)
	placed int8   // pieces placed, not counting those the match starts with
	total  int8   // pieces to place
	n      int8   // seats
	turn   int8
	breaks uint8 // seats that may still break a wall
}

func (p *pos) occupied() uint64 { return p.own[0] | p.own[1] | p.own[2] | p.own[3] }

func (p *pos) has(w wall) bool {
	if w < Cells {
		return p.e>>uint(w)&1 != 0
	}
	return p.s>>uint(w-Cells)&1 != 0
}

func (p *pos) flip(w wall) {
	if w < Cells {
		p.e ^= 1 << uint(w)
	} else {
		p.s ^= 1 << uint(w-Cells)
	}
}

// open reports whether nothing stands on that side of the cell.
func (p *pos) open(c, side int) bool {
	w, ok := wallAt(c, side)
	return ok && !p.has(w)
}

// spread is the cells next to m that no wall cuts off.
func (p *pos) spread(m uint64) uint64 {
	return (m&^p.e)<<1 | (m&^p.s)<<Size | m>>1&^p.e | m>>Size&^p.s
}

// region is everything connected to m; pieces do not divide it.
func (p *pos) region(m uint64) uint64 {
	for {
		k := m | p.spread(m)
		if k == m {
			return m
		}
		m = k
	}
}

// over reports whether walls keep all players apart.
func (p *pos) over() bool {
	if p.placed < p.total {
		return false
	}
	for a := 0; a < int(p.n)-1; a++ {
		if p.region(p.own[a])&(p.occupied()&^p.own[a]) != 0 {
			return false
		}
	}
	return true
}

// land is the size of all and of the largest region with pieces of the seat.
func (p *pos) land(seat int) (all, largest int) {
	for left := p.own[seat]; left != 0; {
		r := p.region(left & -left)
		left &^= r
		n := bits.OnesCount64(r)
		all += n
		largest = max(largest, n)
	}
	return
}

// closed is the size of the regions that already are the seat's alone.
func (p *pos) closed(seat int) int {
	n := 0
	for left := p.own[seat]; left != 0; {
		r := p.region(left & -left)
		left &^= r
		if r&(p.occupied()&^p.own[seat]) == 0 {
			n += bits.OnesCount64(r)
		}
	}
	return n
}

// placer is whose turn it is to place piece i: in order, then back.
func placer(i, n int) int {
	if i %= 2 * n; i >= n {
		return 2*n - 1 - i
	}
	return i
}

// dest is a place a piece can go to, and the wall it breaks on the way.
type dest struct {
	to  int8
	brk wall
}

// reach lists where the piece on c can go: nowhere, or up to two steps through
// free cells. With shapes a square piece goes straight and a round one turns
// before its second step. With breaking, also the ways through one wall.
func (p *pos) reach(c int, breaking bool, out []dest) []dest {
	out = append(out, dest{int8(c), noWall})
	occ := p.occupied()
	seen := uint64(1) << c
	add := func(to int, b wall) {
		if b == noWall {
			if seen>>uint(to)&1 != 0 {
				return
			}
			seen |= 1 << to
		} else {
			for _, d := range out {
				if int(d.to) == to && d.brk == b {
					return
				}
			}
		}
		out = append(out, dest{int8(to), b})
	}
	square, round := p.square>>uint(c)&1 != 0, p.round>>uint(c)&1 != 0
	for a := 0; a < 4; a++ {
		w, ok := wallAt(c, a)
		if !ok {
			continue
		}
		b := noWall
		if p.has(w) {
			if b = w; !breaking {
				continue
			}
		}
		mid := next(c, a)
		if occ>>uint(mid)&1 != 0 {
			continue
		}
		add(mid, b)
		for z := 0; z < 4; z++ {
			if square && z != a || round && (z-a)%2 == 0 {
				continue
			}
			if z == (a+2)%4 { // back where it came from, maybe through the hole it made
				add(c, b)
				continue
			}
			w, ok := wallAt(mid, z)
			if !ok {
				continue
			}
			k := b
			if p.has(w) {
				if k = w; !breaking || b != noWall {
					continue
				}
			}
			if to := next(mid, z); occ>>uint(to)&1 == 0 {
				add(to, k)
			}
		}
	}
	return out
}

// move is one turn: a placement (from < 0) or a move and a wall.
type move struct {
	from, to int8
	brk      wall
	wall     wall
	round    bool // of a placement with shapes: which piece
}

func (p *pos) mayBreak(seat int) bool { return p.breaks>>uint(seat)&1 != 0 }

// do plays a legal move and passes the turn, but not over seats that cannot move.
func (p *pos) do(m move) {
	seat := int(p.turn)
	to := uint64(1) << m.to
	if m.from < 0 {
		p.own[seat] |= to
		if p.shapes() {
			if m.round {
				p.round |= to
			} else {
				p.square |= to
			}
		}
		if p.placed++; p.placed < p.total {
			p.turn = int8(placer(int(p.placed), int(p.n)))
		} else {
			p.turn = 0
		}
		return
	}
	from := uint64(1) << m.from
	p.own[seat] = p.own[seat]&^from | to
	if p.square&from != 0 {
		p.square = p.square&^from | to
	} else if p.round&from != 0 {
		p.round = p.round&^from | to
	}
	if m.brk != noWall {
		p.flip(m.brk)
		p.breaks &^= 1 << seat
	}
	p.flip(m.wall)
	p.turn = (p.turn + 1) % p.n
}

// shapeFlag marks the shape rules; it shares the byte with the breaks.
const shapeFlag = 1 << 7

func (p *pos) shapes() bool { return p.breaks&shapeFlag != 0 }

// kinds is which pieces the seat still has to place.
func (p *pos) kinds() (square, round bool) {
	if !p.shapes() {
		return true, false
	}
	mine := p.own[p.turn]
	each := bits.OnesCount64(mine) // two of each with two players, else one of each
	if p.n == 2 {
		return each < 4, false // the round ones stand there from the start
	}
	return mine&p.square == 0, mine&p.round == 0
}

// stuck reports whether the seat to move has no room for a wall anywhere.
func (p *pos) stuck() bool {
	if p.placed < p.total {
		return false
	}
	for left := p.own[p.turn]; left != 0; left &= left - 1 {
		c := bits.TrailingZeros64(left)
		for side := 0; side < 4; side++ {
			if p.open(c, side) {
				return false
			}
		}
		if p.mayBreak(int(p.turn)) && len(p.reach(c, true, nil)) > 1 {
			return false
		}
	}
	return true
}

// moves lists every legal move.
func (p *pos) moves(out []move) []move {
	if p.placed < p.total {
		square, round := p.kinds()
		for left := full &^ p.occupied(); left != 0; left &= left - 1 {
			c := int8(bits.TrailingZeros64(left))
			if square {
				out = append(out, move{from: -1, to: c, brk: noWall, wall: noWall})
			}
			if round {
				out = append(out, move{from: -1, to: c, brk: noWall, wall: noWall, round: true})
			}
		}
		return out
	}
	var buf [40]dest
	breaking := p.mayBreak(int(p.turn))
	for left := p.own[p.turn]; left != 0; left &= left - 1 {
		c := bits.TrailingZeros64(left)
		for _, d := range p.reach(c, breaking, buf[:0]) {
			for side := 0; side < 4; side++ {
				if w, ok := wallAt(int(d.to), side); ok && (!p.has(w) || w == d.brk) {
					out = append(out, move{from: int8(c), to: d.to, brk: d.brk, wall: w})
				}
			}
		}
	}
	return out
}

// start is the empty board for n players. Two players have four pieces each,
// two of them on the places of the show; others have two.
func start(n int, shapes bool) pos {
	p := pos{e: edgeE, s: edgeS, n: int8(n), total: int8(2 * n)}
	if n == 2 {
		at := func(col, row int) uint64 { return 1 << ((Size-row)*Size + col) }
		p.own[0] = at(5, 2) | at(1, 6) // F2, B6
		p.own[1] = at(5, 6) | at(1, 2) // F6, B2
	} else {
		p.breaks = 1<<n - 1
	}
	if shapes {
		p.breaks |= shapeFlag
		p.round = p.own[0] | p.own[1]
	}
	return p
}
