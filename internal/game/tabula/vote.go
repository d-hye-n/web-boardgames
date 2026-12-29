package tabula

import (
	"errors"
	"fmt"
	"sort"
	"time"

	"webboardgames/internal/game"
)

func (g *Game) applySkipVote(seat int) (game.ActionResult, error) {
	if g.phase != PhaseDay && g.phase != PhaseDefense {
		return game.ActionResult{}, errors.New("지금은 조기 투표를 요청할 수 없습니다")
	}
	if !g.isVoter(seat) {
		return game.ActionResult{}, errors.New("생존자만 참여할 수 있습니다")
	}
	if g.skipReady[seat] {
		delete(g.skipReady, seat)
	} else {
		g.skipReady[seat] = true
	}
	if len(g.skipReady)*2 > g.voterCount() {
		if g.phase == PhaseDay {
			return g.startVotingPhase(), nil
		}
		return g.enterRunoffVote(), nil
	}
	return game.ActionResult{}, nil
}

// A player may make a day's discussion longer or shorter by changeBy, once a
// day. A shorter one still leaves leastLeft, so that nobody is cut off mid-word.
const (
	changeBy  = 30 * time.Second
	leastLeft = 10 * time.Second
)

// applyChangeDay tells the table that the clock changed, never who did it.
func (g *Game) applyChangeDay(seat int, shorter bool) (game.ActionResult, error) {
	if g.phase != PhaseDay {
		return game.ActionResult{}, errors.New("토론 시간에만 바꿀 수 있습니다")
	}
	if !g.isVoter(seat) {
		return game.ActionResult{}, errors.New("생존자만 참여할 수 있습니다")
	}
	if g.changedDay[seat] {
		return game.ActionResult{}, errors.New("시간은 하루에 한 번만 바꿀 수 있습니다")
	}
	msg := "⏱ 토론 시간이 30초 늘었습니다."
	if shorter {
		left := time.Until(g.dayEnds)
		if left <= leastLeft {
			return game.ActionResult{}, errors.New("남은 시간이 너무 짧아 줄일 수 없습니다")
		}
		g.dayEnds = g.dayEnds.Add(-min(changeBy, left-leastLeft))
		msg = "⏱ 토론 시간이 줄었습니다."
	} else {
		g.dayEnds = g.dayEnds.Add(changeBy)
	}
	g.changedDay[seat] = true
	return game.ActionResult{Events: []game.Event{g.publicEvent("info", msg, false)}}, nil
}

// simpleVoteToday reports whether today's vote skips the nomination runoff.
func (g *Game) simpleVoteToday() bool {
	return g.opts.VoteMode == "simple" || g.livingCount() <= 3
}

func (g *Game) startVotingPhase() game.ActionResult {
	g.skipReady = map[int]bool{}
	g.nominations = map[int]int{}
	g.votes = map[int]int{}
	g.candidates = nil
	if g.simpleVoteToday() {
		g.setPhase(PhaseVote)
		msg := "⚖️ 투표 시간입니다! 처형할 플레이어를 선택하세요."
		g.addPublicLog(msg)
		return game.ActionResult{Events: []game.Event{g.publicEvent("info", msg, false)}}
	}
	g.setPhase(PhaseNominate)
	msg := "⚖️ 1차 지목 시간입니다! 결선에 올릴 플레이어를 1명 지목하세요."
	g.addPublicLog(msg)
	return game.ActionResult{Events: []game.Event{g.publicEvent("info", msg, false)}}
}

func (g *Game) applyNominate(seat, target int) (game.ActionResult, error) {
	if g.phase != PhaseNominate {
		return game.ActionResult{}, errors.New("지금은 지목 시간이 아닙니다")
	}
	if !g.isVoter(seat) {
		return game.ActionResult{}, errors.New("생존자만 지목할 수 있습니다")
	}
	if target < 0 || target >= len(g.players) || !g.players[target].Alive || target == seat {
		return game.ActionResult{}, errors.New("다른 생존자를 지목하세요")
	}
	g.nominations[seat] = target
	if len(g.nominations) >= g.voterCount() {
		return g.resolveNominations(), nil
	}
	return game.ActionResult{}, nil
}

