package tabula

import (
	"errors"
	"fmt"
	"sort"

	"webboardgames/internal/game"
)

func (g *Game) resetNight() {
	g.wolfVotes = map[int]int{}
	g.seerTargets = map[int]int{}
	g.guardTarget = -1
	g.owlTarget = -1
	g.shamanTarget = -1
	g.mythoTarget = -1
	g.witchHealed = false
	g.witchPoison = -1
	g.witchDone = false
	g.wolfVictim = -1
	g.darkTarget = -1
	g.santaTarget = -1
	g.portraitPick = -1
	g.skullPick = -1
	g.necroChosen = false
	g.necroUse = false
	g.twoChosen = false
	g.twoTarget = -1
}

func (g *Game) nightAttackActive() bool {
	return g.day > 1 || g.opts.FirstNightAttack
}

// seerNight reports whether investigations run tonight.
func (g *Game) seerNight() bool {
	return g.day > 1 || g.opts.SeerFirstNight
}

// Night powers: can* says the seat may (re)choose tonight; owes* says it
// still has to answer before the night can end early.

func (g *Game) canPortrait(p *Player) bool {
	return g.day == 1 && p.Alive && p.Role == RolePortrait && g.portraitHolder < 0 && g.livingCount() > 1
}

func (g *Game) canSkull(p *Player) bool {
	if !p.Alive || g.livingCount() <= 1 {
		return false
	}
	if g.day == 1 {
		return p.Role == RoleAvenger && g.skullHolder < 0
	}
	return p.Seat == g.skullHolder
}

// The necromancer acts alive or dead, until the power is spent.
func (g *Game) canNecro(p *Player) bool {
	return p.Role == RoleNecro && !p.PowerUsed && g.nightAttackActive()
}

func (g *Game) canTwoFaced(p *Player) bool {
	return g.day > 1 && p.Alive && p.Role == RoleTwoFaced && !p.PowerUsed
}

func (g *Game) canSanta(p *Player) bool {
	return p.Alive && p.Seat == g.santaHolder && g.livingCount() > 1
}

func (g *Game) owesPowers(p *Player) bool {
	return (g.canPortrait(p) && g.portraitPick < 0) ||
		(g.canSkull(p) && g.skullPick < 0) ||
		(g.canNecro(p) && !g.necroChosen) ||
		(g.canTwoFaced(p) && !g.twoChosen) ||
		(g.canSanta(p) && g.santaTarget < 0)
}

func (g *Game) pendingNightSeats() []int {
	seen := map[int]bool{}
	for _, p := range g.players {
		owes := false
		if p.Alive && g.nightAttackActive() && isWolfTeam(p.Role) {
			if _, voted := g.wolfVotes[p.Seat]; !voted {
				owes = true
			}
		}
		if p.Alive && g.day == 1 && p.Role == RoleCupid && g.cupidPair[0] < 0 {
			owes = true
		}
		if p.Alive && g.seerNight() && isSeerLike(p.Role) {
			if _, done := g.seerTargets[p.Seat]; !done {
				owes = true
			}
		}
		if p.Alive && g.seerNight() && p.Role == RoleDarkSeer && g.darkTarget < 0 {
			owes = true
		}
		if p.Alive && p.Role == RoleShamanWolf && g.shamanTarget < 0 {
			owes = true
		}
		if p.Alive && g.nightAttackActive() && p.Role == RoleBodyguard && g.guardTarget < 0 && g.hasLegalGuardTarget(p.Seat) {
			owes = true
		}
		if p.Alive && g.day > 1 && p.Role == RoleOwl && g.owlTarget < 0 {
			owes = true
		}
		if p.Alive && g.day == 2 && p.Role == RoleMytho && g.mythoTarget < 0 {
			owes = true
		}
		if g.owesPowers(p) {
			owes = true
		}
		if owes {
			seen[p.Seat] = true
		}
	}
	var out []int
	for s := range seen {
		out = append(out, s)
	}
	sort.Ints(out)
	return out
}

