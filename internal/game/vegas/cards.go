package vegas

import (
	"errors"
	"fmt"
	"slices"

	"webboardgames/internal/game"
)

// The action cards. All ten are different; they are dealt anew every round and
// played on one's own turn (CardSwap: at the payout). The rulebook leaves the
// text of CardSkip and CardTurn to the cards, so those two follow players'
// descriptions of them.
const (
	CardTie    = "tie"    // first turn only: win one tie at the payout
	CardReroll = "reroll" // this round, roll all dice again once a turn
	CardTwo    = "two"    // until my next turn the others place on two casinos
	CardBack   = "back"   // take back dice just placed
	CardDouble = "double" // place exactly two equal dice on any casino
	CardEarly  = "early"  // the casino just used pays out when my next turn comes
	CardPick   = "pick"   // draw three notes, add the middle one to a casino
	CardSwap   = "swap"   // swap a note just won for the top of the deck
	CardSkip   = "skip"   // no roll this turn; may take back one placed die
	CardTurn   = "turn"   // add the dice of another number to the casino just used
)

var cardIDs = []string{CardTie, CardReroll, CardTwo, CardBack, CardDouble, CardEarly, CardPick, CardSwap, CardSkip, CardTurn}

var cardNames = map[string]string{
	CardTie: "동점 승리", CardReroll: "다시 굴리기", CardTwo: "두 곳에 놓기", CardBack: "되가져오기", CardDouble: "더블 이동",
	CardEarly: "조기 정산", CardPick: "지폐 추가", CardSwap: "지폐 교환", CardSkip: "건너뛰기", CardTurn: "주사위 돌리기",
}

// afterCards are worth stopping for once the dice are placed.
var afterCards = map[string]bool{CardBack: true, CardEarly: true, CardTurn: true}

// takeable is how many of the dice just placed are still there to take back.
func (g *Game) takeable() (reg int, big bool) {
	if g.just == nil {
		return 0, false
	}
	p := g.at[min(g.just.To, Faces-1)][g.turn]
	if g.just.To == Slot {
		p = g.slot[g.just.Face-1].Own
	}
	n := int(p.Count)
	if p.Big {
		n--
	}
	return min(g.just.Reg, n), g.just.Big && p.Big
}

// canPlay reports whether the seat could play the card now, if it held it.
func (g *Game) canPlay(s int, card string) bool {
	if card == CardSwap {
		return g.phase == PhasePayout && !g.players[s].Ready && len(g.players[s].Won) > 0
	}
	if !g.playing() || s != g.turn || g.phase == PhaseKick || g.phase == PhaseNote {
		return false
	}
	fresh := g.just == nil // nothing placed yet this turn
	switch card {
	case CardTie:
		return fresh && g.players[s].Turns == 0
	case CardReroll:
		return fresh
	case CardTwo:
		for i, h := range g.hand[:g.n] {
			if i != s && h.dice() > 0 {
				return true
			}
		}
	case CardBack:
		reg, big := g.takeable()
		return g.phase == PhaseAfter && (reg > 0 || big)
	case CardDouble:
		return fresh && g.phase == PhasePlace && len(g.doubles()) > 0
	case CardEarly:
		return g.phase == PhaseAfter && len(g.notes[g.just.To]) > 0
	case CardPick:
		return true
	case CardSkip:
		return g.phase == PhaseRoll
	case CardTurn:
		return !fresh && g.rolled.total() > 0
	}
	return false
}

// doubles lists the faces rolled exactly twice.
func (g *Game) doubles() (faces []int) {
	for f := 1; f <= Faces; f++ {
		if g.rolled.count(f) == 2 {
			faces = append(faces, f)
		}
	}
	return faces
}

// mine lists the seat's own dice on casino c.
func (g *Game) mine(s, c int) []target {
	return slices.DeleteFunc(g.targets(c, nil), func(x target) bool { return x.Seat != s })
}

