// The hands-on 캄차카 tutorial. Every step is a small position on the real
// board with the real scoring: the player picks, places, turns and settles, and
// hears what came of it. Nothing here talks to the server.
(function () {
  const { $, esc } = window.WBGUtil;
  const K = window.Kam;
  const { HABITATS, ANIMALS } = K;
  const [V, F, T, S, R] = [0, 1, 2, 3, 4];
  const [BEAR, DEER, SALMON, EAGLE, FOX] = [0, 1, 2, 3, 4];
  const rich = (s) => esc(s).replace(/\*\*(.+?)\*\*/g, "<strong>$1</strong>");

  const tile = (habs, animals) => ({ habs, animals });
  const cell = (q, r, habs, animals, rot = 0, animal = -1, mark = -1) => ({ q, r, rot, habs, animals, animal, mark });
  const pair = (habs, animals, animal) => ({ tile: tile(habs, animals), animal });

  // The land most steps start from: two river tiles joined, a forest home.
  const home = (more = [], salmon = -1) => [
    cell(0, 0, [F], [BEAR]),
    cell(-1, 1, [F, R], [DEER, SALMON, FOX], 1),
    cell(0, 1, [R, T], [SALMON, EAGLE, BEAR], 1, salmon),
    ...more,
  ];

  // A field for one scoring card. Capitals are animals, small letters empty
  // tiles where the animal in question could live.
  function field(a, rows) {
    const looks = [[F, R], [T, V], [S, F], [R, T], [V, S]];
    const codes = rows.flatMap((row) => row.trim().split(/\s+/)).filter((x) => x !== "-");
    return K.example(rows).map((c, i) => {
      const k = Math.abs(c.q * 7 + c.r * 3 + 40);
      const open = codes[i] === "bdsef"[a];
      return { ...c, habs: looks[k % 5], rot: k % 6, animals: open ? [a, (a + 2) % 5] : [(a + 1) % 5, (a + 3) % 5] };
    });
  }

  const longest = (cells, h) => Math.max(0, ...K.survey(cells).corridors(h).map(K.size));
  const points = (cells, a, card = 0) => K.animalScore(K.survey(cells), a, card).points;
  const yes = (msg) => ({ ok: true, msg });
  const no = (msg) => ({ ok: false, msg });

  // One puzzle per animal: only the animal is left to place.
  const puzzle = (a, h, d, rows, goal, good, bad) => ({
    ch: 1,
    h,
    d,
    cells: field(a, rows),
    cards: [0, 0, 0, 0, 0],
    watch: { a },
    hand: { a },
    can: ["settle"],
    check: (s) => (s.settle === null ? null : points(s.all, a) >= goal ? yes(good) : no(bad(points(s.all, a)))),
    solve: (s) => {
      s.settle = best(s.homes, (i) => points(withAnimal(s.all, i, a), a));
    },
  });
  const withAnimal = (cells, i, a) => cells.map((c, k) => (k === i ? { ...c, animal: a } : c));
  const best = (list, worth) => list.reduce((x, y) => (worth(y) > worth(x) ? y : x));

  const CHAPTERS = ["한 차례 배우기", "동물 점수", "혼자 하기", "명소 (확장)"];
  const STEPS = [
    // ---------------- 한 차례 배우기 ----------------
    {
      ch: 0,
      h: "여기가 내 땅이에요",
      d: "눈 내리는 캄차카에 **지형 타일**을 이어 붙이고 **동물**을 불러들이는 게임입니다. 차례마다 타일 하나와 동물 하나를 놓고, 20차례가 지나면 점수를 셉니다. 먼저 **타일을 하나 눌러** 무엇이 그려져 있는지 보세요.",
      cells: home(),
      can: ["look"],
      check(s) {
        if (s.looked === null) return null;
        const c = s.cells[s.looked];
        const who = c.animals.map((a) => ANIMALS[a].name).join(", ");
        const what = c.habs.map((h) => HABITATS[h].name).join("·");
        return yes(
          K.isKey(c)
            ? `${what} 한 가지로 된 ‘보금자리 타일’이에요. ${who}만 살 수 있지만, 불러들이면 눈꽃 ❄을 하나 받습니다.`
            : `${what} 타일이에요. 가운데 작은 그림이 여기 살 수 있는 동물: ${who} 중 한 마리만 살 수 있습니다.`
        );
      },
      solve: (s) => (s.looked = 1),
    },
    {
      ch: 0,
      h: "① 시장에서 한 쌍 고르기",
      d: "차례가 되면 시장의 네 쌍 중 하나를 가져옵니다. **한 칸에 묶인 타일과 동물은 함께** 가져와야 해요. 지금은 강을 늘리고 싶으니 **강이 있는 타일과 연어**가 묶인 쌍을 골라 보세요.",
      cells: home(),
      market: [pair([V, S], [EAGLE, BEAR], DEER), pair([R, T], [SALMON, FOX], SALMON), pair([F, T], [DEER, BEAR], FOX), pair([S], [FOX], BEAR)],
      can: ["pick"],
      check: (s) => (s.pick < 0 ? null : s.pick === 1 ? yes("맞아요! 파란 부분이 강, 노란 부분이 툰드라입니다. 이제 이 타일을 땅에 이어 붙여 볼게요.") : no("그 쌍도 가져올 수 있지만, 지금은 파란 강 타일 옆에 연어가 있는 쌍을 찾아보세요.")),
      solve: (s) => (s.pick = 1),
    },
    {
      ch: 0,
      h: "② 타일 놓고 돌리기",
      d: "점선 자리를 누르면 타일이 놓이고, **타일이나 화살표를 누르면 돌아갑니다**. 지형이 달라도 어디든 붙일 수 있지만, **같은 지형끼리 변이 맞닿으면** 한 구역으로 이어져요. **강을 3칸**으로 이어 보세요.",
      cells: home(),
      hand: { t: tile([R, T], [SALMON, FOX]), a: SALMON },
      can: ["place"],
      watch: { h: R },
      check(s) {
        if (!s.at) return null;
        const n = longest(s.all, R);
        if (n >= 3) return yes("강이 3칸으로 이어졌어요! 끝날 때 지형마다 가장 긴 구역을 재서 1칸에 1점을 받습니다.");
        const could = [0, 1, 2, 3, 4, 5].some((rot) => longest([...s.cells, { ...s.t, ...s.at, rot, animal: -1, mark: -1 }], R) >= 3);
        return no(could ? "자리는 좋아요. 파란 변끼리 맞닿도록 타일을 돌려 보세요." : "이 자리는 강과 닿지 않아요. 파란 변 바로 옆의 점선 자리를 눌러 보세요.");
      },
      solve(s) {
        s.at = { q: -2, r: 2 };
        s.rot = 1;
      },
    },
    {
      ch: 0,
      h: "③ 동물 불러들이기",
      d: "이제 함께 가져온 연어를 놓습니다. **빛나는 타일**이 연어가 살 수 있는 빈자리예요. 방금 놓은 타일이 아니어도 됩니다. 지금 점수 카드에서 연어는 **길게 이어질수록** 점수가 커요. **5점**을 만들어 보세요.",
      cells: home([cell(-2, 2, [R, T], [SALMON, FOX], 1)], SALMON),
      cards: [0, 0, 0, 0, 0],
      hand: { a: SALMON },
      watch: { a: SALMON },
      can: ["settle"],
      check: (s) => (s.settle === null ? null : points(s.all, SALMON) >= 5 ? yes("연어 두 마리가 이어져 5점! 동물은 한 번 놓으면 옮길 수 없으니 자리를 잘 골라야 해요.") : no("여기도 놓을 수는 있어요. 하지만 떨어진 연어는 2점씩, 모두 4점입니다. 다른 연어 옆자리를 눌러 보세요.")),
      solve: (s) => (s.settle = 1),
    },
    {
      ch: 0,
      h: "눈꽃 ❄ 얻기",
      d: "한 가지 지형으로 된 타일은 **보금자리 타일**입니다. 살 수 있는 동물이 하나뿐인 대신, 그 동물을 놓으면 **눈꽃을 1개** 받아요. 불곰을 놓아 **눈꽃을 얻어** 보세요.",
      cells: home([cell(1, 0, [R, V], [BEAR, EAGLE], 3)], SALMON),
      hand: { a: BEAR },
      nature: 0,
      can: ["settle"],
      check: (s) => (s.settle === null ? null : K.isKey(s.all[Number(s.settle)]) ? yes("눈꽃 +1! 끝까지 남기면 1개에 1점이고, 쓰면 더 좋은 수를 만들 수 있어요.") : no("불곰은 여기도 살 수 있지만 눈꽃은 없어요. 눈꽃 표시가 붙은 침엽수림 타일을 눌러 보세요.")),
      solve: (s) => (s.settle = 0),
    },
    {
      ch: 0,
      h: "눈꽃 쓰기: 따로 고르기",
      d: "눈꽃 1개를 쓰면 **타일과 동물을 서로 다른 쌍에서** 고를 수 있어요. **‘따로 고르기’**를 누른 다음, **첫 번째 타일**과 **네 번째 동물(연어)**을 골라 보세요.",
      cells: home([], SALMON),
      market: [pair([R, F], [SALMON, BEAR], EAGLE), pair([V, T], [EAGLE, FOX], FOX), pair([S, V], [DEER, FOX], DEER), pair([T], [DEER], SALMON)],
      nature: 1,
      can: ["split"],
      check(s) {
        if (!s.split) return s.pick >= 0 ? no("그냥 누르면 묶인 쌍이 함께 골라져요. 먼저 ‘따로 고르기’를 켜 보세요.") : null;
        if (s.pick < 0 || s.pick2 < 0) return no("좋아요. 이제 첫 번째 타일과 네 번째 동물을 하나씩 누르세요.");
        return s.pick === 0 && s.pick2 === 3 ? yes("강 타일과 연어를 함께 얻었어요. 딱 맞는 조각이 필요할 때 아끼지 말고 쓰세요.") : no("첫 번째 타일(강·침엽수림)과 네 번째 동물(연어)을 골라 보세요.");
      },
      solve: (s) => Object.assign(s, { split: true, pick: 0, pick2: 3 }),
    },
    {
      ch: 0,
      h: "같은 동물이 셋이면 바꿀 수 있어요",
      d: "시장에 **같은 동물이 셋**이면, 원할 때 한 번 공짜로 새로 뽑을 수 있습니다. 넷이 모두 같으면 자동으로 바뀌어요. **‘같은 셋 바꾸기’**를 눌러 보세요. 눈꽃 1개로 아무 동물이나 원하는 만큼 바꾸는 방법도 있습니다.",
      cells: home([], SALMON),
      market: [pair([R, F], [SALMON, BEAR], FOX), pair([V, T], [EAGLE, FOX], FOX), pair([S, V], [DEER, FOX], DEER), pair([T], [DEER], FOX)],
      can: ["wipe"],
      check: (s) => (s.wiped ? yes("여우 셋이 가방으로 돌아가고 새 동물 셋이 나왔어요. 이제 이 중에서 고르면 됩니다.") : null),
      solve: (s) => wipe(s),
    },
    {
      ch: 0,
      h: "한 차례를 통째로!",
      d: "이제 혼자 해 볼까요? **쌍을 고르고 → 타일을 놓고 돌리고 → 동물을 놓은 다음 → 확정**을 누르세요. 확정 버튼에 얻을 점수가 미리 보입니다. 점수가 가장 큰 수를 찾아보세요.",
      cells: home([cell(-2, 2, [R, T], [SALMON, FOX], 1), cell(1, 0, [R, V], [BEAR, EAGLE], 3)], SALMON),
      cards: [0, 0, 0, 0, 0],
      market: [pair([R, T], [SALMON, DEER], SALMON), pair([F, V], [BEAR, EAGLE], BEAR), pair([T, S], [DEER, FOX], FOX), pair([V], [EAGLE], EAGLE)],
      can: ["pick", "place", "settle", "confirm"],
      check: judge,
      solve: showBest,
    },
    // ---------------- 동물 점수 ----------------
    puzzle(
      BEAR,
      "🐻 불곰: 딱 둘씩",
      "동물마다 **점수 카드**가 한 장씩 놓이고, 게임마다 카드가 바뀌어요. 여기서는 첫 게임용 A 카드를 연습합니다. 불곰은 **정확히 둘이 붙은 쌍**이 많을수록 좋고, 셋이 붙으면 그 무리는 0점이에요. **11점**을 만들어 보세요.",
      ["B B . b", " b . . B", ". b . ."],
      11,
      "두 쌍이 되어 11점! 쌍이 늘수록 한 쌍의 값도 커집니다 (4 → 11 → 19 → 27점).",
      (n) => (n === 0 ? "앗, 셋이 붙어 버려서 쌍이 깨졌어요. 0점! 혼자 있는 불곰을 찾아보세요." : `지금은 ${n}점. 아직 한 쌍뿐이에요. 혼자 있는 불곰 옆에 놓으면 새 쌍이 됩니다.`)
    ),
    puzzle(
      DEER,
      "🦌 순록: 곧게 한 줄로",
      "순록은 **곧은 줄**로 서야 점수가 커요. 줄은 가로와 두 대각선, 세 방향 모두 됩니다. **13점**을 만들어 보세요.",
      ["D D D d", " . d . .", ". . d ."],
      13,
      "네 마리 한 줄, 13점! 한 줄은 4마리까지 쳐 주니 다음 순록은 새 줄을 시작하세요.",
      (n) => `지금은 ${n}점. 줄에서 벗어난 순록은 따로 세요. 셋이 선 줄의 끝을 찾아보세요.`
    ),
    puzzle(
      SALMON,
      "🐟 연어: 갈라지지 않게 길게",
      "연어는 **길게 이어진 줄**이 좋아요. 휘어도 되지만, 한 연어에 **셋 이상이 붙으면** 그 떼는 0점입니다. **12점**을 만들어 보세요.",
      ["S S S s", " s . . .", ". . . s"],
      12,
      "네 마리가 이어져 12점! 일곱 마리까지 이으면 25점이에요.",
      (n) => (n === 0 ? "가운데 연어에 셋이 붙어서 떼 전체가 0점이 됐어요. 줄의 끝에 이어 보세요." : `지금은 ${n}점. 따로 떨어진 연어는 2점뿐이에요. 줄의 끝에 이어 보세요.`)
    ),
    puzzle(
      EAGLE,
      "🦅 참수리: 서로 떨어져서",
      "참수리는 **다른 참수리와 붙지 않은** 마릿수로 점수를 냅니다. 외톨이가 셋이면 8점! **8점**을 만들어 보세요.",
      ["E e . E", " . . . .", ". . e ."],
      8,
      "외톨이 셋, 8점! 여덟 마리까지 늘리면 26점이에요.",
      (n) => `지금은 ${n}점. 붙어 버린 두 마리는 점수가 없어요. 멀찍이 떨어진 자리를 찾아보세요.`
    ),
    puzzle(
      FOX,
      "🦊 여우: 이웃이 다양할수록",
      "여우는 **바로 옆 여섯 칸에 사는 동물이 몇 종류인지** 셉니다. 종류마다 1점, 다른 여우도 한 종류로 쳐요. **4점** 자리를 찾아보세요.",
      ["B D f .", " f S . f", ". E . ."],
      4,
      "불곰·순록·연어·참수리에 둘러싸여 4점! 여우는 다른 동물이 모인 한가운데가 명당이에요.",
      (n) => `지금은 ${n}점. 서로 다른 동물이 가장 많이 모인 자리를 찾아보세요.`
    ),
    {
      ch: 1,
      h: "🌲 지형: 가장 긴 구역 만들기",
      d: "동물만큼 지형도 중요해요. 지형 다섯 가지마다 **가장 긴 구역의 칸 수**가 그대로 점수입니다. 떨어져 있는 침엽수림 둘을 이 타일로 이어 **6칸**을 만들어 보세요.",
      cells: [
        cell(0, 0, [F], [BEAR], 0, BEAR),
        cell(-1, 0, [F, T], [DEER, FOX], 0),
        cell(-1, 1, [F, R], [SALMON, FOX], 0, FOX),
        cell(1, -1, [R, S], [SALMON, EAGLE], 0),
        cell(2, -1, [F, V], [BEAR, EAGLE], 4, EAGLE),
        cell(3, -1, [F, S], [DEER, FOX], 1),
      ],
      hand: { t: tile([F, R], [DEER, SALMON]) },
      watch: { h: F },
      can: ["place"],
      check(s) {
        if (!s.at) return null;
        const n = longest(s.all, F);
        return n >= 6 ? yes("3칸과 2칸이 하나로 이어져 6칸, 6점! 여럿이 할 때는 지형마다 가장 긴 사람이 보너스도 받아요 (2명이면 2점, 3명부터는 3점·둘째 1점).") : no(n > 3 ? `지금 ${n}칸. 두 숲 사이의 빈자리에 놓으면 한꺼번에 이어져요.` : "두 숲 사이 자리에 놓고, 초록 변이 양쪽에 닿게 돌려 보세요.");
      },
      solve(s) {
        s.at = { q: 1, r: 0 };
        s.rot = 1;
      },
    },
    // ---------------- 혼자 하기 ----------------
    {
      ch: 2,
      h: "혼자 할 때의 시장",
      d: "혼자 하면 시장이 **흘러갑니다**. 내가 고른 쌍과 함께 **맨 오른쪽 쌍도 사라지고**, 남은 둘이 오른쪽으로 밀린 뒤 왼쪽에 새 쌍 둘이 나와요. 아무 쌍이나 골라 시장이 어떻게 바뀌는지 보세요.",
      cells: home([], SALMON),
      market: [pair([R, F], [SALMON, BEAR], EAGLE), pair([V, T], [EAGLE, FOX], FOX), pair([S, V], [DEER, FOX], DEER), pair([T], [DEER], SALMON)],
      can: ["flow"],
      check: (s) => (s.flowed ? yes("보셨죠? 마음에 드는 쌍이 오른쪽에 있다면 곧 사라지니 서두르고, 왼쪽에 있다면 한 차례쯤 기다려도 됩니다.") : null),
      solve: (s) => flow(s, 1),
    },
    {
      ch: 2,
      h: "연습: 가장 좋은 수 찾기",
      d: "땅이 조금 커졌어요. 동물 점수와 지형 점수를 함께 보고 **가장 많이 얻는 수**를 찾아 확정해 보세요. 확정하면 가장 좋은 수와 비교해 드립니다.",
      cells: [
        cell(0, 0, [F], [BEAR], 0, BEAR),
        cell(-1, 1, [F, R], [DEER, SALMON, FOX], 1, SALMON),
        cell(0, 1, [R, T], [SALMON, EAGLE, BEAR], 1, SALMON),
        cell(1, 0, [R, V], [BEAR, EAGLE], 3),
        cell(-2, 2, [R, T], [SALMON, FOX], 1),
        cell(1, 1, [T, S], [DEER, FOX], 0, DEER),
        cell(2, 0, [V, T], [DEER, EAGLE], 0),
        cell(-1, 0, [F, S], [FOX, DEER], 5),
        cell(0, 2, [T, S], [EAGLE, FOX], 0, EAGLE),
      ],
      cards: [0, 0, 0, 0, 0],
      market: [pair([S, R], [SALMON, FOX], DEER), pair([V, F], [BEAR, DEER], BEAR), pair([T, R], [DEER, FOX], SALMON), pair([S], [FOX], FOX)],
      can: ["pick", "place", "settle", "confirm"],
      check: judge,
      solve: showBest,
    },
    {
      ch: 2,
      h: "혼자서 어디까지?",
      d: "혼자 하면 20차례 뒤의 총점으로 등급이 정해져요. **60점이면 좋은 출발, 80점이면 노련한 길잡이, 100점이면 캄차카의 주인**입니다. 방 설정에서 **시나리오 35개**에 도전할 수 있고, 이룬 업적은 **탐험 일지**에 남습니다.",
      picture: () =>
        `<div class="kt-ranks">${[["60", "좋은 출발"], ["70", "믿음직한 안내인"], ["80", "노련한 길잡이"], ["90", "뛰어난 탐험가"], ["100", "캄차카의 주인"], ["110", "전설의 탐험가"]].map(([n, t], i) => `<span style="--h:${i}"><b>${n}</b>${t}</span>`).join("")}</div>`,
      can: [],
      check: () => yes("처음에는 ‘첫 게임’ 카드로 한 판, 익숙해지면 ‘기본’이나 시나리오로 넘어가 보세요."),
    },
    // ---------------- 명소 ----------------
    {
      ch: 3,
      h: "명소: 5칸을 이으면 세울 수 있어요",
      d: "확장 규칙입니다. 새로 놓은 타일로 어떤 지형이 **5칸 이상** 이어지면, 그 타일에 **명소**를 세우고 점수 카드 한 장을 가져옵니다. 지형마다 한 번뿐이에요. 타일을 놓아 **온천을 5칸**으로 만들고 명소를 세워 보세요.",
      cells: [
        cell(0, 0, [S], [FOX], 0, FOX),
        cell(1, 0, [S, V], [BEAR, EAGLE], 2, BEAR),
        cell(-1, 1, [S, T], [DEER, FOX], 0, DEER),
        cell(0, 1, [S, R], [SALMON, FOX], 1, SALMON),
        cell(1, 1, [T, R], [EAGLE, DEER], 0, EAGLE),
        cell(2, 0, [V, F], [BEAR, DEER], 0),
      ],
      hand: { t: tile([S, F], [DEER, EAGLE]) },
      watch: { h: S },
      offer: { [S]: [11, 4] },
      can: ["place", "offer"],
      check(s) {
        if (!s.at) return null;
        if (longest(s.all, S) < 5) return no(`지금 온천은 ${longest(s.all, S)}칸이에요. 온천 변끼리 맞닿게 놓고 돌려 보세요.`);
        if (s.mark === null) return no("5칸이 됐어요! 이제 아래에서 명소 카드를 하나 고르세요.");
        return s.mark === 4 ? yes("간헐천을 세웠어요! 온천 구역에 동물이 네 종류나 살고 있으니 4점, 조건 없는 3점보다 낫네요. 다섯 번째 동물이 오면 더 올라요.") : yes("간헐천을 세웠어요! 3점도 좋지만, 온천에 동물 네 종류가 살고 있어서 ‘어울려 사는 땅’이면 4점이었어요.");
      },
      solve(s) {
        s.at = null;
        for (const p of K.spots(s.cells)) for (let rot = 0; rot < 6 && !s.at; rot++) if (longest([...s.cells, { ...s.t, ...p, rot, animal: -1, mark: -1 }], S) >= 5) Object.assign(s, { at: p, rot });
        s.mark = 4;
      },
    },
    {
      ch: 3,
      h: "명소 타일에는 동물이 못 살아요",
      d: "명소가 선 타일은 **동물 자리로 쓸 수 없습니다**. 그래서 좋은 동물 자리를 포기하고 세울지, 다음 기회를 기다릴지 고민하게 돼요. 이번에 가져온 **순록**을 놓을 수 있는 자리를 골라 보세요.",
      cells: [
        cell(0, 0, [S], [FOX], 0, FOX),
        cell(1, 0, [S, V], [BEAR, EAGLE], 2, BEAR),
        cell(-1, 1, [S, T], [DEER, FOX], 0, DEER),
        cell(0, 1, [S, R], [SALMON, FOX], 1, SALMON),
        cell(1, 1, [T, R], [EAGLE, DEER], 0),
        cell(2, 0, [V, F], [BEAR, DEER], 0),
        cell(-1, 0, [S, F], [DEER, EAGLE], 5, -1, S),
      ],
      hand: { a: DEER },
      can: ["settle"],
      check: (s) => (s.settle === null ? null : yes("맞아요. 명소는 한 번 세우면 옮길 수 없으니, 동물이 살기 어려운 타일에 세우는 것도 방법이에요.")),
      solve: (s) => (s.settle = s.homes[0]),
    },
    {
      ch: 3,
      h: "더 즐기는 방법",
      d: "방 설정에서 골라 켤 수 있어요. **확장 타일**은 두 지형 보금자리 타일을 섞고, **확장 포함 카드**는 E~G 카드까지 나옵니다. **빠른 게임**은 받은 5쌍을 차례 사이에 놓아 15차례 만에 끝나요. 이제 준비 끝!",
      picture: () =>
        `<div class="kt-more">${[[1, "침엽수림의 보금자리"], [4, "강을 오르는 연어"]].map(([h, t]) => `<span>${K.icon(`km-m${h}`)}${t}</span>`).join("")}<span>${K.animalIcon(EAGLE)}세 지형 너머</span><span>${K.snow}35가지 시나리오</span></div>`,
      can: [],
      check: () => yes("위쪽 ‘게임 설명’의 동물 점수표에서는 카드 35장을 모두 직접 놓아 보며 익힐 수 있어요."),
    },
  ];

  // ==================== THE STATE OF A STEP ====================
  let idx = 0;
  let step = STEPS[0];
  let s = null;
  let feedback = null;

  function begin(i) {
    idx = i;
    step = STEPS[i];
    s = {
      cells: step.cells || [],
      market: (step.market || []).map((m) => ({ ...m })),
      nature: step.nature || 0,
      t: step.hand ? step.hand.t || null : null,
      a: step.hand && step.hand.a !== undefined ? step.hand.a : -1,
      pick: -1, // slot of the tile, and of the animal when apart
      pick2: -1,
      split: false,
      at: null,
      rot: 0,
      settle: null, // index into all, as a string or number
      mark: null, // landmark card
      looked: null,
      wiped: false,
      flowed: false,
      done: false, // confirmed
    };
    feedback = null;
    update();
    draw();
  }

  const can = (what) => step.can.includes(what);

  // Works out the land with the piece in hand.
  function update() {
    const free = can("pick");
    if (free && s.pick >= 0) {
      s.t = s.market[s.pick].tile;
      s.a = s.market[s.pick].animal;
    }
    const placing = can("place") && s.t && s.at;
    const ghost = placing ? { ...s.t, ...s.at, rot: s.rot, animal: -1, mark: s.mark !== null ? S : -1 } : null;
    let all = ghost ? [...s.cells, ghost] : s.cells;
    s.homes = can("settle") && (ghost || !can("place")) ? K.homesOf(all, s.a) : [];
    s.base = all;
    if (s.settle !== null && s.homes.includes(Number(s.settle))) all = all.map((c, i) => (i === Number(s.settle) ? { ...c, animal: s.a, fresh: true } : c));
    else s.settle = null;
    s.ghost = ghost ? all[all.length - 1] : null;
    s.all = all;
  }

  const total = (cells) => K.score(cells, step.cards || [0, 0, 0, 0, 0], [-1, -1, -1, -1, -1], 0).total;
  const earned = () => total(s.all) - total(s.cells) + (s.settle !== null && K.isKey(s.all[Number(s.settle)]) ? 1 : 0);

  // The best move there is, by trying them all. Turning only matters for the
  // habitats and settling only for the animals, so they are looked up apart.
  function bestMove() {
    let top = null;
    s.market.forEach((m, pick) =>
      K.spots(s.cells).forEach((at) => {
        const lay = (rot) => [...s.cells, { ...m.tile, ...at, rot, animal: -1, mark: -1 }];
        const rot = best([0, 1, 2, 3, 4, 5], (x) => total(lay(x)));
        const all = lay(rot);
        const worth = (i) => total(withAnimal(all, i, m.animal)) + (K.isKey(all[i]) ? 1 : 0);
        const homes = K.homesOf(all, m.animal);
        const settle = homes.length ? best(homes, worth) : null;
        const gain = (settle === null ? total(all) : worth(settle)) - total(s.cells);
        if (!top || gain > top.gain) top = { pick, at, rot, settle, gain };
      })
    );
    return top;
  }

  function judge() {
    if (!s.done) return null;
    const gain = earned();
    const top = bestMove();
    if (gain >= top.gain) return yes(`+${gain}점, 이보다 좋은 수는 없어요! 🎉`);
    if (gain >= top.gain - 2) return yes(`+${gain}점, 좋은 수예요! 가장 좋은 수는 +${top.gain}점이었어요. ‘정답 보기’로 볼 수 있습니다.`);
    return no(`+${gain}점을 얻었어요. +${top.gain}점짜리 수도 있으니 다시 해 볼까요? 다른 쌍을 눌러 보세요.`);
  }
  function showBest() {
    const { pick, at, rot, settle } = bestMove();
    Object.assign(s, { pick, at, rot, settle, done: true });
  }

  function wipe() {
    [EAGLE, SALMON, BEAR].forEach((a, i) => (s.market[[0, 1, 3][i]].animal = a));
    s.wiped = true;
  }
  function flow(_, gone) {
    const left = [0, 1, 2, 3].filter((i) => i !== gone).slice(0, 2);
    s.market = [pair([F, R], [BEAR, SALMON], BEAR), pair([S, T], [FOX, DEER], FOX), ...left.map((i) => s.market[i])];
    s.flowed = true;
  }

  // ==================== CLICKS ====================
  const acts = {
    look: (i) => (s.looked = Number(i)),
    pair(i) {
      if (can("flow")) return !s.flowed && flow(s, Number(i));
      if (!can("pick") && !can("split")) return;
      if (s.split) return;
      Object.assign(s, { pick: Number(i), pick2: -1, settle: null, done: false });
      if (can("place")) s.at = null;
    },
    tile(i) {
      if (!s.split) return acts.pair(i);
      s.pick = Number(i);
    },
    token(i) {
      if (!s.split) return acts.pair(i);
      s.pick2 = Number(i);
    },
    split() {
      s.split = !s.split;
      s.pick = s.pick2 = -1;
    },
    wipe,
    spot(p) {
      if (!can("place") || !s.t) return;
      const [q, r] = p.split(",").map(Number);
      s.at = { q, r };
      s.done = false;
      s.mark = null;
      // The step about turning starts from a rotation that needs work.
      const best = K.bestRotation(s.cells, s.t, s.at);
      s.rot = can("settle") ? best : (best + 3) % 6;
      s.settle = null;
    },
    turn(d) {
      if (!s.at) return;
      s.rot = (s.rot + 6 - Number(d)) % 6;
      s.mark = null;
      s.done = false;
    },
    home(i) {
      s.settle = s.settle !== null && Number(s.settle) === Number(i) ? null : String(i);
      s.done = false;
    },
    mark: (c) => (s.mark = s.mark === Number(c) ? null : Number(c)),
    confirm: () => (s.done = true),
    solve: () => step.solve && step.solve(s),
    again: () => begin(idx),
    chapter: (c) => begin(STEPS.findIndex((x) => x.ch === Number(c))),
    prev: () => idx > 0 && begin(idx - 1),
    next() {
      if (idx < STEPS.length - 1) return begin(idx + 1);
      localStorage.setItem("wbg_kamchatka_learned", "1");
      $("modal-tutorial-km").classList.add("hidden");
    },
  };

  function click(e) {
    const el = e.target.closest("[data-km]");
    if (!el || el.disabled || !acts[el.dataset.km]) return;
    const what = el.dataset.km;
    acts[what](el.dataset.arg);
    if (["prev", "next", "chapter", "again"].includes(what)) return;
    if (STEPS[idx].ch > 0) localStorage.setItem("wbg_kamchatka_learned", "1");
    update();
    const was = feedback && feedback.ok;
    feedback = step.check ? step.check(s) : null;
    if (feedback && feedback.ok && !was) window.SoundFX.score();
    else if (what === "spot") window.SoundFX.clack();
    else window.SoundFX.hold(true);
    draw();
  }

  // ==================== DRAWING ====================
  function draw() {
    const { tileSVG, tokenSVG } = window.KamTable;
    if (!step.can.length) feedback = step.check(s);
    $("kt-chapters").innerHTML = CHAPTERS.map((c, i) => `<button type="button" class="${i === step.ch ? "on" : ""}" data-km="chapter" data-arg="${i}">${i + 1}. ${c}</button>`).join("");
    const mates = STEPS.filter((x) => x.ch === step.ch);
    $("kt-dots").innerHTML = mates.map((x) => `<div class="tut-dot ${STEPS.indexOf(x) < idx ? "done" : x === step ? "active" : ""}"></div>`).join("");
    $("kt-heading").textContent = step.h;
    $("kt-desc").innerHTML = rich(step.d);

    // The land, or a picture.
    const lit = step.watch && step.watch.a !== undefined ? K.animalScore(K.survey(s.all), step.watch.a, 0).groups.reduce((m, g) => m | g.cells, 0) : step.watch ? K.survey(s.all).corridors(step.watch.h)[0] : null;
    $("kt-land").innerHTML = step.picture
      ? step.picture()
      : K.land(s.ghost ? s.all.slice(0, -1) : s.all, {
          ghost: s.ghost,
          spots: can("place") && !!s.t && (s.pick >= 0 || !can("pick")),
          homes: s.homes,
          lit: lit || null,
          look: can("look"),
          settled: s.settle !== null,
          box: K.around(can("place") ? [...s.cells, ...K.spots(s.cells)] : s.cells, can("place") ? 14 : 34),
        });

    // The market, or the piece in hand.
    const m = $("kt-market");
    m.className = `km-market ${s.split ? "split" : ""} ${s.market.length ? "" : "hidden"}`;
    m.style.setProperty("--n", 4);
    m.innerHTML = s.market
      .map(
        (x, i) => `<div class="km-pair ${!s.split && s.pick === i ? "on" : ""}" data-km="pair" data-arg="${i}" role="button" tabindex="0">
          <span class="km-half ${s.split && s.pick === i ? "on" : ""}" data-km="tile" data-arg="${i}">${tileSVG(x.tile)}</span>
          <span class="km-half ${s.split && s.pick2 === i ? "on" : ""}" data-km="token" data-arg="${i}">${tokenSVG(x.animal)}</span></div>`
      )
      .join("");

    const btn = (km, label, { off = false, on = false, cls = "btn-secondary", arg = "" } = {}) => `<button type="button" class="btn btn-sm ${cls} ${on ? "on" : ""}" data-km="${km}" data-arg="${arg}" ${off ? "disabled" : ""}>${label}</button>`;
    const tools = [];
    if (step.hand) {
      tools.push(`<span class="kt-hand">${s.t ? tileSVG(s.t) : ""}${s.a >= 0 ? tokenSVG(s.a) : ""}<small>${s.t ? "놓을 타일" : `놓을 동물: ${ANIMALS[s.a].name}`}</small></span>`);
    }
    if (step.nature !== undefined) tools.push(`<span class="kt-snow">${K.snow}<b>${s.nature + (s.settle !== null && K.isKey(s.all[Number(s.settle)]) ? 1 : 0) - (s.split ? 1 : 0)}</b></span>`);
    if (can("split")) tools.push(btn("split", "❄ 따로 고르기", { on: s.split, cls: s.split ? "btn-secondary" : "btn-secondary km-call" }));
    if (can("wipe")) tools.push(btn("wipe", "같은 셋 바꾸기", { off: s.wiped, cls: s.wiped ? "btn-secondary" : "btn-secondary km-call" }));
    if (can("place")) tools.push(btn("turn", "↺", { off: !s.at, arg: -1 }), btn("turn", "↻", { off: !s.at, arg: 1 }));
    if (can("confirm")) {
      const ready = s.at && (s.settle !== null || !s.homes.length);
      tools.push(btn("confirm", `확정${s.at ? ` +${earned()}점` : ""}`, { off: !ready || s.done, cls: "btn-gold" }));
    }
    $("kt-tools").innerHTML = tools.join("");

    // What is being counted.
    let watch = "";
    if (step.watch && step.watch.a !== undefined) {
      const a = step.watch.a;
      const c = K.cardOf(a, 0);
      watch = `<div class="kt-watch">${K.animalIcon(a)}<div><b>${esc(c.title)}</b>${K.cardTable(c)}</div><strong>${points(s.all, a)}점</strong></div>`;
    } else if (step.watch) {
      const h = step.watch.h;
      watch = `<div class="kt-watch">${K.habitatIcon(h)}<div><b>가장 긴 ${HABITATS[h].name}</b><small>1칸에 1점</small></div><strong>${longest(s.all, h)}칸</strong></div>`;
    }
    if (can("offer")) {
      const open = s.at && longest(s.all, S) >= 5;
      watch += `<div class="km-chips kt-offer ${open ? "" : "shut"}">${step.offer[S].map((c) => {
        const [t, r, b] = K.markCard(S, c);
        return `<button type="button" class="${s.mark === c ? "on" : ""}" data-km="mark" data-arg="${c}" ${open ? "" : "disabled"}><b>${esc(t)}</b><small>${esc(r)}</small><i>${esc(b)}</i></button>`;
      }).join("")}</div>`;
    }
    $("kt-watch").innerHTML = watch;

    const fb = $("kt-feedback");
    fb.className = `kt-feedback ${feedback ? (feedback.ok ? "good" : "hint") : ""}`;
    fb.innerHTML = feedback ? `${feedback.ok ? "✅" : "💬"} ${esc(feedback.msg)}` : "";
    $("kt-prev").disabled = idx === 0;
    $("kt-solve").classList.toggle("invisible", !step.solve || !!(feedback && feedback.ok));
    const last = idx === STEPS.length - 1;
    const next = $("kt-next");
    next.textContent = last ? "튜토리얼 끝내기" : feedback && feedback.ok ? (STEPS[idx + 1].ch !== step.ch ? "다음 장 →" : "다음 →") : "건너뛰기 →";
    next.className = `btn ${feedback && feedback.ok ? "btn-primary" : "btn-ghost-dark"}`;
  }

  function open() {
    $("modal-tutorial-km").classList.remove("hidden");
    begin(0);
  }

  document.addEventListener("DOMContentLoaded", () => {
    $("modal-tutorial-km").addEventListener("click", click);
    document.addEventListener("keydown", (e) => {
      if ($("modal-tutorial-km").classList.contains("hidden") || e.code !== "KeyR" || e.ctrlKey || e.metaKey) return;
      const b = $("kt-tools").querySelector(`[data-km="turn"][data-arg="${e.shiftKey ? -1 : 1}"]`);
      if (b) b.click();
    });
  });

  window.KamTutorial = { open, steps: STEPS, begin, get state() { return s; }, get feedback() { return feedback; } };
})();
