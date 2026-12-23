package seti

import (
	"fmt"
	"strconv"
	"strings"
	"sync"
)

// The language of card effects. Effects are separated by spaces:
//
//	kind[:arg][!][*n][=sub]
//
// "!" marks signals that yield no data and sub holds nested effects joined by
// "," (and alternatives joined by "/"). A condition is spec, spec~n (at least
// n) or spec!n (exactly n), where spec is something count() can count.

// eff is one effect waiting to be resolved.
type eff struct {
	K    string // kind
	A    string // argument
	N    int
	Sub  string
	No   bool // signals without data
	P    int  // who resolves it
	Card int  // the card it comes from, -1 for none
	Free bool // part of a free action, which nothing may interrupt
	S    int  // scratch: sector, planet, step...
}

func parseOne(tok string) eff {
	e := eff{N: 1, Card: -1}
	head, sub, _ := strings.Cut(tok, "=")
	e.Sub = sub
	if h, n, ok := strings.Cut(head, "*"); ok {
		head = h
		e.N, _ = strconv.Atoi(n)
	}
	if strings.HasSuffix(head, "!") {
		head, e.No = head[:len(head)-1], true
	}
	e.K, e.A, _ = strings.Cut(head, ":")
	if e.K == "if" { // the condition may itself hold "!"
		_, e.A, _ = strings.Cut(strings.SplitN(tok, "=", 2)[0], ":")
		e.N, e.No = 1, false
	}
	return e
}

func parseFx(s string) []eff {
	var out []eff
	for _, tok := range strings.Fields(s) {
		out = append(out, parseOne(tok))
	}
	return out
}

// subFx parses nested effects, joined by commas.
func subFx(s string) []eff { return parseFx(strings.ReplaceAll(s, ",", " ")) }

// cond is one comparison of a count.
type cond struct {
	spec  string
	n     int
	exact bool
}

func parseCond(s string) cond {
	s = strings.TrimSpace(s)
	if a, n, ok := strings.Cut(s, "~"); ok {
		v, _ := strconv.Atoi(n)
		return cond{a, v, false}
	}
	if a, n, ok := strings.Cut(s, "!"); ok {
		v, _ := strconv.Atoi(n)
		return cond{a, v, true}
	}
	return cond{s, 1, false}
}

func (g *Game) holds(p int, s string, card int) bool {
	for _, part := range strings.Split(s, "&") {
		c := parseCond(part)
		v := g.count(p, c.spec, card)
		if c.exact && v != c.n || !c.exact && v < c.n {
			return false
		}
	}
	return true
}

// circle is one space of a trigger mission.
type circle struct{ on, fx string }

// card is one printed card.
type card struct {
	ID      string
	Name    string
	Corner  string
	Sector  int
	Cost    int
	Income  string
	Fx      string
	Circles []circle
	Cond    string // conditional mission; "@" is a Centaurian message
	Reward  string
	End     string
	Alien   int // species the card belongs to, -1 for none
	Expand  bool
	Mars    bool // counts as a card about Mars
}

func (c *card) mission() bool { return len(c.Circles) > 0 || c.Cond != "" && c.Cond != "@" }

// deckCards holds every card that can be in a hand; a card is its index here.
var deckCards []card

var (
	basePool   []int
	agencyPool []int
	alienPool  [speciesCount][]int
)

func lines(table string) []string {
	return strings.Split(strings.TrimSpace(table), "\n")
}

func parseCard(f []string) card {
	c := card{ID: f[0], Name: f[1], Corner: f[2], Sector: colorIndex(f[3]), Income: f[5], Fx: f[6], End: f[9], Alien: -1}
	c.Cost, _ = strconv.Atoi(f[4])
	if f[7] != "" {
		for _, m := range strings.Split(f[7], ";") {
			on, fx, _ := strings.Cut(m, ">")
			c.Circles = append(c.Circles, circle{on, fx})
		}
	}
	if a, b, ok := strings.Cut(f[8], "=>"); ok {
		c.Cond, c.Reward = strings.TrimSpace(a), strings.TrimSpace(b)
	}
	c.Mars = strings.Contains(c.Name, "화성") || strings.Contains(f[6]+f[7]+f[8]+f[9], "mars")
	return c
}

