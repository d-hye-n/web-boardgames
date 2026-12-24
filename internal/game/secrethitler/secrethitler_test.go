package secrethitler

import (
	"encoding/json"
	"fmt"
	mrand "math/rand"
	"testing"

	"webboardgames/internal/game"
)

func startTestGame(t *testing.T, n int, seed int64) *Game {
	t.Helper()
	players := make([]game.PlayerInfo, n)
	for i := range n {
		players[i] = game.PlayerInfo{ID: fmt.Sprintf("p%d", i), Name: fmt.Sprintf("P%d", i), Seat: i}
	}
	g, err := newGame(players, mrand.New(mrand.NewSource(seed)))
	if err != nil {
		t.Fatalf("newGame(%d): %v", n, err)
	}
	return g
}

func (g *Game) mustDo(t *testing.T, seat int, actionType string, payload any) {
	t.Helper()
	var raw json.RawMessage
	if payload != nil {
		b, err := json.Marshal(payload)
		if err != nil {
			t.Fatal(err)
		}
		raw = b
	}
	if _, err := g.ApplyAction(g.players[seat].id, game.Action{Type: actionType, Payload: raw}); err != nil {
		t.Fatalf("action %s by seat %d in phase %s failed: %v", actionType, seat, g.phase, err)
	}
}

func (g *Game) elect(t *testing.T, chancellor int) {
	t.Helper()
	g.mustDo(t, g.president, "nominate", map[string]int{"seat": chancellor})
	for i, p := range g.players {
		if !p.dead {
			g.mustDo(t, i, "vote", map[string]bool{"yes": true})
		}
	}
}

func (g *Game) firstEligible(ok func(int) bool) int {
	for i := range g.players {
		if g.eligible(i) && (ok == nil || ok(i)) {
			return i
		}
	}
	return -1
}

func (g *Game) notHitler(seat int) bool { return g.players[seat].role != RoleHitler }

func (g *Game) forcePass(t *testing.T, policy string) {
	t.Helper()
	g.deck[0], g.deck[1], g.deck[2] = policy, policy, policy
	ch := g.firstEligible(g.notHitler)
	g.elect(t, ch)
	g.mustDo(t, g.president, "discard", map[string]int{"index": 0})
	g.mustDo(t, g.chancellor, "enact", map[string]int{"index": 0})
}

func TestRoleDistributionAndTracks(t *testing.T) {
	want := map[int]struct{ lib, fas int }{
		5: {3, 1}, 6: {4, 1}, 7: {4, 2}, 8: {5, 2}, 9: {5, 3}, 10: {6, 3},
	}
	for n, w := range want {
		g := startTestGame(t, n, int64(n))
		lib, fas, hit := 0, 0, 0
		for _, p := range g.players {
			switch p.role {
			case RoleLiberal:
				lib++
			case RoleFascist:
				fas++
			case RoleHitler:
				hit++
			}
		}
		if lib != w.lib || fas != w.fas || hit != 1 {
			t.Errorf("%dp roles = %dL/%dF/%dH, want %dL/%dF/1H", n, lib, fas, hit, w.lib, w.fas)
		}
		if len(g.deck) != 17 || len(g.powers) != 5 {
			t.Errorf("%dp deck=%d powers=%d", n, len(g.deck), len(g.powers))
		}
	}
	if _, err := newGame(make([]game.PlayerInfo, 4), mrand.New(mrand.NewSource(1))); err == nil {
		t.Error("expected error for 4 players")
	}
	if _, err := newGame(make([]game.PlayerInfo, 11), mrand.New(mrand.NewSource(1))); err == nil {
		t.Error("expected error for 11 players")
	}
	// Check exact official Fascist power tracks.
	if p := powersFor(6); p[2] != PowerPeek || p[3] != PowerExecute || p[4] != PowerExecute || p[0] != "" || p[1] != "" {
		t.Errorf("5-6p powers wrong: %v", p)
	}
	if p := powersFor(8); p[0] != "" || p[1] != PowerInvestigate || p[2] != PowerSpecial || p[3] != PowerExecute || p[4] != PowerExecute {
		t.Errorf("7-8p powers wrong: %v", p)
	}
	if p := powersFor(10); p[0] != PowerInvestigate || p[1] != PowerInvestigate || p[2] != PowerSpecial || p[3] != PowerExecute || p[4] != PowerExecute {
		t.Errorf("9-10p powers wrong: %v", p)
	}
}

