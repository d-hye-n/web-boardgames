// 캄차카 (kamchatka): names and scoring cards, the score of a landscape, and
// the drawings. Shared by the table (kamchatka.js) and the interactive
// tutorial (kamchatka-tutorial.js).
//
// A land is a list of tiles as the server sends them:
//   { q, r, rot, habs, animals, animal, mark }
// in axial coordinates, animal and mark -1 when absent. The points must match
// internal/game/kamchatka/score.go; web_test.go there compares the two.
(function () {
  const { esc } = window.WBGUtil;

  const HABITATS = [
    { name: "화산", mark: "분화구", color: "#8b8799", dark: "#5d5a6d" },
    { name: "침엽수림", mark: "거목", color: "#3f8067", dark: "#28594a" },
    { name: "툰드라", mark: "돌탑", color: "#dcb866", dark: "#a98434" },
    { name: "온천", mark: "간헐천", color: "#7fd0bd", dark: "#3f9585" },
    { name: "강", mark: "폭포", color: "#4c97d8", dark: "#2c659f" },
  ];
  const ANIMALS = [
    { name: "불곰", color: "#7a4b31" },
    { name: "순록", color: "#b08d57" },
    { name: "연어", color: "#e0526e" },
    { name: "참수리", color: "#3d86c6" },
    { name: "여우", color: "#ee8a2d" },
  ];
  const [BEAR, DEER, SALMON, EAGLE, FOX] = [0, 1, 2, 3, 4];

  // ==================== SCORING CARDS ====================
  // [title, rule, table, example]. In a table each entry is "label:points".
  // Examples are drawn like the landscapes in the Go tests: one leading space
  // is half a tile, B D S E F are animals, "." an empty tile, "-" no tile.
  const CARDS = [
    [
      ["짝꿍 불곰", "딱 둘씩 붙은 불곰 쌍이 많을수록 큰 점수. 셋 이상 붙으면 점수가 없습니다.", "1쌍:4 2쌍:11 3쌍:19 4쌍:27", ["B B . B", " . . B ."]],
      ["불곰 가족", "정확히 셋이 붙은 무리마다 10점. 모양은 상관없습니다.", "3마리:10", ["B B . .", " B . B ."]],
      ["크고 작은 무리", "1·2·3마리 무리마다 점수. 세 크기가 다 있으면 보너스 3점.", "1마리:2 2마리:5 3마리:8 전부:+3", ["B . B B", " . . . .", "B B B . ."]],
      ["북적이는 불곰", "2·3·4마리 무리마다 점수. 혼자이거나 다섯 이상이면 0점.", "2마리:5 3마리:8 4마리:13", ["B B . B", " B B . B"]],
      ["가장자리의 불곰", "다른 불곰과 떨어져 있고, 옆에 빈자리(타일이 없는 곳)가 있는 불곰마다 3점.", "1마리:3", ["B . B", " . . .", "- B . ."]],
      ["야생의 왕", "셋 이상 붙은 무리가 나머지 네 동물 모두와 맞닿아 있으면 12점.", "무리:12", ["S B B F", " D B E ."]],
      ["숲의 짝꿍", "딱 둘씩 붙은 불곰 쌍. 둘 중 하나는 침엽수림 타일에 있어야 합니다.", "1쌍:5 2쌍:12 3쌍:20 4쌍:29", ["B B . B", " . . B ."], 1],
    ],
    [
      ["줄지은 순록", "곧게 한 줄로 선 순록. 한 마리는 한 줄에만 셉니다.", "1마리:2 2마리:5 3마리:9 4마리:13", ["D D D D", " . . D .", "- - D . ."]],
      ["대형을 갖춘 순록", "그림과 같은 모양(하나·둘·세모·마름모)마다 점수. 한 마리는 한 모양에만 셉니다.", "1마리:2 2마리:5 세모:9 마름모:13", ["D D . D", " D D . ."]],
      ["순록 떼", "붙어 있는 무리마다, 클수록 큰 점수. 모양은 상관없습니다.", "1:2 2:4 3:7 4:10 5:14 6:18 7:23 8+:28", ["D D . D", " D . D ."]],
      ["둥글게 선 순록", "한 칸을 둘러싸는 고리 모양. 이어진 만큼 점수, 여섯이 다 돌면 21점.", "1:2 2:5 3:8 4:12 5:16 6:21", [" D D", "D . D", " . ."]],
      ["반달 대형", "셋이 고리의 절반을 이루는 모양이 많을수록 큰 점수. 한 마리는 한 번만 셉니다.", "1개:10 2개:21 3개+:33", [" D D", ". . D", " . ."]],
      ["조용한 무리", "세모로 붙은 셋마다 13점. 그 무리와 맞닿은 동물 하나마다 1점씩 깎입니다.", "세모:13 이웃:−1", [" D S", "D D .", " E . ."]],
      ["툰드라 대형", "대형을 갖춘 순록과 같은 모양이지만, 하나는 툰드라 타일에 있어야 합니다.", "1마리:3 2마리:6 세모:10 마름모:14", ["D D . D", " D D . ."], 2],
    ],
    [
      ["긴 연어 떼", "길게 이어진 연어 줄마다 점수. 연어 한 마리에 연어가 셋 이상 붙으면 그 떼는 0점입니다.", "1:2 2:5 3:8 4:12 5:16 6:20 7+:25", ["S S S .", " . . S S"]],
      ["중간 연어 떼", "줄마다 점수, 다섯 마리부터는 같습니다. 한 연어에 셋 이상 붙으면 0점.", "1:2 2:4 3:9 4:11 5+:17", ["S S . .", " . S S S"]],
      ["셋부터 연어 떼", "세 마리 이상 이어져야 점수가 납니다. 한 연어에 셋 이상 붙으면 0점.", "3:10 4:12 5+:15", ["S S S .", " . . S ."]],
      ["손님 많은 연어 떼", "세 마리 이상인 줄마다 연어 1마리에 1점, 맞닿은 다른 동물 1마리에 1점.", "연어:1 이웃:1", ["B . F .", " S S S E"]],
      ["지그재그 연어 떼", "한 번씩 번갈아 꺾이는 지그재그 줄만 점수가 납니다.", "1:2 2:5 3:9 4:13 5:17 6+:21", ["- . S S", " S S . ."]],
      ["곰이 노리는 연어", "줄마다 점수에, 맞닿은 불곰 한 마리마다 1점을 더합니다.", "1:1 2:3 3:7 4:10 5:13 6:17 7+:22 불곰:+1", ["B . B .", " S S S ."]],
      ["강을 오르는 연어", "줄마다 점수에, 강 타일에 있는 연어마다 1점을 더합니다.", "1:2 2:4 3:7 4:10 5+:14 강:+1", ["S S . .", " . S . ."], 4],
    ],
    [
      ["외톨이 참수리", "다른 참수리와 붙어 있지 않은 참수리가 많을수록 큰 점수.", "1:2 2:5 3:8 4:11 5:14 6:18 7:22 8+:26", ["E . E", " . . .", "- E . ."]],
      ["마주 보는 외톨이", "붙어 있지 않으면서, 곧은 줄 위로 다른 참수리가 보이는 참수리만 셉니다.", "2:5 3:9 4:12 5:16 6:20 7:24 8+:28", ["E . . E", " . . . ."]],
      ["엇갈리는 시선", "곧은 줄로 마주 보는 두 참수리 사이의 선 하나마다 3점. 옆에 붙은 건 치지 않습니다.", "선:3", ["E . . E", " . . . .", "- . E . ."]],
      ["사냥터를 사이에", "마주 보는 참수리 두 마리씩 짝지어, 사이에 있는 동물 종류가 많을수록 큰 점수.", "1종:4 2종:7 3종+:9", ["E B S E", " . . . ."]],
      ["단둘이 마주 보기", "서로에게만 보이는 참수리 한 쌍마다 7점. 셋째 참수리까지 보이면 0점.", "쌍:7", ["E . . E", " . . . ."]],
      ["여우를 노리는 눈", "곧은 줄로 여우가 보이는 참수리가 많을수록 큰 점수. 바로 옆의 여우는 치지 않습니다.", "1:2 2:5 3:8 4:10 5:16 6:18 7+:25", ["E . F . E"]],
      ["세 지형 너머", "마주 보는 두 참수리 사이에 지형이 세 종류 이상이면 한 쌍. 한 마리는 한 쌍에만 셉니다.", "1쌍:7 2쌍:14 3쌍:22 4쌍+:30", null],
    ],
    [
      ["발 넓은 여우", "여우마다, 옆에 있는 동물 종류 수만큼 점수. 다른 여우도 칩니다.", "1종:1 2종:2 3종:3 4종:4 5종:5", [" B D", "S F E", " . ."]],
      ["쌍쌍 이웃", "여우마다, 옆에 두 마리 이상 있는 동물 종류 수. 여우는 치지 않습니다.", "1종:3 2종:5 3종:7", [" B B", "S F S", " . ."]],
      ["한 우물 여우", "여우마다, 옆에 가장 많이 있는 한 동물의 수만큼 점수. 여우는 치지 않습니다.", "1:1 2:2 3:3 4:4 5:5 6:6", [" S S", "S F .", " B ."]],
      ["여우 부부", "붙어 있는 여우 두 마리를 한 쌍으로, 둘레에 두 마리 이상 있는 동물 종류 수.", "1종:5 2종:7 3종:9 4종:11", [" S S .", "B F F B", " . . ."]],
      ["한가운데 여우", "여우마다, 둘레 여섯 칸이 모두 동물이면 4점, 네다섯 칸이면 2점.", "4-5칸:2 6칸:4", [" B S", "S F E", " D D"]],
      ["단출한 이웃", "옆에 있는 동물이 정확히 두 종류인 여우마다 4점. 다른 여우도 한 종류로 칩니다.", "2종만:4", [" B B", ". F S", " . ."]],
      ["여러 땅의 여우", "여우마다, 여우 타일과 변이 맞닿은 지형의 종류 수만큼 점수. 동물은 상관없습니다.", "1종:1 2종:2 3종:3 4종:4 5종:5", null],
    ],
  ];
  const FAMILY = ["쉬운 카드", "다섯 동물 모두 똑같이, 붙어 있는 무리의 크기로 점수를 냅니다.", "1마리:2 2마리:5 3마리+:9", ["S S . F", " S . E E"]];
  const MIDDLE = ["중간 카드", "다섯 동물 모두 똑같이, 무리가 둘 이상 붙어야 점수가 납니다.", "2마리:5 3마리:8 4마리+:12", ["S S . F", " S . E E"]];
  const cardOf = (animal, card) => {
    const [title, rule, table, example, hab = 4] = card === 7 ? FAMILY : card === 8 ? MIDDLE : CARDS[animal][card];
    return { title, rule, table: table.split(" ").map((x) => x.split(":")), example, hab, letter: card < 7 ? "ABCDEFG"[card] : "" };
  };

  // Which animals the landmark cards A to C count on each habitat; D counts
  // the other two.
  const MARK_ANIMALS = [
    [3, 0, 1, 4, 2],
    [0, 1, 4, 2, 3],
    [1, 4, 2, 0, 3],
    [4, 2, 3, 0, 1],
    [2, 3, 0, 1, 4],
  ];
  // [title, rule, badge] of a landmark card.
  function markCard(h, card) {
    const hab = HABITATS[h].name;
    const who = MARK_ANIMALS[h].map((a) => ANIMALS[a].name);
    if (card < 3) return [`${hab}의 ${who[card]}`, `${hab} 타일에 있는 ${who[card]} 1마리에 1점`, "1점씩"];
    return [
      [`${who[3]}와 ${who[4]}`.replace("곰와", "곰과").replace("록와", "록과"), `${hab} 타일에 있는 ${who[3]}·${who[4]} 1마리에 1점`, "1점씩"],
      ["어울려 사는 땅", `가장 긴 ${hab}에 사는 동물 1종류에 1점`, "1점씩"],
      ["북적이는 보금자리", `동물이 들어온 ${hab} 보금자리 타일 2개마다 3점`, "3점씩"],
      ["흩어진 땅", `${hab} 구역 1개에 1점 (한 칸짜리도)`, "1점씩"],
      ["넉넉한 땅", `두 칸 이상인 ${hab} 구역 1개에 2점`, "2점씩"],
      ["두 땅을 하나로", `가장 긴 ${hab} 구역 둘을 이어진 것으로 칩니다`, "합치기"],
      ["더 넓은 땅", `가장 긴 ${hab} 구역을 2칸 더 긴 것으로 칩니다`, "+2칸"],
      ["한데 모인 땅", `6점에서 ${hab} 구역 1개마다 1점씩 뺍니다`, "6점−"],
      ["이름난 명소", "조건 없이 3점", "3점"],
      ["나란한 이웃", `${hab} 타일에 있는 같은 동물 2마리마다 1점`, "1점씩"],
      ["광활한 땅", `가장 긴 ${hab} 구역 5칸 1점 · 6-7칸 2점 · 8-9칸 3점 · 10-11칸 4점 · 12칸부터 5점`, "1-5점"],
      [
        ["따뜻한 분화구", "분화구와 맞닿은 동물 1마리에 1점", "1점씩"],
        ["숲의 선물", "세우는 즉시 눈꽃 3개를 받습니다", "❄ +3"],
        ["빈틈없는 툰드라", "4점에서 동물이 없는 툰드라 타일 1개마다 1점씩 뺍니다 (명소 타일은 빼고)", "4점−"],
        ["풍요로운 온천", "조건 없이 4점", "4점"],
        ["굽이치는 강", "강 타일 3개마다 1점 (이어지지 않아도)", "1점씩"],
      ][h],
    ][card - 3];
  }

  // ==================== GEOMETRY ====================
  // Edges and directions count anticlockwise from the east.
  const DQ = [1, 1, 0, -1, -1, 0];
  const DR = [0, -1, -1, 0, 1, 1];
  const mod6 = (n) => ((n % 6) + 6) % 6;
  const edge = (t, d) => t.habs[Math.floor((mod6(d - t.rot) * t.habs.length) / 6)];
  const at = (q, r) => q * 100 + r;
  const isKey = (t) => t.animals.length === 1;

  // Sets of tiles are bit masks, as on the server; there are 24 at most.
  const bits = (m) => {
    const out = [];
    for (let i = 0; m; i++, m >>>= 1) if (m & 1) out.push(i);
    return out;
  };
  const size = (m) => {
    let n = 0;
    for (; m; m &= m - 1) n++;
    return n;
  };

  function survey(cells) {
    const index = new Map(cells.map((c, i) => [at(c.q, c.r), i]));
    const near = [];
    const link = HABITATS.map(() => cells.map(() => 0));
    const has = HABITATS.map(() => 0);
    const on = ANIMALS.map(() => 0);
    let keys = 0;
    cells.forEach((c, i) => {
      near[i] = 0;
      for (let d = 0; d < 6; d++) {
        const j = index.get(at(c.q + DQ[d], c.r + DR[d]));
        if (j === undefined) continue;
        near[i] |= 1 << j;
        const h = edge(c, d);
        if (h === edge(cells[j], d + 3)) link[h][i] |= 1 << j;
      }
      c.habs.forEach((h) => (has[h] |= 1 << i));
      if (c.animal >= 0) on[c.animal] |= 1 << i;
      if (isKey(c)) keys |= 1 << i;
    });
    const L = { cells, index, near, link, has, on, keys, taken: on.reduce((a, b) => a | b, 0) };
    L.flood = (start, within, via = near) => {
      let out = 1 << start;
      const todo = [start];
      while (todo.length) {
        const add = via[todo.pop()] & within & ~out;
        out |= add;
        todo.push(...bits(add));
      }
      return out;
    };
    L.groups = (within, via) => {
      const out = [];
      for (let left = within; left; ) {
        const g = L.flood(bits(left)[0], within, via);
        left &= ~g;
        out.push(g);
      }
      return out;
    };
    L.around = (g) => bits(g).reduce((m, i) => m | near[i], 0) & ~g;
    L.walk = (i, d, within) => {
      const c = cells[i];
      const j = index.get(at(c.q + DQ[mod6(d)], c.r + DR[mod6(d)]));
      return j !== undefined && within & (1 << j) ? j : -1;
    };
    // The tiles between two cells on a line, or null.
    L.between = (i, j) => {
      const q = cells[j].q - cells[i].q;
      const r = cells[j].r - cells[i].r;
      const n = Math.max(Math.abs(q), Math.abs(r));
      if (!n || !(q === 0 || r === 0 || q === -r)) return null;
      let m = 0;
      for (let k = 1; k < n; k++) {
        const x = index.get(at(cells[i].q + (q / n) * k, cells[i].r + (r / n) * k));
        if (x !== undefined) m |= 1 << x;
      }
      return m;
    };
    L.corridors = (h) => L.groups(has[h], link[h]).sort((a, b) => size(b) - size(a));
    return L;
  }

  // ==================== SCORING ====================
  const pay = (n, ...table) => (n > 0 ? table[Math.min(n, table.length) - 1] : 0);
  const exact = (n, ...table) => (n > table.length ? 0 : pay(n, ...table));

  // The most valuable way to split a set into pieces that share no cells.
  function packing(within, pieces) {
    const memo = new Map([[0, { worth: 0, take: [] }]]);
    const best = (left) => {
      if (memo.has(left)) return memo.get(left);
      const low = left & -left;
      let top = best(left & ~low);
      for (const p of pieces) {
        if (p.cells & low && !(p.cells & ~left)) {
          const rest = best(left & ~p.cells);
          if (rest.worth + p.worth > top.worth) top = { worth: rest.worth + p.worth, take: [p, ...rest.take] };
        }
      }
      memo.set(left, top);
      return top;
    };
    return best(within);
  }

  // Points of one animal under a card, with the groups that bring them:
  // { points, groups: [{ cells, worth }] }. worth is null where a table counts
  // the groups together.
  function animalScore(L, a, card) {
    const mine = L.on[a];
    const groups = [];
    const add = (cells, worth) => cells && worth !== 0 && groups.push({ cells, worth });
    const sum = () => ({ points: groups.reduce((n, g) => n + g.worth, 0), groups });
    const counted = (...table) => ({ points: pay(groups.length, ...table), groups });
    if (!mine) return { points: 0, groups };
    const parts = L.groups(mine);
    if (card >= 7) {
      parts.forEach((g) => add(g, card === 7 ? pay(size(g), 2, 5, 9) : pay(size(g), 0, 5, 8, 12)));
      return sum();
    }
    const near = L.near;
    const others = L.taken;
    const kindsIn = (m, skip = -1) => L.on.filter((x, o) => o !== skip && x & m).length;

    if (a === BEAR) {
      if (card === 0 || card === 6) {
        parts.forEach((g) => size(g) === 2 && (card === 0 || g & L.has[1]) && add(g, null));
        return card === 0 ? counted(4, 11, 19, 27) : counted(5, 12, 20, 29);
      }
      parts.forEach((g) => {
        const n = size(g);
        if (card === 1) add(g, n === 3 ? 10 : 0);
        if (card === 2) add(g, exact(n, 2, 5, 8));
        if (card === 3) add(g, exact(n, 0, 5, 8, 13));
        if (card === 4) add(g, n === 1 && size(near[bits(g)[0]]) < 6 ? 3 : 0);
        if (card === 5) add(g, n >= 3 && kindsIn(L.around(g)) === 4 ? 12 : 0);
      });
      const out = sum();
      if (card === 2 && [1, 2, 3].every((n) => parts.some((g) => size(g) === n))) out.points += 3;
      return out;
    }

    if (a === DEER) {
      if (card === 2) {
        parts.forEach((g) => add(g, pay(size(g), 2, 4, 7, 10, 14, 18, 23, 28)));
        return sum();
      }
      const triangles = (i, g) => {
        const j = L.walk(i, 0, g);
        if (j < 0) return [];
        return [1, 5].map((d) => L.walk(i, d, g)).filter((k) => k >= 0).map((k) => (1 << i) | (1 << j) | (1 << k));
      };
      parts.forEach((g) => {
        const pieces = [];
        const piece = (cells, worth) => worth > 0 && pieces.push({ cells, worth });
        bits(g).forEach((i) => {
          const one = 1 << i;
          if (card === 0) {
            piece(one, 2);
            for (let d = 0; d < 3; d++) {
              for (let n = 2, line = one, x = i; n <= 4 && (x = L.walk(x, d, g)) >= 0; n++) piece((line |= 1 << x), pay(n, 2, 5, 9, 13));
            }
          } else if (card === 1 || card === 6) {
            const worth = (m, n) => (card === 1 ? pay(n, 2, 5, 9, 13) : m & L.has[2] ? pay(n, 3, 6, 10, 14) : 0);
            piece(one, worth(one, 1));
            for (let d = 0; d < 3; d++) {
              const j = L.walk(i, d, g);
              if (j < 0) continue;
              const two = one | (1 << j);
              piece(two, worth(two, 2));
              const k = L.walk(i, d + 1, g);
              const l = L.walk(j, d + 1, g);
              if (k >= 0 && l >= 0) piece(two | (1 << k) | (1 << l), worth(two | (1 << k) | (1 << l), 4));
            }
            triangles(i, g).forEach((m) => piece(m, worth(m, 3)));
          } else if (card === 3 || card === 4) {
            if (card === 3) piece(one, 2);
            for (let d = 0; d < 6; d++) {
              for (let n = 2, arc = one, x = i; n <= 6 && (x = L.walk(x, d + n - 2, g)) >= 0; n++) {
                arc |= 1 << x;
                if (card === 3) piece(arc, pay(n, 2, 5, 8, 12, 16, 21));
                else if (n === 3) piece(arc, 1);
              }
            }
          } else triangles(i, g).forEach((m) => piece(m, 13 - size(L.around(m) & others)));
        });
        packing(g, pieces).take.forEach((p) => add(p.cells, card === 4 ? null : p.worth));
      });
      return card === 4 ? counted(10, 21, 33) : sum();
    }

    if (a === SALMON) {
      const dir = (i, j) => [0, 1, 2, 3, 4, 5].find((d) => L.walk(i, d, 1 << j) === j);
      const zigzag = (run) => {
        if (size(run) < 3) return true;
        let x = bits(run).find((i) => size(near[i] & run) === 1);
        if (x === undefined) return false;
        const turns = [];
        for (let seen = 1 << x; seen !== run; ) {
          const [j] = bits(near[x] & run & ~seen);
          turns.push(dir(x, j));
          seen |= 1 << j;
          x = j;
        }
        return turns.every((d, i) => (i === 0 ? true : i === 1 ? [1, 5].includes(mod6(d - turns[0])) : d === turns[i - 2]));
      };
      parts.forEach((g) => {
        if (bits(g).some((i) => size(near[i] & g) > 2)) return;
        const n = size(g);
        if (card === 0) add(g, pay(n, 2, 5, 8, 12, 16, 20, 25));
        if (card === 1) add(g, pay(n, 2, 4, 9, 11, 17));
        if (card === 2) add(g, pay(n, 0, 0, 10, 12, 15));
        if (card === 3) add(g, n >= 3 ? n + size(L.around(g) & others) : 0);
        if (card === 4) add(g, zigzag(g) ? pay(n, 2, 5, 9, 13, 17, 21) : 0);
        if (card === 5) add(g, pay(n, 1, 3, 7, 10, 13, 17, 22) + size(L.around(g) & L.on[BEAR]));
        if (card === 6) add(g, pay(n, 2, 4, 7, 10, 14) + size(g & L.has[4]));
      });
      return sum();
    }

    if (a === EAGLE) {
      const all = bits(mine);
      if (card === 0) {
        all.forEach((i) => !(near[i] & mine) && add(1 << i, null));
        return counted(2, 5, 8, 11, 14, 18, 22, 26);
      }
      if (card === 5) {
        const stop = mine | L.on[FOX];
        all.forEach((i) => {
          const seen = bits(L.on[FOX] & ~near[i]).some((j) => {
            const mid = L.between(i, j);
            return mid !== null && !(mid & stop);
          });
          if (seen) add(1 << i, null);
        });
        return counted(2, 5, 8, 10, 16, 18, 25);
      }
      const sees = {};
      const lines = [];
      all.forEach((i) => (sees[i] = 0));
      all.forEach((i, x) =>
        all.slice(x + 1).forEach((j) => {
          const mid = near[i] & (1 << j) ? null : L.between(i, j);
          if (mid === null || mid & mine) return;
          sees[i] |= 1 << j;
          sees[j] |= 1 << i;
          lines.push({ cells: (1 << i) | (1 << j), mid });
        })
      );
      if (card === 1) {
        all.forEach((i) => sees[i] && !(near[i] & mine) && add(1 << i, null));
        return counted(0, 5, 9, 12, 16, 20, 24, 28);
      }
      if (card === 2) lines.forEach((l) => add(l.cells, 3));
      if (card === 3) packing(mine, lines.map((l) => ({ cells: l.cells, worth: pay(kindsIn(l.mid, EAGLE), 4, 7, 9) })).filter((p) => p.worth)).take.forEach((p) => add(p.cells, p.worth));
      if (card === 4) lines.forEach((l) => bits(l.cells).every((i) => size(sees[i]) === 1) && add(l.cells, 7));
      if (card === 6) {
        const wide = lines.filter((l) => L.has.filter((m) => m & l.mid).length >= 3);
        packing(mine, wide.map((l) => ({ cells: l.cells, worth: 1 }))).take.forEach((p) => add(p.cells, null));
        return counted(7, 14, 22, 30);
      }
      return sum();
    }

    // Foxes.
    const pairs = (m) => L.on.filter((x, o) => o !== FOX && size(x & m) >= 2).length;
    if (card === 3) {
      const pieces = [];
      bits(mine).forEach((i) =>
        bits(near[i] & mine).forEach((j) => {
          if (j < i) return;
          const pair = (1 << i) | (1 << j);
          const worth = pay(pairs(L.around(pair)), 5, 7, 9, 11);
          if (worth) pieces.push({ cells: pair, worth });
        })
      );
      packing(mine, pieces).take.forEach((p) => add(p.cells, p.worth));
      return sum();
    }
    bits(mine).forEach((i) => {
      const next = near[i];
      const kinds = kindsIn(next);
      let n = 0;
      if (card === 0) n = kinds;
      if (card === 1) n = pay(pairs(next), 3, 5, 7);
      if (card === 2) n = Math.max(...L.on.map((x, o) => (o === FOX ? 0 : size(x & next))));
      if (card === 4) n = pay(size(next & others), 0, 0, 0, 2, 2, 4);
      if (card === 5) n = kinds === 2 ? 4 : 0;
      if (card === 6) {
        const c = L.cells[i];
        const habs = new Set();
        for (let d = 0; d < 6; d++) {
          const j = L.index.get(at(c.q + DQ[d], c.r + DR[d]));
          if (j !== undefined) habs.add(edge(L.cells[j], d + 3));
        }
        n = habs.size;
      }
      add(1 << i, n);
    });
    return sum();
  }

  function markScore(L, h, card) {
    const on = (a) => size(L.on[a] & L.has[h]);
    const who = MARK_ANIMALS[h];
    const parts = L.corridors(h);
    const big = parts.length ? size(parts[0]) : 0;
    if (card < 3) return on(who[card]);
    if (card === 3) return on(who[3]) + on(who[4]);
    if (card === 4) return Math.max(0, ...parts.filter((p) => size(p) === big).map((p) => L.on.filter((x) => x & p).length));
    if (card === 5) return 3 * Math.floor(size(L.keys & L.has[h] & L.taken) / 2);
    if (card === 6) return parts.length;
    if (card === 7) return 2 * parts.filter((p) => size(p) > 1).length;
    if (card === 10) return Math.max(0, 6 - parts.length);
    if (card === 11) return 3;
    if (card === 12) return ANIMALS.reduce((n, _, a) => n + Math.floor(on(a) / 2), 0);
    if (card === 13) return big < 5 ? 0 : pay(Math.floor(big / 2) - 1, 1, 2, 3, 4, 5);
    if (card === 14 && h === 0) {
      const i = L.cells.findIndex((c) => c.mark === h);
      return size(L.near[i < 0 ? L.cells.length - 1 : i] & L.taken); // not built yet: on the newest tile
    }
    if (card === 14 && h === 2) return Math.max(0, 4 - bits(L.has[h] & ~L.taken).filter((i) => !(L.cells[i].mark >= 0)).length);
    if (card === 14 && h === 3) return 4;
    if (card === 14 && h === 4) return Math.floor(size(L.has[h]) / 3);
    return 0;
  }

  // Everything but the bonus for the longest corridors.
  function score(cells, cards, marks, nature) {
    const L = survey(cells);
    const s = { animals: cards.map((c, a) => animalScore(L, a, c).points), habitats: [], marks: [], nature };
    HABITATS.forEach((_, h) => {
      const [a = 0, b = 0] = L.corridors(h).map(size);
      s.habitats.push(marks[h] === 8 ? a + b : marks[h] === 9 ? a + 2 : a);
      s.marks.push(marks[h] >= 0 ? markScore(L, h, marks[h]) : 0);
    });
    s.total = [...s.animals, ...s.habitats, ...s.marks].reduce((x, y) => x + y, nature);
    return s;
  }

  // Free places next to a land.
  function spots(cells) {
    const taken = new Set(cells.map((c) => at(c.q, c.r)));
    const out = new Map();
    cells.forEach((c) =>
      DQ.forEach((_, d) => {
        const p = { q: c.q + DQ[d], r: c.r + DR[d] };
        if (!taken.has(at(p.q, p.r))) out.set(at(p.q, p.r), p);
      })
    );
    return [...out.values()];
  }

  // How well a tile fits: matching edges first, then the corridors it makes.
  function bestRotation(cells, tile, p) {
    const total = (rot) => {
      const L = survey([...cells, { ...tile, ...p, rot, animal: -1, mark: -1 }]);
      const i = cells.length;
      return tile.habs.reduce((n, h) => n + size(L.flood(i, L.has[h], L.link[h])) + 0.1 * size(L.link[h][i]), 0);
    };
    let best = 0;
    if (tile.habs.length > 1) for (let rot = 1; rot < 6; rot++) if (total(rot) > total(best) + 1e-9) best = rot;
    return best;
  }

  // ==================== DRAWING ====================
  const R = 50; // radius of a tile
  const W = Math.sqrt(3) * R; // its width
  const centre = (q, r) => [W * (q + r / 2), 1.5 * R * r];
  const f1 = (n) => Math.round(n * 10) / 10;
  // Corner k lies between edges k-1 and k.
  const corner = (k, rad = R) => {
    const a = ((30 - 60 * k) * Math.PI) / 180;
    return [f1(rad * Math.cos(a)), f1(rad * Math.sin(a))];
  };
  const HEX = (rad) => [0, 1, 2, 3, 4, 5].map((k) => corner(k, rad).join()).join(" ");

  const symbols = [
    // Habitats, drawn on 24x24: snow lies on everything.
    `<symbol id="km-h0" viewBox="0 0 24 24"><path d="M2 21 9.5 7h5L22 21z" fill="#56526a"/><path d="M9.5 7h5l2.6 5-2 2-2-2.4-2 3-2-2.6-2 1.6z" fill="#f7fbff"/><path d="M10.5 7.4q1.5 1.6 3 0l-.4 3.4-1 2.6-1-2.8z" fill="#ff7a45"/><path d="M11 5q-1-2 1-3.4Q13 3.4 12.8 5" fill="none" stroke="#e9e6f2" stroke-width="1.3" stroke-linecap="round"/></symbol>`,
    `<symbol id="km-h1" viewBox="0 0 24 24"><path d="M12 2 17 10h-2.4L19 16.5H13.3V21h-2.6v-4.5H5L9.4 10H7z" fill="#1d4a3c"/><path d="M12 2 15.2 7.1 12.8 6.5 10.9 8 9.1 6.7zM9.4 10h5.2l2 3-3-1-2.1 1.7-2.3-1.5-2 .6z" fill="#f4fbff"/></symbol>`,
    `<symbol id="km-h2" viewBox="0 0 24 24"><path d="M4 19q4-3 8-3t8 3z" fill="#fff8e4"/><path d="M12 18V8M12 18 7.5 10M12 18l4.5-8M12 18 5 14M12 18l7-4" stroke="#9a7427" stroke-width="1.7" stroke-linecap="round" fill="none"/><circle cx="12" cy="6.8" r="1.5" fill="#b5472f"/><circle cx="17" cy="9" r="1.2" fill="#b5472f"/></symbol>`,
    `<symbol id="km-h3" viewBox="0 0 24 24"><ellipse cx="12" cy="17.5" rx="9" ry="4" fill="#f4fbff"/><ellipse cx="12" cy="17.3" rx="6.8" ry="2.7" fill="#2f9f94"/><path d="M8 13q-2-2 0-4t0-4M12.5 12q-2-2 0-4.2t0-4.3M17 13q-2-2 0-4t0-3" stroke="#f8ffff" stroke-width="1.6" fill="none" stroke-linecap="round"/></symbol>`,
    `<symbol id="km-h4" viewBox="0 0 24 24"><path d="M2 9q3-3.4 6.6 0t6.7 0T22 9M2 15.5q3-3.4 6.6 0t6.7 0 6.7 0" stroke="#eaf6ff" stroke-width="2" fill="none" stroke-linecap="round"/><path d="m15.5 3 3 1-1.5 2.2-2.5-.8zM5 19.5l3.2.3-.7 2-2.8-.3z" fill="#fff"/></symbol>`,
    // Animals, 48x48 faces.
    `<symbol id="km-a0" viewBox="0 0 48 48"><circle cx="12" cy="13" r="6.5" fill="#5d3722"/><circle cx="36" cy="13" r="6.5" fill="#5d3722"/><circle cx="12" cy="13" r="3" fill="#c99a75"/><circle cx="36" cy="13" r="3" fill="#c99a75"/><path d="M24 7c11 0 17 8 17 17s-7 18-17 18S7 33 7 24 13 7 24 7z" fill="#8a5636"/><ellipse cx="24" cy="31.5" rx="9.5" ry="8" fill="#e3bf9c"/><ellipse cx="24" cy="27.5" rx="4" ry="2.8" fill="#2e1a10"/><path d="M24 30v3.5m0 0q-3 3-5.5.8M24 33.5q3 3 5.5.8" stroke="#2e1a10" stroke-width="1.7" fill="none" stroke-linecap="round"/><circle cx="15.5" cy="21.5" r="2.3" fill="#20120b"/><circle cx="32.5" cy="21.5" r="2.3" fill="#20120b"/><circle cx="16.2" cy="20.8" r=".8" fill="#fff"/><circle cx="33.2" cy="20.8" r=".8" fill="#fff"/></symbol>`,
    `<symbol id="km-a1" viewBox="0 0 48 48"><path d="M19 17Q9 15 8 4M11 11 4 10M9.8 8 13 3M29 17q10-2 11-13M37 11l7-1M38.2 8 35 3" stroke="#6b4a26" stroke-width="3" fill="none" stroke-linecap="round" stroke-linejoin="round"/><path d="M16 20 6 18.5q1 6 9 6.5zM32 20l10-1.5q-1 6-9 6.5z" fill="#8c6a3f"/><path d="M24 14c6 0 9.5 4 9.5 10 0 5-2.5 8-3 13-.4 4-3 7-6.5 7s-6.1-3-6.5-7c-.5-5-3-8-3-13 0-6 3.5-10 9.5-10z" fill="#a98050"/><path d="M24 25c4 3 5.5 7 5.3 11.5-.2 4-2.3 6.5-5.3 6.5s-5.1-2.5-5.3-6.5C18.5 32 20 28 24 25z" fill="#f3e6cf"/><ellipse cx="24" cy="38" rx="4" ry="2.9" fill="#3a2515"/><circle cx="18.3" cy="24.5" r="2.1" fill="#23150b"/><circle cx="29.7" cy="24.5" r="2.1" fill="#23150b"/><circle cx="18.9" cy="23.8" r=".7" fill="#fff"/><circle cx="30.3" cy="23.8" r=".7" fill="#fff"/></symbol>`,
    `<symbol id="km-a2" viewBox="0 0 48 48"><path d="M35 24 46 13q-2.5 11 0 22z" fill="#c23350"/><path d="M20 13q6-6 11-3l-1 6z" fill="#c23350"/><path d="M22 34q3 6 8 5l0-6z" fill="#c23350"/><path d="M2 25C8 14 20 11 29 15c5 2 8 6 10 9-2 3-5 7-10 9-9 4-21 1-27-8z" fill="#ef6a80"/><path d="M4 27c7 7 17 9 25 6 5-2 8-6 10-9-12 5-24 6-35 3z" fill="#ffd9d6"/><path d="M14.5 15.5q4.5 8 .5 17" stroke="#b02a47" stroke-width="2" fill="none"/><circle cx="9.5" cy="22.5" r="2.4" fill="#fff"/><circle cx="9.2" cy="22.6" r="1.5" fill="#2a1016"/><path d="M2 25q4 1.5 6 1" stroke="#7d1e33" stroke-width="1.6" fill="none" stroke-linecap="round"/><g fill="#a3263f"><circle cx="21" cy="18" r="1.1"/><circle cx="26" cy="19" r="1.1"/><circle cx="31" cy="20" r="1.1"/><circle cx="23.5" cy="22" r="1.1"/></g></symbol>`,
    `<symbol id="km-a3" viewBox="0 0 48 48"><path d="M24 5c11 0 17 8 17 18 0 7-2 13-5 19H12C9 36 7 30 7 23 7 13 13 5 24 5z" fill="#3b3a46"/><path d="M12 42c-1.5-3-2.8-6-3.7-9l5 3 2-5 4 5 4.7-5 4.7 5 4-5 2 5 5-3c-.9 3-2.2 6-3.7 9z" fill="#f2f6fb"/><path d="M17 21q7-5 14 0 1.5 9-7 18-8.5-9-7-18z" fill="#ffb21f"/><path d="M24 24v15q8.5-9 7-18-3 2.5-7 3z" fill="#ef8f0c"/><path d="M20.5 24.5h1.5M26 24.5h1.5" stroke="#8a4a00" stroke-width="1.5" stroke-linecap="round"/><path d="M9.5 16q5-2 9 2M38.5 16q-5-2-9 2" stroke="#f2f6fb" stroke-width="2.6" fill="none" stroke-linecap="round"/><circle cx="14" cy="20.5" r="2.9" fill="#ffd968"/><circle cx="34" cy="20.5" r="2.9" fill="#ffd968"/><circle cx="14.4" cy="20.7" r="1.5" fill="#17151c"/><circle cx="33.6" cy="20.7" r="1.5" fill="#17151c"/></symbol>`,
    `<symbol id="km-a4" viewBox="0 0 48 48"><path d="M7 4 20 14 8 24zM41 4 28 14l12 10z" fill="#d9651a"/><path d="M10 9l6 5.5-5.5 4.5zM38 9l-6 5.5 5.5 4.5z" fill="#3a1c10"/><path d="M24 11c9 0 17 6 18 14-5 3-9 10-18 19C15 35 11 28 6 25c1-8 9-14 18-14z" fill="#f28533"/><path d="M6 25c7-1 12 2 15 7l3 12C15 35 11 28 6 25zM42 25c-7-1-12 2-15 7l-3 12c9-9 13-16 18-19z" fill="#fff6ea"/><ellipse cx="24" cy="41" rx="3.6" ry="2.8" fill="#2b140b"/><circle cx="16.5" cy="24" r="2.3" fill="#2b140b"/><circle cx="31.5" cy="24" r="2.3" fill="#2b140b"/><circle cx="17.2" cy="23.3" r=".8" fill="#fff"/><circle cx="32.2" cy="23.3" r=".8" fill="#fff"/></symbol>`,
    // Landmarks, 48x48.
    `<symbol id="km-m0" viewBox="0 0 48 48"><path d="M3 43 16 15h16l13 28z" fill="#47435a"/><path d="M16 15h16l5 11-4 3-4-4-5 6-5-6-4 4-4-3z" fill="#fff"/><ellipse cx="24" cy="15" rx="8.5" ry="3" fill="#ff6a34"/><path d="M22 16q-1 7-4 12M27 16q2 6 1 14" stroke="#ff6a34" stroke-width="2.4" fill="none" stroke-linecap="round"/><path d="M19 11q-5-3 0-7 2-4 7-2 6 0 5 5-2 5-7 4" fill="#d9d5e3"/></symbol>`,
    `<symbol id="km-m1" viewBox="0 0 48 48"><path d="M21 34h6v10h-6z" fill="#6d4526"/><path d="M24 2 35 17h-5l8 10h-6l9 10H7l9-10h-6l8-10h-5z" fill="#1c5a45"/><path d="M24 2l7 9.5-4-1-3.5 3-3.5-3-3 1zM18 17h12l5 6.5-5-1.5-5.5 3.5-6-3.5-5.5 2zM16 27h16l5 5.5-6-1.5-6.5 3.5-7-3.5-6.5 2z" fill="#f6fcff"/></symbol>`,
    `<symbol id="km-m2" viewBox="0 0 48 48"><path d="M4 44q20-7 40 0z" fill="#fff8e6"/><g stroke="#5e4a23" stroke-width="1.5"><ellipse cx="24" cy="38" rx="15" ry="5.5" fill="#a78b57"/><ellipse cx="23" cy="29" rx="11.5" ry="4.8" fill="#bfa26a"/><ellipse cx="25" cy="21" rx="8.5" ry="4.2" fill="#a78b57"/><ellipse cx="23.5" cy="14" rx="6" ry="3.6" fill="#cbb07a"/><ellipse cx="24.5" cy="7.8" rx="3.9" ry="3" fill="#b99a60"/></g><path d="M20 6q4-4 8.5 0" stroke="#fff" stroke-width="3" fill="none" stroke-linecap="round"/></symbol>`,
    `<symbol id="km-m3" viewBox="0 0 48 48"><ellipse cx="24" cy="39" rx="20" ry="7" fill="#f6fdff"/><ellipse cx="24" cy="38.5" rx="15" ry="4.8" fill="#1f9a8f"/><path d="M20 38Q21 22 15 14q5 1 6 5 0-8 3-15 3 7 3 15 1-4 6-5-6 8-5 24z" fill="#e6fbff" stroke="#8adbd5" stroke-width="1.4"/><circle cx="11" cy="12" r="2.2" fill="#e6fbff"/><circle cx="37" cy="11" r="2.2" fill="#e6fbff"/><circle cx="33" cy="6" r="1.6" fill="#e6fbff"/></symbol>`,
    `<symbol id="km-m4" viewBox="0 0 48 48"><path d="M4 8h12v28H4zM32 8h12v28H32z" fill="#5a6374"/><path d="M4 8h12v5q-3 3-6 0-3 3-6 0zM32 8h12v5q-3 3-6 0-3 3-6 0z" fill="#fff"/><path d="M15 9h18v28H15z" fill="#63b6f2"/><path d="M19 10v25M24 10v27M29 10v25" stroke="#e9f7ff" stroke-width="2.2" stroke-linecap="round"/><path d="M4 40q6-7 11-2 4-6 9 0 5-6 9 0 5-5 11 2v4H4z" fill="#eaf8ff"/></symbol>`,
    `<symbol id="km-snow" viewBox="0 0 24 24"><g stroke="currentColor" stroke-width="2" stroke-linecap="round" fill="none"><path d="M12 2v20M3.3 7l17.4 10M20.7 7 3.3 17"/><path d="m9 3.8 3 2.7 3-2.7M9 20.2l3-2.7 3 2.7M3.2 10.6l3.8-1.2L6 5.5M20.8 13.4 17 14.6l1 3.9M20.8 10.6 17 9.4l1-3.9M3.2 13.4 7 14.6l-1 3.9" stroke-width="1.5"/></g></symbol>`,
  ];
  function defs() {
    if (document.getElementById("km-defs")) return;
    const box = document.createElement("div");
    box.innerHTML = `<svg id="km-defs" width="0" height="0" style="position:absolute" aria-hidden="true">${symbols.join("")}</svg>`;
    document.body.append(box.firstChild);
  }
  if (document.body) defs();
  else document.addEventListener("DOMContentLoaded", defs);

  const useAt = (id, x, y, s, extra = "") => `<use href="#${id}" x="${f1(x - s / 2)}" y="${f1(y - s / 2)}" width="${s}" height="${s}" ${extra}/>`;

  // A tile's picture around (0, 0). Plain tiles leave out the scenery.
  function tileArt(t, plain) {
    const n = t.habs.length;
    let out = "";
    t.habs.forEach((h, k) => {
      const from = t.rot + (k * 6) / n;
      const pts = n === 1 ? HEX(R) : ["0,0", ...Array.from({ length: 6 / n + 1 }, (_, i) => corner(from + i).join())].join(" ");
      out += `<polygon points="${pts}" fill="${HABITATS[h].color}"/>`;
    });
    if (n > 1) {
      const cuts = n === 2 ? [0, 3] : [0, 2, 4];
      out += `<path d="${cuts.map((k) => `M0 0L${corner(t.rot + k).join(" ")}`).join("")}" stroke="#f4faff" stroke-width="3" stroke-linecap="round" opacity=".85"/>`;
    }
    if (!plain) {
      for (let d = 0; d < 6; d++) {
        const a = (-60 * d * Math.PI) / 180;
        out += useAt(`km-h${edge(t, d)}`, 33.5 * Math.cos(a), 33.5 * Math.sin(a), 18, `opacity=".92"`);
      }
    }
    return out + `<polygon points="${HEX(R - 1.2)}" fill="none" stroke="#f6fbff" stroke-width="2.6" opacity=".95"/>`;
  }

  // An animal token around (0, 0).
  const tokenArt = (a, rad = 25) =>
    `<circle r="${rad}" fill="#fbfdff" stroke="${ANIMALS[a].color}" stroke-width="${f1(rad / 6)}"/>${useAt(`km-a${a}`, 0, 0, f1(rad * 1.48))}`;

  // The animals a tile is open to: small, or one with a snowflake on a keystone.
  function homesArt(t) {
    const list = t.animals;
    const small = (a, x, y, r) => `<g transform="translate(${x} ${y})"><circle r="${r}" fill="#fbfdff" stroke="${ANIMALS[a].color}" stroke-width="2"/>${useAt(`km-a${a}`, 0, 0, r * 1.5)}</g>`;
    if (list.length === 1) {
      return `${small(list[0], 0, 0, 14)}<g transform="translate(12 11)"><circle r="8" fill="#2d6ea8" stroke="#fff" stroke-width="1.5"/><g color="#fff">${useAt("km-snow", 0, 0, 12)}</g></g>`;
    }
    if (list.length === 2) return small(list[0], -10.5, 0, 11) + small(list[1], 10.5, 0, 11);
    if (list.length === 3) return small(list[0], -10.5, -6, 10.5) + small(list[1], 10.5, -6, 10.5) + small(list[2], 0, 11, 10.5);
    return "";
  }

  // One cell: tile, then the token, the landmark or the possible animals.
  function cellArt(c, o = {}) {
    let top = "";
    if (c.mark >= 0) top = `<circle r="27" fill="#ffffffd9"/>${useAt(`km-m${c.mark}`, 0, -2, 46)}`;
    else if (c.animal >= 0) top = `<g ${o.token || ""}>${tokenArt(c.animal)}</g>`;
    else if (!o.bare) top = homesArt(c);
    return `${tileArt(c, o.plain)}${top}`;
  }

  // The window a land is seen through. It grows in steps, so that the picture
  // rarely changes size.
  function frame(cells, minWidth = 0, minHeight = 0) {
    const list = [...cells, ...spots(cells)].map((c) => centre(c.q, c.r));
    const xs = list.map((p) => p[0]);
    const ys = list.map((p) => p[1]);
    const down = (v, s) => Math.floor(v / s) * s;
    const up = (v, s) => Math.ceil(v / s) * s;
    let x0 = down(Math.min(...xs) - W / 2, W * 2);
    let x1 = up(Math.max(...xs) + W / 2, W * 2);
    let y0 = down(Math.min(...ys) - R, R * 3);
    let y1 = up(Math.max(...ys) + R, R * 3);
    const grow = (lo, hi, min) => (hi - lo >= min ? [lo, hi] : [(lo + hi - min) / 2, (lo + hi + min) / 2]);
    [x0, x1] = grow(x0, x1, minWidth * W);
    [y0, y1] = grow(y0, y1, minHeight * R * 1.5);
    return [x0, y0, x1 - x0, y1 - y0].map(f1).join(" ");
  }

  // The window right around some places.
  function around(places, margin = 0) {
    const pts = places.map((c) => centre(c.q, c.r));
    const x0 = Math.min(...pts.map((p) => p[0])) - W / 2 - margin;
    const y0 = Math.min(...pts.map((p) => p[1])) - R - margin;
    const w = Math.max(...pts.map((p) => p[0])) + W / 2 + margin - x0;
    const h = Math.max(...pts.map((p) => p[1])) + R + margin - y0;
    return [x0, y0, w, h].map(f1).join(" ");
  }

  // A land to play on. Its elements carry data-km (what a click means) and
  // data-arg, so the table and the tutorial share one picture.
  //   ghost:   the tile being placed, with its rot; drawn over the land
  //   animal:  the animal being placed, on: index of its tile (ghost = last)
  //   homes:   indexes of tiles it may go to
  //   spots:   show the free places
  //   lit:     bit mask of tiles to stress
  //   settled: the animal has a place, so the other homes step back
  //   fx(key, kind): attributes for things that just arrived
  //   box:     viewBox, when it need not grow with the land
  function land(cells, o = {}) {
    const { ghost = null, spots: free = false, homes = [], lit = null, fx = () => "", grow = [7, 5], look = false, settled = false, box = null } = o;
    const all = ghost ? [...cells, ghost] : cells;
    const put = (c, inner, attr = "") => `<g transform="translate(${centre(c.q, c.r).map(f1).join(" ")})" ${attr}>${inner}</g>`;
    let out = "";
    if (free) {
      out += spots(cells)
        .filter((p) => !ghost || p.q !== ghost.q || p.r !== ghost.r)
        .map((p) => put(p, `<polygon points="${HEX(R - 5)}"/>`, `class="km-spot" data-km="spot" data-arg="${p.q},${p.r}"`))
        .join("");
    }
    all.forEach((c, i) => {
      const isGhost = ghost && i === cells.length;
      const home = homes.includes(i);
      const fresh = isGhost ? "" : fx(`c${c.q},${c.r}`, "drop");
      const what = home ? "home" : isGhost ? "turn" : look ? "look" : "";
      const cls = ["km-cell", isGhost ? "ghost" : "", home ? "home" : "", lit !== null && !(lit & (1 << i)) && !home && !isGhost ? "dim" : "", settled ? "rest" : "", lit !== null && lit & (1 << i) ? "lit" : ""].join(" ");
      const art = cellArt(c, { token: c.animal >= 0 ? (c.fresh ? 'class="km-fresh"' : fx(`a${c.q},${c.r}`, "pop")) : "" });
      const ring = home || isGhost || (lit !== null && lit & (1 << i)) ? `<polygon class="km-ring" points="${HEX(R - 3)}"/>` : "";
      out += put(c, `<g ${fresh}>${art}</g>${ring}`, `class="${cls}" ${what ? `data-km="${what}" data-arg="${isGhost && !home ? 1 : i}"` : ""}`);
    });
    if (ghost && ghost.habs.length > 1) {
      const handle = (x, dir) => `<g class="km-handle" transform="translate(${x} ${-R + 2})" data-km="turn" data-arg="${dir}"><circle r="15"/><text y="7.5">${dir > 0 ? "↻" : "↺"}</text></g>`;
      out += put(ghost, handle(-33, -1) + handle(33, 1));
    }
    return `<svg class="km-land" viewBox="${box || frame(cells, ...grow)}">${out}</svg>`;
  }

  // Tiles an animal may move to.
  const homesOf = (cells, a) => (a < 0 ? [] : cells.map((c, i) => (c.animal < 0 && !(c.mark >= 0) && c.animals.includes(a) ? i : -1)).filter((i) => i >= 0));

  // A land from an example of a scoring card.
  function example(rows, hab = 4) {
    const out = [];
    const indent = (row) => row.length - row.trimStart().length;
    rows.forEach((row, r) => {
      row.trim().split(/\s+/).forEach((x, c) => {
        if (x === "-") return;
        out.push({ q: c + (indent(row) - indent(rows[0]) - r) / 2, r, rot: 0, habs: [hab], animals: [], animal: "BDSEF".indexOf(x), mark: -1 });
      });
    });
    return out;
  }

  // The example of a card as a land. Two cards look at habitats.
  function exampleOf(a, card) {
    const c = cardOf(a, card);
    if (c.example) return example(c.example, c.hab);
    const wild = (list) => list.map(([q, r, habs, rot, animal]) => ({ q, r, rot, habs, animals: [], animal, mark: -1 }));
    if (a === EAGLE) return wild([[0, 0, [1], 0, EAGLE], [1, 0, [4, 2], 1, -1], [2, 0, [0], 0, -1], [3, 0, [1], 0, EAGLE]]);
    return wild([[0, 0, [1], 0, FOX], [1, 0, [4], 0, -1], [1, -1, [2], 0, -1], [0, -1, [4], 0, -1], [-1, 0, [0], 0, -1], [0, 1, [3], 0, -1]]);
  }

  // A small picture of a land, tight around it. lit is a set of cells to
  // stress; the others fade.
  function picture(cells, { lit = null, plain = true, cls = "" } = {}) {
    const pts = cells.map((c) => centre(c.q, c.r));
    const body = cells
      .map((c, i) => `<g transform="translate(${pts[i].map(f1).join(" ")})" ${lit !== null && !(lit & (1 << i)) ? 'opacity=".5"' : ""}>${cellArt(c, { plain, bare: plain })}</g>`)
      .join("");
    return `<svg class="${cls}" viewBox="${around(cells, 3)}" aria-hidden="true">${body}</svg>`;
  }

  const icon = (id, cls = "") => `<svg class="km-ic ${cls}" viewBox="0 0 48 48" aria-hidden="true"><use href="#${id}"/></svg>`;
  const animalIcon = (a, cls = "") => `<svg class="km-ic ${cls}" viewBox="-29 -29 58 58" role="img" aria-label="${ANIMALS[a].name}">${tokenArt(a)}</svg>`;
  const habitatIcon = (h, cls = "") =>
    `<svg class="km-ic ${cls}" viewBox="-46 -52 92 104" role="img" aria-label="${HABITATS[h].name}"><polygon points="${HEX(R)}" fill="${HABITATS[h].color}" stroke="#f6fbff" stroke-width="4"/>${useAt(`km-h${h}`, 0, 0, 62)}</svg>`;
  const snow = `<svg class="km-ic km-snow" viewBox="0 0 24 24" aria-hidden="true"><use href="#km-snow"/></svg>`;

  // The points table of a card, as chips.
  const cardTable = (c) => `<span class="km-table">${c.table.map(([k, v]) => `<i><small>${esc(k)}</small><b>${esc(v)}</b></i>`).join("")}</span>`;

  window.Kam = {
    HABITATS, ANIMALS, cardOf, markCard, MARK_ANIMALS,
    DQ, DR, at, edge, isKey, bits, size, survey, animalScore, markScore, score, spots, bestRotation,
    R, W, HEX, centre, cellArt, tileArt, tokenArt, homesArt, frame, example, picture,
    land, around, homesOf, exampleOf,
    icon, animalIcon, habitatIcon, snow, cardTable,
  };
})();
