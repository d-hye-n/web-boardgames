package tabula

import (
	"encoding/json"
	"fmt"
	mrand "math/rand"
	"testing"

	"webboardgames/internal/game"
)

func makePlayers(n int) []game.PlayerInfo {
	out := make([]game.PlayerInfo, n)
	for i := 0; i < n; i++ {
		out[i] = game.PlayerInfo{ID: fmt.Sprintf("p%d", i), Name: fmt.Sprintf("유저%d", i), Seat: i}
	}
	return out
}

func newTestGame(t *testing.T, roles []string, opts Options) *Game {
	t.Helper()
	raw, err := json.Marshal(opts)
	if err != nil {
		t.Fatal(err)
	}
	players := makePlayers(len(roles))
	g, err := newWithRng(players, game.Config{Options: raw}, mrand.New(mrand.NewSource(42)))
	if err != nil {
		t.Fatal(err)
	}
	for i, r := range roles {
		g.players[i].Role = r
		g.players[i].InitialRole = r
		g.players[i].ElderShield = r == RoleElder
		g.players[i].WitchHealLeft = r == RoleWitch
		g.players[i].WitchPoisLeft = r == RoleWitch
		g.players[i].Clues = nil
	}
	g.seedInitialClues()
	return g
}

func act(t *testing.T, g *Game, seat int, typ string, payload any) game.ActionResult {
	t.Helper()
	b, _ := json.Marshal(payload)
	res, err := g.ApplyAction(g.players[seat].ID, game.Action{Type: typ, Payload: b})
	if err != nil {
		t.Fatalf("action %s by seat %d (%s) failed: %v", typ, seat, g.players[seat].Role, err)
	}
	return res
}

func TestBuildDeckValidation(t *testing.T) {
	opts := DefaultOptions()
	opts.WolfCount = 3
	rng := mrand.New(mrand.NewSource(1))
	if _, err := buildDeck(6, opts, rng); err == nil {
		t.Fatal("expected error when wolves are half of players")
	}
	opts = DefaultOptions()
	opts.WolfCount = 1
	opts.Roles = map[string]bool{
		RoleSeer: true, RoleMedium: true, RoleBodyguard: true, RoleMason: true, RoleOwl: true,
	}
	// 6 special seats for 4 places: a random subset is dealt, masons together.
	seen := map[string]bool{}
	for i := 0; i < 200; i++ {
		deck, err := buildDeck(5, opts, rng)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(deck) != 5 {
			t.Fatalf("expected 5 cards, got %d", len(deck))
		}
		count := map[string]int{}
		for _, r := range deck {
			count[r]++
			seen[r] = true
		}
		if count[RoleWolf] != 1 {
			t.Fatalf("wolves are always dealt: %v", deck)
		}
		if count[RoleMason] != 0 && count[RoleMason] != 2 {
			t.Fatalf("masons come as a pair: %v", deck)
		}
	}
	for id := range opts.Roles {
		if !seen[id] {
			t.Fatalf("%s never dealt in 200 draws", id)
		}
	}
	opts.Roles[RoleOwl] = false
	opts.Roles[RoleMason] = false
	deck, err := buildDeck(5, opts, rng)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(deck) != 5 {
		t.Fatalf("expected 5 cards, got %d", len(deck))
	}
}

func TestSeerKillsHamsterAndHamsterSurvivesWolves(t *testing.T) {
	opts := DefaultOptions()
	opts.WolfCount = 1
	opts.Roles = map[string]bool{RoleSeer: true, RoleHamster: true}
	opts.FirstNightAttack = true
	opts.SeerFirstNight = true
	opts.RevealOnDeath = false

	g := newTestGame(t, []string{RoleWolf, RoleSeer, RoleHamster, RoleVillager, RoleVillager}, opts)
	// Wolf attacks hamster (seat 2) -> hamster is immune.
	act(t, g, 0, "night_target", map[string]any{"kind": "wolf", "target": 2})
	// Seer checks hamster (seat 2) -> hamster DIES!
	act(t, g, 1, "night_target", map[string]any{"kind": "seer", "target": 2})

	if g.players[2].Alive {
		t.Fatal("expected hamster to die when investigated by seer")
	}
	if g.phase != PhaseDay {
		t.Fatalf("expected day phase, got %s", g.phase)
	}
	// Seer should see "인간".
	if len(g.players[1].Clues) == 0 {
		t.Fatal("expected seer clue")
	}
}