func TestInitialKnowledge(t *testing.T) {
	for n := 5; n <= 10; n++ {
		g := startTestGame(t, n, int64(n*7))
		for i, me := range g.players {
			v := g.Snapshot(me.id, false).(View)
			for _, pv := range v.Players {
				real := g.players[pv.Seat].role
				shouldKnow := pv.Seat == i ||
					(me.role == RoleFascist && real != RoleLiberal) ||
					(me.role == RoleHitler && n <= 6 && real == RoleFascist)
				if (pv.Role != "") != shouldKnow || (shouldKnow && pv.Role != real) {
					t.Errorf("%dp viewer=%s sees seat %d(%s) as %q (want known=%v)", n, me.role, pv.Seat, real, pv.Role, shouldKnow)
				}
				if (pv.Party != "") != shouldKnow {
					t.Errorf("%dp viewer=%s party leak for seat %d", n, me.role, pv.Seat)
				}
			}
		}
		spec := g.Snapshot("spectator", false).(View)
		for _, pv := range spec.Players {
			if pv.Role != "" || pv.Party != "" || pv.KnownParty != "" {
				t.Errorf("%dp spectator sees hidden role/party", n)
			}
		}
	}
}

func TestTermLimitsAndVetoEligibility(t *testing.T) {
	// >= 6 alive: both last elected President and Chancellor are term-limited.
	g := startTestGame(t, 7, 2)
	firstPres := g.president
	g.forcePass(t, PolicyLiberal)
	firstChanc := g.lastChancellor
	if g.eligible(firstPres) || g.eligible(firstChanc) {
		t.Fatal("last elected president and chancellor must be ineligible at 7 alive")
	}
	// Failed election must NOT replace term limits.
	nom := g.firstEligible(nil)
	g.mustDo(t, g.president, "nominate", map[string]int{"seat": nom})
	for i := range g.players {
		g.mustDo(t, i, "vote", map[string]bool{"yes": false})
	}
	if g.lastPresident != firstPres || g.lastChancellor != firstChanc {
		t.Fatal("failed election must preserve previous term limits")
	}
	// Reduce alive count to 5: last President becomes eligible, last Chancellor stays ineligible.
	for i := range g.players {
		if i != firstPres && i != firstChanc && i != g.president && g.aliveCount() > 5 {
			g.players[i].dead = true
		}
	}
	if !g.eligible(firstPres) {
		t.Error("at 5 alive, last president must be eligible as chancellor")
	}
	if g.eligible(firstChanc) {
		t.Error("at 5 alive, last chancellor must remain ineligible")
	}

	// Vetoed government IS term-limited.
	gv := startTestGame(t, 7, 9)
	gv.fascist = 5
	p := gv.president
	ch := gv.firstEligible(gv.notHitler)
	gv.elect(t, ch)
	gv.mustDo(t, p, "discard", map[string]int{"index": 0})
	gv.mustDo(t, ch, "veto", nil)
	gv.mustDo(t, p, "veto_reply", map[string]bool{"yes": true})
	if gv.lastPresident != p || gv.lastChancellor != ch {
		t.Error("vetoed government must still be term-limited")
	}
}

