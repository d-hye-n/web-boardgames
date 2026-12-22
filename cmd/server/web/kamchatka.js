// 캄차카 (kamchatka) table UI. Rendered by app.js when room.gameId ===
// "kamchatka". A turn is planned here (pair, place, rotation, animal,
// landmark) with the points it would bring, and sent as one action.
(function () {
  const { $, W, esc, sendAction, newcomers } = window.WBGUtil;
  const K = window.Kam;
  const { HABITATS, ANIMALS } = K;

  const SEATS = ["#e5484d", "#3e8bff", "#f0b429", "#30a46c", "#a05cf0", "#1fc7d4"];
  const fresh = newcomers(700);
  const freshMarket = newcomers(700);

  let lastRoom = null;
  let view = -1; // whose land is shown, -1 = mine
  let focus = null; // row of the score sheet being explained: "a0".."a4", "h0".."h4"
  let mode = ""; // "split": tile and animal apart, "wipe": choosing animals, "swap": of my own pairs
  let marked = []; // slots chosen in wipe or swap mode
  let plan = null; // the move being planned, see choose()
  let showOffer = false; // landmark cards over the board
  let landSize = 0; // tiles in my land at the last render
  let sentAt = 0; // ignore a second click while the first is on its way
  let wasMine = false;

  const game = () => lastRoom.game;
  const mine = (g) => (g.mySeat >= 0 ? g.players[g.mySeat] : null);
  const send = (type, payload) => {
    if (performance.now() - sentAt < 700) return;
    sentAt = performance.now();
    sendAction(type, payload);
  };
  // "연어를", "불곰을": the particle by the last syllable.
  const josa = (word, closed, open) => word + ((word.charCodeAt(word.length - 1) - 0xac00) % 28 ? closed : open);
  const signed = (n) => (n > 0 ? `+${n}` : String(n));

  // ==================== THE PLAN ====================
  // plan = { from: "market" | "supply" | "keys", tile, animal: slots,
  //          t, a: the tile and the animal's kind,
  //          at: {q, r} | null, rot, settle: {q, r} | null, back: bool,
  //          mark: {habitat, card} | null, size: tiles in my land }
  function choose(from, tile, animal) {
    const g = game();
    const list = from === "market" ? g.market : from === "supply" ? mine(g).supply : g.keys;
    const t = from === "keys" ? list[tile] : tile >= 0 && list[tile].tile;
    const a = from === "keys" || animal < 0 ? -1 : list[animal].animal;
    const same = plan && plan.from === from && plan.t && t && plan.t.id === t.id;
    plan = { from, tile, animal, t: t || null, a, at: same ? plan.at : null, rot: same ? plan.rot : 0, settle: null, back: false, mark: null, size: mine(g).cells.length };
  }

  // Keeps the plan while the table changes, unless its pieces are gone.
  function keepPlan(g) {
    const me = mine(g);
    if (!plan) return;
    const list = !me || g.finished ? [] : plan.from === "market" ? g.market : plan.from === "supply" ? me.supply || [] : g.keys || [];
    const t = plan.from === "keys" ? list[plan.tile] : list[plan.tile] && list[plan.tile].tile;
    const ok =
      list.length &&
      (plan.from === "keys") === (g.phase === "keystone") &&
      me.cells.length === plan.size &&
      (plan.tile < 0 || (t && plan.t && t.id === plan.t.id)) &&
      (plan.animal < 0 || (list[plan.animal] && list[plan.animal].animal === plan.a));
    if (!ok) plan = null;
  }

  const cost = () => (plan && plan.from === "market" && plan.tile >= 0 && plan.animal >= 0 && plan.tile !== plan.animal ? 1 : 0);
  const pieces = () => plan && plan.t && (plan.from === "keys" || plan.animal >= 0);

  // My land with the plan carried out, and what comes of it.
  function outlook(g) {
    const me = mine(g);
    const out = { cells: me.cells, ghost: null, homes: [], marks: me.marks, nature: me.nature, builds: [] };
    if (!plan || !plan.t || !plan.at) return out;
    const ghost = { ...plan.t, q: plan.at.q, r: plan.at.r, rot: plan.rot, animal: -1, mark: -1 };
    const L = K.survey([...me.cells, ghost]);
    const i = me.cells.length;
    if (g.options.landmarks && g.phase === "play") {
      out.builds = ghost.habs.filter((h) => me.marks[h] < 0 && (g.offer[h] || []).length && K.size(L.flood(i, L.has[h], L.link[h])) >= 5);
      if (plan.mark && !out.builds.includes(plan.mark.habitat)) plan.mark = null;
    } else plan.mark = null;
    if (plan.mark) {
      ghost.mark = plan.mark.habitat;
      out.marks = me.marks.map((c, h) => (h === plan.mark.habitat ? plan.mark.card : c));
      if (plan.mark.card === 14 && plan.mark.habitat === 1) out.nature += 3;
    }
    out.nature -= cost();
    let all = [...me.cells, ghost];
    out.homes = K.homesOf(all, plan.a);
    if (plan.settle) {
      const to = all.findIndex((c) => c.q === plan.settle.q && c.r === plan.settle.r);
      if (out.homes.includes(to)) {
        all = all.map((c, k) => (k === to ? { ...c, animal: plan.a, fresh: true } : c));
        if (K.isKey(all[to])) out.nature++;
      } else plan.settle = null;
    }
    out.ghost = all[i];
    out.cells = all.slice(0, i);
    out.all = all;
    return out;
  }

  const settled = (o) => plan.a < 0 || plan.settle || plan.back || !o.homes.length;
  const ready = (g, o) => !!(pieces() && plan.at && settled(o) && mine(g).nature >= cost());
  const myTurn = (g) => (plan && plan.from === "supply" ? mine(g).extra : g.isMyTurn);

  // Points before and after, item by item.
  function gains(g, o) {
    const me = mine(g);
    const was = K.score(me.cells, g.cards, me.marks, me.nature);
    const now = K.score(o.all, g.cards, o.marks, o.nature);
    const list = [];
    now.animals.forEach((n, a) => n !== was.animals[a] && list.push([ANIMALS[a].name, n - was.animals[a]]));
    now.habitats.forEach((n, h) => n !== was.habitats[h] && list.push([HABITATS[h].name, n - was.habitats[h]]));
    now.marks.forEach((n, h) => n !== was.marks[h] && list.push([`명소 ${HABITATS[h].mark}`, n - was.marks[h]]));
    if (now.nature !== was.nature) list.push(["눈꽃", now.nature - was.nature]);
    return { was, now, list, total: now.total - was.total };
  }

  function confirm() {
    const g = game();
    const o = outlook(g);
    if (!plan || !myTurn(g) || !ready(g, o)) return;
    const lay = { ...plan.at, rot: plan.rot, settle: plan.settle, mark: plan.mark };
    if (plan.from === "keys") send("keystone", { tile: plan.tile, ...lay });
    else if (plan.from === "supply") send("supply", { index: plan.tile, ...lay });
    else send("take", { tile: plan.tile, animal: plan.animal, ...lay });
    window.SoundFX.clack();
  }

  // ==================== CLICKS ====================
  const actions = {
    pair(arg) {
      const g = game();
      const i = Number(arg);
      if (mode === "wipe") return actions.token(arg);
      if (!mine(g) || g.phase !== "play") return;
      if (mode === "split") return;
      const off = plan && plan.from === "market" && plan.tile === i && plan.animal === i && !plan.at;
      if (off) plan = null;
      else choose("market", i, i);
      window.SoundFX.hold(!off);
    },
    tile(arg) {
      if (mode !== "split") return actions.pair(arg);
      choose("market", Number(arg), plan && plan.from === "market" ? plan.animal : -1);
      window.SoundFX.hold(true);
    },
    token(arg) {
      const i = Number(arg);
      if (mode === "wipe") marked = marked.includes(i) ? marked.filter((x) => x !== i) : [...marked, i];
      else if (mode === "split") {
        const at = plan && plan.from === "market" && plan.t ? plan : null;
        choose("market", at ? at.tile : -1, i);
      } else return actions.pair(arg);
      window.SoundFX.hold(true);
    },
    key(arg) {
      if (!mine(game())) return;
      choose("keys", Number(arg), -1);
      window.SoundFX.hold(true);
    },
    supply(arg) {
      const i = Number(arg);
      if (mode === "swap") {
        marked = marked.includes(i) ? marked.filter((x) => x !== i) : [...marked, i].slice(-2);
      } else {
        mode = "";
        choose("supply", i, i);
      }
      window.SoundFX.hold(true);
    },
    spot(arg) {
      const g = game();
      if (!plan || !plan.t) return;
      const [q, r] = arg.split(",").map(Number);
      plan.at = { q, r };
      plan.rot = K.bestRotation(mine(g).cells, plan.t, plan.at);
      plan.settle = null;
      plan.mark = null;
      window.SoundFX.clack();
    },
    turn(arg) {
      if (!plan || !plan.at || plan.t.habs.length < 2) return;
      // Turning clockwise lowers rot, which counts anticlockwise.
      plan.rot = (plan.rot + 6 - Number(arg)) % 6;
      plan.mark = null;
      window.SoundFX.hold(true);
    },
    home(arg) {
      const all = [...mine(game()).cells, plan.at];
      const { q, r } = all[Number(arg)];
      plan.settle = plan.settle && plan.settle.q === q && plan.settle.r === r ? null : { q, r };
      plan.back = false;
      window.SoundFX.hold(!!plan.settle);
    },
    back() {
      plan.back = !plan.back;
      plan.settle = null;
    },
    offer() {
      showOffer = !showOffer;
    },
    mark(arg) {
      const [habitat, card] = arg.split(",").map(Number);
      plan.mark = plan.mark && plan.mark.habitat === habitat && plan.mark.card === card ? null : { habitat, card };
      if (plan.mark && plan.settle && plan.settle.q === plan.at.q && plan.settle.r === plan.at.r) plan.settle = null;
      showOffer = false;
      window.SoundFX.clack();
    },
    mode(arg) {
      mode = mode === arg ? "" : arg;
      marked = [];
      plan = null;
    },
    free() {
      send("wipe");
      window.SoundFX.roll();
    },
    wipe() {
      if (!marked.length) return;
      send("nature_wipe", { slots: marked });
      window.SoundFX.roll();
      mode = "";
      marked = [];
    },
    swap() {
      if (marked.length !== 2) return;
      send("supply_swap", { a: marked[0], b: marked[1] });
      mode = "";
      marked = [];
    },
    undo() {
      plan = null;
      mode = "";
      marked = [];
    },
    tip() {
      const g = game();
      const t = g.tip;
      if (!t) return;
      mode = "";
      marked = [];
      if (t.kind === "nature_wipe") {
        mode = "wipe";
        marked = t.slots || [];
        return;
      }
      if (t.kind === "wipe") return;
      if (t.kind === "keystone") choose("keys", t.tile, -1);
      else if (t.kind === "supply") choose("supply", t.index, t.index);
      else choose("market", t.tile, t.animal);
      Object.assign(plan, { at: { q: t.q, r: t.r }, rot: t.rot, settle: t.settle || null, mark: t.mark || null, back: !t.settle && t.kind !== "keystone" });
      view = -1;
    },
    confirm,
    see(arg) {
      const g = game();
      view = Number(arg) === g.mySeat ? -1 : Number(arg);
    },
    focus(arg) {
      focus = focus === arg ? null : arg;
    },
    rules: () => openRules(),
  };
  // What a click may do while someone else's land is shown.
  const anywhere = new Set(["see", "focus", "rules"]);

  function click(e) {
    const el = e.target.closest("[data-km]");
    if (!el || !lastRoom || !lastRoom.game || el.disabled) return;
    const fn = actions[el.dataset.km];
    if (!fn) return;
    const planning = !anywhere.has(el.dataset.km);
    if (planning && view >= 0) view = -1;
    fn(el.dataset.arg);
    draw(game());
  }

  // ==================== RENDER ====================
  function render(room) {
    const old = lastRoom;
    lastRoom = room;
    const g = room.game;
    if (!g) return;
    if (!old || old.code !== room.code || !old.game || old.game.seq > g.seq) {
      plan = null;
      mode = "";
      marked = [];
      view = -1;
      focus = null;
    }
    sentAt = 0;
    // A mode ends with the move it was for, and without a snowflake to pay it.
    const size = mine(g) ? mine(g).cells.length : 0;
    if (size !== landSize || !size || !mine(g).nature || (mode === "wipe" && !g.isMyTurn)) {
      mode = "";
      marked = [];
    }
    landSize = size;
    keepPlan(g);
    if (view >= g.players.length) view = -1;
    if (g.isMyTurn && !wasMine && g.players.length > 1) window.SoundFX.turn();
    wasMine = g.isMyTurn;

    $("km-room-badge").textContent = `방 ${room.code}`;
    $("km-round-badge").textContent = g.finished ? "게임 종료" : g.phase === "keystone" ? "준비" : `${g.round} / ${g.rounds} 차례`;
    $("km-tiles-badge").textContent = `타일 ${g.tiles}장`;
    $("km-goal-badge").classList.toggle("hidden", !g.scenario);
    $("km-goal-badge").textContent = `🎯 시나리오 ${g.scenario}`;
    $("km-spectator-badge").classList.toggle("hidden", g.mySeat >= 0);
    W().updateTimerBadge();
    const scope = `${room.code}/${room.matches}`;
    freshMarket.see(scope, [...g.market.map((m, i) => (m.tile ? `t${m.tile.id}` : `x${i}`)), ...g.market.map((m, i) => `m${i}:${m.tile ? m.tile.id : ""}:${m.animal}`)]);
    const v = g.players[seatShown(g)];
    // What I put down was already there in the plan.
    const keys = v.cells.flatMap((c) => [`c${c.q},${c.r}`, ...(c.animal >= 0 ? [`a${c.q},${c.r}`] : [])]);
    fresh.see(`${scope}/${v.seat === g.mySeat ? "me" : v.seat}`, keys, 120);

    draw(g);
    $("km-log").innerHTML = (g.log || [])
      .slice()
      .reverse()
      .map((l) => `<div class="tb-log-item">${l.seat >= 0 ? `<b style="color:${SEATS[l.seat]}">●</b> ${esc(g.players[l.seat].name)}: ` : ""}${esc(l.text)}</div>`)
      .join("");
    if (g.finished) results(room, g);
    else {
      $("modal-result").classList.add("hidden");
      hideExtra();
    }
  }

  const seatShown = (g) => (view >= 0 ? view : g.mySeat >= 0 ? g.mySeat : Math.max(0, g.turn));

  // Everything a click can change.
  function draw(g) {
    const me = mine(g);
    const o = me ? outlook(g) : null;
    const gain = o && o.ghost ? gains(g, o) : null;
    $("view-kamchatka").classList.toggle("km-fast", !!g.options.fast);
    $("view-kamchatka").classList.toggle("km-seated", g.players.length > 1);
    $("view-kamchatka").classList.toggle("km-crowd", g.players.length > 3);
    $("km-banner").className = "turn-banner" + (g.isMyTurn || (me && me.extra) ? " my-turn" : "");
    $("km-banner-text").innerHTML = banner(g, o);
    renderMarket(g);
    renderSupply(g);
    renderBoard(g, o);
    renderActions(g, o, gain);
    renderSheet(g, o, gain);
    renderDetail(g, o);
  }

  function banner(g, o) {
    const me = mine(g);
    if (g.finished) return "게임이 끝났습니다. 판 위의 이름을 누르면 각자의 땅을 볼 수 있어요.";
    const who = g.players[g.turn];
    if (g.phase === "keystone" && !g.isMyTurn) return `${esc(who.name)}님이 보금자리 타일을 고르는 중…`;
    if (mode === "wipe") return "❄ 바꿀 <b>동물</b>을 모두 누르고 ‘바꾸기’를 누르세요.";
    if (mode === "swap") return "❄ 서로 맞바꿀 내 묶음 <b>둘</b>을 누르세요.";
    if (me && plan && plan.t && plan.at) {
      if (plan.a >= 0 && !settled(o)) return `빛나는 타일 중 <b>${josa(ANIMALS[plan.a].name, "이", "가")}</b> 살 곳을 누르세요.`;
      if (plan.a >= 0 && !o.homes.length) return `${josa(ANIMALS[plan.a].name, "이", "가")} 살 수 있는 빈 타일이 없어 가방으로 돌아갑니다.`;
      return myTurn(g) ? "점수를 확인하고 <b>확정</b>을 누르세요." : `미리 놓아 보는 중 · 지금은 ${esc(who.name)}님 차례`;
    }
    if (me && plan && plan.t) return "점선으로 표시된 <b>빈자리</b>를 눌러 타일을 놓으세요.";
    if (g.phase === "keystone") return "가질 <b>보금자리 타일</b>을 하나 고르세요. 마지막 사람부터 거꾸로 고릅니다.";
    if (mode === "split") return "❄ 눈꽃 1개로 <b>타일과 동물을 따로</b> 고르세요.";
    if (g.isMyTurn) return "<b>내 차례</b> — 타일과 동물 한 쌍을 고르세요.";
    if (me && me.extra) return "내 묶음에서 <b>한 쌍을 더</b> 놓을 수 있어요 (다음 내 차례 전까지).";
    return `${esc(who.name)}님 차례입니다${me ? " · 기다리는 동안 미리 놓아 볼 수 있어요" : ""}`;
  }

  // A tile and an animal as they lie on the table.
  const tileSVG = (t, cls = "", fx = "") =>
    `<svg class="km-tile ${cls}" viewBox="-46 -52 92 104" ${fx}>${t ? K.tileArt({ ...t, rot: 0 }) + K.homesArt(t) : `<polygon class="km-gone" points="${K.HEX(48)}"/>`}</svg>`;
  const tileTitle = (t) => (t ? `${t.habs.map((h) => HABITATS[h].name).join("·")} 타일, 살 수 있는 동물: ${t.animals.map((a) => ANIMALS[a].name).join(", ")}` : "");
  const tokenSVG = (a, cls = "", fx = "") => (a >= 0 ? `<span class="km-token ${cls}" ${fx}>${K.animalIcon(a)}</span>` : `<span class="km-token none"></span>`);

  function renderMarket(g) {
    const el = $("km-market");
    const me = mine(g);
    if (g.phase === "keystone") {
      el.className = "km-market keys";
      el.style.setProperty("--n", g.keys.length);
      el.innerHTML = g.keys
        .map((t, i) => `<button type="button" class="km-pair ${plan && plan.from === "keys" && plan.tile === i ? "on" : ""}" data-km="key" data-arg="${i}" title="${tileTitle(t)}" ${me ? "" : "disabled"}>${tileSVG(t)}</button>`)
        .join("");
      return;
    }
    el.className = `km-market ${mode}`;
    el.style.setProperty("--n", 4);
    const from = plan && plan.from === "market" ? plan : { tile: -1, animal: -1 };
    el.innerHTML = g.market
      .map((m, i) => {
        const whole = mode !== "split" && mode !== "wipe" && from.tile === i && from.animal === i;
        const onTile = mode === "split" || from.tile !== from.animal ? from.tile === i : false;
        const onAnimal = mode === "wipe" ? marked.includes(i) : (mode === "split" || from.tile !== from.animal) && from.animal === i;
        const id = m.tile ? m.tile.id : "";
        return `<div class="km-pair ${whole ? "on" : ""} ${me && !g.finished ? "" : "off"}" data-km="pair" data-arg="${i}" role="button" tabindex="${me ? 0 : -1}" title="${tileTitle(m.tile)}">
            <span class="km-half ${onTile ? "on" : ""}" data-km="tile" data-arg="${i}">${tileSVG(m.tile, "", freshMarket.attr(`t${id}`, "deal"))}</span>
            <span class="km-half ${onAnimal ? "on" : ""} ${g.isMyTurn && (g.triple || []).includes(i) ? "same" : ""}" data-km="token" data-arg="${i}">${tokenSVG(m.animal, "", freshMarket.attr(`m${i}:${id}:${m.animal}`, "pop"))}</span>
          </div>`;
      })
      .join("");
  }

  // The fast game: five pairs of one's own.
  function renderSupply(g) {
    const el = $("km-supply");
    const p = g.players[seatShown(g)];
    el.classList.toggle("hidden", !g.options.fast);
    if (!g.options.fast) return;
    const own = p.seat === g.mySeat;
    const list = p.supply || [];
    el.innerHTML = `<span class="km-supply-name">${own ? "내 묶음" : "묶음"}<small>${own && p.extra ? "지금 놓을 수 있어요" : "차례 뒤에 한 쌍씩"}</small></span>${Array.from({ length: 5 }, (_, i) => {
      const m = list[i];
      if (!m) return `<span class="km-pair small gone"></span>`;
      const on = mode === "swap" ? marked.includes(i) : plan && plan.from === "supply" && plan.tile === i;
      return `<button type="button" class="km-pair small ${on ? "on" : ""}" data-km="supply" data-arg="${i}" ${own ? "" : "disabled"} title="${tileTitle(m.tile)}">${tileSVG(m.tile)}${tokenSVG(m.animal)}</button>`;
    }).join("")}`;
  }

  function renderBoard(g, o) {
    const seat = seatShown(g);
    const p = g.players[seat];
    const own = seat === g.mySeat;
    const showing = own && o ? o : { cells: p.cells, ghost: null, homes: [] };
    const cells = showing.ghost ? showing.all : p.cells;
    let lit = null;
    if (focus) {
      const L = K.survey(cells);
      const i = Number(focus[1]);
      if (focus[0] === "a") lit = K.animalScore(L, i, g.cards[i]).groups.reduce((m, x) => m | x.cells, 0);
      else {
        const card = own ? showing.marks[i] : p.marks[i];
        const [a = 0, b = 0] = L.corridors(i);
        lit = card === 8 ? a | b : a;
      }
    }
    const placing = own && plan && plan.t && !g.finished;
    const land = K.land(showing.cells, {
      ghost: showing.ghost,
      spots: placing,
      homes: placing && plan.at && plan.a >= 0 ? showing.homes : [],
      lit,
      settled: !!(placing && plan.settle),
      fx: (key, kind) => fresh.attr(key, kind),
    });
    $("km-land").innerHTML = land;
    // Whose land it is: tabs on top of it.
    const tabs = $("km-seats");
    tabs.className = `km-seats ${g.players.length < 2 ? "hidden" : g.players.length > 3 ? "many" : ""}`;
    tabs.style.setProperty("--n", g.players.length);
    tabs.innerHTML = g.players
      .map((x) => {
        const on = x.seat === seat;
        const turn = !g.finished && x.seat === g.turn;
        const hint = on ? "보는 중" : x.seat === g.mySeat ? "돌아가기" : "땅 보기";
        return `<button type="button" class="${on ? "on" : ""} ${turn ? "acting" : ""}" style="--seat:${SEATS[x.seat]}" data-km="see" data-arg="${x.seat}" aria-pressed="${on}" title="${esc(x.name)}"><span><b>${x.seat === g.mySeat ? "내 땅" : esc(x.name)}</b><small>${turn ? `▶ 차례<em> · ${hint}</em>` : hint}</small></span><strong>${x.score.total}<small>점</small></strong></button>`;
      })
      .join("");
    $("km-owner").innerHTML =
      own || g.mySeat < 0 ? "" : `${esc(p.name)}님의 땅을 보는 중 <button type="button" class="btn btn-xs btn-secondary" data-km="see" data-arg="${g.mySeat}">내 땅으로</button>`;
    $("km-nature").innerHTML = `${K.snow}<b>${own && o ? o.nature : p.nature}</b>`;

    const box = $("km-offer");
    const open = showOffer && showing.builds && showing.builds.length && own;
    if (!open) showOffer = false;
    box.classList.toggle("hidden", !open);
    if (open) {
      const L = K.survey(showing.all);
      box.innerHTML = `<div class="km-offer-head"><b>이 타일에 세울 명소</b><small>지형마다 하나 · 명소 타일에는 동물이 못 살아요</small><button type="button" class="btn btn-xs btn-ghost" data-km="offer">닫기</button></div>${showing.builds
        .map(
          (h) =>
            `<div class="km-offer-row"><span class="km-offer-hab">${K.icon(`km-m${h}`)}<small>${HABITATS[h].mark}</small></span>${g.offer[h]
              .map((c) => {
                const [title, rule, badge] = K.markCard(h, c);
                const on = plan.mark && plan.mark.habitat === h && plan.mark.card === c;
                return `<button type="button" class="km-markcard ${on ? "on" : ""}" data-km="mark" data-arg="${h},${c}"><b>${esc(title)}</b><small>${esc(rule)}</small><i>${markNow(L, h, c)} <em>${esc(badge)}</em></i></button>`;
              })
              .join("")}</div>`
        )
        .join("")}`;
    }
  }

  // What a landmark card is worth in a land right now.
  function markNow(L, h, c) {
    const [, b = 0] = L.corridors(h).map(K.size);
    if (c === 14 && h === 1) return "눈꽃 +3";
    return `지금 +${c === 8 ? b : c === 9 ? 2 : K.markScore(L, h, c)}점`;
  }

  function renderActions(g, o, gain) {
    const me = mine(g);
    const note = $("km-gain");
    if (!me) {
      note.textContent = "관전 중입니다.";
      $("km-buttons").innerHTML = "";
      return;
    }
    if (gain) {
      note.innerHTML = gain.list.length
        ? `<b class="km-total ${gain.total < 0 ? "bad" : ""}">${signed(gain.total)}점</b> ${gain.list.map(([k, v]) => `<span class="${v < 0 ? "bad" : ""}">${k} ${signed(v)}</span>`).join("")}`
        : `<span class="km-quiet">아직 오르는 점수가 없어요.</span>`;
    } else if (g.isMyTurn && g.triple && g.triple.length && !plan) {
      note.innerHTML = `<span class="km-quiet">${ANIMALS[g.market[g.triple[0]].animal].name} 세 마리! 원하면 한 번 무료로 바꿀 수 있어요.</span>`;
    } else note.innerHTML = `<span class="km-quiet">${g.finished ? "" : "놓을 자리를 고르면 얻을 점수가 여기 나옵니다."}</span>`;

    const btn = (km, label, { on = false, off = false, cls = "btn-secondary", arg = "", title = "" } = {}) =>
      `<button type="button" class="btn btn-sm ${cls} ${on ? "on" : ""}" data-km="${km}" data-arg="${arg}" title="${title}" ${off ? "disabled" : ""}>${label}</button>`;
    const placed = !!(plan && plan.at);
    const turns = placed && plan.t.habs.length > 1;
    const play = g.phase === "play" && !g.finished;
    const list = [];
    if (mode === "wipe") {
      list.push(btn("wipe", `❄ ${marked.length}마리 바꾸기`, { off: !marked.length || !g.isMyTurn, cls: "btn-gold" }), btn("mode", "취소", { arg: "wipe" }));
    } else if (mode === "swap") {
      list.push(btn("swap", "❄ 맞바꾸기", { off: marked.length !== 2, cls: "btn-gold" }), btn("mode", "취소", { arg: "swap" }));
    } else if (placed) {
      list.push(btn("turn", "↺", { off: !turns, arg: -1, title: "왼쪽으로 돌리기 (Shift+R)" }), btn("turn", "↻", { off: !turns, arg: 1, title: "오른쪽으로 돌리기 (R)" }));
      if (g.options.landmarks && play) list.push(btn("offer", plan.mark ? `🏔 ${HABITATS[plan.mark.habitat].mark}` : "🏔 명소", { off: !o.builds.length, on: !!plan.mark, cls: o.builds.length && !plan.mark ? "btn-secondary km-call" : "btn-secondary" }));
      if (plan.a >= 0) list.push(btn("back", "동물 안 놓기", { on: plan.back, off: !o.homes.length }));
      list.push(btn("undo", "취소", { title: "Esc" }));
    } else if (play) {
      const rich = me.nature > 0;
      if (g.triple && g.triple.length && g.isMyTurn) list.push(btn("free", "같은 셋 바꾸기", { cls: "btn-secondary km-call" }));
      list.push(btn("mode", "❄ 따로 고르기", { arg: "split", on: mode === "split", off: !rich, title: "눈꽃 1개로 타일과 동물을 따로 고릅니다" }));
      list.push(btn("mode", "❄ 동물 바꾸기", { arg: "wipe", off: !rich || !g.isMyTurn, title: "눈꽃 1개로 시장의 동물을 원하는 만큼 새로 뽑습니다" }));
      if (g.options.fast) list.push(btn("mode", "❄ 묶음 맞바꾸기", { arg: "swap", off: !rich || (me.supply || []).length < 2 }));
    }
    if (g.tip && !placed && !mode) list.push(btn("tip", "💡 추천", { title: "추천하는 수를 놓아 봅니다. 확정은 직접 누릅니다" }));
    const ok = placed && myTurn(g) && ready(g, o);
    list.push(`<button type="button" class="btn btn-gold km-ok" data-km="confirm" ${ok ? "" : "disabled"}>확정${ok && gain && gain.total ? ` ${signed(gain.total)}점` : ""}</button>`);
    $("km-buttons").innerHTML = g.finished ? "" : list.join("");
  }

  // The score sheet: every card with its table, and everyone's points.
  function renderSheet(g, o, gain) {
    const seat = seatShown(g);
    const n = g.players.length;
    const el = $("km-sheet");
    el.style.setProperty("--n", n);
    el.className = `km-sheet ${n > 4 ? "many" : n > 3 ? "some" : ""}`;
    const cell = (p, value, mineNow, extra = "") => {
      const d = gain && p.seat === g.mySeat ? mineNow : 0;
      return `<span class="km-cell-pts ${p.seat === seat ? "seen" : ""} ${d > 0 ? "up" : d < 0 ? "down" : ""}">${value + d}${extra}</span>`;
    };
    const head = g.players
      .map(
        (p) =>
          `<button type="button" class="km-name ${p.seat === seat ? "seen" : ""} ${p.seat === g.turn ? "acting" : ""}" data-km="see" data-arg="${p.seat}" style="--seat:${SEATS[p.seat]}" title="${esc(p.name)}님의 땅 보기"><span>${p.seat === g.mySeat ? "나" : esc(p.name)}</span></button>`
      )
      .join("");
    const rows = [`<div class="km-row head"><span class="km-what">점수표 <small>줄을 누르면 아래에 설명이 나와요</small></span>${head}</div>`];
    const row = (id, info, cells) => rows.push(`<div class="km-row ${id[0]} ${focus === id ? "on" : ""}" ${/^[ah]\d/.test(id) ? `data-km="focus" data-arg="${id}" role="button"` : ""}><span class="km-what">${info}</span>${cells}</div>`);
    ANIMALS.forEach((a, i) => {
      const c = K.cardOf(i, g.cards[i]);
      row(`a${i}`, `${K.animalIcon(i)}<span class="km-card"><b>${c.letter ? `<em>${c.letter}</em>` : ""}${esc(c.title)}</b>${K.cardTable(c)}</span>`, g.players.map((p) => cell(p, p.score.animals[i], gain ? gain.now.animals[i] - gain.was.animals[i] : 0)).join(""));
    });
    HABITATS.forEach((h, i) => {
      const offer = g.options.landmarks ? `<small>명소 ${(g.offer[i] || []).length}장</small>` : `<small>가장 긴 구역</small>`;
      row(
        `h${i}`,
        `${K.habitatIcon(i)}<span class="km-hab"><b>${h.name}</b>${offer}</span>`,
        g.players
          .map((p) => {
            const mark = p.marks[i] >= 0 ? `<small title="명소 점수">★${p.score.marks[i]}</small>` : "";
            const bonus = p.score.bonus[i] ? `<sup title="가장 긴 구역 보너스">+${p.score.bonus[i]}</sup>` : "";
            return cell(p, p.score.habitats[i], gain ? gain.now.habitats[i] - gain.was.habitats[i] : 0, `<span>${bonus}${mark}</span>`);
          })
          .join("")
      );
    });
    row("n", `${K.snow}<span class="km-hab"><b>눈꽃</b><small>남긴 1개에 1점</small></span>`, g.players.map((p) => cell(p, p.score.nature, gain ? gain.now.nature - gain.was.nature : 0)).join(""));
    row("t", `<b>합계</b>`, g.players.map((p) => cell(p, p.score.total, gain ? gain.total : 0)).join(""));
    el.innerHTML = rows.join("");
  }

  function renderDetail(g, o) {
    const el = $("km-detail");
    el.className = "km-detail";
    const seat = seatShown(g);
    const p = g.players[seat];
    const all = seat === g.mySeat && o && o.ghost ? o.all : p.cells;
    const i = focus ? Number(focus[1]) : 0;
    if (focus && focus[0] === "a") {
      const c = K.cardOf(i, g.cards[i]);
      const s = K.animalScore(K.survey(all), i, g.cards[i]);
      const ex = K.exampleOf(i, g.cards[i]);
      const exScore = K.animalScore(K.survey(ex), i, g.cards[i]);
      el.innerHTML = `<div class="km-explain"><figure>${K.picture(ex, { lit: exScore.groups.reduce((m, x) => m | x.cells, 0) })}<figcaption>예: ${exScore.points}점</figcaption></figure>
        <div><h4>${K.animalIcon(i)} ${esc(c.title)}</h4><p>${esc(c.rule)}</p><p class="km-now">지금 <b>${s.points}점</b>${s.groups.length ? " — 점수를 내는 타일이 판에서 빛나요." : " — 아직 점수를 내는 모양이 없어요."}</p></div></div>`;
      return;
    }
    if (focus) {
      const [a = 0] = K.survey(all).corridors(i).map(K.size);
      const bonus =
        g.options.noMajority ? "" : g.players.length === 1 ? "혼자 할 때는 7칸 이상이면 +2점." : g.players.length === 2 ? "더 긴 사람이 +2점, 같으면 1점씩." : "가장 긴 사람 +3점, 둘째 +1점.";
      const marks = g.options.landmarks
        ? `<div class="km-chips">${(g.offer[i] || [])
            .map((c) => K.markCard(i, c))
            .map(([t, r, b]) => `<span title="${esc(r)}"><b>${esc(t)}</b><small>${esc(r)}</small><i>${esc(b)}</i></span>`)
            .join("")}</div>`
        : "";
      const own = p.marks[i] >= 0 ? K.markCard(i, p.marks[i]) : null;
      el.innerHTML = `<div class="km-explain hab"><div><h4>${K.habitatIcon(i)} ${HABITATS[i].name} — 가장 긴 구역 ${a}칸</h4>
        <p>같은 지형끼리 변이 맞닿아 이어진 타일 1칸에 1점. ${bonus}</p>
        ${own ? `<p class="km-now">세운 명소 <b>${esc(own[0])}</b>: ${esc(own[1])}</p>` : marks ? `<p class="km-now">새 타일로 5칸 이상 이으면 아래 명소 중 하나를 세울 수 있어요.</p>` : ""}${own ? "" : marks}</div></div>`;
      return;
    }
    const goals = p.goals && p.goals.length ? `<h4>🎯 시나리오 ${g.scenario}</h4><ul class="km-goals">${p.goals.map((x) => `<li class="${x.met ? "met" : ""}">${x.met ? "✅" : "⬜"} ${esc(x.text)}</li>`).join("")}</ul>` : "";
    if (g.finished) {
      // What everyone's points are made of.
      const add = (list) => list.reduce((x, y) => x + y, 0);
      const parts = g.players.map((x) => [add(x.score.animals), add(x.score.habitats) + add(x.score.bonus), add(x.score.marks), x.score.nature]);
      const most = Math.max(1, ...g.players.map((x) => x.score.total));
      const names = ["동물", "지형", "명소", "눈꽃"];
      if (!goals) el.className = "km-detail fill";
      const legend = names.map((x, k) => (k === 2 && !g.options.landmarks ? "" : `<span class="p${k}">${x}</span>`)).join("");
      el.innerHTML = `${goals}<h4>점수 구성 <span class="km-legend">${legend}</span></h4><div class="km-parts">${g.players
        .map((x, s) => `<b>${x.seat === g.mySeat ? "나" : esc(x.name)}</b><span>${parts[s].map((v, k) => (v > 0 ? `<i class="p${k}" style="width:${(v / most) * 100}%" title="${names[k]} ${v}점">${v}</i>` : "")).join("")}</span>`)
        .join("")}</div>`;
      return;
    }
    // The bag: how likely each animal is to come up next.
    const left = g.bag.reduce((x, y) => x + y, 0) || 1;
    const top = Math.max(1, ...g.bag);
    const bag = `<h4>다음에 나올 동물 <small>가방에 남은 수와 나올 확률</small></h4><div class="km-bag">${g.bag
      .map((k, a) => `<span title="${ANIMALS[a].name}">${K.animalIcon(a)}<b>${k}마리</b><i><u style="width:${(k / top) * 100}%;background:${ANIMALS[a].color}"></u></i><small>${Math.round((k / left) * 100)}%</small></span>`)
      .join("")}</div>`;
    el.className = `km-detail ${goals ? "" : "fill"}`;
    el.innerHTML = goals + bag;
  }

  // ==================== RESULTS & JOURNAL ====================
  const RANKS = [
    [110, "전설의 탐험가"],
    [100, "캄차카의 주인"],
    [90, "뛰어난 탐험가"],
    [80, "노련한 길잡이"],
    [70, "믿음직한 안내인"],
    [60, "좋은 출발"],
    [0, "첫 발자국"],
  ];
  const JOURNAL = "wbg_kamchatka_journal";
  const journal = () => {
    try {
      return { scenarios: {}, feats: {}, best: 0, ...JSON.parse(localStorage.getItem(JOURNAL) || "{}") };
    } catch {
      return { scenarios: {}, feats: {}, best: 0 };
    }
  };

  // Things to achieve over many games. Each gets the final state of one player.
  const count = (list, fn) => list.filter(fn).length;
  const FEATS = [
    ["base", "s80", "80점 이상", (x) => x.total >= 80],
    ["base", "s85", "85점 이상", (x) => x.total >= 85],
    ["base", "s90", "90점 이상", (x) => x.total >= 90],
    ["base", "s95", "95점 이상", (x) => x.total >= 95],
    ["base", "s100", "100점 이상", (x) => x.total >= 100],
    ["base", "s105", "105점 이상", (x) => x.total >= 105],
    ["base", "s110", "110점 이상", (x) => x.total >= 110],
    ["base", "n0", "눈꽃을 하나도 남기지 않기", (x) => x.nature === 0],
    ...ANIMALS.map((a, i) => ["base", `no${i}`, `${a.name} 없이 끝내기`, (x) => x.count[i] === 0]),
    ["base", "ten", "한 동물을 10마리 넘게 놓기", (x) => x.count.some((n) => n > 10)],
    ["base", "maj3", "지형 보너스를 3곳 이상에서 받기", (x) => count(x.bonus, (n) => n > 0) >= 3],
    ["base", "h5", "모든 지형에서 5점 이상", (x) => x.habitats.every((n) => n >= 5)],
    ["base", "h12", "한 지형에서 12점 이상", (x) => x.habitats.some((n) => n >= 12)],
    ["base", "h15", "한 지형에서 15점 이상", (x) => x.habitats.some((n) => n >= 15)],
    ["base", "a10", "모든 동물에서 10점 이상", (x) => x.animals.every((n) => n >= 10)],
    ["base", "a20", "동물 두 종에서 20점 이상", (x) => count(x.animals, (n) => n >= 20) >= 2],
    ["base", "a30", "한 동물에서 30점 이상", (x) => x.animals.some((n) => n >= 30)],
    ["base", "n5", "눈꽃 5개 이상 남기기", (x) => x.nature >= 5],
    ["base", "n10", "눈꽃 10개 이상 남기기", (x) => x.nature >= 10],
    ["base", "k0", "보금자리 타일을 모두 비워 두기", (x) => x.keysUsed === 0],
    ["base", "k3", "동물을 세 종류만 놓기", (x) => count(x.count, (n) => n > 0) === 3],
    ["mark", "s115", "115점 이상", (x) => x.total >= 115],
    ["mark", "s120", "120점 이상", (x) => x.total >= 120],
    ["mark", "s125", "125점 이상", (x) => x.total >= 125],
    ["mark", "m10", "명소에서 10점 이상", (x) => x.markSum >= 10],
    ["mark", "m15", "명소에서 15점 이상", (x) => x.markSum >= 15],
    ["mark", "m20", "명소에서 20점 이상", (x) => x.markSum >= 20],
    ["mark", "m25", "명소에서 25점 이상", (x) => x.markSum >= 25],
    ["mark", "o7", "명소 하나에서 7점 이상", (x) => x.marks.some((n) => n >= 7)],
    ["mark", "o10", "명소 하나에서 10점 이상", (x) => x.marks.some((n) => n >= 10)],
    ["mark", "all5", "명소 다섯 곳 모두 세우기", (x) => x.built === 5],
    ["mark", "row3", "명소 셋을 서로 붙여 세우기", (x) => x.markGroup >= 3],
    ["mark", "a60", "동물 점수 합계 60점 이상", (x) => x.animalSum >= 60],
    ["mark", "a65", "동물 점수 합계 65점 이상", (x) => x.animalSum >= 65],
    ["mark", "a70", "동물 점수 합계 70점 이상", (x) => x.animalSum >= 70],
    ["mark", "h35", "지형 점수 합계 35점 이상", (x) => x.habitatSum >= 35],
    ["mark", "h40", "지형 점수 합계 40점 이상", (x) => x.habitatSum >= 40],
    ["mark", "mk3", "동물을 세 종류만 놓기", (x) => count(x.count, (n) => n > 0) === 3],
    ["mark", "h7", "모든 지형에서 7점 이상", (x) => x.habitats.every((n) => n >= 7)],
    ["mark", "full", "모든 타일에 동물이나 명소 채우기", (x) => x.full],
    ["mark", "n7", "눈꽃 7개 이상 남기기", (x) => x.nature >= 7],
  ];

  function facts(p) {
    const L = K.survey(p.cells);
    const sum = (list) => list.reduce((a, b) => a + b, 0);
    const habitats = p.score.habitats.map((n, h) => n + p.score.bonus[h]);
    const markSet = p.cells.reduce((m, c, i) => (c.mark >= 0 ? m | (1 << i) : m), 0);
    return {
      total: p.score.total,
      nature: p.nature,
      animals: p.score.animals,
      animalSum: sum(p.score.animals),
      habitats,
      habitatSum: sum(habitats),
      bonus: p.score.bonus,
      marks: p.score.marks,
      markSum: sum(p.score.marks),
      built: count(p.marks, (c) => c >= 0),
      markGroup: Math.max(0, ...L.groups(markSet).map(K.size)),
      count: L.on.map(K.size),
      keysUsed: K.size(L.keys & L.taken),
      full: p.cells.every((c) => c.animal >= 0 || c.mark >= 0),
    };
  }

  // Writes a finished game down; returns the feats that are new.
  let written = "";
  let news = [];
  function writeDown(room, g) {
    const key = `${room.code}/${room.matches}/${g.seq}`;
    if (written === key) return news;
    written = key;
    news = [];
    const me = mine(g);
    if (!me) return news;
    const j = journal();
    const x = facts(me);
    j.best = Math.max(j.best, x.total);
    if (g.scenario && me.goals.every((o) => o.met)) {
      if (!j.scenarios[g.scenario]) news.push(`시나리오 ${g.scenario} 통과`);
      j.scenarios[g.scenario] = Math.max(j.scenarios[g.scenario] || 0, x.total);
    }
    // The easy cards for all animals do not count, nor the landmark feats without landmarks.
    if (!["family", "middle"].includes(g.options.cards) || g.scenario) {
      FEATS.forEach(([set, id, text, met]) => {
        if ((set === "base" || g.options.landmarks) && !j.feats[`${set}-${id}`] && met(x)) {
          j.feats[`${set}-${id}`] = 1;
          news.push(text);
        }
      });
    }
    localStorage.setItem(JOURNAL, JSON.stringify(j));
    return news;
  }

  function hideExtra() {
    const el = $("km-result");
    if (el) el.remove();
  }

  function results(room, g) {
    const got = writeDown(room, g);
    W().renderResultModal(g);
    hideExtra();
    const me = mine(g);
    const solo = g.players.length === 1;
    const x = document.createElement("div");
    x.id = "km-result";
    const parts = [];
    if (solo) {
      const total = g.players[0].score.total;
      const [, rank] = RANKS.find(([n]) => total >= n);
      const next = [...RANKS].reverse().find(([n]) => n > total);
      $("result-title").textContent = `${total}점 · ${rank}`;
      $("result-subtitle").textContent = next ? `${next[0]}점이면 ‘${next[1]}’` : "더 오를 곳이 없는 점수입니다!";
    }
    if (g.scenario && me) {
      const pass = me.goals.every((o) => o.met);
      parts.push(`<div class="km-result-box ${pass ? "pass" : ""}"><b>${pass ? `🎉 시나리오 ${g.scenario} 통과!` : `시나리오 ${g.scenario} 실패`}</b><ul class="km-goals">${me.goals.map((o) => `<li>${o.met ? "✅" : "❌"} ${esc(o.text)}</li>`).join("")}</ul></div>`);
    }
    if (got.length) parts.push(`<div class="km-result-box pass"><b>📔 탐험 일지에 새로 적었어요</b><p>${got.map(esc).join(" · ")}</p></div>`);
    x.innerHTML = parts.join("");
    if (parts.length) $("result-standings").after(x);
  }

  function openJournal() {
    const j = journal();
    const list = (set) =>
      FEATS.filter((f) => f[0] === set)
        .map(([, id, text]) => `<li class="${j.feats[`${set}-${id}`] ? "met" : ""}">${j.feats[`${set}-${id}`] ? "✅" : "⬜"} ${esc(text)}</li>`)
        .join("");
    const sc = (from, to) =>
      Array.from({ length: to - from + 1 }, (_, i) => i + from)
        .map((n) => `<span class="${j.scenarios[n] ? "met" : ""}">${n}<small>${j.scenarios[n] ? `${j.scenarios[n]}점` : "·"}</small></span>`)
        .join("");
    const done = Object.keys(j.feats).length;
    $("km-journal-body").innerHTML = `
      <p class="muted small">이 브라우저에만 저장됩니다. 최고 점수 <b>${j.best}점</b> · 시나리오 ${Object.keys(j.scenarios).length}/35 · 업적 ${done}/${FEATS.length}</p>
      <h4>시나리오 1–15 (기본)</h4><div class="km-stamps">${sc(1, 15)}</div>
      <h4>시나리오 16–35 (확장)</h4><div class="km-stamps">${sc(16, 35)}</div>
      <h4>업적</h4><ul class="km-goals two">${list("base")}</ul>
      <h4>명소를 켠 게임의 업적</h4><ul class="km-goals two">${list("mark")}</ul>
      <p class="muted small">‘쉬운 카드’와 ‘중간 카드’로 한 게임은 업적에 들어가지 않습니다.</p>`;
    $("modal-km-journal").classList.remove("hidden");
  }

  // ==================== LOBBY ====================
  const SETS = [
    ["first", "첫 게임", "모두 A 카드. 처음이라면 이걸로 시작하세요"],
    ["base", "기본", "동물마다 A~D 중 하나를 무작위로"],
    ["all", "확장 포함", "동물마다 A~G 중 하나를 무작위로"],
    ["pick", "직접 고르기", "원하는 카드를 고릅니다"],
    ["family", "아주 쉽게", "다섯 동물 모두 무리 크기로만 점수"],
    ["middle", "쉽게", "아주 쉽게와 같지만 두 마리부터 점수"],
  ];
  const TOGGLES = [
    ["extra", "확장 타일", "타일 45장(두 지형 보금자리 포함)과 동물 35마리를 섞습니다. 명소를 켜거나 5명 이상이면 자동으로 켜집니다"],
    ["landmarks", "명소", "지형을 5칸 이상 이으면 명소를 세워 점수를 더 받습니다"],
    ["promo", "추가 명소 카드", "명소마다 카드 3종이 더 섞입니다 (명소를 켰을 때)"],
    ["fast", "빠른 게임", "받은 5쌍을 차례 사이에 놓아 20차례를 15차례로 줄입니다"],
    ["noMajority", "지형 경쟁 끄기", "가장 긴 지형 보너스 없이 각자 땅에만 집중합니다"],
  ];

  function renderLobby(room) {
    hideExtra();
    const wrap = $("lobby-kamchatka-options");
    const show = room.gameId === "kamchatka";
    wrap.classList.toggle("hidden", !show);
    if (!show) return;
    const isHost = room.hostId === room.myId;
    const dis = isHost ? "" : "disabled";
    const { info, ...opts } = { cards: "first", pick: "AAAAA", scenario: 0, ...(room.gameOptions || {}) };
    const done = journal().scenarios;
    const option = (value, label, now) => `<option value="${value}" ${String(now) === String(value) ? "selected" : ""}>${label}</option>`;
    const range = (from, to) => Array.from({ length: to - from + 1 }, (_, i) => option(from + i, `시나리오 ${from + i}${done[from + i] ? " ✓" : ""}`, opts.scenario)).join("");
    const letters = opts.scenario && info ? info.cards : opts.cards === "pick" ? opts.pick : opts.cards === "first" ? "AAAAA" : "";
    const cards = letters
      ? `<div class="km-lobby-cards">${[...letters]
          .map((l, a) => {
            const c = K.cardOf(a, "ABCDEFG".indexOf(l));
            const pick =
              opts.cards === "pick" && !opts.scenario
                ? `<select data-km-pick="${a}" ${dis}>${[..."ABCDEFG"].map((x, i) => option(x, `${x} ${K.cardOf(a, i).title}`, l)).join("")}</select>`
                : `<b>${l} ${esc(c.title)}</b>`;
            return `<span title="${esc(c.rule)}">${K.animalIcon(a)}${pick}</span>`;
          })
          .join("")}</div>`
      : "";
    const scene = info
      ? `<div class="km-scene"><b>목표</b> 총점 ${info.total}점 이상${info.goals.map((t) => ` · ${esc(t)}`).join("")}${info.marks ? `<br><b>명소 카드</b> ${info.marks.map((l, h) => `${HABITATS[h].name} ${[...l].map((x) => K.markCard(h, "ABCDEFGHIJKL".indexOf(x))[0]).join("·")}`).join(", ")}` : ""}</div>`
      : "";
    const learned = localStorage.getItem("wbg_kamchatka_learned");
    wrap.innerHTML = `
      <div class="tabula-lobby-head"><strong>❄️ 캄차카 설정</strong><button type="button" class="btn btn-xs btn-secondary" id="km-open-journal">📔 탐험 일지</button></div>
      ${learned ? "" : `<button type="button" class="km-invite" id="km-learn"><b>🎓 처음이세요? 직접 놓아 보며 배우는 튜토리얼</b><small>타일과 동물을 놓아 보면서 5분이면 익힐 수 있어요</small></button>`}
      <label class="km-field"><span>시나리오</span><select id="km-scenario" ${dis}>${option(0, "없음 (자유 게임)", opts.scenario)}<optgroup label="기본">${range(1, 15)}</optgroup><optgroup label="확장">${range(16, 35)}</optgroup></select></label>
      ${scene}
      ${
        opts.scenario
          ? ""
          : `<label class="km-field"><span>점수 카드</span><select id="km-cards" ${dis}>${SETS.map(([id, t, d]) => option(id, `${t} — ${d}`, opts.cards)).join("")}</select></label>`
      }
      ${cards}
      ${
        opts.scenario
          ? `<p class="muted small">점수 카드와 확장 구성은 시나리오가 정합니다.</p>`
          : `<div class="rb-toggles">${TOGGLES.map(([k, t, d]) => `<label><input type="checkbox" data-km-opt="${k}" ${opts[k] ? "checked" : ""} ${dis || (k === "promo" && !opts.landmarks ? "disabled" : "")} /><span><b>${t}</b> — ${d}</span></label>`).join("")}</div>`
      }`;
    $("km-open-journal").addEventListener("click", openJournal);
    if (!learned) $("km-learn").addEventListener("click", () => window.KamTutorial.open());
    if (!isHost) return;
    const save = () => W().send({ type: "update_settings", gameOptions: opts });
    $("km-scenario").addEventListener("change", (e) => {
      opts.scenario = Number(e.target.value);
      save();
    });
    if (opts.scenario) return;
    $("km-cards").addEventListener("change", (e) => {
      opts.cards = e.target.value;
      save();
    });
    wrap.querySelectorAll("[data-km-opt]").forEach((box) =>
      box.addEventListener("change", () => {
        opts[box.dataset.kmOpt] = box.checked;
        save();
      })
    );
    wrap.querySelectorAll("[data-km-pick]").forEach((sel) =>
      sel.addEventListener("change", () => {
        const l = [...opts.pick];
        l[Number(sel.dataset.kmPick)] = sel.value;
        opts.pick = l.join("");
        save();
      })
    );
  }

  // ==================== RULES ====================
  // A field to try the scoring cards on.
  const pad = { animal: 0, card: 0, brush: 0, cells: [] };
  function field(land) {
    const out = [];
    for (let r = -2; r <= 2; r++) for (let q = Math.max(-2, -2 - r); q <= Math.min(2, 2 - r); q++) out.push({ q, r, rot: 0, habs: [4], animals: [], animal: -1, mark: -1 });
    // The example goes into the middle, as far as it fits.
    const mid = (f) => Math.round((Math.min(...land.map(f)) + Math.max(...land.map(f))) / 2);
    const r0 = mid((c) => c.r);
    const x0 = Math.round((Math.min(...land.map((c) => c.q + c.r / 2)) + Math.max(...land.map((c) => c.q + c.r / 2))) / 2 - r0 / 2);
    land.forEach((c) => {
      const to = out.find((x) => x.q === c.q - x0 && x.r === c.r - r0);
      if (to) Object.assign(to, { animal: c.animal, habs: c.habs, rot: c.rot });
    });
    return out;
  }
  function tryCard(a, card) {
    const ex = K.exampleOf(a, card);
    Object.assign(pad, { animal: a, card, brush: a, cells: field(ex) });
    const hab = K.cardOf(a, card).hab;
    if (K.cardOf(a, card).example) pad.cells.forEach((c) => (c.habs = [hab]));
    drawPad();
  }
  function drawPad() {
    const c = K.cardOf(pad.animal, pad.card);
    const s = K.animalScore(K.survey(pad.cells), pad.animal, pad.card);
    const lit = s.groups.reduce((m, x) => m | x.cells, 0);
    $("km-pad").innerHTML = `<div class="km-pad-land">${K.picture(pad.cells, { lit: lit || null, cls: "km-pad-svg" })}</div>
      <div class="km-pad-side"><h4>${K.animalIcon(pad.animal)} ${c.letter ? `${c.letter} · ` : ""}${esc(c.title)}</h4><p>${esc(c.rule)}</p>${K.cardTable(c)}
        <p class="km-pad-score"><b>${s.points}점</b></p>
        <div class="km-brushes">${ANIMALS.map((x, a) => `<button type="button" data-pad-brush="${a}" class="${pad.brush === a ? "on" : ""}" title="${x.name}">${K.animalIcon(a)}</button>`).join("")}<button type="button" data-pad-clear class="wide">비우기</button></div>
        <small class="muted">동물을 고르고 칸을 누르면 놓이고, 다시 누르면 없어집니다.</small></div>`;
    $("km-pad").querySelectorAll(".km-pad-svg > g").forEach((el, i) => (el.dataset.padCell = i));
    document.querySelectorAll("#km-gallery [data-pad-card]").forEach((b) => b.classList.toggle("on", b.dataset.padCard === `${pad.animal},${pad.card}`));
  }
  function drawGallery() {
    $("km-gallery").innerHTML = ANIMALS.map(
      (x, a) =>
        `<h4>${K.animalIcon(a)} ${x.name}</h4><div class="km-cards">${Array.from({ length: 7 }, (_, i) => {
          const c = K.cardOf(a, i);
          const ex = K.exampleOf(a, i);
          const s = K.animalScore(K.survey(ex), a, i);
          return `<button type="button" class="km-rulecard" data-pad-card="${a},${i}"><span class="km-rulepic">${K.picture(ex, { lit: s.groups.reduce((m, g) => m | g.cells, 0) })}<i>${s.points}점</i></span><b><em>${c.letter}</em>${esc(c.title)}</b><small>${esc(c.rule)}</small>${K.cardTable(c)}</button>`;
        }).join("")}</div>`
    ).join("");
  }
  function drawMarks() {
    $("km-marks").innerHTML = HABITATS.map(
      (h, i) => `<h4>${K.icon(`km-m${i}`)} ${h.name} — ${h.mark}</h4><div class="km-chips wrap">${Array.from({ length: 15 }, (_, c) => K.markCard(i, c))
        .map(([t, r, b], c) => `<span class="${c > 11 ? "promo" : ""}"><b>${esc(t)}</b><small>${esc(r)}</small><i>${esc(b)}</i></span>`)
        .join("")}</div>`
    ).join("");
  }
  function openRules() {
    if (!$("km-gallery").innerHTML) {
      drawGallery();
      drawMarks();
      $("km-rank-table").innerHTML = RANKS.map(([n, t], i) => `<tr><td>${n}점${i === RANKS.length - 1 ? "부터" : " 이상"}</td><td>${t}</td></tr>`).join("");
    }
    const g = lastRoom && lastRoom.game;
    tryCard(0, g ? Math.min(6, g.cards[0]) : 0);
    $("modal-rules-kamchatka").classList.remove("hidden");
  }

  document.addEventListener("DOMContentLoaded", () => {
    $("view-kamchatka").addEventListener("click", click);
    $("modal-rules-kamchatka").addEventListener("click", (e) => {
      const card = e.target.closest("[data-pad-card]");
      const brush = e.target.closest("[data-pad-brush]");
      const at = e.target.closest("[data-pad-cell]");
      if (card) {
        tryCard(...card.dataset.padCard.split(",").map(Number));
        $("km-pad").scrollIntoView({ block: "nearest" });
      } else if (brush) pad.brush = Number(brush.dataset.padBrush);
      else if (at) {
        const c = pad.cells[Number(at.dataset.padCell)];
        c.animal = c.animal === pad.brush ? -1 : pad.brush;
        window.SoundFX.hold(c.animal >= 0);
      } else if (e.target.closest("[data-pad-clear]")) pad.cells.forEach((c) => (c.animal = -1));
      else return;
      if (!card) drawPad();
    });
    $("km-open-tutorial").addEventListener("click", () => {
      $("modal-rules-kamchatka").classList.add("hidden");
      window.KamTutorial.open();
    });
  });

  // 1-4 choose a pair, R turns, Enter confirms, Escape takes it back.
  document.addEventListener("keydown", (e) => {
    const room = W() && W().room;
    if (!room || room.gameId !== "kamchatka" || room.status !== "playing" || !room.game || room.game.finished || !mine(room.game)) return;
    if (e.repeat || e.ctrlKey || e.metaKey || e.altKey || /^(INPUT|TEXTAREA|SELECT)$/.test(e.target.tagName)) return;
    if (document.querySelector(".modal:not(.hidden)")) return;
    const g = room.game;
    const num = /^(?:Digit|Numpad)([1-7])$/.exec(e.code);
    if (e.code === "KeyR") actions.turn(e.shiftKey ? -1 : 1);
    else if (e.key === "Escape") actions.undo();
    else if (e.key === "Enter") {
      e.preventDefault();
      confirm();
    } else if (num) {
      const i = Number(num[1]) - 1;
      if (g.phase === "keystone" ? i >= g.keys.length : i > 3) return;
      actions[g.phase === "keystone" ? "key" : mode === "split" ? "tile" : "pair"](i);
    } else return;
    view = -1;
    draw(g);
  });

  function handleEvent(ev) {
    W().applyGameEvent(ev);
    const room = lastRoom;
    if (ev.kind === "finish") window.SoundFX.bonus();
    else if (ev.kind === "mark") window.SoundFX.score();
    else if (room && ev.playerId !== room.myId) ev.kind === "wipe" ? window.SoundFX.roll() : window.SoundFX.clack();
    return true;
  }

  function reset() {
    lastRoom = null;
    plan = null;
    mode = "";
    marked = [];
    view = -1;
    focus = null;
    wasMine = false;
    hideExtra();
  }

  window.GameRegistry.register({
    id: "kamchatka",
    // Lobby badge: a snowy volcano over a river (original art).
    icon: `<rect width="40" height="40" rx="10" fill="#1c3b5c"/>
      <path d="M4 31 16 11h8l12 20z" fill="#6f6b86"/><path d="M16 11h8l4 7-3 2.5-3-3-2.5 4-3-4-2.5 2.5-2-1.5z" fill="#f5faff"/>
      <path d="M18 11q2 2.5 4 0l-.7 4-1.3 3-1.3-3z" fill="#ff7a45"/>
      <path d="M4 31q4-3 8 0t8 0 8 0 8 0v2q0 3-3 3H7q-3 0-3-3z" fill="#4c97d8"/>
      <g fill="#fff"><circle cx="8" cy="9" r="1.3"/><circle cx="31" cy="8" r="1.5"/><circle cx="34" cy="16" r="1"/><circle cx="6" cy="18" r="1"/></g>`,
    view: "kamchatka",
    prefix: "km",
    render,
    renderLobby,
    reset,
    handleEvent,
    openRules,
    openTutorial: () => window.KamTutorial.open(),
    rulesModal: "modal-rules-kamchatka",
    brief: {
      noButton: true, // the window has its own
      lines: [
        "차례마다 시장에서 **타일과 동물 한 쌍**을 골라 내 땅에 놓습니다.",
        "동물마다 **좋아하는 배치**가 다릅니다. 같은 지형을 길게 이어도 점수예요.",
        "20차례가 끝나면 동물, 지형, 남은 눈꽃을 더해 **점수가 가장 높은 사람**이 이깁니다.",
      ],
      pic: () => {
        const G = window.Guide;
        return `<div class="gd-row km-brief">${[0, 1, 2, 3, 4].map((a) => K.icon(`km-a${a}`)).join("")}</div>` + G.row(G.chip("고르기 → 놓기 → 점수", "gold"));
      },
    },
    seatColors: SEATS,
    options: { defaultMaxPlayers: 4 },
  });
  window.KamTable = { tileSVG, tokenSVG, tileTitle, josa };
})();
