package yacht

import (
	"encoding/json"
	mrand "math/rand"
	"slices"
	"testing"
	"time"

	"webboardgames/internal/game"
)

var twoPeople = []game.PlayerInfo{{ID: "p1", Name: "A"}, {ID: "p2", Name: "B"}}

func newMayhemGame(t *testing.T) *Game { return newMayhemFor(t, twoPeople) }

func newMayhemFor(t *testing.T, people []game.PlayerInfo) *Game {
	t.Helper()
	g, err := New(people, game.Config{Options: json.RawMessage(`{"mayhem":true}`)})
	if err != nil {
		t.Fatal(err)
	}
	return g
}

// with starts a match in which the first player has these cards and nobody has
// to choose any more.
func with(t *testing.T, ids ...string) *Game {
	t.Helper()
	g := newMayhemGame(t)
	for _, s := range g.mayhem.seats {
		s.offer = nil
	}
	for _, id := range ids {
		if augmentByID[id] == nil {
			t.Fatalf("no card %q", id)
		}
		g.mayhem.gain(g, 0, augmentByID[id])
	}
	g.mayhem.startTurn(g)
	return g
}

func act(t *testing.T, g *Game, who, kind string, payload any) game.ActionResult {
	t.Helper()
	res, err := try(g, who, kind, payload)
	if err != nil {
		t.Fatalf("%s %s %v: %v", who, kind, payload, err)
	}
	return res
}

func try(g *Game, who, kind string, payload any) (game.ActionResult, error) {
	raw, _ := json.Marshal(payload)
	return g.ApplyAction(who, game.Action{Type: kind, Payload: raw})
}

// rolls makes the next dice fall like this.
func rolls(g *Game, faces ...int) {
	g.rollDieFn = func() int {
		f := faces[0]
		faces = append(faces[1:], f)
		return f
	}
}

type obj map[string]any

func TestMayhemCatalog(t *testing.T) {
	n := map[int]int{}
	for _, a := range Augments {
		n[a.Tier]++
		if a.Name == "" || a.Desc == "" {
			t.Errorf("%s has no text", a.ID)
		}
	}
	if len(augmentByID) != len(Augments) || n[TierSilver] != 17 || n[TierGold] != 18 || n[TierPrism] != 16 {
		t.Fatalf("cards per tier: %v, %d IDs", n, len(augmentByID))
	}
}

func TestMayhemPlayers(t *testing.T) {
	on := game.Config{Options: json.RawMessage(`{"mayhem":true}`)}
	if g, err := New(twoPeople[:1], on); err != nil || g.WakeAfter() != 0 || g.CardUses() != nil {
		t.Errorf("alone: %v, or in a hurry, or counted", err)
	}
	if _, err := New([]game.PlayerInfo{twoPeople[0], {ID: "b", Name: "봇", IsBot: true}}, on); err == nil {
		t.Error("started with a bot")
	}
	on.Ruleset = RulesetClassic
	if g, err := New(twoPeople, on); err != nil || g.mayhem != nil {
		t.Errorf("classic rules: %v, cards %v", err, g.mayhem != nil)
	}
}

