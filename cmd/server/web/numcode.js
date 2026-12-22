// 숫자 암호 (numcode) table UI. Rendered by app.js when room.gameId === "numcode".
(function () {
  const { $, W, esc, sendAction, newcomers } = window.WBGUtil;
  const newTile = newcomers(600); // the tile just drawn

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

    newTile.see(room.code, g.drawn ? [`${g.poolBlack}|${g.poolWhite}`] : []);
    renderTable(g, me, myTurn);
    renderControls(g, me, myTurn);
    $("nc-log").innerHTML = (g.log || [])
      .slice()
      .reverse()
      .map((l) => `<div class="tb-log-item">${esc(l)}</div>`)
      .join("");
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
    $("nc-table").className = `nc-table n${n}`;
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
          if (rest.length) tiles += `<span class="nc-drawn-wrap"><small>받은<br />조커</small>${rest.map((t) => tileHTML(t, { mine: true, drawn: true })).join("")}</span>`;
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
        const drawn = showDrawn ? `<span class="nc-drawn-wrap"><small>뽑은<br />타일</small>${tileHTML(g.drawn, { mine, drawn: true, data: newTile.attr(`${g.poolBlack}|${g.poolWhite}`, "deal") })}</span>` : "";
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

  // The number pad is always on the table, dimmed while there is nothing to
  // guess, so the racks above it never move.
  function padHTML(g, myTurn) {
    const guessing = myTurn && (g.phase === "guess" || g.phase === "decide");
    const t = guessing && sel ? g.players[sel.target].tiles[sel.index] : null;
    const not = new Set((t && t.not) || []);
    const maybe = t && t.maybe ? new Set(t.maybe) : null;
    const nums = Array.from({ length: g.jokers ? 13 : 12 }, (_, n) => {
      const unlikely = maybe && !maybe.has(n);
      return `<button type="button" class="nc-num ${t ? (t.color ? "white" : "black") : "idle"} ${n === JOKER ? "joker" : ""} ${t && pickNum === n ? "on" : ""} ${unlikely ? "dim" : ""} ${not.has(n) ? "off" : ""}" data-num="${n}" ${!t || not.has(n) ? "disabled" : ""}>${n === JOKER ? "★ 조커" : n}</button>`;
    }).join("");
    const label = !t || pickNum === null ? "숫자 고르기" : pickNum === JOKER ? "조커로 추리" : `${pickNum}(으)로 추리`;
    let say = "";
    if (t) say = `${esc(g.players[sel.target].name)}님의 ${t.color ? "흰색" : "검정"} 타일은 몇일까요?${maybe ? ` <span class="nc-hint">💡 ${hintText(t)}</span>` : ""}`;
    else if (guessing) say = "위에서 상대의 숨은 타일을 누르세요.";
    const wait = g.needSlot && slotPick === null;
    const canStop = myTurn && g.phase === "decide";
    return `<div class="nc-guess ${t || canStop ? "" : "idle"}">
        <div class="nc-say muted small">${say}</div>
        <div class="nc-pad"><div class="nc-nums ${g.jokers ? "with-joker" : ""}">${nums}</div>
          <div class="nc-go"><button type="button" class="btn btn-primary" id="nc-guess" ${!t || pickNum === null ? "disabled" : ""}>🔍 ${label}</button>
          <button type="button" class="btn btn-secondary" id="nc-stop" ${canStop && !wait ? "" : "disabled"} title="${g.drawn ? "뽑은 타일은 숨긴 채로 차례를 끝냅니다" : "차례를 끝냅니다"}">✋ ${canStop && wait ? "조커 자리(▼) 먼저" : "멈추기"}</button></div></div>
      </div>`;
  }

  function renderControls(g, me, myTurn) {
    const el = $("nc-controls");
    if (g.phase === "arrange" && (g.hold || []).length) {
      const ready = arrangePicks.every((k) => k !== null);
      el.innerHTML = `<button type="button" class="btn btn-primary" id="nc-ready" ${ready ? "" : "disabled"}>✅ ${ready ? "배치 완료" : "조커 자리를 먼저 고르세요"}</button>`;
      $("nc-ready").addEventListener("click", () => sendAction("arrange", { slots: arrangePicks.slice() }));
      return;
    }
    let html = "";
    if (myTurn && g.phase === "draw") {
      const pile = (c, n, label) =>
        `<button type="button" class="nc-pile ${c ? "white" : "black"}" data-draw="${c}" ${n ? "" : "disabled"}><span class="nc-tile ${c ? "white" : "black"}"><b></b></span><span>${label} ${n}장</span></button>`;
      html = `<div class="nc-piles">${pile(0, g.poolBlack, "검정")}${pile(1, g.poolWhite, "흰색")}</div>`;
    } else if (myTurn && g.phase === "place") {
      html = `<button type="button" class="btn btn-primary" id="nc-place" ${slotPick === null ? "disabled" : ""}>🃏 ${slotPick === null ? "놓을 자리(▼)를 고르세요" : "여기에 놓기"}</button>`;
    } else html = padHTML(g, myTurn);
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
    const { yes, no, say, btn } = G;
    const T = (color, num, more = {}) => tileHTML({ color, num, revealed: !!more.open, not: more.not }, more);
    const row = (...tiles) => `<div class="gd-row nc-gd-row">${tiles.join("")}</div>`;
    const label = (text) => `<span class="nc-gd-label">${text}</span>`;
    const pad = (from, to, on, off, color) =>
      `<div class="nc-gd-pad">${Array.from({ length: to - from + 1 }, (_, i) => from + i)
        .map((n) => `<button type="button" class="nc-num ${color ? "white" : "black"} ${on.includes(n) ? "on" : ""}" data-gd="num" data-arg="${n}" ${off ? "disabled" : ""}>${n}</button>`)
        .join("")}</div>`;

    G.open({
      title: "🎓 숫자 암호 튜토리얼",
      sub: "다빈치 코드에서 영감을 받은 팬메이드 게임 (공식 아님)",
      steps: [
        {
          h: "작은 수부터 왼쪽에",
          d: "타일은 검정 0-11, 흰색 0-11로 24장입니다. 내 줄은 **작은 수부터 왼쪽**에 놓고, 숫자가 같으면 **검정이 왼쪽**이에요. 새로 받은 **흰색 7**이 들어갈 자리(▼)를 눌러 보세요.",
          play: {
            init: () => ({ at: null }),
            view(s, done) {
              const mine = [[0, 1], [1, 4], [0, 7], [0, 10]];
              const gap = (i) => (done ? "" : `<button type="button" class="nc-slot nc-gd-slot" data-gd="slot" data-arg="${i}" aria-label="${i + 1}번째 자리">▼</button>`);
              const tiles = mine.map(([c, n]) => T(c, n, { mine: true }));
              if (done) tiles.splice(3, 0, T(1, 7, { mine: true, flash: "hit" }));
              return row(done ? label("제자리를 찾았어요") : T(1, 7, { mine: true, drawn: true })) + row(...tiles.map((t, i) => (done ? t : gap(i) + t)), gap(4));
            },
            act(s, what, i) {
              if (i === "3") return yes("검정 7 바로 오른쪽! 게임에서는 자동으로 놓아 주지만, **상대 타일도 똑같이 늘어서 있다는 것**이 추리의 열쇠예요.");
              if (i === "2") return no("숫자가 같으면 **검정이 왼쪽**이에요. 흰색 7은 검정 7의 어느 쪽일까요?");
              return no(Number(i) < 2 ? "거기면 7보다 작은 수가 오른쪽에 있게 돼요." : "거기면 7보다 큰 10이 왼쪽에 있게 돼요.");
            },
            solve: [["slot", 3]],
          },
        },
        {
          h: "양옆을 보면 좁혀져요",
          d: "상대 타일은 **색과 자리만** 보입니다. 공개된 검정 3과 검정 5 사이에 숨은 흰색 타일이 있어요. **올 수 있는 숫자를 모두** 고른 다음 확인을 누르세요.",
          play: {
            init: () => ({ on: [] }),
            view: (s, done) => row(T(0, 3, { open: true }), T(1, -1, { sel: true }), T(0, 5, { open: true })) + pad(1, 6, s.on, done, 1) + G.row(btn("check", "", "확인", "gold", done || !s.on.length)),
            act(s, what, arg) {
              if (what === "num") {
                const n = Number(arg);
                s.on = s.on.includes(n) ? s.on.filter((x) => x !== n) : [...s.on, n];
                return null;
              }
              const has = (n) => s.on.includes(n);
              if (s.on.some((n) => n < 3 || n > 5)) return no("왼쪽 3보다 작거나 오른쪽 5보다 큰 수는 이 자리에 올 수 없어요.");
              if (has(5)) return no("흰색 5라면 검정 5의 **오른쪽**에 있어야 해요. 숫자가 같으면 검정이 왼쪽이니까요.");
              if (!has(4)) return no("3과 5 사이의 수를 빠뜨렸어요.");
              if (!has(3)) return no("하나 더 있어요! 숫자가 같으면 검정이 왼쪽이니, 검정 3 오른쪽에는 **흰색 3**도 올 수 있습니다.");
              return yes("3 아니면 4! 이렇게 후보가 적은 자리부터 노리면 됩니다.");
            },
            solve: [["num", 3], ["num", 4], ["check"]],
          },
        },
        {
          h: "한 차례를 통째로!",
          d: "차례는 **뽑기 → 맞히기 → 계속하거나 멈추기**입니다. 더미에서 한 장 뽑고, 상대의 숨은 타일(?)을 골라 숫자를 맞혀 보세요. 힌트: 내가 가진 타일은 상대에게 없어요.",
          play: {
            init: () => ({ part: "draw", color: 0, sel: -1 }),
            view(s, done) {
              const hit = s.part === "more" || done;
              const pick = s.part === "guess";
              const their = [T(0, 3, { open: true }), T(1, hit ? 4 : -1, { open: hit, flash: hit ? "hit" : "", pick, sel: s.sel === 1, data: 'data-gd="tile" data-arg="1"' }), T(0, 5, { open: true }), T(1, -1, { pick, sel: s.sel === 3, data: 'data-gd="tile" data-arg="3"' })];
              const mine = [T(0, 1, { mine: true }), T(1, 3, { mine: true }), T(1, 10, { mine: true })];
              const drawn = T(s.color, 8, { mine: true, drawn: !done });
              if (done) mine.splice(2, 0, drawn);
              const tools =
                s.part === "draw"
                  ? G.row(btn("draw", 0, "⚫ 검정 뽑기"), btn("draw", 1, "⚪ 흰색 뽑기"))
                  : s.part === "guess"
                    ? s.sel < 0
                      ? G.cap("상대의 ? 타일을 누르세요")
                      : pad(0, 11, [], false, 1)
                    : G.row(btn("more", "", "한 번 더 맞히기", "", done), btn("stop", "", "✋ 멈추기", "gold", done));
              return row(label("상대"), ...their) + row(label("나"), ...mine, !done && s.part !== "draw" ? drawn : "") + `<div class="nc-gd-tools">${tools}</div>`;
            },
            act(s, what, arg) {
              if (what === "draw") {
                s.part = "guess";
                s.color = Number(arg);
                return say("8을 뽑았어요. 아직 줄에 넣지 않고 옆에 둡니다. 이제 상대의 **?** 타일을 하나 고르세요.");
              }
              if (what === "tile") {
                if (arg === "3") return no("맨 오른쪽 흰색은 5부터 11까지 후보가 너무 많아요. **검정 3과 5 사이**를 노려 보세요.");
                s.sel = 1;
                return say("좋은 자리예요. 3 아니면 4인데… 내 줄을 잘 보고 숫자를 고르세요.");
              }
              if (what === "num") {
                if (arg === "3") return no("**흰색 3은 내가 갖고 있어요!** 그럼 남는 숫자는?");
                if (arg !== "4") return no(`흰색 ${arg} 타일은 검정 3과 검정 5 사이에 올 수 없어요.`);
                s.part = "more";
                return say("정답! 흰색 4가 공개됐어요. 남은 ?는 후보가 많습니다. 틀리면 **방금 뽑은 8이 공개**돼요. 어떻게 할까요?");
              }
              if (what === "more") return no("용감하지만, 후보가 5-11이라 틀리기 쉬워요. 틀리면 내 8이 공개됩니다. 이번엔 멈춰 보세요.");
              s.part = "end";
              return yes("뽑은 8이 **숨은 채로** 내 줄에 들어갔어요. 상대는 색과 자리만 봅니다. 하나도 못 맞히면 멈출 수 없다는 것도 기억하세요.");
            },
            solve: [["draw", 0], ["tile", 1], ["num", 4], ["stop"]],
          },
        },
        {
          h: "틀리면 뽑은 타일이 공개돼요",
          d: "틀리면 방금 뽑은 타일이 **공개된 채로** 내 줄에 들어가고 차례가 끝납니다. 더미가 다 떨어져 뽑은 타일이 없으면, 내 숨은 타일 하나를 골라 공개해요.",
          v: () => G.row(G.chip("“6!”"), T(1, -1, { flash: "miss", not: [6] }), G.arrow(), T(0, 5, { mine: true, open: true })) + G.cap("틀린 숫자는 그 타일 아래에 줄을 그어 남겨 둡니다. 빨간 숫자는 모두에게 공개된 타일이에요"),
        },
        {
          h: "조커 ★",
          d: "검정·흰색 조커가 한 장씩 섞여 있습니다(방 설정에서 끌 수 있어요). 조커는 **아무 자리에나** 놓을 수 있어서 순서를 믿을 수 없게 만듭니다. 조커 같으면 숫자 대신 **★**로 맞히세요.",
          v: () => G.row(T(0, 2, { mine: true }), T(1, 12, { mine: true }), T(0, 5, { mine: true }), T(1, 9, { mine: true })) + G.cap("조커를 받으면 놓을 자리(▼)를 직접 고릅니다. 언제 고르는지는 게임이 알려 줘요"),
        },
        {
          h: "끝까지 숨기면 승리",
          d: "타일이 전부 공개된 사람은 탈락하고, **마지막까지 숨은 타일이 남은 사람**이 이깁니다. 처음에는 방 설정에서 **팁**을 켜 보세요. 가능한 숫자를 알려 줘요. 이제 준비 끝!",
          v: () => row(label("친구"), T(0, 0, { open: true }), T(1, 3, { open: true }), T(0, 8, { open: true }), G.chip("💥 탈락", "bad")) + row(label("나"), T(0, 1, { open: true }), T(1, 6, { mine: true }), T(0, 9, { open: true }), G.chip("🏆 승리", "gold")),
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
    brief: {
      lines: [
        "내 타일은 **작은 수부터 왼쪽**에 놓입니다. 상대에게는 색과 자리만 보여요.",
        "한 장 뽑고 상대의 숨은 타일을 골라 **숫자를 맞힙니다**. 맞히면 공개, 틀리면 내가 뽑은 타일이 공개돼요.",
        "타일이 모두 공개되면 탈락! **마지막까지 숨은 타일이 남은 사람**이 이깁니다.",
      ],
      pic: () => {
        const T = (color, num, o = {}) => tileHTML({ color, num, revealed: !!o.open }, o);
        return window.Guide.row(T(0, 3, { open: true }), T(1, -1, { sel: true }), T(0, 5, { open: true })) + window.Guide.row(window.Guide.chip("? 는 3 아니면 4!", "gold"));
      },
    },
    options: { defaultMaxPlayers: 4 },
  });
})();
