package kamchatka

import "math/bits"

// Habitats. A tile shows one, two or three of them.
const (
	Volcano = iota // mountains in the original
	Forest
	Tundra // prairies
	Spring // hot springs, the original's wetlands
	River
	Habitats
)

// Animals.
const (
	Bear = iota
	Deer
	Salmon
	Eagle
	Fox
	Animals
)

const none = -1

// tile is one habitat tile. Its six edges are shared out evenly between its
// habitats, in order: a dual tile has three edges of each, a triple tile two.
type tile struct {
	id      int
	habs    []uint8
	animals uint8 // bit per animal that may live here
}

// key reports a keystone: a tile for one animal only, which pays a nature
// token when that animal moves in.
func (t *tile) key() bool { return bits.OnesCount8(t.animals) == 1 }

// edge is the habitat on edge d when the tile is turned rot steps.
func (t *tile) edge(d, rot int) uint8 {
	return t.habs[((d-rot+6)%6)*len(t.habs)/6]
}

func mask(animals ...int) (m uint8) {
	for _, a := range animals {
		m |= 1 << a
	}
	return m
}

// natives are the animals at home in each habitat: three each, and every
// animal is at home in three habitats.
var natives = [Habitats][3]int{
	Volcano: {Eagle, Bear, Deer},
	Forest:  {Bear, Deer, Fox},
	Tundra:  {Deer, Fox, Salmon},
	Spring:  {Fox, Salmon, Eagle},
	River:   {Salmon, Eagle, Bear},
}

// starters are the three-tile landscapes players begin with: a keystone on
// top, then the lower left and the lower right tile. The second half came with
// the expansion.
var starters = [10][3]*tile{
	starter(Spring, Eagle, River, Forest, mask(Salmon, Deer, Eagle), Tundra, Volcano, mask(Bear, Fox)),
	starter(Volcano, Bear, Forest, Spring, mask(Eagle, Deer, Fox), River, Tundra, mask(Salmon, Bear)),
	starter(Forest, Deer, Volcano, River, mask(Eagle, Deer, Bear), Spring, Tundra, mask(Fox, Salmon)),
	starter(River, Salmon, Tundra, Forest, mask(Salmon, Deer, Bear), Spring, Volcano, mask(Fox, Eagle)),
	starter(Tundra, Fox, Spring, River, mask(Salmon, Eagle, Fox), Forest, Volcano, mask(Bear, Deer)),

	starter(River, Bear, Volcano, Spring, mask(Fox, Bear, Eagle), Tundra, Forest, mask(Deer, Salmon)),
	starter(Spring, Salmon, Volcano, Tundra, mask(Salmon, Bear, Fox), River, Forest, mask(Deer, Eagle)),
	starter(Volcano, Eagle, Tundra, River, mask(Fox, Bear, Eagle), Spring, Forest, mask(Deer, Salmon)),
	starter(Tundra, Deer, Volcano, Forest, mask(Eagle, Deer, Bear), River, Spring, mask(Fox, Salmon)),
	starter(Forest, Fox, Tundra, Spring, mask(Salmon, Eagle, Fox), Volcano, River, mask(Bear, Deer)),
}

func starter(top uint8, animal int, l1, l2 uint8, left uint8, r1, r2 uint8, right uint8) [3]*tile {
	return [3]*tile{
		{habs: []uint8{top}, animals: mask(animal)},
		{habs: []uint8{l1, l2}, animals: left},
		{habs: []uint8{r1, r2}, animals: right},
	}
}

// Sizes of the two sets.
const (
	baseTiles   = 85
	extraTiles  = 45
	baseTokens  = 20 // per animal
	extraTokens = 7
)

// allTiles is every habitat tile, the base set first.
var allTiles = makeTiles()

func makeTiles() []*tile {
	var out []*tile
	add := func(animals uint8, habs ...uint8) {
		out = append(out, &tile{id: len(out), habs: habs, animals: animals})
	}
	// 25 keystones: five per habitat, five per animal.
	for h, list := range natives {
		single := [Habitats]int{Deer, Bear, Salmon, Fox, Eagle}[h] // the native with only one
		for _, a := range list {
			add(mask(a), uint8(h))
			if a != single {
				add(mask(a), uint8(h))
			}
		}
	}
	// 60 dual tiles: six per pair of habitats, half for two animals and half
	// for three, picked so that every animal gets the same share.
	var used [Animals]int
	duals := func(sizes ...int) {
		for a := uint8(0); a < Habitats; a++ {
			for b := a + 1; b < Habitats; b++ {
				seen := map[uint8]bool{}
				home := mask(natives[a][:]...) | mask(natives[b][:]...)
				for i, size := range sizes {
					best, cost := uint8(0), 1<<30
					for m := uint8(1); m < 1<<Animals; m++ {
						if m&^home != 0 || bits.OnesCount8(m) != size || seen[m] {
							continue
						}
						c := 0
						for x := 0; x < Animals; x++ {
							n := used[x]
							if m>>x&1 != 0 {
								n++
							}
							c += n * n
						}
						if c < cost {
							best, cost = m, c
						}
					}
					seen[best] = true
					for x := 0; x < Animals; x++ {
						used[x] += int(best >> x & 1)
					}
					if i%2 == 0 {
						add(best, a, b)
					} else {
						add(best, b, a)
					}
				}
			}
		}
	}
	duals(2, 3, 2, 3, 2, 3)

	// Expansion: 15 keystones where an animal's three home habitats meet, 20
	// dual tiles and 10 tiles of one habitat open to all its natives.
	for a := 0; a < Animals; a++ {
		var home []uint8
		for h, list := range natives {
			if list[0] == a || list[1] == a || list[2] == a {
				home = append(home, uint8(h))
			}
		}
		add(mask(a), home[0], home[1], home[2])
		add(mask(a), home[0], home[2], home[1])
		add(mask(a), home[0], home[1], home[2])
	}
	duals(2, 3)
	for h, list := range natives {
		add(mask(list[:]...), uint8(h))
		add(mask(list[:]...), uint8(h))
	}
	return out
}
