package seti

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"webboardgames/internal/game"
)

// traces counts a player's traces of a colour on one species, wherever they are.
func (g *Game) traces(p, a, c int) int {
	al := &g.Aliens[a]
	n := 0
	if al.Disc[c] == p {
		n++
	}
	return n + g.boardTraces(p, a, c)
}

// boardTraces leaves the discovery space out.
func (g *Game) boardTraces(p, a, c int) int {
	n := 0
	for _, m := range g.Aliens[a].Over[c] {
		if m == p {
			n++
		}
	}
	for _, s := range g.Aliens[a].Marks[c] {
		for _, m := range s {
			if m == p {
				n++
			}
		}
	}
	return n
}

func (g *Game) count(p int, spec string, card int) int {
	kind := -1
	if card >= 0 {
		kind = deckCards[card].Alien
	}
	return g.countFor(p, spec, kind)
}

// countFor counts what cards, missions and scoring ask about; kind is the
// species "this" stands for.
func (g *Game) countFor(p int, spec string, kind int) int {
	me := &g.P[p]
	k, a, _ := strings.Cut(spec, ":")
	at := func(pl int) int {
		n := me.Orbits[pl] + me.Lands[pl]
		for m := range moons {
			if moons[m].Planet == pl && g.Moons[m] == p {
				n++
			}
		}
		return n
	}
	color := func(al int, f func(p, a, c int) int) int {
		if c := traceIndex(a); c >= 0 {
			return f(p, al, c)
		}
		return f(p, al, 0) + f(p, al, 1) + f(p, al, 2)
	}
	set := func(al int, f func(p, a, c int) int) int {
		return min(f(p, al, 0), f(p, al, 1), f(p, al, 2))
	}
	this := -1
	if kind >= 0 {
		this = g.found(kind)
	}
	n := 0
	each := func(count int, ok func(i int) bool) int {
		m := 0
		for i := range count {
			if ok(i) {
				m++
			}
		}
		return m
	}
	mine := func(s int) int {
		return each(len(g.Star[s].Marks), func(i int) bool { return g.Star[s].Marks[i] == p })
	}
	wins := func(s int) int {
		return each(len(g.Star[s].Wins), func(i int) bool { return g.Star[s].Wins[i] == p })
	}
	switch k {
	case "won":
		for s := range g.Star {
			if a == "any" || stars[s].Color == colorIndex(a) && stars[s].Color >= 0 {
				n += wins(s)
			}
		}
	case "wonsame":
		for s := range g.Star {
			n = max(n, wins(s))
		}
	case "trace":
		return color(0, g.traces) + color(1, g.traces)
	case "traceeach":
		return min(color(0, g.traces), color(1, g.traces))
	case "traceset":
		return max(set(0, g.traces), set(1, g.traces))
	case "tracesame":
		for c := range traceKeys {
			n = max(n, g.traces(p, 0, c)+g.traces(p, 1, c))
		}
	case "thistrace":
		if this >= 0 {
			return color(this, g.traces)
		}
	case "thisset":
		if this >= 0 {
			return set(this, g.traces)
		}
	case "thisboardset":
		if this >= 0 {
			return set(this, g.boardTraces)
		}
	case "othertrace":
		if this >= 0 {
			a = "any"
			return color(1-this, g.traces)
		}
	case "exotrace":
		if this >= 0 {
			for c, col := range g.Aliens[this].Marks {
				for s, m := range col {
					if speciesList[kind].Spaces[c][s].Exo > 0 {
						n += each(len(m), func(i int) bool { return m[i] == p })
					}
				}
			}
		}
	case "tech":
		var by [3]int
		for t, ok := range me.Techs {
			if ok {
				by[t/4]++
			}
		}
		if a == "best" {
			return max(by[0], by[1], by[2])
		}
		if i := slices.Index(techKinds, a); i >= 0 {
			return by[i]
		}
		return by[0] + by[1] + by[2]
	case "at":
		return at(planetIndex(a))
	case "orbits", "lands", "landall", "placed":
		for pl := range planets {
			switch k {
			case "orbits":
				n += me.Orbits[pl]
			case "lands":
				n += me.Lands[pl]
			case "landall":
				n += at(pl) - me.Orbits[pl]
			default:
				n += at(pl)
			}
		}
	case "samebody":
		for pl := range planets {
			n = max(n, at(pl))
		}
	case "bothplanet":
		return each(planetCount, func(i int) bool { return me.Orbits[i] > 0 && at(i) > me.Orbits[i] })
	case "twoland":
		return each(planetCount, func(i int) bool { return at(i)-me.Orbits[i] >= 2 })
	case "planets":
		return each(planetCount, func(i int) bool { return at(i) > 0 })
	case "sigstars":
		return each(len(g.Star), func(s int) bool { return mine(s) > 0 })
	case "sigall":
		return each(oumStar, func(s int) bool { return mine(s)+wins(s) > 0 })
	case "sigcolors":
		return each(len(colorKeys), func(c int) bool {
			return slices.ContainsFunc(colorStars(c), func(s int) bool { return mine(s) > 0 })
		})
	case "siganom":
		if g.found(anomaly) >= 0 {
			for i := range g.Anomaly {
				n += mine(g.Sky[g.Anomaly[i].Sector])
			}
		}
	case "earthanom":
		if g.found(anomaly) >= 0 {
			home := g.sectorOf(earth)
			return each(3, func(i int) bool { return g.Anomaly[i].Sector == home })
		}
	case "hand":
		return len(me.Hand)
	case "handinc":
		return each(len(me.Hand), func(i int) bool { return deckCards[me.Hand[i]].Income == a })
	case "handcorner":
		return each(len(me.Hand), func(i int) bool {
			return slices.ContainsFunc(parseFx(deckCards[me.Hand[i]].Corner), func(e eff) bool { return e.K == a })
		})
	case "income":
		if a != "all" {
			return me.Tucked[a]
		}
		for _, v := range me.Tucked {
			n += v
		}
	case "score":
		return me.Score
	case "pub":
		return me.Pub
	case "cr":
		return me.Cr
	case "en":
		return me.En
	case "exo":
		return me.Exo
	case "broke":
		if me.Cr+me.En+len(me.Hand) == 0 {
			return 1
		}
	case "data":
		return me.Data
	case "datatotal":
		return me.Data + me.Top + each(topSpaces, func(i int) bool { return me.Low[i] })
	case "probes":
		return len(me.Probes)
	case "probe":
		home, _ := g.whereIs(earth)
		return each(len(me.Probes), func(i int) bool {
			c, _ := g.top(me.Probes[i].R, me.Probes[i].S)
			switch a {
			case "comet":
				return c == 'c'
			case "nearast":
				return c == 'a' && distance(home, me.Probes[i]) == 1
			}
			return c == 'a'
		})
	case "probeplanets":
		return each(planetCount, func(pl int) bool {
			return pl != earth && slices.ContainsFunc(me.Probes, func(c cell) bool { return g.planetAt(c.R, c.S) == pl })
		})
	case "far":
		home, _ := g.whereIs(earth)
		for _, c := range me.Probes {
			n = max(n, distance(home, c))
		}
	case "company":
		return each(len(me.Probes), func(i int) bool {
			at := 0
			for q := range g.P {
				at += each(len(g.P[q].Probes), func(j int) bool { return g.P[q].Probes[j] == me.Probes[i] })
			}
			return at > 1
		})
	case "window":
		s := g.sectorOf(earth)
		return each(rings, func(r int) bool {
			c, _ := g.top(r, s)
			pl := g.planetAt(r, s)
			return c == 'c' || pl >= 0 && pl != earth
		})
	case "missions":
		return me.DoneCards
	case "oumland":
		return me.Lands[oumuamua]
	case "oumsig":
		return mine(oumStar)
	case "glyphmost":
		return slices.Max(me.Glyphs[:])
	case "glyphset":
		return each(len(me.Glyphs), func(i int) bool { return me.Glyphs[i] > 0 })
	case "amempty":
		if al := g.found(amoeba); al >= 0 {
			for _, col := range g.Aliens[al].Marks {
				n += each(len(col), func(i int) bool { return len(col[i]) == 0 })
			}
		}
	}
	return n
}