func init() {
	add := func(c card) int {
		deckCards = append(deckCards, c)
		return len(deckCards) - 1
	}
	for _, l := range lines(baseCards) {
		basePool = append(basePool, add(parseCard(strings.Split(l, "|"))))
	}
	for _, l := range lines(agencyCards) {
		c := parseCard(strings.Split(l, "|"))
		c.Expand = true
		agencyPool = append(agencyPool, add(c))
	}
	for _, l := range lines(speciesCards) {
		kind, rest, _ := strings.Cut(l, "|")
		c := parseCard(strings.Split(rest, "|"))
		for k, s := range speciesList {
			if s.key == kind {
				c.Alien = k
			}
		}
		alienPool[c.Alien] = append(alienPool[c.Alien], add(c))
	}
	for _, l := range lines(exertianCards) {
		f := strings.Split(l, "|")
		e := exertian{Name: f[0], Cond: f[2]}
		e.Danger, _ = strconv.Atoi(f[1])
		e.Points, _ = strconv.Atoi(f[3])
		exertians = append(exertians, e)
	}
	usual.rateCards()
	viewCards()
}

// ---------- in words ----------

var resourceNames = map[string]string{
	"vp": "점수", "cr": "크레딧", "en": "에너지", "pub": "명성", "data": "데이터",
	"card": "무작위 카드", "pick": "카드", "tok": "신호 토큰", "exo": "유물", "move": "이동",
	"acard": "외계종 카드",
}

var colorNames = []string{"노랑", "빨강", "파랑", "검정"}
var colorKeys = []string{"yellow", "red", "blue", "black"}

func colorIndex(s string) int {
	for i, k := range colorKeys {
		if k == s {
			return i
		}
	}
	return -1
}

// Traces: red ones come from stars, yellow from landing, blue from computers.
var traceKeys = []string{"red", "yellow", "blue"}
var traceNames = []string{"분홍", "노랑", "파랑"}

func traceIndex(s string) int {
	for i, k := range traceKeys {
		if k == s {
			return i
		}
	}
	return -1
}

func traceName(s string) string {
	if i := traceIndex(s); i >= 0 {
		return traceNames[i] + " 흔적"
	}
	return "흔적"
}

var techKinds = []string{"probe", "scan", "comp"}
var techKindNames = []string{"탐사선", "망원경", "컴퓨터"}

func techName(s string) string {
	for i, k := range techKinds {
		if k == s {
			return techKindNames[i] + " 기술"
		}
	}
	switch s {
	case "probe+scan":
		return "탐사선 또는 망원경 기술"
	case "best":
		return "가장 많은 종류의 기술"
	}
	return "기술"
}

var glyphKeys = []string{"red", "purple", "blue", "yellow", "orange", "gray", "green"}
var glyphNames = []string{"빨강", "보라", "파랑", "노랑", "주황", "회색", "초록"}

func glyphIndex(s string) int {
	for i, k := range glyphKeys {
		if k == s {
			return i
		}
	}
	return -1
}

// amount writes a resource as "[pub]2", which the page turns into an icon.
func amount(kind string, n int) string { return fmt.Sprintf("[%s]%d", kind, n) }

var said sync.Map // effect texts in words, of which there are few

func sayFx(s string) string {
	if t, ok := said.Load(s); ok {
		return t.(string)
	}
	t := sayAll(parseFx(s))
	said.Store(s, t)
	return t
}

func sayAll(es []eff) string {
	var out []string
	for _, e := range es {
		out = append(out, e.say())
	}
	return strings.Join(out, " · ")
}

