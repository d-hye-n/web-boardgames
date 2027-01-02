package kamchatka

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	"webboardgames/internal/game"
)

// draw takes the next tile, or nil when the stack is empty.
func (g *Game) draw() *tile {
	if len(g.stack) == 0 {
		return nil
	}
	t := g.stack[0]
	g.stack = g.stack[1:]
	return t
}

func (g *Game) drawAnimal() int {
	total := 0
	for _, n := range g.bag {
		total += n
	}
	if total == 0 {
		return none
	}
	k := g.rng.Intn(total)
	for a, n := range g.bag {
		if k -= n; k < 0 {
			g.bag[a]--
			return a
		}
	}
	return none
}

// sendAway swaps the animals in some slots for new ones. They go back into
// the bag only afterwards.
func (g *Game) sendAway(slots []int) {
	var old []int8
	for _, i := range slots {
		old = append(old, g.market[i].animal)
		g.market[i].animal = int8(g.drawAnimal())
	}
	for _, a := range old {
		g.putBack(int(a))
	}
}

func (g *Game) putBack(animal int) {
	if animal != none {
		g.bag[animal]++
	}
}

// crowd replaces the animals as long as all four are the same.
func (g *Game) crowd(res *game.ActionResult) {
	for try := 0; try < 10; try++ {
		a := g.market[0].animal
		for _, m := range g.market[1:] {
			if m.animal != a {
				return
			}
		}
		if a == none {
			return
		}
		g.sendAway([]int{0, 1, 2, 3})
		text := fmt.Sprintf("네 마리가 모두 %s 전부 새로 바꿨습니다", particle(animalNames[a], "이어서", "여서"))
		g.note(res, none, "wipe", text)
	}
}

// triple is the animal shown exactly three times, with its slots.
func (g *Game) triple() []int {
	for a := 0; a < Animals; a++ {
		var slots []int
		for i, m := range g.market {
			if int(m.animal) == a {
				slots = append(slots, i)
			}
		}
		if len(slots) == 3 {
			return slots
		}
	}
	return nil
}

// note writes to the log and, during an action, tells the table.
func (g *Game) note(res *game.ActionResult, seat int, kind, text string) {
	g.log = append(g.log, LogLine{seat, text})
	if len(g.log) > 60 {
		g.log = g.log[len(g.log)-60:]
	}
	if res == nil {
		return
	}
	e := game.Event{Kind: kind, Text: text}
	if seat != none {
		e.PlayerID = g.players[seat].ID
		e.Text = g.players[seat].Name + ": " + text
	}
	res.Events = append(res.Events, e)
}

// Spot is a place on a landscape.
type Spot struct {
	Q int `json:"q"`
	R int `json:"r"`
}

// Claim is a landmark to build: which habitat, and which card on offer.
type Claim struct {
	Habitat int `json:"habitat"`
	Card    int `json:"card"`
}

// lay is a tile and an animal going into a landscape.
type lay struct {
	Q      int    `json:"q"`
	R      int    `json:"r"`
	Rot    int    `json:"rot"`
	Settle *Spot  `json:"settle"` // where the animal goes; nil = back into the bag
	Mark   *Claim `json:"mark"`
}

type takePayload struct {
	Tile   int `json:"tile"`   // market slot
	Animal int `json:"animal"` // market slot; another one costs a nature token
	lay
}

type supplyPayload struct {
	Index int `json:"index"`
	lay
}

func inMarket(i int) bool { return i >= 0 && i < Market }

func (s Spot) pos() (int, bool) {
	const reach = side/2 - 2
	if s.Q < -reach || s.Q > reach || s.R < -reach || s.R > reach {
		return 0, false
	}
	return position(s.Q, s.R), true
}

// ID implements game.Game.
func (g *Game) ID() string { return GameID }

func (g *Game) seat(id string) int {
	return slices.IndexFunc(g.players, func(p *player) bool { return p.ID == id })
}

// CurrentTurnPlayerID implements game.Game.
func (g *Game) CurrentTurnPlayerID() string {
	if g.phase == PhaseDone {
		return ""
	}
	return g.players[g.cur].ID
}

// IsFinished implements game.Game.
func (g *Game) IsFinished() bool { return g.phase == PhaseDone }

