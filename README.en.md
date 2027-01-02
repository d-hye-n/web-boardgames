# Web Boardgames

[한국어](README.md) | **English** | [日本語](README.ja.md)

A lightweight online board game hub for playing with friends in real time.
It is a single Go binary (WebSocket + embedded web UI) and runs comfortably on small servers such as an OCI E2.Micro.

- Play: https://webgames.kro.kr (or `http://<server IP>/boardgame/` by server IP)
- No sign-up: pick a nickname, then create a room or join one with a room code or invite link.
- The site itself is currently in Korean only.

## Games

| Game | Players | Bots | In short |
|---|---|---|---|
| **Yacht Dice** (요트 다이스) | 1-8 | ✅ | Roll five dice up to three times to fill 12 scoring categories. Clubhouse Games 51 rules (+50 bonus from the second Yacht on) or classic rules. Mayhem mode adds augment cards you pick as you go |
| **Secret Dice** (시크릿 다이스) | 2 | ✅ | A one-on-one mind game: lock some of the rolled dice, then both players secretly choose the remaining faces and reveal them at once |
| **Gem Guild** (보석 길드) | 2-4 | ✅ | Engine building: buy cards with gem tokens, stack up discounts, attract nobles and race to 15 points |
| **Island Pioneers** (개척의 섬) | 3-4 | ✅ | Settle and trade on a random island map, gathering resources to build roads, villages and cities. Bank, ports, player trades (offer / accept / counter-offer), a robber and development cards |
| **Werewolf Village** (늑대인간 마을) | 5-16 | — | A social deduction game: wolves and special roles act at night, everyone debates and votes by day. 29 roles plus Santa cards, each of which can be switched on or off |
| **One Night Werewolf** (하룻밤 늑대인간) | 3-12 | — | Cards are secretly swapped during a single night, and a single vote in the morning ends the game. Pick from 44 roles, card by card, from the base game, Daybreak, Vampire and bonus packs |
| **Sliding Robots** (미끄럼 로봇) | 1-8 | — | A puzzle race to bring a robot, which slides until it hits a wall, to the target in the fewest moves. Random boards, reflectors, easy and classic modes, countdowns before a target is revealed and before time runs out, and a solver that shows the shortest solution |
| **Number Code** (숫자 암호) | 2-4 | ✅ | A deduction game of guessing sorted black and white number tiles (0-11) to reveal them one by one. A wrong guess reveals the tile you drew; the last player with hidden tiles wins. Two jokers can go anywhere (room setting, on by default) |
| **Black & White Duel** (흑백 숫자 대결) | 2 | ✅ | A one-on-one mind game: play tiles 1-9 one at a time, and the higher number wins. You only see the color of your opponent's tile (odd is black, even is white), never the number. First to five wins |
| **The Vegas** (더 베가스) | 2-8 | ✅ | Place dice on the casino matching their number; the bills go out in order of who placed the most. Ties knock each other out. Eight expansion rules plus neutral dice and the beggar rule (room settings, off by default) |
| **Kamchatka** (캄차카) | 1-6 | ✅ | A puzzle of joining terrain tiles and drawing in animals in snowy Kamchatka. Can be played solo. 35 scoring cards, landmarks and expansion tiles, a quick game, 35 scenarios and a hands-on tutorial |
| **SETI Project** (세티 프로젝트) | 1-4 | ✅ | A strategy game of finding traces of alien life with probes, telescopes and computers. 181 cards, eight alien species, space agencies (room setting), a rival institute for solo play and a hands-on tutorial |
| **London Merchants** (런던 상회) | 2-4 | ✅ | A business game of rival merchant houses in industrial London: build works, coal yards and breweries, and sell your goods at the exchanges. When the canal era ends the map is cleared and the rail era begins. Includes a short game with only the canal era, undo until you end your turn, and a hands-on tutorial |
| **Secret Hitler** (시크릿 히틀러) | 5-10 | — | A social deduction game set in 1932 Germany: find the hidden Fascists and Hitler. Faithful to the official rules (17 policy tiles, term limits, veto power, presidential powers), with post-game truth review and a hands-on tutorial. Distributed under CC BY-NC-SA 4.0 |
| **Blackjack** (블랙잭) | 1-7 | ✅ | A chip race: everyone starts with the same chips and whoever has the most after a set number of hands wins. Double down, split, insurance and an all-in last hand. Three dealers, the toughest of which ignores the 17 rule and plays by what everyone holds. Solo record attempts, card counting tips and a hands-on tutorial |
| **Hit & Stay** (히트 스테이) | 2-7 | ✅ | A betting game: whoever comes closest to the limit rolled by the die, without passing it, takes the pot. Turn up one of your three cards, bet, hit or stay, then bet again. Even over the limit you win if everyone else folds. Deck tracker, odds tips and a hands-on tutorial |
| **Mancala** (만칼라) | 2 | ✅ | The old sowing game: pick up the stones of a pit, drop them one by one and gather the most in your store. Kalah rules, with optional starting positions that take away the first player's advantage. Move-by-move review and a hands-on tutorial |
| **Wall Go** (벽바둑) | 2-4 | ✅ | A 7×7 fight for land: move a piece up to two steps, then build a wall next to it. With three or four players everyone may break one wall per match. The Wall Go 2 rules with square and round pieces are an option. Move-by-move review and a hands-on tutorial |

