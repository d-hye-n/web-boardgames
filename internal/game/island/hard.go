package island

import (
	mrand "math/rand"
	"sort"
	"time"

	"webboardgames/internal/game"
)

// hardThink is the bot's effort for one move. The cap is for the server, where
// a move takes about ten times as long as on a desktop.
var hardThink = thinking{keep: 12, sims: 96, rounds: 2, setup: 4}

var hardTime = 700 * time.Millisecond

// PrepareBot implements game.BotThinker: a hard bot thinks on a copy.
func (g *Game) PrepareBot(playerID string) func() (game.Action, bool) {
	s := g.seat(playerID)
	if !g.hardBots[playerID] || g.finished || s < 0 {
		return nil
	}
	c, rng := g.clone(), mrand.New(newFastSource(g.botRng.Int63()))
	return func() (game.Action, bool) {
		th := hardThink
		th.until = time.Now().Add(hardTime)
		m, ok := c.hardMove(s, th, rng)
		if !ok {
			return game.Action{}, false
		}
		return c.action(m), true
	}
}

// clone copies everything a move can change. Board data that never changes is
// shared, and the event log is left out.
func (g *Game) clone() *Game {
	c := *g
	c.log, c.hidden, c.tally = nil, nil, nil
	b := *g.board // the robber moves
	c.board = &b
	c.owner = append([]int(nil), g.owner...)
	c.city = append([]bool(nil), g.city...)
	c.road = append([]int(nil), g.road...)
	c.victims = append([]int(nil), g.victims...)
	c.track = append([]handInfo(nil), g.track...)
	c.discard = make(map[int]int, len(g.discard))
	for k, v := range g.discard {
		c.discard[k] = v
	}
	if g.offer != nil {
		o := *g.offer
		o.Responses = append([]Response(nil), g.offer.Responses...)
		c.offer = &o
	}
	ps := make([]Player, len(g.players))
	c.players = make([]*Player, len(g.players))
	for i, p := range g.players {
		ps[i] = *p
		ps[i].Dev = append([]DevCard(nil), p.Dev...)
		c.players[i] = &ps[i]
	}
	return &c
}

// view is a clone as the seat sees the game: the cards it cannot know (other
// hands' unseen cards, other players' development cards and the deck) are
// shuffled together and dealt again.
func (g *Game) view(seat int, rng *mrand.Rand) *Game {
	c := g.clone()
	c.rng, c.quiet, c.track = rng, true, nil
	c.boardRev++ // a real game does not keep spots, so start from fresh ones
	open := g.cfg.HandView == game.HandOpen

	// Resource cards nobody at the table can place: all cards, less the bank,
	// my hand and what is known of the others.
	var unseen []int
	if !open {
		for r := 0; r < NumRes; r++ {
			n := BankPerRes - g.bank[r]
			for i, p := range g.players {
				if i == seat {
					n -= p.Res[r]
				} else {
					n -= g.track[i].Known[r]
				}
			}
			for ; n > 0; n-- {
				unseen = append(unseen, r)
			}
		}
		rng.Shuffle(len(unseen), func(i, j int) { unseen[i], unseen[j] = unseen[j], unseen[i] })
	}
	dev := append(make([]string, 0, 25), g.devDeck...)
	for i, p := range g.players {
		if i == seat {
			continue
		}
		for _, d := range p.Dev {
			dev = append(dev, d.Kind)
		}
		if !open {
			c.players[i].Res = g.track[i].Known
			for k := 0; k < g.track[i].Unknown && len(unseen) > 0; k++ {
				c.players[i].Res[unseen[0]]++
				unseen = unseen[1:]
			}
		}
	}
	rng.Shuffle(len(dev), func(i, j int) { dev[i], dev[j] = dev[j], dev[i] })
	for i, p := range c.players {
		if i == seat {
			continue
		}
		for k := range p.Dev {
			p.Dev[k].Kind = dev[len(dev)-1]
			dev = dev[:len(dev)-1]
		}
	}
	c.devDeck = dev
	c.cfg.HandView = game.HandOpen // playouts use the dealt hands, untracked
	return c
}

// step plays one easy move for whoever owes one; false if nobody can move.
func (g *Game) step() bool {
	if g.phase == PhaseDiscard {
		for s := range g.players {
			if g.discard[s] > 0 {
				m, ok := g.easyMove(s)
				return ok && g.do(s, m) == nil
			}
		}
		return false
	}
	if g.offer != nil {
		for s, r := range g.offer.Responses {
			if s != g.offer.From && r.Status == RespPending {
				m, ok := g.easyMove(s)
				return ok && g.do(s, m) == nil
			}
		}
	}
	m, ok := g.easyMove(g.turn)
	return ok && g.do(g.turn, m) == nil
}