var (
	errTurn    = errors.New("지금은 내 차례가 아닙니다")
	errPayload = errors.New("잘못된 요청입니다")
	errNature  = errors.New("눈꽃이 없습니다")
	errSpot    = errors.New("타일은 이미 놓은 타일과 맞닿는 빈자리에만 놓을 수 있습니다")
	errSettle  = errors.New("그 동물이 살 수 있는 빈 타일에만 놓을 수 있습니다")
	errMark    = errors.New("그 명소는 지금 세울 수 없습니다")
)

// ApplyAction implements game.Game. An action either goes through as a whole
// or changes nothing.
func (g *Game) ApplyAction(playerID string, a game.Action) (game.ActionResult, error) {
	var res game.ActionResult
	s := g.seat(playerID)
	if s < 0 || g.phase == PhaseDone {
		return res, errTurn
	}
	g.hint = nil
	g.seq++
	// In the fast game the extra pairs are played between one's turns.
	switch a.Type {
	case "supply":
		var in supplyPayload
		if json.Unmarshal(a.Payload, &in) != nil {
			return res, errPayload
		}
		return res, g.playSupply(&res, s, in)
	case "supply_swap":
		var in struct{ A, B int }
		if json.Unmarshal(a.Payload, &in) != nil {
			return res, errPayload
		}
		return res, g.swapSupply(&res, s, in.A, in.B)
	}
	if s != g.cur {
		return res, errTurn
	}
	if (a.Type == "keystone") != (g.phase == PhaseKeystone) {
		return res, errPayload
	}
	var err error
	switch a.Type {
	case "keystone":
		var in struct {
			Tile, Q, R, Rot int
		}
		if json.Unmarshal(a.Payload, &in) != nil {
			return res, errPayload
		}
		err = g.takeKeystone(&res, in.Tile, Spot{in.Q, in.R}, in.Rot)
	case "wipe":
		err = g.wipe(&res)
	case "nature_wipe":
		var in struct{ Slots []int }
		if json.Unmarshal(a.Payload, &in) != nil {
			return res, errPayload
		}
		err = g.natureWipe(&res, in.Slots)
	case "take":
		var in takePayload
		if json.Unmarshal(a.Payload, &in) != nil {
			return res, errPayload
		}
		err = g.take(&res, in)
	default:
		err = errPayload
	}
	res.Finished = g.phase == PhaseDone
	return res, err
}

func (g *Game) takeKeystone(res *game.ActionResult, i int, at Spot, rot int) error {
	p := g.players[g.cur]
	if i < 0 || i >= len(g.keys) || rot < 0 || rot > 5 {
		return errPayload
	}
	pos, ok := at.pos()
	if !ok || !p.land.canPut(pos) {
		return errSpot
	}
	t := g.keys[i]
	p.last = move{p.land.put(t, rot, pos), none, none}
	g.keys = append(g.keys[:i:i], g.keys[i+1:]...)
	g.note(res, g.cur, "tile", animalNames[first(set(t.animals))]+" 보금자리 타일을 골랐습니다")
	if g.cur--; g.cur < 0 {
		g.phase, g.cur = PhasePlay, 0
	}
	return nil
}

func (g *Game) wipe(res *game.ActionResult) error {
	slots := g.triple()
	if slots == nil || g.wiped {
		return errors.New("같은 동물이 셋일 때 차례마다 한 번만 바꿀 수 있습니다")
	}
	name := animalNames[g.market[slots[0]].animal]
	g.wiped = true
	g.sendAway(slots)
	g.note(res, g.cur, "wipe", name+" 세 마리를 돌려보냈습니다")
	g.crowd(res)
	return nil
}

func (g *Game) natureWipe(res *game.ActionResult, slots []int) error {
	p := g.players[g.cur]
	if p.nature < 1 {
		return errNature
	}
	slices.Sort(slots)
	slots = slices.Compact(slots)
	if len(slots) == 0 || !inMarket(slots[0]) || !inMarket(slots[len(slots)-1]) {
		return errPayload
	}
	p.nature--
	g.sendAway(slots)
	g.note(res, g.cur, "wipe", fmt.Sprintf("눈꽃 1개로 동물 %d마리를 바꿨습니다", len(slots)))
	g.crowd(res)
	return nil
}

