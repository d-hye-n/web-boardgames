package splendor

import (
	"encoding/json"
	"math/rand"
	"testing"

	"webboardgames/internal/game"
)

func players(n int) []game.PlayerInfo {
	names := []string{"A", "B", "C", "D"}
	out := make([]game.PlayerInfo, n)
	for i := 0; i < n; i++ {
		out[i] = game.PlayerInfo{ID: names[i], Name: names[i], Seat: i}
	}
	return out
}

func newGame(t *testing.T, n int) *Game {
	t.Helper()
	g, err := newWithRng(players(n), game.Config{}, rand.New(rand.NewSource(1)))
	if err != nil {
		t.Fatalf("newWithRng: %v", err)
	}
	return g
}

func act(t *testing.T, g *Game, id, typ string, payload any) error {
	t.Helper()
	raw, _ := json.Marshal(payload)
	_, err := g.ApplyAction(id, game.Action{Type: typ, Payload: raw})
	return err
}

func TestDeckComposition(t *testing.T) {
	decks := buildDeck()
	want := [3]int{40, 30, 20}
	total := 0
	ids := map[int]bool{}
	for t0 := 0; t0 < 3; t0++ {
		if len(decks[t0]) != want[t0] {
			t.Errorf("tier %d: got %d cards, want %d", t0+1, len(decks[t0]), want[t0])
		}
		perColor := map[int]int{}
		for _, c := range decks[t0] {
			if ids[c.ID] {
				t.Errorf("duplicate card id %d", c.ID)
			}
			ids[c.ID] = true
			perColor[c.Bonus]++
			if c.Tier != t0+1 {
				t.Errorf("card %d tier mismatch", c.ID)
			}
			total++
		}
		for col := 0; col < nColors; col++ {
			exp := want[t0] / nColors
			if perColor[col] != exp {
				t.Errorf("tier %d color %d: %d cards, want %d", t0+1, col, perColor[col], exp)
			}
		}
	}
	if total != 90 {
		t.Errorf("total cards = %d, want 90", total)
	}
}

func TestNobles(t *testing.T) {
	nobles := buildNobles()
	if len(nobles) != 10 {
		t.Fatalf("got %d nobles, want 10", len(nobles))
	}
	for _, n := range nobles {
		if n.Points != 3 {
			t.Errorf("noble %d points = %d, want 3", n.ID, n.Points)
		}
		sum := 0
		for c := 0; c < nColors; c++ {
			sum += n.Requires[c]
		}
		if sum != 8 && sum != 9 {
			t.Errorf("noble %d requires total %d, want 8 (4+4) or 9 (3+3+3)", n.ID, sum)
		}
	}
}

func TestTokenSupply(t *testing.T) {
	cases := map[int]int{2: 4, 3: 5, 4: 7}
	for n, supply := range cases {
		g := newGame(t, n)
		for c := 0; c < nColors; c++ {
			if g.bank[c] != supply {
				t.Errorf("%d players: color %d bank = %d, want %d", n, c, g.bank[c], supply)
			}
		}
		if g.bank[Gold] != 5 {
			t.Errorf("%d players: gold = %d, want 5", n, g.bank[Gold])
		}
		if len(g.nobles) != n+1 {
			t.Errorf("%d players: %d nobles, want %d", n, len(g.nobles), n+1)
		}
	}
}

func TestTakeGemsThreeDistinct(t *testing.T) {
	g := newGame(t, 2)
	if err := act(t, g, "A", "take_gems", map[string]any{"colors": []string{"white", "blue", "green"}}); err != nil {
		t.Fatalf("take_gems: %v", err)
	}
	if g.players[0].Tokens[White] != 1 || g.players[0].Tokens[Blue] != 1 || g.players[0].Tokens[Green] != 1 {
		t.Errorf("tokens not credited: %v", g.players[0].Tokens)
	}
	if g.turnIdx != 1 {
		t.Errorf("turn did not advance, turnIdx=%d", g.turnIdx)
	}
	if err := act(t, g, "B", "take_gems", map[string]any{"colors": []string{"red", "red", "green"}}); err == nil {
		t.Error("expected error for duplicate colors")
	}
	if err := act(t, g, "B", "take_gems", map[string]any{"colors": []string{"red", "green"}}); err == nil {
		t.Error("expected error for taking only 2 of 3 available")
	}
}

