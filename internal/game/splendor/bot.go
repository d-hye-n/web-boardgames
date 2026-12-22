package splendor

import (
	"encoding/json"
	"sort"

	"webboardgames/internal/game"
)

// Tip is the live suggestion shown to the acting player when tips are on.
type Tip struct {
	Title         string   `json:"title"`
	Detail        string   `json:"detail"`
	SuggestBuy    int      `json:"suggestBuy,omitempty"`
	SuggestColors []string `json:"suggestColors,omitempty"`
	SuggestNoble  int      `json:"suggestNoble,omitempty"`
}

func mk(typ string, v any) (game.Action, bool) {
	raw, _ := json.Marshal(v)
	return game.Action{Type: typ, Payload: raw}, true
}

// cardDeficit returns how many tokens of each color the player still lacks to
// buy the card (after bonuses and tokens, before gold), and the total.
func cardDeficit(p *PlayerState, c *Card) ([5]int, int) {
	var def [5]int
	total := 0
	for col := 0; col < nColors; col++ {
		d := c.Cost[col] - p.Bonuses[col] - p.Tokens[col]
		if d > 0 {
			def[col] = d
			total += d
		}
	}
	return def, total
}

// nobleHelp counts how many available nobles the card's bonus moves closer to.
func (g *Game) nobleHelp(p *PlayerState, c *Card) int {
	n := 0
	for _, nb := range g.nobles {
		if nb.Requires[c.Bonus] > p.Bonuses[c.Bonus] {
			n++
		}
	}
	return n
}

// bestAffordable returns the best card the player can buy now, or nil.
func (g *Game) bestAffordable(p *PlayerState) *Card {
	var best *Card
	bestKey := [4]int{-1, -1, -1, 0}
	for _, c := range g.visibleAndReserved(p) {
		if _, _, ok := p.payFor(c); !ok {
			continue
		}
		costSum := 0
		for col := 0; col < nColors; col++ {
			costSum += c.Cost[col]
		}
		key := [4]int{c.Points, g.nobleHelp(p, c), c.Tier, -costSum}
		if best == nil || keyGreater(key, bestKey) {
			best, bestKey = c, key
		}
	}
	return best
}

func keyGreater(a, b [4]int) bool {
	for i := 0; i < len(a); i++ {
		if a[i] != b[i] {
			return a[i] > b[i]
		}
	}
	return false
}

// turnsToAfford estimates how many turns the player needs to gather the tokens
// for the card, or -1 when it is out of reach for now: it needs more than the
// 10-token hand limit, or the bank plus obtainable gold cannot cover it.
func (g *Game) turnsToAfford(p *PlayerState, c *Card) int {
	def, total := cardDeficit(p, c)
	if total == 0 {
		return 0
	}
	need := 0
	for col := 0; col < nColors; col++ {
		need += max0(c.Cost[col] - p.Bonuses[col])
	}
	if need > TokenLimit {
		return -1
	}
	gather, colTurns, goldNeed := 0, 0, 0
	for col := 0; col < nColors; col++ {
		fromBank := def[col]
		if fromBank > g.bank[col] {
			goldNeed += fromBank - g.bank[col]
			fromBank = g.bank[col]
		}
		gather += fromBank
		// Two of a color per turn only while that pile still has 4+; then one.
		t, got, pile := 0, 0, g.bank[col]
		for got < fromBank {
			if pile >= 4 && fromBank-got >= 2 {
				got, pile = got+2, pile-2
			} else {
				got, pile = got+1, pile-1
			}
			t++
		}
		if t > colTurns {
			colTurns = t
		}
	}
	extraGold := max0(goldNeed - p.Tokens[Gold])
	if extraGold > g.bank[Gold] || len(p.Reserved)+extraGold > MaxReserved {
		return -1
	}
	turns := (gather + 2) / 3
	if colTurns > turns {
		turns = colTurns
	}
	return turns + extraGold // each missing gold costs a reserve turn
}

// bestTarget returns the reachable card with the best value for the turns it
// takes to gather. Bonuses (permanent discounts) are worth more early in the
// game. While the engine is small, turns count squared so far-off cards rarely
// beat a quick buy; from 5 cards on they count linearly, so saving a few turns
// for 3–5 points beats picking up free 0-point cards.
func (g *Game) bestTarget(p *PlayerState) *Card {
	bonusWeight := 4
	if p.Cards >= 10 {
		bonusWeight = 1
	} else if p.Cards >= 5 {
		bonusWeight = 2
	}
	squared := p.Cards < 5
	var best *Card
	bestScore := -1
	for _, c := range g.visibleAndReserved(p) {
		turns := g.turnsToAfford(p, c)
		if turns < 0 {
			continue
		}
		value := c.Points*3 + bonusWeight + g.nobleHelp(p, c)*2
		div := turns + 1
		if squared {
			div *= turns + 1
		}
		score := value * 100 / div
		if score > bestScore {
			best, bestScore = c, score
		}
	}
	return best
}

