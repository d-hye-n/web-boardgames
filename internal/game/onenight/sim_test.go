package onenight

import (
	"encoding/json"
	mrand "math/rand"
	"sort"
	"testing"
	"time"

	"webboardgames/internal/game"
)

func randomCards(rng *mrand.Rand, need int, vampires bool) map[string]int {
	var pool []string
	for _, r := range AllRoles {
		if !vampires && r.Pack == PackVampire {
			continue
		}
		for i := 0; i < r.Max; i++ {
			pool = append(pool, r.ID)
		}
	}
	rng.Shuffle(len(pool), func(i, j int) { pool[i], pool[j] = pool[j], pool[i] })
	cards := map[string]int{}
	for _, r := range pool[:need] {
		cards[r]++
	}
	return cards
}

// TestRandomFullGames plays thousands of random games with every role mix,
// random answers and random timeouts, checking invariants and privacy.
func TestRandomFullGames(t *testing.T) {
	games := 3000
	if testing.Short() {
		games = 300
	}
	stats := map[string]int{}
	for gi := 0; gi < games; gi++ {
		rng := mrand.New(mrand.NewSource(int64(gi)))
		n := MinPlayers + rng.Intn(MaxPlayers-MinPlayers+1)
		// Every third game selects extra cards, so a random subset is dealt.
		extra := 0
		if gi%3 == 0 {
			extra = 1 + rng.Intn(5)
			stats["extra-cards"]++
		}
		cards := randomCards(rng, n+3+extra, gi%2 == 0)
		raw, _ := json.Marshal(Options{Cards: cards})
		c := &clock{t: time.Unix(1_700_000_000, 0)}
		g, err := newWithRng(players(n), game.Config{Options: raw}, rng, c.now)
		if err != nil {
			stats["rejected"]++
			continue
		}
		playRandom(t, g, c, rng, gi)
		if g.epic {
			stats["epic"]++
		}
		if g.vampMode {
			stats["vampire mode"]++
		}
		for _, p := range g.players {
			if p.Winner {
				stats["winners"]++
			}
			if p.Dead {
				stats["deaths"]++
			}
		}
		stats["games"]++
	}
	t.Logf("stats: %v", stats)
}

func playRandom(t *testing.T, g *Game, c *clock, rng *mrand.Rand, gi int) {
	t.Helper()
	act := func(seat int, typ string, payload any) {
		raw, _ := json.Marshal(payload)
		_, _ = g.ApplyAction(g.players[seat].ID, game.Action{Type: typ, Payload: raw})
	}
	// Deal: most ready up, sometimes the timer runs out.
	for _, p := range g.players {
		if rng.Intn(5) > 0 {
			act(p.Seat, "ready", nil)
		}
	}
	if g.phase == PhaseDeal {
		c.pass(time.Minute)
		g.OnPhaseTimeout()
	}
	for guard := 0; g.phase == PhaseNight; guard++ {
		if guard > 2000 {
			t.Fatalf("game %d: night never ends", gi)
		}
		checkPrivacy(t, g, gi)
		checkCards(t, g, gi)
		if g.stepIdx >= 0 && !g.plan[g.stepIdx].Dusk {
			for _, s := range g.order {
				if g.players[s].Feared {
					t.Fatalf("game %d: frightened seat %d acts in %v", gi, s, g.plan[g.stepIdx])
				}
			}
		}
		acted := false
		for _, s := range append([]int(nil), g.order...) {
			a := g.acts[s]
			if a == nil || a.done || rng.Intn(6) == 0 {
				continue
			}
			pr := g.prompt(a)
			if pr == nil {
				continue
			}
			acted = true
			switch {
			case pr.Optional && rng.Intn(4) == 0:
				act(s, "night", map[string]any{"choice": "skip"})
			case len(pr.Choices) > 0:
				act(s, "night", map[string]any{"choice": pr.Choices[rng.Intn(len(pr.Choices))].ID})
			case len(pr.Targets) >= pr.Count && pr.Count > 0:
				ts := append([]int(nil), pr.Targets...)
				rng.Shuffle(len(ts), func(i, j int) { ts[i], ts[j] = ts[j], ts[i] })
				act(s, "night", map[string]any{"targets": ts[:pr.Count]})
			default:
				act(s, "night", map[string]any{"choice": "skip"})
			}
			// Bad input never changes anything.
			act(s, "night", map[string]any{"targets": []int{-5, 99}})
		}
		if !acted && g.phase == PhaseNight {
			c.pass(time.Duration(1+rng.Intn(60)) * time.Second)
			if _, d := g.PhaseTimerSpec(); d <= 10*time.Millisecond {
				g.OnPhaseTimeout()
			}
		}
	}
	if g.phase != PhaseDay {
		t.Fatalf("game %d: phase %s after night", gi, g.phase)
	}
	if g.vampMode && !g.marked {
		t.Fatalf("game %d: vampire mode without a mark check", gi)
	}
	checkPrivacy(t, g, gi)
	if rng.Intn(2) == 0 {
		for _, p := range g.players {
			act(p.Seat, "vote_ready", nil)
		}
	}
	if g.phase == PhaseDay {
		c.pass(time.Hour)
		g.OnPhaseTimeout()
	}
	for _, p := range g.players {
		if rng.Intn(8) == 0 {
			continue
		}
		v := rng.Intn(g.n)
		if v == p.Seat {
			v = (v + 1) % g.n
		}
		act(p.Seat, "vote", map[string]int{"target": v})
	}
	if !g.finished {
		c.pass(time.Hour)
		g.OnPhaseTimeout()
	}
	if !g.finished || g.phase != PhaseDone {
		t.Fatalf("game %d: not finished", gi)
	}
	checkCards(t, g, gi)
	snap := g.Snapshot("spectator", false).(Snapshot)
	if len(snap.Results) != g.n || len(snap.Replay) != len(g.beats) {
		t.Fatalf("game %d: results hidden after the end", gi)
	}
	if _, err := json.Marshal(snap); err != nil {
		t.Fatal(err)
	}
	checkReplay(t, g, gi)
}

