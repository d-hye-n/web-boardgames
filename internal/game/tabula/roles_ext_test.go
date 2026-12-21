package tabula

import (
	"strings"
	"testing"
)

// Tests for the expansion roles (traitor wolf, werecow, fortune teller,
// detector, notary, necromancer, two-faced, portrait, avenger, dead-alive,
// devil, dark seer) and the Santa card.

func night(t *testing.T, g *Game, seat int, kind string, target int) {
	t.Helper()
	act(t, g, seat, "night_target", map[string]any{"kind": kind, "target": target})
}

// endNight finishes the night (and a witch dawn, if any) by timeout.
func endNight(t *testing.T, g *Game) {
	t.Helper()
	for !g.finished && (g.phase == PhaseNight || g.phase == PhaseWitch) {
		g.OnPhaseTimeout()
	}
}

// lynch has every eligible voter vote for target in a simple vote.
func lynch(t *testing.T, g *Game, target int) {
	t.Helper()
	g.setPhase(PhaseVote)
	g.candidates = nil
	g.votes = map[int]int{}
	for _, p := range g.players {
		if g.phase != PhaseVote {
			return
		}
		if !g.canVoteNow(p.Seat) {
			continue
		}
		to := target
		if p.Seat == target {
			to = -1
		}
		act(t, g, p.Seat, "vote", map[string]any{"target": to})
	}
}

func hasLog(g *Game, part string) bool {
	for _, l := range g.publicLog {
		if strings.Contains(l.Text, part) {
			return true
		}
	}
	return false
}

func lastClue(p *Player) string {
	if len(p.Clues) == 0 {
		return ""
	}
	return p.Clues[len(p.Clues)-1].Text
}

func simpleOpts() Options {
	o := DefaultOptions()
	o.WolfCount = 1
	o.Roles = map[string]bool{}
	o.VoteMode = "simple"
	o.FirstNightAttack = true
	return o
}

func contains(xs []int, v int) bool {
	for _, x := range xs {
		if x == v {
			return true
		}
	}
	return false
}

func TestTraitorWolfForcesPackmateKill(t *testing.T) {
	o := simpleOpts()
	o.WolfCount = 2
	g := newTestGame(t, []string{RoleTraitorWolf, RoleWolf, RoleVillager, RoleVillager, RoleVillager, RoleVillager, RoleVillager}, o)
	if _, err := g.ApplyAction(g.players[1].ID, simAction("night_target", map[string]any{"kind": "wolf", "target": 0})); err == nil {
		t.Fatal("a plain wolf may not pick a packmate")
	}
	night(t, g, 0, "wolf", 1)
	night(t, g, 1, "wolf", 2)
	endNight(t, g)
	if g.players[1].Alive || !g.players[2].Alive {
		t.Fatalf("traitor's pick should die instead of the pack's: wolf alive=%v villager alive=%v", g.players[1].Alive, g.players[2].Alive)
	}
}

func TestWerecowKnowsPackLooksWolfAndWinsWithIt(t *testing.T) {
	o := simpleOpts()
	o.Roles = map[string]bool{RoleWerecow: true, RoleSeer: true}
	g := newTestGame(t, []string{RoleWolf, RoleWerecow, RoleSeer, RoleVillager, RoleVillager}, o)
	if !strings.Contains(lastClue(g.players[1]), g.players[0].Name) {
		t.Fatalf("werecow should know the wolves, clues %v", g.players[1].Clues)
	}
	for _, c := range g.players[0].Clues {
		if strings.Contains(c.Text, g.players[1].Name) {
			t.Fatal("wolves must not know the werecow")
		}
	}
	night(t, g, 2, "seer", 1)
	night(t, g, 0, "wolf", 3)
	endNight(t, g)
	if !strings.Contains(lastClue(g.players[2]), "[늑대]") {
		t.Fatalf("seer should see the werecow as a wolf: %q", lastClue(g.players[2]))
	}
	if g.finished {
		t.Fatal("game ended early: werecow must count as human")
	}
	lynch(t, g, 4)
	night(t, g, 0, "wolf", 2)
	endNight(t, g)
	if !g.finished || g.winTeam != TeamWolf || !g.winners[1] {
		t.Fatalf("werecow should share the wolf win: finished=%v team=%s winners=%v", g.finished, g.winTeam, g.winners)
	}
}

