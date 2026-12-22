package seti

import (
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
)

// Effects are resolved in two ways: ask() returns the question an effect needs,
// do() carries out those that need none. chosen() takes the answer.

const maxTokens = 2 // signal tokens in one scan

func (g *Game) found(kind int) int {
	for i := range g.Aliens {
		if g.Aliens[i].Found && g.Aliens[i].Kind == kind {
			return i
		}
	}
	return -1
}

// oum tells whether Oumuamua is out there.
func (g *Game) oum() bool { return g.found(oumu) >= 0 }

func colorStars(c int) []int {
	var out []int
	for s := range stars {
		if stars[s].Color == c {
			out = append(out, s)
		}
	}
	return out
}

// withOum adds Oumuamua's own track to the star of the sector it is in.
func (g *Game) withOum(list []int) []int {
	if !g.oum() {
		return list
	}
	if s := g.sectorOf(oumuamua); s >= 0 && slices.Contains(list, g.Sky[s]) && !slices.Contains(list, oumStar) {
		return append(slices.Clone(list), oumStar)
	}
	return list
}

func (g *Game) cardStars(c int) []int { return g.withOum(colorStars(deckCards[c].Sector)) }

// starsFor lists where a "sig" effect may go.
func (g *Game) starsFor(p int, e eff) []int {
	base, arg, _ := strings.Cut(e.A, ":")
	var out []int
	add := func(s int) {
		if s >= 0 && !slices.Contains(out, s) {
			out = append(out, s)
		}
	}
	switch base {
	case "any":
		for s := range oumStar {
			add(s)
		}
	case "probe", "around":
		for _, at := range g.P[p].Probes {
			add(g.Sky[at.S])
			if base == "around" {
				add(g.Sky[wrap(at.S-1)])
				add(g.Sky[wrap(at.S+1)])
			}
		}
	case "landed":
		if g.T.Sector >= 0 {
			add(g.Sky[g.T.Sector])
		}
	case "strong":
		for s := range g.Star {
			n := 0
			for _, m := range g.Star[s].Marks {
				if m == p {
					n++
				}
			}
			if n >= 3 {
				add(s)
			}
		}
		return out
	case "anomaly":
		if i := g.nextAnomaly(); i >= 0 {
			add(g.Sky[g.Anomaly[i].Sector])
		}
	case "star":
		add(starIndex(arg))
	case "planet":
		pl := planetIndex(arg)
		if s := g.sectorOf(pl); s >= 0 {
			add(g.Sky[s])
		}
	case "sector":
		s, _ := strconv.Atoi(arg)
		add(g.Sky[s])
	default:
		out = colorStars(colorIndex(base))
	}
	return g.withOum(out)
}

func ask(kind, title string, opts []opt) *question {
	return &question{Kind: kind, Title: title, Opts: opts}
}

func handOpts(p *player, prefix string, keep func(c int) bool) []opt {
	var out []opt
	for _, c := range p.Hand {
		if keep == nil || keep(c) {
			out = append(out, opt{fmt.Sprintf("%s:%d", prefix, c), cardName(c)})
		}
	}
	return out
}

func skip(text string) opt { return opt{"skip", text} }

func sigOpt(prefix string, s int) opt {
	return opt{fmt.Sprintf("%s:%d", prefix, s), stars[s].Name + "에 신호"}
}

// tail is the last n cards of a hand, which are the ones just drawn.
func tail(h []int, n int) []int { return h[max(0, len(h)-n):] }

// landings are the ways to end a probe's journey.
func (g *Game) landings(p int, orbit, land, moonsToo bool) []opt {
	var out []opt
	me := &g.P[p]
	for k, at := range me.Probes {
		pl := g.planetAt(at.R, at.S)
		if pl < 0 || pl == earth {
			continue
		}
		if orbit {
			out = append(out, opt{fmt.Sprintf("orbit:%d", k), "[orbit] " + planets[pl].Name + " 궤도 탐사"})
		}
		if !land {
			continue
		}
		out = append(out, opt{fmt.Sprintf("land:%d:p", k), "[land] " + planets[pl].Name + " 착륙"})
		for m := range moons {
			if moons[m].Planet == pl && g.Moons[m] == nobody && (moonsToo || me.has(techMoon)) {
				out = append(out, opt{fmt.Sprintf("land:%d:%d", k, m), "[land] 위성 " + moons[m].Name + " 착륙"})
			}
		}
	}
	return out
}

