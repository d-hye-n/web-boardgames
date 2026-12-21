package onenight

import (
	"encoding/json"
	"fmt"
	mrand "math/rand"
	"strings"
	"testing"
	"time"

	"webboardgames/internal/game"
)

type clock struct{ t time.Time }

func (c *clock) now() time.Time { return c.t }

func (c *clock) pass(d time.Duration) { c.t = c.t.Add(d) }

func players(n int) []game.PlayerInfo {
	out := make([]game.PlayerInfo, n)
	for i := range out {
		out[i] = game.PlayerInfo{ID: fmt.Sprintf("p%d", i), Name: fmt.Sprintf("P%d", i), Seat: i}
	}
	return out
}

// fixed builds a game whose seats hold seatRoles and whose center holds
// center (3 cards), in that order, skipping the shuffle.
func fixed(t *testing.T, seatRoles, center []string) (*Game, *clock) {
	t.Helper()
	all := append(append([]string{}, seatRoles...), center...)
	cards := map[string]int{}
	for _, r := range all {
		cards[r]++
	}
	raw, _ := json.Marshal(Options{Cards: cards})
	c := &clock{t: time.Unix(1_700_000_000, 0)}
	g, err := newWithRng(players(len(seatRoles)), game.Config{Options: raw}, mrand.New(mrand.NewSource(1)), c.now)
	if err != nil {
		t.Fatal(err)
	}
	g.cards = nil
	for _, r := range all {
		g.cards = append(g.cards, Card{Role: r})
	}
	if g.hasSlot {
		g.cards = append(g.cards, Card{Role: RoleWerewolf})
	}
	g.pos = make([]int, len(g.cards))
	for i := range g.pos {
		g.pos[i] = i
	}
	for i, p := range g.players {
		p.Dealt, p.Wake = seatRoles[i], seatRoles[i]
	}
	return g, c
}

func startNight(t *testing.T, g *Game) {
	t.Helper()
	for _, p := range g.players {
		mustAct(t, g, p.Seat, "ready", nil)
	}
}

func mustAct(t *testing.T, g *Game, seat int, typ string, payload any) {
	t.Helper()
	var raw json.RawMessage
	if payload != nil {
		raw, _ = json.Marshal(payload)
	}
	if _, err := g.ApplyAction(g.players[seat].ID, game.Action{Type: typ, Payload: raw}); err != nil {
		t.Fatalf("seat %d %s %v: %v", seat, typ, payload, err)
	}
}

type nightMove struct {
	Choice  string `json:"choice,omitempty"`
	Targets []int  `json:"targets,omitempty"`
}

// untilStep lets steps run out (auto actions) until the named step is current.
func untilStep(t *testing.T, g *Game, c *clock, role string, dop bool) {
	t.Helper()
	for i := 0; i < 80; i++ {
		if g.phase != PhaseNight {
			t.Fatalf("night ended before step %s", role)
		}
		st := g.plan[g.stepIdx]
		if st.Role == role && st.Dop == dop {
			return
		}
		c.pass(time.Minute)
		g.OnPhaseTimeout()
	}
	t.Fatalf("step %s never came", role)
}

// toDay runs the rest of the night with automatic (timed-out) choices.
func toDay(t *testing.T, g *Game, c *clock) {
	t.Helper()
	for i := 0; i < 100 && g.phase == PhaseNight; i++ {
		c.pass(time.Minute)
		g.OnPhaseTimeout()
	}
	if g.phase != PhaseDay {
		t.Fatalf("phase %s, want day", g.phase)
	}
}

func voteAll(t *testing.T, g *Game, c *clock, votes ...int) {
	t.Helper()
	if g.phase == PhaseDay {
		c.pass(time.Hour)
		g.OnPhaseTimeout()
	}
	for s, v := range votes {
		mustAct(t, g, s, "vote", map[string]int{"target": v})
	}
	if !g.finished {
		t.Fatal("game did not finish after every vote")
	}
}

