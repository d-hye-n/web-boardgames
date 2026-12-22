package splendor

import (
	"encoding/json"
	"errors"
	"fmt"

	"webboardgames/internal/game"
)

// ---- actions ----

func (g *Game) ApplyAction(playerID string, action game.Action) (game.ActionResult, error) {
	if g.finished {
		return game.ActionResult{}, errors.New("이미 종료된 게임입니다")
	}
	if g.idx(playerID) < 0 {
		return game.ActionResult{}, errors.New("이 게임의 참가자가 아닙니다")
	}
	if playerID != g.cur().ID {
		return game.ActionResult{}, errors.New("지금은 당신의 차례가 아닙니다")
	}
	switch g.phase {
	case PhaseDiscard:
		if action.Type != "discard" {
			return game.ActionResult{}, errors.New("토큰을 10개까지 버려야 합니다")
		}
	case PhaseNoble:
		if action.Type != "choose_noble" {
			return game.ActionResult{}, errors.New("방문할 귀족을 선택해야 합니다")
		}
	case PhaseAction:
		switch action.Type {
		case "take_gems", "take_two", "reserve", "buy":
		case "pass":
			if g.hasLegalMove(g.cur()) {
				return game.ActionResult{}, errors.New("할 수 있는 행동이 있으면 패스할 수 없습니다")
			}
			cur := g.cur()
			return g.endTurn([]game.Event{{Kind: "info", PlayerID: cur.ID, Text: fmt.Sprintf("%s님은 할 수 있는 행동이 없어 차례를 넘겼습니다", cur.Name)}}), nil
		default:
			return game.ActionResult{}, fmt.Errorf("알 수 없는 액션: %s", action.Type)
		}
	}

	switch action.Type {
	case "take_gems":
		return g.applyTakeGems(action.Payload)
	case "take_two":
		return g.applyTakeTwo(action.Payload)
	case "reserve":
		return g.applyReserve(action.Payload)
	case "buy":
		return g.applyBuy(action.Payload)
	case "discard":
		return g.applyDiscard(action.Payload)
	case "choose_noble":
		return g.applyChooseNoble(action.Payload)
	}
	return game.ActionResult{}, fmt.Errorf("알 수 없는 액션: %s", action.Type)
}

func colorIndex(s string) (int, bool) {
	for i := 0; i < nColors; i++ {
		if colorKeys[i] == s {
			return i, true
		}
	}
	return 0, false
}

func (g *Game) applyTakeGems(payload json.RawMessage) (game.ActionResult, error) {
	var p struct {
		Colors []string `json:"colors"`
	}
	if err := json.Unmarshal(payload, &p); err != nil {
		return game.ActionResult{}, errors.New("잘못된 토큰 선택입니다")
	}
	seen := map[int]bool{}
	var idxs []int
	for _, s := range p.Colors {
		ci, ok := colorIndex(s)
		if !ok {
			return game.ActionResult{}, errors.New("알 수 없는 보석 색입니다")
		}
		if ci == Gold {
			return game.ActionResult{}, errors.New("황금은 직접 가져올 수 없습니다")
		}
		if seen[ci] {
			return game.ActionResult{}, errors.New("서로 다른 색을 골라야 합니다")
		}
		seen[ci] = true
		if g.bank[ci] <= 0 {
			return game.ActionResult{}, fmt.Errorf("%s 토큰이 없습니다", colorLabel[ci])
		}
		idxs = append(idxs, ci)
	}
	if len(idxs) < 1 || len(idxs) > 3 {
		return game.ActionResult{}, errors.New("서로 다른 색 토큰을 1~3개 고르세요")
	}
	// Must take 3 when 3+ colors are available (no under-drawing to stall).
	avail := 0
	for c := 0; c < nColors; c++ {
		if g.bank[c] > 0 {
			avail++
		}
	}
	want := 3
	if avail < 3 {
		want = avail
	}
	if len(idxs) != want {
		return game.ActionResult{}, fmt.Errorf("서로 다른 색 %d개를 가져와야 합니다", want)
	}

	cur := g.cur()
	for _, ci := range idxs {
		g.bank[ci]--
		cur.Tokens[ci]++
	}
	ev := game.Event{Kind: "take", PlayerID: cur.ID, Text: fmt.Sprintf("%s님이 %s 토큰을 가져왔습니다", cur.Name, joinColors(idxs))}
	return g.afterTake(ev), nil
}