func TestTakeTwoRequiresFour(t *testing.T) {
	g := newGame(t, 2) // supply 4
	if err := act(t, g, "A", "take_two", map[string]any{"color": "red"}); err != nil {
		t.Fatalf("take_two with 4 in pile: %v", err)
	}
	if g.players[0].Tokens[Red] != 2 || g.bank[Red] != 2 {
		t.Errorf("take_two wrong: tokens=%d bank=%d", g.players[0].Tokens[Red], g.bank[Red])
	}
	g.turnIdx = 0
	g.phase = PhaseAction
	if err := act(t, g, "A", "take_two", map[string]any{"color": "red"}); err == nil {
		t.Error("expected error: take_two needs >=4 in pile")
	}
}

func TestBuyWithBonusAndGold(t *testing.T) {
	g := newGame(t, 2)
	p := g.players[0]
	card := &Card{ID: 9001, Tier: 1, Bonus: Green, Points: 1, Cost: [5]int{2, 0, 0, 1, 0}}
	card.CostJS = costToJS(card.Cost)
	g.board[0][0] = card
	p.Bonuses[White] = 1
	p.Tokens[White] = 1
	p.Tokens[Red] = 0
	p.Tokens[Gold] = 1
	if err := act(t, g, "A", "buy", map[string]any{"cardId": 9001}); err != nil {
		t.Fatalf("buy: %v", err)
	}
	if p.Points != 1 || p.Bonuses[Green] != 1 || p.Cards != 1 {
		t.Errorf("buy effects wrong: points=%d greenBonus=%d cards=%d", p.Points, p.Bonuses[Green], p.Cards)
	}
	if p.Tokens[White] != 0 || p.Tokens[Gold] != 0 {
		t.Errorf("payment wrong: white=%d gold=%d", p.Tokens[White], p.Tokens[Gold])
	}
	if g.bank[Gold] != 6 {
		t.Errorf("gold not returned to bank: %d", g.bank[Gold])
	}
}

func TestReserveGivesGoldAndCap(t *testing.T) {
	g := newGame(t, 2)
	p := g.players[0]
	for i := 0; i < 3; i++ {
		g.phase = PhaseAction
		g.turnIdx = 0
		if err := act(t, g, "A", "reserve", map[string]any{"tier": 1, "blind": true}); err != nil {
			t.Fatalf("reserve %d: %v", i, err)
		}
	}
	if len(p.Reserved) != 3 {
		t.Fatalf("reserved = %d, want 3", len(p.Reserved))
	}
	if p.Tokens[Gold] != 3 {
		t.Errorf("gold from reserves = %d, want 3", p.Tokens[Gold])
	}
	g.phase = PhaseAction
	g.turnIdx = 0
	if err := act(t, g, "A", "reserve", map[string]any{"tier": 1, "blind": true}); err == nil {
		t.Error("expected error: reserve cap is 3")
	}
}

func TestDiscardPhase(t *testing.T) {
	g := newGame(t, 2)
	p := g.players[0]
	p.Tokens[White] = 9
	if err := act(t, g, "A", "take_two", map[string]any{"color": "red"}); err != nil {
		t.Fatalf("take_two: %v", err)
	}
	if g.phase != PhaseDiscard {
		t.Fatalf("phase = %q, want discard", g.phase)
	}
	if g.turnIdx != 0 {
		t.Errorf("turn should not advance during discard")
	}
	if err := act(t, g, "A", "discard", map[string]any{"gems": map[string]int{"white": 2}}); err == nil {
		t.Error("expected error: must discard exactly 1")
	}
	if err := act(t, g, "A", "discard", map[string]any{"gems": map[string]int{"white": 1}}); err != nil {
		t.Fatalf("discard: %v", err)
	}
	if p.tokenTotal() != 10 {
		t.Errorf("token total = %d, want 10", p.tokenTotal())
	}
	if g.turnIdx != 1 || g.phase != PhaseAction {
		t.Errorf("turn did not advance after discard: idx=%d phase=%s", g.turnIdx, g.phase)
	}
}

