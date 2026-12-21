// Package onenight implements 하룻밤 늑대인간, a one-night card-swapping
// werewolf game for 3–12 players with every expansion role (base, daybreak,
// bonus pack 1, vampire, bonus pack 2) selectable card by card. Non-commercial
// fan-made game inspired by One Night Ultimate Werewolf; no official names or
// art are used.
package onenight

import (
	"encoding/json"
	"fmt"
	mrand "math/rand"
	"sort"
)

const (
	GameID     = "onenight"
	MinPlayers = 3
	MaxPlayers = 12
)

// Teams.
const (
	TeamVillage  = "village"
	TeamWolf     = "wolf"
	TeamVampire  = "vampire"
	TeamTanner   = "tanner"
	TeamAssassin = "assassin"
)

// Packs (expansions) a role comes from.
const (
	PackBase     = "base"
	PackDaybreak = "daybreak"
	PackBonus1   = "bonus1"
	PackVampire  = "vampire"
	PackBonus2   = "bonus2"
)

// Role IDs.
const (
	// Base game.
	RoleVillager     = "villager"
	RoleWerewolf     = "werewolf"
	RoleSeer         = "seer"
	RoleRobber       = "robber"
	RoleTroublemaker = "troublemaker"
	RoleTanner       = "tanner"
	RoleDrunk        = "drunk"
	RoleHunter       = "hunter"
	RoleMason        = "mason"
	RoleInsomniac    = "insomniac"
	RoleMinion       = "minion"
	RoleDoppelganger = "doppelganger"
	// Daybreak.
	RoleSentinel       = "sentinel"
	RoleAlphaWolf      = "alpha_wolf"
	RoleMysticWolf     = "mystic_wolf"
	RoleApprenticeSeer = "apprentice_seer"
	RoleInvestigator   = "investigator"
	RoleWitch          = "witch"
	RoleVillageIdiot   = "village_idiot"
	RoleRevealer       = "revealer"
	RoleCurator        = "curator"
	RoleDreamWolf      = "dream_wolf"
	RoleBodyguard      = "bodyguard"
	// Bonus pack 1.
	RoleAuraSeer = "aura_seer"
	RolePrince   = "prince"
	RoleCursed   = "cursed"
	// Vampire.
	RoleCopycat            = "copycat"
	RoleVampire            = "vampire"
	RoleCount              = "count"
	RoleServant            = "servant" // 흡혈귀 시종: sees the vampires, vampire team but not a vampire
	RoleDiseased           = "diseased"
	RoleCupid              = "cupid"
	RoleInstigator         = "instigator"
	RolePriest             = "priest"
	RoleAssassin           = "assassin"
	RoleApprenticeAssassin = "apprentice_assassin"
	RoleMarksman           = "marksman"
	RolePickpocket         = "pickpocket"
	RoleGremlin            = "gremlin"
	RoleMaster             = "master"
	// Bonus pack 2.
	RoleApprenticeTanner = "apprentice_tanner"
	RoleTapper           = "tapper" // 툭툭이: taps a neighbour's shoulder
	RoleSquire           = "squire"
	RoleBeholder         = "beholder"
)

// RoleMeta describes a role for the lobby, rules and snapshots.
type RoleMeta struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Icon string `json:"icon"`
	Team string `json:"team"`
	Pack string `json:"pack"`
	Max  int    `json:"max"`
	Desc string `json:"desc"`
}

