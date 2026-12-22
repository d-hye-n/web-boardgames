package onenight

import (
	"errors"
	"fmt"
	"time"
)

// Step is one call of the night order.
type Step struct {
	Role  string `json:"role"`
	Dop   bool   `json:"dop,omitempty"`   // the doppelganger's own turn for a copied role
	Dusk  bool   `json:"dusk,omitempty"`  // vampire-mode dusk, before the mark check
	Group bool   `json:"group,omitempty"` // everyone of that kind wakes together
}

var groupRoles = map[string][]string{
	RoleWerewolf: {RoleWerewolf, RoleAlphaWolf, RoleMysticWolf},
	RoleVampire:  {RoleVampire, RoleCount, RoleMaster},
	RoleMason:    {RoleMason},
}

// dopImmediate: roles a doppelganger performs right after copying.
var dopImmediate = map[string]bool{
	RoleMinion: true, RoleSeer: true, RoleRobber: true, RoleTroublemaker: true, RoleDrunk: true,
	RoleSentinel: true, RoleApprenticeSeer: true, RoleInvestigator: true, RoleWitch: true,
	RoleVillageIdiot: true, RoleAlphaWolf: true, RoleMysticWolf: true,
	RoleDiseased: true, RoleCupid: true, RoleInstigator: true, RoleTapper: true,
}

func dusk(role string) Step       { return Step{Role: role, Dusk: true} }
func duskDop(role string) Step    { return Step{Role: role, Dusk: true, Dop: true} }
func duskGroup(role string) Step  { return Step{Role: role, Dusk: true, Group: true} }
func night(role string) Step      { return Step{Role: role} }
func nightDop(role string) Step   { return Step{Role: role, Dop: true} }
func nightGroup(role string) Step { return Step{Role: role, Group: true} }

// buildPlan lists the steps for the roles in the deck, in wake-up order.
func buildPlan(cards map[string]int, vampMode bool) []Step {
	var order []Step
	if vampMode {
		order = append(order,
			dusk(RoleCopycat), dusk(RoleDoppelganger),
			duskGroup(RoleVampire), dusk(RoleCount), duskDop(RoleCount),
			dusk(RoleServant), duskDop(RoleServant),
			dusk(RoleDiseased), dusk(RoleCupid), dusk(RoleInstigator),
			dusk(RolePriest), duskDop(RolePriest),
			dusk(RoleAssassin), duskDop(RoleAssassin),
			dusk(RoleApprenticeAssassin), duskDop(RoleApprenticeAssassin),
		)
	}
	order = append(order, night(RoleSentinel))
	if !vampMode {
		order = append(order, night(RoleDoppelganger))
	}
	order = append(order,
		nightGroup(RoleWerewolf), night(RoleAlphaWolf), night(RoleMysticWolf), night(RoleMinion),
		night(RoleApprenticeTanner), nightDop(RoleApprenticeTanner),
		nightGroup(RoleMason), night(RoleTapper),
		night(RoleSeer), night(RoleApprenticeSeer), night(RoleInvestigator),
		night(RoleMarksman), nightDop(RoleMarksman),
		night(RoleRobber), night(RoleWitch), night(RolePickpocket), nightDop(RolePickpocket),
		night(RoleTroublemaker), night(RoleVillageIdiot),
		night(RoleAuraSeer), nightDop(RoleAuraSeer), night(RoleGremlin), nightDop(RoleGremlin),
		night(RoleDrunk), night(RoleInsomniac), nightDop(RoleInsomniac),
		night(RoleSquire), nightDop(RoleSquire), night(RoleBeholder), nightDop(RoleBeholder),
		night(RoleRevealer), nightDop(RoleRevealer), night(RoleCurator), nightDop(RoleCurator),
	)
	in := func(r string) bool { return cards[r] > 0 }
	var plan []Step
	for _, st := range order {
		ok := false
		switch {
		case st.Group:
			for _, r := range groupRoles[st.Role] {
				ok = ok || in(r)
			}
		case st.Dop:
			ok = in(RoleDoppelganger) && in(st.Role)
		default:
			ok = in(st.Role)
		}
		if ok {
			plan = append(plan, st)
		}
	}
	return plan
}

func stepLabel(st Step) string {
	m := roleMeta(st.Role)
	label := m.Icon + " " + m.Name
	if st.Group {
		switch st.Role {
		case RoleWerewolf:
			label = "🐺 늑대인간들"
		case RoleVampire:
			label = "🧛 뱀파이어들"
		case RoleMason:
			label = "🤝 프리메이슨들"
		}
	}
	if st.Dop {
		label = "🎭 도플갱어-" + m.Name
	}
	return label
}

// actState is one actor's progress in the current step.
type actState struct {
	seat  int
	role  string // role being performed (a doppelganger switches to the copy)
	stage string
	done  bool
	first int // remembered target between stages
}

// matchesGroup: seat wakes with a group step.
func (g *Game) matchesGroup(p *Player, group string) bool {
	for _, r := range groupRoles[group] {
		if p.Wake == r || (p.Wake == RoleDoppelganger && p.Dop == r) {
			return true
		}
	}
	return false
}

func (g *Game) stepActors(st Step) []int {
	var out []int
	for _, p := range g.players {
		if !st.Dusk && p.Feared {
			continue
		}
		ok := false
		switch {
		case st.Dop:
			ok = p.Wake == RoleDoppelganger && p.Dop == st.Role
		case st.Group:
			ok = g.matchesGroup(p, st.Role)
		default:
			ok = p.Wake == st.Role
		}
		if ok {
			out = append(out, p.Seat)
		}
	}
	return out
}