// ask returns what a player has to decide for an effect, or nil if there is
// nothing to decide. A question without options is dropped.
func (g *Game) ask(e eff) *question {
	p := e.P
	me := &g.P[p]
	if me.Rival {
		return nil
	}
	base, arg, _ := strings.Cut(e.A, ":")
	switch e.K {
	case "pick":
		var out []opt
		for i, c := range g.Row {
			if c >= 0 {
				out = append(out, opt{fmt.Sprintf("row:%d", i), cardName(c)})
			}
		}
		if len(g.Deck)+len(g.Discard) > 0 {
			out = append(out, opt{"deck", "덱 맨 위 카드"})
		}
		return ask("pick", "가져올 카드를 고르세요", out)
	case "acard":
		a := g.speciesOf(e)
		if a < 0 {
			return ask("", "", nil)
		}
		var out []opt
		if c := g.Aliens[a].Open; c >= 0 {
			out = append(out, opt{fmt.Sprintf("open:%d", a), cardName(c)})
		}
		if len(g.Aliens[a].Deck) > 0 {
			out = append(out, opt{fmt.Sprintf("blind:%d", a), "외계종 덱 맨 위 카드"})
		}
		return ask("acard", "외계종 카드를 고르세요", out)
	case "income":
		return ask("income", "수입으로 묻을 카드를 고르세요", handOpts(me, "inc", nil))
	case "move":
		q := ask("move", fmt.Sprintf("이동할 곳을 고르세요 (이동력 %d)", e.N), g.steps(p, e.N, me.En, ""))
		if len(q.Opts) > 0 {
			q.Opts = append(q.Opts, skip("이동 마치기"))
		}
		return q
	case "step":
		q := ask("move", "한 칸 움직일 탐사선을 고르세요", g.steps(p, 1, me.En, e.Sub))
		if len(q.Opts) > 0 {
			q.Opts = append(q.Opts, skip("이동 마치기"))
		}
		return q
	case "orbit", "ol", "land":
		if len(me.Probes) == 0 {
			return ask("", "", nil)
		}
		out := g.landings(p, e.K != "land", e.K != "orbit", base == "moon")
		if len(out) == 0 && me.En == 0 {
			return ask("", "", nil)
		}
		return ask("land", "탐사선으로 할 일을 고르세요", append(out, skip("하지 않기")))
	case "scanning":
		return ask("scan", "스캔: 신호를 놓으세요", g.scanOpts(p, e))
	case "sig":
		return g.askSig(p, e, base)
	case "pr":
		var out []opt
		for i := range g.P {
			for k, at := range g.P[i].Probes {
				key := fmt.Sprintf("%d.%d", i, k)
				if !slices.Contains(strings.Split(e.Sub, ","), key) {
					out = append(out, opt{fmt.Sprintf("pr:%d:%d", i, k), fmt.Sprintf("%s의 탐사선 (%s)", g.P[i].Name, stars[g.Sky[at.S]].Name)})
				}
			}
		}
		if len(out) > 0 {
			out = append(out, skip("그만 고르기"))
		}
		return ask("probe", fmt.Sprintf("신호를 놓을 탐사선을 고르세요 (%d대까지)", e.N), out)
	case "techpick":
		return ask("tech", "개발할 기술을 고르세요", g.techOpts(p, e.A))
	case "slot":
		var out []opt
		for _, c := range computerSlots {
			if me.Slots[c] < 0 {
				t := fmt.Sprintf("컴퓨터 %d번째 칸", c+1)
				if me.Top > c {
					t += " (이미 찬 칸: 윗줄 점수 없음)"
				}
				out = append(out, opt{fmt.Sprintf("slot:%d", c), t})
			}
		}
		return ask("slot", "컴퓨터 기술을 놓을 칸을 고르세요", out)
	case "trace":
		return ask("trace", traceName(base)+"을 놓을 곳을 고르세요", g.traceOpts(p, base, arg))
	case "either":
		var out []opt
		for i, a := range strings.Split(e.Sub, "/") {
			out = append(out, opt{fmt.Sprintf("alt:%d", i), sayAll(subFx(a))})
		}
		return ask("alt", "하나를 고르세요", out)
	case "unorbit", "unland":
		var out []opt
		for pl := range planets {
			if e.K == "unorbit" && me.Orbits[pl] > 0 {
				out = append(out, opt{fmt.Sprintf("rm:%d", pl), planets[pl].Name + " 궤도선"})
			}
			if e.K == "unland" && me.Lands[pl] > 0 {
				out = append(out, opt{fmt.Sprintf("rm:%d", pl), planets[pl].Name + " 착륙선"})
			}
		}
		if e.K == "unland" {
			for m := range moons {
				if g.Moons[m] == p {
					out = append(out, opt{fmt.Sprintf("rmm:%d", m), moons[m].Name + " 착륙선"})
				}
			}
		}
		if len(out) > 0 {
			out = append(out, skip("하지 않기"))
		}
		return ask("remove", "치울 말을 고르세요", out)
	case "osiris":
		var out []opt
		for k, at := range me.Probes {
			out = append(out, opt{fmt.Sprintf("osi:%d", k), fmt.Sprintf("탐사선 %d — [data]%d", k+1, g.osiris(at))})
		}
		q := ask("probe", "탐사선을 고르세요", out)
		q.Auto = true
		return q
	case "slingshot":
		return ask("alt", "행성 방문 보상을 고르세요", []opt{{"sling:pub", "[pub]1"}, {"sling:move", "[move]1"}})
	case "payad":
		var out []opt
		for n := 0; n <= me.Cr; n++ {
			out = append(out, opt{fmt.Sprintf("ad:%d", n), fmt.Sprintf("[cr]%d → [vp]%d [pub]%d", n, 2*n, 2*n)})
		}
		return ask("alt", "크레딧을 얼마나 낼까요?", out)
	case "triple":
		return ask("hand", "귀퉁이 효과를 3번 받을 카드를 고르세요", handOpts(me, "tri", func(c int) bool { return deckCards[c].Alien < 0 }))
	case "dumpincome":
		out := handOpts(me, "di", nil)
		if len(out) > 0 {
			out = append(out, skip("그만 버리기"))
		}
		return ask("hand", "버리고 수입 자원을 받을 카드를 고르세요", out)
	case "recall":
		var out []opt
		for _, m := range me.Missions {
			out = append(out, opt{fmt.Sprintf("rec:%d", m.Card), cardName(m.Card)})
		}
		if len(out) > 0 {
			out = append(out, skip("하지 않기"))
		}
		return ask("mission", "손으로 되돌릴 임무를 고르세요", out)
	case "daily":
		var out []opt
		title, n := "귀퉁이 효과로 버릴 카드를 고르세요", 3
		if e.S == 1 {
			title, n = "수입 자원으로 버릴 카드를 고르세요", 2
		}
		for _, c := range tail(me.Hand, n) {
			out = append(out, opt{fmt.Sprintf("day:%d", c), cardName(c)})
		}
		return ask("hand", title, out)
	case "look", "sample":
		return g.askSpecimen(p, e, base)
	case "mayexo":
		if me.Exo < 1 {
			return ask("", "", nil)
		}
		return ask("alt", "외계 화석 1개를 낼까요?", []opt{{"yes", "[exo]1 내기 — " + sayAll(subFx(e.Sub))}, skip("내지 않기")})
	case "exomove":
		if me.Exo < 1 {
			return ask("", "", nil)
		}
		var out []opt
		for n := 0; n <= me.Exo; n++ {
			out = append(out, opt{fmt.Sprintf("xm:%d", n), fmt.Sprintf("[exo]%d → [move]%d", n, 2*n)})
		}
		return ask("alt", "외계 화석을 얼마나 낼까요?", out)
	case "amremove":
		a := g.found(amoeba)
		if a < 0 {
			return ask("", "", nil)
		}
		var out []opt
		for c := range traceKeys {
			for s, m := range g.Aliens[a].Marks[c] {
				if slices.Contains(m, p) {
					out = append(out, opt{fmt.Sprintf("am:%d:%d", c, s), fmt.Sprintf("%s %d번째 칸", traceNames[c], s+1)})
				}
			}
		}
		if len(out) > 0 {
			out = append(out, skip("하지 않기"))
		}
		return ask("remove", "치울 마커를 고르세요", out)
	case "decode":
		if slices.Contains(g.GlyphSlot[:], e.S) {
			return nil // somebody was faster: keep it
		}
		var out []opt
		for i, c := range g.GlyphSlot {
			if c < 0 {
				out = append(out, opt{fmt.Sprintf("dec:%d", i), sayFx(glyphSlots[i])})
			}
		}
		return ask("decode", glyphNames[e.S]+" 상형문자를 해독할 칸을 고르세요", out)
	case "setagency":
		var out []opt
		for _, a := range me.OfferAgency {
			out = append(out, opt{fmt.Sprintf("ag:%d", a), agencies[a].Name})
		}
		return ask("agency", "우주 기관을 고르세요", out)
	case "setquick":
		var out []opt
		for _, q := range me.OfferQuick {
			out = append(out, opt{fmt.Sprintf("qs:%d", q), quickStarts[q].text()})
		}
		return ask("quick", fmt.Sprintf("빠른 시작 카드를 고르세요 (%d장)", e.N), out)
	case "gold":
		var out []opt
		for i := range g.GoldTaken {
			if me.Gold[i] < 0 {
				out = append(out, opt{fmt.Sprintf("gold:%d", i), goldText(i, g.GoldSide[i], min(g.GoldTaken[i], 2))})
			}
		}
		return ask("gold", "금색 점수 타일을 고르세요", out)
	case "complete":
		var out []opt
		for s := range g.Star {
			if len(g.Star[s].Marks) >= stars[s].Size {
				out = append(out, opt{fmt.Sprintf("full:%d", s), stars[s].Name})
			}
		}
		return &question{"star", "먼저 정산할 구역을 고르세요", out, true}
	case "discardto":
		if len(me.Hand) <= e.N {
			return ask("", "", nil)
		}
		return ask("hand", fmt.Sprintf("손 카드가 %d장이 되도록 버리세요", e.N), handOpts(me, "dis", nil))
	case "discard":
		return ask("hand", fmt.Sprintf("버릴 카드를 고르세요 (%d장)", e.N), handOpts(me, "dis", nil))
	case "endcard":
		if g.Round >= lastRound {
			return ask("", "", nil)
		}
		var out []opt
		for _, c := range g.EndPiles[g.Round] {
			out = append(out, opt{fmt.Sprintf("ec:%d", c), cardName(c)})
		}
		return ask("endcard", "라운드 종료 카드를 한 장 고르세요", out)
	case "swap":
		if e.S < 0 {
			return ask("hand", "카드 열과 바꿀 손 카드를 고르세요", handOpts(me, "sw", nil))
		}
		var out []opt
		for i, c := range g.Row {
			if c >= 0 {
				out = append(out, opt{fmt.Sprintf("row:%d", i), cardName(c)})
			}
		}
		return ask("pick", "가져올 카드를 고르세요", out)
	case "scrap", "borrow":
		var out []opt
		for t := range 8 {
			if me.Techs[t] == (e.K == "scrap") {
				out = append(out, opt{fmt.Sprintf("tk:%d", t), techs[t].Name + ": " + techs[t].Text})
			}
		}
		return ask("tech", map[string]string{"scrap": "없앨 기술을 고르세요", "borrow": "이번 차례에 쓸 기술을 고르세요"}[e.K], out)
	case "circle":
		var out []opt
		for _, id := range strings.Split(e.Sub, ",") {
			n := ints(strings.Split(id, ":"))
			for _, m := range me.Missions {
				if m.Card == n[1] && m.Done>>n[2]&1 == 0 {
					c := deckCards[m.Card].Circles[n[2]]
					out = append(out, opt{id, cardName(m.Card) + ": " + sayFx(c.fx)})
				}
			}
		}
		return &question{"mission", "어느 임무에 표시할까요?", out, true}
	case "cosmos":
		var out []opt
		for i, c := range []int{0, 1, 2} {
			if !me.Marks[i] && (e.S == 3 || e.S == c) {
				out = append(out, opt{fmt.Sprintf("cos:%d", i), sayFx(cosmosFx[i])})
			}
		}
		return &question{"alt", "코스모스: 채울 칸을 고르세요", out, true}
	case "msg":
		var out []opt
		for _, m := range g.Messages {
			out = append(out, opt{fmt.Sprintf("msg:%d", m), sayFx(messages[m])})
		}
		return ask("alt", "센타우리안의 메시지가 도착했습니다. 하나를 고르세요", out)
	case "exertplay":
		if len(me.Exert) == 0 || me.Cr < e.S {
			return ask("", "", nil)
		}
		var out []opt
		for _, x := range me.Exert {
			out = append(out, opt{fmt.Sprintf("exr:%d", x), exertians[x].text()})
		}
		title := "내려놓을 엑설티안 카드를 고르세요"
		if e.S > 0 {
			title += fmt.Sprintf(" ([cr]%d)", e.S)
		}
		return ask("exert", title, append(out, skip("내려놓지 않기")))
	case "task":
		var out []opt
		for _, id := range strings.Split(e.Sub, ",") {
			n := ints(strings.Split(id, ":"))
			if o := g.objective(n[1]); o != nil && !o.Done[n[2]] {
				out = append(out, opt{id, sayTask(objectives[n[1]].Tasks[n[2]])})
			}
		}
		return &question{"task", "어느 목표의 과제에 표시할까요?", out, true}
	}
	return nil
}