// thinking is how hard the bot looks.
type thinking struct {
	keep   int       // candidates that survive the first look
	sims   int       // playouts for the finalists
	rounds int       // rounds each playout looks ahead
	setup  int       // the same for the opening placements
	until  time.Time // stop here and take the best so far; zero: no limit
}

type scored struct {
	m    move
	sum  float64
	n    int
	must bool // never dropped by the first look
}

// hardMove picks the seat's move: list the sensible ones, rate each by the
// table right after it, then play the best few out against the easy rule and
// keep the one with the best average chance to win.
func (g *Game) hardMove(seat int, th thinking, rng *mrand.Rand) (move, bool) {
	easy, ok := g.easyMove(seat)
	if !ok {
		return easy, false
	}
	cands := g.candidates(seat, easy)
	if len(cands) < 2 {
		return easy, true
	}
	if len(cands) > th.keep {
		cands = g.firstLook(seat, cands, th.keep, rng)
	}
	rounds := th.rounds
	if g.isSetup() {
		rounds = th.setup
	}
	// Playouts in batches; after each, the clearly worse half drops out.
	// Every candidate faces the same deals and dice within a batch.
	alive := cands
	batch := max(4, th.sims/8)
	for done := 0; done < th.sims && len(alive) > 1; {
		for k := 0; k < batch; k++ {
			seed := rng.Int63()
			for i := range alive {
				c := g.view(seat, mrand.New(newFastSource(seed)))
				if c.do(seat, alive[i].m) != nil {
					alive[i].n, alive[i].sum = 1<<30, -1
					continue
				}
				alive[i].sum += c.playout(seat, rounds)
				alive[i].n++
			}
			if !th.until.IsZero() && time.Now().After(th.until) {
				done = th.sims
				break
			}
		}
		done += batch
		sort.SliceStable(alive, func(i, j int) bool { return alive[i].mean() > alive[j].mean() })
		if len(alive) > 2 {
			alive = alive[:(len(alive)+1)/2]
		}
	}
	return alive[0].m, true
}

func (s scored) mean() float64 { return s.sum / float64(max(s.n, 1)) }

// playout plays on for some rounds and returns the seat's chance to win.
func (g *Game) playout(seat, rounds int) float64 {
	end := max(g.turnNo, 1) + rounds*len(g.players)
	for !g.finished && (g.turnNo < end || g.phase != PhaseRoll) {
		if !g.step() {
			break
		}
	}
	return g.chances()[seat]
}

// firstLook keeps the candidates whose table looks best right after the move.
func (g *Game) firstLook(seat int, cands []scored, keep int, rng *mrand.Rand) []scored {
	const deals = 3
	for i := range cands {
		for k := 0; k < deals; k++ {
			c := g.view(seat, mrand.New(newFastSource(int64(k)+1)))
			if c.do(seat, cands[i].m) != nil {
				cands[i].sum, cands[i].must = -1, false
				break
			}
			// See an open offer or the robber through to its end first.
			for c.offer != nil || c.phase == PhaseRobber || c.phase == PhaseSteal {
				if !c.step() {
					break
				}
			}
			cands[i].sum += c.chances()[seat] / deals
		}
	}
	sort.SliceStable(cands, func(i, j int) bool {
		if cands[i].must != cands[j].must {
			return cands[i].must
		}
		return cands[i].sum > cands[j].sum
	})
	cands = cands[:keep]
	for i := range cands {
		cands[i].sum = 0
	}
	return cands
}

// candidates lists the moves worth comparing, the easy bot's own first.
func (g *Game) candidates(seat int, easy move) []scored {
	out := []scored{{m: easy, must: true}}
	add := func(m move) {
		for _, c := range out {
			if sameMove(c.m, m) {
				return
			}
		}
		out = append(out, scored{m: m})
	}
	p := g.players[seat]
	switch {
	case g.phase == PhaseDiscard:
		for _, cost := range [][NumRes]int{costCity, costSettle, costDev, costRoad} {
			add(move{typ: "discard", give: dropFor(p.Res, cost, g.discard[seat])})
		}
		return out
	case g.offer != nil && seat != g.offer.From:
		if p.has(g.offer.Want) {
			add(move{typ: "respond", accept: true})
		}
		add(move{typ: "respond"})
		return out
	case g.offer != nil:
		for i, r := range g.offer.Responses {
			if (r.Status == RespAccept || r.Status == RespCounter) && p.has(r.Give) {
				add(move{typ: "confirm_trade", seat: i})
			}
		}
		add(move{typ: "cancel_offer"})
		return out
	}
	switch g.phase {
	case PhaseSetupSettle:
		for _, v := range g.legalSettlements(seat) {
			add(move{typ: "place_settlement", at: v})
		}
	case PhaseSetupRoad:
		for _, e := range g.legalRoads(seat) {
			add(move{typ: "place_road", at: e})
		}
	case PhaseRoll:
		add(move{typ: "roll"})
		if g.playable(seat, DevKnight) {
			add(move{typ: "play_dev", card: DevKnight})
		}
	case PhaseRobber:
		for ti, t := range g.board.Tiles {
			if ti == g.board.Robber {
				continue
			}
			for _, v := range t.Verts {
				if o := g.owner[v]; o >= 0 && o != seat {
					add(move{typ: "move_robber", at: ti})
					break
				}
			}
		}
	case PhaseSteal:
		for _, v := range g.victims {
			add(move{typ: "steal", seat: v})
		}
	case PhaseRoadBuild:
		for _, e := range g.legalRoads(seat) {
			add(move{typ: "build_road", at: e})
		}
	case PhaseMain:
		add(move{typ: "end_turn"})
		out[len(out)-1].must = true
		g.mainCandidates(seat, add)
	}
	return out
}