// AllRoles lists every role in lobby order.
var AllRoles = []RoleMeta{
	{RoleVillager, "마을주민", "🧑", TeamVillage, PackBase, 3, "능력 없음. 말로 늑대를 찾아내세요"},
	{RoleWerewolf, "늑대인간", "🐺", TeamWolf, PackBase, 2, "밤에 다른 늑대를 확인. 혼자면 가운데 카드 1장을 볼 수 있음"},
	{RoleSeer, "예언자", "🔮", TeamVillage, PackBase, 1, "다른 사람 카드 1장 또는 가운데 카드 2장을 봄"},
	{RoleRobber, "강도", "🦹", TeamVillage, PackBase, 1, "다른 사람과 내 카드를 바꾸고 새 카드를 확인"},
	{RoleTroublemaker, "말썽쟁이", "🃏", TeamVillage, PackBase, 1, "다른 두 사람의 카드를 몰래 맞바꿈 (내용은 못 봄)"},
	{RoleTanner, "무두장이", "🪢", TeamTanner, PackBase, 1, "내가 죽으면 혼자 승리. 무두장이가 죽으면 늑대·뱀파이어는 이길 수 없음"},
	{RoleDrunk, "주정뱅이", "🍺", TeamVillage, PackBase, 1, "가운데 카드 1장과 내 카드를 반드시 바꿈 (새 카드는 못 봄)"},
	{RoleHunter, "사냥꾼", "🏹", TeamVillage, PackBase, 1, "내가 죽으면 내가 투표한 사람도 함께 죽음"},
	{RoleMason, "프리메이슨", "🤝", TeamVillage, PackBase, 2, "밤에 다른 프리메이슨을 확인"},
	{RoleInsomniac, "불면증환자", "🥱", TeamVillage, PackBase, 1, "밤 끝 무렵 내 카드를 다시 확인"},
	{RoleMinion, "하수인", "🤡", TeamWolf, PackBase, 1, "늑대가 누군지 앎. 늑대가 안 죽으면 승리 (내가 죽어도 됨)"},
	{RoleDoppelganger, "도플갱어", "🎭", TeamVillage, PackBase, 1, "다른 사람 카드 1장을 보고 그 직업이 되어 능력과 진영을 따라감"},

	{RoleSentinel, "경비병", "🛡️", TeamVillage, PackDaybreak, 1, "다른 사람 1명 카드에 방패: 아무도 보거나 옮길 수 없음"},
	{RoleAlphaWolf, "태초의 늑대인간", "🌑", TeamWolf, PackDaybreak, 1, "늑대인간이며, 가운데의 여분 늑대 카드를 늑대 아닌 사람과 반드시 바꿈"},
	{RoleMysticWolf, "신비한 늑대인간", "🌒", TeamWolf, PackDaybreak, 1, "늑대인간이며, 다른 사람 카드 1장을 볼 수 있음"},
	{RoleApprenticeSeer, "견습 예언자", "🔍", TeamVillage, PackDaybreak, 1, "가운데 카드 1장을 봄"},
	{RoleInvestigator, "심령 수사관", "🕵️", TeamVillage, PackDaybreak, 1, "다른 사람 카드를 최대 2장 봄. 늑대·무두장이·뱀파이어를 보면 그 직업이 되고 멈춤"},
	{RoleWitch, "마녀", "🧹", TeamVillage, PackDaybreak, 1, "가운데 카드 1장을 보면 그 카드를 아무나(나 포함)와 반드시 바꿈"},
	{RoleVillageIdiot, "동네 얼간이", "🤪", TeamVillage, PackDaybreak, 1, "나를 뺀 모두의 카드를 한 칸씩 왼쪽/오른쪽으로 옮길 수 있음"},
	{RoleRevealer, "계시자", "💡", TeamVillage, PackDaybreak, 1, "다른 사람 카드 1장을 뒤집음. 늑대·무두장이·뱀파이어가 아니면 공개된 채로 둠"},
	{RoleCurator, "유물 관리자", "🏺", TeamVillage, PackDaybreak, 1, "아무 사람(나 포함) 카드에 정체 모를 유물을 올려 둠"},
	{RoleDreamWolf, "잠자는 늑대인간", "😴", TeamWolf, PackDaybreak, 1, "늑대인간이지만 밤에 깨지 않음 (다른 늑대는 나를 앎)"},
	{RoleBodyguard, "호위병", "💂", TeamVillage, PackDaybreak, 1, "내가 투표한 사람은 죽지 않음 (그 사람이 1위면 다음 순위가 죽음)"},

	{RoleAuraSeer, "영기 예언자", "✨", TeamVillage, PackBonus1, 1, "밤에 카드를 보거나 옮긴 사람이 누군지 앎"},
	{RolePrince, "왕자", "🤴", TeamVillage, PackBonus1, 1, "투표로 죽지 않음 (1위면 다음 순위가 죽음)"},
	{RoleCursed, "저주받은 자", "🌘", TeamVillage, PackBonus1, 1, "늑대인간이 한 명이라도 나에게 투표하면 늑대인간이 됨"},

	{RoleCopycat, "카피캣", "🐈", TeamVillage, PackVampire, 1, "황혼에 가운데 카드 1장을 보고 그 직업이 됨 (그 순서에 행동)"},
	{RoleVampire, "뱀파이어", "🧛", TeamVampire, PackVampire, 2, "황혼에 다른 뱀파이어를 확인하고, 뱀파이어 아닌 1명에게 뱀파이어 표식을 줌"},
	{RoleCount, "백작", "🦇", TeamVampire, PackVampire, 1, "뱀파이어이며, 1명에게 공포 표식을 줌 (그 사람은 밤 행동 불가)"},
	{RoleServant, "흡혈귀 시종", "🩸", TeamVampire, PackVampire, 1, "뱀파이어와 표식 받은 사람을 앎. 뱀파이어 팀이지만 뱀파이어는 아님"},
	{RoleDiseased, "감염자", "🤢", TeamVillage, PackVampire, 1, "옆 사람에게 질병 표식: 그 사람에게 투표한 사람은 무조건 패배"},
	{RoleCupid, "큐피드", "💘", TeamVillage, PackVampire, 1, "2명에게 사랑 표식: 한 명이 죽으면 다른 한 명도 죽음"},
	{RoleInstigator, "선동가", "📣", TeamVillage, PackVampire, 1, "1명에게 배신 표식: 자기 팀원이 죽고 자신은 살아야 승리"},
	{RolePriest, "성직자", "✝️", TeamVillage, PackVampire, 1, "나와 원하는 1명의 표식을 결백 표식으로 바꿈"},
	{RoleAssassin, "암살자", "🗡️", TeamAssassin, PackVampire, 1, "1명에게 암살 표식: 그 사람이 죽으면 혼자 승리"},
	{RoleApprenticeAssassin, "견습 암살자", "🔪", TeamAssassin, PackVampire, 1, "암살자를 앎. 암살자가 죽으면 승리 (없으면 직접 암살 표식을 줌)"},
	{RoleMarksman, "저격수", "🎯", TeamVillage, PackVampire, 1, "1명의 카드와 다른 1명의 표식을 봄"},
	{RolePickpocket, "소매치기", "👛", TeamVillage, PackVampire, 1, "다른 사람과 내 표식을 바꾸고 새 표식을 확인"},
	{RoleGremlin, "그렘린", "👺", TeamVillage, PackVampire, 1, "두 사람(나 포함)의 카드 또는 표식을 몰래 맞바꿈"},
	{RoleMaster, "뱀파이어 군주", "👑", TeamVampire, PackVampire, 1, "뱀파이어이며, 뱀파이어가 나에게 투표하면 죽지 않음"},

	{RoleApprenticeTanner, "견습 무두장이", "🧵", TeamTanner, PackBonus2, 1, "무두장이를 앎. 무두장이가 죽으면 승리 (없으면 내가 죽어야 승리)"},
	{RoleTapper, "툭툭이", "👉", TeamVillage, PackBonus2, 1, "왼쪽 또는 오른쪽 사람의 어깨를 두드려 내가 옆에 있음을 알림"},
	{RoleSquire, "종자", "🛡", TeamWolf, PackBonus2, 1, "늑대가 누군지와 그들의 지금 카드를 봄. 늑대 팀"},
	{RoleBeholder, "주시자", "👁️", TeamVillage, PackBonus2, 1, "예언자·견습 예언자가 누군지와 그들의 지금 카드를 봄"},
}