func (g *Game) applyTakeTwo(payload json.RawMessage) (game.ActionResult, error) {
	var p struct {
		Color string `json:"color"`
	}
	if err := json.Unmarshal(payload, &p); err != nil {
		return game.ActionResult{}, errors.New("잘못된 토큰 선택입니다")
	}
	ci, ok := colorIndex(p.Color)
	if !ok || ci == Gold {
		return game.ActionResult{}, errors.New("알 수 없는 보석 색입니다")
	}
	if g.bank[ci] < 4 {
		return game.ActionResult{}, errors.New("같은 색 2개는 더미에 4개 이상 남아 있을 때만 가능합니다")
	}
	cur := g.cur()
	g.bank[ci] -= 2
	cur.Tokens[ci] += 2
	ev := game.Event{Kind: "take", PlayerID: cur.ID, Text: fmt.Sprintf("%s님이 %s 토큰 2개를 가져왔습니다", cur.Name, colorLabel[ci])}
	return g.afterTake(ev), nil
}

// afterTake moves to discard if over the limit, else ends the turn.
func (g *Game) afterTake(ev game.Event) game.ActionResult {
	if g.cur().tokenTotal() > TokenLimit {
		g.phase = PhaseDiscard
		return game.ActionResult{Events: []game.Event{ev}}
	}
	return g.endTurn([]game.Event{ev})
}

func (g *Game) findBoardCard(id int) (tier, slot int) {
	for t := 0; t < 3; t++ {
		for s, c := range g.board[t] {
			if c != nil && c.ID == id {
				return t, s
			}
		}
	}
	return -1, -1
}

func (g *Game) drawInto(tier, slot int) {
	if len(g.decks[tier]) > 0 {
		g.board[tier][slot] = g.decks[tier][0]
		g.decks[tier] = g.decks[tier][1:]
	} else {
		g.board[tier][slot] = nil
	}
}

func (g *Game) applyReserve(payload json.RawMessage) (game.ActionResult, error) {
	var p struct {
		CardID int  `json:"cardId"`
		Tier   int  `json:"tier"`
		Blind  bool `json:"blind"`
	}
	if err := json.Unmarshal(payload, &p); err != nil {
		return game.ActionResult{}, errors.New("잘못된 예약 요청입니다")
	}
	cur := g.cur()
	if len(cur.Reserved) >= MaxReserved {
		return game.ActionResult{}, errors.New("예약은 최대 3장까지 가능합니다")
	}
	var card *Card
	var label string
	if p.Blind {
		if p.Tier < 1 || p.Tier > 3 {
			return game.ActionResult{}, errors.New("잘못된 단계입니다")
		}
		if len(g.decks[p.Tier-1]) == 0 {
			return game.ActionResult{}, errors.New("그 단계의 더미가 비었습니다")
		}
		card = g.decks[p.Tier-1][0]
		g.decks[p.Tier-1] = g.decks[p.Tier-1][1:]
		label = fmt.Sprintf("%d단계 더미에서 비공개로", p.Tier)
	} else {
		t, s := g.findBoardCard(p.CardID)
		if t < 0 {
			return game.ActionResult{}, errors.New("그 카드를 찾을 수 없습니다")
		}
		card = g.board[t][s]
		g.drawInto(t, s)
		label = fmt.Sprintf("%d단계 카드를", card.Tier)
	}
	cur.Reserved = append(cur.Reserved, card)
	gotGold := false
	if g.bank[Gold] > 0 {
		g.bank[Gold]--
		cur.Tokens[Gold]++
		gotGold = true
	}
	text := fmt.Sprintf("%s님이 %s 예약했습니다", cur.Name, label)
	if gotGold {
		text += " (+황금 1)"
	}
	ev := game.Event{Kind: "reserve", PlayerID: cur.ID, Text: text}
	return g.afterTake(ev), nil
}