func TestHamsterImmuneToWolfAndStealsWin(t *testing.T) {
	opts := DefaultOptions()
	opts.WolfCount = 1
	opts.Roles = map[string]bool{RoleHamster: true}
	opts.FirstNightAttack = true

	g := newTestGame(t, []string{RoleWolf, RoleHamster, RoleVillager, RoleVillager, RoleVillager}, opts)
	act(t, g, 0, "night_target", map[string]any{"kind": "wolf", "target": 1})
	if !g.players[1].Alive {
		t.Fatal("hamster must survive wolf attack")
	}
	// Lynch wolf -> hamster alive steals solo win!
	g.startVotingPhase()
	act(t, g, 1, "nominate", map[string]any{"target": 0})
	act(t, g, 2, "nominate", map[string]any{"target": 0})
	act(t, g, 3, "nominate", map[string]any{"target": 0})
	act(t, g, 4, "nominate", map[string]any{"target": 0})
	act(t, g, 0, "nominate", map[string]any{"target": 1})
	g.enterRunoffVote()
	// Candidates are 0 and 1; seats 2,3,4 vote for 0 (wolf).
	act(t, g, 2, "vote", map[string]any{"target": 0})
	act(t, g, 3, "vote", map[string]any{"target": 0})
	res := act(t, g, 4, "vote", map[string]any{"target": 0})
	if !res.Finished || g.winTeam != TeamSolo || !g.winners[1] {
		t.Fatalf("expected hamster solo win, got finished=%v team=%s winners=%v", res.Finished, g.winTeam, g.winners)
	}
}

func TestBodyguardWitchElderAndLovers(t *testing.T) {
	opts := DefaultOptions()
	opts.WolfCount = 1
	opts.Roles = map[string]bool{RoleBodyguard: true, RoleWitch: true, RoleElder: true, RoleCupid: true}
	opts.FirstNightAttack = false

	g := newTestGame(t, []string{RoleWolf, RoleBodyguard, RoleWitch, RoleElder, RoleCupid, RoleVillager}, opts)
	// Night 1: Cupid links Elder (3) and Villager (5).
	act(t, g, 4, "cupid_link", map[string]any{"targets": []int{3, 5}})
	if g.phase != PhaseDay {
		t.Fatalf("expected day 1, got %s", g.phase)
	}
	// Move to Night 2.
	g.afterDeaths(PhaseNight, nil)
	if g.day != 2 || g.phase != PhaseNight {
		t.Fatalf("expected night 2, got day=%d phase=%s", g.day, g.phase)
	}
	// Wolf attacks Elder (3); bodyguard guards Villager (5).
	act(t, g, 0, "night_target", map[string]any{"kind": "wolf", "target": 3})
	act(t, g, 1, "night_target", map[string]any{"kind": "guard", "target": 5})
	// Witch phase triggers! Skip heal & poison.
	if g.phase != PhaseWitch {
		t.Fatalf("expected witch phase, got %s", g.phase)
	}
	act(t, g, 2, "witch_action", map[string]any{"heal": false, "poison": -1})
	// The dawn phase must not end early when the witch acts (that would leak her role).
	if g.phase != PhaseWitch {
		t.Fatalf("dawn phase ended early after witch action: %s", g.phase)
	}
	g.OnPhaseTimeout()
	// Elder shield absorbs first wolf attack!
	if !g.players[3].Alive || g.players[3].ElderShield {
		t.Fatalf("expected elder alive with broken shield, alive=%v shield=%v", g.players[3].Alive, g.players[3].ElderShield)
	}
	// Night 3: wolf attacks Elder (3) again, guard must not repeat seat 5.
	g.afterDeaths(PhaseNight, nil)
	if _, err := g.ApplyAction(g.players[1].ID, game.Action{Type: "night_target", Payload: json.RawMessage(`{"kind":"guard","target":5}`)}); err == nil {
		t.Fatal("bodyguard must not guard same player twice in a row")
	}
	act(t, g, 0, "night_target", map[string]any{"kind": "wolf", "target": 3})
	act(t, g, 1, "night_target", map[string]any{"kind": "guard", "target": 2})
	act(t, g, 2, "witch_action", map[string]any{"heal": false, "poison": -1})
	g.OnPhaseTimeout()
	// Elder dies -> Lover (5) cascades!
	if g.players[3].Alive || g.players[5].Alive {
		t.Fatalf("expected elder and lover both dead, elder=%v lover=%v", g.players[3].Alive, g.players[5].Alive)
	}
}