var cosmosFx = []string{"cr", "pub", "data"}

func (x *exertian) text() string {
	return fmt.Sprintf("%s — %s면 [vp]%d (위험도 %d)", x.Name, sayCond(x.Cond), x.Points, x.Danger)
}

func (g *Game) askSig(p int, e eff, base string) *question {
	var out []opt
	switch base {
	case "row":
		for i, c := range g.Row {
			if c < 0 {
				continue
			}
			for _, s := range g.cardStars(c) {
				out = append(out, opt{fmt.Sprintf("rs:%d:%d", i, s), fmt.Sprintf("%s 버리고 %s에 신호", cardName(c), stars[s].Name)})
			}
		}
		return ask("sig", "신호로 쓸 카드 열의 카드를 고르세요", out)
	case "hand":
		for _, c := range g.P[p].Hand {
			for _, s := range g.cardStars(c) {
				out = append(out, opt{fmt.Sprintf("hs:%d:%d", c, s), fmt.Sprintf("%s 버리고 %s에 신호", cardName(c), stars[s].Name)})
			}
		}
		if len(out) > 0 {
			out = append(out, skip("그만 놓기"))
		}
		return ask("sig", "신호로 쓸 손 카드를 고르세요", out)
	case "deck":
		return nil
	}
	for _, s := range g.starsFor(p, e) {
		out = append(out, sigOpt("sig", s))
	}
	return &question{"sig", "신호를 놓을 구역을 고르세요", out, true}
}

