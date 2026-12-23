// 런던 상회 tutorial: small tables to try each action on, drawn with the same
// tiles as the real map. Nothing here talks to the server.
(function () {
  const G = window.Guide;
  const S = window.London;
  const { KINDS, REGIONS, icon } = S;
  const built = (...a) => window.LondonTable.builtSVG(...a);
  const cardOf = (...a) => window.LondonTable.cardOf(...a);
  const ME = 0;
  const RIVAL = 1;
  const Z = 46;

  const tile = (kind, level, o = {}) => ({ seat: ME, kind, level, cubes: 0, done: false, ...o });

  // ---------- a small map ----------
  // town: { x, y, name, region, slots: [{ b, kinds, press }] }
  // road: { from: [x, y], to: [x, y], own, press, rail, tag }
  function town(t) {
    const w = Math.max(t.slots.length * (Z + 4) - 4, 78) + 14;
    const x = t.x - w / 2;
    const y = t.y - 40;
    const slots = t.slots
      .map((s, i) => {
        const sx = t.x - (t.slots.length * (Z + 4) - 4) / 2 + i * (Z + 4);
        const sy = y + 29;
        const body = s.b
          ? built(sx, sy, Z, s.b)
          : `<rect x="${sx}" y="${sy}" width="${Z}" height="${Z}" rx="6" class="ld-slot"/>${s.kinds.map((k, n) => S.at(KINDS[k].key, s.kinds.length > 1 ? sx + 1 + n * 20 : sx + 8, s.kinds.length > 1 ? sy + 1 + n * 20 : sy + 8, s.kinds.length > 1 ? 24 : 30, 'opacity=".5"')).join("")}`;
        const ring = s.press || s.mark ? `<rect x="${sx - 2}" y="${sy - 2}" width="${Z + 4}" height="${Z + 4}" rx="8" class="ld-ring"/>` : "";
        return `<g class="ld-space ${s.press ? "pick" : ""} ${s.mark ? "on" : ""}" ${s.press ? G.spot(s.press[0], s.press[1], `${t.name} 자리`) : ""}>${body}${ring}</g>`;
      })
      .join("");
    const c = REGIONS[t.region].color;
    return `<g><rect x="${x}" y="${y}" width="${w}" height="82" rx="9" class="ld-town-box"/><rect x="${x}" y="${y}" width="${w}" height="25" rx="9" fill="${c}"/><rect x="${x}" y="${y + 12}" width="${w}" height="13" fill="${c}"/><text x="${t.x}" y="${y + 19}" class="ld-town-name">${t.name}</text>${slots}</g>`;
  }

  function road(r) {
    const d = `M${r.from.join(" ")}L${r.to.join(" ")}`;
    const mx = (r.from[0] + r.to[0]) / 2;
    const my = (r.from[1] + r.to[1]) / 2;
    if (r.own !== undefined)
      return `<g class="ld-road ${r.rail ? "rail" : "boat"}" style="--rc:${S.SEATS[r.own]}">${window.LondonTable.wayArt(d, "", r.rail)}<circle cx="${mx}" cy="${my}" r="17" class="ld-road-token"/>${S.at(r.rail ? "train" : "boat", mx - 14, my - 15, 28)}</g>`;
    if (r.press) return `<g class="ld-way-spot" ${G.spot(r.press[0], r.press[1], "길")}><path d="${d}" class="ld-way-hit"/><path d="${d}" class="ld-way-glow"/><g class="ld-tag" transform="translate(${mx} ${my})"><rect x="-24" y="-13" width="48" height="26" rx="13"/><text y="6">£3</text></g></g>`;
    return `<g class="ld-way boat"><path d="${d}" class="bed"/><path d="${d}" class="mark"/></g>`;
  }

  // port: { x, y, name, gift, buyers: [{ goods, jar, press }] }
  function port(p) {
    const w = Math.max(p.buyers.length * (Z + 4) + 12, 100);
    const x = p.x - w / 2;
    const y = p.y - 46;
    const cells = p.buyers
      .map((b, i) => {
        const sx = p.x - (p.buyers.length * (Z + 4) - 4) / 2 + i * (Z + 4);
        const sy = y + 26;
        return `<g class="ld-buyer ${b.press ? "pick" : ""} ${b.mark ? "on" : ""}" ${b.press ? G.spot(b.press[0], b.press[1], `${KINDS[b.goods].goods} 사는 상인`) : ""}><rect x="${sx}" y="${sy}" width="${Z}" height="${Z}" rx="7" class="ld-buyer-box"/>${S.at(KINDS[b.goods].key, sx + 4, sy + 3, 34)}${b.jar ? `<circle cx="${sx + Z - 7}" cy="${sy + Z - 7}" r="10" class="ld-jar"/>${S.at("brewery", sx + Z - 15, sy + Z - 16, 16)}` : ""}${b.press || b.mark ? `<rect x="${sx - 2}" y="${sy - 2}" width="${Z + 4}" height="${Z + 4}" rx="9" class="ld-ring"/>` : ""}</g>`;
      })
      .join("");
    return `<g><rect x="${x}" y="${y}" width="${w}" height="96" rx="10" class="ld-port-box"/><text x="${p.x}" y="${y + 18}" class="ld-port-name">${p.name}</text>${cells}<text x="${p.x}" y="${y + 90}" class="ld-port-gift">🍺 ${p.gift}</text></g>`;
  }

  const map = (h, parts, w = 440) =>
    `<svg class="ld-mini" viewBox="0 0 ${w} ${h}" role="group" aria-label="연습 지도"><rect width="${w}" height="${h}" rx="14" fill="#f0e2c0"/><path d="M0 ${h * 0.6}C${w * 0.2} ${h * 0.4} ${w * 0.4} ${h * 0.85} ${w * 0.6} ${h * 0.6}S${w * 0.9} ${h * 0.4} ${w} ${h * 0.55}" fill="none" stroke="#9cc3c9" stroke-width="12" stroke-linecap="round" opacity=".7"/>${parts.join("")}</svg>`;
  const purse = (money, income) => `<div class="ld-purse"><span>${icon("coin")} <b>£${money}</b></span><span>수입 칸 <b>${income}</b></span></div>`;

  // ---------- steps ----------
  const steps = [
    {
      h: "런던에 상회를 엽니다",
      d: "건물을 짓고, 길로 잇고, 물건을 팝니다. **운하 시대**가 끝나면 한 번 점수를 세고, 운하를 걷어 낸 자리에 **철도 시대**가 열립니다. 두 번의 점수를 더해 가장 높은 사람이 이겨요.",
      v: () => pic(),
    },
    {
      h: "짓기: 카드가 자리를 정합니다",
      d: "차례마다 행동을 두 번 하고, 행동마다 카드를 한 장 버립니다. **동네 카드**는 그 동네에 무엇이든, **건물 카드**는 내 길이 닿는 곳에 그 건물을 짓게 해 줍니다. 켄싱턴에 **석탄장**을 지어 보세요.",
      play: {
        init: () => ({ card: null, done: false }),
        view: (s) =>
          map(120, [
            town({ x: 110, y: 58, name: "켄싱턴", region: "west", slots: [{ kinds: [S.POTTERY] }, s.done ? { b: tile(S.COAL, 1, { cubes: 2 }) } : { kinds: [S.BRASS, S.COAL], press: ["slot", "kensington"] }] }),
            town({ x: 330, y: 58, name: "그리니치", region: "river", slots: [{ kinds: [S.BRASS, S.BREWERY] }, { kinds: [S.POTTERY] }] }),
          ]) +
          `<div class="ld-tut-cards">${[17, 6, 20].map((c) => (s.done && c === 17 ? `<span class="ld-tut-gone">버림</span>` : cardOf(c, s.card === c ? "sel" : "", `data-gd="card" data-arg="${c}"`))).join("")}</div>`,
        act: (s, what, arg) => {
          if (what === "card") {
            s.card = Number(arg);
            if (arg === "17") return G.say("켄싱턴 카드는 켄싱턴에 무엇이든 지을 수 있어요. 이제 켄싱턴의 석탄장 자리를 누르세요.");
            if (arg === "6") return G.no("그리니치 카드로는 그리니치에만 지을 수 있어요. 그리니치에는 석탄장 자리가 없네요.");
            return G.no("제철소 카드로는 제철소만 지을 수 있어요.");
          }
          if (s.card === null) return G.no("먼저 버릴 카드를 고르세요.");
          if (s.card !== 17) return G.no(`${S.cardName(s.card)} 카드로는 켄싱턴에 석탄장을 지을 수 없어요.`);
          s.done = true;
          return G.yes("석탄장에 석탄 2개가 올라갔습니다. 이제 **누구든** 길만 이어져 있으면 이 석탄을 공짜로 가져다 써요.");
        },
        solve: [["card", 17], ["slot", "kensington"]],
      },
    },
    {
      h: "짓기: 전용 칸부터 채웁니다",
      d: "그림이 **둘**인 칸은 둘 중 하나를 짓는 겸용 칸, **하나**인 칸은 그 건물만 짓는 전용 칸입니다. 해크니에 **방직소**를 지으려고 해요. 어느 칸에 지을 수 있을까요?",
      play: {
        init: () => ({}),
        view: (s, done) =>
          map(120, [town({ x: 220, y: 58, name: "해크니", region: "north", slots: [{ kinds: [S.COTTON, S.COAL], press: done ? null : ["slot", "both"] }, done ? { b: tile(S.COTTON, 1) } : { kinds: [S.COTTON], press: ["slot", "own"] }] })]) +
          G.cap(done ? "왼쪽 칸은 **방직소나 석탄장** 자리로 남았습니다" : "왼쪽: 방직소나 석탄장 · 오른쪽: 방직소만"),
        act: (s, what, arg) =>
          arg === "both"
            ? G.no("방직소 전용 칸이 비어 있어서 아직 여기에는 못 지어요. **전용 칸이 비어 있으면 그곳부터** 지어야 합니다.")
            : G.yes("맞아요. 전용 칸이 찬 뒤에는 겸용 칸에도 방직소를 지을 수 있어요. 석탄장은 여기에 전용 칸이 없으니 처음부터 겸용 칸에 짓습니다."),
        solve: [["slot", "own"]],
      },
    },
    {
      h: "길 놓기: 석탄은 길로 나릅니다",
      d: "시티에 제철소를 짓고 싶은데 석탄이 1개 듭니다. 내 석탄장은 켄싱턴에 있어요. **운하**를 놓아 석탄이 갈 수 있게 해 보세요. 내 건물이나 길에 이어지는 곳에만 놓을 수 있습니다.",
      play: {
        init: () => ({ laid: false }),
        view: (s, done) =>
          purse(s.laid ? 14 : 17, 10) +
          map(236, [
            road({ from: [70, 180], to: [220, 52], ...(s.laid ? { own: ME } : { press: ["road", "ok"] }) }),
            road({ from: [220, 52], to: [370, 180], press: s.laid ? null : ["road", "far"] }),
            town({ x: 66, y: 184, name: "켄싱턴", region: "west", slots: [{ b: tile(S.COAL, 1, { cubes: done ? 1 : 2 }) }] }),
            town({ x: 220, y: 52, name: "시티", region: "west", slots: [done ? { b: tile(S.IRON, 1, { cubes: 4 }) } : { kinds: [S.IRON], press: s.laid ? ["slot", "iron"] : null }] }),
            town({ x: 374, y: 184, name: "이즐링턴", region: "north", slots: [{ kinds: [S.COTTON] }] }),
          ]),
        act: (s, what, arg) => {
          if (what === "road") {
            if (arg === "far") return G.no("시티-이즐링턴은 아직 내 건물과 이어져 있지 않아요.");
            s.laid = true;
            return G.say("켄싱턴과 시티가 이어졌어요. 이제 시티의 제철소 자리를 누르세요.");
          }
          return G.yes("켄싱턴의 석탄이 운하를 타고 왔습니다. 석탄은 **가장 가까운 석탄장**에서 오고, 이어진 석탄장이 없으면 거래소와 이어진 시장에서 삽니다. **철**은 길이 없어도 어디서나 가져와요.");
        },
        solve: [["road", "ok"], ["slot", "iron"]],
      },
    },
    {
      h: "다 쓰이면 완성됩니다",
      d: "석탄장·제철소·양조장은 위에 놓인 자원이 **모두 없어지면** 완성됩니다. 완성되어야 수입이 오르고 점수가 돼요. 석탄 2개를 다 쓰게 해 보세요.",
      play: {
        init: () => ({ left: 2, used: {} }),
        view: (s, done) =>
          purse(12, done ? 14 : 10) +
          map(120, [town({ x: 220, y: 58, name: "켄싱턴", region: "west", slots: [{ b: tile(S.COAL, 1, { cubes: s.left, done }) }] })]) +
          G.row(G.btn("use", "me", "내가 제철소 짓기 (석탄 1)", "", !!s.used.me), G.btn("use", "rival", "🤖 봇이 공장 짓기 (석탄 1)", "", !!s.used.rival)),
        act: (s, what, arg) => {
          s.used[arg] = true;
          s.left--;
          if (s.left) return G.say(arg === "me" ? "하나 남았어요. 나머지는 누가 써도 됩니다." : "봇이 내 석탄을 공짜로 가져갔어요. 손해일까요? 하나 더 써 보세요.");
          return G.yes("완성! 수입이 +4칸 올랐습니다. **남이 써도 완성은 내 것**이라, 모두가 필요한 곳에 지은 석탄장이 좋은 석탄장이에요.");
        },
        solve: [["use", "rival"], ["use", "me"]],
      },
    },
    {
      h: "팔기: 상인과 맥주가 필요합니다",
      d: "면직물·공산품·도자기는 거래소 상인에게 **팔아야** 완성됩니다. 길로 이어진 거래소에, 그 물건을 사는 상인이 있어야 하고, 보통 **맥주** 하나를 대접해야 해요. 방직소를 누른 뒤 상인을 고르세요.",
      play: {
        init: () => ({ pick: false }),
        view: (s, done) =>
          purse(9, done ? 17 : 10) +
          map(130, [
            road({ from: [110, 66], to: [330, 66], own: ME }),
            town({ x: 95, y: 58, name: "시티", region: "west", slots: [{ b: tile(S.COTTON, 1, { done }), press: done ? null : ["mill", "x"], mark: s.pick && !done }] }),
            port({ x: 335, y: 64, name: "패딩턴", gift: "수입 +2칸", buyers: [{ goods: S.BRASS, jar: true, press: done ? null : ["buyer", "brass"] }, { goods: S.COTTON, jar: !done, press: done ? null : ["buyer", "cotton"] }] }),
          ]),
        act: (s, what, arg) => {
          if (what === "mill") {
            s.pick = true;
            return G.say("면직물을 사는 상인은 누구일까요?");
          }
          if (!s.pick) return G.no("먼저 팔 건물인 방직소를 누르세요.");
          if (arg === "brass") return G.no("이 상인은 공산품만 삽니다. 면직물 그림이 있는 상인을 찾으세요.");
          return G.yes("팔았습니다! 완성되어 수입 +5칸, 상인 옆에 있던 맥주를 써서 덤으로 +2칸 더. 상인의 맥주가 없으면 **양조장**의 맥주를 씁니다.");
        },
        solve: [["mill", "x"], ["buyer", "cotton"]],
      },
    },
    {
      h: "개량: 낮은 단계 치우기",
      d: "타일은 더미의 맨 위, 낮은 단계부터 지어야 합니다. **개량**을 하면 철 1개에 한 장씩 치울 수 있어요. 한 번의 행동으로 두 장까지. 양조장 2단계가 나오게 해 보세요.",
      play: {
        init: () => ({ n: 0 }),
        view: (s) => {
          const list = S.MAT[S.BREWERY].slice(0, 4);
          return (
            map(110, list.map((sp, i) => (i < s.n ? "" : `<g transform="translate(${60 + i * 85} 30)" ${i === s.n && s.n < 2 ? G.spot("shed", i, "맨 위 타일") : ""} class="ld-space ${i === s.n && s.n < 2 ? "pick" : ""}">${built(0, 0, Z, tile(S.BREWERY, sp.level))}<rect x="-2" y="-2" width="${Z + 4}" height="${Z + 4}" rx="8" class="ld-ring"/></g>`))) +
            G.cap(`맨 위: **${list[s.n].level}단계** · 완성하면 ${list[s.n].vp}점`)
          );
        },
        act: (s) => {
          s.n++;
          if (s.n < 2) return G.say("한 장 치웠어요. 1단계가 하나 더 있습니다.");
          return G.yes("이제 2단계를 지을 수 있어요. 2단계부터는 **시대가 바뀌어도 지도에 남아** 점수를 두 번 냅니다.");
        },
        solve: [["shed", 0], ["shed", 1]],
      },
    },
    {
      h: "시대가 바뀌면 무엇이 남을까요?",
      d: "운하 시대가 끝나면 점수를 센 다음 **운하 전부**와 **1단계 건물**이 사라집니다. 철도 시대에도 남는 건물을 모두 고르세요.",
      play: {
        init: () => ({ got: [] }),
        view: (s, done) => {
          const all = [tile(S.COAL, 1, { done: true }), tile(S.COTTON, 2, { done: true }), tile(S.IRON, 1, { cubes: 2 }), tile(S.BREWERY, 2, { done: true })];
          const label = [1, 2, 1, 2];
          return map(120, all.map((b, i) => (done && label[i] === 1 ? "" : `<g transform="translate(${55 + i * 95} 22)" class="ld-space ${done ? "" : "pick"} ${s.got.includes(i) ? "on" : ""}" ${done ? "" : G.spot("keep", i, `${label[i]}단계 ${KINDS[b.kind].name}`)}>${built(0, 0, Z, b)}<rect x="-2" y="-2" width="${Z + 4}" height="${Z + 4}" rx="8" class="ld-ring"/><text x="${Z / 2}" y="66" class="ld-tut-lv">${label[i]}단계</text></g>`)));
        },
        act: (s, what, arg) => {
          const i = Number(arg);
          if (i === 0 || i === 2) return G.no("1단계 건물은 사라집니다. 완성했더라도 마찬가지예요.");
          if (!s.got.includes(i)) s.got.push(i);
          return s.got.length < 2 ? G.say("맞아요. 하나 더 있어요.") : G.yes("남은 건물은 철도 시대가 끝날 때 **한 번 더** 점수를 냅니다. 그래서 초반에 좋은 건물을 완성하는 것이 큽니다.");
        },
        solve: [["keep", 1], ["keep", 3]],
      },
    },
    {
      h: "길의 점수 세기",
      d: "시대가 끝나면 내 길마다 **양 끝에 있는 완성된 건물**의 작은 흰 점만큼 점수를 받습니다. 누구의 건물이든 세고, **거래소는 언제나 2점**이에요. 이 운하는 몇 점일까요?",
      play: {
        init: () => ({}),
        view: (s, done) =>
          map(130, [
            road({ from: [110, 66], to: [340, 66], own: ME }),
            town({ x: 110, y: 58, name: "시티", region: "west", slots: [{ b: tile(S.COTTON, 1, { done: true }) }, { b: tile(S.BRASS, 1, { done: true, seat: RIVAL }) }, { b: tile(S.IRON, 1, { cubes: 3 }) }] }),
            port({ x: 350, y: 64, name: "패딩턴", gift: "수입 +2칸", buyers: [{ goods: S.COTTON }] }),
          ]) + G.row(...[2, 3, 5, 6].map((n) => G.btn("score", n, `${n}점`, done && n === 5 ? "on" : ""))),
        act: (s, what, arg) => {
          if (arg === "2") return G.no("거래소가 2점이고, 시티에 완성된 건물도 있어요.");
          if (arg === "3") return G.no("시티의 건물만 세면 3점이에요. 반대쪽 거래소도 셉니다.");
          if (arg === "6") return G.no("제철소는 아직 철이 남아 완성되지 않았어요.");
          return G.yes("방직소 1 + 봇의 공장 2 + 거래소 2 = 5점. 게임에서는 내 점수 옆 **예상** 칸이 이 계산을 대신해 줍니다.");
        },
        solve: [["score", 5]],
      },
    },
    {
      h: "적게 쓴 사람이 먼저",
      d: "라운드가 끝나면 이번 라운드에 **돈을 적게 쓴 사람부터** 다음 차례를 합니다. 그러면 연달아 네 번 행동할 수도 있어요. 다음 라운드에 먼저 할 사람은 누구일까요?",
      play: {
        init: () => ({}),
        view: (s, done) =>
          G.row(
            G.seat("봇 가온", { icon: "🤖", note: "씀 £17", what: "who", off: done }),
            G.seat("나", { icon: "🙂", note: "씀 £5", what: "who", cls: done ? "on" : "", off: done }),
            G.seat("봇 다솜", { icon: "🤖", note: "씀 £12", what: "who", off: done })
          ),
        act: (s, what, arg) => (arg === "나" ? G.yes("£5만 쓴 내가 먼저입니다. 방금 마지막에 했다면 두 차례를 이어서 하는 셈이에요. 그런 다음 모두 수입만큼 돈을 받습니다.") : G.no("가장 적게 쓴 사람을 찾아보세요.")),
        solve: [["who", "나"]],
      },
    },
    {
      h: "첫 판은 이렇게",
      d: "**돈이 없으면 일찍 빌리세요.** 빚은 갚지 않아도 되고, 초반에는 수입이 금세 돌아옵니다. **석탄장이나 제철소**를 먼저 지어 수입을 올리고, 그다음 상인이 사는 물건을 골라 거래소까지 이으세요. 무엇을 할지 막막하면 방 설정에서 팁을 켜 두면 됩니다.",
      v: () =>
        G.row(G.chip("💰 빚내기"), G.arrow(), G.chip("석탄장·제철소"), G.arrow(), G.chip("거래소까지 길"), G.arrow(), G.chip("🧺 팔기")) +
        G.cap("첫 판은 방 설정의 ‘짧게’도 좋아요. 운하 시대만 하고 끝납니다."),
    },
  ];

  // The whole game in one picture: coal reaches a mill, whose cloth goes to a
  // port. Tall for the rules window.
  function pic(tall) {
    const [p, q, r] = tall ? [[110, 50], [110, 168], [110, 292]] : [[75, 74], [215, 74], [365, 78]];
    return map(
      tall ? 350 : 150,
      [
        road({ from: p, to: q, own: ME }),
        road({ from: q, to: r, own: ME }),
        town({ x: p[0], y: p[1], name: "켄싱턴", region: "west", slots: [{ b: tile(S.COAL, 1, { done: true }) }] }),
        town({ x: q[0], y: q[1], name: "시티", region: "west", slots: [{ b: tile(S.COTTON, 2) }] }),
        port({ x: r[0], y: r[1], name: "패딩턴", gift: "수입 +2칸", buyers: [{ goods: S.COTTON, jar: true }] }),
      ],
      tall ? 220 : 440
    );
  }

  window.LondonTutorial = {
    pic,
    open: () => G.open({ title: "🎓 런던 상회 튜토리얼", sub: "직접 눌러 보며 5분", steps }),
  };
})();