func (g *Game) take(res *game.ActionResult, in takePayload) error {
	p := g.players[g.cur]
	if !inMarket(in.Tile) || !inMarket(in.Animal) {
		return errPayload
	}
	cost := 0
	if in.Tile != in.Animal {
		cost = 1
	}
	if p.nature < cost {
		return errNature
	}
	got := pair{g.market[in.Tile].tile, g.market[in.Animal].animal}
	if err := g.place(res, g.cur, got, in.lay, cost); err != nil {
		return err
	}
	p.extra = len(p.supply) > 0 && g.left > len(g.players)
	g.endTurn(res, in.Tile, in.Animal)
	return nil
}

// place lays a pair in a player's landscape and charges cost nature tokens.
func (g *Game) place(res *game.ActionResult, s int, got pair, in lay, cost int) error {
	p := g.players[s]
	if in.Rot < 0 || in.Rot > 5 {
		return errPayload
	}
	pos, ok := Spot{in.Q, in.R}.pos()
	if !ok || !p.land.canPut(pos) {
		return errSpot
	}
	land := *p.land // checked on a copy
	cell := land.put(got.tile, in.Rot, pos)
	done := move{cell, none, none}
	marks, nature := p.marks, p.nature-cost
	parts := []string{tileName(got.tile) + " 타일"}
	if in.Mark != nil {
		h, card := in.Mark.Habitat, int8(in.Mark.Card)
		if !g.mayMark(&land, &marks, h, cell) || !slices.Contains(g.offer[h], card) {
			return errMark
		}
		land.mark[h] = int8(cell)
		land.block(cell)
		marks[h] = card
		done.Mark = h
		nature += giftNature(h, int(card))
		parts = append(parts, "명소 ‘"+markNames[h]+"’")
	}
	if in.Settle != nil && got.animal != none {
		at, ok := in.Settle.pos()
		if !ok || land.at[at] == 0 {
			return errSettle
		}
		to := int(land.at[at]) - 1
		if land.open[got.animal]>>to&1 == 0 {
			return errSettle
		}
		land.settle(int(got.animal), to)
		done.Animal = to
		parts = append(parts, animalNames[got.animal])
		if land.tile[to].key() {
			nature++
			parts = append(parts, "눈꽃 +1")
		}
	}
	before := p.land.ownScore(&g.cards, &p.marks, p.nature).Total
	*p.land = land
	p.marks, p.nature, p.last = marks, nature, done
	if done.Mark != none && g.opts.Scenario == 0 {
		h := in.Mark.Habitat
		i := slices.Index(g.offer[h], int8(in.Mark.Card))
		g.offer[h] = slices.Delete(slices.Clone(g.offer[h]), i, i+1)
	}
	if done.Animal == none {
		g.putBack(int(got.animal))
		if got.animal != none {
			parts = append(parts, animalNames[got.animal]+" 돌려보냄")
		}
	}
	gain := p.land.ownScore(&g.cards, &p.marks, p.nature).Total - before
	kind := "tile"
	if done.Mark != none {
		kind = "mark"
	}
	g.note(res, s, kind, fmt.Sprintf("%s (%+d점)", strings.Join(parts, " · "), gain))
	return nil
}

func tileName(t *tile) string {
	var names []string
	for _, h := range t.habs {
		names = append(names, habitatNames[h])
	}
	return strings.Join(names, "·")
}

// markNames are the landmarks built on each habitat.
var markNames = [Habitats]string{"분화구", "거목", "돌탑", "간헐천", "폭포"}

// mayMark: the tile just laid makes a corridor of five or more of a habitat
// whose landmark the player does not have yet.
func (g *Game) mayMark(land *board, marks *[Habitats]int8, h, cell int) bool {
	return g.opts.Landmarks && h >= 0 && h < Habitats && marks[h] == none &&
		land.has[h]>>cell&1 != 0 && count(land.corridor(h, cell)) >= markFrom
}

func (g *Game) playSupply(res *game.ActionResult, s int, in supplyPayload) error {
	p := g.players[s]
	if !p.extra {
		return errors.New("내 차례가 끝난 뒤 다음 차례 전까지 한 번만 놓을 수 있습니다")
	}
	if in.Index < 0 || in.Index >= len(p.supply) {
		return errPayload
	}
	if err := g.place(res, s, p.supply[in.Index], in.lay, 0); err != nil {
		return err
	}
	p.supply = slices.Delete(slices.Clone(p.supply), in.Index, in.Index+1)
	p.extra = false
	g.record(s, true)
	return nil
}

