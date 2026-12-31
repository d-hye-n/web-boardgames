// Dice that are thrown onto the table: a small simulation, drawn with WebGL on a
// canvas over the felt. No library and no pictures.
//
// The server has rolled already. A throw is worked out first, and then the pips
// are put on so that the rolled face ends on top; it looks the same as a die that
// happened to fall that way.
//
// Lengths are half sides of a die, so a die is 2 wide. x goes right, y away from
// the viewer and z up; the felt is z = 0. Matrices are lists of three columns.
// Thrown dice are smaller, as if the felt were far below; the numbers of a throw
// are in half sides of such a small die.
(function () {
  const EDGE = 0.2; // radius of the rounded edges
  const FLAT = 1 - EDGE;

  // A whole throw, in seconds. The dice drop onto the felt and roll until their
  // speed is spent, lie still for a moment, line up, and the whole row is lifted.
  const LENGTH = 1.05;
  const MOST = 1.3; // a throw takes no longer before it is fitted into that,
  const TURNS = 1.4; // and turns each die about this often
  const PICK = 0.08; // dice that are thrown again go into the hand first
  const STILL = 0.04;
  const LIFT = 0.3; // lining up and rising
  const CLEAR = 0.2; // held dice get out of the way
  const DROP = 1.5; // a die that is laid down turns over from this far (radians)
  const SWEEP = 0.2; // the dice leave the table at the end of a turn
  const SMALL = 0.62; // a die on the felt, next to one in its place
  const NEAR = 0.085; // how much bigger it looks for each half side of height
  const SLOW = 1.1; // the pace of a throw drops to 1/e to the power of this

  const clamp = (v, a = 0, b = 1) => (v < a ? a : v > b ? b : v);
  const smooth = (v) => v * v * (3 - 2 * v);
  const mix = (a, b, t) => a + (b - a) * t;
  // How far a throw has come at t of its time: fast at first, slower and slower.
  const spend = (t) => (1 - Math.exp(-SLOW * t)) / (1 - Math.exp(-SLOW));
  const spent = (s) => -Math.log(1 - s * (1 - Math.exp(-SLOW))) / SLOW; // and the other way round
  const mix3 = (a, b, t) => [mix(a[0], b[0], t), mix(a[1], b[1], t), mix(a[2], b[2], t)];
  const cross = (a, b) => [a[1] * b[2] - a[2] * b[1], a[2] * b[0] - a[0] * b[2], a[0] * b[1] - a[1] * b[0]];
  const unit = (q) => {
    const l = Math.hypot(...q);
    return q.map((v) => v / l);
  };

  // ==================== TURNING ====================
  function toMatrix([x, y, z, w], m = []) {
    m[0] = 1 - 2 * (y * y + z * z);
    m[1] = 2 * (x * y + z * w);
    m[2] = 2 * (x * z - y * w);
    m[3] = 2 * (x * y - z * w);
    m[4] = 1 - 2 * (x * x + z * z);
    m[5] = 2 * (y * z + x * w);
    m[6] = 2 * (x * z + y * w);
    m[7] = 2 * (y * z - x * w);
    m[8] = 1 - 2 * (x * x + y * y);
    return m;
  }

  function toQuat(m) {
    const t = m[0] + m[4] + m[8];
    if (t > 0) return unit([m[5] - m[7], m[6] - m[2], m[1] - m[3], 1 + t]);
    if (m[0] >= m[4] && m[0] >= m[8]) return unit([1 + m[0] - m[4] - m[8], m[3] + m[1], m[6] + m[2], m[5] - m[7]]);
    if (m[4] >= m[8]) return unit([m[3] + m[1], 1 + m[4] - m[0] - m[8], m[7] + m[5], m[6] - m[2]]);
    return unit([m[6] + m[2], m[7] + m[5], 1 + m[8] - m[0] - m[4], m[1] - m[3]]);
  }

  // The short way from one turn to the other.
  function between(a, b, t) {
    const near = a[0] * b[0] + a[1] * b[1] + a[2] * b[2] + a[3] * b[3] < 0 ? -1 : 1;
    return unit(a.map((v, i) => v * near * (1 - t) + b[i] * t));
  }

  function times(a, b) {
    const m = [];
    for (let c = 0; c < 3; c++) {
      for (let r = 0; r < 3; r++) m.push(a[r] * b[c * 3] + a[r + 3] * b[c * 3 + 1] + a[r + 6] * b[c * 3 + 2]);
    }
    return m;
  }

  const undo = (m) => [m[0], m[3], m[6], m[1], m[4], m[7], m[2], m[5], m[8]];

  // The nearest way for a die to lie square on the table.
  function settled(m) {
    let k = 0; // the axis that points up or down
    for (const i of [1, 2]) if (Math.abs(m[i * 3 + 2]) > Math.abs(m[k * 3 + 2])) k = i;
    const i = (k + 1) % 3;
    const up = [0, 0, Math.sign(m[k * 3 + 2])];
    const [x, y] = [m[i * 3], m[i * 3 + 1]];
    const side = Math.abs(x) > Math.abs(y) ? [Math.sign(x), 0, 0] : [0, Math.sign(y), 0];
    const cols = [];
    cols[k] = up;
    cols[i] = side;
    cols[(k + 2) % 3] = cross(up, side);
    return cols.flat();
  }

  // A die lying with this face up, the pips upright. Opposite faces make 7: the
  // die's z axis runs from 6 to 1, x from 5 to 2 and y from 4 to 3.
  const FACE = [
    null,
    [1, 0, 0, 0, 1, 0, 0, 0, 1],
    [0, 0, 1, 1, 0, 0, 0, 1, 0],
    [0, 1, 0, 0, 0, 1, 1, 0, 0],
    [0, -1, 0, 0, 0, -1, 1, 0, 0],
    [0, 0, -1, 1, 0, 0, 0, -1, 0],
    [1, 0, 0, 0, -1, 0, 0, 0, -1],
  ];

  // ==================== THROWING ====================
  // How a die flies, bounces and rubs was tried out: one should see it turn from
  // side to side, and it should come to rest on a side, not on an edge.
  const GRAVITY = 260;
  const STEP = 1 / 240;
  const SPIN = 1 / 0.6; // how easily a die turns; its mass is 1
  const BLUR = 22; // turning faster than this, a die is no longer seen to be one
  const TIP = GRAVITY * (FLAT * Math.SQRT2 + EDGE - 1); // the energy it takes to get over an edge
  const CORNERS = [];
  for (const x of [-FLAT, FLAT]) for (const y of [-FLAT, FLAT]) for (const z of [-FLAT, FLAT]) CORNERS.push([x, y, z]);

  // Two things touch: die a gets pushed along n, off die b or off the table if
  // there is no b, and rubs. r and s lead from the middles to where they touch.
  // Returns how hard it was.
  function push(a, b, rx, ry, rz, sx, sy, sz, nx, ny, nz, bounce, grip) {
    const { v, w } = a;
    let ux = v[0] + w[1] * rz - w[2] * ry;
    let uy = v[1] + w[2] * rx - w[0] * rz;
    let uz = v[2] + w[0] * ry - w[1] * rx;
    if (b) {
      ux -= b.v[0] + b.w[1] * sz - b.w[2] * sy;
      uy -= b.v[1] + b.w[2] * sx - b.w[0] * sz;
      uz -= b.v[2] + b.w[0] * sy - b.w[1] * sx;
    }
    const into = ux * nx + uy * ny + uz * nz;
    if (into >= 0) return 0;
    const ease = (x, y, z) => {
      let k = 1 + SPIN * ((ry * z - rz * y) ** 2 + (rz * x - rx * z) ** 2 + (rx * y - ry * x) ** 2);
      if (b) k += 1 + SPIN * ((sy * z - sz * y) ** 2 + (sz * x - sx * z) ** 2 + (sx * y - sy * x) ** 2);
      return k;
    };
    const hit = (x, y, z) => {
      v[0] += x;
      v[1] += y;
      v[2] += z;
      w[0] += SPIN * (ry * z - rz * y);
      w[1] += SPIN * (rz * x - rx * z);
      w[2] += SPIN * (rx * y - ry * x);
      if (!b) return;
      b.v[0] -= x;
      b.v[1] -= y;
      b.v[2] -= z;
      b.w[0] -= SPIN * (sy * z - sz * y);
      b.w[1] -= SPIN * (sz * x - sx * z);
      b.w[2] -= SPIN * (sx * y - sy * x);
    };
    const j = (-(into < -5 ? 1 + bounce : 1) * into) / ease(nx, ny, nz);
    hit(nx * j, ny * j, nz * j);
    const tx = ux - into * nx;
    const ty = uy - into * ny;
    const tz = uz - into * nz;
    const slip = Math.hypot(tx, ty, tz);
    if (slip > 1e-6) {
      const f = -Math.min(grip * j, slip / ease(tx / slip, ty / slip, tz / slip)) / slip;
      hit(tx * f, ty * f, tz * f);
    }
    return j;
  }

  function part(a, b, nx, ny, nz, depth) {
    const k = depth * 0.4;
    for (const [d, by] of [[a, k], [b, -k]]) {
      d.p[0] += nx * by;
      d.p[1] += ny * by;
      d.p[2] += nz * by;
    }
  }

  // The corners of die a against the box of die b.
  function poke(a, b) {
    const m = a.m;
    const k = b.m;
    let hard = 0;
    let deepest = 0;
    let along = null;
    for (const c of CORNERS) {
      const rx = m[0] * c[0] + m[3] * c[1] + m[6] * c[2];
      const ry = m[1] * c[0] + m[4] * c[1] + m[7] * c[2];
      const rz = m[2] * c[0] + m[5] * c[1] + m[8] * c[2];
      const gx = a.p[0] + rx - b.p[0];
      const gy = a.p[1] + ry - b.p[1];
      const gz = a.p[2] + rz - b.p[2];
      const x = k[0] * gx + k[1] * gy + k[2] * gz;
      const y = k[3] * gx + k[4] * gy + k[5] * gz;
      const z = k[6] * gx + k[7] * gy + k[8] * gz;
      const ex = Math.abs(x) - FLAT;
      const ey = Math.abs(y) - FLAT;
      const ez = Math.abs(z) - FLAT;
      const most = Math.max(ex, ey, ez);
      if (most > 2 * EDGE) continue;
      let ox = most > 0 ? Math.max(ex, 0) : ex === most ? 1 : 0;
      let oy = most > 0 ? Math.max(ey, 0) : !ox && ey === most ? 1 : 0;
      let oz = most > 0 ? Math.max(ez, 0) : !ox && !oy ? 1 : 0;
      const l = Math.hypot(ox, oy, oz);
      const depth = 2 * EDGE - (most > 0 ? l : most);
      if (depth <= 0) continue;
      ox *= Math.sign(x) / l;
      oy *= Math.sign(y) / l;
      oz *= Math.sign(z) / l;
      const nx = k[0] * ox + k[3] * oy + k[6] * oz;
      const ny = k[1] * ox + k[4] * oy + k[7] * oz;
      const nz = k[2] * ox + k[5] * oy + k[8] * oz;
      const [ax, ay, az] = [rx - nx * EDGE, ry - ny * EDGE, rz - nz * EDGE];
      const [bx, by, bz] = [gx - nx * EDGE, gy - ny * EDGE, gz - nz * EDGE];
      const j = push(a, b, ax, ay, az, bx, by, bz, nx, ny, nz, 0.35, 0.15);
      hard = Math.max(hard, j);
      if (depth > deepest) {
        deepest = depth;
        along = [nx, ny, nz];
      }
    }
    if (along) part(a, b, ...along, deepest);
    return hard;
  }

  function meet(a, b) {
    const d = [a.p[0] - b.p[0], a.p[1] - b.p[1], a.p[2] - b.p[2]];
    const l = Math.hypot(...d);
    if (l > 3.3) return 0;
    const hard = Math.max(poke(a, b), poke(b, a));
    if (l < 2 && l > 0.01) part(a, b, d[0] / l, d[1] / l, d[2] / l, 2 - l); // edge on edge
    return hard;
  }

  // Drops n dice from the hand and lets them roll, away from the side they come
  // from. Notes where they are 120 times a second, until all lie still, and what
  // they hit.
  function simulate(n, side) {
    const some = (a) => (Math.random() * 2 - 1) * a;
    const [dx, dy] = unit([some(0.25), -side]);
    const speed = 36 + some(3);
    const dice = [];
    for (let i = 0; i < n; i++) {
      // A handful: three abreast, the others behind them.
      const across = (i < 3 ? i - (Math.min(n, 3) - 1) / 2 : i - 3.5) * 2.7;
      const back = (i < 3 ? 0 : 2.7) + Math.random() * 0.5;
      const v = speed * (1 + some(0.15));
      const q = unit([some(1), some(1), some(1), some(1)]);
      dice.push({
        p: [-dy * across - dx * back, dx * across - dy * back, 7 + some(1)],
        v: [dx * v - dy * across * 1.6 + some(3), dy * v + dx * across * 1.6 + some(3), some(4)],
        w: [-dy * 14 + some(6), dx * 14 + some(6), some(6)],
        q,
        m: toMatrix(q),
        heard: -1,
        track: [],
      });
    }
    const hits = [];
    const hear = (d, t, what, j) => {
      if (j < 3 || t - d.heard < 0.03) return;
      d.heard = t;
      hits.push({ t, what, hard: clamp(j / 24), side: clamp(d.p[0] / 12, -1, 1) });
    };
    let last = 0; // when something moved
    for (let s = 0; s * STEP < last + 0.03 && s * STEP < MOST; s++) {
      const t = s * STEP;
      dice.forEach((d, i) => {
        const { p, v, w, q, m } = d;
        if (s) {
          v[2] -= GRAVITY * STEP;
          for (let k = 0; k < 3; k++) p[k] += v[k] * STEP;
          const [x, y, z, r] = q;
          const h = STEP / 2;
          q[0] += h * (w[0] * r + w[1] * z - w[2] * y);
          q[1] += h * (w[1] * r + w[2] * x - w[0] * z);
          q[2] += h * (w[2] * r + w[0] * y - w[1] * x);
          q[3] -= h * (w[0] * x + w[1] * y + w[2] * z);
          const l = Math.hypot(q[0], q[1], q[2], q[3]);
          for (let k = 0; k < 4; k++) q[k] /= l;
        }
        toMatrix(q, m);
        if (p[2] < 1.8) {
          let deep = 0;
          for (const c of CORNERS) {
            const rz = m[2] * c[0] + m[5] * c[1] + m[8] * c[2] - EDGE;
            const depth = -(p[2] + rz);
            if (depth <= 0) continue;
            const rx = m[0] * c[0] + m[3] * c[1] + m[6] * c[2];
            const ry = m[1] * c[0] + m[4] * c[1] + m[7] * c[2];
            hear(d, t, "felt", push(d, null, rx, ry, rz, 0, 0, 0, 0, 0, 1, 0.45, 0.8));
            deep = Math.max(deep, depth);
          }
          if (deep) {
            p[2] += deep * 0.7;
            const energy = (v[0] ** 2 + v[1] ** 2 + v[2] ** 2 + (w[0] ** 2 + w[1] ** 2 + w[2] ** 2) / SPIN) / 2 + GRAVITY * (p[2] - 1);
            const rub = energy < TIP || t > MOST - 0.35 ? 30 : 0.2; // the felt soon stops one that only rocks
            const turn = Math.max(1 + rub * STEP, Math.hypot(...w) / BLUR);
            for (let k = 0; k < 3; k++) w[k] /= turn;
            for (let k = 0; k < 2; k++) v[k] /= 1 + rub * STEP;
          }
        }
        for (let k = i + 1; k < n; k++) hear(d, t, "die", meet(d, dice[k]));
        if (Math.hypot(...v) > 3 || Math.hypot(...w) > 3) last = t;
      });
      if (s % 2 === 0) for (const d of dice) d.track.push([...d.p, ...d.q]);
    }
    return { dice, hits, last };
  }

  // Where a die is t seconds after it was let go, and how it is turned.
  function follow({ track }, t) {
    const k = Math.min(Math.floor(t * 120), track.length - 2);
    const s = clamp(t * 120 - k);
    return { p: mix3(track[k], track[k + 1], s), q: between(track[k].slice(3), track[k + 1].slice(3), s) };
  }

  // How far a die turned from one moment of its track to another, in radians.
  const apart = (a, b) => 2 * Math.acos(Math.min(1, Math.abs(a[3] * b[3] + a[4] * b[4] + a[5] * b[5] + a[6] * b[6])));

  // Which die goes to which place, and how bad the throw is. The felt is the same
  // everywhere, so the whole throw gets moved to where its places are.
  function assign({ dice, last }, places, box) {
    let cost = last > MOST - 0.2 ? 1000 : 0;
    let turns = 0;
    const rests = []; // when each has all but come to rest
    const ways = dice.map(({ track }) => {
      const lies = track[track.length - 1];
      const m = toMatrix(lies.slice(3));
      if (lies[2] > 1.2 || Math.max(Math.abs(m[2]), Math.abs(m[5]), Math.abs(m[8])) < 0.98) cost += 1000; // not flat
      for (let k = 4; k < track.length; k += 4) turns += apart(track[k - 4], track[k]) / (2 * Math.PI) / dice.length;
      let k = track.length - 1;
      while (k > 0 && apart(track[k - 1], lies) < 0.15) k--;
      rests.push(k / 120);
      return { track, lies, flat: toQuat(settled(m)) };
    });
    cost += 60 * Math.max(0, TURNS - turns); // it should be seen to roll
    rests.sort((a, b) => a - b);
    const rest = rests[rests.length - 1];
    cost += 80 * (rest - rests[rests.length >> 1]); // nobody likes to wait for the last one
    ways.sort((a, b) => a.lies[0] - b.lies[0]); // so that they do not cross
    const middle = (list, k) => list.reduce((sum, p) => sum + p[k], 0) / list.length;
    const off = [0, 1].map((k) => middle(places, k) - middle(ways.map((w) => w.lies), k) * SMALL + Math.random() - 0.5);
    ways.forEach((way, k) => {
      const [x, y] = [way.lies[0] * SMALL + off[0], way.lies[1] * SMALL + off[1]];
      if (Math.abs(x) > box.x - 1 || y > box.top - 1 || y < box.bottom + 1) cost += 1000; // off the felt
      cost += (places[k][0] - x) ** 2 + (places[k][1] - y) ** 2;
      Object.assign(way, { off, to: places[k] });
    });
    return { cost, ways, rest };
  }

  // Tries throws until one ends well. places are those of the thrown dice.
  function plan(places, box, side) {
    let best = null;
    const until = performance.now() + 12;
    do {
      const sim = simulate(places.length, side);
      const found = assign(sim, places, box);
      if (!best || found.cost < best.cost) best = { ...found, hits: sim.hits.filter((h) => h.t < found.rest), last: found.rest };
    } while (best.cost >= 5 * places.length && performance.now() < until);
    return best;
  }

  // ==================== DRAWING ====================
  const TILT = 0.4; // how far the camera leans back from straight above
  const DISTANCE = 42;
  const LIGHT = unit([-0.46, 0.4, 0.82]);

  const SEE = `
    precision highp float;
    uniform vec3 eye;
    uniform vec2 tilt;
    uniform vec4 lens;
    vec4 see(vec3 p) {
      vec3 e = p - eye;
      float z = e.y * tilt.y - e.z * tilt.x;
      return vec4(e.x * lens.x + z * lens.z, (e.y * tilt.x + e.z * tilt.y) * lens.y + z * lens.w, 1.182 * z - 21.82, z);
    }`;

  // What a die does to the felt: its shadow, and the gold frame when it is held.
  const GROUND_VS = `${SEE}
    attribute vec2 at;
    uniform vec4 area;
    varying vec2 g;
    void main() {
      g = area.xy + at * area.zw;
      gl_Position = see(vec3(g, 0.));
    }`;
  const GROUND_FS = `
    precision highp float;
    varying vec2 g;
    uniform mat3 turn;
    uniform vec4 pos; // center and scale
    uniform vec3 light;
    uniform vec4 look; // alpha, held, suggested, size of a pixel
    float box(vec3 p) {
      vec3 q = abs(p) - ${FLAT.toFixed(2)};
      return length(max(q, 0.)) + min(max(q.x, max(q.y, q.z)), 0.) - ${EDGE.toFixed(2)};
    }
    float square(vec2 p, float size, float r) {
      vec2 q = abs(p) - size + r;
      return length(max(q, 0.)) + min(max(q.x, q.y), 0.) - r;
    }
    void main() {
      vec3 o = (vec3(g, 0.) - pos.xyz) * turn / pos.w;
      vec3 d = light * turn;
      float lit = 1.;
      float t = .04;
      for (int i = 0; i < 18; i++) {
        float h = box(o + d * t);
        lit = min(lit, .5 + 4.5 * h / t);
        t += clamp(h, .07, .8);
        if (lit < .01 || t > 12.) break;
      }
      lit = clamp(lit, 0., 1.);
      lit = lit * lit * (3. - 2. * lit);
      float near = exp(-2.4 * max(box(o), 0.));
      float dark = (1. - (1. - .52 * (1. - lit)) * (1. - .5 * near)) * look.x;

      float e = square((g - pos.xy) / pos.w, 1.27, .38);
      float line = 1. - smoothstep(.055, .055 + look.w * 1.5, abs(e));
      float hold = line * look.y;
      float glow = exp(-3.2 * max(e, 0.)) * .38 * look.y;
      float hint = line * look.z * .75;
      vec3 gold = mix(vec3(1., .83, .38), vec3(.86, .58, .1), smoothstep(-1.4, 1.4, g.x - pos.x - g.y + pos.y));
      vec3 c = gold * (hold + glow * (1. - hold)) * (1. - dark * .6);
      float a = hold + (1. - hold) * max(dark, glow * .55);
      c += vec3(.99, .91, .54) * hint * (1. - a);
      a += hint * (1. - a);
      gl_FragColor = vec4(c, a);
    }`;

  const DIE_VS = `${SEE}
    attribute vec3 at;
    attribute vec3 normal;
    uniform mat3 turn;
    uniform vec4 pos;
    varying vec3 o, p, n;
    void main() {
      o = at;
      n = turn * normal;
      p = turn * at * pos.w + pos.xyz;
      gl_Position = see(p);
    }`;
  const DIE_FS = `
    precision highp float;
    varying vec3 o, p, n;
    uniform vec3 eye;
    uniform vec3 light;
    uniform mat3 turn;
    uniform vec4 look; // alpha, held, hovered, size of a pixel
    uniform float steel; // 1: dark metal with only 4, 5 and 6 on it
    uniform vec4 others[OTHERS];

    // The room as the glossy surface shows it: felt below, a lamp above.
    vec3 room(vec3 r) {
      vec3 c = mix(vec3(.015, .06, .04), vec3(.36, .39, .42), smoothstep(-.25, .8, r.z));
      vec2 q = abs(r.xy / max(r.z, .2) - vec2(-.95, .8)) - vec2(.62, .42);
      float lamp = 1. - smoothstep(-.12, .2, length(max(q, 0.)) + min(max(q.x, q.y), 0.));
      return c + vec3(6.4, 6., 5.3) * lamp * smoothstep(.1, .3, r.z);
    }

    void main() {
      vec3 v = normalize(eye - p);
      vec3 nn = normalize(n);

      // The face this point is on: its axes (right, up, out), the point on it, and
      // how many pips it has.
      vec3 a = abs(o);
      vec3 x, y, z, f;
      vec2 pair;
      if (a.z > a.x && a.z > a.y) { x = turn[0]; y = turn[1]; z = turn[2]; f = o; pair = vec2(1., 6.); }
      else if (a.x > a.y) { x = turn[1]; y = turn[2]; z = turn[0]; f = o.yzx; pair = vec2(2., 5.); }
      else { x = turn[2]; y = turn[0]; z = turn[1]; f = o.zxy; pair = vec2(3., 4.); }
      float face = f.z > 0. ? pair.x : pair.y;
      if (steel > .5 && face < 3.5) face = 7. - face; // loaded: 4, 5 and 6 twice
      z *= sign(f.z);
      vec2 u = f.xy;

      // The nearest pip: its middle c and radius r.
      vec2 c = sign(u) * .46;
      float r = .195;
      if (face < 1.5) { c = vec2(0.); r = .3; }
      else if (face < 3.5) c = u.x > u.y ? vec2(.46, -.46) : vec2(-.46, .46);
      else if (face > 5.5) c = vec2(sign(u.x) * .42, abs(u.y) < .26 ? 0. : sign(u.y) * .52);
      bool odd = face > 2.5 && face < 3.5 || face > 4.5 && face < 5.5;
      if (odd && length(u) < length(u - c)) c = vec2(0.);
      float e = length(u - c) - r;
      float px = look.w / max(dot(v, z), .25);
      float inside = 1. - smoothstep(-px, px, e);

      // How much light gets past the other dice.
      float open = 1.;
      for (int i = 0; i < OTHERS; i++) {
        vec3 q = p - others[i].xyz;
        float b = dot(q, light);
        float s = smoothstep(.7, 1.7, sqrt(max(dot(q, q) - b * b, 0.))) + step(0., b);
        open *= mix(1., min(s, 1.), others[i].w);
      }

      vec3 ivory = mix(vec3(.93, .87, .74), vec3(.045, .052, .066), steel);
      vec3 sky = vec3(.5, .52, .54);
      vec3 felt = vec3(.03, .1, .07) + vec3(.85, .5, .1) * look.y;
      vec3 lamp = vec3(1.28, 1.2, 1.04);

      // The edge of a pip is worn round and catches the light.
      vec3 m = nn;
      if (e > 0.) m = normalize(nn - (x * (u.x - c.x) + y * (u.y - c.y)) / (e + r) * (1. - smoothstep(0., .05, e)) * .55);
      float shade = mix(.42 + .58 * smoothstep(-.1, 1.2, p.z), 1., smoothstep(.2, .9, m.z));
      vec3 lit = lamp * max(dot(m, light) * .86 + .14, 0.) * open + mix(felt, sky, smoothstep(-.9, .9, m.z)) * shade;
      float gloss = mix(.04, .1, steel) + mix(.96, .9, steel) * pow(1. - max(dot(m, v), 0.), 5.);
      vec3 col = ivory * lit + room(reflect(-v, m)) * gloss * shade * mix(.5, 1., open);

      if (inside > 0.) {
        // Look into the pip: a shallow bowl, drilled and painted.
        vec3 d = -vec3(dot(v, x), dot(v, y), dot(v, z));
        vec3 l = vec3(dot(light, x), dot(light, y), dot(light, z));
        float up = .5 * r; // the middle of the ball it was cut with, over the face
        float rr = r * r + up * up;
        vec3 q = vec3(u - c, -up);
        float b = dot(q, d);
        q += d * (sqrt(max(b * b - dot(q, q) + rr, 0.)) - b);
        vec3 w = -(x * q.x + y * q.y + z * q.z) / sqrt(rr);
        vec2 hole = q.xy - l.xy / max(l.z, .08) * (up + q.z);
        float sun = l.z > 0. ? 1. - smoothstep(r * .72, r * 1.05, length(hole)) : 0.;
        vec3 paint = face < 1.5 ? vec3(.62, .028, .03) : vec3(.022, .03, .028);
        paint = mix(paint, vec3(.95, .93, .86), steel);
        vec3 pip = paint * (lamp * max(dot(w, light), 0.) * sun * open * 1.25 + mix(felt, sky, smoothstep(-.6, 1., w.z)) * .7);
        pip += room(reflect(-v, w)) * (.05 + .95 * pow(1. - max(dot(w, v), 0.), 5.)) * (.25 + .5 * sun);
        col = mix(col, pip, inside);
      }

      col = 1. - exp(-1.28 * col * (1. + .1 * look.z));
      gl_FragColor = vec4(pow(col, vec3(.4545)) * look.x, look.x);
    }`;

  // A cube with rounded edges: a grid on each side, closer where it bends.
  function cube() {
    const bend = [0, 1, 2, 3, 4, 5].map((k) => FLAT + EDGE * Math.tan((k / 5) * (Math.PI / 4)));
    const rows = [...bend.map((v) => -v).reverse(), ...bend];
    const n = rows.length;
    const points = [];
    const index = [];
    for (let axis = 0; axis < 3; axis++) {
      for (const side of [-1, 1]) {
        const first = points.length / 6;
        for (const v of rows) {
          for (const u of rows) {
            const at = [];
            at[axis] = side;
            at[(axis + 1) % 3] = u * side; // the other way round, or it faces inwards
            at[(axis + 2) % 3] = v;
            const core = at.map((c) => clamp(c, -FLAT, FLAT));
            const out = unit(at.map((c, i) => c - core[i]));
            points.push(...core.map((c, i) => c + out[i] * EDGE), ...out);
          }
        }
        for (let r = 0; r < n - 1; r++) {
          for (let c = 0; c < n - 1; c++) {
            const a = first + r * n + c;
            index.push(a, a + 1, a + n, a + 1, a + n + 1, a + n);
          }
        }
      }
    }
    return { points: new Float32Array(points), index: new Uint16Array(index) };
  }

  function program(gl, vs, fs) {
    const pr = gl.createProgram();
    for (const [type, src] of [[gl.VERTEX_SHADER, vs], [gl.FRAGMENT_SHADER, fs]]) {
      const sh = gl.createShader(type);
      gl.shaderSource(sh, src);
      gl.compileShader(sh);
      if (!gl.getShaderParameter(sh, gl.COMPILE_STATUS) && !gl.isContextLost()) throw new Error(gl.getShaderInfoLog(sh));
      gl.attachShader(pr, sh);
    }
    gl.linkProgram(pr);
    if (!gl.getProgramParameter(pr, gl.LINK_STATUS) && !gl.isContextLost()) throw new Error(gl.getProgramInfoLog(pr));
    const known = {};
    return {
      use: () => gl.useProgram(pr),
      uni: (name) => (name in known ? known[name] : (known[name] = gl.getUniformLocation(pr, name))),
      feed(name, size, stride, offset) {
        const at = gl.getAttribLocation(pr, name);
        gl.enableVertexAttribArray(at);
        gl.vertexAttribPointer(at, size, gl.FLOAT, false, stride, offset);
      },
    };
  }

  // The canvas and everything on the graphics card, for up to count dice.
  function painter(canvas, count) {
    const gl = canvas.getContext("webgl", { antialias: true });
    if (!gl) return null;
    const rest = Math.max(1, count - 1);
    let ground;
    let die;
    let quad;
    let mesh;
    function load() {
      ground = program(gl, GROUND_VS, GROUND_FS);
      die = program(gl, DIE_VS, DIE_FS.replace(/OTHERS/g, rest));
      const { points, index } = cube();
      mesh = { points: gl.createBuffer(), index: gl.createBuffer(), size: index.length };
      quad = gl.createBuffer();
      gl.bindBuffer(gl.ARRAY_BUFFER, quad);
      gl.bufferData(gl.ARRAY_BUFFER, new Float32Array([-1, -1, 1, -1, -1, 1, 1, 1]), gl.STATIC_DRAW);
      gl.bindBuffer(gl.ARRAY_BUFFER, mesh.points);
      gl.bufferData(gl.ARRAY_BUFFER, points, gl.STATIC_DRAW);
      gl.bindBuffer(gl.ELEMENT_ARRAY_BUFFER, mesh.index);
      gl.bufferData(gl.ELEMENT_ARRAY_BUFFER, index, gl.STATIC_DRAW);
      gl.enable(gl.CULL_FACE);
      gl.enable(gl.BLEND);
      gl.blendFunc(gl.ONE, gl.ONE_MINUS_SRC_ALPHA);
    }
    load();

    function start(pr, cam) {
      pr.use();
      gl.uniform3fv(pr.uni("eye"), cam.eye);
      gl.uniform3fv(pr.uni("light"), LIGHT);
      gl.uniform2f(pr.uni("tilt"), Math.cos(TILT), Math.sin(TILT));
      gl.uniform4fv(pr.uni("lens"), cam.lens);
    }

    // dice: { p, m, scale, alpha, held, hint, hover, steel }
    function draw(cam, dice) {
      if (gl.isContextLost()) return;
      gl.viewport(0, 0, canvas.width, canvas.height);
      gl.clear(gl.COLOR_BUFFER_BIT | gl.DEPTH_BUFFER_BIT);

      start(ground, cam);
      gl.disable(gl.DEPTH_TEST);
      gl.bindBuffer(gl.ARRAY_BUFFER, quad);
      ground.feed("at", 2, 0, 0);
      for (const { p, m, scale, alpha, held, hint } of dice) {
        const [dx, dy] = [(LIGHT[0] / LIGHT[2]) * p[2], (LIGHT[1] / LIGHT[2]) * p[2]]; // the shadow falls this far off
        const reach = 2.6 * scale + p[2] * 0.55;
        gl.uniform4f(ground.uni("area"), p[0] - dx / 2, p[1] - dy / 2, reach, reach);
        gl.uniformMatrix3fv(ground.uni("turn"), false, m);
        gl.uniform4f(ground.uni("pos"), ...p, scale);
        gl.uniform4f(ground.uni("look"), alpha, held, hint, cam.pixel / scale);
        gl.drawArrays(gl.TRIANGLE_STRIP, 0, 4);
      }

      start(die, cam);
      gl.enable(gl.DEPTH_TEST);
      gl.bindBuffer(gl.ARRAY_BUFFER, mesh.points);
      gl.bindBuffer(gl.ELEMENT_ARRAY_BUFFER, mesh.index);
      die.feed("at", 3, 24, 0);
      die.feed("normal", 3, 24, 12);
      for (const d of dice) {
        const others = dice.filter((e) => e !== d).flatMap((e) => [...e.p, e.alpha]);
        while (others.length < 4 * rest) others.push(0, 0, -99, 0);
        gl.uniform4fv(die.uni("others"), others);
        gl.uniformMatrix3fv(die.uni("turn"), false, d.m);
        gl.uniform4f(die.uni("pos"), ...d.p, d.scale);
        gl.uniform4f(die.uni("look"), d.alpha, d.held, d.hover, cam.pixel / d.scale);
        gl.uniform1f(die.uni("steel"), d.steel);
        gl.drawElements(gl.TRIANGLES, mesh.size, gl.UNSIGNED_SHORT, 0);
      }
    }
    return { draw, load };
  }

  // ==================== THE TABLE ====================
  // Lays the canvas over the felt, for count dice. They roll below the top of stage,
  // a part of the felt, and end on the elements slots() gives; held ones wait over
  // banner meanwhile. tilts: how far each lies turned to the left, in radians.
  // Returns null where WebGL does not work.
  function create({ felt, stage, banner, count, slots, tilts = [] }) {
    const canvas = document.createElement("canvas");
    canvas.className = "dice-canvas";
    canvas.setAttribute("aria-hidden", "true");
    let paint = null;
    try {
      paint = painter(canvas, count);
    } catch (e) {
      console.error("3D dice:", e);
    }
    if (!paint) return null;
    felt.appendChild(canvas);

    const calm = window.WBGUtil.calm;
    // at is how a die was drawn last, null if it was not.
    const blank = { value: 0, held: false, hint: false, hover: false, dim: false, steel: false, gold: 0, edge: 0, lift: 0, pale: 0, rise: 0, at: null };
    const dice = Array.from({ length: count }, () => ({ ...blank }));
    const turned = (i, m) => {
      const [c, s] = [Math.cos(tilts[i] || 0), Math.sin(tilts[i] || 0)];
      return times([c, s, 0, -s, c, 0, 0, 0, 1], m);
    };
    const lying = (i) => turned(i, FACE[dice[i].value]);
    let cam = null;
    let places = []; // on the table, by slot
    let rackY, rackScale; // held dice share the turn banner during a reroll
    let box = null; // where dice may lie: { x, bottom, top }
    let side = -1; // the edge the dice come from: -1 near, 1 far
    // The throw or sweep under way: { start, length, timer }, with { ways, last,
    // rack, wait, hits, onHit, onDone } or { gone } (the last pose by slot).
    let move = null;
    let raf = 0;
    let last = 0;

    // Where things are on the page now. Returns false while the table is hidden.
    function measure() {
      const f = felt.getBoundingClientRect();
      const rects = slots().map((el) => el.getBoundingClientRect());
      if (rects.length < count || !f.width || !rects[0].width) return false;
      // Dice and shadows may hang over the felt, but the page must not get wider.
      const mx = clamp(Math.min(f.left, document.documentElement.clientWidth - f.right), 0, 28);
      const my = 96;
      const [w, h] = [f.width + 2 * mx, f.height + 2 * my];
      const dpr = Math.min(2, window.devicePixelRatio || 1);
      const [cw, ch] = [Math.round(w * dpr), Math.round(h * dpr)];
      if (canvas.width !== cw || canvas.height !== ch) Object.assign(canvas, { width: cw, height: ch });
      Object.assign(canvas.style, { left: `${-mx - felt.clientLeft}px`, top: `${-my - felt.clientTop}px`, width: `${w}px`, height: `${h}px` });

      const mids = rects.map((r) => [(r.left + r.right) / 2 - f.left + mx, (r.top + r.bottom) / 2 - f.top + my]);
      const cx = (mids[0][0] + mids[count - 1][0]) / 2;
      const cy = (mids[0][1] + mids[count - 1][1]) / 2;
      const slot = slots()[0].offsetWidth; // its own size, also while an effect scales it
      const zoom = slot * 0.425 * DISTANCE; // so that a die nearly fills its slot
      const [cos, sin] = [Math.cos(TILT), Math.sin(TILT)];
      const eye = [0, -sin * DISTANCE, 1 + cos * DISTANCE];
      cam = { eye, lens: [(2 * zoom) / w, (2 * zoom) / h, (2 * cx) / w - 1, 1 - (2 * cy) / h], pixel: DISTANCE / zoom / dpr };
      // What is seen at (x, y), as high as the middle of a die that lies there.
      const spot = (x, y, height = 1) => {
        const [a, b] = [(x - cx) / zoom, (y - cy) / zoom];
        const t = (eye[2] - height) / (cos + b * sin);
        return [a * t, eye[1] + (sin - b * cos) * t];
      };
      places = mids.map(([x, y]) => spot(x, y));
      const rack = banner.getBoundingClientRect();
      rackScale = Math.min(0.8, rack.height * 0.66 / slot);
      rackY = spot(cx, rack.top + rack.height / 2 - f.top + my, rackScale)[1];
      const top = stage.getBoundingClientRect().top - f.top + my;
      box = { x: Math.min(-spot(mx, cy)[0], spot(w - mx, cy)[0]), bottom: spot(cx, h - my)[1], top: spot(cx, top)[1] };
      return true;
    }

    // A die that is taken from the table: s from 0 to 1.
    function picked(was, s) {
      return { p: [was.p[0], was.p[1], was.p[2] + 3 * s], m: was.m, scale: was.scale * (1 + 0.15 * s), alpha: 1 - smooth(s) };
    }

    // How far the dice are t seconds into a throw: in line, and then up.
    function gather(t) {
      const s = (t - LENGTH + LIFT) / LIFT;
      return [smooth(clamp(s / 0.65)), smooth(clamp((s - 0.35) / 0.65))];
    }

    // A thrown die t seconds into the throw.
    function flight(way, t) {
      if (t < move.wait) return way.before ? picked(way.before, t / move.wait) : null;
      const rolling = LENGTH - LIFT - STILL - move.wait;
      const { p, q } = follow(way, move.last * spend(clamp((t - move.wait) / rolling)));
      const [line, up] = gather(t);
      const size = SMALL * (1 + NEAR * Math.max(0, p[2] - 1)); // high up, dice are bigger and farther apart
      return {
        p: [mix(p[0] * size + way.off[0], way.to[0], line), mix(p[1] * size + way.off[1], way.to[1], line), mix(p[2] * SMALL, 1, up)],
        scale: mix(size, 1, up),
        m: times(toMatrix(between(q, way.ends, line)), way.pips),
        alpha: clamp((t - move.wait) / 0.05),
      };
    }

    // A held die waits over the slots, and gets into line with the others.
    function parked(i, x, t) {
      const [line, up] = gather(t);
      const away = line ? 1 - line : 1 - (1 - clamp(t / CLEAR)) ** 3;
      const scale = line ? mix(mix(rackScale, SMALL, line), 1, up) : mix(1, rackScale, away);
      return { p: [mix(places[i][0], x, away), mix(places[i][1], rackY, away), scale], m: lying(i), scale };
    }

    function frame(now) {
      raf = 0;
      const dt = clamp((now - last) / 1000, 0, 0.05);
      last = now;
      if (!cam) return;
      let busy = !!move;
      const ease = (d, key, to) => {
        d[key] = Math.abs(to - d[key]) < 0.01 || calm.matches ? to : mix(d[key], to, 1 - Math.exp(-20 * dt));
        busy = busy || d[key] !== to;
      };
      const t = move ? Math.max(0, now - move.start) / 1000 : 0;
      const shown = [];
      dice.forEach((d, i) => {
        const way = move && move.ways && move.ways.find((w) => w.slot === i);
        ease(d, "gold", d.held && d.value && !way ? 1 : 0);
        ease(d, "edge", d.hint && !d.held && d.value && !move ? 1 : 0);
        ease(d, "lift", d.hover && d.value && !move ? 1 : 0);
        ease(d, "pale", d.dim && !move ? 1 : 0);
        ease(d, "rise", 0);
        d.at = null;
        if (way) d.at = flight(way, t);
        else if (move && move.rack && move.rack[i] != null) d.at = parked(i, move.rack[i], t);
        else if (move && move.gone && move.gone[i]) d.at = picked(move.gone[i], clamp(t / SWEEP));
        else if (d.value) {
          const [c, s] = [Math.cos(DROP * d.rise), Math.sin(DROP * d.rise)];
          const m = d.rise ? times([1, 0, 0, 0, c, s, 0, -s, c], lying(i)) : lying(i);
          d.at = { p: [...places[i], 1 + d.lift * 0.22 + d.rise * 1.6], m, scale: 1, alpha: (1 - 0.72 * d.pale) * (1 - d.rise) };
        }
        if (d.at) shown.push({ alpha: 1, ...d.at, held: d.gold, hint: d.edge, hover: d.lift, steel: d.steel ? 1 : 0 });
      });
      paint.draw(cam, shown);
      while (move && move.hits && move.hits.length && move.hits[0].t <= t) {
        const h = move.hits.shift();
        if (move.onHit) move.onHit(h.what, h.hard, h.side);
      }
      if (move && t >= move.length) finish();
      if (busy) wake();
    }

    function wake() {
      if (!raf) raf = requestAnimationFrame(frame);
    }

    function begin(m, start = performance.now()) {
      stop();
      // A hidden tab draws no frames, but the game goes on there too.
      const left = m.length * 1000 - (performance.now() - start);
      move = { ...m, start, timer: setTimeout(finish, Math.max(0, left) + 16) };
      last = move.start;
      wake();
    }

    function finish() {
      const { onDone } = move;
      stop();
      measure(); // the page may have changed meanwhile
      wake();
      if (onDone) onDone();
    }

    function stop() {
      if (move) clearTimeout(move.timer);
      move = null;
    }

    function mark({ held, hint, dim }) {
      dice.forEach((d, i) => Object.assign(d, { held: !!held[i], hint: !!(hint && hint[i]), dim: !!(dim && dim[i]) }));
    }

    // Which dice are of dark metal. Those being swept away stay what they were.
    function cast({ steel }) {
      dice.forEach((d, i) => d.value && (d.steel = !!(steel && steel[i])));
    }

    // The dice as they lie, 0 for none. Dice that are gone get swept away; with
    // drop, new ones are laid down and turn over. dim ones are out of play.
    function set(state) {
      mark(state);
      if (dice.some((d, i) => d.value !== state.dice[i])) {
        stop();
        const gone = dice.map((d, i) => (d.value && !state.dice[i] ? d.at : null));
        dice.forEach((d, i) => {
          if (state.drop && state.dice[i] && d.value !== state.dice[i]) d.rise = 1;
          d.value = state.dice[i];
        });
        cast(state);
        if (measure() && !calm.matches && gone.some(Boolean)) begin({ gone, length: SWEEP });
      } else if (!move) {
        cast(state);
        measure();
      }
      wake();
    }

    // Rerolls with held dice always enter from below, clear of the rack.
    // onHit(what, hard, side) is called for each knock that is heard: on the
    // "felt" or on a "die", 0 to 1, from the left (-1) or the right (1).
    function roll({ dice: values, held, steel, mine, onHit, onDone }) {
      const start = performance.now();
      const free = values.map((v, i) => i).filter((i) => !held[i]);
      stop();
      mark({ held });
      dice.forEach((d, i) => (d.value = values[i]));
      cast({ steel });
      if (!measure() || calm.matches || !free.length) {
        if (onHit) onHit("felt", 0.8, 0);
        begin({ length: 0, onDone });
        return;
      }
      const kept = count - free.length;
      const rack = [];
      let rank = 0;
      held.forEach((hold, i) => {
        if (hold) rack[i] = (rank++ - (kept - 1) / 2) * 3 * rackScale;
      });
      side = mine || kept ? -1 : 1;
      const { ways, hits, last } = plan(free.map((i) => places[i]), box, side);
      const wait = free.some((i) => dice[i].at) ? PICK : 0;
      ways.forEach((way, k) => {
        const slot = free[k];
        Object.assign(way, { slot, before: dice[slot].at, pips: times(undo(toMatrix(way.flat)), FACE[values[slot]]), ends: toQuat(turned(slot, toMatrix(way.flat))) });
      });
      // A knock is heard when the die gets there.
      const when = (t) => wait + (LENGTH - LIFT - STILL - wait) * spent(t / last);
      begin({ ways, last, rack, wait, hits: hits.map((h) => ({ ...h, t: when(h.t) })), length: LENGTH, onHit, onDone }, start);
    }

    function clear() {
      stop();
      dice.forEach((d) => Object.assign(d, blank));
      wake();
    }

    // The die the pointer is on, or -1.
    function hover(i) {
      dice.forEach((d, k) => (d.hover = k === i));
      wake();
    }

    new ResizeObserver(() => {
      if (!move && measure()) wake();
    }).observe(felt);
    canvas.addEventListener("webglcontextlost", (e) => e.preventDefault());
    canvas.addEventListener("webglcontextrestored", () => {
      paint.load();
      wake();
    });

    return { set, roll, clear, hover };
  }

  // New dice or the old flat ones: everyone picks for themselves, for all games
  // with these dice. The choice stays in this browser.
  const LOOK_KEY = "wbg_yacht_dice";
  const look = {
    get: () => localStorage.getItem(LOOK_KEY) !== "old",
    set: (modern) => localStorage.setItem(LOOK_KEY, modern ? "new" : "old"),
    // The button says what it changes to.
    label(btn, modern) {
      const other = modern ? "구버전" : "신버전";
      btn.textContent = `🔄 ${other}`;
      btn.title = `${other} 주사위로 바꾸기`;
      btn.setAttribute("aria-label", btn.title);
    },
  };

  window.Dice3D = { create, look, LENGTH };
})();