// payFor computes the token payment for a card after the player's bonuses,
// returning the per-color spend and gold spend, or false if unaffordable.
func (p *PlayerState) payFor(card *Card) (spend [5]int, gold int, ok bool) {
	for c := 0; c < nColors; c++ {
		need := card.Cost[c] - p.Bonuses[c]
		if need <= 0 {
			continue
		}
		if p.Tokens[c] >= need {
			spend[c] = need
		} else {
			spend[c] = p.Tokens[c]
			gold += need - p.Tokens[c]
		}
	}
	if gold > p.Tokens[Gold] {
		return spend, gold, false
	}
	return spend, gold, true
}

func (g *Game) applyBuy(payload json.RawMessage) (game.ActionResult, error) {
	var p struct {
		CardID int `json:"cardId"`
	}
	if err := json.Unmarshal(payload, &p); err != nil {
		return game.ActionResult{}, errors.New("잘못된 구매 요청입니다")
	}
	cur := g.cur()

	// Find the card on the board or in the player's reserve.
	var card *Card
	fromReserve := -1
	boardT, boardS := -1, -1
	for i, c := range cur.Reserved {
		if c.ID == p.CardID {
			card, fromReserve = c, i
			break
		}
	}
	if card == nil {
		t, s := g.findBoardCard(p.CardID)
		if t < 0 {
			return game.ActionResult{}, errors.New("그 카드를 찾을 수 없습니다")
		}
		card, boardT, boardS = g.board[t][s], t, s
	}

	spend, gold, ok := cur.payFor(card)
	if !ok {
		return game.ActionResult{}, errors.New("토큰이 부족해 이 카드를 살 수 없습니다")
	}
	for c := 0; c < nColors; c++ {
		cur.Tokens[c] -= spend[c]
		g.bank[c] += spend[c]
	}
	cur.Tokens[Gold] -= gold
	g.bank[Gold] += gold

	cur.Bonuses[card.Bonus]++
	cur.Points += card.Points
	cur.Cards++
	if fromReserve >= 0 {
		cur.Reserved = append(cur.Reserved[:fromReserve], cur.Reserved[fromReserve+1:]...)
	} else {
		g.drawInto(boardT, boardS)
	}

	events := []game.Event{{Kind: "buy", PlayerID: cur.ID, Text: fmt.Sprintf("%s님이 %s 보너스 카드를 구매했습니다 (%d점)", cur.Name, colorLabel[card.Bonus], card.Points)}}
	return g.resolveNobles(events)
}

// resolveNobles grants a noble (or opens the choice phase), then ends the turn.
func (g *Game) resolveNobles(events []game.Event) (game.ActionResult, error) {
	cur := g.cur()
	var qualifying []int
	for _, nb := range g.nobles {
		if g.qualifiesNoble(cur, nb) {
			qualifying = append(qualifying, nb.ID)
		}
	}
	if len(qualifying) == 0 {
		return g.endTurn(events), nil
	}
	if len(qualifying) == 1 {
		events = append(events, g.grantNoble(cur, qualifying[0]))
		return g.endTurn(events), nil
	}
	g.pendingNoble = qualifying
	g.phase = PhaseNoble
	return game.ActionResult{Events: events}, nil
}

// hasLegalMove reports whether the player can take, reserve or buy anything.
// Only when it cannot may the player pass (rare: empty bank, full reserve).
func (g *Game) hasLegalMove(p *PlayerState) bool {
	for c := 0; c < nColors; c++ {
		if g.bank[c] > 0 {
			return true
		}
	}
	if len(p.Reserved) < MaxReserved {
		for t := 0; t < 3; t++ {
			if len(g.decks[t]) > 0 {
				return true
			}
			for _, c := range g.board[t] {
				if c != nil {
					return true
				}
			}
		}
	}
	for _, c := range g.visibleAndReserved(p) {
		if _, _, ok := p.payFor(c); ok {
			return true
		}
	}
	return false
}

func (g *Game) qualifiesNoble(p *PlayerState, nb *Noble) bool {
	for c := 0; c < nColors; c++ {
		if p.Bonuses[c] < nb.Requires[c] {
			return false
		}
	}
	return true
}

