// Shared step-by-step tutorial ("guide") used by every game except Yacht and
// 캄차카, which bring their own: one modal, one look — progress dots, a step
// badge, a heading, a short text and the step on the felt.
//
// Guide.open({ title, sub, steps: [{ h, d, v } | { h, d, play }] })
//   d is plain text; **bold** is the only markup.
//   v: () => html          a picture.
//   play: {                something to do. Nothing talks to the server.
//     init: () => state,
//     view: (state, done) => html,   // data-gd="what" data-arg="x" is clickable
//     act: (state, what, arg) => Guide.yes(msg) | Guide.no(msg) | Guide.say(msg) | null,
//     key?: (event) => [what, arg] | null,
//     solve: [[what, arg], ...] | (state) => the same,   // played for "정답 보기"
//   }
// The small helpers below draw the pieces games use in their pictures.
(function () {
  const { $, esc } = window.WBGUtil;
  const rich = (s) => esc(s).replace(/\*\*(.+?)\*\*/g, "<strong>$1</strong>");
  const yes = (msg) => ({ kind: "good", msg });
  const no = (msg) => ({ kind: "hint", msg });
  const say = (msg) => ({ kind: "say", msg }); // on the right track
  const MARK = { good: "✅", hint: "💬", say: "👉" };

  let cur = null;
  let idx = 0;
  let state = null; // of a step to play
  let feedback = null;
  let demo = null; // timer while the answer is being shown

  const play = () => cur.steps[idx].play;
  const done = () => !!feedback && feedback.kind === "good";

  function begin(i) {
    clearTimeout(demo);
    demo = null;
    idx = i;
    state = play() ? play().init() : null;
    feedback = null;
    draw();
  }

  function draw() {
    const steps = cur.steps;
    const s = steps[idx];
    $("guide-title").textContent = cur.title;
    $("guide-sub").textContent = cur.sub || "";
    $("guide-sub").classList.toggle("hidden", !cur.sub);
    $("guide-dots").innerHTML = steps
      .map((_, i) => `<div class="tut-dot ${i < idx ? "done" : i === idx ? "active" : ""}"></div>`)
      .join("");
    $("guide-badge").textContent = `STEP ${idx + 1}/${steps.length}${s.play ? " · 직접 해 보기" : ""}`;
    $("guide-heading").textContent = s.h;
    $("guide-desc").innerHTML = rich(s.d);
    const vis = $("guide-visual");
    const on = document.activeElement;
    const held = on && vis.contains(on) && on.dataset.gd ? [on.dataset.gd, on.dataset.arg || ""] : null;
    vis.innerHTML = s.play ? s.play.view(state, done()) : s.v ? s.v() : "";
    vis.classList.toggle("hidden", !s.v && !s.play);
    if (held) {
      const el = [...vis.querySelectorAll("[data-gd]")].find((x) => x.dataset.gd === held[0] && (x.dataset.arg || "") === held[1]);
      if (el) el.focus({ preventScroll: true });
    }

    const fb = $("guide-feedback");
    fb.className = `gd-feedback ${s.play ? (feedback ? feedback.kind : "") : steps.some((x) => x.play) ? "invisible" : "hidden"}`;
    fb.innerHTML = feedback ? `${MARK[feedback.kind]} ${rich(feedback.msg)}` : `<span class="gd-wait">판을 눌러 보면 여기에서 알려 드려요.</span>`;

    const last = idx === steps.length - 1;
    $("guide-prev").disabled = idx === 0;
    const help = $("guide-help");
    help.classList.toggle("invisible", !s.play);
    help.textContent = done() ? "↺ 다시 해 보기" : "💡 정답 보기";
    help.disabled = !!demo;
    const next = $("guide-next");
    next.textContent = last ? "끝내기" : s.play && !done() ? "건너뛰기 →" : "다음 →";
    next.className = `btn ${s.play && !done() ? "btn-ghost-dark" : "btn-primary"}`;
  }

  function act(what, arg) {
    if (!play() || done()) return;
    feedback = play().act(state, what, arg) || null;
    if (done()) window.SoundFX.score();
    else window.SoundFX.hold(!feedback || feedback.kind !== "hint");
    draw();
  }

  // Shows the answer one move at a time, from the start of the step.
  function showAnswer() {
    begin(idx);
    const list = typeof play().solve === "function" ? play().solve(state) : play().solve;
    let i = 0;
    const next = () => {
      demo = null;
      const [what, arg] = list[i++];
      act(what, arg === undefined ? undefined : String(arg));
      if (i < list.length && !done()) demo = setTimeout(next, 650);
      draw();
    };
    next();
  }

  // Every step gets the room the tallest one needs, so the buttons stay put.
  function settle() {
    const desc = $("guide-desc");
    const vis = $("guide-visual");
    desc.style.minHeight = vis.style.minHeight = "";
    let a = 0;
    let b = 0;
    // Twice: a scrollbar that this brings in narrows the text.
    for (let pass = 0; pass < 2; pass++) {
      cur.steps.forEach((_, i) => {
        begin(i);
        a = Math.max(a, desc.offsetHeight);
        b = Math.max(b, vis.offsetHeight);
      });
      desc.style.minHeight = `${a}px`;
      vis.style.minHeight = `${b}px`;
    }
  }

  function open(def) {
    cur = def;
    $("modal-guide").classList.remove("hidden");
    settle();
    begin(0);
  }

  document.addEventListener("DOMContentLoaded", () => {
    const vis = $("guide-visual");
    const press = (e) => {
      const el = e.target.closest("[data-gd]");
      if (!el || el.disabled || demo) return false;
      act(el.dataset.gd, el.dataset.arg);
      return true;
    };
    vis.addEventListener("click", press);
    $("guide-help").addEventListener("click", () => (done() ? begin(idx) : showAnswer()));
    $("guide-prev").addEventListener("click", () => cur && idx > 0 && begin(idx - 1));
    $("guide-next").addEventListener("click", () => {
      if (!cur) return;
      if (idx < cur.steps.length - 1) begin(idx + 1);
      else $("modal-guide").classList.add("hidden");
    });
    document.addEventListener("keydown", (e) => {
      if (!cur || $("modal-guide").classList.contains("hidden")) return;
      const hit = play() && play().key && !done() && !demo ? play().key(e) : null;
      if (hit) {
        e.preventDefault();
        act(hit[0], String(hit[1]));
      } else if ((e.key === "Enter" || e.key === " ") && vis.contains(e.target) && e.target.tagName !== "BUTTON") {
        if (press(e)) e.preventDefault(); // a spot drawn in SVG
      } else if (e.key === "ArrowRight" && !play()) $("guide-next").click();
      else if (e.key === "ArrowLeft" && !play()) $("guide-prev").click();
    });
  });

  // ---- picture helpers ----
  const TEAM = {
    village: ["마을", "village"],
    wolf: ["늑대", "wolf"],
    vampire: ["뱀파이어", "wolf"],
    solo: ["제3세력", "solo"],
    tanner: ["무두장이", "solo"],
    assassin: ["암살자", "solo"],
  };
  const row = (...parts) => `<div class="gd-row">${parts.join("")}</div>`;
  const cap = (text) => `<p class="gd-cap">${rich(text)}</p>`;
  const arrow = (sym = "→") => `<span class="gd-arrow">${esc(sym)}</span>`;
  const chip = (text, cls = "") => `<span class="gd-chip ${cls}">${rich(text)}</span>`;
  // A role card: face up with icon, name and a team stripe.
  const card = (icon, name, team = "village", note = "") => {
    const [label, cls] = TEAM[team] || TEAM.village;
    return `<div class="gd-card ${cls}"><span class="gd-card-icon">${icon}</span><b>${esc(name)}</b><small>${note ? esc(note) : label}</small></div>`;
  };
  const back = (label = "") => `<div class="gd-card back"><span class="gd-card-icon">🂠</span>${label ? `<small>${esc(label)}</small>` : ""}</div>`;
  const player = (name, extra = "") => `<span class="gd-player">👤 ${esc(name)}${extra}</span>`;

  // Things to press in a step to play: a button, and the attributes of a spot
  // drawn in SVG.
  const btn = (what, arg, label, cls = "", off = false) =>
    `<button type="button" class="gd-btn ${cls}" data-gd="${what}" data-arg="${esc(arg)}" ${off ? "disabled" : ""}>${label}</button>`;
  const spot = (what, arg, label) => `data-gd="${what}" data-arg="${esc(arg)}" role="button" tabindex="0" aria-label="${esc(label)}"`;

  // Someone at the table, to press or just to show: o = { icon, note, cls, what,
  // off }; the name is what the step is told.
  const seat = (name, o = {}) => {
    const body = `<span class="gd-seat-icon">${o.icon || "👤"}</span><b>${esc(name)}</b><small>${o.note ? esc(o.note) : "&nbsp;"}</small>`;
    return o.what
      ? `<button type="button" class="gd-seat press ${o.cls || ""}" data-gd="${o.what}" data-arg="${esc(name)}" ${o.off ? "disabled" : ""}>${body}</button>`
      : `<div class="gd-seat ${o.cls || ""}">${body}</div>`;
  };

  // The top of a game's rules window: def.brief = { lines: [three], pic: () =>
  // html }, with the way to its tutorial.
  function brief(def) {
    const pane = def.brief && $(def.rulesModal).querySelector(".tab-pane");
    if (!pane) return;
    const box = document.createElement("div");
    box.className = "rule-brief";
    box.innerHTML = `<div class="rule-brief-pic">${def.brief.pic()}</div><ol>${def.brief.lines.map((l) => `<li>${rich(l)}</li>`).join("")}</ol>${
      def.openTutorial && !def.brief.noButton ? `<button type="button" class="btn btn-sm btn-primary">🎓 직접 해 보며 배우기</button>` : ""
    }`;
    const go = box.querySelector("button");
    if (go)
      go.addEventListener("click", () => {
        $(def.rulesModal).classList.add("hidden");
        def.openTutorial();
      });
    const more = document.createElement("h4");
    more.className = "rule-section-title";
    more.textContent = "자세한 규칙";
    pane.prepend(box, more);
  }

  // Rules modal role list: [{ title, roles: [{ icon, name, team, desc, note? }] }].
  const roleGrid = (groups) =>
    groups
      .filter((grp) => grp.roles.length)
      .map(
        (grp) =>
          `<h4 class="rule-section-title">${esc(grp.title)}</h4><div class="rule-roles">${grp.roles
            .map((r) => {
              const cls = (TEAM[r.team] || TEAM.village)[1];
              return `<div class="rule-role ${cls}"><span class="ri">${r.icon}</span><span class="rn">${esc(r.name)}${r.note ? `<small>${esc(r.note)}</small>` : ""}</span><span class="rd">${esc(r.desc)}</span></div>`;
            })
            .join("")}</div>`
      )
      .join("");

  window.Guide = { open, yes, no, say, btn, spot, row, cap, arrow, chip, card, back, player, seat, brief, roleGrid };
})();