func (g *Game) startNight() {
	g.phase = PhaseNight
	g.beat("deal", nil, nil, "🃏 처음 받은 카드입니다")
	g.addLog("🌙 밤이 되었습니다. 모두 눈을 감으세요.")
	g.stepIdx = -1
	g.nextStep()
}

// nextStep enters the next planned step (or the day).
func (g *Game) nextStep() {
	g.waiting = false
	i := g.stepIdx + 1
	if i >= len(g.plan) {
		g.startDay()
		return
	}
	st := g.plan[i]
	if !st.Dusk && g.vampMode && !g.marked {
		g.markCheck()
	}
	g.stepIdx = i
	g.acts = map[int]*actState{}
	g.vampPicks = map[int]int{}
	g.order = g.stepActors(st)
	g.addLog(fmt.Sprintf("%s %s, 일어나세요.", map[bool]string{true: "🌆", false: "🌙"}[st.Dusk], stepLabel(st)))
	g.floor = g.now().Add(stepFloorMin + time.Duration(g.rng.Int63n(int64(stepFloorMax-stepFloorMin)+1)))
	g.setDeadline(time.Duration(g.opts.StepTimer) * time.Second)
	if st.Group && st.Role == RoleWerewolf {
		g.awakeWolves = append([]int(nil), g.order...)
	}
	if st.Group && st.Role == RoleVampire {
		g.awakeVamps = append([]int(nil), g.order...)
	}
	if st.Group {
		g.recordGroup(st.Role)
	}
	for _, s := range g.order {
		a := &actState{seat: s, first: -1}
		g.acts[s] = a
		g.begin(a, st.Role, st)
	}
	g.checkStepDone()
}

func (g *Game) checkStepDone() {
	if g.phase != PhaseNight {
		return
	}
	for _, s := range g.order {
		if !g.acts[s].done {
			return
		}
	}
	g.finishGroup()
	if !g.now().Before(g.floor) {
		g.nextStep()
		return
	}
	if !g.waiting {
		g.waiting = true
		g.timerSeq++
	}
}

// finishGroup applies a group decision once every member has answered.
func (g *Game) finishGroup() {
	st := g.plan[g.stepIdx]
	if !(st.Group && st.Role == RoleVampire) || len(g.order) == 0 || g.vampTarget >= 0 {
		return
	}
	// Most-picked target; a tie goes to the earliest seat's pick.
	counts := map[int]int{}
	for _, s := range g.order {
		if t, ok := g.vampPicks[s]; ok {
			counts[t]++
		}
	}
	best, bestN := -1, 0
	for _, s := range g.order {
		if t, ok := g.vampPicks[s]; ok && counts[t] > bestN {
			best, bestN = t, counts[t]
		}
	}
	if best < 0 {
		return
	}
	g.vampTarget = best
	g.players[best].Mark = MarkVampire
	for _, s := range g.order {
		g.players[s].addClue(fmt.Sprintf("🧛 뱀파이어 표식을 %s님에게 주었습니다", g.players[best].Name))
	}
	g.beat("act", g.order, []int{best}, fmt.Sprintf("🧛 뱀파이어들이 %s님에게 뱀파이어 표식을 줌", g.players[best].Name))
}

// autoFinishStep makes the choices of actors who ran out of time.
func (g *Game) autoFinishStep() {
	for _, s := range g.order {
		a := g.acts[s]
		for i := 0; i < 6 && !a.done; i++ {
			pr := g.prompt(a)
			if pr == nil {
				a.done = true
				break
			}
			var err error
			switch {
			case pr.Optional:
				err = g.act(a, "skip", nil)
			case len(pr.Choices) > 0:
				err = g.act(a, pr.Choices[g.rng.Intn(len(pr.Choices))].ID, nil)
			default:
				ts := append([]int(nil), pr.Targets...)
				g.rng.Shuffle(len(ts), func(i, j int) { ts[i], ts[j] = ts[j], ts[i] })
				if len(ts) < pr.Count {
					a.done = true
					break
				}
				err = g.act(a, "", ts[:pr.Count])
			}
			if err != nil {
				a.done = true
			}
		}
	}
	g.finishGroup()
}

// markCheck: everyone looks at their mark; fear stops night actions.
func (g *Game) markCheck() {
	g.marked = true
	var feared []int
	for _, p := range g.players {
		p.SeenMark = p.Mark
		p.addClue(fmt.Sprintf("🔖 표식 확인: %s", markName(p.Mark)))
		if p.Mark == MarkFear {
			p.Feared = true
			feared = append(feared, p.Seat)
			p.addClue("😱 공포 표식 때문에 이번 밤에는 행동할 수 없습니다")
		}
	}
	g.addLog("🔖 모두 자기 표식을 확인했습니다.")
	text := "🔖 황혼이 끝나고 모두 자기 표식을 확인"
	if len(feared) > 0 {
		text += " · 공포 표식으로 이번 밤 행동 못 함: " + g.names(feared)
	}
	g.beat("mark", nil, feared, text)
}

// --- Prompts ---------------------------------------------------------------

// Choice is one button of a choice prompt.
type Choice struct {
	ID    string `json:"id"`
	Label string `json:"label"`
}

