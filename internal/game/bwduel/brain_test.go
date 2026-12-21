package bwduel

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"testing"
	"time"

	"webboardgames/internal/game"
)

// Bot styles for the comparison:
//
//	base   the simple rule alone (the old easy bot)
//	easy   the easy bot (BotAction: the simple rule, half the time any tile)
//	random any tile
//	look   1: look-ahead on match-winning chance, worlds counted once
//	lookw  1+2: look-ahead with plausibility-weighted worlds, best tile always
//	hard   the hard bot (lookw with randomised leads)
func styleTile(g *Game, seat int, style string) int {
	var legal []int
	for n := 1; n <= NumTiles; n++ {
		if g.p[seat].Hand[n] {
			legal = append(legal, n)
		}
	}
	anyTile := func() int { return legal[g.rng.Intn(len(legal))] }
	switch style {
	case "random":
		return anyTile()
	case "base":
		return g.simpleTile(seat)
	case "look":
		return g.smartTile(seat, false, 0)
	case "lookw":
		return g.smartTile(seat, true, 0)
	case "hard":
		return g.smartTile(seat, true, hardLeadTemp)
	}
	a, _ := g.BotAction(g.p[seat].ID)
	var p struct {
		Tile int `json:"tile"`
	}
	json.Unmarshal(a.Payload, &p)
	return p.Tile
}

// match plays games between styles a and b; returns a's score (win 1, draw ½).
func match(t *testing.T, a, b string, games int) float64 {
	score := 0.0
	for seed := int64(0); seed < int64(games); seed++ {
		g, _ := newWithSeed([]game.PlayerInfo{{ID: "a", Name: "A", IsBot: true}, {ID: "b", Name: "B", IsBot: true, Seat: 1}}, seed)
		as := int(seed % 2)
		style := [2]string{}
		style[as], style[1-as] = a, b
		for g.phase != PhaseDone {
			s := g.actor()
			tile := styleTile(g, s, style[s])
			pl, _ := json.Marshal(map[string]int{"tile": tile})
			if _, err := g.ApplyAction(g.p[s].ID, game.Action{Type: "play", Payload: pl}); err != nil {
				t.Fatalf("%s seed %d: %v", style[s], seed, err)
			}
		}
		switch my, th := g.p[as].Wins, g.p[1-as].Wins; {
		case my > th:
			score++
		case my == th:
			score += 0.5
		}
	}
	return score / float64(games)
}

// TestHardBot: a hard bot plays legal moves through BotAction and clearly
// beats the easy bot and the old simple rule.
func TestHardBot(t *testing.T) {
	g, _ := newWithSeed([]game.PlayerInfo{{ID: "a", Name: "A", IsBot: true, BotLevel: game.BotHard}, {ID: "b", Name: "B", IsBot: true, Seat: 1}}, 3)
	if !g.p[0].Hard || g.p[1].Hard {
		t.Fatal("levels not applied")
	}
	for g.phase != PhaseDone {
		id := g.CurrentTurnPlayerID()
		a, ok := g.BotAction(id)
		if !ok {
			t.Fatal("no move")
		}
		if _, err := g.ApplyAction(id, a); err != nil {
			t.Fatal(err)
		}
	}
	if testing.Short() {
		return
	}
	if s := match(t, "hard", "easy", 200); s < 0.7 {
		t.Errorf("hard vs easy %.0f%%", s*100)
	}
	if s := match(t, "hard", "base", 200); s < 0.85 {
		t.Errorf("hard vs the simple rule %.0f%%", s*100)
	}
}

// TestCompareBots prints the full comparison table (about 90 s):
// BWDUEL_COMPARE=1 go test -run CompareBots -v ./internal/game/bwduel
func TestCompareBots(t *testing.T) {
	if os.Getenv("BWDUEL_COMPARE") == "" {
		t.Skip("set BWDUEL_COMPARE=1")
	}
	const games = 1000
	start := time.Now()
	rows := []string{"base", "easy", "look", "lookw", "hard"}
	cols := []string{"base", "easy", "random", "lookw", "hard"}
	out := "\nvs →     "
	for _, c := range cols {
		out += fmt.Sprintf("%8s", c)
	}
	out += "\n"
	for _, r := range rows {
		out += fmt.Sprintf("%-9s", r)
		for _, c := range cols {
			if r == c {
				out += fmt.Sprintf("%8s", "-")
				continue
			}
			out += fmt.Sprintf("%7.1f%%", match(t, r, c, games)*100)
		}
		out += "\n"
	}
	// ±2 standard errors at 50%, for reading the table.
	out += fmt.Sprintf("(%d games each, ±%.1f%% noise; %v)\n", games, 200*math.Sqrt(0.25/games), time.Since(start).Round(time.Second))
	t.Log(out)
}