func clueHas(g *Game, seat int, sub string) bool {
	for _, c := range g.players[seat].Clues {
		if strings.Contains(c.Text, sub) {
			return true
		}
	}
	return false
}

func finalRole(g *Game, seat int) string { return g.cardAt(seat).eff() }

func TestBaseSwapsAndVillageWin(t *testing.T) {
	g, c := fixed(t, []string{RoleRobber, RoleWerewolf, RoleTroublemaker, RoleSeer, RoleInsomniac},
		[]string{RoleVillager, RoleWerewolf, RoleTanner})
	startNight(t, g)
	untilStep(t, g, c, RoleWerewolf, false)
	mustAct(t, g, 1, "night", nightMove{Targets: []int{6}})
	if !clueHas(g, 1, "가운데 2번: 🐺 늑대인간") {
		t.Fatal("lone wolf should see the center werewolf")
	}
	untilStep(t, g, c, RoleSeer, false)
	mustAct(t, g, 3, "night", nightMove{Choice: "player"})
	mustAct(t, g, 3, "night", nightMove{Targets: []int{1}})
	if !clueHas(g, 3, "P1: 🐺 늑대인간") {
		t.Fatal("seer should see P1 as werewolf")
	}
	untilStep(t, g, c, RoleRobber, false)
	mustAct(t, g, 0, "night", nightMove{Targets: []int{1}})
	if finalRole(g, 0) != RoleWerewolf || finalRole(g, 1) != RoleRobber {
		t.Fatal("robber swap failed")
	}
	untilStep(t, g, c, RoleTroublemaker, false)
	mustAct(t, g, 2, "night", nightMove{Targets: []int{0, 4}})
	if finalRole(g, 4) != RoleWerewolf || finalRole(g, 0) != RoleInsomniac {
		t.Fatal("troublemaker swap failed")
	}
	untilStep(t, g, c, RoleInsomniac, false)
	if !clueHas(g, 4, "지금 내 카드: 🐺 늑대인간") {
		t.Fatal("insomniac should see they became a werewolf")
	}
	toDay(t, g, c)
	voteAll(t, g, c, 4, 4, 4, 4, 0)
	if !g.players[4].Dead || g.players[0].Dead {
		t.Fatal("only P4 should die")
	}
	for s, p := range g.players {
		if p.Winner != (s != 4) {
			t.Fatalf("seat %d winner=%v (%s)", s, p.Winner, g.winReason)
		}
	}
}

func TestTannerDeathBlocksWolves(t *testing.T) {
	g, c := fixed(t, []string{RoleTanner, RoleWerewolf, RoleVillager}, []string{RoleSeer, RoleRobber, RoleVillager})
	startNight(t, g)
	toDay(t, g, c)
	voteAll(t, g, c, 1, 0, 0)
	if !g.players[0].Dead {
		t.Fatal("tanner should die")
	}
	if !g.players[0].Winner || g.players[1].Winner || g.players[2].Winner {
		t.Fatalf("only the tanner wins: %s", g.winReason)
	}
}

func TestNoWolvesNobodyDiesVillageWins(t *testing.T) {
	g, c := fixed(t, []string{RoleVillager, RoleSeer, RoleVillager}, []string{RoleWerewolf, RoleWerewolf, RoleRobber})
	startNight(t, g)
	toDay(t, g, c)
	voteAll(t, g, c, 1, 2, 0)
	for _, p := range g.players {
		if p.Dead || !p.Winner {
			t.Fatalf("nobody dies and the village wins: %s", g.winReason)
		}
	}
}