// Prompt is the action the viewer owes in the current step.
type Prompt struct {
	Role     string   `json:"role"`
	Label    string   `json:"label"`
	Targets  []int    `json:"targets,omitempty"` // positions to pick from
	Count    int      `json:"count,omitempty"`   // how many to pick
	Choices  []Choice `json:"choices,omitempty"`
	Optional bool     `json:"optional,omitempty"` // "skip" is allowed
	Note     string   `json:"note,omitempty"`
}

func (g *Game) others(seat int, unshielded bool) []int {
	var out []int
	for _, p := range g.players {
		if p.Seat == seat || (unshielded && g.shields[p.Seat]) {
			continue
		}
		out = append(out, p.Seat)
	}
	return out
}

func (g *Game) everyone(unshielded bool) []int {
	return g.others(-1, unshielded)
}

func without(list []int, drop ...int) []int {
	var out []int
	for _, v := range list {
		keep := true
		for _, d := range drop {
			if v == d {
				keep = false
			}
		}
		if keep {
			out = append(out, v)
		}
	}
	return out
}

func contains(list []int, v int) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}

// begin starts a role's turn: information roles are told and finish at once.
func (g *Game) begin(a *actState, role string, st Step) {
	a.role = role
	p := g.players[a.seat]
	a.stage = role
	switch role {
	case RoleWerewolf, RoleAlphaWolf, RoleMysticWolf:
		if st.Group {
			g.tellWolves(a)
			return
		}
	case RoleVampire, RoleCount, RoleMaster:
		if st.Group {
			var mates []string
			for _, s := range g.order {
				if s != a.seat {
					mates = append(mates, g.players[s].Name)
				}
			}
			if len(mates) > 0 {
				p.addClue("🧛 다른 뱀파이어: " + joinNames(mates))
			} else {
				p.addClue("🧛 깨어 있는 다른 뱀파이어가 없습니다")
			}
			a.stage = "vampire"
			return
		}
	case RoleMason:
		var mates []string
		for _, s := range g.order {
			if s != a.seat {
				mates = append(mates, g.players[s].Name)
			}
		}
		if len(mates) > 0 {
			p.addClue("🤝 다른 프리메이슨: " + joinNames(mates))
		} else {
			p.addClue("🤝 다른 프리메이슨은 없습니다 (가운데에 있거나 없음)")
		}
		a.done = true
		return
	case RoleMinion:
		g.learnSeats(a, "🤡 늑대인간", isWerewolfRole, false)
		a.done = true
		return
	case RoleSquire:
		g.learnSeats(a, "🛡 늑대인간", isWerewolfRole, true)
		a.done = true
		return
	case RoleApprenticeTanner:
		g.learnSeats(a, "🪢 무두장이", func(r string) bool { return r == RoleTanner }, false)
		a.done = true
		return
	case RoleBeholder:
		g.learnSeats(a, "🔮 예언자·견습 예언자", func(r string) bool { return r == RoleSeer || r == RoleApprenticeSeer }, true)
		a.done = true
		return
	case RoleInsomniac:
		p.addClue(fmt.Sprintf("🥱 지금 내 카드: %s", roleName(g.cardAt(a.seat).eff())))
		g.record(a.seat, []int{a.seat}, fmt.Sprintf("🥱 %s(불면증환자): 자기 카드를 확인: %s", p.Name, roleName(g.cardAt(a.seat).eff())))
		a.done = true
		return
	case RoleAuraSeer:
		var seen []int
		for _, q := range g.players {
			if q.Seat != a.seat && g.auraSeen[q.Seat] {
				seen = append(seen, q.Seat)
			}
		}
		if len(seen) == 0 {
			g.learn(a, nil, "✨ 오늘 밤 카드를 보거나 옮긴 사람이 없습니다")
		} else {
			g.learn(a, seen, "✨ 카드를 보거나 옮긴 사람: "+g.names(seen))
		}
		a.done = true
		return
	case RoleServant:
		var vamps []string
		for _, s := range g.awakeVamps {
			vamps = append(vamps, g.players[s].Name)
		}
		text := "🩸 뱀파이어: "
		if len(vamps) == 0 {
			text += "깨어 있는 뱀파이어 없음"
		} else {
			text += joinNames(vamps)
		}
		if g.vampTarget >= 0 {
			text += fmt.Sprintf(" · 뱀파이어 표식: %s", g.players[g.vampTarget].Name)
		}
		p.Mark = MarkBat
		g.learn(a, g.awakeVamps, text)
		p.addClue("🦇 내 표식을 박쥐 표식으로 바꿨습니다")
		a.done = true
		return
	case RolePriest:
		p.Mark = MarkClarity
		p.addClue("✝️ 내 표식을 결백 표식으로 바꿨습니다")
		g.record(a.seat, []int{a.seat}, fmt.Sprintf("✝️ %s(성직자): 자기 표식을 결백으로 바꿈", p.Name))
	case RoleApprenticeAssassin:
		if seats := g.seatsWhere(a.seat, func(r string) bool { return r == RoleAssassin }); len(seats) > 0 {
			g.learn(a, seats, "🗡️ 암살자: "+g.names(seats))
			a.done = true
			return
		}
		p.addClue("🗡️ 암살자가 없습니다 — 직접 암살 표식을 주세요")
	case RoleRobber, RoleDrunk:
		if g.shields[a.seat] {
			p.addClue("🛡️ 내 카드에 방패가 있어 바꿀 수 없습니다")
			g.recordIdle(a, "방패 때문에 카드를 바꾸지 못함")
			a.done = true
			return
		}
	}
	if g.prompt(a) == nil {
		a.done = true
	}
}

