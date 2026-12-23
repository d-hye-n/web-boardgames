package seti

import (
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"webboardgames/internal/game"
)

// Texts in a snapshot hold tokens like [pub]2, which the page turns into icons.

// CardView is a card as printed.
type CardView struct {
	ID      int          `json:"id"`
	No      string       `json:"no"`
	Name    string       `json:"name"`
	Corner  string       `json:"corner"`
	Sector  int          `json:"sector"`
	Cost    int          `json:"cost"`
	Income  string       `json:"income"`
	Text    string       `json:"text,omitempty"`
	Circles []CircleView `json:"circles,omitempty"`
	Cond    string       `json:"cond,omitempty"`
	Message bool         `json:"message,omitempty"`
	Reward  string       `json:"reward,omitempty"`
	End     string       `json:"end,omitempty"`
	Alien   string       `json:"alien,omitempty"`
	Expand  bool         `json:"expand,omitempty"`
}

type CircleView struct {
	On string `json:"on"`
	Fx string `json:"fx"`
}

var cardViews []CardView

func viewCards() {
	for i := range deckCards {
		c := &deckCards[i]
		v := CardView{ID: i, No: c.ID, Name: c.Name, Corner: sayFx(c.Corner), Sector: c.Sector, Cost: c.Cost,
			Income: c.Income, Text: sayFx(c.Fx), Expand: c.Expand}
		for _, x := range c.Circles {
			v.Circles = append(v.Circles, CircleView{sayTrigger(x.on), sayFx(x.fx)})
		}
		if c.Cond == "@" {
			v.Message = true
		} else if c.Cond != "" {
			v.Cond = sayCond(c.Cond)
		}
		if c.Cond != "" {
			v.Reward = sayFx(c.Reward)
		}
		if c.End != "" {
			v.End = sayEnd(c.End)
		}
		if c.Alien >= 0 {
			v.Alien = speciesList[c.Alien].key
		}
		cardViews = append(cardViews, v)
	}
}

// BookView is what is printed on the boards and never changes.
type BookView struct {
	Discs    [4][rings]string `json:"discs"` // what is printed on each disc, a blank is a hole
	Planets  []PlanetView     `json:"planets"`
	Moons    []MoonView       `json:"moons"`
	Stars    []StarView       `json:"stars"`
	Techs    []techTile       `json:"techs"`
	Agencies []AgencyView     `json:"agencies"`
	Decoder  []string         `json:"decoder"`
	Organ    []string         `json:"organ"`
}

type PlanetView struct {
	Key   string `json:"key"`
	Name  string `json:"name"`
	Orbit string `json:"orbit"`
	First string `json:"first"`
	Land  string `json:"land"`
	Data  []int  `json:"data"`
}

type MoonView struct {
	Name   string `json:"name"`
	Planet int    `json:"planet"`
	Text   string `json:"text"`
}

type StarView struct {
	Name  string `json:"name"`
	Color int    `json:"color"`
	Size  int    `json:"size"`
	First string `json:"first"`
	Again string `json:"again"`
}

type AgencyView struct {
	Name   string `json:"name"`
	Easy   bool   `json:"easy"`
	Always string `json:"always"`
	Once   string `json:"once"`
	Start  string `json:"start"`
	Income string `json:"income"`
}

var book = makeBook()

func makeBook() *BookView {
	b := &BookView{Discs: discs, Techs: techs[:]}
	for i := range planets {
		p := &planets[i]
		b.Planets = append(b.Planets, PlanetView{p.Key, p.Name, sayFx(p.Orbit), sayFx(p.FirstOrbit), sayFx(p.Land), p.FirstData})
	}
	for _, m := range moons {
		b.Moons = append(b.Moons, MoonView{m.Name, m.Planet, sayFx(m.Fx)})
	}
	for _, s := range stars {
		b.Stars = append(b.Stars, StarView{s.Name, s.Color, s.Size, sayFx(s.First), sayFx(s.Again)})
	}
	for i := range agencies {
		a := &agencies[i]
		var start []string
		for _, x := range []struct {
			k string
			n int
		}{{"cr", a.Cr}, {"en", a.En}, {"card", a.Card}, {"pub", a.Pub}, {"data", a.Data}} {
			if x.n > 0 {
				start = append(start, amount(x.k, x.n))
			}
		}
		if a.Tucks > 0 {
			start = append(start, fmt.Sprintf("[income]%d", a.Tucks))
		}
		b.Agencies = append(b.Agencies, AgencyView{a.Name, a.Easy, a.Always, a.Once, strings.Join(start, " "), sayFx(a.Income)})
	}
	for _, s := range glyphSlots {
		b.Decoder = append(b.Decoder, sayFx(s))
	}
	for _, s := range organelleFx {
		b.Organ = append(b.Organ, sayFx(s))
	}
	return b
}

