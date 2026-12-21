package yacht

//go:generate go run ./optimal/gen -out optimaldata

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"strings"
	"sync"

	"webboardgames/internal/game"
	"webboardgames/internal/game/yacht/optimal"
)

// Pre-solved expected-value tables (see optimal.Solve). Regenerate with
// `go generate` in this folder after changing a ruleset's scoring.
var (
	//go:embed optimaldata/clubhouse.bin.gz
	clubhouseTableData []byte
	//go:embed optimaldata/classic.bin.gz
	classicTableData []byte

	tablesOnce sync.Once
	tables     [2]*optimal.Table
)

// rowCategories maps optimal row indices to engine categories.
var rowCategories = [optimal.NumRows]Category{
	CatAces, CatDeuces, CatThrees, CatFours, CatFives, CatSixes,
	CatChoice, CatFourOfAKind, CatFullHouse, CatSmallStr, CatLargeStr, CatYacht,
}

func rulesFor(ruleset string) optimal.Rules {
	if NormalizeRuleset(ruleset) == RulesetClassic {
		return optimal.Classic
	}
	return optimal.Clubhouse
}

// optimalTable returns the solved table for a ruleset. The embedded data is
// produced by this repository's own generator, so failing to decode it is a
// build defect and panics rather than silently falling back.
func optimalTable(ruleset string) *optimal.Table {
	tablesOnce.Do(func() {
		for _, src := range []struct {
			r    optimal.Rules
			data []byte
		}{{optimal.Clubhouse, clubhouseTableData}, {optimal.Classic, classicTableData}} {
			t, err := optimal.Decode(src.r, src.data)
			if err != nil {
				panic(fmt.Sprintf("yacht: embedded optimal table: %v", err))
			}
			tables[src.r] = t
		}
	})
	return tables[rulesFor(ruleset)]
}

// optimalState is the solver's view of a score card: filled rows and the
// upper subtotal (only counted under rules that pay a bonus).
func optimalState(p *PlayerScore, ruleset string) (mask, up int) {
	for row, cat := range rowCategories {
		if p.Scores[cat] != nil {
			mask |= 1 << row
		}
	}
	if rulesFor(ruleset) == optimal.Clubhouse {
		up = p.UpperSubtotal
	}
	return mask, up
}

func optimalAnalysis(p *PlayerScore, dice [NumDice]int, rollsLeft int, ruleset string) optimal.Analysis {
	mask, up := optimalState(p, ruleset)
	return optimalTable(ruleset).Analyze(mask, up, optimal.CountsOf(dice[:]), rollsLeft)
}

// optimalBotAction is the hard bot's move after the first roll: always the
// option with the highest expected final score.
func (g *Game) optimalBotAction(cur *PlayerScore) game.Action {
	best := optimalAnalysis(cur, g.dice, g.rollsLeft, g.ruleset).Best()
	if best.Score {
		return scoreAction(rowCategories[best.Row])
	}
	var held [NumDice]bool
	for _, i := range optimal.HoldIndices(g.dice[:], best.Keep) {
		held[i] = true
	}
	if held != g.held {
		payload, _ := json.Marshal(map[string]any{"held": held})
		return game.Action{Type: "set_holds", Payload: payload}
	}
	return game.Action{Type: "roll"}
}

// describeKeep renders a keep as "6, 6, 5" (high faces first).
func describeKeep(k optimal.Counts) string {
	var parts []string
	for f := 6; f >= 1; f-- {
		for n := int8(0); n < k[f-1]; n++ {
			parts = append(parts, fmt.Sprint(f))
		}
	}
	return strings.Join(parts, ", ")
}

func pct(p float64) string {
	switch {
	case p >= 0.995:
		return "100%"
	case p > 0 && p < 0.005:
		return "1% 미만"
	}
	return fmt.Sprintf("%.0f%%", p*100)
}

// optimalTip is the live tip: the solver's best move, how much it is worth
// over the runner-up, and the odds for the hard-to-hit rows.
func optimalTip(p *PlayerScore, dice [NumDice]int, hasRolled bool, rollsLeft int, ruleset string) Tip {
	ruleset = NormalizeRuleset(ruleset)
	pace := bonusStatus(p, ruleset)
	t := optimalTable(ruleset)
	mask, up := optimalState(p, ruleset)
	if !hasRolled {
		exp := float64(p.Total) + t.Value(mask, up)
		var odds []string
		for row := optimal.Row4K; row < optimal.NumRows; row++ {
			if mask&(1<<row) == 0 {
				odds = append(odds, fmt.Sprintf("%s %s", categoryLabel(rowCategories[row], ruleset), pct(optimal.StartChance(rulesFor(ruleset), row))))
			}
		}
		detail := fmt.Sprintf("최선으로 두면 예상 최종 점수는 약 %.0f점입니다.", exp)
		if len(odds) > 0 {
			detail += " 이번 턴에 노려서 성공할 확률: " + strings.Join(odds, " · ")
		}
		return Tip{Badge: "시작", Title: "먼저 주사위를 굴려보세요!", Detail: detail, BonusPace: pace}
	}

	a := t.Analyze(mask, up, optimal.CountsOf(dice[:]), rollsLeft)
	best := a.Best()

	tip := Tip{Badge: "추천", BonusPace: pace}
	if best.Score {
		cat := rowCategories[best.Row]
		pts := ScoreCategoryWithRuleset(dice, cat, ruleset)
		tip.BestCat = cat
		tip.Title = fmt.Sprintf("%s에 %d점 기록", categoryLabel(cat, ruleset), pts)
		if pts == 0 {
			tip.Badge = "방어"
			tip.Title = fmt.Sprintf("%s 칸을 0점으로 비우기", categoryLabel(cat, ruleset))
		}
	} else {
		tip.SuggestHold = optimal.HoldIndices(dice[:], best.Keep)
		if best.Keep.Size() == 0 {
			tip.Title = "전부 다시 굴리기"
		} else {
			tip.Title = fmt.Sprintf("%s 고정하고 다시 굴리기", describeKeep(best.Keep))
		}
	}

	detail := fmt.Sprintf("예상 최종 점수 약 %.0f점.", float64(p.Total)+best.EV)
	if len(a.Options) > 1 {
		second := a.Options[1]
		if gap := best.EV - second.EV; gap >= 0.05 {
			detail += fmt.Sprintf(" 차선책(%s)보다 +%.1f점.", optionLabel(second, ruleset), gap)
		} else {
			detail += fmt.Sprintf(" 차선책(%s)과 거의 같아요.", optionLabel(second, ruleset))
		}
	}
	if rollsLeft > 0 {
		var odds []string
		for row := optimal.Row4K; row < optimal.NumRows; row++ {
			if c := a.Chance[row]; c > 0 && c < 0.995 {
				odds = append(odds, fmt.Sprintf("%s %s", categoryLabel(rowCategories[row], ruleset), pct(c)))
			}
		}
		if len(odds) > 0 {
			detail += " 남은 굴림으로 노릴 때 확률: " + strings.Join(odds, " · ")
		}
	}
	tip.Detail = detail
	return tip
}

func optionLabel(o optimal.Option, ruleset string) string {
	if o.Score {
		return categoryLabel(rowCategories[o.Row], ruleset) + " 기록"
	}
	if o.Keep.Size() == 0 {
		return "전부 다시"
	}
	return describeKeep(o.Keep) + " 고정"
}

func categoryLabel(cat Category, ruleset string) string {
	if meta, ok := categoryMeta(cat, ruleset); ok {
		return meta.Label
	}
	return string(cat)
}