func TestVoteLockAndChaos(t *testing.T) {
	// Tie fails and duplicate vote is rejected.
	tie := startTestGame(t, 6, 3)
	ch := tie.firstEligible(nil)
	tie.mustDo(t, tie.president, "nominate", map[string]int{"seat": ch})
	tie.mustDo(t, 0, "vote", map[string]bool{"yes": true})
	if _, err := tie.ApplyAction(tie.players[0].id, game.Action{Type: "vote", Payload: []byte(`{"yes":false}`)}); err == nil {
		t.Fatal("duplicate vote must be rejected")
	}
	for i := 1; i < 6; i++ {
		tie.mustDo(t, i, "vote", map[string]bool{"yes": i < 3})
	}
	if tie.tracker != 1 {
		t.Fatalf("tie vote should advance tracker to 1, got %d", tie.tracker)
	}

	// Three consecutive failures trigger Chaos, ignore powers, reset tracker and term limits, and reshuffle if <3 left.
	g := startTestGame(t, 5, 4)
	g.fascist = 2 // 3rd Fascist law would normally trigger Policy Peek
	g.lastPresident, g.lastChancellor = 0, 1
	g.deck = []string{PolicyFascist, PolicyLiberal}
	g.discard = []string{PolicyLiberal, PolicyFascist, PolicyLiberal}
	for round := range 3 {
		if round == 2 {
			g.deck[0] = PolicyFascist
		}
		nom := g.firstEligible(nil)
		g.mustDo(t, g.president, "nominate", map[string]int{"seat": nom})
		for i := range g.players {
			g.mustDo(t, i, "vote", map[string]bool{"yes": false})
		}
	}
	if g.fascist != 3 || g.tracker != 0 || g.phase != PhaseNominate {
		t.Fatalf("after chaos: fascist=%d tracker=%d phase=%s", g.fascist, g.tracker, g.phase)
	}
	if g.lastPresident != -1 || g.lastChancellor != -1 {
		t.Error("chaos must reset term limits")
	}
	if len(g.deck) < 3 {
		t.Errorf("deck must be reshuffled after chaos when <3 remain, got %d", len(g.deck))
	}
}

func TestSpecialElectionRotation(t *testing.T) {
	// Normal return to nextNormal after Special Election.
	g := startTestGame(t, 7, 5)
	g.fascist = 2 // 3rd Fascist triggers Call Special Election
	origPres := g.president
	nextInOrder := (origPres + 1) % 7
	g.forcePass(t, PolicyFascist)
	if g.phase != PhasePower || g.power != PowerSpecial {
		t.Fatalf("expected special election power, got phase=%s power=%s", g.phase, g.power)
	}
	called := (origPres + 4) % 7
	g.mustDo(t, origPres, "power", map[string]int{"seat": called})
	if g.president != called {
		t.Fatal("called player must become president")
	}
	nom := g.firstEligible(nil)
	g.mustDo(t, g.president, "nominate", map[string]int{"seat": nom})
	for i := range g.players {
		g.mustDo(t, i, "vote", map[string]bool{"yes": false})
	}
	if g.president != nextInOrder {
		t.Errorf("after special election, expected president=%d, got %d", nextInOrder, g.president)
	}

	// Calling nextNormal grants two presidencies in a row.
	g2 := startTestGame(t, 7, 5)
	g2.fascist = 2
	orig2 := g2.president
	next2 := (orig2 + 1) % 7
	g2.forcePass(t, PolicyFascist)
	g2.mustDo(t, orig2, "power", map[string]int{"seat": next2})
	if g2.president != next2 {
		t.Fatal("expected next2 to run for special election")
	}
	nom2 := g2.firstEligible(nil)
	g2.mustDo(t, g2.president, "nominate", map[string]int{"seat": nom2})
	for i := range g2.players {
		g2.mustDo(t, i, "vote", map[string]bool{"yes": false})
	}
	if g2.president != next2 {
		t.Errorf("expected next2 to run again on normal turn, got %d", g2.president)
	}

	// If nextNormal is executed during Special Election, skip to the next living seat.
	g3 := startTestGame(t, 7, 5)
	g3.fascist = 2
	orig3 := g3.president
	next3 := (orig3 + 1) % 7
	called3 := (orig3 + 3) % 7
	g3.forcePass(t, PolicyFascist)
	g3.mustDo(t, orig3, "power", map[string]int{"seat": called3})
	g3.fascist = 3 // next Fascist grants Execution
	g3.forcePass(t, PolicyFascist)
	g3.players[next3].role = RoleLiberal // ensure executing next3 doesn't end game
	g3.mustDo(t, called3, "power", map[string]int{"seat": next3})
	want := (next3 + 1) % 7
	if g3.president != want {
		t.Errorf("after executing nextNormal, expected president=%d, got %d", want, g3.president)
	}
}

