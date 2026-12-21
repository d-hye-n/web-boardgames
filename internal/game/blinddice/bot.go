package blinddice

import (
	"encoding/json"
	"fmt"
	mrand "math/rand"

	"webboardgames/internal/game"
)

// par is a rough "typical" score per slot. A slot's value for a roll is
// score - par, so the bot (and tips) avoid burning valuable slots cheaply.
var par = map[Category]int{
	CatOnes: 2, CatTwos: 4, CatThrees: 6, CatFours: 8, CatFives: 10, CatSixes: 12,
	CatTotal: 18, CatFullHouse: 10, CatStraight4: 12, CatStraight5: 10, CatFour: 8, CatFive: 12,
}

// bestChoice returns the slot the main player should fill for dice d, its
// value (score - par) and raw score.
func bestChoice(scores map[Category]*int, d [5]int) (Category, int, int) {
	var best Category
	bestV, bestS := -1<<30, 0
	for _, c := range LegalCategories(scores, d) {
		s := Score(d, c)
		v := s - par[c]
		if v > bestV {
			best, bestV, bestS = c, v, s
		}
	}
	return best, bestV, bestS
}

// multisets enumerates non-decreasing face tuples of length n.
func multisets(n int) [][]int {
	if n == 0 {
		return [][]int{{}}
	}
	var out [][]int
	var rec func(start int, cur []int)
	rec = func(start int, cur []int) {
		if len(cur) == n {
			out = append(out, append([]int(nil), cur...))
			return
		}
		for f := start; f <= 6; f++ {
			rec(f, append(cur, f))
		}
	}
	rec(1, nil)
	return out
}

func buildDice(fixed, a, b []int) [5]int {
	var d [5]int
	k := 0
	for _, s := range [][]int{fixed, a, b} {
		for _, f := range s {
			d[k] = f
			k++
		}
	}
	return d
}

// evalOption describes one choice with its guaranteed outcome.
type evalOption struct {
	faces []int
	value int // worst-case value for the main player
	score int // raw score of the best slot in that worst case
	cat   Category
}

// mainOptions: for fixed faces, every main pick with its worst case against
// an opponent who minimizes the main player's value.
func mainOptions(scores map[Category]*int, fixed []int) []evalOption {
	mN, oN := DiceForFix(len(fixed))
	opps := multisets(oN)
	var out []evalOption
	for _, m := range multisets(mN) {
		worst := evalOption{faces: m, value: 1 << 30}
		for _, o := range opps {
			c, v, s := bestChoice(scores, buildDice(fixed, m, o))
			if v < worst.value {
				worst.value, worst.score, worst.cat = v, s, c
			}
		}
		out = append(out, worst)
	}
	return out
}

// oppOptions: every opponent pick with the main player's best response.
func oppOptions(scores map[Category]*int, fixed []int) []evalOption {
	mN, oN := DiceForFix(len(fixed))
	mains := multisets(mN)
	var out []evalOption
	for _, o := range multisets(oN) {
		best := evalOption{faces: o, value: -1 << 30}
		for _, m := range mains {
			c, v, s := bestChoice(scores, buildDice(fixed, m, o))
			if v > best.value {
				best.value, best.score, best.cat = v, s, c
			}
		}
		out = append(out, best)
	}
	return out
}

// pickNear chooses randomly among options within `slack` of the best
// (maximize=true picks high values) so the bot is not trivially readable.
func pickNear(opts []evalOption, maximize bool, slack int) evalOption {
	best := opts[0]
	for _, o := range opts {
		if (maximize && o.value > best.value) || (!maximize && o.value < best.value) {
			best = o
		}
	}
	var near []evalOption
	for _, o := range opts {
		d := best.value - o.value
		if !maximize {
			d = -d
		}
		if d <= slack {
			near = append(near, o)
		}
	}
	return near[mrand.Intn(len(near))]
}

type fixOption struct {
	indices []int
	opt     evalOption // best main pick for this fix (worst case)
	adj     int        // value after the triple-fix penalty
}

func (g *Game) fixOptions() []fixOption {
	m := g.main()
	remaining := TotalRounds - m.FilledCount
	var out []fixOption
	for mask := 1; mask < 8; mask++ {
		var idx, faces []int
		for i := 0; i < NumRolled; i++ {
			if mask&(1<<i) != 0 {
				idx = append(idx, i)
				faces = append(faces, g.rolled[i])
			}
		}
		if len(idx) == 3 && m.TripleUsed {
			continue
		}
		opts := mainOptions(m.Scores, faces)
		best := opts[0]
		for _, o := range opts {
			if o.value > best.value {
				best = o
			}
		}
		adj := best.value
		if len(idx) == 3 && remaining > 2 {
			adj -= 6 // the one-time triple is worth saving
		}
		out = append(out, fixOption{indices: idx, opt: best, adj: adj})
	}
	return out
}