// wakesAsAny: the seat's night identity (or doppel copy) satisfies pred.
func (g *Game) wakesAsAny(p *Player, pred func(string) bool) bool {
	return pred(p.Wake) || (p.Wake == RoleDoppelganger && pred(p.Dop))
}

// seatsWhere lists the other seats whose night identity satisfies pred.
func (g *Game) seatsWhere(self int, pred func(string) bool) []int {
	var out []int
	for _, q := range g.players {
		if q.Seat != self && g.wakesAsAny(q, pred) {
			out = append(out, q.Seat)
		}
	}
	return out
}

// dreamWolves: the werewolves who stay asleep.
func (g *Game) dreamWolves(self int) []int {
	var out []int
	for _, s := range g.seatsWhere(self, func(r string) bool { return r == RoleDreamWolf }) {
		if !g.players[s].Feared {
			out = append(out, s)
		}
	}
	return out
}

// learnSeats tells the actor which other seats satisfy pred.
func (g *Game) learnSeats(a *actState, label string, pred func(string) bool, withCards bool) {
	seats := g.seatsWhere(a.seat, pred)
	var parts []string
	for _, s := range seats {
		if withCards {
			parts = append(parts, fmt.Sprintf("%s(지금 카드: %s)", g.players[s].Name, roleName(g.cardAt(s).eff())))
		} else {
			parts = append(parts, g.players[s].Name)
		}
	}
	if len(parts) == 0 {
		parts = []string{"아무도 없습니다"}
	}
	g.learn(a, seats, label+": "+joinNames(parts))
}

func (g *Game) tellWolves(a *actState) {
	p := g.players[a.seat]
	var mates []string
	for _, s := range g.order {
		if s != a.seat {
			mates = append(mates, g.players[s].Name)
		}
	}
	dreams := g.dreamWolves(a.seat)
	text := "🐺 다른 늑대인간: "
	if len(mates) == 0 {
		text += "없음"
	} else {
		text += joinNames(mates)
	}
	if len(dreams) > 0 {
		text += " · 잠자는 늑대인간: " + g.names(dreams)
	}
	p.addClue(text)
	if len(g.order) == 1 && len(dreams) == 0 {
		a.stage = "lonewolf"
		return
	}
	a.done = true
}