func TestFortuneTellerAndDetector(t *testing.T) {
	o := simpleOpts()
	o.Roles = map[string]bool{RoleFortune: true, RoleDetector: true, RoleHamster: true}
	g := newTestGame(t, []string{RoleWolf, RoleFortune, RoleDetector, RoleHamster, RoleVillager, RoleVillager, RoleVillager}, o)
	night(t, g, 1, "seer", 3)
	night(t, g, 0, "wolf", 4)
	endNight(t, g)
	if g.players[3].Alive {
		t.Fatal("fortune teller should kill the hamster it looks at, like the seer")
	}
	if len(g.players[2].Clues) != 0 {
		t.Fatal("detector reads nothing on the first night")
	}
	lynch(t, g, 5)
	night(t, g, 0, "wolf", 6)
	night(t, g, 1, "seer", 0)
	endNight(t, g)
	if got := lastClue(g.players[2]); !strings.Contains(got, "1명") {
		t.Fatalf("detector should count the 1 living evil (the wolf): %q", got)
	}
}

func TestNotaryReadsWillsAndStopsCollecting(t *testing.T) {
	o := simpleOpts()
	o.Roles = map[string]bool{RoleNotary: true}
	g := newTestGame(t, []string{RoleWolf, RoleNotary, RoleVillager, RoleVillager, RoleVillager, RoleVillager}, o)
	act(t, g, 2, "set_will", map[string]any{"text": "범인은 유저0"})
	act(t, g, 1, "set_will", map[string]any{"text": "공증인입니다"})
	night(t, g, 0, "wolf", 2)
	endNight(t, g)
	if hasLog(g, "범인은 유저0") {
		t.Fatal("a will must stay sealed until the notary dies")
	}
	lynch(t, g, 1)
	if !hasLog(g, "공증인이었습니다") || !hasLog(g, "범인은 유저0") || !hasLog(g, "공증인입니다") {
		t.Fatalf("notary's death should read every sealed will, log %v", g.publicLog)
	}
	if !g.players[1].Revealed {
		t.Fatal("notary reveals itself on death")
	}
	if _, err := g.ApplyAction(g.players[3].ID, simAction("set_will", map[string]any{"text": "늦은 유언"})); err == nil {
		t.Fatal("no wills after the notary is gone")
	}
}

func TestNecromancerRevivesOnceEvenWhenDead(t *testing.T) {
	o := simpleOpts()
	o.Roles = map[string]bool{RoleNecro: true}
	g := newTestGame(t, []string{RoleWolf, RoleNecro, RoleVillager, RoleVillager, RoleVillager, RoleVillager, RoleVillager}, o)
	// Night 1: the necromancer itself is bitten and cannot raise itself.
	night(t, g, 0, "wolf", 1)
	night(t, g, 1, "necro", 1)
	endNight(t, g)
	if g.players[1].Alive || g.players[1].PowerUsed {
		t.Fatal("necromancer cannot raise itself; the power stays")
	}
	lynch(t, g, 6)
	// Night 2: from the grave, raise tonight's victim.
	night(t, g, 0, "wolf", 2)
	night(t, g, 1, "necro", 1)
	endNight(t, g)
	if !g.players[2].Alive || !g.players[1].PowerUsed || !hasLog(g, "좀비") {
		t.Fatalf("victim should rise as a zombie: alive=%v used=%v", g.players[2].Alive, g.players[1].PowerUsed)
	}
	for _, pr := range g.buildPrompts(g.players[1]) {
		if pr.Kind == "necro" {
			t.Fatal("power is spent; no more necro prompt")
		}
	}
}

func TestTwoFacedKillIgnoresBodyguard(t *testing.T) {
	o := simpleOpts()
	o.FirstNightAttack = false
	o.Roles = map[string]bool{RoleTwoFaced: true, RoleBodyguard: true}
	g := newTestGame(t, []string{RoleWolf, RoleTwoFaced, RoleBodyguard, RoleVillager, RoleVillager, RoleVillager, RoleVillager}, o)
	for _, pr := range g.buildPrompts(g.players[1]) {
		if pr.Kind == "twofaced" {
			t.Fatal("the two-faced acts from night 2")
		}
	}
	endNight(t, g)
	lynch(t, g, 6)
	night(t, g, 2, "guard", 3)
	night(t, g, 1, "twofaced", 3)
	night(t, g, 0, "wolf", 4)
	endNight(t, g)
	if g.players[3].Alive || g.players[3].DeathCause != "twofaced" {
		t.Fatalf("two-faced kill goes through the guard: alive=%v cause=%s", g.players[3].Alive, g.players[3].DeathCause)
	}
	if !g.players[1].PowerUsed {
		t.Fatal("power is one-shot")
	}
}

