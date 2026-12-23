package seti

import "strings"

// The solar system: four rings of eight spaces, seen from above. Three discs
// turn on top of a fixed board; a space shows the topmost disc that is not cut
// away there.

const (
	rings   = 4
	sectors = 8
)

// Planets by index. Oumuamua joins them once that species is found.
const (
	mercury = iota
	venus
	earth
	mars
	jupiter
	saturn
	uranus
	neptune
	oumuamua
	planetCount
)

type planet struct {
	Key, Name  string
	Orbit      string
	FirstOrbit string
	Land       string
	FirstData  []int // data for the first landers
}

var planets = [planetCount]planet{
	{"mercury", "수성", "card sig:planet:mercury*2 income", "vp*3", "vp*12 trace:yellow", []int{3}},
	{"venus", "금성", "vp*6 income", "vp*3", "vp*5 trace:yellow", []int{2}},
	{"earth", "지구", "", "", "", nil},
	{"mars", "화성", "pick sig:planet:mars income", "vp*3", "vp*6 trace:yellow", []int{2, 1}},
	{"jupiter", "목성", "data sig:planet:jupiter income", "vp*3", "vp*7 trace:yellow", []int{2}},
	{"saturn", "토성", "pub*2 sig:planet:saturn income", "vp*3", "vp*8 trace:yellow", []int{2}},
	{"uranus", "천왕성", "vp*8 card*3 sig:black", "vp*3", "vp*9 trace:yellow", []int{3}},
	{"neptune", "해왕성", "vp*7 data*4 sig:black", "vp*3", "vp*10 trace:yellow", []int{3}},
	{"oumuamua", "방주", "vp*10 exo sig:planet:oumuamua", "acard", "vp*9 exo*2", []int{3, 2, 1}},
}

func planetByKey(key string) *planet {
	for i := range planets {
		if planets[i].Key == key {
			return &planets[i]
		}
	}
	return nil
}

func planetIndex(key string) int {
	for i := range planets {
		if planets[i].Key == key {
			return i
		}
	}
	return -1
}

type moon struct {
	Name   string
	Planet int
	Fx     string
}

var moons = []moon{
	{"포보스와 데이모스", mars, "vp*8 income*2"},
	{"가니메데", jupiter, "vp*12 pub*5"},
	{"유로파", jupiter, "vp*7 trace:yellow*2"},
	{"칼리스토", jupiter, "vp*10 en*4"},
	{"이오", jupiter, "vp*13 data*4"},
	{"엔셀라두스", saturn, "vp*12 sig:red sig:yellow sig:blue"},
	{"타이탄", saturn, "vp*7 trace:any*2"},
	{"티타니아", uranus, "vp*25"},
	{"트리톤", neptune, "vp*26"},
}

const moonCount = 9

// star is a data track around the board.
type star struct {
	Key, Name string
	Color     int
	Size      int
	First     string
	Again     string
}

const oumStar = 8 // the track on Oumuamua's own tile

var stars = [9]star{
	{"procyon", "프로키온", 2, 5, "trace:red", "vp*3"},
	{"vega", "직녀성", 3, 4, "trace:red vp*2", "vp*5"},
	{"sirius", "시리우스 A", 2, 6, "trace:red", "trace:red"},
	{"barnard", "바너드별", 1, 5, "trace:red", "vp*3"},
	{"kepler", "케플러 22", 0, 5, "trace:red", "vp*3"},
	{"proxima", "프록시마 센타우리", 1, 6, "trace:red", "trace:red"},
	{"virginis", "처녀자리 61", 0, 6, "trace:red", "trace:red"},
	{"pictoris", "화가자리 베타", 3, 5, "trace:red vp*3", "trace:red"},
	{"oumuamua", "방주", -1, 3, "exo", "exo"},
}

func starIndex(key string) int {
	for i := range stars {
		if stars[i].Key == key {
			return i
		}
	}
	return -1
}

