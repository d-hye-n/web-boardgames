# Notes on each game

[한국어](games.md) | **English** | [日本語](games.ja.md)

[← Back to the README](../README.en.md)

For each game: differences from the original, rules of our own where the rulebook is silent, how the bots work and how they measured up.

## Werewolf Village / One Night Werewolf

- In the lobby you can pick more roles than there are players. The roles are then drawn at random from your picks.
- In Werewolf Village the number of wolves is fixed.
- Recommended role sets are based on the room's maximum number of players.
- One Night Werewolf replays the night when the game ends, from the card swaps through to the vote and the deaths. You can pause or jump to any scene.

## Sliding Robots

- Every board is generated from scratch. Boards where a robot would slide forever are discarded, and targets reachable in two moves or fewer are never used.
- Easy mode: everyone tries moves on their own board and submits a route.
- Classic mode: players only declare a number of moves, and the lowest bid demonstrates first on the shared board. A failed demonstration voids the bid.
- The shortest solution is found by an IDA* solver (used to grade solo play and to replay the best route on the result screen). The approach follows [Lireer/ricochet-robot-solver](https://github.com/Lireer/ricochet-robot-solver); the code is our own.

## Gem Guild

- The hard bot narrows down the plausible moves and compares them by simulating each one 10 times, up to six rounds ahead. The deck order and opponents' reserved cards are reshuffled every time, so it never uses information it could not see.

## Number Code

- Jokers are shuffled in from the start. If you are dealt one, you choose its place before the game begins. Nobody can see who is placing a joker, and the game always waits 3-5 seconds even if nobody has one.
- A joker drawn during the game is hidden where you choose when you stop after a correct guess. If a wrong guess reveals it, you choose its place then.
- The hard bot and the tips compute the probability of each tile with dynamic programming, row by row. They take into account the sort order, wrong guesses, numbers opponents have called and where a joker is likely to be.

## Black & White Duel

- The hard bot looks at the remaining tiles and plays the one with the best chance of winning the match. It infers the opponent's tiles by counting possibilities weighted by how plausible they are.
- To regenerate the comparison table: `BWDUEL_COMPARE=1 go test -run CompareBots -v ./internal/game/bwduel`

## The Vegas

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

## Island Pioneers

- The hard bot narrows down the possible moves, simulates each up to 96 times and two turns around the table ahead, reshuffling unknown cards every time, and picks the move most likely to win. It thinks for up to 0.7 seconds per move.
- The weights that turn a position into a chance of winning (`weights.go`) were fitted to 30,000 games between bots.
- To generate the bot comparison table: `ISLAND_COMPARE=400 go test -run HardBeats -v ./internal/game/island`. Add `ISLAND_CAP=60ms` to estimate its strength on a slow server.

## Kamchatka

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

## SETI Project

- With the default settings, the base game is mixed with the 42 expansion cards and the 3 expansion species. Space agencies (four rounds) and the neutral quick start are switched on in the room settings. Starting alone pits you against a rival institute with five difficulty levels.
- Free actions can be taken even in the middle of a main action, and card effects are resolved one question at a time. Missions whose condition is met but were not completed are completed automatically at the end of the turn.
- The server sends a list of everything you can do now; the page only decides where to show each option. Undiscovered species, other hands, face-down pacts and eggs in capsules are never sent.
- The solar system is drawn as four stacked discs (`seti-sky.js`), and a rotation really turns a disc, carrying its planets and probes along. The high-quality look computes spinning planets, sunlight, comet tails and nebulae on a canvas. All of it runs in the browser; the server only sends the disc angles. A device that cannot keep up gets a lower resolution first, then the basic look.
- Card effects are written in a small notation in one table (`cards.go`). Both the engine and the Korean card texts (`fx.go`) read that table.
- Differences from the original and decisions of our own
  - Card names, texts and artwork are original. The promo card (Pluto) is not included.
  - The eight species play like those of the original, but their names, stories, terms and pictures are our own: the Leviathan, the Eye of the Void, the Sleeping Ark, the Herald of Light, the Lord of the Black Sun, the Scribe of the Stars, the Living Nebula and the Sealed Colossus.
  - The pictures of six species and of 253 cards are 3D scenes written as shaders (`tools/seti-art`) and rendered once in advance on a graphics card. The Leviathan, the Lord of the Black Sun and the three cards that show the Leviathan were painted with Gemini; the 15 pacts set their scenes before a Gemini painting of the Lord. The game only loads the finished images.
  - The spaces of the Sealed Colossus's board and its legacies could not be found in public sources, so all of them are our own.
  - The lower spaces of the Scribe of the Stars (3 points), the placement of its sign tokens, some decoder rewards and the starting places of the Living Nebula's cores are estimates, as sources were incomplete.
  - Sources disagree on the conditions of three pacts of the Lord of the Black Sun, the planet order of two rival cards and the rival's starting progress; we picked one version of each.
  - One of the rival's special cards has a scan added for when nothing else on it is possible.
  - Where the rules are unclear, using a tech researched by someone else does not give its immediate effect.
- Bots try each move on a copy of the game with the hidden information reshuffled, and pick the one with the best evaluation of points, resources, income, traces and solo objectives. The hard bot takes the best 5, plays two more of its own turns from each and compares the results, reshuffling the hidden cards up to four times and averaging so that luck does not fool it (up to 8,000 trials per move). The easy bot stops at 300 trials and adds noise to the evaluation. Hints use a lighter version of the hard bot.
- The evaluation weights were fitted over about 26,000 games between bots and against the rival institution.
- The hard bot beats the easy one in 89-90% of games (154-158 points to 101-114 on average). Playing solo, the hard bot wins 88% at level 1, 52% at level 2, 8% at level 3, 4% at level 4 and 0% at level 5 (48 games each).
- `SETI_GAMES=48 go test -run Strength -v ./internal/game/seti` prints the bot comparison.

## London Merchants

- The rules are those of the rulebook. The map keeps the original connections between towns, turned 180 degrees and laid over London. Names, texts and artwork are original.
- The short game in the room settings is the rulebook's introductory game: only the canal era is played, with extra points for money, income and buildings of level 2 or higher.
- Decisions of our own
  - After two actions you still have to press the button that ends your turn. Until then you can take back this turn's actions (up to 10 times a turn).
  - When coal, iron or beer can come from several places, you choose. If you do not, your own is used first.
  - The card with the least use is preselected as the one to discard, and you can change it.
- The green number next to a name is what that player would score if the era ended now. It is computed on the server.
- `go test` checks that the tile and map data used on screen (`london-core.js`) match the server (`data.go`) (when node is available).
- The map pictures, one for each era (`web/london/*.webp`), are painted by `node internal/game/london/mapart/make.mjs` (needs Chrome). Run it again after moving a road.
- The hard bot picks 6 plausible moves and compares them by simulating each to the end up to 40 times, reshuffling the cards it cannot see every time (up to 0.4 seconds). The normal bot looks one action ahead and about three times in ten picks another move that is nearly as good. The easy bot slips more often and further.
- With one human and tips off, there are star goals and a best score. Best scores are kept in the browser only.

## Secret Hitler

- Follows the official rulebook (*Secret Hitler*, [secrethitler.com](https://www.secrethitler.com)): 5-10 players, 17-tile policy deck (6 Liberal, 11 Fascist), player-count Fascist tracks (5-6 / 7-8 / 9-10), Hitler knowledge rules for 5-6 vs 7-10 players, term limits (last elected Chancellor only when 5 or fewer survive), Election Tracker Chaos at 3 failures, Special Election returning to the normal clockwise rotation, Policy Peek (reshuffling first if fewer than 3 tiles remain), Investigate Loyalty (Party Membership card shows Fascist for Hitler), Execution, and Veto Power after 5 Fascist policies.
- Online adaptations
  - Ballots lock once cast (so the room turn timer cannot be reset) and reveal simultaneously when every living player has voted.
  - During a Legislative Session, chat and reactions are automatically locked for the sitting President and Chancellor to honor the rulebook's silence rule.
  - A one-click privacy toggle covers the role card and secret clues for players sharing a physical room.
  - After the match, the history log and stats tables reveal every government's drawn and passed policies.
- Credits & license: Created by Mike Boxleiter, Tommy Maranges, Max Temkin, and Mac Schubert (Goat, Wolf, & Cabbage LLC); this is not an official product. Official Print & Play PDF and secrethitler.com artwork was colorized in the retail palette and translated into Korean via `tools/secrethitler-art/build.py`. Adapted for non-commercial Korean real-time web play under **CC BY-NC-SA 4.0**; `internal/game/secrethitler`, `cmd/server/web/secrethitler*`, and `tools/secrethitler-art` are distributed under the same [CC BY-NC-SA 4.0](https://creativecommons.org/licenses/by-nc-sa/4.0/) license.

## Blackjack

- 1-7 players, 10, 15 or 20 hands. Everyone starts with 1,000 chips and secretly bets 50-500 per hand in steps of 10. The last hand has no limit.
- Whoever drops below 50 chips is lent 500 once, taken off at the end. Going broke again means being out.
- Common rules: double after split, up to four hands, one card each on split aces, and the dealer checks for blackjack first when showing an ace or a ten.

  | Dealer | Rules | House edge (six decks) |
  |---|---|---|
  | Kind | Stands on soft 17, surrender allowed, blackjack pays 3:2 | about 0.4% |
  | Casino | Hits soft 17, no surrender, blackjack pays 3:2 | about 0.7% |
  | Master | No 17 rule, no surrender, blackjack pays 2:1 | about 7% with one player, 4% with five |

- The master dealer decides by expected value from the hands and bets on the table and the make-up of the cards left. They do not know the order of the cards.
- The shoe is shuffled before the next hand once 25% (six decks), 40% (two) or 50% (one) of it is left.
- Bots only know the cards that were turned up. Easy is afraid to bust and bets by mood. Normal follows the basic strategy table. Hard works out expected values from the cards left, picks the bet that wins the match most often in 1,500 simulated matches, and plays the last hand for first place instead of for chips.
- Win rate at a table of four (25% if all were equal, 600 matches, casino / master dealer): one hard bot against three normal ones 40% / 37%, one normal bot against three easy ones 43% / 38%.
- Within one calculation the chances of the next cards stay fixed, and a split counts as two hands only. Everything is worked out again after each card.
- `go test ./internal/game/blackjack -run Compare -compare 600 -v` prints the bot comparison, `-run DealerLevels -dealers 300000 -v` the house edge.
- Playing alone gives a star rating and a best score, kept only in the browser.
- The dealer portraits and the J, Q and K pictures were drawn with Gemini.
- The card sound is a recording by [Kenney](https://kenney.nl/assets/casino-audio) (CC0).

## Hit & Stay

- Inspired by the main match "HIT, STAY" of the show *The Devil's Plan* (데블스 플랜). Not an official product; the text and art are our own.
- 2-7 players; 10 or 20 rounds, or until one player is left. Everyone starts with 20, 30 or 50 chips.
- 35 cards: one 7, two 6s, … seven 1s, and seven −1s. They are shuffled every round.
- A round: ante → an eight-sided die sets the limit (5-12) → everyone turns up one of three cards at once → first betting → hit or stay → second betting → showdown.
- There is no check: whoever opens bets at least 1. Nobody may bet more than the poorest player still in can pay, so there are no side pots.
- The sum closest to the limit without passing it wins; among equals, more cards win. If those are equal too, or everyone is over, the pot is shared, odd chips going to those nearest the first player.
- Our own additions
  - The number of rounds can be limited. The ante goes up by 1 every 10 rounds, or every 5 in a 10-round game.
  - If someone cannot pay the full ante, everyone pays what that player can.
  - A hand whose open cards alone show it cannot get back under the limit stays automatically.
  - If a player still in has no chips left, there is no betting.
  - The match ends when all people are out; the bots do not play on.
- The hard bot works out how every opponent's final sum may be spread from the unseen cards, and takes their hits, stays and raises into account. The normal bot does so about one time in three and otherwise looks at its own chances only. The easy bot looks at its own hand. No bot sees hidden cards.
- Compare the bots with `go test ./internal/game/hitstay -run Compare -compare 300 -v`.

## Mancala

- Kalah, the best known modern form of the old mancala games: six pits a side, four stones in each.
- A last stone in an own empty pit goes to the store even if the pit across is empty, as in the original patent (US 2720362) and the paper below.
- The match ends as soon as one side is empty; the stones left belong to the owner of their pits.
- From the usual start, perfect play wins 29 to 19 for the first player, who is picked at random. The fair start in the room settings uses one of the 254 positions of [FairKalah](https://modelai.gettysburg.edu/2022/fairkalah/), which move one or two stones so that perfect play is a draw.
- The bots search as in [Solving Kalah](https://modelai.gettysburg.edu/2022/fairkalah/irving2000_kalah.pdf). A test checks the values the paper gives for one and two stones a pit.
- Hard reads about 300,000 positions a move, normal three moves ahead. Easy picks any pit about one time in three and otherwise takes what gains most now.
- Over 200 matches each, normal beat easy 99% and hard beat normal 91% of the time. The paper warns that the difference of the stores alone may judge badly, but counting the stones in the pits as well did not play better here.
- Compare the bots with `go test ./internal/game/mancala -run Compare -compare 200 -v`.

## Wall Go

- The rules are those of the prison match in the show The Devil's Plan, including where the given pieces of two players start (F2, B6 / F6, B2).
- The show had three players at most. Four play by the rules for three: two pieces each and one wall break.
- A piece may stay where it is and only build. We apply that to the square and round pieces of Wall Go 2 as well.
- Someone whose pieces are all shut in single cells, with no room for a wall, is skipped. The show never got there, so this rule is ours.
- Equal land is decided by the largest single region; if that is equal too, it is a draw.
- The bots judge a position by who needs fewer turns to reach each cell. Easy takes any move that looks fair, normal sees the answer to it, hard reads up to about 250,000 positions. With three or more players they expect all others to play against them.
- At first the bots spent their wall break within a few moves. Valuing an unused one at a cell and a half won 23 of 30 three-player matches, at a reduced search size, against two bots that did not.
- Over 14 two-player matches each, normal beat easy and hard beat normal every time.
- Compare the bots with `go test ./internal/game/wallgo -run Compare -compare 14 -v`.
