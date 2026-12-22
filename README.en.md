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
| **Yacht Dice** (요트 다이스) | 1-8 | ✅ | Roll five dice up to three times to fill 12 scoring categories. Clubhouse Games 51 rules (+50 bonus from the second Yacht on) or classic rules |
| **Yacht Duel** (요트 듀얼) | 2 | ✅ | A one-on-one mind game: lock some of the rolled dice, then both players secretly choose the remaining faces and reveal them at once |
| **Gem Guild** (보석 길드) | 2-4 | ✅ | Engine building: buy cards with gem tokens, stack up discounts, attract nobles and race to 15 points |
| **Island Pioneers** (개척의 섬) | 3-4 | ✅ | Settle and trade on a random island map, gathering resources to build roads, villages and cities. Bank, ports, player trades (offer / accept / counter-offer), a robber and development cards |
| **Werewolf Village** (늑대인간 마을) | 5-16 | — | A social deduction game: wolves and special roles act at night, everyone debates and votes by day. 29 roles plus Santa cards, each of which can be switched on or off |
| **One Night Werewolf** (하룻밤 늑대인간) | 3-12 | — | Cards are secretly swapped during a single night, and a single vote in the morning ends the game. Pick from 44 roles, card by card, from the base game, Daybreak, Vampire and bonus packs |
| **Sliding Robots** (미끄럼 로봇) | 1-8 | — | A puzzle race to bring a robot, which slides until it hits a wall, to the target in the fewest moves. Random boards, reflectors, easy and classic modes, countdowns before a target is revealed and before time runs out, and a solver that shows the shortest solution |
| **Number Code** (숫자 암호) | 2-4 | ✅ | A deduction game of guessing sorted black and white number tiles (0-11) to reveal them one by one. A wrong guess reveals the tile you drew; the last player with hidden tiles wins. Two jokers can go anywhere (room setting, on by default) |
| **Black & White Duel** (흑백 숫자 대결) | 2 | ✅ | A one-on-one mind game: play tiles 1-9 one at a time, and the higher number wins. You only see the color of your opponent's tile (odd is black, even is white), never the number. First to five wins |
| **The Vegas** (더 베가스) | 2-8 | ✅ | Place dice on the casino matching their number; the bills go out in order of who placed the most. Ties knock each other out. Eight expansion rules plus neutral dice and the beggar rule (room settings, off by default) |
| **Kamchatka** (캄차카) | 1-6 | ✅ | A puzzle of joining terrain tiles and drawing in animals in snowy Kamchatka. Can be played solo. 35 scoring cards, landmarks and expansion tiles, a quick game, 35 scenarios and a hands-on tutorial |

Games based on an existing title have been renamed. **This is a non-profit fan project, not an official product.**
Yacht Duel was inspired by "Secret Dice" from *Bloody Game* (피의 게임), Gem Guild by *Splendor*, Island Pioneers by *Catan*, Werewolf Village by *Lupus in Tabula*, One Night Werewolf by *One Night Ultimate Werewolf*, Sliding Robots by *Ricochet Robots*, Number Code by *Da Vinci Code*, Black & White Duel by "Guryongtu" (구룡투) from *The Genius*, The Vegas by *Las Vegas* (Rüdiger Dorn), and Kamchatka by *Cascadia* (Randy Flynn) and its *Landmarks* expansion.

### Notes on each game
- **Werewolf Village / One Night Werewolf**
  - In the lobby you can pick more roles than there are players. The roles are then drawn at random from your picks.
  - In Werewolf Village the number of wolves is fixed.
  - Recommended role sets are based on the room's maximum number of players.
  - One Night Werewolf replays the night when the game ends, from the card swaps through to the vote and the deaths. You can pause or jump to any scene.
- **Sliding Robots**
  - Every board is generated from scratch. Boards where a robot would slide forever are discarded, and targets reachable in two moves or fewer are never used.
  - Easy mode: everyone tries moves on their own board and submits a route.
  - Classic mode: players only declare a number of moves, and the lowest bid demonstrates first on the shared board. A failed demonstration voids the bid.
  - The shortest solution is found by an IDA* solver (used to grade solo play and to replay the best route on the result screen).