func TestInvestigatePeekExecuteAndHitlerWin(t *testing.T) {
	// Investigate reveals Fascist party for Hitler and blocks second investigation.
	g := startTestGame(t, 9, 6)
	hitler := 0
	for i, p := range g.players {
		if p.role == RoleHitler {
			hitler = i
		}
	}
	if g.president == hitler {
		g.president = (hitler + 1) % 9
		g.nextNormal = g.nextAlive(g.president)
	}
	pres := g.president
	g.forcePass(t, PolicyFascist)
	g.mustDo(t, pres, "power", map[string]int{"seat": hitler})
	v := g.Snapshot(g.players[pres].id, false).(View)
	if v.Players[hitler].KnownParty != PolicyFascist || v.Players[hitler].Role != "" && g.players[pres].role == RoleLiberal {
		t.Errorf("investigate returned wrong party or leaked Hitler role: %+v", v.Players[hitler])
	}
	if g.players[hitler].investigated != true {
		t.Error("target must be marked investigated")
	}
	g.power = PowerInvestigate
	if g.canTarget(hitler) {
		t.Error("already investigated player must not be targeted again")
	}

	// Policy Peek reshuffles beforehand if <3 left and preserves top-3 order.
	gp := startTestGame(t, 5, 7)
	gp.fascist = 2
	gp.deck = []string{PolicyFascist, PolicyFascist, PolicyFascist, PolicyLiberal}
	gp.discard = []string{PolicyLiberal, PolicyLiberal, PolicyFascist, PolicyLiberal}
	peekPres := gp.president
	gp.elect(t, gp.firstEligible(gp.notHitler))
	gp.mustDo(t, peekPres, "discard", map[string]int{"index": 0})
	gp.mustDo(t, gp.chancellor, "enact", map[string]int{"index": 0})
	if gp.phase != PhasePower || gp.power != PowerPeek {
		t.Fatalf("expected peek power, got %s/%s", gp.phase, gp.power)
	}
	pv := gp.Snapshot(gp.players[peekPres].id, false).(View)
	if len(pv.PeekCards) != 3 {
		t.Fatalf("expected 3 peek cards, got %v", pv.PeekCards)
	}
	otherSeat := (peekPres + 1) % 5
	ov := gp.Snapshot(gp.players[otherSeat].id, false).(View)
	if len(ov.PeekCards) != 0 {
		t.Fatal("other players must not see peek cards")
	}
	beforeOrder := append([]string(nil), gp.deck[:3]...)
	gp.mustDo(t, peekPres, "power", nil)
	for i := range 3 {
		if gp.deck[i] != beforeOrder[i] {
			t.Fatal("policy peek must preserve top-3 deck order")
		}
	}

	// Hitler Chancellor check: safe at 2 Fascist policies, wins at 3+.
	for _, fas := range []int{2, 3} {
		gh := startTestGame(t, 7, 11)
		gh.fascist = fas
		h := 0
		for i, p := range gh.players {
			if p.role == RoleHitler {
				h = i
			}
		}
		if gh.president == h {
			gh.president = (h + 1) % 7
		}
		gh.elect(t, h)
		if gh.IsFinished() != (fas == 3) {
			t.Errorf("hitler elected at %d fascist laws: finished=%v", fas, gh.IsFinished())
		}
		if fas == 2 && gh.players[h].notHitler {
			t.Error("electing Hitler at 2 fascist laws must not set notHitler")
		}
	}

	// Non-Hitler elected at 3+ Fascist laws sets public notHitler flag.
	gn := startTestGame(t, 7, 12)
	gn.fascist = 3
	ch := gn.firstEligible(gn.notHitler)
	gn.elect(t, ch)
	if !gn.players[ch].notHitler {
		t.Error("non-Hitler elected chancellor at 3+ fascist laws must be marked notHitler")
	}

	// Executing Hitler wins for Liberals; executing non-Hitler hides their role.
	ge := startTestGame(t, 5, 13)
	ge.fascist = 3
	h := 0
	for i, p := range ge.players {
		if p.role == RoleHitler {
			h = i
		}
	}
	if ge.president == h {
		ge.president = (h + 1) % 5
	}
	ep := ge.president
	ge.forcePass(t, PolicyFascist)
	ge.mustDo(t, ep, "power", map[string]int{"seat": h})
	if !ge.IsFinished() || ge.winner != PolicyLiberal || ge.winWay != "hitler_executed" {
		t.Fatalf("executing Hitler failed to win: finished=%v winner=%s way=%s", ge.IsFinished(), ge.winner, ge.winWay)
	}
}