// checkReplay: the beats start at the deal, end at the final table, and name
// every position they touch.
func checkReplay(t *testing.T, g *Game, gi int) {
	t.Helper()
	b := g.beats
	if b[0].Kind != "deal" || b[len(b)-1].Kind != "end" {
		t.Fatalf("game %d: replay runs from %q to %q", gi, b[0].Kind, b[len(b)-1].Kind)
	}
	for i, c := range b[0].Pos {
		if c != i {
			t.Fatalf("game %d: cards moved before the night: %v", gi, b[0].Pos)
		}
	}
	for _, p := range g.players {
		if b[0].Roles[p.Seat] != p.Dealt {
			t.Fatalf("game %d: seat %d starts as %s, dealt %s", gi, p.Seat, b[0].Roles[p.Seat], p.Dealt)
		}
	}
	last := b[len(b)-1]
	for _, r := range g.results {
		if got := last.Roles[last.Pos[r.Seat]]; got != r.Final {
			t.Fatalf("game %d: seat %d ends the replay as %s, not %s", gi, r.Seat, got, r.Final)
		}
	}
	dead := map[int]bool{}
	for i, x := range b {
		if x.Icon == "" || x.Text == "" {
			t.Fatalf("game %d: beat %d says nothing: %+v", gi, i, x)
		}
		for _, p := range append(append([]int(nil), x.At...), x.Seats...) {
			if p < 0 || p >= len(x.Pos) {
				t.Fatalf("game %d: beat %d points at %d", gi, i, p)
			}
		}
		if x.Kind == "death" {
			for _, s := range x.At {
				dead[s] = true
			}
		}
		// Cards move only where the beat says something was done.
		for p := range x.Pos {
			if i > 0 && x.Pos[p] != b[i-1].Pos[p] && !contains(x.At, p) {
				t.Fatalf("game %d: position %d changed without being named: %+v", gi, p, x)
			}
		}
	}
	for _, p := range g.players {
		if dead[p.Seat] != p.Dead {
			t.Fatalf("game %d: seat %d dead=%v, in the replay %v", gi, p.Seat, p.Dead, dead[p.Seat])
		}
	}
}

// checkCards: positions stay a permutation of the cards.
func checkCards(t *testing.T, g *Game, gi int) {
	seen := append([]int(nil), g.pos...)
	sort.Ints(seen)
	for i, v := range seen {
		if v != i {
			t.Fatalf("game %d: card positions broken %v", gi, g.pos)
		}
	}
}

func checkPrivacy(t *testing.T, g *Game, gi int) {
	spec := g.Snapshot("spectator", false).(Snapshot)
	if spec.MyCard != nil || spec.Prompt != nil || len(spec.Clues) > 0 || spec.MyMark != "" || spec.MyArtifact != "" {
		t.Fatalf("game %d: spectator sees private data", gi)
	}
	if !g.finished && (spec.Results != nil || spec.Replay != nil || spec.Center != nil) {
		t.Fatalf("game %d: results before the end", gi)
	}
	for _, p := range g.players {
		s := g.Snapshot(p.ID, false).(Snapshot)
		if s.MyCard == nil || s.MyCard.ID != p.Dealt {
			t.Fatalf("game %d: seat %d sees the wrong dealt card", gi, p.Seat)
		}
		if len(s.Clues) != len(p.Clues) {
			t.Fatalf("game %d: seat %d clue mismatch", gi, p.Seat)
		}
		a := g.acts[p.Seat]
		acting := g.phase == PhaseNight && a != nil && !a.done
		if s.Prompt != nil && !acting {
			t.Fatalf("game %d: seat %d gets a prompt out of turn", gi, p.Seat)
		}
		if g.phase == PhaseNight && s.MyArtifact != "" {
			t.Fatalf("game %d: artifact shown during the night", gi)
		}
		if !g.finished && s.Results != nil {
			t.Fatalf("game %d: results leak", gi)
		}
		for _, pv := range s.Players {
			if g.phase == PhaseNight && pv.Artifact {
				t.Fatalf("game %d: artifact token shown at night", gi)
			}
		}
	}
}
