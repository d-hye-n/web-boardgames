# Web Boardgames (웹 보드게임 라운지)

친구들과 실시간으로 즐기는 초경량 온라인 보드게임 허브입니다.
Go 단일 바이너리(WebSocket + 임베드 웹 UI)로 만들어져 OCI E2.Micro 같은 저사양 서버에서도 가볍게 구동됩니다.

## 현재 지원 게임
- **Yacht Dice (요트 다이스)** — 1~8인 실시간 대전, Clubhouse 51 / Classic 룰 선택
- **Blind Dice (블라인드 다이스)** — 1대1 심리전 주사위 게임. 굴린 주사위 일부를 고정하고, 나머지 눈은 두 사람이 몰래 정해 동시에 공개

공통: AI 봇 연습, 관전, 재경기, 채팅/리액션, 턴 제한 시간(30/60/90초), 게임 설명 / 인터랙티브 튜토리얼 / 실시간 전략 팁 내장

## 로컬 실행

```powershell
# 테스트
go test -v ./...

# 실행 (기본 포트 8080)
go run ./cmd/server

# 포트 변경
go run ./cmd/server -addr :9090
```

브라우저에서 `http://localhost:8080` 접속.
- 혼자 테스트: 방 만들기 → `🤖 AI 봇 추가` → 게임 시작
- 2인 테스트: 브라우저 탭 2개를 열어 방 코드로 입장 (탭별로 `sessionStorage` 세션이 분리됨)

## Linux (E2.Micro / x86_64) 크로스 빌드

```powershell
$env:GOOS="linux"; $env:GOARCH="amd64"; $env:CGO_ENABLED="0"
go build -trimpath -ldflags="-s -w" -o dist/webboardgames-linux-amd64 ./cmd/server
Remove-Item Env:GOOS, Env:GOARCH, Env:CGO_ENABLED
```

## 새 보드게임 추가 방법
1. `internal/game/<game>/` 패키지에 `game.Game` 인터페이스 구현
2. `init()`에서 `game.Register(game.Definition{...})` 호출
3. `cmd/server/main.go`에 blank import 추가 (`_ "webboardgames/internal/game/<game>"`)
4. 프론트엔드에 해당 게임 렌더러 추가