func TestDoppelgangerCopiesRobberNowAndInsomniacLater(t *testing.T) {
	g, c := fixed(t, []string{RoleDoppelganger, RoleRobber, RoleWerewolf, RoleInsomniac},
		[]string{RoleVillager, RoleVillager, RoleSeer})
	startNight(t, g)
	untilStep(t, g, c, RoleDoppelganger, false)
	mustAct(t, g, 0, "night", nightMove{Targets: []int{1}})
	if g.players[0].Dop != RoleRobber {
		t.Fatal("doppel should copy robber")
	}
	mustAct(t, g, 0, "night", nightMove{Targets: []int{2}})
	if finalRole(g, 0) != RoleWerewolf || finalRole(g, 2) != RoleRobber {
		t.Fatalf("doppel-robber swap failed: %s %s", finalRole(g, 0), finalRole(g, 2))
	}
	if g.cardAt(2).Role != RoleDoppelganger {
		t.Fatal("seat 2 should hold the doppelganger card")
	}

	g2, c2 := fixed(t, []string{RoleDoppelganger, RoleInsomniac, RoleWerewolf, RoleVillager},
		[]string{RoleVillager, RoleRobber, RoleSeer})
	startNight(t, g2)
	untilStep(t, g2, c2, RoleDoppelganger, false)
	mustAct(t, g2, 0, "night", nightMove{Targets: []int{1}})
	untilStep(t, g2, c2, RoleInsomniac, true)
	if !clueHas(g2, 0, "지금 내 카드: 🥱 불면증환자") {
		t.Fatal("doppel-insomniac sees its own (now insomniac) card in its own step")
	}
}

func TestSentinelShieldBlocksSwapsAndViews(t *testing.T) {
	g, c := fixed(t, []string{RoleSentinel, RoleTroublemaker, RoleWerewolf, RoleVillager},
		[]string{RoleVillager, RoleSeer, RoleRobber})
	startNight(t, g)
	untilStep(t, g, c, RoleSentinel, false)
	mustAct(t, g, 0, "night", nightMove{Targets: []int{2}})
	untilStep(t, g, c, RoleTroublemaker, false)
	if _, err := g.ApplyAction("p1", game.Action{Type: "night", Payload: json.RawMessage(`{"targets":[2,3]}`)}); err == nil {
		t.Fatal("a shielded card must not be swapped")
	}
	if contains(g.prompt(g.acts[1]).Targets, 2) {
		t.Fatal("shielded seat offered as a target")
	}
}

func TestAlphaWitchInvestigatorRevealer(t *testing.T) {
	g, c := fixed(t, []string{RoleAlphaWolf, RoleVillager, RoleInvestigator, RoleWitch, RoleRevealer, RoleTanner},
		[]string{RoleSeer, RoleHunter, RoleRobber})
	if !g.hasSlot {
		t.Fatal("alpha wolf adds the center werewolf slot")
	}
	startNight(t, g)
	untilStep(t, g, c, RoleAlphaWolf, false)
	mustAct(t, g, 0, "night", nightMove{Targets: []int{1}})
	if finalRole(g, 1) != RoleWerewolf || g.cardAt(g.n+3).Role != RoleVillager {
		t.Fatal("alpha should hand the slot werewolf to P1")
	}
	untilStep(t, g, c, RoleInvestigator, false)
	mustAct(t, g, 2, "night", nightMove{Targets: []int{4}})
	if g.acts[2].done {
		t.Fatal("investigator may look again after a village card")
	}
	mustAct(t, g, 2, "night", nightMove{Targets: []int{1}})
	if finalRole(g, 2) != RoleWerewolf {
		t.Fatal("investigator who sees a werewolf becomes one")
	}
	untilStep(t, g, c, RoleWitch, false)
	mustAct(t, g, 3, "night", nightMove{Targets: []int{g.n + 1}})
	mustAct(t, g, 3, "night", nightMove{Targets: []int{5}})
	if finalRole(g, 5) != RoleHunter || g.cardAt(g.n+1).Role != RoleTanner {
		t.Fatal("witch swap failed")
	}
	untilStep(t, g, c, RoleRevealer, false)
	mustAct(t, g, 4, "night", nightMove{Targets: []int{5}})
	if g.faceUp[5] != RoleHunter {
		t.Fatal("revealer leaves a village card face up")
	}
	if g.Snapshot("p0", false).(Snapshot).Players[5].FaceUp != RoleHunter {
		t.Fatal("face-up card is public")
	}
}