func (g *Game) resolveNominations() game.ActionResult {
	g.reviewVotes("⚖️ 1차 지목", g.nominations)
	tally := map[int]int{}
	for _, t := range g.nominations {
		if g.players[t].Alive {
			tally[t]++
		}
	}
	type pair struct{ seat, count int }
	var ranked []pair
	for s, c := range tally {
		ranked = append(ranked, pair{s, c})
	}
	sort.Slice(ranked, func(i, j int) bool {
		if ranked[i].count != ranked[j].count {
			return ranked[i].count > ranked[j].count
		}
		return ranked[i].seat < ranked[j].seat
	})

	selected := map[int]bool{}
	if g.owlMarked >= 0 && g.players[g.owlMarked].Alive {
		selected[g.owlMarked] = true
	}
	if len(ranked) > 0 {
		// Take top 2 counts (including ties for 2nd place, matching Lupus in Tabula).
		cutoffIdx := 1
		if len(ranked) < 2 {
			cutoffIdx = len(ranked) - 1
		}
		cutoff := ranked[cutoffIdx].count
		for _, r := range ranked {
			if r.count >= cutoff {
				selected[r.seat] = true
			}
		}
	}
	var cands []int
	for s := range selected {
		cands = append(cands, s)
	}
	sort.Ints(cands)
	g.candidates = cands

	if len(cands) == 0 {
		g.addPublicLog("⚖️ 지목된 사람이 없어 투표 없이 밤으로 넘어갑니다.")
		g.lastLynched = -1
		return g.afterDeaths(PhaseNight, []game.Event{g.publicEvent("info", g.publicLog[len(g.publicLog)-1].Text, false)})
	}

	var names []string
	for _, s := range cands {
		names = append(names, g.players[s].Name)
	}
	g.skipReady = map[int]bool{}
	g.setPhase(PhaseDefense)
	msg := fmt.Sprintf("🗣️ 결선 후보: %s — 최후 변론 후 투표합니다.", joinNames(names))
	g.addPublicLog(msg)
	return game.ActionResult{Events: []game.Event{g.publicEvent("info", msg, true)}}
}

func (g *Game) enterRunoffVote() game.ActionResult {
	g.skipReady = map[int]bool{}
	g.votes = map[int]int{}
	g.setPhase(PhaseVote)
	msg := "🗳️ 결선 투표 시작! 처형할 후보를 고르세요."
	g.addPublicLog(msg)
	return game.ActionResult{Events: []game.Event{g.publicEvent("info", msg, false)}}
}

func (g *Game) isCandidate(seat int) bool {
	if len(g.candidates) == 0 {
		return true
	}
	for _, c := range g.candidates {
		if c == seat {
			return true
		}
	}
	return false
}

func (g *Game) canVoteNow(seat int) bool {
	if !g.isVoter(seat) {
		return false
	}
	// In runoff mode candidates sit out the vote, but only while the other
	// voters outnumber them; otherwise (e.g. 6 tied candidates out of 7) one
	// or two people would decide the execution alone.
	if len(g.candidates) > 0 && g.voterCount() > 2*len(g.candidates) && g.isCandidate(seat) {
		return false
	}
	return true
}

func (g *Game) applyVote(seat, target int) (game.ActionResult, error) {
	if g.phase != PhaseVote {
		return game.ActionResult{}, errors.New("지금은 투표 시간이 아닙니다")
	}
	if !g.canVoteNow(seat) {
		return game.ActionResult{}, errors.New("이번 투표에는 참여할 수 없습니다")
	}
	if target != -1 {
		if target < 0 || target >= len(g.players) || !g.players[target].Alive || target == seat {
			return game.ActionResult{}, errors.New("유효한 후보를 선택하세요")
		}
		if len(g.candidates) > 0 && !g.isCandidate(target) {
			return game.ActionResult{}, errors.New("결선 후보 중에서만 선택할 수 있습니다")
		}
	}
	g.votes[seat] = target

	eligible, cast := 0, 0
	for _, p := range g.players {
		if g.canVoteNow(p.Seat) {
			eligible++
			if _, ok := g.votes[p.Seat]; ok {
				cast++
			}
		}
	}
	if cast >= eligible {
		return g.resolveVotes(), nil
	}
	return game.ActionResult{}, nil
}

