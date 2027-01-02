package yacht

import "webboardgames/internal/game"

// The augments of 아수라장. An entry here is all a card needs to be offered,
// drawn and shown; what it does is looked up by its ID where it matters:
// boxValue (points of a box), mayhemStartTurn (rolls), gain (at once) and
// useAugment (cards the player presses).

const (
	TierSilver = iota + 1
	TierGold
	TierPrism
)

const (
	augToGold    = "to_gold"
	augFinger    = "finger"
	augWrist     = "wrist"
	augRelief    = "relief"
	augStudent   = "student"
	augJunior    = "junior"
	augShortcut  = "shortcut"
	augCushion   = "cushion"
	augAlmost    = "almost"
	augChoice    = "choice"
	augCheat     = "cheat"
	augDuplex    = "duplex"
	augPicky     = "picky"
	augKeep      = "keep"
	augAllowance = "allowance"
	augHomework  = "homework"
	augMacho     = "macho"

	augToPrism  = "to_prism"
	augDouble   = "double"
	augHeavy    = "heavy"
	augPrivate  = "private"
	augSpender  = "spender"
	augHonor    = "honor"
	augLoan     = "loan"
	augMomentum = "momentum"
	augCarry    = "carry"
	augOneWay   = "one_way"
	augQuads    = "quads"
	augHouse    = "house"
	augOnes     = "ones"
	augAllIn    = "all_in"
	augLeave    = "leave"
	augCombo    = "combo"

	augToChaos = "to_chaos"
	augGolden  = "golden"
	augJoker   = "joker"
	augCoin    = "coin"
	augRampage = "rampage"
	augJackpot = "jackpot"
	augEncore  = "encore"
	augClean   = "clean"
	augRewind  = "rewind"
	augSixes   = "sixes"
	augFinale  = "finale"
	augExtra   = "extra"
	augSixth   = "sixth"
	augBurst   = "burst"
	augHalf    = "half"

	augPullUp = "pull_up"
	augDust   = "dust"
	augAttend = "attend"
)

// Augment is one card.
type Augment struct {
	ID   string
	Name string
	Desc string
	Tier int
	// Uses is how often the player can press it. 0: no such limit.
	Uses int
	// Fits says whether it can still do something for this player; cards that
	// cannot are not offered. nil: always.
	Fits func(g *Game, p *PlayerScore) bool
}

