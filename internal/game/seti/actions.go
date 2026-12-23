package seti

import (
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
)

// opt is something a player can choose. Ids are read by the table (to light up
// a planet, a card...) and by the bots.
type opt struct {
	ID   string `json:"id"`
	Text string `json:"text"`
}

// question is a decision an effect needs.
type question struct {
	Kind  string `json:"kind"`
	Title string `json:"title"`
	Opts  []opt  `json:"opts"`
	Auto  bool   `json:"-"` // a single option needs no asking
}

func ints(parts []string) []int {
	out := make([]int, len(parts))
	for i, s := range parts {
		out[i], _ = strconv.Atoi(s)
	}
	return out
}

// Tech tiles: four of each kind.
const (
	techFleet  = iota // two probes, launches one at once
	techRocks         // asteroids give publicity and do not slow down
	techSoft          // landing costs one less
	techMoon          // moons
	techWide          // Earth's sector or a neighbour, two data at once
	techHand          // a signal for a card from the hand
	techInner         // pay publicity: Mercury's sector
	techDeploy        // pay energy: launch or move
	techCredit
	techEnergy
	techCard
	techPub
)

type techTile struct {
	Name string `json:"name"`
	Text string `json:"text"`
}

var techs = [12]techTile{
	{"함대 운용", "우주에 탐사선을 2대까지. 받는 즉시 [launch] 발사"},
	{"소행성 항법", "소행성 방문 시 [pub]1, 떠날 때 추가 이동 없음"},
	{"연착륙", "착륙 비용 [en]1 할인"},
	{"위성 착륙", "행성 대신 위성에도 착륙 가능"},
	{"광각 관측", "스캔의 지구 신호를 이웃 구역에도. 받는 즉시 [data]2"},
	{"기록 대조", "스캔 중 손 카드 1장을 버려 그 색 구역에 [sig]"},
	{"수성 중계", "스캔 중 [pub]1을 내고 수성 구역에 [sig]"},
	{"원격 전개", "스캔 중 [en]1을 내고 [launch] 발사 또는 [move]1"},
	{"크레딧 회로", "아랫칸 [cr]1"},
	{"에너지 회로", "아랫칸 [en]1"},
	{"카드 회로", "아랫칸 [card]1"},
	{"홍보 회로", "아랫칸 [pub]1"},
}

var lowerFx = map[int]string{techCredit: "cr", techEnergy: "en", techCard: "card", techPub: "pub"}

// computerSlots take the computer techs; the other two spaces have their own
// rewards.
var computerSlots = []int{0, 2, 4, 5}

func (p *player) has(tech int) bool { return p.Techs[tech] || p.Borrowed == tech }

func (g *Game) probeLimit(p int) int {
	n := 1
	if g.P[p].has(techFleet) {
		n++
	}
	if g.P[p].Agency == dynamics {
		n++
	}
	return n
}

func (g *Game) canLaunch(p int) bool { return len(g.P[p].Probes) < g.probeLimit(p) }

func (g *Game) landCost(p, pl int) int {
	cost := 3
	for i := range g.P {
		if g.P[i].Orbits[pl] > 0 {
			cost = 2
		}
	}
	if g.neutralOrbit(pl) {
		cost = 2
	}
	if g.P[p].has(techSoft) {
		cost--
	}
	return cost
}

// neutralOrbit: a neutral quick start may have left an orbiter; it took the
// first-orbiter bonus without belonging to anybody.
func (g *Game) neutralOrbit(pl int) bool {
	if !g.FirstO[pl] {
		return false
	}
	for i := range g.P {
		if g.P[i].Orbits[pl] > 0 {
			return false
		}
	}
	return true
}

func (g *Game) techCost(p int) int {
	if g.P[p].Agency == fenwick {
		return 5
	}
	return 6
}

func (g *Game) analyzeCost(p int) int {
	if g.P[p].Agency == deepSky {
		return 0
	}
	return 1
}

func cardName(c int) string { return deckCards[c].Name }