func (g *Game) mainCandidates(seat int, add func(move)) {
	p := g.players[seat]
	if p.Cities > 0 && p.has(costCity) {
		for _, v := range g.legalCities(seat) {
			add(move{typ: "build_city", at: v})
		}
	}
	if p.Settles > 0 && p.has(costSettle) {
		for _, v := range g.legalSettlements(seat) {
			add(move{typ: "build_settlement", at: v})
		}
	}
	if p.Roads > 0 && p.has(costRoad) {
		for _, e := range g.legalRoads(seat) {
			add(move{typ: "build_road", at: e})
		}
	}
	if len(g.devDeck) > 0 && p.has(costDev) {
		add(move{typ: "buy_dev"})
	}
	if g.playable(seat, DevKnight) {
		add(move{typ: "play_dev", card: DevKnight})
	}
	if g.playable(seat, DevRoads) && p.Roads > 0 && len(g.legalRoads(seat)) > 0 {
		add(move{typ: "play_dev", card: DevRoads})
	}
	if g.playable(seat, DevMonopo) {
		for r := 0; r < NumRes; r++ {
			add(move{typ: "play_dev", card: DevMonopo, res: r})
		}
	}
	if g.playable(seat, DevPlenty) {
		for a := 0; a < NumRes; a++ {
			for b := a; b < NumRes; b++ {
				if g.bank[a] > 0 && g.bank[b] > 0 && (a != b || g.bank[a] > 1) {
					add(move{typ: "play_dev", card: DevPlenty, res: a, res2: b})
				}
			}
		}
	}
	for r := 0; r < NumRes; r++ {
		if p.Res[r] < g.ratio(seat, r) {
			continue
		}
		for q := 0; q < NumRes; q++ {
			if q != r && g.bank[q] > 0 {
				add(move{typ: "bank_trade", res: r, res2: q})
			}
		}
	}
	if g.offeredTurn == g.turnNo {
		return // one offer a turn: more would only tire the table
	}
	for q := 0; q < NumRes; q++ {
		to := g.mayHold(seat, q)
		if len(to) == 0 {
			continue
		}
		for r := 0; r < NumRes; r++ {
			if r != q && p.Res[r] > 0 {
				m := move{typ: "offer", to: to}
				m.give[r], m.want[q] = 1, 1
				add(m)
			}
		}
	}
}

// dropFor discards n cards, keeping what the cost needs as long as it can.
func dropFor(res, cost [NumRes]int, n int) (drop [NumRes]int) {
	for ; n > 0; n-- {
		pick, pv := -1, 0
		for r, have := range res {
			if v := have - cost[r]; have > 0 && (pick < 0 || v > pv) {
				pick, pv = r, v
			}
		}
		res[pick]--
		drop[pick]++
	}
	return drop
}

func sameMove(a, b move) bool {
	return a.typ == b.typ && a.at == b.at && a.seat == b.seat && a.card == b.card && a.res == b.res &&
		a.res2 == b.res2 && a.give == b.give && a.want == b.want && a.accept == b.accept
}

// fastSource is a small random source: seeding the standard one costs more
// than a short playout step.
type fastSource struct{ s uint64 }

func newFastSource(seed int64) *fastSource { return &fastSource{uint64(seed)} }

func (f *fastSource) Seed(seed int64) { f.s = uint64(seed) }
func (f *fastSource) Int63() int64    { return int64(f.Uint64() >> 1) }
func (f *fastSource) Uint64() uint64 { // splitmix64
	f.s += 0x9e3779b97f4a7c15
	z := f.s
	z = (z ^ z>>30) * 0xbf58476d1ce4e5b9
	z = (z ^ z>>27) * 0x94d049bb133111eb
	return z ^ z>>31
}
