// Package tabula implements 늑대인간 마을, a 5–16 player social deduction game
// with toggleable roles, private chat channels (wolf/lovers/ghost), phase
// timers, and spectator privacy. Non-commercial fan-made game inspired by
// Lupus in Tabula and classic werewolf games; no official names or art are used.
package tabula

import (
	"encoding/json"
	"fmt"
	mrand "math/rand"
)

const (
	GameID = "tabula"

	MinPlayers = 5
	MaxPlayers = 16
)

// Teams.
const (
	TeamVillage = "village"
	TeamWolf    = "wolf"
	TeamSolo    = "solo"
)

// Role IDs (29 roles total: 6 wolf-side, 19 village-side, 4 solo).
const (
	RoleWolf        = "wolf"         // 늑대인간
	RoleMinion      = "minion"       // 광인 (빙의자)
	RoleStealthWolf = "stealth_wolf" // 은신 늑대 (조사 시 시민 판정)
	RoleShamanWolf  = "shaman_wolf"  // 주술 늑대 (밤마다 정확한 직업 확인)
	RoleTraitorWolf = "traitor_wolf" // 배신 늑대 (동료 늑대를 습격 대상으로 강제 지정)
	RoleWerecow     = "werecow"      // 젖소인간 (늑대를 알고 시작, 조사엔 늑대)

	RoleVillager  = "villager"  // 마을주민
	RoleSeer      = "seer"      // 예언자
	RoleMedium    = "medium"    // 영매
	RoleBodyguard = "bodyguard" // 보디가드
	RoleMason     = "mason"     // 프리메이슨 (2인 세트)
	RoleOwl       = "owl"       // 부엉이
	RoleWitch     = "witch"     // 마녀
	RoleHunter    = "hunter"    // 사냥꾼
	RoleCupid     = "cupid"     // 큐피드
	RoleElder     = "elder"     // 장로
	RoleMytho     = "mytho"     // 신화광
	RoleFortune   = "fortune"   // 점술가 (두 번째 예언자)
	RoleDetector  = "detector"  // 감별사 (살아 있는 악한 존재 수)
	RoleNotary    = "notary"    // 공증인 (유언장)
	RoleNecro     = "necro"     // 강령술사 (1회 부활)
	RoleTwoFaced  = "twofaced"  // 이중인격자 (1회 처치)
	RolePortrait  = "portrait"  // 초상화의 주인 (죽음 전가)
	RoleAvenger   = "avenger"   // 해골의 복수자 (해골 패 소지자 동반)
	RoleDeadAlive = "deadalive" // 산송장 (처음부터 죽은 사람 취급)

	RoleHamster  = "hamster"   // 햄스터인간
	RoleTanner   = "tanner"    // 무두장이
	RoleDevil    = "devil"     // 악마 (습격받은 뒤 처형되면 승리)
	RoleDarkSeer = "dark_seer" // 사악한 예언자 (끝까지 2명 이하로 살아남으면 승리)
)

// RoleMeta holds static display and toggle metadata for a role.
type RoleMeta struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Icon       string `json:"icon"`
	Team       string `json:"team"`
	Count      int    `json:"count"`      // number of seats added when toggled ON (mason = 2)
	Toggleable bool   `json:"toggleable"` // false for wolf (uses wolfCount) and villager (auto-fill)
	DefaultOn  bool   `json:"defaultOn"`
	Desc       string `json:"desc"`
}