func (g *Game) hasLegalGuardTarget(seat int) bool {
	last := g.players[seat].LastGuard
	for _, o := range g.players {
		if o.Alive && o.Seat != seat && o.Seat != last {
			return true
		}
	}
	return false
}

func (g *Game) livingOther(seat, target int) error {
	if target < 0 || target >= len(g.players) || !g.players[target].Alive {
		return errors.New("살아있는 플레이어를 선택하세요")
	}
	if target == seat {
		return errors.New("자기 자신은 고를 수 없습니다")
	}
	return nil
}

func (g *Game) applyNightTarget(seat int, kind string, target int) (game.ActionResult, error) {
	if g.phase != PhaseNight {
		return game.ActionResult{}, errors.New("밤 행동 시간이 아닙니다")
	}
	p := g.players[seat]
	// The necromancer is the one night role a dead player still uses.
	if !p.Alive && kind != "necro" {
		return game.ActionResult{}, errors.New("사망한 플레이어는 행동할 수 없습니다")
	}

	switch kind {
	case "wolf":
		if !isWolfTeam(p.Role) {
			return game.ActionResult{}, errors.New("늑대만 습격 대상을 고를 수 있습니다")
		}
		if !g.nightAttackActive() {
			return game.ActionResult{}, errors.New("첫날 밤에는 습격할 수 없습니다")
		}
		if err := g.livingOther(seat, target); err != nil {
			return game.ActionResult{}, err
		}
		if isWolfTeam(g.players[target].Role) && p.Role != RoleTraitorWolf {
			return game.ActionResult{}, errors.New("동료 늑대는 습격할 수 없습니다")
		}
		g.wolfVotes[seat] = target
	case "seer":
		if !isSeerLike(p.Role) {
			return game.ActionResult{}, errors.New("예언자만 사용할 수 있습니다")
		}
		if !g.seerNight() {
			return game.ActionResult{}, errors.New("첫날 밤에는 조사할 수 없습니다")
		}
		if err := g.livingOther(seat, target); err != nil {
			return game.ActionResult{}, err
		}
		g.seerTargets[seat] = target
	case "dark":
		if p.Role != RoleDarkSeer || !g.seerNight() {
			return game.ActionResult{}, errors.New("지금은 조사할 수 없습니다")
		}
		if err := g.livingOther(seat, target); err != nil {
			return game.ActionResult{}, err
		}
		g.darkTarget = target
	case "shaman":
		if p.Role != RoleShamanWolf {
			return game.ActionResult{}, errors.New("주술 늑대만 사용할 수 있습니다")
		}
		if err := g.livingOther(seat, target); err != nil {
			return game.ActionResult{}, err
		}
		g.shamanTarget = target
	case "guard":
		if p.Role != RoleBodyguard || !g.nightAttackActive() {
			return game.ActionResult{}, errors.New("지금은 보호할 수 없습니다")
		}
		if err := g.livingOther(seat, target); err != nil {
			return game.ActionResult{}, err
		}
		if target == p.LastGuard {
			return game.ActionResult{}, errors.New("지난 밤에 지킨 사람은 연속으로 지킬 수 없습니다")
		}
		g.guardTarget = target
	case "owl":
		if p.Role != RoleOwl || g.day == 1 {
			return game.ActionResult{}, errors.New("지금은 지목할 수 없습니다")
		}
		if err := g.livingOther(seat, target); err != nil {
			return game.ActionResult{}, err
		}
		g.owlTarget = target
	case "mytho":
		if p.Role != RoleMytho || g.day != 2 {
			return game.ActionResult{}, errors.New("둘째 날 밤에만 복사할 수 있습니다")
		}
		if err := g.livingOther(seat, target); err != nil {
			return game.ActionResult{}, err
		}
		g.mythoTarget = target
	case "santa":
		if !g.canSanta(p) {
			return game.ActionResult{}, errors.New("산타 카드를 가진 사람만 쓸 수 있습니다")
		}
		if err := g.livingOther(seat, target); err != nil {
			return game.ActionResult{}, err
		}
		g.santaTarget = target
	case "portrait":
		if !g.canPortrait(p) {
			return game.ActionResult{}, errors.New("지금은 초상화를 줄 수 없습니다")
		}
		if err := g.livingOther(seat, target); err != nil {
			return game.ActionResult{}, err
		}
		g.portraitPick = target
	case "skull":
		if !g.canSkull(p) {
			return game.ActionResult{}, errors.New("지금은 해골 패를 놓을 수 없습니다")
		}
		if err := g.livingOther(seat, target); err != nil {
			return game.ActionResult{}, err
		}
		g.skullPick = target
	case "necro":
		if !g.canNecro(p) {
			return game.ActionResult{}, errors.New("지금은 강령술을 쓸 수 없습니다")
		}
		g.necroChosen = true
		g.necroUse = target >= 0
	case "twofaced":
		if !g.canTwoFaced(p) {
			return game.ActionResult{}, errors.New("지금은 능력을 쓸 수 없습니다")
		}
		if target >= 0 {
			if err := g.livingOther(seat, target); err != nil {
				return game.ActionResult{}, err
			}
		}
		g.twoChosen = true
		g.twoTarget = target
	default:
		return game.ActionResult{}, errors.New("알 수 없는 밤 능력입니다")
	}

	if len(g.pendingNightSeats()) == 0 {
		return g.finishNightPhase(), nil
	}
	return game.ActionResult{}, nil
}

