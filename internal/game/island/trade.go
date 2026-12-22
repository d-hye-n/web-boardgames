package island

import (
	"errors"
	"fmt"

	"webboardgames/internal/game"
)

// Response statuses to an open offer.
const (
	RespPending = "pending"
	RespAccept  = "accept"
	RespReject  = "reject"
	RespCounter = "counter"
	RespNone    = "none" // not asked: the proposer offered to others only
)

// MaxOffersPerTurn keeps a turn from turning into endless haggling.
const MaxOffersPerTurn = 4

// Offer is the player on turn proposing a trade to everyone else. Give and
// Want are from the proposer's side.
type Offer struct {
	ID        int
	From      int
	Give      [NumRes]int
	Want      [NumRes]int
	Responses []Response // by seat; the proposer's own entry is unused
}

// Response is one player's answer. A counter holds new terms, also written
// from the proposer's side (what the proposer would give and get).
type Response struct {
	Status string
	Give   [NumRes]int
	Want   [NumRes]int
	Auto   bool // passed automatically: did not hold the cards asked for
}

func parseBundle(m map[string]int) ([NumRes]int, int, error) {
	var b [NumRes]int
	total := 0
	for k, n := range m {
		r, ok := resIndex(k)
		if !ok || n < 0 || n > 19 {
			return b, 0, errors.New("잘못된 자원입니다")
		}
		b[r] += n
		total += n
	}
	return b, total, nil
}

func validTerms(give, want [NumRes]int) error {
	gt, wt := 0, 0
	for r := 0; r < NumRes; r++ {
		gt += give[r]
		wt += want[r]
		if give[r] > 0 && want[r] > 0 {
			return errors.New("같은 자원을 주고받을 수는 없습니다")
		}
	}
	if gt == 0 || wt == 0 {
		return errors.New("주는 자원과 받는 자원을 모두 정하세요")
	}
	return nil
}

func bundleText(b [NumRes]int) string {
	var parts []string
	for r, n := range b {
		if n > 0 {
			parts = append(parts, fmt.Sprintf("%s %d", resLabel[r], n))
		}
	}
	return joinStr(parts)
}

// bundle is the text of some cards, or nothing in a playout where nobody reads.
func (g *Game) bundle(b [NumRes]int) string {
	if g.quiet {
		return ""
	}
	return bundleText(b)
}

// doOffer opens an offer to the seats in to, or to everyone when to is empty.
func (g *Game) doOffer(giveM, wantM map[string]int, to []int) (game.ActionResult, error) {
	give, _, err := parseBundle(giveM)
	if err != nil {
		return game.ActionResult{}, err
	}
	want, _, err := parseBundle(wantM)
	if err != nil {
		return game.ActionResult{}, err
	}
	return g.offerTrade(give, want, to)
}

func (g *Game) offerTrade(give, want [NumRes]int, to []int) (game.ActionResult, error) {
	if err := g.mainOnly(); err != nil {
		return game.ActionResult{}, err
	}
	if g.offersThisTurn >= MaxOffersPerTurn {
		return game.ActionResult{}, fmt.Errorf("거래 제안은 한 차례에 %d번까지 할 수 있습니다", MaxOffersPerTurn)
	}
	if err := validTerms(give, want); err != nil {
		return game.ActionResult{}, err
	}
	if !g.cur().has(give) {
		return game.ActionResult{}, errors.New("가진 자원만 내놓을 수 있습니다")
	}
	g.offerSeq++
	g.offersThisTurn++
	g.offeredTurn = g.turnNo
	o := &Offer{ID: g.offerSeq, From: g.turn, Give: give, Want: want, Responses: make([]Response, len(g.players))}
	for i := range o.Responses {
		o.Responses[i].Status = RespPending
	}
	o.Responses[g.turn].Status = ""
	if len(to) > 0 {
		asked := map[int]bool{}
		for _, t := range to {
			asked[t] = true
		}
		for i := range o.Responses {
			if i != g.turn && !asked[i] {
				o.Responses[i].Status = RespNone
			}
		}
	}
	// Whoever lacks the cards asked for could only counter or refuse; pass
	// them at once so nobody has to answer an offer they cannot take.
	for i, p := range g.players {
		if i != g.turn && o.Responses[i].Status == RespPending && !p.has(want) {
			o.Responses[i] = Response{Status: RespReject, Auto: true}
		}
	}
	g.offer = o
	whom := ""
	if len(to) > 0 && !g.quiet {
		var names []string
		for i, r := range o.Responses {
			if i != g.turn && r.Status != RespNone {
				names = append(names, g.players[i].Name)
			}
		}
		whom = fmt.Sprintf(" (%s님에게)", joinStr(names))
	}
	evs := []game.Event{g.event("offer", g.turn, false, "%s님의 거래 제안%s: %s 줄게요 ↔ %s 원해요", g.cur().Name, whom, g.bundle(give), g.bundle(want))}
	if g.allRejected() {
		g.offer = nil
		g.offersThisTurn-- // nobody could answer: it does not use up a try
		evs = append(evs, g.event("trade", g.turn, false, "그 자원을 줄 수 있는 사람이 없어 제안이 닫혔습니다"))
	}
	return g.result(evs...)
}