// AllRoles lists every supported role in lobby display order.
var AllRoles = []RoleMeta{
	// Wolf team
	{ID: RoleWolf, Name: "늑대인간", Icon: "🐺", Team: TeamWolf, Count: 1, Toggleable: false, DefaultOn: true, Desc: "밤마다 늑대 전용 채팅으로 상의해 생존자 1명을 습격합니다."},
	{ID: RoleStealthWolf, Name: "은신 늑대", Icon: "🕶️", Team: TeamWolf, Count: 1, Toggleable: true, DefaultOn: false, Desc: "늑대 팀으로 함께 습격하지만, 예언자·영매 조사에는 시민으로 보입니다."},
	{ID: RoleShamanWolf, Name: "주술 늑대", Icon: "🔮", Team: TeamWolf, Count: 1, Toggleable: true, DefaultOn: false, Desc: "늑대 팀으로 함께 습격하며, 매일 밤 생존자 1명의 정확한 직업을 엿봅니다."},
	{ID: RoleTraitorWolf, Name: "배신 늑대", Icon: "🗡️", Team: TeamWolf, Count: 1, Toggleable: true, DefaultOn: false, Desc: "늑대 무리의 일원입니다. 밤에 자신을 뺀 동료 늑대를 습격 대상으로 고르면 무리의 의견과 상관없이 그 늑대가 습격당합니다."},
	{ID: RoleMinion, Name: "광인", Icon: "🤡", Team: TeamWolf, Count: 1, Toggleable: true, DefaultOn: true, Desc: "늑대 승리가 곧 자기 승리지만 서로 누군지 모릅니다. 조사에는 시민으로 보입니다."},
	{ID: RoleWerecow, Name: "젖소인간", Icon: "🐄", Team: TeamWolf, Count: 1, Toggleable: true, DefaultOn: false, Desc: "늑대 진영이 이기면 승리합니다. 처음부터 늑대가 누군지 알지만 늑대는 젖소인간을 모릅니다. 승패 계산에선 시민, 조사에는 늑대로 보입니다."},

	// Village team
	{ID: RoleSeer, Name: "예언자", Icon: "🌙", Team: TeamVillage, Count: 1, Toggleable: true, DefaultOn: true, Desc: "매일 밤 생존자 1명이 늑대인지 확인합니다. 햄스터인간을 조사하면 사망합니다."},
	{ID: RoleMedium, Name: "영매", Icon: "🕯️", Team: TeamVillage, Count: 1, Toggleable: true, DefaultOn: true, Desc: "둘째 날 밤부터 전날 낮에 처형된 사람이 늑대였는지 확인합니다."},
	{ID: RoleBodyguard, Name: "보디가드", Icon: "🛡️", Team: TeamVillage, Count: 1, Toggleable: true, DefaultOn: true, Desc: "둘째 날 밤부터 1명을 늑대 습격에서 보호합니다. (본인·연속 보호 불가)"},
	{ID: RoleMason, Name: "프리메이슨 (2명)", Icon: "🤝", Team: TeamVillage, Count: 2, Toggleable: true, DefaultOn: false, Desc: "2인 세트로 배정되며 첫날 밤 서로가 확실한 시민임을 확인합니다."},
	{ID: RoleOwl, Name: "부엉이", Icon: "🦉", Team: TeamVillage, Count: 1, Toggleable: true, DefaultOn: false, Desc: "둘째 날 밤부터 1명을 지목해 다음 날 결선 후보에 강제로 올립니다. (단순 투표에서는 그 사람에게 1표 추가)"},
	{ID: RoleWitch, Name: "마녀", Icon: "🧪", Team: TeamVillage, Count: 1, Toggleable: true, DefaultOn: false, Desc: "회복약 1회(습격 피해자 구출)와 독약 1회(생존자 1명 처치)를 보유합니다."},
	{ID: RoleHunter, Name: "사냥꾼", Icon: "🏹", Team: TeamVillage, Count: 1, Toggleable: true, DefaultOn: false, Desc: "밤에 죽거나 낮에 처형될 때 생존자 1명을 지정해 동반 탈락시킵니다."},
	{ID: RoleCupid, Name: "큐피드", Icon: "💘", Team: TeamVillage, Count: 1, Toggleable: true, DefaultOn: false, Desc: "첫날 밤 2명을 연인으로 연결합니다. 연인은 밤 채팅을 공유하고 함께 죽습니다."},
	{ID: RoleElder, Name: "장로", Icon: "🧓", Team: TeamVillage, Count: 1, Toggleable: true, DefaultOn: false, Desc: "늑대 습격을 1회 버팁니다. 낮 투표 처형에는 바로 사망합니다."},
	{ID: RoleMytho, Name: "신화광", Icon: "🎭", Team: TeamVillage, Count: 1, Toggleable: true, DefaultOn: false, Desc: "둘째 날 밤 1명을 복사해 늑대면 늑대, 예언자면 예언자, 그 외엔 시민이 됩니다."},
	{ID: RoleFortune, Name: "점술가", Icon: "🃏", Team: TeamVillage, Count: 1, Toggleable: true, DefaultOn: false, Desc: "예언자와 똑같은 능력을 가진 두 번째 조사자입니다. 예언자와 서로 누군지 모릅니다."},
	{ID: RoleDetector, Name: "감별사", Icon: "🔍", Team: TeamVillage, Count: 1, Toggleable: true, DefaultOn: false, Desc: "둘째 날 밤부터 매일 밤, 살아 있는 악한 존재(늑대·젖소인간·햄스터인간·사악한 예언자)의 수를 알게 됩니다."},
	{ID: RoleNotary, Name: "공증인", Icon: "📜", Team: TeamVillage, Count: 1, Toggleable: true, DefaultOn: false, Desc: "모두가 비밀 유언장을 쓸 수 있습니다. 공증인이 죽으면 정체가 공개되고, 그때까지 죽은 사람들의 유언장이 모두 낭독됩니다."},
	{ID: RoleNecro, Name: "강령술사", Icon: "🧟", Team: TeamVillage, Count: 1, Toggleable: true, DefaultOn: false, Desc: "게임 중 단 한 번, 밤에 선언하면 그날 밤 늑대에게 죽은 사람이 좀비로 되살아납니다. 자신이 죽은 뒤에도 쓸 수 있지만 자신은 살릴 수 없습니다."},
	{ID: RoleTwoFaced, Name: "이중인격자", Icon: "🌗", Team: TeamVillage, Count: 1, Toggleable: true, DefaultOn: false, Desc: "둘째 날 밤부터, 게임 중 단 한 번 생존자 1명을 처치합니다. 보디가드로 막을 수 없습니다."},
	{ID: RolePortrait, Name: "초상화의 주인", Icon: "🖼️", Team: TeamVillage, Count: 1, Toggleable: true, DefaultOn: false, Desc: "첫날 밤 1명에게 초상화를 줍니다(공개). 자신이 죽게 되면 정체를 밝히고 초상화를 받은 사람이 대신 죽습니다. (1회, 발동 여부 선택 가능)"},
	{ID: RoleAvenger, Name: "해골의 복수자", Icon: "☠️", Team: TeamVillage, Count: 1, Toggleable: true, DefaultOn: false, Desc: "첫날 밤 1명에게 해골 패를 줍니다(공개). 패를 가진 사람은 매일 밤 다른 사람에게 넘깁니다. 복수자가 죽을 때 정체를 밝히면 그 순간 패를 가진 사람도 함께 죽습니다."},
	{ID: RoleDeadAlive, Name: "산송장", Icon: "⚰️", Team: TeamVillage, Count: 1, Toggleable: true, DefaultOn: false, Desc: "처음부터 죽은 사람으로 계산합니다(늑대 승리 판정에서 빠짐). 대신 처형이나 습격으로 죽어도 정체를 밝히고 끝까지 토론과 투표에 참여합니다."},
	{ID: RoleVillager, Name: "마을주민", Icon: "🧑", Team: TeamVillage, Count: 1, Toggleable: false, DefaultOn: true, Desc: "특수 능력은 없지만 토론과 투표로 마을을 지킵니다. (남은 자리 자동 배정)"},

	// Solo team
	{ID: RoleHamster, Name: "햄스터인간", Icon: "🐹", Team: TeamSolo, Count: 1, Toggleable: true, DefaultOn: false, Desc: "늑대 습격 면역, 예언자 조사 시 사망. 게임 끝까지 생존하면 단독 승리합니다."},
	{ID: RoleTanner, Name: "무두장이", Icon: "🪢", Team: TeamSolo, Count: 1, Toggleable: true, DefaultOn: false, Desc: "낮 투표로 처형당하면 즉시 단독 승리합니다."},
	{ID: RoleDevil, Name: "악마", Icon: "😈", Team: TeamSolo, Count: 1, Toggleable: true, DefaultOn: false, Desc: "늑대 습격 면역, 조사에는 늑대로 보입니다. 늑대에게 한 번 이상 습격당한 뒤 낮 투표로 처형되면 단독 승리합니다. (습격 전에 처형되면 그냥 패배)"},
	{ID: RoleDarkSeer, Name: "사악한 예언자", Icon: "👁️", Team: TeamSolo, Count: 1, Toggleable: true, DefaultOn: false, Desc: "밤마다 1명이 늑대인지 확인합니다. 조사에는 늑대로, 승패 계산에선 시민으로 보입니다. 게임이 끝날 때 자신 포함 2명 이하가 살아 있으면 단독 승리, 먼저 죽었다면 마을이 이길 때 함께 승리합니다."},
}

