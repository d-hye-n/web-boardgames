package tabula

import (
	"encoding/json"
	"fmt"
	mrand "math/rand"
	"testing"

	"webboardgames/internal/game"
)

// TestRandomFullGames plays thousands of random games with random role
// toggles, random legal actions and random phase timeouts, checking on every
// step that the game never stalls, never leaks secret information and always
// ends with a winner.
func TestRandomFullGames(t *testing.T) {
	games := 3000
	if testing.Short() {
		games = 300
	}
	var toggles []string
	for _, r := range AllRoles {
		if r.Toggleable {
			toggles = append(toggles, r.ID)
		}
	}
	stats := map[string]int{}
	for i := 0; i < games; i++ {
		rng := mrand.New(mrand.NewSource(int64(i)))
		n := MinPlayers + rng.Intn(MaxPlayers-MinPlayers+1)
		opts := DefaultOptions()
		opts.WolfCount = 1 + rng.Intn(4)
		opts.Roles = map[string]bool{}
		// About a quarter of the 28 toggles; every third game about half, so
		// more roles are on than seats and a random subset is dealt.
		odds := 4
		if i%3 == 0 {
			odds = 2
		}
		for _, id := range toggles {
			opts.Roles[id] = rng.Intn(odds) == 0
		}
		opts.Santa = rng.Intn(3) == 0
		opts.RevealOnDeath = rng.Intn(2) == 0
		opts.FirstNightAttack = rng.Intn(2) == 0
		opts.SeerFirstNight = rng.Intn(2) == 0
		if rng.Intn(2) == 0 {
			opts.VoteMode = "simple"
		}
		raw, _ := json.Marshal(opts)
		g, err := newWithRng(makePlayers(n), game.Config{Options: raw}, rng)
		if err != nil {
			stats["rejected-config"]++
			continue
		}
		stats["win-"+playRandomGame(t, g, rng, i)]++
	}
	t.Logf("results: %v", stats)
	for _, team := range []string{TeamVillage, TeamWolf, TeamSolo} {
		if stats["win-"+team] == 0 {
			t.Errorf("no %s wins in %d random games", team, games)
		}
	}
}

type simMove struct {
	seat int
	act  game.Action
}

func simAction(typ string, payload any) game.Action {
	b, _ := json.Marshal(payload)
	return game.Action{Type: typ, Payload: b}
}

func legalMoves(g *Game, rng *mrand.Rand) []simMove {
	var moves []simMove
	for _, p := range g.players {
		snap := g.Snapshot(p.ID, false).(Snapshot)
		for _, pr := range snap.Prompts {
			pick := func() int {
				if len(pr.Targets) == 0 {
					return -1
				}
				return pr.Targets[rng.Intn(len(pr.Targets))]
			}
			switch pr.Kind {
			case "cupid":
				if len(pr.Targets) >= 2 {
					perm := rng.Perm(len(pr.Targets))
					moves = append(moves, simMove{p.Seat, simAction("cupid_link", map[string]any{"targets": []int{pr.Targets[perm[0]], pr.Targets[perm[1]]}})})
				}
			case "witch":
				poison := -1
				if len(pr.Targets) > 0 && rng.Intn(3) == 0 {
					poison = pick()
				}
				heal := snap.WitchVictim != "" && rng.Intn(2) == 0
				moves = append(moves, simMove{p.Seat, simAction("witch_action", map[string]any{"heal": heal, "poison": poison})})
			case "hunter":
				if t := pick(); t >= 0 {
					moves = append(moves, simMove{p.Seat, simAction("hunter_shoot", map[string]any{"target": t})})
				}
			case "necro":
				t := -1
				if rng.Intn(2) == 0 {
					t = 1
				}
				moves = append(moves, simMove{p.Seat, simAction("night_target", map[string]any{"kind": pr.Kind, "target": t})})
			case "nominate":
				if t := pick(); t >= 0 {
					moves = append(moves, simMove{p.Seat, simAction("nominate", map[string]any{"target": t})})
				}
			case "vote":
				t := pick()
				if rng.Intn(8) == 0 {
					t = -1
				}
				moves = append(moves, simMove{p.Seat, simAction("vote", map[string]any{"target": t})})
			default:
				t := pick()
				if pr.Optional && rng.Intn(3) == 0 {
					t = -1
				}
				if t >= 0 || pr.Optional {
					moves = append(moves, simMove{p.Seat, simAction("night_target", map[string]any{"kind": pr.Kind, "target": t})})
				}
			}
		}
		if snap.WillsOpen && p.Alive && rng.Intn(10) == 0 {
			moves = append(moves, simMove{p.Seat, simAction("set_will", map[string]any{"text": fmt.Sprintf("%s의 유언 %d", p.Name, rng.Intn(100))})})
		}
		if snap.MyTrigger != nil && p.Alive && rng.Intn(10) == 0 {
			moves = append(moves, simMove{p.Seat, simAction("set_trigger", map[string]any{"on": rng.Intn(2) == 0})})
		}
		if g.isVoter(p.Seat) && !g.finished && (g.phase == PhaseDay || g.phase == PhaseDefense) {
			moves = append(moves, simMove{p.Seat, simAction("skip_vote", nil)})
		}
	}
	return moves
}