// scanOpts: Earth and the card row have to be done, the rest is extra.
func (g *Game) scanOpts(p int, e eff) []opt {
	me := &g.P[p]
	used := strings.Split(e.Sub, ",")
	did := func(k string) bool { return slices.Contains(used, k) }
	var out []opt
	row := false
	if !did("earth") {
		s := g.sectorOf(earth)
		list := []int{g.Sky[s]}
		if me.has(techWide) {
			list = append(list, g.Sky[wrap(s-1)], g.Sky[wrap(s+1)])
		}
		for _, st := range g.withOum(list) {
			out = append(out, sigOpt("scan:earth", st))
		}
	}
	for i, c := range g.Row {
		if c < 0 {
			continue
		}
		row = true
		tok := 0
		for _, u := range used {
			if u == "tok" {
				tok++
			}
		}
		for _, s := range g.cardStars(c) {
			switch {
			case !did("row"):
				out = append(out, opt{fmt.Sprintf("scan:row:%d:%d", i, s), fmt.Sprintf("%s 버리고 %s에 신호", cardName(c), stars[s].Name)})
			case me.Tok > 0 && tok < maxTokens:
				out = append(out, opt{fmt.Sprintf("scan:tok:%d:%d", i, s), fmt.Sprintf("[tok]1 — %s 버리고 %s에 신호", cardName(c), stars[s].Name)})
			}
		}
	}
	if me.has(techInner) && !did("merc") && me.Pub >= 1 {
		for _, s := range g.withOum([]int{g.Sky[g.sectorOf(mercury)]}) {
			out = append(out, opt{fmt.Sprintf("scan:merc:%d", s), fmt.Sprintf("[pub]1 — 수성 구역 %s에 신호", stars[s].Name)})
		}
	}
	if me.has(techHand) && !did("hand") {
		for _, c := range me.Hand {
			for _, s := range g.cardStars(c) {
				out = append(out, opt{fmt.Sprintf("scan:hand:%d:%d", c, s), fmt.Sprintf("손의 %s 버리고 %s에 신호", cardName(c), stars[s].Name)})
			}
		}
	}
	if me.has(techDeploy) && !did("deploy") && me.En >= 1 {
		if g.canLaunch(p) {
			out = append(out, opt{"scan:launch", "[en]1 — [launch] 탐사선 발사"})
		}
		if len(g.flyers(p)) > 0 {
			out = append(out, opt{"scan:move", "[en]1 — [move]1"})
		}
	}
	if did("earth") && (did("row") || !row) {
		if len(out) == 0 {
			return nil
		}
		out = append(out, skip("스캔 마치기"))
	}
	return out
}

