package island

import (
	"errors"
	"fmt"
	"sort"

	"webboardgames/internal/game"
)

// ---------- rolling ----------

func (g *Game) doRoll() (game.ActionResult, error) {
	if g.phase != PhaseRoll {
		return game.ActionResult{}, errors.New("지금은 주사위를 굴릴 때가 아닙니다")
	}
	g.dice = [2]int{g.rng.Intn(6) + 1, g.rng.Intn(6) + 1}
	g.rollSeq++
	g.rolled = true
	sum := g.dice[0] + g.dice[1]
	g.tallyRoll(sum)
	evs := []game.Event{g.event("dice", g.turn, sum == 7, "%s님이 주사위 %d (%d+%d)", g.cur().Name, sum, g.dice[0], g.dice[1])}
	if sum == 7 {
		g.discard = map[int]int{}
		for i, p := range g.players {
			if n := p.cards(); n > DiscardAbove {
				g.discard[i] = n / 2
			}
		}
		g.afterRobberPhase = PhaseMain
		if len(g.discard) > 0 {
			g.phase = PhaseDiscard
			evs = append(evs, g.event("info", -1, false, "자원이 %d장을 넘는 사람은 절반을 버립니다", DiscardAbove))
		} else {
			g.phase = PhaseRobber
		}
		return g.result(evs...)
	}
	evs = append(evs, g.produce(sum)...)
	g.phase = PhaseMain
	return g.result(evs...)
}

// produce pays out a roll. If the bank cannot cover every claim on a resource,
// nobody receives it, unless only one player claims it (they get what is left).
func (g *Game) produce(sum int) []game.Event {
	claims := make([][NumRes]int, len(g.players))
	for ti, t := range g.board.Tiles {
		if t.Number != sum || ti == g.board.Robber || t.Res < 0 {
			continue
		}
		for _, v := range t.Verts {
			if o := g.owner[v]; o >= 0 {
				n := 1
				if g.city[v] {
					n = 2
				}
				claims[o][t.Res] += n
			}
		}
	}
	var evs []game.Event
	got := make([][]string, len(g.players))
	for r := 0; r < NumRes; r++ {
		total, claimants := 0, 0
		for i := range g.players {
			if claims[i][r] > 0 {
				total += claims[i][r]
				claimants++
			}
		}
		if total == 0 {
			continue
		}
		if total > g.bank[r] && claimants > 1 {
			evs = append(evs, g.event("info", -1, false, "은행에 %s이(가) 모자라 아무도 받지 못했습니다", resLabel[r]))
			continue
		}
		for i := range g.players {
			n := claims[i][r]
			if n > g.bank[r] {
				n = g.bank[r]
			}
			if n > 0 {
				g.bank[r] -= n
				g.players[i].Res[r] += n
				if g.quiet {
					continue
				}
				if g.tally != nil {
					g.tally.got[i][r] += n
				}
				got[i] = append(got[i], fmt.Sprintf("%s %d", resLabel[r], n))
			}
		}
	}
	for i, list := range got {
		if len(list) > 0 {
			evs = append(evs, g.event("produce", i, false, "%s: %s", g.players[i].Name, joinStr(list)))
		}
	}
	return evs
}

func (g *Game) doDiscard(seat int, cards map[string]int) (game.ActionResult, error) {
	var drop [NumRes]int
	for k, n := range cards {
		r, ok := resIndex(k)
		if !ok || n < 0 {
			return game.ActionResult{}, errors.New("잘못된 자원입니다")
		}
		drop[r] += n
	}
	return g.discardCards(seat, drop)
}

func (g *Game) discardCards(seat int, drop [NumRes]int) (game.ActionResult, error) {
	if g.phase != PhaseDiscard || g.discard[seat] == 0 {
		return game.ActionResult{}, errors.New("지금은 버릴 차례가 아닙니다")
	}
	total := 0
	for _, n := range drop {
		total += n
	}
	if total != g.discard[seat] {
		return game.ActionResult{}, fmt.Errorf("정확히 %d장을 골라 버려야 합니다", g.discard[seat])
	}
	p := g.players[seat]
	if !p.has(drop) {
		return game.ActionResult{}, errors.New("가진 것보다 많이 버릴 수 없습니다")
	}
	for r, n := range drop {
		p.Res[r] -= n
		g.bank[r] += n
	}
	delete(g.discard, seat)
	if g.tally != nil {
		g.tally.dropped[seat] += total
	}
	ev := g.event("discard", seat, false, "%s님이 자원 %d장을 버렸습니다: %s", p.Name, total, g.bundle(drop))
	if len(g.discard) == 0 {
		g.phase = PhaseRobber
	}
	return g.result(ev)
}

