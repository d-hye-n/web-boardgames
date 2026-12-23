package seti

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// The rival institution of a solo game. It has no hand and no money: a deck of
// action cards tells it what to do, and most things it earns push it along a
// progress track that makes the deck stronger.

const (
	trackLen     = 12
	incomeSteps  = 4
	emptyReward  = 8 // points when no advanced card is left
	missingSteps = 3 // progress for each objective short at the end of a round
	leftPoints   = 5 // points for each objective left at the end
	openTasks    = 3
	exertLimit   = 5 // Exertian cards and traces before the rival is careful
)

// rivalCard lists actions; the rival does the first it can. Actions:
//
//	analyze:points            launch:progress        tech:publicity:progress
//	probe:steps:first:where   scan:places            trace:any[:level]
//	found:species             special
type rivalCard struct {
	Right bool // which way ties go
	Acts  []string
	Kind  int // species, or -1
}

const (
	cardStart  = 0 // S.1-S.4
	cardLaunch = 4 // agencies' extra starter
	cardAdv    = 5 // S.5-S.14
	cardAlien  = 15
)

const anyGlyphs = "glyphs"

var rivalCards = []rivalCard{
	{false, []string{"analyze:0", "launch:0", "tech:6:0", "probe:3:orbit:saturn,mars,jupiter,venus"}, -1},
	{true, []string{"analyze:0", "tech:6:0", "scan:earth,card,card"}, -1},
	{false, []string{"found:0", "tech:6:0", "scan:earth,card,card"}, -1},
	{true, []string{"found:1", "probe:3:orbit:jupiter,mars,saturn,venus", "tech:0:1"}, -1},
	{false, []string{"trace:any:level"}, -1},
	{false, []string{"analyze:3", "tech:6:1", "scan:earth,earth,card"}, -1},
	{false, []string{"tech:6:1", "launch:1", "scan:earth,earth,card"}, -1},
	{true, []string{"tech:6:1", "probe:4:land:neptune,saturn,mercury,venus", "scan:earth,earth,card"}, -1},
	{false, []string{"analyze:3", "probe:4:land:uranus,jupiter,mercury,venus", "scan:earth,earth,card"}, -1},
	{true, []string{"analyze:3", "launch:1", "probe:4:orbit:neptune,uranus,mercury,venus", "scan:earth,earth,card"}, -1},
	{true, []string{"analyze:3", "launch:1", "scan:earth,earth,card"}, -1},
	{true, []string{"tech:6:1", "analyze:3", "scan:earth,earth,card"}, -1},
	{false, []string{"tech:6:1", "launch:1", "probe:4:land:mercury,saturn,jupiter,venus", "scan:earth,earth,card"}, -1},
	{false, []string{"probe:4:land:neptune,uranus,mars,venus", "analyze:3", "scan:earth,earth,card"}, -1},
	{true, []string{"launch:1", "tech:6:1", "scan:earth,earth,card"}, -1},
	{true, []string{"launch:0", "probe:4:sample:saturn", "probe:5:sample:jupiter", "scan:earth,card,card"}, masca},
	{false, []string{"special", "tech:0:1"}, anomaly},
	{false, []string{"probe:4:land:oumuamua", "scan:earth,card,oum"}, oumu},
	{true, []string{"special", "scan:earth,card,card"}, centa},
	{true, []string{"special", "scan:earth,earth,card"}, exert},
	{false, []string{"probe:4:land:" + anyGlyphs, "scan:earth,earth,card"}, glyph},
	{true, []string{"special", "tech:0:1"}, amoeba},
	{true, []string{"special", "trace:any"}, arkhos},
}

// goal is a solo objective: every task has to be done, any way it allows.
type goal struct {
	Level int // 1-3, 4 for the long-term ones of the agencies
	Tasks []string
}

