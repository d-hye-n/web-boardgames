package seti

import (
	"encoding/json"
	"fmt"
	mrand "math/rand"
	"slices"
	"strings"
	"testing"

	"webboardgames/internal/game"
)

func infos(n int) []game.PlayerInfo {
	var out []game.PlayerInfo
	for i := range n {
		out = append(out, game.PlayerInfo{ID: fmt.Sprintf("p%d", i), Name: fmt.Sprintf("P%d", i), Seat: i})
	}
	return out
}

func start(t *testing.T, n int, seed int64, options string) *Game {
	t.Helper()
	g, err := newWithSeed(infos(n), seed, json.RawMessage(options))
	if err != nil {
		t.Fatal(err)
	}
	return g
}

func send(g *Game, p int, id string) error {
	raw, _ := json.Marshal(choice{id})
	_, err := g.ApplyAction(g.P[p].ID, game.Action{Type: "choose", Payload: raw})
	return err
}

// ready is a two-player game past its first question, with a player to move.
func ready(t *testing.T) (*Game, int) {
	t.Helper()
	g := start(t, 2, 1, `{"cards":true,"species":true}`)
	for g.Phase == PhaseSetup {
		p := g.seat(g.ActivePlayerIDs()[0])
		q, _ := g.choices(p)
		if err := send(g, p, q.Opts[0].ID); err != nil {
			t.Fatal(err)
		}
	}
	return g, g.Cur
}

// ---------- tables ----------

// Every word of the card language has to be known: an unknown effect would do
// nothing, and an unknown count would always be zero.
func TestCardLanguage(t *testing.T) {
	g := start(t, 2, 1, "")
	fx := map[string]bool{}
	var walk func(where, s string)
	checkCond := func(where, s string) {
		for _, part := range strings.Split(s, "&") {
			c := parseCond(part)
			if sayCount(c.spec) == c.spec && c.spec != "broke" && c.spec != "sigall" {
				t.Errorf("%s: unknown count %q", where, c.spec)
			}
			g.countFor(0, c.spec, 0) // must not panic
		}
	}
	walk = func(where, s string) {
		for _, e := range parseFx(s) {
			fx[e.K] = true
			if e.say() == e.K || e.say() == "" {
				t.Errorf("%s: %q cannot be put into words", where, e.K)
			}
			if e.K == "if" {
				checkCond(where, e.A)
			}
			if e.K == "per" {
				checkCond(where, e.A)
			}
			for _, alt := range strings.Split(e.Sub, "/") {
				walk(where, strings.ReplaceAll(alt, ",", " "))
			}
		}
	}
	for i := range deckCards {
		c := &deckCards[i]
		walk(c.ID, c.Corner)
		walk(c.ID, c.Income)
		walk(c.ID, c.Fx)
		walk(c.ID, c.Reward)
		if c.Cond != "" && c.Cond != "@" {
			checkCond(c.ID, c.Cond)
		}
		for _, x := range c.Circles {
			walk(c.ID, x.fx)
			if sayTrigger(x.on) == x.on {
				t.Errorf("%s: unknown trigger %q", c.ID, x.on)
			}
		}
		if c.End != "" && c.End != "gold" {
			_, spec, ok := strings.Cut(c.End, "*")
			if !ok {
				_, spec, _ = strings.Cut(c.End, "?")
			}
			checkCond(c.ID, spec)
		}
		if c.Sector < 0 || c.Sector > 3 {
			t.Errorf("%s: sector %d", c.ID, c.Sector)
		}
	}
	for _, s := range speciesList {
		for _, col := range s.Spaces {
			for _, sp := range col {
				walk(s.key, sp.Fx)
			}
		}
	}
	if len(basePool) != 139 || len(agencyPool) != 42 || len(exertians) != 15 {
		t.Errorf("cards: %d base, %d agency, %d exertian", len(basePool), len(agencyPool), len(exertians))
	}
	for k, pool := range alienPool {
		want := 10
		if k == exert || k == arkhos {
			want = 0
		}
		if len(pool) != want {
			t.Errorf("%s has %d cards", speciesList[k].key, len(pool))
		}
	}
	if len(fx) < 50 {
		t.Errorf("only %d kinds of effect seen", len(fx))
	}
}