func (g *Game) applyCupidLink(seat int, targets []int) (game.ActionResult, error) {
	if g.phase != PhaseNight || g.day != 1 {
		return game.ActionResult{}, errors.New("첫날 밤에만 연인을 지정할 수 있습니다")
	}
	p := g.players[seat]
	if !p.Alive || p.Role != RoleCupid {
		return game.ActionResult{}, errors.New("큐피드만 사용할 수 있습니다")
	}
	if len(targets) != 2 || targets[0] == targets[1] {
		return game.ActionResult{}, errors.New("서로 다른 2명을 선택하세요")
	}
	for _, t := range targets {
		if t < 0 || t >= len(g.players) || !g.players[t].Alive {
			return game.ActionResult{}, errors.New("살아있는 플레이어만 선택할 수 있습니다")
		}
	}
	a, b := targets[0], targets[1]
	g.cupidPair = [2]int{a, b}
	g.players[a].Lover = b
	g.players[b].Lover = a
	g.players[a].addClue(1, fmt.Sprintf("💘 연인으로 연결되었습니다: %s", g.players[b].Name))
	g.players[b].addClue(1, fmt.Sprintf("💘 연인으로 연결되었습니다: %s", g.players[a].Name))
	p.addClue(1, fmt.Sprintf("💘 %s님과 %s님을 연인으로 연결했습니다.", g.players[a].Name, g.players[b].Name))

	if len(g.pendingNightSeats()) == 0 {
		return g.finishNightPhase(), nil
	}
	return game.ActionResult{}, nil
}

func (g *Game) pickWolfVictim() int {
	if !g.nightAttackActive() || len(g.wolfVotes) == 0 {
		return -1
	}
	// The traitor wolf's pick of a packmate overrides the pack.
	for seat, target := range g.wolfVotes {
		tw, tp := g.players[seat], g.players[target]
		if tw.Alive && tw.Role == RoleTraitorWolf && tp.Alive && isWolfTeam(tp.Role) && target != seat {
			return target
		}
	}
	tally := map[int]int{}
	best := 0
	for seat, target := range g.wolfVotes {
		if g.players[seat].Alive && g.players[target].Alive && !isWolfTeam(g.players[target].Role) {
			tally[target]++
			if tally[target] > best {
				best = tally[target]
			}
		}
	}
	if best == 0 {
		return -1
	}
	var top []int
	for t, n := range tally {
		if n == best {
			top = append(top, t)
		}
	}
	sort.Ints(top)
	return top[g.rng.Intn(len(top))]
}