var roleIndex = func() map[string]RoleMeta {
	m := map[string]RoleMeta{}
	for _, r := range AllRoles {
		m[r.ID] = r
	}
	return m
}()

func roleMeta(id string) RoleMeta {
	if m, ok := roleIndex[id]; ok {
		return m
	}
	return RoleMeta{ID: id, Name: id, Icon: "❔", Team: TeamVillage}
}

func roleName(id string) string {
	m := roleMeta(id)
	return m.Icon + " " + m.Name
}

// isWerewolfRole: roles that count as a werewolf.
func isWerewolfRole(r string) bool {
	return r == RoleWerewolf || r == RoleAlphaWolf || r == RoleMysticWolf || r == RoleDreamWolf
}

// isVampireRole: roles that count as a vampire.
func isVampireRole(r string) bool {
	return r == RoleVampire || r == RoleCount || r == RoleMaster
}

// isTannerOrMonster: what the investigator and revealer stop on.
func isTannerOrMonster(r string) bool {
	return isWerewolfRole(r) || isVampireRole(r) || r == RoleTanner
}

// Marks (vampire expansion).
const (
	MarkClarity  = "clarity"
	MarkVampire  = "vampire"
	MarkFear     = "fear"
	MarkBat      = "bat"
	MarkDisease  = "disease"
	MarkLove     = "love"
	MarkTraitor  = "traitor"
	MarkAssassin = "assassin"
)

