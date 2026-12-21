// Shared step-by-step tutorial ("guide") used by every game except the
// interactive Yacht tutorial: one modal, one look — progress dots, a step
// badge, a heading, a short text and a picture of the step on the felt.
//
// Guide.open({ title, sub, steps: [{ h, d, v?: () => html }] })
//   d is plain text; **bold** is the only markup.
// The small helpers below draw the pieces games use in their pictures.
(function () {
  const $ = (id) => document.getElementById(id);
  const escText = (s) =>
    String(s).replace(/[&<>"']/g, (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" })[c]);
  const rich = (s) => escText(s).replace(/\*\*(.+?)\*\*/g, "<strong>$1</strong>");

  let cur = null;
  let idx = 0;

  function draw() {
    const steps = cur.steps;
    const s = steps[idx];
    $("guide-title").textContent = cur.title;
    $("guide-sub").textContent = cur.sub || "";
    $("guide-sub").classList.toggle("hidden", !cur.sub);
    $("guide-dots").innerHTML = steps
      .map((_, i) => `<div class="tut-dot ${i < idx ? "done" : i === idx ? "active" : ""}"></div>`)
      .join("");
    $("guide-badge").textContent = `STEP ${idx + 1}/${steps.length}`;
    $("guide-heading").textContent = s.h;
    $("guide-desc").innerHTML = rich(s.d);
    const vis = $("guide-visual");
    vis.innerHTML = s.v ? s.v() : "";
    vis.classList.toggle("hidden", !s.v);
    $("guide-prev").disabled = idx === 0;
    $("guide-next").textContent = idx === steps.length - 1 ? "끝내기" : "다음 →";
  }

  function open(def) {
    cur = def;
    idx = 0;
    draw();
    $("modal-guide").classList.remove("hidden");
  }

  document.addEventListener("DOMContentLoaded", () => {
    $("guide-prev").addEventListener("click", () => {
      if (!cur || idx === 0) return;
      idx--;
      draw();
    });
    $("guide-next").addEventListener("click", () => {
      if (!cur) return;
      if (idx < cur.steps.length - 1) {
        idx++;
        draw();
      } else {
        $("modal-guide").classList.add("hidden");
      }
    });
    document.addEventListener("keydown", (e) => {
      if (!cur || $("modal-guide").classList.contains("hidden")) return;
      if (e.key === "ArrowRight") $("guide-next").click();
      else if (e.key === "ArrowLeft") $("guide-prev").click();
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
  const arrow = (sym = "→") => `<span class="gd-arrow">${escText(sym)}</span>`;
  const chip = (text, cls = "") => `<span class="gd-chip ${cls}">${rich(text)}</span>`;
  // A role card: face up with icon, name and a team stripe.
  const card = (icon, name, team = "village", note = "") => {
    const [label, cls] = TEAM[team] || TEAM.village;
    return `<div class="gd-card ${cls}"><span class="gd-card-icon">${icon}</span><b>${escText(name)}</b><small>${note ? escText(note) : label}</small></div>`;
  };
  const back = (label = "") => `<div class="gd-card back"><span class="gd-card-icon">🂠</span>${label ? `<small>${escText(label)}</small>` : ""}</div>`;
  const player = (name, extra = "") => `<span class="gd-player">👤 ${escText(name)}${extra}</span>`;

  // Rules modal role list: [{ title, roles: [{ icon, name, team, desc, note? }] }].
  const roleGrid = (groups) =>
    groups
      .filter((grp) => grp.roles.length)
      .map(
        (grp) =>
          `<h4 class="rule-section-title">${escText(grp.title)}</h4><div class="rule-roles">${grp.roles
            .map((r) => {
              const cls = (TEAM[r.team] || TEAM.village)[1];
              return `<div class="rule-role ${cls}"><span class="ri">${r.icon}</span><span class="rn">${escText(r.name)}${r.note ? `<small>${escText(r.note)}</small>` : ""}</span><span class="rd">${escText(r.desc)}</span></div>`;
            })
            .join("")}</div>`
      )
      .join("");

  window.Guide = { open, row, cap, arrow, chip, card, back, player, roleGrid };
})();
