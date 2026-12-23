package london

import (
	"math"
	mrand "math/rand"
	"sort"
	"time"

	"webboardgames/internal/game"
)

// line is a way to play on: the move to make first and what it leads to.
type line struct {
	first move
	then  move // the second action, when both were searched
	two   bool
	t     table
	v     float64
}

// after plays a move and then, while selling, whatever else sells best.
func (t *table) after(m move, w *weights) (table, bool) {
	next := *t
	next.Log = nil
	if next.do(m) != nil {
		return next, false
	}
	seat := t.cur()
	for next.Phase == phaseSell {
		best, bestV, done := next, math.Inf(-1), true
		for _, s := range next.sales(nil, seat, -1) {
			n := next
			if n.do(s) != nil {
				continue
			}
			if v := n.value(seat, w); v > bestV {
				best, bestV, done = n, v, false
			}
		}
		stop := next
		if stop.do(newMove(mvSold)) != nil {
			break
		}
		if done || stop.value(seat, w) >= bestV {
			return stop, true
		}
		next = best
	}
	return next, true
}

// lines rates every move of the seat on turn, best first.
func (t *table) lines(w *weights) []line {
	seat := t.cur()
	var out []line
	for _, m := range t.moves(nil) {
		next, ok := t.after(m, w)
		if !ok {
			continue
		}
		out = append(out, line{first: m, t: next, v: next.outlook(seat, w)})
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].v > out[j].v })
	return out
}

// plan looks at the whole turn: the width best first actions, each followed
// by its best second one.
func (t *table) plan(w *weights, width int) []line {
	first := t.lines(w)
	if t.Phase != phaseAct || t.Actions < 2 || width == 0 {
		return first
	}
	if len(first) > width {
		first = first[:width]
	}
	for i := range first {
		l := &first[i]
		if l.t.Phase != phaseAct {
			continue
		}
		if second := l.t.lines(w); len(second) > 0 {
			l.then, l.two, l.t, l.v = second[0].first, true, second[0].t, second[0].v
		}
	}
	sort.SliceStable(first, func(i, j int) bool { return first[i].v > first[j].v })
	return first
}

// greedy plays the best single action and says whether there was one. It is
// lines without the list, for playouts.
func (t *table) greedy(w *weights) bool {
	seat := t.cur()
	var room [160]move
	var top table
	topV := math.Inf(-1)
	for _, m := range t.moves(room[:0]) {
		if next, ok := t.after(m, w); ok {
			if v := next.outlook(seat, w); v > topV {
				top, topV = next, v
			}
		}
	}
	if math.IsInf(topV, -1) {
		return false
	}
	*t = top
	return true
}

// choose is the bot's move, or the idle one when nothing else works.
func (t *table) choose(w *weights, width int) move {
	if t.Phase == phaseEnd || t.Phase == phaseDebt {
		return t.idleMove(t.cur())
	}
	if l := t.plan(w, width); len(l) > 0 {
		return l[0].first
	}
	return t.idleMove(t.cur())
}

// The easy bot looks one action ahead and now and then settles for another
// good move than the best.
const (
	easySlip  = 0.65 // how often
	easyMoves = 6    // among how many
	easyLoss  = 11.0 // and how much worse a move may be, in points
)

func (t *table) easy(w *weights, rng *mrand.Rand) move {
	if t.Phase == phaseEnd || t.Phase == phaseDebt {
		return t.idleMove(t.cur())
	}
	l := t.lines(w)
	if len(l) == 0 {
		return t.idleMove(t.cur())
	}
	if t.Phase == phaseAct && rng.Float64() < easySlip {
		n := 1
		for n < len(l) && n < easyMoves && l[n].v > l[0].v-easyLoss {
			n++
		}
		return l[rng.Intn(n)].first
	}
	return l[0].first
}

// PrepareBot implements game.BotThinker: hard bots think with the room
// unlocked.
func (g *Game) PrepareBot(playerID string) func() (game.Action, bool) {
	seat := g.seat(playerID)
	if g.IsFinished() || seat < 0 || seat != g.t.cur() || !g.players[seat].Hard || g.t.Phase != phaseAct {
		return nil
	}
	t := *g.t
	t.Log = nil
	rng := mrand.New(mrand.NewSource(g.botRng.Int63()))
	return func() (game.Action, bool) {
		return t.think(&bestWeights, rng, time.Now().Add(hardTime), hardMax).action(), true
	}
}

// BotAction implements game.Game.
func (g *Game) BotAction(playerID string) (game.Action, bool) {
	seat := g.seat(playerID)
	if g.IsFinished() || seat < 0 || seat != g.t.cur() {
		return game.Action{}, false
	}
	t := *g.t
	t.Log = nil
	if g.players[seat].Hard {
		return t.choose(&bestWeights, hardWidth).action(), true
	}
	return t.easy(&bestWeights, g.botRng).action(), true
}