var objectives = []goal{
	{1, []string{"pub:9"}}, {1, []string{"score:16"}}, {1, []string{"land|won:any"}}, {1, []string{"data:5"}},
	{2, []string{"visit:asteroid", "trace:blue"}},
	{2, []string{"won:yellow|won:blue"}}, {2, []string{"won:blue|won:red"}}, {2, []string{"won:red|won:yellow"}},
	{2, []string{"body:venus|body:mercury"}}, {2, []string{"body:jupiter|body:saturn"}}, {2, []string{"body:mars|body:uranus|body:neptune"}},
	{2, []string{"tech:scan", "mission"}}, {2, []string{"tech:probe", "mission"}}, {2, []string{"tech:comp", "trace:blue"}},
	{2, []string{"visit:comet", "pay:3"}},
	{3, []string{"tech:comp", "tech:any"}}, {3, []string{"orbit"}}, {3, []string{"tech:scan", "won:any"}}, {3, []string{"scan", "scan"}},
	{3, []string{"launch", "pub:9"}}, {3, []string{"tech:probe", "land"}}, {3, []string{"trace:blue", "trace:blue"}}, {3, []string{"won:black"}},
	{3, []string{"launch", "trace:blue", "scan"}},
	{4, []string{"tech:probe", "tech:scan", "tech:comp"}}, {4, []string{"income", "income", "income"}}, {4, []string{"trace:any", "trace:any", "trace:any"}},
}

func sayTask(s string) string {
	var out []string
	for _, t := range strings.Split(s, "|") {
		k, a, _ := strings.Cut(t, ":")
		switch k {
		case "pub":
			t = "[pub]" + a + " 이상"
		case "score":
			t = "[vp]" + a + " 이상"
		case "data":
			t = "저장소에 [data]" + a + " 이상"
		case "won":
			t = "구역 승리"
			if i := colorIndex(a); i >= 0 {
				t = colorNames[i] + " 구역 승리"
			}
		case "body":
			t = placeName(a) + "에 궤도선이나 착륙"
		case "mission":
			t = "임무 완료"
		case "income":
			t = "[income] 수입 증가"
		case "trace":
			t = "[trace-" + a + "] " + traceName(a)
		default:
			t = sayTrigger(t)
		}
		out = append(out, t)
	}
	return strings.Join(out, " 또는 ")
}

// objectiveState is an objective on the table.
type objectiveState struct {
	ID   int
	Done []bool
}

func (o *objectiveState) left() int {
	n := 0
	for _, d := range o.Done {
		if !d {
			n++
		}
	}
	return n
}

type rival struct {
	Seat     int
	Progress int
	Data     int
	Tech     [3]int // tiles to spend
	Deck     []int
	Used     []int
	Adv      []int
	Card     int // last one turned up, or -1
	Stack    []int
	Open     []objectiveState // the long-term ones included
	Done     int
}

func (r *rival) clone() *rival {
	c := *r
	c.Deck, c.Used, c.Adv = slices.Clone(r.Deck), slices.Clone(r.Used), slices.Clone(r.Adv)
	c.Stack = slices.Clone(r.Stack)
	c.Open = slices.Clone(r.Open)
	for i := range c.Open {
		c.Open[i].Done = slices.Clone(c.Open[i].Done)
	}
	return &c
}

func (g *Game) newRival() {
	lv := g.opts.Level
	r := &rival{Seat: len(g.P) - 1, Card: -1, Progress: []int{1, 1, 1, 4, 9}[lv-1]}
	g.Rival = r
	r.Deck = upTo(cardLaunch)
	r.Adv = upTo(cardAlien - cardAdv)
	for i := range r.Adv {
		r.Adv[i] += cardAdv
	}
	g.shuffle(r.Adv)
	if lv >= 3 {
		r.Deck, r.Adv = append(r.Deck, r.Adv[0]), r.Adv[1:]
	}
	if g.opts.Agencies {
		r.Deck = append(r.Deck, cardLaunch)
		g.P[r.Seat].Pub = 4
	}
	g.shuffle(r.Deck)
	if lv == 1 {
		return
	}
	need := [][3]int{{2, 3, 5}, {2, 4, 6}, {2, 6, 7}, {2, 7, 8}}[lv-2]
	for level := 1; level <= 3; level++ {
		if level == 1 && g.opts.Agencies {
			continue
		}
		r.Stack = append(r.Stack, g.goals(level, need[level-1])...)
	}
	if g.opts.Agencies {
		for _, id := range g.goals(4, 2) {
			r.Open = append(r.Open, objectiveState{id, make([]bool, len(objectives[id].Tasks))})
		}
	}
	g.openGoals()
}

func (g *Game) goals(level, n int) []int {
	var ids []int
	for i := range objectives {
		if objectives[i].Level == level {
			ids = append(ids, i)
		}
	}
	g.shuffle(ids)
	return ids[:min(n, len(ids))]
}