func TestPortraitHandsDeathToHolder(t *testing.T) {
	o := simpleOpts()
	o.FirstNightAttack = false
	o.Roles = map[string]bool{RolePortrait: true}
	g := newTestGame(t, []string{RoleWolf, RolePortrait, RoleVillager, RoleVillager, RoleVillager, RoleVillager}, o)
	night(t, g, 1, "portrait", 3)
	endNight(t, g)
	if g.portraitHolder != 3 {
		t.Fatalf("portrait holder = %d, want 3", g.portraitHolder)
	}
	lynch(t, g, 1)
	if !g.players[1].Alive || g.players[3].Alive || !g.players[1].Revealed {
		t.Fatalf("holder should die instead: portrait alive=%v holder alive=%v", g.players[1].Alive, g.players[3].Alive)
	}
	if g.lastLynched != -1 {
		t.Fatal("nobody was executed for the medium to read")
	}
	// Spent: the next death is the owner's own.
	night(t, g, 0, "wolf", 1)
	endNight(t, g)
	if g.players[1].Alive {
		t.Fatal("the portrait works once")
	}
}

func TestAvengerSkullPassesAndTakesHolder(t *testing.T) {
	o := simpleOpts()
	o.FirstNightAttack = false
	o.Roles = map[string]bool{RoleAvenger: true}
	g := newTestGame(t, []string{RoleWolf, RoleAvenger, RoleVillager, RoleVillager, RoleVillager, RoleVillager, RoleVillager}, o)
	night(t, g, 1, "skull", 2)
	endNight(t, g)
	lynch(t, g, 6)
	if !contains(g.pendingNightSeats(), 2) {
		t.Fatal("skull holder owes a pass")
	}
	night(t, g, 2, "skull", 3)
	night(t, g, 0, "wolf", 4)
	endNight(t, g)
	if g.skullHolder != 3 {
		t.Fatalf("skull holder = %d, want 3", g.skullHolder)
	}
	lynch(t, g, 1)
	if g.players[3].Alive || !g.players[1].Revealed {
		t.Fatal("avenger's death should take the skull holder too")
	}
}

func TestAvengerCanHoldBack(t *testing.T) {
	o := simpleOpts()
	o.FirstNightAttack = false
	o.Roles = map[string]bool{RoleAvenger: true}
	g := newTestGame(t, []string{RoleWolf, RoleAvenger, RoleVillager, RoleVillager, RoleVillager, RoleVillager}, o)
	night(t, g, 1, "skull", 2)
	endNight(t, g)
	act(t, g, 1, "set_trigger", map[string]any{"on": false})
	lynch(t, g, 1)
	if !g.players[2].Alive || g.players[1].Revealed {
		t.Fatal("with the trigger off the avenger dies quietly")
	}
}

func TestDeadAliveKeepsVotingAndCountsDead(t *testing.T) {
	o := simpleOpts()
	o.Roles = map[string]bool{RoleDeadAlive: true}
	g := newTestGame(t, []string{RoleWolf, RoleDeadAlive, RoleVillager, RoleVillager, RoleVillager}, o)
	night(t, g, 0, "wolf", 1)
	endNight(t, g)
	if !g.players[1].Revealed || !g.isVoter(1) {
		t.Fatal("bitten dead-alive is revealed and keeps voting")
	}
	chans := g.ChatChannels(g.players[1].ID, false)
	if len(chans) != 1 || chans[0].ID != ChanPublic {
		t.Fatalf("dead-alive talks in public by day, got %v", chans)
	}
	if g.ChatVisible(g.players[1].ID, false, ChanGhost) {
		t.Fatal("dead-alive must not read the ghosts")
	}
	lynch(t, g, 2) // the dead-alive's vote is counted here
	if g.players[2].Alive {
		t.Fatal("lynch failed")
	}

	// Alive: wolf, dead-alive, one villager -> the dead-alive never counted,
	// so 1 wolf vs 1 villager is already a wolf win.
	g2 := newTestGame(t, []string{RoleWolf, RoleDeadAlive, RoleVillager, RoleVillager, RoleVillager}, o)
	night(t, g2, 0, "wolf", 2)
	endNight(t, g2)
	lynch(t, g2, 3)
	if !g2.finished || g2.winTeam != TeamWolf {
		t.Fatalf("dead-alive counts as dead from the start: finished=%v team=%s", g2.finished, g2.winTeam)
	}
}

