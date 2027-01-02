// 아수라장 of Yacht Dice: the cards, how they are chosen and pressed.
// yacht.js draws the table and asks here for what the cards add to it.
(function () {
  const { $, W, still } = window.WBGUtil;
  const esc = (s) => W().escapeHTML(s);
  const act = (type, payload) => W().send({ type: "game_action", action: { type, payload } });
  const TIER = { 1: ["실버", "silver"], 2: ["골드", "gold"], 3: ["프리즘", "prism"] };
  const SLOTS = 4;
  const DEAL_MS = 1000; // until the last card lies open
  const AFTER_TURN_MS = 1100; // first one sees what was just written

  // ==================== ICONS ====================
  const die = (x, y, s, dots = "") => `<rect x="${x}" y="${y}" width="${s}" height="${s}" rx="${s / 4.5}"/>${dots}`;
  const dot = (...xy) => xy.map(([x, y, r = 1.4]) => `<circle class="f" cx="${x}" cy="${y}" r="${r}"/>`).join("");
  const say = (t, y = 17, size = 13, x = 12) => `<text x="${x}" y="${y}" style="font-size:${size}px">${t}</text>`;
  const swap = (inner) => `<path d="M4 9a8.5 8.5 0 0 1 15-2M20 15a8.5 8.5 0 0 1-15 2M19 3v4h-4M5 21v-4h4"/>${inner}`;
  const ICONS = {
    to_gold: swap(`<circle class="f" cx="12" cy="12" r="3"/>`),
    finger: die(3, 9, 12, dot([9, 15])) + `<path d="M20 3v18M17.5 5.5L20 3l2.5 2.5M17.5 18.5L20 21l2.5-2.5"/>`,
    wrist: `<path d="M3.2 12a8.8 8.8 0 1 0 2.6-6.2L3 8.5M3 3v5.5h5.5"/>` + say("+1", 15.2, 8.5, 12),
    relief: `<path d="M12 3l7 3v5c0 5-3 8-7 10-4-2-7-5-7-10V6z"/>` + say("0", 16, 10),
    student: `<path d="M2 9l10-5 10 5-10 5zM6 11v5c3 3 9 3 12 0v-5M22 9v6"/>`,
    junior: say("1", 12, 10, 5) + say("2", 17, 10, 12) + say("3", 12, 10, 19) + `<path d="M3 21h18"/>`,
    shortcut: `<path d="M4 20L20 4M13 4h7v7"/><path d="M4 15V8a4 4 0 0 1 5-4M9 20h7a4 4 0 0 0 4-5" stroke-dasharray="0.1 3.6"/>`,
    cushion: `<g transform="rotate(-45 12 12)"><rect x="1.5" y="7" width="21" height="10" rx="5"/><path d="M8 7v10M16 7v10"/></g>` + dot([12, 10.2, 1], [12, 13.8, 1], [10.2, 12, 1], [13.8, 12, 1]),
    almost: die(2, 2, 8) + die(14, 2, 8) + die(2, 14, 8) + `<rect x="14" y="14" width="8" height="8" rx="1.8" stroke-dasharray="2 2"/>`,
    choice: `<path d="M12 3l2.6 5.6 6 .7-4.5 4.1 1.2 6L12 16.4 6.7 19.4l1.2-6L3.4 9.3l6-.7z"/>`,
    cheat: `<path d="M3 9c3-2 6-1 9 1 3-2 6-3 9-1 0 5-3 8-6 7-2 0-2-2-3-2s-1 2-3 2c-3 1-6-2-6-7z"/>` + dot([8, 11.5], [16, 11.5]),
    duplex: `<path d="M2 12l5-5 5 5 5-5 5 5M4 11v9h16v-9M12 12v8"/>`,
    picky: `<path d="M3 3v5a3.5 3.5 0 0 0 7 0V3M6.5 3v18M18 14V3c-4 2-4.5 7-4 11zM18 14v7"/>`,
    keep: `<path d="M6 3h12v18l-6-5-6 5z"/>` + dot([12, 9, 2]),
    allowance: `<rect x="2" y="6" width="20" height="12" rx="2"/><circle cx="12" cy="12" r="3"/>` + dot([5.5, 12, 1], [18.5, 12, 1]),
    homework: `<path d="M5 3h14v18H5zM8 8h8M8 12h5"/><path d="M12 17l2 2 5-6"/>`,
    macho: `<path d="M8 12h8M5 6.5v11M8 5v14M16 5v14M19 6.5v11M2 10v4M22 10v4"/>`,

    to_prism: swap(`<path class="f" d="M12 8l4 6H8z"/>`),
    double: say("×2", 19, 20),
    heavy: `<path d="M5 9h14l3 12H2z"/><circle cx="12" cy="6" r="3"/>` + say("456", 18.5, 7),
    private: `<path d="M5 13l7-6 7 6M5 19l7-6 7 6"/><circle class="f" cx="12" cy="4" r="1.8"/>`,
    spender: `<path d="M8 21c-3-3-5-6-5-8 1-1 3 0 4 2V6c0-2 3-2 3 0V4c0-2 3-2 3 0v2c0-2 3-2 3 0v3c0-2 3-2 3 0v6c0 3-1 5-3 6z"/>`,
    honor: `<circle cx="12" cy="9" r="6"/><path d="M8 14l-2 8 6-3 6 3-2-8"/>` + say("1", 12.5, 9),
    loan: `<path d="M9 3h6l-2 4c5 2 7 6 7 9 0 4-3 5-8 5s-8-1-8-5c0-3 2-7 7-9z"/>` + say("₩", 17.5, 9),
    momentum: `<path d="M12 2c1 4 6 6 6 12a6 6 0 0 1-12 0c0-3 2-4 2-7 2 1 3 2 3 4 1-2 2-5 1-9z"/>`,
    carry: `<path d="M3 5v14M7 12h13M15 7l5 5-5 5"/>`,
    one_way: `<path d="M12 22V3M6 9l6-6 6 6"/><path d="M4 22h16"/>`,
    quads: die(2, 2, 8, dot([6, 6])) + die(14, 2, 8, dot([18, 6])) + die(2, 14, 8, dot([6, 18])) + die(14, 14, 8, dot([18, 18])),
    house: `<path d="M3 12l9-9 9 9M6 10v11h12V10M10 21v-6h4v6"/>`,
    ones: die(4, 4, 16, dot([12, 12, 3])),
    all_in: `<ellipse cx="12" cy="6" rx="8" ry="3"/><path d="M4 6v4c0 1.7 3.6 3 8 3s8-1.3 8-3V6M4 11v4c0 1.7 3.6 3 8 3s8-1.3 8-3v-4M4 16v2c0 1.7 3.6 3 8 3s8-1.3 8-3v-2"/>`,
    leave: `<path d="M13 3H4v18h9M9 12h12M17 8l4 4-4 4"/>`,
    combo: `<path d="M3 20h4v-5h5v-5h5V4h4"/><path class="f" d="M3 21v-1h18V4"  style="opacity:.3"/>`,

    pull_up: `<path d="M2 4h20M8 4v5M16 4v5M8 9l4 2 4-2M12 11v5M12 16l-3 5M12 16l3 5"/>` + dot([12, 7, 2]),
    dust: `<path d="M2.5 20.5h19M5 20.5c2-5 5-8 7-8s5 3 7 8"/>` + dot([8, 7], [12.5, 3.5], [16, 8]),

    attend: `<rect x="3" y="4.5" width="18" height="16.5" rx="2.5"/><path d="M3 9.5h18M8 2v4M16 2v4M8.5 15l2.5 2.5 4.5-5"/>`,
    to_chaos: swap(say("?", 15.5, 10)),
    golden: `<rect x="4" y="4" width="16" height="16" rx="3"/>` + say("×3", 16, 10),
    joker: `<path d="M4 17L2 7l6 4 4-8 4 8 6-4-2 10zM5 21h14"/>`,
    coin: `<circle cx="12" cy="13" r="8"/><path d="M6 7L4 2l5 3M18 7l2-5-5 3"/><path d="M12 8v10"/>`,
    rampage: `<path d="M3 5l8 7-8 7zM12 5l8 7-8 7z"/>`,
    jackpot: `<rect x="2" y="5" width="20" height="14" rx="2"/><path d="M8.7 5v14M15.3 5v14"/>` + say("7", 15, 8, 5.4) + say("7", 15, 8, 12) + say("7", 15, 8, 18.6),
    encore: `<path d="M9 3h6v8a3 3 0 0 1-6 0zM5 10c0 9 14 9 14 0M12 17v4M8 21h8"/>`,
    clean: `<path d="M12 2l8 6-8 14L4 8zM4 8h16M9 8l3 13 3-13"/>`,
    rewind: `<path d="M11 5l-8 7 8 7zM21 5l-8 7 8 7z"/>`,
    sixes: die(3, 3, 18, dot([8.5, 7.5, 1.7], [8.5, 12, 1.7], [8.5, 16.5, 1.7], [15.5, 7.5, 1.7], [15.5, 12, 1.7], [15.5, 16.5, 1.7])),
    finale: `<path d="M5 22V3h14l-4 5 4 5H5"/>` + say("×3", 10.6, 6.5, 9.8),
    extra: `<circle cx="12" cy="13" r="8"/><path d="M12 8v5h4M9 2h6"/>`,
    sixth: die(1, 8, 14) + `<path d="M19.5 1.5v7M16 5h7"/>` + say("6", 18.7, 10, 8),
    burst: `<path d="M12 1l2.5 6L20 4l-2 6 5 2-5 2 2 6-5.5-3L12 23l-2.5-6L4 20l2-6-5-2 5-2-2-6 5.5 3z"/>`,
    half: `<path d="M5 19L19 5"/>` + say("1", 11, 10, 7) + say("2", 21, 10, 17),
  };
  const icon = (id) => `<svg class="mh-icon" viewBox="0 0 24 24" aria-hidden="true">${ICONS[id] || die(4, 4, 16)}</svg>`;
  const boxName = (g, id) => (g.categories.find((c) => c.id === id) || { label: "" }).label;

  let g = null;
  let room = null;
  let tool = null; // a card that is being used on a die: { id, die }
  let shown = null; // the offer on the screen: { tier, cards: [ids], at }
  let folded = false;
  let dealTimer = null;
  let clock = null;
  let newsSeq = -1;
  let scored = ""; // the last score whose cards were shown
  let wasMine = false;

  const mySeat = () => g.players.findIndex((p) => p.id === room.myId);
  const mine = () => g.mayhem.seats[mySeat()];

  // ==================== ON THE SCORE SHEET ====================
  // Four small places under each name, from the start: nothing moves later.
  function slots(i) {
    const s = g.mayhem.seats[i];
    let out = "";
    for (let k = 0; k < SLOTS; k++) {
      const a = s.augments[k];
      out += a
        ? `<span class="mh-slot ${TIER[a.tier][1]} ${a.spent ? "spent" : ""}" data-aug="${a.id}" data-aug-seat="${i}">${icon(a.id)}</span>`
        : `<span class="mh-slot ${k === s.augments.length && s.choosing ? "choosing" : ""}"></span>`;
    }
    return `<span class="mh-slots">${out}</span>`;
  }

  // A card out of a 전환 card says so.
  const fullName = (a) => (a.swapped ? `전환: ${a.name}` : a.name);
  const nameOf = (id) => {
    for (const s of g.mayhem.seats) for (const a of s.augments) if (a.id === id) return a.name;
    return "";
  };
  const reasons = (parts) => (parts || []).map((p) => `${nameOf(p.id)} +${p.points}`).join(", ");

  function floaters(at, list) {
    const r = at.getBoundingClientRect();
    if (!r.width || still()) return;
    const el = document.createElement("div");
    el.className = "mh-float";
    el.innerHTML = list.map((t, i) => `<b style="--i:${i}">${esc(t)}</b>`).join("");
    el.style.left = `${Math.min(innerWidth - 90, Math.max(90, r.left + r.width / 2))}px`;
    el.style.top = `${r.top}px`;
    document.body.appendChild(el);
    setTimeout(() => el.remove(), 1700 + list.length * 120);
  }

  // Tells what the cards added to the score just written.
  function showParts() {
    const last = g.lastScore;
    const key = last ? `${last.playerId}|${last.category}|${g.players.map((p) => p.filledCount).join()}|${last.points}` : "";
    const fresh = key !== scored && scored !== null;
    scored = key;
    if (!fresh || !last || !last.parts || !last.parts.length) return;
    const i = g.players.findIndex((p) => p.id === last.playerId);
    const cell = $("scoreboard-wrap").querySelector(".last-scored") || $("scoreboard-wrap").querySelectorAll("thead th")[i + 1];
    if (cell) floaters(cell, last.parts.map((p) => `${nameOf(p.id)} +${p.points}`));
    last.parts.forEach((p) => flash(i, p.id));
  }

  function flash(seat, id) {
    const el = $("scoreboard-wrap").querySelector(`[data-aug="${id}"][data-aug-seat="${seat}"]`);
    if (el && !still()) el.animate([{ transform: "none" }, { transform: "scale(1.7)", filter: "brightness(1.4)" }, { transform: "none" }], { duration: 700, easing: "ease-out" });
  }

  // ==================== MY CARDS ====================
  function renderPanel() {
    const me = mine();
    const panel = $("mayhem-panel");
    const s = me || g.mayhem.seats[g.currentTurnIdx] || g.mayhem.seats[0];
    const line = `<b>${me ? "내 증강" : `${esc((g.players[g.currentTurnIdx] || g.players[0]).name)}님의 증강`}</b>${g.isMyTurn && g.mayhem.kept ? `<span class="mh-note">킵한 주사위: ${g.mayhem.kept}</span>` : ""}`;

    let cards = "";
    for (let k = 0; k < SLOTS; k++) {
      const a = s.augments[k];
      if (!a) {
        cards += `<div class="mh-card empty"></div>`;
        continue;
      }
      const left = a.spent ? "끝" : a.uses ? `${a.uses}번` : "";
      const on = a.on || (tool && tool.id === a.id);
      const desc = a.box ? `${boxName(g, a.box)} 점수 3배` : a.desc;
      const cls = `mh-card ${TIER[a.tier][1]} ${a.spent ? "spent" : ""} ${on ? "on" : ""}`;
      const state = a.id === "heavy" ? (a.on ? "켜짐" : "꺼짐") : a.on && a.id === "all_in" ? "선언!" : a.on && a.id === "double" ? "2배!" : left;
      const inner = `${icon(a.id)}<span class="mh-text"><b>${esc(fullName(a))}</b><small>${esc(desc)}</small></span>${state ? `<i>${state}</i>` : ""}`;
      cards += a.ready && !busy ? `<button type="button" class="${cls} ready" data-mh-use="${a.id}">${inner}</button>` : `<div class="${cls}">${inner}</div>`;
    }
    panel.innerHTML = `<div class="mh-line">${line}</div><div class="mh-cards">${cards}</div>`;
    renderUse(me);
  }

  // What can be done with my cards right now, right under the dice in the place
  // of the hint.
  const useName = (a) => ({
    finger: "손끝 기술 사용",
    wrist: "여분의 손목: 한 번 더 굴리기",
    keep: "킵할 주사위 고르기",
    joker: "조커 사용",
    rewind: "되감기: 이번 턴 다시",
    heavy: `묵직한 주사위 ${a.on ? "끄기" : "켜기"}`,
    all_in: a.on ? "올인 취소" : "올인 선언",
    double: a.on ? "곱빼기 취소" : "곱빼기: 2배로 적기",
  })[a.id] || `${a.name} 사용`;

  function renderUse(me) {
    const bar = $("mayhem-use");
    let out = "";
    if (me && !room.isSpectator && g.phase !== "finished") {
      if (g.mayhem.offer || g.mayhem.chooseBox) {
        out = `<button class="btn btn-gold" data-mh="open" type="button">🃏 증강 고르기</button>`;
      } else if (tool) {
        const v = tool.die >= 0 ? g.dice[tool.die] : 0;
        const faces = tool.id === "joker" ? [1, 2, 3, 4, 5, 6] : [v - 1, v + 1];
        out = tool.die < 0
          ? `<b>${tool.id === "keep" ? "다음 턴으로 가져갈" : "눈을 바꿀"} 주사위를 누르세요</b>`
          : `<b>${v} →</b>${faces.filter((f) => f !== v && f >= 1 && f <= 6).map((f) => `<button class="btn btn-gold mh-face" data-mh-face="${f}" type="button">${f}</button>`).join("")}`;
        out += `<button class="btn btn-ghost" data-mh="cancel" type="button">취소</button>`;
      } else if (g.isMyTurn && !busy) {
        const b = g.mayhem.extra && g.mayhem.boxes && g.mayhem.boxes[g.mayhem.extraBest];
        if (b) out = `<button class="btn btn-gold" data-mh="extra" type="button">${esc(boxName(g, g.mayhem.extraBest))} +${b.points} 더하기</button>`;
        out += me.augments
          .filter((a) => a.ready)
          .map((a) => `<button class="btn mh-go ${TIER[a.tier][1]} ${a.on ? "on" : ""}" data-mh-use="${a.id}" title="${esc(a.desc)}" type="button">${icon(a.id)}<span>${esc(useName(a))}</span></button>`)
          .join("");
      }
    }
    if (bar.dataset.html !== out) bar.innerHTML = bar.dataset.html = out;
    bar.classList.toggle("hidden", !out);
    $("dice-hint").classList.toggle("mh-under", !!out);
  }

  let busy = false; // the dice are still rolling

  function press(id) {
    if (id === "finger" || id === "joker" || id === "keep") {
      tool = tool && tool.id === id ? null : { id, die: -1 };
      redraw();
      return;
    }
    window.SoundFX.hold(true);
    act("augment_use", { id });
  }

  // A die was clicked. Returns true if a card took it.
  function clickDie(i) {
    if (!tool) return false;
    if (tool.id === "keep") {
      act("augment_use", { id: "keep", index: i });
      window.SoundFX.hold(true);
      tool = null;
    } else tool.die = i;
    redraw();
    return true;
  }

  const redraw = () => window.YachtTable.redraw();

  // ==================== CHOOSING ====================
  function cardHTML(a) {
    return `${icon(a.id)}<b>${esc(a.name)}</b><span>${esc(a.desc)}</span>`;
  }

  function renderPick() {
    const box = $("mayhem-pick");
    const { offer, chooseBox } = g.mayhem;
    if (!offer && !chooseBox) {
      clearTimeout(dealTimer);
      dealTimer = null;
      if (shown) box.classList.add("hidden");
      shown = null;
      folded = false;
      return;
    }
    const key = offer ? `t${offer.tier}` : "box";
    if (!shown || shown.key !== key) {
      const late = !shown && g.players[mySeat()].filledCount > 0 && offer && !still();
      shown = { key, cards: offer ? offer.cards.map((c) => c.id) : [] };
      clearTimeout(dealTimer);
      dealTimer = setTimeout(() => {
        dealTimer = null;
        if (shown && g) deal();
      }, late ? AFTER_TURN_MS : 0);
      return;
    }
    if (offer) {
      offer.cards.forEach((a, i) => {
        if (shown.cards[i] === a.id) return;
        shown.cards[i] = a.id;
        const el = box.querySelector(`[data-pick="${i}"]`);
        if (!el) return;
        const turn = () => {
          el.innerHTML = cardHTML(a);
          el.disabled = false;
        };
        window.SoundFX.card();
        if (still()) return turn();
        el.disabled = true;
        el.animate([{ transform: "perspective(700px) rotateY(0)" }, { transform: "perspective(700px) rotateY(90deg)" }], { duration: 170, easing: "ease-in" }).onfinish = () => {
          turn();
          el.animate([{ transform: "perspective(700px) rotateY(-90deg)" }, { transform: "perspective(700px) rotateY(0)" }], { duration: 230, easing: "ease-out" });
        };
      });
      offer.rerolled.forEach((done, i) => {
        const b = box.querySelector(`[data-reroll="${i}"]`);
        if (b && done) Object.assign(b, { disabled: true, textContent: "다 씀" });
      });
    }
  }

  function deal() {
    const box = $("mayhem-pick");
    const { offer, chooseBox } = g.mayhem;
    if (offer) {
      const [name, cls] = TIER[offer.tier];
      box.className = `mh-pick ${cls} ${still() ? "" : "dealing"}`;
      box.innerHTML = `
        <div class="mh-pick-in" role="dialog" aria-label="${name} 증강 고르기">
          <div class="mh-pick-head"><h3>${name} 증강</h3><span class="mh-clock"></span><button class="btn btn-xs btn-ghost" data-mh="fold" type="button">접기</button></div>
          <div class="mh-offer">${offer.cards
            .map(
              (a, i) => `<div class="mh-choice" style="--i:${i}">
                <button type="button" class="mh-big ${cls}" data-pick="${i}">${cardHTML(a)}</button>
                <button type="button" class="btn btn-sm btn-ghost" data-reroll="${i}" ${offer.rerolled[i] ? "disabled" : ""}>${offer.rerolled[i] ? "다 씀" : "🔄 바꾸기"}</button>
              </div>`
            )
            .join("")}</div>
        </div>`;
      window.SoundFX.augment(offer.tier);
      if (!still()) {
        setTimeout(() => box.classList.remove("dealing"), DEAL_MS + (offer.tier === 3 ? 500 : 0));
      }
    } else {
      box.className = "mh-pick prism";
      box.innerHTML = `
        <div class="mh-pick-in" role="dialog" aria-label="황금 칸 고르기">
          <div class="mh-pick-head"><h3>황금 칸: 점수 3배로 만들 칸</h3><span class="mh-clock"></span><button class="btn btn-xs btn-ghost" data-mh="fold" type="button">접기</button></div>
          <div class="mh-boxes">${chooseBox.map((c) => `<button type="button" class="btn btn-gold" data-golden="${c}">${esc(boxName(g, c))}</button>`).join("")}</div>
        </div>`;
    }
    folded = false;
    tick();
  }

  function tick() {
    const el = $("mayhem-pick").querySelector(".mh-clock");
    if (!el || !g || !g.mayhem) return;
    if (!g.isMyTurn || !g.mayhem.pickBy) {
      el.textContent = g.isMyTurn ? "" : "내 차례가 되고 15초까지 고르면 돼요";
      el.classList.remove("urgent");
      return;
    }
    const left = Math.max(0, Math.min(30, Math.ceil((g.mayhem.pickBy - Date.now()) / 1000)));
    el.textContent = `⏱ ${left}초`;
    el.classList.toggle("urgent", left <= 5);
  }

  function fold(on) {
    folded = on;
    $("mayhem-pick").classList.toggle("hidden", on);
  }

  // The chosen card flies to its place under my name.
  function fly(el) {
    const to = $("scoreboard-wrap").querySelectorAll("thead th")[mySeat() + 1]?.querySelectorAll(".mh-slot")[mine().augments.length];
    const a = el.getBoundingClientRect();
    const b = to && to.getBoundingClientRect();
    if (still() || !b || !b.width) return;
    const c = el.cloneNode(true);
    c.className += " mh-flying";
    Object.assign(c.style, { left: `${a.left}px`, top: `${a.top}px`, width: `${a.width}px`, height: `${a.height}px` });
    document.body.appendChild(c);
    const [dx, dy] = [b.left + b.width / 2 - a.left - a.width / 2, b.top + b.height / 2 - a.top - a.height / 2];
    c.animate([{ transform: "scale(1.06)" }, { transform: `translate(${dx}px, ${dy}px) scale(0.1)`, opacity: 0.6 }], { duration: 480, easing: "cubic-bezier(.5,0,.7,.4)" }).onfinish = () => c.remove();
  }

  // Someone took a card: a swap of mine turns over in the middle of the screen,
  // the others' cards pop up under their names.
  function showNews() {
    const n = g.mayhem.news;
    const seq = n ? n.seq : 0;
    const fresh = newsSeq >= 0 && seq > newsSeq;
    newsSeq = seq;
    if (!fresh) return;
    const i = g.players.findIndex((p) => p.id === n.playerId);
    const got = (n.got || []).map((id) => g.mayhem.seats[i].augments.find((a) => a.id === id)).filter(Boolean);
    got.forEach((a) => flash(i, a.id));
    if (n.playerId !== room.myId || !n.picked.startsWith("to_") || still()) return;
    const el = document.createElement("div");
    el.className = "mh-swap";
    el.innerHTML = got.map((a, k) => `<div class="mh-big ${TIER[a.tier][1]}" style="--i:${k}">${cardHTML(a)}</div>`).join("");
    el.addEventListener("click", () => el.remove());
    document.body.appendChild(el);
    window.SoundFX.augment(Math.max(1, ...got.map((a) => a.tier)));
    setTimeout(() => el.remove(), 2600);
  }

  // 되감기: a clock over the dice runs backwards, for everyone at the table.
  function rewind() {
    window.SoundFX.rewind();
    const tray = $("dice-tray");
    const felt = tray.closest(".table-felt");
    const [a, b] = [felt.getBoundingClientRect(), tray.getBoundingClientRect()];
    if (still() || !b.width) return;
    felt.querySelector(".mh-rewind")?.remove();
    const el = document.createElement("div");
    el.className = "mh-rewind";
    el.innerHTML = `<i></i><svg viewBox="0 0 100 100" aria-hidden="true"><circle cx="50" cy="50" r="46"/>${Array.from({ length: 12 }, (_, i) => `<path d="M50 9v${i % 3 ? 5 : 9}" transform="rotate(${i * 30} 50 50)"/>`).join("")}<path class="hour" d="M50 54V30"/><path class="minute" d="M50 57V17"/><circle class="pin" cx="50" cy="50" r="3.5"/></svg>`;
    el.style.left = `${b.left + b.width / 2 - a.left - felt.clientLeft}px`;
    el.style.top = `${b.top + b.height / 2 - a.top - felt.clientTop}px`;
    el.addEventListener("animationend", (e) => e.target === el && el.remove());
    felt.appendChild(el);
  }

  // ==================== DRAWING ====================
  // Before the table is drawn: what it needs to know.
  function begin(game, r, rolling) {
    g = game.mayhem ? game : null;
    room = r;
    busy = rolling;
    if (busy) document.querySelector(".mh-rewind")?.remove(); // the new dice come first
    if (g && (!g.isMyTurn || !g.hasRolled || busy || !mine() || !mine().augments.some((a) => tool && a.id === tool.id && a.ready))) tool = null;
  }

  // After it.
  function render() {
    $("mayhem-panel").classList.toggle("hidden", !g);
    if (!g) {
      hideAll();
      hideUse();
      return;
    }
    $("live-tip-card").classList.add("hidden");
    renderPanel();
    if (!busy) showParts();
    showNews();
    if (mine() && !room.isSpectator) renderPick();
    const due = g.isMyTurn && g.mayhem.waiting;
    if (due && !wasMine && folded) fold(false);
    wasMine = due;
    if (g.mayhem.waiting && g.mayhem.pickBy) $("game-timer-badge").classList.add("hidden");
    clearInterval(clock);
    if (shown) {
      tick();
      clock = setInterval(tick, 300);
    }
  }

  function hideAll() {
    clearInterval(clock);
    clearTimeout(dealTimer);
    dealTimer = null;
    $("mayhem-pick").classList.add("hidden");
    $("mayhem-tip").classList.add("hidden");
    document.querySelectorAll(".mh-swap").forEach((el) => el.remove());
    shown = tool = null;
    folded = false;
  }

  function hideUse() {
    $("mayhem-use").classList.add("hidden");
    $("dice-hint").classList.remove("mh-under");
  }

  function reset() {
    hideAll();
    hideUse();
    $("mayhem-panel").classList.add("hidden");
    g = room = null;
    newsSeq = -1;
    scored = null;
    wasMine = false;
  }
  scored = null;

  function event(ev) {
    W().applyGameEvent(ev, true);
    if (ev.highlight) {
      window.SoundFX.bonus();
      W().showToast(ev.text, "highlight");
    } else if (ev.text.startsWith("⏪")) rewind();
    else if (ev.text.startsWith("🃏") && room && ev.playerId !== room.myId) {
      window.SoundFX.card();
      W().showToast(ev.text);
    }
  }

  function resultNote(r) {
    const game = r.game;
    if (!game || !game.mayhem) return "";
    return `<div class="mh-result">${game.players
      .map((p, i) => `<div><b>${esc(p.name)}</b>${game.mayhem.seats[i].augments.map((a) => `<span class="mh-chip ${TIER[a.tier][1]}">${icon(a.id)}${esc(fullName(a))}</span>`).join("")}</div>`)
      .join("")}</div>`;
  }

  // ==================== LOBBY ====================
  const isOn = (r) => r.gameId === "yacht" && r.ruleset !== "classic" && !!(r.gameOptions && r.gameOptions.mayhem);

  function renderLobby(r) {
    const wrap = $("lobby-yacht-options");
    wrap.classList.toggle("hidden", r.gameId !== "yacht");
    if (r.gameId !== "yacht") return;
    const classic = r.ruleset === "classic";
    const on = isOn(r);
    const dis = r.hostId === r.myId && !classic ? "" : "disabled";
    const bots = on && r.players.some((p) => p.isBot);
    const note = classic ? "아수라장은 아소비 51 룰에서만 켤 수 있어요" : bots ? "아수라장은 사람끼리만 해요. 봇을 빼 주세요" : on ? "1, 5, 9번째 턴 전에 증강을 하나씩 골라요 · 1-8명" : "늘 하던 요트 다이스예요";
    wrap.innerHTML = `
      <div class="tabula-lobby-head"><strong>🃏 요트 다이스 모드</strong><span class="tabula-balance">${note}</span></div>
      <div class="bj-selects"><label><b>모드</b><select ${dis}><option value="">기본</option><option value="1" ${on ? "selected" : ""}>아수라장</option></select></label></div>`;
    if (!dis) wrap.querySelector("select").addEventListener("change", (e) => W().send({ type: "update_settings", gameOptions: { mayhem: !!e.target.value } }));
  }

  // ==================== WIRES ====================
  document.addEventListener("DOMContentLoaded", () => {
    const clicked = (e) => {
      const b = e.target.closest("button");
      if (!b || !g) return;
      const { mh, mhUse, mhFace } = b.dataset;
      if (mhUse) press(mhUse);
      else if (mhFace) {
        act("augment_use", { id: tool.id, index: tool.die, value: tool.id === "joker" ? Number(mhFace) : Number(mhFace) - g.dice[tool.die] });
        window.SoundFX.hold(true);
        tool = null;
        redraw(); // the server may refuse: no dead buttons
      } else if (mh === "cancel") {
        tool = null;
        redraw();
      } else if (mh === "open") {
        if (shown && !dealTimer) fold(false);
      } else if (mh === "extra") act("score", {});
    };
    $("mayhem-panel").addEventListener("click", clicked);
    $("mayhem-use").addEventListener("click", clicked);
    const pick = $("mayhem-pick");
    pick.addEventListener("click", (e) => {
      const b = e.target.closest("button");
      if (!b || !g || pick.classList.contains("dealing")) return;
      const { pick: slot, reroll, golden, mh } = b.dataset;
      if (mh === "fold") fold(true);
      else if (reroll) {
        b.disabled = true;
        act("augment_reroll", { slot: Number(reroll) });
      } else if (slot) {
        window.SoundFX.score();
        fly(b);
        act("augment_pick", { slot: Number(slot) });
      } else if (golden) act("augment_box", { category: golden });
    });

    // What a card does, next to the small icons.
    const tip = $("mayhem-tip");
    const hide = () => tip.classList.add("hidden");
    const show = (e) => {
      const el = e.target.closest && e.target.closest("[data-aug]");
      if (!el || !g) return hide();
      const a = g.mayhem.seats[Number(el.dataset.augSeat)].augments.find((x) => x.id === el.dataset.aug);
      if (!a) return hide();
      tip.innerHTML = `<b>${esc(fullName(a))}</b>${a.uses && !a.spent ? ` · ${a.uses}번 남음` : a.spent ? " · 끝" : ""}<br>${esc(a.desc)}${a.box ? ` (${esc(boxName(g, a.box))})` : ""}`;
      tip.classList.remove("hidden");
      const r = el.getBoundingClientRect();
      const w = tip.offsetWidth;
      tip.style.left = `${Math.max(8, Math.min(innerWidth - w - 8, r.left + r.width / 2 - w / 2))}px`;
      tip.style.top = `${r.bottom + 8}px`;
    };
    $("scoreboard-wrap").addEventListener("pointerover", show);
    $("scoreboard-wrap").addEventListener("pointerleave", hide);
    $("scoreboard-wrap").addEventListener("click", show);
    window.addEventListener("scroll", hide, { passive: true });
  });

  // ==================== THE LIST ON THE RULES PAGE ====================
  async function renderList() {
    const box = $("mayhem-list");
    if (box.childElementCount) return;
    try {
      const { games } = await (await fetch("api/games")).json();
      const cards = games.find((x) => x.id === "yacht").cards;
      box.innerHTML = [1, 2, 3]
        .map((t) => {
          const list = cards.filter((c) => c.tier === t);
          return `<h4>${TIER[t][0]} <small>${list.length}장</small></h4><div class="mh-list">${list
            .map((c) => `<div class="mh-card ${TIER[t][1]}">${icon(c.id)}<span class="mh-text"><b>${esc(c.name)}</b><small>${esc(c.desc)}</small></span></div>`)
            .join("")}</div>`;
        })
        .join("");
    } catch {
      box.textContent = "목록을 불러오지 못했어요. 탭을 다시 눌러 주세요.";
    }
  }
  document.querySelector('[data-tab="mayhem"]').addEventListener("click", renderList);

  window.YachtMayhem = {
    begin,
    render,
    reset,
    event,
    slots,
    reasons,
    clickDie,
    renderLobby,
    resultNote,
    isOn,
    using: () => !!tool,
    marked: (i) => (tool && tool.die === i) || g.mayhem.keepDie === i,
  };
})();