type SpaceView struct {
	Kind string `json:"k"` // what is there: a planet's letter, a, c or .
	Disc int    `json:"d"`
}

type ProbeView struct {
	R    int    `json:"r"`
	S    int    `json:"s"`
	Item string `json:"item,omitempty"` // what a capsule carries, for its owner
}

type MissionView struct {
	Card  int   `json:"card"`
	Done  []int `json:"done,omitempty"`
	Ready bool  `json:"ready,omitempty"`
}

type MessageView struct {
	At   int `json:"at"`
	Card int `json:"card"`
}

// PlayerView is one seat. Hand, offers and Exertian cards are only filled in
// for their owner.
type PlayerView struct {
	ID         string         `json:"id"`
	Name       string         `json:"name"`
	IsBot      bool           `json:"isBot"`
	Seat       int            `json:"seat"`
	Rival      bool           `json:"rival,omitempty"`
	Score      int            `json:"score"`
	Pub        int            `json:"pub"`
	Cr         int            `json:"cr"`
	En         int            `json:"en"`
	Tok        int            `json:"tok"`
	Data       int            `json:"data"`
	Exo        int            `json:"exo"`
	HandCount  int            `json:"handCount"`
	Hand       []int          `json:"hand,omitempty"`
	Probes     []ProbeView    `json:"probes"`
	Caps       []ProbeView    `json:"caps,omitempty"`
	ProbeLimit int            `json:"probeLimit"`
	Orbits     []int          `json:"orbits"`
	Lands      []int          `json:"lands"`
	Techs      []int          `json:"techs"`
	Slots      []int          `json:"slots"`
	Top        int            `json:"top"`
	Low        []bool         `json:"low"`
	Income     map[string]int `json:"income"`
	Tucked     map[string]int `json:"tucked"`
	Missions   []MissionView  `json:"missions,omitempty"`
	Ends       []MessageView  `json:"ends,omitempty"` // At holds the points so far
	Done       int            `json:"done"`
	Passed     bool           `json:"passed"`
	Gold       []int          `json:"gold"`
	GoldNow    []int          `json:"goldNow"` // units each tile counts now
	Messages   []MessageView  `json:"messages,omitempty"`
	ExertCount int            `json:"exertCount"`
	ExertDown  int            `json:"exertDown"`
	Exert      []string       `json:"exert,omitempty"`
	Danger     int            `json:"danger"` // of the traces; the cards' too for the owner
	Glyphs     []int          `json:"glyphs,omitempty"`
	Security   []bool         `json:"security,omitempty"`
	Agency     int            `json:"agency"`
	OnceUsed   bool           `json:"onceUsed"`
	Marks      []bool         `json:"marks,omitempty"`
	Borrowed   int            `json:"borrowed"`
	Prepared   int            `json:"prepared"`
	PreparedAt int            `json:"preparedAt,omitempty"`
}

type TrackView struct {
	Marks []int `json:"marks"`
	Wins  []int `json:"wins"`
}

type StackView struct {
	Bonus string `json:"bonus"`
	Left  int    `json:"left"`
	First bool   `json:"first"`
}

type TraceView struct {
	Text   string `json:"text"`
	Marks  []int  `json:"marks"`
	Repeat bool   `json:"repeat,omitempty"`
	Data   int    `json:"data,omitempty"`
	Exo    int    `json:"exo,omitempty"`
	Danger int    `json:"danger,omitempty"`
	Level  int    `json:"level,omitempty"`
	Glyph  int    `json:"glyph,omitempty"` // colour+1
}