func (g *Game) scanned(e eff, id string) {
	p, me := e.P, &g.P[e.P]
	if id == "skip" {
		return
	}
	args := strings.Split(id, ":")
	n := ints(args)
	next := e
	mark := args[1]
	if mark == "launch" || mark == "move" {
		mark = "deploy"
	}
	next.Sub += "," + mark
	g.push(next)
	switch args[1] {
	case "earth":
		g.mark(p, n[2], false)
	case "row", "tok":
		if args[1] == "tok" {
			me.Tok--
		}
		g.toss(g.Row[n[2]])
		g.Row[n[2]] = -1
		g.mark(p, n[3], false)
	case "merc":
		me.Pub--
		g.mark(p, n[2], false)
	case "hand":
		g.drop(p, n[2])
		g.toss(n[2])
		g.mark(p, n[3], false)
	case "launch":
		me.En--
		g.launch(p)
	case "move":
		me.En--
		g.push(eff{K: "move", P: p, N: 1, Card: -1})
	}
}

func (g *Game) osiris(at cell) int {
	n := 0
	if c, _ := g.top(at.R, at.S); c == 'a' {
		n = 2
	}
	for _, x := range neighbours(at) {
		if c, _ := g.top(x.R, x.S); c == 'a' {
			n++
		}
	}
	return n
}

// ---------- tech ----------

func (g *Game) shared(p, t int) bool {
	for i := range g.P {
		if i != p && g.P[i].Techs[t] {
			return true
		}
	}
	return false
}

func (g *Game) techOpts(p int, which string) []opt {
	base, _, _ := strings.Cut(which, ":")
	var out []opt
	for t := range techs {
		if g.P[p].Techs[t] || len(g.Tech[t].Bonus) == 0 {
			continue
		}
		ok := base == "any" || base == techKinds[t/4] || base == "probe+scan" && t < 8
		if base == "others" || base == "shared" {
			ok = g.shared(p, t)
		}
		if !ok {
			continue
		}
		text := techs[t].Name + ": " + techs[t].Text
		if base != "others" {
			text += " · 보너스 " + sayFx(g.Tech[t].Bonus[0])
			if g.Tech[t].First {
				text += " [vp]2"
			}
		}
		out = append(out, opt{fmt.Sprintf("tk:%d", t), text})
	}
	return out
}

func (g *Game) gainTech(p, t int, how string) {
	me := &g.P[p]
	base, arg, _ := strings.Cut(how, ":")
	st := &g.Tech[t]
	bonus := st.Bonus[0]
	st.Bonus = slices.Delete(slices.Clone(st.Bonus), 0, 1)
	others := g.shared(p, t)
	me.Techs[t] = true
	g.T.TechKind, g.T.TechTile = t/4, t
	g.note(p, "🔬 %s 기술을 개발했습니다: %s", techKindNames[t/4], techs[t].Name)
	// Later grants go first, so the last things to happen are queued first.
	if arg == "again" {
		g.grant(p, -1, bonus)
	}
	if base != "others" {
		switch t {
		case techFleet:
			g.grant(p, -1, "launch")
		case techWide:
			g.grant(p, -1, "data*2")
		}
		g.grant(p, -1, bonus)
		if st.First {
			g.score(p, 2, "행성과 신호")
		}
	}
	st.First = false
	if arg == "coop" && others {
		g.gain(p, "pub", 2)
	}
	g.event(p, happening{k: "tech", a: techKinds[t/4]})
	if t >= 8 {
		g.push(eff{K: "slot", P: p, N: 1, Card: -1, S: t})
	}
}

// ---------- do ----------

func (g *Game) speciesOf(e eff) int {
	if e.A != "" {
		a, err := strconv.Atoi(e.A)
		if err == nil && a >= 0 && a < len(g.Aliens) && g.Aliens[a].Found {
			return a
		}
		return -1
	}
	if e.Card >= 0 && deckCards[e.Card].Alien >= 0 {
		return g.found(deckCards[e.Card].Alien)
	}
	return -1
}

