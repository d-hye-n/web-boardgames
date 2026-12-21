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
}

func (g *Game) nightAttackActive() bool {
	return g.day > 1 || g.opts.FirstNightAttack
}

func (g *Game) pendingNightSeats() []int {
	seen := map[int]bool{}
	add := func(s int) {
		if s >= 0 && g.players[s].Alive {
			seen[s] = true
		}
	}
	if g.nightAttackActive() {
		for _, p := range g.players {
			if p.Alive && isWolfTeam(p.Role) {
				if _, voted := g.wolfVotes[p.Seat]; !voted {
					add(p.Seat)
				}
			}
		}
	}
	if g.day == 1 && g.cupidPair[0] < 0 {
		if s := g.aliveRoleSeat(RoleCupid); s >= 0 {
			add(s)
		}
	}
	if g.day > 1 || g.opts.SeerFirstNight {
		for _, p := range g.players {
			if p.Alive && p.Role == RoleSeer {
				if _, done := g.seerTargets[p.Seat]; !done {
					add(p.Seat)
				}
			}
		}
	}
	if g.shamanTarget < 0 {
		if s := g.aliveRoleSeat(RoleShamanWolf); s >= 0 {
			add(s)
		}
	}
	if g.nightAttackActive() && g.guardTarget < 0 {
		if s := g.aliveRoleSeat(RoleBodyguard); s >= 0 && g.hasLegalGuardTarget(s) {
			add(s)
		}
	}
	if g.day > 1 {
		if g.owlTarget < 0 {
			if s := g.aliveRoleSeat(RoleOwl); s >= 0 {
				add(s)
			}
		}
	}
	if g.day == 2 && g.mythoTarget < 0 {
		if s := g.aliveRoleSeat(RoleMytho); s >= 0 {
			add(s)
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

func (g *Game) applyNightTarget(seat int, kind string, target int) (game.ActionResult, error) {
	if g.phase != PhaseNight {
		return game.ActionResult{}, errors.New("밤 행동 시간이 아닙니다")
	}
	p := g.players[seat]
	if !p.Alive {
		return game.ActionResult{}, errors.New("사망한 플레이어는 행동할 수 없습니다")
	}
	if target < 0 || target >= len(g.players) || !g.players[target].Alive {
		return game.ActionResult{}, errors.New("살아있는 플레이어를 선택하세요")
	}

	switch kind {
	case "wolf":
		if !isWolfTeam(p.Role) {
			return game.ActionResult{}, errors.New("늑대만 습격 대상을 고를 수 있습니다")
		}
		if !g.nightAttackActive() {
			return game.ActionResult{}, errors.New("첫날 밤에는 습격할 수 없습니다")
		}
		if isWolfTeam(g.players[target].Role) {
			return game.ActionResult{}, errors.New("동료 늑대는 습격할 수 없습니다")
		}
		g.wolfVotes[seat] = target
	case "seer":
		if p.Role != RoleSeer {
			return game.ActionResult{}, errors.New("예언자만 사용할 수 있습니다")
		}
		if g.day == 1 && !g.opts.SeerFirstNight {
			return game.ActionResult{}, errors.New("첫날 밤에는 조사할 수 없습니다")
		}
		if target == seat {
			return game.ActionResult{}, errors.New("자기 자신은 조사할 수 없습니다")
		}
		g.seerTargets[seat] = target
	case "shaman":
		if p.Role != RoleShamanWolf {
			return game.ActionResult{}, errors.New("주술 늑대만 사용할 수 있습니다")
		}
		if target == seat {
			return game.ActionResult{}, errors.New("자기 자신은 볼 수 없습니다")
		}
		g.shamanTarget = target
	case "guard":
		if p.Role != RoleBodyguard || !g.nightAttackActive() {
			return game.ActionResult{}, errors.New("지금은 보호할 수 없습니다")
		}
		if target == seat {
			return game.ActionResult{}, errors.New("자기 자신은 보호할 수 없습니다")
		}
		if target == p.LastGuard {
			return game.ActionResult{}, errors.New("지난 밤에 지킨 사람은 연속으로 지킬 수 없습니다")
		}
		g.guardTarget = target
	case "owl":
		if p.Role != RoleOwl || g.day == 1 {
			return game.ActionResult{}, errors.New("지금은 지목할 수 없습니다")
		}
		if target == seat {
			return game.ActionResult{}, errors.New("자기 자신은 지목할 수 없습니다")
		}
		g.owlTarget = target
	case "mytho":
		if p.Role != RoleMytho || g.day != 2 {
			return game.ActionResult{}, errors.New("둘째 날 밤에만 복사할 수 있습니다")
		}
		if target == seat {
			return game.ActionResult{}, errors.New("자기 자신은 복사할 수 없습니다")
		}
		g.mythoTarget = target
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

	// When the witch is in the deck, every attack night gets a fixed-length
	// dawn phase. It always runs its full timer, so its presence or length never
	// reveals whether the witch is still alive or has potions left.
	if g.hasWitchInDeck() && g.nightAttackActive() {
		g.witchDone = !g.witchCanAct()
		g.setPhase(PhaseWitch)
		return game.ActionResult{}
	}
	return g.resolveNightDeaths()
}

func (g *Game) hasWitchInDeck() bool {
	for _, p := range g.players {
		if p.InitialRole == RoleWitch {
			return true
		}
	}
	return false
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

func (g *Game) resolveNightDeaths() game.ActionResult {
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

	// 5. Collect deaths.
	died := map[int]string{}
	if g.wolfVictim >= 0 {
		vp := g.players[g.wolfVictim]
		switch {
		case g.guardTarget == g.wolfVictim:
			// Protected by bodyguard.
		case g.witchHealed:
			// Saved by witch.
		case vp.Role == RoleHamster:
			// Werehamster is immune to wolf attacks.
		case vp.ElderShield:
			vp.ElderShield = false
			vp.addClue(g.day, "🧓 늑대의 습격을 1회 버텼습니다! 다음 습격엔 사망합니다.")
		default:
			died[g.wolfVictim] = "wolf"
		}
	}

	// 6. Seer check (kills hamster!).
	for _, sp := range g.players {
		target, ok := g.seerTargets[sp.Seat]
		if !ok || !sp.Alive || sp.Role != RoleSeer {
			continue
		}
		tp := g.players[target]
		if tp.Role == RoleHamster && tp.Alive {
			died[tp.Seat] = "seer"
			sp.addClue(g.day, fmt.Sprintf("🌙 %s님은 [인간]으로 보였습니다.", tp.Name))
		} else if appearsWolf(tp.Role) {
			sp.addClue(g.day, fmt.Sprintf("🌙 %s님은 [늑대]입니다!", tp.Name))
		} else {
			sp.addClue(g.day, fmt.Sprintf("🌙 %s님은 [인간]입니다.", tp.Name))
		}
	}

	// 7. Witch poison (bypasses guard/hamster/elder).
	if g.witchPoison >= 0 {
		died[g.witchPoison] = "witch"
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
		case tp.Role == RoleSeer:
			mp.Role = RoleSeer
			mp.addClue(g.day, fmt.Sprintf("🎭 %s님을 복사해 🌙 예언자가 되었습니다!", tp.Name))
		default:
			mp.Role = RoleVillager
			mp.addClue(g.day, fmt.Sprintf("🎭 %s님을 복사했지만 평범한 마을주민이 되었습니다.", tp.Name))
		}
	}

	// 9. Apply deaths + lover cascade.
	deadList := g.applyDeathsWithCascade(died)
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
	g.flushLoverLogs()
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

func (g *Game) applyDeathsWithCascade(initial map[int]string) []int {
	var order []int
	queue := make([]int, 0, len(initial))
	for s, cause := range initial {
		if g.players[s].Alive {
			g.players[s].Alive = false
			g.players[s].DeathDay = g.day
			g.players[s].DeathCause = cause
			order = append(order, s)
			queue = append(queue, s)
		}
	}
	for len(queue) > 0 {
		s := queue[0]
		queue = queue[1:]
		if l := g.players[s].Lover; l >= 0 && g.players[l].Alive {
			g.players[l].Alive = false
			g.players[l].DeathDay = g.day
			g.players[l].DeathCause = "lover"
			order = append(order, l)
			queue = append(queue, l)
			g.loverLogs = append(g.loverLogs, fmt.Sprintf("💔 %s님이 연인 %s님을 따라 세상을 떠났습니다.", g.deathLabel(l), g.players[s].Name))
		}
	}
	sort.Ints(order)
	return order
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
	g.flushLoverLogs()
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

func (g *Game) afterDeaths(nextPhase string, evs []game.Event) game.ActionResult {
	if g.checkWin() {
		evs = append(evs, g.publicEvent("finish", g.winReason, true))
		return game.ActionResult{Events: evs, Finished: true}
	}
	if nextPhase == PhaseNight {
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
