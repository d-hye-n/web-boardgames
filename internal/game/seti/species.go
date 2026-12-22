package seti

// Species. The first five are from the board game, the last three from the
// space agencies expansion.
//
// What the expansion's species boards say is not published as text. The
// Glyphids and Amoeba spaces below were read from photographs of the boards;
// the Arkhos rewards (arkhosDeck and its board spaces) are our own, built
// around the published rules: clearance by breaking three security cards for
// two credits each, minor rewards on the board and major ones for a breach.

const (
	masca = iota
	anomaly
	oumu
	centa
	exert
	glyph
	amoeba
	arkhos
	speciesCount
)

// space is a place for a trace on a species board.
type space struct {
	Fx     string
	Data   int  // data to pay
	Exo    int  // fossils to pay
	Repeat bool // never full
	Danger int  // Exertians
	Level  int  // Arkhos: breached security cards needed
	Token  int  // Glyphids: 1 takes the token here, 2 also gets a new one
}

type species struct {
	key, Name string
	Hint      string
	Spaces    [3][]space // by trace, the lowest first
}

func same(list ...space) [3][]space { return [3][]space{list, list, list} }

var speciesList = [speciesCount]species{
	{"masca", "마스카미트", "목성과 토성에 숨은 표본을 캡슐로 실어 나릅니다. 가져온 표본은 파랑 줄의 새 칸이 됩니다.", [3][]space{
		{{Fx: "vp*5 acard"}, {Fx: "vp*3 acard"}, {Fx: "vp*5"}, {Fx: "vp*4"}},
		{{Fx: "vp*5 acard"}, {Fx: "vp*3 acard"}, {Fx: "vp*5"}, {Fx: "vp*4"}},
		{{Fx: "vp*5 acard"}, {Fx: "vp*3 acard"}, {}, {}, {}, {}, {}, {}, {}},
	}},
	{"anomaly", "이상 현상", "공전으로 지구가 이상 현상에 닿으면, 그 색 줄에서 가장 높은 칸을 차지한 사람이 보상을 받습니다.", same(
		space{Fx: "vp*4 acard"}, space{Fx: "vp*2 acard"}, space{Fx: "vp*2 pub"}, space{Fx: "vp*3"}, space{Fx: "vp*2", Repeat: true})},
	{"oumu", "오무아무아", "태양계에 새 천체가 나타납니다. 착륙하고 신호를 잡아 외계 화석을 모으세요.", same(
		space{Fx: "vp*25", Exo: 4}, space{Fx: "vp*3 acard exo"}, space{Fx: "vp*3 acard"}, space{Fx: "vp*2 exo"}, space{Fx: "vp*6", Exo: 1, Repeat: true})},
	{"centa", "센타우리안", "메시지는 지금 점수보다 15점 앞에서 도착합니다. 데이터를 내고 놓는 칸도 있습니다.", same(
		space{Fx: "vp*5 acard"}, space{Fx: "vp*3 acard"}, space{Fx: "vp*5"}, space{Fx: "vp*15", Data: 3}, space{Fx: "vp*6", Data: 1, Repeat: true})},
	{"exert", "엑설티안", "비밀 카드를 내려놓고 조건을 채우면 큰 점수! 하지만 가장 위험한 사람은 끝에 10%를 잃습니다.", [3][]space{
		{{Fx: "vp*9 cr", Danger: 3}, {Fx: "vp*7 cr", Danger: 3}, {Fx: "vp*5 cr", Danger: 2}, {Fx: "vp*4 cr", Danger: 2}, {Fx: "vp*3 pub", Danger: 1}},
		{{Fx: "vp*6 en card", Danger: 3}, {Fx: "vp*4 en card", Danger: 3}, {Fx: "vp*2 en card", Danger: 2}, {Fx: "vp en card", Danger: 2}, {Fx: "vp*3 pub", Danger: 1}},
		{{Fx: "vp*6 data pub", Danger: 3}, {Fx: "vp*4 data pub", Danger: 3}, {Fx: "vp*2 data pub", Danger: 2}, {Fx: "vp data pub", Danger: 2}, {Fx: "vp*3 pub", Danger: 1}},
	}},
	{"glyph", "글리피즈", "일곱 가지 상형문자 토큰을 모읍니다. 서로 다른 토큰 세트가 클수록 끝에 점수가 큽니다.", same(
		space{Fx: "vp*3", Token: 1}, space{Fx: "vp*3 acard"}, space{Fx: "vp*2 acard"}, space{Repeat: true, Token: 2})},
	{"amoeba", "아메바", "흔적을 놓으면 그 색 구역에 떠 있는 세포소기관의 보상을 모두 받고, 받은 것들은 한 칸씩 흘러갑니다.", [3][]space{
		{{Fx: "vp acard org:red"}, {Fx: "acard org:red"}, {Fx: "vp org:red"}, {Fx: "org:red"}},
		{{Fx: "vp acard org:yellow"}, {Fx: "acard org:yellow"}, {Fx: "vp org:yellow"}, {Fx: "org:yellow"}},
		{{Fx: "vp acard org:blue"}, {Fx: "acard org:blue"}, {Fx: "vp org:blue"}, {Fx: "org:blue"}},
	}},
	{"arkhos", "아르코스", "과잉 칸에 흔적을 놓으며 2크레딧을 내면 같은 색 보안을 뚫습니다. 뚫은 만큼 보드 위쪽 칸이 열립니다.", same(
		space{Fx: "vp*2 minor"}, space{Fx: "vp*3 minor", Level: 1}, space{Fx: "vp*5 minor", Level: 2}, space{Fx: "vp*8 minor", Level: 3})},
}

// specimens of the Mascamites.
var specimens = []string{"cr*2", "en*2", "card*2", "pub*3", "data*2", "vp*3 pick", "vp*7"}

// anomalyFaces: each colour's token has two faces.
var anomalyFaces = [3][2]string{{"cr", "vp*4"}, {"pick", "pub*2"}, {"data", "en"}}

// messages the Centaurians send first, one each.
var messages = []string{"trace:any", "en acard", "pub*3", "vp*8"}

type exertian struct {
	Name   string
	Danger int
	Cond   string
	Points int
}

var exertians []exertian

// glyphSlots of the decoder: the reward for a token of the colour put there.
var glyphSlots = []string{"cr", "en", "tok", "data", "pick", "vp*3", "pub"}

// glyphScore is what a set of 0 to 7 different tokens is worth at the end.
var glyphScore = []int{0, 1, 3, 5, 8, 11, 15, 20}

const glyphCopies = 5

// Organelles drift through nine places: the outer ring 0-5 and the inner 6-8.
var organelleFx = []string{"vp*4", "data", "pick", "vp*2", "pub"}
var organelleStart = []int{8, 4, 5, 2, 3}
var organelleSection = [9]int{2, 2, 0, 0, 1, 1, 1, 0, 2}

// arkhosDeck: a minor and a major reward on each exploration card.
var arkhosDeck = [][2]string{
	{"data", "data*3 vp*4"},
	{"pub", "pub*3 vp*4"},
	{"card", "pick*2 vp*3"},
	{"en", "en*2 vp*4"},
	{"cr", "cr*2 vp*3"},
	{"move*2", "launch move*2 vp*3"},
	{"tok", "tok*2 sig:any vp*2"},
	{"vp*2", "vp*9"},
	{"sig:any", "sig:any*2 vp*5"},
}

const (
	arkhosCards  = 5
	arkhosBreach = 2 // credits
)
