// 미끄럼 로봇 (Sliding Robots) lobby options & board UI.
(function () {
  const $ = (id) => document.getElementById(id);
  const W = () => window.WBG;
  const esc = (s) => W().escapeHTML(s);
  const sendAction = (type, payload) => W().send({ type: "game_action", action: { type, payload: payload || {} } });

  const SIZE = 16;
  const COLORS = ["#e5484d", "#30a46c", "#3e63dd", "#f5c518", "#f2f2ee"];
  const COLOR_NAMES = ["빨강", "초록", "파랑", "노랑", "흰색"];
  const SHAPES = ["●", "▲", "■", "★", "🌀"];
  const ARROWS = ["↑", "→", "↓", "←"];
  const DIR_KEYS = { ArrowUp: 0, ArrowRight: 1, ArrowDown: 2, ArrowLeft: 3, w: 0, d: 1, s: 2, a: 3, W: 0, D: 1, S: 2, A: 3 };
  const STEP_MS = 32;

  let selected = 0;
  let boardKey = "";
  let shownPos = null; // robot cells currently drawn
  let movesSeen = -1;
  let moveKey = "";
  let replayKey = "";
  let anim = null;
  let lastRoom = null;
  let keysBound = false;
  let bidN = 8; // classic: the count on the declare stepper
  let bidRound = -1;

  const cellXY = (c) => [c % SIZE, Math.floor(c / SIZE)];
  // One chip for the goal: the colored shape is the target cell and, by the
  // rules, also the robot that has to reach it, so nothing else is said.
  // The wildcard target is a rainbow disc (an emoji cannot be tinted).
  const sym = (t) => (t.color < 0 ? '<i class="rb-wild"></i>' : SHAPES[t.symbol]);
  const targetChip = (t) =>
    t.color < 0
      ? `<span class="rb-goal">${sym(t)} 아무 로봇이나</span>`
      : `<span class="rb-goal" style="color:${COLORS[t.color]}">${COLOR_NAMES[t.color]} ${SHAPES[t.symbol]}</span>`;
  const tColor = (t) => (t.color < 0 ? "#ffffff" : COLORS[t.color]);

  // ==================== LOBBY ====================
  function currentOpts(room) {
    const o = room.gameOptions || {};
    return {
      rounds: o.rounds || 8,
      countdown: o.countdown || 60,
      thinkLimit: o.thinkLimit === undefined ? 300 : o.thinkLimit,
      diagonals: !!o.diagonals,
      white: o.white === undefined ? true : !!o.white,
      classic: !!o.classic,
    };
  }

  function renderLobby(room) {
    const wrap = $("lobby-robots-options");
    if (!wrap) return;
    const show = room.gameId === "robots";
    wrap.classList.toggle("hidden", !show);
    if (!show) return;
    const isHost = room.hostId === room.myId;
    const opts = currentOpts(room);
    const dis = isHost ? "" : "disabled";
    const sel = (id, values, cur) =>
      `<select id="${id}" ${dis}>${values.map(([v, l]) => `<option value="${v}" ${cur === v ? "selected" : ""}>${l}</option>`).join("")}</select>`;
    wrap.innerHTML = `
      <div class="tabula-lobby-head">
        <strong>🤖 미끄럼 로봇 설정</strong>
        <span class="tabula-balance">${room.players.length <= 1 ? "혼자 하기: 최단 수와 비교해 점수" : "여럿이 하기: 가장 적은 수가 칩 획득"}</span>
      </div>
      <div class="tabula-rule-grid">
        <label>방식 ${sel("rb-mode", [["easy", "이지 — 각자 판에서 움직여 보고 제출"], ["classic", "클래식 — 수만 선언, 적은 사람부터 시연"]], opts.classic ? "classic" : "easy")}</label>
        <label>목표 수 ${sel("rb-rounds", [[5, "5개"], [8, "8개"], [12, "12개"], [17, "17개 (전부)"]], opts.rounds)}</label>
        <label>첫 ${opts.classic ? "선언" : "제출"} 후 ${sel("rb-countdown", [[30, "30초"], [60, "60초"], [90, "90초"], [120, "120초"]], opts.countdown)}</label>
        <label>최대 고민 시간 ${sel("rb-think", [[0, "무제한"], [180, "3분"], [300, "5분"], [600, "10분"]], opts.thinkLimit)}</label>
      </div>
      <div class="rb-toggles">
        <label><input type="checkbox" id="rb-diagonals" ${opts.diagonals ? "checked" : ""} ${dis} />
          <span><b>대각선 벽</b> — 같은 색 로봇은 통과, 다른 색은 90°로 꺾여 계속 미끄러짐</span></label>
        <label><input type="checkbox" id="rb-white" ${opts.white ? "checked" : ""} ${dis} />
          <span><b>흰색 로봇</b> — 목표가 없는 다섯 번째 로봇 (길을 막거나 받쳐 주는 용도). 끄면 로봇 4대</span></label>
      </div>`;
    if (!isHost) return;
    const send = () => W().send({ type: "update_settings", gameOptions: opts });
    [
      ["rb-rounds", "rounds"],
      ["rb-countdown", "countdown"],
      ["rb-think", "thinkLimit"],
    ].forEach(([id, key]) =>
      $(id).addEventListener("change", (e) => {
        opts[key] = Number(e.target.value);
        send();
      })
    );
    $("rb-mode").addEventListener("change", (e) => {
      opts.classic = e.target.value === "classic";
      send();
    });
    $("rb-diagonals").addEventListener("change", (e) => {
      opts.diagonals = e.target.checked;
      send();
    });
    $("rb-white").addEventListener("change", (e) => {
      opts.white = e.target.checked;
      send();
    });
  }

  // ==================== BOARD ====================
  function buildBoard(g) {
    const b = g.board;
    b.wallE = b.wallE || [];
    b.wallS = b.wallS || [];
    b.diags = b.diags || [];
    const key = JSON.stringify([b.wallE, b.wallS, b.diags, b.targets.map((t) => t.cell)]);
    if (key === boardKey && $("rb-robots")) return;
    boardKey = key;
    shownPos = null;
    // Layers on a fixed 16×16 coordinate system: the grid lines are the board
    // background, and every piece is absolutely placed at x·6.25%, y·6.25%,
    // so nothing inside a cell can change its size.
    const pct = (n) => `${n * 6.25}%`;
    const at = (c) => {
      const [x, y] = cellXY(c);
      return `left:${pct(x)};top:${pct(y)}`;
    };
    const inCenter = (c) => {
      const [x, y] = cellXY(c);
      return (x === 7 || x === 8) && (y === 7 || y === 8);
    };
    let walls = "";
    b.wallE.forEach((c) => {
      if (inCenter(c) && inCenter(c + 1)) return;
      const [x, y] = cellXY(c);
      walls += `<i class="rb-wall v" style="left:${pct(x + 1)};top:${pct(y)}"></i>`;
    });
    b.wallS.forEach((c) => {
      if (inCenter(c) && inCenter(c + SIZE)) return;
      const [x, y] = cellXY(c);
      walls += `<i class="rb-wall h" style="left:${pct(x)};top:${pct(y + 1)}"></i>`;
    });
    let items = "";
    b.diags.forEach((d) => {
      items += `<i class="rb-diag ${d.kind === 1 ? "slash" : "back"}" style="${at(d.cell)};--dc:${COLORS[d.color]}"></i>`;
    });
    b.targets.forEach((t, i) => {
      items += `<span class="rb-target ${t.color < 0 ? "wild" : ""}" data-target="${i}" style="${at(t.cell)};--tc:${tColor(t)}"><b>${sym(t)}</b></span>`;
    });
    $("rb-board").innerHTML = `
      <div class="rb-center"></div>
      <div class="rb-layer">${items}</div>
      <div class="rb-layer">${walls}</div>
      <div class="rb-center-chip" id="rb-center-chip"></div>
      <div id="rb-robots" class="rb-robots"></div>`;
  }

  function placeRobot(el, cell) {
    const [x, y] = cellXY(cell);
    el.style.transform = `translate(${x * 100}%, ${y * 100}%)`;
  }

  function drawRobots(pos, active) {
    const box = $("rb-robots");
    if (!box) return;
    if (box.children.length !== pos.length) {
      box.innerHTML = pos
        .map((_, r) => `<div class="rb-robot" data-robot="${r}" style="--rc:${COLORS[r]}"><span>${r + 1}</span></div>`)
        .join("");
    }
    [...box.children].forEach((el, r) => {
      el.classList.toggle("selected", active && r === selected);
      if (!anim || anim.robot !== r) placeRobot(el, pos[r]);
    });
  }

  function stopAnim() {
    if (anim) {
      clearTimeout(anim.timer);
      anim = null;
    }
  }

  // Animate [robot, cells[]] steps one cell at a time.
  function animate(steps, base, active, done) {
    stopAnim();
    const pos = base.slice();
    shownPos = pos;
    drawRobots(pos, active);
    const box = $("rb-robots");
    let i = 0;
    let j = 0;
    const tick = () => {
      while (i < steps.length && j >= steps[i][1].length) {
        i++;
        j = 0;
      }
      if (i >= steps.length) {
        anim = null;
        if (done) done();
        return;
      }
      const [r, cells] = steps[i];
      pos[r] = cells[j++];
      anim = { robot: r, timer: 0 };
      const el = box && box.children[r];
      if (el) placeRobot(el, pos[r]);
      anim.timer = setTimeout(tick, j >= cells.length ? STEP_MS * 6 : STEP_MS);
    };
    tick();
  }

  // ==================== RENDER ====================
  function render(room) {
    lastRoom = room;
    const g = room.game;
    if (!g || !g.board) return;
    g.myMoves = g.myMoves || [];
    g.players.forEach((p) => (p.chips = p.chips || []));
    bindInput();
    buildBoard(g);
    const me = g.mySeat >= 0;
    // Easy: my own copy while solving. Classic: nobody moves until the
    // demonstration, which everyone watches on the shared board.
    const thinking = g.phase === "think" || g.phase === "count";
    const solving = me && !g.classic && thinking;
    const verifying = g.phase === "verify" && g.verifier >= 0;
    const amVerifier = verifying && g.verifier === g.mySeat;
    g.verifyMoves = g.verifyMoves || [];
    const t = g.board.targets[g.target];
    if (selected >= g.robots.length) selected = 0;

    W().updateTimerBadge();
    $("rb-room-badge").textContent = `방 ${room.code}`;
    $("rb-spectator-badge").classList.toggle("hidden", me);
    const phaseText = {
      think: g.solo ? "🧩 풀이 중" : "🧩 각자 풀이 중",
      count: "⏳ 카운트다운",
      verify: "🧪 검증",
      reveal: "📣 결과",
      done: "🏁 게임 종료",
    }[g.phase];
    $("rb-phase-badge").textContent = `${g.round}/${g.total} · ${phaseText || ""}`;

    document.querySelectorAll("#rb-board .rb-target").forEach((el) => {
      const i = Number(el.dataset.target);
      el.classList.toggle("current", i === g.target && !g.finished);
      el.classList.toggle("won", g.players.some((p) => p.chips.includes(i)));
    });
    $("rb-center-chip").innerHTML = g.finished ? "🏁" : `<span style="color:${tColor(t)}">${sym(t)}</span>`;

    let banner;
    if (g.finished) banner = "게임이 끝났습니다.";
    else if (g.phase === "reveal") banner = esc(revealText(g));
    else if (verifying) {
      const v = g.players[g.verifier];
      banner = `🧪 ${amVerifier ? "내" : `${esc(v ? v.name : "?")}님`} 검증 · ${targetChip(t)} · ${g.verifyMoves.length} / ${g.verifyBid}수`;
    } else if (g.classic && me) banner = `🎯 목표 ${targetChip(t)} · 머릿속으로 풀고 수를 선언하세요`;
    else if (!me) banner = `🎯 목표 ${targetChip(t)} · 관전 중`;
    else if (g.reached) banner = `✅ 도착! ${g.myMoves.length}수 — 제출하거나 더 짧은 길을 찾아보세요`;
    else banner = `🎯 목표 ${targetChip(t)} · 지금 ${(g.myMoves || []).length}수`;
    $("rb-banner-text").innerHTML = banner;

    // Robots: my own copy while solving (easy), the shared demonstration
    // (classic), otherwise the public set (the reveal replays the winning
    // line from the round start).
    const live = solving
      ? { pos: g.myPos, n: g.myMoves.length, path: g.lastPath, robot: g.lastRobot, active: true }
      : verifying
        ? { pos: g.verifyPos, n: g.verifyMoves.length, path: g.verifyLastPath, robot: g.verifyLastRobot, active: amVerifier }
        : null;
    const pos = live ? live.pos : g.robots;
    const mk = `${g.round}:${solving ? "solve" : verifying ? `verify${g.verifier}` : g.phase}`;
    if (live) {
      const n = live.n;
      if (mk === moveKey && n === movesSeen + 1 && live.path && live.path.length && shownPos) {
        animate([[live.robot, live.path]], shownPos.slice(), live.active, () => drawRobots(live.pos, live.active));
      } else if (!anim) {
        shownPos = pos.slice();
        drawRobots(pos, live.active);
      } else if (mk !== moveKey || n !== movesSeen) {
        stopAnim();
        shownPos = pos.slice();
        drawRobots(pos, live.active);
      }
      movesSeen = n;
    } else if (g.phase === "reveal" && g.reveal) {
      const rk = `${g.round}:${JSON.stringify(g.reveal.moves || g.reveal.parMoves || [])}`;
      if (rk !== replayKey) {
        replayKey = rk;
        playReveal(g);
      } else if (!anim) {
        drawRobots(shownPos || pos, false);
      }
      movesSeen = -1;
    } else {
      stopAnim();
      shownPos = pos.slice();
      drawRobots(pos, false);
      movesSeen = -1;
    }
    moveKey = mk;

    renderControls(g, solving, amVerifier);
    renderPlayers(g);
    $("rb-log").innerHTML = (g.log || [])
      .slice()
      .reverse()
      .map((l) => `<div class="tb-log-item">${esc(l)}</div>`)
      .join("");
    renderResult(g);
  }

  function revealText(g) {
    const rv = g.reveal;
    if (!rv) return "";
    if (g.solo) {
      if (rv.gaveUp) return `🏳️ 최단 ${rv.par}수 풀이를 보여 드립니다`;
      return `✅ ${rv.count}수 (최단 ${rv.par}수) — +${rv.points}점`;
    }
    const par = rv.par ? ` 최단은 ${rv.par}수였어요.` : "";
    if (rv.void) return `🌫️ 아무도 풀지 못해 넘어갑니다.${par}`;
    const w = g.players[rv.winner];
    return `🏆 ${w ? w.name : "?"}님 ${rv.count}수로 칩 획득!${par}`;
  }

  function playReveal(g) {
    const rv = g.reveal;
    const moves = rv.gaveUp ? rv.parMoves : rv.moves;
    const paths = rv.gaveUp ? rv.parPaths : rv.paths;
    if (!moves || !paths || !moves.length) {
      stopAnim();
      shownPos = rv.start.slice();
      drawRobots(shownPos, false);
      return;
    }
    animate(
      moves.map((m, i) => [m.robot, paths[i] || []]),
      rv.start,
      false,
      null
    );
  }

  // The shortest line as robot chips and arrows, with a button that plays it
  // on the board from the round start and then puts the robots back.
  function parLine(g) {
    const rv = g.reveal;
    if (g.phase !== "reveal" || !rv || !rv.parMoves || !rv.parMoves.length) return "";
    const steps = rv.parMoves
      .map((m) => `<span class="rb-step"><i style="--rc:${COLORS[m.robot]}">${m.robot + 1}</i>${ARROWS[m.dir]}</span>`)
      .join("");
    return `<div class="rb-par"><span class="muted small">최단 ${rv.parMoves.length}수</span>${steps}
      <button type="button" class="btn btn-xs btn-ghost" id="rb-show-par">▶ 최단 풀이 보기</button></div>`;
  }

  function showPar(g) {
    const rv = g.reveal;
    if (!rv || !rv.parMoves || !rv.parPaths) return;
    const round = g.round;
    animate(
      rv.parMoves.map((m, i) => [m.robot, rv.parPaths[i] || []]),
      rv.start,
      false,
      () =>
        setTimeout(() => {
          const now = lastRoom && lastRoom.game;
          if (!anim && now && now.round === round && now.phase === "reveal") {
            shownPos = now.robots.slice();
            drawRobots(shownPos, false);
          }
        }, 1200)
    );
  }

  function renderControls(g, solving, amVerifier) {
    const el = $("rb-controls");
    const par = parLine(g);
    if (g.finished || g.mySeat < 0) {
      el.innerHTML = par;
      const b = $("rb-show-par");
      if (b) b.addEventListener("click", () => showPar(g));
      return;
    }
    const declaring = g.classic && (g.phase === "think" || g.phase === "count");
    if (g.round !== bidRound) {
      bidRound = g.round;
      bidN = 8;
    }
    if (g.myBest && bidN >= g.myBest) bidN = g.myBest - 1;
    bidN = Math.max(1, Math.min(40, bidN));
    let readyLabel = "";
    if (g.phase === "verify") readyLabel = amVerifier ? "🏳️ 검증 포기" : "";
    else if (g.phase === "think") readyLabel = g.solo ? "🏳️ 포기하고 답 보기" : g.myReady ? "포기 취소" : "🏳️ 포기 (모두 포기하면 넘어감)";
    else if (g.phase === "count") readyLabel = g.myReady ? "계속 기다리기" : "⏭ 그만 기다리기 (모두 누르면 결과)";
    else if (g.phase === "reveal") readyLabel = g.myReady ? "다른 사람 기다리는 중..." : g.solo ? "▶ 다음 목표" : "▶ 다음 (모두 누르면 진행)";
    const robots = g.robots.length;
    const canBid = !g.myBest || g.myBest > 1;
    el.innerHTML = `
      ${
        declaring
          ? `<div class="rb-row rb-bid">
              <button type="button" class="btn btn-sm btn-secondary" id="rb-bid-dec" ${bidN <= 1 ? "disabled" : ""}>−</button>
              <b id="rb-bid-n">${bidN}</b>
              <button type="button" class="btn btn-sm btn-secondary" id="rb-bid-inc" ${(g.myBest && bidN >= g.myBest - 1) || bidN >= 40 ? "disabled" : ""}>+</button>
              <button type="button" class="btn btn-sm btn-primary" id="rb-bid" ${canBid ? "" : "disabled"}>📣 ${bidN}수 선언</button>
            </div>
            <p class="muted small" style="margin:0">${g.myBest ? `내 선언: ${g.myBest}수 — 더 적은 수로만 다시 선언할 수 있어요. ` : ""}로봇은 검증 때만 움직입니다. 선언이 가장 적은 사람부터 공개 판에서 시연하고, 실패하면 무효예요.</p>`
          : ""
      }
      ${
        solving || amVerifier
          ? `<div class="rb-row">
              <div class="rb-pick">${Array.from(
                { length: robots },
                (_, r) =>
                  `<button type="button" class="rb-pick-btn ${r === selected ? "on" : ""}" data-pick="${r}" style="--rc:${COLORS[r]}" title="${COLOR_NAMES[r]} (${r + 1})">${r + 1}</button>`
              ).join("")}</div>
              <div class="rb-pad">
                <button type="button" class="btn btn-sm btn-secondary up" data-dir="0">▲</button>
                <button type="button" class="btn btn-sm btn-secondary left" data-dir="3">◀</button>
                <button type="button" class="btn btn-sm btn-secondary down" data-dir="2">▼</button>
                <button type="button" class="btn btn-sm btn-secondary right" data-dir="1">▶</button>
              </div>
            </div>
            ${amVerifier ? `<p class="muted small" style="margin:0">되돌리기 없음 · ${g.verifyBid}수 안에 도착해야 성공 (지금 ${g.verifyMoves.length}수)</p>` : ""}
            ${solving ? `<div class="rb-row">
              <button type="button" class="btn btn-sm btn-ghost" id="rb-undo" ${g.myMoves.length ? "" : "disabled"}>↶ 되돌리기</button>
              <button type="button" class="btn btn-sm btn-ghost" id="rb-reset" ${g.myMoves.length ? "" : "disabled"}>⟲ 처음부터</button>
              <button type="button" class="btn btn-sm btn-primary" id="rb-submit" ${g.reached && (!g.myBest || g.myMoves.length < g.myBest) ? "" : "disabled"}>📨 ${g.myMoves.length}수 제출</button>
            </div>
            ${g.myBest ? `<p class="muted small" style="margin:0">내 제출: ${g.myBest}수 — 더 적은 수로만 다시 낼 수 있어요</p>` : ""}` : ""}`
          : ""
      }
      ${par}
      ${readyLabel ? `<div class="rb-row"><button type="button" class="btn btn-sm ${g.myReady ? "btn-ghost" : "btn-secondary"}" id="rb-ready">${readyLabel}</button></div>` : ""}
      ${solving ? `<p class="muted small" style="margin:0">로봇을 누르거나 숫자키로 고르고, 방향키·WASD·버튼·밀기(스와이프)로 움직입니다. 로봇과 같은 줄의 칸을 눌러도 그쪽으로 갑니다. Backspace 되돌리기, Enter 제출.</p>` : ""}`;
    el.querySelectorAll("[data-pick]").forEach((b) =>
      b.addEventListener("click", () => {
        selected = Number(b.dataset.pick);
        render(lastRoom);
      })
    );
    el.querySelectorAll("[data-dir]").forEach((b) => b.addEventListener("click", () => move(Number(b.dataset.dir))));
    const on = (id, fn) => $(id) && $(id).addEventListener("click", fn);
    on("rb-undo", () => sendAction("undo"));
    on("rb-reset", () => sendAction("reset"));
    on("rb-submit", () => sendAction("submit"));
    on("rb-ready", () => sendAction("ready"));
    on("rb-show-par", () => showPar(g));
    on("rb-bid-dec", () => {
      bidN--;
      render(lastRoom);
    });
    on("rb-bid-inc", () => {
      bidN++;
      render(lastRoom);
    });
    on("rb-bid", () => sendAction("bid", { count: bidN }));
  }

  function renderPlayers(g) {
    $("rb-players").innerHTML = g.players
      .map((p) => {
        const chips = p.chips
          .map((i) => {
            const t = g.board.targets[i];
            return `<span style="color:${tColor(t)}">${sym(t)}</span>`;
          })
          .join("");
        const status = [];
        if (g.solo) status.push(`${p.score}점`);
        if (g.phase === "verify" && p.seat === g.verifier) status.push(`🧪 ${p.best}수 검증 중`);
        else if (p.best && !g.finished) status.push(g.classic ? `📣 ${p.best}수` : `✋ ${p.best}수`);
        if (p.ready && !g.finished) status.push(g.phase === "think" ? "🏳️ 포기" : "✔");
        return `<div class="rb-player ${p.seat === g.mySeat ? "me" : ""} ${p.leader ? "leader" : ""}">
          <strong>${esc(p.name)}${p.seat === g.mySeat ? " (나)" : ""}</strong>
          <span class="rb-chips">${chips || '<span class="muted small">칩 없음</span>'}</span>
          <span class="muted small">${status.join(" · ")}</span>
        </div>`;
      })
      .join("");
  }

  function renderResult(g) {
    const board = $("rb-board");
    if (!g.finished) {
      delete board.dataset.resultShown;
      return;
    }
    if (board.dataset.resultShown) return;
    board.dataset.resultShown = "1";
    W().renderResultModal({
      standings: (g.standings || []).map((s) => ({ ...s, scoreLabel: g.solo ? `${s.score}점` : `칩 ${s.score}개` })),
    });
    if (g.solo) {
      $("result-title").textContent = "🤖 혼자 하기 끝!";
      $("result-subtitle").textContent = `최대 ${g.total * 3}점 중`;
    }
  }

  // ==================== INPUT ====================
  function canMove() {
    const g = lastRoom && lastRoom.game;
    if (!g || g.mySeat < 0 || lastRoom.status !== "playing") return false;
    if (g.phase === "verify") return g.verifier === g.mySeat;
    return !g.classic && (g.phase === "think" || g.phase === "count");
  }

  // Where the robots I am moving stand now.
  function livePos(g) {
    return g.phase === "verify" ? g.verifyPos : g.myPos;
  }

  function move(dir) {
    if (!canMove() || anim) return;
    sendAction("move", { robot: selected, dir });
  }

  function viewActive() {
    const v = $("view-robots");
    return v && !v.classList.contains("hidden");
  }

  function bindInput() {
    if (keysBound) return;
    keysBound = true;
    document.addEventListener("keydown", (e) => {
      if (!viewActive() || !canMove()) return;
      const tag = (e.target && e.target.tagName) || "";
      if (tag === "INPUT" || tag === "TEXTAREA" || tag === "SELECT") return;
      const g = lastRoom.game;
      if (/^[1-5]$/.test(e.key) && Number(e.key) <= g.robots.length) {
        selected = Number(e.key) - 1;
        render(lastRoom);
        e.preventDefault();
      } else if (e.key in DIR_KEYS) {
        move(DIR_KEYS[e.key]);
        e.preventDefault();
      } else if (!g.classic && (e.key === "Backspace" || (e.key === "z" && (e.ctrlKey || e.metaKey)))) {
        sendAction("undo");
        e.preventDefault();
      } else if (e.key === "Enter" && !g.classic && g.reached) {
        sendAction("submit");
        e.preventDefault();
      }
    });
    const board = $("rb-board");
    let swiped = false;
    board.addEventListener("click", (e) => {
      if (swiped) {
        swiped = false;
        return;
      }
      if (!canMove()) return;
      const g = lastRoom.game;
      const robot = e.target.closest(".rb-robot");
      if (robot) {
        selected = Number(robot.dataset.robot);
        render(lastRoom);
        return;
      }
      // Which cell was clicked, from the position on the board.
      const box = board.getBoundingClientRect();
      const inner = box.width - board.clientLeft * 2;
      const cx = Math.floor(((e.clientX - box.left - board.clientLeft) / inner) * SIZE);
      const cy = Math.floor(((e.clientY - box.top - board.clientTop) / inner) * SIZE);
      if (cx < 0 || cy < 0 || cx >= SIZE || cy >= SIZE) return;
      const [rx, ry] = cellXY(livePos(g)[selected]);
      if (cx === rx && cy !== ry) move(cy < ry ? 0 : 2);
      else if (cy === ry && cx !== rx) move(cx < rx ? 3 : 1);
    });
    let touch = null;
    board.addEventListener(
      "touchstart",
      (e) => {
        if (!canMove() || e.touches.length !== 1) return;
        const t = e.touches[0];
        const robot = e.target.closest(".rb-robot");
        if (robot) {
          selected = Number(robot.dataset.robot);
          render(lastRoom);
        }
        touch = { x: t.clientX, y: t.clientY };
      },
      { passive: true }
    );
    board.addEventListener("touchmove", (e) => touch && e.preventDefault(), { passive: false });
    board.addEventListener("touchend", (e) => {
      if (!touch || !canMove()) return;
      const t = e.changedTouches[0];
      const ddx = t.clientX - touch.x;
      const ddy = t.clientY - touch.y;
      touch = null;
      if (Math.max(Math.abs(ddx), Math.abs(ddy)) < 24) return; // a tap: the click handler takes it
      swiped = true;
      setTimeout(() => (swiped = false), 400);
      if (Math.abs(ddx) > Math.abs(ddy)) move(ddx > 0 ? 1 : 3);
      else move(ddy > 0 ? 2 : 0);
    });
  }

  function reset() {
    stopAnim();
    boardKey = "";
    shownPos = null;
    movesSeen = -1;
    moveKey = "";
    replayKey = "";
    selected = 0;
    bidRound = -1;
  }

  function openRules() {
    $("modal-rules-robots").classList.remove("hidden");
  }

  window.GameRegistry.register({
    id: "robots",
    // Lobby badge (original art).
    icon: `<rect width="40" height="40" rx="10" fill="#1d2433"/>
      <path d="M6 6h28v28H6z" fill="none" stroke="#3a4560" stroke-width="1.5"/>
      <path d="M6 20h12M20 6v8" stroke="#c9d1e6" stroke-width="2.5"/>
      <circle cx="27" cy="27" r="5" fill="#e5484d"/><circle cx="13" cy="28" r="4" fill="#3e63dd"/>
      <path d="M27 21V12" stroke="#e5484d" stroke-width="2" stroke-dasharray="2 2"/>`,
    view: "robots",
    prefix: "rb",
    render,
    renderLobby,
    reset,
    openRules,
    openTutorial: openRules,
    options: { turnTimer: false, showTips: false, defaultMaxPlayers: 4 },
  });
})();
