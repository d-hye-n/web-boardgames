package seti

// Card tables. A line is
//
//	id | name | corner | sector | cost | income | effect | trigger missions | conditional mission | end of game
//
// The effect columns are written in the small language of fx.go, which both
// runs them and puts them into words, so a card never says one thing and does
// another. Numbers are those of the board game; every name is our own.
//
// Trigger missions are "event > reward" circles separated by ";". A
// conditional mission is "condition => reward"; "@" instead of a condition is
// a message that arrives 15 points later (Centaurians). The last column is
// "points*count" or the name of a special rule.

const baseCards = `
1|거대 행성 횡단선|move|yellow|0|en||visit:jupiter>data;visit:saturn>vp*4||
2|안쪽 행성 순례선|move|blue|0|cr||visit:mercury>card;visit:venus>pub||
3|바깥 행성 순례선|move|yellow|0|card||visit:uranus>en;visit:neptune>cr||
4|금성 경유 목성행|move|red|0|card||visit:venus>pub;visit:jupiter>data||
5|금성 대기 탐사선|move|blue|3|cr|launch pub||at:venus~1 => vp*7 pub|
6|목성 극궤도 탐사선|data|red|3|en|launch data||at:jupiter~1 => vp*7 pub|
7|수성 지도 제작선|pub|yellow|3|card|launch move||at:mercury~1 => vp*7 pub|
8|토성 고리 탐사선|pub|red|3|en|launch pick||at:saturn~1 => vp*6 pub|
9|삼단 중량 로켓|move|yellow|3|cr|launch:nolimit*2 pub|||
10|얼음 거인 쌍둥이 계획|data|black|3|en|tech:probe||at:neptune~1 & at:uranus~1 => vp*5 pick|
11|연구 보조금|pub|yellow|1|en|pick:corner|||
12|얼음 바다 착륙 계획|pub|black|2|cr|land:moon|||3*at:jupiter
13|붉은 행성 로버|pub|blue|1|card|land:rover|||
14|이동식 과학 실험실|move|red|2|cr|pub data*2|||4*at:mars
15|대기권 돌입|move|blue|1|cr|unorbit=vp*3,data,pick|||
16|이중 회전익 드론|move|blue|1|cr|land:again|||
17|소행성 표본 수집선|move|yellow|1|en|osiris|||
18|모래알 귀환선|move|black|1|card|if:probe:asteroid~1=trace:yellow|||
19|중력 새총|pub|yellow|1|cr|sling move*2|||
20|수성 근접 비행|pub|red|1|en|when:visit:mercury=vp*4 move*2|||
21|금성 근접 비행|pub|yellow|1|cr|when:visit:venus=vp*3 move*2|||
22|화성 근접 비행|data|yellow|1|en|when:visit:mars=vp*4 move*2|||
23|목성 근접 비행|pub|blue|1|en|when:visit:jupiter=vp*4 move*2|||
24|토성 근접 비행|data|red|2|card|when:visit:saturn=vp*6 move*3|||
25|태양 돛단배|pub|red|2|cr|sail move*4|||
26|소행성대 돌파|data|blue|1|card|noast move*2|||
27|궤도 광학 망원경|pub|red|1|card|move sig:probe|||
28|외계 행성 사냥꾼|pub|blue|2|cr|move sig:probe*2|||
29|적외선 우주 망원경|pub|yellow|2|en|move sig:around|||
30|합동 관측 계획|move|yellow|2|card|probesigs*3|||
31|초대형 발사체|data|yellow|2|card|launch move||lands~3 => cr|
32|수성 탐사 계획|pub|yellow|2|cr|sig:planet:mercury*2||at:mercury~1 => vp*4|
33|금성 탐사 계획|move|red|2|en|sig:planet:venus*2||at:venus~1 => vp*4|
34|화성 탐사 계획|move|blue|2|card|sig:planet:mars*2||at:mars~1 => vp*4|
35|목성 탐사 계획|pub|blue|2|cr|sig:planet:jupiter*2||at:jupiter~1 => vp*4|
36|토성 탐사 계획|pub|blue|2|card|sig:planet:saturn*2||at:saturn~1 => vp*4|
37|가장 가까운 별 관측|move|yellow|2|cr|sig:star:proxima*2||won:red~2 => vp*4 pub|
38|바너드별 관측|pub|blue|2|en|sig:star:barnard*2|||3*won:red
39|처녀자리 61번 별 관측|move|blue|2|card|sig:star:virginis*2||won:yellow~2 => vp*4 pub|
40|케플러 22 관측|pub|red|2|cr|sig:star:kepler*2|||3*won:yellow
41|시리우스 관측|move|red|2|en|sig:star:sirius*2||won:blue~2 => vp*4 pub|
42|프로키온 관측|pub|yellow|2|card|sig:star:procyon*2|||3*won:blue
43|화가자리 베타 관측|move|blue|1|en|sig:star:pictoris||won:black~1 => vp*2 pub|
44|직녀성 관측|pub|red|1|cr|sig:star:vega|||3*won:black
45|소형 접시 군집|pub|red|2|card|sig:row*2 when:sector=en|||
46|고원 전파 배열|move|yellow|2|cr|sig:row*2 when:sector=card|||
47|사막 전파 배열|pub|yellow|2|en|sig:row*2 when:sector=data|||
48|초소형 돛 함대|pub|blue|1|cr|move sig:red|||
49|이웃 별 감시단|pub|red|1|cr|move sig:yellow|||
50|천 개의 접시|pub|blue|3|cr|sig:row*3 siguniq*2|||
51|회전 접시 망원경|move|red|3|en|data scan||pub~8 => vp*3 pick|
52|남반구 접시 망원경|move|yellow|2|card|scan sigpay:red*2|||
53|전파 폭발 추적기|move|blue|2|en|scan sigpay:yellow*2|||
54|감마선 망원경 사형제|move|red|2|cr|scan sigpay:blue*2|||
55|골짜기 대접시|pub|yellow|3|card|scan sig:any|||
56|백만 별 엿듣기|pub|yellow|1|cr|move sig:blue|||
57|숲속 접시 건설|pub|blue|3|en|pick tech:scan|||
58|천왕성 궤도선 계획|pub|red|2|cr|launch||at:uranus~1 => vp*3 card|
59|이온 추진기|pub|red|3|card|en tech:probe|||
60|해왕성 위성 탐사선|pub|blue|2|card|launch||at:neptune~1 => vp*4 data|
61|양자 컴퓨터|pub|black|3|card|tech:comp||score~50 => income|
62|해안 접시 건설|data|red|3|cr|tech:scan|||2*trace:red
63|암석 형광 분석기|move|blue|3|cr|tech:probe|||2*trace:yellow
64|유기물 분광기|move|blue|3|cr|tech:comp||traceeach:blue~1 => data*2|
65|산골 초대형 접시 건설|move|black|4|cr|sig:row*2 tech:scan|||
66|미터파 배열 건설|pub|yellow|3|card|tech:scan||traceeach:red~1 => vp*2 en|
67|흑해 접시 건설|move|blue|3|card|pub tech:scan sig:hand|||
68|지하 중성미자 실험|pub|red|3|cr|tech:comp|||2*trace:blue
69|거대 입자 가속기|move|black|3|en|data tech:comp|||
70|만능 입자 검출기|pub|red|3|cr|tech:comp||trace:blue~3 => vp*3 data|
71|집중 연구|pub|red|3|cr|tech:any techpay*2|||
72|과학 협력 협정|data|blue|3|en|tech:any:coop|||
73|우주 쓰레기 청소|pub|yellow|1|cr|rowcorners|||
74|발사 전 점검|pub|yellow|2|card|launch per:handcorner:move=move|||
75|극한 생물 연구|data|black|2|cr|trace:any:count|||
76|연구 단지|move|blue|1|card||tech:probe>en;tech:scan>pub;tech:comp>pick||
77|우주생물학 연구소|pub|yellow|1|card|pub|trace:red>data;trace:yellow>data;trace:blue>data||
78|외계 지성 연구소|data|red|2|en|pub|scan>data*2;scan>pick;scan>vp*4||
79|국제 우주 기지|data|red|2|cr|pub|launch>cr;launch>pick;launch>vp*5||
80|해안 발사장|pub|black|1|card||launch>move;launch>move;launch>move||
81|국제 공동 연구|move|yellow|2|card|tech:others|||
82|유인 비행 관제소|data|yellow|1|en||orbit>pub*2;land>pub*2||
83|와! 신호|move|blue|2|en|pub sig:planet:earth*2|||
84|표본 귀환|pub|blue|1|en|unland=trace:yellow|||
85|재사용 거대 우주선|pub|red|4|cr|launch tech:probe|||
86|거울 일곱 장 망원경|pub|red|1|en|sig:row|||1*sigstars
87|항성 간 핵추진선|move|yellow|3|card|tech:probe||far~5 => vp*3 en|
88|엑스선 우주 망원경|move|blue|2|en|sig:probe*2||sigstars~4 => pub*2|
89|엉뚱한 상상 공모전|pub|blue|2|cr|card*3||hand!0 => pick|
90|연료 탱크 공장|data|blue|1|card|per:handinc:en=en|||
91|핵융합로|pub|red|3|en|per:income:en=en self|||
92|오늘의 우주 사진|data|blue|3|card|pub*2 per:income:card=pub self|||
93|정부 지원금|pub|yellow|3|cr|per:income:cr=vp*3 self|||
94|과학 대중화|data|red|2|cr|pub|tech:probe>pub*2;tech:scan>pub*2;tech:comp>pub*2||
95|지구 근접 천체 조사|data|yellow|2|en|pub*2||probe:nearast~1 => vp*5 pick|
96|물곰 연구|move|yellow|2|en|pub data card||trace:yellow~3 => trace:yellow|
97|달 착륙 계획|data|blue|3|en|tech:probe||traceeach:yellow~1 => vp*2 card|
98|코로나 분광기|data|red|1|en|trace:red:same|||
99|전자 현미경|data|yellow|1|card|trace:yellow:same|||
100|초고속 슈퍼컴퓨터|data|blue|1|cr|trace:blue:same|||
101|망원경 시간 배정|pub|yellow|2|en||scan>sig:yellow;scan>sig:red;scan>sig:blue||
102|언어 분석|data|blue|2|cr|pub*3||traceset~1 => trace:any:set|
103|열네 접시 간섭계|data|yellow|3|en|tech:scan||wonsame~2 => vp*9|
104|혜성 추적선|pub|blue|2|en|launch||probe:comet~1 => vp*3 data|
105|전파 고요 지대|move|black|2|cr|scan||trace:red~3 => trace:red|
106|전략 기획|move|yellow|1|cr||pay:1>vp*2;pay:2>pick;pay:3>pub*2||
107|최초의 블랙홀 사진|move|red|2|en|data*2|trace:blue>pub*2;trace:blue>vp*4||
108|집집마다 신호 분석|data|black|1|cr|if:pub~8=trace:red|||
109|저전력 연산 장치|data|yellow|3|card|en tech:comp|||
110|기자 회견|data|red|1|cr|pub*3|||
111|광시야 우주 망원경|pub|red|3|en|tech:scan||orbits~2 => data*2|
112|행성 지질 지도|pub|yellow|3|en|tech:probe||bothplanet~1 => vp*3 data|
113|거장들의 회의|data|blue|2|card|pub*2|||gold
114|시민 행성 사냥단|pub|red|1|en|pick sig:hand*3|||
115|수소선 전파 망원경|pub|red|1|card|sig:any||tech:scan~3 => data|
116|관제 센터|pub|black|1|card||sig:yellow>move;sig:red>move;sig:blue>move||
117|달 궤도 정거장|pub|red|3|card|launch|ol>launch;ol>en||
118|별 흔들림 관측선|data|yellow|1|cr|sig:probe!*3|||
119|암석 엑스선 분석기|data|blue|3|en|tech:comp per:pub=vp|||
120|라그랑주점 관측소|move|black|1|cr|sig:probe ret:sig1|||
121|차세대 원형 가속기|move|yellow|4|en|data*3 tech:comp|||
122|아마추어 천문가들|pub|black|2|en|sig:deck*3|||
123|소행성 근접 비행|pub|red|0|card|when:visit:asteroid=data move|||
124|혜성과의 만남|pub|yellow|1|en|when:visit:comet=vp*4 move*2|||
125|궤도 수정|data|blue|1|card|when:samering=vp*3,pub move|||
126|암흑 우주 망원경 건설|pub|blue|3|card|tech:probe+scan|||2*tech:comp
127|소행성 착륙 실험선|data|yellow|1|cr|pub*2|||13?probe:asteroid
128|자동 항법 장치|pub|blue|1|card||visit:planet>en;visit:planet>data;visit:planet>move||
129|소행성 연구|move|red|0|en||visit:asteroid>data;visit:asteroid>data;visit:asteroid>data||
130|저가 발사 서비스|pub|yellow|1|en|launch|||
131|망원경 현대화|data|red|1|cr|pick|tech:scan>pub;scan>data||
132|우주 왕복선|move|black|3|card|launch pub*2||placed~5 => vp*3 cr|
133|최적 발사 시간대|data|red|2|card|launch per:window=move|||
134|원적외선 망원경|move|red|1|card|sig:probe||sigstars~4 => pub*2|
135|시칠리아 접시 망원경|move|blue|2|en|pub scan|||
136|호숫가 청음소|data|red|1|en|sig:yellow! sig:red! sig:blue! sig:black!|||
137|신호 보관소|pub|black|1|en|data*2|||
138|명문 대학 천문학과|pub|blue|1|card||corner:pub>pub;corner:data>data;corner:move>move||
P2|화성으로 가는 관문|data|blue|1|cr||mars>pub*2;mars>vp*5||
`