func TestNobleAutoVisit(t *testing.T) {
	g := newGame(t, 2)
	p := g.players[0]
	g.nobles = []*Noble{{ID: 500, Points: 3, Requires: [5]int{0, 0, 1, 0, 0}}}
	card := &Card{ID: 9002, Tier: 1, Bonus: Green, Points: 0, Cost: [5]int{0, 0, 0, 0, 0}}
	card.CostJS = costToJS(card.Cost)
	g.board[0][0] = card
	if err := act(t, g, "A", "buy", map[string]any{"cardId": 9002}); err != nil {
		t.Fatalf("buy: %v", err)
	}
	if p.Points != 3 || p.Nobles != 1 {
		t.Errorf("noble not granted: points=%d nobles=%d", p.Points, p.Nobles)
	}
	if len(g.nobles) != 0 {
		t.Errorf("noble not removed: %d left", len(g.nobles))
	}
}

// Qualifying for two nobles at once pauses the turn until the buyer picks one;
// the other stays on the table.
func TestNobleChoiceWhenSeveralQualify(t *testing.T) {
	g := newGame(t, 2)
	p := g.players[0]
	g.nobles = []*Noble{
		{ID: 500, Points: 3, Requires: [5]int{0, 0, 1, 0, 0}},
		{ID: 501, Points: 3, Requires: [5]int{0, 0, 1, 0, 0}},
		{ID: 502, Points: 3, Requires: [5]int{4, 4, 0, 0, 0}},
	}
	card := &Card{ID: 9003, Tier: 1, Bonus: Green, Cost: [5]int{}}
	card.CostJS = costToJS(card.Cost)
	g.board[0][0] = card
	if err := act(t, g, "A", "buy", map[string]any{"cardId": 9003}); err != nil {
		t.Fatalf("buy: %v", err)
	}
	if g.phase != PhaseNoble || g.turnIdx != 0 || p.Nobles != 0 {
		t.Fatalf("expected noble choice on A's turn: phase=%s turn=%d nobles=%d", g.phase, g.turnIdx, p.Nobles)
	}
	snap := g.Snapshot("A", false).(Snapshot)
	if len(snap.PendingNobles) != 2 {
		t.Fatalf("pendingNobles = %d, want 2", len(snap.PendingNobles))
	}
	if other := g.Snapshot("B", false).(Snapshot); len(other.PendingNobles) != 0 {
		t.Errorf("opponent should not get the choice list")
	}
	if err := act(t, g, "A", "take_gems", map[string]any{"colors": []string{"white", "blue", "red"}}); err == nil {
		t.Error("other actions must be refused during the noble choice")
	}
	if err := act(t, g, "A", "choose_noble", map[string]any{"nobleId": 502}); err == nil {
		t.Error("a noble the player does not qualify for must be refused")
	}
	if err := act(t, g, "B", "choose_noble", map[string]any{"nobleId": 501}); err == nil {
		t.Error("only the buyer may choose")
	}
	if err := act(t, g, "A", "choose_noble", map[string]any{"nobleId": 501}); err != nil {
		t.Fatalf("choose_noble: %v", err)
	}
	if p.Points != 3 || p.Nobles != 1 || len(g.nobles) != 2 || g.nobles[0].ID != 500 {
		t.Errorf("after choice: points=%d nobles=%d left=%d", p.Points, p.Nobles, len(g.nobles))
	}
	if g.phase != PhaseAction || g.turnIdx != 1 {
		t.Errorf("turn should pass to B: phase=%s turn=%d", g.phase, g.turnIdx)
	}
}

func TestEndGameEqualTurns(t *testing.T) {
	g := newGame(t, 2)
	g.players[0].Points = 15
	res := g.endTurn(nil)
	if res.Finished {
		t.Fatal("game ended before B got an equal turn")
	}
	if g.turnIdx != 1 {
		t.Fatalf("turnIdx = %d, want 1", g.turnIdx)
	}
	res = g.endTurn(nil)
	if !res.Finished || !g.finished {
		t.Fatal("game should finish after equal turns")
	}
	st := g.Standings()
	if st[0].PlayerID != "A" || st[0].Score != 15 {
		t.Errorf("winner wrong: %+v", st[0])
	}
}