func (g *Game) resolveVotes() game.ActionResult {
	g.reviewVotes("🗳️ 투표", g.votes)
	tally := map[int]int{}
	best := 0
	for seat, target := range g.votes {
		if target >= 0 && g.canVoteNow(seat) && g.players[target].Alive {
			tally[target]++
			if tally[target] > best {
				best = tally[target]
			}
		}
	}
	// Without a runoff the owl's mark counts as one extra vote (only when
	// someone actually voted, so an all-abstain day still executes no one).
	if len(g.candidates) == 0 && best > 0 && g.owlMarked >= 0 && g.players[g.owlMarked].Alive {
		tally[g.owlMarked]++
		if tally[g.owlMarked] > best {
			best = tally[g.owlMarked]
		}
	}
	var top []int
	for t, n := range tally {
		if n == best {
			top = append(top, t)
		}
	}
	if best == 0 || len(top) != 1 {
		g.lastLynched = -1
		g.owlMarked = -1
		msg := "⚖️ 투표가 동률(또는 기권)이라 아무도 처형되지 않았습니다."
		g.addPublicLog(msg)
		return g.afterDeaths(PhaseNight, []game.Event{g.publicEvent("info", msg, false)})
	}

	victim := top[0]
	g.owlMarked = -1
	died := g.applyDeathsWithCascade(map[int]string{victim: "lynch"})
	vp := g.players[victim]
	// The portrait's owner can walk off the gallows; then nobody was executed
	// for the medium to read.
	g.lastLynched = -1
	if !vp.Alive {
		g.lastLynched = victim
	}
	msg := fmt.Sprintf("⚖️ 투표 결과 %s님이 처형되었습니다. (%d표)", g.deathLabel(victim), best)
	if vp.Alive {
		msg = fmt.Sprintf("⚖️ 투표 결과 %s님이 처형대에 올랐습니다. (%d표)", vp.Name, best)
	}
	g.addPublicLog(msg)
	g.flushPendingLogs()
	evs := []game.Event{g.publicEvent("info", msg, true)}

	// Tanner wins immediately on day lynch!
	if vp.Role == RoleTanner && !vp.Alive {
		return g.soloWin(victim, fmt.Sprintf("🪢 무두장이 %s님이 처형당해 단독 승리했습니다!", vp.Name), evs)
	}
	// The devil wins on the gallows once the pack has bitten it. A living
	// hamster still steals any win.
	if vp.Role == RoleDevil && !vp.Alive && vp.DevilMarked {
		if hs := g.aliveRoleSeat(RoleHamster); hs >= 0 {
			return g.soloWin(hs, fmt.Sprintf("🐹 악마가 승리를 거머쥐는 순간, 살아남은 햄스터인간 %s님이 승리를 가로챘습니다!", g.players[hs].Name), evs)
		}
		return g.soloWin(victim, fmt.Sprintf("😈 늑대에게 습격당했던 악마 %s님이 처형당해 단독 승리했습니다!", vp.Name), evs)
	}

	if g.queueHunters(died, PhaseNight) {
		return game.ActionResult{Events: evs}
	}
	return g.afterDeaths(PhaseNight, evs)
}

// soloWin ends the game with a single winner.
func (g *Game) soloWin(seat int, reason string, evs []game.Event) game.ActionResult {
	g.finished = true
	g.setPhase(PhaseDone)
	g.winTeam = TeamSolo
	g.winReason = reason
	g.winners = map[int]bool{seat: true}
	g.addPublicLog(reason)
	evs = append(evs, g.publicEvent("finish", reason, true))
	return game.ActionResult{Events: evs, Finished: true}
}

func (g *Game) checkWin() bool {
	wolves, nonWolves := 0, 0
	hamsterSeats := []int{}
	darkSeer := -1
	for _, p := range g.players {
		if !p.Alive {
			continue
		}
		switch {
		case isWolfTeam(p.Role):
			wolves++
		case p.Role == RoleDeadAlive:
			// Counted as dead from the start.
		default:
			nonWolves++
		}
		if p.Role == RoleHamster {
			hamsterSeats = append(hamsterSeats, p.Seat)
		}
		if p.Role == RoleDarkSeer {
			darkSeer = p.Seat
		}
	}

	if wolves == 0 || wolves >= nonWolves {
		g.finished = true
		g.setPhase(PhaseDone)
		g.winners = map[int]bool{}
		if len(hamsterSeats) > 0 {
			g.winTeam = TeamSolo
			for _, s := range hamsterSeats {
				g.winners[s] = true
			}
			g.winReason = fmt.Sprintf("🐹 햄스터인간 %s님이 끝까지 살아남아 단독 승리했습니다!", g.players[hamsterSeats[0]].Name)
			g.addPublicLog(g.winReason)
			return true
		}
		if darkSeer >= 0 && g.livingCount() <= 2 {
			g.winTeam = TeamSolo
			g.winners[darkSeer] = true
			g.winReason = fmt.Sprintf("👁️ 사악한 예언자 %s님이 마지막까지 살아남아 단독 승리했습니다!", g.players[darkSeer].Name)
			g.addPublicLog(g.winReason)
			return true
		}
		if wolves == 0 {
			g.winTeam = TeamVillage
			for _, p := range g.players {
				// A dark seer who died first shares the village's win.
				if roleMeta(p.Role).Team == TeamVillage || (p.Role == RoleDarkSeer && !p.Alive) {
					g.winners[p.Seat] = true
				}
			}
			g.winReason = "🏆 모든 늑대를 찾아내 마을 진영이 승리했습니다!"
			g.addPublicLog(g.winReason)
			return true
		}
		g.winTeam = TeamWolf
		for _, p := range g.players {
			if winsWithWolves(p.Role) {
				g.winners[p.Seat] = true
			}
		}
		g.winReason = "🐺 늑대가 마을을 장악해 늑대 진영이 승리했습니다!"
		g.addPublicLog(g.winReason)
		return true
	}
	return false
}