func TestTracksAndPlanets(t *testing.T) {
	g := start(t, 2, 3, "")
	for range 24 {
		for pl := range oumuamua {
			if _, ok := g.whereIs(pl); !ok {
				t.Fatalf("%s is hidden", planets[pl].Name)
			}
		}
		if g.sectorOf(earth) == g.sectorOf(mars) && g.sectorOf(mars) < 0 {
			t.Fatal("lost planets")
		}
		g.rotate()
	}
	var colors [4]int
	seen := map[int]bool{}
	for _, s := range g.Sky {
		colors[stars[s].Color]++
		seen[s] = true
	}
	if len(seen) != sectors || colors != [4]int{2, 2, 2, 2} {
		t.Errorf("sky %v", g.Sky)
	}
}

// ---------- rules ----------

func TestEarthDriftsOneSector(t *testing.T) {
	g := start(t, 2, 5, "")
	for range 6 {
		before := g.sectorOf(earth)
		g.rotate()
		if got := g.sectorOf(earth); got != wrap(before-1) {
			t.Fatalf("earth went from %d to %d", before, got)
		}
	}
}

func TestProbeRidesAlong(t *testing.T) {
	g, p := ready(t)
	home, _ := g.whereIs(earth)
	g.P[p].Probes = []cell{home}
	g.rotate()
	if now, _ := g.whereIs(earth); g.P[p].Probes[0] != now {
		t.Errorf("probe at %v, earth at %v", g.P[p].Probes[0], now)
	}
}

func TestLaunchLimit(t *testing.T) {
	g, p := ready(t)
	g.P[p].Cr = 10
	if err := send(g, p, "launch"); err != nil {
		t.Fatal(err)
	}
	if g.P[p].Cr != 8 || len(g.P[p].Probes) != 1 {
		t.Errorf("after a launch: %d credits, %d probes", g.P[p].Cr, len(g.P[p].Probes))
	}
	g.T.Main = false
	if send(g, p, "launch") == nil {
		t.Error("a second probe went up without the tech")
	}
	g.P[p].Techs[techFleet] = true
	if err := send(g, p, "launch"); err != nil {
		t.Error("the fleet tech should allow two:", err)
	}
}

func TestAsteroidsCostExtra(t *testing.T) {
	g, p := ready(t)
	for r := range rings {
		for s := range sectors {
			if c, _ := g.top(r, s); c == 'a' {
				if g.stepCost(p, cell{r, s}) != 2 {
					t.Error("asteroids should cost two steps")
				}
				g.P[p].Techs[techRocks] = true
				if g.stepCost(p, cell{r, s}) != 1 {
					t.Error("the tech should make them free")
				}
				return
			}
		}
	}
	t.Fatal("no asteroids")
}

func TestLanding(t *testing.T) {
	g, p := ready(t)
	at, _ := g.whereIs(venus)
	me := &g.P[p]
	me.Probes = []cell{at}
	me.En, me.Data = 3, 0
	score := me.Score
	if err := send(g, p, "land:0:p"); err != nil {
		t.Fatal(err)
	}
	me = &g.P[p]
	if me.En != 0 || me.Lands[venus] != 1 || me.Score != score+5 || me.Data != 2 {
		t.Errorf("en %d, landers %d, points +%d, data %d", me.En, me.Lands[venus], me.Score-score, me.Data)
	}
	if g.landCost(p, venus) != 3 {
		t.Error("a lander alone should not make landing cheaper")
	}
	me.Orbits[venus] = 1
	if g.landCost(p, venus) != 2 {
		t.Error("an orbiter should")
	}
	if q, _ := g.choices(p); q == nil || q.Kind != "trace" {
		t.Error("landing should give a trace")
	}
}

func TestStarIsSettled(t *testing.T) {
	g, p := ready(t)
	o := 1 - p
	s := starIndex("vega")
	g.Star[s].Marks = []int{o, p, p, o} // a tie: the latest mark wins
	g.P[p].Pub, g.P[o].Pub = 0, 0
	g.complete(s)
	if !slices.Equal(g.Star[s].Wins, []int{o}) {
		t.Errorf("wins %v", g.Star[s].Wins)
	}
	if !slices.Equal(g.Star[s].Marks, []int{p}) {
		t.Errorf("the second should keep one marker: %v", g.Star[s].Marks)
	}
	if g.P[p].Pub != 1 || g.P[o].Pub != 1 {
		t.Error("everyone there gets publicity")
	}
}