// openGoals turns up objectives until three are open.
func (g *Game) openGoals() {
	r := g.Rival
	n := 0
	for i := range r.Open {
		if objectives[r.Open[i].ID].Level < 4 {
			n++
		}
	}
	for ; n < openTasks && len(r.Stack) > 0; n++ {
		id := r.Stack[0]
		r.Stack = r.Stack[1:]
		r.Open = append(r.Open, objectiveState{id, make([]bool, len(objectives[id].Tasks))})
	}
}

func (g *Game) objective(id int) *objectiveState {
	if g.Rival == nil {
		return nil
	}
	for i := range g.Rival.Open {
		if g.Rival.Open[i].ID == id {
			return &g.Rival.Open[i]
		}
	}
	return nil
}

// objectiveEvent marks one task for something the human did.
func (g *Game) objectiveEvent(p int, h happening) {
	var hits []string
	for i := range g.Rival.Open {
		o := &g.Rival.Open[i]
		for t, task := range objectives[o.ID].Tasks {
			if o.Done[t] {
				continue
			}
			for _, on := range strings.Split(task, "|") {
				k, a, _ := strings.Cut(on, ":")
				ok := g.matches(on, h, p, -1)
				if k == "body" {
					ok = (h.k == "orbit" || h.k == "land") && h.a == a
				}
				if ok {
					hits = append(hits, fmt.Sprintf("ob:%d:%d", o.ID, t))
					break
				}
			}
		}
	}
	if len(hits) > 0 {
		g.push(eff{K: "task", P: p, N: 1, Card: -1, Sub: strings.Join(hits, ",")})
	}
}

// checkGoals marks the tasks that only ask for an amount.
func (g *Game) checkGoals() {
	me := &g.P[1-g.Rival.Seat]
	for i := range g.Rival.Open {
		o := &g.Rival.Open[i]
		for t, task := range objectives[o.ID].Tasks {
			k, a, _ := strings.Cut(task, ":")
			v, _ := strconv.Atoi(a)
			switch k {
			case "pub":
				o.Done[t] = o.Done[t] || me.Pub >= v
			case "score":
				o.Done[t] = o.Done[t] || me.Score >= v
			case "data":
				o.Done[t] = o.Done[t] || me.Data >= v
			}
		}
	}
}

// sweepGoals takes finished objectives away and turns up new ones.
func (g *Game) sweepGoals() {
	g.checkGoals()
	r := g.Rival
	var keep []objectiveState
	for _, o := range r.Open {
		if o.left() > 0 {
			keep = append(keep, o)
			continue
		}
		g.note(1-r.Seat, "✅ 목표 완료: %s", sayTask(objectives[o.ID].Tasks[0]))
		if objectives[o.ID].Level < 4 {
			r.Done++
		}
	}
	r.Open = keep
	g.openGoals()
}

// ---------- what it earns ----------

func (g *Game) progress(n int) {
	r := g.Rival
	for range n {
		if r.Progress == trackLen {
			r.Progress = 0
			if len(r.Adv) > 0 {
				r.Deck = append([]int{r.Adv[0]}, r.Deck...)
				r.Adv = r.Adv[1:]
				g.note(r.Seat, "📈 상급 행동 카드를 얻었습니다")
			} else {
				g.score(r.Seat, emptyReward, "진보")
			}
		}
		r.Progress++
	}
}

func (g *Game) rivalGain(k string, n int) {
	r := g.Rival
	me := &g.P[r.Seat]
	switch k {
	case "vp":
		g.score(r.Seat, n, "행성과 신호")
	case "pub":
		me.Pub = min(maxPub, me.Pub+n)
	case "exo":
		me.Exo += n
	case "data":
		for range n {
			r.Data++
			g.rivalDatum(r.Data)
		}
	case "income":
		g.progress(incomeSteps * n)
	case "move", "tok":
	default:
		g.progress(n)
	}
}

// rivalDatum pays what the spaces of its computer give.
func (g *Game) rivalDatum(space int) {
	switch space {
	case 2:
		g.rivalGain("pub", 1)
	case 4:
		g.progress(incomeSteps)
	}
}