// ---------- gold tiles ----------

const (
	goldTech = iota
	goldMission
	goldIncome
	goldOther
)

type goldTile struct {
	Name, Short, Text string // Short fits a corner of the map
	Pts               [3]int // first, second, everybody after
}

var goldTiles = [4][2]goldTile{
	{{"기술", "기술 3종 세트", "탐사선·망원경·컴퓨터 기술 한 세트마다", [3]int{11, 8, 5}}, {"기술", "기술 2개씩", "기술 2개마다", [3]int{7, 5, 3}}},
	{{"임무", "임무 1개씩", "완료한 임무마다", [3]int{4, 3, 2}}, {"임무", "임무·종료 2장씩", "완료한 임무와 게임 종료 카드 2장마다", [3]int{8, 6, 4}}},
	{{"수입", "수입 3종 세트", "수입으로 묻은 [cr]·[en]·[card] 한 세트마다", [3]int{11, 8, 5}}, {"수입", "많은 수입 1장씩", "수입으로 묻은 [cr]나 [en] 카드 중 많은 쪽 1장마다", [3]int{5, 4, 3}}},
	{{"기타", "흔적 3색 세트", "세 색 흔적 한 세트마다", [3]int{8, 6, 4}}, {"기타", "승리+착륙 한 쌍", "구역 승리와 궤도선·착륙선 한 쌍마다", [3]int{8, 6, 4}}},
}

func goldText(i, side, space int) string {
	t := goldTiles[i][side]
	return fmt.Sprintf("%s: %s [vp]%d", t.Name, t.Text, t.Pts[space])
}