// What a hand is worth in a box with the cards one has.
func TestMayhemPoints(t *testing.T) {
	for _, c := range []struct {
		name  string
		cards []string
		dice  [5]int
		cat   Category
		want  int
	}{
		{"student", []string{augStudent}, [5]int{1, 1, 2, 3, 4}, CatAces, 3},
		{"student writes 1 instead of 0", []string{augStudent}, [5]int{2, 2, 3, 3, 4}, CatAces, 1},
		{"junior", []string{augJunior}, [5]int{3, 3, 3, 1, 1}, CatThrees, 11},
		{"junior not on fours", []string{augJunior}, [5]int{4, 4, 3, 1, 1}, CatFours, 8},
		{"shortcut", []string{augShortcut}, [5]int{1, 2, 3, 4, 4}, CatSmallStr, 30},
		{"one way", []string{augOneWay}, [5]int{1, 2, 3, 4, 5}, CatLargeStr, 60},
		{"cushion", []string{augCushion}, [5]int{1, 2, 3, 4, 6}, CatYacht, 8},
		{"almost", []string{augAlmost}, [5]int{6, 6, 6, 6, 1}, CatSixes, 28},
		{"almost not with five", []string{augAlmost}, [5]int{6, 6, 6, 6, 6}, CatSixes, 30},
		{"choice", []string{augChoice}, [5]int{6, 6, 5, 5, 1}, CatChoice, 36},
		{"cheat with three", []string{augCheat}, [5]int{6, 6, 6, 5, 1}, CatFourOfAKind, 27},
		{"cheat with four", []string{augCheat}, [5]int{6, 6, 6, 6, 1}, CatFourOfAKind, 28},
		{"duplex", []string{augDuplex}, [5]int{6, 6, 5, 5, 1}, CatFullHouse, 28},
		{"duplex needs two pairs", []string{augDuplex}, [5]int{6, 6, 6, 6, 1}, CatFullHouse, 0},
		{"picky", []string{augPicky}, [5]int{6, 6, 4, 2, 2}, CatChoice, 23},
		{"honor", []string{augHonor}, [5]int{5, 5, 5, 1, 2}, CatFives, 21},
		{"quads", []string{augQuads}, [5]int{5, 5, 5, 5, 2}, CatFourOfAKind, 52},
		{"house", []string{augHouse}, [5]int{5, 5, 5, 2, 2}, CatFullHouse, 44},
		{"ones", []string{augOnes}, [5]int{1, 1, 5, 2, 2}, CatTwosTest, 8},
		{"spender", []string{augSpender}, [5]int{6, 6, 5, 2, 1}, CatChoice, 30},
		{"spender below 20", []string{augSpender}, [5]int{6, 6, 4, 2, 1}, CatChoice, 19},
		{"sixes", []string{augSixes}, [5]int{6, 6, 5, 2, 1}, CatChoice, 30},
		{"nothing on top of a missed hand", []string{augOnes, augSixes, augPicky, augHouse}, [5]int{1, 1, 6, 6, 2}, CatFullHouse, 0},
	} {
		g := with(t, c.cards...)
		rolls(g, c.dice[:]...)
		act(t, g, "p1", "roll", nil)
		if got := g.boxValue(0, c.cat).Points; got != c.want {
			t.Errorf("%s: %v in %s gives %d, want %d", c.name, c.dice, c.cat, got, c.want)
		}
		act(t, g, "p1", "score", obj{"category": c.cat})
		if got := *g.players[0].Scores[c.cat]; got != c.want || g.players[0].Total != c.want {
			t.Errorf("%s: wrote %d, total %d, want %d", c.name, got, g.players[0].Total, c.want)
		}
	}
}

const CatTwosTest = CatDeuces