// do carries out an effect that needs no decision.
func (g *Game) do(e eff) {
	p := e.P
	me := &g.P[p]
	if me.Rival {
		g.rivalDo(e)
		return
	}
	switch e.K {
	case "vp":
		g.score(p, e.N, g.sourceOf(e))
	case "cr", "en", "pub", "data", "card", "tok", "exo":
		g.gain(p, e.K, e.N)
	case "earn":
		g.earn(p, e.A)
	case "gl":
		c := glyphIndex(e.A)
		for range e.N {
			if i := slices.Index(g.GlyphBank, c); i >= 0 {
				g.GlyphBank = slices.Delete(slices.Clone(g.GlyphBank), i, i+1)
				g.giveGlyph(p, c)
			}
		}
	case "decode":
		me.Glyphs[e.S]++
	case "self":
		if e.Card >= 0 {
			if g.T.Play == e.Card {
				g.T.Fate = "tuck"
			}
			g.tuck(p, e.Card)
		}
	case "launch":
		if e.A != "nolimit" && !g.canLaunch(p) {
			return
		}
		if e.N > 1 {
			e.N--
			g.push(e)
		}
		g.launch(p)
	case "scan":
		g.T.Signals = nil
		g.note(p, "🔭 별을 스캔합니다")
		g.push(eff{K: "scanning", P: p, N: 1, Card: e.Card}, eff{K: "refill", P: p, N: 1, Card: -1})
		g.event(p, happening{k: "scan"})
	case "refill":
		g.refill()
	case "sig": // the top card of the deck
		if e.N > 1 {
			next := e
			next.N--
			g.push(next)
		}
		if d := g.take(1); len(d) == 1 {
			g.note(p, "덱에서 %s 공개", cardName(d[0]))
			g.toss(d[0])
			g.push(eff{K: "sig", A: colorKeys[deckCards[d[0]].Sector], P: p, N: 1, Card: e.Card, No: e.No})
		}
	case "tech":
		g.push(eff{K: "techpick", A: e.A, P: p, N: 1, Card: e.Card})
		if e.A != "others" {
			g.rotate()
		}
	case "org":
		g.drift(p, traceIndex(e.A))
	case "when":
		g.T.Watch = append(g.T.Watch, watcher{e.A, e.Sub, e.Card})
		g.watch()
	case "if":
		if g.holds(p, e.A, e.Card) {
			g.grantSub(p, e.Card, e.Sub)
		}
	case "per":
		n := g.count(p, e.A, e.Card)
		if n <= 0 {
			return
		}
		es := subFx(e.Sub)
		for i := range es {
			es[i].N *= n
			es[i].P, es[i].Card = p, e.Card
		}
		g.push(es...)
	case "relaunch":
		if at, ok := g.whereIs(g.T.Body); ok {
			me.Probes = append(me.Probes, at)
		}
	case "sling":
		g.T.Sling = true
	case "sail":
		g.T.Sail = true
		for _, v := range g.T.Visited {
			if planetIndex(v) >= 0 {
				g.score(p, 1, "카드와 임무")
			}
		}
	case "noast":
		g.T.NoAst = true
	case "nopub":
		g.T.NoPub = true
	case "probesigs":
		g.push(eff{K: "pr", P: p, N: e.N, Card: e.Card})
	case "siguniq":
		seen := map[int]bool{}
		for _, s := range g.T.Signals {
			seen[s] = true
		}
		g.score(p, e.N*len(seen), "카드와 임무")
	case "sigpay":
		n := 0
		for _, s := range g.T.Signals {
			if stars[s].Color == colorIndex(e.A) {
				n++
			}
		}
		g.score(p, e.N*n, "카드와 임무")
	case "oumpay":
		n := 0
		for _, s := range g.T.Signals {
			if s == oumStar {
				n++
			}
		}
		g.score(p, e.N*n, "카드와 임무")
	case "oumhit":
		if slices.Contains(g.T.Signals, oumStar) {
			g.grantSub(p, e.Card, e.Sub)
		}
	case "techpay":
		if g.T.TechKind >= 0 {
			g.score(p, e.N*g.count(p, "tech:"+techKinds[g.T.TechKind], -1), "카드와 임무")
		}
	case "rowcorners":
		var row []int
		for i, c := range g.Row {
			if c >= 0 {
				row = append(row, c)
				g.toss(c)
			}
			g.Row[i] = -1
		}
		g.refill()
		slices.Reverse(row)
		for _, c := range row {
			g.cornerUse(p, c, false)
		}
	case "rowall":
		for i, c := range g.Row {
			if c >= 0 {
				me.Hand = append(me.Hand, c)
			}
			g.Row[i] = -1
		}
		g.refill()
	case "ret":
		if g.returns(p, e.A) {
			g.T.Fate = "hand"
		}
	case "zeropub":
		me.Pub = 0
	case "dump":
		for _, c := range me.Hand {
			g.toss(c)
		}
		me.Hand = nil
	case "sigwhere":
		var list []int
		for s := range g.Star {
			if slices.Contains(g.Star[s].Marks, p) {
				list = append(list, s)
			}
		}
		for _, s := range list {
			g.mark(p, s, true)
		}
	case "nextanomaly":
		if i := g.nextAnomaly(); i >= 0 {
			g.grant(p, e.Card, anomalyFaces[i][g.Anomaly[i].Face])
		}
	case "spec":
		g.grant(p, e.Card, specimens[e.S])
	case "useexo":
		me.Exo = max(0, me.Exo-e.N)
	case "minor", "major":
		if len(g.Explore) == 0 {
			return
		}
		c := g.Explore[0]
		g.Explore = append(slices.Clone(g.Explore[1:]), c)
		fx := arkhosDeck[c][0]
		if e.K == "major" {
			fx = arkhosDeck[c][1]
		}
		g.note(p, "🧭 탐험 보상: %s", sayFx(fx))
		g.grant(p, e.Card, fx)
	case "mark":
		g.push(eff{K: "sig", A: fmt.Sprintf("sector:%d", e.S), P: p, N: 1, Card: -1})
	case "passed":
		if !g.FirstPass {
			g.FirstPass = true
			g.rotate()
		}
		g.event(p, happening{k: "pass"})
	case "sleep":
		me.Passed = true
		g.T.Ending = 1
	case "stow":
		g.stow(p, e.Card)
	case "begin":
		g.begin(p)
	}
}

// sourceOf names where points come from, for the statistics.
func (g *Game) sourceOf(e eff) string {
	if e.Card >= 0 {
		return "카드와 임무"
	}
	if e.A != "" {
		return e.A
	}
	return "행성과 신호"
}