// prompt describes what the actor must choose now (nil = nothing).
func (g *Game) prompt(a *actState) *Prompt {
	if a.done {
		return nil
	}
	seat := a.seat
	pr := &Prompt{Role: a.role}
	pick := func(label string, targets []int, count int, optional bool) *Prompt {
		if len(targets) < count {
			if optional {
				return &Prompt{Role: a.role, Label: label + " (고를 수 있는 대상이 없습니다)", Optional: true}
			}
			return nil
		}
		pr.Label, pr.Targets, pr.Count, pr.Optional = label, targets, count, optional
		return pr
	}
	choose := func(label string, optional bool, cs ...Choice) *Prompt {
		pr.Label, pr.Choices, pr.Optional = label, cs, optional
		return pr
	}
	switch a.stage {
	case RoleDoppelganger:
		return pick("🎭 직업을 따라 할 사람의 카드를 보세요", g.others(seat, true), 1, false)
	case RoleCopycat:
		return pick("🐈 가운데 카드 1장을 보고 그 직업이 되세요", g.centerPositions(), 1, false)
	case "lonewolf":
		return pick("🐺 혼자인 늑대: 가운데 카드 1장을 볼 수 있습니다", g.centerPositions(), 1, true)
	case RoleAlphaWolf:
		return pick("🌑 늑대 자리 카드와 바꿀 사람(늑대 아님)을 고르세요", without(g.others(seat, true), g.awakeWolves...), 1, false)
	case RoleMysticWolf:
		return pick("🌒 카드를 볼 사람을 고르세요", g.others(seat, true), 1, true)
	case RoleTapper:
		return choose("👉 어깨를 두드릴 이웃을 고르세요", false,
			Choice{"left", "← " + g.players[g.left(seat)].Name}, Choice{"right", g.players[g.right(seat)].Name + " →"})
	case RoleDiseased:
		return choose("🤢 질병 표식을 줄 이웃을 고르세요", false,
			Choice{"left", "← " + g.players[g.left(seat)].Name}, Choice{"right", g.players[g.right(seat)].Name + " →"})
	case RoleSeer:
		return choose("🔮 무엇을 볼까요?", true, Choice{"player", "한 사람의 카드"}, Choice{"center", "가운데 카드 2장"})
	case "seer_player":
		return pick("🔮 카드를 볼 사람을 고르세요", g.others(seat, true), 1, false)
	case "seer_center":
		return pick("🔮 가운데 카드 2장을 고르세요", g.centerPositions(), 2, false)
	case RoleApprenticeSeer:
		return pick("🔍 가운데 카드 1장을 고르세요", g.centerPositions(), 1, true)
	case RoleInvestigator:
		return pick("🕵️ 카드를 볼 사람을 고르세요 (최대 2명)", g.others(seat, true), 1, true)
	case "pi2":
		return pick("🕵️ 한 명 더 볼 수 있습니다", without(g.others(seat, true), a.first), 1, true)
	case RoleMarksman:
		return pick("🎯 카드를 볼 사람을 고르세요", g.others(seat, true), 1, true)
	case "mk_mark":
		return pick("🎯 표식을 볼 사람을 고르세요", without(g.others(seat, false), a.first), 1, true)
	case RoleRobber:
		return pick("🦹 카드를 훔칠 사람을 고르세요", g.others(seat, true), 1, true)
	case RoleWitch:
		return pick("🧹 가운데 카드 1장을 볼 수 있습니다", g.centerPositions(), 1, true)
	case "witch_give":
		return pick(fmt.Sprintf("🧹 본 카드(%s)를 누구와 바꿀까요? (나 포함)", roleName(g.cardAt(a.first).eff())), g.everyone(true), 1, false)
	case RolePickpocket:
		return pick("👛 표식을 바꿀 사람을 고르세요", g.others(seat, false), 1, true)
	case RoleTroublemaker:
		return pick("🃏 카드를 맞바꿀 두 사람을 고르세요", g.others(seat, true), 2, true)
	case RoleVillageIdiot:
		return choose("🤪 나를 뺀 모두의 카드를 옮길까요?", false,
			Choice{"left", "← 모두 왼쪽 사람에게"}, Choice{"right", "모두 오른쪽 사람에게 →"}, Choice{"none", "옮기지 않기"})
	case RoleGremlin:
		return choose("👺 무엇을 맞바꿀까요?", true, Choice{"cards", "두 사람의 카드"}, Choice{"marks", "두 사람의 표식"})
	case "gr_cards":
		return pick("👺 카드를 맞바꿀 두 사람 (나 포함)", g.everyone(true), 2, false)
	case "gr_marks":
		return pick("👺 표식을 맞바꿀 두 사람 (나 포함)", g.everyone(false), 2, false)
	case RoleDrunk:
		return pick("🍺 내 카드와 바꿀 가운데 카드를 고르세요 (보지 못함)", g.centerPositions(), 1, false)
	case RoleRevealer:
		return pick("💡 뒤집을 카드를 고르세요", g.others(seat, true), 1, true)
	case RoleCurator:
		var ts []int
		for _, s := range g.everyone(true) {
			if g.players[s].Artifact == "" {
				ts = append(ts, s)
			}
		}
		if len(g.artPool) == 0 {
			ts = nil
		}
		return pick("🏺 유물을 올려 둘 사람을 고르세요 (나 포함)", ts, 1, true)
	case RoleSentinel:
		return pick("🛡️ 방패를 줄 사람을 고르세요", g.others(seat, true), 1, true)
	case "vampire":
		var picks []string
		for _, s := range g.order {
			if t, ok := g.vampPicks[s]; ok {
				picks = append(picks, fmt.Sprintf("%s → %s", g.players[s].Name, g.players[t].Name))
			}
		}
		p := pick("🧛 뱀파이어 표식을 줄 사람을 고르세요", without(g.everyone(false), g.order...), 1, false)
		if p != nil && len(picks) > 0 {
			p.Note = "무리의 선택: " + joinNames(picks)
		}
		return p
	case RoleCount:
		return pick("🦇 공포 표식을 줄 사람을 고르세요", without(g.others(seat, false), append(append([]int(nil), g.awakeVamps...), g.vampTarget)...), 1, false)
	case RoleCupid:
		return pick("💘 사랑 표식을 줄 두 사람 (나 포함)", g.everyone(false), 2, false)
	case RoleInstigator:
		return pick("📣 배신 표식을 줄 사람 (나 포함)", g.everyone(false), 1, false)
	case RolePriest:
		return pick("✝️ 결백 표식을 줄 사람을 한 명 더 고를 수 있습니다", g.others(seat, false), 1, true)
	case RoleAssassin, RoleApprenticeAssassin:
		return pick("🗡️ 암살 표식을 줄 사람 (나 포함)", g.everyone(false), 1, false)
	}
	return nil
}