func TestMayhemRolls(t *testing.T) {
	left := func(g *Game) int { return g.rollsLeft }
	if g := with(t, augRampage); left(g) != 5 {
		t.Errorf("rampage: %d rolls", left(g))
	}
	g := with(t, augLoan)
	if left(g) != 2 || g.players[0].Total != 60 {
		t.Errorf("loan: %d rolls, %d points", left(g), g.players[0].Total)
	}
	// Relief, momentum and carry pay in the player's next turn, once.
	for _, c := range []struct {
		card string
		dice []int
		cat  Category
		want int
	}{
		{augRelief, []int{1, 2, 3, 4, 6}, CatYacht, 5},
		{augRelief, []int{1, 2, 3, 4, 6}, CatChoice, 3},
		{augMomentum, []int{6, 6, 6, 1, 1}, CatChoice, 5},
		{augMomentum, []int{6, 6, 5, 1, 1}, CatChoice, 3},
		{augCarry, []int{1, 2, 3, 4, 6}, CatChoice, 5},
	} {
		g := with(t, c.card)
		rolls(g, c.dice...)
		act(t, g, "p1", "roll", nil)
		act(t, g, "p1", "score", obj{"category": c.cat})
		if left(g) != 3 {
			t.Errorf("%s: the other player has %d rolls", c.card, left(g))
		}
		act(t, g, "p2", "roll", nil)
		act(t, g, "p2", "score", obj{"category": CatChoice})
		if left(g) != c.want {
			t.Errorf("%s after %s: %d rolls, want %d", c.card, c.cat, left(g), c.want)
		}
	}
	// 1등병 ends once one leads at the start of a turn.
	g = with(t)
	g.players[1].Total = 10
	g.mayhem.gain(g, 0, augmentByID[augPrivate])
	g.mayhem.startTurn(g)
	if left(g) != 4 {
		t.Errorf("behind: %d rolls", left(g))
	}
	g.players[1].Total = 0
	g.mayhem.startTurn(g)
	if left(g) != 3 || g.mayhem.seats[0].has(augPrivate) != nil {
		t.Errorf("leading: %d rolls", left(g))
	}
}

func TestMayhemPressedCards(t *testing.T) {
	// One die up or down, but no yacht, and no more rolls.
	g := with(t, augFinger, augWrist)
	rolls(g, 4, 4, 4, 4, 5)
	act(t, g, "p1", "roll", nil)
	if _, err := try(g, "p1", "augment_use", obj{"id": augFinger, "index": 4, "value": -1}); err == nil {
		t.Error("made a yacht by hand")
	}
	act(t, g, "p1", "augment_use", obj{"id": augFinger, "index": 4, "value": 1})
	if g.dice[4] != 6 || g.rollsLeft != 0 {
		t.Errorf("dice %v, %d rolls left", g.dice, g.rollsLeft)
	}
	if _, err := try(g, "p1", "augment_use", obj{"id": augWrist}); err == nil {
		t.Error("rolled on after changing a die")
	}
	if _, err := try(g, "p1", "augment_use", obj{"id": augFinger, "index": 0, "value": 1}); err == nil {
		t.Error("used it twice")
	}

	// One more roll, only when the others are gone.
	g = with(t, augWrist)
	act(t, g, "p1", "roll", nil)
	if _, err := try(g, "p1", "augment_use", obj{"id": augWrist}); err == nil {
		t.Error("too early")
	}
	act(t, g, "p1", "roll", nil)
	act(t, g, "p1", "roll", nil)
	act(t, g, "p1", "augment_use", obj{"id": augWrist})
	act(t, g, "p1", "roll", nil)

	// All in: 20 or nothing.
	for _, c := range []struct {
		dice []int
		want int
	}{{[]int{6, 6, 5, 2, 1}, 40}, {[]int{6, 6, 4, 2, 1}, 0}} {
		g = with(t, augAllIn)
		rolls(g, c.dice...)
		act(t, g, "p1", "augment_use", obj{"id": augAllIn})
		act(t, g, "p1", "roll", nil)
		act(t, g, "p1", "score", obj{"category": CatChoice})
		if got := *g.players[0].Scores[CatChoice]; got != c.want {
			t.Errorf("all in with %v: %d", c.dice, got)
		}
		if g.mayhem.seats[0].has(augAllIn).uses != 1 {
			t.Error("all in was not used up")
		}
	}

	// Twice the points, but not above the line, where it stays unused.
	g = with(t, augDouble)
	rolls(g, 6, 6, 6, 2, 2)
	act(t, g, "p1", "roll", nil)
	act(t, g, "p1", "augment_use", obj{"id": augDouble})
	if a, b := g.boxValue(0, CatFullHouse).Points, g.boxValue(0, CatSixes).Points; a != 44 || b != 18 {
		t.Errorf("double: %d and %d", a, b)
	}
	act(t, g, "p1", "score", obj{"category": CatSixes})
	if g.mayhem.seats[0].has(augDouble).uses != 1 {
		t.Error("used up without effect")
	}

	// Loaded dice, and off again.
	g = with(t, augHeavy)
	rolls(g, 1)
	act(t, g, "p1", "roll", nil)
	if g.dice != [5]int{1, 1, 1, 4, 4} {
		t.Errorf("loaded dice: %v", g.dice)
	}
	g = with(t, augHeavy)
	rolls(g, 1)
	act(t, g, "p1", "augment_use", obj{"id": augHeavy})
	act(t, g, "p1", "roll", nil)
	if g.dice != [5]int{1, 1, 1, 1, 1} {
		t.Errorf("switched off: %v", g.dice)
	}

	// A die for the next turn.
	g = with(t, augKeep)
	rolls(g, 2, 3, 4, 5, 6)
	act(t, g, "p1", "roll", nil)
	act(t, g, "p1", "augment_use", obj{"id": augKeep, "index": 4})
	act(t, g, "p1", "score", obj{"category": CatChoice})
	act(t, g, "p2", "roll", nil)
	act(t, g, "p2", "score", obj{"category": CatChoice})
	rolls(g, 1)
	act(t, g, "p1", "roll", nil)
	if g.dice != [5]int{6, 1, 1, 1, 1} || !g.held[0] {
		t.Errorf("kept die: %v %v", g.dice, g.held)
	}
}

