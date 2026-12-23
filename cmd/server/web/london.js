// 런던 상회 table UI. Rendered by app.js when room.gameId === "london".
// The map, tiles and drawings come from london-core.js.
(function () {
  const { $, W, esc, sendAction, newcomers, tipSlot, still } = window.WBGUtil;
  const S = window.London;
  const { KINDS, MAT, NODES, ROADS, SLOTS, SEATS, REGIONS, icon, kindIcon } = S;
  const AUTO = -2; // let the server choose where a cube comes from
  const PORT_JAR = 100; // + buyer: the jar beside them
  const pieces = newcomers(700);
  const counts = newcomers(750);

  let last = null; // room
  let draft = null; // the action being put together, see newDraft
  let stepKey = "";
  let info = null; // details of the place last pressed, shown while nothing is planned
  let lookAt = null; // whose tiles the panel shows, null for one's own
  let wasMine = false;
  let wasRail = null;
  let wasStep = null;
  let showTimer = null;

  const coin = (n) => `<span class="ld-coin">${icon("coin")}${n}</span>`;
  const signed = (n) => (n > 0 ? `+${n}` : `${n}`);
  const nodeOf = (slot) => NODES[SLOTS[slot].node];
  const placeOf = (slot) => `${nodeOf(slot).name} ${KINDS[last.game.slots[slot].kind].name}`;
  const roadName = (l) => ROADS[l].ends.slice(0, 2).map((n) => NODES[n].name).join("-");
  const uniq = (list) => [...new Set(list)];
  const nextTile = (p, kind) => MAT[kind][p.next[kind]];
  const nameOf = (g, seat) => (g.players[seat] ? g.players[seat].name : "?");

  // ==================== RENDER ====================
  function render(room) {
    last = room;
    const g = room.game;
    if (!g) return;
    const me = room.isSpectator ? null : g.me;
    const mine = !!g.isMyTurn && !room.isSpectator;
    const key = `${room.code}|${g.step}|${g.turnId}|${g.phase}`;
    if (key !== stepKey) {
      stepKey = key;
      draft = null;
      info = null;
      if (mine && g.phase === "sell") draft = { act: "sell" };
      if (mine && g.phase === "debt") draft = { act: "raze" };
    }

    $("ld-room-badge").textContent = `방 ${room.code}`;
    $("ld-era-badge").textContent = g.rail ? "🚂 철도 시대" : "⛵ 운하 시대";
    $("ld-round-badge").textContent = `${g.round} / ${g.rounds} 라운드`;
    $("ld-spectator-badge").classList.toggle("hidden", !room.isSpectator);
    $("ld-table").classList.toggle("rail", g.rail);
    $("ld-panel").classList.toggle("watching", !me);

    pieces.see(room.code, [
      ...g.slots.map((b, i) => (b.seat >= 0 ? `s${i}-${b.seat}-${b.level}` : "")).filter(Boolean),
      ...g.slots.map((b, i) => (b.seat >= 0 && b.done ? `d${i}-${b.seat}-${b.level}` : "")).filter(Boolean),
      ...g.links.map((o, i) => (o >= 0 ? `l${i}-${g.rail}` : "")).filter(Boolean),
    ]);
    counts.see(room.code, g.players.flatMap((p) => [`m${p.seat}|${p.money}`, `i${p.seat}|${p.income}`, `p${p.seat}|${p.points}`]));

    renderBanner(g, mine);
    renderMap(g, me, mine);
    renderMarket(g);
    renderPanel(g, me, mine);
    renderPlayers(g, room.myId);
    renderTip(g, mine, room);
    $("ld-log").innerHTML = (g.log || [])
      .slice(-40)
      .reverse()
      .map((e) => `<div class="tb-log-row ${e.highlight ? "hl" : ""}">${esc(e.text)}</div>`)
      .join("");
    W().updateTimerBadge();

    if (mine && !wasMine && g.phase !== "finished") window.SoundFX.turn();
    wasMine = mine;
    if (wasStep !== null && g.step !== wasStep) {
      if (g.last.type === "sell") window.SoundFX.score();
      else if (["build", "road", "raze"].includes(g.last.type)) window.SoundFX.clack();
    }
    wasStep = g.step;
    if (wasRail === false && g.rail) showEra(g);
    wasRail = g.phase === "finished" ? null : g.rail;

    if (g.phase === "finished") W().renderResultModal(g);
    else $("modal-result").classList.add("hidden");
  }

  function renderBanner(g, mine) {
    const who = (g.players.find((p) => p.id === g.turnId) || {}).name || "?";
    let t;
    if (g.phase === "finished") t = `🎊 ${(g.standings || [])[0].name}님의 상회가 런던 제일입니다!`;
    else if (!mine) t = g.phase === "debt" ? `${who}님이 빚을 갚으려고 건물을 정리하는 중...` : `${who}님의 차례입니다`;
    else if (g.phase === "debt") t = `⭐ 갚을 돈이 £${g.players[g.me.seat].debt} 모자랍니다. 정리할 건물을 고르세요`;
    else if (g.phase === "sell") t = "⭐ 더 팔 수 있어요. 팔 건물을 고르거나 그만 파세요";
    else if (g.phase === "end") t = "⭐ 행동을 마쳤어요. 차례를 마치세요";
    else t = `⭐ 내 차례! 행동 ${g.actions}번 남음`;
    $("ld-banner").className = `turn-banner ${mine ? "my-turn" : ""}`;
    $("ld-banner-text").textContent = t;
  }

  // ==================== MAP ====================
  // What can be pressed on the map now.
  function targets(g, mine) {
    const t = { slots: new Map(), roads: new Map(), buyers: new Set() };
    const m = g.moves;
    if (!mine || !m || !draft) return t;
    if (draft.act === "build") {
      m.builds
        .filter((b) => (draft.kind == null || b.kind === draft.kind) && (draft.pick == null || b.cards.includes(draft.pick)))
        .forEach((b) => {
          const old = t.slots.get(b.slot);
          t.slots.set(b.slot, old === undefined ? `£${b.cost}` : "");
        });
    } else if (draft.act === "road") {
      if (!draft.links.length) m.roads.forEach((r) => t.roads.set(r.links[0], r.cost));
      else (m.pairs || []).filter((r) => r.links.includes(draft.links[0])).forEach((r) => t.roads.set(r.links.find((l) => l !== draft.links[0]), r.cost));
      draft.links.forEach((l) => t.roads.set(l, null));
    } else if (draft.act === "sell") {
      m.sales.forEach((s) => t.slots.set(s.slot, ""));
      m.sales.filter((s) => s.slot === draft.slot).forEach((s) => t.buyers.add(s.buyer));
    } else if (draft.act === "raze") {
      (m.raze || []).forEach((s) => t.slots.set(s, `£${Math.floor(S.tileOf(g.slots[s].kind, g.slots[s].level).money / 2)}`));
    }
    return t;
  }

  function renderMap(g, me, mine) {
    const wrap = $("ld-map");
    if (!wrap.querySelector("svg")) {
      wrap.innerHTML = `<svg viewBox="0 0 ${S.W} ${S.H}" class="ld-svg" role="group" aria-label="런던 지도">${S.LAND}<g id="ld-live"></g></svg>`;
      wrap.addEventListener("click", (e) => {
        const el = e.target.closest("[data-hit]");
        const on = e.target.closest("[data-info]");
        if (el) press(el.dataset.hit, Number(el.dataset.arg));
        else if (on && !draft) {
          info = on.dataset.info;
          render(last);
        }
      });
      wrap.addEventListener("keydown", (e) => {
        const el = e.target.closest("[data-hit]");
        if (el && (e.key === "Enter" || e.key === " ")) {
          e.preventDefault();
          press(el.dataset.hit, Number(el.dataset.arg));
        }
      });
    }
    const t = targets(g, mine);
    const news = g.last && g.last.seat >= 0 ? g.last : { slots: [], links: [] };
    $("ld-live").innerHTML =
      ROADS.map((r) => roadSVG(g, r, t, news)).join("") +
      NODES.map((n) => (n.id >= S.FIRST_PORT ? portSVG(g, n, t) : townSVG(g, n, t, news))).join("") +
      ROADS.map((r) => roadTag(r, t)).join("") +
      [...t.slots].map(([id, tag]) => slotTag(id, tag)).join("");
  }

  const hit = (what, arg, label) => `data-hit="${what}" data-arg="${arg}" role="button" tabindex="0" aria-label="${esc(label)}"`;

  // A canal between towpaths, or a railway, in its owner's colour.
  const wayArt = (d, steel, rail) =>
    `<path d="${d}" class="ld-road-edge"/><path d="${d}" class="ld-road-body"/>${rail ? `<path d="${d}" class="ld-road-ties"/><path d="${steel}" class="ld-road-steel"/>` : `<path d="${d}" class="ld-road-water"/><path d="${d}" class="ld-road-ripple"/>`}`;

  function roadSVG(g, r, t, news) {
    const owner = g.links[r.id];
    const open = g.rail ? r.rail : r.boat;
    const [mx, my] = r.mid;
    if (owner >= 0) {
      const token = g.rail ? "train" : "boat";
      return `<g class="ld-road ${g.rail ? "rail" : "boat"} ${news.links.includes(r.id) ? "news" : ""}" style="--rc:${SEATS[owner]}">
        <title>${roadName(r.id)}: ${esc(nameOf(g, owner))}</title>
        ${wayArt(r.d, r.steel, g.rail)}
        <g ${pieces.attr(`l${r.id}-${g.rail}`, "build")}><circle cx="${mx}" cy="${my}" r="19" class="ld-road-token"/>${S.at(token, mx - 16, my - 17, 32)}</g></g>`;
    }
    const press = t.roads.has(r.id);
    const on = draft && draft.act === "road" && draft.links.includes(r.id);
    const kind = open ? (g.rail ? "rail" : "boat") : "later";
    if (!press) return `<g class="ld-way ${kind}"><path d="${r.d}" class="bed"/><path d="${r.d}" class="mark"/><title>${roadName(r.id)}${open ? "" : g.rail ? "" : " (철도 시대에만 놓을 수 있음)"}</title></g>`;
    return `<g class="ld-way-spot ${on ? "on" : ""}" ${hit("road", r.id, `${roadName(r.id)} 길`)}><path d="${r.d}" class="ld-way-hit"/><path d="${r.d}" class="ld-way-glow"/></g>`;
  }

  // On a small screen the map is out of sight while one picks a tile: brings
  // it back, with the nearest place to press in view.
  function showMap() {
    const box = $("ld-map");
    if (!draft || !matchMedia("(max-width: 960px)").matches) return;
    const spots = [...box.querySelectorAll("[data-hit]")];
    if (!spots.length) return;
    const how = still() ? "auto" : "smooth";
    if (box.getBoundingClientRect().top < 0 || box.getBoundingClientRect().top > innerHeight / 3) box.scrollIntoView({ behavior: how, block: "start" });
    const view = box.getBoundingClientRect();
    const mid = view.left + view.width / 2;
    const off = spots.map((el) => el.getBoundingClientRect()).map((r) => r.left + r.width / 2 - mid);
    if (off.some((d) => Math.abs(d) < view.width / 2 - 24)) return;
    box.scrollBy({ left: off.reduce((a, b) => (Math.abs(b) < Math.abs(a) ? b : a)), behavior: how });
  }

  // Prices go on top of everything, or a town would hide them.
  function roadTag(r, t) {
    const cost = t.roads.get(r.id);
    return cost == null ? "" : `<g class="ld-tag" transform="translate(${r.mid[0]} ${r.mid[1]})"><rect x="-24" y="-13" width="48" height="26" rx="13"/><text y="6">£${cost}</text></g>`;
  }

  function townSVG(g, n, t, news) {
    const x = n.x - n.w / 2;
    const y = n.y - n.h / 2;
    const w = Math.max(n.w, n.name.length * (n.name.length > 5 ? 16 : 19) + 10);
    const reg = REGIONS[n.region];
    return `<g class="ld-town"><rect x="${n.x - w / 2 - 7}" y="${y - 22}" width="${w + 14}" height="${n.h + 37}" rx="9" class="ld-town-box"/>
      <rect x="${n.x - w / 2 - 7}" y="${y - 22}" width="${w + 14}" height="26" rx="9" fill="${reg.color}"/><rect x="${n.x - w / 2 - 7}" y="${y - 8}" width="${w + 14}" height="12" fill="${reg.color}"/>
      <text x="${n.x}" y="${y - 2}" class="ld-town-name ${n.name.length > 5 ? "long" : ""}">${n.name}</text>${n.slots.map((_, i) => slotSVG(g, n.first + i, t, news)).join("")}</g>`;
  }

  function slotSVG(g, id, t, news) {
    const d = SLOTS[id];
    const b = g.slots[id];
    const z = S.S;
    const pick = t.slots.has(id);
    const on = draft && draft.slot === id;
    let body;
    if (b.seat < 0) {
      const [p, q] = d.kinds;
      body =
        `<rect x="${d.x}" y="${d.y}" width="${z}" height="${z}" rx="6" class="ld-slot"/>` +
        (q === undefined
          ? S.at(KINDS[p].key, d.x + 8, d.y + 8, 30, 'opacity=".5"')
          : `<path d="M${d.x + z - 5} ${d.y + 5}L${d.x + 5} ${d.y + z - 5}" class="ld-slot-cut"/>${S.at(KINDS[p].key, d.x + 2, d.y + 2, 24, 'opacity=".5"')}${S.at(KINDS[q].key, d.x + z - 26, d.y + z - 26, 24, 'opacity=".5"')}`);
    } else {
      body = `<g ${pieces.attr(`s${id}-${b.seat}-${b.level}`, "build")}>${builtSVG(d.x, d.y, z, b, pieces.attr(`d${id}-${b.seat}-${b.level}`, "bump"))}</g>`;
    }
    const title = b.seat < 0 ? `${nodeOf(id).name} 빈자리: ${d.kinds.map((k) => KINDS[k].name).join(" 또는 ")}` : builtTitle(g, id);
    return `<g class="ld-space ${pick ? "pick" : ""} ${on ? "on" : ""} ${news.slots.includes(id) ? "news" : ""}" ${pick ? hit("slot", id, title) : `data-info="${esc(title)}"`}><title>${esc(title)}</title>${body}
      ${pick || news.slots.includes(id) ? `<rect x="${d.x - 2}" y="${d.y - 2}" width="${z + 4}" height="${z + 4}" rx="8" class="ld-ring"/>` : ""}</g>`;
  }

  function slotTag(id, tag) {
    const d = SLOTS[id];
    return tag ? `<g class="ld-tag" transform="translate(${d.x + S.S / 2} ${d.y + S.S + 3})"><rect x="-22" y="-10" width="44" height="21" rx="10"/><text y="5.500">${tag}</text></g>` : "";
  }

  // A building: a light tile while there is work left, its owner's colour
  // with the points once it is finished.
  function builtSVG(x, y, z, b, done = "") {
    const sp = S.tileOf(b.kind, b.level);
    const c = SEATS[b.seat];
    const key = KINDS[b.kind].key;
    if (b.done) {
      const dots = Array.from({ length: sp.link }, (_, i) => `<circle cx="${x + z - 8}" cy="${y + 8 + i * 9}" r="3.600" fill="#fff"/>`).join("");
      return `<rect x="${x}" y="${y}" width="${z}" height="${z}" rx="6" fill="${c}" stroke="#ffe08a" stroke-width="2.500"/>
        <g ${done}><circle cx="${x + 16}" cy="${y + 16}" r="13.500" fill="#fff" fill-opacity=".92"/>${S.at(key, x + 4, y + 4, 24)}</g>${dots}
        <text x="${x + z - 5}" y="${y + z - 4}" class="ld-vp">${sp.vp}</text>`;
    }
    const foot = b.cubes
      ? `<rect x="${x + 4}" y="${y + z - 20}" width="${z - 8}" height="17" rx="4" fill="${KINDS[b.kind].color}"/><rect x="${x + 10}" y="${y + z - 16}" width="9" height="9" rx="2" fill="#fff"/><text x="${x + z - 11}" y="${y + z - 5.500}" class="ld-cubes">${b.cubes}</text>`
      : `<circle cx="${x + z - 12}" cy="${y + z - 12}" r="9.500" fill="${c}"/><text x="${x + z - 12}" y="${y + z - 6.500}" class="ld-lv">${b.level}</text>`;
    return `<rect x="${x + 1.500}" y="${y + 1.500}" width="${z - 3}" height="${z - 3}" rx="6" fill="#fffaf0" stroke="${c}" stroke-width="4.500"/>${b.cubes ? S.at(key, x + z / 2 - 12, y + 3, 24) : S.at(key, x + 5, y + 4, 31)}${foot}`;
  }

  function builtTitle(g, id) {
    const b = g.slots[id];
    const sp = S.tileOf(b.kind, b.level);
    const state = b.done
      ? `완성: 결산 때 ${sp.vp}점, 옆길마다 +${sp.link}점`
      : b.kind <= S.POTTERY
        ? `아직 팔지 않음. 맥주 ${sp.beer}, 팔면 ${sp.vp}점과 수입 +${sp.income}칸`
        : `${KINDS[b.kind].goods} ${b.cubes}개 남음. 다 쓰이면 ${sp.vp}점과 수입 +${sp.income}칸`;
    return `${nodeOf(id).name} ${b.level}단계 ${KINDS[b.kind].name} (${nameOf(g, b.seat)}) · ${state}`;
  }

  function portSVG(g, n, t) {
    const d = S.PORTS[n.key];
    const list = g.buyers.map((b, i) => ({ ...b, i })).filter((b) => b.node === n.id);
    const z = 42;
    const w = Math.max(78, list.length * (z + 4) + 10);
    const x = n.x - w / 2;
    const y = n.y - 38;
    const cells = list
      .map((b, k) => {
        const cx = n.x - (list.length * (z + 4) - 4) / 2 + k * (z + 4);
        const cy = y + 26;
        const pick = t.buyers.has(b.i);
        const on = draft && draft.act === "sell" && draft.buyer === b.i;
        const goods = b.goods.map((key) => KINDS.findIndex((o) => o.key === key));
        const art =
          goods.length === 0
            ? `<path d="M${cx + 14} ${cy + 14}l14 14m0-14l-14 14" class="ld-nobody"/>`
            : goods.length === 1
              ? S.at(KINDS[goods[0]].key, cx + 3, cy + 3, 32)
              : goods.map((o, i) => S.at(KINDS[o].key, cx + 2 + (i % 2) * 18, cy + 1 + Math.floor(i / 2) * 18, 20)).join("");
        const jar = b.jar ? `<circle cx="${cx + z - 7}" cy="${cy + z - 7}" r="10" class="ld-jar"/>${S.at("brewery", cx + z - 15, cy + z - 16, 16)}` : "";
        const label = goods.length ? `${n.name} 상인: ${goods.map((o) => KINDS[o].goods).join("·")} 삽니다${b.jar ? `. 여기 맥주를 쓰면 ${d.gift}` : ""}` : `${n.name}: 이 자리에는 상인이 없습니다`;
        return `<g class="ld-buyer ${pick ? "pick" : ""} ${on ? "on" : ""}" ${pick ? hit("buyer", b.i, label) : `data-info="${esc(label)}"`}><title>${label}</title><rect x="${cx}" y="${cy}" width="${z}" height="${z}" rx="7" class="ld-buyer-box"/>${art}${jar}
          ${pick ? `<rect x="${cx - 2}" y="${cy - 2}" width="${z + 4}" height="${z + 4}" rx="9" class="ld-ring"/>` : ""}</g>`;
      })
      .join("");
    const h = list.length ? 92 : 48;
    return `<g class="ld-port"><title>${n.name} 거래소: 석탄 시장과 이어지는 곳입니다. 옆길은 결산 때 +2점</title><rect x="${x}" y="${y}" width="${w}" height="${h}" rx="10" class="ld-port-box"/>
      <text x="${n.x}" y="${y + 18}" class="ld-port-name">${n.name}</text>${cells}<text x="${n.x}" y="${y + h - 7}" class="ld-port-gift">${list.length ? `🍺 ${d.gift}` : "석탄 시장"}</text></g>`;
  }

  // ==================== MARKET ====================
  function renderMarket(g) {
    const track = (kind, spaces, held) => {
      const next = Math.floor((spaces - held) / 2) + 1;
      let cols = "";
      for (let p = 1; p <= spaces / 2; p++) {
        // The dearest spaces fill first, so the cheap ones empty first.
        const cells = [0, 1].map((k) => (p - 1) * 2 + k >= spaces - held);
        cols += `<span class="ld-price ${p === next ? "next" : ""}"><small>${p}</small>${cells.map((on) => `<i class="${on ? "on" : ""}"></i>`).join("")}</span>`;
      }
      const top = spaces / 2 + 1;
      return `<div class="ld-track" style="--kc:${KINDS[kind].color}" title="${KINDS[kind].goods} 시장: 지금 1개에 £${next}. 비어도 £${top}에 살 수 있습니다">
        <b>${kindIcon(kind)}${KINDS[kind].goods} <em>£${next}</em></b>${cols}<span class="ld-price ${held === 0 ? "next" : ""}"><small>${top}</small><u>∞</u></span></div>`;
    };
    $("ld-market").innerHTML = track(S.COAL, 14, g.coal) + track(S.IRON, 10, g.iron);
  }

  // ==================== MY PANEL ====================
  function renderPanel(g, me, mine) {
    renderHand(g, me, mine);
    renderMat(g, me, mine);
    renderActs(g, me, mine);
  }

  const cardOf = (c, cls = "", extra = "") => {
    const town = c < 20 ? NODES[c] : null;
    const kinds = S.CARD_KINDS[c];
    const color = town ? REGIONS[town.region].color : S.isWild(c) ? "#c48a12" : kinds.length === 1 ? KINDS[kinds[0]].color : "#6d7f94";
    const art = town ? "" : c === S.CARD.anyTown ? icon("town") : c === S.CARD.anyKind ? icon("any") : kinds.map((k) => kindIcon(k)).join("");
    const foot = town ? uniq(town.slots.flat()).map((k) => kindIcon(k)).join("") : "";
    return `<button type="button" class="ld-card ${town ? "town" : ""} ${cls}" style="--cc:${color}" ${extra} title="${esc(town ? `${town.name}에 무엇이든 짓기` : c === S.CARD.anyTown ? "아무 동네에나 짓기 (외곽 양조장 제외)" : c === S.CARD.anyKind ? "내 길이 닿는 곳에 무엇이든 짓기" : `내 길이 닿는 곳에 ${S.cardName(c)} 짓기`)}">
      <span class="ld-card-art">${art}</span><b class="${S.cardName(c).length > 4 ? "long" : ""}">${S.cardName(c)}</b><span class="ld-card-foot">${foot}</span></button>`;
  };

  // The cards the draft would use up, one entry per card.
  function spending(g) {
    if (!draft || g.phase === "sell" || g.phase === "debt") return [];
    if (draft.act === "scout") return draft.cards;
    const c = cardFor(g);
    return c == null ? [] : [c];
  }

  function cardFor(g) {
    if (draft.act === "build") {
      const b = buildOf(g);
      if (!b) return draft.pick;
      return b.cards.includes(draft.pick) ? draft.pick : b.cards[0];
    }
    return draft.pick != null ? draft.pick : g.moves.spare[0];
  }

  function renderHand(g, me, mine) {
    const el = $("ld-hand");
    if (!me) {
      el.innerHTML = "";
      return;
    }
    const left = spending(g).slice();
    const hand = me.hand.slice().sort((a, b) => a - b);
    const can = mine && g.phase === "act";
    el.innerHTML = hand.length
      ? hand
          .map((c, i) => {
            const k = left.indexOf(c);
            if (k >= 0) left.splice(k, 1);
            return cardOf(c, k >= 0 ? "sel" : "", `data-card="${i}" ${can ? "" : "disabled"}`);
          })
          .join("")
      : `<p class="ld-hint">손에 든 카드가 없습니다</p>`;
    el.querySelectorAll("[data-card]").forEach((b) => b.addEventListener("click", () => pickCard(hand[Number(b.dataset.card)])));
  }

  function pickCard(c) {
    const g = last.game;
    if (!draft) draft = { act: "build", kind: null, slot: null, pick: c };
    else if (draft.act === "scout") {
      const have = draft.cards.filter((x) => x === c).length;
      const held = g.me.hand.filter((x) => x === c).length;
      if (have && have >= held) draft.cards.splice(draft.cards.indexOf(c), 1);
      else if (have && draft.cards.length >= 3) draft.cards.splice(draft.cards.indexOf(c), 1);
      else draft.cards = [...draft.cards, c].slice(-3);
    } else if (draft.act === "build" && draft.pick === c && draft.kind == null) draft = null;
    else {
      draft.pick = c;
      const b = draft.act === "build" && buildOf(g);
      if (b && !b.cards.includes(c)) draft.slot = null;
    }
    render(last);
    if (draft && draft.act === "build" && draft.slot == null) showMap();
  }

  // Coal, iron or beer left in a seat's buildings.
  const held = (g, seat, kind) => g.slots.reduce((n, b) => n + (b.seat === seat && b.kind === kind ? b.cubes : 0), 0);

  // What the seat has to work with.
  function renderStock(g, p, own, me) {
    const item = (key, art, label, value, title, cls = "") =>
      `<span class="ld-have ${cls}" title="${title}">${art}<span><small>${label}</small><b ${counts.attr(`${key}${p.seat}|${value}`, "bump")}>${value}</b></span></span>`;
    const cubes = (kind) => {
      const n = held(g, p.seat, kind);
      return item(`h${kind}`, kindIcon(kind), KINDS[kind].goods || "맥주", n, `${own ? "내" : `${esc(p.name)}님`} 건물에 남은 ${KINDS[kind].goods || "맥주"}`, n ? "" : "none");
    };
    const now = p.now; // the server sends only my own
    $("ld-stock").style.setProperty("--seat", SEATS[p.seat]);
    $("ld-stock").classList.toggle("other", !own);
    $("ld-stock").innerHTML = `${own ? "" : `<span class="ld-whose"><b>${esc(p.name)}</b>${me ? `<button type="button" class="btn btn-xs btn-secondary" id="ld-mat-back">내 것 보기</button>` : ""}</span>`}
      ${item("sm", icon("coin"), "돈", p.money, "가진 돈", "money")}
      ${item("si", "", "수입", signed(p.income), "라운드마다 들어오는 돈", p.income < 0 ? "minus" : "")}
      ${item("sp", "", "점수", p.points, "지금까지 얻은 점수")}
      ${own ? item("sf", "", "예상", now ? signed(now.roads + now.works + (now.bonus || 0)) : "-", now ? `지금 시대가 끝나면 받을 점수: 길 ${now.roads} + 건물 ${now.works}${g.short ? ` + 추가 ${now.bonus || 0} (남은 돈, 수입, 2단계 이상 건물)` : ""}` : "이번 시대 점수는 이미 더했습니다", "soon") : ""}
      ${cubes(S.COAL)}${cubes(S.IRON)}${cubes(S.BREWERY)}
      ${item("sr", "", "남은 길", p.roads, "이번 시대에 더 놓을 수 있는 길")}`;
  }

  function renderMat(g, me, mine) {
    const seat = lookAt != null && g.players[lookAt] ? lookAt : me ? me.seat : g.order[0];
    const p = g.players[seat];
    const own = me && seat === me.seat;
    const m = own && mine && g.phase === "act" ? g.moves : null;
    const dev = draft && draft.act === "develop";
    renderStock(g, p, own, me);
    const back = $("ld-mat-back");
    if (back)
      back.addEventListener("click", () => {
        lookAt = null;
        render(last);
      });
    $("ld-mat").innerHTML = KINDS.map((k, i) => {
      // While developing, a pile shows what would be left.
      const gone = own && dev ? draft.kinds.filter((x) => x === i).length : 0;
      const sp = MAT[i][p.next[i] + gone];
      const left = MAT[i].length - p.next[i] - gone;
      if (!sp) return `<div class="ld-tile empty"><b>${kindIcon(i)}${k.name}</b><span class="ld-none">다 지었어요</span></div>`;
      let ok = false;
      let why = "";
      if (m) {
        if (dev) {
          ok = m.sheds[i] > gone && draft.kinds.length < m.develop.length;
          why = sp.fixed ? "개량으로 치울 수 없는 타일입니다" : "더 치울 수 없습니다";
        } else {
          const list = m.builds.filter((b) => b.kind === i && (!draft || draft.act !== "build" || draft.pick == null || draft.kind != null || b.cards.includes(draft.pick)));
          ok = list.length > 0;
          why = m.why[i] || "고른 카드로는 지을 수 없습니다";
        }
      }
      const on = draft && ((draft.act === "build" && draft.kind === i) || gone > 0);
      const need = [sp.coal ? kindIcon(S.COAL).repeat(sp.coal) : "", sp.iron ? kindIcon(S.IRON).repeat(sp.iron) : ""].join("");
      const era = sp.boat ? "운하만" : sp.rail ? "철도만" : ""; // as much as fits a tile
      const sub = i <= S.POTTERY ? (sp.beer ? `팔 때 ${kindIcon(S.BREWERY).repeat(sp.beer)}` : "맥주 불필요") : i === S.BREWERY ? `맥주 ${g.rail ? 2 : 1}개` : `${k.goods} ${sp.cubes}개`;
      return `<button type="button" class="ld-tile ${ok ? "ok" : ""} ${on ? "on" : ""} ${sp.boat && g.rail ? "old" : ""}" style="--kc:${k.color}" data-kind="${i}" ${ok ? "" : "disabled"}
          title="${esc(`${sp.level}단계 ${k.name}: 짓기 £${sp.money}${sp.coal ? ` + 석탄 ${sp.coal}` : ""}${sp.iron ? ` + 철 ${sp.iron}` : ""}. 완성하면 ${sp.vp}점, 수입 +${sp.income}칸, 옆길마다 +${sp.link}점${era ? `. ${sp.boat ? "운하" : "철도"} 시대에만 지을 수 있음` : ""}${sp.fixed ? ". 개량할 수 없음" : ""}${m && !ok ? `\n${why}` : ""}`)}">
          <b>${kindIcon(i)}${k.name}<small title="남은 타일">${left}</small></b><span class="ld-tile-lv">${sp.level}단계${era ? ` <em>${era}</em>` : ""}</span>
          <span class="ld-tile-cost">${coin(sp.money)}${need}</span><span class="ld-tile-gain"><b>${sp.vp}점</b> 수입+${sp.income}</span><span class="ld-tile-sub">${sub}<i title="옆길마다 +${sp.link}점">길+${sp.link}</i></span></button>`;
    }).join("");
    $("ld-mat")
      .querySelectorAll("[data-kind]")
      .forEach((b) => b.addEventListener("click", () => pickKind(Number(b.dataset.kind))));
  }

  function pickKind(k) {
    if (draft && draft.act === "develop") draft.kinds.push(k);
    else {
      const pick = draft && draft.act === "build" ? draft.pick : null;
      const same = draft && draft.act === "build" && draft.kind === k;
      draft = same ? null : { act: "build", kind: k, slot: null, pick };
      if (draft) {
        const list = last.game.moves.builds.filter((b) => b.kind === k && (pick == null || b.cards.includes(pick)));
        if (!list.length) draft.pick = null;
        else if (list.length === 1) draft.slot = list[0].slot;
      }
    }
    render(last);
    showMap();
  }

  // ---------- the action being put together ----------
  const buildOf = (g) => (draft.slot == null || draft.kind == null ? null : g.moves.builds.find((b) => b.slot === draft.slot && b.kind === draft.kind));
  const roadOf = (g) => {
    const l = draft.links;
    if (l.length === 1) return g.moves.roads.find((r) => r.links[0] === l[0]);
    if (l.length === 2) return (g.moves.pairs || []).find((r) => r.links[0] === l[0] && r.links[1] === l[1]) || (g.moves.pairs || []).find((r) => r.links[0] === l[1] && r.links[1] === l[0]);
    return null;
  };
  const saleOf = (g) => g.moves.sales.find((s) => s.slot === draft.slot && s.buyer === draft.buyer);

  function start(act) {
    const g = last.game;
    info = null;
    if (draft && draft.act === act) draft = null;
    else {
      const pick = draft && draft.act !== "scout" ? (draft.pick ?? null) : null;
      draft = { act, pick, links: [], kinds: [], slot: null, buyer: null, from: {} };
      if (act === "scout") draft.cards = g.moves.spare.slice(0, 3);
      if (act === "sell") autoSale(g);
    }
    render(last);
    showMap();
  }

  // With one thing to sell, or one buyer for it, there is nothing to ask.
  function autoSale(g) {
    const slots = uniq(g.moves.sales.map((s) => s.slot));
    if (draft.slot == null && slots.length === 1) draft.slot = slots[0];
    if (draft.slot == null) return;
    const buyers = g.moves.sales.filter((s) => s.slot === draft.slot);
    const jars = buyers.filter((s) => s.jars.some((j) => j >= PORT_JAR));
    draft.buyer = (jars[0] || buyers[0] || {}).buyer ?? null;
    draft.from = {};
  }

  function press(what, id) {
    const g = last.game;
    if (what === "road") {
      if (draft.links.includes(id)) draft.links = draft.links.filter((l) => l !== id);
      else draft.links = g.rail ? [...draft.links, id] : [id];
      draft.from = {};
    } else if (what === "buyer") {
      draft.buyer = id;
      draft.from = {};
    } else if (draft.act === "raze") draft.slot = id;
    else if (draft.act === "sell") {
      draft.slot = id;
      draft.buyer = null;
      autoSale(g);
    } else {
      draft.slot = id;
      draft.from = {};
      if (draft.kind == null) {
        const kinds = g.moves.builds.filter((b) => b.slot === id && (draft.pick == null || b.cards.includes(draft.pick)));
        if (kinds.length === 1) draft.kind = kinds[0].kind;
      }
    }
    render(last);
  }

  // Where cubes and jars come from. The server's own choice comes first:
  // one's own building closest to empty, then the fullest of the others.
  function sorted(g, list) {
    const mine = g.me.seat;
    return uniq(list).sort((a, b) => {
      if (a >= PORT_JAR || b >= PORT_JAR) return b - a;
      const x = g.slots[a];
      const y = g.slots[b];
      if ((x.seat === mine) !== (y.seat === mine)) return x.seat === mine ? -1 : 1;
      if (x.cubes !== y.cubes) return x.seat === mine ? x.cubes - y.cubes : y.cubes - x.cubes;
      return a - b;
    });
  }

  // needs: [{ key, label, list }] with a choice worth asking about.
  function needs(g) {
    const out = [];
    const works = g.slots.map((b, i) => (b.seat >= 0 && b.kind === S.IRON && b.cubes > 0 ? i : -1)).filter((i) => i >= 0);
    const add = (key, label, list) => out.push({ key, label, list: sorted(g, list) });
    if (draft.act === "build") {
      const b = buildOf(g);
      if (!b) return out;
      (b.coal || []).forEach((l, i) => add(`coal${i}`, "석탄", l));
      const sp = nextTile(g.players[g.me.seat], b.kind);
      for (let i = 0; i < sp.iron; i++) add(`iron${i}`, "철", works);
    } else if (draft.act === "road") {
      const r = roadOf(g);
      if (!r) return out;
      (r.coal || []).forEach((l, i) => add(`coal${i}`, "석탄", l));
      if (r.jars) add("jar0", "맥주", r.jars);
    } else if (draft.act === "develop") {
      draft.kinds.forEach((_, i) => add(`iron${i}`, "철", works));
    } else if (draft.act === "sell") {
      const s = saleOf(g);
      if (s) for (let i = 0; i < s.beer; i++) add(`jar${i}`, "맥주", s.jars);
    }
    return out;
  }

  // What each need will use: the player's pick, or the first with cubes left.
  function plan(g) {
    const used = {};
    const out = {};
    const room = (id) => (id >= PORT_JAR ? 1 : g.slots[id].cubes) - (used[id] || 0);
    needs(g).forEach((n) => {
      const want = draft.from && draft.from[n.key];
      const id = want != null && n.list.includes(want) && room(want) > 0 ? want : n.list.find((x) => room(x) > 0);
      if (id !== undefined) used[id] = (used[id] || 0) + 1;
      out[n.key] = id === undefined ? AUTO : id;
    });
    return out;
  }

  const sourceName = (g, id) => (id >= PORT_JAR ? `${NODES[g.buyers[id - PORT_JAR].node].name} 맥주 (${S.PORTS[NODES[g.buyers[id - PORT_JAR].node].key].gift})` : `${nodeOf(id).name}${g.slots[id].seat === g.me.seat ? " 내 것" : ` ${nameOf(g, g.slots[id].seat)}`}`);

  function sourcesHTML(g) {
    const now = plan(g);
    return needs(g)
      .filter((n) => n.list.length > 1)
      .map(
        (n) => `<div class="ld-from"><span>${kindIcon(n.key.startsWith("jar") ? S.BREWERY : n.key.startsWith("iron") ? S.IRON : S.COAL)}${n.label}</span>${n.list
          .map((id) => `<button type="button" class="ld-chip ${now[n.key] === id ? "on" : ""}" ${id < PORT_JAR ? `style="--seat:${SEATS[g.slots[id].seat]}"` : ""} data-from="${n.key}" data-id="${id}">${esc(sourceName(g, id))}</button>`)
          .join("")}</div>`
      )
      .join("");
  }

  function renderActs(g, me, mine) {
    const bar = $("ld-acts");
    const box = $("ld-draft");
    bar.classList.toggle("hidden", !me);
    box.classList.toggle("hidden", !me);
    if (!me) return;
    const m = g.moves;
    const act = mine && g.phase === "act";
    const btn = (id, label, ok, why) => `<button type="button" class="ld-act ${draft && draft.act === id ? "on" : ""}" data-act="${id}" ${act && ok ? "" : "disabled"} title="${esc(why)}">${label}</button>`;
    bar.innerHTML = [
      btn("road", g.rail ? "🚂 철도" : "⛵ 운하", m && m.roads.length, (m && m.roadWhy) || (g.rail ? "철도 하나 £5 + 석탄 1. 둘은 £15 + 석탄 2 + 맥주 1" : "운하 하나 £3")),
      btn("sell", "🧺 팔기", m && m.sales.length, m && !m.sales.length ? "지금 팔 수 있는 물건이 없습니다. 상인까지 길을 잇고 맥주를 마련하세요" : "거래소까지 이어진 물건을 팝니다. 한 번에 여러 개도 됩니다"),
      btn("develop", "🔧 개량", m && m.develop.length && m.sheds.some((n) => n > 0), "낮은 단계 타일을 1-2개 치웁니다. 하나에 철 1개"),
      btn("loan", "💰 빚내기", m && m.loan, "£30를 받고 수입이 £3 줄어듭니다"),
      btn("scout", "🔍 수소문", m && m.scout, "카드 3장을 버리고 만능 카드 2장을 얻습니다"),
      btn("pass", "💤 쉬기", true, "카드 1장만 버립니다"),
    ].join("");
    bar.querySelectorAll("[data-act]").forEach((b) => b.addEventListener("click", () => start(b.dataset.act)));

    box.innerHTML = draftHTML(g, me, mine);
    box.classList.toggle("live", mine && (!!draft || g.phase === "end"));
    box.querySelectorAll("[data-from]").forEach((b) =>
      b.addEventListener("click", () => {
        draft.from = { ...draft.from, [b.dataset.from]: Number(b.dataset.id) };
        render(last);
      })
    );
    box.querySelectorAll("[data-do]").forEach((b) => b.addEventListener("click", () => perform(b.dataset.do, b.dataset.arg)));
  }

  const go = (label, ok = true) => `<button type="button" class="btn btn-gold" data-do="go" ${ok ? "" : "disabled"}>${label}</button>`;
  const cancel = `<button type="button" class="btn btn-ghost btn-sm" data-do="cancel">취소</button>`;
  const line = (title, text, buttons, more = "") => `<div class="ld-line"><div class="ld-line-text"><b>${title}</b><span>${text}</span></div><div class="ld-line-btns">${buttons}</div></div>${more}`;

  function draftHTML(g, me, mine) {
    const m = g.moves;
    const undo = g.undo ? `<button type="button" class="btn btn-ghost btn-sm" data-do="undo">↩ 되돌리기</button>` : "";
    if (info && !draft && g.phase !== "end") {
      const [head, ...rest] = info.split(/: | · /);
      return line(esc(head), esc(rest.join(" · ")) || "&nbsp;", `<button type="button" class="btn btn-ghost btn-sm" data-do="close">닫기</button>`);
    }
    if (g.phase === "finished") return line("게임이 끝났습니다", "점수 내역은 통계에서 볼 수 있어요.", "");
    if (!mine) return line("다른 사람의 차례입니다", "플레이어를 누르면 그 사람의 타일을 볼 수 있어요.", "");
    if (g.phase === "end") return line("행동을 모두 했어요", "차례를 마치면 카드를 다시 8장까지 채웁니다.", `${undo}<button type="button" class="btn btn-gold" data-do="end">차례 마치기</button>`);
    if (!draft) return line("무엇을 할까요?", "지을 타일이나 카드, 또는 아래 행동을 고르세요.", undo);
    const p = g.players[me.seat];
    const card = g.phase === "act" ? spending(g) : [];
    const using = card.length ? `카드: <em>${card.map(S.cardName).join(", ")}</em>` : "";
    switch (draft.act) {
      case "raze": {
        if (draft.slot == null) return line("정리할 건물을 고르세요", `£${p.debt}가 모자랍니다. 지은 값의 절반을 돌려받아요.`, "");
        const b = g.slots[draft.slot];
        return line(`${placeOf(draft.slot)} 정리`, `£${Math.floor(S.tileOf(b.kind, b.level).money / 2)}를 받고 지도에서 치웁니다.`, go("정리하기"));
      }
      case "build": {
        if (draft.slot != null && draft.kind == null) {
          const kinds = m.builds.filter((b) => b.slot === draft.slot && (draft.pick == null || b.cards.includes(draft.pick)));
          return line(`${nodeOf(draft.slot).name}에 무엇을 지을까요?`, using, cancel, `<div class="ld-from">${kinds.map((b) => `<button type="button" class="ld-chip" data-do="kind" data-arg="${b.kind}">${kindIcon(b.kind)}${KINDS[b.kind].name} £${b.cost}</button>`).join("")}</div>`);
        }
        const b = buildOf(g);
        if (!b) {
          const n = m.builds.filter((x) => (draft.kind == null || x.kind === draft.kind) && (draft.pick == null || x.cards.includes(draft.pick))).length;
          return line(draft.kind == null ? `${S.cardName(draft.pick)} 카드` : `${nextTile(p, draft.kind).level}단계 ${KINDS[draft.kind].name}`, n ? "지도에서 빛나는 자리를 고르세요." : "이 카드로 지을 수 있는 곳이 없어요. 다른 행동의 카드로는 쓸 수 있습니다.", cancel);
        }
        const sp = nextTile(p, b.kind);
        const extra = b.cost - sp.money;
        return line(
          `${nodeOf(b.slot).name}에 ${sp.level}단계 ${KINDS[b.kind].name}${b.over >= 0 ? " (바꿔 짓기)" : ""}`,
          `${coin(b.cost)}${extra ? ` <small>(시장 자원 £${extra} 포함)</small>` : ""}${b.earn ? ` · 시장에 팔아 <em>+£${b.earn}</em>` : ""} · ${using}`,
          cancel + go("짓기"),
          sourcesHTML(g)
        );
      }
      case "road": {
        const r = roadOf(g);
        if (!r) return line(g.rail ? "철도를 놓을 곳을 고르세요" : "운하를 낼 곳을 고르세요", g.rail ? "하나 £5 + 석탄. 이어서 하나 더 고르면 둘에 £15 + 석탄 + 맥주." : "내 건물이나 길에 이어지는 곳, 하나에 £3.", cancel);
        const more = g.rail && draft.links.length === 1 && (m.pairs || []).some((x) => x.links.includes(draft.links[0])) ? " · 하나 더 고를 수 있어요" : "";
        return line(r.links.map(roadName).join(", "), `${coin(r.cost)} · ${using}${more}`, cancel + go(g.rail ? "철도 놓기" : "운하 내기"), sourcesHTML(g));
      }
      case "develop": {
        const n = draft.kinds.length;
        if (!n) return line("치울 타일을 고르세요", `위에서 1-2개를 누르세요. ${m.develop.map((c, i) => `${i + 1}개 £${c}`).join(", ")}`, cancel);
        return line(`${draft.kinds.map((k) => KINDS[k].name).join(", ")} 개량`, `철 ${n}개 ${coin(m.develop[n - 1])} · ${using}`, cancel + go("치우기"), sourcesHTML(g));
      }
      case "sell": {
        const stop = g.phase === "sell" ? `${undo}<button type="button" class="btn btn-ghost btn-sm" data-do="done">그만 팔기</button>` : cancel;
        const s = saleOf(g);
        if (!s) return line("팔 건물을 고르세요", "지도에서 빛나는 내 건물을 누르세요.", stop);
        const b = g.slots[s.slot];
        const sp = S.tileOf(b.kind, b.level);
        const port = NODES[g.buyers[s.buyer].node];
        const drank = Object.values(plan(g)).includes(PORT_JAR + s.buyer);
        const gift = drank && port.key === "camden";
        const kinds = gift ? KINDS.map((_, k) => k).filter((k) => m.sheds && canShed(p, k)) : [];
        if (gift && !kinds.includes(draft.gift)) draft.gift = kinds.includes(b.kind) ? b.kind : kinds[0];
        return line(
          `${placeOf(s.slot)} → ${port.name}`,
          `${sp.vp}점 · 수입 +${sp.income}칸${drank ? ` · 덤 <em>${S.PORTS[port.key].gift}</em>` : ""}${using ? ` · ${using}` : ""}`,
          stop + go("팔기"),
          sourcesHTML(g) + (kinds.length ? `<div class="ld-from"><span>🎁 개량할 타일</span>${kinds.map((k) => `<button type="button" class="ld-chip ${draft.gift === k ? "on" : ""}" data-do="gift" data-arg="${k}">${KINDS[k].name}</button>`).join("")}</div>` : "")
        );
      }
      case "loan":
        return line("빚 £30 내기", `수입 ${signed(p.income)} → <em>${signed(p.income - 3)}</em> · 갚지 않아도 됩니다 · ${using}`, cancel + go("빌리기"));
      case "scout":
        return line("만능 카드 2장 얻기", draft.cards.length === 3 ? `버릴 카드: <em>${draft.cards.map(S.cardName).join(", ")}</em>` : `버릴 카드를 ${3 - draft.cards.length}장 더 고르세요.`, cancel + go("수소문하기", draft.cards.length === 3));
      default:
        return line("쉬기", `카드 한 장만 버립니다 · ${using}`, cancel + go("쉬기"));
    }
  }

  const canShed = (p, k) => {
    const sp = nextTile(p, k);
    return !!sp && !sp.fixed;
  };

  function perform(what, arg) {
    const g = last.game;
    if (what === "cancel") draft = null;
    else if (what === "close") info = null;
    else if (what === "kind") draft.kind = Number(arg);
    else if (what === "gift") draft.gift = Number(arg);
    else if (what === "undo") return sendAction("undo");
    else if (what === "end") return sendAction("end_turn");
    else if (what === "done") return sendAction("sell_done");
    else {
      const from = plan(g);
      const list = (key) => [0, 1].map((i) => from[`${key}${i}`] ?? AUTO);
      const src = { coal: list("coal"), iron: list("iron"), jars: list("jar") };
      const card = g.phase === "act" ? spending(g)[0] : undefined;
      switch (draft.act) {
        case "build":
          return sendAction("build", { card, kind: KINDS[draft.kind].key, slot: draft.slot, ...src });
        case "road":
          return sendAction("road", { card, links: roadOf(g).links, ...src });
        case "develop":
          return sendAction("develop", { card, kinds: draft.kinds.map((k) => KINDS[k].key), ...src });
        case "sell":
          return sendAction("sell", { card, slot: draft.slot, buyer: draft.buyer, kind: draft.gift == null ? "" : KINDS[draft.gift].key, ...src });
        case "scout":
          return sendAction("scout", { card: draft.cards[0], cards: draft.cards.slice(1) });
        case "raze":
          return sendAction("raze", { slot: draft.slot });
        default:
          return sendAction(draft.act, { card });
      }
    }
    render(last);
  }

  // ==================== ALONE WITH BOTS ====================
  // Goals and one's best score, kept in this browser. Only for games without
  // tips, which would play the game by themselves.
  const JOURNAL = "wbg_london_best";
  const GOALS = { full: [80, 110, 140], short: [45, 60, 75] };
  const stars = (score, goals) => goals.map((n) => (score >= n ? "★" : "☆")).join("");

  function journal() {
    try {
      return { best: {}, ...JSON.parse(localStorage.getItem(JOURNAL) || "{}") };
    } catch {
      return { best: {} };
    }
  }

  function keep(j) {
    try {
      localStorage.setItem(JOURNAL, JSON.stringify(j));
    } catch {
      // private window: the record is just not kept
    }
  }

  const alone = (players) => players.filter((p) => !p.isBot).length === 1;

  function goalText(short, seats) {
    const goals = GOALS[short ? "short" : "full"];
    const best = journal().best[`${short ? "short" : "full"}-${seats}`] || 0;
    const next = goals.find((n) => n > best);
    return `<b class="ld-stars">${stars(best, goals)}</b> ${next ? `다음 별 ${next}점` : "별을 다 모았어요"}${best ? ` · 최고 ${best}점` : ""}`;
  }

  // The first look at a finished game writes it down; later ones only read.
  function resultNote(room) {
    const g = room.game;
    if (room.isSpectator || !g.me || room.showTips || !alone(g.players)) return "";
    const len = g.short ? "short" : "full";
    const score = g.players[g.me.seat].points;
    const key = `${room.code}|${room.matches}|${g.step}|${score}`;
    const j = journal();
    if (!j.last || j.last.key !== key) {
      const id = `${len}-${g.players.length}`;
      j.last = { key, prev: j.best[id] || 0 };
      j.best[id] = Math.max(j.last.prev, score);
      keep(j);
    }
    const { prev } = j.last;
    const next = GOALS[len].find((n) => n > score);
    const how = !prev ? "첫 기록이에요!" : score > prev ? `🎉 최고 기록! 지난 기록 ${prev}점` : `내 최고 기록 ${prev}점`;
    return `<b class="ld-stars">${stars(score, GOALS[len])}</b> ${how}${next ? ` · 다음 별까지 ${next - score}점` : ""}`;
  }

  // ==================== PLAYERS ====================
  function renderPlayers(g, myId) {
    const over = g.phase === "finished";
    const best = Math.max(...g.players.map((p) => p.spent));
    const rows = over ? g.order.slice().sort((a, b) => g.players[b].points - g.players[a].points) : g.order;
    $("ld-order").innerHTML = over ? "<span><b>최종 순위</b></span>" : "<span><b>이번 라운드 차례 순서</b> 지난 라운드에 돈을 적게 쓴 사람부터</span>";
    if (!over && !last.isSpectator && g.me && alone(g.players)) $("ld-order").innerHTML += `<span class="ld-goal">${last.showTips ? "🎯 팁을 끄면 별 목표와 기록이 있어요" : `🎯 ${goalText(g.short, g.players.length)}`}</span>`;
    $("ld-players").classList.toggle("few", rows.length <= 2);
    $("ld-players").style.setProperty("--n", rows.length);
    $("ld-players").innerHTML = rows
      .map((seat, i) => {
        const p = g.players[seat];
        const score = (era) => (g.scores[era] ? `${g.scores[era][seat].roads}+${g.scores[era][seat].works}${g.short ? `+${g.scores[era][seat].bonus || 0}` : ""}` : "");
        const lines = over
          ? `<span class="ld-p-line" title="길 점수 + 건물 점수${g.short ? " + 짧은 게임 추가 점수" : ""}"><span>운하 시대</span><b>${score(0)}</b></span>${g.scores[1] ? `<span class="ld-p-line" title="길 점수 + 건물 점수"><span>철도 시대</span><b>${score(1)}</b></span>` : ""}`
          : `<span class="ld-p-line"><span ${counts.attr(`m${seat}|${p.money}`, "bump")}>${coin(p.money)}</span><span class="${p.income < 0 ? "minus" : "plus"}" title="라운드마다 들어오는 돈">수입 <span ${counts.attr(`i${seat}|${p.income}`, "bump")}>${signed(p.income)}</span></span><span title="손에 든 카드">🂠 ${p.cards}</span></span>
          <span class="ld-p-line sub"><span title="이번 라운드에 쓴 돈. 적게 쓴 사람이 다음 라운드에 먼저 합니다" class="${p.spent && p.spent === best ? "most" : ""}">씀 £${p.spent}</span></span>
          <span class="ld-p-line held"><small>자원</small>${[S.COAL, S.IRON, S.BREWERY]
            .map((k) => {
              const n = held(g, seat, k);
              return `<span class="${n ? "" : "none"}" title="건물에 남은 ${KINDS[k].goods}">${kindIcon(k)}${n}</span>`;
            })
            .join("")}</span>
          <span class="ld-p-line next"><small>타일</small>${KINDS.map((k, n) => {
            const sp = nextTile(p, n);
            return `<span title="다음에 지을 ${k.name}: ${sp ? `${sp.level}단계` : "없음"}">${kindIcon(n)}${sp ? sp.level : "-"}</span>`;
          }).join("")}</span>`;
        return `<button type="button" class="ld-player ${p.id === g.turnId ? "active" : ""} ${p.id === myId ? "me" : ""} ${lookAt === seat ? "look" : ""}" style="--seat:${SEATS[seat]}" data-seat="${seat}" title="${esc(p.name)}님의 자원과 타일 보기">
          <span class="ld-p-head"><i>${i + 1}</i><b>${p.isBot ? "🤖 " : ""}${esc(p.name)}</b><strong ${counts.attr(`p${seat}|${p.points}`, "bump")}>${p.points}<small>점</small></strong></span>
          ${lines}</button>`;
      })
      .join("");
    $("ld-players")
      .querySelectorAll("[data-seat]")
      .forEach((b) =>
        b.addEventListener("click", () => {
          const s = Number(b.dataset.seat);
          lookAt = lookAt === s || (g.me && g.me.seat === s) ? null : s;
          render(last);
        })
      );
  }

  // ==================== TIP ====================
  function renderTip(g, mine, room) {
    const tip = mine && room.showTips && g.tip ? g.tip : null;
    tipSlot($("ld-tip-card"), !!tip, room);
    if (!tip) return;
    $("ld-tip-title").textContent = tip.title;
    $("ld-tip-detail").textContent = tip.detail;
  }

  // Puts the suggested move together, for the player to look at and confirm.
  function takeTip() {
    const g = last && last.game;
    if (!g || !g.tip || !g.moves) return;
    const { type, payload: p = {} } = g.tip.move;
    const kind = KINDS.findIndex((k) => k.key === p.kind);
    if (type === "sell_done") return sendAction("sell_done");
    draft = { act: type, pick: p.card ?? null, links: p.links || [], kinds: [], slot: p.slot ?? null, buyer: p.buyer ?? null, from: {}, kind: kind < 0 ? null : kind };
    if (type === "develop") draft.kinds = p.kinds.map((key) => KINDS.findIndex((k) => k.key === key));
    if (type === "scout") draft.cards = [p.card, ...p.cards];
    render(last);
    showMap();
  }

  // ==================== THE ERA TURNS ====================
  // The boats are counted and gone: the score sheet comes up over the map
  // while the first train runs across it. It never blocks the table.
  function showEra(g) {
    const el = $("ld-show");
    clearTimeout(showTimer);
    window.SoundFX.bonus();
    const rows = g.players
      .map((p, i) => ({ p, s: g.scores[0][i] }))
      .sort((a, b) => b.p.points - a.p.points)
      .map(({ p, s }) => `<tr style="--seat:${SEATS[p.seat]}"><th><i></i>${esc(p.name)}</th><td>${s.roads}</td><td>${s.works}</td><td>${p.points - s.roads - s.works}</td><td><b>${p.points}</b></td></tr>`)
      .join("");
    el.className = `ld-show ${still() ? "still" : ""}`;
    el.innerHTML = `<div class="ld-show-card"><p>운하 시대 결산</p><table><thead><tr><th></th><th>길</th><th>건물</th><th title="거래소 맥주로 받은 점수">덤</th><th>합계</th></tr></thead><tbody>${rows}</tbody></table>
      <h3>🚂 철도 시대가 열렸습니다</h3><small>운하와 1단계 건물이 사라지고, 2단계부터는 남아 한 번 더 점수를 냅니다</small><button type="button" class="btn btn-gold btn-sm">지도 보기</button></div>
      <div class="ld-show-train">${S.TRAIN}</div>`;
    const close = () => {
      clearTimeout(showTimer);
      el.className = "ld-show hidden";
    };
    el.querySelector("button").addEventListener("click", close);
    showTimer = setTimeout(close, 14000);
  }

  // ==================== LOBBY ====================
  function renderLobby(room) {
    const wrap = $("lobby-london-options");
    const show = room.gameId === "london";
    wrap.classList.toggle("hidden", !show);
    if (!show) return;
    const dis = room.hostId === room.myId ? "" : "disabled";
    const length = (room.gameOptions || {}).length || "full";
    const option = (value, title, text) => `<label><input type="radio" name="ld-length" value="${value}" ${length === value ? "checked" : ""} ${dis}/><span><b>${title}</b> — ${text}</span></label>`;
    wrap.innerHTML = `<div class="tabula-lobby-head"><strong>⛵ 런던 상회 설정</strong></div>
      <div class="rb-toggles">${option("full", "두 시대 모두", "운하 시대와 철도 시대를 이어서 합니다. 40-90분")}${option("short", "짧게", "운하 시대만 하고 끝냅니다. 남은 돈과 수입, 2단계 이상 건물이 점수를 더 줍니다. 첫 판에 좋아요. 20-40분")}</div>
      ${room.players.length > 1 && alone(room.players) ? `<p class="ld-goal lobby">🎯 ${room.showTips ? "실시간 팁을 끄면 별 목표에 도전하고 최고 기록을 남길 수 있어요" : `${room.players.length}인 ${length === "short" ? "짧은 게임" : "두 시대"}: ${goalText(length === "short", room.players.length)}`}</p>` : ""}`;
    wrap.querySelectorAll("input").forEach((el) => el.addEventListener("change", () => W().send({ type: "update_settings", gameOptions: { length: el.value } })));
  }

  function reset() {
    draft = null;
    lookAt = null;
    stepKey = "";
    wasMine = false;
    wasRail = null;
    wasStep = null;
    clearTimeout(showTimer);
    $("ld-show").className = "ld-show hidden";
  }

  // The tile table of the rules window.
  function pilesHTML() {
    return KINDS.map((k, i) => {
      const rows = uniq(MAT[i].map((sp) => sp.level)).map((level) => {
        const sp = S.tileOf(i, level);
        const n = MAT[i].filter((x) => x.level === level).length;
        const note = sp.boat ? "운하 시대만" : sp.rail ? "철도 시대만" : sp.fixed ? "개량 불가" : "";
        const need = [sp.coal && `석탄 ${sp.coal}`, sp.iron && `철 ${sp.iron}`].filter(Boolean).join(" ");
        const last = i <= S.POTTERY ? sp.beer : i === S.BREWERY ? "1 / 2" : sp.cubes;
        return `<tr><td>${level}단계 ×${n}${note && `<small>${note}</small>`}</td><td>£${sp.money}</td><td>${need || "-"}</td><td>${last}</td><td>${sp.vp}</td><td>+${sp.income}</td><td>${sp.link}</td></tr>`;
      });
      return `<table><caption>${kindIcon(i)} ${k.name}</caption><thead><tr><th></th><th>값</th><th>자재</th><th>${i <= S.POTTERY ? `<span title="팔 때 드는 맥주">맥주</span>` : "자원"}</th><th>점수</th><th>수입</th><th>길</th></tr></thead><tbody>${rows.join("")}</tbody></table>`;
    }).join("");
  }

  document.addEventListener("DOMContentLoaded", () => {
    $("ld-pile-table").innerHTML = pilesHTML();
    $("ld-tip-go").addEventListener("click", takeTip);
    document.addEventListener("keydown", (e) => {
      if (e.key !== "Escape" || !draft || !last || last.gameId !== "london" || !last.game || last.game.phase !== "act") return;
      draft = null;
      render(last);
    });
  });

  window.LondonTable = { builtSVG, cardOf, wayArt };
  window.GameRegistry.register({
    id: "london",
    seatColors: SEATS,
    // Lobby badge: the clock tower over a railway.
    icon: `<rect width="40" height="40" rx="10" fill="#2b3f52"/><circle cx="29" cy="11" r="5.500" fill="#f0c65a"/><path d="M13 30V13h9v17z" fill="#ead9b0" stroke="#22180f" stroke-width="1.200"/><path d="M12 13 17.500 3 23 13z" fill="#7f98a0" stroke="#22180f" stroke-width="1.200" stroke-linejoin="round"/><circle cx="17.500" cy="17.500" r="3" fill="#fffbe8" stroke="#22180f"/><path d="M17.500 15.500v2h1.500" stroke="#22180f" stroke-width=".9" fill="none"/><path d="M15.500 23v7M19.500 23v7" stroke="#8a744c" stroke-width="1.200"/>
      <path d="M22 22h12v8H22z" fill="#a8432f" stroke="#22180f" stroke-width="1.200"/><path d="M4 31.500h32M4 35.500h32" stroke="#e9dcb8" stroke-width="1.800"/><path d="M8 30v7M14 30v7M20 30v7M26 30v7M32 30v7" stroke="#b98d4a" stroke-width="2.200"/>`,
    view: "london",
    prefix: "ld",
    render,
    renderLobby,
    resultNote,
    reset,
    rulesModal: "modal-rules-london",
    openTutorial: () => window.LondonTutorial.open(),
    brief: {
      lines: [
        "차례마다 카드를 한 장씩 내고 **행동 두 번**: 짓기, 길 놓기, 팔기, 개량, 빚내기, 수소문.",
        "건물은 **쓰이거나 팔려야 완성**됩니다. 완성되면 매 라운드 들어오는 돈이 늘고, 결산 때 점수가 돼요.",
        "운하 시대가 끝나면 점수를 세고 지도를 비웁니다. 철도 시대까지 마치고 **점수가 가장 높은 상회**가 이깁니다.",
      ],
      pic: () => window.LondonTutorial.pic(true),
    },
    options: { defaultMaxPlayers: 4 },
  });
})();