// returns tells whether a played card goes back to the hand.
func (g *Game) returns(p int, why string) bool {
	home, _ := g.whereIs(earth)
	switch why {
	case "sig1":
		if len(g.T.Signals) == 0 {
			return false
		}
		n := 0
		for _, m := range g.Star[g.T.Signals[len(g.T.Signals)-1]].Marks {
			if m == p {
				n++
			}
		}
		return n == 1
	case "nearearth":
		for _, at := range neighbours(home) {
			if slices.Contains(g.P[p].Probes, at) {
				return true
			}
		}
	case "company":
		for i := range g.P {
			if i != p && slices.Contains(g.P[i].Probes, home) {
				return true
			}
		}
	}
	return false
}

// ---------- answers ----------

func (g *Game) chosen(e eff, id string) {
	p := e.P
	me := &g.P[p]
	kind, rest, _ := strings.Cut(id, ":")
	args := strings.Split(rest, ":")
	n := ints(args)
	next := e
	next.N--
	again := func() {
		if next.N > 0 {
			g.push(next)
		}
	}
	if e.K == "scanning" {
		g.scanned(e, id)
		return
	}
	if kind == "skip" {
		return
	}
	switch e.K {
	case "pick":
		again()
		var c int
		if kind == "deck" {
			c = g.take(1)[0]
		} else {
			c = g.Row[n[0]]
			g.Row[n[0]] = -1
			if d := g.take(1); len(d) == 1 {
				g.Row[n[0]] = d[0]
			}
			g.note(p, "🗂️ %s 카드를 가져갔습니다", cardName(c))
		}
		me.Hand = append(me.Hand, c)
		switch e.A {
		case "corner":
			g.cornerUse(p, c, false)
		case "income":
			g.gain(p, deckCards[c].Income, 1)
		}
	case "acard":
		again()
		a := &g.Aliens[n[0]]
		if kind == "open" {
			me.Hand = append(me.Hand, a.Open)
			a.Open = -1
		} else {
			me.Hand = append(me.Hand, a.Deck[0])
			a.Deck = a.Deck[1:]
		}
		if a.Open < 0 && len(a.Deck) > 0 {
			a.Open, a.Deck = a.Deck[0], a.Deck[1:]
		}
	case "income":
		again()
		g.drop(p, n[0])
		g.tuck(p, n[0])
	case "move":
		cost := g.stepCost(p, *g.flyer(p, n[0]))
		pay := max(0, cost-e.N)
		me.En -= pay
		next.N = e.N - cost + pay
		again()
		g.move(p, n[0], cell{n[1], n[2]})
	case "step":
		me.En -= max(0, g.stepCost(p, *g.flyer(p, n[0]))-1)
		next.Sub += "," + args[0]
		again()
		g.move(p, n[0], cell{n[1], n[2]})
	case "orbit", "ol", "land":
		if kind == "orbit" {
			g.toOrbit(p, n[0])
			return
		}
		target := -1
		if args[1] != "p" {
			target = n[1]
		}
		g.toLand(p, n[0], target, e.A, e.Card)
	case "sig":
		if next.N > 0 {
			g.push(next)
		} else if e.A == "row" {
			g.push(eff{K: "refill", P: p, N: 1, Card: -1})
		}
		switch kind {
		case "rs":
			g.toss(g.Row[n[0]])
			g.Row[n[0]] = -1
			g.mark(p, n[1], e.No)
		case "hs":
			g.drop(p, n[0])
			g.toss(n[0])
			g.mark(p, n[1], e.No)
		default:
			g.mark(p, n[0], e.No)
		}
	case "pr":
		next.Sub += fmt.Sprintf(",%d.%d", n[0], n[1])
		again()
		g.push(eff{K: "sig", A: fmt.Sprintf("sector:%d", g.P[n[0]].Probes[n[1]].S), P: p, N: 1, Card: e.Card})
	case "techpick":
		g.gainTech(p, n[0], e.A)
	case "slot":
		me.Slots[n[0]] = e.S
	case "trace":
		again()
		g.place(p, n[0], traceIndex(args[1]), args[2], e)
	case "either":
		g.grantSub(p, e.Card, strings.Split(e.Sub, "/")[n[0]])
	case "unorbit", "unland":
		if kind == "rmm" {
			g.Moons[n[0]] = nobody
			me.Moons[n[0]] = false
			g.T.Body = moons[n[0]].Planet
		} else {
			g.T.Body = n[0]
			if e.K == "unorbit" {
				me.Orbits[n[0]]--
			} else {
				me.Lands[n[0]]--
			}
		}
		g.grantSub(p, e.Card, e.Sub)
	case "osiris":
		g.gain(p, "data", g.osiris(me.Probes[n[0]]))
	case "slingshot":
		g.grant(p, -1, args[0])
	case "payad":
		me.Cr -= n[0]
		g.score(p, 2*n[0], "카드와 임무")
		g.gain(p, "pub", 2*n[0])
	case "triple":
		g.drop(p, n[0])
		g.toss(n[0])
		for range 3 {
			g.cornerUse(p, n[0], false)
		}
	case "dumpincome":
		g.push(e)
		g.drop(p, n[0])
		g.toss(n[0])
		g.gain(p, deckCards[n[0]].Income, 1)
	case "recall":
		if i := slices.IndexFunc(me.Missions, func(m mission) bool { return m.Card == n[0] }); i >= 0 {
			me.Missions = slices.Delete(me.Missions, i, i+1)
			if j := slices.Index(me.Ends, n[0]); j >= 0 {
				me.Ends = slices.Delete(me.Ends, j, j+1)
			}
			me.Hand = append(me.Hand, n[0])
			g.grantSub(p, e.Card, e.Sub)
		}
	case "daily":
		if e.S == 0 {
			next = e
			next.S = 1
			g.push(next)
		}
		g.drop(p, n[0])
		g.toss(n[0])
		if e.S == 0 {
			g.cornerUse(p, n[0], false)
		} else {
			g.gain(p, deckCards[n[0]].Income, 1)
		}
	case "look", "sample":
		g.tookSpecimen(e, kind, n)
	case "mayexo":
		me.Exo--
		g.grantSub(p, e.Card, e.Sub)
	case "exomove":
		me.Exo -= n[0]
		if n[0] > 0 {
			g.push(eff{K: "move", P: p, N: 2 * n[0], Card: e.Card})
		}
	case "amremove":
		m := &g.Aliens[g.found(amoeba)].Marks[n[0]][n[1]]
		*m = nil
		g.push(eff{K: "org", A: traceKeys[n[0]], P: p, N: 1, Card: e.Card})
	case "decode":
		g.GlyphSlot[n[0]] = e.S
		g.note(p, "🔣 %s 상형문자를 해독했습니다", glyphNames[e.S])
		g.grant(p, -1, glyphSlots[n[0]])
	case "setagency":
		me.Agency = n[0]
		me.OfferAgency = nil
		inc := map[string]int{}
		for _, x := range parseFx(agencies[n[0]].Income) {
			inc[x.K] = x.N
		}
		me.Income = inc
		if n[0] == relay { // the lowest space of the mission tile
			me.Gold[goldMission] = 2
		}
		g.note(p, "🏢 %s", agencies[n[0]].Name)
	case "setquick":
		me.OfferQuick = slices.DeleteFunc(slices.Clone(me.OfferQuick), func(q int) bool { return q == n[0] })
		if next.N > 0 {
			g.push(next)
		} else {
			me.OfferQuick = nil
			g.push(eff{K: "begin", P: p, N: 1, Card: -1})
		}
		q := quickStarts[n[0]]
		g.note(p, "⚡ 빠른 시작: %s", q.text())
		g.markQuick(p, q)
		g.grant(p, -1, q.Fx)
	case "gold":
		t := n[0]
		me.Gold[t] = min(g.GoldTaken[t], 2)
		g.GoldTaken[t]++
		g.note(p, "🏅 금색 타일: %s", goldText(t, g.GoldSide[t], me.Gold[t]))
	case "complete":
		g.complete(n[0])
	case "discardto":
		g.push(e)
		g.drop(p, n[0])
		g.toss(n[0])
	case "discard":
		again()
		g.drop(p, n[0])
		g.toss(n[0])
	case "endcard":
		pile := &g.EndPiles[g.Round]
		*pile = slices.DeleteFunc(slices.Clone(*pile), func(c int) bool { return c == n[0] })
		me.Hand = append(me.Hand, n[0])
	case "swap":
		if e.S < 0 {
			e.S = n[0]
			g.push(e)
			return
		}
		g.drop(p, e.S)
		me.Hand = append(me.Hand, g.Row[n[0]])
		g.Row[n[0]] = e.S
	case "scrap":
		me.Techs[n[0]] = false
		g.note(p, "♻️ %s 기술을 없앴습니다", techs[n[0]].Name)
	case "borrow":
		me.Borrowed = n[0]
	case "circle":
		g.cover(p, id)
	case "cosmos":
		me.Marks[n[0]] = true
		g.grant(p, -1, cosmosFx[n[0]])
	case "msg":
		g.Messages = slices.DeleteFunc(slices.Clone(g.Messages), func(m int) bool { return m == n[0] })
		g.note(p, "📨 메시지: %s", sayFx(messages[n[0]]))
		g.grant(p, -1, g.withCards(centa, messages[n[0]]))
	case "exertplay":
		me.Cr -= e.S
		me.Exert = slices.DeleteFunc(slices.Clone(me.Exert), func(x int) bool { return x == n[0] })
		me.ExertDown = append(slices.Clone(me.ExertDown), n[0])
		g.note(p, "🎴 엑설티안 카드를 뒷면으로 내려놓았습니다")
	case "task":
		g.objective(n[0]).Done[n[1]] = true
	}
}

