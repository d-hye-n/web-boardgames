package island

import (
	"math"
	mrand "math/rand"
	"sort"
)

// Resources. Desert tiles produce nothing.
const (
	Wood = iota
	Brick
	Sheep
	Wheat
	Ore
	NumRes
	Desert = -1
)

var resKeys = [NumRes]string{"wood", "brick", "sheep", "wheat", "ore"}
var resLabel = [NumRes]string{"나무", "흙", "양털", "밀", "철"}

func resIndex(s string) (int, bool) {
	for i, k := range resKeys {
		if k == s {
			return i, true
		}
	}
	return 0, false
}

// Tile is one hex of the island. Its centre in board units is
// (2q+r, 3r): x in steps of √3/2, y in steps of 1/2 of the hex radius.
type Tile struct {
	Q, R   int
	Res    int // resource index or Desert
	Number int // 2–12, 0 for the desert
	Verts  [6]int
}

// Vertex is a building spot where up to three tiles meet.
type Vertex struct {
	X, Y   int   // board units (see Tile)
	Tiles  []int // adjacent tiles
	Adj    []int // neighbouring vertices
	Edges  []int // incident edges
	Harbor int   // index into Board.Harbors, -1 if none
}

// Edge is a road spot between two vertices.
type Edge struct {
	A, B int
}

// Harbor trades at 3:1 for any resource (Res == -1) or 2:1 for one.
type Harbor struct {
	Res   int
	Edge  int
	Ratio int
}

// Board is the generated island.
type Board struct {
	Tiles   []Tile
	Verts   []Vertex
	Edges   []Edge
	Harbors []Harbor
	Robber  int // tile index
}

// corner offsets of a pointy-top hex, clockwise from the top
var cornerDX = [6]int{0, 1, 1, 0, -1, -1}
var cornerDY = [6]int{-2, -1, 1, 2, 1, -1}

// pips is how often a number is rolled out of 36, the usual measure of a spot.
func pips(n int) int {
	if n < 2 || n > 12 || n == 7 {
		return 0
	}
	return 6 - abs(7-n)
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

// newBoard builds the 19-hex island with shuffled tiles and numbers (6s and
// 8s never touch) and nine harbors spread around the coast.
func newBoard(rng *mrand.Rand) *Board {
	b := &Board{}
	for r := -2; r <= 2; r++ {
		for q := -2; q <= 2; q++ {
			if abs(q+r) <= 2 {
				b.Tiles = append(b.Tiles, Tile{Q: q, R: r})
			}
		}
	}

	type key struct{ x, y int }
	vIndex := map[key]int{}
	eIndex := map[[2]int]int{}
	vertexAt := func(x, y int) int {
		k := key{x, y}
		if i, ok := vIndex[k]; ok {
			return i
		}
		vIndex[k] = len(b.Verts)
		b.Verts = append(b.Verts, Vertex{X: x, Y: y, Harbor: -1})
		return vIndex[k]
	}
	edgeTiles := map[int]int{}
	for ti := range b.Tiles {
		t := &b.Tiles[ti]
		cx, cy := 2*t.Q+t.R, 3*t.R
		for c := 0; c < 6; c++ {
			v := vertexAt(cx+cornerDX[c], cy+cornerDY[c])
			t.Verts[c] = v
			b.Verts[v].Tiles = append(b.Verts[v].Tiles, ti)
		}
		for c := 0; c < 6; c++ {
			a, z := t.Verts[c], t.Verts[(c+1)%6]
			if a > z {
				a, z = z, a
			}
			k := [2]int{a, z}
			ei, ok := eIndex[k]
			if !ok {
				ei = len(b.Edges)
				eIndex[k] = ei
				b.Edges = append(b.Edges, Edge{A: a, B: z})
				b.Verts[a].Adj = append(b.Verts[a].Adj, z)
				b.Verts[z].Adj = append(b.Verts[z].Adj, a)
				b.Verts[a].Edges = append(b.Verts[a].Edges, ei)
				b.Verts[z].Edges = append(b.Verts[z].Edges, ei)
			}
			edgeTiles[ei]++
		}
	}

	b.dealTiles(rng)
	b.placeHarbors(rng, edgeTiles)
	return b
}

func (b *Board) dealTiles(rng *mrand.Rand) {
	kinds := []int{Wood, Wood, Wood, Wood, Sheep, Sheep, Sheep, Sheep, Wheat, Wheat, Wheat, Wheat,
		Brick, Brick, Brick, Ore, Ore, Ore, Desert}
	numbers := []int{2, 3, 3, 4, 4, 5, 5, 6, 6, 8, 8, 9, 9, 10, 10, 11, 11, 12}
	for {
		rng.Shuffle(len(kinds), func(i, j int) { kinds[i], kinds[j] = kinds[j], kinds[i] })
		rng.Shuffle(len(numbers), func(i, j int) { numbers[i], numbers[j] = numbers[j], numbers[i] })
		n := 0
		for i := range b.Tiles {
			b.Tiles[i].Res = kinds[i]
			if kinds[i] == Desert {
				b.Tiles[i].Number = 0
				b.Robber = i
			} else {
				b.Tiles[i].Number = numbers[n]
				n++
			}
		}
		if !b.hotNumbersTouch() {
			return
		}
	}
}

func (b *Board) tilesAdjacent(i, j int) bool {
	dq, dr := b.Tiles[i].Q-b.Tiles[j].Q, b.Tiles[i].R-b.Tiles[j].R
	return abs(dq) <= 1 && abs(dr) <= 1 && abs(dq+dr) <= 1 && (dq != 0 || dr != 0)
}

func (b *Board) hotNumbersTouch() bool {
	hot := func(n int) bool { return n == 6 || n == 8 }
	for i := range b.Tiles {
		for j := i + 1; j < len(b.Tiles); j++ {
			if hot(b.Tiles[i].Number) && hot(b.Tiles[j].Number) && b.tilesAdjacent(i, j) {
				return true
			}
		}
	}
	return false
}

// placeHarbors puts nine harbors on coastal edges, spread evenly by angle.
func (b *Board) placeHarbors(rng *mrand.Rand, edgeTiles map[int]int) {
	var coast []int
	for ei, n := range edgeTiles {
		if n == 1 {
			coast = append(coast, ei)
		}
	}
	angle := func(ei int) float64 {
		e := b.Edges[ei]
		x := float64(b.Verts[e.A].X+b.Verts[e.B].X) * math.Sqrt(3) / 4
		y := float64(b.Verts[e.A].Y+b.Verts[e.B].Y) / 4
		return math.Atan2(y, x)
	}
	sort.Slice(coast, func(i, j int) bool { return angle(coast[i]) < angle(coast[j]) })
	types := []int{-1, -1, -1, -1, Wood, Brick, Sheep, Wheat, Ore}
	rng.Shuffle(len(types), func(i, j int) { types[i], types[j] = types[j], types[i] })
	offset := rng.Intn(len(coast))
	for k := 0; k < 9; k++ {
		ei := coast[(offset+k*len(coast)/9)%len(coast)]
		h := Harbor{Res: types[k], Edge: ei, Ratio: 3}
		if h.Res >= 0 {
			h.Ratio = 2
		}
		b.Verts[b.Edges[ei].A].Harbor = len(b.Harbors)
		b.Verts[b.Edges[ei].B].Harbor = len(b.Harbors)
		b.Harbors = append(b.Harbors, h)
	}
}

func (e Edge) other(v int) int {
	if e.A == v {
		return e.B
	}
	return e.A
}
