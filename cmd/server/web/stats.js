// Charts and tables of a finished match (room.stats, see internal/game/stats.go).
// Every game's stats are drawn here, so a new game only sends numbers.
(function () {
  const { esc } = window.WBGUtil;
  // Told apart by color-blind readers too, in this order.
  const COLORS = ["#257de0", "#f47230", "#00b894", "#f2a600", "#ee7fac", "#008a17", "#6a4ce2", "#ec4647"];
  let W = 560; // as wide as the panel, so phones get readable text
  const H = 220;
  const PAD = { l: 34, r: 14, t: 22, b: 34 };
  const fmt = (v) => (Number.isInteger(v) ? String(v) : v.toFixed(1));

  // Round steps for the value axis.
  function ticks(max) {
    const step = [1, 2, 5, 10, 20, 50, 100, 200, 500].find((s) => max / s <= 5) || 1000;
    const out = [];
    for (let v = 0; v < max + step; v += step) out.push(v);
    return out;
  }

  function frame(s, max) {
    const ys = ticks(max);
    const top = ys[ys.length - 1];
    const y = (v) => H - PAD.b - (v / top) * (H - PAD.t - PAD.b);
    const grid = ys
      .map((v) => `<line x1="${PAD.l}" x2="${W - PAD.r}" y1="${y(v)}" y2="${y(v)}" class="st-grid"/><text x="${PAD.l - 7}" y="${y(v) + 4}" text-anchor="end">${v}</text>`)
      .join("");
    return { y, grid: `${grid}<text x="${(PAD.l + W - PAD.r) / 2}" y="${H - 3}" text-anchor="middle">${esc(s.xName || "")}</text>` };
  }

  function bars(s) {
    const vals = s.series[0].values;
    const { y, grid } = frame(s, Math.max(1, ...vals, ...(s.expect || [])));
    const band = (W - PAD.l - PAD.r) / vals.length;
    const w = Math.min(24, band - 4);
    let svg = grid;
    vals.forEach((v, i) => {
      const x = PAD.l + band * (i + 0.5);
      const top = y(v);
      const r = Math.min(4, y(0) - top);
      if (v) {
        svg += `<path d="M${x - w / 2} ${y(0)}V${top + r}q0 ${-r} ${r} ${-r}h${w - 2 * r}q${r} 0 ${r} ${r}V${y(0)}z" fill="${COLORS[0]}"/>`;
      }
      if (s.expect) svg += `<line x1="${x - band / 2 + 2}" x2="${x + band / 2 - 2}" y1="${y(s.expect[i])}" y2="${y(s.expect[i])}" class="st-expect"/>`;
      if (v) svg += `<text x="${x}" y="${top - 5}" text-anchor="middle" class="st-val">${fmt(v)}</text>`;
      svg += `<text x="${x}" y="${H - PAD.b + 16}" text-anchor="middle">${esc(s.labels[i])}</text>`;
    });
    return svg;
  }

  function lines(s, colors) {
    const all = s.series.flatMap((l) => l.values);
    const { y, grid } = frame(s, Math.max(1, ...all));
    const n = s.labels.length;
    const x = (i) => (n < 2 ? (PAD.l + W - PAD.r) / 2 : PAD.l + 8 + (i * (W - PAD.l - PAD.r - 16)) / (n - 1));
    const every = Math.ceil(n / Math.floor(W / 45));
    let svg = grid;
    s.labels.forEach((l, i) => {
      if (i % every === 0) svg += `<text x="${x(i)}" y="${H - PAD.b + 16}" text-anchor="middle">${esc(l)}</text>`;
    });
    s.series.forEach((l, k) => {
      const last = l.values.length - 1;
      if (last < 0) return;
      svg += `<polyline points="${l.values.map((v, i) => `${x(i)},${y(v)}`).join(" ")}" fill="none" stroke="${colors[k]}" stroke-width="2" stroke-linejoin="round" stroke-linecap="round"/>`;
      svg += `<circle cx="${x(last)}" cy="${y(l.values[last])}" r="5" fill="${colors[k]}" class="st-end"/>`;
    });
    return `${svg}<line class="st-cross" y1="${PAD.t}" y2="${H - PAD.b}" visibility="hidden"/>`;
  }

  const table = (head, rows) =>
    `<div class="st-scroll"><table class="st-table"><thead><tr>${head.map((h) => `<th scope="col">${esc(h)}</th>`).join("")}</tr></thead><tbody>${rows
      .map((r) => `<tr>${r.map((c, i) => (i ? `<td>${esc(c)}</td>` : `<th scope="row">${esc(c)}</th>`)).join("")}</tr>`)
      .join("")}</tbody></table></div>`;

  // The same numbers as text, for whoever cannot or will not read the picture.
  function asTable(s) {
    const at = (vals, i) => (i < vals.length ? fmt(vals[i]) : "-");
    const heads = [s.xName || "", ...s.series.map((l) => l.name), ...(s.expect ? ["평균 운"] : [])];
    const rows = s.labels.map((l, i) => [l, ...s.series.map((r) => at(r.values, i)), ...(s.expect ? [at(s.expect, i)] : [])]);
    return `<details class="st-more"><summary>숫자로 보기</summary>${table(heads, rows)}</details>`;
  }

  // What the pointer is over: the nearest label's value for every series.
  function wireHover(box, s, colors) {
    const svg = box.querySelector("svg");
    const tip = box.querySelector(".st-tip");
    const cross = svg.querySelector(".st-cross");
    const n = s.labels.length;
    const isBars = s.kind === "bars";
    const hide = () => {
      tip.hidden = true;
      if (cross) cross.setAttribute("visibility", "hidden");
    };
    svg.addEventListener("pointermove", (e) => {
      const r = svg.getBoundingClientRect();
      const px = ((e.clientX - r.left) / r.width) * W;
      const span = W - PAD.l - PAD.r;
      const at = isBars ? Math.floor(((px - PAD.l) / span) * n) : Math.round(((px - PAD.l - 8) / (span - 16)) * (n - 1));
      const i = Math.max(0, Math.min(n - 1, n < 2 ? 0 : at));
      const x = isBars ? PAD.l + (span / n) * (i + 0.5) : n < 2 ? (PAD.l + W - PAD.r) / 2 : PAD.l + 8 + (i * (span - 16)) / (n - 1);
      if (cross) {
        cross.setAttribute("x1", x);
        cross.setAttribute("x2", x);
        cross.setAttribute("visibility", "visible");
      }
      const unit = esc(s.unit || "");
      tip.innerHTML =
        `<b>${esc(s.xName || "")} ${esc(s.labels[i])}</b>` +
        s.series
          .map((l, k) => (i < l.values.length ? `<span><i style="background:${colors[k]}"></i>${esc(l.name)} <b>${fmt(l.values[i])}${unit}</b></span>` : ""))
          .join("") +
        (s.expect ? `<span>평균 운 <b>${fmt(s.expect[i])}${unit}</b></span>` : "");
      tip.hidden = false;
      const left = (x / W) * r.width;
      tip.style.left = `${Math.max(0, Math.min(r.width - tip.offsetWidth, left > r.width / 2 ? left - tip.offsetWidth - 12 : left + 12))}px`;
    });
    svg.addEventListener("pointerleave", hide);
  }

  // seatColors: a game's own player colors, so a line matches the table.
  function render(el, stats, seatColors) {
    W = Math.max(280, Math.min(720, el.clientWidth || 560));
    el.innerHTML = "";
    stats.forEach((s) => {
      const box = document.createElement("section");
      box.className = "st-block";
      const colors = s.kind === "lines" && seatColors && seatColors.length >= s.series.length ? seatColors : COLORS;
      const note = s.note ? `<p class="muted small">${esc(s.note)}</p>` : "";
      if (s.kind === "table") {
        box.innerHTML = `<h3>${esc(s.title)}</h3>${table(s.labels, s.rows)}${note}`;
      } else {
        const legend =
          s.series.length > 1 ? `<div class="st-legend">${s.series.map((l, k) => `<span><i style="background:${colors[k]}"></i>${esc(l.name)}</span>`).join("")}</div>` : "";
        box.innerHTML = `<h3>${esc(s.title)}</h3>${legend}<div class="st-plot"><svg viewBox="0 0 ${W} ${H}" role="img" aria-label="${esc(s.title)}">${s.kind === "bars" ? bars(s) : lines(s, colors)}</svg><div class="st-tip" hidden></div></div>${note}${asTable(s)}`;
        wireHover(box, s, colors);
      }
      el.appendChild(box);
    });
  }

  window.MatchStats = { render };
})();