// rivalDo is do() for the rival, which takes everything as it comes.
func (g *Game) rivalDo(e eff) {
	p := e.P
	switch e.K {
	case "vp":
		g.score(p, e.N, g.sourceOf(e))
	case "cr", "en", "pub", "data", "card", "pick", "acard", "exo", "income":
		g.rivalGain(e.K, e.N)
	case "trace":
		base, _, _ := strings.Cut(e.A, ":")
		for range e.N {
			g.rivalTrace(base, -1)
		}
	case "sig":
		base, _, _ := strings.Cut(e.A, ":")
		for range e.N {
			switch base {
			case "row":
				g.rivalRow()
			default:
				if list := g.starsFor(p, e); len(list) > 0 {
					g.mark(p, g.rivalStar(list), e.No)
				}
			}
		}
	case "org":
		g.drift(p, traceIndex(e.A))
	case "exertplay": // only its action card lets it play those
		if e.A == "find" {
			g.progress(1)
		}
	case "complete":
		for s := range g.Star {
			if len(g.Star[s].Marks) >= stars[s].Size {
				g.complete(s)
				return
			}
		}
	case "minor", "major":
		if len(g.Explore) > 0 {
			c := g.Explore[0]
			g.Explore = append(slices.Clone(g.Explore[1:]), c)
			fx := arkhosDeck[c][0]
			if e.K == "major" {
				fx = arkhosDeck[c][1]
			}
			g.grantFrom(p, -1, fx, srcAlien)
		}
	case "launch":
		if len(g.P[p].Probes) == 0 {
			g.launch(p)
		}
	}
}

func (g *Game) right() bool {
	r := g.Rival
	return r.Card >= 0 && rivalCards[r.Card].Right
}

// side picks the leftmost or rightmost of a list, by the card's arrow.
func side[T any](right bool, list []T) T {
	if right {
		return list[len(list)-1]
	}
	return list[0]
}

// rivalTrace marks the lowest space open to it; only limits it to one species.
func (g *Game) rivalTrace(color string, only int) {
	p := g.Rival.Seat
	type spot struct {
		a, c, level int
		slot        string
	}
	var list []spot
	for a := range g.Aliens {
		al := &g.Aliens[a]
		for c := range traceKeys {
			if only >= 0 && a != only || color != "any" && traceKeys[c] != color {
				continue
			}
			best := spot{a, c, 99, "o"}
			if !al.Found {
				if al.Disc[c] == nobody {
					best = spot{a, c, 0, "d"}
				}
			} else {
				for s, sp := range speciesList[al.Kind].Spaces[c] {
					if !g.openSpace(p, a, c, s) || sp.Token > 0 && g.GlyphSpace[c][sp.Token-1] == 0 {
						continue
					}
					if al.Kind == amoeba && g.organellesIn(c) < 2 {
						continue
					}
					best = spot{a, c, s, strconv.Itoa(s)}
					break
				}
			}
			list = append(list, best)
		}
	}
	if len(list) == 0 {
		return
	}
	low := slices.MinFunc(list, func(a, b spot) int { return a.level - b.level }).level
	list = slices.DeleteFunc(list, func(s spot) bool { return s.level != low })
	s := side(g.right(), list)
	for _, x := range list { // it likes the Arkhos best
		if g.Aliens[x.a].Found && g.Aliens[x.a].Kind == arkhos {
			s = x
		}
	}
	g.place(p, s.a, s.c, s.slot, eff{K: "rival", P: p, Card: -1})
}

func (g *Game) organellesIn(c int) int {
	n := 0
	for _, at := range g.Organelles {
		if organelleSection[at] == c {
			n++
		}
	}
	return n
}

// rivalStar: a star it would win, then one that scores, then where it has most.
func (g *Game) rivalStar(list []int) int {
	p := g.Rival.Seat
	value := func(s int) int {
		n := 0
		most := map[int]int{}
		for _, m := range g.Star[s].Marks {
			most[m]++
		}
		n = most[p]
		v := n*10 + stars[s].Size
		pos := len(g.Star[s].Marks)
		if s != oumStar && pos == 1 || s == oumStar && (pos == 0 || pos == 2) {
			v += 1000
		}
		if pos+1 >= stars[s].Size {
			win := true
			for q, k := range most {
				if q != p && k > n+1 {
					win = false
				}
			}
			if win {
				v += 10000
			}
		}
		return v
	}
	best := list[0]
	for _, s := range list[1:] {
		if value(s) > value(best) {
			best = s
		}
	}
	return best
}