func TestTannerWinsOnLynchAndHunterShoots(t *testing.T) {
	opts := DefaultOptions()
	opts.WolfCount = 1
	opts.Roles = map[string]bool{RoleTanner: true, RoleHunter: true}
	opts.VoteMode = "simple"

	g := newTestGame(t, []string{RoleWolf, RoleTanner, RoleHunter, RoleVillager, RoleVillager}, opts)
	g.setPhase(PhaseVote)
	// Everyone votes out Tanner (1).
	act(t, g, 0, "vote", map[string]any{"target": 1})
	act(t, g, 1, "vote", map[string]any{"target": 0})
	act(t, g, 2, "vote", map[string]any{"target": 1})
	act(t, g, 3, "vote", map[string]any{"target": 1})
	res := act(t, g, 4, "vote", map[string]any{"target": 1})
	if !res.Finished || g.winTeam != TeamSolo || !g.winners[1] {
		t.Fatalf("expected tanner win, got %+v %s", res, g.winTeam)
	}

	// Now test hunter revenge shot on night kill.
	opts2 := DefaultOptions()
	opts2.WolfCount = 1
	opts2.Roles = map[string]bool{RoleHunter: true}
	opts2.FirstNightAttack = true
	g2 := newTestGame(t, []string{RoleWolf, RoleHunter, RoleVillager, RoleVillager, RoleVillager}, opts2)
	act(t, g2, 0, "night_target", map[string]any{"kind": "wolf", "target": 1})
	if g2.phase != PhaseHunter {
		t.Fatalf("expected hunter phase, got %s", g2.phase)
	}
	res2 := act(t, g2, 1, "hunter_shoot", map[string]any{"target": 0})
	if !res2.Finished || g2.winTeam != TeamVillage {
		t.Fatalf("expected village win after hunter shoots last wolf, got finished=%v team=%s", res2.Finished, g2.winTeam)
	}
}

func TestSpectatorPrivacyAndChatChannels(t *testing.T) {
	opts := DefaultOptions()
	opts.WolfCount = 1
	opts.Roles = map[string]bool{RoleSeer: true, RoleCupid: true}
	g := newTestGame(t, []string{RoleWolf, RoleSeer, RoleCupid, RoleVillager, RoleVillager}, opts)

	// Night 1: wolf can send wolf chat, villager cannot, spectator gets ghost chat only.
	if ch, err := g.ChatSend(g.players[0].ID, false, ""); err != nil || ch != ChanWolf {
		t.Fatalf("expected wolf channel, got %q %v", ch, err)
	}
	if _, err := g.ChatSend(g.players[3].ID, false, ""); err == nil {
		t.Fatal("villager must not chat at night")
	}
	if ch, err := g.ChatSend("spec_1", true, ""); err != nil || ch != ChanGhost {
		t.Fatalf("expected ghost channel for spectator, got %q %v", ch, err)
	}
	if g.ChatVisible("spec_1", true, ChanWolf) {
		t.Fatal("spectator must NOT see wolf chat")
	}
	if g.ChatVisible(g.players[3].ID, false, ChanGhost) {
		t.Fatal("living villager must NOT see ghost chat")
	}
	if g.ReactionsAllowed(g.players[0].ID, false) {
		t.Fatal("reactions must be blocked at night")
	}
	if g.ReactionsAllowed("spec_1", true) {
		t.Fatal("spectator reactions must be blocked during game")
	}

	specSnap := g.Snapshot("spec_1", false).(Snapshot)
	if specSnap.MyRole != nil || len(specSnap.Clues) > 0 || len(specSnap.WolfTeamNames) > 0 {
		t.Fatal("spectator snapshot must not leak secrets")
	}
	for _, pv := range specSnap.Players {
		if pv.Role != "" {
			t.Fatalf("spectator snapshot leaked role for seat %d: %s", pv.Seat, pv.Role)
		}
	}
}