// Spaces of the discs from sector 0, ring by ring. A blank is a hole.
var discs = [4][rings]string{
	{" M.V E. ", "        ", "        ", "        "},
	{"  .a.a. ", "  R  .a ", "        ", "        "},
	{".ca  .aa", "c . a. a", "  .J.  S", "        "},
	{"ac.aa.cc", ".ca.c.a.", ".acaa..a", "U..N.c.c"},
}

const planetCells = "MVERJSUNO"

// Oumuamua fills a hole of the third disc.
const oumRing, oumSlot = 2, 5

type cell struct{ R, S int }

func wrap(s int) int { return ((s % sectors) + sectors) % sectors }

// top returns what a space shows and the disc (0-3) that shows it.
func (g *Game) top(r, s int) (byte, int) {
	for d := 0; d < 3; d++ {
		slot := wrap(s + g.Angle[d])
		if d == 2 && r == oumRing && slot == oumSlot && g.oum() {
			return 'O', 2
		}
		if c := discs[d][r][slot]; c != ' ' {
			return c, d
		}
	}
	return discs[3][r][s], 3
}

// planetAt returns the planet on a space, or -1.
func (g *Game) planetAt(r, s int) int {
	c, _ := g.top(r, s)
	return cellPlanet[c]
}

var cellPlanet = func() (out [256]int) {
	for c := range out {
		out[c] = strings.IndexByte(planetCells, byte(c))
	}
	return out
}()

// whereIs finds a planet; ok is false for Oumuamua before it is found.
func (g *Game) whereIs(p int) (cell, bool) {
	for r := 0; r < rings; r++ {
		for s := 0; s < sectors; s++ {
			if g.planetAt(r, s) == p {
				return cell{r, s}, true
			}
		}
	}
	return cell{}, false
}

func (g *Game) sectorOf(p int) int {
	c, ok := g.whereIs(p)
	if !ok {
		return -1
	}
	return c.S
}

// neighbours are the spaces one move away.
func neighbours(c cell) []cell {
	out := []cell{{c.R, wrap(c.S - 1)}, {c.R, wrap(c.S + 1)}}
	if c.R > 0 {
		out = append(out, cell{c.R - 1, c.S})
	}
	if c.R < rings-1 {
		out = append(out, cell{c.R + 1, c.S})
	}
	return out
}

func distance(a, b cell) int {
	ds := wrap(a.S - b.S)
	if ds > sectors/2 {
		ds = sectors - ds
	}
	dr := a.R - b.R
	if dr < 0 {
		dr = -dr
	}
	return ds + dr
}

// rotate turns the next disc and everything above it by one sector. Probes
// ride along; one that lay under a hole is pushed by the edge if there is one.
func (g *Game) rotate() {
	k := g.Rot
	g.Rot = (g.Rot + 1) % 3
	g.Turns++
	type rider struct {
		at   *cell
		p    int
		card int // of a capsule, or -1
		disc int
	}
	var all []rider
	for i := range g.P {
		p := &g.P[i]
		for j := range p.Probes {
			_, d := g.top(p.Probes[j].R, p.Probes[j].S)
			all = append(all, rider{&p.Probes[j], i, -1, d})
		}
		for j := range p.Caps {
			_, d := g.top(p.Caps[j].At.R, p.Caps[j].At.S)
			all = append(all, rider{&p.Caps[j].At, i, p.Caps[j].Card, d})
		}
	}
	for d := 0; d <= k; d++ {
		g.Angle[d] = wrap(g.Angle[d] + 1)
	}
	g.note(-1, "🔄 태양계가 공전했습니다 (원판 %d)", k+1)
	// Everyone moves before anyone arrives: an arrival can unload a capsule.
	var pushed []rider
	for _, r := range all {
		if r.disc <= k {
			r.at.S = wrap(r.at.S - 1)
		} else if _, d := g.top(r.at.R, r.at.S); d <= k {
			r.at.S = wrap(r.at.S - 1)
			pushed = append(pushed, r)
		}
	}
	for _, r := range pushed {
		g.visit(r.p, *r.at, r.card)
	}
	g.anomalies()
}