func (g *Game) finishNightPhase() game.ActionResult {
	g.wolfVictim = g.pickWolfVictim()

	// When the witch is switched on, every attack night gets a fixed-length
	// dawn phase. It always runs its full timer, so its presence or length never
	// reveals whether the witch was dealt, is still alive or has potions left.
	if g.opts.possible(RoleWitch) && g.nightAttackActive() {
		g.witchDone = !g.witchCanAct()
		g.setPhase(PhaseWitch)
		return game.ActionResult{}
	}
	return g.resolveNightDeaths()
}

func (g *Game) witchCanAct() bool {
	ws := g.aliveRoleSeat(RoleWitch)
	if ws < 0 {
		return false
	}
	wp := g.players[ws]
	return (wp.WitchHealLeft && g.wolfVictim >= 0) || wp.WitchPoisLeft
}

func (g *Game) applyWitchAction(seat int, heal bool, poison int) (game.ActionResult, error) {
	if g.phase != PhaseWitch || g.witchDone {
		return game.ActionResult{}, errors.New("지금은 마녀 행동 시간이 아닙니다")
	}
	p := g.players[seat]
	if !p.Alive || p.Role != RoleWitch {
		return game.ActionResult{}, errors.New("마녀만 사용할 수 있습니다")
	}
	if heal {
		if !p.WitchHealLeft || g.wolfVictim < 0 {
			return game.ActionResult{}, errors.New("회복약을 사용할 수 없습니다")
		}
		g.witchHealed = true
		p.WitchHealLeft = false
		p.addClue(g.day, fmt.Sprintf("🧪 회복약으로 %s님을 구출했습니다.", g.players[g.wolfVictim].Name))
	}
	if poison >= 0 {
		if !p.WitchPoisLeft {
			return game.ActionResult{}, errors.New("독약이 없습니다")
		}
		if poison >= len(g.players) || !g.players[poison].Alive || poison == seat {
			return game.ActionResult{}, errors.New("다른 생존자를 선택하세요")
		}
		g.witchPoison = poison
		p.WitchPoisLeft = false
		p.addClue(g.day, fmt.Sprintf("🧪 독약으로 %s님을 지목했습니다.", g.players[poison].Name))
	}
	g.witchDone = true
	// The dawn phase keeps running until its timer ends (see finishNightPhase).
	return game.ActionResult{}, nil
}

// lookResult is what an investigator learns about a role.
func lookResult(role string) string {
	if appearsWolf(role) {
		return "늑대"
	}
	return "인간"
}