// Rewinding takes back everything the turn has done.
func TestMayhemRewind(t *testing.T) {
	g := with(t, augRewind, augJackpot, augAllIn, augFinger)
	g.mayhem.seats[0].bonus = 2
	g.mayhem.startTurn(g)
	rolls(g, 6, 6, 6, 1, 2)
	act(t, g, "p1", "augment_use", obj{"id": augAllIn})
	act(t, g, "p1", "roll", nil)
	if g.players[0].Total != 40 {
		t.Fatalf("jackpot: %d", g.players[0].Total)
	}
	act(t, g, "p1", "augment_use", obj{"id": augFinger, "index": 3, "value": 1})
	act(t, g, "p1", "augment_use", obj{"id": augRewind})
	s := g.mayhem.seats[0]
	if g.players[0].Total != 0 || g.hasRolled || g.rollsLeft != 5 || g.mayhem.allIn {
		t.Errorf("after rewinding: %d points, rolled %v, %d rolls, all in %v", g.players[0].Total, g.hasRolled, g.rollsLeft, g.mayhem.allIn)
	}
	if s.has(augRewind).uses != 4 || s.has(augAllIn).uses != 2 || s.has(augFinger).uses != 1 {
		t.Error("uses not restored")
	}
}

func TestMayhemUpperBonus(t *testing.T) {
	fill := func(g *Game, points int) {
		zero := 0
		g.players[0].Scores[CatFives] = &points
		g.players[0].Scores[CatAces] = &zero
		g.countUp(0)
	}
	for _, c := range []struct {
		cards       []string
		upper, want int
	}{
		{nil, 62, 0}, {nil, 70, 35},
		{[]string{augHomework}, 55, 35}, {[]string{augHomework}, 54, 0},
		{[]string{augBurst}, 63, 70}, {[]string{augBurst}, 75, 82},
		{[]string{augBurst, augHomework}, 75, 90},
	} {
		g := with(t, c.cards...)
		fill(g, c.upper)
		if p := g.players[0]; p.UpperBonus != c.want || p.Total != c.upper+c.want {
			t.Errorf("%v with %d: bonus %d, total %d, want %d", c.cards, c.upper, p.UpperBonus, p.Total, c.want)
		}
	}
}