func TestRevealerHidesWolfAgain(t *testing.T) {
	g, c := fixed(t, []string{RoleRevealer, RoleWerewolf, RoleVillager}, []string{RoleSeer, RoleVillager, RoleRobber})
	startNight(t, g)
	untilStep(t, g, c, RoleRevealer, false)
	mustAct(t, g, 0, "night", nightMove{Targets: []int{1}})
	if _, ok := g.faceUp[1]; ok {
		t.Fatal("a werewolf is turned back face down")
	}
}

func TestHunterBodyguardPrince(t *testing.T) {
	g, c := fixed(t, []string{RoleHunter, RoleWerewolf, RoleVillager, RoleVillager},
		[]string{RoleSeer, RoleRobber, RoleVillager})
	startNight(t, g)
	toDay(t, g, c)
	voteAll(t, g, c, 1, 0, 0, 0)
	if !g.players[0].Dead || !g.players[1].Dead || g.players[1].DeathCause != "hunter" {
		t.Fatal("hunter should take the werewolf along")
	}
	if !g.players[0].Winner || g.players[1].Winner {
		t.Fatal("village wins")
	}

	g, c = fixed(t, []string{RoleBodyguard, RoleWerewolf, RoleVillager, RoleVillager, RoleVillager},
		[]string{RoleSeer, RoleRobber, RoleTroublemaker})
	startNight(t, g)
	toDay(t, g, c)
	voteAll(t, g, c, 2, 2, 1, 1, 2)
	if g.players[2].Dead || !g.players[1].Dead {
		t.Fatal("bodyguard's pick survives; next highest (the wolf) dies")
	}

	g, c = fixed(t, []string{RolePrince, RoleWerewolf, RoleVillager}, []string{RoleSeer, RoleRobber, RoleVillager})
	startNight(t, g)
	toDay(t, g, c)
	voteAll(t, g, c, 1, 0, 0)
	if g.players[0].Dead {
		t.Fatal("prince survives the vote")
	}
	if !g.players[1].Winner {
		t.Fatal("nobody died: wolves win")
	}
}

func TestCursedTurnsWhenAWolfVotes(t *testing.T) {
	g, c := fixed(t, []string{RoleCursed, RoleWerewolf, RoleVillager, RoleVillager},
		[]string{RoleSeer, RoleRobber, RoleVillager})
	startNight(t, g)
	toDay(t, g, c)
	voteAll(t, g, c, 2, 0, 0, 0)
	if !g.players[0].Dead || g.results[0].Team != TeamWolf {
		t.Fatalf("cursed should become a werewolf: %+v", g.results[0])
	}
	if !g.players[2].Winner || g.players[1].Winner {
		t.Fatalf("a werewolf died: village wins (%s)", g.winReason)
	}
}

func TestMinionAloneAndDreamWolfSeen(t *testing.T) {
	g, c := fixed(t, []string{RoleMinion, RoleVillager, RoleVillager, RoleDreamWolf, RoleWerewolf},
		[]string{RoleSeer, RoleRobber, RoleVillager})
	startNight(t, g)
	untilStep(t, g, c, RoleWerewolf, false)
	if !clueHas(g, 4, "잠자는 늑대인간: P3") {
		t.Fatal("wolves learn the dream wolf")
	}
	if !g.acts[4].done {
		t.Fatal("not a lone wolf when a dream wolf exists")
	}
	untilStep(t, g, c, RoleMinion, false)
	if !clueHas(g, 0, "P3") || !clueHas(g, 0, "P4") {
		t.Fatal("minion sees every werewolf")
	}

	g, c = fixed(t, []string{RoleMinion, RoleVillager, RoleVillager}, []string{RoleWerewolf, RoleWerewolf, RoleSeer})
	startNight(t, g)
	toDay(t, g, c)
	voteAll(t, g, c, 1, 2, 1)
	if !g.players[1].Dead || !g.players[0].Winner || g.players[2].Winner {
		t.Fatalf("lone minion wins when another dies: %s", g.winReason)
	}
}