var markNames = map[string]string{
	MarkClarity:  "🤍 결백 표식",
	MarkVampire:  "🧛 뱀파이어 표식",
	MarkFear:     "😱 공포 표식",
	MarkBat:      "🦇 박쥐 표식",
	MarkDisease:  "🤢 질병 표식",
	MarkLove:     "💘 사랑 표식",
	MarkTraitor:  "🐍 배신 표식",
	MarkAssassin: "🎯 암살 표식",
}

func markName(m string) string {
	if n, ok := markNames[m]; ok {
		return n
	}
	return m
}

// Artifacts (curator).
const (
	ArtVoid   = "void"
	ArtMute   = "mute"
	ArtShame  = "shame"
	ArtClaw   = "claw"   // becomes werewolf
	ArtBrand  = "brand"  // becomes villager
	ArtCudgel = "cudgel" // becomes tanner
	ArtBow    = "bow"    // becomes hunter
	ArtSword  = "sword"  // becomes bodyguard
	ArtCloak  = "cloak"  // becomes prince
	ArtMist   = "mist"   // becomes vampire
	ArtDagger = "dagger" // becomes a traitor
)

var artifactNames = map[string]string{
	ArtVoid:   "🕳️ 공허의 유물 (효과 없음)",
	ArtMute:   "🤐 침묵의 가면 (낮에 말할 수 없음)",
	ArtShame:  "🙈 부끄러움의 망토 (뒤돌아 있음: 다른 사람의 채팅이 안 보임)",
	ArtClaw:   "🐾 늑대인간의 발톱 (늑대인간이 됨)",
	ArtBrand:  "🔥 마을주민의 낙인 (마을주민이 됨)",
	ArtCudgel: "🪵 무두장이의 곤봉 (무두장이가 됨)",
	ArtBow:    "🏹 사냥꾼의 활 (사냥꾼이 됨)",
	ArtSword:  "⚔️ 호위병의 검 (호위병이 됨)",
	ArtCloak:  "🧥 왕자의 망토 (왕자가 됨)",
	ArtMist:   "🌫️ 뱀파이어의 안개 (뱀파이어가 됨)",
	ArtDagger: "🐍 배신자의 단도 (배신자가 됨)",
}

// artifactRole: the role an artifact turns its holder into, or "".
func artifactRole(a string) string {
	switch a {
	case ArtClaw:
		return RoleWerewolf
	case ArtBrand:
		return RoleVillager
	case ArtCudgel:
		return RoleTanner
	case ArtBow:
		return RoleHunter
	case ArtSword:
		return RoleBodyguard
	case ArtCloak:
		return RolePrince
	case ArtMist:
		return RoleVampire
	}
	return ""
}

// Options are the lobby settings.
type Options struct {
	Cards     map[string]int `json:"cards"`     // role -> number of cards
	DayTimer  int            `json:"dayTimer"`  // seconds of discussion
	VoteTimer int            `json:"voteTimer"` // seconds to vote
	StepTimer int            `json:"stepTimer"` // seconds for one night role
}