func (g *Game) swapSupply(res *game.ActionResult, s, a, b int) error {
	p := g.players[s]
	if a == b || min(a, b) < 0 || max(a, b) >= len(p.supply) {
		return errPayload
	}
	if p.nature < 1 {
		return errNature
	}
	p.nature--
	p.supply = slices.Clone(p.supply)
	p.supply[a].animal, p.supply[b].animal = p.supply[b].animal, p.supply[a].animal
	g.note(res, s, "wipe", "눈꽃 1개로 내 묶음의 동물 둘을 맞바꿨습니다")
	return nil
}

// record keeps the score after a turn for the review.
func (g *Game) record(s int, redo bool) {
	p := g.players[s]
	if redo && len(p.history) > 0 {
		p.history = p.history[:len(p.history)-1]
	}
	p.history = append(p.history, g.scores()[s].Total)
}

// endTurn fills the gaps in the market and moves on.
func (g *Game) endTurn(res *game.ActionResult, tile, animal int) {
	g.record(g.cur, false)
	g.market[tile].tile, g.market[animal].animal = nil, none
	if g.left--; g.left == 0 {
		g.finish(res)
		return
	}
	if len(g.players) == 1 {
		g.slide(tile, animal)
	} else {
		g.market[tile].tile = g.draw()
		g.market[animal].animal = int8(g.drawAnimal())
	}
	g.wiped = false
	g.cur = (g.cur + 1) % len(g.players)
	g.crowd(res)
}

// slide is the solo refill: the last pair leaves the game as well, the rest
// move up and two new pairs come in.
func (g *Game) slide(tile, animal int) {
	var tiles, animals [2]int // the slots that stay
	stay := func(gone int) (out [2]int) {
		n := 0
		for i := 0; i < Market && n < 2; i++ {
			if i != gone {
				out[n] = i
				n++
			}
		}
		return
	}
	tiles, animals = stay(tile), stay(animal)
	old := g.market
	for i := 0; i < 2; i++ {
		g.market[i+2] = pair{old[tiles[i]].tile, old[animals[i]].animal}
	}
	for i := 0; i < 2; i++ {
		g.market[i] = pair{g.draw(), int8(g.drawAnimal())}
	}
}

// scores is everyone's score as it stands.
func (g *Game) scores() []Score {
	out := make([]Score, len(g.players))
	for i, p := range g.players {
		out[i] = p.land.ownScore(&g.cards, &p.marks, p.nature)
	}
	if !g.opts.NoMajority {
		addMajority(out)
	}
	return out
}

func (g *Game) finish(res *game.ActionResult) {
	g.phase = PhaseDone
	scores := g.scores()
	for i, p := range g.players {
		p.history[len(p.history)-1] = scores[i].Total
	}
	st := g.Standings()
	text := fmt.Sprintf("게임 끝! %s %d점", st[0].Name, st[0].Score)
	if len(g.players) > 1 {
		text = fmt.Sprintf("게임 끝! %s %d점으로 1등입니다", st[0].Name, st[0].Score)
	}
	if tie := game.TieText(st); tie != "" {
		text = fmt.Sprintf("게임 끝! %s (%d점)", tie, st[0].Score)
	}
	g.note(res, none, "finish", text)
}

// Standings implements game.Game: ties go to more nature tokens, and are
// shared after that.
func (g *Game) Standings() []game.Standing {
	scores := g.scores()
	order := make([]int, len(g.players))
	for i := range order {
		order[i] = i
	}
	cmp := func(a, b int) int {
		if d := scores[b].Total - scores[a].Total; d != 0 {
			return d
		}
		return g.players[b].nature - g.players[a].nature
	}
	slices.SortStableFunc(order, cmp)
	out := make([]game.Standing, len(order))
	for i, s := range order {
		rank := i + 1
		if i > 0 && cmp(order[i-1], s) == 0 {
			rank = out[i-1].Rank
		}
		out[i] = game.Standing{Rank: rank, PlayerID: g.players[s].ID, Name: g.players[s].Name, Score: scores[s].Total}
	}
	return out
}