func TestVillageIdiotRotatesAroundShield(t *testing.T) {
	g, c := fixed(t, []string{RoleVillageIdiot, RoleSentinel, RoleSeer, RoleWerewolf, RoleTanner},
		[]string{RoleVillager, RoleRobber, RoleVillager})
	startNight(t, g)
	untilStep(t, g, c, RoleSentinel, false)
	mustAct(t, g, 1, "night", nightMove{Targets: []int{3}})
	untilStep(t, g, c, RoleVillageIdiot, false)
	mustAct(t, g, 0, "night", nightMove{Choice: "left"})
	if finalRole(g, 1) != RoleSeer || finalRole(g, 2) != RoleTanner || finalRole(g, 4) != RoleSentinel || finalRole(g, 3) != RoleWerewolf {
		t.Fatalf("rotation wrong: %s %s %s %s", finalRole(g, 1), finalRole(g, 2), finalRole(g, 3), finalRole(g, 4))
	}
}

func TestAuraSeerSeesMovers(t *testing.T) {
	g, c := fixed(t, []string{RoleAuraSeer, RoleSeer, RoleRobber, RoleDrunk, RoleWerewolf},
		[]string{RoleVillager, RoleVillager, RoleTanner})
	startNight(t, g)
	untilStep(t, g, c, RoleWerewolf, false)
	mustAct(t, g, 4, "night", nightMove{Choice: "skip"})
	untilStep(t, g, c, RoleSeer, false)
	mustAct(t, g, 1, "night", nightMove{Choice: "skip"})
	untilStep(t, g, c, RoleRobber, false)
	mustAct(t, g, 2, "night", nightMove{Targets: []int{1}})
	untilStep(t, g, c, RoleAuraSeer, false)
	if !clueHas(g, 0, "카드를 보거나 옮긴 사람: P2") || clueHas(g, 0, "P1") {
		t.Fatal("aura seer sees only the robber")
	}
}

func TestStepFloorHidesEmptySteps(t *testing.T) {
	g, c := fixed(t, []string{RoleVillager, RoleWerewolf, RoleVillager}, []string{RoleSeer, RoleRobber, RoleVillager})
	startNight(t, g)
	untilStep(t, g, c, RoleSeer, false)
	if g.phase != PhaseNight || len(g.order) != 0 || !g.waiting {
		t.Fatal("an empty step waits for its floor")
	}
	_, d := g.PhaseTimerSpec()
	if d < stepFloorMin-time.Millisecond || d > stepFloorMax {
		t.Fatalf("empty step lasts the floor, got %v", d)
	}
}

func TestVampireModeDuskMarksAndEpic(t *testing.T) {
	g, c := fixed(t, []string{RoleVampire, RoleWerewolf, RoleCount, RoleVillager, RoleVillager, RoleCupid},
		[]string{RoleSeer, RoleRobber, RoleVillager})
	if !g.vampMode {
		t.Fatal("vampire cards switch on vampire mode")
	}
	startNight(t, g)
	untilStep(t, g, c, RoleVampire, false)
	if len(g.order) != 2 {
		t.Fatalf("vampire and count wake together, got %v", g.order)
	}
	mustAct(t, g, 0, "night", nightMove{Targets: []int{3}})
	mustAct(t, g, 2, "night", nightMove{Targets: []int{3}})
	if g.players[3].Mark != MarkVampire {
		t.Fatal("vampire mark given")
	}
	untilStep(t, g, c, RoleCount, false)
	if contains(g.prompt(g.acts[2]).Targets, 3) {
		t.Fatal("count cannot frighten the new vampire")
	}
	mustAct(t, g, 2, "night", nightMove{Targets: []int{1}})
	untilStep(t, g, c, RoleCupid, false)
	mustAct(t, g, 5, "night", nightMove{Targets: []int{4, 1}})
	if g.players[1].Mark != MarkLove {
		t.Fatal("love replaces fear")
	}
	toDay(t, g, c)
	if g.players[1].Feared {
		t.Fatal("the fear mark was replaced before the check")
	}
	if g.players[3].SeenMark != MarkVampire {
		t.Fatal("the marked player learns they are a vampire")
	}
	voteAll(t, g, c, 1, 3, 1, 1, 3, 4)
	if !g.epic {
		t.Fatal("wolves and vampires among players: epic battle")
	}
	if !g.players[1].Dead || !g.players[3].Dead {
		t.Fatal("top and second both die in the epic battle")
	}
	if !g.players[4].Dead || g.players[4].DeathCause != "love" {
		t.Fatal("the lover dies with the wolf")
	}
	if !g.players[5].Winner || g.players[0].Winner || g.players[1].Winner {
		t.Fatalf("both monsters died: village wins (%s)", g.winReason)
	}
}

