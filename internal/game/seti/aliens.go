package seti

import (
	"fmt"
	"slices"
	"strconv"
)

var discoveryFx = [2]string{"vp*5 pub", "vp*3 pub"}

const overflowFx = "vp*3"

const srcAlien = "외계종"

// grantFrom is grant with a name for where the points come from.
func (g *Game) grantFrom(p, card int, fx, from string) {
	es := parseFx(fx)
	for i := range es {
		es[i].P, es[i].Card = p, card
		if es[i].K == "vp" {
			es[i].A, es[i].Card = from, -1
		}
	}
	g.push(es...)
}

// spaceFx is the reward of a species space. The Mascamites' blue spaces appear
// as specimens are brought home.
func (g *Game) spaceFx(a, c, s int) string {
	al := &g.Aliens[a]
	if al.Kind == masca && c == 2 && s >= 2 {
		if s-2 < len(g.Shelf) {
			return specimens[g.Shelf[s-2]]
		}
		return ""
	}
	return g.withCards(al.Kind, speciesList[al.Kind].Spaces[c][s].Fx)
}

// open tells whether a player could mark a species space now.
func (g *Game) openSpace(p, a, c, s int) bool {
	al := &g.Aliens[a]
	me := &g.P[p]
	sp := &speciesList[al.Kind].Spaces[c][s]
	if !sp.Repeat && len(al.Marks[c][s]) > 0 {
		return false
	}
	if al.Kind == masca && c == 2 && s >= 2 && s-2 >= len(g.Shelf) {
		return false
	}
	data := me.Data
	if me.Rival { // it pays from what is beyond a full computer
		data = max(0, g.Rival.Data-topSpaces)
	}
	return data >= sp.Data && me.Exo >= sp.Exo && me.breached() >= sp.Level
}

func (p *player) breached() int {
	n := 0
	for _, b := range p.Security {
		if b {
			n++
		}
	}
	return n
}

func (g *Game) traceOpts(p int, color, twist string) []opt {
	var out []opt
	for a := range g.Aliens {
		al := &g.Aliens[a]
		for c := range traceKeys {
			if color != "any" && traceKeys[c] != color {
				continue
			}
			if twist == "same" && g.traces(p, a, c) == 0 {
				continue
			}
			if twist == "set" && min(g.traces(p, a, 0), g.traces(p, a, 1), g.traces(p, a, 2)) == 0 {
				continue
			}
			add := func(slot, text string) {
				name := fmt.Sprintf("외계종 %d", a+1)
				if al.Found {
					name = speciesList[al.Kind].Name
				}
				out = append(out, opt{fmt.Sprintf("tr:%d:%s:%s", a, traceKeys[c], slot), fmt.Sprintf("[trace-%s] %s — %s", traceKeys[c], name, text)})
			}
			if !al.Found {
				if al.Disc[c] == nobody {
					add("d", "발견 칸: "+sayFx(discoveryFx[a]))
				} else {
					add("o", "과잉 칸: "+sayFx(overflowFx))
				}
				continue
			}
			for s, sp := range speciesList[al.Kind].Spaces[c] {
				if !g.openSpace(p, a, c, s) {
					continue
				}
				text := ""
				if sp.Data > 0 {
					text = fmt.Sprintf("[data]%d 내고 ", sp.Data)
				}
				if sp.Exo > 0 {
					text = fmt.Sprintf("[exo]%d 내고 ", sp.Exo)
				}
				text += sayFx(g.spaceFx(a, c, s))
				if sp.Token > 0 {
					if t := g.GlyphSpace[c][sp.Token-1]; t > 0 {
						text += fmt.Sprintf(" [gl-%s]1", glyphKeys[t-1])
					}
				}
				if sp.Danger > 0 {
					text += fmt.Sprintf(" (대가 %d)", sp.Danger)
				}
				add(strconv.Itoa(s), text)
			}
			add("o", "과잉 칸: "+sayFx(overflowFx))
			if al.Kind == arkhos && !g.P[p].Security[c] && g.P[p].Cr >= arkhosBreach {
				add("b", fmt.Sprintf("과잉 칸에 놓고 [cr]%d로 봉인 풀기: %s, 큰 유산", arkhosBreach, sayFx(overflowFx)))
			}
		}
	}
	return out
}