// AlienView shows nothing about a species that has not been found.
type AlienView struct {
	Found  bool          `json:"found"`
	Key    string        `json:"key,omitempty"`
	Name   string        `json:"name,omitempty"`
	Hint   string        `json:"hint,omitempty"`
	Reward string        `json:"reward"`
	Disc   []int         `json:"disc"`
	Over   [][]int       `json:"over"`
	Spaces [][]TraceView `json:"spaces,omitempty"`
	Open   int           `json:"open"`
	Deck   int           `json:"deck"`
	Extra  *ExtraView    `json:"extra,omitempty"`
}

// ExtraView is what a species adds to the table.
type ExtraView struct {
	Anomalies  []AnomalyView `json:"anomalies,omitempty"`
	Next       int           `json:"next"`
	Pool       []int         `json:"pool,omitempty"` // specimens left on Jupiter and Saturn
	Messages   []string      `json:"messages,omitempty"`
	ExertAt    []int         `json:"exertAt,omitempty"`
	Planets    []int         `json:"planets,omitempty"` // glyphs, colour+1
	Stars      []int         `json:"stars,omitempty"`
	Slots      []int         `json:"slots,omitempty"`
	Organelles []int         `json:"organelles,omitempty"`
	Sections   []int         `json:"sections,omitempty"`
	Explore    []string      `json:"explore,omitempty"`
}

type AnomalyView struct {
	Color  int    `json:"color"`
	Sector int    `json:"sector"`
	Text   string `json:"text"`
	Holder int    `json:"holder"`
}

type GoldView struct {
	Name  string `json:"name"`
	Short string `json:"short"`
	Text  string `json:"text"`
	Pts   [3]int `json:"pts"`
	Taken int    `json:"taken"`
}

type TaskView struct {
	Text string `json:"text"`
	Done bool   `json:"done"`
}

type ObjectiveView struct {
	Level int        `json:"level"`
	Tasks []TaskView `json:"tasks"`
}

type RivalView struct {
	Seat       int             `json:"seat"`
	Level      int             `json:"level"`
	Progress   int             `json:"progress"`
	Data       int             `json:"data"`
	Tech       [3]int          `json:"tech"`
	Deck       int             `json:"deck"`
	Used       int             `json:"used"`
	Card       []string        `json:"card,omitempty"`
	Objectives []ObjectiveView `json:"objectives,omitempty"`
	Stack      int             `json:"stack"`
	Done       int             `json:"done"`
}

// Tip suggests an option.
type Tip struct {
	ID   string `json:"id"`
	Text string `json:"text"`
}

type tipCache struct {
	seq, seat int
	tip       *Tip
}

// Snapshot is the table as one viewer sees it.
type Snapshot struct {
	GameID    string           `json:"gameId"`
	Seq       int              `json:"seq"`
	MySeat    int              `json:"mySeat"`
	IsMyTurn  bool             `json:"isMyTurn"`
	Finished  bool             `json:"finished"`
	Standings []game.Standing  `json:"standings,omitempty"`
	Phase     string           `json:"phase"`
	Options   Options          `json:"options"`
	Round     int              `json:"round"`
	Rounds    int              `json:"rounds"`
	Turn      int              `json:"turn"`
	Start     int              `json:"start"`
	Active    []int            `json:"active"`
	Main      bool             `json:"main"` // main action taken
	Ask       *question        `json:"ask,omitempty"`
	Acts      []opt            `json:"acts,omitempty"`
	Mains     []MainView       `json:"mains,omitempty"`
	Offer     []int            `json:"offer,omitempty"` // agencies to choose from
	Space     [][]SpaceView    `json:"space"`
	NextDisc  int              `json:"nextDisc"`
	Angle     [3]int           `json:"angle"` // sectors each disc has turned
	Sky       []int            `json:"sky"`
	Tracks    []TrackView      `json:"tracks"`
	FirstO    []bool           `json:"firstOrbit"`
	FirstL    []int            `json:"firstLand"`
	LandCost  []int            `json:"landCost,omitempty"` // for the viewer
	Moons     []int            `json:"moons"`
	Tech      []StackView      `json:"tech"`
	Aliens    []AlienView      `json:"aliens"`
	Row       []int            `json:"row"`
	Deck      int              `json:"deck"`
	Gold      []GoldView       `json:"gold"`
	Neutral   [2]int           `json:"neutral"`
	Players   []PlayerView     `json:"players"`
	Rival     *RivalView       `json:"rival,omitempty"`
	Cards     map[int]CardView `json:"cards"`
	Book      *BookView        `json:"book"`
	Log       []LogLine        `json:"log"`
	Tip       *Tip             `json:"tip,omitempty"`
}