- **Gem Guild**
  - The hard bot narrows down the plausible moves and compares them by simulating each one 10 times, up to six rounds ahead. The deck order and opponents' reserved cards are reshuffled every time, so it never uses information it could not see.
- **Number Code**
  - Jokers are shuffled in from the start. If you are dealt one, you choose its place before the game begins. Nobody can see who is placing a joker, and the game always waits 3-5 seconds even if nobody has one.
  - A joker drawn during the game is hidden where you choose when you stop after a correct guess. If a wrong guess reveals it, you choose its place then.
  - The hard bot and the tips compute the probability of each tile with dynamic programming, row by row. They take into account the sort order, wrong guesses, numbers opponents have called and where a joker is likely to be.
- **Black & White Duel**
  - The hard bot looks at the remaining tiles and plays the one with the best chance of winning the match. It infers the opponent's tiles by counting possibilities weighted by how plausible they are.
  - To regenerate the comparison table: `BWDUEL_COMPARE=1 go test -run CompareBots -v ./internal/game/bwduel`
- **The Vegas**
  - 2-8 players, four rounds. With no settings switched on, it follows the 2012 base game. The base game does not cover six or more players, so for those only extra dice colors were added.
  - Extra rules are switched on one by one in the room settings (the expansion rules also have a "turn all on" button).

    | Rule | Type | Description |
    |---|---|---|
    | Neutral dice | Base game | White dice are rolled along with yours and scored for an imaginary player. Recommended for 2-3 players |
    | King die | Expansion | One each. Counts as two dice when scoring |
    | Kick dice | Expansion | Two each (one with 6+ players). Placing one sends a die at that casino back to its owner |
    | 7th casino | Expansion | A slot machine that takes any number, each number only once. Ties are broken by the sum of the dice, then by the highest die |
    | $100,000 bills | Expansion | Adds five bills |
    | Rainbow bills | Expansion | Adds six bills. The amount is revealed when scoring |
    | Bonus cards | Expansion | Two secret cards (one with 6+ players). Earning the amount on a card moves you up a level, worth $50,000 per level at the end |
    | Action cards | Expansion | Two of ten kinds each round (one with 6+ players) |
    | Payouts by player count | Expansion | Each casino pays at least (players + 1) × $10,000. When off, always $50,000 |
    | Beggar rule | House rule | Whoever has the least money at the end wins |

  - Decisions made where the rulebook is unclear
    - A neutral die removed by a kick is out for the rest of the round.
    - The king die also counts double in the slot machine's sum.
    - The "win ties" card is applied automatically where it helps most at the end of the round.
    - The "skip" and "turn a die" cards follow players' descriptions.
    - If the bills run out because there are many players, a new set is shuffled in.
  - Card names and texts are original.
  - Until the end you only see how many bills other players have won, not the amount.
  - The scoring screen moves on once everyone has confirmed, or automatically after 25 seconds.
  - The hard bot compares placements and cards by simulating to the end of the round. It drops the worst candidates first and spends the remaining simulations on the rest (about 80 per candidate, about 320 with the beggar rule, and at most 2,400 or about 0.6 seconds per move). In the last round it goes by the chance of winning. The tips work the same way with fewer simulations.
  - The beggar rule involves a lot of luck, so bot skill matters less. One hard bot among easy bots wins 58% of games with 2 players, 40% with 3, 27% with 5 and 21% with 8 (600-1,000 games). With the base rules it wins 31% with 8 players.
  - To generate the bot comparison table: `VEGAS_COMPARE=400 go test -timeout 0 -run HardBeats -v ./internal/game/vegas`
- **Island Pioneers**
  - The hard bot narrows down the possible moves, simulates each up to 96 times and two turns around the table ahead, reshuffling unknown cards every time, and picks the move most likely to win. It thinks for up to 0.7 seconds per move.
  - The weights that turn a position into a chance of winning (`weights.go`) were fitted to 30,000 games between bots.
  - To generate the bot comparison table: `ISLAND_COMPARE=400 go test -run HardBeats -v ./internal/game/island`. Add `ISLAND_CAP=60ms` to estimate its strength on a slow server.