func (g *Game) grantNoble(p *PlayerState, nobleID int) game.Event {
	for i, nb := range g.nobles {
		if nb.ID == nobleID {
			g.nobles = append(g.nobles[:i], g.nobles[i+1:]...)
			p.Points += nb.Points
			p.Nobles++
			return game.Event{Kind: "noble", PlayerID: p.ID, Text: fmt.Sprintf("👑 귀족이 %s님을 방문했습니다 (+%d점)", p.Name, nb.Points), Highlight: true}
		}
	}
	return game.Event{}
}

func (g *Game) applyChooseNoble(payload json.RawMessage) (game.ActionResult, error) {
	var p struct {
		NobleID int `json:"nobleId"`
	}
	if err := json.Unmarshal(payload, &p); err != nil {
		return game.ActionResult{}, errors.New("잘못된 귀족 선택입니다")
	}
	allowed := false
	for _, id := range g.pendingNoble {
		if id == p.NobleID {
			allowed = true
		}
	}
	if !allowed {
		return game.ActionResult{}, errors.New("선택할 수 없는 귀족입니다")
	}
	ev := g.grantNoble(g.cur(), p.NobleID)
	g.pendingNoble = nil
	return g.endTurn([]game.Event{ev}), nil
}

func (g *Game) applyDiscard(payload json.RawMessage) (game.ActionResult, error) {
	var p struct {
		Gems map[string]int `json:"gems"`
	}
	if err := json.Unmarshal(payload, &p); err != nil {
		return game.ActionResult{}, errors.New("잘못된 반납 요청입니다")
	}
	cur := g.cur()
	need := cur.tokenTotal() - TokenLimit
	total := 0
	var drop [6]int
	for k, v := range p.Gems {
		if v < 0 {
			return game.ActionResult{}, errors.New("잘못된 수량입니다")
		}
		ci, ok := colorIndex(k)
		if !ok {
			if k == "gold" {
				ci = Gold
			} else {
				return game.ActionResult{}, errors.New("알 수 없는 보석 색입니다")
			}
		}
		if v > cur.Tokens[ci] {
			return game.ActionResult{}, errors.New("가진 것보다 많이 버릴 수 없습니다")
		}
		drop[ci] = v
		total += v
	}
	if total != need {
		return game.ActionResult{}, fmt.Errorf("정확히 %d개를 버려야 합니다", need)
	}
	for c := 0; c < 6; c++ {
		cur.Tokens[c] -= drop[c]
		g.bank[c] += drop[c]
	}
	ev := game.Event{Kind: "discard", PlayerID: cur.ID, Text: fmt.Sprintf("%s님이 토큰 %d개를 반납했습니다", cur.Name, need)}
	return g.endTurn([]game.Event{ev}), nil
}

// endTurn checks the end condition and advances to the next player.
func (g *Game) endTurn(events []game.Event) game.ActionResult {
	if g.cur().Points >= WinPoints {
		g.endTriggered = true
	}
	if g.pointsBy != nil {
		g.pointsBy[g.turnIdx] = append(g.pointsBy[g.turnIdx], g.cur().Points)
	}
	g.pendingNoble = nil
	g.turnIdx = (g.turnIdx + 1) % len(g.players)
	if g.turnIdx == g.startSeat {
		g.round++
		if g.endTriggered {
			g.finished = true
			g.phase = PhaseDone
			st := g.Standings()
			win := st[0]
			text := fmt.Sprintf("🏆 게임 종료! %s님 승리 (%d점)", win.Name, win.Score)
			if len(st) > 1 && st[1].Rank == 1 {
				text = fmt.Sprintf("게임 종료! %d점 동점", win.Score)
			}
			events = append(events, game.Event{Kind: "finish", Text: text, Highlight: true})
			return game.ActionResult{Events: events, Finished: true}
		}
	}
	g.phase = PhaseAction
	return game.ActionResult{Events: events}
}

func joinColors(idxs []int) string {
	s := ""
	for i, c := range idxs {
		if i > 0 {
			s += "·"
		}
		s += colorLabel[c]
	}
	return s
}
