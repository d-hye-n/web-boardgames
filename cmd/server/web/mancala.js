// 만칼라 (mancala) table UI. Rendered by app.js when room.gameId === "mancala".
//
// Nothing is hidden and a move follows from the board, so the page keeps its own
// board and plays the moves of the match on it, stone by stone. The server's
// board is what counts at the end.
(function () {
  const { $, W, esc, sendAction, tipSlot, still } = window.WBGUtil;

  const PITS = 6;
  const SPOTS = 14;
  const STEP = 130; // ms from one stone to the next
  const FLY = 260; // ms a stone is in the air (see .mc-stone)
  const LOOK = 420; // a pause to see what the last stone did

  let room = null;
  let board = null; // as shown
  let shown = 0; // moves played on it
  let busy = false;
  let run = 0; // of the animation; another number stops it
  let news = []; // events wait until the last stone lies
  let rev = -1; // move shown while going over a finished match
  let sent = -1; // move already sent for this position

  // ==================== RULES ====================
  const storeOf = (seat) => seat * 7 + 6;
  const spotOf = (seat, pit) => seat * 7 + pit;

  // What sowing a pit does to b, without doing it.
  function plan(b, seat, pit) {
    const c = b.slice();
    const from = spotOf(seat, pit);
    const mine = storeOf(seat);
    const path = [];
    let at = from;
    let n = c[from];
    c[from] = 0;
    while (n > 0) {
      at = (at + 1) % SPOTS;
      if (at === storeOf(1 - seat)) continue;
      c[at]++;
      n--;
      path.push(at);
    }
    const take = [];
    if (at !== mine && at >= seat * 7 && at < mine && c[at] === 1) take.push(at, 12 - at);
    const captured = take.reduce((sum, i) => sum + c[i], 0);
    take.forEach((i) => (c[i] = 0));
    c[mine] += captured;
    // One side is empty: the rest goes home.
    const side = (s) => [0, 1, 2, 3, 4, 5].map((p) => spotOf(s, p));
    const over = [0, 1].some((s) => side(s).every((i) => !c[i]));
    const sweep = over ? [0, 1].flatMap((s) => side(s).filter((i) => c[i]).map((i) => [i, storeOf(s)])) : [];
    sweep.forEach(([i, s]) => {
      c[s] += c[i];
      c[i] = 0;
    });
    return { from, path, last: at, extra: at === mine && !over, take, captured, sweep, over, after: c };
  }

  // ==================== STONES ====================
  // 48 stones stay on the page and move; the pits under them only hold counts.
  const COLORS = 6;
  let stones = []; // { el, at }
  const rnd = (i, k) => {
    const x = Math.sin(i * 127.1 + k * 311.7) * 43758.5453;
    return x - Math.floor(x);
  };
  // The first seven lie on the ground, the next ones on top of them.
  const RING = [[0, 0], ...[0, 1, 2, 3, 4, 5].map((k) => [Math.cos((k * Math.PI) / 3 + 0.4), Math.sin((k * Math.PI) / 3 + 0.4)])];

  function build(view) {
    const el = $("mc-board");
    if (el.dataset.view === String(view) && stones.length) return;
    el.dataset.view = view;
    const spots = Array.from({ length: SPOTS }, (_, i) => {
      const rel = (i - view * 7 + SPOTS) % SPOTS;
      return rel % 7 === 6
        ? `<div class="mc-store ${rel === 6 ? "near" : "far"}" data-spot="${i}"><b class="mc-count"></b></div>`
        : `<button type="button" class="mc-pit ${rel < 6 ? "near" : "far"}" data-spot="${i}" style="--p:${rel < 6 ? rel : rel - 7}"><b class="mc-count"></b></button>`;
    }).join("");
    el.innerHTML = `${spots}<div class="mc-stones" aria-hidden="true">${Array.from({ length: 48 }, (_, i) => `<i class="mc-stone c${i % COLORS}" style="--turn:${Math.round(rnd(i, 3) * 360)}deg"></i>`).join("")}</div>`;
    stones = [...el.querySelectorAll(".mc-stone")].map((s) => ({ el: s, at: -1 }));
    el.querySelectorAll(".mc-pit").forEach((b) => {
      const pit = Number(b.dataset.spot) % 7;
      b.addEventListener("click", () => sow(pit));
      b.addEventListener("pointerenter", (e) => e.pointerType === "mouse" && aim(pit));
      b.addEventListener("pointerleave", () => aim(-1));
      b.addEventListener("focus", () => b.matches(":focus-visible") && aim(pit));
      b.addEventListener("blur", () => aim(-1));
    });
  }

  const spotEl = (i) => $("mc-board").querySelector(`[data-spot="${i}"]`);
  const inSpot = (i) => stones.filter((s) => s.at === i);

  // Puts every stone where its spot and its rank there say.
  function lay(jump) {
    const el = $("mc-board");
    if (!el.offsetWidth) return;
    el.classList.toggle("jump", !!jump);
    const size = stones[0].el.offsetWidth;
    for (let i = 0; i < SPOTS; i++) {
      const box = spotEl(i);
      const [cx, cy, w, h] = [box.offsetLeft + box.offsetWidth / 2, box.offsetTop + box.offsetHeight / 2, box.clientWidth, box.clientHeight];
      inSpot(i).forEach((s, k) => {
        const id = stones.indexOf(s);
        const jx = (rnd(id, 1) - 0.5) * size * 0.24;
        const jy = (rnd(id, 2) - 0.5) * size * 0.24;
        let x;
        let y;
        if (i % 7 === 6) {
          // A long tray, filled in rows from the end away from its number.
          const tall = h > w;
          const [across, along] = tall ? [w, h] : [h, w];
          const pitch = size * 0.8;
          const cols = Math.max(2, Math.floor((across * 0.92 - size) / pitch) + 1);
          const rows = Math.max(1, Math.floor((along - (tall ? 48 : 72) - size * 1.6) / pitch) + 1);
          const layer = Math.floor(k / (cols * rows));
          const cell = k % (cols * rows);
          const a = ((cell % cols) - (cols - 1) / 2) * pitch + layer * size * 0.12;
          const c = along / 2 - size * 1.1 - Math.floor(cell / cols) * pitch - layer * size * 0.3;
          [x, y] = tall ? [a, c] : [c, a];
        } else {
          const layer = Math.floor(k / 7);
          const r = Math.min(w, h) / 2 - size * 0.62;
          const spread = Math.min(r, size * 0.98) * (1 - layer * 0.3);
          const [a, b] = RING[k % 7];
          // Two to four stones look better around the middle than on it.
          [x, y] = [a * spread, b * spread];
          if (layer) [x, y] = [y * 0.9, -x * 0.9];
        }
        s.el.style.zIndex = 1 + k;
        s.el.style.transform = `translate(${(cx + x + jx - size / 2).toFixed(1)}px, ${(cy + y + jy - size / 2).toFixed(1)}px) rotate(var(--turn))`;
      });
    }
    if (jump) {
      void el.offsetWidth; // the next change moves again
      el.classList.remove("jump");
    }
  }

  // Makes the stones match a board: only those that must move do.
  function settle(b, jump) {
    const spare = [];
    for (let i = 0; i < SPOTS; i++) spare.push(...inSpot(i).slice(b[i]));
    spare.push(...stones.filter((s) => s.at < 0));
    for (let i = 0; i < SPOTS; i++) for (let n = inSpot(i).length; n < b[i]; n++) spare.pop().at = i;
    lay(jump);
    counts(b);
  }

  function counts(b) {
    b.forEach((n, i) => {
      const box = spotEl(i);
      box.querySelector(".mc-count").textContent = n;
      box.classList.toggle("empty", !n);
    });
  }

  const pause = (ms) => new Promise((done) => setTimeout(done, ms));

  // Plays one move on the shown board. Stops when another run has begun.
  async function animate(m, id) {
    const p = plan(board, m.seat, m.pit);
    const el = $("mc-board");
    const live = () => id === run;
    const now = board.slice();
    const hand = inSpot(p.from);
    spotEl(p.from).classList.add("from");
    now[p.from] = 0;
    hand.forEach((s) => s.el.classList.add("held"));
    counts(now);
    await pause(170);
    // Long sowings go a little faster.
    const step = Math.min(STEP, 1700 / p.path.length);
    for (const to of p.path) {
      if (!live()) return;
      const s = hand.shift();
      s.at = to;
      s.el.classList.remove("held");
      now[to]++;
      lay();
      counts(now);
      land(to, now[to]);
      await pause(step);
    }
    await pause(FLY - step / 2);
    if (!live()) return;
    if (p.take.length) {
      p.take.forEach((i) => spotEl(i).classList.add("taken"));
      await pause(LOOK);
      if (!live()) return;
      gather(p.take.map((i) => [i, storeOf(m.seat)]), now);
      window.SoundFX.score();
      await pause(FLY + 160);
    } else if (p.extra) {
      window.SoundFX.turn();
      spotEl(p.last).classList.add("again");
      await pause(LOOK);
    } else await pause(120);
    if (!live()) return;
    if (p.sweep.length) {
      await pause(LOOK);
      if (!live()) return;
      gather(p.sweep, now);
      await pause(FLY + 300);
    }
    if (!live()) return;
    el.querySelectorAll(".from, .taken, .again").forEach((x) => x.classList.remove("from", "taken", "again"));
    board = p.after;
  }

  function gather(pairs, now) {
    pairs.forEach(([from, to]) => {
      inSpot(from).forEach((s) => (s.at = to));
      now[to] += now[from];
      now[from] = 0;
    });
    lay();
    counts(now);
  }

  function land(i, n) {
    const el = $("mc-board");
    const box = spotEl(i);
    const side = ((box.offsetLeft + box.offsetWidth / 2) / el.offsetWidth) * 2 - 1;
    setTimeout(() => window.SoundFX.dieHit("die", i % 7 === 6 ? 0.5 : 0.25 + Math.min(n, 8) * 0.03, side), FLY * 0.7);
  }

  async function catchUp() {
    if (busy) return;
    busy = true;
    const id = ++run;
    while (room && id === run && shown < room.game.moves.length) {
      if (still() || room.game.moves.length - shown > 4) {
        jump(room.game.moves.length);
        break;
      }
      const m = room.game.moves[shown];
      chrome();
      await animate(m, id);
      if (id !== run) return;
      shown++;
    }
    busy = false;
    if (id === run && room) arrived();
  }

  // The board after so many moves, at once.
  function jump(n) {
    board = room.game.start.slice();
    for (let i = 0; i < n; i++) board = plan(board, room.game.moves[i].seat, room.game.moves[i].pit).after;
    shown = n;
    $("mc-board").querySelectorAll(".from, .taken, .again").forEach((x) => x.classList.remove("from", "taken", "again"));
    stones.forEach((s) => s.el.classList.remove("held"));
    settle(board, true);
  }

  // Every move of the server is on the board.
  function arrived() {
    const g = room.game;
    board = g.board.slice();
    settle(board);
    news.splice(0).forEach((ev) => W().applyGameEvent(ev));
    chrome();
    if (g.finished) W().renderResultModal({ ...g, standings: g.standings.map((s) => ({ ...s, scoreLabel: `${s.score}개` })) });
  }

  // ==================== RENDER ====================
  const viewOf = (g) => (g.mySeat >= 0 ? g.mySeat : 0);
  const myTurn = () => !!room && !busy && room.game.actor >= 0 && room.game.actor === room.game.mySeat && sent !== room.game.moves.length;

  function render(r) {
    if (!r.game) return;
    const first = !room || !board;
    const g = r.game;
    if (!first && g.moves.length < shown) reset(); // a new match
    room = r;
    build(viewOf(g));
    if (!g.finished) $("modal-result").classList.add("hidden");
    if (!board || first) {
      jump(g.moves.length);
      arrived();
      return;
    }
    if (g.finished && !busy && shown === g.moves.length && rev >= 0) {
      chrome();
      return;
    }
    if (shown < g.moves.length) catchUp();
    else if (!busy) arrived();
  }

  function handleEvent(ev) {
    news.push(ev); // its state is right behind it
    return true;
  }

  // Everything around the stones.
  function chrome() {
    const g = room.game;
    const view = viewOf(g);
    const mine = myTurn();
    const name = (s) => esc(g.players[s].name);
    const acting = busy ? g.moves[shown].seat : g.actor;
    $("mc-room-badge").textContent = `방 ${room.code}`;
    $("mc-move-badge").textContent = g.finished && !busy ? "게임 종료" : `${Math.min(shown + 1, g.moves.length + 1)}번째 수`;
    $("mc-spectator-badge").classList.toggle("hidden", g.mySeat >= 0);
    W().updateTimerBadge();

    const last = g.moves[shown - 1];
    const again = last && last.extra && last.seat === g.actor;
    let text;
    if (busy) text = `${name(acting)}님이 돌을 뿌립니다…`;
    else if (g.finished) text = "게임이 끝났습니다. 아래에서 한 수씩 되짚어 볼 수 있어요.";
    else if (g.mySeat >= 0 && g.actor === g.mySeat) text = again ? "🔁 <b>한 번 더!</b> 구멍을 하나 더 고르세요." : "내 차례입니다. <b>내 구멍</b>을 하나 고르세요.";
    else text = again ? `🔁 ${name(g.actor)}님이 한 번 더 합니다…` : `${name(g.actor)}님이 구멍을 고르는 중…`;
    $("mc-banner").className = "turn-banner" + (mine ? " my-turn" : "");
    $("mc-banner-text").innerHTML = text;

    const side = (s, near) => {
      const p = g.players[s];
      return `<span class="mc-name">${p.isBot ? "🤖 " : ""}${esc(p.name)}${s === g.mySeat ? " (나)" : ""}</span><span class="mc-way wide">${near ? "→" : "←"} 뿌리는 방향</span><span class="mc-way tall">${near ? "왼쪽 줄 ↓" : "오른쪽 줄 ↑"}</span>`;
    };
    $("mc-far").innerHTML = side(1 - view, false);
    $("mc-near").innerHTML = side(view, true);
    $("mc-far").classList.toggle("acting", acting === 1 - view);
    $("mc-near").classList.toggle("acting", acting === view);

    $("mc-board")
      .querySelectorAll(".mc-pit")
      .forEach((b) => {
        const i = Number(b.dataset.spot);
        const own = Math.floor(i / 7) === view;
        const can = mine && own && board[i] > 0;
        b.disabled = !can;
        b.classList.toggle("can", can);
        b.classList.toggle("tip", can && g.tip != null && i % 7 === g.tip);
        b.setAttribute("aria-label", `${own ? "내" : "상대"} ${(i % 7) + 1}번 구멍, 돌 ${board[i]}개`);
      });
    if (!mine) aim(-1);
    if (g.finished && rev >= 0) $("mc-event-bar").textContent = ""; // it told how the match ended
    renderTip(g, mine);
    renderMoves(g);
    renderReview(g);
    $("mc-log").innerHTML = (g.log || [])
      .slice(0, busy ? shown + 1 : undefined)
      .reverse()
      .map((l) => `<div class="tb-log-item">${esc(l)}</div>`)
      .join("");
  }

  // Shows where the last stone of a pit would land.
  function aim(pit) {
    const el = $("mc-board");
    el.querySelectorAll(".aim, .aim-take").forEach((x) => x.classList.remove("aim", "aim-take"));
    if (pit < 0 || !myTurn() || !board[spotOf(room.game.mySeat, pit)]) return;
    const p = plan(board, room.game.mySeat, pit);
    spotEl(p.last).classList.add("aim");
    if (p.take.length) spotEl(p.take[1]).classList.add("aim-take");
  }

  function sow(pit) {
    if (!myTurn() || !board[spotOf(room.game.mySeat, pit)]) return;
    sent = room.game.moves.length;
    aim(-1);
    sendAction("sow", { pit });
    chrome();
    // Not taken (the clock ran out just then, or the line dropped): try again.
    const at = sent;
    setTimeout(() => {
      if (sent !== at || !room || room.game.moves.length !== at) return;
      sent = -1;
      if (!busy) chrome();
    }, 2500);
  }

  function renderTip(g, mine) {
    const el = $("mc-tip");
    const on = mine && g.tip != null;
    tipSlot(el, on, room);
    if (!on) {
      el.innerHTML = "";
      return;
    }
    const rows = [0, 1, 2, 3, 4, 5].map((pit) => {
      const p = board[spotOf(g.mySeat, pit)] ? plan(board, g.mySeat, pit) : null;
      const gain = p ? p.after[storeOf(g.mySeat)] - board[storeOf(g.mySeat)] : 0;
      const what = !p ? "비어 있음" : p.captured > 1 ? `🎯 돌 ${p.captured}개 잡기` : p.extra ? "🔁 한 번 더 두기" : gain ? `내 창고에 ${gain}개` : "창고에 들어가는 돌 없음";
      const risk = p && !p.extra && !p.over ? prey(p.after, 1 - g.mySeat) : 0;
      return `<div class="mc-tip-row ${pit === g.tip ? "best" : ""} ${p ? "" : "none"}"><b>${pit + 1}</b><span>${what}</span><em>${risk ? `⚠️ 상대가 ${risk}개 잡음` : ""}</em></div>`;
    });
    el.innerHTML = `<h3>💡 추천: ${g.tip + 1}번 구멍</h3><p class="mc-why">${why(g)}</p>${rows.join("")}`;
  }

  // The most of the other side's stones seat could take with one move.
  const prey = (b, seat) =>
    Math.max(...[0, 1, 2, 3, 4, 5].map((pit) => {
      const p = b[spotOf(seat, pit)] ? plan(b, seat, pit) : null;
      return p && p.captured > 1 ? p.captured - 1 : 0;
    }));

  // Why the recommended pit, as far as one move shows it.
  function why(g) {
    const me = g.mySeat;
    const p = plan(board, me, g.tip);
    if (p.over) return "이 수로 게임이 끝나요.";
    if (p.captured > 1) return `마지막 돌이 내 빈 구멍에 떨어져 맞은편까지 ${p.captured}개를 가져와요.`;
    if (p.extra) return "마지막 돌이 내 창고에 들어가서 한 번 더 둘 수 있어요.";
    const [now, then] = [prey(board, 1 - me), prey(p.after, 1 - me)];
    if (now > then) return `그냥 두면 상대가 내 돌 ${now}개를 잡을 수 있는데, ${then ? `${then}개로 줄여요` : "그걸 막아요"}.`;
    const next = prey(p.after, me);
    if (next > prey(board, me)) return `다음 차례에 상대 돌 ${next}개를 잡을 자리를 만들어요.`;
    return "당장 큰 이득은 없지만, 몇 수 앞까지 따져 보면 가장 유리해요.";
  }

  function renderMoves(g) {
    const upto = g.finished && rev >= 0 ? rev : shown;
    const rows = g.moves.slice(0, busy ? shown : undefined).map((m, i) => {
      const what = m.captured > 1 ? `🎯 ${m.captured}개` : m.extra ? "🔁" : "";
      return `<div class="mc-move ${m.seat === viewOf(g) ? "near" : "far"} ${g.finished && !busy && i === upto - 1 ? "now" : ""}"><small>${i + 1}</small><span>${esc(g.players[m.seat].name)}</span><b>${m.pit + 1}번</b><i>${what}</i><em>${m.gain ? `+${m.gain}` : ""}</em></div>`;
    });
    const el = $("mc-moves");
    el.innerHTML = rows.length ? rows.reverse().join("") : `<p class="muted small">아직 둔 수가 없어요.</p>`;
    const now = el.querySelector(".now");
    if (now) el.scrollTop = now.offsetTop - el.clientHeight / 2;
  }

  // Going over a finished match, one move at a time.
  function renderReview(g) {
    const el = $("mc-review");
    const on = g.finished && !busy;
    if (!on) {
      el.innerHTML = "";
      return;
    }
    const at = rev < 0 ? g.moves.length : rev;
    el.innerHTML = `<button type="button" class="btn btn-sm btn-secondary" data-rev="${at - 1}" ${at ? "" : "disabled"}>◀ 이전</button>
      <b>${at} / ${g.moves.length}수</b>
      <button type="button" class="btn btn-sm btn-secondary" data-rev="${at + 1}" ${at < g.moves.length ? "" : "disabled"}>다음 ▶</button>`;
    el.querySelectorAll("[data-rev]").forEach((b) => b.addEventListener("click", () => goTo(Number(b.dataset.rev))));
  }

  async function goTo(n) {
    if (busy || !room || !room.game.finished) return;
    const g = room.game;
    const at = rev < 0 ? g.moves.length : rev;
    rev = n;
    if (n === at + 1 && !still()) {
      busy = true;
      const id = ++run;
      shown = at;
      $("mc-review").querySelectorAll("button").forEach((b) => (b.disabled = true));
      await animate(g.moves[at], id);
      if (id !== run) return;
      busy = false;
      settle(board);
    } else {
      board = g.start.slice();
      for (let i = 0; i < n; i++) board = plan(board, g.moves[i].seat, g.moves[i].pit).after;
      settle(board);
    }
    shown = g.moves.length;
    chrome();
  }

  function reset() {
    run++;
    busy = false;
    room = null;
    board = null;
    shown = 0;
    news = [];
    rev = -1;
    sent = -1;
    stones = [];
    $("mc-board").innerHTML = "";
  }

  document.addEventListener("DOMContentLoaded", () => {
    new ResizeObserver(() => stones.length && lay(true)).observe($("mc-board"));
    document.addEventListener("keydown", (e) => {
      if (!room || $("view-mancala").classList.contains("hidden") || e.ctrlKey || e.altKey || e.metaKey) return;
      if (e.target.matches("input, textarea, select") || document.querySelector(".modal:not(.hidden)")) return;
      if (e.key >= "1" && e.key <= "6") sow(Number(e.key) - 1);
    });
  });

  // ==================== LOBBY ====================
  function renderLobby(room) {
    const wrap = $("lobby-mancala-options");
    const show = room.gameId === "mancala";
    wrap.classList.toggle("hidden", !show);
    if (!show) return;
    const dis = room.hostId === room.myId ? "" : "disabled";
    const fair = !!(room.gameOptions && room.gameOptions.fair);
    wrap.innerHTML = `
      <div class="tabula-lobby-head"><strong>🪨 만칼라 설정</strong>
        <span class="tabula-balance">${fair ? "돌 한두 개를 옮겨 선공의 유리함을 없앱니다" : "구멍마다 돌 4개, 선공이 유리합니다"}</span></div>
      <div class="bj-selects"><label><b>시작 배치</b><select ${dis}><option value="">기본</option><option value="1" ${fair ? "selected" : ""}>공정한 배치 (무작위)</option></select></label></div>`;
    if (!dis) wrap.querySelector("select").addEventListener("change", (e) => W().send({ type: "update_settings", gameOptions: { fair: !!e.target.value } }));
  }

  // ==================== TUTORIAL ====================
  // A small board: b as above, seat 0 is the reader.
  function mini(b, o = {}) {
    const stonesIn = (n, i) => Array.from({ length: Math.min(n, 9) }, (_, k) => `<i class="mc-dot c${(i * 5 + k) % COLORS}"></i>`).join("");
    const cell = (i, store) => {
      const mark = (o.mark || []).includes(i) ? "mark" : "";
      const inner = `<span class="mc-dots">${stonesIn(b[i], i)}</span><b>${b[i]}</b>`;
      const press = o.press && !store && i < 6 && b[i];
      return press
        ? `<button type="button" class="mc-mini-pit press ${mark}" data-gd="pit" data-arg="${i}" aria-label="${i + 1}번 구멍, 돌 ${b[i]}개">${inner}</button>`
        : `<span class="${store ? "mc-mini-store" : "mc-mini-pit"} ${mark}">${inner}</span>`;
    };
    return `<div class="mc-mini">${cell(13, true)}<div class="mc-mini-rows"><div>${[12, 11, 10, 9, 8, 7].map((i) => cell(i)).join("")}</div><div>${[0, 1, 2, 3, 4, 5].map((i) => cell(i)).join("")}</div></div>${cell(6, true)}</div>
      <div class="mc-mini-names"><span>상대 창고</span><span>↑ 상대 구멍 · 내 구멍 ↓</span><span>내 창고</span></div>`;
  }

  // One pit to press; the board then shows what it did.
  const task = (start, right, wrong, good) => ({
    init: () => ({ b: start.slice(), mark: [] }),
    view: (s, done) => mini(s.b, { press: !done, mark: s.mark }),
    act(s, what, arg) {
      const pit = Number(arg);
      const p = plan(start, 0, pit);
      if (!right(p, pit)) {
        s.mark = [p.last];
        return window.Guide.no(wrong(p, pit));
      }
      s.b = p.after;
      s.mark = [p.last, ...p.take];
      return window.Guide.yes(good(p));
    },
    solve: () => [["pit", [0, 1, 2, 3, 4, 5].find((i) => start[i] && right(plan(start, 0, i), i))]],
  });

  function openTutorial() {
    const G = window.Guide;
    const AGAIN = [4, 4, 4, 4, 4, 4, 0, 4, 4, 4, 4, 4, 4, 0];
    const TAKE = [3, 0, 5, 1, 0, 6, 5, 2, 7, 1, 4, 3, 2, 9];
    const SAVE = [0, 6, 1, 0, 2, 1, 14, 0, 1, 0, 0, 5, 1, 17];
    G.open({
      title: "🎓 만칼라 튜토리얼",
      sub: "가장 널리 알려진 칼라(Kalah) 규칙",
      steps: [
        {
          h: "아래 6칸과 오른쪽 창고가 내 것",
          d: "구멍마다 돌이 4개씩, 모두 48개입니다. **내 창고에 돌을 더 많이 모으면** 이겨요. 창고에 들어간 돌은 다시 나오지 않습니다.",
          v: () => mini(AGAIN, { mark: [0, 1, 2, 3, 4, 5, 6] }),
        },
        {
          h: "집어서 한 알씩 뿌리기",
          d: "내 구멍 하나를 고르면 돌을 모두 집어 **시계 반대 방향으로 한 알씩** 놓습니다. 내 창고에도 하나 놓고, 상대 창고는 건너뛰어요. **내 창고를 지나 상대 구멍까지 가는** 구멍을 골라 보세요.",
          play: task(
            AGAIN,
            (p) => p.last > 6,
            (p) => (p.last === 6 ? "그 구멍은 딱 내 창고에서 끝나요. 더 오른쪽을 골라 보세요." : "돌 4개로는 창고까지 못 가요. 더 오른쪽 구멍을 골라 보세요."),
            () => "창고에 하나 놓고 나머지는 상대 구멍으로 넘어갔어요. 상대에게 돌을 주는 셈이기도 합니다."
          ),
        },
        {
          h: "창고에서 끝나면 한 번 더",
          d: "마지막 돌이 **내 창고**에 들어가면 바로 **한 번 더** 둡니다. 돌 4개가 든 구멍 중 딱 창고에서 끝나는 곳은 어디일까요?",
          play: task(
            AGAIN,
            (p) => p.extra,
            (p) => (p.last > 6 ? "창고를 지나쳤어요. 돌 수와 창고까지의 거리가 같아야 합니다." : "창고에 못 미쳤어요. 돌 수와 창고까지의 거리가 같아야 합니다."),
            () => "3번은 창고까지 네 칸, 돌도 4개! **거리와 돌 수가 같은 구멍**을 먼저 찾아보세요."
          ),
        },
        {
          h: "빈 구멍에서 끝나면 잡기",
          d: "마지막 돌이 **비어 있던 내 구멍**에 떨어지면, 그 돌과 **맞은편 돌을 모두** 내 창고로 가져옵니다(맞은편이 비어 있으면 그 돌만). 가장 많이 잡는 구멍을 골라 보세요.",
          play: task(
            TAKE,
            (p) => p.captured > 1,
            (p) => (p.extra ? "한 번 더도 좋지만, 여기서는 잡을 수 있는 곳을 찾아보세요." : "마지막 돌이 빈 구멍에 떨어지지 않아요. 내 빈 구멍은 2번과 5번입니다."),
            (p) => `맞은편까지 **${p.captured}개**를 한꺼번에 가져왔어요! 거꾸로 상대의 빈 구멍 맞은편에 내 돌이 많으면 조심하세요.`
          ),
        },
        {
          h: "한쪽이 다 비면 끝",
          d: "누구든 자기 구멍 6개가 모두 비면 바로 끝나고, **남은 돌은 그 구멍 주인**이 가져갑니다. 끝날 때 내 쪽에 돌이 많이 남아 있으면 내 점수가 되는 거죠.",
          v: () => mini(SAVE, { mark: [6, 13] }) + G.row(G.chip("더 많이 모은 사람이 승리", "gold"), G.chip("24 : 24면 무승부")),
        },
      ],
    });
  }

  window.GameRegistry.register({
    id: "mancala",
    // Lobby badge: a wooden board with glass stones (original art).
    icon: `<rect width="40" height="40" rx="10" fill="#16393d"/>
      <rect x="3" y="9" width="34" height="22" rx="9" fill="#b9793f"/>
      <rect x="5.5" y="13" width="5" height="14" rx="2.5" fill="#6b3f1d"/><rect x="29.5" y="13" width="5" height="14" rx="2.5" fill="#6b3f1d"/>
      ${[15, 20, 25].map((x) => `<circle cx="${x}" cy="15.6" r="2.9" fill="#6b3f1d"/><circle cx="${x}" cy="24.4" r="2.9" fill="#6b3f1d"/>`).join("")}
      <circle cx="14.4" cy="15.2" r="1.5" fill="#5cc8f2"/><circle cx="20.6" cy="24.8" r="1.5" fill="#f2c14e"/><circle cx="25" cy="15.4" r="1.5" fill="#ef6f6c"/>
      <circle cx="32" cy="17" r="1.6" fill="#7bd389"/><circle cx="32" cy="21" r="1.6" fill="#f2c14e"/><circle cx="8" cy="23" r="1.6" fill="#b79bf2"/>`,
    view: "mancala",
    prefix: "mc",
    render,
    renderLobby,
    reset,
    handleEvent,
    rulesModal: "modal-rules-mancala",
    openTutorial,
    brief: {
      lines: [
        "내 구멍 하나의 돌을 모두 집어 **시계 반대 방향으로 한 알씩** 뿌립니다.",
        "마지막 돌이 **내 창고면 한 번 더**, 비어 있던 **내 구멍이면 맞은편 돌까지** 가져와요.",
        "한쪽 구멍이 다 비면 끝나고, **창고에 돌이 더 많은 사람**이 이깁니다.",
      ],
      pic: () => mini([4, 4, 0, 5, 5, 5, 1, 4, 4, 4, 4, 4, 4, 0], { mark: [6] }),
    },
    options: { showTips: true, turnTimer: true, defaultMaxPlayers: 2 },
  });
})();