// begin hands out what an agency starts with, after the quick starts.
func (g *Game) begin(p int) {
	a := &agencies[g.P[p].Agency]
	home, _ := g.whereIs(earth)
	for range a.Probes {
		g.P[p].Probes = append(g.P[p].Probes, home)
	}
	if a.Tucks > 0 {
		g.push(eff{K: "income", P: p, N: a.Tucks, Card: -1})
	}
	g.gain(p, "cr", a.Cr)
	g.gain(p, "en", a.En)
	g.gain(p, "card", a.Card)
	g.gain(p, "pub", a.Pub)
	g.gain(p, "data", a.Data)
	g.P[p].Income = maps.Clone(g.P[p].Income)
}

// markQuick puts down what a quick start card says was already done.
func (g *Game) markQuick(seat int, q quick) {
	k, a, _ := strings.Cut(q.Mark, ":")
	switch k {
	case "trace":
		c := traceIndex(a)
		if al := &g.Aliens[1]; al.Disc[c] == nobody {
			al.Disc[c] = seat
		} else {
			al.Over[c] = append(slices.Clone(al.Over[c]), seat)
		}
	case "signal":
		key, n, _ := strings.Cut(a, ":")
		m, _ := strconv.Atoi(n)
		st := &g.Star[starIndex(key)]
		for range m {
			st.Marks = append(st.Marks, seat)
		}
	case "orbit":
		pl := planetIndex(a)
		g.FirstO[pl] = true
		if seat >= 0 {
			g.P[seat].Orbits[pl]++
		}
	}
}
