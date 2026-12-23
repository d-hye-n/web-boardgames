package seti

import "strings"

// agency is a space agency with its own powers and start.
type agency struct {
	Name   string
	Easy   bool   // recommended for the first game
	Always string // lasting ability, in words
	Once   string // once per round, in words
	Cr, En, Card, Pub,
	Data int // start
	Tucks  int // income increases at the start
	Probes int
	Income string
}

const (
	cosmos = iota
	deepSky
	fenwick
	futurespan
	helion
	relay
	dynamics
	sentinel
	stratus
	turing
	xenolab
)

var agencies = []agency{
	{"코스모스 전략 그룹", false, "주요 행동으로 카드를 쓰면 구역 색이 맞는 빈칸 하나를 채우고 보상: 노랑·검정 [cr]1, 빨강·검정 [pub]1, 파랑·검정 [data]1", "[pick]1을 받고 채운 칸을 모두 비우기", 4, 2, 1, 1, 0, 2, 0, "cr*2 en card"},
	{"심우주 조사단", true, "데이터 분석에 에너지가 들지 않음", "손 카드 1장을 카드 열의 카드 1장과 바꾸기", 3, 2, 0, 3, 1, 2, 0, "cr*2 en*2 card tok"},
	{"펜윅 연구 센터", true, "기술 개발에 명성이 5만 듦", "[pub]1을 내고 [pick]1을 받은 뒤 그 카드의 귀퉁이 효과 받기", 3, 1, 0, 4, 0, 3, 0, "cr*3 en pub"},
	{"퓨처스팬 연구원", false, "준비한 카드가 토큰에 도달하면 주요 행동으로 비용 없이 사용", "토큰을 3칸 앞으로 밀고 [card]1", 3, 3, 1, 3, 0, 2, 0, "cr*2 en card"},
	{"헬리온 연합체", false, "기술을 개발하면 맞는 빈칸 하나를 채우고 보상: 탐사선 [en]1, 망원경 [tok]1, 컴퓨터 [data]1", "내 탐사선이나 망원경 기술 하나를 없애고 수입 증가, 채운 칸을 모두 비우기", 3, 2, 0, 7, 0, 0, 0, "cr*3 en card pub"},
	{"임무 중계소", false, "처음에 임무 금색 타일의 가장 낮은 칸을 차지함. 임무가 있는 카드를 쓰면 [pub]1", "[pub]2를 내고 [pick]1을 받은 뒤 그 카드의 수입 자원 받기", 3, 2, 2, 2, 0, 3, 0, "cr en card"},
	{"궤도 역학사", true, "우주에 탐사선을 하나 더 둘 수 있음. 탐사선 2대를 띄우고 시작", "서로 다른 탐사선을 2대까지 한 칸씩 이동", 2, 2, 0, 3, 0, 2, 2, "cr*3 en card"},
	{"파수꾼 탐사망", false, "탐사선을 발사하면 그 구역에 [sig] 신호", "이번 차례에 주요 행동으로 쓴 카드(외계종 카드 제외)의 귀퉁이 효과 받기", 4, 2, 0, 3, 0, 1, 0, "cr*3 en card tok"},
	{"스트라투스 코어", true, "", "카드 열 3장의 귀퉁이 효과를 모두 받기 (카드는 그대로)", 3, 2, 1, 3, 0, 3, 0, "cr*2 en card"},
	{"튜링 시스템즈", false, "컴퓨터 기술을 개발하면 [pub]1", "탐사선이나 망원경 기술 하나를 골라 이번 차례 동안 가진 것처럼 쓰기", 4, 2, 1, 2, 0, 2, 0, "cr*2 en*2 card data"},
	{"제노랩", false, "할인 행동 타일 3개: [cr]1 발사(분홍), [en]2 스캔(노랑), [pub]4 기술 개발(파랑). 쓴 타일은 그 색 흔적을 놓으면 다시 켜짐", "", 2, 2, 1, 1, 0, 3, 0, "cr*2 en card"},
}

// quick is a quick start card: something already done, and what it earned.
type quick struct {
	Mark string // trace:red, signal:star:n, orbit:planet
	Fx   string
}

var quickStarts = []quick{
	{"trace:yellow", "vp*3 pub"}, {"trace:red", "vp*3 pub"},
	{"signal:barnard:2", "vp*2 data*2"}, {"signal:proxima:2", "vp*2 data*2"},
	{"signal:sirius:2", "vp*2 data*2"}, {"signal:procyon:2", "vp*2 data*2"},
	{"signal:kepler:2", "vp*2 data*2"}, {"signal:virginis:2", "vp*2 data*2"},
	{"signal:pictoris:2", "vp*2 data*2"}, {"signal:vega:1", "tok data"},
	{"orbit:saturn", "vp*4 pub*2"}, {"orbit:venus", "vp*3 pub en"},
	{"orbit:jupiter", "vp*3 pub data"}, {"orbit:mercury", "vp*2 pub cr"},
	{"orbit:uranus", "earn:card"}, {"orbit:neptune", "earn:data"},
	{"orbit:mars", "vp*3 pub card"},
	{"", "vp*3 cr card"}, {"", "vp*3 en card"}, {"", "vp*4 tok pub"}, {"", "vp*3 pub*3"},
}

func (q quick) text() string {
	k, a, _ := strings.Cut(q.Mark, ":")
	s := ""
	switch k {
	case "trace":
		s = "오른쪽 외계종 발견 칸에 " + traceName(a) + " · "
	case "signal":
		key, n, _ := strings.Cut(a, ":")
		s = stars[starIndex(key)].Name + "에 신호 " + n + "개 · "
	case "orbit":
		s = planetByKey(a).Name + "에 궤도선 · "
	}
	if a, ok := strings.CutPrefix(q.Fx, "earn:"); ok {
		return s + "수입 [" + a + "]1 증가"
	}
	return s + sayFx(q.Fx)
}