// orEmpty keeps null out of the JSON.
func orEmpty(xs []int) []int {
	if xs == nil {
		return []int{}
	}
	return slices.Clone(xs)
}

// Snapshot implements game.Game.
func (g *Game) Snapshot(viewerID string, showTips bool) any {
	me := g.seat(viewerID)
	s := Snapshot{
		GameID: GameID, Seq: g.Seq, MySeat: me, Finished: g.Phase == PhaseDone, Phase: g.Phase, Options: g.opts,
		Round: g.Round, Rounds: lastRound, Turn: g.Cur, Start: g.Start, Active: []int{}, Main: g.T.Main,
		NextDisc: g.Rot, Angle: g.Angle, Sky: g.Sky[:], FirstO: slices.Clone(g.FirstO[:]), FirstL: slices.Clone(g.FirstL[:]), Moons: slices.Clone(g.Moons[:]),
		Row: orEmpty(g.Row), Deck: len(g.Deck), Neutral: g.Neutral, Cards: map[int]CardView{}, Book: book, Log: slices.Clone(g.Log),
	}
	s.Sky = slices.Clone(s.Sky)
	show := func(ids ...int) {
		for _, c := range ids {
			if c >= 0 {
				s.Cards[c] = cardViews[c]
			}
		}
	}
	show(g.Row...)
	for _, id := range g.ActivePlayerIDs() {
		s.Active = append(s.Active, g.seat(id))
	}
	if s.Finished {
		s.Turn = -1
		s.Standings = g.Standings()
	}
	for r := range rings {
		row := make([]SpaceView, sectors)
		for sec := range row {
			c, d := g.top(r, sec)
			row[sec] = SpaceView{string(c), d}
		}
		s.Space = append(s.Space, row)
	}
	for i := range g.Star {
		s.Tracks = append(s.Tracks, TrackView{orEmpty(g.Star[i].Marks), orEmpty(g.Star[i].Wins)})
	}
	for _, t := range g.Tech {
		v := StackView{Left: len(t.Bonus), First: t.First}
		if v.Left > 0 {
			v.Bonus = sayFx(t.Bonus[0])
		}
		s.Tech = append(s.Tech, v)
	}
	for a := range g.Aliens {
		s.Aliens = append(s.Aliens, g.viewAlien(a, show))
	}
	for i := range g.GoldSide {
		t := goldTiles[i][g.GoldSide[i]]
		s.Gold = append(s.Gold, GoldView{t.Name, t.Short, t.Text, t.Pts, g.GoldTaken[i]})
	}
	for i := range g.P {
		s.Players = append(s.Players, g.viewPlayer(i, i == me, show))
	}
	if g.Rival != nil {
		s.Rival = g.viewRival()
	}
	if me >= 0 && slices.Contains(s.Active, me) {
		s.IsMyTurn = true
		s.Ask, s.Acts = g.choices(me)
		s.Offer = g.P[me].OfferAgency
		if s.Ask != nil {
			for _, o := range s.Ask.Opts { // cards only this question shows
				if k, id, _ := strings.Cut(o.ID, ":"); k == "ec" {
					c, _ := strconv.Atoi(id)
					show(c)
				}
			}
		}
		if showTips {
			s.Tip = g.suggest(me, s.Ask, s.Acts)
		}
	}
	if me >= 0 && !s.Finished {
		s.Mains = g.mains(me, s.Acts)
		for pl := range planets {
			s.LandCost = append(s.LandCost, g.landCost(me, pl))
		}
	}
	return s
}

// suggest asks a hard bot in a hurry, once per position: the room waits for it.
func (g *Game) suggest(p int, q *question, acts []opt) *Tip {
	if g.tip.tip != nil && g.tip.seq == g.Seq && g.tip.seat == p {
		return g.tip.tip
	}
	b := &brain{g: g, p: p, trials: tipTrials, deep: true, wide: 3, turns: 1}
	act, ok := b.move(0)
	if !ok {
		return nil
	}
	var c choice
	_ = json.Unmarshal(act.Payload, &c)
	list := acts
	if q != nil {
		list = append(slices.Clone(q.Opts), acts...)
	}
	for _, o := range list {
		if o.ID == c.ID {
			g.tip = tipCache{g.Seq, p, &Tip{o.ID, o.Text}}
			return g.tip.tip
		}
	}
	return nil
}

