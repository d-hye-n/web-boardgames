// 하룻밤 늑대인간: the night played again when the game is over. The server
// sends every moment ("beat") with the table as it lay right after it; this
// moves the cards from one to the next.
(function () {
  const { $, esc, still } = window.WBGUtil;
  const MARKS = { vampire: "🧛", fear: "😱", bat: "🦇", disease: "🤢", love: "💘", traitor: "🐍", assassin: "🎯" };
  const VOTE_MS = 450; // from one vote to the next

  let S = null; // the replay on screen

  const sfx = (name) => window.SoundFX[name]();
  const playing = () => S && S.timer !== null;

  // ---- Where everything lies -------------------------------------------

  // Seats per side of the table: [mine, each side, opposite]. Mine is odd, so
  // the viewer sits in the middle of it.
  function sides(n, narrow) {
    if (n === 3) return [1, 0, 2];
    if (narrow) return n <= 6 ? [1, 1, n - 3] : n <= 8 ? [1, 2, n - 5] : n <= 10 ? [3, 2, n - 7] : [3, 3, n - 9];
    return n <= 7 ? [1, 1, n - 3] : n <= 10 ? [3, 1, n - 5] : [5, 1, n - 7];
  }

  const midLabel = (k, short) => (k === 3 ? (short ? "늑대" : "늑대 자리") : `${short ? "" : "가운데 "}${k + 1}${short ? "번" : ""}`);

  function measure() {
    const w = S.stage.clientWidth;
    const narrow = w < 560;
    const [near, side, far] = sides(S.n, narrow);
    const rows = side + 2;
    const room = Math.max(400, Math.min(470, window.innerHeight - 372));
    const h = narrow ? Math.max(3, rows) * 104 : room;
    const rowH = h / Math.max(3, rows);
    const ch = Math.min(84, rowH - 44);
    const cw = Math.round(ch * (narrow ? 0.7 : 0.74));
    const colW = Math.min(far < 3 ? 230 : 150, w / Math.max(near, far, 3));
    // Card centers; the name goes under the card.
    const y = (row) => rowH * row + 8 + ch / 2;
    const across = (k, i) => w / 2 + (i - (k - 1) / 2) * (k > 1 ? Math.min(colW, w / k) : 0);
    const edge = narrow ? 36 : Math.min(colW, w / 3) / 2;
    const last = Math.max(3, rows) - 1;
    const bow = narrow ? 0 : 14; // the ends of a side come toward the middle
    const curve = (k, i) => (k > 1 ? bow * ((i - (k - 1) / 2) / ((k - 1) / 2)) ** 2 : 0);
    // From my seat on to the right (seat + 1), round the table.
    const spots = [];
    for (let i = (near - 1) / 2; i < near; i++) spots.push([across(near, i), y(last) - curve(near, i)]);
    for (let i = side; i > 0; i--) spots.push([w - edge, y(i)]);
    for (let i = far - 1; i >= 0; i--) spots.push([across(far, i), y(0) + curve(far, i)]);
    for (let i = 1; i <= side; i++) spots.push([edge, y(i)]);
    for (let i = 0; i < (near - 1) / 2; i++) spots.push([across(near, i), y(last) - curve(near, i)]);
    const at = [];
    for (let s = 0; s < S.n; s++) at[s] = spots[(s - S.me + S.n) % S.n];
    const mid = S.total - S.n;
    const gap = Math.min(cw + 14, (w - 2 * edge - cw - 8) / mid);
    for (let i = 0; i < mid; i++) at[S.n + i] = [w / 2 + (i - (mid - 1) / 2) * gap, (y(0) + y(last)) / 2];
    S.at = at;
    S.stage.style.height = `${h}px`;
    S.stage.style.setProperty("--cw", `${cw}px`);
    S.stage.style.setProperty("--ch", `${ch}px`);
    S.ch = ch;
    S.lines.setAttribute("viewBox", `0 0 ${w} ${h}`);
    const put = (el, [x, yy]) => {
      el.style.left = `${x}px`;
      el.style.top = `${yy}px`;
    };
    S.spots.forEach((el, p) => {
      put(el, at[p]);
      const beside = p < S.n && (at[p][0] === edge || at[p][0] === w - edge) && at[p][1] !== y(0) && at[p][1] !== y(last);
      el.style.setProperty("--sw", `${Math.floor(p >= S.n ? gap : beside ? 2 * edge : colW) - 3}px`);
      if (p >= S.n) el.querySelector("b").textContent = midLabel(p - S.n, narrow);
    });
    // Beside the table, the story ends on the same line.
    const wide = matchMedia("(min-width: 961px)").matches;
    S.story.style.height = wide ? `${S.box.parentElement.offsetHeight - (S.story.parentElement.offsetHeight - S.story.offsetHeight)}px` : "";
  }

  // ---- Building the table ------------------------------------------------

  function build(g, box, story, ui) {
    const first = g.replay[0];
    const n = g.players.length;
    box.innerHTML = `
      <div class="or-stage"><svg class="or-lines" aria-hidden="true"></svg></div>
      <div class="or-bar">
        <button type="button" class="or-btn" data-or="first" aria-label="처음부터">⏮</button>
        <button type="button" class="or-btn" data-or="prev" aria-label="이전">◀</button>
        <button type="button" class="or-btn main" data-or="play"></button>
        <button type="button" class="or-btn" data-or="next" aria-label="다음">▶</button>
        <span class="or-count"></span>
        <button type="button" class="or-btn" data-or="speed" aria-label="속도">1배속</button>
        <button type="button" class="btn btn-gold btn-sm or-result" data-or="result">🏆 결과 보기</button>
      </div>`;
    S = { g, ui, n, me: g.mySeat >= 0 ? g.mySeat : 0, total: first.pos.length, i: -1, reached: 0, timer: null, speed: 1, live: false };
    S.box = box;
    S.story = story;
    S.stage = box.querySelector(".or-stage");
    S.lines = box.querySelector(".or-lines");
    S.spots = first.pos.map((_, p) => {
      const el = document.createElement("div");
      el.className = `or-spot ${p < n ? "" : "mid"} ${p === g.mySeat ? "me" : ""}`;
      el.innerHTML = `<div class="or-top"></div><div class="or-foot"><b>${p < n ? esc(g.players[p].name) : ""}</b>${p < n ? `<small>처음 ${esc(ui.role(first.roles[p]))}</small>` : ""}</div>`;
      S.stage.appendChild(el);
      return el;
    });
    S.cards = first.roles.map(() => {
      const el = document.createElement("div");
      el.className = "or-card";
      S.stage.appendChild(el);
      return el;
    });
    S.voters = (g.results || []).filter((r) => r.vote >= 0);
    S.voteAt = g.replay.findIndex((b) => b.kind === "vote");
    // The same story in words; a line jumps to its moment.
    const mark = g.replay.findIndex((b) => b.kind === "mark");
    const heads = { 1: mark > 0 ? "🌆 황혼" : "🌙 밤", [mark + 1]: "🌙 밤", [S.voteAt]: "☀️ 투표" };
    if (mark < 0) heads[1] = "🌙 밤";
    if (S.voteAt === 1) delete heads[0];
    story.innerHTML = g.replay
      .map((b, i) => {
        const votes = b.kind === "vote" ? `<small>${S.voters.map((r) => `${esc(g.players[r.seat].name)} → ${esc(g.players[r.vote].name)}`).join(" · ")}</small>` : "";
        return `${i && heads[i] ? `<div class="or-head" data-i="${i}">${heads[i]}</div>` : ""}<button type="button" class="or-line ${b.kind}" data-i="${i}"><i>${b.icon}</i><span>${esc(b.text)}${votes}</span></button>`;
      })
      .join("");
    story.onclick = (e) => {
      const b = e.target.closest(".or-line");
      if (b) go(Number(b.dataset.i));
    };
    box.querySelector(".or-bar").onclick = (e) => {
      const b = e.target.closest("[data-or]");
      if (b) press(b.dataset.or);
    };
    measure();
    new ResizeObserver(() => {
      if (!S || S.box !== box || !box.isConnected || S.width === S.stage.clientWidth || !S.stage.clientWidth) return;
      S.width = S.stage.clientWidth;
      measure();
      show(S.i, false);
    }).observe(S.stage);
    S.width = S.stage.clientWidth;
  }

  // ---- One moment --------------------------------------------------------

  const svgPath = (a, b, cls, delay) => {
    const [x1, y1] = S.at[a];
    const [x2, y2] = S.at[b];
    const d = Math.hypot(x2 - x1, y2 - y1) || 1;
    const r = S.ch * 0.5;
    const ux = (x2 - x1) / d;
    const uy = (y2 - y1) / d;
    const bend = Math.min(34, d * 0.16);
    const from = [x1 + ux * r * 0.6, y1 + uy * r * 0.6];
    const to = [x2 - ux * r, y2 - uy * r];
    const c = [(x1 + x2) / 2 - uy * bend, (y1 + y2) / 2 + ux * bend];
    // The arrow head follows the end of the curve.
    const a2 = Math.atan2(to[1] - c[1], to[0] - c[0]);
    const wing = (t) => `${to[0] - 11 * Math.cos(a2 + t)} ${to[1] - 11 * Math.sin(a2 + t)}`;
    return `<g class="${cls}" style="--d:${delay}ms"><path pathLength="1" d="M${from} Q${c} ${to}"/><path class="tip" d="M${wing(0.5)} L${to} L${wing(-0.5)}"/></g>`;
  };

  // Shows beat i; moving: play what changed since the one before.
  function show(i, moving) {
    const beats = S.g.replay;
    const b = beats[i];
    const before = S.i >= 0 ? beats[S.i] : null;
    const move = moving && !still();
    S.i = i;
    S.reached = Math.max(S.reached, i);
    const votes = i >= S.voteAt && S.voteAt >= 0;
    const dead = new Set();
    beats.slice(0, i + 1).forEach((x) => x.kind === "death" && x.at && x.at.forEach((s) => dead.add(s)));
    const end = b.kind === "end";
    const act = new Set(b.seats || []);
    const hit = new Set(b.at || []);
    const res = {};
    (S.g.results || []).forEach((r) => (res[r.seat] = r));
    S.stage.classList.toggle("still", !move);
    S.ui.caption(b, !votes);

    S.spots.forEach((el, p) => {
      const seat = p < S.n;
      el.classList.toggle("actor", seat && act.has(p));
      el.classList.toggle("hit", hit.has(p) && !act.has(p) && b.kind !== "death");
      el.classList.toggle("dead", seat && dead.has(p));
      el.classList.toggle("win", end && seat && !!res[p] && res[p].winner);
      el.classList.toggle("lose", end && seat && !!res[p] && !res[p].winner);
      if (!seat) return;
      const was = (key) => (before && before[key] ? before[key][p] : "");
      const tag = (icon, title, fresh) => `<i class="${fresh ? "new" : ""}" title="${esc(title)}">${icon}</i>`;
      let top = "";
      if ((b.shields || []).includes(p)) top += tag("🛡️", "방패", !(before && (before.shields || []).includes(p)));
      if (b.arts[p]) top += tag("🏺", b.arts[p], was("arts") !== b.arts[p]);
      if (b.marks && MARKS[b.marks[p]]) top += tag(MARKS[b.marks[p]], S.ui.mark(b.marks[p]), was("marks") !== b.marks[p]);
      let pips = "";
      if (votes) S.voters.forEach((r, k) => r.vote === p && (pips += `<u style="--d:${b.kind === "vote" ? k * VOTE_MS + 300 : 0}ms" class="${b.kind === "vote" ? "new" : ""}"></u>`));
      el.firstChild.innerHTML = `<span>${top}</span>${pips ? `<span class="or-votes">${pips}</span>` : ""}${dead.has(p) ? `<em>💀</em>` : end && res[p] && res[p].winner ? `<em class="cup">🏆</em>` : ""}`;
    });

    let moved = 0;
    b.pos.forEach((card, p) => {
      const el = S.cards[card];
      const role = b.roles[card];
      if (el.dataset.role !== role) {
        const m = S.ui.meta(role);
        el.innerHTML = `<b>${m.icon}</b><small>${esc(m.name)}</small>`;
        el.dataset.team = S.ui.team(m.team);
        if (move && el.dataset.role) el.animate([{ transform: "rotateY(90deg) scale(1.2)" }, { transform: "none" }], { duration: 500, delay: 350, fill: "backwards", easing: "ease-out" });
        el.dataset.role = role;
      }
      const [x, y] = S.at[p];
      const [ox, oy] = [parseFloat(el.style.left), parseFloat(el.style.top)];
      el.style.left = `${x}px`;
      el.style.top = `${y}px`;
      el.classList.toggle("dead", p < S.n && dead.has(p));
      el.classList.toggle("look", hit.has(p) && b.kind === "act");
      if (!move) el.getAnimations().forEach((a) => a.cancel());
      if (move && before && before.pos[p] !== card) {
        // Each card flies its own side of the straight line, so two that swap
        // pass each other.
        moved++;
        const dx = ox - x;
        const dy = oy - y;
        const d = Math.hypot(dx, dy) || 1;
        const bow = Math.min(52, d * 0.28);
        el.animate(
          [
            { transform: `translate(${dx}px, ${dy}px)`, zIndex: 9 },
            { transform: `translate(${dx / 2 - (dy / d) * bow}px, ${dy / 2 + (dx / d) * bow}px) scale(1.22)`, zIndex: 9 },
            { transform: "none", zIndex: 9 },
          ],
          { duration: 1000 / S.speed, delay: 550 / S.speed, fill: "backwards", easing: "ease-in-out" }
        );
      } else if (move && b.kind === "deal") {
        el.animate([{ transform: "rotateY(90deg)", opacity: 0 }, { transform: "none", opacity: 1 }], { duration: 420, delay: 250 + p * 90, fill: "backwards", easing: "ease-out" });
      }
    });

    let lines = "";
    if (b.kind === "vote") lines = S.voters.map((r, k) => svgPath(r.seat, r.vote, "vote", k * VOTE_MS)).join("");
    else if (b.kind === "wake" && b.seats.length > 1) b.seats.forEach((s, k) => b.seats.slice(k + 1).forEach((t) => (lines += svgPath(s, t, "mate", 0))));
    else (b.seats || []).forEach((s) => hit.size <= 4 && (b.at || []).forEach((t) => t !== s && (lines += svgPath(s, t, b.kind === "death" ? "shot" : "act", 0))));
    S.lines.innerHTML = lines;

    S.story.querySelectorAll("[data-i]").forEach((el) => {
      const k = Number(el.dataset.i);
      el.classList.toggle("later", k > S.reached);
      el.classList.toggle("on", k === i && el.classList.contains("or-line"));
      if (k === i && el.classList.contains("on")) {
        const box = S.story;
        const top = el.offsetTop - box.clientHeight / 2 + el.offsetHeight / 2;
        box.scrollTo({ top, behavior: move ? "smooth" : "auto" });
      }
    });
    S.box.querySelector(".or-count").textContent = `${i + 1} / ${beats.length}`;
    bar();

    if (move) {
      if (moved) setTimeout(() => playSound("clack"), 1400 / S.speed);
      else if (b.kind === "vote") S.voters.forEach((_, k) => setTimeout(() => playSound("clack"), k * VOTE_MS + 300));
      else if (b.kind === "death") sfx("hold");
      else if (end) sfx("score");
    }
    return moved;
  }

  const playSound = (name) => S && S.box.offsetParent && sfx(name);

  // ---- Playing -----------------------------------------------------------

  function bar() {
    const b = S.box.querySelector('[data-or="play"]');
    const done = S.i === S.g.replay.length - 1;
    b.textContent = playing() ? "⏸ 멈추기" : done ? "🔁 다시 보기" : "▶ 이어 보기";
    S.box.querySelector('[data-or="prev"]').disabled = S.box.querySelector('[data-or="first"]').disabled = S.i <= 0;
    S.box.querySelector('[data-or="next"]').disabled = done;
  }

  // How long a moment stays: time to read it and to see it happen.
  function hold(b, moved) {
    if (b.kind === "vote") return S.voters.length * VOTE_MS + 2200;
    const read = 1100 + b.text.length * 45;
    return Math.max(b.kind === "deal" ? 3200 : b.kind === "end" ? 3200 : 2200, read) + (moved ? 800 : 0);
  }

  function stop() {
    if (!S) return;
    clearTimeout(S.timer);
    S.timer = null;
  }

  function wait(ms) {
    clearTimeout(S.timer);
    const mine = S;
    S.timer = setTimeout(() => {
      if (S !== mine) return;
      if (!S.box.offsetParent) return stop(); // left the table
      if (document.hidden) return wait(400); // nobody is looking
      if (S.i < S.g.replay.length - 1) {
        const moved = show(S.i + 1, true);
        wait(hold(S.g.replay[S.i], moved) / S.speed);
      } else {
        stop();
        bar();
        if (S.live) S.ui.result();
        S.live = false;
      }
    }, ms);
  }

  function play(from) {
    const moved = show(from, true);
    wait(hold(S.g.replay[from], moved) / S.speed);
    bar();
  }

  // A jump stops the playing; one step on still shows its movement.
  function go(i) {
    stop();
    show(i, i === S.i + 1);
    bar();
  }

  function press(what) {
    const last = S.g.replay.length - 1;
    if (what === "first") play(0);
    else if (what === "prev") go(Math.max(0, S.i - 1));
    else if (what === "next") go(Math.min(last, S.i + 1));
    else if (what === "play") {
      if (playing()) {
        stop();
        bar();
      } else if (S.i === last) play(0);
      else play(S.i + 1);
    } else if (what === "speed") {
      S.speed = S.speed === 1 ? 2 : 1;
      S.box.querySelector('[data-or="speed"]').textContent = `${S.speed}배속`;
    } else if (what === "result") {
      stop();
      S.live = false;
      bar();
      S.ui.result();
    }
  }

  window.OneNightReplay = {
    // live: the game just ended here, so play it and then show the result.
    // Otherwise the last moment is shown and the player may go back.
    start(g, box, story, ui, live) {
      stop();
      build(g, box, story, ui);
      if (live) {
        S.live = true;
        play(0);
      } else {
        S.reached = g.replay.length - 1;
        show(g.replay.length - 1, false);
      }
    },
    end() {
      stop();
      S = null;
    },
  };
})();