func (g *Game) resolveNightDeaths() game.ActionResult {
	var afterHeadline []string
	g.reviewNight()

	// 0. Tokens placed or passed tonight land on the table now.
	if g.portraitPick >= 0 && g.players[g.portraitPick].Alive {
		g.portraitHolder = g.portraitPick
		afterHeadline = append(afterHeadline, fmt.Sprintf("🖼️ 초상화가 %s님 앞에 놓였습니다.", g.players[g.portraitHolder].Name))
	}
	if g.skullPick >= 0 && g.players[g.skullPick].Alive {
		g.skullHolder = g.skullPick
		afterHeadline = append(afterHeadline, fmt.Sprintf("☠️ 해골 패가 %s님 앞에 놓였습니다.", g.players[g.skullHolder].Name))
	}

	// 1. Medium check (previous day's lynch).
	if g.day > 1 && g.lastLynched >= 0 {
		if ms := g.aliveRoleSeat(RoleMedium); ms >= 0 {
			lp := g.players[g.lastLynched]
			res := "인간(비늑대)"
			if appearsWolf(lp.Role) {
				res = "늑대"
			}
			g.players[ms].addClue(g.day, fmt.Sprintf("🕯️ 어제 처형된 %s님은 [%s]였습니다.", lp.Name, res))
		}
	}

	// 2. Bodyguard remembers last guard target.
	if bs := g.aliveRoleSeat(RoleBodyguard); bs >= 0 && g.guardTarget >= 0 {
		g.players[bs].LastGuard = g.guardTarget
	}

	// 3. Shaman wolf peek (exact role).
	if ss := g.aliveRoleSeat(RoleShamanWolf); ss >= 0 && g.shamanTarget >= 0 {
		tp := g.players[g.shamanTarget]
		m := roleMeta(tp.Role)
		g.players[ss].addClue(g.day, fmt.Sprintf("🔮 %s님의 직업은 %s %s입니다.", tp.Name, m.Icon, m.Name))
	}

	// 4. Owl mark for next day's runoff.
	g.owlMarked = -1
	if g.owlTarget >= 0 && g.players[g.owlTarget].Alive {
		g.owlMarked = g.owlTarget
	}

	// 5. The pack's attack.
	died := map[int]string{}
	if g.wolfVictim >= 0 {
		vp := g.players[g.wolfVictim]
		switch {
		case vp.Role == RoleDevil:
			g.reviewAttack("악마라서 죽지 않음")
			// Immune, but the first half of the devil's win is now met.
			vp.DevilMarked = true
		case g.guardTarget == g.wolfVictim:
			g.reviewAttack("보디가드가 막음")
		case g.witchHealed:
			g.reviewAttack("마녀가 회복약으로 구함")
		case vp.Role == RoleHamster:
			g.reviewAttack("햄스터인간이라 죽지 않음")
		case vp.ElderShield:
			g.reviewAttack("장로가 한 번 버팀")
			vp.ElderShield = false
			vp.addClue(g.day, "🧓 늑대의 습격을 1회 버텼습니다! 다음 습격엔 사망합니다.")
		default:
			g.reviewAttack("습격 성공")
			died[g.wolfVictim] = "wolf"
		}
	}

	// 5b. Necromancer: tonight's wolf victim rises again.
	if g.necroUse {
		if ns := g.roleSeatAny(RoleNecro); ns >= 0 {
			np := g.players[ns]
			if v := g.wolfVictim; v >= 0 && died[v] == "wolf" && v != ns {
				delete(died, v)
				np.PowerUsed = true
				g.addReview("night", "🧟 %s → %s 되살림", g.reviewName(ns), g.reviewName(v))
				np.addClue(g.day, fmt.Sprintf("🧟 강령술로 %s님을 되살렸습니다.", g.players[v].Name))
				afterHeadline = append(afterHeadline, fmt.Sprintf("🧟 %s님이 늑대에게 쓰러졌지만 좀비가 되어 되살아났습니다!", g.players[v].Name))
			} else {
				np.addClue(g.day, "🧟 오늘 밤엔 되살릴 희생자가 없어 강령술이 그대로 남았습니다.")
			}
		}
	}

	// 6. Investigations. Seer-likes kill the hamster they look at.
	for _, sp := range g.players {
		target, ok := g.seerTargets[sp.Seat]
		if !ok || !sp.Alive || !isSeerLike(sp.Role) {
			continue
		}
		tp := g.players[target]
		icon := roleMeta(sp.Role).Icon
		if tp.Role == RoleHamster && tp.Alive {
			died[tp.Seat] = "seer"
			sp.addClue(g.day, fmt.Sprintf("%s %s님은 [인간]으로 보였습니다.", icon, tp.Name))
		} else if appearsWolf(tp.Role) {
			sp.addClue(g.day, fmt.Sprintf("%s %s님은 [늑대]입니다!", icon, tp.Name))
		} else {
			sp.addClue(g.day, fmt.Sprintf("%s %s님은 [인간]입니다.", icon, tp.Name))
		}
	}
	if ds := g.aliveRoleSeat(RoleDarkSeer); ds >= 0 && g.darkTarget >= 0 {
		tp := g.players[g.darkTarget]
		g.players[ds].addClue(g.day, fmt.Sprintf("👁️ %s님은 [%s]입니다.", tp.Name, lookResult(tp.Role)))
	}
	if g.santaHolder >= 0 && g.santaTarget >= 0 && g.players[g.santaHolder].Alive {
		tp := g.players[g.santaTarget]
		answer := "착한 아이 🎁"
		if isNaughty(tp.Role) {
			answer = "나쁜 아이 🪨"
		}
		g.players[g.santaHolder].addClue(g.day, fmt.Sprintf("🎅 %s님은 [%s]입니다.", tp.Name, answer))
	}

	// 7. Witch poison and the two-faced kill (no guard can stop them).
	if g.witchPoison >= 0 {
		died[g.witchPoison] = "witch"
	}
	if ts := g.aliveRoleSeat(RoleTwoFaced); ts >= 0 && g.twoChosen && g.twoTarget >= 0 {
		g.players[ts].PowerUsed = true
		g.players[ts].addClue(g.day, fmt.Sprintf("🌗 %s님을 처치했습니다.", g.players[g.twoTarget].Name))
		if g.players[g.twoTarget].Alive {
			died[g.twoTarget] = "twofaced"
		}
	}

	// 8. Apply mythomaniac copy (Night 2).
	if ms := g.aliveRoleSeat(RoleMytho); ms >= 0 && g.day == 2 && g.mythoTarget >= 0 {
		mp := g.players[ms]
		tp := g.players[g.mythoTarget]
		switch {
		case isWolfTeam(tp.Role):
			mp.Role = RoleWolf
			mp.addClue(g.day, fmt.Sprintf("🎭 %s님을 복사해 🐺 늑대인간이 되었습니다!", tp.Name))
			for _, w := range g.players {
				if w.Seat != mp.Seat && isWolfTeam(w.Role) {
					w.addClue(g.day, fmt.Sprintf("🐺 신화광 %s님이 늑대 진영에 합류했습니다!", mp.Name))
				}
			}
		case isSeerLike(tp.Role):
			mp.Role = RoleSeer
			mp.addClue(g.day, fmt.Sprintf("🎭 %s님을 복사해 🌙 예언자가 되었습니다!", tp.Name))
		default:
			mp.Role = RoleVillager
			mp.addClue(g.day, fmt.Sprintf("🎭 %s님을 복사했지만 평범한 마을주민이 되었습니다.", tp.Name))
		}
	}

	// 9. Apply deaths + cascades.
	deadList := g.applyDeathsWithCascade(died)

	// 10. Detector counts the evil still alive (from night 2).
	if dt := g.aliveRoleSeat(RoleDetector); dt >= 0 && g.day > 1 {
		n := 0
		for _, p := range g.players {
			if p.Alive && isEvil(p.Role) {
				n++
			}
		}
		g.players[dt].addClue(g.day, fmt.Sprintf("🔍 지금 살아 있는 악한 존재는 %d명입니다.", n))
	}

	if len(deadList) == 0 {
		if g.day == 1 && !g.opts.FirstNightAttack {
			g.addPublicLog("☀️ 날이 밝았습니다. 평화로운 밤이었습니다.")
		} else {
			g.addPublicLog("☀️ 날이 밝았습니다. 간밤에 아무도 죽지 않았습니다!")
		}
	} else {
		var labels []string
		for _, s := range deadList {
			labels = append(labels, g.deathLabel(s))
		}
		g.addPublicLog(fmt.Sprintf("☀️ 날이 밝았습니다. 간밤의 사망자: %s", joinNames(labels)))
	}
	headline := g.publicLog[len(g.publicLog)-1].Text
	for _, l := range afterHeadline {
		g.addPublicLog(l)
	}
	g.flushPendingLogs()
	if g.owlMarked >= 0 && g.players[g.owlMarked].Alive {
		if g.simpleVoteToday() {
			g.addPublicLog(fmt.Sprintf("🦉 부엉이의 지목: 오늘 투표에서 %s님에게 1표가 추가됩니다.", g.players[g.owlMarked].Name))
		} else {
			g.addPublicLog(fmt.Sprintf("🦉 부엉이의 지목: 오늘 결선 후보에 %s님이 자동 포함됩니다.", g.players[g.owlMarked].Name))
		}
	}

	evs := []game.Event{g.publicEvent("info", headline, len(deadList) > 0)}
	if g.queueHunters(deadList, PhaseDay) {
		return game.ActionResult{Events: evs}
	}
	return g.afterDeaths(PhaseDay, evs)
}