// rivalRow uses a card of the row for a signal.
func (g *Game) rivalRow() {
	var at []int
	for i, c := range g.Row {
		if c >= 0 {
			at = append(at, i)
		}
	}
	if len(at) == 0 {
		return
	}
	i := side(g.right(), at)
	c := g.Row[i]
	g.toss(c)
	g.Row[i] = -1
	g.mark(g.Rival.Seat, g.rivalStar(g.cardStars(c)), false)
}

func (g *Game) rivalGlyph(p, c int) {
	g.P[p].Glyphs[c]++
	if slices.Contains(g.GlyphSlot[:], c) {
		return
	}
	var top, low []int
	for i, x := range g.GlyphSlot {
		if x < 0 && i < 3 {
			top = append(top, i)
		} else if x < 0 {
			low = append(low, i)
		}
	}
	if len(top) == 0 {
		top = low
	}
	if len(top) == 0 {
		return
	}
	g.P[p].Glyphs[c]--
	slot := side(g.right(), top)
	g.GlyphSlot[slot] = c
	g.note(p, "[gl-%s] %s 문양을 해독했습니다", glyphKeys[c], glyphNames[c])
	g.grantFrom(p, -1, glyphSlots[slot], srcAlien)
}

func (g *Game) rivalMessage(p int) {
	if len(g.Messages) == 0 {
		return
	}
	m := side(g.right(), g.Messages)
	g.Messages = slices.DeleteFunc(slices.Clone(g.Messages), func(x int) bool { return x == m })
	g.note(p, "💫 전언: %s", sayFx(messages[m]))
	g.grantFrom(p, -1, messages[m], srcAlien)
}

func (g *Game) rivalGold(i int) {
	var free []int
	for t, n := range g.GoldTaken {
		if n == 0 {
			free = append(free, t)
		}
	}
	if len(free) == 0 {
		return
	}
	t := side(g.right(), free)
	g.P[i].Gold[t] = 0
	g.GoldTaken[t]++
	g.note(i, "🏅 금색 타일의 첫 칸을 차지했습니다: %s", goldTiles[t][g.GoldSide[t]].Name)
}

// ---------- its turn ----------

func (g *Game) rivalTurn() {
	r := g.Rival
	p := r.Seat
	g.T.Main = true
	if len(r.Deck) == 0 {
		g.note(p, "🌙 이번 라운드를 마칩니다")
		g.P[p].Passed = true
		g.T.Ending = 1
		r.Deck, r.Used = r.Used, nil
		g.shuffle(r.Deck)
		if !g.FirstPass {
			g.FirstPass = true
			g.rotate()
		}
		if g.Round < lastRound {
			if pile := g.EndPiles[g.Round]; len(pile) > 0 {
				g.EndPiles[g.Round] = pile[1:]
			}
			g.progress(1)
		}
		return
	}
	id := r.Deck[0]
	r.Deck = r.Deck[1:]
	r.Card = id
	for i := 0; i < len(rivalCards[r.Card].Acts); i++ {
		act := rivalCards[r.Card].Acts[i]
		if a, ok := strings.CutPrefix(act, "found:"); ok {
			n, _ := strconv.Atoi(a)
			if g.Aliens[n].Found { // the card makes way for the species' own
				for k := cardAlien; k < len(rivalCards); k++ {
					if rivalCards[k].Kind == g.Aliens[n].Kind {
						r.Card = k
					}
				}
				i = -1
			}
			continue
		}
		if g.rivalAct(act) {
			break
		}
	}
	r.Used = append(r.Used, r.Card)
}