func times(n int) string {
	if n > 1 {
		return fmt.Sprintf(" ×%d", n)
	}
	return ""
}

func (e eff) say() string {
	base, arg, _ := strings.Cut(e.A, ":")
	switch e.K {
	case "vp", "cr", "en", "pub", "data", "card", "tok", "exo", "move", "acard":
		return amount(e.K, e.N)
	case "pick":
		if base == "corner" {
			return "[pick]1, 그 카드의 귀퉁이 효과도 받기"
		}
		return amount("pick", e.N)
	case "gl":
		return fmt.Sprintf("[gl-%s]%d", e.A, e.N)
	case "income":
		return "[income] 수입 증가"
	case "self":
		return "[income] 이 카드를 수입으로 묻기"
	case "launch":
		if base == "nolimit" {
			return "[launch] 발사" + times(e.N) + " (탐사선 한도 무시)"
		}
		return "[launch] 발사" + times(e.N)
	case "orbit":
		return "[orbit] 궤도선"
	case "ol":
		return "[orbit] 궤도선 또는 [land] 착륙"
	case "land":
		switch base {
		case "moon":
			return "[land] 행성이나 위성에 착륙 (기술 없이도)"
		case "again":
			return "[land] 착륙 (이미 찬 칸의 보상도 받음)"
		case "rover":
			return "[land] 착륙 · 화성, 수성, 위성이면 [vp]4"
		case "reuse":
			return "[land] 착륙 · 이미 착륙선이 있던 행성이면 이 카드를 손으로"
		case "oumuamua":
			return "[land] 착륙 · 방주라면 [vp]3"
		}
		return "[land] 착륙"
	case "scan":
		return "[scan] 스캔 행동"
	case "sig":
		where := map[string]string{
			"any": "원하는 구역", "probe": "내 탐사선이 있는 구역", "around": "내 탐사선이 있는 구역과 양옆 구역",
			"row": "카드 열에서 버린 카드의 구역", "hand": "손에서 버린 카드의 구역(선택)", "deck": "덱 맨 위 카드의 구역",
			"landed": "방금 착륙한 행성의 구역", "strong": "내 신호가 3개 이상인 구역", "anomaly": "다음에 닿을 균열 구역",
		}[base]
		if c := colorIndex(base); c >= 0 {
			where = colorNames[c] + " 구역"
		}
		if base == "star" {
			where = stars[starIndex(arg)].Name
		}
		if base == "planet" {
			where = planetByKey(arg).Name + " 구역"
		}
		t := "[sig] " + where + "에 신호" + times(e.N)
		if e.No {
			t += " (데이터 없음)"
		}
		return t
	case "tech":
		t := "[rot] 공전 · [tech] " + techName(base)
		switch {
		case base == "others":
			return "[tech] 다른 사람이 개발한 기술 (공전 없음, 타일 보너스 없음)"
		case base == "shared":
			return "[rot] 공전 · [tech] 다른 사람이 개발한 기술"
		case arg == "coop":
			t += " · 다른 사람이 개발한 것이면 [pub]2"
		case arg == "again":
			t += " · 타일 보너스를 한 번 더"
		}
		return t
	case "trace":
		if traceIndex(base) < 0 {
			switch arg {
			case "count":
				return "[trace-any] 흔적 · 그 색 내 흔적마다 [vp]1"
			case "set":
				return "[trace-any] 세 색을 모두 모은 외계종에 흔적"
			}
			return "[trace-any] 아무 흔적"
		}
		t := "[trace-" + base + "] " + traceName(base)
		if arg == "same" {
			t += " (그 색 흔적이 이미 있는 외계종에)"
		}
		return t + times(e.N)
	case "org":
		return "[org-" + e.A + "] " + traceNames[traceIndex(e.A)] + " 구역 핵 보상"
	case "when":
		return "이번 차례에 " + sayWhen(e.A) + " " + sayAll(subFx(e.Sub))
	case "if":
		if when, ok := strings.CutSuffix(sayCond(e.A), "있음"); ok {
			return when + "있으면 " + sayAll(subFx(e.Sub))
		}
		return sayCond(e.A) + "이면 " + sayAll(subFx(e.Sub))
	case "per":
		return sayCount(e.A) + "마다 " + sayAll(subFx(e.Sub))
	case "either":
		var alts []string
		for _, a := range strings.Split(e.Sub, "/") {
			alts = append(alts, "("+sayAll(subFx(a))+")")
		}
		return strings.Join(alts, " 또는 ")
	case "unorbit":
		return "내 궤도선 하나를 치우고 " + sayAll(subFx(e.Sub))
	case "unland":
		return "내 착륙선 하나를 치우고 " + sayAll(subFx(e.Sub))
	case "relaunch":
		return "그 행성 칸에 탐사선 놓기 (한도 무시)"
	case "osiris":
		return "내 탐사선 하나를 골라, 소행성 위면 [data]2, 이웃한 소행성마다 [data]1"
	case "sling":
		return "이번 차례에 행성을 방문할 때마다 [pub]1 대신 [move]1을 받을 수 있음"
	case "sail":
		return "이번 차례에 방문한 서로 다른 행성마다 [vp]1 (지구 포함)"
	case "noast":
		return "이번 차례에는 소행성을 떠날 때 추가 이동이 들지 않음"
	case "nopub":
		return "이번 차례에는 이동으로 명성을 얻지 못함"
	case "probesigs":
		return "탐사선을 3대까지 골라(누구 것이든) 그 구역마다 [sig] 신호"
	case "siguniq":
		return "신호를 놓은 서로 다른 구역마다 " + amount("vp", e.N)
	case "sigpay":
		return "이 스캔으로 " + colorNames[colorIndex(e.A)] + " 구역에 놓은 신호마다 " + amount("vp", e.N)
	case "techpay":
		return "그 종류의 내 기술마다 " + amount("vp", e.N)
	case "rowcorners":
		return "카드 열의 카드를 모두 버리고 귀퉁이 효과를 전부 받기"
	case "rowall":
		return "카드 열의 카드를 모두 가져오기"
	case "ret":
		return map[string]string{
			"sig1":      "그 구역의 내 신호가 딱 1개라면 이 카드를 손으로",
			"nearearth": "지구 옆 칸에 내 탐사선이 있으면 이 카드를 손으로",
			"company":   "지구에 다른 사람의 탐사선이 있으면 이 카드를 손으로",
		}[e.A]
	case "payad":
		return "크레딧을 원하는 만큼 내고 1개마다 [vp]2 [pub]2"
	case "zeropub":
		return "명성을 0으로 만들기"
	case "triple":
		return "외계종 카드가 아닌 손 카드 1장을 버리고 귀퉁이 효과를 3번 받기"
	case "dumpincome":
		return "손 카드를 원하는 만큼 버리고 그 수입 자원을 받기"
	case "dump":
		return "손 카드를 모두 버리기"
	case "recall":
		return "아직 완료하지 않은 내 임무 하나를 손으로 되돌리고 " + sayAll(subFx(e.Sub))
	case "sigwhere":
		return "내 신호가 있는 구역마다 [sig] 신호 (데이터 없음)"
	case "daily":
		return "그중 1장은 귀퉁이 효과로, 1장은 수입 자원으로 버리기"
	case "nextanomaly":
		return "다음에 닿을 균열의 보상 받기"
	case "sample":
		return "그 행성의 알을 모두 보고 하나를 캡슐에 싣기"
	case "look":
		if base == "probe" {
			return "내 탐사선이 있는 행성의 알을 보고 하나의 보상 받기"
		}
		return "목성이나 토성의 알을 보고 하나의 보상 받기"
	case "spec":
		return "데려온 알의 보상"
	case "oumpay":
		return "방주에 놓은 신호마다 " + amount("vp", e.N)
	case "oumhit":
		return "방주에 신호를 놓았다면 " + sayAll(subFx(e.Sub))
	case "mayexo":
		return "[exo]1을 내면 " + sayAll(subFx(e.Sub))
	case "useexo":
		return "[exo]" + strconv.Itoa(e.N) + " 내기"
	case "exomove":
		return "[exo]를 원하는 만큼 내고 1개마다 [move]2"
	case "amremove":
		return "이 외계종의 내 마커 하나를 치우고 그 색 구역의 핵 보상 받기"
	case "minor":
		return "작은 유산"
	case "major":
		return "큰 유산"
	}
	return e.K
}