var roleByID = func() map[string]RoleMeta {
	m := make(map[string]RoleMeta, len(AllRoles))
	for _, r := range AllRoles {
		m[r.ID] = r
	}
	return m
}()

func roleMeta(id string) RoleMeta {
	if r, ok := roleByID[id]; ok {
		return r
	}
	return RoleMeta{ID: id, Name: id, Icon: "❓", Team: TeamVillage}
}

// isWolfTeam reports pack membership: hunts together, wolf chat, counted as
// a wolf for the win check.
func isWolfTeam(role string) bool {
	return role == RoleWolf || role == RoleStealthWolf || role == RoleShamanWolf || role == RoleTraitorWolf
}

// packExtras are wolf-pack roles that take a seat out of the wolf count.
var packExtras = []string{RoleStealthWolf, RoleShamanWolf, RoleTraitorWolf}

// appearsWolf reports what seers, mediums and the dark seer see. Stealth wolf,
// minion, and hamster appear human; werecow, devil and dark seer appear wolf.
func appearsWolf(role string) bool {
	switch role {
	case RoleWolf, RoleShamanWolf, RoleTraitorWolf, RoleWerecow, RoleDevil, RoleDarkSeer:
		return true
	}
	return false
}

// isSeerLike roles investigate every night and kill the hamster they look at.
func isSeerLike(role string) bool { return role == RoleSeer || role == RoleFortune }