func (g *Game) viewPlayer(i int, mine bool, show func(...int)) PlayerView {
	p := &g.P[i]
	v := PlayerView{
		ID: p.ID, Name: p.Name, IsBot: p.Bot, Seat: i, Rival: p.Rival, Score: p.Score, Pub: p.Pub, Cr: p.Cr, En: p.En, Tok: p.Tok,
		Data: p.Data, Exo: p.Exo, HandCount: len(p.Hand), Probes: []ProbeView{}, ProbeLimit: g.probeLimit(i),
		Orbits: slices.Clone(p.Orbits[:]), Lands: slices.Clone(p.Lands[:]), Techs: []int{}, Slots: slices.Clone(p.Slots[:]), Top: p.Top,
		Low: slices.Clone(p.Low[:]), Income: p.Income, Tucked: p.Tucked, Done: p.DoneCards, Passed: p.Passed, Gold: slices.Clone(p.Gold[:]),
		ExertCount: len(p.Exert), ExertDown: len(p.ExertDown), Agency: p.Agency, OnceUsed: p.OnceUsed,
		Borrowed: p.Borrowed, Prepared: p.Prepared, PreparedAt: p.PreparedAt,
	}
	for _, c := range p.Probes {
		v.Probes = append(v.Probes, ProbeView{R: c.R, S: c.S})
	}
	for _, c := range p.Caps {
		x := ProbeView{R: c.At.R, S: c.At.S}
		if mine {
			x.Item = sayFx(specimens[c.Item])
		}
		v.Caps = append(v.Caps, x)
	}
	for t, has := range p.Techs {
		if has {
			v.Techs = append(v.Techs, t)
		}
	}
	for _, m := range p.Missions {
		mv := MissionView{Card: m.Card}
		for c := range deckCards[m.Card].Circles {
			if m.Done>>c&1 == 1 {
				mv.Done = append(mv.Done, c)
			}
		}
		if c := deckCards[m.Card].Cond; c != "" {
			mv.Ready = g.holds(i, c, m.Card)
		}
		v.Missions = append(v.Missions, mv)
		show(m.Card)
	}
	for _, c := range p.Ends {
		v.Ends = append(v.Ends, MessageView{g.endCard(i, c), c})
		show(c)
	}
	for _, m := range p.Messages {
		v.Messages = append(v.Messages, MessageView(m))
		show(m.Card)
	}
	for t := range goldTiles {
		v.GoldNow = append(v.GoldNow, g.goldUnits(i, t))
	}
	if p.Agency >= 0 {
		v.Marks = slices.Clone(p.Marks[:])
		show(p.Prepared)
	}
	if g.found(arkhos) >= 0 {
		v.Security = slices.Clone(p.Security[:])
	}
	if g.found(glyph) >= 0 {
		v.Glyphs = slices.Clone(p.Glyphs[:])
	}
	if mine {
		v.Hand = orEmpty(p.Hand)
		show(p.Hand...)
	}
	if g.found(exert) >= 0 {
		v.Danger = g.danger(i)
		if !mine && g.Phase != PhaseDone { // face-down cards stay secret
			for _, x := range p.ExertDown {
				v.Danger -= exertians[x].Danger
			}
		} else {
			for _, x := range p.ExertDown {
				v.Exert = append(v.Exert, exertians[x].text())
			}
		}
	}
	return v
}

