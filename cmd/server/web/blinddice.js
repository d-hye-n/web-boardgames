// Yacht Duel (blinddice) table UI. Rendered by app.js when room.gameId === "blinddice".
(function () {
  const { $, W, still, newcomers } = window.WBGUtil;

  let draftKey = "";
  let fixDraft = new Set();
  let pickDraft = [];
  let pendingZero = null;
  let lastRoom = null;

  const CAT_LABEL = {};

  function esc(s) {
    return W().escapeHTML(s);
  }

  function pips(face) {
    return W().renderDiePips(face);
  }

  function nameOf(g, id, myId) {
    const p = g.players.find((x) => x.id === id);
    if (!p) return "?";
    return p.name + (id === myId ? " (나)" : "");
  }

  function sendAction(type, payload) {
    W().send({ type: "game_action", action: { type, payload } });
  }

  function dieHTML(face, extraCls = "", inner = null) {
    const content = inner !== null ? inner : face ? pips(face) : "?";
    const empty = !face && inner === null ? " empty" : inner !== null ? " bd-text" : "";
    return `<span class="die-btn bd-die${empty} ${extraCls}">${content}</span>`;
  }

  // ==================== SHOWS ====================
  // The three dice tumble in, and what the two chose in secret is turned over
  // one by one. The server does not wait for that: states that arrive meanwhile
  // queue up here and are shown in order.
  const ROLL_AT = [620, 860, 1100];
  const FLIP_FIRST = 650;
  const FLIP_STEP = 450;
  const RESULT_MS = 1100; // time to read the result before the next roll
  let show = null; // {kind, start, at: {index: ms}, open: Set, end, news}
  let showTimer = null;
  let holdUntil = 0;
  let holdTimer = null;
  let shownStep = null;
  let queue = [];
  let news = []; // events that came just before their state
  const fx = newcomers(500);

  const turnOf = (g) => `${g.round}|${g.mainId}`;
  const stepOf = (g) => `${turnOf(g)}|${g.phase}`;
  const tell = (list) => list.forEach((ev) => W().applyGameEvent(ev));
  const sealed = (kind, i) => !!show && show.kind === kind && i in show.at && !show.open.has(i);

  function handleEvent(ev) {
    if (!ev) return false;
    news.push(ev);
    return true;
  }

  function render(room) {
    if (!room.game) return;
    const step = stepOf(room.game);
    const item = { room, step, news };
    news = [];
    const tail = queue[queue.length - 1];
    if (tail && tail.step === step) {
      tail.room = room;
      tail.news.push(...item.news);
    } else if (!tail && step === shownStep) {
      if (show) show.news.push(...item.news);
      else tell(item.news);
      draw(room);
    } else queue.push(item);
    // Nobody is watching, or too far behind: straight to the latest.
    if (still() || queue.length > 4) {
      const told = (show ? show.news : []).concat(...queue.map((q) => q.news));
      const last = queue.pop();
      stopShow();
      queue = [];
      if (last) shownStep = last.step;
      tell(told);
      draw(last ? last.room : lastRoom);
      return;
    }
    next();
  }

  function next() {
    clearTimeout(holdTimer);
    if (show || !queue.length) return;
    const wait = holdUntil - performance.now();
    if (wait > 0) {
      holdTimer = setTimeout(next, wait);
      return;
    }
    const now = W().room;
    if (!now || now.gameId !== "blinddice" || now.status === "lobby") {
      queue = []; // the table is gone
      return;
    }
    const { room, step, news: told } = queue.shift();
    const g = room.game;
    const before = shownStep;
    shownStep = step;
    if (g.phase === "fix" && (before ? !before.startsWith(turnOf(g) + "|") : !(g.history || []).length)) {
      tell(told);
      window.SoundFX.roll();
      startShow("roll", { 0: ROLL_AT[0], 1: ROLL_AT[1], 2: ROLL_AT[2] }, 200, []);
    } else if (g.phase === "score" && before === `${turnOf(g)}|pick`) {
      const at = {};
      secretSlots(g, room.myId).forEach((i, k) => (at[i] = FLIP_FIRST + k * FLIP_STEP));
      startShow("reveal", at, 380, told);
    } else tell(told);
    draw(room);
    next();
  }

  // Of the five dice, the ones I had not seen before the reveal.
  function secretSlots(g, myId) {
    const main = (g.fixedFaces || []).length;
    const opp = main + g.mainNeed;
    const mine = g.players.some((p) => p.id === myId) ? (g.mainId === myId ? "main" : "opp") : "";
    return [0, 1, 2, 3, 4].filter((i) => i >= main && mine !== (i < opp ? "main" : "opp"));
  }

  function startShow(kind, at, after, told) {
    clearInterval(showTimer);
    show = { kind, at, open: new Set(), start: performance.now(), end: Math.max(0, ...Object.values(at)) + after, news: told };
    showTimer = setInterval(tick, 70);
  }

  function stopShow() {
    clearInterval(showTimer);
    clearTimeout(holdTimer);
    show = null;
    holdUntil = 0;
  }

  function tick() {
    const g = lastRoom.game;
    const t = performance.now() - show.start;
    const rolling = show.kind === "roll";
    Object.keys(show.at).forEach((k) => {
      const i = Number(k);
      if (show.open.has(i)) return;
      const slot = (rolling ? $("blind-rolled") : $("blind-five")).children[i];
      const el = slot && slot.querySelector(".die-btn");
      if (t >= show.at[i]) {
        show.open.add(i);
        if (rolling) window.SoundFX.clack();
        else window.SoundFX.hold(true);
        if (!el) return;
        el.style.transform = "";
        el.innerHTML = pips(rolling ? g.rolled[i] : g.dice[i]);
        el.classList.remove("spinning", "bd-hidden", "bd-text", "bd-next");
        el.classList.add(rolling ? "bd-land" : "bd-flip");
      } else if (el && rolling) {
        // Thrown high, lower and lower until it lands.
        const left = 1 - t / show.at[i];
        el.innerHTML = pips(1 + Math.floor(Math.random() * 6));
        el.style.transform = `translate(${(Math.random() * 16 - 8) * left}px, ${-34 * left * Math.random()}px) rotate(${Math.random() * 80 - 40}deg)`;
      }
    });
    if (t < show.end) return;
    const told = show.news;
    const reveal = !rolling;
    stopShow();
    if (reveal && g.mainId !== lastRoom.myId) holdUntil = performance.now() + RESULT_MS;
    tell(told);
    draw(lastRoom);
    next();
  }

  // ==================== RENDER ====================
  function draw(room) {
    lastRoom = room;
    const g = room.game;
    if (!g) return;
    const myId = room.myId;
    g.categories.forEach((c) => (CAT_LABEL[c.id] = c.label));
    const isPlayer = g.players.some((p) => p.id === myId);
    const iAmActive = !show && !!(g.active && g.active.includes(myId));
    const scored = g.players.flatMap((p) => g.categories.filter((c) => p.scores[c.id] !== null && p.scores[c.id] !== undefined).map((c) => `s|${p.id}|${c.id}`));
    fx.see(room.code, [
      ...scored,
      ...g.players.map((p) => `t|${p.id}|${p.total}`),
      ...(g.phase === "pick" ? (g.fixedFaces || []).map((f, i) => `f|${turnOf(g)}|${i}`) : []),
      ...pickDraft.map((f, i) => (f ? `m|${turnOf(g)}|${i}|${f}` : "")).filter(Boolean),
      ...Object.keys(g.submitted || {}).filter((id) => g.submitted[id]).map((id) => `d|${turnOf(g)}|${id}`),
    ]);

    const key = `${g.round}|${g.mainId}|${g.phase}`;
    if (key !== draftKey) {
      draftKey = key;
      fixDraft = new Set();
      pickDraft = new Array(g.myNeed || 0).fill(null);
      pendingZero = null;
    }

    $("blind-room-badge").textContent = `방 ${room.code}`;
    $("blind-round-badge").textContent = `R ${g.round} / ${g.totalRounds}`;
    $("blind-spectator-badge").classList.toggle("hidden", !room.isSpectator);

    renderPlayers(g, myId);
    renderBanner(g, myId, isPlayer, iAmActive);
    renderRolled(g, myId);
    renderFive(g, myId);
    renderPicker(g, iAmActive);
    renderTip(g, iAmActive);
    renderScoreboard(g, myId);
    renderHistory(g, myId);
    W().updateTimerBadge();

    if (g.phase === "finished") {
      W().renderResultModal(g);
    } else {
      $("modal-result").classList.add("hidden");
    }
  }

  function renderPlayers(g, myId) {
    $("blind-players").innerHTML = g.players
      .map((p) => {
        const isMain = p.id === g.mainId && g.phase !== "finished";
        let status = "";
        if (g.phase === "pick") {
          status = g.submitted && g.submitted[p.id] ? "눈 결정 완료" : "고르는 중…";
        } else if (g.active && g.active.includes(p.id)) {
          status = g.phase === "fix" ? "고정 고르는 중…" : "칸 고르는 중…";
        }
        return `
          <div class="bd-player ${isMain ? "main" : ""} ${p.id === myId ? "me" : ""}">
            <div class="bd-player-top">
              <span class="bd-player-name">${p.isBot ? "🤖 " : ""}${esc(p.name)}${p.id === myId ? " (나)" : ""}</span>
              <span class="bd-player-total" ${fx.attr(`t|${p.id}|${p.total}`, "bump")}>${p.total}</span>
            </div>
            <div class="bd-player-meta">
              ${isMain ? `<span class="badge badge-host">주 플레이어</span>` : `<span class="badge badge-wait">상대</span>`}
              <span class="badge ${p.tripleUsed ? "badge-off" : "badge-ready"}">3개 고정 ${p.tripleUsed ? "사용함" : "가능"}</span>
              <span class="bd-status">${status}</span>
            </div>
          </div>`;
      })
      .join("");
  }

  function renderBanner(g, myId, isPlayer, iAmActive) {
    const banner = $("blind-banner");
    const text = $("blind-banner-text");
    const mainName = nameOf(g, g.mainId, myId);
    const isMain = g.mainId === myId;
    banner.className = "turn-banner" + (iAmActive ? " my-turn" : "");
    if (show) {
      text.textContent = show.kind === "roll" ? `🎲 ${mainName}님의 주사위를 굴립니다…` : "🤫 숨긴 눈을 공개합니다…";
    } else if (g.phase === "finished") {
      text.textContent = "게임 종료";
    } else if (g.phase === "fix") {
      text.textContent = isMain ? "굴린 주사위 중 1~3개를 골라 고정하세요." : `${mainName}님이 고정할 주사위를 고르는 중입니다.`;
    } else if (g.phase === "pick") {
      if (iAmActive) {
        text.textContent = isMain
          ? `내 주사위 ${g.myNeed}개의 눈을 정하세요. 상대도 동시에 고르는 중입니다.`
          : `상대 족보를 막을 눈 ${g.myNeed}개를 정하세요.`;
      } else if (isPlayer) {
        text.textContent = "눈을 확정했습니다. 상대를 기다리는 중…";
      } else {
        text.textContent = "두 사람이 몰래 눈을 고르는 중입니다.";
      }
    } else if (g.phase === "score") {
      text.textContent = isMain ? "점수 칸을 선택하세요." : `${mainName}님이 점수 칸을 고르는 중입니다.`;
    }
  }

  function renderRolled(g, myId) {
    const isMain = g.mainId === myId;
    const canFix = !show && g.phase === "fix" && isMain;
    const suggest = new Set(canFix && g.tip && g.tip.suggestFix ? g.tip.suggestFix : []);
    const fixedSet = new Set(g.fixedIdx || []);
    const tray = $("blind-rolled");
    tray.innerHTML = g.rolled
      .map((face, i) => {
        const cls = ["die-btn"];
        let tag = "";
        let tagCls = "";
        if (g.phase === "finished") {
          cls.push("empty");
        } else if (sealed("roll", i)) {
          cls.push("spinning");
        } else if (g.phase === "fix") {
          const sel = fixDraft.has(i);
          if (sel) cls.push("held");
          if (suggest.has(i) && !sel) cls.push("suggested");
          if (sel && suggest.has(i)) [tag, tagCls] = ["고정 · 추천", "show-held"];
          else if (sel) [tag, tagCls] = ["고정", "show-held"];
          else if (suggest.has(i)) [tag, tagCls] = ["추천", "show-suggest"];
        } else if (fixedSet.has(i)) {
          cls.push("held");
          [tag, tagCls] = ["고정", "show-held"];
        } else {
          cls.push("bd-discarded");
        }
        return `
          <div class="die-slot">
            <button type="button" class="${cls.join(" ")}" data-roll-idx="${i}" ${canFix ? "" : "disabled"}>
              ${g.phase === "finished" ? "?" : pips(sealed("roll", i) ? 1 + Math.floor(Math.random() * 6) : face)}
            </button>
            <span class="die-tag ${tagCls}">${tag}</span>
          </div>`;
      })
      .join("");
    tray.querySelectorAll("[data-roll-idx]").forEach((btn) => {
      btn.addEventListener("click", () => {
        const i = Number(btn.getAttribute("data-roll-idx"));
        if (fixDraft.has(i)) fixDraft.delete(i);
        else fixDraft.add(i);
        window.SoundFX.hold(fixDraft.has(i));
        draw(lastRoom);
      });
    });

    const bar = $("blind-fix-bar");
    bar.classList.toggle("hidden", !canFix);
    if (canFix) {
      const n = fixDraft.size;
      const me = g.players.find((p) => p.id === myId);
      const tripleBlocked = n === 3 && me && me.tripleUsed;
      const need = { 1: [2, 2], 2: [1, 2], 3: [1, 1] }[n];
      $("blind-fix-info").textContent =
        n === 0
          ? "고정할 주사위를 눌러 고르세요."
          : tripleBlocked
          ? "3개 고정은 이미 사용했습니다."
          : `고정 ${n}개 → 내가 ${need[0]}개, 상대가 ${need[1]}개를 정합니다.${n === 3 ? " (게임당 1번)" : ""}`;
      const btn = $("btn-blind-fix");
      btn.disabled = n === 0 || tripleBlocked;
      btn.textContent = n ? `${n}개 고정하기` : "고정하기";
      btn.onclick = () => sendAction("fix", { indices: [...fixDraft].sort() });
    }
  }

  function renderFive(g, myId) {
    const isMain = g.mainId === myId;
    const slots = [];
    const fixed = g.fixedFaces || [];
    if (g.phase === "fix" || g.phase === "finished") {
      for (let i = 0; i < 5; i++) slots.push({ face: 0, owner: "" });
    } else if (g.phase === "score") {
      g.dice.forEach((face, i) => {
        const owner = i < fixed.length ? "fixed" : i < fixed.length + g.mainNeed ? "main" : "opp";
        // Still face down: it is turned over in a moment.
        slots.push(sealed("reveal", i) ? { face: 0, owner, hidden: true, done: false, next: true } : { face, owner });
      });
    } else {
      fixed.forEach((face, i) => slots.push({ face, owner: "fixed", fx: fx.attr(`f|${turnOf(g)}|${i}`, "drop") }));
      const mySide = isMain ? "main" : "opp";
      ["main", "opp"].forEach((side) => {
        const n = side === "main" ? g.mainNeed : g.oppNeed;
        const ownerId = side === "main" ? g.mainId : g.players.find((p) => p.id !== g.mainId).id;
        for (let k = 0; k < n; k++) {
          if (side === mySide && g.myNeed) {
            const face = g.myPicks ? g.myPicks[k] : pickDraft[k];
            slots.push({ face: face || 0, owner: side, fx: g.myPicks ? "" : fx.attr(`m|${turnOf(g)}|${k}|${face}`, "pop") });
          } else {
            slots.push({ face: 0, owner: side, hidden: true, done: !!(g.submitted && g.submitted[ownerId]), fx: fx.attr(`d|${turnOf(g)}|${ownerId}`, "pop") });
          }
        }
      });
    }
    const mainName = nameOf(g, g.mainId, myId);
    const opp = g.players.find((p) => p.id !== g.mainId);
    const oppName = opp ? nameOf(g, opp.id, myId) : "상대";
    const ownerLabel = { fixed: "고정", main: mainName, opp: oppName, "": "" };
    $("blind-five").innerHTML = slots
      .map((s) => {
        const inner = s.hidden ? (s.done ? "✓" : "?") : null;
        return `
          <div class="bd-slot bd-owner-${s.owner || "none"}">
            <span ${s.fx || ""}>${dieHTML(s.face, s.hidden ? `bd-hidden ${s.next ? "bd-next" : ""}` : "", inner)}</span>
            <span class="bd-owner">${esc(ownerLabel[s.owner])}</span>
          </div>`;
      })
      .join("");
  }

  function renderPicker(g, iAmActive) {
    const picker = $("blind-picker");
    const bar = $("blind-pick-bar");
    const open = g.phase === "pick" && iAmActive && g.myNeed > 0;
    picker.classList.toggle("hidden", !open);
    bar.classList.toggle("hidden", !open);
    if (!open) return;
    if (pickDraft.length !== g.myNeed) pickDraft = new Array(g.myNeed).fill(null);

    picker.innerHTML = pickDraft
      .map(
        (cur, k) => `
        <div class="bd-pick-row">
          <span class="bd-pick-label">내 주사위 ${k + 1}</span>
          <div class="bd-face-btns">
            ${[1, 2, 3, 4, 5, 6]
              .map(
                (f) =>
                  `<button type="button" class="bd-face-btn ${cur === f ? "selected" : ""}" data-pick="${k}" data-face="${f}" aria-label="${f}">${pips(f)}</button>`
              )
              .join("")}
          </div>
        </div>`
      )
      .join("");
    picker.querySelectorAll("[data-pick]").forEach((btn) => {
      btn.addEventListener("click", () => {
        pickDraft[Number(btn.dataset.pick)] = Number(btn.dataset.face);
        window.SoundFX.hold(true);
        draw(lastRoom);
      });
    });
    const ready = pickDraft.every((f) => f);
    $("blind-pick-info").textContent = ready ? "확정하면 바꿀 수 없어요." : `눈 ${g.myNeed}개를 모두 골라주세요.`;
    const btn = $("btn-blind-pick");
    btn.disabled = !ready;
    btn.onclick = () => sendAction("pick", { faces: pickDraft });
  }

  function renderTip(g, iAmActive) {
    const card = $("blind-tip-card");
    const open = !!(g.tip && iAmActive && lastRoom.showTips);
    window.WBGUtil.tipSlot(card, open, lastRoom);
    if (!open) return;
    $("blind-tip-title").textContent = g.tip.title || "";
    $("blind-tip-detail").textContent = g.tip.detail || "";
    const apply = $("btn-blind-apply-tip");
    const canApply = (g.phase === "fix" && g.tip.suggestFix) || (g.phase === "pick" && g.tip.suggestFaces);
    apply.classList.toggle("hidden", !canApply);
    apply.onclick = () => {
      if (g.phase === "fix") fixDraft = new Set(g.tip.suggestFix);
      else pickDraft = g.tip.suggestFaces.slice();
      window.SoundFX.hold(true);
      draw(lastRoom);
    };
  }

  function renderScoreboard(g, myId) {
    const isMain = g.mainId === myId;
    const legal = new Set(g.legal || []);
    const best = g.tip && g.tip.bestCategory;
    const head = g.players
      .map(
        (p) =>
          `<th class="${p.id === g.mainId && g.phase !== "finished" ? "active-col" : ""}">${p.isBot ? "🤖 " : ""}${esc(p.name)}${p.id === myId ? " (나)" : ""}</th>`
      )
      .join("");

    const rows = g.categories
      .map((cat, i) => {
        const cells = g.players
          .map((p) => {
            const val = p.scores[cat.id];
            const activeCol = p.id === g.mainId && g.phase !== "finished";
            if (val !== null && val !== undefined) {
              const isNew = fx.attr(`s|${p.id}|${cat.id}`, "bump");
              return `<td class="score-cell filled ${val === 0 ? "zero" : ""} ${activeCol ? "active-col" : ""} ${isNew ? "last-scored" : ""}"><span class="bd-score" ${isNew}>${val}</span></td>`;
            }
            if (activeCol && !show && g.phase === "score" && g.potential && cat.id in g.potential) {
              const pot = g.potential[cat.id];
              if (isMain && legal.has(cat.id)) {
                const confirming = pendingZero === cat.id && pot === 0;
                const cls = ["score-pick-btn"];
                if (pot === 0) cls.push("zero");
                if (cat.id === best) cls.push("recommended");
                if (confirming) cls.push("confirming");
                return `<td class="score-cell active-col"><button type="button" class="${cls.join(" ")}" data-cat="${cat.id}" data-pot="${pot}">
                  ${confirming ? "0점 확정" : pot}${cat.id === best && !confirming ? `<span class="rec-dot">추천</span>` : ""}</button></td>`;
              }
              return `<td class="score-cell active-col"><span class="muted">${pot || "-"}</span></td>`;
            }
            return `<td class="score-cell ${activeCol ? "active-col" : ""}"><span class="muted">-</span></td>`;
          })
          .join("");
        const divider = i === 6 ? "bd-divider" : "";
        return `<tr class="${divider}"><td class="cat-col" title="${esc(cat.rule)}"><span class="cat-name">${esc(cat.label)}</span><span class="cat-rule">${esc(cat.rule)}</span></td>${cells}</tr>`;
      })
      .join("");
    const totals = g.players.map((p) => `<td>${p.total}</td>`).join("");

    const wrap = $("blind-scoreboard");
    wrap.innerHTML = `<table class="score-table"><thead><tr><th class="cat-col">칸</th>${head}</tr></thead>
      <tbody>${rows}<tr class="total-row"><td class="cat-col">합계</td>${totals}</tr></tbody></table>`;
    wrap.querySelectorAll("[data-cat]").forEach((btn) => {
      btn.addEventListener("click", () => {
        const cat = btn.dataset.cat;
        if (Number(btn.dataset.pot) === 0 && pendingZero !== cat) {
          pendingZero = cat;
          draw(lastRoom);
          return;
        }
        pendingZero = null;
        sendAction("score", { category: cat });
      });
    });
  }

  function renderHistory(g, myId) {
    const el = $("blind-history");
    if (!g.history || g.history.length === 0) {
      el.innerHTML = `<p class="muted small">아직 기록이 없습니다.</p>`;
      return;
    }
    el.innerHTML = g.history
      .slice()
      .reverse()
      .map((h) => {
        if (show && show.kind === "reveal" && !h.category) return ""; // not before the dice show it
        const who = nameOf(g, h.mainId, myId);
        const result = h.category ? `${esc(CAT_LABEL[h.category] || h.category)} ${h.points}점` : "기록 중…";
        return `
          <div class="bd-hist-row">
            <span class="bd-hist-round">R${h.round}</span>
            <span class="bd-hist-who">${esc(who)}</span>
            <span class="bd-hist-dice">
              <span class="bd-c-fixed">${h.fixed.join("·")}</span>
              <span class="bd-c-main">${h.mainPicks.join("·")}</span>
              <span class="bd-c-opp">${h.oppPicks.join("·")}</span>
            </span>
            <span class="bd-hist-result">${result}</span>
          </div>`;
      })
      .join("");
  }

  function reset() {
    stopShow();
    queue = [];
    news = [];
    shownStep = null;
    draftKey = "";
    lastRoom = null;
  }

  // ==================== TUTORIAL ====================
  const TUT = [
    {
      h: "1대1, 12라운드",
      d: "한 라운드에 두 사람이 번갈아 한 번씩 '주 플레이어'가 됩니다. 점수표는 각자 따로이고, 점수는 그 턴의 주 플레이어만 적어요.",
      v: () => `<div class="gd-row">${dieHTML(0, "", "A")}<span class="gd-arrow">⇄</span>${dieHTML(0, "", "B")}</div>`,
    },
    {
      h: "주사위 3개가 굴려집니다",
      d: "주 플레이어 앞에 주사위 3개가 랜덤으로 나옵니다. 이 중 1~3개를 골라 고정하고, 나머지는 버려요.",
      v: () => `<div class="gd-row">${dieHTML(2, "bd-discarded")}${dieHTML(4, "bd-discarded")}${dieHTML(5, "held")}</div><p class="gd-cap">예: 5 하나만 고정</p>`,
    },
    {
      h: "고정 개수에 따라 나눠 갖기",
      d: "1개를 고정하면 나와 상대가 2개씩, 2개를 고정하면 나 1개·상대 2개, 3개(게임당 1번)를 고정하면 1개씩 직접 눈을 정합니다.",
      v: () =>
        `<table class="rules-table bd-fix-table"><thead><tr><th>고정</th><th>나</th><th>상대</th></tr></thead><tbody><tr><td>1개</td><td>2개</td><td>2개</td></tr><tr><td>2개</td><td>1개</td><td>2개</td></tr><tr><td>3개</td><td>1개</td><td>1개</td></tr></tbody></table>`,
    },
    {
      h: "몰래 고르고 동시에 공개",
      d: "나는 5를 더 모으려고 5·5를, 상대는 그걸 막으려고 1·3을 몰래 골랐습니다. 둘 다 확정하면 한 번에 공개돼요.",
      v: () =>
        `<div class="gd-row">${dieHTML(5, "held")}<span class="gd-arrow">+</span>${dieHTML(5)}${dieHTML(5)}<span class="gd-arrow">+</span>${dieHTML(0, "bd-hidden", "?")}${dieHTML(0, "bd-hidden", "?")}</div>`,
    },
    {
      h: "5개로 한 칸 채우기",
      d: "5·5·5·1·3 → '5' 칸에 15점. 조건을 만족하는 칸이 있으면 그중에서 골라야 하고, 하나도 없을 때만 원하는 칸에 0점을 적습니다.",
      v: () => `<div class="gd-row">${[5, 5, 5, 1, 3].map((f) => dieHTML(f)).join("")}</div><p class="gd-cap"><strong>5 칸 → 15점</strong></p>`,
    },
    {
      h: "1과 6은 이어져 있어요",
      d: "5·6·1·2도 4연속입니다. 그래서 서로 다른 눈 5개면 항상 5연속이에요. 상대는 고정된 눈과 같은 눈을 줘서 연속을 깨거나, 다른 눈을 줘서 4 다이스를 막습니다. 팁을 켜두면 매 단계 추천을 보여줘요.",
      v: () => `<div class="gd-row">${[5, 6, 1, 2, 2].map((f) => dieHTML(f)).join("")}</div><p class="gd-cap"><strong>4연속 → 20점</strong></p>`,
    },
  ];
  function openTutorial() {
    window.Guide.open({
      title: "🎓 요트 듀얼 튜토리얼",
      sub: "피의 게임 '시크릿 다이스'에서 영감을 받은 팬메이드 게임 (공식 아님)",
      steps: TUT,
    });
  }

  window.GameRegistry.register({
    id: "blinddice",
    // Lobby badge (original art, not the publisher's).
    icon: `<rect width="40" height="40" rx="10" fill="#3d2f66"/>
      <rect x="12" y="23" width="16" height="11" rx="3" fill="#fff"/>
      <circle cx="16.5" cy="29.5" r="1.8" fill="#3d2f66"/><circle cx="23.5" cy="29.5" r="1.8" fill="#3d2f66"/>
      <path d="M9 7h22l-3 19H12z" fill="#9b8cf0"/>
      <text x="20" y="21" text-anchor="middle" font-size="13" font-weight="900" fill="#fff" font-family="sans-serif">?</text>`,
    view: "blind",
    prefix: "blind",
    render,
    reset,
    handleEvent,
    rulesModal: "modal-rules-blind",
    openTutorial,
  });
})();