func TestFearStopsNightAction(t *testing.T) {
	g, c := fixed(t, []string{RoleCount, RoleSeer, RoleVillager, RoleWerewolf},
		[]string{RoleVillager, RoleRobber, RoleVillager})
	startNight(t, g)
	untilStep(t, g, c, RoleCount, false)
	mustAct(t, g, 0, "night", nightMove{Targets: []int{1}})
	untilStep(t, g, c, RoleSeer, false)
	if len(g.order) != 0 {
		t.Fatal("a frightened seer does not wake")
	}
}

func TestPickpocketGremlinMarksAndDisease(t *testing.T) {
	g, c := fixed(t, []string{RoleDiseased, RolePickpocket, RoleWerewolf, RoleVillager, RoleGremlin},
		[]string{RoleVillager, RoleSeer, RoleRobber})
	startNight(t, g)
	untilStep(t, g, c, RoleDiseased, false)
	mustAct(t, g, 0, "night", nightMove{Choice: "right"})
	untilStep(t, g, c, RolePickpocket, false)
	mustAct(t, g, 1, "night", nightMove{Targets: []int{2}})
	if g.players[2].Mark != MarkDisease || g.players[1].SeenMark != MarkClarity {
		t.Fatal("pickpocket swap wrong")
	}
	untilStep(t, g, c, RoleGremlin, false)
	mustAct(t, g, 4, "night", nightMove{Choice: "marks"})
	mustAct(t, g, 4, "night", nightMove{Targets: []int{2, 3}})
	if g.players[3].Mark != MarkDisease {
		t.Fatal("gremlin mark swap wrong")
	}
	toDay(t, g, c)
	voteAll(t, g, c, 2, 2, 3, 2, 3)
	if !g.players[2].Dead {
		t.Fatal("the wolf dies")
	}
	if g.players[4].Winner || !g.players[0].Winner {
		t.Fatalf("voting the diseased loses even when the village wins (%s)", g.winReason)
	}
}

func TestAssassinAndApprentice(t *testing.T) {
	g, c := fixed(t, []string{RoleAssassin, RoleApprenticeAssassin, RoleWerewolf, RoleVillager},
		[]string{RoleVillager, RoleSeer, RoleRobber})
	startNight(t, g)
	untilStep(t, g, c, RoleAssassin, false)
	mustAct(t, g, 0, "night", nightMove{Targets: []int{3}})
	untilStep(t, g, c, RoleApprenticeAssassin, false)
	if !clueHas(g, 1, "암살자: P0") {
		t.Fatal("apprentice learns the assassin")
	}
	toDay(t, g, c)
	voteAll(t, g, c, 3, 3, 3, 0)
	if !g.players[0].Winner || g.players[1].Winner || !g.players[2].Winner {
		t.Fatalf("assassin wins with the mark holder dead; wolves win too (%s)", g.winReason)
	}
}