// ---------- robber ----------

func (g *Game) doMoveRobber(ti int) (game.ActionResult, error) {
	if g.phase != PhaseRobber {
		return game.ActionResult{}, errors.New("지금은 도적을 옮길 때가 아닙니다")
	}
	if ti < 0 || ti >= len(g.board.Tiles) || ti == g.board.Robber {
		return game.ActionResult{}, errors.New("도적은 다른 타일로 옮겨야 합니다")
	}
	g.board.Robber = ti
	g.boardRev++
	evs := []game.Event{g.event("robber", g.turn, false, "%s님이 도적을 옮겼습니다", g.cur().Name)}
	g.victims = g.robberVictims(ti)
	switch len(g.victims) {
	case 0:
		g.phase = g.afterRobberPhase
	case 1:
		evs = append(evs, g.stealFrom(g.victims[0]))
		g.phase = g.afterRobberPhase
	default:
		g.phase = PhaseSteal
	}
	return g.result(evs...)
}

func (g *Game) robberVictims(ti int) []int {
	seen := map[int]bool{}
	var out []int
	for _, v := range g.board.Tiles[ti].Verts {
		o := g.owner[v]
		if o >= 0 && o != g.turn && !seen[o] && g.players[o].cards() > 0 {
			seen[o] = true
			out = append(out, o)
		}
	}
	sort.Ints(out)
	return out
}

func (g *Game) doSteal(victim int) (game.ActionResult, error) {
	if g.phase != PhaseSteal {
		return game.ActionResult{}, errors.New("지금은 빼앗을 상대를 고를 때가 아닙니다")
	}
	ok := false
	for _, v := range g.victims {
		ok = ok || v == victim
	}
	if !ok {
		return game.ActionResult{}, errors.New("도적 타일에 건물이 있고 자원이 있는 상대만 고를 수 있습니다")
	}
	ev := g.stealFrom(victim)
	g.phase = g.afterRobberPhase
	return g.result(ev)
}

func (g *Game) stealFrom(victim int) game.Event {
	vp := g.players[victim]
	if g.tally != nil {
		g.tally.stole[g.turn]++
		g.tally.lost[victim]++
	}
	n := g.rng.Intn(vp.cards())
	for r := 0; r < NumRes; r++ {
		if n < vp.Res[r] {
			vp.Res[r]--
			g.cur().Res[r]++
			if !g.quiet {
				g.hidden = append(g.hidden, hiddenMove{from: victim, to: g.turn, res: r})
			}
			break
		}
		n -= vp.Res[r]
	}
	return g.event("steal", g.turn, false, "%s님이 %s님의 자원 1장을 빼앗았습니다", g.cur().Name, vp.Name)
}

// ---------- building ----------

func (g *Game) mainOnly() error {
	if g.phase != PhaseMain {
		return errors.New("지금은 그 행동을 할 수 없습니다")
	}
	if g.offer != nil {
		return errors.New("열려 있는 거래 제안을 먼저 마무리하세요")
	}
	return nil
}

func (g *Game) pay(cost [NumRes]int) {
	p := g.cur()
	for r, c := range cost {
		p.Res[r] -= c
		g.bank[r] += c
	}
}

func (g *Game) doBuildRoad(ei int) (game.ActionResult, error) {
	free := g.phase == PhaseRoadBuild
	if !free {
		if err := g.mainOnly(); err != nil {
			return game.ActionResult{}, err
		}
	}
	p := g.cur()
	if p.Roads == 0 {
		return game.ActionResult{}, errors.New("남은 길이 없습니다")
	}
	if !free && !p.has(costRoad) {
		return game.ActionResult{}, errors.New("나무 1, 흙 1이 필요합니다")
	}
	if !g.canRoadAt(g.turn, ei) {
		return game.ActionResult{}, errors.New("내 길이나 건물에 이어지는 빈 길에만 지을 수 있습니다")
	}
	if !free {
		g.pay(costRoad)
	}
	g.road[ei] = g.turn
	g.boardRev++
	p.Roads--
	evs := []game.Event{g.event("build", g.turn, false, "%s님이 길을 지었습니다", p.Name)}
	if free {
		g.freeRoads--
		if g.freeRoads == 0 || p.Roads == 0 || len(g.legalRoads(g.turn)) == 0 {
			g.freeRoads = 0
			g.phase = PhaseMain
		}
	}
	evs = append(evs, g.updateLongestRoad()...)
	return g.finishIfWon(evs)
}