// plan picks this turn's aim. target is the best card for the turns it takes
// (an affordable card counts as 0 turns); buyNow is set when buying right away
// beats collecting toward it. Buying merely because something is affordable
// would keep grabbing free 0-point cards late in the game instead of saving
// up for points.
func (g *Game) plan(p *PlayerState) (buyNow, target *Card) {
	target = g.bestTarget(p)
	if target != nil {
		if _, _, ok := p.payFor(target); ok {
			return target, target
		}
	}
	afford := g.bestAffordable(p)
	if afford == nil {
		return nil, target
	}
	// Nothing worth collecting, or another 3 tokens would overflow the hand.
	if target == nil || p.tokenTotal()+3 > TokenLimit {
		return afford, target
	}
	return nil, target
}

// BotAction implements game.Game.
func (g *Game) BotAction(playerID string) (game.Action, bool) {
	if g.finished || playerID != g.CurrentTurnPlayerID() {
		return game.Action{}, false
	}
	p := g.cur()
	switch g.phase {
	case PhaseDiscard:
		return mk("discard", map[string]any{"gems": g.discardPlan(p)})
	case PhaseNoble:
		if len(g.pendingNoble) > 0 {
			return mk("choose_noble", map[string]any{"nobleId": g.pendingNoble[0]})
		}
		return game.Action{}, false
	}

	if g.hardBots[playerID] {
		return g.hardAction()
	}
	return g.easyAction()
}

// easyAction is the action-phase move of the easy bot: head for one target card.
func (g *Game) easyAction() (game.Action, bool) {
	p := g.cur()
	if !g.hasLegalMove(p) {
		return game.Action{Type: "pass"}, true
	}
	buyNow, target := g.plan(p)
	if buyNow != nil {
		return mk("buy", map[string]any{"cardId": buyNow.ID})
	}

	var colors []string
	if target != nil {
		def, _ := cardDeficit(p, target)
		type cd struct {
			col, d int
		}
		var needs []cd
		for col := 0; col < nColors; col++ {
			if def[col] > 0 && g.bank[col] > 0 {
				needs = append(needs, cd{col, def[col]})
			}
		}
		sort.SliceStable(needs, func(i, j int) bool { return needs[i].d > needs[j].d })

		// Take two of one color if a single color dominates and the pile allows.
		if len(needs) >= 1 && needs[0].d >= 2 && g.bank[needs[0].col] >= 4 &&
			(len(needs) == 1 || needs[0].d-needs[1].d >= 2) {
			return mk("take_two", map[string]any{"color": colorKeys[needs[0].col]})
		}
		for _, nd := range needs {
			colors = append(colors, colorKeys[nd.col])
		}
	}

	want := 0
	for c := 0; c < nColors; c++ {
		if g.bank[c] > 0 {
			want++
		}
	}
	if want > 3 {
		want = 3
	}

	// Fill up to `want` distinct available colors (useful first).
	have := map[string]bool{}
	var pick []string
	for _, k := range colors {
		if len(pick) >= want {
			break
		}
		if !have[k] {
			pick = append(pick, k)
			have[k] = true
		}
	}
	for c := 0; c < nColors && len(pick) < want; c++ {
		if g.bank[c] > 0 && !have[colorKeys[c]] {
			pick = append(pick, colorKeys[c])
			have[colorKeys[c]] = true
		}
	}

	if len(pick) == 0 {
		// Nothing to take: buy what we can, else reserve a strong card for gold.
		if c := g.bestAffordable(p); c != nil {
			return mk("buy", map[string]any{"cardId": c.ID})
		}
		if len(p.Reserved) < MaxReserved {
			if c := g.strongestVisible(); c != nil {
				return mk("reserve", map[string]any{"cardId": c.ID})
			}
			for t := 2; t >= 0; t-- {
				if len(g.decks[t]) > 0 {
					return mk("reserve", map[string]any{"tier": t + 1, "blind": true})
				}
			}
		}
		return game.Action{}, false
	}
	return mk("take_gems", map[string]any{"colors": pick})
}