// moves are all options of the player whose turn it is.
func (g *Game) moves(p int) []opt {
	if g.T.Ending > 0 {
		return nil
	}
	out := g.freeMoves(p)
	if g.T.Main {
		return append(out, opt{"end", "차례 끝내기"})
	}
	me := &g.P[p]
	add := func(id, text string, args ...any) {
		if !g.quiet {
			text = fmt.Sprintf(text, args...)
		}
		out = append(out, opt{id, text})
	}
	if me.Cr >= 2 && g.canLaunch(p) {
		add("launch", "[launch] 탐사선 발사 — [cr]2")
	}
	for k, at := range me.Probes {
		pl := g.planetAt(at.R, at.S)
		if pl < 0 || pl == earth {
			continue
		}
		if me.Cr >= 1 && me.En >= 1 {
			add(fmt.Sprintf("orbit:%d", k), "[orbit] %s 궤도 탐사 — [cr]1 [en]1", planets[pl].Name)
		}
		if cost := g.landCost(p, pl); me.En >= cost {
			add(fmt.Sprintf("land:%d:p", k), "[land] %s 착륙 — [en]%d", planets[pl].Name, cost)
			if me.has(techMoon) {
				for m := range moons {
					if moons[m].Planet == pl && g.Moons[m] == nobody {
						add(fmt.Sprintf("land:%d:%d", k, m), "[land] %s의 위성 %s 착륙 — [en]%d", planets[pl].Name, moons[m].Name, cost)
					}
				}
			}
		}
	}
	if me.Cr >= 1 && me.En >= 2 {
		add("scan", "[scan] 근거리 항성 스캔 — [cr]1 [en]2")
	}
	if c := g.analyzeCost(p); me.Top == topSpaces && me.En >= c {
		add("analyze", "[trace-blue] 데이터 분석 — [en]%d", c)
	}
	if c := g.techCost(p); me.Pub >= c && len(g.techOpts(p, "any")) > 0 {
		add("tech", "[tech] 기술 개발 — [pub]%d", c)
	}
	for _, c := range me.Hand {
		if deckCards[c].Cost <= me.Cr {
			add(fmt.Sprintf("play:%d", c), "%s 사용 — [cr]%d", cardName(c), deckCards[c].Cost)
		}
	}
	switch me.Agency {
	case futurespan:
		if me.Prepared >= 0 && me.Score >= me.PreparedAt {
			add("future", "준비한 카드 %s 무료로 사용", cardName(me.Prepared))
		}
	case xenolab:
		if !me.Marks[0] && me.Cr >= 1 && g.canLaunch(p) {
			add("xeno:0", "[launch] 제노랩 발사 — [cr]1")
		}
		if !me.Marks[1] && me.En >= 2 {
			add("xeno:1", "[scan] 제노랩 스캔 — [en]2")
		}
		if !me.Marks[2] && me.Pub >= 4 && len(g.techOpts(p, "any")) > 0 {
			add("xeno:2", "[tech] 제노랩 기술 개발 — [pub]4")
		}
	}
	add("pass", "이번 라운드 패스")
	return out
}

// stepCost is what it takes to leave a space.
func (g *Game) stepCost(p int, at cell) int {
	if c, _ := g.top(at.R, at.S); c == 'a' && !g.P[p].has(techRocks) && !(g.T.NoAst && p == g.Cur) {
		return 2
	}
	return 1
}

// flyer returns the position of a probe, or of a capsule from 100 on.
func (g *Game) flyer(p, k int) *cell {
	if k >= 100 {
		return &g.P[p].Caps[k-100].At
	}
	return &g.P[p].Probes[k]
}

func (g *Game) flyers(p int) []int {
	out := upTo(len(g.P[p].Probes))
	for i := range g.P[p].Caps {
		out = append(out, 100+i)
	}
	return out
}

func (g *Game) spaceName(c cell) string {
	if pl := g.planetAt(c.R, c.S); pl >= 0 {
		return planets[pl].Name
	}
	switch t, _ := g.top(c.R, c.S); t {
	case 'a':
		return "소행성"
	case 'c':
		return "혜성"
	}
	return "빈 우주"
}

// steps are the moves a player can make with free steps and energy. skip lists
// the flyers that may not move.
func (g *Game) steps(p, free, energy int, skip string) []opt {
	var out []opt
	for _, k := range g.flyers(p) {
		if slices.Contains(strings.Split(skip, ","), strconv.Itoa(k)) {
			continue
		}
		at := *g.flyer(p, k)
		cost := g.stepCost(p, at)
		pay := max(0, cost-free)
		if pay > energy {
			continue
		}
		what := "탐사선"
		if k >= 100 {
			what = "캡슐"
		}
		for _, to := range neighbours(at) {
			t := ""
			if !g.quiet {
				t = fmt.Sprintf("%s 이동 → %s", what, g.spaceName(to))
				if pay > 0 {
					t += fmt.Sprintf(" — [en]%d", pay)
				}
			}
			out = append(out, opt{fmt.Sprintf("mv:%d:%d:%d", k, to.R, to.S), t})
		}
	}
	return out
}