func TestStandingsTiebreakFewerCards(t *testing.T) {
	g := newGame(t, 2)
	g.players[0].Points, g.players[0].Cards = 15, 8
	g.players[1].Points, g.players[1].Cards = 15, 5
	st := g.Standings()
	if st[0].PlayerID != "B" {
		t.Errorf("tiebreak failed: expected B (fewer cards) first, got %s", st[0].PlayerID)
	}
	if st[0].Rank != 1 || st[1].Rank != 2 {
		t.Errorf("equal points but differing cards should give distinct ranks 1,2; got %d,%d", st[0].Rank, st[1].Rank)
	}
}

func TestPassOnlyWhenNoLegalMove(t *testing.T) {
	g := newGame(t, 2)
	if err := act(t, g, "A", "pass", nil); err == nil {
		t.Fatal("pass must be refused while a legal move exists")
	}
	// Empty the colored bank, fill A's reserve, and make nothing affordable.
	for c := 0; c < nColors; c++ {
		g.bank[c] = 0
	}
	p := g.players[0]
	expensive := &Card{ID: 9100, Tier: 3, Bonus: Red, Points: 5, Cost: [5]int{7, 0, 0, 0, 0}}
	p.Reserved = []*Card{expensive, expensive, expensive}
	for t0 := 0; t0 < 3; t0++ {
		for s := range g.board[t0] {
			g.board[t0][s] = expensive
		}
	}
	snap := g.Snapshot("A", false).(Snapshot)
	if !snap.MustPass {
		t.Fatal("snapshot should flag mustPass when no legal move exists")
	}
	a, ok := g.BotAction("A")
	if !ok || a.Type != "pass" {
		t.Fatalf("bot should pass, got %q ok=%v", a.Type, ok)
	}
	if _, err := g.ApplyAction("A", a); err != nil {
		t.Fatalf("pass refused: %v", err)
	}
	if g.turnIdx != 1 {
		t.Errorf("pass did not end the turn")
	}
}

func TestSnapshotNoblesNeverNull(t *testing.T) {
	g := newGame(t, 2)
	g.nobles = nil
	raw, err := json.Marshal(g.Snapshot("A", true))
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	_ = json.Unmarshal(raw, &m)
	if _, isList := m["nobles"].([]any); !isList {
		t.Fatalf("nobles must serialize as a list, got %v", m["nobles"])
	}
}

func TestOpponentReservedIsHidden(t *testing.T) {
	g := newGame(t, 2)
	if err := act(t, g, "A", "reserve", map[string]any{"tier": 2, "blind": true}); err != nil {
		t.Fatal(err)
	}
	snapB := g.Snapshot("B", false).(Snapshot)
	r := snapB.Players[0].Reserved
	if len(r) != 1 || !r[0].Hidden || r[0].ID != 0 || len(r[0].Cost) != 0 {
		t.Fatalf("B must see only a hidden tier-2 back, got %+v", r)
	}
	snapA := g.Snapshot("A", false).(Snapshot)
	if a := snapA.Players[0].Reserved; len(a) != 1 || a[0].Hidden || a[0].ID == 0 {
		t.Fatalf("A must see its own reserved card, got %+v", a)
	}
}

func TestTargetPrefersReachableEngineEarly(t *testing.T) {
	g := newGame(t, 3) // bank 5 per color
	cheap := &Card{ID: 9201, Tier: 1, Bonus: Red, Points: 0, Cost: [5]int{1, 1, 1, 0, 0}}
	big := &Card{ID: 9202, Tier: 3, Bonus: White, Points: 5, Cost: [5]int{0, 3, 7, 0, 0}}
	huge := &Card{ID: 9203, Tier: 3, Bonus: Black, Points: 4, Cost: [5]int{0, 0, 0, 6, 6}} // 12 tokens: never reachable
	for t0 := 0; t0 < 3; t0++ {
		for s := range g.board[t0] {
			g.board[t0][s] = nil
		}
	}
	g.board[0][0], g.board[2][0], g.board[2][1] = cheap, big, huge
	p := g.players[0]
	if g.turnsToAfford(p, huge) != -1 {
		t.Errorf("a 12-token card must be out of reach under the 10-token limit")
	}
	if got := g.bestTarget(p); got != cheap {
		t.Errorf("fresh player should aim for the cheap engine card, got id %d", got.ID)
	}
	tip := g.tipFor("A")
	if tip == nil || tip.SuggestBuy != cheap.ID {
		t.Errorf("tip should point at the cheap card, got %+v", tip)
	}

	// Seen in the browser: turn 1 tip picked "7 onyx → 4 points" over "3 emerald".
	threeGreen := &Card{ID: 9204, Tier: 1, Bonus: White, Points: 0, Cost: [5]int{0, 0, 3, 0, 0}}
	sevenBlack := &Card{ID: 9205, Tier: 3, Bonus: Green, Points: 4, Cost: [5]int{0, 0, 0, 0, 7}}
	g.board[0][0], g.board[2][0], g.board[2][1] = threeGreen, sevenBlack, nil
	if got := g.bestTarget(p); got != threeGreen {
		t.Errorf("turn-1 target should be the 3-emerald card, got id %d", got.ID)
	}
}