func playRandomGame(t *testing.T, g *Game, rng *mrand.Rand, idx int) string {
	t.Helper()
	fail := func(format string, a ...any) {
		t.Fatalf("game %d day %d phase %s: %s", idx, g.day, g.phase, fmt.Sprintf(format, a...))
	}
	for step := 0; step < 5000; step++ {
		checkPrivacy(g, fail)
		if g.finished {
			if len(g.winners) == 0 {
				fail("finished without winners (team=%s)", g.winTeam)
			}
			if g.winReason == "" || g.phase != PhaseDone {
				fail("finished without reason/done phase")
			}
			if _, err := g.ApplyAction(g.players[0].ID, simAction("skip_vote", nil)); err == nil {
				fail("action accepted after game end")
			}
			return g.winTeam
		}
		if key, dur := g.PhaseTimerSpec(); key == "" || dur <= 0 {
			fail("unfinished game has no phase timer")
		}
		moves := legalMoves(g, rng)
		if len(moves) > 0 && rng.Intn(6) != 0 {
			m := moves[rng.Intn(len(moves))]
			if _, err := g.ApplyAction(g.players[m.seat].ID, m.act); err != nil {
				fail("prompted action rejected: seat %d (%s) %s %s: %v", m.seat, g.players[m.seat].Role, m.act.Type, m.act.Payload, err)
			}
			continue
		}
		g.OnPhaseTimeout()
	}
	fail("game did not finish in 5000 steps")
	return ""
}

func checkPrivacy(g *Game, fail func(string, ...any)) {
	if g.finished {
		return
	}
	spec := g.Snapshot("spectator", true).(Snapshot)
	if spec.MyRole != nil || len(spec.Clues) > 0 || len(spec.Prompts) > 0 || len(spec.WolfTeamNames) > 0 || spec.WitchVictim != "" || len(spec.WolfPicks) > 0 {
		fail("spectator snapshot leaks private info")
	}
	for _, pv := range spec.Players {
		if pv.Role != "" && !(g.opts.RevealOnDeath && !pv.Alive) && !g.players[pv.Seat].Revealed {
			fail("spectator sees role of seat %d", pv.Seat)
		}
	}
	for _, ch := range []string{ChanWolf, ChanLovers} {
		if g.ChatVisible("spectator", true, ch) {
			fail("spectator can read %s chat", ch)
		}
	}
	if g.ReactionsAllowed("spectator", true) {
		fail("spectator reactions allowed")
	}
	for _, p := range g.players {
		snap := g.Snapshot(p.ID, false).(Snapshot)
		for _, pv := range snap.Players {
			if pv.Role != "" && pv.Seat != p.Seat && !(g.opts.RevealOnDeath && !pv.Alive) && !g.players[pv.Seat].Revealed {
				fail("seat %d sees role of seat %d", p.Seat, pv.Seat)
			}
		}
		if !isWolfTeam(p.Role) && (len(snap.WolfTeamNames) > 0 || len(snap.WolfPicks) > 0) {
			fail("non-wolf seat %d (%s) sees wolf team", p.Seat, p.Role)
		}
		if snap.WitchVictim != "" && p.Role != RoleWitch {
			fail("non-witch sees witch victim")
		}
		if g.isVoter(p.Seat) && g.ChatVisible(p.ID, false, ChanGhost) {
			fail("living or voting seat %d can read ghost chat", p.Seat)
		}
		if p.Seat != g.seatOf(p.ID) || (snap.MyWill != p.Will) {
			fail("seat %d will mismatch", p.Seat)
		}
		if !isWolfTeam(p.Role) && g.ChatVisible(p.ID, false, ChanWolf) {
			fail("non-wolf seat %d can read wolf chat", p.Seat)
		}
		if p.Lover < 0 && g.ChatVisible(p.ID, false, ChanLovers) {
			fail("non-lover seat %d can read lovers chat", p.Seat)
		}
		if p.Alive && !g.isDayChatPhase() {
			for _, ch := range g.ChatChannels(p.ID, false) {
				if ch.ID == ChanPublic {
					fail("public chat open during %s", g.phase)
				}
			}
			if g.ReactionsAllowed(p.ID, false) {
				fail("reactions allowed during %s", g.phase)
			}
		}
		if !p.Alive {
			for _, pr := range snap.Prompts {
				ok := (g.phase == PhaseHunter && pr.Kind == "hunter") ||
					pr.Kind == "necro" ||
					(g.isVoter(p.Seat) && (pr.Kind == "nominate" || pr.Kind == "vote"))
				if !ok {
					fail("dead seat %d got prompt %v", p.Seat, pr)
				}
			}
		}
	}
}