func (g *Game) doBuildSettle(v int) (game.ActionResult, error) {
	if err := g.mainOnly(); err != nil {
		return game.ActionResult{}, err
	}
	p := g.cur()
	if p.Settles == 0 {
		return game.ActionResult{}, errors.New("남은 마을이 없습니다")
	}
	if !p.has(costSettle) {
		return game.ActionResult{}, errors.New("나무·흙·양털·밀이 1개씩 필요합니다")
	}
	if !g.canSettleAt(v) || !g.touchesOwnRoad(g.turn, v) {
		return game.ActionResult{}, errors.New("내 길과 이어지고 이웃 교차점이 비어 있는 곳에만 지을 수 있습니다")
	}
	g.pay(costSettle)
	g.owner[v] = g.turn
	g.boardRev++
	p.Settles--
	evs := []game.Event{g.event("build", g.turn, false, "%s님이 마을을 지었습니다", p.Name)}
	evs = append(evs, g.updateLongestRoad()...) // a new settlement can cut a rival's road
	return g.finishIfWon(evs)
}

func (g *Game) doBuildCity(v int) (game.ActionResult, error) {
	if err := g.mainOnly(); err != nil {
		return game.ActionResult{}, err
	}
	p := g.cur()
	if p.Cities == 0 {
		return game.ActionResult{}, errors.New("남은 도시가 없습니다")
	}
	if !p.has(costCity) {
		return game.ActionResult{}, errors.New("밀 2, 철 3이 필요합니다")
	}
	if v < 0 || v >= len(g.owner) || g.owner[v] != g.turn || g.city[v] {
		return game.ActionResult{}, errors.New("내 마을만 도시로 바꿀 수 있습니다")
	}
	g.pay(costCity)
	g.city[v] = true
	g.boardRev++
	p.Cities--
	p.Settles++
	return g.finishIfWon([]game.Event{g.event("build", g.turn, false, "%s님이 마을을 도시로 키웠습니다", p.Name)})
}

func (g *Game) doBuyDev() (game.ActionResult, error) {
	if err := g.mainOnly(); err != nil {
		return game.ActionResult{}, err
	}
	p := g.cur()
	if len(g.devDeck) == 0 {
		return game.ActionResult{}, errors.New("개척 카드가 다 떨어졌습니다")
	}
	if !p.has(costDev) {
		return game.ActionResult{}, errors.New("양털·밀·철이 1개씩 필요합니다")
	}
	g.pay(costDev)
	card := g.devDeck[0]
	g.devDeck = g.devDeck[1:]
	p.Dev = append(p.Dev, DevCard{Kind: card, BoughtTurn: g.turnNo})
	return g.finishIfWon([]game.Event{g.event("dev", g.turn, false, "%s님이 개척 카드를 샀습니다", p.Name)})
}

// playable reports whether the seat may play a card of this kind now.
func (g *Game) playable(seat int, kind string) bool {
	if kind == DevVP || seat != g.turn || g.devPlayed || g.offer != nil {
		return false
	}
	if g.phase != PhaseMain && !(g.phase == PhaseRoll && kind == DevKnight) {
		return false
	}
	for _, d := range g.players[seat].Dev {
		if d.Kind == kind && d.BoughtTurn < g.turnNo {
			return true
		}
	}
	return false
}