func (g *Game) move(p, k int, to cell) {
	at := g.flyer(p, k)
	from := *at
	*at = to
	card := -1
	if k >= 100 {
		card = g.P[p].Caps[k-100].Card
	}
	if p == g.Cur {
		g.T.Moved++
		g.T.SameRing = g.T.SameRing || from.R == to.R
	}
	g.visit(p, to, card)
	g.watch()
}

// freeMoves are the free actions.
func (g *Game) freeMoves(p int) []opt {
	me := &g.P[p]
	var out []opt
	add := func(id, text string, args ...any) {
		if !g.quiet {
			text = fmt.Sprintf(text, args...)
		}
		out = append(out, opt{id, text})
	}
	out = append(out, g.steps(p, 0, me.En, "")...)
	if me.Data > 0 {
		if me.Top < topSpaces {
			add("data:t", "[data] 컴퓨터 윗줄 %d번째 칸에 데이터 놓기", me.Top+1)
		}
		for _, c := range computerSlots {
			if me.Slots[c] >= 0 && !me.Low[c] && me.Top > c {
				add(fmt.Sprintf("data:b:%d", c), "[data] 아랫칸에 데이터 놓기 — [%s]1", lowerFx[me.Slots[c]])
			}
		}
	}
	for _, c := range me.Hand {
		add(fmt.Sprintf("corner:%d", c), "%s 버리기 — %s", cardName(c), sayFx(deckCards[c].Corner))
	}
	for _, m := range me.Missions {
		if c := &deckCards[m.Card]; c.Cond != "" && g.holds(p, c.Cond, m.Card) {
			add(fmt.Sprintf("done:%d", m.Card), "임무 완료: %s — %s", c.Name, sayFx(c.Reward))
		}
	}
	have := map[string]int{"cr": me.Cr, "en": me.En, "card": len(me.Hand)}
	for _, a := range []string{"cr", "en", "card"} {
		for _, b := range []string{"cr", "en", "card"} {
			if have[a] >= 2 && (a != b || a == "card") {
				add("ex:"+a+":"+b, "교환: [%s]2 → [%s]1", a, map[string]string{"cr": "cr", "en": "en", "card": "pick"}[b])
			}
		}
	}
	if me.Pub >= 3 {
		add("buy", "카드 구매 — [pub]3 → [pick]1")
	}
	for c, n := range me.Glyphs {
		if s := slices.Index(g.GlyphSlot[:], c); n > 0 && s >= 0 && g.found(glyph) >= 0 {
			add(fmt.Sprintf("glyph:%d", c), "[gl-%s]1 쓰기 — %s", glyphKeys[c], sayFx(glyphSlots[s]))
		}
	}
	return append(out, g.agencyMoves(p)...)
}

// agencyMoves are the once-per-round powers.
func (g *Game) agencyMoves(p int) []opt {
	me := &g.P[p]
	if me.Agency < 0 {
		return nil
	}
	var out []opt
	name := agencies[me.Agency].Name
	if me.Agency == futurespan && me.Prepared < 0 {
		for _, c := range me.Hand {
			out = append(out, opt{fmt.Sprintf("prep:%d", c), fmt.Sprintf("%s 준비 (%d점에 도달하면 무료)", cardName(c), me.Score+deckCards[c].Cost*10+5)})
		}
	}
	if me.OnceUsed || agencies[me.Agency].Once == "" {
		return out
	}
	ok := true
	switch me.Agency {
	case deepSky:
		ok = len(me.Hand) > 0
	case fenwick:
		ok = me.Pub >= 1
	case futurespan:
		ok = me.Prepared >= 0 && me.Score < me.PreparedAt
	case helion:
		ok = len(me.Hand) > 0 && slices.Contains(me.Techs[:8], true)
	case relay:
		ok = me.Pub >= 2
	case dynamics:
		ok = len(g.flyers(p)) > 0
	case sentinel:
		ok = g.T.Corner >= 0
	case turing:
		ok = slices.Contains(me.Techs[:8], false)
	}
	if ok {
		out = append(out, opt{"once", fmt.Sprintf("%s 능력: %s", name, agencies[me.Agency].Once)})
	}
	return out
}