func (g *Game) bestFix() fixOption {
	opts := g.fixOptions()
	best := opts[0]
	for _, o := range opts {
		if o.adj > best.adj {
			best = o
		}
	}
	var near []fixOption
	for _, o := range opts {
		if best.adj-o.adj <= 1 {
			near = append(near, o)
		}
	}
	return near[mrand.Intn(len(near))]
}

// BotAction implements game.Game: the move for a bot that owes an action.
func (g *Game) BotAction(playerID string) (game.Action, bool) {
	if g.finished || !g.isActive(playerID) {
		return game.Action{}, false
	}
	mk := func(typ string, v any) (game.Action, bool) {
		raw, _ := json.Marshal(v)
		return game.Action{Type: typ, Payload: raw}, true
	}
	if g.hardBots[playerID] {
		switch g.phase {
		case PhaseFix:
			return mk("fix", map[string]any{"indices": g.hardFix()})
		case PhasePick:
			return mk("pick", map[string]any{"faces": g.hardPick(playerID, g.rng)})
		case PhaseScore:
			return mk("score", map[string]any{"category": g.hardScore()})
		}
		return game.Action{}, false
	}
	switch g.phase {
	case PhaseFix:
		return mk("fix", map[string]any{"indices": g.bestFix().indices})
	case PhasePick:
		if playerID == g.main().ID {
			o := pickNear(mainOptions(g.main().Scores, g.fixedFaces()), true, 1)
			return mk("pick", map[string]any{"faces": o.faces})
		}
		o := pickNear(oppOptions(g.main().Scores, g.fixedFaces()), false, 1)
		return mk("pick", map[string]any{"faces": o.faces})
	case PhaseScore:
		c, _, _ := bestChoice(g.main().Scores, g.dice)
		return mk("score", map[string]any{"category": c})
	}
	return game.Action{}, false
}

// TimeoutAction implements the room's optional timeout hook: play the bot move.
func (g *Game) TimeoutAction(playerID string) (game.Action, bool) {
	return g.BotAction(playerID)
}

// Tip is shown to the acting player when tips are on.
type Tip struct {
	Title        string   `json:"title"`
	Detail       string   `json:"detail"`
	SuggestFix   []int    `json:"suggestFix,omitempty"`
	SuggestFaces []int    `json:"suggestFaces,omitempty"`
	BestCategory Category `json:"bestCategory,omitempty"`
}

func (g *Game) tipFor(viewerID string) *Tip {
	switch g.phase {
	case PhaseFix:
		if viewerID != g.main().ID {
			return nil
		}
		opts := g.fixOptions()
		best := opts[0]
		for _, o := range opts {
			if o.adj > best.adj {
				best = o
			}
		}
		faces := []int{}
		for _, i := range best.indices {
			faces = append(faces, g.rolled[i])
		}
		detail := fmt.Sprintf("상대가 최선으로 막아도 %s에 %d점은 확보할 수 있어요.", labelOf(best.opt.cat), best.opt.score)
		if len(best.indices) == 3 {
			detail += " (3개 고정은 게임당 1번)"
		}
		return &Tip{
			Title:      fmt.Sprintf("%d개 고정 추천: %s", len(best.indices), joinFaces(faces)),
			Detail:     detail,
			SuggestFix: best.indices,
		}
	case PhasePick:
		if viewerID == g.main().ID {
			opts := mainOptions(g.main().Scores, g.fixedFaces())
			best := opts[0]
			for _, o := range opts {
				if o.value > best.value {
					best = o
				}
			}
			return &Tip{
				Title:        fmt.Sprintf("추천 눈: %s", joinFaces(best.faces)),
				Detail:       fmt.Sprintf("상대가 어떤 눈을 내도 %s %d점 이상이 보장돼요.", labelOf(best.cat), best.score),
				SuggestFaces: best.faces,
			}
		}
		opts := oppOptions(g.main().Scores, g.fixedFaces())
		best := opts[0]
		for _, o := range opts {
			if o.value < best.value {
				best = o
			}
		}
		return &Tip{
			Title:        fmt.Sprintf("방해 추천: %s", joinFaces(best.faces)),
			Detail:       fmt.Sprintf("이 눈을 내면 상대는 최대 %s %d점 수준에 그쳐요.", labelOf(best.cat), best.score),
			SuggestFaces: best.faces,
		}
	case PhaseScore:
		if viewerID != g.main().ID {
			return nil
		}
		c, _, s := bestChoice(g.main().Scores, g.dice)
		return &Tip{
			Title:        fmt.Sprintf("%s에 %d점 기록 추천", labelOf(c), s),
			Detail:       "칸마다 평소 기대 점수를 기준으로, 손해가 가장 적은 칸을 골랐어요.",
			BestCategory: c,
		}
	}
	return nil
}
