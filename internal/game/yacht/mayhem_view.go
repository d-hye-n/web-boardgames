package yacht

// AugmentView is a card as the screens show it.
type AugmentView struct {
	Swapped bool   `json:"swapped,omitempty"` // came out of a 전환 card
	ID      string `json:"id"`
	Name    string `json:"name"`
	Desc    string `json:"desc"`
	Tier    int    `json:"tier"`
	Uses    int    `json:"uses,omitempty"`  // left, for cards one presses
	Spent   bool   `json:"spent,omitempty"` // does nothing any more
	Ready   bool   `json:"ready,omitempty"` // the viewer can press it now
	On      bool   `json:"on,omitempty"`    // switched on
	Box     string `json:"box,omitempty"`   // the box of 황금 칸
}

// OfferView is what the viewer may choose from.
type OfferView struct {
	Tier     int           `json:"tier"`
	Cards    []AugmentView `json:"cards"`
	Rerolled []bool        `json:"rerolled"`
}

// MayhemSeat is the public part of a player's cards.
type MayhemSeat struct {
	Augments    []AugmentView `json:"augments"`
	Choosing    bool          `json:"choosing"`
	UpperTarget int           `json:"upperTarget"`
}

// MayhemView is 아수라장 for one viewer.
type MayhemView struct {
	Seats     []MayhemSeat          `json:"seats"`
	Offer     *OfferView            `json:"offer,omitempty"`
	ChooseBox []Category            `json:"chooseBox,omitempty"` // for 황금 칸
	Waiting   bool                  `json:"waiting"`             // the player whose turn it is has to choose first
	PickBy    int64                 `json:"pickBy,omitempty"`    // Unix ms, then it is chosen at random
	RollsMax  int                   `json:"rollsMax"`
	Extra     bool                  `json:"extra,omitempty"` // the turn of 연장전
	ExtraBest Category              `json:"extraBest,omitempty"`
	KeepDie   int                   `json:"keepDie"`         // marked for 킵, -1: none
	Kept      int                   `json:"kept,omitempty"`  // the die already waiting for the first roll
	Heavy     bool                  `json:"heavy,omitempty"` // the last two dice are loaded
	Boxes     map[Category]boxValue `json:"boxes,omitempty"` // what each box would get, and why
	News      *pickNews             `json:"news,omitempty"`
}

func cardView(a *Augment) AugmentView {
	return AugmentView{ID: a.ID, Name: a.Name, Desc: a.Desc, Tier: a.Tier}
}

func (m *mayhem) view(g *Game, viewerID string) *MayhemView {
	v := &MayhemView{RollsMax: m.rollsMax, Extra: m.extra, KeepDie: m.keepIdx}
	for i, s := range m.seats {
		mine := g.players[i].ID == viewerID
		turn := i == g.turnIdx && !g.finished
		sv := MayhemSeat{Choosing: s.waiting(), UpperTarget: g.upperTarget(g.players[i]), Augments: []AugmentView{}}
		for k := range s.augs {
			o := &s.augs[k]
			c := cardView(o.def)
			c.Uses, c.Swapped = o.uses, o.swapped
			c.Spent = !o.active() || (o.def.Uses > 0 && o.uses == 0 && !(o.def.ID == augAllIn && turn && m.allIn))
			if o.def.ID == augGolden {
				c.Box = string(s.golden)
			}
			if turn && !s.waiting() {
				c.Ready = mine && m.ready(g, s, o)
				c.On = o.def.ID == augAllIn && m.allIn || o.def.ID == augDouble && m.double || o.def.ID == augKeep && m.keepIdx >= 0
			}
			if o.def.ID == augHeavy {
				c.On = !s.noHeavy
			}
			sv.Augments = append(sv.Augments, c)
		}
		v.Seats = append(v.Seats, sv)
		if turn {
			v.Waiting = s.waiting()
			v.Kept = s.keep
			v.Heavy = s.has(augHeavy) != nil && !s.noHeavy
			if v.Waiting && len(g.players) > 1 {
				v.PickBy = m.pickBy.UnixMilli()
			}
		}
		if !mine || g.finished {
			continue
		}
		if o := s.offer; o != nil {
			v.Offer = &OfferView{Tier: o.tier, Rerolled: o.rerolled}
			for _, a := range o.cards {
				v.Offer.Cards = append(v.Offer.Cards, cardView(a))
			}
		} else if s.choose {
			for _, c := range goldenBoxes {
				if g.players[i].Scores[c] == nil {
					v.ChooseBox = append(v.ChooseBox, c)
				}
			}
		}
	}
	if m.news.Seq > 0 {
		news := m.news
		v.News = &news
	}
	return v
}

// ready: pressing the card would do something now.
func (m *mayhem) ready(g *Game, s *seat, o *owned) bool {
	if !o.active() || (o.def.Uses > 0 && o.uses == 0) {
		return false
	}
	switch o.def.ID {
	case augFinger, augRewind:
		return g.hasRolled
	case augKeep:
		return g.hasRolled && !m.extra
	case augDouble:
		return !m.extra
	case augJoker:
		return g.hasRolled && !m.joked
	case augWrist:
		return g.hasRolled && g.rollsLeft == 0 && !m.altered
	case augHeavy, augAllIn:
		return !g.hasRolled
	}
	return false
}

// potentials is what the dice are worth in each open box, with the reasons in v.
func (m *mayhem) potentials(g *Game, v *MayhemView) map[Category]int {
	pot := map[Category]int{}
	v.Boxes = map[Category]boxValue{}
	if m.extra {
		v.ExtraBest = g.bestExtra(g.turnIdx)
		v.Boxes[v.ExtraBest] = g.boxValue(g.turnIdx, v.ExtraBest)
		return pot
	}
	for _, c := range AllCategories {
		if g.players[g.turnIdx].Scores[c.ID] == nil {
			b := g.boxValue(g.turnIdx, c.ID)
			pot[c.ID], v.Boxes[c.ID] = b.Points, b
		}
	}
	return pot
}