// rivalAct does an action if it can.
func (g *Game) rivalAct(act string) bool {
	r := g.Rival
	p := r.Seat
	me := &g.P[p]
	f := strings.Split(act, ":")
	n := ints(f)
	switch f[0] {
	case "analyze":
		if r.Data < topSpaces {
			return false
		}
		left := r.Data - topSpaces
		g.note(p, "🧬 데이터를 분석했습니다")
		r.Data = 0
		g.score(p, n[1], "행성과 신호")
		if r.Tech[2] > 0 {
			r.Tech[2]--
			g.score(p, 3, "행성과 신호")
			g.progress(1)
		}
		g.rivalTrace("blue", -1)
		g.rivalGain("data", left)
	case "launch":
		if len(me.Probes) > 0 {
			return false
		}
		g.launch(p)
		g.rivalGain("pub", 1)
		g.progress(n[1])
	case "tech":
		if me.Pub < n[1] {
			return false
		}
		return g.rivalTech(n[1], n[2])
	case "scan":
		g.note(p, "🔭 별을 스캔합니다")
		list := strings.Split(f[1], ",")
		if r.Tech[1] > 0 {
			r.Tech[1]--
			list = append(list, "card")
		}
		for _, w := range list {
			switch {
			case w == "card":
				g.rivalRow()
			case w == "oum" && g.oum():
				g.mark(p, g.rivalStar(g.withOum([]int{g.Sky[g.sectorOf(oumuamua)]})), false)
			case w == "earth":
				g.mark(p, g.rivalStar(g.withOum([]int{g.Sky[g.sectorOf(earth)]})), false)
			}
		}
		g.refill()
	case "trace":
		if len(f) > 2 {
			g.progress(g.opts.Level)
		}
		g.rivalTrace("any", -1)
	case "probe":
		return g.rivalProbe(n[1], f[2], f[3])
	case "special":
		return g.rivalSpecial()
	}
	return true
}

// techOrder starts at the marker on the track: four computer techs, four
// telescopes, four probes.
func (g *Game) techOrder() []int {
	out := make([]int, 0, trackLen)
	for i := range trackLen {
		k := (g.Rival.Progress - 1 + i) % trackLen
		out = append(out, []int{8, 4, 0}[k/4]+k%4)
	}
	return out
}

func (g *Game) rivalTech(pay, steps int) bool {
	r := g.Rival
	p := r.Seat
	me := &g.P[p]
	pick := func(first bool) int {
		for _, t := range g.techOrder() {
			if !me.Techs[t] && len(g.Tech[t].Bonus) > 0 && (g.Tech[t].First || !first) {
				return t
			}
		}
		return -1
	}
	if pick(false) < 0 {
		return false
	}
	me.Pub -= pay
	g.rotate()
	t := pick(true)
	if t < 0 {
		t = pick(false)
	}
	st := &g.Tech[t]
	bonus := st.Bonus[0]
	st.Bonus = slices.Delete(slices.Clone(st.Bonus), 0, 1)
	if st.First {
		st.First = false
		g.score(p, 2, "행성과 신호")
	}
	me.Techs[t] = true
	r.Tech[t/4]++
	g.note(p, "🔬 %s 기술을 개발했습니다: %s", techKindNames[t/4], techs[t].Name)
	g.grant(p, -1, bonus)
	g.progress(steps)
	return true
}

// route finds the way to a planet within a number of steps that earns the
// most publicity.
func (g *Game) route(from cell, to, steps int) (path []cell, ok bool) {
	best := -1
	var walk func(at cell, left, pub int, way []cell)
	walk = func(at cell, left, pub int, way []cell) {
		if len(way) > 0 && g.planetAt(at.R, at.S) == to {
			if pub > best {
				best, path = pub, slices.Clone(way)
			}
			return
		}
		cost := 1
		if c, _ := g.top(at.R, at.S); c == 'a' {
			cost = 2
		}
		if left < cost {
			return
		}
		for _, x := range neighbours(at) {
			gain := 0
			c, _ := g.top(x.R, x.S)
			if pl := g.planetAt(x.R, x.S); c == 'c' || pl >= 0 && pl != earth {
				gain = 1
			}
			walk(x, left-cost, pub+gain, append(way, x))
		}
	}
	walk(from, steps, 0, nil)
	return path, best >= 0
}