func TestMayhemChains(t *testing.T) {
	// Half of the last score, rounded down, rolls on; combo counts up to 3.
	turn := func(g *Game, cat Category, want int) {
		t.Helper()
		act(t, g, "p1", "roll", nil)
		act(t, g, "p1", "score", obj{"category": cat})
		if got := *g.players[0].Scores[cat]; got != want {
			t.Errorf("%s: %d, want %d", cat, got, want)
		}
		act(t, g, "p2", "roll", nil)
		for _, c := range AllCategories {
			if g.players[1].Scores[c.ID] == nil {
				act(t, g, "p2", "score", obj{"category": c.ID})
				break
			}
		}
		g.mayhem.seats[0].offer, g.mayhem.seats[1].offer = nil, nil
	}
	g := with(t, augHalf)
	rolls(g, 6)
	turn(g, CatYacht, 50)
	rolls(g, 5, 5, 5, 3, 2)
	turn(g, CatChoice, 45)
	turn(g, CatSixes, 22)

	g = with(t, augCombo)
	rolls(g, 1, 2, 3, 4, 6)
	turn(g, CatAces, 2)
	turn(g, CatDeuces, 4)
	turn(g, CatThrees, 6)
	turn(g, CatFours, 7)
	turn(g, CatYacht, 0)
	turn(g, CatSixes, 7)
}

func TestMayhemSixthDie(t *testing.T) {
	g := with(t, augSixth)
	rolls(g, 1, 2, 3, 4, 5, 6)
	act(t, g, "p1", "roll", nil)
	if n := len(g.Snapshot("p1", false).(Snapshot).Dice); n != 6 {
		t.Fatalf("%d dice", n)
	}
	if v := g.boxValue(0, CatChoice).Points; v != 20 {
		t.Errorf("best five of 1-6: %d", v)
	}
	act(t, g, "p1", "toggle_hold", obj{"index": 5})
	rolls(g, 6)
	act(t, g, "p1", "roll", nil)
	if v := g.boxValue(0, CatYacht).Points; v != 50 {
		t.Errorf("six sixes: %d", v)
	}
	act(t, g, "p1", "score", obj{"category": CatYacht})
	if len(g.allDice()) != 5 {
		t.Error("the other player got six dice")
	}
}

// Cards are taken beside the running turn, and by chance when time is up.
func TestMayhemChoosing(t *testing.T) {
	g := newMayhemGame(t)
	now := time.Now()
	g.mayhem.now = func() time.Time { return now }
	if _, err := try(g, "p1", "roll", nil); err == nil {
		t.Fatal("rolled before choosing")
	}
	snap := g.Snapshot("p2", false).(Snapshot)
	if snap.Mayhem.Offer == nil || len(snap.Mayhem.Offer.Cards) != 3 {
		t.Fatal("no cards")
	}
	if watcher := g.Snapshot("x", false).(Snapshot); watcher.Mayhem.Offer != nil {
		t.Fatal("a watcher sees the cards")
	}
	old := snap.Mayhem.Offer.Cards[0].ID
	if res := act(t, g, "p2", "augment_reroll", obj{"slot": 0}); !res.KeepClock {
		t.Error("the clock was started again")
	}
	if _, err := try(g, "p2", "augment_reroll", obj{"slot": 0}); err == nil {
		t.Error("rerolled twice")
	}
	if id := g.mayhem.seats[1].offer.cards[0].ID; id == old {
		t.Error("the same card came back")
	}
	if res := act(t, g, "p2", "augment_pick", obj{"slot": 1}); !res.KeepClock {
		t.Error("the clock was started again")
	}
	if _, ok := g.Wake(); ok || g.WakeAfter() <= 0 {
		t.Fatal("woke too early")
	}
	now = now.Add(time.Minute)
	if _, ok := g.Wake(); !ok || g.mayhem.seats[0].waiting() {
		t.Fatal("nothing was chosen")
	}
	if g.WakeAfter() != 0 {
		t.Error("wakes again")
	}
	act(t, g, "p1", "roll", nil)
}