// place puts a trace down.
func (g *Game) place(p, a, c int, slot string, e eff) {
	al := &g.Aliens[a]
	me := &g.P[p]
	fx := ""
	token := 0
	switch slot {
	case "d":
		al.Disc[c] = p
		fx = discoveryFx[a]
	case "o":
		al.Over[c] = append(slices.Clone(al.Over[c]), p)
		fx = overflowFx
	case "b":
		if !me.Rival {
			me.Cr -= arkhosBreach
		}
		me.Security[c] = true
		al.Over[c] = append(slices.Clone(al.Over[c]), p)
		fx = overflowFx + " major"
		g.note(p, "🔓 거신의 봉인을 풀었습니다")
	default:
		s, _ := strconv.Atoi(slot)
		sp := &speciesList[al.Kind].Spaces[c][s]
		fx = g.spaceFx(a, c, s)
		al.Marks[c][s] = append(slices.Clone(al.Marks[c][s]), p)
		me.Exo -= sp.Exo
		if me.Rival {
			g.Rival.Data -= sp.Data
		} else {
			me.Data -= sp.Data
		}
		if sp.Token > 0 {
			token = g.GlyphSpace[c][sp.Token-1]
			g.GlyphSpace[c][sp.Token-1] = 0
			if sp.Token == 2 {
				g.GlyphSpace[c][1] = g.bankGlyph()
			}
		}
	}
	name := fmt.Sprintf("외계종 %d", a+1)
	if al.Found {
		name = speciesList[al.Kind].Name
	}
	g.note(p, "👽 %s에 %s을 놓았습니다", name, traceName(traceKeys[c]))
	g.event(p, happening{k: "trace", a: traceKeys[c], al: a})
	if token > 0 {
		g.giveGlyph(p, token-1)
	}
	g.grantFrom(p, e.Card, fx, srcAlien)
	if e.K == "trace" && e.A == "any:count" {
		g.score(p, g.count(p, "trace:"+traceKeys[c], -1), "카드와 임무")
	}
}

// ---------- discovery ----------

// discover reveals a species whose three traces have been found.
func (g *Game) discover() bool {
	for a := range g.Aliens {
		al := &g.Aliens[a]
		if al.Found || slices.Contains(al.Disc[:], nobody) {
			continue
		}
		al.Found = true
		g.reveal(a)
		return true
	}
	return false
}

func (g *Game) reveal(a int) {
	al := &g.Aliens[a]
	sp := &speciesList[al.Kind]
	g.note(-1, "👽 외계종을 발견했습니다: %s", sp.Name)
	for c := range al.Marks {
		al.Marks[c] = make([][]int, len(sp.Spaces[c]))
	}
	al.Deck = slices.Clone(alienPool[al.Kind])
	g.shuffle(al.Deck)
	if len(al.Deck) > 0 {
		al.Open, al.Deck = al.Deck[0], al.Deck[1:]
	}
	finders := make([]int, len(g.P))
	for _, p := range al.Disc {
		if p >= 0 {
			finders[p]++
		}
	}
	find := fmt.Sprintf("acard:%d", a)
	switch al.Kind {
	case masca:
		bag := g.rng.Perm(len(specimens))
		g.Pool = [2][]int{bag[:3:3], bag[3:6:6]}
		g.Shelf = bag[6:]
	case anomaly:
		home := g.sectorOf(earth)
		for i, c := range g.rng.Perm(3) {
			g.Anomaly[c].Sector = wrap(home + 3*(i-1))
			g.Anomaly[c].Face = g.rng.Intn(2)
		}
	case centa:
		g.Messages = upTo(len(messages))
		for i := range g.P {
			g.P[i].Messages = append(g.P[i].Messages, message{g.P[i].Score + 15, -1})
		}
	case exert:
		find = "exertplay"
		g.ExertDeck = g.rng.Perm(len(exertians))
		top := 0
		for i := range g.P {
			top = max(top, g.P[i].Score)
			if !g.P[i].Rival {
				g.P[i].Exert, g.ExertDeck = g.ExertDeck[:3:3], g.ExertDeck[3:]
			}
		}
		g.ExertAt = []int{top + 20, top + 40}
	case glyph:
		for c := range glyphKeys {
			for range glyphCopies {
				g.GlyphBank = append(g.GlyphBank, c)
			}
		}
		g.shuffle(g.GlyphBank)
		for i := range g.GlyphSlot {
			g.GlyphSlot[i] = -1
		}
		for pl := range planets {
			if pl != earth && pl != oumuamua {
				g.GlyphPlanet[pl] = g.bankGlyph()
			}
		}
		for s := range g.GlyphStar {
			g.GlyphStar[s] = g.bankGlyph()
		}
		for c := range g.GlyphSpace {
			g.GlyphSpace[c] = [2]int{g.bankGlyph(), g.bankGlyph()}
		}
	case amoeba:
		g.Organelles[0] = organelleStart[0]
		for i, j := range g.rng.Perm(4) {
			g.Organelles[i+1] = organelleStart[j+1]
		}
	case arkhos:
		find = "minor"
		g.Explore = g.rng.Perm(len(arkhosDeck))[:arkhosCards]
	}
	order := g.order(g.Cur)
	slices.Reverse(order)
	for _, p := range order {
		for range finders[p] {
			e := parseOne(find)
			e.P = p
			if al.Kind == exert {
				e.A = "find"
			}
			g.push(e)
		}
	}
}