func TestTraitorAndMasterAndServant(t *testing.T) {
	g, c := fixed(t, []string{RoleMaster, RoleVampire, RoleServant, RoleInstigator, RoleVillager, RoleVillager},
		[]string{RoleVillager, RoleSeer, RoleRobber})
	startNight(t, g)
	untilStep(t, g, c, RoleVampire, false)
	mustAct(t, g, 0, "night", nightMove{Targets: []int{5}})
	mustAct(t, g, 1, "night", nightMove{Targets: []int{5}})
	untilStep(t, g, c, RoleServant, false)
	if !clueHas(g, 2, "P0") || !clueHas(g, 2, "뱀파이어 표식: P5") || g.players[2].Mark != MarkBat {
		t.Fatal("servant learns the vampires and their mark")
	}
	untilStep(t, g, c, RoleInstigator, false)
	mustAct(t, g, 3, "night", nightMove{Targets: []int{4}})
	toDay(t, g, c)
	voteAll(t, g, c, 4, 0, 0, 0, 0, 0)
	if g.players[0].Dead {
		t.Fatal("a vampire voted the master: immune")
	}
	if g.players[4].Winner {
		t.Fatal("the traitor needs a teammate to die")
	}
	if !g.players[1].Winner || !g.players[2].Winner {
		t.Fatalf("no vampire died: vampire team wins (%s)", g.winReason)
	}
}

func TestApprenticeTannerAndTapperAndSquire(t *testing.T) {
	g, c := fixed(t, []string{RoleApprenticeTanner, RoleTanner, RoleTapper, RoleWerewolf, RoleSquire},
		[]string{RoleVillager, RoleSeer, RoleRobber})
	startNight(t, g)
	untilStep(t, g, c, RoleApprenticeTanner, false)
	if !clueHas(g, 0, "무두장이: P1") {
		t.Fatal("apprentice tanner sees the tanner")
	}
	untilStep(t, g, c, RoleTapper, false)
	mustAct(t, g, 2, "night", nightMove{Choice: "right"})
	if !clueHas(g, 3, "P2님이 어깨를 두드렸습니다") {
		t.Fatal("tapped neighbour learns it")
	}
	untilStep(t, g, c, RoleSquire, false)
	if !clueHas(g, 4, "P3(지금 카드: 🐺 늑대인간)") {
		t.Fatal("squire sees wolves with their cards")
	}
	toDay(t, g, c)
	voteAll(t, g, c, 1, 0, 1, 1, 1)
	if !g.players[0].Winner || !g.players[1].Winner || g.players[3].Winner {
		t.Fatalf("tanner died: tanner and apprentice win, wolves lose (%s)", g.winReason)
	}
}

func TestCopycatBecomesCenterRole(t *testing.T) {
	g, c := fixed(t, []string{RoleCopycat, RoleVillager, RoleWerewolf, RoleVampire},
		[]string{RoleSeer, RoleVillager, RoleRobber})
	startNight(t, g)
	untilStep(t, g, c, RoleCopycat, false)
	mustAct(t, g, 0, "night", nightMove{Targets: []int{g.n}})
	if g.players[0].Wake != RoleSeer || finalRole(g, 0) != RoleSeer {
		t.Fatal("copycat becomes the seer")
	}
	untilStep(t, g, c, RoleSeer, false)
	if len(g.order) != 1 || g.order[0] != 0 {
		t.Fatal("copycat wakes as the seer")
	}
}

func TestCuratorArtifactsChangeRoleAndChat(t *testing.T) {
	g, c := fixed(t, []string{RoleCurator, RoleWerewolf, RoleVillager}, []string{RoleSeer, RoleVillager, RoleRobber})
	startNight(t, g)
	untilStep(t, g, c, RoleCurator, false)
	g.artPool = []string{ArtClaw}
	mustAct(t, g, 0, "night", nightMove{Targets: []int{2}})
	toDay(t, g, c)
	if !clueHas(g, 2, "늑대인간의 발톱") {
		t.Fatal("holder learns the artifact in the morning")
	}
	voteAll(t, g, c, 1, 2, 1)
	if g.results[2].Team != TeamWolf {
		t.Fatal("claw makes a werewolf")
	}

	g, c = fixed(t, []string{RoleCurator, RoleWerewolf, RoleVillager}, []string{RoleSeer, RoleVillager, RoleRobber})
	startNight(t, g)
	untilStep(t, g, c, RoleCurator, false)
	g.artPool = []string{ArtMute}
	mustAct(t, g, 0, "night", nightMove{Targets: []int{2}})
	toDay(t, g, c)
	if _, err := g.ChatSend("p2", false, ""); err == nil {
		t.Fatal("mask of muting silences the holder")
	}
	if _, err := g.ChatSend("p1", false, ""); err != nil {
		t.Fatal("others may talk")
	}
}