// agencyCards are the 42 main cards of the space agencies expansion.
const agencyCards = `
SA1|재사용 착륙선|pub|red|1|cr|land:reuse|||
SA2|중계 위성|data|red|1|card|either=per:handcorner:pub=pub/per:handcorner:data=data/per:handcorner:move=move|||
SA3|심우주 통신망|pub|black|2|en|tok*3|||
SA4|우주로 보내는 편지|pub|black|1|cr|tok move|||
SA5|궤도 정비 임무|pub|blue|1|cr|data move ret:nearearth|||
SA6|착륙 생중계|pub|blue|2|card|move land sig:landed|||
SA7|쌍둥이 탐사선|pub|red|3|en|tech:probe||probeplanets~2 => cr*2|
SA8|양자 저장 장치|pub|yellow|3|en|tech:comp|||3*data
SA9|달 분화구 전파 망원경|data|blue|3|card|tech:scan||won:any~3 => pub*3|
SA10|첫 우주인|move|red|4|en|pub*10|||1*pub
SA11|금속 소행성 탐사선|data|red|3|card|launch pub||probe:asteroid~1 => vp*3 en*2|
SA12|두 행성 연속 비행|data|yellow|1|cr|when:planets2=vp*3 move*2|||
SA13|서브밀리미터 망원경|move|yellow|2|card|scan tok|||
SA14|재사용 로켓|data|blue|2|en|launch pub ret:company|||
SA15|반복 설계|data|blue|3|cr|tech:any:again|||
SA16|우주인 훈련 체험|move|blue|2|cr|pub*4||pub!0 => vp*2 pub|
SA17|유료 언론 보도|data|yellow|0|cr|payad|||
SA18|위탁 연구|data|red|2|cr|zeropub tech:shared|||
SA19|새로운 임무|pub|yellow|2|en|unorbit=relaunch|||
SA20|모범 사업|move|red|1|card|pub triple|||
SA21|궤도 연료 보급|data|blue|0|card||visit:orbited>en;visit:orbited>en||
SA22|전천 탐색 위성|pub|yellow|0|cr|sig:strong!*2|||
SA23|수중 무중력 훈련|move|yellow|1|en|pub|launch>card;ol>vp*3||
SA24|우주 승강기|pub|yellow|2|card||tech:probe>launch;tech:probe>launch||
SA25|중력파 관측소|pub|red|1|en||tech:scan>tok;tech:scan>tok||
SA26|새 인공지능 모형|pub|blue|0|cr||tech:comp>data;tech:comp>data||
SA27|고효율 태양 전지|pub|red|0|card|if:en!0=per:probes=en|||
SA28|구조 조정|data|red|1|cr|dumpincome||broke~1 => pub*2 pick|
SA29|중단된 임무|move|blue|1|en|recall=data*2|||
SA30|금성 기후 궤도선|move|blue|2|en|orbit pub per:tech:comp=data|||
SA31|화성 헬리콥터|pub|yellow|1|cr|land|||6*twoland
SA32|아이디어 경진 대회|data|red|1|cr|dump pub card*2|||
SA33|발사 연기|move|blue|1|en|pub|pass>launch||
SA34|민간 투자 유치|data|red|2|en|income per:tech:best=card|||
SA35|외계 행성 자료실|pub|yellow|1|card|tok||datatotal~12 => en|
SA36|큰 귀 망원경|move|black|2|card|sig:yellow sig:red sig:blue|||
SA37|소형 관측 위성|pub|yellow|0|card|sigwhere|||
SA38|우주 랑데부|data|yellow|1|en|pub move if:company~1=vp*3|||
SA39|행성 대순회|pub|red|2|cr|move*2|||2*planets
SA40|홀 효과 추진기|data|blue|2|cr|move*5|||
SA41|외계 행성 총조사|move|blue|2|en|tok pub pick||sigcolors~4 => vp*4|
SA42|저주파 안테나 밭|pub|yellow|2|card|scan||sigall~8 => vp*8|
`

