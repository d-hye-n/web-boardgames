# Web Boardgames (웹 보드게임 라운지)

친구들과 실시간으로 즐기는 초경량 온라인 보드게임 허브입니다.
Go 단일 바이너리(WebSocket + 임베드 웹 UI)로 만들어져 OCI E2.Micro 같은 저사양 서버에서도 가볍게 구동됩니다.

## 현재 지원 게임
- **Yacht Dice (요트 다이스)** — 1~8인 실시간 대전, 아소비 51 룰 / 클래식 룰 선택
- **Blind Dice (블라인드 다이스)** — 1대1 심리전 주사위 게임. 굴린 주사위 일부를 고정하고, 나머지 눈은 두 사람이 몰래 정해 동시에 공개 (*피의 게임*의 '시크릿 다이스'에서 영감을 받은 비영리 팬메이드, 공식 제품 아님)
- **Gem Guild (보석 길드)** — 2~4인 보석 상거래 엔진 빌딩. 토큰을 모아 카드를 사고, 보너스로 할인을 쌓고, 귀족을 모셔 15점을 노리는 게임 (*Splendor*에서 영감을 받은 비영리 팬메이드, 공식 제품 아님)
- **Island Pioneers (개척의 섬)** — 3~4인 섬 개척·교역 게임. 매판 무작위 지도에서 자원을 모아 길·마을·도시를 짓고, 은행·항구·플레이어 거래(제안/수락/역제안), 도적, 개척 카드, 최장 교역로·최강 기사단으로 10점을 노리는 게임 (*Catan*에서 영감을 받은 비영리 팬메이드, 공식 제품 아님)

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

- 서버는 `-web-dir`로 지정한 폴더에서 UI를 서빙하므로, `web` 배포는 파일만 바꾸고 다음 새로고침부터 적용됩니다. `-web-dir`을 주지 않으면 바이너리에 임베드된 UI를 씁니다.
- `full` 배포 후 `/healthz` 확인에 실패하면 직전 릴리스로 자동 롤백합니다. 릴리스와 UI는 최근 5개씩 보관합니다.
- `/healthz`의 `version`으로 지금 떠 있는 커밋을 확인할 수 있습니다.
- 게임 서버는 `127.0.0.1:8080`에서 돌고, 앞단의 Caddy(`deploy/Caddyfile`)가 80/443을 받아 넘깁니다. 도메인의 A 레코드가 서버 IP를 가리키면 Caddy가 Let's Encrypt 인증서를 자동으로 발급·갱신합니다.
- 서버 IP로 접속할 때는 `http://<서버 IP>/boardgame/` 아래에서 서빙합니다. 프런트엔드는 상대 경로만 쓰므로 하위 경로에서도 그대로 동작합니다.
- OCI라면 인스턴스 서브넷의 Security List에서 TCP 80, 443 인그레스도 열어야 합니다.

## 새 보드게임 추가 방법
1. `internal/game/<game>/` 패키지에 `game.Game` 인터페이스 구현
2. `init()`에서 `game.Register(game.Definition{...})` 호출
3. `cmd/server/main.go`에 blank import 추가 (`_ "webboardgames/internal/game/<game>"`)
4. 프론트엔드에 해당 게임 렌더러 추가