// DefaultOptions: a recommended five-player set.
func DefaultOptions() Options {
	return Options{
		Cards: map[string]int{
			RoleWerewolf: 2, RoleSeer: 1, RoleRobber: 1, RoleTroublemaker: 1,
			RoleVillager: 1, RoleDrunk: 1, RoleInsomniac: 1, RoleTanner: 1,
		},
		DayTimer:  300,
		VoteTimer: 45,
		StepTimer: 20,
	}
}

func defaultOptionsJSON() json.RawMessage {
	b, _ := json.Marshal(DefaultOptions())
	return b
}

// NormalizeOptions parses and clamps incoming room options.
func NormalizeOptions(raw json.RawMessage) (json.RawMessage, error) {
	opts := DefaultOptions()
	if len(raw) > 0 {
		var check struct {
			Cards map[string]int `json:"cards"`
		}
		if err := json.Unmarshal(raw, &check); err != nil {
			return nil, fmt.Errorf("잘못된 게임 설정입니다")
		}
		if check.Cards != nil {
			opts.Cards = nil
		}
		if err := json.Unmarshal(raw, &opts); err != nil {
			return nil, fmt.Errorf("잘못된 게임 설정입니다")
		}
	}
	clean := map[string]int{}
	for id, n := range opts.Cards {
		m, ok := roleIndex[id]
		if !ok || n <= 0 {
			continue
		}
		if n > m.Max {
			n = m.Max
		}
		clean[id] = n
	}
	opts.Cards = clean
	opts.DayTimer = pickAllowed(opts.DayTimer, []int{120, 180, 240, 300, 420, 600}, 300)
	opts.VoteTimer = pickAllowed(opts.VoteTimer, []int{30, 45, 60, 90}, 45)
	opts.StepTimer = pickAllowed(opts.StepTimer, []int{15, 20, 30, 45}, 20)
	b, _ := json.Marshal(opts)
	return b, nil
}

func parseOptions(raw json.RawMessage) Options {
	norm, err := NormalizeOptions(raw)
	if err != nil {
		return DefaultOptions()
	}
	var opts Options
	_ = json.Unmarshal(norm, &opts)
	return opts
}

func pickAllowed(v int, allowed []int, fallback int) int {
	for _, a := range allowed {
		if v == a {
			return v
		}
	}
	return fallback
}

// buildDeck returns the cards to deal. With more cards selected than players+3,
// a random players+3 of them are used; the night order, vampire rules and
// artifacts still follow every selected card, so nobody can tell which were
// left out. The alpha wolf's extra center werewolf card is added by New.
func buildDeck(playerCount int, opts Options, rng *mrand.Rand) ([]string, error) {
	var deck []string
	for _, r := range AllRoles {
		for i := 0; i < opts.Cards[r.ID]; i++ {
			deck = append(deck, r.ID)
		}
	}
	need := playerCount + 3
	if len(deck) < need {
		return nil, fmt.Errorf("카드는 인원(%d명) + 3 = %d장 이상 골라야 합니다 (지금 %d장)", playerCount, need, len(deck))
	}
	rng.Shuffle(len(deck), func(i, j int) { deck[i], deck[j] = deck[j], deck[i] })
	return deck[:need], nil
}

// vampireMode: any vampire-expansion card brings dusk, marks and the epic battle.
func vampireMode(cards map[string]int) bool {
	for id, n := range cards {
		if n > 0 && roleMeta(id).Pack == PackVampire {
			return true
		}
	}
	return false
}

// artifactPool lists the artifacts the curator can draw from.
func artifactPool(cards map[string]int) []string {
	pool := []string{ArtVoid, ArtMute, ArtShame, ArtClaw, ArtBrand, ArtCudgel}
	if cards[RoleAuraSeer]+cards[RolePrince]+cards[RoleCursed] > 0 {
		pool = append(pool, ArtBow, ArtSword, ArtCloak)
	}
	if vampireMode(cards) {
		pool = append(pool, ArtMist, ArtDagger)
	}
	sort.Strings(pool)
	return pool
}