// doRespond answers the open offer: yes, no, or new terms (giveM/wantM, from
// the responder's side).
func (g *Game) doRespond(seat int, accept *bool, giveM, wantM map[string]int) (game.ActionResult, error) {
	give, _, err := parseBundle(giveM)
	if err != nil {
		return game.ActionResult{}, err
	}
	want, _, err := parseBundle(wantM)
	if err != nil {
		return game.ActionResult{}, err
	}
	if (len(giveM) > 0 || len(wantM) > 0) && give == want { // both empty
		return game.ActionResult{}, validTerms(give, want)
	}
	return g.respond(seat, accept != nil && *accept, give, want)
}

func (g *Game) respond(seat int, accept bool, rGive, rWant [NumRes]int) (game.ActionResult, error) {
	o := g.offer
	if o == nil || g.phase != PhaseMain {
		return game.ActionResult{}, errors.New("열려 있는 거래 제안이 없습니다")
	}
	if seat == o.From {
		return game.ActionResult{}, errors.New("내 제안에는 답할 수 없습니다")
	}
	if o.Responses[seat].Status == RespNone {
		return game.ActionResult{}, errors.New("나에게 온 제안이 아닙니다")
	}
	if o.Responses[seat].Status != RespPending {
		return game.ActionResult{}, errors.New("이미 답했습니다")
	}
	p := g.players[seat]
	var ev game.Event
	switch {
	case rGive != rWant: // a counter; both are empty in a plain answer
		if err := validTerms(rGive, rWant); err != nil {
			return game.ActionResult{}, err
		}
		if !p.has(rGive) {
			return game.ActionResult{}, errors.New("가진 자원만 내놓을 수 있습니다")
		}
		o.Responses[seat] = Response{Status: RespCounter, Give: rWant, Want: rGive}
		ev = g.event("offer", seat, false, "%s님의 역제안: %s 줄게요 ↔ %s 원해요", p.Name, g.bundle(rGive), g.bundle(rWant))
	case accept:
		if !p.has(o.Want) {
			return game.ActionResult{}, errors.New("요청한 자원이 부족해 수락할 수 없습니다")
		}
		o.Responses[seat] = Response{Status: RespAccept, Give: o.Give, Want: o.Want}
		ev = g.event("offer", seat, false, "%s님이 제안을 수락했습니다", p.Name)
	default:
		o.Responses[seat] = Response{Status: RespReject}
		ev = g.event("offer", seat, false, "%s님이 제안을 거절했습니다", p.Name)
	}
	evs := []game.Event{ev}
	if g.allRejected() {
		g.offer = nil
		evs = append(evs, g.event("trade", o.From, false, "모두 거절해 제안이 닫혔습니다"))
	}
	return g.result(evs...)
}

func (g *Game) allRejected() bool {
	for i, r := range g.offer.Responses {
		if i != g.offer.From && r.Status != RespReject && r.Status != RespNone {
			return false
		}
	}
	return true
}

func (g *Game) doCancelOffer() (game.ActionResult, error) {
	if g.offer == nil {
		return game.ActionResult{}, errors.New("열려 있는 거래 제안이 없습니다")
	}
	g.offer = nil
	return g.result(g.event("trade", g.turn, false, "%s님이 거래 제안을 거뒀습니다", g.cur().Name))
}

func (g *Game) doConfirmTrade(partner int) (game.ActionResult, error) {
	o := g.offer
	if o == nil {
		return game.ActionResult{}, errors.New("열려 있는 거래 제안이 없습니다")
	}
	if partner < 0 || partner == o.From {
		return game.ActionResult{}, errors.New("거래할 상대를 고르세요")
	}
	r := o.Responses[partner]
	if r.Status != RespAccept && r.Status != RespCounter {
		return game.ActionResult{}, errors.New("수락하거나 역제안한 상대와만 거래할 수 있습니다")
	}
	me, them := g.players[o.From], g.players[partner]
	if !me.has(r.Give) {
		return game.ActionResult{}, errors.New("내 자원이 부족해 거래할 수 없습니다")
	}
	if !them.has(r.Want) {
		return game.ActionResult{}, fmt.Errorf("%s님의 자원이 부족해 거래할 수 없습니다", them.Name)
	}
	for i := 0; i < NumRes; i++ {
		me.Res[i] += r.Want[i] - r.Give[i]
		them.Res[i] += r.Give[i] - r.Want[i]
	}
	g.offer = nil
	return g.result(g.event("trade", o.From, true, "%s님과 %s님이 거래했습니다: %s ↔ %s", me.Name, them.Name, g.bundle(r.Give), g.bundle(r.Want)))
}