Games based on an existing title have been renamed. **This is a non-profit fan project, not an official product.**
Secret Dice was inspired by the game of the same name in *Bloody Game* (피의 게임), Gem Guild by *Splendor*, Island Pioneers by *Catan*, Werewolf Village by *Lupus in Tabula*, One Night Werewolf by *One Night Ultimate Werewolf*, Sliding Robots by *Ricochet Robots*, Number Code by *Da Vinci Code*, Black & White Duel by "Guryongtu" (구룡투) from *The Genius*, The Vegas by *Las Vegas* (Rüdiger Dorn), Kamchatka by *Cascadia* (Randy Flynn) and its *Landmarks* expansion, SETI Project by *SETI: Search for Extraterrestrial Intelligence* (Tomáš Holek) and its *Space Agencies* expansion, London Merchants by *Brass: Birmingham* (Gavan Brown, Matt Tolman, Martin Wallace), and Hit & Stay and Wall Go by "HIT, STAY" and "Wall Go" from *The Devil's Plan* (데블스 플랜).
**Secret Hitler** is a non-commercial Korean real-time web adaptation of [*Secret Hitler*](https://www.secrethitler.com) by Mike Boxleiter, Tommy Maranges, Max Temkin, and Mac Schubert using the official artwork translated into Korean under [CC BY-NC-SA 4.0](https://creativecommons.org/licenses/by-nc-sa/4.0/). Its implementation and translated assets (`internal/game/secrethitler`, `cmd/server/web/secrethitler*`, `tools/secrethitler-art`) are distributed under the same **CC BY-NC-SA 4.0** license.

### Notes on each game
- [games.en.md](docs/games.en.md): differences from the originals, rules of our own, how the bots work and how they measured up

### Shared features
- Spectating (join the next game in an empty or bot seat), rematches, going back to the waiting room after a game to change the game or settings (others can go ahead, get ready and wait for the host), passing the host role to whoever joined earliest when the host leaves, giving up a game when playing alone or only against bots, reviews (hidden information and the log revealed, with statistics for each game), chat and reactions, in-app rules, and an animation on/off button (it follows the computer's setting until used)
- Invites: opening a link takes you straight into the room (you are only asked for a nickname if you have none). Copying the link is the default; the browser draws a QR code when you ask for one (the share button appears only on devices that support it).
- Room record: wins carry over when you change games and disappear with the room. If everyone ties for first it counts as a draw, and solo games are not counted.
- Practice against AI bots, in the games that support them
- Bot difficulty (easy / hard): Yacht Dice, Secret Dice, Number Code, Gem Guild, Black & White Duel, The Vegas, Island Pioneers, Kamchatka, SETI Project, London Merchants, Blackjack, Hit & Stay, Mancala and Wall Go (these five also normal)
- Interactive tutorials and live strategy tips, in some games
- In turn-based games the host can set a turn time limit (none / 30 / 60 / 90 seconds; none / 3 / 5 minutes in Secret Hitler).
- If a player disconnects, the table waits 3 minutes and then plays their turn automatically. They can come back before that, and the host can skip the wait.
- Games that run in phases, such as the werewolf and robot games, use their own timers. In the robot game without a think limit, someone who is disconnected gives up automatically after the same wait as above.

## Server design

```mermaid
flowchart LR
  B["Browser<br/>vanilla JS"] <-->|"HTTPS / WebSocket"| C["Caddy<br/>TLS, gzip"]
  C <--> S
  subgraph S["Single Go binary"]
    M["Room manager<br/>internal/room"] --> R["Room (own lock)<br/>timers, bots, chat"]
    R --> G["Game engines<br/>internal/game"]
    R --> Q["Send queue per connection"]
  end
```

- **The server decides everything.** The browser only sends what the player wants to do. Dice, shuffling and rule checks all happen on the server.
- **Hidden information is never sent.** The room state is built separately for each viewer, so opening the developer tools does not reveal anyone's hand or role. Games with hidden hands or roles have tests that check for leaks.
- **Rooms and games are separate.** A room knows only the `game.Game` interface. Simultaneous actions, phase timers and private chat are optional interfaces that a game implements only if it needs them.
- **Each room has one lock.** Rooms never wait for each other. When the room list and a room are locked together, the order is always list → room.
- **A slow connection cannot stall a room.** Messages are only placed in a queue for each connection. A connection that falls more than 64 messages behind, or blocks for 10 seconds, is closed.
- **Reconnecting just means receiving the full state again.** A token kept by each tab finds the original seat. The server sends the whole current state rather than changes, so there are no missed messages to reconcile.
- **Long bot calculations run with the room unlocked.** Only one runs at a time across the whole server, so bots cannot take over the CPU. If the game has moved on in the meantime, the answer is dropped.
- **There is no database.** Running rooms live only in memory and are lost when the server restarts. In return the design stays simple, and the only thing stored is one site statistics file.
- **It is sized for a small server.** systemd caps memory at 200 MB and runs the server with reduced privileges. On the live server (E2.Micro), the hard Island Pioneers bot took about 0.05 seconds per move on average and about 0.5 seconds at most.

## Game bots

The bots play by probability and search, not with an LLM. They run inside the game server and call no external API. The table shows how the hard bots work; see [Notes on each game](docs/games.en.md) for details.

| Game | Method |
|---|---|
| Yacht Dice | Picks the option with the highest expected final score from precomputed tables |
| Secret Dice | Equilibrium strategies precomputed for each score card |
| Number Code | Probability of each tile by dynamic programming, row by row |
| Black & White Duel | Counts every possible opponent hand, then computes the chance of winning the match from the remaining tiles |
| Gem Guild, The Vegas, Island Pioneers, Kamchatka, London Merchants | Narrows down the candidates and compares them with Monte Carlo simulation |
| SETI Project | Tries every move on a copy of the game and compares the resulting positions by an evaluation score |
| Blackjack | Expected value of every move from the cards left in the shoe; bets and the last hand by simulated chance of winning the match |
| Hit & Stay | Works out where every opponent may end up from the unseen cards, reads their hits, stays and raises, and compares the expected value of folding, calling and raising |
| Mancala | Alpha-beta over about 300,000 positions a move, with a transposition table, move ordering and cuts where the result can no longer change; endgames are played out completely |
| Wall Go | Judges a position by who reaches which cell first, and looks deep into the most promising moves with alpha-beta |

The Yacht Dice bot follows the approach of [khkim3115/YachtDice_Helper](https://github.com/khkim3115/YachtDice_Helper); the code is our own.

References consulted for the Number Code bot:
- [Mastering Da Vinci Code: A Comparative Study of Transformer, LLM, and PPO-based Agents](https://arxiv.org/abs/2506.12801) (Zhang et al., 2025) and the [related repository](https://github.com/zhang-lecheng/Davinci-Code-Agent)
- [Development and Application of a Monte Carlo Tree Search Algorithm for Simulating Da Vinci Code Game Strategies](https://arxiv.org/abs/2403.10720) (Zhang et al., 2024)

The papers cover trained models and parallel MCTS. This project has to run on a small server, and the probabilities of hidden tiles can be computed directly, so it uses dynamic programming instead of a trained model.

The Blackjack bot draws on [Optimal Blackjack Betting Strategies Through Dynamic Programming and Expected Utility Theory](https://arxiv.org/abs/2505.00724) (Bordeu and Castro, 2025). Working out expected values on the deck without the cards already seen follows the paper; betting against other players for first place is not covered there, so that part is our own simulation.

The Mancala bot searches as in [Solving Kalah](https://modelai.gettysburg.edu/2022/fairkalah/irving2000_kalah.pdf) (Irving, Donkers and Uiterwijk, 2000), and the fair starting positions are the 254 of [FairKalah](https://modelai.gettysburg.edu/2022/fairkalah/) (Todd W. Neller and Taylor Neller).

The Wall Go bot draws on [WallZero: Mastering the Game of WallGo with Strategic Analysis](https://arxiv.org/abs/2606.17847) (2026). The paper trains a neural network; we took its finding that what a piece can reach matters most and turned it into an evaluation that needs no training.

## How AI was used

Most of the code and documentation was made together with AI coding agents (Claude Code and Gemini).

- **Done by a person:** choosing the games, rules and screen layouts, playing the games to find what to fix, and deciding which bot methods to use and when to deploy.
- **Done by AI:** implementation and tests, research, measuring bots against each other, and translation.
- **Results were measured.** An AI saying "this is better" was not enough; tests and measurements decided.
  - **Choosing bots:** For Black & White Duel, three approaches played 1,000 games against each other. This showed that the existing bot was about as good as random play (49% wins), so it became the easy bot and the strongest approach became the hard one.
  - **Checking the math:** The Number Code probabilities were compared with values from counting every case directly.
  - **Code review:** An AI review pointed out a deadlock that could freeze the whole server. It was reproduced with a stress test and then fixed by hand, and a regression test keeps it from coming back.

## Running locally

```powershell
go test ./...                  # all tests (about a minute, because of the robot simulator)
go run ./cmd/server            # http://localhost:8080
go run ./cmd/server -addr :9090
go run ./cmd/server -web-dir cmd/server/web   # reads the UI files from disk (just refresh to see changes)
```

- Testing alone: create a room → `🤖 AI 봇 추가` (add AI bot) → start the game. For games without bots, play solo (Sliding Robots) or open several tabs.
- Testing with several players: open several browser tabs and join with the room code. Each tab keeps its own connection token in `sessionStorage`; only the nickname is stored in `localStorage`.

## Structure

```
cmd/server/            entry point (HTTP, WebSocket, /api/rooms, /healthz), blank imports of the game packages
cmd/server/web/        vanilla JS/CSS front end (embedded in the binary)
  app.js               shared logic for the lobby, rooms, chat and timers
  util.js              helpers shared by the screens ($, esc, sendAction)
  registry.js          GameRegistry: registers each game's renderer
  qr.js                invite link QR codes
  stats.js             charts and tables for finished games (shared by all games)
  usage.html / .js     site statistics for the operator (key required)
  <game>.js / .css     screens for each game
internal/game/         engine interface (engine.go), shared randomness (rand.go), one package per game
internal/room/         room management, turn/phase timers, bot scheduling, chat policy
internal/usage/        counts and stores visitors, games played and server state
deploy/                deploy.sh, Caddyfile, systemd unit
tools/seti-art/        sources of the alien and card pictures in SETI Project (3D scenes written as shaders)
```

## Adding a board game

1. Implement `game.Game` in `internal/game/<game>/`.
   - Implement the optional interfaces if you need them.
   - `MultiActor`: several players have to act at the same time.
   - `PhaseTimer`: the game needs a timer for each phase. Games that implement it do not use the room's bot scheduling.
   - `TimeoutHandler`: decides the move to make when a turn runs out of time.
   - `Waker`: the game has to move on by itself after a while even if nobody acts (for example, the placement wait before Number Code starts).
   - `ChatPolicy`: splits the chat into channels.
   - `StatsProvider`: shows statistics in the review. Provide only the numbers and `stats.js` draws them (see `stats.go` for the format).
2. Call `game.Register(game.Definition{...})` in `init()`.
   - `Order` is the position in the lobby.
   - If the game has lobby options, also fill in `DefaultOptions` and `NormalizeOptions`.
3. Add `_ "webboardgames/internal/game/<game>"` to `cmd/server/main.go`, and update the game list in `cmd/server/catalog_test.go`.
4. Add the front end.
   - Call `GameRegistry.register({ id, view, prefix, render, renderLobby, ... })` in `cmd/server/web/<game>.js`.
   - Add the screen section, a place for lobby options, the rules modal and the script and style links to `index.html`.
   - The shared chat and timer rely on ids such as `${prefix}-chat-log` and `${prefix}-timer-badge`, so match those names. Call `WBG.updateTimerBadge()` in the render function.
5. Put only what the viewer is allowed to see in a snapshot (`Snapshot(viewerID, ...)`). Include a test that checks for leaks of hidden information, along with a random simulation test.

## Cross-compiling for Linux (x86_64)

```powershell
$env:GOOS="linux"; $env:GOARCH="amd64"; $env:CGO_ENABLED="0"
go build -trimpath -ldflags="-s -w" -o dist/webboardgames-linux-amd64 ./cmd/server
Remove-Item Env:GOOS, Env:GOARCH, Env:CGO_ENABLED
```

## Deploying to a server (live patches)

`deploy/deploy.sh` deploys to a Linux (x86_64) server over SSH. The server address goes in `deploy/.env`, which is not committed.

```bash
# deploy/.env
DEPLOY_HOST=ubuntu@<server IP>
DEPLOY_KEY=~/.ssh/<key file>
STATS_KEY=<long random string>   # key for the site statistics (optional, openssl rand -hex 24)
```

```bash
bash deploy/deploy.sh setup   # once: Caddy (HTTPS), folders, systemd service, firewall for 80/443
bash deploy/deploy.sh full    # Go changes: build, upload and restart (running rooms are lost)
bash deploy/deploy.sh web     # HTML/JS/CSS changes only: no restart (running rooms are kept)
bash deploy/deploy.sh status  # service status and /healthz
```

- Before a `full` deploy, check `/api/rooms` for rooms in progress.
- The server serves the UI from the folder given with `-web-dir`, so a `web` deploy only replaces files and takes effect on the next refresh. Without `-web-dir` it uses the UI embedded in the binary.
- If the `/healthz` check fails after a `full` deploy, it rolls back to the previous release automatically. The last five releases and UI versions are kept.
- The `version` in `/healthz` tells you which commit is running.
- Open the site statistics at `https://<domain>/usage.html#<STATS_KEY>`.
  - They show visitors, games played, usage by game and by hour, and the server state. You enter the key only once; the browser remembers it. The page works over HTTPS only and is closed if there is no `STATS_KEY`.
  - The numbers are saved every 30 seconds to `/var/lib/webboardgames/usage.json` on the server and survive restarts.
  - Visitors are counted by a hash of a random number made up by each browser. IP addresses, nicknames and chat are not stored. One person using both a PC and a phone counts as two.
- The game server runs on `127.0.0.1:8080`, behind Caddy (`deploy/Caddyfile`), which listens on 80/443.
- Once the domain's A record points to the server IP, Caddy issues and renews the certificate automatically. If Let's Encrypt cannot issue one, it falls back to ZeroSSL.
- By server IP, the site is served under `/boardgame/`. The front end uses only relative paths, so it works under a subpath as is.
- On OCI, also open TCP 80 and 443 ingress in the Security List of the instance's subnet.
