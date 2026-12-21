package island

// What the table can know about each hand without seeing it. Production,
// building, bank and player trades, discards and monopoly all happen in the
// open, so their exact cards are tracked; only a robber's steal moves a card
// nobody else sees. Known[r] is a guaranteed minimum of resource r and
// Unknown the rest of the hand. Each action costs a few integer updates.

type handInfo struct {
	Known   [NumRes]int
	Unknown int
}

// hiddenMove is a card that changed hands face down (a robber's steal).
type hiddenMove struct{ from, to, res int }

func (h *handInfo) total() int {
	t := h.Unknown
	for _, n := range h.Known {
		t += n
	}
	return t
}

// applyOpen records cards gained or lost in plain view.
func (h *handInfo) applyOpen(delta [NumRes]int) {
	for r, d := range delta {
		switch {
		case d > 0:
			h.Known[r] += d
		case d < 0:
			lose := -d
			take := min(lose, h.Known[r])
			h.Known[r] -= take
			h.Unknown -= lose - take
		}
	}
}

// loseHidden: one card of unseen type left the hand. Any resource we were
// sure of may be the one that went, so each sure count drops by one.
func (h *handInfo) loseHidden() {
	total := h.total() - 1
	sum := 0
	for r := range h.Known {
		if h.Known[r] > 0 {
			h.Known[r]--
		}
		sum += h.Known[r]
	}
	h.Unknown = total - sum
}

// clamp keeps the record consistent with the real hand size.
func (h *handInfo) clamp(actual [NumRes]int) {
	total := 0
	for r, n := range actual {
		total += n
		if h.Known[r] > n {
			h.Known[r] = n
		}
		if h.Known[r] < 0 {
			h.Known[r] = 0
		}
	}
	sum := 0
	for _, n := range h.Known {
		sum += n
	}
	h.Unknown = total - sum
	if h.Unknown == 0 {
		h.Known = actual
	}
}

// trackHands updates the public record after an action, given every hand
// from before it. Face-down steals were noted in g.hidden.
func (g *Game) trackHands(before [][NumRes]int) {
	deltas := make([][NumRes]int, len(g.players))
	for i, p := range g.players {
		for r := 0; r < NumRes; r++ {
			deltas[i][r] = p.Res[r] - before[i][r]
		}
	}
	for _, m := range g.hidden {
		deltas[m.from][m.res]++
		deltas[m.to][m.res]--
	}
	for i := range g.players {
		g.track[i].applyOpen(deltas[i])
	}
	for _, m := range g.hidden {
		g.track[m.from].loseHidden()
		g.track[m.to].Unknown++
	}
	g.hidden = nil
	for i, p := range g.players {
		g.track[i].clamp(p.Res)
	}
}