func (g *Game) doPlayDev(kind, res, res2 string) (game.ActionResult, error) {
	if !g.playable(g.turn, kind) {
		return game.ActionResult{}, errors.New("지금 쓸 수 있는 카드가 아닙니다 (산 차례에는 못 쓰고, 한 차례에 1장)")
	}
	p := g.cur()
	var evs []game.Event
	switch kind {
	case DevKnight:
		evs = append(evs, g.event("dev", g.turn, false, "%s님이 기사 카드를 썼습니다", p.Name))
		p.Knights++
		evs = append(evs, g.updateArmy()...)
		g.afterRobberPhase = g.phase // back to rolling, or to the main phase
		g.phase = PhaseRobber
	case DevRoads:
		if p.Roads == 0 || len(g.legalRoads(g.turn)) == 0 {
			return game.ActionResult{}, errors.New("지금은 길을 지을 곳이 없습니다")
		}
		evs = append(evs, g.event("dev", g.turn, false, "%s님이 길 건설 카드를 썼습니다 (길 2개 무료)", p.Name))
		g.freeRoads = 2
		g.phase = PhaseRoadBuild
	case DevMonopo:
		r, ok := resIndex(res)
		if !ok {
			return game.ActionResult{}, errors.New("독점할 자원을 고르세요")
		}
		total := 0
		for i, o := range g.players {
			if i != g.turn {
				total += o.Res[r]
				p.Res[r] += o.Res[r]
				o.Res[r] = 0
			}
		}
		evs = append(evs, g.event("dev", g.turn, true, "%s님이 독점! 모두의 %s %d장을 가져갔습니다", p.Name, resLabel[r], total))
	case DevPlenty:
		r1, ok1 := resIndex(res)
		r2, ok2 := resIndex(res2)
		if !ok1 || !ok2 {
			return game.ActionResult{}, errors.New("받을 자원 2개를 고르세요")
		}
		need := [NumRes]int{}
		need[r1]++
		need[r2]++
		for r, n := range need {
			if g.bank[r] < n {
				return game.ActionResult{}, fmt.Errorf("은행에 %s이(가) 부족합니다", resLabel[r])
			}
		}
		for r, n := range need {
			g.bank[r] -= n
			p.Res[r] += n
		}
		evs = append(evs, g.event("dev", g.turn, false, "%s님이 풍년 카드로 %s, %s을(를) 받았습니다", p.Name, resLabel[r1], resLabel[r2]))
	default:
		return game.ActionResult{}, errors.New("알 수 없는 카드입니다")
	}
	for i, d := range p.Dev {
		if d.Kind == kind && d.BoughtTurn < g.turnNo {
			p.Dev = append(p.Dev[:i], p.Dev[i+1:]...)
			break
		}
	}
	g.devPlayed = true
	return g.finishIfWon(evs)
}

// ---------- trading with the bank ----------

// ratio is the best bank rate for giving resource r.
func (g *Game) ratio(seat, r int) int {
	best := 4
	for v, o := range g.owner {
		if o != seat || g.board.Verts[v].Harbor < 0 {
			continue
		}
		h := g.board.Harbors[g.board.Verts[v].Harbor]
		if h.Res == r && h.Ratio < best {
			best = h.Ratio
		}
		if h.Res < 0 && h.Ratio < best {
			best = h.Ratio
		}
	}
	return best
}

func (g *Game) doBankTrade(give, get string) (game.ActionResult, error) {
	if err := g.mainOnly(); err != nil {
		return game.ActionResult{}, err
	}
	rg, ok1 := resIndex(give)
	rw, ok2 := resIndex(get)
	if !ok1 || !ok2 || rg == rw {
		return game.ActionResult{}, errors.New("주고받을 자원을 서로 다르게 고르세요")
	}
	n := g.ratio(g.turn, rg)
	p := g.cur()
	if p.Res[rg] < n {
		return game.ActionResult{}, fmt.Errorf("%s %d장이 필요합니다", resLabel[rg], n)
	}
	if g.bank[rw] == 0 {
		return game.ActionResult{}, fmt.Errorf("은행에 %s이(가) 없습니다", resLabel[rw])
	}
	p.Res[rg] -= n
	g.bank[rg] += n
	g.bank[rw]--
	p.Res[rw]++
	return g.result(g.event("trade", g.turn, false, "%s님이 %s %d장을 %s 1장으로 바꿨습니다", p.Name, resLabel[rg], n, resLabel[rw]))
}

func joinStr(xs []string) string {
	s := ""
	for i, x := range xs {
		if i > 0 {
			s += ", "
		}
		s += x
	}
	return s
}
