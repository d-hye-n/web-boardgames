// Package robots implements 미끄럼 로봇, a sliding-robot puzzle race on a
// randomly generated 16×16 board. Non-commercial fan-made game inspired by
// Ricochet Robots; boards are generated here, no official layouts or art.
package robots

import (
	mrand "math/rand"
)

const (
	Size  = 16
	Cells = Size * Size
)

// Directions.
const (
	Up = iota
	Right
	Down
	Left
)

var dx = [4]int{0, 1, 0, -1}
var dy = [4]int{-1, 0, 1, 0}

// Diagonal kinds: "/" runs bottom-left to top-right, "\" top-left to bottom-right.
const (
	DiagNone  = 0
	DiagSlash = 1
	DiagBack  = 2
)

// AnyColor marks the wildcard target any robot may reach.
const AnyColor = -1

// maxSlide bounds one slide; generated boards never loop, this only guards.
const maxSlide = 4 * Cells

// Target is one chip on the board.
type Target struct {
	Cell   int `json:"cell"`
	Color  int `json:"color"`  // robot index, or AnyColor
	Symbol int `json:"symbol"` // 0..3 shape, 4 for the wildcard
}

// Diagonal is a colored deflector: its own color passes, others turn 90°.
type Diagonal struct {
	Cell  int `json:"cell"`
	Kind  int `json:"kind"`
	Color int `json:"color"`
}

// Board holds walls, deflectors and targets. Robots live in the game.
type Board struct {
	wallE   [Cells]bool // wall on the east side of a cell
	wallS   [Cells]bool // wall on the south side of a cell
	diag    [Cells]int8 // DiagNone/Slash/Back
	diagCol [Cells]int8
	Targets []Target
	Diags   []Diagonal
}

func cellXY(c int) (int, int) { return c % Size, c / Size }
func xyCell(x, y int) int     { return y*Size + x }

func isCenter(c int) bool {
	x, y := cellXY(c)
	return (x == 7 || x == 8) && (y == 7 || y == 8)
}

// canStep reports whether a robot may cross from c in direction d.
func (b *Board) canStep(c, d int) bool {
	x, y := cellXY(c)
	switch d {
	case Up:
		return y > 0 && !b.wallS[c-Size]
	case Down:
		return y < Size-1 && !b.wallS[c]
	case Left:
		return x > 0 && !b.wallE[c-1]
	default:
		return x < Size-1 && !b.wallE[c]
	}
}

func (b *Board) setWall(c, d int) {
	x, y := cellXY(c)
	switch d {
	case Up:
		if y > 0 {
			b.wallS[c-Size] = true
		}
	case Down:
		if y < Size-1 {
			b.wallS[c] = true
		}
	case Left:
		if x > 0 {
			b.wallE[c-1] = true
		}
	default:
		if x < Size-1 {
			b.wallE[c] = true
		}
	}
}

func deflect(kind int8, d int) int {
	if kind == DiagSlash { // "/": up↔right, down↔left
		return [4]int{Right, Up, Left, Down}[d]
	}
	return [4]int{Left, Down, Right, Up}[d] // "\": up↔left, down↔right
}

// stop returns where a robot of the given color starting at start ends up when
// pushed in direction d, given cells occupied by other robots, or -1 if it
// cannot move. path, when non-nil, receives every cell passed.
func (b *Board) stop(start, color, d int, occupied func(int) bool, path *[]int) int {
	cur := start
	for steps := 0; steps < maxSlide && b.canStep(cur, d); steps++ {
		next := cur + dx[d] + dy[d]*Size
		if occupied(next) {
			break
		}
		cur = next
		if path != nil {
			*path = append(*path, cur)
		}
		if k := b.diag[cur]; k != DiagNone && int(b.diagCol[cur]) != color {
			d = deflect(k, d)
		}
	}
	if cur == start {
		return -1
	}
	return cur
}

// generate builds a random board: per quadrant four L-shaped target corners
// (one per color), two border stubs, the blocked center and, optionally, two
// colored diagonals. Boards where a slide could loop are rejected.
func generate(rng *mrand.Rand, robots int, diagonals bool) *Board {
	for {
		if b := tryGenerate(rng, robots, diagonals); b != nil {
			return b
		}
	}
}

