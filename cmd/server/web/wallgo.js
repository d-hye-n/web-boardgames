// 벽바둑 (wallgo) table UI. Rendered by app.js when room.gameId === "wallgo".
//
// Nothing is hidden, so the page keeps its own position, plays the moves of the
// match on it one by one, and works out by itself where a piece can go. A turn
// is picked in steps (piece, place, wall) and sent as one move.
(function () {
  const { $, W, esc, sendAction, tipSlot, still } = window.WBGUtil;

  const SIZE = 7;
  const CELLS = 49;
  const STEP = 230; // ms a piece takes for one cell (see .wg-piece)
  const RISE = 300; // ms a wall takes to stand
  const COLORS = ["#dc3c31", "#17559f", "#2a9a55", "#eeb02e"];
  const SIDE_NAME = ["위", "오른쪽", "아래", "왼쪽"];
  const ARROW = ["▲", "▶", "▼", "◀"];

  let room = null;
  let pos = null; // as shown
  let shown = 0; // moves played on it
  let busy = false;
  let run = 0; // of the animation; another number stops it
  let news = []; // events wait until the wall stands
  let rev = -1; // move shown while going over a finished match
  let sent = -1; // move already sent for this position
  let sel = null; // { id, to, brk }: the turn picked so far
  let breaking = false; // the hammer is out
  let pickedAt = 0; // when the last step was picked
  let kind = "square"; // the piece to place with shapes

  // ==================== RULES (see internal/game/wallgo/board.go) ====================
  // A wall is numbered by the cell west or north of it: east c, south 49 + c.
  const nameOf = (c) => "ABCDEFG"[c % SIZE] + (SIZE - Math.floor(c / SIZE));
  function wallAt(c, side) {
    if (side === 0) return c >= SIZE ? CELLS + c - SIZE : -1;
    if (side === 1) return c % SIZE < SIZE - 1 ? c : -1;
    if (side === 2) return c < CELLS - SIZE ? CELLS + c : -1;
    return c % SIZE ? c - 1 : -1;
  }
  const next = (c, side) => c + [-SIZE, 1, SIZE, -1][side];
  const SIDES = [0, 1, 2, 3];
  const pieceAt = (p, c) => p.pieces.find((x) => x.cell === c);
  const sidesOpen = (p, c, brk = -1) => SIDES.filter((s) => wallAt(c, s) >= 0 && (!p.walls.has(wallAt(c, s)) || wallAt(c, s) === brk));

  // Where a piece can go: [{ to, brk, path }]. brk is the wall it breaks.
  function reach(p, piece, withBreak) {
    const out = [{ to: piece.cell, brk: -1, path: [] }];
    const add = (to, brk, path) => out.some((d) => d.to === to && d.brk === brk) || out.push({ to, brk, path });
    for (const a of SIDES) {
      const w = wallAt(piece.cell, a);
      if (w < 0 || (p.walls.has(w) && !withBreak)) continue;
      const brk = p.walls.has(w) ? w : -1;
      const mid = next(piece.cell, a);
      if (pieceAt(p, mid)) continue;
      add(mid, brk, [mid]);
      for (const z of SIDES) {
        if (piece.kind === "square" && z !== a) continue;
        if (piece.kind === "round" && (z - a) % 2 === 0) continue;
        if (z === (a + 2) % 4) {
          add(piece.cell, brk, [mid, piece.cell]);
          continue;
        }
        const v = wallAt(mid, z);
        if (v < 0 || (p.walls.has(v) && (!withBreak || brk >= 0))) continue;
        const to = next(mid, z);
        if (!pieceAt(p, to)) add(to, p.walls.has(v) ? v : brk, [mid, to]);
      }
    }
    return out;
  }

  // The regions walls make: [{ cells, seats }].
  function regions(p) {
    const seen = Array(CELLS).fill(false);
    const out = [];
    for (let c = 0; c < CELLS; c++) {
      if (seen[c]) continue;
      const cells = [c];
      seen[c] = true;
      for (let i = 0; i < cells.length; i++)
        for (const s of SIDES) {
          const w = wallAt(cells[i], s);
          if (w < 0 || p.walls.has(w) || seen[next(cells[i], s)]) continue;
          seen[next(cells[i], s)] = true;
          cells.push(next(cells[i], s));
        }
      out.push({ cells, seats: [...new Set(p.pieces.filter((x) => cells.includes(x.cell)).map((x) => x.seat))] });
    }
    return out;
  }
  const land = (p, seat) => regions(p).reduce((n, r) => n + (r.seats.length === 1 && r.seats[0] === seat ? r.cells.length : 0), 0);
  const isOver = (p) => regions(p).every((r) => r.seats.length < 2);

  // Cells each seat reaches in fewer turns than all others.
  function firsts(p, seats) {
    const time = Array.from({ length: seats }, (_, s) => {
      const t = Array(CELLS).fill(99);
      const q = p.pieces.filter((x) => x.seat === s).map((x) => x.cell);
      const steps = Array(CELLS).fill(99);
      q.forEach((c) => (steps[c] = t[c] = 0));
      for (let i = 0; i < q.length; i++)
        for (const d of SIDES) {
          const w = wallAt(q[i], d);
          if (w < 0 || p.walls.has(w)) continue;
          const n = next(q[i], d);
          if (steps[n] < 99 || pieceAt(p, n)) continue;
          steps[n] = steps[q[i]] + 1;
          t[n] = Math.ceil(steps[n] / 2);
          q.push(n);
        }
      return t;
    });
    return time.map((mine, s) => mine.filter((t, c) => time.every((o, k) => k === s || t < o[c])).length);
  }

  const copy = (p) => ({ pieces: p.pieces.map((x) => ({ ...x })), walls: new Map(p.walls) });
  function apply(p, m) {
    if (m.from < 0) p.pieces.push({ id: p.pieces.length, seat: m.seat, cell: m.to, kind: !p.shapes ? "" : m.round ? "round" : "square" });
    else {
      pieceAt(p, m.from).cell = m.to;
      if (m.break >= 0) p.walls.delete(m.break);
      p.walls.set(m.wall, m.seat);
    }
    return p;
  }
  function startOf(g) {
    return { shapes: g.shapes, walls: new Map(), pieces: g.start.map((x, id) => ({ id, seat: x.seat, cell: x.cell, kind: g.shapes ? "round" : "" })) };
  }
  function after(g, n) {
    const p = startOf(g);
    g.moves.slice(0, n).forEach((m) => apply(p, m));
    return p;
  }

  // ==================== DRAWING ====================
  const OX = 38;
  const OY = 10;
  const at = (c) => [OX + (c % SIZE) * 100 + 50, OY + Math.floor(c / SIZE) * 100 + 50];
  const box = (c) => [OX + (c % SIZE) * 100, OY + Math.floor(c / SIZE) * 100];
  // The bar of a wall, `t` thick and `l` long.
  function bar(w, t, l, attrs) {
    const [x, y] = box(w % CELLS);
    const pad = (100 - l) / 2;
    return w < CELLS
      ? `<rect x="${x + 100 - t / 2}" y="${y + pad}" width="${t}" height="${l}" rx="${Math.min(t, l) / 5}" ${attrs}/>`
      : `<rect x="${x + pad}" y="${y + 100 - t / 2}" width="${l}" height="${t}" rx="${Math.min(t, l) / 5}" ${attrs}/>`;
  }
  // The light along the upper left side of a wall.
  const edge = (w) => {
    const [x, y] = box(w % CELLS);
    return w < CELLS ? `<rect x="${x + 95}" y="${y + 4}" width="2.5" height="92" class="edge"/>` : `<rect x="${x + 4}" y="${y + 95}" width="92" height="2.5" class="edge"/>`;
  };
  const wallSVG = (w, seat, cls = "") =>
    `<g class="wg-wall ${w < CELLS ? "up" : "flat"} ${cls}" data-wall="${w}" style="--c:${COLORS[seat]}">${bar(w, 12, 97, 'class="shade"')}${bar(w, 12, 97, 'class="side"')}${bar(w, 12, 97, 'class="top"')}${edge(w)}</g>`;
  const shape = (kind, r, cls) => (kind === "square" ? `<rect x="${-r}" y="${-r}" width="${2 * r}" height="${2 * r}" rx="${r * 0.16}" class="${cls}"/>` : `<circle r="${r}" class="${cls}"/>`);
  const pieceSVG = (x) => ["shade", "foot", "body"].map((cls) => shape(x.kind, x.kind === "square" ? 27 : 30, cls)).join("");
  const tilesSVG = (p) => {
    const owner = Array(CELLS).fill("");
    regions(p).forEach((r) => {
      if (r.seats.length === 1) r.cells.forEach((c) => (owner[c] = `own" style="--c:${COLORS[r.seats[0]]}`));
      else if (!r.seats.length) r.cells.forEach((c) => (owner[c] = "none"));
    });
    return owner.map((o, c) => `<rect x="${box(c)[0] + 4}" y="${box(c)[1] + 4}" width="93" height="93" class="wg-tile ${o}"/>`).join("");
  };
  const FRAME = `<image href="wallgo/board.webp" x="${OX - 10}" y="${OY - 10}" width="720" height="720"/>`;
  const LABELS = SIDES.concat(4, 5, 6)
    .map((i) => `<text x="${OX + i * 100 + 50}" y="746" class="wg-label">${"ABCDEFG"[i]}</text><text x="14" y="${OY + i * 100 + 58}" class="wg-label">${SIZE - i}</text>`)
    .join("");
  const VIEW = `viewBox="0 0 754 754"`;

  function build() {
    const el = $("wg-board");
    if (el.firstChild) return;
    el.innerHTML = `<svg ${VIEW}>${FRAME}${LABELS}<g id="wg-tiles"></g><g id="wg-marks"></g><g id="wg-walls"></g><g id="wg-pieces"></g><g id="wg-hits"></g></svg>`;
    const press = (e) => {
      // The second half of a double tap is not the next step.
      if (performance.now() - pickedAt < 350) return;
      const hit = e.target.closest("[data-do]");
      if (hit) choose(hit.dataset.do, Number(hit.dataset.arg));
      else if (sel) {
        cancel();
      }
    };
    el.addEventListener("click", press);
    el.addEventListener("keydown", (e) => {
      if ((e.key === "Enter" || e.key === " ") && e.target.dataset.do) {
        e.preventDefault();
        press(e);
      }
    });
  }

  const drawTiles = () => ($("wg-tiles").innerHTML = tilesSVG(pos));
  const drawWalls = () => ($("wg-walls").innerHTML = [...pos.walls].map(([w, seat]) => wallSVG(w, seat, w === lastWall() ? "last" : "")).join(""));
  const lastWall = () => {
    const m = room.game.moves[(rev >= 0 ? rev : shown) - 1];
    return m && m.from >= 0 ? m.wall : -1;
  };

  // The pieces stay on the page, so that they glide.
  function drawPieces(jump) {
    const g = $("wg-pieces");
    g.classList.toggle("jump", !!jump);
    [...g.children].forEach((el) => Number(el.dataset.id) >= pos.pieces.length && el.remove());
    pos.pieces.forEach((x) => {
      let el = g.querySelector(`[data-id="${x.id}"]`);
      if (!el) {
        g.insertAdjacentHTML("beforeend", `<g class="wg-piece" data-id="${x.id}" style="--c:${COLORS[x.seat]}"><g class="in">${pieceSVG(x)}</g></g>`);
        el = g.lastElementChild;
      }
      const [px, py] = at(sel && sel.id === x.id && sel.to >= 0 ? sel.to : x.cell);
      el.style.transform = `translate(${px}px, ${py}px)`;
      el.classList.toggle("picked", !!sel && sel.id === x.id);
      el.classList.toggle("can", myTurn() && !room.game.placing && x.seat === room.game.mySeat && !sel);
    });
    if (jump) {
      void g.getBoundingClientRect();
      g.classList.remove("jump");
    }
  }

  function draw(jump) {
    drawTiles();
    drawWalls();
    drawPieces(jump);
  }

  // What can be pressed now, and what the tip and the picked piece point at.
  function drawHits() {
    const g = room.game;
    const mine = myTurn();
    let marks = "";
    let hits = "";
    const hit = (what, arg, label, inner) => (hits += `<g class="wg-hit" data-do="${what}" data-arg="${arg}" role="button" tabindex="0" aria-label="${label}">${inner}</g>`);
    const cellHit = (what, c, label) => hit(what, c, label, `<rect x="${box(c)[0]}" y="${box(c)[1]}" width="100" height="100"/>`);
    const tip = mine && g.tip ? g.tip : null;
    if (mine && g.placing) {
      for (let c = 0; c < CELLS; c++) if (!pieceAt(pos, c)) cellHit("place", c, `${nameOf(c)}에 말 놓기`);
      if (tip) marks += halo(tip.to);
    } else if (mine) {
      const me = pos.pieces.filter((x) => x.seat === g.mySeat);
      const x = sel && pos.pieces[sel.id];
      if (!sel || sel.to < 0) {
        if (tip && !sel) marks += halo(tip.from) + (tip.to !== tip.from ? ghost(tip.to) : "");
        if (tip && !sel) marks += bar(tip.wall, 13, 84, 'class="wg-tipwall"');
        me.forEach((y) => cellHit("piece", y.cell, `${nameOf(y.cell)}의 내 말`));
      }
      if (x && sel.to < 0) {
        const ways = reach(pos, x, breaking);
        if (breaking && sel.brk < 0) {
          [...new Set(ways.map((d) => d.brk).filter((w) => w >= 0))].forEach((w) => {
            marks += bar(w, 25, 104, 'class="wg-crack"');
            hit("break", w, "이 벽 부수기", bar(w, 46, 92, ""));
          });
        } else {
          ways
            .filter((d) => d.brk === sel.brk)
            .forEach((d) => {
              const [px, py] = at(d.to);
              if (d.to !== x.cell) marks += `<circle cx="${px}" cy="${py}" r="15" class="wg-dot" style="--c:${COLORS[x.seat]}"/>`;
              if (tip && tip.from === x.cell && tip.to === d.to && tip.break === d.brk) marks += halo(d.to);
              if (d.to !== x.cell) cellHit("to", d.to, `${nameOf(d.to)}(으)로 이동`);
            });
        }
      }
      if (x && sel.to >= 0) {
        sidesOpen(pos, sel.to, sel.brk).forEach((s) => {
          const w = wallAt(sel.to, s);
          const best = tip && tip.from === x.cell && tip.to === sel.to && tip.break === sel.brk && tip.wall === w;
          marks += bar(w, 17, 84, `class="wg-slot ${best ? "best" : ""}" style="--c:${COLORS[x.seat]}"`);
          hit("wall", w, `${SIDE_NAME[s]}에 벽 세우기`, bar(w, 56, 78, ""));
        });
      }
    }
    $("wg-marks").innerHTML = marks;
    $("wg-hits").innerHTML = hits;
    // Slots and cracks lie over the walls and the piece's shadow.
    $("wg-walls").classList.toggle("dim", breaking && !!sel && sel.brk < 0);
    $("wg-walls").querySelectorAll("[data-wall]").forEach((el) => el.classList.toggle("broken", !!sel && Number(el.dataset.wall) === sel.brk));
  }
  const halo = (c) => `<rect x="${box(c)[0] + 7}" y="${box(c)[1] + 7}" width="86" height="86" rx="12" class="wg-halo"/>`;
  const ghost = (c) => `<circle cx="${at(c)[0]}" cy="${at(c)[1]}" r="22" class="wg-ghost"/>`;

  // ==================== PICKING A TURN ====================
  function choose(what, arg) {
    if (!myTurn()) return;
    const g = room.game;
    if (what === "place") {
      if (send("place", { to: arg, round: placingKind(g) === "round" })) window.SoundFX.dieHit("die", 0.4, sideOf(arg));
      return;
    }
    if (what === "piece") {
      const x = pieceAt(pos, arg);
      // Pressing the picked piece again does nothing: standing still has its button.
      if (sel && sel.id === x.id) return;
      sel = { id: x.id, to: -1, brk: -1 };
    } else if (what === "break") sel.brk = arg;
    else if (what === "to") {
      sel.to = arg;
      window.SoundFX.dieHit("die", 0.35, sideOf(arg));
    } else if (what === "wall") {
      const x = pos.pieces[sel.id];
      if (!send("move", { from: x.cell, to: sel.to, wall: arg, break: sel.brk })) return;
      // The wall is there at once; the server's state follows.
      $("wg-marks").innerHTML = bar(arg, 17, 98, `class="wg-slot sure" style="--c:${COLORS[x.seat]}"`);
      $("wg-hits").innerHTML = "";
      return;
    }
    pickedAt = performance.now();
    chrome();
  }

  // The picked piece may stay where it is, also after breaking a wall beside it.
  const canStay = () => !!sel && sel.to < 0 && !(breaking && sel.brk < 0);

  function cancel() {
    if (!sel || sent === room.game.moves.length) return;
    // One step back: the wall, then the piece.
    if (sel.to >= 0) sel.to = -1;
    else if (sel.brk >= 0) sel.brk = -1;
    else sel = null;
    chrome();
  }

  const placingKind = (g) => {
    if (!g.shapes) return "";
    if (g.players.length === 2) return "square";
    const mine = pos.pieces.filter((x) => x.seat === g.mySeat);
    return mine.length ? (mine[0].kind === "round" ? "square" : "round") : kind;
  };

  function send(type, payload) {
    if (sent === room.game.moves.length) return false;
    sent = room.game.moves.length;
    sendAction(type, payload);
    // Not taken (the clock ran out just then, or the line dropped): try again.
    const now = sent;
    setTimeout(() => {
      if (sent !== now || !room || room.game.moves.length !== now) return;
      sent = -1;
      if (!busy) chrome();
    }, 2500);
    return true;
  }

  const sideOf = (c) => ((c % SIZE) - 3) / 3;

  // ==================== MOVES OF THE MATCH ====================
  const pause = (ms) => new Promise((done) => setTimeout(done, ms));

  async function animate(m, id) {
    const live = () => id === run;
    const x = m.from >= 0 ? pieceAt(pos, m.from) : null;
    const ready = !!sel && x && sel.id === x.id && sel.to === m.to && sel.brk === m.break; // already there: my own turn
    const way = x ? reach(pos, x, m.break >= 0).find((d) => d.to === m.to && d.brk === m.break) : null;
    sel = null;
    breaking = false;
    if (!x) {
      apply(pos, m);
      drawPieces();
      $("wg-pieces").lastElementChild.classList.add("drop");
      window.SoundFX.dieHit("die", 0.5, sideOf(m.to));
      await pause(420);
      return;
    }
    if (m.break >= 0) {
      const el = $("wg-walls").querySelector(`[data-wall="${m.break}"]`);
      if (el) el.classList.add("crash");
      window.SoundFX.smash(sideOf(m.break % CELLS));
      await pause(320);
      if (!live()) return;
      pos.walls.delete(m.break);
      drawWalls();
    }
    if (!ready)
      for (const c of way ? way.path : [m.to]) {
        x.cell = c;
        drawPieces();
        window.SoundFX.dieHit("die", 0.3, sideOf(c));
        await pause(STEP);
        if (!live()) return;
      }
    x.cell = m.to;
    drawPieces();
    pos.walls.set(m.wall, m.seat);
    $("wg-walls").querySelectorAll(".last").forEach((el) => el.classList.remove("last"));
    $("wg-walls").insertAdjacentHTML("beforeend", wallSVG(m.wall, m.seat, "rise last"));
    window.SoundFX.dieHit("plank", 0.95, sideOf(m.wall % CELLS));
    await pause(RISE);
    if (!live()) return;
    const before = $("wg-tiles").querySelectorAll(".own, .none").length;
    drawTiles();
    if ($("wg-tiles").querySelectorAll(".own, .none").length > before) {
      window.SoundFX.turn();
      await pause(260);
    }
  }

  async function catchUp() {
    if (busy) return;
    busy = true;
    const id = ++run;
    while (room && id === run && shown < room.game.moves.length) {
      if (still() || room.game.moves.length - shown > 5) {
        jump(room.game.moves.length);
        break;
      }
      $("wg-marks").innerHTML = "";
      chrome();
      await animate(room.game.moves[shown], id);
      if (id !== run) return;
      shown++;
    }
    busy = false;
    if (id === run && room) arrived();
  }

  function jump(n) {
    pos = after(room.game, n);
    shown = n;
    sel = null;
    breaking = false;
    draw(true);
  }

  // Every move of the server is on the board.
  function arrived() {
    const g = room.game;
    drawWalls();
    drawTiles();
    news.splice(0).forEach((ev) => W().applyGameEvent(ev));
    chrome();
    if (g.finished) W().renderResultModal({ ...g, standings: g.standings.map((s) => ({ ...s, scoreLabel: `${s.score}칸` })) });
  }

  // ==================== RENDER ====================
  const myTurn = () => !!room && !busy && room.game.actor >= 0 && room.game.actor === room.game.mySeat && sent !== room.game.moves.length;

  function render(r) {
    if (!r.game) return;
    const g = r.game;
    if (room && pos && g.moves.length < shown) reset(); // a new match
    const first = !room || !pos;
    room = r;
    build();
    if (!g.finished) $("modal-result").classList.add("hidden");
    if (first) {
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

  function chrome() {
    const g = room.game;
    const mine = myTurn();
    const acting = busy ? g.moves[shown].seat : g.actor;
    const name = (s) => esc(g.players[s].name);
    if (!mine && sent !== g.moves.length) {
      sel = null;
      breaking = false;
    }
    $("wg-room-badge").textContent = `방 ${room.code}`;
    $("wg-move-badge").textContent = g.finished && !busy ? "게임 종료" : shown < g.total ? `말 놓기 ${shown + 1} / ${g.total}` : `${Math.min(shown, g.moves.length - (busy ? 1 : 0)) + 1}번째 수`;
    $("wg-spectator-badge").classList.toggle("hidden", g.mySeat >= 0);
    W().updateTimerBadge();

    let text;
    if (busy) text = `${name(acting)}님이 ${g.moves[shown].from < 0 ? "말을 놓습니다" : "움직입니다"}…`;
    else if (g.finished) text = "게임이 끝났습니다. 아래에서 한 수씩 되짚어 볼 수 있어요.";
    else if (g.actor !== g.mySeat) text = `${name(g.actor)}님이 ${g.placing ? "말 놓을 곳을 고르는" : "생각하는"} 중…`;
    else if (g.placing) text = "내 차례입니다. <b>빈 칸</b>을 눌러 말을 놓으세요.";
    else if (breaking && !sel) text = "🔨 벽을 부수고 지나갈 <b>내 말</b>을 고르세요.";
    else if (!sel) text = "내 차례입니다. 움직일 <b>내 말</b>을 고르세요.";
    else if (sel.to >= 0) text = "말 옆에 <b>벽을 세울 곳</b>을 고르세요.";
    else if (breaking && sel.brk < 0) text = reach(pos, pos.pieces[sel.id], true).some((d) => d.brk >= 0) ? "🔨 부술 <b>벽</b>을 고르세요." : "이 말 근처에는 부술 벽이 없어요. 다른 말을 고르세요.";
    else text = sel.brk >= 0 ? "벽을 부수고 <b>갈 곳</b>을 고르세요." : "<b>갈 곳</b>을 고르세요. 안 옮기려면 아래 <b>제자리</b>를 누르세요.";
    $("wg-banner").className = "turn-banner" + (mine ? " my-turn" : "");
    $("wg-banner-text").innerHTML = text;

    drawPieces();
    drawHits();
    renderBar(g, mine);
    renderPlayers(g, acting);
    renderTip(g, mine);
    renderMoves(g);
    if (g.finished && rev >= 0) $("wg-event-bar").textContent = ""; // it told how the match ended
    $("wg-log").innerHTML = (g.log || [])
      .slice()
      .reverse()
      .map((l) => `<div class="tb-log-item">${esc(l)}</div>`)
      .join("");
  }

  // The row under the board: tools of my turn, then the way back through the match.
  function renderBar(g, mine) {
    const el = $("wg-bar");
    const btn = (id, label, off, on) => `<button type="button" class="btn btn-sm ${on ? "btn-primary" : "btn-secondary"}" data-bar="${id}" ${off ? "disabled" : ""}>${label}</button>`;
    let html = "";
    if (g.finished && !busy) {
      const n = rev < 0 ? g.moves.length : rev;
      html = `${btn("prev", "◀ 이전", !n)}<b>${n} / ${g.moves.length}수</b>${btn("next", "다음 ▶", n >= g.moves.length)}`;
    } else if (g.mySeat >= 0 && g.placing && g.shapes && g.players.length > 2) {
      const now = placingKind(g);
      const fixed = pos.pieces.some((x) => x.seat === g.mySeat);
      html = btn("square", "■ 사각 말", !mine || (fixed && now !== "square"), now === "square") + btn("round", "● 원형 말", !mine || (fixed && now !== "round"), now === "round");
    } else if (g.mySeat >= 0 && !g.placing) {
      const p = g.players[g.mySeat];
      const stay = g.tip && sel && g.tip.from === g.tip.to && g.tip.from === pos.pieces[sel.id].cell && g.tip.break === sel.brk;
      html = btn("cancel", "↩ 되돌리기", !mine || !sel) + btn("stay", "📍 제자리", !mine || !canStay(), mine && canStay() && stay);
      if (g.players.length > 2) html += btn("hammer", p.canBreak ? "🔨 벽 부수기" : "🔨 부수기 씀", !mine || !p.canBreak || (sel && sel.to >= 0), breaking);
    }
    el.innerHTML = html;
    el.querySelectorAll("[data-bar]").forEach((b) => b.addEventListener("click", () => press(b.dataset.bar)));
  }

  function press(id) {
    const at = rev < 0 ? room.game.moves.length : rev;
    if (id === "prev") return goTo(at - 1);
    if (id === "next") return goTo(at + 1);
    if (id === "cancel") return cancel();
    if (id === "stay") {
      if (!canStay()) return;
      sel.to = pos.pieces[sel.id].cell;
      pickedAt = performance.now();
    } else if (id === "hammer") {
      breaking = !breaking;
      if (sel) sel.brk = -1;
    } else kind = id;
    chrome();
  }

  function renderPlayers(g, acting) {
    $("wg-players").innerHTML = g.players
      .map((p) => {
        const n = land(pos, p.seat);
        return `<div class="wg-player ${p.seat === acting ? "acting" : ""}" style="--c:${COLORS[p.seat]}"><i></i><span>${p.isBot ? "🤖 " : ""}${esc(p.name)}${p.seat === g.mySeat ? " (나)" : ""}</span>${
          g.players.length > 2 ? `<em title="벽 부수기">${p.canBreak ? "🔨" : "–"}</em>` : ""
        }<b>${n}<small>칸</small></b></div>`;
      })
      .join("");
  }

  const sideFrom = (c, w) => SIDES.find((s) => wallAt(c, s) === w);

  function renderTip(g, mine) {
    const el = $("wg-tip");
    const t = g.tip;
    const on = mine && !!t;
    tipSlot(el, on, room);
    if (!on) {
      el.innerHTML = "";
      return;
    }
    const m = { seat: g.mySeat, from: t.from, to: t.to, round: t.round, break: t.break, wall: t.wall };
    const then = apply(Object.assign(copy(pos), { shapes: g.shapes }), m);
    const what =
      t.from < 0
        ? `${g.shapes && g.players.length > 2 ? (t.round ? "원형 말을 " : "사각 말을 ") : ""}${nameOf(t.to)}에 놓기`
        : `${t.break >= 0 ? "🔨 " : ""}${t.from === t.to && t.break < 0 ? `${nameOf(t.from)} 제자리` : `${nameOf(t.from)} → ${nameOf(t.to)}`}, 벽은 ${SIDE_NAME[sideFrom(t.to, t.wall)]}`;
    const [a, b] = [firsts(pos, g.players.length), firsts(then, g.players.length)];
    const row = (v, label) =>
      `<div class="wg-share"><small>${label}</small><span>${v.map((n, s) => (n ? `<i style="--c:${COLORS[s]};flex-grow:${n}">${n}</i>` : "")).join("")}<i class="rest" style="flex-grow:${CELLS - v.reduce((x, y) => x + y, 0)}"></i></span></div>`;
    el.innerHTML = `<h3>💡 추천: ${what}</h3><p class="wg-why">${why(g, m, then, a, b)}</p>${row(a, "지금")}${row(b, "두면")}<p class="muted small">내 말이 상대보다 먼저 닿는 칸 수예요. 회색은 동시에 닿거나 아무도 못 가는 칸입니다.</p>`;
  }

  // Why the recommended move, as far as one move shows it.
  function why(g, m, then, a, b) {
    const me = g.mySeat;
    if (m.from >= 0 && isOver(then)) return "이 수로 모두 갈라져서 게임이 끝나요.";
    const [was, now] = [land(pos, me), land(then, me)];
    if (now > was) return `벽이 이어져서 내 땅이 ${now}칸으로 확정돼요.`;
    // Someone who can hardly get out any more.
    const room4 = (p, x) => reach(p, x, false).length;
    const caught = then.pieces.find((x) => x.seat !== me && room4(then, x) === 1 && pos.pieces[x.id] && room4(pos, pos.pieces[x.id]) > 1);
    if (caught) return `${esc(g.players[caught.seat].name)}님의 ${nameOf(caught.cell)} 말이 꼼짝 못 하게 돼요.`;
    const lose = Math.max(...a.map((n, s) => (s === me ? 0 : n - b[s])));
    const gain = b[me] - a[me];
    if (gain > 0 && lose > 0) return `내가 먼저 닿는 칸은 ${gain}칸 늘고, 상대는 ${lose}칸 줄어요.`;
    if (gain > 0) return `내가 먼저 닿는 칸이 ${gain}칸 늘어요.`;
    if (lose > 0) return `상대가 먼저 닿는 칸이 ${lose}칸 줄어요.`;
    if (was && gain <= 0 && now < was) return "급한 곳이 없어서, 내 땅을 조금 쓰고 차례를 넘기는 수예요.";
    return "당장 큰 이득은 없지만, 몇 수 앞까지 따져 보면 가장 유리해요.";
  }

  function renderMoves(g) {
    const upto = g.finished && rev >= 0 ? rev : shown;
    const rows = g.moves.slice(0, busy ? shown : undefined).map((m, i) => {
      const what = m.from < 0 ? `${g.shapes ? (m.round ? "● " : "■ ") : ""}${nameOf(m.to)} 놓기` : m.from === m.to ? `${nameOf(m.to)} 제자리` : `${nameOf(m.from)} → ${nameOf(m.to)}`;
      return `<div class="wg-move ${g.finished && !busy && i === upto - 1 ? "now" : ""}" style="--c:${COLORS[m.seat]}"><small>${i + 1}</small><span>${esc(g.players[m.seat].name)}</span><b>${what}</b><i>${m.from < 0 ? "" : ARROW[sideFrom(m.to, m.wall)]}${m.break >= 0 ? " 🔨" : ""}</i></div>`;
    });
    const el = $("wg-moves");
    el.innerHTML = rows.length ? rows.reverse().join("") : `<p class="muted small">아직 둔 수가 없어요.</p>`;
    const now = el.querySelector(".now");
    if (now) el.scrollTop = now.offsetTop - el.clientHeight / 2;
  }

  // Going over a finished match, one move at a time.
  async function goTo(n) {
    if (busy || !room || !room.game.finished || n < 0 || n > room.game.moves.length) return;
    const g = room.game;
    const from = rev < 0 ? g.moves.length : rev;
    rev = n;
    if (n === from + 1 && !still()) {
      busy = true;
      const id = ++run;
      shown = from;
      $("wg-bar").querySelectorAll("button").forEach((b) => (b.disabled = true));
      await animate(g.moves[from], id);
      if (id !== run) return;
      busy = false;
    } else pos = after(g, n);
    shown = g.moves.length;
    draw();
    chrome();
  }

  function reset() {
    run++;
    busy = false;
    room = null;
    pos = null;
    shown = 0;
    news = [];
    rev = -1;
    sent = -1;
    sel = null;
    breaking = false;
    kind = "square";
    $("wg-board").innerHTML = "";
  }

  document.addEventListener("DOMContentLoaded", () =>
    document.addEventListener("keydown", (e) => {
      if (e.key === "Escape" && room && !$("view-wallgo").classList.contains("hidden") && !document.querySelector(".modal:not(.hidden)")) cancel();
    })
  );

  // ==================== LOBBY ====================
  function renderLobby(room) {
    const wrap = $("lobby-wallgo-options");
    const show = room.gameId === "wallgo";
    wrap.classList.toggle("hidden", !show);
    if (!show) return;
    const dis = room.hostId === room.myId ? "" : "disabled";
    const shapes = !!(room.gameOptions && room.gameOptions.shapes);
    wrap.innerHTML = `
      <div class="tabula-lobby-head"><strong>🧱 벽바둑 설정</strong>
        <span class="tabula-balance">${shapes ? "사각 말은 곧게, 원형 말은 꺾어서 갑니다" : "모든 말이 어느 방향으로든 두 칸까지 갑니다"}</span></div>
      <div class="bj-selects"><label><b>말</b><select ${dis}><option value="">기본 (벽바둑)</option><option value="1" ${shapes ? "selected" : ""}>사각 · 원형 (벽바둑 2)</option></select></label></div>`;
    if (!dis) wrap.querySelector("select").addEventListener("change", (e) => W().send({ type: "update_settings", gameOptions: { shapes: !!e.target.value } }));
  }

  // ==================== TUTORIAL ====================
  const C = (s) => (SIZE - Number(s[1])) * SIZE + "ABCDEFG".indexOf(s[0]);
  // walls: "D4^ D5>" by seat; pieces: "D4 E5" by seat.
  function scene(pieces, walls) {
    const p = { walls: new Map(), pieces: [] };
    pieces.forEach((list, seat) => list.split(" ").filter(Boolean).forEach((c) => p.pieces.push({ id: p.pieces.length, seat, cell: C(c), kind: "" })));
    walls.forEach((list, seat) => list.split(" ").filter(Boolean).forEach((w) => p.walls.set(wallAt(C(w), "^>v<".indexOf(w[2])), seat)));
    return p;
  }
  function picture(p, extra = "") {
    const pieces = p.pieces.map((x) => `<g class="wg-piece" style="--c:${COLORS[x.seat]};transform:translate(${at(x.cell)[0]}px,${at(x.cell)[1]}px)"><g class="in">${pieceSVG(x)}</g></g>`).join("");
    return `<div class="wg-mini"><svg ${VIEW}>${FRAME}${tilesSVG(p)}${[...p.walls].map(([w, s]) => wallSVG(w, s)).join("")}${pieces}${extra}</svg></div>`;
  }
  const spot = (what, arg, label, inner) => `<g class="wg-hit" ${window.Guide.spot(what, arg, label)}>${inner}</g>`;

  // Choosing where to build around the first piece.
  const buildTask = (start, right, wrong, good) => ({
    init: () => ({ p: copy(start) }),
    view: (s, done) => {
      const c = s.p.pieces[0].cell;
      const slots = done
        ? ""
        : sidesOpen(s.p, c)
            .map((d) => {
              const w = wallAt(c, d);
              return bar(w, 17, 84, `class="wg-slot" style="--c:${COLORS[0]}"`) + spot("wall", d, `${SIDE_NAME[d]}에 벽 세우기`, bar(w, 56, 78, ""));
            })
            .join("");
      return picture(s.p, slots);
    },
    act(s, what, arg) {
      const p = copy(start);
      p.walls.set(wallAt(p.pieces[0].cell, Number(arg)), 0);
      if (Number(arg) !== right) return window.Guide.no(wrong(Number(arg)));
      s.p = p;
      return window.Guide.yes(good);
    },
    solve: [["wall", String(right)]],
  });

  function openTutorial() {
    const G = window.Guide;
    const WAY = scene(["D4"], ["D4^"]);
    WAY.pieces.push({ id: 1, seat: 1, cell: C("C4"), kind: "" });
    const GOAL = C("E5");
    const END = scene(["B6 C2", "F6 E3"], ["A4^ B4^ C4^ C5> C6> C4> C3> C2>", "C7> C1> E4^ F4^ G4^ D5> D6> D7> D4^"]);
    G.open({
      title: "🎓 벽바둑 튜토리얼",
      sub: "말을 옮기고, 벽을 세워 땅을 가두는 게임",
      steps: [
        {
          h: "벽으로 가둔 땅이 내 점수",
          d: "벽이 이어져서 **모두가 서로 갈라지면** 게임이 끝납니다. 그때 **내 말이 있는 땅의 칸 수**를 모두 더해서 가장 넓은 사람이 이겨요. 말이 없는 땅(어두운 칸)은 누구의 것도 아닙니다.",
          v: () => picture(END) + G.row(G.chip("빨강 21칸"), G.chip("파랑 25칸 승리", "gold"), G.chip("어두운 3칸은 주인 없음")),
        },
        {
          h: "말은 두 칸까지",
          d: "내 차례에는 말 하나를 상하좌우로 **두 칸까지** 옮깁니다. 중간에 꺾어도 되고, 제자리에 있어도 돼요. **벽과 다른 말은 지나갈 수 없습니다.** 빨간 말을 ★로 옮겨 보세요.",
          play: {
            init: () => ({ p: copy(WAY) }),
            view: (s, done) => {
              const [x, y] = at(GOAL);
              const cells = done ? "" : Array.from({ length: CELLS }, (_, c) => c).filter((c) => !pieceAt(s.p, c)).map((c) => spot("to", c, nameOf(c), `<rect x="${box(c)[0]}" y="${box(c)[1]}" width="100" height="100"/>`)).join("");
              return picture(s.p, (done ? "" : `<text x="${x}" y="${y + 19}" class="wg-star">★</text>`) + cells);
            },
            act(s, what, arg) {
              const c = Number(arg);
              if (c === GOAL) {
                s.p.pieces[0].cell = c;
                return G.yes("위쪽은 벽에 막혀 있으니, 오른쪽으로 한 칸 간 다음 위로 꺾었어요.");
              }
              if (reach(WAY, WAY.pieces[0], false).some((d) => d.to === c)) return G.no("거기도 갈 수 있어요! 이번에는 ★까지 가 보세요.");
              return G.no("거기는 못 가요. 벽과 말을 피해서 두 칸 안에 닿아야 합니다.");
            },
            solve: [["to", String(GOAL)]],
          },
        },
        {
          h: "옮긴 말 옆에 벽 하나",
          d: "말을 옮긴 다음에는 **그 말의 상하좌우 중 한 곳에 벽을 꼭** 세웁니다. 빨간 말이 있는 땅은 한 곳만 막으면 완성돼요. 어디에 세울까요?",
          play: buildTask(
            // The last gap is under the piece.
            scene(["B3", "E2"], ["A5^ B5^ C5^ C5> C4> C3> A3v C3v", ""]),
            2,
            () => "그 벽으로는 아래쪽이 아직 뚫려 있어요. 게다가 내 땅만 쪼개집니다.",
            "3 × 3, **9칸이 내 땅**으로 확정됐어요. 이제 상대는 들어올 수 없습니다."
          ),
        },
        {
          h: "벽 세 개에 둘러싸이면 위험",
          d: "파란 말은 이미 양옆이 막혔고, 아래는 판의 끝입니다. 마지막 한 곳까지 막으면 **한 칸에 갇혀** 버려요. 빨간 말로 가둬 보세요.",
          play: buildTask(
            scene(["D2", "D1"], ["C5^ B3>", "D1< D1> F4^"]),
            2,
            () => "그러면 파란 말이 위로 빠져나와요. 두 말 사이를 막아 보세요.",
            "파란 말은 **1칸짜리 땅**에 갇혔어요. 내 말도 벽 세 개로 둘러싸인 칸에 들어가지 않게 조심하세요."
          ),
        },
        {
          h: "인원에 따라 다른 점",
          d: "**2명**은 말이 4개씩이고 그중 2개는 자리가 정해져 있습니다. **3-4명**은 2개씩이고, 한 판에 한 번 **벽을 부수고** 지나갈 수 있어요. 말은 첫 사람부터 놓고, 끝까지 가면 거꾸로 돌아옵니다.",
          v: () => picture(scene(["F2 B6", "F6 B2"], [])) + G.row(G.chip("벽 부수기 🔨 3-4명", "gold"), G.chip("동점이면 가장 큰 땅이 넓은 사람")),
        },
      ],
    });
  }

  window.GameRegistry.register({
    id: "wallgo",
    // Lobby badge: tiles, two pieces and the walls between them (original art).
    icon: `<rect width="40" height="40" rx="10" fill="#7d6247"/><rect x="4" y="4" width="32" height="32" fill="#a3876a"/>
      <path d="M4 4h10.7v10.7H4z" fill="#c0594a"/><path d="M25.3 14.7H36V36H25.3z" fill="#4f6d95"/>
      <path d="M14.7 4v32M25.3 4v32M4 14.7h32M4 25.3h32" stroke="#3d2e20" stroke-width="1.2"/>
      <path d="M14.7 4v10.7H4" fill="none" stroke="#dc3c31" stroke-width="2.6"/><path d="M36 14.7H25.3V36" fill="none" stroke="#17559f" stroke-width="2.6"/>
      <circle cx="9.2" cy="9.2" r="3.4" fill="#dc3c31"/><circle cx="30.8" cy="30.6" r="3.4" fill="#17559f"/>`,
    view: "wallgo",
    prefix: "wg",
    render,
    renderLobby,
    reset,
    handleEvent,
    rulesModal: "modal-rules-wallgo",
    openTutorial,
    seatColors: COLORS,
    brief: {
      lines: [
        "말 하나를 상하좌우로 **두 칸까지** 옮깁니다. 벽과 다른 말은 못 지나가요.",
        "옮긴 말의 **옆에 벽 하나**를 꼭 세웁니다.",
        "벽으로 모두가 갈라지면 끝! **내 말이 있는 땅**이 가장 넓은 사람이 이깁니다.",
      ],
      pic: () => picture(scene(["B6 C2", "F6 E3"], ["A4^ B4^ C4^ C5> C6> C4> C3> C2>", "C7> C1> E4^ F4^ G4^ D5> D6> D7> D4^"])),
    },
    options: { showTips: true, turnTimer: true, defaultMaxPlayers: 2 },
  });
})();
