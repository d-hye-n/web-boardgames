// Secret Dice (blinddice) table UI. Rendered by app.js when room.gameId === "blinddice".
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
  const ROLL_AT = [310, 430, 550];
  const FLIP_FIRST = 320;
  const FLIP_STEP = 220;
  const RESULT_MS = 550; // time to read the result before the next roll
  let show = null; // {kind, start, at: {index: ms}, open: Set, end, news}
  let showTimer = null;
  let holdUntil = 0;
  let holdTimer = null;
  let shownStep = null;
  let queue = [];
  let news = []; // events that came just before their state
  const fx = newcomers(250);

  // The same dice as in 요트 다이스: thrown in 3D, or flat for those who prefer
  // that. One table for the three that are rolled, one for the five that count.
  let modern = window.Dice3D.look.get();
  let rolledTable = null;
  let fiveTable = null;

  function needTables() {
    if (!modern || fiveTable) return;
    const tray = $("blind-rolled");
    const five = $("blind-five");
    const make = (count, slots) => window.Dice3D.create({ felt: tray.closest(".table-felt"), stage: tray.parentElement, banner: $("blind-banner"), count, slots });
    fiveTable = make(5, () => [...five.querySelectorAll(".die-btn")]);
    rolledTable = fiveTable && make(3, () => [...tray.querySelectorAll(".die-btn")]);
    if (rolledTable) return;
    if (fiveTable) fiveTable.clear();
    modern = false; // no 3D in this browser
    $("btn-blind-look").classList.add("hidden");
  }

  function clearTables() {
    if (rolledTable) rolledTable.clear();
    if (fiveTable) fiveTable.clear();
  }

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
    if (!lastRoom && !queue.length) {
      modern = window.Dice3D.look.get(); // it may have been changed in 요트 다이스
      window.Dice3D.look.label($("btn-blind-look"), modern);
    }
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
      needTables();
      if (modern) {
        const down = window.Dice3D.LENGTH * 1000;
        startShow("roll", { 0: down, 1: down, 2: down }, 30, []);
        show.due = true; // heard when they hit the felt
      } else {
        window.SoundFX.roll();
        startShow("roll", { 0: ROLL_AT[0], 1: ROLL_AT[1], 2: ROLL_AT[2] }, 100, []);
      }
    } else if (g.phase === "score" && before === `${turnOf(g)}|pick`) {
      const at = {};
      secretSlots(g, room.myId).forEach((i, k) => (at[i] = FLIP_FIRST + k * FLIP_STEP));
      startShow("reveal", at, 190, told);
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
    showTimer = setInterval(tick, 45);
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
        if (!rolling) window.SoundFX.hold(true);
        else if (!modern) window.SoundFX.clack();
        if (modern) {
          if (!rolling) renderFive(g, lastRoom.myId);
          return;
        }
        if (!el) return;
        el.style.transform = "";
        el.innerHTML = pips(rolling ? g.rolled[i] : g.dice[i]);
        el.classList.remove("spinning", "bd-hidden", "bd-text", "bd-next");
        el.classList.add(rolling ? "bd-land" : "bd-flip");
      } else if (el && rolling && !modern) {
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

    needTables();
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
          status = g.submitted && g.submitted[p.id] ? "결정 완료" : "고르는 중";
        } else if (g.active && g.active.includes(p.id)) {
          status = "고르는 중";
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
      text.textContent = isMain ? "굴린 주사위 중 1-3개를 골라 고정하세요." : `${mainName}님이 고정할 주사위를 고르는 중입니다.`;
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
    tray.classList.toggle("is-3d", modern);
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
            <button type="button" class="${cls.join(" ")}" data-roll-idx="${i}" ${canFix ? "" : "disabled"} aria-label="주사위 ${i + 1}${g.phase === "finished" || sealed("roll", i) ? "" : `: ${face}`}">
              ${g.phase === "finished" ? "?" : modern ? "" : pips(sealed("roll", i) ? 1 + Math.floor(Math.random() * 6) : face)}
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
    if (modern) {
      const rolled = g.phase === "finished" ? [0, 0, 0] : g.rolled;
      const fixing = g.phase === "fix";
      if (show && show.due) {
        show.due = false;
        rolledTable.roll({ dice: rolled, held: [], mine: isMain, onHit: window.SoundFX.dieHit });
      } else {
        rolledTable.set({
          dice: rolled,
          held: rolled.map((f, i) => (fixing ? fixDraft.has(i) : fixedSet.has(i))),
          hint: rolled.map((f, i) => suggest.has(i)),
          dim: rolled.map((f, i) => !fixing && !fixedSet.has(i)),
        });
      }
      if (!canFix) rolledTable.hover(-1);
    }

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
    $("blind-five").classList.toggle("is-3d", modern);
    $("blind-five").innerHTML = slots
      .map((s) => {
        const inner = s.hidden ? (s.done ? "✓" : "?") : null;
        return `
          <div class="bd-slot bd-owner-${s.owner || "none"}">
            <span ${(!(modern && s.face) && s.fx) || ""}>${dieHTML(s.face, s.hidden ? `bd-hidden ${s.next ? "bd-next" : ""}` : "", modern && s.face ? "" : inner)}</span>
            <span class="bd-owner">${esc(ownerLabel[s.owner])}</span>
          </div>`;
      })
      .join("");
    if (modern) fiveTable.set({ dice: slots.map((s) => s.face), held: [], drop: true });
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
    clearTables();
    queue = [];
    news = [];
    shownStep = null;
    draftKey = "";
    lastRoom = null;
  }

  document.addEventListener("DOMContentLoaded", () => {
    $("btn-blind-look").addEventListener("click", () => {
      modern = !modern;
      window.Dice3D.look.set(modern);
      window.Dice3D.look.label($("btn-blind-look"), modern);
      clearTables();
      if (show && show.kind === "roll") show.start = -1e9; // dice on their way are down at once
      if (lastRoom) draw(lastRoom);
    });
    $("blind-rolled").addEventListener("pointerover", (e) => {
      const die = e.target.closest(".die-btn:not(:disabled)");
      if (modern && rolledTable) rolledTable.hover(die ? Number(die.dataset.rollIdx) : -1);
    });
    $("blind-rolled").addEventListener("pointerleave", () => {
      if (rolledTable) rolledTable.hover(-1);
    });
  });

  // ==================== TUTORIAL ====================
  // What five dice make, for the steps below: runs wrap from 6 to 1.
  function comboOf(dice) {
    const c = [0, 0, 0, 0, 0, 0];
    dice.forEach((f) => c[f - 1]++);
    const run = (n) => c.some((_, s) => Array.from({ length: n }, (_, k) => c[(s + k) % 6]).every(Boolean));
    if (run(5)) return "5연속";
    if (Math.max(...c) >= 4) return "4 다이스";
    if (run(4)) return "4연속";
    return c.includes(3) && c.includes(2) ? "2·3 다이스" : "";
  }

  function openTutorial() {
    const G = window.Guide;
    const { yes, no, say, btn } = G;
    const dice = (list, cls = "") => list.map((f) => dieHTML(f, cls)).join("");
    const hidden = (n) => Array.from({ length: n }, () => dieHTML(0, "bd-hidden", "?")).join("");
    const plus = `<span class="gd-arrow">+</span>`;
    const pad = (on, off) => G.row(...[1, 2, 3, 4, 5, 6].map((f) => btn("face", f, f, on.includes(f) ? "on" : "", off)));
    // Two faces of my own: a third press starts over.
    const pick = (s, f) => (s.mine = s.mine.length >= 2 ? [f] : [...s.mine, f]);
    const slots = (s) => [0, 1].map((i) => (s.mine[i] ? dieHTML(s.mine[i]) : dieHTML(0, "bd-hidden", "?"))).join("");

    G.open({
      title: "🎓 시크릿 다이스 튜토리얼",
      sub: "피의 게임의 같은 이름 게임에서 영감을 받은 팬메이드 게임 (공식 아님)",
      steps: [
        {
          h: "방해하는 상대가 있는 요트",
          d: "주사위 5개로 점수표 12칸을 한 번씩 채우는 1대1 게임입니다. 다만 5개 중 **일부는 상대가 정해요**. 번갈아 주 플레이어가 되고, 점수는 **주 플레이어만** 적습니다.",
          v: () =>
            G.row(dieHTML(5, "held"), plus, dice([5, 5]), plus, dice([1, 3])) +
            G.cap("굴려서 고정한 눈 + 내가 정한 눈 + 상대가 정한 눈") +
            G.row(G.chip("12라운드 뒤 합계가 높은 쪽이 승리", "gold")),
        },
        {
          h: "주사위 고정하기",
          d: "주사위 3개가 굴려지면 1-3개를 고정하고 나머지는 버립니다. 몇 개를 고정하느냐에 따라 각자 정할 눈의 수가 달라져요. **내가 눈을 2개** 정할 수 있게 골라 보세요.",
          play: {
            init: () => ({ on: [] }),
            view: (s, done) =>
              G.row(...[2, 4, 5].map((f, i) => `<button type="button" class="gd-pick" data-gd="die" data-arg="${i}" aria-label="${f}" ${done ? "disabled" : ""}>${dieHTML(f, s.on.includes(i) ? "held" : done ? "bd-discarded" : "")}</button>`)) +
              `<table class="rules-table bd-fix-table"><thead><tr><th>고정</th><th>내 눈</th><th>상대 눈</th></tr></thead><tbody>${[
                ["1개", "2개", "2개"],
                ["2개", "1개", "2개"],
                ["3개 (게임당 1번)", "1개", "1개"],
              ]
                .map((r, i) => `<tr class="${s.on.length === i + 1 ? "gd-lit" : ""}">${r.map((x) => `<td>${x}</td>`).join("")}</tr>`)
                .join("")}</tbody></table>` +
              btn("fix", "", "고정 확정", "gold", done || !s.on.length),
            act(s, what, arg) {
              const i = Number(arg);
              if (what === "die") {
                s.on = s.on.includes(i) ? s.on.filter((x) => x !== i) : [...s.on, i];
                return null;
              }
              if (s.on.length > 1) return no(`${s.on.length}개를 고정하면 내가 정하는 눈은 **1개**뿐이에요. 표를 보고 다시 골라 보세요.`);
              return yes(`${[2, 4, 5][s.on[0]]} 하나만 남겼어요. 이제 나와 상대가 눈을 2개씩 정합니다. 많이 고정하면 안전하지만 내 선택은 줄어들어요.`);
            },
            solve: [["die", 2], ["fix"]],
          },
        },
        {
          h: "몰래 정하고 동시에 공개",
          d: "5를 고정했습니다. 이제 둘 다 **몰래** 눈을 정하고 한꺼번에 공개해요. **5가 가장 많아지도록** 내 눈 2개를 고르고 공개해 보세요.",
          play: {
            init: () => ({ mine: [] }),
            view: (s, done) => G.row(dieHTML(5, "held"), plus, slots(s), plus, done ? dice([1, 3]) : hidden(2)) + G.row(G.chip("고정"), G.chip("내 눈"), G.chip("상대 눈")) + pad(s.mine, done) + btn("open", "", "공개하기", "gold", done || s.mine.length < 2),
            act(s, what, arg) {
              if (what === "face") {
                pick(s, Number(arg));
                return s.mine.length < 2 ? say("하나 더 고르세요. 같은 눈을 또 골라도 됩니다.") : say(`${s.mine.join("·")}을 골랐어요. 바꾸려면 다시 누르고, 정했으면 공개하세요.`);
              }
              if (s.mine.some((f) => f !== 5)) return no("5를 가장 많이 모으려면 **둘 다 5**여야 해요.");
              return yes("5가 3개! 상대는 5를 더 못 모으게 1과 3을 냈네요. 상대가 5를 줄 리는 없으니, 내가 정할 수 있는 것만 믿고 계획하세요.");
            },
            solve: [["face", 5], ["face", 5], ["open"]],
          },
        },
        {
          h: "한 칸 채우기",
          d: "5·5·5·1·3이 나왔고 아래 다섯 칸이 비어 있습니다. **조건에 맞는 칸이 있으면 그중에서** 골라야 해요. 점수가 가장 높은 칸을 눌러 보세요.",
          play: (() => {
            const cells = [["1 칸", 1], ["3 칸", 3], ["5 칸", 15], ["4연속", 0], ["4 다이스", 0]];
            return {
              init: () => ({ at: -1 }),
              view: (s, done) => G.row(dice([5, 5, 5, 1, 3])) + G.row(...cells.map(([name, pts], i) => btn("cell", i, done && s.at === i ? `${name} ${pts}점` : name, s.at === i ? "on" : "", done))) + G.cap("숫자 칸은 그 눈의 합 · 4연속과 4 다이스는 20점"),
              act(s, what, arg) {
                s.at = Number(arg);
                const [name, pts] = cells[s.at];
                if (!pts) return no(`${name}${s.at === 3 ? "은" : "는"} 만들어지지 않았어요. 맞는 칸이 남아 있을 때는 **0점을 적을 수도 없습니다**.`);
                if (pts < 15) return no(`적을 수는 있지만 ${pts}점이에요. 더 높은 칸이 있어요.`);
                return yes("5 × 3 = 15점! 맞는 칸이 하나도 없을 때만 원하는 칸에 0점을 적습니다. 그래서 숫자 칸을 일찍 다 쓰면 불리해요.");
              },
              solve: [["cell", 2]],
            };
          })(),
        },
        {
          h: "1과 6은 이어져 있어요",
          d: "연속은 6 다음에 1로 **돌아갑니다**. 4연속은 20점, 5연속은 30점이에요. 셋 중 **4연속이 되는 것**은 무엇일까요?",
          play: (() => {
            const sets = [[1, 2, 3, 5, 5], [5, 6, 1, 2, 2], [2, 3, 4, 6, 6]];
            return {
              init: () => ({ at: -1 }),
              view: (s, done) => sets.map((d, i) => `<button type="button" class="gd-pick bd-gd-set ${done && i === 1 ? "on" : ""}" data-gd="set" data-arg="${i}" aria-label="${d.join(" ")}" ${done ? "disabled" : ""}>${dice(d)}</button>`).join(""),
              act(s, what, arg) {
                if (arg === "0") return no("1·2·3까지는 이어지지만 4가 없어요. 6에서 1로 이어지는 것도 생각해 보세요.");
                if (arg === "2") return no("2·3·4 다음의 5가 없어서 3연속뿐이에요.");
                return yes("5 → 6 → 1 → 2, 4연속! 이렇게 돌아가기 때문에 **서로 다른 눈 5개는 항상 5연속**입니다.");
              },
              solve: [["set", 1]],
            };
          })(),
        },
        {
          h: "이번엔 내가 방해할 차례",
          d: "상대가 **5·5를 고정**했습니다. 상대는 눈을 1개 더 정해요. 상대가 **무엇을 내도 조합이 안 되도록** 내 눈 2개를 골라 막아 보세요.",
          play: {
            init: () => ({ mine: [] }),
            view: (s, done) => G.row(dice([5, 5], "held"), plus, hidden(1), plus, slots(s)) + G.row(G.chip("상대가 고정"), G.chip("상대 눈"), G.chip("내 방해")) + pad(s.mine, done) + btn("block", "", "이걸로 막기", "gold", done || s.mine.length < 2),
            act(s, what, arg) {
              if (what === "face") {
                pick(s, Number(arg));
                return s.mine.length < 2 ? say("하나 더 고르세요.") : say(`${s.mine.join("·")}으로 막아 볼까요?`);
              }
              for (const x of [1, 2, 3, 4, 5, 6]) {
                const made = comboOf([5, 5, x, ...s.mine]);
                if (made) return no(`상대가 ${x}${"245".includes(x) ? "를" : "을"} 내면 **${made}** 완성이에요! 5에서 두 칸씩 떨어진 눈을 생각해 보세요.`);
              }
              return yes("완벽해요! 1과 3을 내면 상대가 무엇을 내도 조합이 없습니다. 같은 눈 2개를 고정하면 이렇게 막힐 수 있다는 뜻이기도 해요.");
            },
            solve: [["face", 1], ["face", 3], ["block"]],
          },
        },
        {
          h: "마지막으로 알아 둘 것",
          d: "같은 눈 5개는 **5 다이스**로 40점입니다. 이 칸은 **조커**로도 쓸 수 있어서, 다른 조합이 나왔을 때 그 조합의 점수를 적어도 돼요. 이제 준비 끝!",
          v: () => G.row(dice([4, 4, 4, 4, 4]), G.arrow(), G.chip("40점", "gold")) + G.row(G.chip("🔒 3개 고정은 게임당 1번"), G.chip("💡 팁을 켜면 단계마다 추천")) + G.cap("처음에는 AI 봇과 팁을 켜고 연습해 보세요"),
        },
      ],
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
    brief: {
      lines: [
        "1대1로 번갈아 **주 플레이어**가 됩니다. 주사위 3개를 굴려 1-3개를 고정해요.",
        "남은 눈은 나와 상대가 **몰래 정해 동시에 공개**합니다. 상대는 당연히 방해해요.",
        "주 플레이어가 그 5개로 점수표 한 칸을 채웁니다. 12라운드 뒤 **합계가 높은 쪽**이 이겨요.",
      ],
      pic: () => {
        const G = window.Guide;
        const plus = `<span class="gd-arrow">+</span>`;
        return G.row(dieHTML(5, "held"), plus, dieHTML(5), dieHTML(5), plus, dieHTML(1), dieHTML(3)) + G.row(G.chip("고정"), G.chip("내가 정한 눈"), G.chip("상대가 정한 눈", "bad"));
      },
    },
  });
})();