func (g *Game) strongestVisible() *Card {
	var best *Card
	for t := 2; t >= 0; t-- {
		for _, c := range g.board[t] {
			if c != nil && (best == nil || c.Points > best.Points) {
				best = c
			}
		}
	}
	return best
}

// discardPlan drops the required number of tokens, keeping gold and the colors
// the bot most needs for its current target.
func (g *Game) discardPlan(p *PlayerState) map[string]int {
	need := p.tokenTotal() - TokenLimit
	keep := [6]int{}
	if t := g.bestTarget(p); t != nil {
		for c := 0; c < nColors; c++ {
			keep[c] = t.Cost[c] - p.Bonuses[c]
		}
	}
	// Priority to drop: lowest "keep value" first, never gold until last.
	order := []int{}
	for c := 0; c < nColors; c++ {
		order = append(order, c)
	}
	sort.SliceStable(order, func(i, j int) bool {
		exi := p.Tokens[order[i]] - max0(keep[order[i]])
		exj := p.Tokens[order[j]] - max0(keep[order[j]])
		return exi > exj
	})
	order = append(order, Gold)

	drop := map[string]int{}
	for _, c := range order {
		if need <= 0 {
			break
		}
		avail := p.Tokens[c]
		if c != Gold {
			avail = p.Tokens[c] - max0(keep[c])
			if avail < 0 {
				avail = 0
			}
		}
		take := avail
		if take > need {
			take = need
		}
		if take > 0 {
			drop[colorKeys[c]] = take
			need -= take
		}
	}
	// If still short (target wanted to keep too much), drop anything left.
	for c := 0; c < 6 && need > 0; c++ {
		already := drop[colorKeys[c]]
		extra := p.Tokens[c] - already
		if extra > need {
			extra = need
		}
		if extra > 0 {
			drop[colorKeys[c]] = already + extra
			need -= extra
		}
	}
	return drop
}

func max0(v int) int {
	if v < 0 {
		return 0
	}
	return v
}

// TimeoutAction plays the bot move for a human whose timer ran out.
func (g *Game) TimeoutAction(playerID string) (game.Action, bool) {
	return g.BotAction(playerID)
}

// tipFor mirrors the bot's reasoning as advice for the acting player.
func (g *Game) tipFor(viewerID string) *Tip {
	if viewerID != g.CurrentTurnPlayerID() {
		return nil
	}
	p := g.cur()
	switch g.phase {
	case PhaseDiscard:
		return &Tip{Title: "토큰을 10개로 맞추세요", Detail: "목표 카드에 필요 없는 색부터 반납하는 게 좋아요."}
	case PhaseNoble:
		return &Tip{Title: "귀족을 선택하세요", Detail: "모두 3점이니 다음 귀족 조건에 가까운 쪽을 고르면 유리해요.", SuggestNoble: firstOr(g.pendingNoble)}
	}
	buyNow, target := g.plan(p)
	if buyNow != nil {
		detail := "지금 살 수 있는 카드 중 가장 가치가 높아요."
		if buyNow.Points > 0 {
			detail = "명성 점수를 바로 얻을 수 있는 카드예요."
		}
		return &Tip{Title: "이 카드를 구매하세요", Detail: detail, SuggestBuy: buyNow.ID}
	}
	if target != nil {
		def, _ := cardDeficit(p, target)
		var colors []string
		for col := 0; col < nColors; col++ {
			if def[col] > 0 && g.bank[col] > 0 {
				colors = append(colors, colorKeys[col])
			}
		}
		if len(colors) > 3 {
			colors = colors[:3]
		}
		if len(colors) > 0 {
			detail := "표시된 목표 카드를 향해 부족한 보석부터 가져오세요."
			if g.bestAffordable(p) != nil {
				detail = "지금 살 수 있는 카드는 점수·보너스 가치가 낮아요. 표시된 카드를 위해 토큰을 모으는 게 더 이득이에요."
			}
			return &Tip{
				Title:         "이 색 토큰을 모으세요",
				Detail:        detail,
				SuggestColors: colors,
				SuggestBuy:    target.ID,
			}
		}
	}
	return &Tip{Title: "토큰을 모으거나 카드를 예약하세요", Detail: "당장 살 카드가 없다면 강한 카드를 예약해 황금을 확보하는 것도 방법이에요."}
}

func firstOr(xs []int) int {
	if len(xs) > 0 {
		return xs[0]
	}
	return 0
}
