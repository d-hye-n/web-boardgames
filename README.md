# Web Boardgames (웹 보드게임 라운지)

친구들과 실시간으로 즐기는 초경량 온라인 보드게임 허브입니다.
Go 단일 바이너리(WebSocket + 임베드 웹 UI)로 만들어져 OCI E2.Micro 같은 저사양 서버에서도 가볍게 돌아갑니다.

- 접속: https://webgames.kro.kr (서버 IP로는 `http://<서버 IP>/boardgame/`)
- 회원가입 없음: 닉네임만 정하고 방을 만들거나 방 코드·초대 링크로 들어갑니다.

## 게임

| 게임 | 인원 | 봇 | 한 줄 소개 |
|---|---|---|---|
| **요트 다이스** (Yacht Dice) | 1~8 | ✅ | 주사위 5개를 최대 3번 굴려 12칸 족보를 채우는 게임. 아소비 51 룰(두 번째 요트부터 +50 보너스) / 클래식 룰 |
| **요트 듀얼** (Yacht Duel) | 2 | ✅ | 굴린 주사위 일부를 고정하고 나머지 눈은 두 사람이 몰래 정해 동시에 공개하는 1대1 심리전 |
| **보석 길드** (Gem Guild) | 2~4 | ✅ | 보석 토큰으로 카드를 사서 할인을 쌓고 귀족을 모셔 15점을 노리는 엔진 빌딩 |
| **개척의 섬** (Island Pioneers) | 3~4 | ✅ | 무작위 섬 지도에서 자원을 모아 길·마을·도시를 짓는 개척·교역 게임. 은행·항구·플레이어 거래(제안/수락/역제안), 도적, 개척 카드 |
| **늑대인간 마을** (Werewolf Village) | 5~16 | — | 밤에는 늑대와 능력자가, 낮에는 토론과 투표로 정체를 추리하는 마피아 게임. 직업 29종 + 산타 카드를 켜고 끌 수 있음 |
| **하룻밤 늑대인간** (One Night Werewolf) | 3~12 | — | 밤 한 번 카드가 몰래 뒤바뀌고 아침 투표 한 번으로 끝나는 늑대인간. 기본판·데이브레이크·뱀파이어·보너스 팩 직업 44종을 카드 단위로 선택 |
| **미끄럼 로봇** (Sliding Robots) | 1~8 | — | 벽까지 미끄러지는 로봇으로 목표 칸에 가장 적은 수로 가는 퍼즐 레이스. 랜덤 판, 대각선 벽, 이지/클래식 모드, 목표 공개 전·마감 직전 카운트다운, 솔버로 최단 풀이 표시 |
| **숫자 암호** (Number Code) | 2~4 | ✅ | 정렬된 검정·흰색 숫자 타일(0~11)을 맞혀 하나씩 공개시키는 추리 게임. 아무 데나 놓을 수 있는 조커 2장(방 설정, 기본 켬). 봇은 쉬움/어려움(확률 추론) 틀리면 뽑은 타일이 공개되고, 마지막까지 숨은 타일이 남은 사람이 승리 |
| **흑백 숫자 대결** (Black & White Duel) | 2 | ✅ | 1~9 타일을 한 장씩 내서 큰 수가 이기는 1대1 심리전. 상대 타일은 색(홀수 흑·짝수 백)만 보이고 숫자는 끝까지 비공개, 먼저 5승 |

원작이 있는 게임은 이름을 바꾼 **비영리 팬메이드이며 공식 제품이 아닙니다.**
요트 듀얼은 *피의 게임*의 '시크릿 다이스', 보석 길드는 *Splendor*, 개척의 섬은 *Catan*, 늑대인간 마을은 *타뷸라의 늑대*, 하룻밤 늑대인간은 *한밤의 늑대인간*, 미끄럼 로봇은 *리코셰 로봇*, 숫자 암호는 *다빈치 코드*, 흑백 숫자 대결은 *더 지니어스*의 '구룡투'에서 영감을 받았습니다.

### 게임별 메모
- **늑대인간 마을 / 하룻밤 늑대인간**
  - 로비에서 직업을 인원보다 많이 고를 수 있습니다. 그러면 고른 직업 중에서 무작위로 뽑아 배정합니다.
  - 늑대인간 마을에서 늑대 수는 고정입니다.
  - 추천 조합은 방의 최대 인원을 기준으로 계산합니다.
- **미끄럼 로봇**
  - 판은 매번 새로 만듭니다. 로봇이 무한히 도는 판은 버리고, 2수 이하로 끝나는 목표는 내지 않습니다.
  - 이지 모드: 각자 자기 판에서 움직여 보고 길을 제출합니다.
  - 클래식 모드: 수만 선언하고, 선언이 적은 사람부터 공개 판에서 시연합니다. 시연에 실패하면 그 선언은 무효입니다.
  - 최단 풀이는 IDA* 솔버로 구합니다(혼자 하기 채점, 결과 화면의 최단 풀이 재생).

### 공통 기능
- 관전, 재경기, 채팅과 리액션, 게임 설명 모달
- AI 봇 연습: 봇을 지원하는 게임만
- 인터랙티브 튜토리얼과 실시간 전략 팁: 일부 게임만
- 턴제 게임은 방장이 턴 제한 시간을 고를 수 있습니다(없음/30/60/90초).
- 늑대인간·로봇처럼 단계로 진행하는 게임은 게임 자체 타이머로 돌아갑니다.

## 로컬 실행

```powershell
go test ./...                  # 전체 테스트 (로봇 시뮬레이터 때문에 1분 정도)
go run ./cmd/server            # http://localhost:8080
go run ./cmd/server -addr :9090
go run ./cmd/server -web-dir cmd/server/web   # UI 파일을 디스크에서 바로 읽음 (새로고침만 하면 반영)
```