// act applies one answer to the actor's current prompt.
func (g *Game) act(a *actState, choice string, targets []int) error {
	pr := g.prompt(a)
	if pr == nil {
		a.done = true
		return errors.New("지금 할 행동이 없습니다")
	}
	p := g.players[a.seat]
	if choice == "skip" {
		if !pr.Optional {
			return errors.New("이 행동은 건너뛸 수 없습니다")
		}
		g.skip(a)
		return nil
	}
	if len(pr.Choices) > 0 {
		valid := false
		for _, c := range pr.Choices {
			valid = valid || c.ID == choice
		}
		if !valid {
			return errors.New("선택지를 다시 고르세요")
		}
		return g.applyChoice(a, choice)
	}
	if len(targets) != pr.Count {
		return fmt.Errorf("%d개를 골라야 합니다", pr.Count)
	}
	seen := map[int]bool{}
	for _, t := range targets {
		if !contains(pr.Targets, t) || seen[t] {
			return errors.New("고를 수 없는 대상입니다")
		}
		seen[t] = true
	}
	t := targets[0]
	name := p.Name
	view := func(pos int) string { return roleName(g.cardAt(pos).eff()) }
	switch a.stage {
	case RoleDoppelganger:
		x := g.cardAt(t).eff()
		p.Dop = x
		g.cards[g.pos[a.seat]].As = x
		g.auraSeen[a.seat] = true
		p.addClue(fmt.Sprintf("🎭 %s님의 카드는 %s — 이제 나는 %s입니다", g.players[t].Name, roleName(x), roleName(x)))
		g.record(a.seat, []int{t}, fmt.Sprintf("🎭 %s(도플갱어): %s님의 카드를 보고 %s 복사", name, g.players[t].Name, roleName(x)))
		if dopImmediate[x] {
			g.begin(a, x, Step{Role: x})
			return nil
		}
		a.done = true
	case RoleCopycat:
		x := g.cardAt(t).eff()
		p.Wake = x
		g.cards[g.pos[a.seat]].As = x
		g.auraSeen[a.seat] = true
		p.addClue(fmt.Sprintf("🐈 %s: %s — 이제 나는 %s입니다", g.posLabel(t), roleName(x), roleName(x)))
		g.record(a.seat, []int{t}, fmt.Sprintf("🐈 %s(카피캣): %s(%s)를 보고 그 직업이 됨", name, g.posLabel(t), roleName(x)))
		a.done = true
	case "lonewolf":
		g.auraSeen[a.seat] = true
		p.addClue(fmt.Sprintf("🐺 %s: %s", g.posLabel(t), view(t)))
		g.record(a.seat, []int{t}, fmt.Sprintf("🐺 %s(혼자인 늑대): %s(%s)를 봄", name, g.posLabel(t), view(t)))
		a.done = true
	case RoleAlphaWolf:
		slot := g.n + 3
		g.swap(t, slot)
		g.auraSeen[a.seat] = true
		p.addClue(fmt.Sprintf("🌑 늑대 자리 카드를 %s님에게 주었습니다 (이제 늑대인간)", g.players[t].Name))
		g.record(a.seat, []int{t, slot}, fmt.Sprintf("🌑 %s(태초의 늑대인간): 늑대 자리 카드를 %s님과 바꿈", name, g.players[t].Name))
		a.done = true
	case RoleMysticWolf, "seer_player", RoleApprenticeSeer:
		g.auraSeen[a.seat] = true
		if a.stage == RoleApprenticeSeer {
			delete(g.auraSeen, a.seat) // the apprentice seer is not on the aura seer's list
		}
		p.addClue(fmt.Sprintf("%s %s: %s", roleMeta(a.role).Icon, g.posLabel(t), view(t)))
		g.record(a.seat, []int{t}, fmt.Sprintf("%s %s(%s): %s(%s)를 봄", roleMeta(a.role).Icon, name, roleMeta(a.role).Name, g.posLabel(t), view(t)))
		a.done = true
	case "seer_center":
		g.auraSeen[a.seat] = true
		u := targets[1]
		p.addClue(fmt.Sprintf("🔮 %s: %s · %s: %s", g.posLabel(t), view(t), g.posLabel(u), view(u)))
		g.record(a.seat, []int{t, u}, fmt.Sprintf("🔮 %s(예언자): %s(%s), %s(%s)를 봄", name, g.posLabel(t), view(t), g.posLabel(u), view(u)))
		a.done = true
	case RoleInvestigator, "pi2":
		g.auraSeen[a.seat] = true
		x := g.cardAt(t).eff()
		p.addClue(fmt.Sprintf("🕵️ %s님의 카드: %s", g.players[t].Name, roleName(x)))
		g.record(a.seat, []int{t}, fmt.Sprintf("🕵️ %s(심령 수사관): %s님의 카드(%s)를 봄", name, g.players[t].Name, roleName(x)))
		if isTannerOrMonster(x) {
			become := RoleTanner
			if isWerewolfRole(x) {
				become = RoleWerewolf
			} else if isVampireRole(x) {
				become = RoleVampire
			}
			g.cards[g.pos[a.seat]].As = become
			p.addClue(fmt.Sprintf("🕵️ 나는 이제 %s입니다", roleName(become)))
			g.record(a.seat, []int{a.seat}, fmt.Sprintf("🕵️ %s → %s(으)로 변함", name, roleName(become)))
			a.done = true
			return nil
		}
		if a.stage == RoleInvestigator {
			a.first = t
			a.stage = "pi2"
			return nil
		}
		a.done = true
	case RoleMarksman:
		g.auraSeen[a.seat] = true
		p.addClue(fmt.Sprintf("🎯 %s님의 카드: %s", g.players[t].Name, view(t)))
		g.record(a.seat, []int{t}, fmt.Sprintf("🎯 %s(저격수): %s님의 카드(%s)를 봄", name, g.players[t].Name, view(t)))
		a.first = t
		a.stage = "mk_mark"
	case "mk_mark":
		p.addClue(fmt.Sprintf("🎯 %s님의 표식: %s", g.players[t].Name, markName(g.players[t].Mark)))
		g.record(a.seat, []int{t}, fmt.Sprintf("🎯 %s(저격수): %s님의 표식(%s)을 봄", name, g.players[t].Name, markName(g.players[t].Mark)))
		a.done = true
	case RoleRobber:
		g.swap(a.seat, t)
		g.auraSeen[a.seat] = true
		p.addClue(fmt.Sprintf("🦹 %s님과 카드를 바꿨습니다. 새 카드: %s", g.players[t].Name, view(a.seat)))
		g.record(a.seat, []int{a.seat, t}, fmt.Sprintf("🦹 %s(강도): %s님과 카드를 바꿔 %s 카드를 가져감", name, g.players[t].Name, view(a.seat)))
		a.done = true
	case RoleWitch:
		g.auraSeen[a.seat] = true
		p.addClue(fmt.Sprintf("🧹 %s: %s", g.posLabel(t), view(t)))
		g.record(a.seat, []int{t}, fmt.Sprintf("🧹 %s(마녀): %s(%s)를 봄", name, g.posLabel(t), view(t)))
		a.first = t
		a.stage = "witch_give"
	case "witch_give":
		g.swap(a.first, t)
		p.addClue(fmt.Sprintf("🧹 그 카드를 %s님에게 주었습니다", g.players[t].Name))
		g.record(a.seat, []int{a.first, t}, fmt.Sprintf("🧹 %s(마녀): %s를 %s님과 바꿈", name, g.cardLabel(a.first), g.players[t].Name))
		a.done = true
	case RolePickpocket:
		q := g.players[t]
		p.Mark, q.Mark = q.Mark, p.Mark
		p.SeenMark = p.Mark
		p.addClue(fmt.Sprintf("👛 %s님과 표식을 바꿨습니다. 새 표식: %s", q.Name, markName(p.Mark)))
		g.record(a.seat, []int{a.seat, t}, fmt.Sprintf("👛 %s(소매치기): %s님과 표식을 바꿈 (%s)", name, q.Name, markName(p.Mark)))
		a.done = true
	case RoleTroublemaker:
		u := targets[1]
		g.swap(t, u)
		g.auraSeen[a.seat] = true
		p.addClue(fmt.Sprintf("🃏 %s님과 %s님의 카드를 맞바꿨습니다", g.players[t].Name, g.players[u].Name))
		g.record(a.seat, []int{t, u}, fmt.Sprintf("🃏 %s(말썽쟁이): %s님과 %s님의 카드를 맞바꿈", name, g.players[t].Name, g.players[u].Name))
		a.done = true
	case "gr_cards":
		u := targets[1]
		g.swap(t, u)
		p.addClue(fmt.Sprintf("👺 %s님과 %s님의 카드를 맞바꿨습니다", g.players[t].Name, g.players[u].Name))
		g.record(a.seat, []int{t, u}, fmt.Sprintf("👺 %s(그렘린): %s님과 %s님의 카드를 맞바꿈", name, g.players[t].Name, g.players[u].Name))
		a.done = true
	case "gr_marks":
		u := targets[1]
		g.players[t].Mark, g.players[u].Mark = g.players[u].Mark, g.players[t].Mark
		p.addClue(fmt.Sprintf("👺 %s님과 %s님의 표식을 맞바꿨습니다", g.players[t].Name, g.players[u].Name))
		g.record(a.seat, []int{t, u}, fmt.Sprintf("👺 %s(그렘린): %s님과 %s님의 표식을 맞바꿈", name, g.players[t].Name, g.players[u].Name))
		a.done = true
	case RoleDrunk:
		g.swap(a.seat, t)
		p.addClue(fmt.Sprintf("🍺 %s와 내 카드를 바꿨습니다 (새 카드는 모름)", g.cardLabel(t)))
		g.record(a.seat, []int{a.seat, t}, fmt.Sprintf("🍺 %s(주정뱅이): %s와 바꿔 %s 카드를 받음", name, g.cardLabel(t), view(a.seat)))
		a.done = true
	case RoleRevealer:
		x := g.cardAt(t).eff()
		if isTannerOrMonster(x) {
			p.addClue(fmt.Sprintf("💡 %s님의 카드: %s — 다시 덮었습니다", g.players[t].Name, roleName(x)))
			g.record(a.seat, []int{t}, fmt.Sprintf("💡 %s(계시자): %s님의 카드(%s)를 보고 다시 덮음", name, g.players[t].Name, roleName(x)))
		} else {
			g.faceUp[t] = x
			p.addClue(fmt.Sprintf("💡 %s님의 카드(%s)를 공개해 두었습니다", g.players[t].Name, roleName(x)))
			g.addLog(fmt.Sprintf("💡 %s님의 카드가 앞면으로 놓여 있습니다: %s", g.players[t].Name, roleName(x)))
			g.record(a.seat, []int{t}, fmt.Sprintf("💡 %s(계시자): %s님의 카드(%s)를 공개", name, g.players[t].Name, roleName(x)))
		}
		a.done = true
	case RoleCurator:
		i := g.rng.Intn(len(g.artPool))
		art := g.artPool[i]
		g.artPool = append(g.artPool[:i:i], g.artPool[i+1:]...)
		g.players[t].Artifact = art
		p.addClue(fmt.Sprintf("🏺 %s님의 카드에 유물을 올려 두었습니다", g.players[t].Name))
		g.addLog(fmt.Sprintf("🏺 %s님의 카드 위에 유물이 놓였습니다.", g.players[t].Name))
		g.record(a.seat, []int{t}, fmt.Sprintf("🏺 %s(유물 관리자): %s님에게 %s 줌", name, g.players[t].Name, artifactNames[art]))
		a.done = true
	case RoleSentinel:
		g.shields[t] = true
		p.addClue(fmt.Sprintf("🛡️ %s님의 카드에 방패를 놓았습니다", g.players[t].Name))
		g.addLog(fmt.Sprintf("🛡️ %s님의 카드에 방패가 놓였습니다.", g.players[t].Name))
		g.record(a.seat, []int{t}, fmt.Sprintf("🛡️ %s(경비병): %s님에게 방패를 줌", name, g.players[t].Name))
		a.done = true
	case "vampire":
		g.vampPicks[a.seat] = t
		a.done = true
	case RoleCount:
		g.players[t].Mark = MarkFear
		p.addClue(fmt.Sprintf("🦇 %s님에게 공포 표식을 주었습니다", g.players[t].Name))
		g.record(a.seat, []int{t}, fmt.Sprintf("🦇 %s(백작): %s님에게 공포 표식을 줌", name, g.players[t].Name))
		a.done = true
	case RoleCupid:
		u := targets[1]
		g.players[t].Mark = MarkLove
		g.players[u].Mark = MarkLove
		p.addClue(fmt.Sprintf("💘 %s님과 %s님에게 사랑 표식을 주었습니다", g.players[t].Name, g.players[u].Name))
		g.record(a.seat, []int{t, u}, fmt.Sprintf("💘 %s(큐피드): %s님과 %s님에게 사랑 표식을 줌", name, g.players[t].Name, g.players[u].Name))
		a.done = true
	case RoleInstigator:
		g.players[t].Mark = MarkTraitor
		p.addClue(fmt.Sprintf("📣 %s님에게 배신 표식을 주었습니다", g.players[t].Name))
		g.record(a.seat, []int{t}, fmt.Sprintf("📣 %s(선동가): %s님에게 배신 표식을 줌", name, g.players[t].Name))
		a.done = true
	case RolePriest:
		g.players[t].Mark = MarkClarity
		p.addClue(fmt.Sprintf("✝️ %s님의 표식도 결백 표식으로 바꿨습니다", g.players[t].Name))
		g.record(a.seat, []int{t}, fmt.Sprintf("✝️ %s(성직자): %s님의 표식을 결백으로 바꿈", name, g.players[t].Name))
		a.done = true
	case RoleAssassin, RoleApprenticeAssassin:
		g.players[t].Mark = MarkAssassin
		p.addClue(fmt.Sprintf("🗡️ %s님에게 암살 표식을 주었습니다", g.players[t].Name))
		g.record(a.seat, []int{t}, fmt.Sprintf("🗡️ %s(%s): %s님에게 암살 표식을 줌", name, roleMeta(a.role).Name, g.players[t].Name))
		a.done = true
	default:
		return errors.New("지금 할 행동이 없습니다")
	}
	return nil
}