// isEvil is what the detector counts.
func isEvil(role string) bool {
	return isWolfTeam(role) || role == RoleWerecow || role == RoleHamster || role == RoleDarkSeer
}

// isNaughty is the Santa card's answer: the pack, the hamster-likes, and the
// seers and mediums ("no presents for them this year").
func isNaughty(role string) bool {
	switch role {
	case RoleHamster, RoleDarkSeer, RoleSeer, RoleFortune, RoleMedium, RoleDetector:
		return true
	}
	return isWolfTeam(role)
}

// winsWithWolves lists who shares a wolf-side victory.
func winsWithWolves(role string) bool {
	return isWolfTeam(role) || role == RoleMinion || role == RoleWerecow
}

// Options configures roles and rules for a Tabula match.
type Options struct {
	WolfCount        int             `json:"wolfCount"`
	Roles            map[string]bool `json:"roles"`
	RevealOnDeath    bool            `json:"revealOnDeath"`
	Santa            bool            `json:"santa"` // rotating Santa card: nightly naughty/nice check
	FirstNightAttack bool            `json:"firstNightAttack"`
	SeerFirstNight   bool            `json:"seerFirstNight"`
	VoteMode         string          `json:"voteMode"` // "runoff" | "simple"
	DayTimer         int             `json:"dayTimer"`
	NightTimer       int             `json:"nightTimer"`
	VoteTimer        int             `json:"voteTimer"`
}