// TestMythoCopyingSeerBothSeersGetResults guards the two-seer case: before the
// fix the copied seer shared one target slot with the original seer.
func TestMythoCopyingSeerBothSeersGetResults(t *testing.T) {
	opts := DefaultOptions()
	opts.WolfCount = 1
	opts.Roles = map[string]bool{RoleSeer: true, RoleMytho: true}
	opts.SeerFirstNight = false
	g := newTestGame(t, []string{RoleWolf, RoleSeer, RoleMytho, RoleVillager, RoleVillager, RoleVillager}, opts)
	g.OnPhaseTimeout() // night 1 -> day 1
	g.afterDeaths(PhaseNight, nil)
	act(t, g, 2, "night_target", map[string]any{"kind": "mytho", "target": 1})
	act(t, g, 1, "night_target", map[string]any{"kind": "seer", "target": 3})
	act(t, g, 0, "night_target", map[string]any{"kind": "wolf", "target": 4})
	if g.players[2].Role != RoleSeer {
		t.Fatalf("mytho should have become seer, got %s", g.players[2].Role)
	}
	g.afterDeaths(PhaseNight, nil) // night 3
	act(t, g, 1, "night_target", map[string]any{"kind": "seer", "target": 3})
	if g.phase != PhaseNight {
		t.Fatal("night must wait for the second seer too")
	}
	act(t, g, 2, "night_target", map[string]any{"kind": "seer", "target": 0})
	act(t, g, 0, "night_target", map[string]any{"kind": "wolf", "target": 5})
	if got := g.players[2].Clues[len(g.players[2].Clues)-1].Text; got != "🌙 유저0님은 [늑대]입니다!" {
		t.Fatalf("copied seer got wrong clue: %q", got)
	}
	if got := g.players[1].Clues[len(g.players[1].Clues)-1].Text; got != "🌙 유저3님은 [인간]입니다." {
		t.Fatalf("original seer lost its result: %q", got)
	}
}

// TestWolvesSeePackPicks checks wolves see each other's night choice.
func TestWolvesSeePackPicks(t *testing.T) {
	opts := DefaultOptions()
	opts.WolfCount = 2
	opts.Roles = map[string]bool{}
	opts.FirstNightAttack = true
	g := newTestGame(t, []string{RoleWolf, RoleWolf, RoleVillager, RoleVillager, RoleVillager, RoleVillager}, opts)
	act(t, g, 0, "night_target", map[string]any{"kind": "wolf", "target": 3})
	snap := g.Snapshot(g.players[1].ID, false).(Snapshot)
	if len(snap.WolfPicks) != 1 || snap.WolfPicks[0].Target != 3 {
		t.Fatalf("wolf 1 should see wolf 0's pick, got %v", snap.WolfPicks)
	}
	if v := g.Snapshot(g.players[2].ID, false).(Snapshot); len(v.WolfPicks) > 0 {
		t.Fatal("villager must not see wolf picks")
	}
}

// TestEveryToggledRoleIsDealt checks the deck contains exactly the toggled
// roles (the minion used to be silently dropped because it is wolf-team).
func TestEveryToggledRoleIsDealt(t *testing.T) {
	for _, r := range AllRoles {
		if !r.Toggleable {
			continue
		}
		opts := DefaultOptions()
		opts.WolfCount = 1
		opts.Roles = map[string]bool{r.ID: true}
		deck, err := buildDeck(9, opts, mrand.New(mrand.NewSource(1)))
		if err != nil {
			t.Fatalf("%s: %v", r.ID, err)
		}
		n := 0
		for _, d := range deck {
			if d == r.ID {
				n++
			}
		}
		if n != r.Count {
			t.Errorf("role %s toggled on: dealt %d, want %d (deck %v)", r.ID, n, r.Count, deck)
		}
	}
}