func TestComputer(t *testing.T) {
	g, p := ready(t)
	me := &g.P[p]
	me.Data, me.Pub, me.En = 6, 0, 1
	if send(g, p, "data:b:0") == nil {
		t.Error("the lower space needs a tech")
	}
	for i := range topSpaces {
		if err := send(g, p, "data:t"); err != nil {
			t.Fatal(i, err)
		}
		if q, _ := g.choices(p); q != nil { // the income of the fourth space
			if i != 3 || q.Kind != "income" {
				t.Fatalf("question %q after space %d", q.Kind, i)
			}
			if err := send(g, p, q.Opts[0].ID); err != nil {
				t.Fatal(err)
			}
		}
	}
	if g.P[p].Pub < 1 {
		t.Error("the second space gives publicity")
	}
	g.P[p].En = 1
	if err := send(g, p, "analyze"); err != nil {
		t.Fatal(err)
	}
	if g.P[p].Top != 0 {
		t.Error("the computer should be empty again")
	}
}

func TestDiscovery(t *testing.T) {
	g, p := ready(t)
	g.Aliens[0].Disc = [3]int{p, 1 - p, neutral}
	hand := len(g.P[p].Hand)
	g.T.Ending = 5
	g.Aliens[0].Kind = anomaly
	g.advance()
	if !g.Aliens[0].Found {
		t.Fatal("three traces should reveal the species")
	}
	q := g.ask(g.Q[0])
	if q == nil || q.Kind != "acard" {
		t.Fatal("finders pick a species card")
	}
	if err := send(g, p, q.Opts[0].ID); err != nil {
		t.Fatal(err)
	}
	if len(g.P[p].Hand) != hand+1 {
		t.Error("no card for the finder")
	}
}

func TestGlyphScore(t *testing.T) {
	g := start(t, 2, 1, "")
	g.P[0].Glyphs = [7]int{2, 1, 1, 0, 0, 0, 0}
	if got, want := g.glyphPoints(0), glyphScore[3]+glyphScore[1]; got != want {
		t.Errorf("got %d, want %d", got, want)
	}
}

func TestAgenciesPlayFourRounds(t *testing.T) {
	g := start(t, 3, 2, `{"cards":true,"species":true,"agencies":true}`)
	if g.Round != 2 {
		t.Errorf("starts in round %d", g.Round)
	}
	for i := range g.P {
		if len(g.P[i].OfferAgency) != 2 || len(g.P[i].OfferQuick) != 3 {
			t.Error("each player chooses from two agencies and three quick starts")
		}
	}
}

func TestRivalAnalyzesOnlyWhenFull(t *testing.T) {
	g := start(t, 1, 4, `{"level":3}`)
	r := g.Rival
	r.Data = 5
	if g.rivalAct("analyze:3") {
		t.Error("analyzed a computer that is not full")
	}
	r.Data = 8
	if !g.rivalAct("analyze:3") || r.Data != 2 {
		t.Errorf("data left: %d", r.Data)
	}
}

func TestRivalTrackAddsCards(t *testing.T) {
	g := start(t, 1, 4, `{"level":2}`)
	r := g.Rival
	deck := len(r.Deck)
	r.Progress = trackLen
	g.progress(1)
	if r.Progress != 1 || len(r.Deck) != deck+1 {
		t.Errorf("progress %d, deck %d", r.Progress, len(r.Deck))
	}
	r.Adv, r.Progress = nil, trackLen
	score := g.P[r.Seat].Score
	g.progress(1)
	if g.P[r.Seat].Score != score+emptyReward {
		t.Error("points when no card is left")
	}
}

// ---------- whole games ----------

func check(t *testing.T, g *Game) {
	t.Helper()
	held := map[int]int{}
	for i := range g.P {
		p := &g.P[i]
		if p.Cr < 0 || p.En < 0 || p.Pub < 0 || p.Pub > maxPub || p.Data < 0 || p.Data > maxData || p.Tok < 0 || p.Exo < 0 || p.Score < 0 || p.Top > topSpaces {
			t.Fatalf("seat %d: cr %d en %d pub %d data %d tok %d exo %d", i, p.Cr, p.En, p.Pub, p.Data, p.Tok, p.Exo)
		}
		for _, c := range p.Hand {
			held[c]++
		}
		for _, m := range p.Missions {
			held[m.Card]++
		}
	}
	for _, list := range [][]int{g.Deck, g.Discard, g.Row} {
		for _, c := range list {
			if c >= 0 {
				held[c]++
			}
		}
	}
	for c, n := range held {
		if n > 1 {
			t.Fatalf("%s is in %d places", cardName(c), n)
		}
	}
}