// DefaultOptions returns a balanced starting configuration for ~8 players.
func DefaultOptions() Options {
	roles := make(map[string]bool)
	for _, r := range AllRoles {
		if r.Toggleable {
			roles[r.ID] = r.DefaultOn
		}
	}
	return Options{
		WolfCount:        2,
		Roles:            roles,
		RevealOnDeath:    false,
		FirstNightAttack: false,
		SeerFirstNight:   true,
		VoteMode:         "runoff",
		DayTimer:         180,
		NightTimer:       45,
		VoteTimer:        45,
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
			Roles map[string]bool `json:"roles"`
		}
		if err := json.Unmarshal(raw, &check); err != nil {
			return nil, fmt.Errorf("잘못된 게임 설정입니다")
		}
		if check.Roles != nil {
			opts.Roles = map[string]bool{}
		}
		if err := json.Unmarshal(raw, &opts); err != nil {
			return nil, fmt.Errorf("잘못된 게임 설정입니다")
		}
	}
	if opts.Roles == nil {
		opts.Roles = DefaultOptions().Roles
	}
	cleanRoles := make(map[string]bool)
	for _, r := range AllRoles {
		if r.Toggleable {
			cleanRoles[r.ID] = opts.Roles[r.ID]
		}
	}
	opts.Roles = cleanRoles
	if opts.WolfCount < 1 {
		opts.WolfCount = 1
	}
	if opts.WolfCount > 4 {
		opts.WolfCount = 4
	}
	if opts.VoteMode != "simple" {
		opts.VoteMode = "runoff"
	}
	opts.DayTimer = pickAllowed(opts.DayTimer, []int{60, 120, 180, 240, 300}, 180)
	opts.NightTimer = pickAllowed(opts.NightTimer, []int{20, 30, 45, 60, 90}, 45)
	opts.VoteTimer = pickAllowed(opts.VoteTimer, []int{20, 30, 45, 60}, 45)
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

// buildDeck validates the toggled roles against playerCount and returns the
// role slice to shuffle and deal. Wolves are always dealt as configured; when
// more special roles are on than there are seats left, a random subset of them
// is dealt (a role with Count>1 comes in or stays out as a whole), so players
// only know which roles might be in the game.
func buildDeck(playerCount int, opts Options, rng *mrand.Rand) ([]string, error) {
	var deck []string
	// Wolf pack: wolfCount counts total wolves including the pack extras
	// when toggled ON, while always ensuring at least 1 wolf-team member.
	extraWolves := 0
	for _, id := range packExtras {
		if opts.Roles[id] {
			deck = append(deck, id)
			extraWolves++
		}
	}
	baseWolves := opts.WolfCount - extraWolves
	if baseWolves < 0 {
		baseWolves = 0
	}
	if extraWolves == 0 && baseWolves < 1 {
		baseWolves = 1
	}
	for i := 0; i < baseWolves; i++ {
		deck = append(deck, RoleWolf)
	}
	totalWolves := extraWolves + baseWolves
	if totalWolves*2 >= playerCount {
		return nil, fmt.Errorf("늑대(%d명)는 전체 인원(%d명)의 절반 미만이어야 합니다", totalWolves, playerCount)
	}

	var units []RoleMeta
	for _, r := range AllRoles {
		// Pack extras were already added above; the minion and werecow are
		// wolf-side but not wolves, so they are dealt here.
		if !r.Toggleable || r.ID == RoleStealthWolf || r.ID == RoleShamanWolf || r.ID == RoleTraitorWolf {
			continue
		}
		if opts.Roles[r.ID] {
			units = append(units, r)
		}
	}
	if candidateSeats(units) > playerCount-len(deck) {
		rng.Shuffle(len(units), func(i, j int) { units[i], units[j] = units[j], units[i] })
	}
	for _, r := range units {
		if len(deck)+r.Count > playerCount {
			continue
		}
		for i := 0; i < r.Count; i++ {
			deck = append(deck, r.ID)
		}
	}
	for len(deck) < playerCount {
		deck = append(deck, RoleVillager)
	}
	return deck, nil
}

func candidateSeats(units []RoleMeta) int {
	n := 0
	for _, r := range units {
		n += r.Count
	}
	return n
}

// possible reports whether a role was switched on for this game. With more
// roles on than seats it may not have been dealt, so anything public (the
// witch's dawn phase, the notary's wills) goes by this, not by the deal.
func (o Options) possible(role string) bool { return o.Roles[role] }
