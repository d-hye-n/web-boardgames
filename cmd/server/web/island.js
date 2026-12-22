// 개척의 섬 table UI. Rendered by app.js when room.gameId === "island".
(function () {
  const { $, W, esc, sendAction, newcomers } = window.WBGUtil;
  const newPieces = newcomers(600); // roads, buildings and the robber
  const newCounts = newcomers(750); // my resources and everyone's points

  const RES = ["wood", "brick", "sheep", "wheat", "ore"];
  const RES_LABEL = { wood: "나무", brick: "흙", sheep: "양털", wheat: "밀", ore: "철", desert: "사막", any: "아무 자원" };
  const RES_ICON = { any: "?" };
  [...RES, "desert"].forEach((r) => (RES_ICON[r] = window.WBGArt.use(`res-${r}`, "is-ric")));
  // The same picture inside the board SVG, centred on (x, y).
  const resArt = (r, x, y, size) => `<use href="#art-res-${r}" x="${x - size / 2}" y="${y - size / 2}" width="${size}" height="${size}"/>`;
  const RES_COLOR = { wood: "#2e7d4f", brick: "#b65a35", sheep: "#8fc45a", wheat: "#e6c24a", ore: "#8b95a3", desert: "#dcc89a" };
  const SEAT_COLOR = ["#d64545", "#2f6fd6", "#e8891d", "#8a4fd0"];
  const COST = {
    road: { wood: 1, brick: 1 },
    settlement: { wood: 1, brick: 1, sheep: 1, wheat: 1 },
    city: { wheat: 2, ore: 3 },
    dev: { sheep: 1, wheat: 1, ore: 1 },
  };
  const DEV_HELP = {
    knight: "도적을 옮기고 그 옆 상대에게서 한 장 빼앗기. 3장 이상 쓰면 최강 기사단 경쟁",
    victory: "가지고만 있어도 1점 (게임이 끝날 때 공개)",
    road_building: "길 2개를 무료로 건설",
    monopoly: "자원 하나를 골라 모든 상대에게서 그 자원을 전부 받기",
    plenty: "은행에서 원하는 자원 2장 받기",
  };

  // Board geometry: the server sends integer board units. A tile centre is
  // (2q+r, 3r); one unit is √3/2·R across and R/2 down for hex radius R.
  const R = 50;
  const UX = (Math.sqrt(3) / 2) * R;
  const UY = 0.5 * R;
  const HEX = [
    [0, -2],
    [1, -1],
    [1, 1],
    [0, 2],
    [-1, 1],
    [-1, -1],
  ];

  let lastRoom = null;
  let draftKey = "";
  let mode = null; // "road" | "settlement" | "city" while choosing a spot
  let panel = null; // "bank" | "offer" | "monopoly" | "plenty" | "counter"
  let bankGive = null;
  let bankGet = null;
  let offerGive = {};
  let offerWant = {};
  let offerTo = null; // player ids an offer goes to (null = everyone)
  let pickRes = [];
  let discardSel = {};
  let lastMine = false;
  let lastRollSeq = null; // null until the first render, so joining never replays an old roll
  let rollTimers = [];

  const px = (x) => x * UX;
  const py = (y) => y * UY;
  const sum = (m) => RES.reduce((s, r) => s + ((m && m[r]) || 0), 0);
  const has = (res, cost) => RES.every((r) => (res[r] || 0) >= (cost[r] || 0));
  const bundle = (m) =>
    RES.filter((r) => m && m[r] > 0)
      .map((r) => `<span class="is-res" title="${RES_LABEL[r]}">${RES_ICON[r]}${m[r] > 1 ? `×${m[r]}` : ""}</span>`)
      .join("") || `<span class="is-none">없음</span>`;
  const nonZero = (m) => {
    const out = {};
    RES.forEach((r) => {
      if (m[r] > 0) out[r] = m[r];
    });
    return out;
  };

  function playerById(g, id) {
    return g.players.find((p) => p.id === id);
  }
  function nameOf(g, id) {
    const p = playerById(g, id);
    return p ? p.name : "?";
  }

  // ==================== RENDER ====================
  function render(room) {
    lastRoom = room;
    const g = room.game;
    if (!g) return;
    const myId = room.myId;
    const me = room.isSpectator ? null : g.me;
    const active = !!g.isMyTurn && !room.isSpectator; // I owe an action
    const myTurn = g.turnId === myId && !room.isSpectator;

    // A new step (turn, phase or offer) drops half-made choices.
    const key = `${g.turnNo}|${g.turnId}|${g.phase}|${g.offer ? g.offer.id : 0}`;
    if (key !== draftKey) {
      draftKey = key;
      mode = null;
      panel = null;
      discardSel = {};
      pickRes = [];
    }

    $("is-room-badge").textContent = `방 ${room.code}`;
    $("is-turn-badge").textContent = g.turnNo > 0 ? `${g.turnNo}턴` : "시작 배치";
    $("is-spectator-badge").classList.toggle("hidden", !room.isSpectator);

    if (active && !lastMine && g.phase !== "finished") window.SoundFX.turn();
    lastMine = active;

    const tip = active && room.showTips && g.tip ? g.tip : null;
    newPieces.see(room.code, [
      `rob${g.board.robber}`,
      ...g.board.edges.map((e, i) => (e.owner >= 0 ? `e${i}` : "")).filter(Boolean),
      ...g.board.verts.map((v, i) => (v.owner >= 0 ? `v${i}${v.city ? "c" : ""}` : "")).filter(Boolean),
    ]);
    newCounts.see(room.code, [...(me ? RES.map((r) => `${r}|${me.res[r] || 0}`) : []), ...g.players.map((p) => `${p.id}|${p.points}`)]);
    renderBanner(g, myId, active, myTurn);
    renderBoard(g, myTurn, tip);
    renderDice(g);
    if (lastRollSeq !== null && g.rollSeq > lastRollSeq) showRoll(g);
    lastRollSeq = g.rollSeq;
    renderHand(g, me);
    renderActions(g, me, myId, active, myTurn);
    renderPlayers(g, myId);
    renderTip(tip, room);
    renderLog(g);
    W().updateTimerBadge();

    if (g.phase === "finished") W().renderResultModal(g);
    else $("modal-result").classList.add("hidden");
  }

  function renderBanner(g, myId, active, myTurn) {
    const cur = nameOf(g, g.turnId);
    $("is-banner").className = "turn-banner" + (active ? " my-turn" : "");
    const myDiscard = (playerById(g, myId) || {}).discard || 0;
    let t;
    switch (g.phase) {
      case "finished":
        t = `🎊 ${nameOf(g, g.winnerId)}님이 10점을 달성했습니다!`;
        break;
      case "setup_settlement":
        t = myTurn ? "⭐ 시작 마을을 놓을 교차점을 고르세요 (빛나는 점)" : `${cur}님이 시작 마을을 고르는 중...`;
        break;
      case "setup_road":
        t = myTurn ? "⭐ 방금 놓은 마을에 이어 길을 놓으세요" : `${cur}님이 시작 길을 놓는 중...`;
        break;
      case "roll":
        t = myTurn ? "⭐ 내 차례! 주사위를 굴리세요" : `${cur}님의 차례 — 주사위 굴리는 중...`;
        break;
      case "discard":
        t = myDiscard ? `7이 나왔어요! 카드 ${myDiscard}장을 버리세요` : "7! 카드가 많은 사람이 절반을 버리는 중...";
        break;
      case "robber":
        t = myTurn ? "⭐ 도적을 옮길 타일을 누르세요" : `${cur}님이 도적을 옮기는 중...`;
        break;
      case "steal":
        t = myTurn ? "⭐ 자원을 빼앗을 상대를 고르세요" : `${cur}님이 빼앗을 상대를 고르는 중...`;
        break;
      case "road_building":
        t = myTurn ? `⭐ 무료 길을 놓으세요 (${g.freeRoads}개 남음)` : `${cur}님이 무료 길을 놓는 중...`;
        break;
      default:
        if (g.offer) {
          t = g.offer.fromId === myId ? "거래 제안에 대한 답을 기다리는 중..." : `🤝 ${nameOf(g, g.offer.fromId)}님의 거래 제안`;
        } else {
          t = myTurn ? "⭐ 건설하거나 거래한 뒤 차례를 마치세요" : `${cur}님이 건설·거래하는 중...`;
        }
    }
    $("is-banner-text").textContent = t;
  }

  // ==================== BOARD ====================
  function renderBoard(g, myTurn, tip) {
    const b = g.board;
    const xs = b.verts.map((v) => px(v.x));
    const ys = b.verts.map((v) => py(v.y));
    const pad = 50;
    const minX = Math.min(...xs) - pad;
    const minY = Math.min(...ys) - pad;
    const w = Math.max(...xs) - minX + pad;
    const h = Math.max(...ys) - minY + pad;

    const legalSet = new Set(myTurn ? g.legalSettlements || [] : []);
    const legalRoad = new Set(myTurn ? g.legalRoads || [] : []);
    const legalCity = new Set(myTurn ? g.legalCities || [] : []);
    const showSet = g.phase === "setup_settlement" || mode === "settlement";
    const showRoad = g.phase === "setup_road" || g.phase === "road_building" || mode === "road";
    const showCity = mode === "city";
    const robberPick = myTurn && g.phase === "robber";

    let svg = `<defs><radialGradient id="is-sea-g"><stop offset=".35" stop-color="#3fa9c9"/><stop offset="1" stop-color="#17628c"/></radialGradient>
      <pattern id="is-waves" width="46" height="26" patternUnits="userSpaceOnUse"><path d="M4 8q5-5 10 0t10 0M26 21q4-4 8 0t8 0" class="is-wave"/></pattern></defs>
      <rect x="${minX}" y="${minY}" width="${w}" height="${h}" rx="26" class="is-sea"/><rect x="${minX}" y="${minY}" width="${w}" height="${h}" rx="26" fill="url(#is-waves)"/>`;

    // Harbors: a dock off the coast edge, pointing out to sea.
    b.harbors.forEach((hb) => {
      const a = b.verts[hb.a];
      const c = b.verts[hb.b];
      const mx = (px(a.x) + px(c.x)) / 2;
      const my = (py(a.y) + py(c.y)) / 2;
      const len = Math.hypot(mx, my) || 1;
      const hx = mx + (mx / len) * 30;
      const hy = my + (my / len) * 30;
      const any = hb.res === "any";
      svg += `<line x1="${px(a.x)}" y1="${py(a.y)}" x2="${hx}" y2="${hy}" class="is-dock"/>`;
      svg += `<line x1="${px(c.x)}" y1="${py(c.y)}" x2="${hx}" y2="${hy}" class="is-dock"/>`;
      svg += `<g class="is-harbor" transform="translate(${hx},${hy})"><title>항구: ${RES_LABEL[hb.res]} ${hb.ratio}:1 교환</title>
        <circle r="16" fill="${any ? "#f6f1e3" : RES_COLOR[hb.res]}"/>
        ${any ? "" : resArt(hb.res, 0, -4, 17)}
        <text y="${any ? 1 : 10}" class="is-harbor-ratio">${hb.ratio}:1</text></g>`;
    });

    // The beach under the land, then the tiles.
    const hexPts = (t, k) => HEX.map(([dx, dy]) => `${px(t.x) + dx * UX * k},${py(t.y) + dy * UY * k}`).join(" ");
    svg += `<g class="is-surf">${b.tiles.map((t) => `<polygon points="${hexPts(t, 1.2)}"/>`).join("")}</g>`;
    svg += `<g class="is-beach">${b.tiles.map((t) => `<polygon points="${hexPts(t, 1.09)}"/>`).join("")}</g>`;
    b.tiles.forEach((t, i) => {
      const cx = px(t.x);
      const cy = py(t.y);
      const pts = hexPts(t, 0.97);
      const canRob = robberPick && i !== b.robber;
      const tipped = tip && tip.tile === i;
      svg += `<g class="is-tile ${canRob ? "is-clickable" : ""} ${tipped ? "is-tipped" : ""}" ${canRob ? `data-tile="${i}"` : ""}>
        <title>${RES_LABEL[t.res]}${t.number ? ` · ${t.number}` : ""}</title>
        <use href="#art-land-${t.res}" transform="translate(${cx} ${cy}) scale(0.975)"/>
        <polygon points="${pts}" fill="transparent" class="is-hex"/>`;
      if (t.number) {
        const hot = t.number === 6 || t.number === 8;
        const dots = 6 - Math.abs(7 - t.number);
        let pips = "";
        for (let k = 0; k < dots; k++) pips += `<circle cx="${cx + (k - (dots - 1) / 2) * 4.2}" cy="${cy + 10}" r="1.5"/>`;
        svg += `<circle cx="${cx}" cy="${cy + 2}" r="15" class="is-token"/>
          <text x="${cx}" y="${cy + 3}" class="is-num ${hot ? "hot" : ""}">${t.number}</text>
          <g class="is-pips ${hot ? "hot" : ""}">${pips}</g>`;
      }
      if (i === b.robber) {
        svg += `<g class="is-robber" transform="translate(${cx + 22},${cy + 6})"><title>도적: 이 타일은 생산하지 않습니다</title>
          <g ${newPieces.attr(`rob${i}`, "build")}><ellipse cx="0" cy="12" rx="9" ry="3.5"/><path d="M-7 11 Q-8 -2 0 -3 Q8 -2 7 11Z"/><circle cx="0" cy="-8" r="6"/></g></g>`;
      }
      svg += `</g>`;
    });

    // Roads, then the spots a road can go.
    b.edges.forEach((e, i) => {
      const a = b.verts[e.a];
      const c = b.verts[e.b];
      const x1 = px(a.x) * 0.84 + px(c.x) * 0.16;
      const y1 = py(a.y) * 0.84 + py(c.y) * 0.16;
      const x2 = px(c.x) * 0.84 + px(a.x) * 0.16;
      const y2 = py(c.y) * 0.84 + py(a.y) * 0.16;
      const seg = `x1="${x1}" y1="${y1}" x2="${x2}" y2="${y2}"`;
      const tipped = tip && tip.edge === i;
      if (e.owner >= 0) {
        svg += `<g ${newPieces.attr(`e${i}`, "build")}><line ${seg} class="is-road-shadow"/><line ${seg} class="is-road" stroke="${SEAT_COLOR[e.owner]}"/></g>`;
      } else if (showRoad && legalRoad.has(i)) {
        svg += `<line ${seg} class="is-road-spot ${tipped ? "is-tipped" : ""}"/><line ${seg} class="is-hit" data-edge="${i}"/>`;
      } else if (tipped) {
        svg += `<line ${seg} class="is-road-spot is-tipped"/>`;
      }
    });

    // Buildings and the spots a settlement or city can go.
    b.verts.forEach((v, i) => {
      const x = px(v.x);
      const y = py(v.y);
      const tipped = tip && tip.vertex === i;
      if (v.owner >= 0) {
        const cityHere = showCity && legalCity.has(i);
        const isNew = newPieces.attr(`v${i}${v.city ? "c" : ""}`, "build");
        const shape = v.city
          ? `<path ${isNew} d="M-11 9 V-3 L-5 -9 L1 -3 V-1 H11 V9Z" fill="${SEAT_COLOR[v.owner]}" class="is-bldg"/>`
          : `<path ${isNew} d="M-7 7 V-2 L0 -9 L7 -2 V7Z" fill="${SEAT_COLOR[v.owner]}" class="is-bldg"/>`;
        svg += `<g transform="translate(${x},${y})" class="${cityHere ? "is-clickable" : ""}" ${cityHere ? `data-city="${i}"` : ""}>
          ${cityHere || tipped ? `<circle r="15" class="is-spot-ring ${tipped ? "is-tipped" : ""}"/>` : ""}${shape}</g>`;
      } else if (showSet && legalSet.has(i)) {
        svg += `<g transform="translate(${x},${y})" class="is-clickable" data-vertex="${i}">
          <circle r="14" class="is-hit-circle"/><circle r="7" class="is-spot ${tipped ? "is-tipped" : ""}"/></g>`;
      } else if (tipped) {
        svg += `<circle cx="${x}" cy="${y}" r="8" class="is-spot is-tipped"/>`;
      }
    });

    const wrap = $("is-board");
    wrap.innerHTML = `<svg viewBox="${minX} ${minY} ${w} ${h}" class="is-svg" role="img" aria-label="섬 지도">${svg}</svg>`;

    wrap.querySelectorAll("[data-vertex]").forEach((el) =>
      el.addEventListener("click", () => {
        sendAction(g.phase === "setup_settlement" ? "place_settlement" : "build_settlement", { vertex: Number(el.dataset.vertex) });
        mode = null;
      })
    );
    wrap.querySelectorAll("[data-edge]").forEach((el) =>
      el.addEventListener("click", () => {
        sendAction(g.phase === "setup_road" ? "place_road" : "build_road", { edge: Number(el.dataset.edge) });
        mode = null;
      })
    );
    wrap.querySelectorAll("[data-city]").forEach((el) =>
      el.addEventListener("click", () => {
        sendAction("build_city", { vertex: Number(el.dataset.city) });
        mode = null;
      })
    );
    wrap.querySelectorAll("[data-tile]").forEach((el) =>
      el.addEventListener("click", () => sendAction("move_robber", { tile: Number(el.dataset.tile) }))
    );
  }

  function renderDice(g) {
    const el = $("is-dice");
    if (!g.dice || !g.dice[0]) {
      el.innerHTML = `<span class="is-none">아직 주사위를 굴리지 않았어요</span>`;
      return;
    }
    const total = g.dice[0] + g.dice[1];
    el.innerHTML = `
      <div class="mini-die is-die">${W().renderDiePips(g.dice[0])}</div>
      <div class="mini-die is-die">${W().renderDiePips(g.dice[1])}</div>
      <span class="is-dice-sum ${total === 7 ? "seven" : ""}">${total}</span>`;
  }

  // A roll pops up big over the board: the dice tumble, land, and the total
  // stays readable for a few seconds. It never blocks clicks underneath.
  function showRoll(g) {
    const pop = $("is-roll-pop");
    rollTimers.forEach(clearTimeout);
    rollTimers = [];
    const who = nameOf(g, g.turnId);
    const [a, b] = g.dice;
    const total = a + b;
    const face = (n, cls) => `<div class="is-big-die ${cls}">${W().renderDiePips(n)}</div>`;
    const rnd = () => 1 + Math.floor(Math.random() * 6);
    pop.className = "is-roll-pop rolling";
    pop.innerHTML = `<div class="is-roll-card"><div class="is-roll-who">${esc(who)}님의 주사위</div>
      <div class="is-roll-dice">${face(rnd(), "d1")}${face(rnd(), "d2")}</div><div class="is-roll-total">&nbsp;</div></div>`;
    const dice = pop.querySelectorAll(".is-big-die");
    let n = 0;
    const tumble = setInterval(() => {
      dice[0].innerHTML = W().renderDiePips(rnd());
      dice[1].innerHTML = W().renderDiePips(rnd());
      if (++n >= 7) clearInterval(tumble);
    }, 90);
    rollTimers.push(
      setTimeout(() => {
        clearInterval(tumble);
        dice[0].innerHTML = W().renderDiePips(a);
        dice[1].innerHTML = W().renderDiePips(b);
        pop.className = "is-roll-pop landed" + (total === 7 ? " seven" : "");
        pop.querySelector(".is-roll-total").innerHTML =
          total === 7 ? `7 <small>도적 출동!</small>` : `${total} <small>${hitsText(g, total)}</small>`;
      }, 700)
    );
    rollTimers.push(setTimeout(() => (pop.className = "is-roll-pop leaving"), 3200));
    rollTimers.push(setTimeout(() => (pop.className = "is-roll-pop hidden"), 3600));
  }

  // "숲 · 밭 생산" style hint: which tiles with this number produce now.
  function hitsText(g, total) {
    const res = [];
    g.board.tiles.forEach((t, i) => {
      if (t.number === total && i !== g.board.robber && !res.includes(t.res)) res.push(t.res);
    });
    return res.length ? res.map((r) => RES_ICON[r] + RES_LABEL[r]).join(" · ") + " 생산" : "생산 없음";
  }

  function renderHand(g, me) {
    const el = $("is-hand");
    if (!me) {
      el.innerHTML = `<span class="is-none">관전 중에는 손패가 보이지 않습니다</span>`;
      return;
    }
    const cards = RES.map(
      (r) => `<div class="is-card ${me.res[r] ? "" : "zero"}" style="--res:${RES_COLOR[r]}" title="${RES_LABEL[r]} · 은행 교환 ${me.ratios[r]}:1">
          <span class="is-card-icon">${RES_ICON[r]}</span>
          <span class="is-card-count" ${newCounts.attr(`${r}|${me.res[r] || 0}`, "bump")}>${me.res[r] || 0}</span>
          <span class="is-card-name">${RES_LABEL[r]} <small>${me.ratios[r]}:1</small></span>
        </div>`
    ).join("");
    const devs = (me.dev || [])
      .map(
        (d, i) => `<button type="button" class="is-dev ${d.playable ? "playable" : ""}" data-dev="${i}"
            title="${esc(DEV_HELP[d.kind] || "")}" ${d.playable ? "" : "disabled"}>
            <strong>${esc(d.label)}</strong><small>${d.kind === "victory" ? "보유 시 1점" : d.new ? "다음 턴부터" : d.playable ? "사용하기" : "지금은 못 써요"}</small>
          </button>`
      )
      .join("");
    el.innerHTML = `<div class="is-cards">${cards}</div>
      <div class="is-devs"><span class="is-strip-label">개척 카드${me.hiddenPoints ? ` · 숨은 ${me.hiddenPoints}점` : ""}</span>${devs || `<span class="is-none">없음</span>`}</div>`;
    el.querySelectorAll("[data-dev]").forEach((b) =>
      b.addEventListener("click", async () => {
        const d = me.dev[Number(b.dataset.dev)];
        if (!d || !d.playable) return;
        if (d.kind === "monopoly" || d.kind === "plenty") {
          panel = d.kind;
          pickRes = [];
          render(lastRoom);
          return;
        }
        const ok = await W().askConfirm({ title: `${d.label} 카드를 사용할까요?`, body: DEV_HELP[d.kind], ok: "사용" });
        if (ok) sendAction("play_dev", { card: d.kind });
      })
    );
  }

  // ==================== ACTIONS ====================
  function renderActions(g, me, myId, active, myTurn) {
    const bar = $("is-actions");
    const meView = playerById(g, myId);
    let html = "";
    if (me) {
      if (g.phase === "discard" && meView && meView.discard > 0) {
        html = discardHTML(me, meView.discard);
      } else if (g.offer) {
        html = offerHTML(g, me, myId);
      } else if (myTurn && g.phase === "roll") {
        html = `<div class="is-row">
            <button id="is-roll" class="btn btn-gold btn-lg" type="button">🎲 주사위 굴리기</button>
            ${(me.dev || []).some((d) => d.kind === "knight" && d.playable) ? `<span class="is-hint">굴리기 전에 기사 카드를 쓸 수도 있어요.</span>` : ""}
          </div>`;
      } else if (myTurn && g.phase === "steal") {
        html = `<div class="is-row"><span class="is-strip-label">빼앗을 상대</span>
          ${(g.victims || [])
            .map((id) => `<button type="button" class="btn btn-secondary btn-sm" data-steal="${esc(id)}">${esc(nameOf(g, id))} (${playerById(g, id).cards}장)</button>`)
            .join("")}</div>`;
      } else if (myTurn && g.phase === "main") {
        html = mainHTML(g, me);
      } else if (myTurn && g.phase !== "finished") {
        html = `<p class="is-hint">지도에서 빛나는 곳을 누르세요.</p>`;
      } else if (!active && g.phase !== "finished") {
        html = `<p class="is-hint">다른 사람의 차례입니다. 거래 제안이 오면 여기에서 답할 수 있어요.</p>`;
      }
    }
    bar.innerHTML = html;
    bar.classList.toggle("hidden", !me); // the space is kept for my next move
    wireActions(g, me, myId);
  }

  function mainHTML(g, me) {
    const p = me.res;
    const meP = g.players[me.seat];
    const canRoad = has(p, COST.road) && meP.roadsLeft > 0 && (g.legalRoads || []).length > 0;
    const canSet = has(p, COST.settlement) && meP.settlementsLeft > 0 && (g.legalSettlements || []).length > 0;
    const canCity = has(p, COST.city) && meP.citiesLeft > 0 && (g.legalCities || []).length > 0;
    const canDev = has(p, COST.dev) && g.devLeft > 0;
    const btn = (id, label, cost, ok, why) =>
      `<button type="button" class="is-build ${mode === id ? "on" : ""}" data-mode="${id}" ${ok ? "" : "disabled"} title="${why}">
        <strong>${label}</strong><span>${bundle(cost)}</span></button>`;
    // An open panel takes the place of the build buttons.
    const builds = `<div class="is-builds">
      ${btn("road", "길", COST.road, canRoad, canRoad ? "지도에서 놓을 곳을 고르세요" : "자원이 부족하거나 놓을 곳이 없어요")}
      ${btn("settlement", "마을 +1점", COST.settlement, canSet, canSet ? "지도에서 교차점을 고르세요" : "자원이 부족하거나, 내 길이 닿고 이웃이 빈 교차점이 없어요")}
      ${btn("city", "도시 +1점", COST.city, canCity, canCity ? "업그레이드할 내 마을을 고르세요" : "자원이 부족하거나 업그레이드할 마을이 없어요")}
      <button type="button" class="is-build" id="is-buy-dev" ${canDev ? "" : "disabled"} title="개척 카드 1장 뽑기 (남은 ${g.devLeft}장)">
        <strong>개척 카드</strong><span>${bundle(COST.dev)}</span></button>
    </div>`;
    let html = `${panel ? "" : builds}
    <div class="is-row is-main-row">
      <button type="button" class="btn btn-sm ${panel === "bank" ? "btn-gold" : "btn-secondary"}" id="is-open-bank">🏦 은행·항구</button>
      <button type="button" class="btn btn-sm ${panel === "offer" ? "btn-gold" : "btn-secondary"}" id="is-open-offer" title="이번 차례에 ${g.offersLeft}번 더 제안할 수 있어요" ${g.offersLeft > 0 ? "" : "disabled"}>🤝 거래 제안 (${g.offersLeft})</button>
      <span class="is-spacer"></span>
      <button type="button" class="btn btn-primary btn-sm" id="is-end-turn">차례 마치기 →</button>
    </div>`;
    if (mode && !panel) {
      const label = { road: "길을 놓을 자리", settlement: "마을을 지을 교차점", city: "도시로 바꿀 마을" }[mode];
      html += `<p class="is-hint">지도에서 빛나는 ${label}을(를) 누르세요. <button type="button" class="btn btn-xs btn-ghost-dark" id="is-cancel-mode">취소</button></p>`;
    }
    if (panel === "bank") html += bankHTML(g, me);
    if (panel === "offer") html += offerBuilderHTML(me, "제안 보내기", g);
    if (panel === "monopoly" || panel === "plenty") html += pickHTML(g);
    return html;
  }

  function bankHTML(g, me) {
    const giveBtns = RES.map((r) => {
      const ok = (me.res[r] || 0) >= me.ratios[r];
      return `<button type="button" class="is-pick ${bankGive === r ? "sel" : ""}" data-bank-give="${r}" ${ok ? "" : "disabled"}>${RES_ICON[r]} ${me.ratios[r]}장</button>`;
    }).join("");
    const getBtns = RES.map((r) => {
      const ok = (g.bank[r] || 0) > 0 && r !== bankGive;
      return `<button type="button" class="is-pick ${bankGet === r ? "sel" : ""}" data-bank-get="${r}" ${ok ? "" : "disabled"}>${RES_ICON[r]} 1장</button>`;
    }).join("");
    const ready = bankGive && bankGet && bankGive !== bankGet;
    return `<div class="is-panel">
      <div class="is-row"><span class="is-strip-label">줄 자원</span>${giveBtns}</div>
      <div class="is-row"><span class="is-strip-label">받을 자원</span>${getBtns}</div>
      <div class="is-row"><button type="button" class="btn btn-gold btn-sm" id="is-bank-go" ${ready ? "" : "disabled"}>교환하기</button>
      <button type="button" class="btn btn-ghost-dark btn-sm" id="is-offer-close">닫기</button>
      <span class="is-hint">기본 4:1 · 3:1 항구에 건물이 있으면 3:1 · 그 자원의 2:1 항구면 2:1</span></div>
    </div>`;
  }

  function stepper(side, m, maxOf) {
    return RES.map((r) => {
      const n = m[r] || 0;
      return `<span class="is-stepper ${n ? "on" : ""}">
        <button type="button" data-step="${side}" data-res="${r}" data-d="-1" ${n > 0 ? "" : "disabled"}>−</button>
        <span>${RES_ICON[r]}${n}</span>
        <button type="button" data-step="${side}" data-res="${r}" data-d="1" ${n < maxOf(r) ? "" : "disabled"}>+</button></span>`;
    }).join("");
  }

  function offerBuilderHTML(me, sendLabel, g) {
    const others = g ? g.players.filter((p) => p.seat !== me.seat) : [];
    const to = offerTo || others.map((p) => p.id);
    const ok = sum(offerGive) > 0 && sum(offerWant) > 0 && !RES.some((r) => offerGive[r] > 0 && offerWant[r] > 0) && (!g || to.length > 0);
    const whom = g
      ? `<div class="is-row"><span class="is-strip-label">받을 사람</span>${others
          .map((p) => `<button type="button" class="is-pick ${to.includes(p.id) ? "sel" : ""}" data-to="${esc(p.id)}">${p.isBot ? "🤖 " : ""}${esc(p.name)}</button>`)
          .join("")}</div>`
      : "";
    return `<div class="is-panel">${whom}
      <div class="is-row"><span class="is-strip-label">줄 것</span>${stepper("give", offerGive, (r) => me.res[r] || 0)}</div>
      <div class="is-row"><span class="is-strip-label">받을 것</span>${stepper("want", offerWant, () => 9)}</div>
      <div class="is-row"><button type="button" class="btn btn-gold btn-sm" id="is-offer-go" ${ok ? "" : "disabled"}>${sendLabel}</button>
      <button type="button" class="btn btn-ghost-dark btn-sm" id="is-offer-close">닫기</button>
      <span class="is-hint">같은 자원을 주고받을 수는 없어요.</span></div>
    </div>`;
  }

  function pickHTML(g) {
    const need = panel === "plenty" ? 2 : 1;
    const btns = RES.map((r) => {
      const n = pickRes.filter((x) => x === r).length;
      const ok = panel === "monopoly" || (g.bank[r] || 0) > n;
      return `<button type="button" class="is-pick ${n ? "sel" : ""}" data-pick-res="${r}" ${ok ? "" : "disabled"}>${RES_ICON[r]} ${RES_LABEL[r]}${n > 1 ? " ×2" : ""}</button>`;
    }).join("");
    return `<div class="is-panel">
      <div class="is-row"><span class="is-strip-label">${panel === "monopoly" ? "독점할 자원 1개" : "받을 자원 2장 (같은 자원 두 번도 돼요)"}</span>${btns}</div>
      <div class="is-row"><button type="button" class="btn btn-gold btn-sm" id="is-pick-go" ${pickRes.length === need ? "" : "disabled"}>카드 사용</button>
      <button type="button" class="btn btn-ghost-dark btn-sm" id="is-pick-close">취소</button></div>
    </div>`;
  }

  function discardHTML(me, need) {
    const chosen = sum(discardSel);
    const chips = RES.map((r) => {
      const have = me.res[r] || 0;
      if (!have) return "";
      const n = discardSel[r] || 0;
      return `<span class="is-stepper ${n ? "on" : ""}">
        <button type="button" data-disc="${r}" data-d="-1" ${n > 0 ? "" : "disabled"}>−</button>
        <span>${RES_ICON[r]}${n}/${have}</span>
        <button type="button" data-disc="${r}" data-d="1" ${n < have && chosen < need ? "" : "disabled"}>+</button></span>`;
    }).join("");
    return `<div class="is-panel">
      <div class="is-row"><span class="is-strip-label">버릴 카드 (${chosen}/${need})</span>${chips}</div>
      <div class="is-row"><button type="button" class="btn btn-gold btn-sm" id="is-discard-go" ${chosen === need ? "" : "disabled"}>버리기</button>
      <span class="is-hint">7이 나왔을 때 카드가 8장 이상이면 절반(내림)을 버립니다.</span></div>
    </div>`;
  }

  // The open offer, seen by its proposer or by someone answering it.
  function offerHTML(g, me, myId) {
    const o = g.offer;
    const from = nameOf(g, o.fromId);
    if (o.fromId === myId) {
      const rows = o.responses
        .map((r) => {
          const who = esc(nameOf(g, r.playerId));
          if (r.status === "accept")
            return `<div class="is-resp ok">${who}: 수락 <button type="button" class="btn btn-gold btn-xs" data-confirm="${esc(r.playerId)}">이 사람과 거래</button></div>`;
          if (r.status === "counter")
            return `<div class="is-resp counter">${who}: 역제안 — 내가 ${bundle(r.give)} 주고 ${bundle(r.want)} 받기
              <button type="button" class="btn btn-gold btn-xs" data-confirm="${esc(r.playerId)}">이 조건으로 거래</button></div>`;
          if (r.status === "reject") return `<div class="is-resp no">${who}: ${r.auto ? "해당 카드 없음" : "거절"}</div>`;
          return `<div class="is-resp wait">${who}: 생각 중...</div>`;
        })
        .join("");
      return `<div class="is-panel">
        <div class="is-row"><span class="is-strip-label">내 제안</span>${bundle(o.give)} 주고 ${bundle(o.want)} 받기</div>
        ${rows}
        <div class="is-row"><button type="button" class="btn btn-ghost-dark btn-sm" id="is-cancel-offer">제안 취소</button>
        <span class="is-hint">수락하거나 역제안한 사람 중 거래할 상대를 고르세요.</span></div>
      </div>`;
    }
    const mine = o.responses.find((r) => r.playerId === myId);
    if (!mine) return "";
    const terms = `<div class="is-row"><span class="is-strip-label">${esc(from)}님의 제안</span>나는 ${bundle(o.give)} 받고 ${bundle(o.want)} 주기</div>`;
    if (mine.status !== "pending") {
      if (mine.auto) return `<div class="is-panel">${terms}<p class="is-hint">원하는 카드가 없어서 자동으로 넘겼어요.</p></div>`;
      const label = { accept: "수락했어요", reject: "거절했어요", counter: "역제안했어요" }[mine.status];
      return `<div class="is-panel">${terms}<p class="is-hint">${label}. ${esc(from)}님의 결정을 기다리는 중...</p></div>`;
    }
    if (panel === "counter") return `<div class="is-panel">${terms}</div>${offerBuilderHTML(me, "역제안 보내기")}`;
    const canAccept = has(me.res, o.want);
    return `<div class="is-panel">${terms}
      <div class="is-row">
        <button type="button" class="btn btn-gold btn-sm" id="is-accept" ${canAccept ? "" : "disabled"}>수락</button>
        <button type="button" class="btn btn-secondary btn-sm" id="is-counter">역제안</button>
        <button type="button" class="btn btn-ghost-dark btn-sm" id="is-reject">거절</button>
        ${canAccept ? "" : `<span class="is-hint">상대가 원하는 카드가 부족해요.</span>`}
      </div></div>`;
  }

  function wireActions(g, me, myId) {
    const bar = $("is-actions");
    const on = (id, fn) => {
      const el = $(id);
      if (el) el.addEventListener("click", fn);
    };
    const all = (sel, fn) => bar.querySelectorAll(sel).forEach((b) => b.addEventListener("click", () => fn(b)));
    const rerender = () => render(lastRoom);

    on("is-roll", () => sendAction("roll"));
    on("is-end-turn", () => sendAction("end_turn"));
    on("is-buy-dev", () => sendAction("buy_dev"));
    on("is-cancel-mode", () => {
      mode = null;
      rerender();
    });
    all("[data-mode]", (b) => {
      mode = mode === b.dataset.mode ? null : b.dataset.mode;
      rerender();
    });
    all("[data-steal]", (b) => sendAction("steal", { playerId: b.dataset.steal }));

    on("is-open-bank", () => {
      panel = panel === "bank" ? null : "bank";
      bankGive = bankGet = null;
      rerender();
    });
    all("[data-bank-give]", (b) => {
      bankGive = b.dataset.bankGive;
      if (bankGet === bankGive) bankGet = null;
      rerender();
    });
    all("[data-bank-get]", (b) => {
      bankGet = b.dataset.bankGet;
      rerender();
    });
    on("is-bank-go", () => {
      sendAction("bank_trade", { res: bankGive, get: bankGet });
      bankGive = bankGet = null;
    });

    on("is-open-offer", () => {
      panel = panel === "offer" ? null : "offer";
      offerGive = {};
      offerWant = {};
      offerTo = null;
      rerender();
    });
    all("[data-step]", (b) => {
      const m = b.dataset.step === "give" ? offerGive : offerWant;
      const r = b.dataset.res;
      m[r] = Math.max(0, (m[r] || 0) + Number(b.dataset.d));
      rerender();
    });
    all("[data-to]", (b) => {
      const others = g.players.filter((p) => p.id !== myId).map((p) => p.id);
      const cur = offerTo || others.slice();
      const id = b.dataset.to;
      offerTo = cur.includes(id) ? cur.filter((x) => x !== id) : cur.concat([id]);
      rerender();
    });
    on("is-offer-close", () => {
      panel = null;
      rerender();
    });
    on("is-offer-go", () => {
      // From the responder's side when countering someone else's offer.
      const counter = g.offer && g.offer.fromId !== myId;
      const payload = { give: nonZero(offerGive), want: nonZero(offerWant) };
      if (!counter && offerTo) payload.to = offerTo.slice();
      sendAction(counter ? "respond" : "offer", payload);
      panel = null;
    });
    on("is-cancel-offer", () => sendAction("cancel_offer"));
    all("[data-confirm]", (b) => sendAction("confirm_trade", { playerId: b.dataset.confirm }));
    on("is-accept", () => sendAction("respond", { accept: true }));
    on("is-reject", () => sendAction("respond", { accept: false }));
    on("is-counter", () => {
      // Start from the mirror of the offer: I give what they want, I want what they give.
      panel = "counter";
      offerGive = {};
      offerWant = Object.assign({}, g.offer.give);
      RES.forEach((r) => {
        offerGive[r] = Math.min((g.offer.want && g.offer.want[r]) || 0, me.res[r] || 0);
      });
      rerender();
    });

    all("[data-pick-res]", (b) => {
      const r = b.dataset.pickRes;
      if (panel !== "plenty" || pickRes.length >= 2) pickRes = [r];
      else pickRes.push(r);
      rerender();
    });
    on("is-pick-close", () => {
      panel = null;
      rerender();
    });
    on("is-pick-go", () => {
      sendAction("play_dev", { card: panel, res: pickRes[0], res2: pickRes[1] || "" });
      panel = null;
    });

    all("[data-disc]", (b) => {
      const r = b.dataset.disc;
      discardSel[r] = Math.max(0, (discardSel[r] || 0) + Number(b.dataset.d));
      rerender();
    });
    on("is-discard-go", () => sendAction("discard", { cards: nonZero(discardSel) }));
  }

  // ==================== SIDE ====================
  function renderPlayers(g, myId) {
    $("is-players").innerHTML = g.players
      .map((p) => {
        const turn = p.id === g.turnId && g.phase !== "finished";
        const badges = [];
        if (p.longestRoad) badges.push(`<span class="is-badge" title="최장 교역로 +2점">🛤️ +2</span>`);
        if (p.army) badges.push(`<span class="is-badge" title="최강 기사단 +2점">🛡️ +2</span>`);
        if (p.discard) badges.push(`<span class="is-badge warn">${p.discard}장 버리기</span>`);
        if (p.response) {
          const label = { pending: "생각 중", accept: "수락", reject: "거절", counter: "역제안" }[p.response];
          badges.push(`<span class="is-badge resp-${p.response}">${label}</span>`);
        }
        return `
          <div class="is-player ${turn ? "active" : ""} ${p.id === myId ? "me" : ""}" style="--seat:${SEAT_COLOR[p.seat]}">
            <div class="is-player-head">
              <span class="is-swatch"></span>
              <span class="is-player-name">${turn ? "▶ " : ""}${p.isBot ? "🤖 " : ""}${esc(p.name)}${p.id === myId ? " (나)" : ""}</span>
              ${badges.length ? `<span class="is-badges">${badges.join("")}</span>` : ""}
              <span class="is-player-pts" ${newCounts.attr(`${p.id}|${p.points}`, "bump")}>${p.points}<small>점</small></span>
            </div>
            <div class="is-player-meta">
              <span title="자원 카드 수">🃏 ${p.cards}</span>
              <span title="개척 카드 수">📜 ${p.devCards}</span>
              <span title="사용한 기사">⚔️ ${p.knights}</span>
              <span title="가장 긴 길">🛤️ ${p.roadLen}</span>
              <span title="남은 말">남은 길 ${p.roadsLeft} · 마을 ${p.settlementsLeft} · 도시 ${p.citiesLeft}</span>
            </div>
            ${handHTML(p, g.phase === "finished" ? "" : myId)}
            ${p.dev ? `<div class="muted small">쓰지 않은 개척 카드: ${esc(p.dev.join(", "))}</div>` : ""}
          </div>`;
      })
      .join("");
  }

  // Open hands show every card; otherwise what public play has revealed.
  function handHTML(p, myId) {
    const none = `<div class="is-hand-line"></div>`; // keeps every player the same height
    if (p.id === myId) return none;
    if (p.hand) {
      return `<div class="is-hand-line" title="손패 공개">${RES.map(
        (r) => `<span class="is-mini ${p.hand[r] ? "" : "zero"}" style="--res:${RES_COLOR[r]}">${RES_ICON[r]}${p.hand[r] || 0}</span>`
      ).join("")}</div>`;
    }
    if (!p.cards) return none;
    const known = RES.filter((r) => p.known && p.known[r] > 0)
      .map((r) => `<span class="is-mini" style="--res:${RES_COLOR[r]}">${RES_ICON[r]}${p.known[r]}</span>`)
      .join("");
    const unk = p.unknown ? `<span class="is-mini unknown" title="도적에게 빼앗기거나 빼앗아 종류를 모르는 카드">?${p.unknown}</span>` : "";
    if (!known && !unk) return none; // sizes only: the room hides hands
    return `<div class="is-hand-line" title="지금까지 공개된 생산·거래·건설로 추적한 손패">${known}${unk}</div>`;
  }

  function renderTip(tip, room) {
    window.WBGUtil.tipSlot($("is-tip-card"), !!tip, room);
    if (!tip) return;
    $("is-tip-title").textContent = tip.title || "";
    $("is-tip-detail").textContent = tip.detail || "";
  }

  function renderLog(g) {
    const items = (g.log || []).slice(-14).reverse();
    $("is-log").innerHTML = items.map((e) => `<div class="is-log-row ${e.highlight ? "hl" : ""}">${esc(e.text)}</div>`).join("");
  }

  // ==================== TUTORIAL ====================
  // ==================== TUTORIAL (shared guide) ====================
  // A few pointy-top hexes for the pictures: tiles [{ q, r, res, n, robber }],
  // settlements/cities as [x, y] points in hex-size units, roads as segments.
  function miniHexes(tiles, { houses = [], cities = [], roads = [], hot = 0 } = {}) {
    const S = 34;
    const cx = (t) => S * Math.sqrt(3) * (t.q + t.r / 2);
    const cy = (t) => S * 1.5 * t.r;
    const xs = tiles.map(cx);
    const ys = tiles.map(cy);
    const minX = Math.min(...xs) - S - 6;
    const minY = Math.min(...ys) - S - 6;
    const w = Math.max(...xs) - minX + S + 6;
    const h = Math.max(...ys) - minY + S + 6;
    let svg = "";
    tiles.forEach((t) => {
      const x = cx(t);
      const y = cy(t);
      const pts = [0, 1, 2, 3, 4, 5]
        .map((k) => {
          const a = (Math.PI / 180) * (60 * k - 30);
          return `${x + S * 0.97 * Math.cos(a)},${y + S * 0.97 * Math.sin(a)}`;
        })
        .join(" ");
      const lit = hot && t.n === hot;
      svg += `<use href="#art-land-${t.res}" transform="translate(${x} ${y}) scale(${(S * 0.97) / 50})"/>`;
      svg += `<polygon points="${pts}" fill="none" stroke="${lit ? "#f6d365" : "#f3e6c4"}" stroke-width="${lit ? 5 : 2}"/>`;
      if (t.n) {
        const ink = t.n === 6 || t.n === 8 ? "#c0392b" : "#2b2b2b";
        const dots = 6 - Math.abs(7 - t.n);
        svg += `<circle cx="${x}" cy="${y + 2}" r="12" fill="#f6f1e3"/><text x="${x}" y="${y + 4}" text-anchor="middle" font-size="11" font-weight="800" fill="${ink}">${t.n}</text>`;
        for (let k = 0; k < dots; k++) svg += `<circle cx="${x + (k - (dots - 1) / 2) * 3.4}" cy="${y + 8.5}" r="1.25" fill="${ink}"/>`;
      }
      if (t.robber) svg += `<g class="is-robber" transform="translate(${x + 17},${y + 2}) scale(0.85)"><ellipse cx="0" cy="12" rx="9" ry="3.5"/><path d="M-7 11 Q-8 -2 0 -3 Q8 -2 7 11Z"/><circle cx="0" cy="-8" r="6"/></g>`;
    });
    const P = ([px0, py0]) => [px0 * S, py0 * S];
    roads.forEach(([a, b]) => {
      const [x1, y1] = P(a);
      const [x2, y2] = P(b);
      svg += `<line x1="${x1}" y1="${y1}" x2="${x2}" y2="${y2}" stroke="${SEAT_COLOR[0]}" stroke-width="7" stroke-linecap="round"/>`;
    });
    houses.forEach((pt) => {
      const [x, y] = P(pt);
      svg += `<path d="M${x - 7},${y + 6} v-7 l7,-6 l7,6 v7 z" fill="${SEAT_COLOR[0]}" stroke="#fff" stroke-width="1.5"/>`;
    });
    cities.forEach((pt) => {
      const [x, y] = P(pt);
      svg += `<path d="M${x - 10},${y + 7} v-9 l5,-5 l5,5 v-3 h10 v12 z" fill="${SEAT_COLOR[0]}" stroke="#fff" stroke-width="1.5"/>`;
    });
    return `<svg class="is-mini" viewBox="${minX} ${minY} ${w} ${h}" width="${Math.round(w)}" height="${Math.round(h)}">${svg}</svg>`;
  }
  const resChips = (list) => list.map((r) => `<span class="gd-chip">${RES_ICON[r]} ${RES_LABEL[r]}</span>`).join("");
  const resIcons = (list) => `<span class="gd-chip">${list.map((r) => RES_ICON[r]).join("")}</span>`;
  // Three tiles meeting at one corner: (√3/2, 1/2) in hex-size units.
  const TRIO = [
    { q: 0, r: 0, res: "wood", n: 8 },
    { q: 1, r: 0, res: "wheat", n: 5 },
    { q: 0, r: 1, res: "brick", n: 10 },
  ];
  const CORNER = [Math.sqrt(3) / 2, 0.5];

  function openTutorial() {
    const G = window.Guide;
    G.open({
      title: "🎓 개척의 섬 튜토리얼",
      sub: "Catan에서 영감을 받은 팬메이드 게임 (공식 아님)",
      steps: [
        {
          h: "목표: 먼저 10점",
          d: "섬에 길·마을·도시를 지어 점수를 모읍니다. **마을 1점, 도시 2점**, 최장 교역로와 최강 기사단이 각 2점, 승리 점수 카드가 1점이에요. 자기 차례에 10점이 되면 바로 이깁니다.",
          v: () => G.row(G.chip("🏠 마을 1점"), G.chip("🏙️ 도시 2점"), G.chip("🛤️ 최장 교역로 +2"), G.chip("⚔️ 최강 기사단 +2"), G.chip("🏆 승점 카드 1점")),
        },
        {
          h: "시작 배치",
          d: "순서대로 **마을 1개 + 길 1개**를 놓고, 마지막 사람부터 거꾸로 한 번 더 놓습니다. 마을은 타일이 만나는 꼭짓점에 지어서, 붙은 타일들의 자원을 받아요.",
          v: () => miniHexes(TRIO, { houses: [CORNER], roads: [[CORNER, [0, 1]]] }) + G.cap("나무·밀·흙 타일 세 개가 만나는 자리에 마을"),
        },
        {
          h: "주사위 → 생산",
          d: "내 차례에 주사위 2개를 굴립니다. 합과 **같은 숫자 타일**에 붙은 마을은 그 자원 1장, 도시는 2장을 받아요(상대도 받습니다). 빨간 6·8이 가장 자주 나옵니다.",
          v: () =>
            G.row(G.chip("🎲 3 + 5 = 8", "gold")) +
            miniHexes(TRIO, { houses: [CORNER], hot: 8 }) +
            G.row(G.arrow("→"), `<span class="gd-chip good">${RES_ICON.wood} 나무 +1</span>`),
        },
        {
          h: "숫자 밑의 점",
          d: "점은 그 숫자가 **얼마나 잘 나오는지**예요. 주사위 2개의 36가지 경우 중 그 합이 되는 수만큼 찍혀 있습니다. 마을은 붙은 타일의 **점을 더해 많은 곳**에 놓으면 자원이 자주 들어와요.",
          v: () =>
            G.row(G.chip("6·8 ●●●●●", "bad"), G.chip("5·9 ●●●●"), G.chip("4·10 ●●●"), G.chip("3·11 ●●"), G.chip("2·12 ●")) +
            miniHexes(TRIO, { houses: [CORNER] }) +
            G.cap("이 자리는 5 + 4 + 3 = 점 12개"),
        },
        {
          h: "7이 나오면 도적",
          d: "7이 나오면 카드가 **8장 이상**인 사람은 절반을 버립니다. 굴린 사람은 도적을 다른 타일로 옮기고, 그 타일에 건물이 있는 상대에게서 1장을 빼앗아요. 도적이 있는 타일은 생산하지 않습니다.",
          v: () => G.row(G.chip("🎲 3 + 4 = 7", "bad")) + miniHexes([{ ...TRIO[0], robber: true }, TRIO[1], TRIO[2]], { houses: [CORNER] }) + G.cap("도적이 나무 타일을 막았습니다"),
        },
        {
          h: "건설",
          d: "**길**은 내 길·건물에 이어서, **마을**은 내 길이 닿고 이웃 꼭짓점이 모두 빈 곳에 짓습니다. **도시**는 내 마을을 업그레이드해 생산이 2배가 돼요.",
          v: () =>
            `<table class="rules-table"><tbody>
              <tr><td>🛤️ 길</td><td>${resIcons(["wood", "brick"])}</td></tr>
              <tr><td>🏠 마을</td><td>${resIcons(["wood", "brick", "sheep", "wheat"])}</td></tr>
              <tr><td>🏙️ 도시</td><td>${resIcons(["wheat", "wheat", "ore", "ore", "ore"])}</td></tr>
              <tr><td>🃏 개척 카드</td><td>${resIcons(["sheep", "wheat", "ore"])}</td></tr>
            </tbody></table>`,
        },
        {
          h: "거래",
          d: "은행과는 **4:1**로 바꿀 수 있고, 항구에 건물이 있으면 3:1이나 2:1이 됩니다. 다른 사람에게 거래를 제안하면 상대가 수락·거절·역제안하고, 제안한 사람이 거래 상대를 고릅니다.",
          v: () => G.row(resIcons(["wood", "wood", "wood", "wood"]), G.arrow("→"), resIcons(["ore"])) + G.cap("은행 4:1 · 3:1 항구 · 자원별 2:1 항구"),
        },
        {
          h: "개척 카드",
          d: "양털+밀+철로 뽑습니다. **기사**는 도적을 옮기고, 길 건설·독점·풍년은 한 번 쓰고 버리고, 승리 점수 카드는 가지고만 있어도 1점이에요. 한 턴에 1장만, 산 턴이 지나야 쓸 수 있습니다.",
          v: () => G.row(resChips(["sheep", "wheat", "ore"])) + G.row(G.chip("⚔️ 기사"), G.chip("🛤️ 길 건설"), G.chip("💰 독점"), G.chip("🌾 풍년"), G.chip("🏆 승리 점수")),
        },
      ],
    });
  }

  window.GameRegistry.register({
    id: "island",
    seatColors: SEAT_COLOR,
    // Lobby badge (original art, not the publisher's).
    icon: `<rect width="40" height="40" rx="10" fill="#2a6f97"/>
      <path d="M20 7l11 6.5v13L20 33 9 26.5v-13z" fill="#e6c24a"/>
      <path d="M20 7l11 6.5L20 20 9 13.5z" fill="#2e7d4f"/>
      <path d="M20 20l11-6.5v13L20 33z" fill="#b65a35"/>
      <path d="M14 24.5v-3.5l3-2.6 3 2.6v3.5z" fill="#fff"/>`,
    view: "island",
    prefix: "is",
    render,
    rulesModal: "modal-rules-island",
    openTutorial,
    options: { handView: true },
  });
})();