func tryGenerate(rng *mrand.Rand, robots int, diagonals bool) *Board {
	b := &Board{}
	for _, c := range []int{xyCell(7, 7), xyCell(8, 7), xyCell(7, 8), xyCell(8, 8)} {
		for d := 0; d < 4; d++ {
			b.setWall(c, d)
		}
	}
	used := map[int]bool{}
	near := func(c int) bool {
		x, y := cellXY(c)
		for oy := -1; oy <= 1; oy++ {
			for ox := -1; ox <= 1; ox++ {
				nx, ny := x+ox, y+oy
				if nx >= 0 && ny >= 0 && nx < Size && ny < Size && used[xyCell(nx, ny)] {
					return true
				}
			}
		}
		return false
	}
	free := func(ox, oy int) int {
		for try := 0; try < 300; try++ {
			c := xyCell(ox+1+rng.Intn(6), oy+1+rng.Intn(6))
			if !nearCenter(c) && !near(c) {
				used[c] = true
				return c
			}
		}
		return -1
	}
	// symbols[color] permutes the four shapes over the quadrants, so every
	// color/shape pair appears once.
	symbols := make([][]int, 4)
	for c := range symbols {
		symbols[c] = rng.Perm(4)
	}
	wildQuad := rng.Intn(4)
	for q := 0; q < 4; q++ {
		ox, oy := (q%2)*8, (q/2)*8
		colors := []int{0, 1, 2, 3}
		if q == wildQuad {
			colors = append(colors, AnyColor)
		}
		for _, col := range colors {
			c := free(ox, oy)
			if c < 0 {
				return nil
			}
			vert, horz := Up, Left
			if rng.Intn(2) == 0 {
				vert = Down
			}
			if rng.Intn(2) == 0 {
				horz = Right
			}
			b.setWall(c, vert)
			b.setWall(c, horz)
			sym := 4
			if col != AnyColor {
				sym = symbols[col][q]
			}
			b.Targets = append(b.Targets, Target{Cell: c, Color: col, Symbol: sym})
		}
		// Border stubs: one short wall off each outer edge of the quadrant.
		edgeX := 0
		if q%2 == 1 {
			edgeX = Size - 1
		}
		b.setWall(xyCell(edgeX, oy+1+rng.Intn(6)), Down)
		edgeY := 0
		if q/2 == 1 {
			edgeY = Size - 1
		}
		b.setWall(xyCell(ox+1+rng.Intn(6), edgeY), Right)
	}
	if diagonals {
		for q := 0; q < 4; q++ {
			ox, oy := (q%2)*8, (q/2)*8
			for k := 0; k < 2; k++ {
				c := free(ox, oy)
				if c < 0 {
					return nil
				}
				kind := DiagSlash + rng.Intn(2)
				col := rng.Intn(robots)
				b.diag[c] = int8(kind)
				b.diagCol[c] = int8(col)
				b.Diags = append(b.Diags, Diagonal{Cell: c, Kind: kind, Color: col})
			}
		}
		if b.hasLoop(robots) {
			return nil
		}
	}
	return b
}

func nearCenter(c int) bool {
	x, y := cellXY(c)
	return x >= 6 && x <= 9 && y >= 6 && y <= 9
}

// hasLoop checks every start cell, direction and color on an empty board for
// a slide that comes back to the same cell heading the same way.
func (b *Board) hasLoop(robots int) bool {
	for color := 0; color < robots; color++ {
		for c := 0; c < Cells; c++ {
			if isCenter(c) {
				continue
			}
			for d := 0; d < 4; d++ {
				cur, dir := c, d
				seen := map[int]bool{c*4 + d: true}
				for b.canStep(cur, dir) {
					cur += dx[dir] + dy[dir]*Size
					if k := b.diag[cur]; k != DiagNone && int(b.diagCol[cur]) != color {
						dir = deflect(k, dir)
					}
					if seen[cur*4+dir] {
						return true
					}
					seen[cur*4+dir] = true
				}
			}
		}
	}
	return false
}

// placeRobots puts robots on random free cells (not center, target or diagonal).
func placeRobots(rng *mrand.Rand, b *Board, n int) []int {
	blocked := map[int]bool{}
	for _, t := range b.Targets {
		blocked[t.Cell] = true
	}
	for _, d := range b.Diags {
		blocked[d.Cell] = true
	}
	var pos []int
	for len(pos) < n {
		c := rng.Intn(Cells)
		if isCenter(c) || blocked[c] {
			continue
		}
		blocked[c] = true
		pos = append(pos, c)
	}
	return pos
}

// wallLists returns the sparse wall sets for the client.
func (b *Board) wallLists() (east, south []int) {
	for c := 0; c < Cells; c++ {
		if b.wallE[c] {
			east = append(east, c)
		}
		if b.wallS[c] {
			south = append(south, c)
		}
	}
	return
}