// TestOwlAddsVoteInSimpleMode: with no runoff, the owl's mark is +1 vote.
func TestOwlAddsVoteInSimpleMode(t *testing.T) {
	opts := DefaultOptions()
	opts.WolfCount = 1
	opts.Roles = map[string]bool{RoleOwl: true}
	opts.VoteMode = "simple"
	g := newTestGame(t, []string{RoleWolf, RoleOwl, RoleVillager, RoleVillager, RoleVillager, RoleVillager}, opts)
	g.OnPhaseTimeout() // night 1 -> day 1
	g.afterDeaths(PhaseNight, nil)
	act(t, g, 1, "night_target", map[string]any{"kind": "owl", "target": 0})
	act(t, g, 0, "night_target", map[string]any{"kind": "wolf", "target": 5})
	if g.phase != PhaseDay || g.owlMarked != 0 {
		t.Fatalf("expected day with owl mark on seat 0, phase=%s mark=%d", g.phase, g.owlMarked)
	}
	g.startVotingPhase()
	// 1 vote for seat 0 vs 1 vote for seat 2 -> owl's extra vote breaks the tie.
	act(t, g, 1, "vote", map[string]any{"target": 0})
	act(t, g, 3, "vote", map[string]any{"target": 2})
	act(t, g, 0, "vote", map[string]any{"target": -1})
	act(t, g, 2, "vote", map[string]any{"target": -1})
	res := act(t, g, 4, "vote", map[string]any{"target": -1})
	if g.players[0].Alive || !res.Finished || g.winTeam != TeamVillage {
		t.Fatalf("owl-marked wolf should be executed, alive=%v finished=%v team=%s", g.players[0].Alive, res.Finished, g.winTeam)
	}
}

// TestLoverDeathLoggedAfterHeadline keeps the dawn headline first.
func TestLoverDeathLoggedAfterHeadline(t *testing.T) {
	opts := DefaultOptions()
	opts.WolfCount = 1
	opts.Roles = map[string]bool{RoleCupid: true}
	g := newTestGame(t, []string{RoleWolf, RoleCupid, RoleVillager, RoleVillager, RoleVillager, RoleVillager}, opts)
	act(t, g, 1, "cupid_link", map[string]any{"targets": []int{2, 3}})
	g.afterDeaths(PhaseNight, nil)
	act(t, g, 0, "night_target", map[string]any{"kind": "wolf", "target": 2})
	n := len(g.publicLog)
	if n < 2 || g.publicLog[n-2].Text != "☀️ 날이 밝았습니다. 간밤의 사망자: 유저2, 유저3" || g.publicLog[n-1].Text != "💔 유저3님이 연인 유저2님을 따라 세상을 떠났습니다." {
		t.Fatalf("unexpected log order: %v", g.publicLog[max(0, n-3):])
	}
}

// TestCandidatesVoteWhenTheyOutnumberOthers: with many tied candidates the
// candidates also vote, so a single voter cannot decide the execution.
func TestCandidatesVoteWhenTheyOutnumberOthers(t *testing.T) {
	opts := DefaultOptions()
	opts.WolfCount = 1
	opts.Roles = map[string]bool{}
	g := newTestGame(t, []string{RoleWolf, RoleVillager, RoleVillager, RoleVillager, RoleVillager, RoleVillager, RoleVillager}, opts)
	g.OnPhaseTimeout() // night 1 -> day 1
	g.startVotingPhase()
	// Six different seats nominated once each -> 6 candidates, 1 outsider.
	for s := 0; s < 7; s++ {
		act(t, g, s, "nominate", map[string]any{"target": (s + 1) % 7})
	}
	if g.phase != PhaseDefense || len(g.candidates) != 7 {
		t.Fatalf("expected all 7 tied as candidates, phase=%s cands=%v", g.phase, g.candidates)
	}
	g.enterRunoffVote()
	for s := 0; s < 7; s++ {
		if !g.canVoteNow(s) {
			t.Fatalf("seat %d should be allowed to vote when candidates outnumber others", s)
		}
	}
	// Two candidates out of seven: candidates sit out as in the original rules.
	g.candidates = []int{0, 1}
	if g.canVoteNow(0) || !g.canVoteNow(2) {
		t.Fatal("with 2 of 7 as candidates, candidates must sit out")
	}
}