// Whole matches with random moves: nothing gets stuck, no card is seen twice
// and the totals add up.
func TestMayhemRandomMatches(t *testing.T) {
	rng := mrand.New(mrand.NewSource(1))
	used := map[string]int{}
	for match := 0; match < 1500; match++ {
		g := newMayhemFor(t, twoPeople[:2-match%5/4]) // every fifth alone
		g.mayhem.rng = mrand.New(mrand.NewSource(int64(match)))
		g.rollDieFn = func() int { return 1 + rng.Intn(6) }
		seen := []map[string]bool{{}, {}}
		for step := 0; !g.finished; step++ {
			if step > 2000 {
				t.Fatalf("match %d never ends", match)
			}
			for i, s := range g.mayhem.seats {
				id := g.players[i].ID
				if s.offer != nil && (i == g.turnIdx || rng.Intn(3) == 0) {
					for _, c := range s.offer.cards {
						if seen[i][c.ID] {
							t.Fatalf("match %d: %s came twice", match, c.ID)
						}
						seen[i][c.ID] = true
					}
					act(t, g, id, "augment_pick", obj{"slot": rng.Intn(len(s.offer.cards))})
				}
				if s.choose && (i == g.turnIdx || rng.Intn(3) == 0) {
					v := g.Snapshot(id, false).(Snapshot).Mayhem
					act(t, g, id, "augment_box", obj{"category": v.ChooseBox[rng.Intn(len(v.ChooseBox))]})
				}
				if len(s.augs) > 4 {
					t.Fatalf("match %d: %d cards", match, len(s.augs))
				}
			}
			if g.finished {
				break
			}
			cur := g.players[g.turnIdx]
			snap := g.Snapshot(cur.ID, false).(Snapshot)
			for _, a := range snap.Mayhem.Seats[g.turnIdx].Augments {
				if a.Ready && rng.Intn(3) == 0 {
					if _, err := try(g, cur.ID, "augment_use", obj{"id": a.ID, "index": rng.Intn(5), "value": []int{-1, 1, 6}[rng.Intn(3)]}); err == nil {
						used[a.ID]++
						break
					}
				}
			}
			switch {
			case rng.Intn(40) == 0:
				a, _ := g.TimeoutAction(cur.ID)
				if _, err := g.ApplyAction(cur.ID, a); err != nil {
					t.Fatal(err)
				}
			case !g.hasRolled || (g.rollsLeft > 0 && rng.Intn(3) > 0):
				if g.hasRolled {
					act(t, g, cur.ID, "toggle_hold", obj{"index": rng.Intn(len(g.allDice()))})
				}
				_, _ = try(g, cur.ID, "roll", nil)
			case g.mayhem.extra:
				act(t, g, cur.ID, "score", nil)
			default:
				var open []Category
				for c := range snap.PotentialScores {
					open = append(open, c)
				}
				if len(open) > 0 {
					_, _ = try(g, cur.ID, "score", obj{"category": open[rng.Intn(len(open))]})
				}
			}
			for i, p := range g.players {
				sum := p.UpperBonus + p.YachtBonus + p.AugmentPoints
				for _, v := range p.Scores {
					if v != nil {
						sum += *v
					}
				}
				if sum != p.Total || g.mayhem.seats[i].flat != p.AugmentPoints {
					t.Fatalf("match %d: total %d, boxes %d", match, p.Total, sum)
				}
			}
		}
		for _, p := range g.players {
			if p.FilledCount != 12 {
				t.Fatalf("match %d: %d boxes", match, p.FilledCount)
			}
		}
	}
	for _, id := range []string{augFinger, augWrist, augJoker, augRewind, augHeavy, augAllIn, augDouble, augKeep} {
		if used[id] == 0 {
			t.Errorf("%s was never used", id)
		}
	}
}

