package yacht

import (
	"math"
	"math/rand"
	"testing"

	"webboardgames/internal/game"
	"webboardgames/internal/game/yacht/optimal"
)

// The solver scores hands itself; it must agree with the engine everywhere.
func TestOptimalScoreMatchesEngine(t *testing.T) {
	for _, rs := range []string{RulesetClubhouse, RulesetClassic} {
		var d [NumDice]int
		var rec func(i int)
		rec = func(i int) {
			if i == NumDice {
				c := optimal.CountsOf(d[:])
				for row, cat := range rowCategories {
					want := ScoreCategoryWithRuleset(d, cat, rs)
					if got := optimal.Score(rulesFor(rs), c, row); got != want {
						t.Fatalf("%s %v %s: solver %d, engine %d", rs, d, cat, got, want)
					}
				}
				return
			}
			for f := 1; f <= 6; f++ {
				d[i] = f
				rec(i + 1)
			}
		}
		rec(0)
	}
}

// The shipped tables must be what the current solver produces, so a scoring
// change without `go generate` fails here.
func TestEmbeddedTablesMatchSolver(t *testing.T) {
	if testing.Short() {
		t.Skip("solves both rulesets")
	}
	rng := rand.New(rand.NewSource(1))
	for _, rs := range []string{RulesetClubhouse, RulesetClassic} {
		fresh := optimal.Solve(rulesFor(rs))
		shipped := optimalTable(rs)
		for i := 0; i < 5000; i++ {
			mask := rng.Intn(1 << optimal.NumRows)
			up := rng.Intn(optimal.BonusTarget + 1)
			if a, b := fresh.Value(mask, up), shipped.Value(mask, up); math.Abs(a-b) > 0.006 {
				t.Fatalf("%s mask=%b up=%d: solved %.3f, shipped %.3f", rs, mask, up, a, b)
			}
		}
	}
	if v := optimalTable(RulesetClubhouse).Value(0, 0); v < 191 || v > 193 {
		t.Fatalf("clubhouse optimal expectation %.2f, want about 191.8", v)
	}
}

// playSolo plays one seeded solo game with the given bot level and returns the score.
func playSolo(t *testing.T, ruleset, level string, rng *rand.Rand) int {
	t.Helper()
	g, err := New([]game.PlayerInfo{{ID: "b", Name: "bot", IsBot: true, BotLevel: level}}, game.Config{Ruleset: ruleset})
	if err != nil {
		t.Fatal(err)
	}
	g.rollDieFn = func() int { return rng.Intn(6) + 1 }
	for steps := 0; !g.IsFinished(); steps++ {
		if steps > 2000 {
			t.Fatal("bot did not finish the game")
		}
		act, ok := g.BotAction("b")
		if !ok {
			t.Fatal("bot had no move on its turn")
		}
		if _, err := g.ApplyAction("b", act); err != nil {
			t.Fatalf("bot move %s rejected: %v", act.Type, err)
		}
	}
	return g.Standings()[0].Score
}

func TestHardBotOutscoresEasyBot(t *testing.T) {
	const n = 400
	for _, tc := range []struct {
		ruleset string
		minHard float64
	}{{RulesetClubhouse, 180}, {RulesetClassic, 155}} {
		var easy, hard float64
		for i := 0; i < n; i++ {
			// Same dice stream for both levels keeps the comparison fair.
			easy += float64(playSolo(t, tc.ruleset, game.BotEasy, rand.New(rand.NewSource(int64(i)))))
			hard += float64(playSolo(t, tc.ruleset, game.BotHard, rand.New(rand.NewSource(int64(i)))))
		}
		easy /= n
		hard /= n
		t.Logf("%s: easy %.1f, hard %.1f", tc.ruleset, easy, hard)
		if hard < tc.minHard || hard <= easy+10 {
			t.Fatalf("%s: hard bot averaged %.1f vs easy %.1f", tc.ruleset, hard, easy)
		}
	}
}

func TestOptimalTipSuggestsHoldOrRow(t *testing.T) {
	g, err := New([]game.PlayerInfo{{ID: "p", Name: "me"}}, game.Config{ShowTips: true})
	if err != nil {
		t.Fatal(err)
	}
	cur := g.players[0]
	// Four sixes with two rolls left: keep the sixes.
	tip := optimalTip(cur, [NumDice]int{6, 6, 2, 6, 6}, true, 2, RulesetClubhouse)
	if tip.BestCat != "" || len(tip.SuggestHold) != 4 {
		t.Fatalf("want keep four sixes, got %+v", tip)
	}
	// A yacht is written down at once.
	tip = optimalTip(cur, [NumDice]int{3, 3, 3, 3, 3}, true, 2, RulesetClubhouse)
	if tip.BestCat != CatYacht {
		t.Fatalf("want Yacht, got %+v", tip)
	}
	if tip.Detail == "" {
		t.Fatal("tip should explain the expectation")
	}
}