func (g *Game) viewAlien(a int, show func(...int)) AlienView {
	al := &g.Aliens[a]
	v := AlienView{Found: al.Found, Reward: sayFx(discoveryFx[a]), Disc: slices.Clone(al.Disc[:]), Open: -1}
	for c := range al.Over {
		v.Over = append(v.Over, orEmpty(al.Over[c]))
	}
	if !al.Found {
		return v
	}
	sp := &speciesList[al.Kind]
	v.Key, v.Name, v.Hint, v.Open, v.Deck = sp.key, sp.Name, sp.Hint, al.Open, len(al.Deck)
	show(al.Open)
	for c := range sp.Spaces {
		var col []TraceView
		for s, x := range sp.Spaces[c] {
			if al.Kind == masca && c == 2 && s >= 2 && s-2 >= len(g.Shelf) {
				break
			}
			t := TraceView{Text: sayFx(g.spaceFx(a, c, s)), Marks: orEmpty(al.Marks[c][s]), Repeat: x.Repeat, Data: x.Data, Exo: x.Exo, Danger: x.Danger, Level: x.Level}
			if x.Token > 0 {
				t.Glyph = g.GlyphSpace[c][x.Token-1]
			}
			col = append(col, t)
		}
		v.Spaces = append(v.Spaces, col)
	}
	x := &ExtraView{Next: -1}
	v.Extra = x
	switch al.Kind {
	case masca:
		x.Pool = []int{len(g.Pool[0]), len(g.Pool[1])}
	case anomaly:
		x.Next = g.nextAnomaly()
		for c := range g.Anomaly {
			x.Anomalies = append(x.Anomalies, AnomalyView{c, g.Anomaly[c].Sector, sayFx(anomalyFaces[c][g.Anomaly[c].Face]), g.holder(a, c)})
		}
	case centa:
		for _, m := range g.Messages {
			x.Messages = append(x.Messages, sayFx(messages[m]))
		}
	case exert:
		x.ExertAt = slices.Clone(g.ExertAt)
	case glyph:
		x.Planets, x.Stars, x.Slots = slices.Clone(g.GlyphPlanet[:]), slices.Clone(g.GlyphStar[:]), slices.Clone(g.GlyphSlot[:])
	case amoeba:
		x.Organelles, x.Sections = slices.Clone(g.Organelles[:]), organelleSection[:]
	case arkhos:
		if len(g.Explore) > 0 {
			x.Explore = []string{sayFx(arkhosDeck[g.Explore[0]][0]), sayFx(arkhosDeck[g.Explore[0]][1])}
		}
	}
	return v
}

func (g *Game) viewRival() *RivalView {
	r := g.Rival
	v := &RivalView{Seat: r.Seat, Level: g.opts.Level, Progress: r.Progress, Data: r.Data, Tech: r.Tech, Deck: len(r.Deck), Used: len(r.Used),
		Stack: len(r.Stack), Done: r.Done}
	if r.Card >= 0 {
		for _, a := range rivalCards[r.Card].Acts {
			v.Card = append(v.Card, sayRival(a))
		}
	}
	for _, o := range r.Open {
		ov := ObjectiveView{Level: objectives[o.ID].Level}
		for t, task := range objectives[o.ID].Tasks {
			ov.Tasks = append(ov.Tasks, TaskView{sayTask(task), o.Done[t]})
		}
		v.Objectives = append(v.Objectives, ov)
	}
	return v
}

// sayRival puts an action of the rival into words.
func sayRival(act string) string {
	f := strings.Split(act, ":")
	plus := func(n string) string {
		if n == "0" {
			return ""
		}
		return ", 진보 " + n
	}
	switch f[0] {
	case "analyze":
		if f[1] == "0" {
			return "데이터 분석"
		}
		return "데이터 분석, [vp]" + f[1]
	case "launch":
		return "[launch] 발사, [pub]1" + plus(f[1])
	case "tech":
		if f[1] == "0" {
			return "[tech] 기술 개발" + plus(f[2])
		}
		return "[tech] 기술 개발 ([pub]" + f[1] + ")" + plus(f[2])
	case "scan":
		return "[scan] 신호 3개"
	case "trace":
		return "[trace-any] 아무 흔적"
	case "found":
		n, _ := strconv.Atoi(f[1])
		return fmt.Sprintf("외계종 %d이 발견됐으면 특수 카드로 교체", n+1)
	case "probe":
		where := "문양이 있는 행성"
		if f[3] != anyGlyphs {
			var names []string
			for _, k := range strings.Split(f[3], ",") {
				names = append(names, placeName(k))
			}
			where = strings.Join(names, ">")
		}
		what := map[string]string{"orbit": "[orbit] 궤도선/착륙", "land": "[land] 착륙/궤도선", "sample": "[land] 알 찾기와 착륙"}[f[2]]
		return fmt.Sprintf("%s: %s ([move]%s)", what, where, f[1])
	case "special":
		return "외계종 특수 행동"
	}
	return act
}