// act carries out one of moves(); the caller has checked that it is legal.
func (g *Game) act(p int, id string) {
	me := &g.P[p]
	kind, rest, _ := strings.Cut(id, ":")
	args := strings.Split(rest, ":")
	n := ints(args)
	g.at = 0
	switch kind {
	case "launch", "orbit", "land", "scan", "analyze", "tech", "play", "future", "xeno", "pass":
		g.T.Main = true
		g.T.Signals = nil
	default:
		g.free = true
		defer func() { g.free = false }()
	}
	switch kind {
	case "end":
		g.T.Ending = 1
	case "launch":
		me.Cr -= 2
		g.launch(p)
	case "orbit":
		me.Cr--
		me.En--
		g.toOrbit(p, n[0])
	case "land":
		at := me.Probes[n[0]]
		me.En -= g.landCost(p, g.planetAt(at.R, at.S))
		target := -1
		if args[1] != "p" {
			target = n[1]
		}
		g.toLand(p, n[0], target, "", -1)
	case "scan":
		me.Cr--
		me.En -= 2
		g.push(eff{K: "scan", P: p, N: 1, Card: -1})
	case "analyze":
		me.En -= g.analyzeCost(p)
		me.Top, me.Low = 0, [topSpaces]bool{}
		g.note(p, "🧬 데이터를 분석했습니다")
		g.grant(p, -1, "trace:blue")
	case "tech":
		me.Pub -= g.techCost(p)
		g.grant(p, -1, "tech:any")
	case "xeno":
		me.Marks[n[0]] = true
		switch n[0] {
		case 0:
			me.Cr--
			g.launch(p)
		case 1:
			me.En -= 2
			g.push(eff{K: "scan", P: p, N: 1, Card: -1})
		case 2:
			me.Pub -= 4
			g.grant(p, -1, "tech:any")
		}
	case "play":
		g.drop(p, n[0])
		me.Cr -= deckCards[n[0]].Cost
		g.play(p, n[0], true)
	case "future":
		c := me.Prepared
		me.Prepared = -1
		g.play(p, c, false)
	case "pass":
		g.note(p, "🌙 이번 라운드를 마칩니다")
		g.push(
			eff{K: "discardto", P: p, N: handLimit, Card: -1},
			eff{K: "passed", P: p, N: 1, Card: -1},
			eff{K: "endcard", P: p, N: 1, Card: -1},
			eff{K: "sleep", P: p, N: 1, Card: -1},
		)
	case "mv":
		me.En -= g.stepCost(p, *g.flyer(p, n[0]))
		g.move(p, n[0], cell{n[1], n[2]})
	case "data":
		g.placeData(p, args)
	case "corner":
		g.drop(p, n[0])
		g.toss(n[0])
		g.cornerUse(p, n[0], true)
	case "done":
		g.finish(p, n[0])
	case "ex":
		if args[0] == "card" {
			g.push(eff{K: "discard", P: p, N: 2, Card: -1}, eff{K: exchangeKind(args[1]), P: p, N: 1, Card: -1})
			return
		}
		g.gain(p, args[0], -2)
		g.push(eff{K: exchangeKind(args[1]), P: p, N: 1, Card: -1})
	case "buy":
		me.Pub -= 3
		g.grant(p, -1, "pick")
	case "glyph":
		me.Glyphs[n[0]]--
		g.GlyphBank = append(g.GlyphBank, n[0])
		g.grant(p, -1, glyphSlots[slices.Index(g.GlyphSlot[:], n[0])])
	case "prep":
		g.drop(p, n[0])
		me.Prepared, me.PreparedAt = n[0], me.Score+deckCards[n[0]].Cost*10+5
		g.note(p, "%s 카드를 준비합니다", cardName(n[0]))
	case "once":
		me.OnceUsed = true
		g.once(p)
	}
}

func exchangeKind(k string) string {
	if k == "card" {
		return "pick"
	}
	return k
}