- 혼자 테스트: 방 만들기 → `🤖 AI 봇 추가` → 게임 시작. 봇이 없는 게임은 1인 모드(미끄럼 로봇)로 하거나 탭을 여러 개 엽니다.
- 여러 명 테스트: 브라우저 탭을 여러 개 열어 방 코드로 입장합니다. 접속 토큰은 탭마다 `sessionStorage`에 따로 저장되고, 닉네임만 `localStorage`에 남습니다.

## 구조

```
cmd/server/            진입점 (HTTP, WebSocket, /api/rooms, /healthz), 게임 패키지 blank import
cmd/server/web/        바닐라 JS/CSS 프런트엔드 (바이너리에 임베드)
  app.js               로비·방·채팅·타이머 공통 로직
  registry.js          GameRegistry: 게임별 렌더러 등록
  <game>.js / .css     게임별 화면
internal/game/         엔진 인터페이스(engine.go)와 게임별 패키지
internal/room/         방 관리, 턴/단계 타이머, 봇 스케줄링, 채팅 정책 적용
deploy/                deploy.sh, Caddyfile, systemd 유닛
```

## 새 보드게임 추가

1. `internal/game/<game>/`에 `game.Game`을 구현합니다.
   - 필요하면 선택 인터페이스도 구현합니다.
   - `MultiActor`: 여러 명이 동시에 행동해야 할 때.
   - `PhaseTimer`: 단계별 타이머가 필요할 때. 이걸 구현하면 방의 봇 스케줄링은 쓰지 않습니다.
   - `TimeoutHandler`: 턴 시간이 끝났을 때 대신 둘 수를 정할 때.
   - `ChatPolicy`: 채팅 채널을 나눌 때.
2. `init()`에서 `game.Register(game.Definition{...})`를 호출합니다.
   - `Order`는 로비에 표시되는 순서입니다.
   - 로비 옵션이 있으면 `DefaultOptions`와 `NormalizeOptions`도 채웁니다.
3. `cmd/server/main.go`에 `_ "webboardgames/internal/game/<game>"`를 추가하고, `cmd/server/catalog_test.go`의 게임 목록도 갱신합니다.
4. 프런트엔드를 붙입니다.
   - `cmd/server/web/<game>.js`에서 `GameRegistry.register({ id, view, prefix, render, renderLobby, ... })`를 호출합니다.
   - `index.html`에 화면 섹션, 로비 옵션 자리, 규칙 모달, 스크립트·스타일 링크를 넣습니다.
   - 공통 채팅·타이머가 `${prefix}-chat-log`, `${prefix}-timer-badge` 같은 id 규칙을 쓰므로 이름을 맞춥니다. 렌더 함수에서는 `WBG.updateTimerBadge()`를 호출합니다.
5. 스냅샷에는 보는 사람에게 허용된 정보만 담습니다(`Snapshot(viewerID, ...)`). 이를 지키는지 확인하는 비공개 정보 누출 테스트와 랜덤 시뮬레이션 테스트를 함께 둡니다.

## Linux (x86_64) 크로스 빌드

```powershell
$env:GOOS="linux"; $env:GOARCH="amd64"; $env:CGO_ENABLED="0"
go build -trimpath -ldflags="-s -w" -o dist/webboardgames-linux-amd64 ./cmd/server
Remove-Item Env:GOOS, Env:GOARCH, Env:CGO_ENABLED
```

## 서버 배포 (라이브 패치)

`deploy/deploy.sh`가 SSH로 Linux(x86_64) 서버에 배포합니다. 서버 주소는 커밋하지 않는 `deploy/.env`에 둡니다.

```bash
# deploy/.env
DEPLOY_HOST=ubuntu@<서버 IP>
DEPLOY_KEY=~/.ssh/<키 파일>
```

```bash
bash deploy/deploy.sh setup   # 최초 1회: Caddy(HTTPS), 폴더, systemd 서비스, 80/443 방화벽
bash deploy/deploy.sh full    # Go 코드 변경: 빌드·업로드 후 재시작 (진행 중인 방은 초기화)
bash deploy/deploy.sh web     # HTML/JS/CSS만 변경: 재시작 없이 반영 (진행 중인 방 유지)
bash deploy/deploy.sh status  # 서비스 상태와 /healthz
```

- `full` 배포 전에 `/api/rooms`로 진행 중인 방이 있는지 확인하세요.
- 서버는 `-web-dir`로 지정한 폴더에서 UI를 서빙합니다. 그래서 `web` 배포는 파일만 바꾸고, 다음 새로고침부터 적용됩니다. `-web-dir`을 주지 않으면 바이너리에 임베드된 UI를 씁니다.
- `full` 배포 후 `/healthz` 확인에 실패하면 직전 릴리스로 자동 롤백합니다. 릴리스와 UI는 최근 5개씩 보관합니다.
- `/healthz`의 `version`으로 지금 떠 있는 커밋을 확인할 수 있습니다.
- 게임 서버는 `127.0.0.1:8080`에서 돌고, 앞단의 Caddy(`deploy/Caddyfile`)가 80/443을 받아 넘깁니다.
- 도메인의 A 레코드가 서버 IP를 가리키면 Caddy가 인증서를 자동으로 발급하고 갱신합니다. Let's Encrypt 발급이 막히면 ZeroSSL로 넘어갑니다.
- 서버 IP로 접속하면 `/boardgame/` 아래에서 서빙합니다. 프런트엔드는 상대 경로만 쓰므로 하위 경로에서도 그대로 동작합니다.
- OCI라면 인스턴스 서브넷의 Security List에서 TCP 80, 443 인그레스도 열어야 합니다.
