package bwduel

import (
	"encoding/json"
	"strings"
	"testing"

	"webboardgames/internal/game"
)

func two(bots bool) []game.PlayerInfo {
	return []game.PlayerInfo{{ID: "a", Name: "A", IsBot: bots}, {ID: "b", Name: "B", IsBot: bots, Seat: 1}}
}

func play(t *testing.T, g *Game, seat, tile int) game.ActionResult {
	t.Helper()
	b, _ := json.Marshal(map[string]int{"tile": tile})
	res, err := g.ApplyAction(g.p[seat].ID, game.Action{Type: "play", Payload: b})
	if err != nil {
		t.Fatalf("seat %d tile %d: %v", seat, tile, err)
	}
	return res
}

func TestRoundFlow(t *testing.T) {
	g, err := newWithSeed(two(false), 1)
	if err != nil {
		t.Fatal(err)
	}
	g.leader = 0
	if g.CurrentTurnPlayerID() != "a" {
		t.Fatal("leader does not act first")
	}
	play(t, g, 0, 5)
	if g.phase != PhaseFollow || g.CurrentTurnPlayerID() != "b" {
		t.Fatal("follower not on turn")
	}
	sb := g.Snapshot("b", false).(Snapshot)
	if sb.LeadColor != Black {
		t.Fatalf("lead colour %d", sb.LeadColor)
	}
	if strings.Contains(strings.Join(sb.Log, " "), "5") {
		t.Fatal("log leaks the lead number")
	}
	play(t, g, 1, 6)
	if g.p[1].Wins != 1 || g.leader != 1 || g.phase != PhaseLead {
		t.Fatalf("wins %d leader %d", g.p[1].Wins, g.leader)
	}
	// Numbers stay hidden from the opponent, own numbers visible.
	sa := g.Snapshot("a", false).(Snapshot)
	if h := sa.History[0]; h.Tiles[0] != 5 || h.Tiles[1] != -1 || h.Colors[1] != White || h.Winner != 1 {
		t.Fatalf("history view %+v", h)
	}
	// Draw keeps the leader.
	play(t, g, 1, 3)
	play(t, g, 0, 3)
	if g.leader != 1 || g.history[1].Winner != -1 {
		t.Fatal("draw changed the leader")
	}
}

func TestRejects(t *testing.T) {
	g, _ := newWithSeed(two(false), 2)
	g.leader = 0
	b, _ := json.Marshal(map[string]int{"tile": 4})
	if _, err := g.ApplyAction("b", game.Action{Type: "play", Payload: b}); err == nil {
		t.Fatal("out of turn accepted")
	}
	play(t, g, 0, 4)
	play(t, g, 1, 2)
	for _, tile := range []int{4, 0, 10} {
		b, _ := json.Marshal(map[string]int{"tile": tile})
		if _, err := g.ApplyAction("a", game.Action{Type: "play", Payload: b}); err == nil {
			t.Fatalf("tile %d accepted", tile)
		}
	}
}

func TestEarlyEndAndStandings(t *testing.T) {
	g, _ := newWithSeed(two(false), 3)
	g.leader = 0
	var res game.ActionResult
	// A wins 9>1, 8>2, 7>3, 6>4, then loses 5<6: 4:1 with 4 rounds left.
	for _, pair := range [][2]int{{9, 1}, {8, 2}, {7, 3}, {6, 4}, {5, 6}} {
		play(t, g, 0, pair[0])
		res = play(t, g, 1, pair[1])
	}
	if res.Finished {
		t.Fatal("ended too early")
	}
	play(t, g, 1, 9) // B leads after winning
	res = play(t, g, 0, 2)
	if res.Finished { // 4:2, 3 left
		t.Fatal("ended while catchable")
	}
	play(t, g, 1, 5)
	play(t, g, 0, 4) // 4:3, 2 left
	play(t, g, 1, 7)
	res = play(t, g, 0, 1) // 4:4, 1 left
	if res.Finished {
		t.Fatal("ended at 4:4")
	}
	play(t, g, 1, 8)
	res = play(t, g, 0, 3) // 4:5
	if !res.Finished || g.Standings()[0].PlayerID != "b" {
		t.Fatalf("standings %+v", g.Standings())
	}
	s := g.Snapshot("zz", false).(Snapshot)
	for _, h := range s.History {
		if h.Tiles[0] < 0 || h.Tiles[1] < 0 {
			t.Fatal("numbers not revealed at the end")
		}
	}
}

func TestInferenceContainsTruthAndBotsFinish(t *testing.T) {
	for seed := int64(0); seed < 300; seed++ {
		g, _ := newWithSeed(two(true), seed)
		for step := 0; step < 40 && g.phase != PhaseDone; step++ {
			for me := 0; me < 2; me++ {
				inf := g.infer(me)
				if inf.worlds == 0 {
					t.Fatalf("seed %d: no consistent world for %d", seed, me)
				}
				for r, h := range g.history {
					if inf.past[r][h.Tiles[1-me]] == 0 {
						t.Fatalf("seed %d: truth excluded in round %d", seed, r)
					}
				}
				if g.phase == PhaseFollow && g.leader != me && inf.pending[g.leadTile] == 0 {
					t.Fatalf("seed %d: pending truth excluded", seed)
				}
			}
			a, ok := g.BotAction(g.CurrentTurnPlayerID())
			if !ok {
				t.Fatalf("seed %d: bot stuck", seed)
			}
			if _, err := g.ApplyAction(g.CurrentTurnPlayerID(), a); err != nil {
				t.Fatalf("seed %d: %v", seed, err)
			}
		}
		if g.phase != PhaseDone {
			t.Fatalf("seed %d: not finished", seed)
		}
		snap, _ := json.Marshal(g.Snapshot("a", true))
		if strings.Contains(string(snap), "null") {
			t.Fatalf("null in snapshot %s", snap)
		}
	}
}

func TestTipNarrowsLead(t *testing.T) {
	g, _ := newWithSeed(two(false), 5)
	g.leader = 0
	play(t, g, 0, 2)
	play(t, g, 1, 3) // B's 3 beat a white tile, so A's tile was 2
	s := g.Snapshot("b", true).(Snapshot)
	if m := s.History[0].Maybe; len(m) != 1 || m[0] != 2 {
		t.Fatalf("maybe %v", m)
	}
	play(t, g, 1, 9)
	// A knows B's first tile was black and above 2 (3·5·7·9), so the new
	// black lead can be any black tile: 1 too.
	s = g.Snapshot("a", true).(Snapshot)
	if s.Tip == nil || len(s.Tip.LeadMaybe) != 5 {
		t.Fatalf("tip %+v", s.Tip)
	}
	b, _ := json.Marshal(g.Snapshot("b", true))
	if strings.Contains(string(b), "null") {
		t.Fatalf("null: %s", b)
	}
}