// The prism cards once ran out after four turns; now they last to the end.
func TestPrismLastsToTheEnd(t *testing.T) {
	g := with(t, augSixth, augRampage)
	for turn := 1; ; turn++ {
		act(t, g, "p1", "roll", nil)
		if s := g.Snapshot("p1", false).(Snapshot); len(s.Dice) != 6 || g.mayhem.rollsMax != 5 {
			t.Fatalf("turn %d: %d dice, %d rolls", turn, len(s.Dice), g.mayhem.rollsMax)
		}
		if turn == 12 {
			return
		}
		for i := range g.players {
			if i > 0 {
				act(t, g, g.players[i].ID, "roll", nil)
			}
			for _, c := range AllCategories {
				if g.players[i].Scores[c.ID] == nil {
					act(t, g, g.players[i].ID, "score", obj{"category": c.ID})
					break
				}
			}
			g.mayhem.seats[i].offer = nil // only the two cards
		}
	}
}

func TestSwappedCardIsMarked(t *testing.T) {
	g := newMayhemGame(t)
	for i, id := range []string{augToGold, augAllowance} {
		g.mayhem.seats[i].offer = &offer{tier: TierSilver, cards: []*Augment{augmentByID[id]}, rerolled: []bool{false}}
		act(t, g, g.players[i].ID, "augment_pick", obj{"slot": 0})
	}
	for i, s := range g.Snapshot("p1", false).(Snapshot).Mayhem.Seats {
		for _, a := range s.Augments {
			if a.Swapped != (i == 0) {
				t.Errorf("seat %d: %s swapped=%v", i, a.Name, a.Swapped)
			}
		}
	}
}

func TestWeakCards(t *testing.T) {
	g := with(t, augDust, augPullUp, augAttend)
	p := g.players[0]
	for _, c := range AllCategories {
		if v := 13; c.ID != CatSixes {
			if !slices.Contains(upperCategories, c.ID) {
				v = 0
			}
			p.Scores[c.ID] = &v
		}
	}
	g.countUp(0)
	rolls(g, 6, 6, 6, 1, 2)
	act(t, g, "p1", "roll", nil)
	act(t, g, "p1", "score", obj{"category": CatSixes})
	if p.UpperBonus != 47 || p.AugmentPoints != 21 || p.Total != 5*13+18+47+21 {
		t.Errorf("bonus %d, cards %d, total %d", p.UpperBonus, p.AugmentPoints, p.Total)
	}
}

// 딴돈의 절반 looks back at the turn before it was taken.
func TestHalfCountsAtOnce(t *testing.T) {
	g := with(t)
	rolls(g, 6, 6, 6, 6, 5)
	act(t, g, "p1", "roll", nil)
	act(t, g, "p1", "score", obj{"category": CatChoice}) // 29
	act(t, g, "p2", "roll", nil)
	act(t, g, "p2", "score", obj{"category": CatChoice})
	g.mayhem.gain(g, 0, augmentByID[augHalf])
	rolls(g, 1, 2, 2, 3, 3)
	act(t, g, "p1", "roll", nil)
	if v := g.boxValue(0, CatAces); v.Points != 1+14 {
		t.Fatalf("%d points, want 15", v.Points)
	}
}

func TestChoosingIsUntimed(t *testing.T) {
	g := newMayhemFor(t, twoPeople[:1])
	if !g.Untimed() {
		t.Fatal("the turn timer runs while choosing")
	}
	g.mayhem.settle(g, 0)
	if g.Untimed() {
		t.Fatal("the turn has no timer")
	}
}

func TestFinishNamesEveryWinner(t *testing.T) {
	three := append(slices.Clone(twoPeople), game.PlayerInfo{ID: "p3", Name: "C"})
	g, err := New(three, game.Config{})
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		totals [3]int
		want   string
	}{{[3]int{100, 90, 80}, "1위: A (100점)"}, {[3]int{100, 100, 80}, "공동 우승: A, B (100점)"}, {[3]int{100, 100, 100}, "무승부 (100점)"}} {
		for i, n := range c.totals {
			g.players[i].Total = n
		}
		if got := g.finishEvent().Text; got != "🎊 게임 종료! "+c.want {
			t.Errorf("%v: %q", c.totals, got)
		}
	}
}