func TestVetoPower(t *testing.T) {
	// Blocked before 5 Fascist policies.
	g := startTestGame(t, 7, 15)
	g.fascist = 4
	g.elect(t, g.firstEligible(g.notHitler))
	g.mustDo(t, g.president, "discard", map[string]int{"index": 0})
	if _, err := g.ApplyAction(g.players[g.chancellor].id, game.Action{Type: "veto"}); err == nil {
		t.Fatal("veto must be blocked at 4 fascist laws")
	}

	// Refused veto prevents a second veto request in the same session.
	g2 := startTestGame(t, 7, 16)
	g2.fascist = 5
	g2.elect(t, g2.firstEligible(g2.notHitler))
	g2.mustDo(t, g2.president, "discard", map[string]int{"index": 0})
	g2.mustDo(t, g2.chancellor, "veto", nil)
	g2.mustDo(t, g2.president, "veto_reply", map[string]bool{"yes": false})
	if _, err := g2.ApplyAction(g2.players[g2.chancellor].id, game.Action{Type: "veto"}); err == nil {
		t.Fatal("refused veto must not be requested again in same session")
	}

	// Approved veto when tracker is at 2 triggers Chaos and reshuffles when <3 left.
	g3 := startTestGame(t, 7, 17)
	g3.fascist = 5
	g3.tracker = 2
	g3.deck = []string{PolicyLiberal, PolicyLiberal, PolicyFascist, PolicyLiberal}
	g3.discard = []string{PolicyLiberal, PolicyLiberal}
	g3.elect(t, g3.firstEligible(g3.notHitler))
	g3.mustDo(t, g3.president, "discard", map[string]int{"index": 0})
	g3.mustDo(t, g3.chancellor, "veto", nil)
	g3.mustDo(t, g3.president, "veto_reply", map[string]bool{"yes": true})
	if g3.tracker != 0 || (g3.liberal == 0 && !g3.IsFinished()) {
		t.Fatalf("expected chaos enactment on 3rd tracker tick after veto: tracker=%d lib=%d fas=%d done=%v", g3.tracker, g3.liberal, g3.fascist, g3.IsFinished())
	}
}

func TestChatPolicyMuteAndIsolation(t *testing.T) {
	g := startTestGame(t, 6, 18)
	pres := g.president
	ch := g.firstEligible(g.notHitler)
	g.elect(t, ch)
	other := 0
	for other == pres || other == ch {
		other++
	}
	dead := (other + 1) % 6
	if dead == pres || dead == ch {
		dead = (dead + 1) % 6
	}
	g.players[dead].dead = true

	// President and Chancellor are silenced during Legislative Session.
	for _, s := range []int{pres, ch} {
		id := g.players[s].id
		if len(g.ChatChannels(id, false)) != 0 {
			t.Errorf("seat %d must be muted during %s", s, g.phase)
		}
		if _, err := g.ChatSend(id, false, ChanPublic); err == nil {
			t.Errorf("seat %d must not send chat during %s", s, g.phase)
		}
		if g.ReactionsAllowed(id, false) {
			t.Errorf("seat %d must not send reactions during %s", s, g.phase)
		}
	}
	// Other living players keep public chat and reactions, but cannot read ghost chat.
	otherID := g.players[other].id
	if !g.ReactionsAllowed(otherID, false) || g.ChatVisible(otherID, false, ChanGhost) {
		t.Error("living non-session player chat visibility wrong")
	}
	// Dead players and spectators use ghost chat and cannot react.
	deadID := g.players[dead].id
	if g.ChatChannels(deadID, false)[0].ID != ChanGhost || g.ReactionsAllowed(deadID, false) {
		t.Error("dead player must be isolated to ghost chat without reactions")
	}
	if g.ChatChannels("spec", true)[0].ID != ChanGhost || g.ReactionsAllowed("spec", true) {
		t.Error("spectator must be isolated to ghost chat without reactions")
	}
	// After game ends, everyone sees ghost chat and public chat.
	g.finish(PolicyLiberal, "liberal_policies", "done")
	if !g.ChatVisible(otherID, false, ChanGhost) || !g.ReactionsAllowed(deadID, false) {
		t.Error("after finish, all chat and reactions must be open")
	}
}