func sayWhen(s string) string {
	switch s {
	case "sector":
		return "구역을 완성하면"
	case "samering":
		return "같은 고리 안에서 이동하면"
	case "planets2":
		return "서로 다른 행성을 2곳 방문하면"
	}
	_, a, _ := strings.Cut(s, ":")
	return placeName(a) + " 칸을 방문하면"
}

func placeName(s string) string {
	switch s {
	case "asteroid":
		return "소행성"
	case "comet":
		return "혜성"
	case "planet":
		return "행성(지구 제외)"
	case "orbited":
		return "내 궤도선이 있는 행성"
	}
	if p := planetByKey(s); p != nil {
		return p.Name
	}
	return s
}

// toward puts the particle for "to" after a name: 화성으로, 지구로.
func toward(name string) string {
	last := []rune(name)[len([]rune(name))-1]
	if end := (last - '가') % 28; last >= '가' && last <= '힣' && end != 0 && end != 8 { // 8 is ㄹ
		return name + "으로"
	}
	return name + "로"
}

func sayTrigger(on string) string {
	k, a, _ := strings.Cut(on, ":")
	switch k {
	case "launch":
		return "[launch] 발사"
	case "orbit":
		return "[orbit] 궤도선"
	case "land":
		return "[land] 착륙"
	case "ol":
		return "[orbit]/[land] 궤도선이나 착륙"
	case "scan":
		return "[scan] 스캔"
	case "pass":
		return "패스"
	case "mars":
		return "화성에 궤도선이나 착륙선, 또는 화성 카드 사용"
	case "tech":
		return "[tech] " + techName(a)
	case "trace":
		if a == "this" {
			return "[trace-any] 이 외계종에 흔적"
		}
		return "[trace-" + a + "] " + traceName(a)
	case "visit":
		return placeName(a) + " 방문"
	case "sig":
		return "[sig] " + colorNames[colorIndex(a)] + " 구역 신호"
	case "pay":
		return "비용이 [cr]" + a + "인 카드 사용"
	case "corner":
		return "[" + a + "] 귀퉁이로 카드 버리기"
	case "deliver":
		return "캡슐을 " + toward(placeName(a)) + " 운반"
	}
	return on
}