// roleSeatAny finds the seat holding a role, alive or dead.
func (g *Game) roleSeatAny(role string) int {
	for _, p := range g.players {
		if p.Role == role {
			return p.Seat
		}
	}
	return -1
}

type killOrder struct {
	seat  int
	cause string
	from  int // lover cascade: the lover who died first
}

// applyDeathsWithCascade kills the given seats and everything their deaths
// set off (lovers, the portrait swap, the avenger's skull, the notary's
// wills), queues the cascade lines for after the headline, and returns the
// seats that actually died.
func (g *Game) applyDeathsWithCascade(initial map[int]string) []int {
	var seats []int
	for s := range initial {
		seats = append(seats, s)
	}
	sort.Ints(seats)
	queue := make([]killOrder, 0, len(seats))
	for _, s := range seats {
		queue = append(queue, killOrder{s, initial[s], -1})
	}

	var order []int
	for len(queue) > 0 {
		k := queue[0]
		queue = queue[1:]
		p := g.players[k.seat]
		if !p.Alive {
			continue
		}
		// The portrait's owner hands the death to whoever holds the portrait.
		if p.Role == RolePortrait && p.Trigger && !p.PowerUsed && g.portraitHolder >= 0 && g.portraitHolder != p.Seat && g.players[g.portraitHolder].Alive {
			h := g.portraitHolder
			p.PowerUsed = true
			p.Revealed = true
			g.portraitHolder = -1
			g.pendingLogs = append(g.pendingLogs, fmt.Sprintf("🖼️ %s님은 초상화의 주인이었습니다! 초상화를 받은 %s님이 대신 쓰러졌습니다.", p.Name, g.players[h].Name))
			queue = append(queue, killOrder{h, "portrait", -1})
			continue
		}

		p.Alive = false
		p.DeathDay = g.day
		p.DeathCause = k.cause
		order = append(order, k.seat)
		if k.cause == "lover" && k.from >= 0 {
			g.pendingLogs = append(g.pendingLogs, fmt.Sprintf("💔 %s님이 연인 %s님을 따라 세상을 떠났습니다.", g.deathLabel(k.seat), g.players[k.from].Name))
		}
		if g.willsOpen() {
			p.SealedWill = p.Will
			p.WillSealed = true
		}

		if l := p.Lover; l >= 0 && g.players[l].Alive {
			queue = append(queue, killOrder{l, "lover", k.seat})
		}
		if p.Role == RoleAvenger && p.Trigger && g.skullHolder >= 0 && g.skullHolder != p.Seat && g.players[g.skullHolder].Alive {
			h := g.skullHolder
			p.Revealed = true
			g.skullHolder = -1
			g.pendingLogs = append(g.pendingLogs, fmt.Sprintf("☠️ %s님은 해골의 복수자였습니다! 해골 패를 가진 %s님이 함께 쓰러졌습니다.", p.Name, g.players[h].Name))
			queue = append(queue, killOrder{h, "skull", -1})
		}
		if p.Role == RoleDeadAlive {
			p.Revealed = true
			g.pendingLogs = append(g.pendingLogs, fmt.Sprintf("⚰️ %s님은 산송장이었습니다! 게임이 끝날 때까지 토론과 투표에 계속 참여합니다.", p.Name))
		}
		if p.Role == RoleNotary && !g.notaryDone {
			g.publishWills(p)
		}
	}
	sort.Ints(order)
	return order
}