// Augments lists every card, in the order of the rules page.
var Augments = []Augment{
	{ID: augToGold, Tier: TierSilver, Name: "전환: 골드", Desc: "랜덤 골드 증강 하나로 바뀐다"},
	{ID: augFinger, Tier: TierSilver, Name: "손끝 기술", Desc: "1번, 주사위 하나의 눈을 1 올리거나 내린다 (요트 불가, 바꾸면 더 못 굴림)", Uses: 1},
	{ID: augWrist, Tier: TierSilver, Name: "여분의 손목", Desc: "2번, 다 굴린 뒤 한 번 더 굴린다", Uses: 2},
	{ID: augRelief, Tier: TierSilver, Name: "액땜", Desc: "0점을 적으면 다음 턴 굴리기 +2"},
	{ID: augStudent, Tier: TierSilver, Name: "건실한 학생", Desc: "위쪽 숫자 칸을 적을 때마다 +1", Fits: anyOpen(upperCategories...)},
	{ID: augJunior, Tier: TierSilver, Name: "저학년", Desc: "1, 2, 3 칸을 적을 때마다 +2", Fits: anyOpen(CatAces, CatDeuces, CatThrees)},
	{ID: augShortcut, Tier: TierSilver, Name: "지름길", Desc: "S. Straight가 15점에서 30점이 된다", Fits: anyOpen(CatSmallStr)},
	{ID: augCushion, Tier: TierSilver, Name: "넘어져도 본전", Desc: "1번, 0점을 적으면 +8", Uses: 1},
	{ID: augAlmost, Tier: TierSilver, Name: "아깝다", Desc: "같은 눈이 딱 4개일 때 적으면 +4"},
	{ID: augChoice, Tier: TierSilver, Name: "초이스 장인", Desc: "Choice를 적으면 +13", Fits: anyOpen(CatChoice)},
	{ID: augCheat, Tier: TierSilver, Name: "족보 사기꾼", Desc: "같은 눈 3개도 4 of a Kind로 쳐 주고, 적으면 +3", Fits: anyOpen(CatFourOfAKind)},
	{ID: augDuplex, Tier: TierSilver, Name: "땅콩집", Desc: "투 페어도 Full House로 쳐 주고, 적으면 +5", Fits: anyOpen(CatFullHouse)},
	{ID: augPicky, Tier: TierSilver, Name: "편식", Desc: "주사위가 전부 홀수거나 전부 짝수일 때 적으면 +3"},
	{ID: augKeep, Tier: TierSilver, Name: "킵", Desc: "턴이 끝날 때 주사위 하나를 다음 턴으로 가져간다"},
	{ID: augAllowance, Tier: TierSilver, Name: "용돈", Desc: "바로 +12"},
	{ID: augHomework, Tier: TierSilver, Name: "쉬운 숙제", Desc: "상단 보너스 목표가 63점에서 55점이 된다", Fits: homeworkFits},
	{ID: augMacho, Tier: TierSilver, Name: "상남자", Desc: "첫 굴림 그대로 적으면 +4"},

	{ID: augToPrism, Tier: TierGold, Name: "전환: 프리즘", Desc: "랜덤 프리즘 증강 하나로 바뀐다"},
	{ID: augDouble, Tier: TierGold, Name: "곱빼기", Desc: "1번, 아래쪽 칸 점수를 2배로 적는다 (Yacht 칸 제외)", Uses: 1, Fits: anyOpen(goldenBoxes...)},
	{ID: augHeavy, Tier: TierGold, Name: "묵직한 주사위", Desc: "맨 뒤 주사위 2개는 4, 5, 6만 나온다 (턴마다 켜고 끌 수 있음)"},
	{ID: augPrivate, Tier: TierGold, Name: "1등병", Desc: "내 턴에 1등이 될 때까지 굴리기 +1", Fits: func(g *Game, p *PlayerScore) bool { return !g.leads(p) }},
	{ID: augSpender, Tier: TierGold, Name: "큰손", Desc: "20점 이상 적으면 +10"},
	{ID: augHonor, Tier: TierGold, Name: "우등생", Desc: "위쪽 숫자 칸을 그 눈 3개 이상으로 적으면 +6", Fits: anyOpen(upperCategories...)},
	{ID: augLoan, Tier: TierGold, Name: "사채", Desc: "바로 +60, 대신 끝날 때까지 굴리기 -1"},
	{ID: augMomentum, Tier: TierGold, Name: "기세", Desc: "20점 이상 적으면 다음 턴 굴리기 +2"},
	{ID: augCarry, Tier: TierGold, Name: "이월", Desc: "안 쓴 굴리기가 다음 턴으로 넘어간다 (최대 4번)"},
	{ID: augOneWay, Tier: TierGold, Name: "외길", Desc: "L. Straight가 30점에서 60점이 된다", Fits: anyOpen(CatLargeStr)},
	{ID: augQuads, Tier: TierGold, Name: "네쌍둥이", Desc: "4 of a Kind로 적으면 +30", Fits: anyOpen(CatFourOfAKind)},
	{ID: augHouse, Tier: TierGold, Name: "집들이", Desc: "Full House로 적으면 +25", Fits: anyOpen(CatFullHouse)},
	{ID: augOnes, Tier: TierGold, Name: "똥패 수집가", Desc: "적을 때 주사위의 1 하나당 +2"},
	{ID: augAllIn, Tier: TierGold, Name: "올인", Desc: "2번, 굴리기 전에 선언하면 20점 이상은 2배, 아니면 0점", Uses: 2},
	{ID: augLeave, Tier: TierGold, Name: "칼퇴", Desc: "굴리기를 남기고 적으면 남긴 1번당 +3 (눈 바꾼 턴 제외)"},
	{ID: augCombo, Tier: TierGold, Name: "콤보", Desc: "0점 없이 이어 적을 때마다 +1, +2, +3 (최대 +3)"},
	// Weaker than the rest on purpose, and never worth more than 12 (gold) or 20 (prism).
	{ID: augPullUp, Tier: TierGold, Name: "턱걸이", Desc: "상단 보너스를 받으면 +12", Fits: burstFits},
	{ID: augDust, Tier: TierGold, Name: "티끌 모아", Desc: "점수를 적을 때마다 따로 +1"},

	{ID: augToChaos, Tier: TierPrism, Name: "전환: 혼돈", Desc: "모든 등급에서 랜덤 증강 2개로 바뀐다"},
	{ID: augGolden, Tier: TierPrism, Name: "황금 칸", Desc: "아래쪽 빈칸 하나를 골라 그 칸 점수 3배 (Yacht 칸 제외)", Fits: anyOpen(goldenBoxes...)},
	{ID: augJoker, Tier: TierPrism, Name: "조커", Desc: "매 턴 주사위 하나를 원하는 눈으로 바꾼다 (요트 불가, 바꾸면 더 못 굴림)"},
	{ID: augCoin, Tier: TierPrism, Name: "악마의 동전", Desc: "반반 확률로 +90 아니면 -20"},
	{ID: augRampage, Tier: TierPrism, Name: "폭주", Desc: "굴리기 +2"},
	{ID: augJackpot, Tier: TierPrism, Name: "잭팟", Desc: "첫 굴림에 같은 눈이 3개 이상이면 +40"},
	{ID: augEncore, Tier: TierPrism, Name: "앙코르", Desc: "지금까지 제일 높은 칸 점수를 한 번 더 받는다", Fits: func(_ *Game, p *PlayerScore) bool { return bestBox(p) > 0 }},
	{ID: augClean, Tier: TierPrism, Name: "무결점", Desc: "0점 칸 없이 끝내면 +70 (Yacht 칸은 봐줌)", Fits: func(_ *Game, p *PlayerScore) bool { return spotless(p) }},
	{ID: augRewind, Tier: TierPrism, Name: "되감기", Desc: "5번, 이번 턴을 처음부터 다시 한다", Uses: 5},
	{ID: augSixes, Tier: TierPrism, Name: "육육이", Desc: "적을 때 주사위의 6 하나당 +5"},
	{ID: augFinale, Tier: TierPrism, Name: "피날레", Desc: "마지막 턴 점수 3배"},
	{ID: augExtra, Tier: TierPrism, Name: "연장전", Desc: "다 끝난 뒤 한 턴 더, 6번 굴려 원하는 족보 점수를 그냥 더한다"},
	{ID: augSixth, Tier: TierPrism, Name: "여섯 번째 주사위", Desc: "6개를 굴려 제일 좋은 5개로 적는다"},
	{ID: augBurst, Tier: TierPrism, Name: "보너스 폭발", Desc: "상단 보너스와 목표 초과분을 한 번 더 얻는다", Fits: burstFits},
	{ID: augHalf, Tier: TierPrism, Name: "딴돈의 절반", Desc: "전 턴에 적은 점수의 절반이 이번 점수에 붙는다"},
	{ID: augAttend, Tier: TierPrism, Name: "개근상", Desc: "마지막 칸까지 적으면 +20"}, // weak too
}

