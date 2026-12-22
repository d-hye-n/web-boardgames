// 숫자 암호 (numcode) table UI. Rendered by app.js when room.gameId === "numcode".
(function () {
  const { $, W, esc, sendAction } = window.WBGUtil;

  let lastRoom = null;
  let sel = null; // {target, index} the tile I am about to guess
  let pickNum = null;
  let selKey = "";
  let flashSeq = -1; // -1 until the first render of a game
  let flashUntil = 0;
  let slotPick = null; // where my drawn joker goes (0..row length)
  let arrangePicks = []; // opening: gap chosen for each dealt joker (null = not yet)

  const JOKER = 12;
  const numLabel = (n) => (n === JOKER ? "★" : String(n));
  const numWord = (n) => (n === JOKER ? "조커" : String(n));

  // ==================== TILES ====================
  // color 0 = black, 1 = white. num -1 = hidden from me.
  function tileHTML(t, opts = {}) {
    const cls = ["nc-tile", t.color === 0 ? "black" : "white"];
    if (t.revealed) cls.push("open");
    if (opts.mine && !t.revealed) cls.push("secret");
    if (opts.pick) cls.push("pickable");
    if (opts.sel) cls.push("sel");
    if (opts.flash) cls.push(opts.flash);
    if (opts.drawn) cls.push("drawn");
    if (t.num === JOKER) cls.push("joker");
    const face = t.num >= 0 ? numLabel(t.num) : "";
    const nots = !t.revealed && t.not && t.not.length ? `<span class="nc-not">${t.not.map((n) => `<s>${numLabel(n)}</s>`).join("")}</span>` : "";
    const data = opts.data || "";
    const tag = opts.pick ? "button" : "span";
    return `<${tag} ${opts.pick ? 'type="button"' : ""} class="${cls.join(" ")}" ${data}><b>${face}</b>${nots}</${tag}>`;
  }

  // Tip line: the likeliest numbers first, with their chances.
  function hintText(t) {
    if (!t.pct) return `가능: ${t.maybe.map(numWord).join(" · ")}`;
    const list = t.maybe.map((n, k) => [n, t.pct[k]]).sort((a, b) => b[1] - a[1]);
    const shown = list.slice(0, 5).map(([n, p]) => `${numWord(n)} ${p < 1 ? "<1" : p}%`);
    return `가능성: ${shown.join(" · ")}${list.length > 5 ? ` 외 ${list.length - 5}개` : ""}`;
  }

  // Under every row: which way the numbers grow.
  const SCALE = `<div class="nc-scale" aria-hidden="true"><span>작은 수</span><i></i><span>큰 수 ▶</span></div>`;

  // ==================== RENDER ====================
  function render(room) {
    lastRoom = room;
    const g = room.game;
    if (!g) return;
    const me = g.mySeat;
    const arranging = g.phase === "arrange";
    const myTurn = me >= 0 && g.turn === me && !g.finished && !arranging;
    const hold = g.hold || [];
    if (!arranging || arrangePicks.length !== hold.length) arrangePicks = hold.map(() => null);
    const turnName = g.players[g.turn] ? g.players[g.turn].name : "?";

    // Forget a selection that no longer points at a hidden tile.
    const key = `${g.turn}|${g.phase}|${g.players.map((p) => p.tiles.length).join(",")}`;
    if (key !== selKey) {
      selKey = key;
      if (sel) {
        const t = g.players[sel.target] && g.players[sel.target].tiles[sel.index];
        if (!t || t.revealed || !myTurn) sel = null;
      }
      pickNum = null;
    }
    if (!g.needSlot) slotPick = null;
    // Flash the last guess, but not one that was already made before I
    // opened the table.
    if (flashSeq < 0) flashSeq = g.last ? g.last.seq : 0;
    else if (g.last && g.last.seq !== flashSeq) {
      flashSeq = g.last.seq;
      flashUntil = Date.now() + 2200;
      setTimeout(() => lastRoom && render(lastRoom), 2300);
      if (window.SoundFX) g.last.correct ? window.SoundFX.score() : window.SoundFX.hold(false);
    }

    $("nc-room-badge").textContent = `방 ${room.code}`;
    $("nc-spectator-badge").classList.toggle("hidden", me >= 0);
    $("nc-phase-badge").textContent = `🂠 남은 더미 ${g.poolBlack + g.poolWhite}`;
    W().updateTimerBadge();

    let banner;
    // While arranging everyone without a joker to place sees the same line,
    // so nobody can tell who got one.
    const placing = arranging && hold.length > 0;
    if (g.finished) banner = "게임이 끝났습니다.";
    else if (placing) banner = `🃏 조커를 받았어요! 내 줄의 <b>▼</b>를 눌러 자리를 정하고 <b>배치 완료</b>를 누르세요.`;
    else if (arranging) banner = "🔢 모두 타일을 배치하는 중… 곧 시작합니다.";
    else if (!myTurn) {
      const verb = { draw: "타일을 뽑는 중", guess: "추리하는 중", decide: "더 맞힐지 고민 중", penalty: "공개할 타일을 고르는 중", place: "공개된 조커를 놓는 중" }[g.phase] || "";
      banner = `${esc(turnName)}님이 ${verb}…`;
    } else if (g.phase === "draw") banner = "🂠 더미에서 <b>검정</b>이나 <b>흰색</b> 타일을 한 장 뽑으세요.";
    else if (g.phase === "guess") banner = "🔍 상대의 숨은 타일을 누르고 숫자를 맞혀 보세요.";
    else if (g.phase === "decide" && g.needSlot)
      banner = `🎯 정답! (${g.streak}연속) 더 맞히거나, 멈추려면 내 줄에서 <b>조커를 숨길 자리(▼)</b>를 고르세요.`;
    else if (g.phase === "decide") banner = `🎯 정답! (${g.streak}연속) 더 맞히거나, 멈추고 뽑은 타일을 숨기세요.`;
    else if (g.phase === "place") banner = "😵 틀려서 뽑은 <b>조커</b>가 공개됐어요. 내 줄에서 놓을 자리(▼)를 고르세요.";
    else if (g.phase === "penalty") banner = "😵 틀렸습니다. 뽑은 타일이 없으니 <b>내 숨은 타일 하나</b>를 공개해야 해요.";
    $("nc-banner").className = "turn-banner" + (myTurn || placing ? " my-turn" : "");
    $("nc-banner-text").innerHTML = banner;

    renderTable(g, me, myTurn);
    renderControls(g, me, myTurn);
    renderSide(g, me);

    renderReview(g);
    if (g.finished) W().renderResultModal(g);
    else $("modal-result").classList.add("hidden");
  }

  function renderTable(g, me, myTurn) {
    const flashing = g.last && Date.now() < flashUntil ? g.last : null;
    const canGuess = myTurn && (g.phase === "guess" || g.phase === "decide");
    const penalty = myTurn && g.phase === "penalty";
    // Opponents first (in seat order after me), my row last.
    const n = g.players.length;
    const order = [];
    const start = me >= 0 ? me : n - 1;
    for (let k = 1; k <= n; k++) order.push((start + k) % n);

    const slotting = myTurn && g.needSlot;
    const arranging = g.phase === "arrange";
    const hold = g.hold || [];
    $("nc-table").innerHTML = order
      .map((s) => {
        const p = g.players[s];
        const mine = s === me;
        if (arranging && !mine) {
          return `<div class="nc-seat">
              <div class="nc-seat-head"><span class="nc-name">${p.isBot ? "🤖 " : ""}${esc(p.name)}</span>
              <span class="nc-left">타일 배치 중…</span></div>
              <div class="nc-row">${Array.from({ length: p.hidden }, () => `<span class="nc-tile back"><b></b></span>`).join("")}</div>
              ${SCALE}
            </div>`;
        }
        const parts = p.tiles.map((t, i) => {
          const pick = (canGuess && !mine && !p.out && !t.revealed) || (penalty && mine && !t.revealed);
          const isSel = sel && sel.target === s && sel.index === i;
          const flash = flashing && flashing.target === s && flashing.index === i ? (flashing.correct ? "hit" : "miss") : "";
          return tileHTML(t, { mine, pick, sel: isSel, flash, data: `data-seat="${s}" data-idx="${i}"` });
        });
        let tiles;
        if (mine && arranging && hold.length) {
          // Opening: placed jokers sit in their gaps (click to take back); ▼ gaps while some are left.
          const left = arrangePicks.some((k) => k === null);
          tiles = "";
          for (let k = 0; k <= parts.length; k++) {
            arrangePicks.forEach((pk, j) => {
              if (pk === k) tiles += `<button type="button" class="nc-slot on" data-unpick="${j}" title="빼기">${tileHTML(hold[j], { mine: true })}</button>`;
            });
            if (left) tiles += `<button type="button" class="nc-slot" data-agap="${k}" title="여기에 조커 넣기">▼</button>`;
            if (k < parts.length) tiles += parts[k];
          }
          const rest = hold.filter((_, j) => arrangePicks[j] === null);
          if (rest.length) tiles += `<span class="nc-drawn-wrap"><small>받은 조커</small>${rest.map((t) => tileHTML(t, { mine: true, drawn: true })).join("")}</span>`;
        } else if (mine && slotting) {
          // A ▼ gap before every tile and after the last; the chosen gap shows the joker.
          tiles = "";
          for (let k = 0; k <= parts.length; k++) {
            tiles +=
              slotPick === k
                ? `<button type="button" class="nc-slot on" data-slot="${k}" title="다른 자리 고르기">${tileHTML(g.drawn, { mine: true })}</button>`
                : `<button type="button" class="nc-slot" data-slot="${k}" title="여기에 조커 넣기">▼</button>`;
            if (k < parts.length) tiles += parts[k];
          }
        } else tiles = parts.join("");
        const showDrawn = g.drawn && s === g.turn && !g.finished && !(mine && slotting && slotPick !== null);
        const drawn = showDrawn ? `<span class="nc-drawn-wrap"><small>뽑은 타일</small>${tileHTML(g.drawn, { mine, drawn: true })}</span>` : "";
        const flag =
          flashing && flashing.target === s
            ? `<span class="nc-flash ${flashing.correct ? "hit" : "miss"}">${flashing.correct ? "✔ 정답" : `✘ ${numWord(flashing.num)} 아님`}</span>`
            : "";
        return `<div class="nc-seat ${mine ? "mine" : ""} ${s === g.turn && !g.finished && !arranging ? "turn" : ""} ${p.out ? "out" : ""}">
            <div class="nc-seat-head">
              <span class="nc-name">${p.isBot ? "🤖 " : ""}${esc(p.name)}${mine ? " (나)" : ""}</span>
              <span class="nc-left">${p.out ? "💥 탈락" : `숨은 타일 ${p.hidden}`}</span>
              ${flag}
            </div>
            <div class="nc-row">${tiles}${drawn}</div>
            ${SCALE}
          </div>`;
      })
      .join("");

    $("nc-table").querySelectorAll("[data-agap]").forEach((el) =>
      el.addEventListener("click", () => {
        const j = arrangePicks.indexOf(null);
        if (j >= 0) arrangePicks[j] = Number(el.dataset.agap);
        render(lastRoom);
      })
    );
    $("nc-table").querySelectorAll("[data-unpick]").forEach((el) =>
      el.addEventListener("click", () => {
        arrangePicks[Number(el.dataset.unpick)] = null;
        render(lastRoom);
      })
    );
    $("nc-table").querySelectorAll("[data-slot]").forEach((el) =>
      el.addEventListener("click", () => {
        const k = Number(el.dataset.slot);
        slotPick = slotPick === k ? null : k;
        render(lastRoom);
      })
    );
    $("nc-table").querySelectorAll(".nc-tile.pickable").forEach((el) => {
      el.addEventListener("click", () => {
        const s = Number(el.dataset.seat);
        const i = Number(el.dataset.idx);
        if (penalty) {
          const t = g.players[s].tiles[i];
          W()
            .askConfirm({ title: "내 타일 공개", body: `${t.color ? "흰색" : "검정"} ${numWord(t.num)} 타일을 모두에게 공개할까요?`, ok: "공개" })
            .then((ok) => ok && sendAction("reveal", { index: i }));
          return;
        }
        sel = sel && sel.target === s && sel.index === i ? null : { target: s, index: i };
        pickNum = null;
        render(lastRoom);
      });
    });
  }

  function renderControls(g, me, myTurn) {
    const el = $("nc-controls");
    if (g.phase === "arrange" && (g.hold || []).length) {
      const ready = arrangePicks.every((k) => k !== null);
      el.innerHTML = `<button type="button" class="btn btn-primary" id="nc-ready" ${ready ? "" : "disabled"}>✅ ${ready ? "배치 완료" : "조커 자리를 먼저 고르세요"}</button>`;
      $("nc-ready").addEventListener("click", () => sendAction("arrange", { slots: arrangePicks.slice() }));
      return;
    }
    if (!myTurn) {
      el.innerHTML = "";
      return;
    }
    let html = "";
    if (g.phase === "draw") {
      const pile = (c, n, label) =>
        `<button type="button" class="nc-pile ${c ? "white" : "black"}" data-draw="${c}" ${n ? "" : "disabled"}><span class="nc-tile ${c ? "white" : "black"}"><b></b></span><span>${label} ${n}장</span></button>`;
      html = `<div class="nc-piles">${pile(0, g.poolBlack, "검정")}${pile(1, g.poolWhite, "흰색")}</div>`;
    } else if (g.phase === "guess" || g.phase === "decide") {
      if (sel) {
        const p = g.players[sel.target];
        const t = p.tiles[sel.index];
        const not = new Set(t.not || []);
        const maybe = t.maybe ? new Set(t.maybe) : null;
        const nums = Array.from({ length: g.jokers ? 13 : 12 }, (_, n) => {
          const off = not.has(n);
          const unlikely = maybe && !maybe.has(n);
          return `<button type="button" class="nc-num ${t.color ? "white" : "black"} ${n === JOKER ? "joker" : ""} ${pickNum === n ? "on" : ""} ${unlikely ? "dim" : ""}" data-num="${n}" ${off ? "disabled" : ""} >${n === JOKER ? "★ 조커" : n}</button>`;
        }).join("");
        const label = pickNum === null ? "숫자를 고르세요" : pickNum === JOKER ? "조커라고 추리" : `${pickNum}(이)라고 추리`;
        html = `<div class="nc-guess">
            <div class="muted small">${esc(p.name)}님의 ${t.color ? "흰색" : "검정"} 타일은 몇일까요?${maybe ? ` <span class="nc-hint">💡 ${hintText(t)}</span>` : ""}</div>
            <div class="nc-nums">${nums}</div>
            <button type="button" class="btn btn-primary" id="nc-guess" ${pickNum === null ? "disabled" : ""}>🔍 ${label}</button>
          </div>`;
      } else {
        html = `<p class="muted small center" style="margin:0">위에서 상대의 숨은 타일을 누르세요.</p>`;
      }
      if (g.phase === "decide") {
        const wait = g.needSlot && slotPick === null;
        html += `<button type="button" class="btn btn-secondary" id="nc-stop" ${wait ? "disabled" : ""}>✋ 멈추기${wait ? " (조커 자리를 먼저 고르세요)" : g.drawn ? " (뽑은 타일은 숨긴 채로)" : ""}</button>`;
      }
    } else if (g.phase === "place") {
      html = `<button type="button" class="btn btn-primary" id="nc-place" ${slotPick === null ? "disabled" : ""}>🃏 ${slotPick === null ? "놓을 자리(▼)를 고르세요" : "여기에 놓기"}</button>`;
    }
    el.innerHTML = html;
    el.querySelectorAll("[data-draw]").forEach((b) => b.addEventListener("click", () => sendAction("draw", { color: Number(b.dataset.draw) })));
    el.querySelectorAll("[data-num]").forEach((b) =>
      b.addEventListener("click", () => {
        pickNum = Number(b.dataset.num);
        render(lastRoom);
      })
    );
    const gb = $("nc-guess");
    if (gb)
      gb.addEventListener("click", () => {
        if (!sel || pickNum === null) return;
        sendAction("guess", { target: sel.target, index: sel.index, num: pickNum });
        pickNum = null;
      });
    const sb = $("nc-stop");
    if (sb) sb.addEventListener("click", () => sendAction("stop", g.needSlot ? { slot: slotPick } : {}));
    const pb = $("nc-place");
    if (pb) pb.addEventListener("click", () => slotPick !== null && sendAction("place", { slot: slotPick }));
  }

  function renderSide(g, me) {
    $("nc-players").innerHTML = g.players
      .map((p, s) => {
        const blacks = p.tiles.filter((t) => t.color === 0).length;
        return `<div class="rb-player ${s === me ? "me" : ""}">
          <div><strong>${p.isBot ? "🤖 " : ""}${esc(p.name)}${s === me ? " (나)" : ""}</strong>${g.phase === "arrange" ? "" : s === g.turn && !g.finished ? " · 차례" : ""}</div>
          <span class="muted small">${p.out ? "💥 탈락" : g.phase === "arrange" ? `타일 ${p.hidden}장` : `타일 ${p.tiles.length}장 (검정 ${blacks} · 흰색 ${p.tiles.length - blacks}) · 숨김 ${p.hidden}`}</span>
        </div>`;
      })
      .join("");
    $("nc-log").innerHTML = (g.log || [])
      .slice()
      .reverse()
      .map((l) => `<div class="tb-log-item">${esc(l)}</div>`)
      .join("");
  }

  // Every guess with the true number, once the game is over.
  function renderReview(g) {
    const el = $("nc-review");
    const list = (g.finished && g.review) || [];
    el.classList.toggle("hidden", !list.length);
    const t = (color, num) => tileHTML({ color, num }, {}).replace("nc-tile", "nc-tile mini");
    el.innerHTML = list.length
      ? `<h3>🔍 추리 복기</h3><table class="nc-review-table"><thead><tr><th></th><th>추리한 사람</th><th>상대</th><th>추리</th><th>실제</th></tr></thead><tbody>${list
          .map(
            (r, i) =>
              `<tr class="${r.num === r.real ? "hit" : ""}"><td>${i + 1}</td><td>${esc(g.players[r.seat].name)}</td><td>${esc(g.players[r.target].name)}</td><td>${t(r.color, r.num)} ${r.num === r.real ? "⭕" : "❌"}</td><td>${t(r.color, r.real)}</td></tr>`
          )
          .join("")}</tbody></table>`
      : "";
  }

  function reset() {
    sel = null;
    pickNum = null;
    selKey = "";
    flashSeq = -1;
    slotPick = null;
    arrangePicks = [];
  }

  // ==================== LOBBY ====================
  function renderLobby(room) {
    const wrap = $("lobby-numcode-options");
    if (!wrap) return;
    const show = room.gameId === "numcode";
    wrap.classList.toggle("hidden", !show);
    if (!show) return;
    const isHost = room.hostId === room.myId;
    const o = room.gameOptions || {};
    const opts = { jokers: o.jokers === undefined ? true : !!o.jokers };
    wrap.innerHTML = `
      <div class="tabula-lobby-head"><strong>🔢 숫자 암호 설정</strong></div>
      <div class="rb-toggles">
        <label><input type="checkbox" id="nc-opt-jokers" ${opts.jokers ? "checked" : ""} ${isHost ? "" : "disabled"} />
          <span><b>조커 포함</b> — 검정·흰색 조커(★) 한 장씩. 어디에나 놓을 수 있어 정렬 추리를 흐트러뜨려요</span></label>
      </div>`;
    if (!isHost) return;
    $("nc-opt-jokers").addEventListener("change", (e) => {
      opts.jokers = e.target.checked;
      W().send({ type: "update_settings", gameOptions: opts });
    });
  }

  // ==================== TUTORIAL ====================
  function openTutorial() {
    const G = window.Guide;
    const T = (color, num, more = {}) => tileHTML({ color, num, revealed: !!more.open, not: more.not }, more);
    G.open({
      title: "🎓 숫자 암호 튜토리얼",
      sub: "다빈치 코드에서 영감을 받은 팬메이드 게임 (공식 아님)",
      steps: [
        {
          h: "타일은 검정·흰색 0~11",
          d: "검정 0~11, 흰색 0~11 모두 24장입니다. 각자 몇 장씩 받아 **작은 수부터 왼쪽에** 놓아요. 숫자가 같으면 **검정이 왼쪽**입니다.",
          v: () => G.row(T(0, 1, { mine: true }), T(1, 4, { mine: true }), T(0, 7, { mine: true }), T(1, 7, { mine: true })) + G.cap("내 줄: 1 · 4 · 7(검정) · 7(흰색)"),
        },
        {
          h: "상대 타일은 색만 보여요",
          d: "상대 줄은 색과 자리만 보입니다. 하지만 **정렬돼 있다는 것**이 큰 힌트예요. 양옆 타일보다 크고 작아야 하니까요.",
          v: () => G.row(T(0, 2, { open: true }), T(1, -1), T(0, -1), T(1, 9, { open: true })) + G.cap("가운데 흰색은 2보다 크고, 검정은 9보다 작아요"),
        },
        {
          h: "1. 한 장 뽑기",
          d: "내 차례가 오면 더미에서 **검정이나 흰색 중 원하는 색**으로 한 장 뽑습니다. 이 타일은 아직 줄에 넣지 않고 옆에 둬요.",
          v: () => G.row(`<span class="nc-pile black"><span class="nc-tile black"><b></b></span><span>검정 8장</span></span>`, G.arrow(), T(0, 5, { mine: true, drawn: true })),
        },
        {
          h: "2. 상대 타일 맞히기",
          d: "상대의 숨은 타일 하나를 고르고 숫자를 말합니다. **맞히면** 그 타일이 공개되고, 계속 맞힐지 멈출지 정해요. 멈추면 뽑은 타일은 **숨긴 채로** 내 줄에 들어갑니다.",
          v: () => G.row(T(1, -1, { sel: true }), G.arrow(), G.chip("“5”"), G.arrow(), T(1, 5, { open: true, flash: "hit" })) + G.cap("정답 → 공개, 한 번 더 하거나 멈추기"),
        },
        {
          h: "틀리면 뽑은 타일 공개",
          d: "**틀리면** 방금 뽑은 타일이 모두에게 공개된 채로 내 줄에 들어가고 차례가 끝납니다. 더미가 다 떨어져 뽑은 게 없으면 내 숨은 타일 하나를 직접 골라 공개해요. 틀린 숫자는 그 타일 아래에 줄을 그어 남겨 둡니다.",
          v: () => G.row(T(1, -1, { flash: "miss", not: [6] }), G.arrow(), T(0, 5, { mine: true, open: true })) + G.cap("“6”은 오답 → 내가 뽑은 검정 5 공개"),
        },
        {
          h: "조커 ★ (방 설정)",
          d: "조커를 켜면 검정·흰색 조커가 한 장씩 처음부터 섞입니다. 조커는 숫자 규칙과 상관없이 **어디에나** 놓을 수 있어요. 처음에 받으면 **시작 전에** 자리(▼)를 정해요(누가 받았는지 모르게 모두 잠깐 기다렸다 시작). 게임 중에 뽑으면 맞힌 뒤 **멈출 때** 숨길 자리를 고르고, 틀려서 공개되면 그때 놓을 자리를 고릅니다. 맞힐 때는 숫자 대신 **★(조커)**를 고르면 돼요.",
          v: () => G.row(T(0, 2, { mine: true }), T(1, 12, { mine: true }), T(0, 5, { mine: true }), T(1, 9, { mine: true })) + G.cap("조커는 2와 5 사이처럼 아무 데나 둘 수 있어요"),
        },
        {
          h: "모두 공개되면 탈락",
          d: "자기 타일이 전부 공개된 사람은 탈락합니다. **마지막까지 숨은 타일이 남은 한 사람**이 승리! 팁을 켜두면 타일마다 아직 가능한 숫자를 알려 줘요.",
          v: () => G.row(T(0, 0, { open: true }), T(1, 3, { open: true }), T(0, 8, { open: true }), G.chip("💥 탈락", "bad")),
        },
      ],
    });
  }

  window.GameRegistry.register({
    id: "numcode",
    // Lobby badge: two number tiles (original art).
    icon: `<rect width="40" height="40" rx="10" fill="#26324a"/>
      <rect x="7" y="9" width="12" height="20" rx="3" fill="#111827" stroke="#9ca3af" stroke-width="1.2"/>
      <rect x="21" y="9" width="12" height="20" rx="3" fill="#f8f5ec"/>
      <text x="13" y="24" text-anchor="middle" font-size="11" font-weight="900" fill="#f8f5ec" font-family="sans-serif">7</text>
      <text x="27" y="24" text-anchor="middle" font-size="11" font-weight="900" fill="#111827" font-family="sans-serif">?</text>
      <rect x="9" y="32" width="22" height="2.5" rx="1.2" fill="#f0b429"/>`,
    view: "numcode",
    prefix: "nc",
    render,
    renderLobby,
    reset,
    rulesModal: "modal-rules-numcode",
    openTutorial,
    options: { defaultMaxPlayers: 4 },
  });
})();