func (g *Game) applyChoice(a *actState, choice string) error {
	p := g.players[a.seat]
	switch a.stage {
	case RoleSeer:
		a.stage = "seer_" + choice
	case RoleGremlin:
		a.stage = "gr_" + choice
	case RoleTapper:
		t := g.left(a.seat)
		side := "오른쪽"
		if choice == "right" {
			t = g.right(a.seat)
			side = "왼쪽"
		}
		g.players[t].addClue(fmt.Sprintf("👉 %s에 앉은 %s님이 어깨를 두드렸습니다 — 툭툭이가 옆에 있습니다", side, p.Name))
		p.addClue(fmt.Sprintf("👉 %s님의 어깨를 두드렸습니다", g.players[t].Name))
		g.record(a.seat, []int{t}, fmt.Sprintf("👉 %s(툭툭이): %s님의 어깨를 두드림", p.Name, g.players[t].Name))
		a.done = true
	case RoleDiseased:
		t := g.left(a.seat)
		if choice == "right" {
			t = g.right(a.seat)
		}
		g.players[t].Mark = MarkDisease
		p.addClue(fmt.Sprintf("🤢 %s님에게 질병 표식을 주었습니다", g.players[t].Name))
		g.record(a.seat, []int{t}, fmt.Sprintf("🤢 %s(감염자): %s님에게 질병 표식을 줌", p.Name, g.players[t].Name))
		a.done = true
	case RoleVillageIdiot:
		if choice != "none" {
			g.rotateOthers(a.seat, choice == "left")
			g.auraSeen[a.seat] = true
			dir := map[bool]string{true: "왼쪽", false: "오른쪽"}[choice == "left"]
			p.addClue(fmt.Sprintf("🤪 나를 뺀 모두의 카드를 %s으로 한 칸씩 옮겼습니다", dir))
			g.record(a.seat, without(g.everyone(true), a.seat), fmt.Sprintf("🤪 %s(동네 얼간이): 모두의 카드를 %s으로 옮김", p.Name, dir))
		} else {
			p.addClue("🤪 카드를 옮기지 않았습니다")
			g.recordIdle(a, "카드를 옮기지 않음")
		}
		a.done = true
	default:
		return errors.New("선택지를 다시 고르세요")
	}
	if !a.done && g.prompt(a) == nil {
		a.done = true
	}
	return nil
}

func (g *Game) skip(a *actState) {
	switch a.stage {
	case RoleMarksman:
		a.stage = "mk_mark"
		if g.prompt(a) != nil {
			return
		}
	}
	// Only a turn with nothing done in it: a second look may be passed up.
	if a.first < 0 && a.role != RolePriest {
		g.recordIdle(a, "아무것도 하지 않음")
	}
	a.done = true
}

// rotateOthers moves every card except the idiot's and shielded ones one
// seat over (left = to the lower-numbered neighbour).
func (g *Game) rotateOthers(idiot int, left bool) {
	var seats []int
	for s := 0; s < g.n; s++ {
		if s != idiot && !g.shields[s] {
			seats = append(seats, s)
		}
	}
	k := len(seats)
	if k < 2 {
		return
	}
	old := make([]int, k)
	for i, s := range seats {
		old[i] = g.pos[s]
	}
	for i, s := range seats {
		if left {
			g.pos[s] = old[(i+1)%k]
		} else {
			g.pos[s] = old[(i-1+k)%k]
		}
	}
}