// speciesCards: ten for each species that has a deck.
const speciesCards = `
masca|ET1|폭풍 속의 그림자|pub*2|blue|1|card|move land sample|deliver:earth>spec data*2||
masca|ET2|얼음 달의 산란지|pub*2|black|2|en|land:moon sample|deliver:earth>spec vp*3 data*3||
masca|ET3|산란지 강하|vp data|yellow|1|en|ol sample|deliver:earth>spec vp*3 cr||
masca|ET4|화성 부화장|vp data|red|1|cr|land sample|deliver:mars>spec vp*2 pick||
masca|ET5|거수의 노래|vp move|blue|1|card|look:probe|||1*thistrace:any
masca|ET6|여왕의 알|vp move|red|2|cr|land:moon sample|deliver:earth>spec vp*6 pub*2||
masca|ET7|쌍둥이 배아|pub*2|red|1|en|land sample|deliver:earth>spec spec||
masca|ET8|내압 탐사정|vp move|blue|3|en|pub tech:probe||thistrace:yellow~2 => look|
masca|ET9|폭풍 관측망|vp move|yellow|3|cr|pub tech:scan||thistrace:red~2 => look|
masca|ET10|부화 모의 계산|vp data|yellow|3|card|pub tech:comp||thistrace:blue~2 => look|
anomaly|ET11|첫 번째 균열|pub*2|blue|1|card|launch if:earthanom~1=move|||
anomaly|ET12|균열을 향한 질주|pub*2|red|1|cr|nopub move*5|||
anomaly|ET13|눈을 본 사람들|vp data|yellow|1|cr|pub|tech:any>en;tech:any>pick;tech:any>vp*3||
anomaly|ET14|공허에 귀 기울이기|vp move|red|2|card|scan sig:anomaly|||
anomaly|ET15|균열과 함께 사는 법|vp move|blue|1|en|card*3 daily|||
anomaly|ET16|전 세계 긴급 속보|vp data|red|1|cr|rowall|||
anomaly|ET17|응시|vp move|yellow|1|card|nextanomaly||thisset~1 => vp*3 pub*2|
anomaly|ET18|저편에서 온 장치|vp data|blue|2|cr|tech:any|||
anomaly|ET19|무너진 물리 법칙|pub*2|black|1|en|trace:any|||
anomaly|ET20|불확정 구역|pub*2|yellow|1|en|sig:any per:siganom=vp|||
oumu|ET21|어둠 속의 불빛|pub*2|blue|2|card|scan oumpay*2||exotrace~1 => data|
oumu|ET22|바뀐 항로|vp move|red|2|en|scan oumhit=exo||oumland~1 => vp*4|
oumu|ET23|첫 유물 발굴|pub*2|yellow|1|en|sig:planet:oumuamua||exo~3 => useexo*2 vp*11|
oumu|ET24|방주 전체 지도|vp move|yellow|3|cr|sig:yellow sig:red sig:blue mayexo=sig:any|||1*thistrace:any
oumu|ET25|고대 엔진 이식|vp data|blue|1|cr|exomove land|||
oumu|ET26|멀어지는 방주|pub*2|red|1|en|launch exo|||
oumu|ET27|도킹 성공|vp data|yellow|2|cr|when:visit:oumuamua=exo move*4||oumsig~1 => exo|
oumu|ET28|유물 속 회로|vp move|blue|2|card|tech:comp mayexo=data|||
oumu|ET29|유물 감정실|vp move|red|1|en|exo|trace:any>data;trace:any>pub;trace:any>vp*3||
oumu|ET30|방주 내부 진입|vp data|black|1|card|land:oumuamua||thisset~1 => exo|
centa|ET31|빛으로 쓴 설계도|vp data|blue|1|pub|launch||@ => self|
centa|ET32|빛의 연산|vp move|red|1|data|data*2||@ => self|
centa|ET33|압축된 지식|pub*2|yellow|1|pub|pub cr||@ => self|
centa|ET34|아득한 목소리|vp move|red|1|en|card||@ => trace:red|
centa|ET35|생명의 조합식|pub*2|yellow|1|card|data||@ => trace:yellow|
centa|ET36|빛나는 회로|vp data|blue|1|cr|pub*2||@ => trace:blue|
centa|ET37|별들의 화음|vp data|black|2|en|pick||@ => cr trace:any|
centa|ET38|하나의 의식|pub*2|blue|2|data|tech:comp||@ => self|
centa|ET39|빛을 모으는 고리|vp move|red|2|pub|tech:scan||@ => self|
centa|ET40|끝없는 메아리|pub*2|yellow|2|data|sig:any*2||@ => self|
glyph|EG1|첫 번째 문양|gl:orange|black|1|card|either=gl:yellow,gl:green/gl:blue,gl:purple|||3*glyphmost
glyph|EG2|갈라지는 문장|gl:orange|blue|1|en|either=gl:purple*2,gl:red/gl:blue*2,gl:green|||
glyph|EG3|착륙지의 비문|gl:green|yellow|0|cr||ol>gl:yellow;ol>gl:gray;ol>gl:blue||
glyph|EG4|연구실의 석판|gl:gray|red|0|card||tech:probe>gl:yellow;tech:scan>gl:orange;tech:comp>gl:red||
glyph|EG5|별자리 비문|gl:gray|yellow|1|en|tok|scan>gl:yellow;scan>gl:purple||
glyph|EG6|하늘로 띄운 석판|gl:purple|red|1|cr|pub data|launch>gl:orange;launch>gl:green||
glyph|EG7|흔적을 잇는 문장|gl:blue|red|1|card|pick|trace:any>gl:red;trace:any>gl:gray;trace:any>gl:purple||
glyph|EG8|두 겹의 문장|gl:yellow|blue|1|en|either=gl:green*2,gl:red/gl:gray*2,gl:orange|||
glyph|EG9|별의 사전|gl:green|yellow|1|cr|either=gl:yellow,gl:purple/gl:blue,gl:orange|||1*glyphset
glyph|EG10|궤도 위의 비문|gl:red|blue|2|card|launch gl:green||thisset~1 => gl:red gl:blue|
amoeba|EA11|분홍빛 핵 추적|vp data|red|1|en|pick org:red|||2*thistrace:red
amoeba|EA12|노란빛 핵 추적|vp data|yellow|1|card|pick org:yellow|||2*thistrace:yellow
amoeba|EA13|푸른빛 핵 추적|vp data|blue|1|cr|pick org:blue|||2*thistrace:blue
amoeba|EA14|성운 생명 이론|vp move|red|1|card|pub*3||thisboardset~1 => per:amempty=vp|
amoeba|EA15|성운 속으로|pub*2|yellow|2|en|launch org:yellow|trace:blue>data;trace:blue>data||
amoeba|EA16|빛의 맥박 기록|pub*2|blue|2|card|data*3 org:blue|trace:red>data;trace:yellow>data||
amoeba|EA17|접촉 수칙|vp move|red|1|cr|pub|tech:probe>org:yellow;tech:scan>org:red;tech:comp>org:blue||
amoeba|EA18|성운 관찰 보고서|vp data|blue|1|cr|card*2|trace:this>pub;trace:this>pub||
amoeba|EA19|되돌아가는 빛|pub*2|black|0|en|amremove|||
amoeba|EA20|성운의 기원|vp move|yellow|1|en|tok pub org:red|||
`

// exertianCards: name, danger, condition and points at the end.
const exertianCards = `
세 함대의 밀약|6|tech:probe~3|14
천 개의 눈|7|tech:scan~3|15
잠들지 않는 두뇌|3|tech:comp~3|9
붉은 별의 정복|4|won:red~2|12
푸른 별의 정복|4|won:blue~2|12
노란 별의 정복|4|won:yellow~2|12
검은 별의 정복|5|won:black~2|14
하늘의 족쇄|3|orbits~3|11
네 개의 깃발|7|landall~4|16
한 세계의 점령|2|samebody~3|10
끝없는 공물|8|income:all~8|18
군주의 총애|0|thistrace:any~6|7
두 주인을 섬기다|9|othertrace~6|20
한 길의 맹세|1|tracesame~5|8
다섯 번의 임무|4|missions~5|12
`