func TestShameHidesOthersChat(t *testing.T) {
	g, c := fixed(t, []string{RoleCurator, RoleWerewolf, RoleVillager}, []string{RoleSeer, RoleVillager, RoleRobber})
	startNight(t, g)
	untilStep(t, g, c, RoleCurator, false)
	g.artPool = []string{ArtShame}
	mustAct(t, g, 0, "night", nightMove{Targets: []int{2}})
	toDay(t, g, c)
	ch, err := g.ChatSend("p2", false, "")
	if err != nil || ch != ChanShame {
		t.Fatal("shamed player still talks")
	}
	if g.ChatVisible("p2", false, ChanPublic) || !g.ChatVisible("p1", false, ChanShame) {
		t.Fatal("shamed player cannot read others but is heard")
	}
}

func TestNightChatClosedAndSpectatorsSeparate(t *testing.T) {
	g, _ := fixed(t, []string{RoleVillager, RoleWerewolf, RoleVillager}, []string{RoleSeer, RoleVillager, RoleRobber})
	startNight(t, g)
	if _, err := g.ChatSend("p0", false, ""); err == nil {
		t.Fatal("no talking at night")
	}
	ch, err := g.ChatSend("spec1", true, "")
	if err != nil || ch != ChanSpec {
		t.Fatal("spectators have their own chat")
	}
	if g.ChatVisible("p0", false, ChanSpec) {
		t.Fatal("players never read spectator chat during play")
	}
}

func TestDeckSizeChecked(t *testing.T) {
	raw, _ := json.Marshal(Options{Cards: map[string]int{RoleWerewolf: 2, RoleVillager: 3}})
	if _, err := New(players(3), game.Config{Options: raw}); err == nil {
		t.Fatal("3 players need 6 cards")
	}
	raw, _ = json.Marshal(Options{Cards: map[string]int{RoleWerewolf: 2, RoleVillager: 3, RoleSeer: 1}})
	if _, err := New(players(3), game.Config{Options: raw}); err != nil {
		t.Fatal(err)
	}
}

// More cards than players+3: a random players+3 are used, but the night still
// calls every selected role so a left-out card can't be spotted.
func TestExtraCardsDrawnAtRandom(t *testing.T) {
	cards := map[string]int{RoleWerewolf: 2, RoleSeer: 1, RoleRobber: 1, RoleTroublemaker: 1,
		RoleDrunk: 1, RoleInsomniac: 1, RoleVampire: 1, RoleAlphaWolf: 1}
	raw, _ := json.Marshal(Options{Cards: cards})
	seen := map[string]bool{}
	for seed := int64(0); seed < 200; seed++ {
		g, err := newWithRng(players(3), game.Config{Options: raw}, mrand.New(mrand.NewSource(seed)), time.Now)
		if err != nil {
			t.Fatal(err)
		}
		if len(g.cards) != 3+3+1 {
			t.Fatalf("want 6 cards plus the alpha slot, got %d", len(g.cards))
		}
		for _, c := range g.cards[:6] {
			seen[c.Role] = true
		}
		if !g.vampMode || !g.hasSlot {
			t.Fatal("vampire rules and alpha slot follow the selection")
		}
		steps := map[string]bool{}
		for _, s := range g.plan {
			steps[s.Role] = true
		}
		for _, r := range []string{RoleSeer, RoleRobber, RoleTroublemaker, RoleDrunk, RoleInsomniac} {
			if !steps[r] {
				t.Fatalf("seed %d: %s missing from the night order", seed, r)
			}
		}
	}
	for id := range cards {
		if !seen[id] {
			t.Fatalf("%s never drawn", id)
		}
	}
}