func TestDevilWinsOnlyAfterBeingBitten(t *testing.T) {
	o := simpleOpts()
	o.Roles = map[string]bool{RoleDevil: true, RoleSeer: true}
	g := newTestGame(t, []string{RoleWolf, RoleDevil, RoleSeer, RoleVillager, RoleVillager, RoleVillager, RoleVillager}, o)
	night(t, g, 0, "wolf", 1)
	night(t, g, 2, "seer", 1)
	endNight(t, g)
	if !g.players[1].Alive || !g.players[1].DevilMarked {
		t.Fatal("devil survives the bite and is marked")
	}
	if !strings.Contains(lastClue(g.players[2]), "[늑대]") {
		t.Fatal("devil looks like a wolf")
	}
	lynch(t, g, 1)
	if !g.finished || g.winTeam != TeamSolo || !g.winners[1] || len(g.winners) != 1 {
		t.Fatalf("bitten devil wins on the gallows: finished=%v team=%s winners=%v", g.finished, g.winTeam, g.winners)
	}

	g2 := newTestGame(t, []string{RoleWolf, RoleDevil, RoleSeer, RoleVillager, RoleVillager, RoleVillager, RoleVillager}, o)
	night(t, g2, 0, "wolf", 3)
	endNight(t, g2)
	lynch(t, g2, 1)
	if g2.finished || g2.players[1].Alive {
		t.Fatal("unbitten devil just dies on the gallows")
	}
}

func TestDarkSeerWinsLastTwoOrWithVillageWhenDead(t *testing.T) {
	o := simpleOpts()
	o.Roles = map[string]bool{RoleDarkSeer: true}
	g := newTestGame(t, []string{RoleWolf, RoleDarkSeer, RoleVillager, RoleVillager, RoleVillager}, o)
	night(t, g, 1, "dark", 0)
	night(t, g, 0, "wolf", 2)
	endNight(t, g)
	if !strings.Contains(lastClue(g.players[1]), "[늑대]") {
		t.Fatal("dark seer reads wolves")
	}
	lynch(t, g, 3)
	night(t, g, 0, "wolf", 4)
	endNight(t, g)
	if !g.finished || g.winTeam != TeamSolo || !g.winners[1] {
		t.Fatalf("dark seer wins with 2 left: finished=%v team=%s winners=%v", g.finished, g.winTeam, g.winners)
	}

	g2 := newTestGame(t, []string{RoleWolf, RoleDarkSeer, RoleVillager, RoleVillager, RoleVillager}, o)
	night(t, g2, 0, "wolf", 1)
	endNight(t, g2)
	lynch(t, g2, 0)
	if !g2.finished || g2.winTeam != TeamVillage || !g2.winners[1] {
		t.Fatalf("dead dark seer shares the village win: team=%s winners=%v", g2.winTeam, g2.winners)
	}
}

func TestSantaCardChecksAndPassesLeft(t *testing.T) {
	o := simpleOpts()
	o.FirstNightAttack = false
	o.Santa = true
	o.Roles = map[string]bool{RoleSeer: true}
	g := newTestGame(t, []string{RoleWolf, RoleSeer, RoleVillager, RoleVillager, RoleVillager, RoleVillager}, o)
	g.santaHolder = 2
	night(t, g, 2, "santa", 1)
	endNight(t, g)
	if !strings.Contains(lastClue(g.players[2]), "나쁜 아이") {
		t.Fatalf("the seer gets no present: %q", lastClue(g.players[2]))
	}
	lynch(t, g, 3) // the holder's left neighbour dies, so the card skips to seat 4
	if g.santaHolder != 4 {
		t.Fatalf("santa holder = %d, want 4", g.santaHolder)
	}
	night(t, g, 4, "santa", 5)
	night(t, g, 0, "wolf", 5)
	night(t, g, 1, "seer", 5)
	endNight(t, g)
	if !strings.Contains(lastClue(g.players[4]), "착한 아이") {
		t.Fatalf("a villager is nice: %q", lastClue(g.players[4]))
	}
}
