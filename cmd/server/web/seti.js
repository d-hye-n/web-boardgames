// 세티 프로젝트 (seti) table UI. Rendered by app.js when room.gameId === "seti".
//
// The server sends every option a player has as { id, text }. This file only
// decides where an option is shown: on the solar system, on a card, on a tile,
// or, if it has no place of its own, as a button in the panel.
(function () {
  const { $, W, esc, sendAction, newcomers } = window.WBGUtil;

  const SEATS = ["#e5484d", "#3e8bff", "#f0b429", "#30a46c"];
  const NEUTRAL = "#b9c2d0";
  const STAR = ["#f2c14e", "#e5604d", "#4f8ff0", "#59607a"]; // yellow, red, blue, black
  const STAR_NAME = ["노랑", "빨강", "파랑", "검정"];
  const TRACE = ["red", "yellow", "blue"];
  const TRACE_NAME = ["분홍 흔적", "노랑 흔적", "파랑 흔적"];
  const GLYPH = [["red", "ᚠ"], ["purple", "ᚢ"], ["blue", "ᚦ"], ["yellow", "ᚱ"], ["orange", "ᚷ"], ["gray", "ᛃ"], ["green", "ᛉ"]];
  const KIND = ["탐사선", "망원경", "컴퓨터"];
  const PLANET = {
    M: ["수성", "#b7a79a", 9], V: ["금성", "#e8c27a", 11], E: ["지구", "#3f8fd8", 12], R: ["화성", "#d9603b", 10], J: ["목성", "#d8a878", 17],
    S: ["토성", "#e2cf98", 14], U: ["천왕성", "#8fd6da", 13], N: ["해왕성", "#4a6fe0", 13], O: ["오무아무아", "#a0785a", 9],
  };

  // Tokens of the server's texts: [pub]2 becomes an icon and a number.
  const ICON = {
    vp: ["★", "점수"], cr: ["💰", "크레딧"], en: ["⚡", "에너지"], pub: ["📣", "명성"], data: ["🔷", "데이터"], card: ["🎴", "무작위 카드"],
    pick: ["🃏", "카드 고르기"], tok: ["📶", "신호 토큰"], exo: ["🦴", "외계 화석"], move: ["👣", "이동"], acard: ["👽", "외계종 카드"],
    income: ["📥", "수입 증가"], launch: ["🚀", "발사"], orbit: ["🛰️", "궤도선"], land: ["🛬", "착륙"], scan: ["🔭", "스캔"], sig: ["📡", "신호"],
    tech: ["🔬", "기술"], rot: ["🔄", "태양계 공전"], "trace-any": ["🔘", "아무 흔적"],
  };
  function icon(key) {
    const g = /^gl-(.+)$/.exec(key);
    if (g) {
      const i = GLYPH.findIndex((x) => x[0] === g[1]);
      return `<i class="se-i se-gl ${g[1]}" title="상형문자">${GLYPH[i] ? GLYPH[i][1] : "?"}</i>`;
    }
    const t = /^(trace|org)-(red|yellow|blue)$/.exec(key);
    if (t) return `<i class="se-i se-dot ${t[2]}" title="${TRACE_NAME[TRACE.indexOf(t[2])]}">${t[1] === "org" ? "◎" : "●"}</i>`;
    const x = ICON[key];
    return x ? `<i class="se-i se-ic-${key}" title="${x[1]}">${x[0]}</i>` : `[${key}]`;
  }
  const rich = (s) => esc(s || "").replace(/\[([a-z-]+)\](\d*)/g, (_, k, n) => `<span class="se-t">${icon(k)}${n ? `<b>${n}</b>` : ""}</span>`);
  const plain = (s) => String(s || "").replace(/\[([a-z-]+)\](\d*)/g, (_, k, n) => `${(ICON[k] || ["", k.startsWith("trace") ? "흔적" : "토큰"])[1]}${n ? " " + n : ""}`);

  let lastRoom = null;
  let sentSeq = -1; // state my last click was about: ignore a second click
  let tab = "lab";
  let seat = -1; // whose institute is shown, -1 for my own
  let flyer = null; // probe picked to move
  let asked = ""; // question the tab was last opened for
  const fresh = newcomers(900);

  const color = (s) => (s < 0 ? NEUTRAL : SEATS[s]);
  const dot = (s, title = "", cls = "") => `<span class="se-mark ${cls}" style="--c:${color(s)}" title="${esc(title)}"></span>`;
  const nameOf = (g, s) => (s < 0 ? "중립" : g.players[s].name);
  const marks = (g, list) => list.map((s) => dot(s, nameOf(g, s))).join("");

  function choose(id) {
    const g = lastRoom && lastRoom.game;
    if (!g || sentSeq === g.seq) return;
    if (sendAction("choose", { id }) !== false) sentSeq = g.seq;
  }

  // ==================== OPTIONS ====================
  const allOpts = (g) => [...((g.ask && g.ask.opts) || []), ...(g.acts || [])];
  const isAsk = (g, o) => !!g.ask && g.ask.opts.includes(o);
  const ROW = /^(?:row|rs|scan:row|scan:tok):(\d+)(?::|$)/;
  const HAND = /^(?:inc|dis|tri|di|day|sw|hs|scan:hand|play|corner|prep):(\d+)(?::|$)/;
  const SKY = /^(?:sig|full|scan:earth|scan:merc):(\d+)$/;
  // Where an option has its own place on the table.
  function placeOf(g, id) {
    if (id.startsWith("mv:")) return "map";
    if (ROW.test(id)) return "row";
    const m = HAND.exec(id);
    const me = g.players[g.mySeat];
    return m && me && (me.hand || []).includes(Number(m[1])) ? "hand" : "";
  }
  const at = (g, re, n) => allOpts(g).filter((o) => { const m = re.exec(o.id); return m && Number(m[1]) === n; });
  const has = (g, id) => allOpts(g).find((o) => o.id === id);
  const pickAttr = (g, o, cls = "") => (o ? `data-pick="${esc(o.id)}" role="button" tabindex="0" title="${esc(plain(o.text))}" class="${cls} se-can ${isAsk(g, o) ? "ask" : ""}"` : `class="${cls}"`);
  const button = (g, o, text, cls = "") => `<button type="button" class="se-btn ${cls} ${g.tip && g.tip.id === o.id ? "tip" : ""}" data-pick="${esc(o.id)}">${text || rich(o.text)}</button>`;

  // ==================== RENDER ====================
  function render(room) {
    lastRoom = room;
    const g = room.game;
    if (!g) return;
    sentSeq = -1; // also after a reconnect that lost the click
    if (flyer !== null && !allOpts(g).some((o) => o.id.startsWith(`mv:${flyer}:`))) flyer = null;
    const key = g.ask ? `${g.ask.kind}|${g.ask.title}` : "";
    if (key !== asked) {
      asked = key;
      const to = g.ask && { tech: "tech", trace: "alien", acard: "alien", specimen: "alien", decode: "alien", exert: "alien", land: "planet", remove: "planet", gold: "goal", task: "goal", slot: "lab", agency: "lab" }[g.ask.kind];
      if (to) tab = g.ask.opts[0].id.startsWith("am:") ? "alien" : to; // am: a marker on a species board
      if (to === "lab") seat = -1;
    }

    $("se-room-badge").textContent = `방 ${room.code}`;
    $("se-round-badge").textContent = g.finished ? "게임 종료" : g.phase === "setup" ? "준비" : `${g.round} / ${g.rounds} 라운드`;
    $("se-deck-badge").textContent = `덱 ${g.deck}장`;
    $("se-spectator-badge").classList.toggle("hidden", g.mySeat >= 0);
    W().updateTimerBadge();
    $("se-banner").className = "turn-banner" + (g.isMyTurn ? " my-turn" : "");
    $("se-banner-text").innerHTML = bannerText(g);

    renderPanel(g);
    $("se-map").innerHTML = map(g);
    $("se-seats").innerHTML = seats(g);
    renderCards(g);
    renderSide(g);
    $("se-log").innerHTML = (g.log || [])
      .slice()
      .reverse()
      .map((l) => `<div class="tb-log-item ${l.seat < 0 ? "se-log-all" : ""}">${l.seat < 0 ? "" : `${dot(l.seat)} <b>${esc(g.players[l.seat].name)}</b> `}${rich(l.text)}</div>`)
      .join("");

    if (g.finished) W().renderResultModal(g);
    else $("modal-result").classList.add("hidden");
  }

  function bannerText(g) {
    if (g.finished) return "탐사가 끝났습니다. 최종 점수가 공개됐어요.";
    if (g.phase === "setup") return g.isMyTurn ? `🏗️ <b>준비</b> — ${esc(g.ask ? g.ask.title : "")}` : "다른 연구소가 준비하는 중입니다…";
    if (g.isMyTurn) {
      if (g.ask) return `<b>${rich(g.ask.title)}</b>`;
      return g.main ? "주요 행동을 마쳤습니다. 보조 행동을 더 하거나 <b>차례를 끝내세요</b>." : "🔭 <b>내 차례</b>입니다. 주요 행동을 하나 고르세요.";
    }
    const who = g.active.map((s) => g.players[s].name)[0];
    return `${esc(who || "")}님의 차례입니다…`;
  }

  // Groups of buttons: the question first, then what can be done besides.
  function renderPanel(g) {
    const parts = [];
    const hint = (list) => {
      const where = new Set(list.map((o) => placeOf(g, o.id)));
      const t = [where.has("map") && "태양계의 빛나는 칸", where.has("row") && "공개된 카드", where.has("hand") && "내 손 카드"].filter(Boolean);
      return t.length ? `<p class="se-hint">👉 ${t.join(", ")}에서 고를 수 있어요.</p>` : "";
    };
    if (g.ask) {
      const free = g.ask.opts.filter((o) => !placeOf(g, o.id));
      const cards = free.filter((o) => cardOf(g, o) !== null);
      const rest = free.filter((o) => cardOf(g, o) === null && o.id !== "skip");
      const skip = free.find((o) => o.id === "skip");
      parts.push(`<div class="se-ask">
          <div class="se-ask-title">${rich(g.ask.title)}</div>
          ${hint(g.ask.opts)}
          ${cards.length ? `<div class="se-cards">${cards.map((o) => card(g, cardOf(g, o), button(g, o, "고르기", "gold"))).join("")}</div>` : ""}
          ${rest.length ? `<div class="se-opts">${rest.map((o) => askButton(g, o)).join("")}</div>` : ""}
          ${skip ? button(g, skip, "", "ghost") : ""}
        </div>`);
    }
    if (g.acts && g.acts.length) {
      const MAIN = /^(launch|orbit|land|scan|analyze|tech|future|xeno|play)\b/;
      const main = g.acts.filter((o) => MAIN.test(o.id) && !placeOf(g, o.id));
      const pass = has(g, "pass");
      const end = has(g, "end");
      const free = g.acts.filter((o) => !MAIN.test(o.id) && !placeOf(g, o.id) && o.id !== "pass" && o.id !== "end");
      const swap = free.filter((o) => o.id.startsWith("ex:"));
      const other = free.filter((o) => !o.id.startsWith("ex:"));
      if (!g.ask && !g.main) {
        parts.push(`<div class="se-group"><b>주요 행동</b><div class="se-opts">${main.map((o) => button(g, o, "", "main")).join("")}
          ${g.acts.some((o) => o.id.startsWith("play:")) ? `<span class="se-note">🃏 카드 사용은 손 카드에서</span>` : ""}${pass ? button(g, pass, "🌙 라운드 패스", "ghost") : ""}</div></div>`);
      }
      if (end) parts.push(`<div class="se-group">${button(g, end, "✔ 차례 끝내기", "gold wide")}</div>`);
      if (other.length || swap.length)
        parts.push(`<div class="se-group"><b>보조 행동</b><div class="se-opts">${other.map((o) => button(g, o)).join("")}${
          swap.length ? `<details class="se-swap"><summary>🔁 자원 교환 ${swap.length}</summary><div class="se-opts">${swap.map((o) => button(g, o)).join("")}</div></details>` : ""
        }</div></div>`);
    }
    if (g.tip) parts.push(`<div class="se-tip">💡 추천: ${rich(g.tip.text)} <button type="button" class="btn btn-xs btn-secondary" data-pick="${esc(g.tip.id)}">이대로 하기</button></div>`);
    const open = document.querySelector("#se-panel .se-swap");
    const kept = open && open.open;
    $("se-panel").innerHTML = parts.join("");
    const now = document.querySelector("#se-panel .se-swap");
    if (kept && now) now.open = true;
  }

  function askButton(g, o) {
    const m = /^ag:(\d+)$/.exec(o.id);
    if (!m) return button(g, o);
    return button(g, o, agencyText(g.book.agencies[Number(m[1])]), "agency");
  }
  const agencyText = (a) => `<strong>${esc(a.name)}${a.easy ? ` <em>추천</em>` : ""}</strong>
    ${a.always ? `<span>늘: ${rich(a.always)}</span>` : ""}${a.once ? `<span>라운드마다: ${rich(a.once)}</span>` : ""}<span>시작 ${rich(a.start)} · 수입 ${rich(a.income)}</span>`;

  // The card an option is about, when it is in neither the row nor the hand.
  function cardOf(g, o) {
    const m = /^(?:ec|rec)(?=:)/.test(o.id) || HAND.test(o.id) ? Number(o.id.split(":")[1]) : -1;
    if (g.cards[m]) return m;
    const a = /^open:(\d)$/.exec(o.id);
    if (a) return g.aliens[Number(a[1])].open;
    return null;
  }

  // ==================== SOLAR SYSTEM ====================
  const R0 = 42;
  const RW = 47;
  const BAND = [234, 300];
  const point = (r, deg) => [r * Math.cos((deg * Math.PI) / 180), r * Math.sin((deg * Math.PI) / 180)].map((v) => Math.round(v * 10) / 10);
  const mid = (s) => -90 + s * 45;
  function wedge(r1, r2, s, pad = 0) {
    const a = mid(s) - 22.5 + pad;
    const b = mid(s) + 22.5 - pad;
    const [p1, p2, p3, p4] = [point(r1, a), point(r2, a), point(r2, b), point(r1, b)];
    return `M${p1} L${p2} A${r2} ${r2} 0 0 1 ${p3} L${p4} A${r1} ${r1} 0 0 0 ${p1}Z`;
  }

  function planetArt(k, x, y) {
    const [name, c, r] = PLANET[k];
    const ring = k === "S" ? `<ellipse cx="${x}" cy="${y}" rx="${r + 8}" ry="5" fill="none" stroke="#cdb678" stroke-width="2.5" transform="rotate(-18 ${x} ${y})"/>` : "";
    const land = k === "E" ? `<path d="M${x - 7} ${y - 4}q5-5 9 0t-2 6q-6 1-7-6z" fill="#58b368"/>` : "";
    const bands = k === "J" ? `<path d="M${x - 15} ${y - 4}h30M${x - 16} ${y + 3}h32" stroke="#a8703f" stroke-width="2.5" opacity=".7"/>` : "";
    return `<circle cx="${x}" cy="${y}" r="${r}" fill="${c}" stroke="rgba(255,255,255,.55)"/>${bands}${land}${ring}
      <text x="${x}" y="${y + r + 10}" class="se-pname">${name}</text>`;
  }

  function map(g) {
    const moves = {};
    allOpts(g).forEach((o) => {
      const m = /^mv:(\d+):(\d+):(\d+)$/.exec(o.id);
      if (m && (flyer === null || Number(m[1]) === flyer)) (moves[`${m[2]}:${m[3]}`] = moves[`${m[2]}:${m[3]}`] || []).push(o);
    });
    const cells = [];
    const art = [];
    g.space.forEach((ring, r) =>
      ring.forEach((c, s) => {
        const can = moves[`${r}:${s}`];
        const [x, y] = point(R0 + RW * (r + 0.5), mid(s));
        cells.push(`<path d="${wedge(R0 + RW * r, R0 + RW * (r + 1), s)}" ${pickAttr(g, can && can[0], `se-cell d${c.d}`)}/>`);
        if (PLANET[c.k]) art.push(planetArt(c.k, x, y - 3));
        else if (c.k === "a") art.push(`<g class="se-rock"><circle cx="${x - 9}" cy="${y - 5}" r="4"/><circle cx="${x + 5}" cy="${y - 9}" r="3"/><circle cx="${x + 10}" cy="${y + 4}" r="5"/><circle cx="${x - 3}" cy="${y + 7}" r="3.4"/></g>`);
        else if (c.k === "c") art.push(`<g class="se-comet"><path d="M${x + 14} ${y - 12}L${x - 3} ${y + 1}l5 5z"/><circle cx="${x - 3}" cy="${y + 4}" r="5"/></g>`);
      })
    );
    return `<svg viewBox="-306 -306 612 612" class="se-svg" aria-label="태양계">
      ${cells.join("")}
      <circle r="${R0 - 4}" class="se-sun"/><text y="-3" class="se-sun-t">다음 공전</text><text y="14" class="se-sun-n">원판 ${g.nextDisc + 1}</text>
      <g class="se-art">${art.join("")}</g>
      ${g.sky.map((star, s) => band(g, star, s)).join("")}
      ${extras(g)}
      ${ships(g)}
    </svg>`;
  }

  // One star and its data track.
  function band(g, star, s) {
    const b = g.book.stars[star];
    const t = g.tracks[star];
    const opts = at(g, SKY, star);
    const n = Math.max(b.size, t.marks.length);
    const step = Math.min(7.2, 38 / n);
    const spots = Array.from({ length: n }, (_, i) => {
      const [x, y] = point(276, mid(s) + (i - (n - 1) / 2) * step);
      const who = t.marks[i];
      return `<circle cx="${x}" cy="${y}" r="7.5" class="se-spot" fill="${who === undefined ? (i < b.size ? "rgba(140,200,255,.25)" : "none") : color(who)}"/>${who === undefined && i === 1 ? `<text x="${x}" y="${y + 3.5}" class="se-spot-t">+2</text>` : ""}`;
    }).join("");
    const lower = s > 2 && s < 6;
    const [x, y] = point(lower ? 252 : 254, mid(s));
    const wins = t.wins.map((w, i) => { const [wx, wy] = point(294, mid(s) - 19 + i * 5); return `<rect x="${wx - 4}" y="${wy - 4}" width="8" height="8" rx="2" fill="${color(w)}" stroke="#fff"/>`; }).join("");
    const rot = lower ? mid(s) - 90 : mid(s) + 90;
    return `<g ${pickAttr(g, opts[0], "se-star")}><title>${esc(b.name)} · 첫 승리 ${esc(plain(b.first))} · 다음 승리 ${esc(plain(b.again))}</title>
      <path d="${wedge(BAND[0], BAND[1], s, 0.6)}" fill="${STAR[b.color]}" class="se-band"/>
      <text transform="translate(${x} ${y}) rotate(${rot})" class="se-star-name">${esc(b.name)}</text>${spots}${wins}</g>`;
  }

  // Tokens that a species puts on the map.
  function extras(g) {
    const out = [];
    g.aliens.forEach((a) => {
      const x = a.extra;
      if (!x) return;
      (x.anomalies || []).forEach((n) => {
        const [px, py] = point(226, mid(n.sector) - 15);
        out.push(`<g class="se-anom ${x.next === n.color ? "next" : ""}"><title>이상 현상 (${TRACE_NAME[n.color]}): ${esc(plain(n.text))}</title><path d="M${px} ${py - 10}l9 10-9 10-9-10z" class="${TRACE[n.color]}"/></g>`);
      });
      (x.stars || []).forEach((c, s) => {
        if (!c) return;
        const [px, py] = point(242, mid(s) + 18);
        out.push(`<text x="${px}" y="${py + 5}" class="se-rune ${GLYPH[c - 1][0]}">${GLYPH[c - 1][1]}</text>`);
      });
      if (x.planets)
        g.space.forEach((ring, r) => ring.forEach((c, s) => {
          const i = "MVERJSUNO".indexOf(c.k);
          if (i < 0 || !x.planets[i]) return;
          const [px, py] = point(R0 + RW * (r + 0.5), mid(s));
          out.push(`<text x="${px + 15}" y="${py - 10}" class="se-rune ${GLYPH[x.planets[i] - 1][0]}">${GLYPH[x.planets[i] - 1][1]}</text>`);
        }));
    });
    return out.join("");
  }

  function ships(g) {
    const by = {};
    g.players.forEach((p) => {
      p.probes.forEach((c, k) => (by[`${c.r}:${c.s}`] = by[`${c.r}:${c.s}`] || []).push({ seat: p.seat, k }));
      (p.caps || []).forEach((c, k) => (by[`${c.r}:${c.s}`] = by[`${c.r}:${c.s}`] || []).push({ seat: p.seat, k: 100 + k, item: c.item }));
    });
    return Object.entries(by)
      .map(([key, list]) => {
        const [r, s] = key.split(":").map(Number);
        const [x, y] = point(R0 + RW * (r + 0.5), mid(s));
        return list
          .map((q, i) => {
            const px = x + (i - (list.length - 1) / 2) * 15;
            const mine = q.seat === g.mySeat && allOpts(g).some((o) => o.id.startsWith(`mv:${q.k}:`));
            const shape = q.k >= 100 ? `<rect x="${px - 7}" y="${y - 22}" width="14" height="14" rx="4"/>` : `<path d="M${px} ${y - 27}l8 18-8-4-8 4z"/>`;
            return `<g class="se-ship ${mine ? "mine" : ""} ${mine && flyer === q.k ? "on" : ""}" style="--c:${color(q.seat)}" ${mine ? `data-flyer="${q.k}" role="button" tabindex="0"` : ""}><title>${esc(nameOf(g, q.seat))}의 ${q.k >= 100 ? `캡슐 ${esc(plain(q.item || ""))}` : "탐사선"}</title>${shape}</g>`;
          })
          .join("");
      })
      .join("");
  }

  // ==================== CARDS ====================
  function card(g, id, foot = "", cls = "") {
    const c = g.cards[id];
    if (!c) return "";
    const body = [
      c.text && `<p>${rich(c.text)}</p>`,
      ...(c.circles || []).map((x) => `<p class="se-mis">◯ ${rich(x.on)} → ${rich(x.fx)}</p>`),
      c.cond && `<p class="se-mis">🎯 ${rich(c.cond)} → ${rich(c.reward)}</p>`,
      c.message && `<p class="se-mis">📨 15점 뒤에 → ${rich(c.reward)}</p>`,
      c.end && `<p class="se-end">🏁 ${rich(c.end)}</p>`,
    ].filter(Boolean).join("");
    return `<div class="se-card ${cls} ${c.alien ? "alien" : ""}" style="--s:${STAR[c.sector]}" ${fresh.attr(`c${id}`, "deal")}>
      <div class="se-card-top"><span class="se-corner" title="버려서 받는 보조 행동">${rich(c.corner)}</span><span class="se-sector" title="${STAR_NAME[c.sector]} 구역"></span></div>
      <div class="se-card-name"><b>${esc(c.name)}</b><span class="se-cost" title="비용">${c.cost}💰</span></div>
      <div class="se-card-body">${body}</div>
      <div class="se-card-foot"><span title="수입으로 묻으면">📥 ${icon(c.income)}</span><small>${esc(c.alien || (c.expand ? "우주 기관" : ""))} ${esc(c.no)}</small></div>
      ${foot ? `<div class="se-card-do">${foot}</div>` : ""}
    </div>`;
  }

  // Short labels for what can be done with a card.
  function cardButtons(g, list) {
    return list
      .map((o) => {
        const k = o.id.split(":");
        const star = k[k.length - 1];
        const label =
          { play: "사용", corner: "버리기", prep: "준비", row: "가져오기", inc: "수입으로", dis: "버리기", tri: "3번 받기", di: "버리고 수입", day: "버리기", sw: "바꾸기" }[k[0]] ||
          (k[1] === "tok" ? `📶 ${g.book.stars[star].name}` : `📡 ${g.book.stars[star].name}`);
        return button(g, o, label, `sm ${isAsk(g, o) || k[0] === "play" ? "gold" : ""}`);
      })
      .join("");
  }

  function renderCards(g) {
    const me = g.mySeat >= 0 ? g.players[g.mySeat] : null;
    fresh.see(`${lastRoom.code}`, [...g.row, ...((me && me.hand) || [])].map((c) => `c${c}`), 60);
    const deck = has(g, "deck");
    $("se-row").innerHTML = `<h3>공개된 카드 <small>스캔에 쓰면 카드 색의 별에 신호를 놓습니다</small></h3><div class="se-cards">${g.row
      .map((c, i) => (c < 0 ? `<div class="se-card gap">빈칸</div>` : card(g, c, cardButtons(g, at(g, ROW, i)))))
      .join("")}${deck ? `<button type="button" class="se-card back" data-pick="deck">덱 맨 위<br/>카드</button>` : ""}</div>`;
    $("se-hand").classList.toggle("hidden", !me);
    if (!me) return;
    $("se-hand").innerHTML = `<h3>내 손 <small>${me.handCount}장</small></h3><div class="se-cards">${
      (me.hand || []).map((c) => card(g, c, cardButtons(g, at(g, HAND, c)))).join("") || `<p class="se-empty">카드가 없습니다.</p>`
    }</div>`;
  }

  // ==================== PLAYERS ====================
  function seats(g) {
    return g.players
      .map((p) => {
        const on = g.active.includes(p.seat);
        const res = p.rival
          ? `<span class="se-t">📈<b>${g.rival.progress}</b></span><span class="se-t">🔷<b>${g.rival.data}</b></span>`
          : ["cr", "en", "data", "tok", "exo"].filter((k) => p[k] || k !== "tok" && k !== "exo").map((k) => `<span class="se-t">${icon(k)}<b>${p[k]}</b></span>`).join("") + `<span class="se-t">${icon("pick")}<b>${p.handCount}</b></span>`;
        return `<button type="button" class="se-seat ${on ? "on" : ""} ${p.passed ? "passed" : ""} ${shown(g) === p.seat ? "shown" : ""}" data-seat="${p.seat}" style="--c:${SEATS[p.seat]}">
          <span class="se-seat-name">${dot(p.seat)} ${esc(p.name)}${p.seat === g.mySeat ? " (나)" : ""}${p.isBot ? " 🤖" : ""}${g.start === p.seat ? ` <i title="시작 플레이어">🚩</i>` : ""}${p.passed ? " 🌙" : ""}</span>
          <span class="se-seat-score">${p.score}<small>점</small></span>
          <span class="se-seat-res">${res}<span class="se-t">${icon("pub")}<b>${p.pub}</b></span></span></button>`;
      })
      .join("");
  }
  const shown = (g) => (seat >= 0 && seat < g.players.length ? seat : Math.max(0, g.mySeat));

  const TABS = [["lab", "연구소"], ["planet", "행성"], ["tech", "기술"], ["alien", "외계종"], ["goal", "점수판"]];
  function renderSide(g) {
    const lit = { tech: /^tk:/, alien: /^(tr|dec|sp|at|open|blind|exr|am):/, planet: /^(orbit|land|rm|rmm):/, goal: /^(gold|ob):/, lab: /^(slot|data|done):/ };
    const opts = allOpts(g);
    $("se-tabs").innerHTML = TABS.map(([k, t]) => `<button type="button" class="se-tab ${tab === k ? "on" : ""} ${opts.some((o) => lit[k].test(o.id)) ? "lit" : ""}" data-tab-to="${k}">${t}</button>`).join("");
    $("se-side").innerHTML = { lab, planet: planetTab, tech: techTab, alien: alienTab, goal: goalTab }[tab](g);
  }

  function lab(g) {
    const p = g.players[shown(g)];
    if (p.rival) return rivalTab(g, p);
    const mine = p.seat === g.mySeat;
    const inc = ["cr", "en", "card", "pub", "data", "tok"].filter((k) => p.income[k]).map((k) => `<span class="se-t">${icon(k)}<b>${p.income[k]}</b></span>`).join(" ");
    const slots = [0, 1, 2, 3, 4, 5].map((i) => {
      const full = i < p.top;
      const top = mine && i === p.top ? has(g, "data:t") : null;
      const low = mine ? has(g, `data:b:${i}`) || has(g, `slot:${i}`) : null;
      const t = p.slots[i];
      const gift = { 1: rich("[pub]1"), 3: rich("[income]") }[i] || (t >= 0 ? rich("[vp]2") : "");
      return `<div class="se-col"><div ${pickAttr(g, top, `se-bit ${full ? "full" : ""}`)}>${full ? "🔷" : gift || "·"}</div>
        ${i === 1 || i === 3 ? `<div class="se-low none"></div>` : `<div ${pickAttr(g, low, `se-low ${t >= 0 ? "has" : ""} ${p.low[i] ? "full" : ""}`)}>${t < 0 ? "기술 칸" : p.low[i] ? "🔷" : rich(["[cr]1", "[en]1", "[card]1", "[pub]1"][t - 8])}</div>`}</div>`;
    }).join("");
    const missions = (p.missions || []).map((m) => {
      const done = mine && has(g, `done:${m.card}`);
      const c = g.cards[m.card];
      const list = c.circles ? c.circles.map((x, i) => `<p class="se-mis ${(m.done || []).includes(i) ? "did" : ""}">${(m.done || []).includes(i) ? "◉" : "◯"} ${rich(x.on)} → ${rich(x.fx)}</p>`).join("") : "";
      const hit = mine ? allOpts(g).filter((o) => o.id.startsWith(`k:${m.card}:`)) : [];
      return `<div class="se-mission ${m.ready ? "ready" : ""}"><b>${esc(c.name)}</b>${list}${c.cond ? `<p class="se-mis">🎯 ${rich(c.cond)} → ${rich(c.reward)}</p>` : ""}${done ? button(g, done, "완료", "sm gold") : ""}${hit.map((o) => button(g, o, "", "sm gold")).join("")}</div>`;
    }).join("");
    const ag = p.agency >= 0 ? g.book.agencies[p.agency] : null;
    const rows = [
      ag && `<h4>🏢 우주 기관</h4><div class="se-agency">${agencyText(ag)}<small>${ag.once ? (p.onceUsed ? "이번 라운드 능력을 썼습니다" : "라운드 능력을 쓸 수 있습니다") : ""}${(p.marks || []).some(Boolean) ? ` · 채운 칸 ${p.marks.filter(Boolean).length}` : ""}${p.prepared >= 0 && g.cards[p.prepared] ? ` · 준비: ${esc(g.cards[p.prepared].name)} (${p.preparedAt}점)` : ""}</small></div>`,
      `<h4>💻 컴퓨터 <small>윗줄 6칸을 채우면 분석할 수 있습니다</small></h4><div class="se-comp">${slots}</div>`,
      `<h4>📥 라운드 수입</h4><p>${inc || "없음"}</p>`,
      `<h4>🔬 기술</h4><p class="se-chips">${p.techs.map((t) => `<span title="${esc(plain(g.book.techs[t].text))}">${esc(g.book.techs[t].name)}</span>`).join("") || "아직 없음"}${p.borrowed >= 0 ? `<span class="lent">${esc(g.book.techs[p.borrowed].name)} (이번 차례)</span>` : ""}</p>`,
      `<h4>🎯 임무 <small>완료 ${p.done}</small></h4>${missions || "<p>진행 중인 임무가 없습니다.</p>"}`,
      p.ends && `<h4>🏁 게임 종료 카드</h4>${p.ends.map((e) => `<p class="se-line"><b>${esc(g.cards[e.card].name)}</b> ${rich(g.cards[e.card].end)} <em>지금 ${e.at}점</em></p>`).join("")}`,
      p.messages && `<h4>📨 기다리는 메시지</h4>${p.messages.map((m) => `<p class="se-line"><b>${m.at}점</b> ${m.card >= 0 ? rich(g.cards[m.card].reward) : "센타우리안의 메시지"}</p>`).join("")}`,
      p.glyphs && `<h4>🔣 상형문자</h4><p>${p.glyphs.map((n, i) => (n ? `<span class="se-t">${icon(`gl-${GLYPH[i][0]}`)}<b>${n}</b></span>` : "")).join("") || "없음"}</p>`,
      p.security && `<h4>🔓 아르코스 보안</h4><p>${p.security.map((b, i) => `<span class="se-t">${icon(`trace-${TRACE[i]}`)}${b ? "돌파" : "잠김"}</span>`).join(" ")}</p>`,
      (p.exertCount > 0 || p.exertDown > 0) && `<h4>🎴 엑설티안 <small>위험도 ${p.danger}${mine || g.finished ? "" : " + 비밀"}</small></h4>${(p.exert || []).map((t) => `<p class="se-line">${rich(t)}</p>`).join("")}<p>내려놓은 카드 ${p.exertDown}장, 손에 ${p.exertCount}장</p>`,
      (p.caps || []).length && `<h4>🧫 캡슐</h4><p>${p.caps.map((c) => (c.item ? rich(c.item) : "비밀 표본")).join(", ")}</p>`,
    ];
    return rows.filter(Boolean).join("");
  }

  function planetTab(g) {
    const rows = g.book.planets.map((pl, i) => {
      if (i === 2 || (i === 8 && !g.aliens.some((a) => a.key === "oumu"))) return "";
      const orb = g.players.flatMap((p) => Array(p.orbits[i]).fill(p.seat));
      const lan = g.players.flatMap((p) => Array(p.lands[i]).fill(p.seat));
      const go = allOpts(g).filter((o) => {
        const m = /^(orbit|land):(\d+)(?::(.+))?$/.exec(o.id);
        if (m) {
          const c = g.players[g.mySeat].probes[Number(m[2])];
          return c && g.space[c.r][c.s].k === "MVERJSUNO"[i];
        }
        const r = /^(rm|rmm):(\d+)$/.exec(o.id);
        return r && (r[1] === "rm" ? Number(r[2]) === i : g.book.moons[Number(r[2])].planet === i);
      });
      const moons = g.book.moons.map((m, k) => (m.planet === i ? `<p class="se-moon">🌑 ${esc(m.name)} ${g.moons[k] >= 0 ? dot(g.moons[k], nameOf(g, g.moons[k])) : rich(m.text)}</p>` : "")).join("");
      const left = (pl.data || []).slice(g.firstLand[i]);
      return `<div class="se-planet"><div class="se-planet-head"><i style="--c:${PLANET["MVERJSUNO"[i]][1]}"></i><b>${esc(pl.name)}</b></div>
        <p>🛰️ ${rich(pl.orbit)}${g.firstOrbit[i] ? "" : ` <em>첫 궤도선 +${rich(pl.first)}</em>`} ${marks(g, orb)}</p>
        <p>🛬 ${rich(pl.land)}${left.length ? ` <em>먼저 착륙하면 ${left.map((n) => rich(`[data]${n}`)).join(", ")}</em>` : ""} ${marks(g, lan)}</p>${moons}
        ${go.length ? `<div class="se-opts">${go.map((o) => button(g, o, "", "sm gold")).join("")}</div>` : ""}</div>`;
    });
    return `<p class="se-lead">착륙은 [en]3, 궤도선이 있는 행성은 [en]2. 위성은 ‘위성 착륙’ 기술이 있어야 합니다.</p>`.replace(/\[en\](\d)/g, (_, n) => rich(`[en]${n}`)) + rows.join("");
  }

  function techTab(g) {
    return `<p class="se-lead">기술을 개발하면 먼저 태양계가 공전합니다. 처음 개발한 사람은 ${rich("[vp]2")}.</p><div class="se-techs">${[0, 1, 2]
      .map((k) => `<div class="se-tech-col"><h4>${KIND[k]}</h4>${[0, 1, 2, 3].map((i) => {
        const t = k * 4 + i;
        const st = g.tech[t];
        const own = g.players.filter((p) => p.techs.includes(t)).map((p) => p.seat);
        return `<div ${pickAttr(g, has(g, `tk:${t}`), `se-tech k${k}`)}><b>${esc(g.book.techs[t].name)}</b><p>${rich(g.book.techs[t].text)}</p>
          <small>${st.left ? `보너스 ${rich(st.bonus)}${st.first ? rich(" [vp]2") : ""}` : "모두 가져감"}</small><span>${marks(g, own)}</span></div>`;
      }).join("")}</div>`)
      .join("")}</div>`;
  }

  function alienTab(g) {
    return g.aliens.map((a, i) => alien(g, a, i)).join("");
  }
  function alien(g, a, i) {
    const spot = (c, slot, body, cls = "") => {
      const o = has(g, `tr:${i}:${TRACE[c]}:${slot}`) || (slot !== "d" && slot !== "o" ? has(g, `am:${c}:${slot}`) : null);
      return `<div ${pickAttr(g, o, `se-space ${TRACE[c]} ${cls}`)}>${body}</div>`;
    };
    const over = (c) => spot(c, "o", `<small>과잉 ${rich("[vp]3")}</small> ${marks(g, a.over[c])}`, "over") + (has(g, `tr:${i}:${TRACE[c]}:b`) ? button(g, has(g, `tr:${i}:${TRACE[c]}:b`), "🔓 보안 돌파", "sm gold") : "");
    const disc = (c) => spot(c, "d", a.disc[c] === -1 ? rich(a.reward) : dot(a.disc[c], nameOf(g, a.disc[c]), "lg"), "disc");
    if (!a.found)
      return `<div class="se-alien"><h4>❔ 외계종 ${i + 1} <small>세 색의 흔적을 모두 찾으면 정체가 드러납니다</small></h4><div class="se-cols">${[0, 1, 2].map((c) => `<div>${disc(c)}${over(c)}</div>`).join("")}</div></div>`;
    const cols = [0, 1, 2].map((c) => `<div>${a.spaces[c]
      .map((s, k) => {
        const pay = s.data ? rich(`[data]${s.data}→ `) : s.exo ? rich(`[exo]${s.exo}→ `) : "";
        const more = `${s.glyph ? icon(`gl-${GLYPH[s.glyph - 1][0]}`) : ""}${s.danger ? `<small title="위험도">☠️${s.danger}</small>` : ""}${s.level ? `<small title="보안을 뚫은 수">🔓${s.level}</small>` : ""}${s.repeat ? `<small title="몇 번이든">∞</small>` : ""}`;
        return spot(c, k, `${s.repeat || !s.marks.length ? `${pay}${rich(s.text)} ${more}` : ""}${marks(g, s.marks)}`);
      })
      .reverse()
      .join("")}${disc(c)}${over(c)}</div>`);
    const x = a.extra || {};
    const info = [
      x.anomalies && x.anomalies.map((n) => `<p class="se-line ${x.next === n.color ? "next" : ""}">${icon(`trace-${TRACE[n.color]}`)} ${esc(g.book.stars[g.sky[n.sector]].name)} 구역 — ${rich(n.text)} ${n.holder >= 0 ? `받을 사람 ${dot(n.holder, nameOf(g, n.holder))}` : "아직 받을 사람 없음"}${x.next === n.color ? " <em>다음 차례</em>" : ""}</p>`).join(""),
      x.pool && `<p>남은 표본: 목성 ${x.pool[0]}개, 토성 ${x.pool[1]}개</p>`,
      x.messages && `<p>남은 메시지: ${x.messages.map(rich).join(" / ") || "없음"}</p>`,
      x.exertAt && `<p>비밀 카드를 더 내려놓는 점수: ${x.exertAt.join("점, ")}점</p>`,
      x.slots && `<div class="se-decoder">${x.slots.map((c, k) => { const o = has(g, `dec:${k}`); return `<div ${pickAttr(g, o, "se-dec")}>${c >= 0 ? icon(`gl-${GLYPH[c][0]}`) : "빈칸"}<span>${rich(g.book.decoder[k])}</span></div>`; }).join("")}</div>`,
      x.organelles && `<div class="se-organ">${[0, 1, 2].map((c) => `<span class="${TRACE[c]}">${icon(`org-${TRACE[c]}`)} ${x.organelles.map((p, k) => (x.sections[p] === c ? rich(g.book.organ[k]) : "")).filter(Boolean).join(" ") || "비어 있음"}</span>`).join("")}</div>`,
      x.explore && `<p>🧭 다음 탐험: 작은 보상 ${rich(x.explore[0])} · 큰 보상 ${rich(x.explore[1])}</p>`,
      g.mySeat >= 0 && g.ask && allOpts(g).filter((o) => /^(sp|at):/.test(o.id)).length && `<div class="se-opts">${g.ask.opts.map((o) => button(g, o, "", "sm gold")).join("")}</div>`,
    ].filter(Boolean).join("");
    return `<div class="se-alien"><h4>👽 ${esc(a.name)}</h4><p class="se-lead">${esc(a.hint)}</p>${info}<div class="se-cols">${cols.join("")}</div>
      ${a.open >= 0 ? `<div class="se-cards">${card(g, a.open, has(g, `open:${i}`) ? button(g, has(g, `open:${i}`), "가져오기", "sm gold") : "")}<div class="se-card back">외계종 덱<br/>${a.deck}장</div></div>` : ""}</div>`;
  }

  function goalTab(g) {
    const p = g.players[shown(g)];
    const gold = g.gold.map((t, i) => {
      const cells = t.pts.map((v, k) => {
        const who = g.players.filter((q) => q.gold[i] === k).map((q) => q.seat);
        return `<span class="se-gold-cell ${k === Math.min(2, t.taken) ? "now" : ""}">${v}${marks(g, who)}</span>`;
      }).join("");
      return `<div ${pickAttr(g, has(g, `gold:${i}`), "se-gold")}><b>${esc(t.name)}</b><p>${rich(t.text)}</p><div>${cells}</div><small>${esc(p.name)}: 지금 ${p.goldNow[i]}세트${p.gold[i] >= 0 ? ` = ${p.goldNow[i] * t.pts[p.gold[i]]}점` : ""}</small></div>`;
    }).join("");
    return `<h4>🏅 금색 점수 타일 <small>25·50·70점을 넘을 때마다 하나를 고릅니다</small></h4><div class="se-golds">${gold}</div>
      ${g.neutral[0] || g.neutral[1] ? `<p>⚪ 중립 마커: 20점에 ${g.neutral[0]}개, 30점에 ${g.neutral[1]}개. 누군가 그 점수에 닿으면 외계종의 빈 발견 칸을 채웁니다.</p>` : ""}
      ${g.rival ? objectives(g) : ""}`;
  }
  const LEVEL = ["", "I", "II", "III", "장기"];
  const objectives = (g) => (g.rival.objectives ? `<h4>🎯 목표 <small>완료 ${g.rival.done}개 · 더미 ${g.rival.stack}개</small></h4>${g.rival.objectives.map((o) => `<div class="se-goal"><b>${LEVEL[o.level]}</b>${o.tasks.map((t) => `<span class="${t.done ? "did" : ""}">${t.done ? "☑" : "☐"} ${rich(t.text)}</span>`).join("")}</div>`).join("")}
    <p class="se-lead">라운드가 끝날 때 라운드 수만큼 완료한 목표를 냅니다. 모자라면 라이벌이 강해지고, 끝까지 남은 목표마다 라이벌이 5점을 얻습니다.</p>` : "");

  function rivalTab(g, p) {
    const r = g.rival;
    return `<h4>🛰️ 라이벌 연구소 <small>난이도 ${r.level}</small></h4>
      <div class="se-track">${Array.from({ length: 12 }, (_, i) => `<span class="${i + 1 === r.progress ? "on" : ""}" title="진보 ${i + 1}">${["💻", "🔭", "🚀"][Math.floor(i / 4)]}</span>`).join("")}</div>
      <p class="se-lead">진보 마커가 한 바퀴를 돌 때마다 상급 행동 카드를 얻습니다. 칸의 그림은 먼저 노리는 기술입니다.</p>
      <p>컴퓨터 데이터 ${r.data}개 (6개면 분석) · 쓸 수 있는 기술 탐사선 ${r.tech[0]}, 망원경 ${r.tech[1]}, 컴퓨터 ${r.tech[2]}</p>
      <p>행동 카드: 남은 ${r.deck}장, 쓴 ${r.used}장${p.exo ? ` · 외계 화석 ${p.exo}` : ""}</p>
      ${r.card ? `<h4>마지막 행동 카드</h4><ol class="se-rcard">${r.card.map((t) => `<li>${rich(t)}</li>`).join("")}</ol>` : ""}${objectives(g)}`;
  }

  // ==================== EVENTS ====================
  document.addEventListener("DOMContentLoaded", () => {
    const view = $("view-seti");
    const press = (e) => {
      const g = lastRoom && lastRoom.game;
      if (!g) return false;
      const ship = e.target.closest("[data-flyer]");
      if (ship) {
        const k = Number(ship.dataset.flyer);
        flyer = flyer === k ? null : k;
        $("se-map").innerHTML = map(g);
        return true;
      }
      const go = e.target.closest("[data-pick]");
      if (go) {
        choose(go.dataset.pick);
        return true;
      }
      const s = e.target.closest("[data-seat]");
      if (s) {
        seat = Number(s.dataset.seat);
        if (tab !== "goal") tab = "lab";
        $("se-seats").innerHTML = seats(g);
        renderSide(g);
        return true;
      }
      const t = e.target.closest("[data-tab-to]");
      if (t) {
        tab = t.dataset.tabTo;
        renderSide(g);
        return true;
      }
      return false;
    };
    view.addEventListener("click", press);
    view.addEventListener("keydown", (e) => {
      // Spots that are not buttons still work from the keyboard.
      if ((e.key === "Enter" || e.key === " ") && e.target.getAttribute("role") === "button" && press(e)) {
        e.preventDefault();
        e.stopPropagation();
      }
    });
    document.addEventListener("keydown", (e) => {
      const g = lastRoom && lastRoom.game;
      if (e.key !== "Enter" || !g || !g.isMyTurn || view.classList.contains("hidden") || W().isConfirmOpen()) return;
      if (e.target.closest("input, textarea, button, [role=button]") || document.querySelector(".modal:not(.hidden)")) return;
      if (has(g, "end")) choose("end");
    });
  });

  function reset() {
    lastRoom = null;
    sentSeq = -1;
    tab = "lab";
    seat = -1;
    flyer = null;
    asked = "";
  }

  // ==================== LOBBY ====================
  const OPTIONS = [
    { key: "cards", title: "확장 카드 42장", desc: "우주 기관 확장의 카드를 덱에 섞습니다" },
    { key: "species", title: "확장 외계종 3종", desc: "글리피즈, 아메바, 아르코스가 숨어 있을 수 있습니다" },
    { key: "agencies", title: "우주 기관", desc: "저마다 능력이 다른 기관과 빠른 시작 카드를 골라, 2라운드부터 네 라운드만 합니다" },
    { key: "neutral", title: "중립 빠른 시작", desc: "1~2명이 우주 기관으로 할 때, 중립 말이 몇 자리를 먼저 차지합니다" },
  ];
  const LEVELS = ["처음 해 보기: 목표 없음", "보통: 목표 10개", "어려움: 목표 12개", "아주 어려움: 목표 15개", "극한: 목표 17개"];

  function renderLobby(room) {
    const wrap = $("lobby-seti-options");
    if (!wrap) return;
    const show = room.gameId === "seti";
    wrap.classList.toggle("hidden", !show);
    if (!show) return;
    const isHost = room.hostId === room.myId;
    const opts = { cards: true, species: true, agencies: false, neutral: false, level: 2, ...(room.gameOptions || {}) };
    const dis = isHost ? "" : "disabled";
    const alone = room.players.length === 1;
    wrap.innerHTML = `
      <div class="tabula-lobby-head"><strong>🔭 세티 프로젝트 설정</strong>
        <span class="tabula-balance">${opts.agencies ? "네 라운드" : "다섯 라운드"}</span></div>
      <div class="rb-toggles">${OPTIONS.map((o) => {
        const off = o.key === "neutral" && (!opts.agencies || room.players.length > 2);
        return `<label class="${off ? "se-off" : ""}"><input type="checkbox" data-se-opt="${o.key}" ${opts[o.key] ? "checked" : ""} ${dis || (off ? "disabled" : "")} /><span><b>${o.title}</b> — ${o.desc}</span></label>`;
      }).join("")}</div>
      ${alone ? `<label class="se-level"><b>라이벌 난이도</b><select data-se-level ${dis}>${LEVELS.map((t, i) => `<option value="${i + 1}" ${opts.level === i + 1 ? "selected" : ""}>${i + 1} · ${t}</option>`).join("")}</select></label>
        <p class="se-lobby-note">혼자 시작하면 라이벌 연구소와 겨룹니다.</p>` : ""}`;
    if (!isHost) return;
    const send = () => W().send({ type: "update_settings", gameOptions: opts });
    wrap.querySelectorAll("[data-se-opt]").forEach((box) =>
      box.addEventListener("change", () => {
        opts[box.dataset.seOpt] = box.checked;
        send();
      })
    );
    const level = wrap.querySelector("[data-se-level]");
    if (level)
      level.addEventListener("change", () => {
        opts.level = Number(level.value);
        send();
      });
  }

  // ==================== TUTORIAL ====================
  function openTutorial() {
    const G = window.Guide;
    const { yes, no, say, btn } = G;
    const t = (s) => `<span class="se-gd">${rich(s)}</span>`;
    // A strip of space: every step is one space of the solar system.
    const strip = (cells, at, o = {}) =>
      `<div class="se-gd-strip">${cells
        .map((c, i) => {
          const body = `<span>${c}</span>${i === at ? `<i style="--c:${SEATS[1]}">▲</i>` : ""}`;
          return o.go && !o.off && i !== at ? `<button type="button" data-gd="go" data-arg="${i}">${body}</button>` : `<div class="${i === at ? "on" : ""}">${body}</div>`;
        })
        .join("")}</div>`;
    const track = (list) => `<div class="se-gd-track">${list.map((s) => `<i style="--c:${s === null ? "transparent" : color(s)}"></i>`).join("")}</div>`;
    G.open({
      title: "🎓 세티 프로젝트 튜토리얼",
      sub: "‘세티: 외계의 지성체를 찾아서’에서 영감을 받은 팬메이드 게임 (공식 아님)",
      steps: [
        {
          h: "외계 생명체를 찾는 연구소",
          d: "탐사선을 보내고, 별을 스캔하고, 데이터를 분석해 **생명체의 흔적**을 찾습니다. 다섯 라운드가 끝났을 때 **점수가 가장 높은 연구소**가 이겨요.",
          v: () => G.row(t("[launch] 탐사선"), G.arrow(), t("[trace-yellow] 노랑 흔적")) + G.row(t("[scan] 망원경"), G.arrow(), t("[trace-red] 분홍 흔적")) + G.row(t("[data] 데이터"), G.arrow(), t("[trace-blue] 파랑 흔적")),
        },
        {
          h: "차례에는 주요 행동 하나",
          d: "내 차례에는 **주요 행동을 하나** 하고, **보조 행동은 몇 번이든** 할 수 있습니다. 다음 중 보조 행동은 무엇일까요?",
          play: {
            init: () => ({}),
            view: (s, done) => G.row(btn("who", "launch", t("[launch] 탐사선 발사"), "", done), btn("who", "move", t("[en]1로 탐사선 이동"), done ? "on" : "", done), btn("who", "scan", t("[scan] 별 스캔"), "", done)),
            act(s, what, k) {
              if (k !== "move") return no("그건 **주요 행동**이에요. 차례마다 하나만 할 수 있습니다.");
              return yes("에너지 1개로 한 칸 이동하기는 보조 행동입니다. 데이터 놓기, 카드 귀퉁이 쓰기, 자원 교환도 보조 행동이라 주요 행동 앞뒤 어디서나 할 수 있어요.");
            },
            solve: [["who", "move"]],
          },
        },
        {
          h: "탐사선으로 금성까지",
          d: "탐사선은 지구에서 출발해 한 칸씩 움직입니다. **행성(지구 제외)이나 혜성에 닿으면 명성**을 얻어요. 옆 칸을 눌러 금성까지 가 보세요.",
          play: {
            init: () => ({ at: 0 }),
            view: (s, done) => strip(["🌍 지구", "☄️ 혜성", "빈 우주", "🟡 금성"], s.at, { go: true, off: done }) + G.row(t(`[en]${3 - s.at}`), t(`[pub]${(s.at >= 1 ? 1 : 0) + (s.at >= 3 ? 1 : 0)}`)),
            act(s, what, i) {
              if (Number(i) !== s.at + 1) return no("한 번에 **옆 칸**으로만 갈 수 있어요. 금성 쪽으로 한 칸씩 가 봅시다.");
              s.at++;
              if (s.at === 1) return say("혜성을 지나며 명성 1을 얻었어요. 계속 가 보세요.");
              if (s.at === 2) return say("빈 우주에서는 얻는 것이 없습니다. 한 칸 더!");
              return yes("금성 도착! 명성을 또 얻었어요. 소행성 칸은 **떠날 때 이동력이 하나 더** 듭니다.");
            },
            solve: [["go", 1], ["go", 2], ["go", 3]],
          },
        },
        {
          h: "궤도선일까, 착륙일까?",
          d: "행성에 닿은 탐사선은 궤도선이나 착륙선이 됩니다. **생명체의 흔적**을 얻으려면 어느 쪽일까요?",
          play: {
            init: () => ({}),
            view: (s, done) => G.row(btn("do", "orbit", t("[orbit] 궤도 탐사 [cr]1 [en]1 → [vp]6 [income]"), "", done), btn("do", "land", t("[land] 착륙 [en]3 → [vp]5 [trace-yellow]"), done ? "on" : "", done)),
            act(s, what, k) {
              if (k === "orbit") return no("궤도선은 점수와 **수입 증가**를 줍니다. 좋은 행동이지만 흔적은 주지 않아요.");
              return yes("착륙하면 노랑 흔적을 얻습니다. 누군가의 **궤도선이 이미 있으면** 착륙 비용이 에너지 1만큼 싸져요.");
            },
            solve: [["do", "land"]],
          },
        },
        {
          h: "별의 신호를 모으기",
          d: "스캔하면 지구가 있는 구역과, 공개된 카드 한 장의 색 구역에 신호를 놓습니다. 칸이 다 차면 **신호가 가장 많은 사람**이 이겨요. 이 별은 누가 이길까요?",
          play: {
            init: () => ({}),
            view: (s, done) => track([0, 1, 1, 0, 1]) + G.row(btn("who", 0, "빨강 2개", "", done), btn("who", 1, "파랑 3개", done ? "on" : "", done)),
            act(s, what, i) {
              if (i !== "1") return no("빨강은 2개, 파랑은 3개예요.");
              return yes("파랑이 이겨 분홍 흔적을 얻습니다. **개수가 같으면 마지막에 놓은 사람**이 이겨요. 신호를 놓을 때마다 데이터도 1개씩 얻습니다.");
            },
            solve: [["who", 1]],
          },
        },
        {
          h: "데이터를 채워 분석하기",
          d: "모은 데이터는 컴퓨터 윗줄에 왼쪽부터 놓습니다. **여섯 칸을 다 채우면** 분석해서 파랑 흔적을 얻어요. 데이터를 놓아 보세요.",
          play: {
            init: () => ({ n: 4 }),
            view: (s, done) => `<div class="se-comp">${[0, 1, 2, 3, 4, 5].map((i) => `<div class="se-col"><div class="se-bit ${i < s.n ? "full" : ""}">${i < s.n ? "🔷" : "·"}</div></div>`).join("")}</div>` + G.row(s.n < 6 ? btn("put", "", "🔷 데이터 놓기", "gold", done) : btn("run", "", t("[en]1로 분석하기"), "gold", done)),
            act(s, what) {
              if (what === "put") {
                s.n++;
                return say(s.n < 6 ? "한 칸 남았어요." : "다 찼습니다! 이제 분석할 수 있어요.");
              }
              s.n = 0;
              return yes("파랑 흔적을 얻고 컴퓨터가 비었습니다. 컴퓨터 기술을 달면 아랫칸에도 데이터를 놓아 자원을 더 받아요.");
            },
            solve: [["put"], ["put"], ["run"]],
          },
        },
        {
          h: "외계종 발견!",
          d: "한 외계종에서 **세 색의 흔적이 모두** 나오면 정체가 드러나고 새 규칙과 카드가 열립니다. 찾아낸 사람들은 외계종 카드를 받아요. 게임마다 두 종이 숨어 있습니다.",
          v: () => G.row(t("[trace-red]"), t("[trace-yellow]"), t("[trace-blue]"), G.arrow(), G.chip("👽 외계종 공개", "gold")) + G.cap("규칙은 ‘외계종’ 탭과 게임 설명에서 볼 수 있어요."),
        },
        {
          h: "이제 준비 끝!",
          d: "할 수 있는 일은 화면에서 **빛나거나 버튼으로** 나옵니다. 처음이라면 우주 기관을 끄고, 혼자서는 라이벌 난이도 1로 시작해 보세요.",
          v: () => G.row(G.chip("탐사선을 눌러 고르고, 빛나는 칸으로 이동")) + G.row(G.chip("별 위에 마우스를 올리면 승리 보상")) + G.row(G.chip("Enter 차례 끝내기")),
        },
      ],
    });
  }

  window.GameRegistry.register({
    id: "seti",
    // Lobby badge: a dish listening to a star (original art).
    icon: `<rect width="40" height="40" rx="10" fill="#101a3a"/>
      <circle cx="29" cy="10" r="2.6" fill="#ffd84d"/><path d="M24 15a7 7 0 0 1 3-9M34 5a7 7 0 0 1-1 11" fill="none" stroke="#7fd0ff" stroke-width="1.6" stroke-linecap="round"/>
      <path d="M8 13a13 13 0 0 0 18 18z" fill="#e8eef8"/><path d="M8 13 26 31" stroke="#9fb0cc" stroke-width="2" stroke-linecap="round"/>
      <path d="M17 22 24 15" stroke="#e8eef8" stroke-width="2" stroke-linecap="round"/><circle cx="24" cy="15" r="1.8" fill="#ff7d6b"/>
      <path d="M14 28 11 35h11l-4-5" fill="#7d8fb0"/>`,
    view: "seti",
    prefix: "se",
    render,
    renderLobby,
    reset,
    rulesModal: "modal-rules-seti",
    openTutorial,
    seatColors: SEATS,
    brief: {
      lines: [
        "내 차례마다 **주요 행동을 하나** 하고, 보조 행동은 몇 번이든 합니다.",
        "착륙, 별 구역 승리, 데이터 분석으로 **세 가지 색의 흔적**을 찾으면 숨은 외계종이 드러납니다.",
        "마지막 라운드 뒤 금색 타일과 종료 카드까지 더해 **점수가 가장 높은 연구소**가 이깁니다.",
      ],
      pic: () => {
        const G = window.Guide;
        const t = (s) => `<span class="se-gd">${rich(s)}</span>`;
        return G.row(t("[launch]"), G.arrow(), t("[land]"), G.arrow(), t("[trace-yellow]"), G.chip("착륙하면 노랑 흔적", "good")) + G.row(t("[trace-red] [trace-yellow] [trace-blue]"), G.arrow(), G.chip("👽 외계종 발견", "gold"));
      },
    },
    options: { defaultMaxPlayers: 4 },
  });
})();