func TestRandomSimulationsAndNoLeaks(t *testing.T) {
	wins := map[string]int{}
	for seed := range int64(3000) {
		n := 5 + int(seed%6)
		g := startTestGame(t, n, seed)
		for step := 0; !g.IsFinished(); step++ {
			if step > 4000 {
				t.Fatalf("seed %d did not terminate", seed)
			}
			active := g.ActivePlayerIDs()
			if len(active) == 0 {
				t.Fatalf("seed %d has no active players in %s", seed, g.phase)
			}
			id := active[0]
			act, ok := g.TimeoutAction(id)
			if !ok {
				t.Fatalf("seed %d no timeout action in %s", seed, g.phase)
			}
			if g.phase == PhaseVote {
				yes := g.rng.Intn(3) > 0
				act.Payload = []byte(fmt.Sprintf(`{"yes":%v}`, yes))
			} else if g.phase == PhaseChancellor && g.fascist >= vetoUnlockFrom && !g.noVeto && g.rng.Intn(2) == 0 {
				act = game.Action{Type: "veto"}
			} else if g.phase == PhaseVeto && g.rng.Intn(2) == 0 {
				act.Payload = []byte(`{"yes":true}`)
			}
			if _, err := g.ApplyAction(id, act); err != nil {
				t.Fatalf("seed %d phase %s action %s failed: %v", seed, g.phase, act.Type, err)
			}
			if total := len(g.deck) + len(g.discard) + len(g.hand) + g.liberal + g.fascist; total != 17 {
				t.Fatalf("seed %d law count mismatch: %d", seed, total)
			}
			if !g.IsFinished() && g.phase == PhaseNominate && len(g.deck) < 3 {
				t.Fatalf("seed %d started nominate with only %d deck tiles", seed, len(g.deck))
			}
			if !g.IsFinished() {
				spec := g.Snapshot("watcher", false).(View)
				if len(spec.Hand) != 0 || len(spec.PeekCards) != 0 || len(spec.Seen) != 0 {
					t.Fatalf("seed %d spectator leak", seed)
				}
				for _, r := range spec.History {
					if r.Drawn != nil || r.Passed != nil || r.Peeked != nil || r.InvestigatedParty != "" {
						t.Fatalf("seed %d history leak before end", seed)
					}
				}
				for i, p := range g.players {
					v := g.Snapshot(p.id, false).(View)
					if len(v.Hand) > 0 && !((g.phase == PhasePresident && i == g.president) || ((g.phase == PhaseChancellor || g.phase == PhaseVeto) && i == g.chancellor)) {
						t.Fatalf("seed %d hand leaked to seat %d", seed, i)
					}
					if len(v.PeekCards) > 0 && !(g.phase == PhasePower && g.power == PowerPeek && i == g.president) {
						t.Fatalf("seed %d peek cards leaked to seat %d", seed, i)
					}
				}
			}
		}
		wins[g.winner]++
		if st := g.Standings(); len(st) != n {
			t.Fatalf("seed %d standings len=%d", seed, len(st))
		}
		if stats := g.Stats(); len(stats) != 2 || len(stats[0].Rows) != n {
			t.Fatalf("seed %d stats invalid", seed)
		}
	}
	if wins[PolicyLiberal] == 0 || wins[PolicyFascist] == 0 {
		t.Fatalf("expected both teams to win across 3000 games, got %v", wins)
	}
}