func (g *Game) once(p int) {
	me := &g.P[p]
	g.note(p, "🏢 %s의 능력을 씁니다", agencies[me.Agency].Name)
	switch me.Agency {
	case cosmos:
		me.Marks = [3]bool{}
		g.grant(p, -1, "pick")
	case deepSky:
		g.push(eff{K: "swap", P: p, N: 1, Card: -1, S: -1})
	case fenwick:
		me.Pub--
		g.grant(p, -1, "pick:corner")
	case futurespan:
		me.PreparedAt += 3
		g.grant(p, -1, "card")
	case helion:
		me.Marks = [3]bool{}
		g.push(eff{K: "scrap", P: p, N: 1, Card: -1}, eff{K: "income", P: p, N: 1, Card: -1})
	case relay:
		me.Pub -= 2
		g.grant(p, -1, "pick:income")
	case dynamics:
		g.push(eff{K: "step", P: p, N: 2, Card: -1})
	case sentinel:
		g.cornerUse(p, g.T.Corner, false)
		g.T.Corner = -1
	case stratus:
		for i := len(g.Row) - 1; i >= 0; i-- {
			if g.Row[i] >= 0 {
				g.cornerUse(p, g.Row[i], false)
			}
		}
	case turing:
		g.push(eff{K: "borrow", P: p, N: 1, Card: -1})
	}
}

// drop takes a card out of the hand.
func (g *Game) drop(p, c int) {
	h := &g.P[p].Hand
	if i := slices.Index(*h, c); i >= 0 {
		*h = slices.Delete(*h, i, i+1)
	}
}

// cornerUse gives a card's free action. Discarding a card for it sets off the
// missions about that.
func (g *Game) cornerUse(p, c int, discarded bool) {
	fx := deckCards[c].Corner
	if discarded {
		k, _, _ := strings.Cut(strings.Fields(fx)[len(strings.Fields(fx))-1], "*")
		g.event(p, happening{k: "corner", a: k})
	}
	g.grant(p, -1, fx)
}

// play resolves a card used as a main action.
func (g *Game) play(p, c int, paid bool) {
	k := &deckCards[c]
	g.note(p, "🃏 %s", k.Name)
	g.T.Play, g.T.Fate = c, ""
	g.push(eff{K: "stow", P: p, N: 1, Card: c})
	if g.P[p].Agency == relay && (k.mission() || k.Cond != "" && k.Cond != "@") {
		g.gain(p, "pub", 1)
	}
	if g.P[p].Agency == cosmos {
		g.push(eff{K: "cosmos", P: p, N: 1, Card: -1, S: k.Sector})
	}
	if k.Mars {
		g.event(p, happening{k: "mars"})
	}
	if paid && k.Cost > 0 {
		g.event(p, happening{k: "pay", a: strconv.Itoa(k.Cost)})
	}
	g.grant(p, c, k.Fx)
}

// stow puts a played card where it belongs.
func (g *Game) stow(p, c int) {
	me := &g.P[p]
	k := &deckCards[c]
	if k.Alien < 0 {
		g.T.Corner = c
	}
	g.T.Play = -1
	if k.Cond == "@" {
		me.Messages = append(me.Messages, message{me.Score + 15, c})
		return
	}
	switch g.T.Fate {
	case "hand":
		me.Hand = append(me.Hand, c)
		g.T.Fate = ""
		return
	case "tuck":
		g.T.Fate = ""
		return
	}
	if k.End != "" {
		me.Ends = append(me.Ends, c)
	}
	switch {
	case k.mission():
		me.Missions = append(me.Missions, mission{Card: c})
	case k.End == "":
		g.toss(c)
	}
}

// finish completes a conditional mission.
func (g *Game) finish(p, c int) {
	me := &g.P[p]
	i := slices.IndexFunc(me.Missions, func(m mission) bool { return m.Card == c })
	if i < 0 {
		return
	}
	me.Missions = slices.Delete(me.Missions, i, i+1)
	me.DoneCards++
	g.note(p, "🎯 임무 완료: %s", cardName(c))
	g.event(p, happening{k: "mission"})
	g.grant(p, c, deckCards[c].Reward)
}

func (g *Game) placeData(p int, args []string) {
	me := &g.P[p]
	me.Data--
	if args[0] == "b" {
		c := ints(args)[1]
		me.Low[c] = true
		g.grant(p, -1, lowerFx[me.Slots[c]])
		return
	}
	c := me.Top
	me.Top++
	switch {
	case c == 1:
		g.gain(p, "pub", 1)
	case c == 3:
		g.grant(p, -1, "income")
	case me.Slots[c] >= 0:
		g.score(p, 2, "컴퓨터")
	}
}

