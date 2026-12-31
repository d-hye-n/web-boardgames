// Yacht Dice table UI. Rendered by app.js when room.gameId === "yacht".
(function () {
  const { $, W } = window.WBGUtil;
  const send = (payload) => W().send(payload);
  const escapeHTML = (s) => W().escapeHTML(s);
  const renderDiePips = (face) => W().renderDiePips(face);
  const updateTimerBadge = () => W().updateTimerBadge();
  const renderResultModal = (g) => W().renderResultModal(g);

  let room = null;
  let lastRollCount = -1;
  let lastTurnWasMine = false;
  let pendingZeroCat = null;

  // Dice reveal ("one-by-one landing") animation state.
  let rollAnim = null;
  let deferredRollEvents = [];
  const REVEAL_BASE_MS = 150;
  const REVEAL_STEP_MS = 60;

  // New dice are thrown onto the felt in 3D, old ones are flat and flip over.
  let modern = window.Dice3D.look.get();
  let table = null; // the 3D dice, made when they are first needed
  const tables = {}; // by how many dice: 아수라장 has a sixth
  const Mayhem = window.YachtMayhem;

  function isRevealing() {
    return !!rollAnim;
  }

  function handleEvent(ev) {
    if (!ev) return false;
    // Roll results would spoil the dice reveal: hold them until the dice land.
    if (ev.kind === "roll") {
      if (!modern) window.SoundFX.roll(); // new dice are heard when they hit the felt
      deferredRollEvents.push(ev);
      return true;
    }
    if (ev.kind === "augment") {
      if (deferredRollEvents.length) deferredRollEvents.push(ev);
      else Mayhem.event(ev);
      return true;
    }
    flushDeferredRollEvents(); // someone was quicker than our dice: keep the order
    return false;
  }

  function flushDeferredRollEvents() {
    const list = deferredRollEvents;
    deferredRollEvents = [];
    list.forEach((ev) => (ev.kind === "augment" ? Mayhem.event(ev) : W().applyGameEvent(ev, true)));
  }

  function reset() {
    room = null;
    pendingZeroCat = null;
    lastRollCount = -1;
    lastTurnWasMine = false;
    stopRollAnim();
    deferredRollEvents = [];
    if (table) table.clear();
    Mayhem.reset();
  }

  function render(r) {
    if (!room) {
      modern = window.Dice3D.look.get(); // it may have been changed in 시크릿 다이스
      renderLook();
    }
    room = r;
    renderGame();
  }

  // ==================== GAME RENDERING ====================
  function renderGame() {
    const g = room.game;
    if (!g) return;

    $("game-room-badge").textContent = `방 ${room.code}`;
    $("game-ruleset-badge").textContent = g.rulesetLabel || (g.ruleset === "classic" ? "클래식 룰" : "아소비 51 룰");
    $("game-round-badge").textContent = `R ${g.round} / ${g.totalRounds}`;
    $("spectator-badge").classList.toggle("hidden", !room.isSpectator);

    const curPlayer = g.players.find((p) => p.id === g.currentPlayerId);
    const banner = $("turn-banner");
    const bannerText = $("turn-banner-text");
    if (g.phase === "finished") {
      banner.className = "turn-banner";
      bannerText.textContent = "🎊 게임 종료! 결과를 확인해보세요.";
    } else if (g.isMyTurn) {
      banner.className = "turn-banner my-turn";
      bannerText.textContent = g.mayhem?.waiting
        ? "⭐ 내 차례! 증강부터 골라 주세요."
        : g.mayhem?.extra
        ? "⭐ 연장전! 6번 굴려 제일 좋은 족보를 더하세요."
        : g.hasRolled
        ? "⭐ 내 차례! 주사위를 고정해 다시 굴리거나 점수 칸을 선택하세요."
        : "⭐ 내 차례! 주사위를 굴려주세요.";
      if (!lastTurnWasMine) {
        window.SoundFX.turn();
      }
    } else {
      banner.className = "turn-banner";
      bannerText.textContent = `${curPlayer ? curPlayer.name : "상대"}님${g.mayhem?.waiting ? "이 증강을 고르는 중입니다..." : g.mayhem?.extra ? "의 연장전입니다..." : "의 차례입니다..."}`;
      pendingZeroCat = null;
    }
    lastTurnWasMine = !!g.isMyTurn;

    // Timer countdown.
    updateTimerBadge();

    needTable(g.dice.length);

    // Detect fresh roll -> one-by-one dice reveal.
    if (g.hasRolled && g.rollCount !== lastRollCount) {
      startRollReveal(g);
    } else if (!g.hasRolled && rollAnim) {
      stopRollAnim(); // turn moved on mid-reveal
    }
    lastRollCount = g.rollCount;
    if (!rollAnim && deferredRollEvents.length) flushDeferredRollEvents();
    Mayhem.begin(g, room, isRevealing());

    // Keep the banner's height while the held dice occupy it.
    bannerText.style.visibility = rollAnim?.hasRack ? "hidden" : "";
    renderDiceTray(g);
    renderRaceStrip(g);

    // Hint below dice.
    const hint = $("dice-hint");
    if (isRevealing()) {
      hint.textContent = "주사위가 굴러갑니다...";
    } else if (g.phase === "finished") {
      hint.textContent = "모든 라운드가 끝났습니다.";
    } else if (g.mayhem?.waiting) {
      hint.textContent = g.isMyTurn ? "증강을 고르면 바로 굴릴 수 있어요." : "증강을 고르면 이어집니다.";
    } else if (g.mayhem?.extra && g.isMyTurn && g.hasRolled) {
      hint.textContent = "다시 굴리거나, 아래 버튼으로 지금 점수를 더하세요.";
    } else if (!g.isMyTurn) {
      hint.textContent = "상대가 주사위를 굴리고 점수를 고르는 중입니다.";
    } else if (!g.hasRolled) {
      hint.textContent = "주사위를 굴려 차례를 시작하세요 (Space)";
    } else if (g.rollsLeft > 0) {
      hint.textContent = "원하는 주사위를 클릭(1-5)해 고정 후 다시 굴리거나, 바로 점수 칸을 눌러 확정하세요.";
    } else {
      hint.textContent = "굴리기 기회를 모두 사용했습니다. 오른쪽 점수판에서 칸을 선택하세요!";
    }

    // Roll pips & button.
    const pips = $("roll-pips");
    let pipHTML = "";
    for (let i = 0; i < Math.max(g.mayhem ? g.mayhem.rollsMax : 3, g.rollsLeft); i++) {
      pipHTML += `<span class="roll-dot ${i < g.rollsLeft ? "active" : ""}"></span>`;
    }
    pips.innerHTML = pipHTML;

    const allHeld = g.hasRolled && g.held.every(Boolean);
    const rollBtn = $("btn-roll");
    rollBtn.disabled = !g.isMyTurn || g.phase === "finished" || g.rollsLeft <= 0 || allHeld || isRevealing() || !!g.mayhem?.waiting;
    rollBtn.textContent = !g.hasRolled
      ? "🎲 주사위 굴리기"
      : g.rollsLeft > 0
      ? `🎲 다시 굴리기 (${g.rollsLeft})`
      : "점수 칸 선택";

    // Live Tip Card.
    const tipCard = $("live-tip-card");
    if (g.isMyTurn && g.tip && room.showTips && !isRevealing()) {
      window.WBGUtil.tipSlot(tipCard, true, room);
      $("tip-badge").textContent = g.tip.badge || "팁";
      $("tip-title").textContent = g.tip.title || "";
      $("tip-detail").textContent = g.tip.detail || "";
      $("tip-bonus-pace").textContent = g.tip.bonusPace || "";
      const applyBtn = $("btn-apply-tip-hold");
      const hasSuggest = Array.isArray(g.tip.suggestHold) && g.tip.suggestHold.length > 0 && g.rollsLeft > 0;
      applyBtn.classList.toggle("hidden", !hasSuggest);
      applyBtn.onclick = () => {
        const holds = [false, false, false, false, false];
        g.tip.suggestHold.forEach((idx) => {
          if (idx >= 0 && idx < 5) holds[idx] = true;
        });
        window.SoundFX.hold(true);
        send({
          type: "game_action",
          action: { type: "set_holds", payload: { held: holds } },
        });
      };
    } else {
      window.WBGUtil.tipSlot(tipCard, false, room);
    }

    renderScoreboard(g);
    Mayhem.render();

    // Zero confirm banner.
    const zeroBanner = $("pending-zero-banner");
    if (pendingZeroCat && g.isMyTurn && g.potentialScores && g.potentialScores[pendingZeroCat] === 0) {
      const meta = g.categories.find((c) => c.id === pendingZeroCat);
      zeroBanner.classList.remove("hidden");
      $("pending-zero-text").textContent = `${meta ? meta.label : pendingZeroCat} 칸에 0점으로 기록하려면 한 번 더 클릭하세요.`;
    } else {
      pendingZeroCat = null;
      zeroBanner.classList.add("hidden");
    }

    // Result modal.
    if (g.phase === "finished") {
      renderResultModal(g);
    } else {
      $("modal-result").classList.add("hidden");
    }
  }

  // ==================== NEW AND OLD DICE ====================
  function needTable(count) {
    if (!modern) return;
    if (table && table !== tables[count]) table.clear();
    table = tables[count] || null;
    if (table) return;
    const tray = $("dice-tray");
    table = tables[count] = window.Dice3D.create({
      felt: tray.closest(".table-felt"),
      stage: tray.parentElement,
      banner: $("turn-banner"),
      count,
      slots: () => [...tray.querySelectorAll(".die-btn")],
    });
    if (table) return;
    modern = false; // no 3D in this browser
    $("btn-yacht-look").classList.add("hidden");
  }

  function renderLook() {
    window.Dice3D.look.label($("btn-yacht-look"), modern);
  }

  // Lays the new dice as the game has them, or throws them if they were just rolled.
  // 묵직한 주사위: the last two are of dark metal, with only 4, 5 and 6 on them. One
  // that a card turned to less is a plain die.
  const isSteel = (g, i) => !!g.mayhem?.heavy && i >= g.dice.length - 2 && !(g.hasRolled && g.dice[i] < 4);

  function showTable(g, hint) {
    const state = { dice: g.hasRolled ? g.dice : g.dice.map(() => 0), held: g.held, hint, steel: g.dice.map((_, i) => isSteel(g, i)) };
    if (rollAnim && rollAnim.due) {
      rollAnim.due = false;
      table.roll({ ...state, mine: g.isMyTurn, onHit: window.SoundFX.dieHit, onDone: finishRollReveal });
    } else {
      table.set(state);
    }
  }

  // ==================== TENSION: DICE REVEAL ====================
  function randomFace(steel) {
    return steel ? 4 + Math.floor(Math.random() * 3) : 1 + Math.floor(Math.random() * 6);
  }

  function spinTransform() {
    const r = Math.round(Math.random() * 50 - 25);
    const y = Math.round(Math.random() * -10);
    return `rotate(${r}deg) translateY(${y}px)`;
  }

  function startRollReveal(g) {
    stopRollAnim();
    const revealed = g.held.map((h) => !!h);
    const order = [];
    revealed.forEach((r, i) => {
      if (!r) order.push(i);
    });
    if (order.length === 0) return;
    if (modern) {
      // Whoever comes in during a turn finds the dice lying there.
      if (lastRollCount >= 0) rollAnim = { due: true, hasRack: g.held.some(Boolean) && !window.WBGUtil.still(), revealed: revealed.map(() => true) };
      return;
    }

    const revealAt = g.dice.map(() => 0);
    order.forEach((idx, k) => {
      revealAt[idx] = REVEAL_BASE_MS + k * REVEAL_STEP_MS;
    });

    rollAnim = {
      start: performance.now(),
      revealAt,
      revealed,
      timer: null,
    };
    rollAnim.timer = setInterval(tickRollAnim, 70);
  }

  function stopRollAnim() {
    if (rollAnim && rollAnim.timer) clearInterval(rollAnim.timer);
    rollAnim = null;
  }

  function tickRollAnim() {
    if (!rollAnim || !room || !room.game) {
      stopRollAnim();
      return;
    }
    const g = room.game;
    const tray = $("dice-tray");
    const t = performance.now() - rollAnim.start;
    let pending = false;

    for (let i = 0; i < g.dice.length; i++) {
      if (rollAnim.revealed[i]) continue;
      const btn = tray.querySelector(`[data-die-idx="${i}"]`);
      if (t >= rollAnim.revealAt[i]) {
        rollAnim.revealed[i] = true;
        window.SoundFX.clack();
        if (btn) {
          btn.innerHTML = renderDiePips(g.dice[i]);
          btn.style.transform = "";
          btn.classList.remove("spinning");
          btn.classList.add("landed");
        }
      } else {
        pending = true;
        if (btn) {
          btn.innerHTML = renderDiePips(randomFace(btn.classList.contains("steel")));
          btn.style.transform = spinTransform();
        }
      }
    }

    if (!pending) finishRollReveal();
  }

  function finishRollReveal() {
    stopRollAnim();
    flushDeferredRollEvents();
    renderGame();
  }

  function renderDiceTray(g) {
    const suggestSet = new Set(
      g.isMyTurn && g.tip && Array.isArray(g.tip.suggestHold) && !isRevealing() ? g.tip.suggestHold : []
    );
    const using = !!g.mayhem && Mayhem.using();
    const canClick = g.isMyTurn && g.hasRolled && (g.rollsLeft > 0 || using) && !isRevealing();
    const tray = $("dice-tray");
    tray.classList.toggle("six", g.dice.length > 5);
    tray.classList.toggle("is-3d", modern);
    tray.innerHTML = g.dice
      .map((val, i) => {
        const empty = !g.hasRolled || val === 0;
        const held = !!g.held[i];
        const spinning = isRevealing() && !rollAnim.revealed[i];
        const suggested = !empty && g.rollsLeft > 0 && suggestSet.has(i);
        const cls = ["die-btn"];
        if (empty) cls.push("empty");
        if (held) cls.push("held");
        if (isSteel(g, i)) cls.push("steel");
        if (suggested) cls.push("suggested");
        if (spinning) cls.push("spinning");
        if (g.mayhem && !empty && !isRevealing() && Mayhem.marked(i)) cls.push("mh-mark");
        // Held dice still show the tip's verdict: keep it, or release it.
        const hasSuggest = suggestSet.size > 0 && !empty && g.rollsLeft > 0;
        let tagClass = "";
        let tagText = "";
        if (held && suggested) {
          tagClass = "show-held";
          tagText = "고정 · 추천";
        } else if (held && hasSuggest) {
          tagClass = "show-release";
          tagText = "해제 추천";
        } else if (held && !rollAnim?.hasRack) {
          tagClass = "show-held";
          tagText = "고정";
        } else if (suggested) {
          tagClass = "show-suggest";
          tagText = "추천";
        }
        const face = spinning ? randomFace(isSteel(g, i)) : val;
        const name = `주사위 ${i + 1}${empty || isRevealing() ? "" : `: ${val}${held ? " 고정됨" : ""}`}`;
        return `
          <div class="die-slot">
            <button type="button" class="${cls.join(" ")}" data-die-idx="${i}" ${canClick ? "" : "disabled"} ${spinning ? `style="transform:${spinTransform()}"` : ""} aria-label="${name}" title="${canClick ? `주사위 ${i + 1} 고정/해제 (키보드 ${i + 1})` : ""}">
              ${canClick ? `<span class="die-key">${i + 1}</span>` : ""}
              ${empty ? "?" : modern ? "" : renderDiePips(face)}
            </button>
            <span class="die-tag ${tagClass}">${tagText}</span>
          </div>`;
      })
      .join("");

    tray.querySelectorAll("[data-die-idx]").forEach((btn) => {
      btn.addEventListener("click", () => {
        if (!canClick) return;
        const idx = Number(btn.getAttribute("data-die-idx"));
        if (using && Mayhem.clickDie(idx)) return;
        window.SoundFX.hold(!g.held[idx]);
        send({
          type: "game_action",
          action: { type: "toggle_hold", payload: { index: idx } },
        });
      });
    });

    if (!modern) return;
    showTable(g, g.dice.map((val, i) => g.rollsLeft > 0 && suggestSet.has(i)));
    if (!canClick) table.hover(-1);
  }

  // ==================== TENSION: RACE STRIP ====================
  function renderRaceStrip(g) {
    const strip = $("race-strip");
    if (!strip) return;
    const top = Math.max(1, ...g.players.map((p) => p.total));
    const leaderTotal = Math.max(...g.players.map((p) => p.total));
    const leaders = g.players.filter((p) => p.total === leaderTotal);

    const key = g.players.map((p) => p.id).join("|");
    if (strip.dataset.key !== key) {
      strip.dataset.key = key;
      strip.innerHTML = g.players
        .map(
          (p) => `
        <div class="race-row" data-pid="${escapeHTML(p.id)}">
          <span class="race-name"></span>
          <div class="race-track"><div class="race-fill"></div></div>
          <span class="race-total"></span>
          <span class="race-gap"></span>
        </div>`
        )
        .join("");
    }

    g.players.forEach((p) => {
      const row = strip.querySelector(`[data-pid="${CSS.escape(p.id)}"]`);
      if (!row) return;
      const isLeader = p.total === leaderTotal && leaderTotal > 0;
      const me = p.id === room.myId;
      const active = g.phase === "playing" && p.id === g.currentPlayerId;
      row.classList.toggle("leader", isLeader);
      row.classList.toggle("me", me);
      row.classList.toggle("active", active);

      row.querySelector(".race-name").textContent = `${p.name}${me ? " (나)" : ""}`;
      row.querySelector(".race-fill").style.width = `${Math.round((p.total / top) * 100)}%`;
      row.querySelector(".race-total").textContent = String(p.total);

      const gapEl = row.querySelector(".race-gap");
      const gap = leaderTotal - p.total;
      gapEl.className = "race-gap";
      if (g.players.length < 2) {
        gapEl.textContent = "";
      } else if (gap === 0) {
        gapEl.textContent = leaders.length > 1 ? "동점" : leaderTotal > 0 ? "1위" : "";
      } else {
        gapEl.textContent = `-${gap}`;
      }
    });
  }

  function renderScoreboard(g) {
    const upper = g.categories.filter((c) => c.section === "upper");
    const lower = g.categories.filter((c) => c.section === "lower");
    const bestCat = g.isMyTurn && g.tip && room.showTips ? g.tip.bestCategory : "";

    const headerCols = g.players
      .map((p, i) => {
        const active = g.phase === "playing" && p.id === g.currentPlayerId;
        const me = p.id === room.myId;
        return `<th class="${active ? "active-col" : ""}">${p.isBot ? `<span class="bot-mark">🤖 </span>` : ""}${escapeHTML(p.name)}${me ? " (나)" : ""}${g.mayhem ? Mayhem.slots(i) : ""}</th>`;
      })
      .join("");

    function renderCatRow(cat) {
      const cells = g.players
        .map((p) => {
          const isActiveCol = g.phase === "playing" && p.id === g.currentPlayerId;
          const val = p.scores[cat.id];
          const isLast = g.lastScore && g.lastScore.playerId === p.id && g.lastScore.category === cat.id;

          if (val !== null && val !== undefined) {
            return `<td class="score-cell filled ${val === 0 ? "zero" : ""} ${isActiveCol ? "active-col" : ""} ${isLast ? "last-scored" : ""}">${val}</td>`;
          }

          if (isActiveCol && g.hasRolled && isRevealing()) {
            return `<td class="score-cell active-col"><span class="muted pending-dots">…</span></td>`;
          }

          if (isActiveCol && g.isMyTurn && g.hasRolled && g.potentialScores && cat.id in g.potentialScores) {
            const pot = g.potentialScores[cat.id];
            const box = g.mayhem?.boxes?.[cat.id];
            const why = box?.parts ? Mayhem.reasons(box.parts) : "";
            const isRec = cat.id === bestCat;
            const isConfirming = pendingZeroCat === cat.id && pot === 0;
            const cls = ["score-pick-btn"];
            if (pot === 0) cls.push("zero");
            if (why) cls.push("boosted");
            if (isRec) cls.push("recommended");
            if (isConfirming) cls.push("confirming");
            return `<td class="score-cell active-col">
              <button type="button" class="${cls.join(" ")}" data-score-cat="${escapeHTML(cat.id)}" data-score-val="${pot}" title="${escapeHTML(why || cat.rule)}">
                ${isConfirming ? (g.players.length > 5 ? "확정" : "0점 확정") : pot}${(g.yachtBonusDue || box?.yacht) && !isConfirming ? `<span class="yb-plus">+${g.yachtBonusPoints}</span>` : ""}
                ${isRec && !isConfirming ? `<span class="rec-dot">추천</span>` : ""}
              </button>
            </td>`;
          }

          return `<td class="score-cell ${isActiveCol ? "active-col" : ""}"><span class="muted">-</span></td>`;
        })
        .join("");

      return `
        <tr>
          <td class="cat-col">
            <span class="cat-name">${escapeHTML(cat.label)}</span>
            <span class="cat-rule">${escapeHTML(cat.rule)}</span>
          </td>
          ${cells}
        </tr>`;
    }

    const hasBonus = g.upperBonusTarget > 0;
    const upperSubCells = g.players
      .map((p, i) => {
        const target = g.mayhem ? g.mayhem.seats[i].upperTarget : g.upperBonusTarget;
        if (!hasBonus) {
          return `<td>${p.upperSubtotal}</td>`;
        }
        const pct = Math.min(100, Math.round((p.upperSubtotal / target) * 100));
        return `<td>
          ${p.upperSubtotal} / ${target}
          <div class="bonus-bar-wrap"><div class="bonus-bar-fill" style="width:${pct}%"></div></div>
        </td>`;
      })
      .join("");

    const bonusCells = g.players
      .map((p) => `<td>${p.upperBonus > 0 ? `🎁 +${p.upperBonus}` : "0"}</td>`)
      .join("");

    const bonusRow = hasBonus
      ? `<tr class="summary-row">
            <td class="cat-col">상단 보너스 (+${g.upperBonusPoints})</td>
            ${bonusCells}
          </tr>`
      : "";

    // Extra yachts: +50 each once the Yacht box holds 50.
    const yachtBonusRow = !g.yachtBonusPoints ? "" : `<tr class="summary-row">
            <td class="cat-col">요트 보너스 <span class="cat-rule">Yacht 50점 뒤 요트마다 +${g.yachtBonusPoints}</span></td>
            ${g.players.map((p) => `<td>${p.yachtBonus > 0 ? `🎉 +${p.yachtBonus}` : "0"}</td>`).join("")}
          </tr>`;

    // Points of cards that belong to no box.
    const augmentRow = !g.mayhem ? "" : `<tr class="summary-row">
            <td class="cat-col">증강 점수</td>
            ${g.players.map((p) => `<td>${p.augmentPoints > 0 ? `+${p.augmentPoints}` : p.augmentPoints || 0}</td>`).join("")}
          </tr>`;

    const totalCells = g.players.map((p) => `<td>${p.total}</td>`).join("");

    const html = `
      <table class="score-table">
        <thead>
          <tr>
            <th class="cat-col">족보</th>
            ${headerCols}
          </tr>
        </thead>
        <tbody>
          ${upper.map(renderCatRow).join("")}
          <tr class="summary-row">
            <td class="cat-col">상단 합계</td>
            ${upperSubCells}
          </tr>
          ${bonusRow}
          ${lower.map(renderCatRow).join("")}
          ${yachtBonusRow}
          ${augmentRow}
          <tr class="total-row">
            <td class="cat-col">총점</td>
            ${totalCells}
          </tr>
        </tbody>
      </table>`;

    const wrap = $("scoreboard-wrap");
    wrap.innerHTML = html;

    wrap.querySelectorAll("[data-score-cat]").forEach((btn) => {
      btn.addEventListener("click", () => {
        const cat = btn.getAttribute("data-score-cat");
        const val = Number(btn.getAttribute("data-score-val"));
        if (val === 0 && pendingZeroCat !== cat) {
          pendingZeroCat = cat;
          renderGame();
          return;
        }
        pendingZeroCat = null;
        send({
          type: "game_action",
          action: { type: "score", payload: { category: cat } },
        });
      });
    });
  }

  document.addEventListener("DOMContentLoaded", () => {
    $("btn-roll").addEventListener("click", () => {
      send({ type: "game_action", action: { type: "roll" } });
    });
    $("btn-cancel-zero").addEventListener("click", () => {
      pendingZeroCat = null;
      if (room) renderGame();
    });

    renderLook();
    $("btn-yacht-look").addEventListener("click", () => {
      modern = !modern;
      window.Dice3D.look.set(modern);
      renderLook();
      stopRollAnim(); // dice on their way are down at once
      Object.values(tables).forEach((t) => t && t.clear());
      if (room) renderGame();
    });
    $("dice-tray").addEventListener("pointerover", (e) => {
      const die = e.target.closest(".die-btn:not(:disabled)");
      if (table) table.hover(die ? Number(die.dataset.dieIdx) : -1);
    });
    $("dice-tray").addEventListener("pointerleave", () => {
      if (table) table.hover(-1);
    });

    // Keyboard shortcuts (Space = roll, 1-5 = hold dice).
    document.addEventListener("keydown", (e) => {
      if (!room || room.status !== "playing" || room.gameId !== "yacht" || !room.game || !room.game.isMyTurn) return;
      const tag = (e.target && e.target.tagName) || "";
      if (tag === "INPUT" || tag === "TEXTAREA" || tag === "SELECT") return;
      if (!$("modal-tutorial").classList.contains("hidden") || !$("modal-rules").classList.contains("hidden")) return;
      if (W().isConfirmOpen()) return;
      if (isRevealing()) return;

      if (e.code === "Space") {
        e.preventDefault();
        if (!$("btn-roll").disabled) $("btn-roll").click();
      } else if (e.key >= "1" && Number(e.key) <= room.game.dice.length) {
        const idx = Number(e.key) - 1;
        if (room.game.mayhem && Mayhem.clickDie(idx)) return;
        if (room.game.hasRolled && room.game.rollsLeft > 0) {
          window.SoundFX.hold(!room.game.held[idx]);
          send({
            type: "game_action",
            action: { type: "toggle_hold", payload: { index: idx } },
          });
        }
      }
    });
  });

  window.YachtTable = { redraw: () => room && renderGame() };

  window.GameRegistry.register({
    id: "yacht",
    renderLobby: Mayhem.renderLobby,
    peopleOnly: Mayhem.isOn,
    resultNote: Mayhem.resultNote,
    // Lobby badge (original art, not the publisher's).
    icon: `<rect width="40" height="40" rx="10" fill="#1f7a5a"/>
      <rect x="9" y="9" width="22" height="22" rx="5" fill="#fff"/>
      <g fill="#1f7a5a"><circle cx="14.5" cy="14.5" r="2.4"/><circle cx="25.5" cy="14.5" r="2.4"/>
      <circle cx="20" cy="20" r="2.4"/><circle cx="14.5" cy="25.5" r="2.4"/><circle cx="25.5" cy="25.5" r="2.4"/></g>`,
    view: "game",
    prefix: "game",
    render,
    reset,
    handleEvent,
    rulesModal: "modal-rules",
    openTutorial: () => window.Tutorial.open(),
    brief: {
      lines: [
        "주사위 5개를 **최대 3번** 굴려 점수표 한 칸을 채웁니다. 마음에 드는 눈은 고정하고 나머지만 다시 굴려요.",
        "차례마다 **반드시 한 칸**을 채우고, 한 번 채운 칸은 다시 못 씁니다. 맞는 칸이 없으면 0점을 적어요.",
        "12칸을 모두 채우면 끝! **합계가 가장 높은 사람**이 이깁니다.",
      ],
      pic: () => {
        const G = window.Guide;
        return G.row(...[6, 6, 6, 2, 4].map((f) => `<span class="die-btn bd-die ${f === 6 ? "held" : ""}">${W().renderDiePips(f)}</span>`)) + G.cap("6을 고정하고 나머지를 다시 굴려 **Sixes 칸**에 기록");
      },
    },
    options: { ruleset: true },
  });
})();