// publishWills reveals the notary and reads every will sealed so far.
func (g *Game) publishWills(notary *Player) {
	g.notaryDone = true
	notary.Revealed = true
	g.pendingLogs = append(g.pendingLogs, fmt.Sprintf("📜 %s님은 공증인이었습니다! 지금까지 모은 유언장을 낭독합니다.", notary.Name))
	read := 0
	for _, p := range g.players {
		if p.WillSealed && p.SealedWill != "" {
			g.pendingLogs = append(g.pendingLogs, fmt.Sprintf("📜 %s님의 유언: %s", p.Name, p.SealedWill))
			read++
		}
	}
	if read == 0 {
		g.pendingLogs = append(g.pendingLogs, "📜 남겨진 유언장이 없습니다.")
	}
}

func (g *Game) queueHunters(deadSeats []int, nextPhase string) bool {
	var hs []int
	for _, s := range deadSeats {
		p := g.players[s]
		if p.Role == RoleHunter && !p.HunterFired {
			hs = append(hs, s)
		}
	}
	if len(hs) == 0 {
		return false
	}
	g.pendingHunters = append(g.pendingHunters, hs...)
	g.hunterAfterNext = nextPhase
	g.setPhase(PhaseHunter)
	g.addPublicLog(fmt.Sprintf("🏹 사냥꾼 %s님이 마지막 총알을 겨눕니다!", g.players[hs[0]].Name))
	return true
}