// ---------- gains ----------

func (g *Game) score(p, n int, from string) {
	me := &g.P[p]
	me.Score = max(0, me.Score+n)
	if me.From != nil {
		me.From[from] += n
	}
}

// gain changes a resource, within its limit.
func (g *Game) gain(p int, k string, n int) {
	me := &g.P[p]
	if me.Rival {
		g.rivalGain(k, n)
		return
	}
	switch k {
	case "vp":
		g.score(p, n, "행성과 신호")
	case "cr":
		me.Cr += n
	case "en":
		me.En += n
	case "pub":
		me.Pub = min(maxPub, me.Pub+n)
	case "data":
		me.Data = min(maxData, me.Data+n)
	case "tok":
		me.Tok += n
	case "exo":
		me.Exo += n
	case "card":
		me.Hand = append(me.Hand, g.take(n)...)
	}
}

// earn raises the income by one and pays it at once.
func (g *Game) earn(p int, k string) {
	me := &g.P[p]
	me.Income = maps.Clone(me.Income)
	me.Income[k]++
	g.gain(p, k, 1)
}

// tuck puts a card under the income card.
func (g *Game) tuck(p, c int) {
	me := &g.P[p]
	k := deckCards[c].Income
	me.Tucked = maps.Clone(me.Tucked)
	me.Tucked[k]++
	g.earn(p, k)
	g.note(p, "📥 수입 증가 [%s]", k)
	g.event(p, happening{k: "income"})
}

// ---------- probes ----------

func (g *Game) launch(p int) {
	home, _ := g.whereIs(earth)
	g.P[p].Probes = append(g.P[p].Probes, home)
	g.note(p, "🚀 탐사선을 발사했습니다")
	if g.P[p].Agency == sentinel {
		g.push(eff{K: "mark", P: p, N: 1, Card: -1, S: home.S})
	}
	g.event(p, happening{k: "launch"})
}

func (g *Game) unlaunch(p, k int) cell {
	ps := &g.P[p].Probes
	at := (*ps)[k]
	*ps = slices.Delete(slices.Clone(*ps), k, k+1)
	return at
}

func (g *Game) withCards(kind int, fx string) string {
	return strings.ReplaceAll(fx, "acard", fmt.Sprintf("acard:%d", g.found(kind)))
}

func (g *Game) toOrbit(p, k int) {
	at := g.unlaunch(p, k)
	pl := g.planetAt(at.R, at.S)
	g.P[p].Orbits[pl]++
	g.T.Body, g.T.Sector = pl, at.S
	fx := planets[pl].Orbit
	if !g.FirstO[pl] {
		fx = planets[pl].FirstOrbit + " " + fx
	}
	g.FirstO[pl] = true
	g.note(p, "🛰️ %s에 궤도선을 놓았습니다", planets[pl].Name)
	g.event(p, happening{k: "orbit", a: planets[pl].Key})
	g.grant(p, -1, g.withCards(oumu, fx))
}

// toLand lands a probe on its planet, or on a moon. how is the card's twist.
func (g *Game) toLand(p, k, target int, how string, card int) {
	at := g.unlaunch(p, k)
	pl := g.planetAt(at.R, at.S)
	g.T.Body, g.T.Sector = pl, at.S
	fx, name := planets[pl].Land, planets[pl].Name
	if target >= 0 {
		m := &moons[target]
		fx, name = m.Fx, m.Name
		if g.Moons[target] == nobody {
			g.Moons[target] = p
		}
		g.P[p].Moons[target] = true
	} else {
		if how == "reuse" && g.landers(pl) > 0 {
			g.T.Fate = "hand"
		}
		g.P[p].Lands[pl]++
		data := 0
		if n := g.FirstL[pl]; n < len(planets[pl].FirstData) {
			data = planets[pl].FirstData[n]
			g.FirstL[pl]++
		} else if how == "again" {
			data = planets[pl].FirstData[0]
		}
		if data > 0 {
			fx = fmt.Sprintf("data*%d %s", data, fx)
		}
	}
	switch {
	case how == "rover" && (target >= 0 || pl == mars || pl == mercury):
		fx += " vp*4"
	case how == "oumuamua" && pl == oumuamua:
		fx += " vp*3"
	}
	g.note(p, "🛬 %s에 착륙했습니다", name)
	g.event(p, happening{k: "land", a: planets[pl].Key})
	g.grant(p, card, fx)
}