func TestStealthWolfShamanWolfAndMytho(t *testing.T) {
	opts := DefaultOptions()
	opts.WolfCount = 2
	opts.Roles = map[string]bool{RoleStealthWolf: true, RoleShamanWolf: true, RoleSeer: true, RoleMytho: true}
	opts.FirstNightAttack = false
	opts.SeerFirstNight = true

	g := newTestGame(t, []string{RoleStealthWolf, RoleShamanWolf, RoleSeer, RoleMytho, RoleVillager, RoleVillager}, opts)
	// Seer checks stealth wolf (0) -> must appear human!
	act(t, g, 2, "night_target", map[string]any{"kind": "seer", "target": 0})
	// Shaman wolf peeks Seer (2) -> sees exact role!
	act(t, g, 1, "night_target", map[string]any{"kind": "shaman", "target": 2})

	if len(g.players[2].Clues) == 0 || g.players[2].Clues[0].Text != "🌙 유저0님은 [인간]입니다." {
		t.Fatalf("stealth wolf should appear human to seer, got %+v", g.players[2].Clues)
	}
	if len(g.players[1].Clues) == 0 {
		t.Fatal("expected shaman clue")
	}

	// Night 2: Mytho copies Stealth Wolf (0) -> becomes Wolf!
	g.afterDeaths(PhaseNight, nil)
	act(t, g, 0, "night_target", map[string]any{"kind": "wolf", "target": 4})
	act(t, g, 1, "night_target", map[string]any{"kind": "wolf", "target": 4})
	act(t, g, 1, "night_target", map[string]any{"kind": "shaman", "target": 5})
	act(t, g, 2, "night_target", map[string]any{"kind": "seer", "target": 1}) // shaman appears wolf
	act(t, g, 3, "night_target", map[string]any{"kind": "mytho", "target": 0})

	if g.players[3].Role != RoleWolf {
		t.Fatalf("expected mytho to become wolf after copying stealth wolf, got %s", g.players[3].Role)
	}
}

// A witch that was switched on but not dealt still gets the dawn phase, so its
// absence can't be read off the night; wills stay open for an undealt notary.
func TestUndealtWitchKeepsDawn(t *testing.T) {
	opts := DefaultOptions()
	opts.WolfCount = 1
	opts.FirstNightAttack = true
	opts.Roles = map[string]bool{RoleWitch: true, RoleNotary: true}
	g := newTestGame(t, []string{RoleWolf, RoleVillager, RoleVillager, RoleVillager, RoleVillager}, opts)
	if !g.willsOpen() {
		t.Fatal("wills must stay open while the notary may be in play")
	}
	act(t, g, 0, "night_target", map[string]any{"kind": "wolf", "target": 1})
	if g.phase != PhaseWitch {
		t.Fatalf("expected the dawn phase without a dealt witch, got %s", g.phase)
	}
	g.OnPhaseTimeout()
	if g.players[1].Alive {
		t.Fatal("wolf attack should land")
	}
}
