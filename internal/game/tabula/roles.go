// Package tabula implements 늑대인간 마을, a 5–16 player social deduction game
// with toggleable roles, private chat channels (wolf/lovers/ghost), phase
// timers, and spectator privacy. Non-commercial fan-made game inspired by
// Lupus in Tabula and classic werewolf games; no official names or art are used.
package tabula

import (
	"encoding/json"
	"fmt"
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

// Role IDs (17 roles total: 4 wolf-team, 11 village-team, 2 solo).
const (
	RoleWolf        = "wolf"         // 늑대인간
	RoleMinion      = "minion"       // 광인 (빙의자)
	RoleStealthWolf = "stealth_wolf" // 은신 늑대 (조사 시 시민 판정)
	RoleShamanWolf  = "shaman_wolf"  // 주술 늑대 (밤마다 정확한 직업 확인)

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

	RoleHamster = "hamster" // 햄스터인간
	RoleTanner  = "tanner"  // 무두장이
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
	{ID: RoleMinion, Name: "광인", Icon: "🤡", Team: TeamWolf, Count: 1, Toggleable: true, DefaultOn: true, Desc: "늑대 승리가 곧 자기 승리지만 서로 누군지 모릅니다. 조사에는 시민으로 보입니다."},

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
	{ID: RoleVillager, Name: "마을주민", Icon: "🧑", Team: TeamVillage, Count: 1, Toggleable: false, DefaultOn: true, Desc: "특수 능력은 없지만 토론과 투표로 마을을 지킵니다. (남은 자리 자동 배정)"},

	// Solo team
	{ID: RoleHamster, Name: "햄스터인간", Icon: "🐹", Team: TeamSolo, Count: 1, Toggleable: true, DefaultOn: false, Desc: "늑대 습격 면역, 예언자 조사 시 사망. 게임 끝까지 생존하면 단독 승리합니다."},
	{ID: RoleTanner, Name: "무두장이", Icon: "🪢", Team: TeamSolo, Count: 1, Toggleable: true, DefaultOn: false, Desc: "낮 투표로 처형당하면 즉시 단독 승리합니다."},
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

func isWolfTeam(role string) bool {
	return role == RoleWolf || role == RoleStealthWolf || role == RoleShamanWolf
}

// appearsWolf reports what Seer and Medium see when inspecting a role.
// Stealth wolf, minion, and hamster appear human.
func appearsWolf(role string) bool {
	return role == RoleWolf || role == RoleShamanWolf
}

// Options configures roles and rules for a Tabula match.
type Options struct {
	WolfCount        int             `json:"wolfCount"`
	Roles            map[string]bool `json:"roles"`
	RevealOnDeath    bool            `json:"revealOnDeath"`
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
// role slice to shuffle and deal.
func buildDeck(playerCount int, opts Options) ([]string, error) {
	var deck []string
	// Wolf pack: wolfCount counts total wolves including stealth/shaman wolves
	// when toggled ON, while always ensuring at least 1 wolf-team member.
	extraWolves := 0
	for _, id := range []string{RoleStealthWolf, RoleShamanWolf} {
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

	for _, r := range AllRoles {
		// Stealth/shaman wolves were already added as part of the pack above;
		// the minion is wolf-team but not a wolf, so it is dealt here.
		if !r.Toggleable || r.ID == RoleStealthWolf || r.ID == RoleShamanWolf {
			continue
		}
		if opts.Roles[r.ID] {
			for i := 0; i < r.Count; i++ {
				deck = append(deck, r.ID)
			}
		}
	}
	if len(deck) > playerCount {
		return nil, fmt.Errorf("켜진 특수 직업(%d명)이 현재 인원(%d명)보다 많습니다. 일부 직업을 꺼주세요", len(deck), playerCount)
	}
	for len(deck) < playerCount {
		deck = append(deck, RoleVillager)
	}
	return deck, nil
}