func (g *Game) applyHunterShoot(seat, target int) (game.ActionResult, error) {
	if g.phase != PhaseHunter || len(g.pendingHunters) == 0 || g.pendingHunters[0] != seat {
		return game.ActionResult{}, errors.New("사냥꾼 복수 사격 차례가 아닙니다")
	}
	if target < 0 || target >= len(g.players) || !g.players[target].Alive {
		return game.ActionResult{}, errors.New("살아있는 플레이어를 선택하세요")
	}
	g.players[seat].HunterFired = true
	g.pendingHunters = g.pendingHunters[1:]
	died := g.applyDeathsWithCascade(map[int]string{target: "hunter"})
	msg := fmt.Sprintf("🏹 사냥꾼 %s님이 %s님을 쏘아 동반 탈락했습니다!", g.players[seat].Name, g.deathLabel(target))
	g.addPublicLog(msg)
	g.flushPendingLogs()
	evs := []game.Event{g.publicEvent("info", msg, true)}
	if g.queueHunters(died, g.hunterAfterNext) {
		return game.ActionResult{Events: evs}, nil
	}
	if len(g.pendingHunters) > 0 {
		return game.ActionResult{Events: evs}, nil
	}
	return g.afterDeaths(g.hunterAfterNext, evs), nil
}

func (g *Game) autoHunterTimeout() game.ActionResult {
	if len(g.pendingHunters) == 0 {
		return g.afterDeaths(g.hunterAfterNext, nil)
	}
	seat := g.pendingHunters[0]
	g.players[seat].HunterFired = true
	g.pendingHunters = g.pendingHunters[1:]
	msg := fmt.Sprintf("🏹 사냥꾼 %s님이 시간이 지나 방아쇠를 당기지 못했습니다.", g.players[seat].Name)
	g.addPublicLog(msg)
	evs := []game.Event{g.publicEvent("info", msg, false)}
	if len(g.pendingHunters) > 0 {
		return game.ActionResult{Events: evs}
	}
	return g.afterDeaths(g.hunterAfterNext, evs)
}

// passSanta hands the Santa card to the next living player on the left.
func (g *Game) passSanta() {
	if g.santaHolder < 0 {
		return
	}
	n := len(g.players)
	for i := 1; i <= n; i++ {
		s := (g.santaHolder + i) % n
		if g.players[s].Alive {
			if s != g.santaHolder {
				g.santaHolder = s
				g.addPublicLog(fmt.Sprintf("🎅 산타 카드가 %s님에게 넘어갔습니다.", g.players[s].Name))
			}
			return
		}
	}
}

func (g *Game) afterDeaths(nextPhase string, evs []game.Event) game.ActionResult {
	if g.checkWin() {
		evs = append(evs, g.publicEvent("finish", g.winReason, true))
		return game.ActionResult{Events: evs, Finished: true}
	}
	if nextPhase == PhaseNight {
		g.passSanta()
		g.day++
		g.resetNight()
		g.setPhase(PhaseNight)
		msg := fmt.Sprintf("🌙 %d번째 밤이 되었습니다.", g.day)
		g.addPublicLog(msg)
		evs = append(evs, g.publicEvent("info", msg, false))
		return game.ActionResult{Events: evs}
	}
	g.skipReady = map[int]bool{}
	g.nominations = map[int]int{}
	g.votes = map[int]int{}
	g.candidates = nil
	g.setPhase(PhaseDay)
	return game.ActionResult{Events: evs}
}