func sayCond(s string) string {
	var out []string
	for _, part := range strings.Split(s, "&") {
		c := parseCond(part)
		switch {
		case c.spec == "broke":
			out = append(out, "크레딧, 에너지, 손 카드가 모두 0")
		case c.spec == "sigall":
			out = append(out, "모든 구역에 내 신호나 승리 마커가 있음")
		case c.exact:
			out = append(out, fmt.Sprintf("%s 정확히 %d", sayCount(c.spec), c.n))
		default:
			out = append(out, fmt.Sprintf("%s %d 이상", sayCount(c.spec), c.n))
		}
	}
	return strings.Join(out, ", ")
}

// sayCount names what count() counts.
func sayCount(spec string) string {
	k, a, _ := strings.Cut(spec, ":")
	switch k {
	case "won":
		if a == "any" {
			return "내가 승리한 구역"
		}
		return "내가 승리한 " + colorNames[colorIndex(a)] + " 구역"
	case "wonsame":
		return "같은 구역에서 승리한 횟수"
	case "trace":
		return "내 " + traceName(a)
	case "traceeach":
		return "두 외계종 각각에 내 " + traceName(a)
	case "traceset":
		return "한 외계종에 모은 흔적 세 색 세트"
	case "tracesame":
		return "같은 색 내 흔적"
	case "thistrace":
		return "이 외계종의 내 " + traceName(a)
	case "thisset":
		return "이 외계종의 흔적 세 색 세트"
	case "thisboardset":
		return "이 외계종의 흔적 세 색 세트(발견 칸 제외)"
	case "othertrace":
		return "다른 외계종의 내 흔적"
	case "tech":
		return "내 " + techName(a)
	case "at":
		return planetByKey(a).Name + "의 내 궤도선과 착륙선(위성 포함)"
	case "orbits":
		return "내 궤도선"
	case "lands":
		return "행성 위 내 착륙선(위성 제외)"
	case "landall":
		return "내 착륙선(위성 포함)"
	case "placed":
		return "내 궤도선과 착륙선"
	case "samebody":
		return "한 행성에 있는 내 궤도선과 착륙선"
	case "bothplanet":
		return "궤도선과 착륙선이 모두 있는 행성"
	case "twoland":
		return "착륙선이 2개 이상 있는 행성"
	case "planets":
		return "궤도선이나 착륙선이 있는 행성"
	case "sigstars":
		return "내 신호가 있는 구역"
	case "sigcolors":
		return "내 신호가 있는 구역 색"
	case "siganom":
		return "균열 구역의 내 신호"
	case "hand":
		return "손 카드"
	case "handinc":
		return "수입이 [" + a + "]인 손 카드"
	case "handcorner":
		return "귀퉁이에 [" + a + "]가 있는 손 카드"
	case "income":
		if a == "all" {
			return "수입으로 묻은 카드"
		}
		return "[" + a + "] 수입으로 묻은 카드"
	case "score":
		return "점수"
	case "pub", "cr", "en", "exo":
		return resourceNames[k]
	case "data":
		return "저장소에 남은 데이터"
	case "datatotal":
		return "컴퓨터와 저장소의 데이터"
	case "probes":
		return "우주에 있는 내 탐사선"
	case "probe":
		return map[string]string{"asteroid": "소행성 위의 내 탐사선", "comet": "혜성 위의 내 탐사선", "nearast": "지구 옆 소행성 위의 내 탐사선"}[a]
	case "probeplanets":
		return "내 탐사선이 있는 서로 다른 행성(지구 제외)"
	case "far":
		return "내 탐사선과 지구 사이 거리"
	case "company":
		return "다른 탐사선과 같은 칸에 있는 내 탐사선"
	case "window":
		return "지구와 같은 구역에 있는 다른 행성과 혜성"
	case "earthanom":
		return "지구 구역의 균열"
	case "missions":
		return "완료한 임무"
	case "oumland":
		return "방주의 내 착륙선"
	case "oumsig":
		return "방주의 내 신호"
	case "exotrace":
		return "유물을 내고 놓은 이 외계종의 내 흔적"
	case "glyphmost":
		return "가장 많이 모은 문양 한 가지의 토큰"
	case "glyphset":
		return "가장 큰 서로 다른 문양 세트의 토큰"
	case "amempty":
		return "살아 있는 성운 판의 빈칸"
	}
	return spec
}

func sayEnd(s string) string {
	if s == "gold" {
		return "내가 고르지 않은 금색 점수 타일 하나의 마지막 칸 점수를 받음"
	}
	if n, spec, ok := strings.Cut(s, "?"); ok {
		return sayCount(spec) + "이 있으면 [vp]" + n
	}
	n, spec, _ := strings.Cut(s, "*")
	return sayCount(spec) + "마다 [vp]" + n
}