func (g *Game) playCard(s int, p request) ([]game.Event, error) {
	me := g.players[s]
	at := slices.Index(me.Cards, p.Card)
	if at < 0 {
		return nil, errors.New("없는 카드입니다")
	}
	if !g.canPlay(s, p.Card) {
		return nil, errors.New("지금은 쓸 수 없는 카드입니다")
	}
	// Check the choices first: a refused card stays in hand.
	c := p.Casino - 1
	switch p.Card {
	case CardBack:
		reg, big := g.takeable()
		if p.N < 0 || p.N > reg || p.Big && !big || p.N == 0 && !p.Big {
			return nil, errors.New("되가져올 주사위를 고르세요")
		}
	case CardDouble:
		if !slices.Contains(g.doubles(), p.Face) || !g.open(c) || c == Slot && !g.slotTakes(p.Face) {
			return nil, errors.New("똑같은 주사위 2개와 놓을 카지노를 고르세요")
		}
	case CardSkip:
		if p.Casino != 0 && (!g.open(c) || !slices.Contains(g.mine(s, c), target{s, p.Big, p.Face})) {
			return nil, errors.New("되가져올 주사위를 고르세요")
		}
	case CardTurn:
		if p.Face < 1 || p.Face > Faces || g.rolled.count(p.Face) == 0 {
			return nil, errors.New("돌려서 더 놓을 숫자를 고르세요")
		}
	case CardSwap:
		if !slices.Contains(me.Won, p.Note) {
			return nil, errors.New("이번 라운드에 번 지폐를 고르세요")
		}
	}

	me.Cards = slices.Delete(slices.Clone(me.Cards), at, at+1)
	g.seq++
	text := fmt.Sprintf("🃏 %s님이 '%s' 카드를 썼습니다", me.Name, cardNames[p.Card])
	g.logf("%s.", text)
	ev := []game.Event{{Kind: "picked", PlayerID: me.ID, Text: text, Highlight: true}}
	switch p.Card {
	case CardTie:
		me.Tie = true
	case CardReroll:
		me.Reroll = true
	case CardTwo:
		g.twoBy = s
		for i, o := range g.players {
			o.Two = i != s
		}
	case CardBack:
		for i := 0; i < p.N; i++ {
			g.remove(g.just.To, target{Seat: s, Face: g.just.Face})
		}
		if p.Big {
			g.remove(g.just.To, target{Seat: s, Big: true, Face: g.just.Face})
		}
		g.just.Reg -= p.N
		g.just.Big = g.just.Big && !p.Big
		return append(ev, g.placedAll()...), nil
	case CardDouble:
		as := p.Face
		if c != Slot {
			as = c + 1
		}
		return append(ev, g.place(p.Face, c, as)...), nil
	case CardEarly:
		g.earlySeat, g.earlyAt = s, g.just.To
		g.logf("⏰ %s은(는) %s님의 다음 차례에 정산합니다.", casinoName(g.just.To), me.Name)
		return append(ev, g.placedAll()...), nil
	case CardPick:
		g.drawMiddle()
	case CardSwap:
		g.swap(s, p.Note)
	case CardSkip:
		if p.Casino != 0 {
			g.remove(c, target{s, p.Big, p.Face})
		}
		return append(ev, g.endTurn()...), nil
	case CardTurn:
		g.second = true // these dice are the second placement, if one was due
		return append(ev, g.place(p.Face, g.just.To, g.just.Face)...), nil
	}
	return ev, nil
}

// drawMiddle draws three notes, keeps the middle one to place and puts the
// others under the deck. All rainbows on the table turn into notes first.
func (g *Game) drawMiddle() {
	for c := range g.notes {
		g.revealRainbows(c)
	}
	three := []int{g.drawNote(), g.drawNote(), g.drawNote()}
	slices.Sort(three)
	g.drawn = three[1]
	g.deck = append(g.deck, three[0], three[2])
	g.back, g.phase = g.phase, PhaseNote
}

func (g *Game) placeNote(c int) game.Event {
	p := g.players[g.turn]
	g.notes[c] = append(slices.Clone(g.notes[c]), g.drawn)
	sortNotes(g.notes[c])
	g.phase = g.back
	g.seq++
	text := fmt.Sprintf("💵 %s님이 %s에 %s 지폐를 더했습니다", p.Name, casinoName(c), moneyLabel(g.drawn))
	g.logf("%s.", text)
	return game.Event{Kind: "picked", PlayerID: p.ID, Text: text}
}

// swap trades a note won this round for an unseen one.
func (g *Game) swap(s, old int) {
	p := g.players[s]
	v := g.drawNote()
	g.deck = append(g.deck, old)
	p.Won = slices.Clone(p.Won)
	p.Won[slices.Index(p.Won, old)] = v
	p.Notes = slices.Clone(p.Notes)
	p.Notes[slices.Index(p.Notes, old)] = v
	p.Blind += v - unseenNote
	g.rounds[len(g.rounds)-1].won[s] += v - old
}

// scoreEarly pays out the marked casino. Its dice stay, so notes left over are
// paid again at the end of the round.
func (g *Game) scoreEarly() game.Event {
	c := g.earlyAt
	g.earlySeat = -1
	g.revealRainbows(c)
	got := ""
	for _, l := range g.score(c, -1) {
		if l.Note > 0 && l.Seat != Neutral {
			got += fmt.Sprintf(" %s님 %s", g.players[l.Seat].Name, moneyLabel(l.Note))
		}
	}
	if got == "" {
		got = " 받은 사람 없음"
	}
	text := fmt.Sprintf("⏰ %s 조기 정산:%s", casinoName(c), got)
	g.logf("%s.", text)
	g.seq++
	return game.Event{Kind: "score", Text: text, Highlight: true}
}