- **Kamchatka**
  - With no settings switched on, you get the introductory game: the base set with only the A cards. Scoring cards can be random A-D, random A-G, hand-picked, or one of two simple shared cards.
  - Expansions: extra tiles and animals (automatic with landmarks or 5+ players), landmarks, extra landmark cards and the quick game (20 turns → 15 turns) are switched on in the room settings. Choosing a scenario sets the cards and components for you.
  - You plan your turn on screen first and send it all at once with the confirm button. The expected score is computed in the browser (`kamchatka-core.js`), and `go test` checks it against the server (`score.go`) on 1,500 random boards (when node is available).
  - Cleared scenarios and achievements are stored only in the browser's expedition journal.
  - Differences from the rulebook and decisions of our own
    - The tile mix, card names, texts and artwork are original. The number of tiles (85+45), the number of nest tiles (25+15; keystone tiles in the original) and the tiles used per game (players × 20 + 3, 43 when solo, one more per person with landmarks) match the rulebook.
    - With 5-6 players, the longest-terrain bonus uses the 3-4 player rule as is.
    - The fox F card uses the 4 points printed on the card, not the 3 points in the rulebook text.
    - Some of the animals counted by landmark cards A-D were filled in from the pattern across the cards. Of the extra landmark cards, one per terrain, those for volcano, tundra and river are original.
  - The hard bot picks about 10 plausible moves and compares them by simulating each to the end 60 times (up to 0.35 seconds). Playing solo it averages around 100 points, against 72-85 for the easy bot. Head to head, the hard bot won all 88 two-player games and all 41 four-player games (one hard against three easy).
  - To generate the bot score table: `KAMCHATKA_GAMES=30 go test -run Strength -v ./internal/game/kamchatka`

### Shared features
- Spectating (join the next game in an empty or bot seat), rematches, going back to the waiting room after a game to change the game or settings (others can go ahead, get ready and wait for the host), passing the host role to whoever joined earliest when the host leaves, reviews (hidden information and the log revealed, with statistics for each game), chat and reactions, and in-app rules
- Invites: opening a link takes you straight into the room (you are only asked for a nickname if you have none). Copying the link is the default; the browser draws a QR code when you ask for one (the share button appears only on devices that support it).
- Room record: wins carry over when you change games and disappear with the room. If everyone ties for first it counts as a draw, and solo games are not counted.
- Practice against AI bots, in the games that support them
- Bot difficulty (easy / hard): Yacht Dice, Yacht Duel, Number Code, Gem Guild, Black & White Duel, The Vegas, Island Pioneers, Kamchatka
- Interactive tutorials and live strategy tips, in some games
- In turn-based games the host can set a turn time limit (none / 30 / 60 / 90 seconds).
- Games that run in phases, such as the werewolf and robot games, use their own timers.

## Server design

```mermaid
flowchart LR
  B["Browser<br/>vanilla JS"] <-->|"HTTPS / WebSocket"| C["Caddy<br/>TLS, gzip"]
  C <--> S
  subgraph S["Single Go binary"]
    M["Room manager<br/>internal/room"] --> R["Room (own lock)<br/>timers, bots, chat"]
    R --> G["11 game engines<br/>internal/game"]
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

The bots play by probability and search, not with an LLM. They run inside the game server and call no external API. The table shows how the hard bots work; see [Notes on each game](#notes-on-each-game) for details.

| Game | Method |
|---|---|
| Yacht Dice | Picks the option with the highest expected final score from precomputed tables |
| Yacht Duel | Equilibrium strategies precomputed for each score card |
| Number Code | Probability of each tile by dynamic programming, row by row |
| Black & White Duel | Counts every possible opponent hand, then computes the chance of winning the match from the remaining tiles |
| Gem Guild, The Vegas, Island Pioneers, Kamchatka | Narrows down the candidates and compares them with Monte Carlo simulation |

References consulted for the Number Code bot:
- [Mastering Da Vinci Code: A Comparative Study of Transformer, LLM, and PPO-based Agents](https://arxiv.org/abs/2506.12801) (Zhang et al., 2025) and the [related repository](https://github.com/zhang-lecheng/Davinci-Code-Agent)
- [Development and Application of a Monte Carlo Tree Search Algorithm for Simulating Da Vinci Code Game Strategies](https://arxiv.org/abs/2403.10720) (Zhang et al., 2024)

The papers cover trained models and parallel MCTS. This project has to run on a small server, and the probabilities of hidden tiles can be computed directly, so it uses dynamic programming instead of a trained model.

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