func (g *Game) goldUnits(p, i int) int {
	me := &g.P[p]
	c := func(s string) int { return g.count(p, s, -1) }
	switch 2*i + g.GoldSide[i] {
	case 0:
		return min(c("tech:probe"), c("tech:scan"), c("tech:comp"))
	case 1:
		return c("tech:any") / 2
	case 2:
		return me.DoneCards
	case 3:
		return (me.DoneCards + len(me.Ends)) / 2
	case 4:
		return min(me.Tucked["cr"], me.Tucked["en"], me.Tucked["card"])
	case 5:
		return max(me.Tucked["cr"], me.Tucked["en"])
	case 6:
		return min(c("trace:red"), c("trace:yellow"), c("trace:blue"))
	}
	return min(c("won:any"), c("placed"))
}

// endCard is what an end-of-game card is worth now.
func (g *Game) endCard(p, c int) int {
	s := deckCards[c].End
	if s == "gold" {
		best := 0
		for i := range goldTiles {
			if g.P[p].Gold[i] < 0 {
				best = max(best, g.goldUnits(p, i)*goldTiles[i][g.GoldSide[i]].Pts[2])
			}
		}
		return best
	}
	if pts, spec, ok := strings.Cut(s, "?"); ok {
		v, _ := strconv.Atoi(pts)
		if g.count(p, spec, c) == 0 {
			return 0
		}
		return v
	}
	pts, spec, _ := strings.Cut(s, "*")
	v, _ := strconv.Atoi(pts)
	return v * g.count(p, spec, c)
}

func (g *Game) glyphPoints(p int) int {
	if g.P[p].Rival {
		n := 0
		for _, v := range g.P[p].Glyphs {
			n += v
		}
		return 3 * n
	}
	left, sum := g.P[p].Glyphs, 0
	for {
		set := 0
		for i := range left {
			if left[i] > 0 {
				left[i]--
				set++
			}
		}
		if set == 0 {
			return sum
		}
		sum += glyphScore[set]
	}
}

// danger adds up a player's Exertian danger.
func (g *Game) danger(p int) int {
	a := g.found(exert)
	if a < 0 {
		return 0
	}
	n := 0
	for _, x := range g.P[p].ExertDown {
		n += exertians[x].Danger
	}
	for c, col := range g.Aliens[a].Marks {
		for s, m := range col {
			if slices.Contains(m, p) {
				n += speciesList[exert].Spaces[c][s].Danger
			}
		}
	}
	return n
}

const (
	srcEnd  = "종료 카드"
	srcGold = "금색 타일"
)

func (g *Game) finalScores() {
	for p := range g.P {
		me := &g.P[p]
		gold, ends := 0, 0
		if !me.Rival {
			for i, s := range me.Gold {
				if s >= 0 {
					gold += g.goldUnits(p, i) * goldTiles[i][g.GoldSide[i]].Pts[s]
				}
			}
			for _, c := range me.Ends {
				ends += g.endCard(p, c)
			}
		}
		alien := g.glyphPoints(p)
		for _, x := range me.ExertDown {
			c := parseCond(exertians[x].Cond)
			if me.Rival || g.countFor(p, c.spec, exert) >= c.n {
				alien += exertians[x].Points
			}
		}
		g.score(p, gold, srcGold)
		g.score(p, ends, srcEnd)
		g.score(p, alien, srcAlien)
		g.note(p, "🏁 금색 타일 %d점, 종료 카드 %d점, 외계종 %d점", gold, ends, alien)
	}
	if g.found(exert) >= 0 {
		worst := 0
		for p := range g.P {
			worst = max(worst, g.danger(p))
		}
		for p := range g.P {
			if worst > 0 && g.danger(p) == worst {
				loss := g.P[p].Score / 10
				g.score(p, -loss, srcAlien)
				g.note(p, "☠️ 가장 위험한 연구소라 %d점을 잃었습니다", loss)
			}
		}
	}
	best := 0
	for p := range g.P {
		best = max(best, g.P[p].Score)
	}
	for p := range g.P {
		if g.P[p].Score == best {
			g.note(p, "🏆 %d점으로 승리했습니다", best)
		}
	}
	g.curve = append(g.curve, g.scores())
}

// Standings ranks by points; equal points share a rank.
func (g *Game) Standings() []game.Standing {
	out := make([]game.Standing, 0, len(g.P))
	for i := range g.P {
		out = append(out, game.Standing{PlayerID: g.P[i].ID, Name: g.P[i].Name, Score: g.P[i].Score})
	}
	slices.SortStableFunc(out, func(a, b game.Standing) int { return b.Score - a.Score })
	for i := range out {
		out[i].Rank = i + 1
		if i > 0 && out[i].Score == out[i-1].Score {
			out[i].Rank = out[i-1].Rank
		}
	}
	return out
}