// ---------- in play ----------

// speciesSteps handles what species do between turns.
func (g *Game) speciesSteps() bool {
	for _, i := range g.order(g.Cur) {
		p := &g.P[i]
		for k, m := range p.Messages {
			if p.Score < m.At {
				continue
			}
			p.Messages = slices.Delete(slices.Clone(p.Messages), k, k+1)
			p.Sent++
			switch {
			case m.Card >= 0:
				g.note(i, "💫 전언 도착: %s", cardName(m.Card))
				g.grant(i, m.Card, deckCards[m.Card].Reward)
			case p.Rival:
				g.rivalMessage(i)
			default:
				g.push(eff{K: "msg", P: i, N: 1, Card: -1})
			}
			return true
		}
		if p.ExHit < len(g.ExertAt) && p.Score >= g.ExertAt[p.ExHit] {
			p.ExHit++
			g.push(eff{K: "exertplay", P: i, N: 1, Card: -1, S: p.ExHit - 1})
			return true
		}
	}
	return false
}

// nextAnomaly is the colour of the anomaly Earth meets next, or -1. Earth
// moves one sector down with every turn of the discs.
func (g *Game) nextAnomaly() int {
	if g.found(anomaly) < 0 {
		return -1
	}
	home := g.sectorOf(earth)
	best, far := -1, sectors+1
	for c := range g.Anomaly {
		d := wrap(home - g.Anomaly[c].Sector)
		if d == 0 {
			d = sectors
		}
		if d < far {
			best, far = c, d
		}
	}
	return best
}

// holder has the highest trace of a colour on a species board, or nobody.
func (g *Game) holder(a, c int) int {
	m := g.Aliens[a].Marks[c]
	for s := len(m) - 1; s >= 0; s-- {
		if n := len(m[s]); n > 0 {
			return m[s][n-1]
		}
	}
	return nobody
}

// anomalies pays when the discs have carried Earth into one.
func (g *Game) anomalies() {
	a := g.found(anomaly)
	if a < 0 {
		return
	}
	home := g.sectorOf(earth)
	for c := range g.Anomaly {
		if g.Anomaly[c].Sector != home {
			continue
		}
		if p := g.holder(a, c); p >= 0 {
			fx := anomalyFaces[c][g.Anomaly[c].Face]
			g.note(p, "👁️ 공허의 눈이 응답했습니다: %s", sayFx(fx))
			g.grantFrom(p, -1, fx, srcAlien)
		}
	}
}

// drift gives the rewards of all organelles in a section and moves them on.
func (g *Game) drift(p, c int) {
	if g.found(amoeba) < 0 || c < 0 {
		return
	}
	var here []int
	for o, at := range g.Organelles {
		if organelleSection[at] == c {
			here = append(here, o)
		}
	}
	for _, o := range here {
		g.Organelles[o] = g.nextPlace(g.Organelles[o])
	}
	for _, o := range here {
		g.grantFrom(p, -1, organelleFx[o], srcAlien)
	}
}