// playOut lets everybody choose at random and checks the table all the way.
func playOut(t *testing.T, g *Game, rng *mrand.Rand) {
	t.Helper()
	for step := 0; !g.IsFinished(); step++ {
		if step > 20000 {
			t.Fatal("the game does not end")
		}
		ids := g.ActivePlayerIDs()
		p := g.seat(ids[rng.Intn(len(ids))])
		q, acts := g.choices(p)
		var list []opt
		if q != nil {
			list = q.Opts
			if len(list) == 0 {
				t.Fatalf("question %q without an answer", q.Kind)
			}
		} else {
			list = acts
		}
		if q != nil && len(acts) > 0 && rng.Intn(6) == 0 {
			list = acts
		}
		if len(list) == 0 {
			t.Fatalf("seat %d is stuck (round %d, queue %v)", p, g.Round, g.Q)
		}
		o := list[rng.Intn(len(list))]
		if o.Text == "" {
			t.Fatalf("option %q has no text", o.ID)
		}
		if err := send(g, p, o.ID); err != nil {
			t.Fatalf("%q: %v", o.ID, err)
		}
		check(t, g)
	}
	if len(g.Standings()) != len(g.P) || len(g.Stats()) == 0 {
		t.Error("no result")
	}
}

func TestRandomGames(t *testing.T) {
	setups := []string{`{}`, `{"cards":true,"species":true}`, `{"cards":true,"species":true,"agencies":true,"neutral":true,"level":4}`,
		`{"cards":false,"species":true,"level":5}`}
	for seed := range int64(6) {
		for n := MinPlayers; n <= MaxPlayers; n++ {
			for k, o := range setups {
				t.Run(fmt.Sprintf("%dp/%d/%d", n, k, seed), func(t *testing.T) {
					playOut(t, start(t, n, seed*31+int64(k), o), mrand.New(mrand.NewSource(seed)))
				})
			}
		}
	}
}

// Every species has to get through a game, not only those a seed happens on.
func TestEverySpecies(t *testing.T) {
	for k := range speciesCount {
		t.Run(speciesList[k].key, func(t *testing.T) {
			for _, n := range []int{1, 2} {
				g := start(t, n, int64(k), `{"cards":true,"species":true,"level":3}`)
				g.Aliens[0].Kind, g.Aliens[1].Kind = k, (k+1)%speciesCount
				for a := range g.Aliens { // found at the first chance
					g.Aliens[a].Disc = [3]int{0, neutral, neutral}
				}
				playOut(t, g, mrand.New(mrand.NewSource(int64(k)+9)))
			}
		})
	}
}

func TestBotsFinish(t *testing.T) {
	in := infos(2)
	for i := range in {
		in[i].IsBot = true
	}
	in[1].BotLevel = game.BotHard
	g, err := newWithSeed(in, 7, json.RawMessage(`{"cards":true,"species":true,"agencies":true}`))
	if err != nil {
		t.Fatal(err)
	}
	for step := 0; !g.IsFinished(); step++ {
		if step > 4000 {
			t.Fatal("the bots do not finish")
		}
		id := g.CurrentTurnPlayerID()
		var act game.Action
		var ok bool
		if think := g.PrepareBot(id); think != nil {
			act, ok = think()
		} else {
			act, ok = g.BotAction(id)
		}
		if !ok {
			t.Fatal("no move")
		}
		if _, err := g.ApplyAction(id, act); err != nil {
			t.Fatalf("%s: %v", act.Payload, err)
		}
	}
}

func TestTimeoutsFinish(t *testing.T) {
	g := start(t, 2, 11, "")
	for step := 0; !g.IsFinished(); step++ {
		id := g.CurrentTurnPlayerID()
		act, ok := g.TimeoutAction(id)
		if !ok || step > 4000 {
			t.Fatal("stuck")
		}
		if _, err := g.ApplyAction(id, act); err != nil {
			t.Fatalf("%s: %v", act.Payload, err)
		}
	}
}

// ---------- secrets ----------