// Seen in the browser: with a big engine the tip kept buying free 0-point
// tier-1 cards every turn instead of saving up for points, and lost 10–15.
func TestLateGameSavesForPointsOverFreeCard(t *testing.T) {
	g := newGame(t, 2)
	g.nobles = nil
	for t0 := 0; t0 < 3; t0++ {
		for s := range g.board[t0] {
			g.board[t0][s] = nil
		}
	}
	p := g.players[0]
	p.Cards = 14
	p.Bonuses = [5]int{3, 3, 3, 3, 2}
	free := &Card{ID: 9301, Tier: 1, Bonus: Red, Points: 0, Cost: [5]int{1, 1, 1, 0, 0}}
	four := &Card{ID: 9302, Tier: 3, Bonus: Blue, Points: 4, Cost: [5]int{0, 0, 0, 0, 7}} // 5 more onyx
	g.board[0][0], g.board[2][0] = free, four

	if a, _ := g.BotAction("A"); a.Type == "buy" {
		t.Errorf("late game: should collect toward the 4-point card, not buy the free 0-point one (%s)", a.Payload)
	}
	if tip := g.tipFor("A"); tip == nil || tip.SuggestBuy != four.ID || len(tip.SuggestColors) == 0 {
		t.Errorf("tip should point at the 4-point card with colors to take, got %+v", tip)
	}

	// Holding 9 tokens, another take would overflow: spend on the free card instead.
	p.Tokens = [6]int{2, 2, 2, 2, 1, 0}
	if a, _ := g.BotAction("A"); a.Type != "buy" {
		t.Errorf("near the token limit the free card should be bought, got %s", a.Type)
	}

	// Early on the same free card is worth taking (engine first).
	p.Tokens = [6]int{}
	p.Cards, p.Bonuses = 1, [5]int{1, 1, 1, 0, 0}
	if a, _ := g.BotAction("A"); a.Type != "buy" {
		t.Errorf("early game should still grab a free engine card, got %s", a.Type)
	}
}

func TestBotPlaysLegally(t *testing.T) {
	for n := 2; n <= 4; n++ {
		for seed := int64(1); seed <= 40; seed++ {
			g, err := newWithRng(players(n), game.Config{}, rand.New(rand.NewSource(seed)))
			if err != nil {
				t.Fatal(err)
			}
			for i := 0; i < 1500 && !g.finished; i++ {
				id := g.CurrentTurnPlayerID()
				a, ok := g.BotAction(id)
				if !ok {
					t.Fatalf("n=%d seed=%d: bot had no move for %s (phase %s)", n, seed, id, g.phase)
				}
				if _, err := g.ApplyAction(id, a); err != nil {
					t.Fatalf("n=%d seed=%d: bot move %s rejected: %v (phase %s)", n, seed, a.Type, err, g.phase)
				}
				// Token conservation: bank + all hands always equals the starting supply.
				for c := 0; c < 6; c++ {
					sum := g.bank[c]
					for _, p := range g.players {
						sum += p.Tokens[c]
						if p.Tokens[c] < 0 {
							t.Fatalf("negative tokens")
						}
					}
					want := map[int]int{2: 4, 3: 5, 4: 7}[n]
					if c == Gold {
						want = 5
					}
					if sum != want {
						t.Fatalf("n=%d seed=%d: color %d total %d, want %d", n, seed, c, sum, want)
					}
				}
				if g.phase == PhaseAction && g.cur().tokenTotal() > TokenLimit {
					t.Fatalf("player holds >10 tokens outside discard phase")
				}
			}
			if !g.finished {
				t.Errorf("n=%d seed=%d: bot game did not finish within 1500 actions", n, seed)
			}
		}
	}
}