func (g *Game) landers(pl int) int {
	n := 0
	for i := range g.P {
		n += g.P[i].Lands[pl]
	}
	return n
}

// visit is a probe or capsule arriving on a space, on its own or pushed.
func (g *Game) visit(p int, at cell, card int) {
	me := &g.P[p]
	mine := p == g.Cur && g.Phase == PhasePlay
	kind, _ := g.top(at.R, at.S)
	pl := g.planetAt(at.R, at.S)
	place := ""
	pub := 0
	switch {
	case pl == earth:
		place = "earth"
	case pl >= 0:
		place, pub = planets[pl].Key, 1
	case kind == 'c':
		place, pub = "comet", 1
	case kind == 'a':
		place = "asteroid"
		if me.has(techRocks) && !me.Rival {
			pub = 1
		}
	default:
		return
	}
	if mine {
		fresh := !slices.Contains(g.T.Visited, place)
		if fresh {
			g.T.Visited = append(g.T.Visited, place)
		}
		if g.T.Sail && fresh && pl >= 0 {
			g.score(p, 1, "카드와 임무")
		}
		if g.T.NoPub {
			pub = 0
		}
	}
	if pl >= 0 && g.GlyphPlanet[pl] > 0 && g.found(glyph) >= 0 {
		c := g.GlyphPlanet[pl] - 1
		g.GlyphPlanet[pl] = 0
		g.giveGlyph(p, c)
	}
	g.event(p, happening{k: "visit", a: place, card: card})
	if card >= 0 {
		g.deliver(p, card, place)
	}
	if pub > 0 && mine && g.T.Sling && pl >= 0 {
		g.push(eff{K: "slingshot", P: p, N: 1, Card: -1})
	} else if pub > 0 {
		g.gain(p, "pub", pub)
	}
}

// ---------- signals ----------

// mark puts a signal on a star's track.
func (g *Game) mark(p, s int, noData bool) {
	st := &g.Star[s]
	n := len(st.Marks)
	st.Marks = append(st.Marks, p)
	if p == g.Cur {
		g.T.Signals = append(g.T.Signals, s)
	}
	if n < stars[s].Size && !noData {
		g.gain(p, "data", 1)
	}
	switch {
	case s == oumStar && n == 0:
		g.gain(p, "vp", 1)
	case s == oumStar && n == 2, s != oumStar && n == 1:
		g.gain(p, "vp", 2)
	}
	g.note(p, "📡 %s에 신호 (%d/%d)", stars[s].Name, n+1, stars[s].Size)
	if stars[s].Color >= 0 {
		g.event(p, happening{k: "sig", a: colorKeys[stars[s].Color]})
	}
}

// ranking orders the seats on a star: most signals, then the latest one.
func (g *Game) ranking(s int) []int {
	marks := g.Star[s].Marks
	count, last := map[int]int{}, map[int]int{}
	var who []int
	for i, m := range marks {
		if count[m] == 0 {
			who = append(who, m)
		}
		count[m]++
		last[m] = i
	}
	slices.SortFunc(who, func(a, b int) int {
		if count[a] != count[b] {
			return count[b] - count[a]
		}
		return last[b] - last[a]
	})
	return who
}

// complete settles a full star.
func (g *Game) complete(s int) {
	who := g.ranking(s)
	st := &g.Star[s]
	i := slices.IndexFunc(who, func(p int) bool { return p >= 0 })
	if i < 0 {
		st.Marks = nil
		return
	}
	winner := who[i]
	rest := slices.Delete(slices.Clone(who), i, i+1)
	for _, p := range who {
		if p >= 0 {
			g.gain(p, "pub", 1)
		}
	}
	fx := stars[s].First
	if len(st.Wins) > 0 {
		fx = stars[s].Again
	}
	st.Wins = append(st.Wins, winner)
	st.Marks = nil
	if len(rest) > 0 {
		st.Marks = []int{rest[0]}
	}
	g.T.Completed = true
	g.note(winner, "🌟 %s 구역에서 승리했습니다", stars[s].Name)
	if c := stars[s].Color; c >= 0 {
		g.event(winner, happening{k: "won", a: colorKeys[c]})
		if sec := slices.Index(g.Sky[:], s); g.GlyphStar[sec] > 0 && g.found(glyph) >= 0 {
			c := g.GlyphStar[sec] - 1
			g.GlyphStar[sec] = 0
			g.giveGlyph(winner, c)
		}
	}
	g.grant(winner, -1, fx)
	g.watch()
}