func TestSnapshotKeepsSecrets(t *testing.T) {
	g, p := ready(t)
	o := 1 - p
	g.P[o].Hand = append(g.P[o].Hand, alienPool[masca][0])
	for _, viewer := range []string{g.P[p].ID, "guest"} {
		s := g.Snapshot(viewer, false).(Snapshot)
		if s.Players[o].Hand != nil || s.Players[o].HandCount != len(g.P[o].Hand) {
			t.Error("another hand is shown")
		}
		for _, c := range g.P[o].Hand {
			if _, ok := s.Cards[c]; ok && !slices.Contains(g.Row, c) && !slices.Contains(g.P[p].Hand, c) {
				t.Errorf("%s from another hand is on the table", cardName(c))
			}
		}
		if _, err := json.Marshal(s); err != nil {
			t.Fatal(err)
		}
		raw, _ := json.Marshal(s.Aliens) // the boards name Oumuamua anyway
		for i := range g.Aliens {
			if strings.Contains(string(raw), speciesList[g.Aliens[i].Kind].Name) {
				t.Error("a hidden species is named")
			}
		}
	}
	if s := g.Snapshot("guest", true).(Snapshot); s.IsMyTurn || s.Ask != nil || s.Acts != nil || s.Tip != nil {
		t.Error("a guest is asked to move")
	}
}

func TestCloneIsApart(t *testing.T) {
	for seed := range int64(6) {
		opts, n := `{"cards":true,"species":true}`, 2
		if seed%2 == 1 {
			opts, n = `{"cards":true,"species":true,"agencies":true,"level":4}`, 1
		}
		g := start(t, n, seed, opts)
		rng := mrand.New(mrand.NewSource(seed))
		// The deck runs out now and then, so that the discards come back.
		for turn := range 80 {
			if turn == 30 {
				g.Discard, g.Deck = append(g.Discard, g.Deck[3:]...), g.Deck[:3]
			}
			p := g.seat(g.ActivePlayerIDs()[0])
			q, acts := g.choices(p)
			if q != nil {
				acts = q.Opts
			}
			before, _ := json.Marshal(g) // every field
			for _, o := range acts {
				c := g.trialCopy(p, rng)
				c.choose(p, o.ID)
				again, _ := json.Marshal(c)
				d := c.clone(rng)
				b := &brain{g: d, p: p, rng: rng, trials: 60, deep: true, wide: 2, turns: 1, w: usual}
				b.best(0)
				if now, _ := json.Marshal(c); string(now) != string(again) {
					t.Fatal("a trial changed the copy it came from")
				}
			}
			if after, _ := json.Marshal(g); string(before) != string(after) {
				t.Fatal("a trial changed the real game")
			}
			if err := send(g, p, acts[rng.Intn(len(acts))].ID); err != nil {
				t.Fatal(err)
			}
			if g.IsFinished() {
				break
			}
		}
	}
}

func TestStrangers(t *testing.T) {
	g, p := ready(t)
	if send(g, 1-p, "pass") == nil {
		t.Error("played out of turn")
	}
	if send(g, p, "launch:9") == nil || send(g, p, "") == nil {
		t.Error("made-up options are taken")
	}
	if _, err := g.ApplyAction("nobody", game.Action{Type: "choose", Payload: json.RawMessage(`{"id":"pass"}`)}); err == nil {
		t.Error("a stranger moved")
	}
}

// The table shows every main action all the time: open exactly when one of the
// options does it, and otherwise with a reason.
func TestMainActionsSayWhy(t *testing.T) {
	r := mrand.New(mrand.NewSource(3))
	open := map[string]int{}
	for seed := range int64(6) {
		g := start(t, 2+int(seed%3), seed, `{"cards":true,"species":true,"agencies":`+fmt.Sprint(seed%2 == 0)+`}`)
		for range 400 {
			if g.Phase == PhaseDone {
				break
			}
			p := g.seat(g.ActivePlayerIDs()[0])
			q, acts := g.choices(p)
			list := g.mains(p, acts)
			if len(list) != 7 {
				t.Fatalf("%d main actions", len(list))
			}
			for _, m := range list {
				can := slices.ContainsFunc(acts, func(o opt) bool { k, _, _ := strings.Cut(o.ID, ":"); return k == m.Key })
				if can != (m.Why == "") && q == nil && !g.T.Main {
					t.Fatalf("seed %d: %s can %v, reason %q", seed, m.Key, can, m.Why)
				}
				if can {
					open[m.Key]++
				}
			}
			all := acts
			if q != nil {
				all = q.Opts
			}
			if err := send(g, p, all[r.Intn(len(all))].ID); err != nil {
				t.Fatal(err)
			}
		}
	}
	for _, k := range []string{"launch", "orbit", "land", "scan", "analyze", "tech", "play"} {
		if open[k] == 0 {
			t.Errorf("%s never came up", k)
		}
	}
}