// nextPlace finds the next free place of an organelle's ring.
func (g *Game) nextPlace(at int) int {
	from, n := 0, 6
	if at >= 6 {
		from, n = 6, 3
	}
	for k := 1; k < n; k++ {
		to := from + (at-from+k)%n
		if !slices.Contains(g.Organelles[:], to) {
			return to
		}
	}
	return at
}

// bankGlyph takes a token from the bank, returned as colour+1.
func (g *Game) bankGlyph() int {
	if len(g.GlyphBank) == 0 {
		return 0
	}
	k := g.rng.Intn(len(g.GlyphBank))
	c := g.GlyphBank[k]
	g.GlyphBank = slices.Delete(slices.Clone(g.GlyphBank), k, k+1)
	return c + 1
}

// giveGlyph hands a token over. The first of a colour goes on the decoder.
func (g *Game) giveGlyph(p, c int) {
	if g.P[p].Rival {
		g.rivalGlyph(p, c)
		return
	}
	g.note(p, "[gl-%s] %s 문양을 얻었습니다", glyphKeys[c], glyphNames[c])
	if slices.Contains(g.GlyphSlot[:], c) {
		g.P[p].Glyphs[c]++
		return
	}
	g.push(eff{K: "decode", P: p, N: 1, Card: -1, S: c})
}

// ---------- specimens ----------

func poolOf(pl int) int {
	switch pl {
	case jupiter:
		return 0
	case saturn:
		return 1
	}
	return -1
}

func (g *Game) askSpecimen(p int, e eff, base string) *question {
	if g.found(masca) < 0 {
		return ask("", "", nil)
	}
	var where []int
	for j, pl := range []int{jupiter, saturn} {
		ok := len(g.Pool[j]) > 0
		switch {
		case e.K == "sample":
			ok = ok && g.T.Body == pl
		case e.S > 0: // the planet has been chosen
			ok = ok && e.S == j+1
		case base == "probe":
			at, _ := g.whereIs(pl)
			ok = ok && slices.Contains(g.P[p].Probes, at)
		}
		if ok {
			where = append(where, j)
		}
	}
	var out []opt
	if len(where) > 1 {
		return ask("specimen", "알을 찾아볼 행성을 고르세요", []opt{{"at:0", "목성"}, {"at:1", "토성"}})
	}
	for _, j := range where {
		for _, s := range g.Pool[j] {
			out = append(out, opt{fmt.Sprintf("sp:%d:%d", j, s), sayFx(specimens[s])})
		}
	}
	title := "보상을 받을 알을 고르세요"
	if e.K == "sample" {
		title = "캡슐에 실을 알을 고르세요"
	}
	return ask("specimen", title, out)
}

func (g *Game) tookSpecimen(e eff, kind string, n []int) {
	p := e.P
	if kind == "at" {
		e.S = n[0] + 1
		g.push(e)
		return
	}
	if e.K == "look" {
		g.grantFrom(p, e.Card, specimens[n[1]], srcAlien)
		return
	}
	g.Pool[n[0]] = slices.DeleteFunc(slices.Clone(g.Pool[n[0]]), func(s int) bool { return s == n[1] })
	at, _ := g.whereIs(g.T.Body)
	g.P[p].Caps = append(slices.Clone(g.P[p].Caps), capsule{at, n[1], e.Card})
	g.note(p, "🧬 레비아탄의 알을 캡슐에 실었습니다")
}

// deliver unloads a capsule that has reached where its mission wants it.
func (g *Game) deliver(p, card int, place string) {
	me := &g.P[p]
	i := slices.IndexFunc(me.Caps, func(c capsule) bool { return c.Card == card })
	if i < 0 || !slices.ContainsFunc(deckCards[card].Circles, func(c circle) bool { return c.on == "deliver:"+place }) {
		return
	}
	if !slices.ContainsFunc(me.Missions, func(m mission) bool { return m.Card == card }) {
		return
	}
	item := me.Caps[i].Item
	me.Caps = slices.Delete(slices.Clone(me.Caps), i, i+1)
	g.Shelf = append(slices.Clone(g.Shelf), item)
	g.note(p, "✨ 알이 부화했습니다: %s", sayFx(specimens[item]))
	g.event(p, happening{k: "deliver", a: place, card: card})
	for k := range g.Q {
		if g.Q[k].K == "spec" && g.Q[k].Card == card {
			g.Q[k].S = item
		}
	}
}
