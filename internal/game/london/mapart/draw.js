// Paints the two pictures of London that lie under the 런던 상회 map: the canal
// era by day, the rail era at dusk. Runs in a browser after london-core.js;
// make.mjs opens one and saves the results.
window.drawLondon = function drawLondon(canvas, rail) {
  const { W, H, NODES, ROADS } = window.London;
  const Z = 1.6; // pixels per map unit
  canvas.width = W * Z;
  canvas.height = Math.round(H * Z);
  const c = canvas.getContext("2d");
  c.scale(Z, Z);
  c.lineCap = c.lineJoin = "round";

  let seed = 1851;
  const rnd = () => ((seed = (Math.imul(seed, 1103515245) + 12345) & 0x7fffffff) / 0x7fffffff);
  const between = (a, b) => a + (b - a) * rnd();
  const oneOf = (list) => list[Math.floor(rnd() * list.length)];

  // ---------- where things are ----------
  // A smooth line through points of [x, y, width].
  function smooth(points, per = 14) {
    const out = [];
    for (let i = 0; i < points.length - 1; i++) {
      const p = [points[Math.max(0, i - 1)], points[i], points[i + 1], points[Math.min(points.length - 1, i + 2)]];
      for (let k = 0; k < per; k++) {
        const t = k / per;
        out.push([0, 1, 2].map((d) => 0.5 * (2 * p[1][d] + (p[2][d] - p[0][d]) * t + (2 * p[0][d] - 5 * p[1][d] + 4 * p[2][d] - p[3][d]) * t * t + (3 * p[1][d] - p[0][d] - 3 * p[2][d] + p[3][d]) * t * t * t)));
      }
    }
    out.push(points[points.length - 1]);
    return out;
  }
  const THAMES = smooth([[-60, 668, 40], [40, 700, 42], [130, 690, 42], [215, 706, 44], [300, 700, 46], [372, 652, 46], [440, 622, 46], [520, 628, 48], [600, 650, 48], [690, 680, 46], [738, 716, 44], [768, 764, 44], [812, 760, 42], [830, 704, 42], [862, 648, 46], [930, 634, 54], [1060, 646, 66]]);
  const LEA = smooth([[968, -40, 8], [952, 60, 9], [972, 150, 10], [950, 240, 11], [966, 340, 12], [944, 430, 13], [966, 520, 15], [958, 610, 18]]);
  const FLEET = smooth([[250, -20, 4], [262, 60, 5], [246, 130, 5], [270, 210, 6]]);
  const PARKS = [
    [235, 505, 62, 30, 0.1], // Hyde Park
    [268, 268, 44, 52, 0.2], // Regent's Park
    [300, 70, 74, 40, -0.2], // the heath
    [772, 330, 54, 32, -0.3], // Victoria Park
    [200, 762, 42, 24, 0.2], // Battersea Park
    [70, 905, 62, 50, 0], // the common
    [962, 800, 40, 52, 0], // Greenwich Park
    [440, 880, 34, 22, 0.3], [690, 910, 26, 18, 0], [520, 110, 40, 26, 0.2], [806, 90, 60, 36, 0.2], [40, 330, 34, 50, 0], [590, 1010, 50, 22, 0],
  ];
  const inPark = (x, y, m = 0) => PARKS.some(([px, py, a, b, r]) => {
    const dx = (x - px) * Math.cos(r) + (y - py) * Math.sin(r);
    const dy = -(x - px) * Math.sin(r) + (y - py) * Math.cos(r);
    return (dx / (a + m)) ** 2 + (dy / (b + m)) ** 2 < 1;
  });
  const near = (line, x, y, m) => line.some(([a, b, w]) => Math.hypot(a - x, b - y) < w / 2 + m);
  const DOCKS = [[806, 634, 44, 13, 0.1], [784, 688, 13, 34, 0.1], [722, 640, 34, 11, -0.1]];
  const ways = ROADS.flatMap((r) => {
    const p = document.createElementNS("http://www.w3.org/2000/svg", "path");
    p.setAttribute("d", r.d);
    const len = p.getTotalLength();
    return Array.from({ length: Math.ceil(len / 6) }, (_, i) => p.getPointAtLength(i * 6)).map((q) => [q.x, q.y]);
  });
  const onWay = (x, y, m) => ways.some(([a, b]) => Math.abs(a - x) < m && Math.abs(b - y) < m && Math.hypot(a - x, b - y) < m);
  const SIGHTS = [[500, 552, 34], [246, 650, 44], [585, 640, 46], [946, 768, 24], [70, 1000, 46], [928, 88, 46], [398, 52, 104]];
  const free = (x, y, m) => !near(THAMES, x, y, m + 7) && !near(LEA, x, y, m + 3) && !near(FLEET, x, y, m + 2) && !inPark(x, y, m) && !onWay(x, y, m + 11) && !SIGHTS.some(([a, b, r]) => Math.hypot(a - x, b - y) < r + m) && !DOCKS.some(([a, b, w, h]) => Math.abs(a - x) < w / 2 + m + 4 && Math.abs(b - y) < h / 2 + m + 4);

  // ---------- the ground ----------
  c.fillStyle = "#cdbb93";
  c.fillRect(0, 0, W, H);
  for (let i = 0; i < 900; i++) {
    const x = rnd() * W;
    const y = rnd() * H;
    const r = between(14, 70);
    const g = c.createRadialGradient(x, y, 0, x, y, r);
    g.addColorStop(0, oneOf(["#b9ab7a55", "#dccba455", "#a99d7044", "#c4a97a44"]));
    g.addColorStop(1, "#cdbb9300");
    c.fillStyle = g;
    c.fillRect(x - r, y - r, r * 2, r * 2);
  }

  const line = (pts, extra, color, dx = 0, dy = 0) => {
    c.strokeStyle = color;
    for (let i = 1; i < pts.length; i++) {
      c.lineWidth = Math.max(0.5, pts[i][2] + extra);
      c.beginPath();
      c.moveTo(pts[i - 1][0] + dx, pts[i - 1][1] + dy);
      c.lineTo(pts[i][0] + dx, pts[i][1] + dy);
      c.stroke();
    }
  };

  function tree(x, y, r) {
    c.fillStyle = "#2b331b66";
    c.beginPath();
    c.ellipse(x + r * 0.5, y + r * 0.6, r, r * 0.8, 0, 0, 7);
    c.fill();
    const base = oneOf(["#5f7a3c", "#6d8742", "#54703a", "#7b8f48", "#667f3a"]);
    c.fillStyle = base;
    c.beginPath();
    for (let k = 0; k < 5; k++) c.arc(x + Math.cos(k * 1.26) * r * 0.45, y + Math.sin(k * 1.26) * r * 0.45, r * 0.62, 0, 7);
    c.fill();
    c.fillStyle = "#c3cf7a77";
    c.beginPath();
    c.arc(x - r * 0.3, y - r * 0.35, r * 0.42, 0, 7);
    c.fill();
  }

  // Fields and orchards show through where the town thins out.
  for (let i = 0; i < 150; i++) {
    const x = rnd() * W;
    const y = rnd() * H;
    if (Math.hypot((x - 480) / 1.05, y - 560) < 400) continue;
    c.save();
    c.translate(x, y);
    c.rotate(between(-0.5, 0.5));
    const w = between(34, 74);
    const h = between(26, 50);
    c.fillStyle = oneOf(["#aeb06a99", "#c5b76c99", "#98a55e99", "#b9a65e99"]);
    c.fillRect(-w / 2, -h / 2, w, h);
    c.strokeStyle = "#7d7f4544";
    c.lineWidth = 1;
    for (let k = -h / 2 + 4; k < h / 2; k += 5) {
      c.beginPath();
      c.moveTo(-w / 2 + 1, k);
      c.lineTo(w / 2 - 1, k);
      c.stroke();
    }
    c.strokeStyle = "#5f6f3aaa";
    c.lineWidth = 2;
    c.strokeRect(-w / 2, -h / 2, w, h);
    c.restore();
  }

  for (const [x, y, a, b, r] of PARKS) {
    c.save();
    c.translate(x, y);
    c.rotate(r);
    const g = c.createRadialGradient(-a * 0.2, -b * 0.3, 4, 0, 0, a);
    g.addColorStop(0, "#a9b768");
    g.addColorStop(1, "#869a50");
    c.fillStyle = g;
    c.strokeStyle = "#d9cda3";
    c.lineWidth = 5;
    c.beginPath();
    c.ellipse(0, 0, a, b, 0, 0, 7);
    c.stroke();
    c.fill();
    c.strokeStyle = "#e2d5a8bb";
    c.lineWidth = 2;
    c.beginPath();
    c.ellipse(0, 0, a * 0.62, b * 0.58, 0, 0, 7);
    c.moveTo(-a, 0);
    c.quadraticCurveTo(0, b * 0.5, a, 0);
    c.moveTo(0, -b);
    c.quadraticCurveTo(a * 0.3, 0, 0, b);
    c.stroke();
    if (a > 40) {
      c.fillStyle = "#7faab0";
      c.strokeStyle = "#5f7a50";
      c.lineWidth = 1.5;
      c.beginPath();
      c.ellipse(a * 0.12, b * 0.12, a * 0.3, b * 0.15, 0.25, 0, 7);
      c.fill();
      c.stroke();
    }
    c.restore();
  }

  // ---------- streets ----------
  for (const [w, color] of [[17, "#9a865c"], [14, "#e4d5ae"]]) {
    c.strokeStyle = color;
    c.lineWidth = w;
    ROADS.forEach((r) => c.stroke(new Path2D(r.d)));
  }

  // ---------- the river ----------
  for (const s of [FLEET, LEA]) {
    line(s, 5, "#8b7a50");
    line(s, 0, "#7fa9ad");
    line(s, -4, "#a5c6c4");
  }
  line(THAMES, 17, "#6d5d3e", 1, 3);
  line(THAMES, 13, "#d8c89f");
  line(THAMES, 8, "#8d7c57");
  line(THAMES, 3, "#4f7f8b");
  line(THAMES, -3, "#5e929c");
  line(THAMES, -14, "#6fa2a9");
  line(THAMES, -27, "#83b2b5");
  for (const [x, y, w, h, r] of DOCKS) {
    c.save();
    c.translate(x, y);
    c.rotate(r);
    c.fillStyle = "#8d7c57";
    c.fillRect(-w / 2 - 3, -h / 2 - 3, w + 6, h + 6);
    c.fillStyle = "#5e929c";
    c.fillRect(-w / 2, -h / 2, w, h);
    c.restore();
  }
  for (let i = 0; i < 560; i++) {
    const [x, y, w] = oneOf(THAMES);
    const px = x + between(-0.42, 0.42) * w;
    const py = y + between(-0.42, 0.42) * w;
    c.strokeStyle = rnd() < 0.6 ? "#d4ebe666" : "#35606b55";
    c.lineWidth = 0.9;
    c.beginPath();
    c.moveTo(px - 5, py);
    c.quadraticCurveTo(px - 2.5, py - 2, px, py);
    c.quadraticCurveTo(px + 2.5, py + 2, px + 5, py);
    c.stroke();
  }

  // ---------- houses ----------
  const ROOFS = rail
    ? [["#8d6a5a", "#5d4238"], ["#7f7f86", "#54545c"], ["#97725a", "#63463a"], ["#8b8578", "#5c574e"], ["#a07a5a", "#6b4c38"]]
    : [["#c98d6a", "#96583e"], ["#a7a6a4", "#74747a"], ["#d3a077", "#9f6a48"], ["#b9ab91", "#857860"], ["#c07b5b", "#8b4b36"], ["#b5b1a8", "#7e7c7b"]];
  // One terrace seen from above: a pitched roof, its party walls and chimneys.
  function terrace(x, y, len, deep, ang, roof = oneOf(ROOFS)) {
    c.save();
    c.translate(x + 2.2, y + 3);
    c.rotate(ang);
    c.fillStyle = "#33281866";
    c.fillRect(-len / 2, -deep / 2, len, deep + 1);
    c.restore();
    c.save();
    c.translate(x, y);
    c.rotate(ang);
    // The light comes from the upper left.
    const lit = -Math.cos(ang) + Math.sin(ang) < 0;
    c.fillStyle = roof[lit ? 0 : 1];
    c.fillRect(-len / 2, -deep / 2, len, deep / 2);
    c.fillStyle = roof[lit ? 1 : 0];
    c.fillRect(-len / 2, 0, len, deep / 2);
    c.strokeStyle = "#3b2a1c99";
    c.lineWidth = 0.7;
    c.strokeRect(-len / 2, -deep / 2, len, deep);
    c.strokeStyle = "#fff3d566";
    c.beginPath();
    c.moveTo(-len / 2, 0);
    c.lineTo(len / 2, 0);
    c.stroke();
    const step = between(6, 8.5);
    for (let k = -len / 2 + step; k < len / 2 - 2; k += step) {
      c.strokeStyle = "#3b2a1c55";
      c.lineWidth = 0.6;
      c.beginPath();
      c.moveTo(k, -deep / 2);
      c.lineTo(k, deep / 2);
      c.stroke();
      c.fillStyle = "#4b2f22";
      c.fillRect(k - 1, -1.4, 2, 2.6);
    }
    if (rail && rnd() < 0.55) {
      c.fillStyle = "#ffd98a";
      for (let k = 0; k < 2; k++) c.fillRect(between(-len / 2 + 1, len / 2 - 2), deep / 2 - 1.4, 1.5, 1.4);
    }
    c.restore();
  }

  // Quarters, each with streets running its own way.
  const quarters = [];
  for (let y = -40; y < H + 80; y += 104) for (let x = -40; x < W + 80; x += 112) quarters.push({ x: x + between(-34, 34), y: y + between(-30, 30), a: between(-0.55, 0.55) });
  const stacks = [];
  const drawn = [];
  quarters.forEach((q, qi) => {
    const cos = Math.cos(q.a);
    const sin = Math.sin(q.a);
    for (let v = -4; v <= 4; v++)
      for (let u = -3; u <= 3; u++) {
        const [bw, bh] = [45, 31];
        const put = (lx, ly, len, deep, turn) => {
          const x = q.x + (u * bw + lx) * cos - (v * bh + ly) * sin;
          const y = q.y + (u * bw + lx) * sin + (v * bh + ly) * cos;
          if (x < -10 || y < -10 || x > W + 10 || y > H + 10) return;
          let best = Infinity;
          let own = 0;
          quarters.forEach((o, i) => {
            const d = Math.hypot(o.x - x, o.y - y);
            if (i === qi) own = d;
            else if (d < best) best = d;
          });
          if (own > best - 9) return;
          const far = Math.hypot((x - 480) / 1.05, y - 560);
          if (far > 330 && rnd() < (far - 330) / 330) {
            if (rnd() < 0.5 && free(x, y, 5)) drawn.push({ y, f: () => tree(x, y, between(3, 5.5)) });
            return;
          }
          const a = q.a + (turn ? Math.PI / 2 : 0);
          const ends = [-0.5, 0, 0.5].map((k) => [x + Math.cos(a) * len * k, y + Math.sin(a) * len * k]);
          if (ends.every(([ex, ey]) => free(ex, ey, deep / 2))) ends.forEach(([ex, ey], k) => drawn.push({ y, at: [ex, ey, 9], f: k ? () => {} : () => terrace(x, y, len, deep, a) }));
          else if (len > 14)
            for (const s of [-0.27, 0.27]) {
              const [hx, hy] = [x + Math.cos(a) * len * s, y + Math.sin(a) * len * s];
              if (free(hx, hy, 6)) drawn.push({ y: hy, at: [hx, hy, 8], f: () => terrace(hx, hy, len * 0.42, deep, a) });
            }
        };
        const big = rnd() < (rail ? 0.13 : 0.07);
        if (big) {
          const n = drawn.length;
          put(0, 0, 30, 18, false);
          if (drawn.length > n && rnd() < 0.6) stacks.push([q.x + (u * bw + 13) * cos - v * bh * sin, q.y + (u * bw + 13) * sin + v * bh * cos]);
        } else {
          put(0, -8.5, 36, 8.5, false);
          put(0, 8.5, 36, 8.5, false);
          if (rnd() < 0.5) put(-15, 0, 9, 7, true);
          else if (rnd() < 0.4) {
            const x = q.x + u * bw * cos - v * bh * sin;
            const y = q.y + u * bw * sin + v * bh * cos;
            if (free(x, y, 4)) drawn.push({ y: y - 6, f: () => tree(x, y, 3) });
          }
        }
      }
  });
  // Cottages fill the gaps.
  const taken = drawn.map((d) => d.at).filter(Boolean);
  for (let i = 0; i < 5200; i++) {
    const x = rnd() * W;
    const y = rnd() * H;
    if (Math.hypot((x - 480) / 1.05, y - 560) > between(300, 560)) continue;
    if (!free(x, y, 7) || taken.some(([a, b, r]) => Math.hypot(a - x, b - y) < r + 9)) continue;
    taken.push([x, y, 5]);
    const a = between(-0.4, 0.4);
    const len = between(10, 15);
    if (rnd() < 0.24) drawn.push({ y, f: () => tree(x, y, between(3, 5)) });
    else drawn.push({ y, f: () => terrace(x, y, len, 8, a) });
  }
  drawn.sort((a, b) => a.y - b.y).forEach((d) => d.f());

  for (const [px, py, a, b, r] of PARKS)
    for (let i = 0; i < (a * b) / 60; i++) {
      const t = rnd() * 7;
      const k = 0.55 + 0.42 * rnd();
      const x = px + Math.cos(t) * a * k * Math.cos(r) - Math.sin(t) * b * k * Math.sin(r);
      const y = py + Math.cos(t) * a * k * Math.sin(r) + Math.sin(t) * b * k * Math.cos(r);
      if (!onWay(x, y, 13)) tree(x, y, between(3.5, 6.5));
    }
  for (const [x, y, w] of THAMES) if (rnd() < 0.35) for (const s of [-1, 1]) if (!onWay(x, y + s * (w / 2 + 10), 12) && !near(THAMES, x, y + s * (w / 2 + 10), 7)) tree(x + between(-4, 4), y + s * (w / 2 + 10), 3);

  // ---------- sights, drawn the way old picture maps do ----------
  const INK = "#33261a";
  const shape = (fill, d, lw = 1.1) => {
    const p = new Path2D(d);
    c.fillStyle = fill;
    c.fill(p);
    c.strokeStyle = INK;
    c.lineWidth = lw;
    c.stroke(p);
  };
  const sight = (x, y, k, f) => {
    c.save();
    c.translate(x, y);
    c.scale(k, k);
    c.fillStyle = "#2b201466";
    c.beginPath();
    c.ellipse(3, 1, 30, 6, 0, 0, 7);
    c.fill();
    f();
    c.restore();
  };
  const [STONE, SHADE, LEAD, GLASS] = rail ? ["#d6c09a", "#a98e69", "#6f8087", "#ffd98a"] : ["#f0e3c3", "#cdb88d", "#8ea4a8", "#5b6f78"];
  // St Paul's
  sight(500, 574, 1.05, () => {
    shape(STONE, "M-32 0V-15H32V0z");
    shape(SHADE, "M-32-15l32-8 32 8z");
    shape(STONE, "M-27 0V-32h9V0zM18 0V-32h9V0z");
    shape(LEAD, "M-28-32l5.500-11 5.500 11zM17-32l5.500-11 5.500 11z");
    shape(STONE, "M-13-20V-36H13V-20z");
    shape(LEAD, "M-14-36C-14-56 14-56 14-36z");
    shape(STONE, "M-3-51v-7h6v7z");
    shape("#e8c052", "M-1-58v-9h2v9zM-4-65h8v2h-8z", 0.7);
    c.fillStyle = GLASS;
    for (const x of [-12, -6, 0, 6, 12]) c.fillRect(x - 1.3, -11, 2.6, 7);
    c.strokeStyle = INK;
    c.lineWidth = 0.7;
    for (const x of [-9, -4.500, 0, 4.500, 9]) c.strokeRect(x, -33, 0.1, 11);
    for (const x of [-8, 0, 8]) {
      c.beginPath();
      c.moveTo(x, -37);
      c.quadraticCurveTo(x * 0.8, -48, x * 0.15, -51);
      c.stroke();
    }
  });
  // Parliament and its clock
  sight(246, 676, 1, () => {
    shape(STONE, "M-34 0V-15H22V0z");
    c.fillStyle = GLASS;
    for (let x = -31; x < 20; x += 5) c.fillRect(x, -11, 2, 7);
    for (let x = -33; x < 22; x += 8) shape(STONE, `M${x}-15l1.500-6 1.500 6z`, 0.8);
    shape(STONE, "M-36 0V-32h11V0z");
    shape(LEAD, "M-37-32l1-4 1.500 3h8l1.500-3 1 4z", 0.8);
    shape(STONE, "M21 0V-42H32V0z");
    shape(SHADE, "M20-42h13v-12H20z");
    shape(LEAD, "M20-54 26.500-73 33-54z");
    c.fillStyle = rail ? "#ffeab0" : "#fffbe8";
    c.beginPath();
    c.arc(26.5, -48, 4.3, 0, 7);
    c.fill();
    c.stroke();
    c.beginPath();
    c.moveTo(26.5, -51);
    c.lineTo(26.5, -48);
    c.lineTo(29, -47);
    c.stroke();
  });
  // Tower Bridge
  sight(585, 668, 0.95, () => {
    shape(SHADE, "M-44-8H44v5H-44z");
    shape(STONE, "M-24 4V-34h12V4zM12 4V-34H24V4z");
    shape(LEAD, "M-25-34l7-16 7 16zM11-34l7-16 7 16z");
    shape(STONE, "M-12-29H12v5H-12z");
    c.strokeStyle = rail ? "#9cc0cc" : "#4f7f98";
    c.lineWidth = 2;
    c.beginPath();
    c.moveTo(-44, -8);
    c.quadraticCurveTo(-34, -10, -24, -27);
    c.moveTo(44, -8);
    c.quadraticCurveTo(34, -10, 24, -27);
    c.stroke();
    c.fillStyle = GLASS;
    for (const x of [-20, -16, 16, 20]) c.fillRect(x - 1, -26, 2, 6);
    shape("#4a3b2a", "M-21-8v-7q3-4 6 0v7zM15-8v-7q3-4 6 0v7z", 0.6);
  });
  // The observatory on its hill
  sight(946, 782, 0.8, () => {
    shape("#8ea158", "M-30 4Q0-18 30 4z");
    shape(STONE, "M-12-5v-13H12v13z");
    shape(LEAD, "M-9-18c0-13 18-13 18 0z");
    shape("#b8402f", "M-1-34h2v8h-2z", 0.6);
  });

  // ---------- boats on the river ----------
  const ship = (x, y, k, sail) => {
    c.save();
    c.translate(x, y);
    c.scale(k, k);
    c.fillStyle = "#1f3e4766";
    c.beginPath();
    c.ellipse(1, 4, 17, 4, 0, 0, 7);
    c.fill();
    shape("#6b4327", "M-16-2H16L11 5H-12z");
    if (sail) {
      shape("#4a2f1a", "M-7-2V-26h1.300V-2zM5-2V-22h1.300V-2z", 0.4);
      shape("#f7ecd0", "M-14-7q7-3 14 0l-1.500-7q-5.500-2-11 0zM-12-16q5.500-2 10 0l-1.500-6q-3.500-1.500-7 0zM0-6q6-3 12 0l-1.500-6q-4.500-2-9 0z", 0.8);
    } else {
      shape("#efe1c0", "M-9-2v-6H8v6z", 0.8);
      shape("#2c2622", "M-3-8v-11h5v11z", 0.8);
      c.fillStyle = "#c23b3b";
      c.fillRect(-3, -16, 5, 2.5);
    }
    c.restore();
  };
  ship(34, 704, 0.9, !rail);
  ship(168, 700, 0.75, true);
  ship(470, 626, 0.7, !rail);
  ship(774, 752, 0.75, true);
  ship(962, 640, 1, !rail);
  ship(690, 684, 0.7, true);

  // ---------- chimneys and their smoke ----------
  const puff = (x, y, r, color) => {
    const g = c.createRadialGradient(x, y, 0, x, y, r);
    g.addColorStop(0, color);
    g.addColorStop(1, `${color.slice(0, 7)}00`);
    c.fillStyle = g;
    c.fillRect(x - r, y - r, r * 2, r * 2);
  };
  for (const [x, y] of stacks) {
    if (!free(x, y, 3)) continue;
    c.fillStyle = "#2f221699";
    c.fillRect(x, y - 1, 9, 3);
    shape(rail ? "#8a4b38" : "#a85f45", `M${x - 2.6} ${y}l1-19h3.200l1 19z`, 0.8);
    shape("#e9d6ae", `M${x - 1.9} ${y - 17}h3.800v2h-3.800z`, 0.5);
    for (let k = 0; k < (rail ? 8 : 5); k++) puff(x + 3 + k * 5.5, y - 22 - k * 4 + Math.sin(k + x) * 2, 4.5 + k * 1.9, rail ? "#6d645c77" : "#f3ead677");
  }

  // ---------- light ----------
  c.fillStyle = rail ? "#3a2c4a" : "#f3e4bf";
  c.globalAlpha = rail ? 0.24 : 0.2;
  c.fillRect(0, 0, W, H);
  c.globalAlpha = 1;
  if (rail) {
    c.globalCompositeOperation = "soft-light";
    const g = c.createLinearGradient(0, 0, W, H);
    g.addColorStop(0, "#ffb45e");
    g.addColorStop(1, "#4a3a6a");
    c.fillStyle = g;
    c.fillRect(0, 0, W, H);
    c.globalCompositeOperation = "lighter";
    for (let i = 0; i < ways.length; i += 5) {
      const [x, y] = ways[i];
      const side = i % 2 ? 10 : -10;
      puff(x + side, y - side * 0.6, 9, "#ffb84d44");
      c.fillStyle = "#ffe6a8cc";
      c.fillRect(x + side - 0.8, y - side * 0.6 - 0.8, 1.6, 1.6);
    }
    c.globalCompositeOperation = "source-over";
  }
  const edge = c.createRadialGradient(W / 2, H / 2, W * 0.42, W / 2, H / 2, W * 0.78);
  edge.addColorStop(0, "#2a1a0a00");
  edge.addColorStop(1, rail ? "#140c1499" : "#4a321577");
  c.fillStyle = edge;
  c.fillRect(0, 0, W, H);

  // ---------- title, compass, frame ----------
  const PAPER = rail ? "#e6d3a8" : "#f6ead0";
  shape(PAPER, "M308 22H488l12 12v30l-12 12H308l-12-12V34z", 2);
  c.lineWidth = 0.9;
  c.stroke(new Path2D("M311 27H485l10 9.500v25L485 71H311l-10-9.500v-25z"));
  c.fillStyle = INK;
  c.textAlign = "center";
  c.font = "700 30px Didot, 'Bodoni 72', Georgia, serif";
  c.letterSpacing = "7px";
  c.fillText("LONDON", 401, 59);
  c.letterSpacing = "0px";
  c.save();
  c.translate(66, 990);
  c.fillStyle = `${PAPER}dd`;
  c.beginPath();
  c.arc(0, 0, 30, 0, 7);
  c.fill();
  c.strokeStyle = INK;
  c.lineWidth = 1.4;
  c.stroke();
  c.beginPath();
  c.arc(0, 0, 25, 0, 7);
  c.lineWidth = 0.7;
  c.stroke();
  for (let k = 0; k < 8; k++) {
    c.save();
    c.rotate((k * Math.PI) / 4);
    const l = k % 2 ? 14 : 23;
    shape(k ? "#8a6a3a" : "#a8332b", `M0 ${-l}L4-4H0z`, 0.6);
    shape(PAPER, `M0 ${-l}L-4-4H0z`, 0.6);
    c.restore();
  }
  c.restore();
  c.strokeStyle = "#2c1f12";
  c.lineWidth = 9;
  c.strokeRect(0, 0, W, H);
  c.strokeStyle = "#c9a455";
  c.lineWidth = 1.8;
  c.strokeRect(7.5, 7.5, W - 15, H - 15);
};