func (g *Game) rivalProbe(steps int, first, where string) bool {
	r := g.Rival
	p := r.Seat
	me := &g.P[p]
	if len(me.Probes) == 0 {
		return false
	}
	var goals []int
	if where == anyGlyphs {
		for _, pl := range []int{mercury, neptune, uranus, saturn, jupiter, mars, venus} {
			if g.GlyphPlanet[pl] > 0 {
				goals = append(goals, pl)
			}
		}
	} else {
		for _, k := range strings.Split(where, ",") {
			goals = append(goals, planetIndex(k))
		}
	}
	for _, pl := range goals {
		if first == "sample" && len(g.Pool[poolOf(pl)]) == 0 {
			continue
		}
		path, ok := g.route(me.Probes[0], pl, steps)
		if !ok {
			continue
		}
		for _, at := range path {
			me.Probes[0] = at
			g.visit(p, at, -1)
		}
		if first == "sample" {
			j := poolOf(pl)
			k := g.rng.Intn(len(g.Pool[j]))
			g.Shelf = append(slices.Clone(g.Shelf), g.Pool[j][k])
			g.Pool[j] = slices.Delete(slices.Clone(g.Pool[j]), k, k+1)
			g.note(p, "🧬 레비아탄의 알 하나를 공개했습니다")
		}
		if r.Tech[0] > 0 {
			var free []int
			for m := range moons {
				if moons[m].Planet == pl && g.Moons[m] == nobody {
					free = append(free, m)
				}
			}
			if len(free) > 0 {
				r.Tech[0]--
				g.toLand(p, 0, side(g.right(), free), "", -1)
				return true
			}
		}
		orbitFirst, landFirst := !g.FirstO[pl], g.FirstL[pl] == 0
		orbit := first == "orbit"
		if first != "sample" && orbitFirst != landFirst {
			orbit = orbitFirst
		}
		if orbit {
			g.toOrbit(p, 0)
		} else {
			g.toLand(p, 0, -1, "", -1)
		}
		return true
	}
	return false
}

func (g *Game) rivalSpecial() bool {
	r := g.Rival
	p := r.Seat
	me := &g.P[p]
	kind := rivalCards[r.Card].Kind
	a := g.found(kind)
	if a < 0 {
		return false
	}
	switch kind {
	case anomaly:
		c := g.nextAnomaly()
		if g.holder(a, c) == p {
			return false
		}
		g.score(p, 3, srcAlien)
		g.rivalTrace(traceKeys[c], a)
	case centa:
		if len(me.Messages) > 0 || len(g.Messages) == 0 {
			return false
		}
		me.Messages = append(me.Messages, message{me.Score + 15, -1})
		g.note(p, "💫 빛의 전령이 보낼 전언을 기다립니다")
		g.progress(1)
	case exert:
		if len(me.ExertDown)+g.count2(p, a) >= exertLimit || len(g.ExertDeck) == 0 {
			return false
		}
		me.ExertDown = append(slices.Clone(me.ExertDown), g.ExertDeck[0])
		g.ExertDeck = g.ExertDeck[1:]
		g.note(p, "📜 밀약을 맺었습니다")
	case amoeba:
		for c := range traceKeys {
			if g.organellesIn(c) >= 3 {
				g.drift(p, c)
				return true
			}
		}
		return false
	case arkhos:
		var shut []int
		for c, b := range me.Security {
			if !b {
				shut = append(shut, c)
			}
		}
		if len(shut) == 0 {
			return false
		}
		g.place(p, a, shut[g.rng.Intn(len(shut))], "b", eff{K: "rival", P: p, Card: -1})
	}
	return true
}

func (g *Game) count2(p, a int) int {
	return g.traces(p, a, 0) + g.traces(p, a, 1) + g.traces(p, a, 2)
}

// rivalRound settles the objectives at the end of a round.
func (g *Game) rivalRound() {
	r := g.Rival
	if g.opts.Level == 1 {
		return
	}
	g.sweepGoals()
	if g.Round == lastRound {
		n := len(r.Stack)
		for i := range r.Open {
			if objectives[r.Open[i].ID].Level < 4 {
				n++
			}
		}
		if n > 0 {
			g.score(r.Seat, leftPoints*n, "목표")
			g.note(r.Seat, "🎯 남은 목표 %d개로 %d점", n, leftPoints*n)
		}
		return
	}
	pay := min(r.Done, g.Round)
	r.Done -= pay
	steps := missingSteps * (g.Round - pay)
	for i := range r.Open {
		if objectives[r.Open[i].ID].Level == 4 {
			steps += r.Open[i].left()
		}
	}
	g.note(r.Seat, "🎯 라운드 목표 %d개 중 %d개를 냈습니다. 라이벌 진보 %d칸", g.Round, pay, steps)
	g.progress(steps)
}
