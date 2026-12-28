// The eight-sided die of 히트 스테이: thrown across the table, simulated as a
// rigid body and drawn on a canvas over the felt. No library and no pictures.
//
// The server has rolled already. The throw is worked out first, and then the
// numbers are put on so that the rolled one ends on top.
//
// Lengths are distances from the middle of the die to a corner. x goes right, y
// away from the viewer and z up; the felt is z = 0. The viewer looks straight
// down.
(function () {
  const G = 46; // gravity
  const STEP = 1 / 240;
  const BOUNCE = 0.5;
  const RUB = 0.9; // friction: it grips the felt and topples on instead of sliding
  const INERTIA = 0.2; // of a solid octahedron, the same about every axis
  const LOW = 1 / Math.sqrt(3); // the middle of a die that lies on a face
  const HOLD = 0.14; // it lies still where it fell,
  const LIFT = 0.42; // then it is moved to its place
  const NEAR = 0.07; // how much bigger things look for each unit of height

  const CORNERS = [[1, 0, 0], [-1, 0, 0], [0, 1, 0], [0, -1, 0], [0, 0, 1], [0, 0, -1]];
  // Corners of each face, counterclockwise from outside.
  const FACES = [];
  for (const a of [0, 1]) for (const b of [2, 3]) for (const c of [4, 5]) FACES.push((a + b + c) % 2 ? [a, c, b] : [a, b, c]);
  const NORMALS = FACES.map((f) => [0, 1, 2].map((k) => (CORNERS[f[0]][k] + CORNERS[f[1]][k] + CORNERS[f[2]][k]) * LOW));

  // ---- vectors and quaternions [x, y, z, w] ----
  const add = (a, b, s = 1) => [a[0] + b[0] * s, a[1] + b[1] * s, a[2] + b[2] * s];
  const dot = (a, b) => a[0] * b[0] + a[1] * b[1] + a[2] * b[2];
  const cross = (a, b) => [a[1] * b[2] - a[2] * b[1], a[2] * b[0] - a[0] * b[2], a[0] * b[1] - a[1] * b[0]];
  const size = (a) => Math.hypot(...a);
  const unit = (a) => a.map((v) => v / (size(a) || 1));
  const times = (a, b) => [
    a[3] * b[0] + a[0] * b[3] + a[1] * b[2] - a[2] * b[1],
    a[3] * b[1] - a[0] * b[2] + a[1] * b[3] + a[2] * b[0],
    a[3] * b[2] + a[0] * b[1] - a[1] * b[0] + a[2] * b[3],
    a[3] * b[3] - a[0] * b[0] - a[1] * b[1] - a[2] * b[2],
  ];
  const about = (axis, angle) => [...unit(axis).map((v) => v * Math.sin(angle / 2)), Math.cos(angle / 2)];
  const turn = (q, v) => {
    const t = cross(q, v).map((x) => 2 * x);
    return add(add(v, t, q[3]), cross(q, t));
  };
  // The shortest turn from one direction to another.
  const between = (a, b) => {
    const c = cross(a, b);
    return size(c) < 1e-9 ? [0, 0, 0, 1] : about(c, Math.atan2(size(c), dot(a, b)));
  };
  function slerp(a, b, t) {
    let d = a[0] * b[0] + a[1] * b[1] + a[2] * b[2] + a[3] * b[3];
    const s = d < 0 ? -1 : 1;
    d = Math.min(1, Math.abs(d));
    const w = Math.acos(d);
    const [p, q] = w < 1e-4 ? [1 - t, t] : [Math.sin((1 - t) * w) / Math.sin(w), Math.sin(t * w) / Math.sin(w)];
    return unit(a.map((v, i) => v * p + b[i] * q * s));
  }

  function random(seed) {
    let h = 2166136261;
    for (const c of String(seed)) h = Math.imul(h ^ c.charCodeAt(0), 16777619);
    return () => {
      h = (h + 0x6d2b79f5) | 0;
      let t = Math.imul(h ^ (h >>> 15), 1 | h);
      t = (t + Math.imul(t ^ (t >>> 7), 61 | t)) ^ t;
      return ((t ^ (t >>> 14)) >>> 0) / 4294967296;
    };
  }

  // The face that looks up, and the same position lying exactly flat.
  function flat(q) {
    let top = 0;
    NORMALS.forEach((n, i) => turn(q, n)[2] > turn(q, NORMALS[top])[2] && (top = i));
    return { top, q: times(between(turn(q, NORMALS[top]), [0, 0, 1]), q) };
  }

  // One throw from a distance, as positions over time.
  function simulate(rnd, reach) {
    const side = rnd() < 0.5 ? -1 : 1;
    let p = [side * reach, (rnd() - 0.5) * 1.6, 2 + rnd() * 1.2];
    const pace = reach * (1.35 + rnd() * 1.1);
    let v = [-side * pace, -p[1] * 0.8 + (rnd() - 0.5) * 2, -3];
    let w = [(rnd() - 0.5) * 8, -side * pace * (0.9 + rnd() * 0.5), (rnd() - 0.5) * 8];
    let q = unit([rnd() - 0.5, rnd() - 0.5, rnd() - 0.5, rnd() - 0.5]);
    const frames = [];
    const hits = [];
    let quiet = 0;
    let heard = -1;
    let turns = 0;
    let slid = 0; // how far it went lying on a face
    for (let t = 0; t < 2.3; t += STEP) {
      v[2] -= G * STEP;
      const arms = p[2] < 1 ? CORNERS.map((c) => turn(q, c)) : []; // nothing touches higher up
      let deep = 0;
      let hard = 0;
      for (let round = 0; round < 4; round++) {
        for (const r of arms) {
          const z = p[2] + r[2];
          if (z > 0) continue;
          deep = Math.min(deep, z);
          const at = add(v, cross(w, r));
          if (at[2] >= 0) continue;
          const e = at[2] < -2.5 && round === 0 ? BOUNCE : 0;
          const n = cross(r, [0, 0, 1]);
          const push = (-(1 + e) * at[2]) / (1 + dot(n, n) / INERTIA);
          hard = Math.max(hard, push);
          const slip = [at[0], at[1], 0];
          const fast = size(slip);
          let j = [0, 0, push];
          if (fast > 1e-6) {
            const dir = slip.map((x) => -x / fast);
            const m = cross(r, dir);
            j = add(j, dir, Math.min(RUB * push, fast / (1 + dot(m, m) / INERTIA)));
          }
          v = add(v, j);
          w = add(w, cross(r, j), 1 / INERTIA);
        }
      }
      if (deep < 0) {
        p[2] -= deep * 0.6;
        w = w.map((x) => x * (1 - 1 * STEP));
        v = [v[0] * (1 - 0.8 * STEP), v[1] * (1 - 0.8 * STEP), v[2]];
      }
      if (hard > 1.2 && t - heard > 0.05) {
        hits.push({ t, hard: Math.min(1, hard / 12), x: p[0] });
        heard = t;
      }
      p = add(p, v, STEP);
      const spin = size(w);
      turns += (spin * STEP) / (2 * Math.PI);
      if (spin > 1e-9) q = unit(times(about(w, spin * STEP), q));
      frames.push({ p, q });
      if (-side * p[0] > 4.5) return null; // much too far
      if (p[2] > LOW + 0.12) {
        quiet = 0;
        continue;
      }
      const rest = flat(q);
      const level = turn(q, NORMALS[rest.top])[2];
      if (level > 0.96) slid += Math.hypot(v[0], v[1]) * STEP;
      if (slid > 1.5) return null;
      quiet = size(w) < 0.9 && size(v) < 0.6 && level > 0.9985 ? quiet + 1 : 0;
      if (quiet > 6) return { frames, hits, time: t, turns, slid, ...rest, p, side };
    }
    return null;
  }

  // A throw that tumbles well, hardly slides, and stops soon and near the middle.
  function plan(seed, reach) {
    const rnd = random(seed);
    let best = null;
    let least = Infinity;
    for (let i = 0; i < 50 && least > 0; i++) {
      const s = simulate(rnd, reach);
      if (!s) continue;
      const out = (x, a, b) => Math.max(0, a - x, x - b);
      const bad =
        out(s.time, 1.2, 2) * 4 + out(Math.abs(s.p[0]), 0, 3) * 2 + out(Math.abs(s.p[1]), 0, 1.2) * 3 + out(s.turns, 1.6 + reach * 0.2, 9) * 2 + out(s.slid, 0, 0.8) * 2;
      if (bad < least) [best, least] = [s, bad];
    }
    return best;
  }

  // Lying flat with this face up, turned about so that one corner of it is
  // farthest from the viewer: that is the top of its number.
  function upright(q, top) {
    let best = null;
    FACES[top].forEach((c, i) => {
      const d = turn(q, CORNERS[c]);
      const angle = Math.atan2(d[0], d[1]);
      if (!best || Math.abs(angle) < Math.abs(best.angle)) best = { angle, i };
    });
    return { q: times(about([0, 0, 1], best.angle), q), up: best.i };
  }

  // ==================== DRAWING ====================
  let canvas = null;
  let now = null; // { limit, numbers, up, rest, sim, start }
  let frame = 0;

  // Numbers on the faces: the rolled one on top, the others in any order.
  function numbered(limit, top) {
    const others = [5, 12, 6, 11, 7, 10, 8, 9].filter((n) => n !== limit);
    return FACES.map((_, i) => (i === top ? limit : others.pop()));
  }

  const LAMP = unit([-0.45, 0.6, 0.85]);

  function paint(c, p, q, unitPx, cx, cy, numbers, up, top) {
    const world = CORNERS.map((v) => add(turn(q, v), p));
    const see = (v) => {
      const s = unitPx * (1 + NEAR * (v[2] - 2 * LOW)); // full size when it lies in its place
      return [cx + p[0] * unitPx + (v[0] - p[0]) * s, cy - p[1] * unitPx - (v[1] - p[1]) * s];
    };
    // The shadow falls away from the lamp and gets softer with height.
    const low = Math.max(0, p[2] - LOW);
    const shade = world.map((v) => see([v[0] + v[2] * 0.3, v[1] - v[2] * 0.36, 0]));
    c.save();
    c.shadowColor = `rgba(0, 0, 0, ${0.62 / (1 + low * 0.5)})`;
    c.shadowBlur = unitPx * (0.16 + low * 0.18) * c.getTransform().a;
    c.shadowOffsetX = 5000 * c.getTransform().a;
    c.beginPath();
    hull(shade).forEach(([x, y], i) => (i ? c.lineTo(x - 5000, y) : c.moveTo(x - 5000, y)));
    c.closePath();
    c.fill();
    c.restore();

    const pts = world.map(see);
    c.lineJoin = "round";
    FACES.map((f, i) => ({ f, i, n: turn(q, NORMALS[i]) }))
      .filter(({ f }) => {
        const [a, b, d] = f.map((k) => pts[k]);
        return (b[0] - a[0]) * (d[1] - a[1]) - (b[1] - a[1]) * (d[0] - a[0]) < 0;
      })
      .forEach(({ f, i, n }) => {
        const [a, b, d] = f.map((k) => pts[k]);
        const light = Math.max(0, dot(n, LAMP));
        const shine = Math.pow(Math.max(0, 2 * light * n[2] - LAMP[2]), 14); // the lamp mirrored towards the viewer
        const tone = (k) => {
          const g = 0.2 + 0.72 * light + k;
          return `rgb(${Math.min(255, 218 * g + 90 * shine)}, ${Math.min(255, 26 * g + 80 * shine)}, ${Math.min(255, 36 * g + 80 * shine)})`;
        };
        // Brighter towards the lamp.
        const ends = [a, b, d].sort((s, t) => s[0] + s[1] * 1.3 - t[0] - t[1] * 1.3);
        const fill = c.createLinearGradient(...ends[0], ...ends[2]);
        fill.addColorStop(0, tone(0.2));
        fill.addColorStop(1, tone(-0.12));
        c.beginPath();
        c.moveTo(...a);
        c.lineTo(...b);
        c.lineTo(...d);
        c.closePath();
        c.fillStyle = fill;
        c.fill();
        c.lineWidth = unitPx * 0.045;
        c.strokeStyle = tone(-0.05);
        c.stroke();
        c.lineWidth = Math.max(0.8, unitPx * 0.016);
        c.strokeStyle = `rgba(255, 190, 185, ${0.25 + 0.45 * light})`;
        c.stroke();

        // The number lies on the face: its own flat axes give the drawing.
        const t = i === top ? up : 0;
        const [u, l, r] = [f[t], f[(t + 1) % 3], f[(t + 2) % 3]].map((k) => pts[k]);
        const mid = [(u[0] + l[0] + r[0]) / 3, (u[1] + l[1] + r[1]) / 3];
        const ex = [(r[0] - l[0]) / Math.SQRT2, (r[1] - l[1]) / Math.SQRT2]; // the edge is √2 long
        const h = Math.sqrt(2 / 3); // from the middle of a face to its corner
        const ey = [(mid[0] - u[0]) / h, (mid[1] - u[1]) / h];
        c.save();
        c.transform(ex[0] / 100, ex[1] / 100, ey[0] / 100, ey[1] / 100, mid[0], mid[1]);
        c.font = "700 66px Georgia, 'Times New Roman', serif";
        c.textAlign = "center";
        c.textBaseline = "alphabetic";
        c.fillStyle = `rgba(255, 255, 255, ${0.45 + 0.55 * Math.min(1, light + shine)})`;
        c.shadowColor = "rgba(60, 0, 0, 0.6)";
        c.shadowBlur = 3;
        const text = String(numbers[i]);
        const box = c.measureText(text);
        c.fillText(text, 0, (box.actualBoundingBoxAscent - box.actualBoundingBoxDescent) / 2 + 2);
        if (text === "6" || text === "9") c.fillRect(-14, 32, 28, 4);
        c.restore();
      });
  }

  function hull(pts) {
    const s = [...pts].sort((a, b) => a[0] - b[0] || a[1] - b[1]);
    const half = (list) => {
      const h = [];
      for (const p of list) {
        while (h.length > 1 && (h.at(-1)[0] - h.at(-2)[0]) * (p[1] - h.at(-2)[1]) - (h.at(-1)[1] - h.at(-2)[1]) * (p[0] - h.at(-2)[0]) <= 0) h.pop();
        h.push(p);
      }
      return h.slice(0, -1);
    };
    return [...half(s), ...half(s.reverse())];
  }

  // Where the die belongs: the middle of the slot, as large as it allows.
  function place() {
    const slot = document.querySelector(".hs-die");
    if (!canvas || !slot) return null;
    const box = canvas.getBoundingClientRect();
    const at = slot.getBoundingClientRect();
    if (!box.width || !at.height) return null;
    const px = (at.height / 2 / Math.sqrt(2 / 3)) * 0.98;
    return { px, cx: at.left + at.width / 2 - box.left, cy: at.top + at.height / 2 - box.top, w: box.width, h: box.height };
  }

  const smooth = (t) => t * t * (3 - 2 * t);

  function draw() {
    frame = 0;
    const at = now && place();
    if (!at) return;
    const scale = Math.min(2, window.devicePixelRatio || 1);
    const [w, h] = [Math.round(at.w * scale), Math.round(at.h * scale)];
    if (canvas.width !== w || canvas.height !== h) [canvas.width, canvas.height] = [w, h];
    const c = canvas.getContext("2d");
    c.setTransform(scale, 0, 0, scale, 0, 0);
    c.clearRect(0, 0, at.w, at.h);
    let p = [0, 0, LOW];
    let q = now.rest;
    const { sim } = now;
    if (sim) {
      const t = (performance.now() - now.start) / 1000;
      const last = sim.frames.length - 1;
      if (t < sim.time) {
        const f = Math.min(last, t / STEP);
        const [a, b] = [sim.frames[Math.floor(f)], sim.frames[Math.min(last, Math.floor(f) + 1)]];
        p = a.p.map((v, i) => v + (b.p[i] - v) * (f % 1));
        q = slerp(a.q, b.q, f % 1);
      } else if (t < sim.time + HOLD + LIFT) {
        const k = smooth(Math.max(0, (t - sim.time - HOLD) / LIFT));
        p = [sim.p[0] * (1 - k), sim.p[1] * (1 - k), LOW + 1.1 * Math.sin(Math.PI * k)];
        q = slerp(sim.frames[last].q, now.rest, k);
      } else now.sim = null;
      frame = requestAnimationFrame(draw);
    }
    paint(c, p, q, at.px, at.cx, at.cy, now.numbers, now.up, now.top);
  }

  const redraw = () => {
    if (!frame) frame = requestAnimationFrame(draw);
  };

  function attach() {
    if (canvas) return;
    canvas = document.getElementById("hs-table-die");
    if (canvas) new ResizeObserver(redraw).observe(canvas);
  }

  window.HitDie = {
    // Throws the die; the number is known when it stops. Returns the seconds until
    // then, and until it is out of the way. onHit(hard, side) is called for each
    // knock on the felt.
    roll(limit, seed, onHit) {
      attach();
      const at = place();
      const sim = at && plan(seed, Math.max(3.5, Math.min(8.5, at.w / 2 / at.px - 0.6)));
      if (!sim) {
        this.show(limit);
        return { stops: 0, clear: 0 };
      }
      const { q, up } = upright(sim.q, sim.top);
      now = { limit, numbers: numbered(limit, sim.top), up, top: sim.top, rest: q, sim, start: performance.now() };
      const mine = now;
      sim.hits.forEach((x) => setTimeout(() => now === mine && onHit && onHit(x.hard, Math.max(-1, Math.min(1, x.x / 8))), x.t * 1000));
      redraw();
      return { stops: sim.time, clear: sim.time + HOLD + LIFT * 0.6 };
    },
    // The die in its place, showing this number.
    show(limit) {
      attach();
      if (!now || now.limit !== limit) {
        const lying = flat(between(NORMALS[0], [0, 0, 1]));
        const { q, up } = upright(lying.q, lying.top);
        now = { limit, numbers: numbered(limit, lying.top), up, top: lying.top, rest: q, sim: null, start: 0 };
      }
      redraw();
    },
    clear() {
      now = null;
    },
  };
})();