// goldenBoxes are the lower boxes without the Yacht box.
var goldenBoxes = []Category{CatChoice, CatFourOfAKind, CatFullHouse, CatSmallStr, CatLargeStr}

var augmentByID = func() map[string]*Augment {
	m := make(map[string]*Augment, len(Augments))
	for i := range Augments {
		m[Augments[i].ID] = &Augments[i]
	}
	return m
}()

// isSwap reports the cards that turn into others.
func isSwap(id string) bool { return id == augToGold || id == augToPrism || id == augToChaos }

func anyOpen(cats ...Category) func(*Game, *PlayerScore) bool {
	return func(_ *Game, p *PlayerScore) bool {
		for _, c := range cats {
			if p.Scores[c] == nil {
				return true
			}
		}
		return false
	}
}

// upperReach is the upper sum if every open number box still gets five dice.
func upperReach(p *PlayerScore) int {
	sum := p.UpperSubtotal
	for i, c := range upperCategories {
		if p.Scores[c] == nil {
			sum += 5 * (i + 1)
		}
	}
	return sum
}

func homeworkFits(g *Game, p *PlayerScore) bool {
	return p.UpperBonus == 0 && upperReach(p) >= easyTarget
}

func burstFits(g *Game, p *PlayerScore) bool { return upperReach(p) >= g.upperTarget(p) }

// bestBox is the highest number written in a box so far.
func bestBox(p *PlayerScore) int {
	best := 0
	for _, v := range p.Scores {
		if v != nil {
			best = max(best, *v)
		}
	}
	return best
}

// spotless: no 0 in any box but the Yacht box.
func spotless(p *PlayerScore) bool {
	for c, v := range p.Scores {
		if c != CatYacht && v != nil && *v == 0 {
			return false
		}
	}
	return true
}

func cardList() []game.CardInfo {
	list := make([]game.CardInfo, len(Augments))
	for i, a := range Augments {
		list[i] = game.CardInfo{ID: a.ID, Name: a.Name, Desc: a.Desc, Tier: a.Tier}
	}
	return list
}