// ---------- events ----------

// happening is something missions and objectives look out for.
type happening struct {
	k, a string
	al   int // species of a trace
	card int // of a capsule
}

func (g *Game) matches(on string, h happening, p, card int) bool {
	k, a, _ := strings.Cut(on, ":")
	switch k {
	case "ol":
		return h.k == "orbit" || h.k == "land"
	case "mars":
		return h.k == "mars" || (h.k == "orbit" || h.k == "land") && h.a == "mars"
	case "deliver":
		return h.k == "deliver" && h.a == a && h.card == card
	}
	if k != h.k {
		return false
	}
	switch a {
	case "", "any":
		return true
	case "this":
		return card >= 0 && g.Aliens[h.al].Kind == deckCards[card].Alien && g.Aliens[h.al].Found
	case "planet":
		return planetIndex(h.a) >= 0 && h.a != "earth"
	case "orbited":
		pl := planetIndex(h.a)
		return pl >= 0 && g.P[p].Orbits[pl] > 0
	}
	return a == h.a
}

// event tells the missions. One happening covers one circle.
func (g *Game) event(p int, h happening) {
	me := &g.P[p]
	if me.Rival || g.Phase != PhasePlay {
		return
	}
	g.agencyEvent(p, h)
	if g.Rival != nil {
		g.objectiveEvent(p, h)
	}
	var hits []string
	for _, m := range me.Missions {
		for i, c := range deckCards[m.Card].Circles {
			if m.Done>>i&1 == 0 && g.matches(c.on, h, p, m.Card) {
				hits = append(hits, fmt.Sprintf("k:%d:%d", m.Card, i))
			}
		}
	}
	if len(hits) == 1 {
		g.cover(p, hits[0])
	} else if len(hits) > 1 {
		g.push(eff{K: "circle", P: p, N: 1, Card: -1, Sub: strings.Join(hits, ",")})
	}
}

// cover marks a circle of a trigger mission.
func (g *Game) cover(p int, id string) {
	n := ints(strings.Split(id, ":"))
	me := &g.P[p]
	i := slices.IndexFunc(me.Missions, func(m mission) bool { return m.Card == n[1] })
	if i < 0 {
		return
	}
	c := &deckCards[n[1]]
	me.Missions[i].Done |= 1 << n[2]
	g.note(p, "◉ %s: %s", c.Name, sayTrigger(c.Circles[n[2]].on))
	if int(me.Missions[i].Done) == 1<<len(c.Circles)-1 {
		me.Missions = slices.Delete(me.Missions, i, i+1)
		me.DoneCards++
		g.note(p, "🎯 임무 완료: %s", c.Name)
		g.event(p, happening{k: "mission"})
	}
	g.grant(p, n[1], c.Circles[n[2]].fx)
}

func (g *Game) agencyEvent(p int, h happening) {
	me := &g.P[p]
	switch {
	case me.Agency == helion && h.k == "tech":
		if i := slices.Index(techKinds, h.a); i >= 0 && !me.Marks[i] {
			me.Marks[i] = true
			g.grant(p, -1, []string{"en", "tok", "data"}[i])
		}
	case me.Agency == turing && h.k == "tech" && h.a == "comp":
		g.gain(p, "pub", 1)
	case me.Agency == xenolab && h.k == "trace":
		me.Marks[traceIndex(h.a)] = false
	}
}

// watch pays what a card promised for something this turn.
func (g *Game) watch() {
	for i := 0; i < len(g.T.Watch); i++ {
		w := g.T.Watch[i]
		ok := false
		switch w.Cond {
		case "sector":
			ok = g.T.Completed
		case "samering":
			ok = g.T.SameRing
		case "planets2":
			n := 0
			for _, v := range g.T.Visited {
				if pl := planetIndex(v); pl >= 0 {
					n++
				}
			}
			ok = n >= 2
		default:
			_, a, _ := strings.Cut(w.Cond, ":")
			ok = slices.Contains(g.T.Visited, a)
		}
		if ok {
			g.T.Watch = slices.Delete(slices.Clone(g.T.Watch), i, i+1)
			i--
			g.grantSub(g.Cur, w.Card, w.Fx)
		}
	}
}
