// The solar system of 세티 프로젝트.
//
// Four discs lie on top of each other, as on a table: a space shows the topmost
// disc that has no hole there. The discs, and the ships on them, really turn.
//
// There are two looks. "basic" is plain SVG and draws only while something
// moves. "high" adds a canvas under the SVG: planets that spin in the light of
// the sun, comets, nebulas. All of it is computed here in the browser; what can
// be clicked is the same SVG in both.
(function () {
  const RAD = Math.PI / 180;
  const TAU = Math.PI * 2;
  const R0 = 42; // the sun ends
  const RW = 47; // width of a ring
  const BAND = [234, 300]; // the stars
  const HALF = 306; // half of the picture
  const TURN_MS = 1800;
  const MOVE_MS = 600;
  // name, flat colour, flat radius, radius, tilt, spin (turns a minute)
  const PLANET = {
    M: ["수성", "#b7a79a", 9, 10, 0.05, 0.5], V: ["금성", "#e8c27a", 11, 13, 0.1, -0.7], E: ["지구", "#3f8fd8", 12, 14, 0.4, 1.5],
    R: ["화성", "#d9603b", 10, 12, 0.42, 1.4], J: ["목성", "#d8a878", 17, 19.5, 0.08, 2.6], S: ["토성", "#e2cf98", 14, 14, 0.35, 2.3],
    U: ["천왕성", "#8fd6da", 13, 14.5, 1.4, 1.6], N: ["해왕성", "#4a6fe0", 13, 14.5, 0.5, 1.7], O: ["방주", "#3fe0a0", 11, 13, 0.6, 2],
  };
  const mid = (s) => -90 + s * 45;
  const point = (r, deg) => [r * Math.cos(deg * RAD), r * Math.sin(deg * RAD)].map((v) => Math.round(v * 10) / 10);
  const ringAt = (r) => R0 + RW * (r + 0.5);
  function wedge(r1, r2, s, pad = 0) {
    const a = mid(s) - 22.5 + pad;
    const b = mid(s) + 22.5 - pad;
    const [p1, p2, p3, p4] = [point(r1, a), point(r2, a), point(r2, b), point(r1, b)];
    return `M${p1} L${p2} A${r2} ${r2} 0 0 1 ${p3} L${p4} A${r1} ${r1} 0 0 0 ${p1}Z`;
  }
  const clamp = (v, a = 0, b = 1) => (v < a ? a : v > b ? b : v);
  const smooth = (a, b, v) => { const t = clamp((v - a) / (b - a)); return t * t * (3 - 2 * t); };
  const ease = (t) => (t < 0.5 ? 4 * t * t * t : 1 - (-2 * t + 2) ** 3 / 2);

  // ==================== NOISE ====================
  function random(seed) {
    let a = seed >>> 0;
    return () => {
      a = (a + 0x6d2b79f5) | 0;
      let t = Math.imul(a ^ (a >>> 15), 1 | a);
      t = (t + Math.imul(t ^ (t >>> 7), 61 | t)) ^ t;
      return ((t ^ (t >>> 14)) >>> 0) / 4294967296;
    };
  }
  const HASH = (() => {
    const rnd = random(7);
    const v = new Float32Array(4096);
    for (let i = 0; i < v.length; i++) v[i] = rnd();
    return v;
  })();
  const cellAt = (x, y, z) => HASH[(Math.imul(x, 1619) + Math.imul(y, 31337) + Math.imul(z, 6971)) & 4095];
  function noise(x, y, z) {
    const ix = Math.floor(x);
    const iy = Math.floor(y);
    const iz = Math.floor(z);
    let fx = x - ix;
    let fy = y - iy;
    let fz = z - iz;
    fx *= fx * (3 - 2 * fx);
    fy *= fy * (3 - 2 * fy);
    fz *= fz * (3 - 2 * fz);
    const a = cellAt(ix, iy, iz);
    const b = cellAt(ix, iy + 1, iz);
    const c = cellAt(ix, iy, iz + 1);
    const d = cellAt(ix, iy + 1, iz + 1);
    const ab = a + (cellAt(ix + 1, iy, iz) - a) * fx;
    const bb = b + (cellAt(ix + 1, iy + 1, iz) - b) * fx;
    const cb = c + (cellAt(ix + 1, iy, iz + 1) - c) * fx;
    const db = d + (cellAt(ix + 1, iy + 1, iz + 1) - d) * fx;
    const near = ab + (bb - ab) * fy;
    return near + (cb + (db - cb) * fy - near) * fz;
  }
  function fbm(x, y, z, n = 5) {
    let v = 0;
    let amp = 0.5;
    let sum = 0;
    for (let i = 0; i < n; i++) {
      v += amp * noise(x, y, z);
      sum += amp;
      amp *= 0.5;
      x = x * 2.03 + 11.7;
      y = y * 2.03 + 5.3;
      z = z * 2.03 + 7.9;
    }
    return v / sum;
  }

  // ==================== PLANETS ====================
  const mix = (a, b, t) => [a[0] + (b[0] - a[0]) * t, a[1] + (b[1] - a[1]) * t, a[2] + (b[2] - a[2]) * t];
  const TW = 256;
  const TH = 128;
  // The colour of a place on the ground; x, y, z lie on a ball of radius 1.
  const GROUND = {
    M(x, y, z) {
      const pits = smooth(0.62, 0.72, fbm(x * 6 + 3, y * 6, z * 6, 3));
      return mix(mix([104, 92, 84], [214, 198, 180], fbm(x * 3, y * 3, z * 3)), [70, 62, 58], pits * 0.7);
    },
    V(x, y, z) {
      const w = fbm(x * 2, y * 2, z * 2, 4);
      return mix([176, 122, 58], [255, 238, 196], smooth(0.25, 0.75, fbm(x * 1.6 + w * 1.6, y * 5 + w * 2.2, z * 1.6, 5)));
    },
    E(x, y, z) {
      const h = fbm(x * 1.9 + 4, y * 1.9, z * 1.9, 6);
      if (Math.abs(y) > 0.87 + (h - 0.5) * 0.3) return [238, 246, 252];
      if (h > 0.525) return mix(mix([52, 128, 62], [176, 158, 96], smooth(0.52, 0.72, fbm(x * 4, y * 4 + 9, z * 4, 4) + 0.08)), [120, 104, 84], smooth(0.6, 0.72, h));
      return mix([8, 38, 104], [36, 122, 190], smooth(0.36, 0.525, h));
    },
    R(x, y, z) {
      if (Math.abs(y) > 0.93 + (noise(x * 6, y * 6, z * 6) - 0.5) * 0.08) return [244, 236, 230];
      const c = mix([150, 62, 32], [236, 150, 98], fbm(x * 2.6, y * 2.6, z * 2.6));
      return mix(c, [84, 40, 30], smooth(0.52, 0.68, fbm(x * 1.7 + 8, y * 2.2, z * 1.7, 5)) * 0.75);
    },
    J(x, y, z) {
      const w = fbm(x * 3, y * 9, z * 3, 5) - 0.5;
      const b = 0.5 + 0.5 * Math.sin(y * 19 + w * 4.2);
      const c = mix(mix([150, 92, 56], [250, 232, 204], b), [206, 142, 92], smooth(0.4, 0.8, fbm(x * 2, y * 14, z * 2, 3)) * 0.5);
      const lon = Math.atan2(x, z);
      const spot = ((lon - 0.6) / 0.42) ** 2 + ((y + 0.34) / 0.15) ** 2;
      return mix([196, 74, 44], c, smooth(0.55, 1.15, spot + w));
    },
    S(x, y, z) {
      return mix([190, 152, 96], [252, 236, 190], 0.5 + 0.5 * Math.sin(y * 13 + (fbm(x * 2, y * 6, z * 2, 3) - 0.5) * 1.6));
    },
    U(x, y, z) {
      return mix([104, 194, 206], [206, 246, 246], 0.5 + 0.3 * Math.sin(y * 5) + (fbm(x, y * 5, z, 3) - 0.5) * 0.7);
    },
    N(x, y, z) {
      const n = fbm(x * 1.8, y * 7, z * 1.8, 4);
      const c = mix([26, 58, 176], [104, 156, 255], n);
      return mix(c, [236, 244, 255], smooth(0.66, 0.78, fbm(x * 2 + 5, y * 16, z * 2, 4)) * 0.8);
    },
    O(x, y, z) {
      return mix([72, 48, 38], [190, 142, 104], fbm(x * 4, y * 4, z * 4, 5));
    },
  };
  const AIR = { V: [255, 214, 140], E: [110, 180, 255], R: [255, 170, 130], U: [180, 250, 255], N: [120, 160, 255], S: [255, 236, 190], J: [255, 226, 190] };
  const ground = {};
  function texture(k) {
    if (ground[k]) return ground[k];
    const t = new Uint8Array(TW * TH * 4);
    for (let j = 0; j < TH; j++) {
      const y = (j + 0.5) / TH * 2 - 1;
      const r = Math.sqrt(1 - y * y);
      for (let i = 0; i < TW; i++) {
        const a = (i / TW) * TAU;
        const [x, z] = [r * Math.sin(a), r * Math.cos(a)];
        const c = GROUND[k](x, y, z);
        const n = (j * TW + i) * 4;
        t[n] = clamp(c[0], 0, 255);
        t[n + 1] = clamp(c[1], 0, 255);
        t[n + 2] = clamp(c[2], 0, 255);
        // The Earth has clouds, kept apart because they drift.
        t[n + 3] = k === "E" ? 235 * smooth(0.5, 0.7, fbm(x * 2.6 + 20, y * 4.2, z * 2.6, 5)) : 0;
      }
    }
    return (ground[k] = t);
  }

  // A ball of a given size: for every pixel, where it looks at the ground.
  function ball(k, radius) {
    const n = Math.ceil(radius) * 2 + 2;
    const c = document.createElement("canvas");
    c.width = c.height = n;
    const ctx = c.getContext("2d");
    const img = ctx.createImageData(n, n);
    const px = [];
    const [ct, st] = [Math.cos(PLANET[k][4]), Math.sin(PLANET[k][4])];
    for (let j = 0; j < n; j++)
      for (let i = 0; i < n; i++) {
        const [dx, dy] = [(i + 0.5 - n / 2) / radius, (j + 0.5 - n / 2) / radius];
        const d = Math.hypot(dx, dy);
        const cover = clamp((1 - d) * radius + 0.5);
        if (!cover) continue;
        const q = d > 0.999 ? 0.999 / d : 1;
        const [x, y] = [dx * q, dy * q];
        const z = Math.sqrt(1 - x * x - y * y);
        const [tx, ty] = [x * ct + y * st, y * ct - x * st];
        const row = clamp(Math.floor((ty + 1) / 2 * TH), 0, TH - 1);
        px.push((j * n + i) * 4, x, y, z, ((Math.atan2(tx, z) / TAU + 1) % 1) * TW, row * TW, cover);
      }
    return { k, n, c, ctx, img, px: Float32Array.from(px) };
  }
  // turn: how far it has spun, in turns. The light comes from (lx, ly, lz).
  function paint(b, turn, lx, ly, lz) {
    const { px, img } = b;
    const out = img.data;
    const t = texture(b.k);
    const air = AIR[b.k];
    const earth = b.k === "E";
    const spin = (((turn % 1) + 1) % 1) * TW;
    const drift = (((turn * 1.35 % 1) + 1) % 1) * TW;
    for (let i = 0; i < px.length; i += 7) {
      const nz = px[i + 3];
      const u = px[i + 4] + spin;
      const f = u - Math.floor(u);
      const a = (px[i + 5] + (Math.floor(u) & 255)) * 4;
      const e = (px[i + 5] + ((Math.floor(u) + 1) & 255)) * 4;
      let r = t[a] + (t[e] - t[a]) * f;
      let g = t[a + 1] + (t[e + 1] - t[a + 1]) * f;
      let l = t[a + 2] + (t[e + 2] - t[a + 2]) * f;
      const land = earth && g > l;
      if (earth) {
        const w = px[i + 4] + drift;
        const h = t[(px[i + 5] + (Math.floor(w) & 255)) * 4 + 3] / 255;
        r += (250 - r) * h;
        g += (252 - g) * h;
        l += (255 - l) * h;
      }
      const lit = clamp((px[i + 1] * lx + px[i + 2] * ly + nz * lz) * 1.25 + 0.1);
      const shade = (0.1 + lit * 1.08) * (0.72 + 0.28 * nz);
      r *= shade;
      g *= shade;
      l *= shade * (1 + 0.12 * (1 - lit));
      if (land && lit < 0.16) {
        const city = (0.16 - lit) * 6 * HASH[(a >> 2) & 4095] ** 6;
        r += 235 * city;
        g += 165 * city;
        l += 70 * city;
      }
      if (air) {
        const rim = (1 - nz) ** 2.4 * (0.12 + lit * 0.95);
        r += air[0] * rim;
        g += air[1] * rim;
        l += air[2] * rim;
      }
      const o = px[i];
      out[o] = r;
      out[o + 1] = g;
      out[o + 2] = l;
      out[o + 3] = px[i + 6] * 255;
    }
    b.ctx.putImageData(img, 0, 0);
  }

  function canvas(w, h, draw) {
    const c = document.createElement("canvas");
    c.width = Math.max(1, Math.round(w));
    c.height = Math.max(1, Math.round(h));
    if (draw) draw(c.getContext("2d"), c);
    return c;
  }
  // Half of the rings of Saturn: behind the ball, or in front of it.
  function rings(ctx, r, front) {
    ctx.save();
    ctx.rotate(-0.32);
    ctx.beginPath();
    ctx.rect(-r * 3, front ? 0 : -r * 3, r * 6, r * 3);
    ctx.clip();
    ctx.scale(1, 0.3);
    [[1.32, 0.1, "rgba(150,124,84,.55)"], [1.5, 0.22, "rgba(240,216,160,.92)"], [1.72, 0.14, "rgba(206,176,120,.85)"], [1.94, 0.12, "rgba(236,214,166,.6)"]].forEach(([at, w, c]) => {
      ctx.beginPath();
      ctx.arc(0, 0, r * at, 0, TAU);
      ctx.lineWidth = r * w;
      ctx.strokeStyle = c;
      ctx.stroke();
    });
    ctx.restore();
  }

  // A still picture of a planet, for the boards.
  const pictures = {};
  function portrait(k) {
    if (pictures[k]) return pictures[k];
    const size = 112;
    if (k === "O") return (pictures[k] = ark().getAttribute("src"));
    const r = k === "S" ? 27 : 50;
    const b = ball(k, r);
    paint(b, 0.12, -0.55, -0.45, 0.7);
    const c = canvas(size, size, (ctx) => {
      ctx.translate(size / 2, size / 2);
      if (k === "S") rings(ctx, r, false);
      ctx.drawImage(b.c, -b.n / 2, -b.n / 2);
      if (k === "S") rings(ctx, r, true);
    });
    return (pictures[k] = c.toDataURL());
  }

  // ==================== STATE ====================
  const still = matchMedia("(prefers-reduced-motion: reduce)");
  let box = null; // the element the system lives in
  let el = {}; // its parts
  let sky = null; // what was drawn last
  let high = false;
  let auto = true; // nobody has chosen a look
  let onSlow = () => {};
  const turn = { from: [0, 0, 0], to: [0, 0, 0], at: [0, 0, 0, 0], start: 0, ms: 0 };
  const ships = new Map(); // id -> { el, from, to, at, start, ms }
  let wave = 0; // when the discs last began to turn
  let running = false;
  let onscreen = true;

  // The disc on top of a space, with the discs where they are now.
  function topAt(r, sector, at) {
    for (let d = 0; d < 3; d++) {
      const slot = (((Math.round(sector + at[d]) % 8) + 8) % 8);
      if (printed(d, r, slot) !== " ") return d;
    }
    return 3;
  }
  function printed(d, r, slot) {
    if (sky.oum && d === 2 && r === 2 && slot === 5) return "O";
    return sky.discs[d][r][slot];
  }
  const each = (d, fn) => { for (let r = 0; r < 4; r++) for (let s = 0; s < 8; s++) if (printed(d, r, s) !== " ") fn(printed(d, r, s), r, s); };

  // ==================== SVG ====================
  const NS = "http://www.w3.org/2000/svg";
  function build(root) {
    box = root;
    root.innerHTML = `<canvas class="se-paint" aria-hidden="true"></canvas>
      <svg viewBox="-306 -306 612 612" class="se-svg" aria-label="태양계">
        <g class="se-flat">${[3, 2, 1, 0].map((d) => `<g data-disc="${d}"></g>`).join("")}<circle r="${R0 - 4}" class="se-sun"/></g>
        <g data-part="golds"></g><g data-part="bands"></g><g data-part="cells"></g>
        <text y="-4" class="se-sun-t">다음 공전</text><text y="15" class="se-sun-n"></text>
        <g data-part="names" class="se-names"></g><g data-part="extras"></g><g data-part="ships"></g><g data-part="pings" class="se-pings"></g>
      </svg>`;
    const part = (n) => root.querySelector(`[data-part="${n}"]`);
    el = {
      paint: root.querySelector("canvas"),
      discs: [0, 1, 2, 3].map((d) => root.querySelector(`[data-disc="${d}"]`)),
      golds: part("golds"), bands: part("bands"), cells: part("cells"), names: part("names"), extras: part("extras"), ships: part("ships"), pings: part("pings"),
      next: root.querySelector(".se-sun-n"),
    };
    ships.clear();
    el.pings.addEventListener("animationend", (e) => e.target.remove());
    if (window.ResizeObserver) new ResizeObserver(() => { baked = null; kick(); }).observe(root);
    if (window.IntersectionObserver)
      new IntersectionObserver((list) => {
        onscreen = list[list.length - 1].isIntersecting;
        if (onscreen) kick();
      }).observe(root);
  }

  const ROCKS = [[-10, -5, 4], [5, -9, 3], [10, 4, 5], [-4, 8, 3.4]];
  function flatDiscs() {
    [0, 1, 2, 3].forEach((d) => {
      const out = [];
      each(d, (c, r, s) => out.push(`<path d="${wedge(R0 + RW * r, R0 + RW * (r + 1), s)}" class="se-plate d${d}"/>`));
      each(d, (c, r, s) => {
        const [x, y] = point(ringAt(r), mid(s));
        const a = mid(s) + 90;
        if (c === "a") out.push(`<g class="se-rock" transform="translate(${x} ${y})">${ROCKS.map(([u, v, w]) => `<circle cx="${u}" cy="${v}" r="${w}"/>`).join("")}</g>`);
        else if (c === "c") out.push(`<g class="se-comet" transform="translate(${x} ${y}) rotate(${a})"><path d="M-4 5L0-17L4 5z"/><circle cy="6" r="5"/></g>`);
        else if (PLANET[c]) out.push(`<g data-up="${x} ${y}">${flatPlanet(c)}</g>`);
      });
      if (d < 3) out.push(`<path d="${rimPath(d)}" class="se-rim"/>`);
      el.discs[d].innerHTML = out.join("");
    });
    el.up = [...box.querySelectorAll("[data-up]")].map((e) => ({ e, d: Number(e.parentNode.dataset.disc), at: e.dataset.up }));
    // Names stay upright and are kept apart from the discs, above everything.
    el.label = [];
    el.names.innerHTML = "";
    [0, 1, 2, 3].forEach((d) => each(d, (c, r, s) => {
      if (!PLANET[c]) return;
      const g = document.createElementNS(NS, "g");
      g.innerHTML = `<text y="${PLANET[c][3] + 7.5}" class="se-pname">${PLANET[c][0]}</text><g transform="translate(18 -18)"></g>`;
      el.names.appendChild(g);
      el.label.push({ g, c, d, r, s, rune: g.lastChild });
    }));
  }
  // Where a disc ends: around it, and around its holes.
  function rimPath(d) {
    const out = [];
    const hole = (r, s) => r > 3 || (r >= 0 && printed(d, r, (s + 8) % 8) === " ");
    each(d, (_, r, s) => {
      const [a, b] = [mid(s) - 22.5, mid(s) + 22.5];
      const [r1, r2] = [R0 + RW * r, R0 + RW * (r + 1)];
      if (hole(r, s - 1)) out.push(`M${point(r1, a)}L${point(r2, a)}`);
      if (hole(r, s + 1)) out.push(`M${point(r1, b)}L${point(r2, b)}`);
      if (hole(r + 1, s)) out.push(`M${point(r2, a)}A${r2} ${r2} 0 0 1 ${point(r2, b)}`);
      if (hole(r - 1, s)) out.push(`M${point(r1, a)}A${r1} ${r1} 0 0 1 ${point(r1, b)}`);
    });
    return out.join("");
  }
  // The ark is a picture of its own, 10 by 4.6, loaded when it drifts in.
  const ARK = 72;
  let arkPicture = null;
  function ark() {
    if (!arkPicture) (arkPicture = new Image()).src = "seti/ark.webp";
    return arkPicture;
  }
  function flatPlanet(k) {
    if (k === "O") return `<image href="${ark().getAttribute("src")}" x="${-ARK / 2}" y="${-5 - ARK * 0.23}" width="${ARK}" height="${ARK * 0.46}"/>`;
    const [, c, r] = PLANET[k];
    const ring = k === "S" ? `<ellipse cy="-5" rx="${r + 8}" ry="5" fill="none" stroke="#cdb678" stroke-width="2.5" transform="rotate(-18 0 -5)"/>` : "";
    const land = k === "E" ? `<path d="M-7-9q5-5 9 0t-2 6q-6 1-7-6z" fill="#58b368"/>` : "";
    const bands = k === "J" ? `<path d="M-15-9h30M-16-2h32" stroke="#a8703f" stroke-width="2.5" opacity=".7"/>` : "";
    return `<circle cy="-5" r="${r}" fill="${c}" stroke="rgba(255,255,255,.55)"/>${bands}${land}${ring}`;
  }

  // ==================== UPDATE ====================
  // v: discs, angle, oum, sky (colours), next, key; html for bands, cells and
  // extras, and the gold tiles in the corners; runes by planet; ships { id, r, s, dx, html }; orbits by planet;
  // marks per star with the place of each.
  function update(root, v) {
    if (box !== root || !root.firstChild) {
      build(root);
      sky = null;
    }
    const was = sky;
    sky = v;
    const same = was && was.key === v.key;
    const now = performance.now();
    if (!same || was.oum !== v.oum) {
      flatDiscs();
      baked = null;
    }
    el.golds.innerHTML = v.golds;
    el.bands.innerHTML = v.bands;
    el.discs.forEach((d, i) => d.classList.toggle("next", i === v.next));
    el.cells.innerHTML = v.cells;
    el.extras.innerHTML = v.extras;
    el.next.textContent = `원판 ${v.next + 1}`;
    el.label.forEach((l) => {
      const x = v.runes[l.c] || "";
      if (l.sign !== x) l.rune.innerHTML = l.sign = x;
    });

    const steps = v.angle.map((a, d) => (((a - Math.round(turn.to[d])) % 8) + 8) % 8);
    const quiet = !same || still.matches || steps.some((n) => n > 2);
    const spun = !quiet && steps.some((n) => n > 0);
    if (quiet) {
      turn.from = v.angle.slice();
      turn.to = v.angle.slice();
      turn.ms = 0;
    } else if (spun) {
      turn.from = turn.at.slice(0, 3);
      turn.to = turn.to.map((a, d) => a + steps[d]);
      turn.start = now;
      turn.ms = TURN_MS;
      wave = now;
    }
    placeShips(v.ships, quiet, spun, now);
    if (same && !still.matches) v.marks.forEach((list, star) => list.slice((was.marks[star] || []).length).forEach((m) => ping(m)));
    // At once, so that nothing is seen where it no longer is.
    step(now);
    kick();
  }

  // At rest a ship looks away from the sun. A ship that moves by itself turns to
  // where it goes, fires, and turns back.
  const HEAD_MS = 60;
  const outward = (sector) => mid(sector) + 90;
  const turnBy = (from, to) => ((((to - from) % 360) + 540) % 360) - 180;
  let stepped = 0;

  function placeShips(list, quiet, spun, now) {
    const seen = new Set();
    list.forEach((s) => {
      seen.add(s.id);
      let q = ships.get(s.id);
      const to = [ringAt(s.r), s.s, s.dx];
      if (!q) {
        q = { el: document.createElementNS(NS, "g"), at: to, from: to, to, start: 0, ms: 0, head: outward(to[1]), burn: false };
        el.ships.appendChild(q.el);
        ships.set(s.id, q);
      }
      q.color = s.color;
      q.el.innerHTML = s.html;
      if (quiet) Object.assign(q, { at: to, from: to, to, ms: 0, head: outward(to[1]), burn: false });
      else if (to[0] !== q.to[0] || to[2] !== q.to[2] || (to[1] - q.to[1]) % 8) {
        // Around the sun the short way.
        let by = (((to[1] - q.at[1]) % 8) + 8) % 8;
        if (by > 4) by -= 8;
        Object.assign(q, { from: q.at, to: [to[0], q.at[1] + by, to[2]], start: now, ms: spun ? TURN_MS : MOVE_MS, burn: !spun && (by !== 0 || to[0] !== q.to[0]) });
      }
    });
    ships.forEach((q, id) => {
      if (seen.has(id)) return;
      q.el.remove();
      ships.delete(id);
    });
  }

  function ping(m) {
    const c = document.createElementNS(NS, "circle");
    c.setAttribute("cx", m.x);
    c.setAttribute("cy", m.y);
    c.setAttribute("r", 11);
    c.setAttribute("class", "se-ping");
    c.setAttribute("style", `--c:${m.color}`);
    el.pings.appendChild(c);
  }

  // ==================== MOTION ====================
  let last = 0;
  // Moves everything to where it is at a time; false when all is at rest.
  function step(now) {
    let busy = false;
    const part = (o) => {
      if (!o.ms) return 1;
      const t = clamp((now - o.start) / o.ms);
      if (t < 1) busy = true;
      else o.ms = 0;
      return ease(t);
    };
    const t = part(turn);
    turn.at = [0, 1, 2].map((d) => turn.from[d] + (turn.to[d] - turn.from[d]) * t).concat(0);
    if (!high) {
      el.discs.forEach((g, d) => g.setAttribute("transform", `rotate(${-45 * turn.at[d]})`));
      el.up.forEach(({ e, d, at }) => e.setAttribute("transform", `translate(${at}) rotate(${45 * turn.at[d]})`));
    }
    el.label.forEach((l) => {
      const s = l.s - turn.at[l.d];
      const [x, y] = point(ringAt(l.r), mid(s));
      l.g.setAttribute("transform", `translate(${x} ${y})`);
      l.g.style.opacity = topAt(l.r, s, turn.at) === l.d ? 1 : 0;
    });
    const dt = Math.min(50, now - stepped);
    stepped = now;
    ships.forEach((q) => {
      const p = part(q);
      q.at = q.from.map((a, i) => a + (q.to[i] - a) * p);
      const [x, y] = point(q.at[0], mid(q.at[1]));
      if (!q.ms) q.burn = false;
      let want = outward(q.at[1]);
      if (q.burn && (now - q.start) / q.ms < 0.8) {
        const [x1, y1] = point(q.from[0], mid(q.from[1]));
        const [x2, y2] = point(q.to[0], mid(q.to[1]));
        // Around the sun it follows the ring; outward or inward it goes straight.
        want = q.to[0] === q.from[0] ? mid(q.at[1]) + (q.to[1] > q.from[1] ? 180 : 0) : Math.atan2(y2 - y1, x2 - x1) / RAD + 90;
      }
      const off = turnBy(q.head, want);
      if (Math.abs(off) < 1) q.head = want;
      else {
        q.head += off * (1 - Math.exp(-dt / HEAD_MS));
        busy = true;
      }
      q.x = x + q.at[2];
      q.y = y - 17;
      q.el.setAttribute("transform", `translate(${q.x} ${q.y}) rotate(${q.head})`);
      q.el.classList.toggle("burn", q.burn);
    });
    return busy;
  }

  const visible = () => !!box && box.isConnected && box.offsetParent !== null && onscreen && !document.hidden;
  function kick() {
    if (running || !sky || !visible()) return;
    running = true;
    last = 0;
    requestAnimationFrame(loop);
  }
  function loop(now) {
    if (!visible()) {
      running = false;
      return;
    }
    const moving = turn.ms > 0 || [...ships.values()].some((q) => q.ms > 0 || Math.abs(turnBy(q.head, outward(q.at[1]))) > 1);
    // At rest the picture lives on at half the pace.
    if (!moving && now - last < 30) return requestAnimationFrame(loop);
    const gap = last ? now - last : 0;
    last = now;
    const busy = step(now);
    if (high) {
      draw(now);
      watchPace(gap);
    }
    if (busy || (high && !still.matches)) return requestAnimationFrame(loop);
    running = false;
  }

  // A device that cannot keep up gets fewer pixels, then the plain look.
  let pace = { n: 0, sum: 0 };
  let fine = 1;
  function watchPace(gap) {
    if (!gap || gap > 600) return;
    pace.n++;
    pace.sum += gap;
    if (pace.n < 50) return;
    const slow = pace.sum / pace.n > 62;
    pace = { n: 0, sum: 0 };
    if (!slow) return;
    if (fine > 0.5) {
      fine -= 0.25;
      baked = null;
    } else if (auto) onSlow();
  }

  // ==================== CANVAS ====================
  let baked = null; // pictures for the size of now
  // From the glow of the sun out into the dark: every disc has a colour.
  const DISC = [[112, 64, 28], [84, 32, 64], [30, 50, 112], [7, 11, 32]];
  const RIM = ["255,214,138", "255,170,206", "160,204,255"];
  const edgeOf = (d) => R0 + RW * (d === 3 ? 4 : d + 1);

  function bake() {
    const w = Math.min(box.clientWidth, box.clientHeight || box.clientWidth);
    if (!w) return null;
    const dpr = Math.min(window.devicePixelRatio || 1, 2) * fine;
    el.paint.width = Math.round(box.clientWidth * dpr);
    el.paint.height = Math.round((box.clientHeight || w) * dpr);
    const k = (w * dpr) / (2 * HALF);
    const square = (half, fn) => canvas(half * 2 * k, half * 2 * k, (c) => { c.setTransform(k, 0, 0, k, half * k, half * k); fn(c); });
    const cloud = clouds();
    return {
      k,
      stars: square(HALF, (c) => bakeStars(c, cloud)),
      discs: [0, 1, 2, 3].map((d) => { const half = edgeOf(d) + 13; return { half, c: square(half, (c) => bakeDisc(c, d, cloud)) }; }),
      balls: Object.fromEntries(Object.keys(PLANET).map((p) => [p, ball(p, PLANET[p][3] * k)])),
      sun: square(R0, bakeSun),
      corona: [11, 29].map((seed) => square(120, (c) => bakeCorona(c, seed))),
      light: square(HALF, (c) => {
        const g = c.createRadialGradient(0, 0, R0, 0, 0, 235);
        g.addColorStop(0, "rgba(255,176,84,.24)");
        g.addColorStop(0.35, "rgba(255,160,90,.12)");
        g.addColorStop(1, "rgba(255,150,90,0)");
        c.fillStyle = g;
        c.fillRect(-HALF, -HALF, HALF * 2, HALF * 2);
      }),
      spark: canvas(32, 32, (c) => {
        const g = c.createRadialGradient(16, 16, 0, 16, 16, 16);
        g.addColorStop(0, "rgba(255,255,255,1)");
        g.addColorStop(0.25, "rgba(200,232,255,.6)");
        g.addColorStop(1, "rgba(120,190,255,0)");
        c.fillStyle = g;
        c.fillRect(0, 0, 32, 32);
      }),
      glow: {},
      rims: [0, 1, 2].map((d) => new Path2D(rimPath(d))),
      twinkles: twinkles(),
    };
  }
  // Grey clouds to lay over flat colour.
  let cloudy = null;
  function clouds() {
    if (cloudy) return cloudy;
    const n = 256;
    cloudy = canvas(n, n, (c) => {
      const img = c.createImageData(n, n);
      for (let j = 0; j < n; j++)
        for (let i = 0; i < n; i++) {
          const w = fbm(i / 60, j / 60, 3, 3);
          const v = smooth(0.32, 0.78, fbm(i / 46 + w * 1.8, j / 46 + w * 1.8, 1, 5));
          const o = (j * n + i) * 4;
          img.data[o] = img.data[o + 1] = img.data[o + 2] = 255;
          img.data[o + 3] = v * 255;
        }
      c.putImageData(img, 0, 0);
    });
    return cloudy;
  }
  const rgba = (c, a) => `rgba(${c[0]},${c[1]},${c[2]},${a})`;
  const hex = (h) => [1, 3, 5].map((i) => parseInt(h.slice(i, i + 2), 16));

  function bakeStars(c, cloud) {
    const rnd = random(99);
    for (let s = 0; s < 8; s++) {
      const col = hex(sky.sky[s]);
      const path = new Path2D(wedge(BAND[0], BAND[1], s, 0.6));
      c.save();
      c.clip(path);
      const g = c.createRadialGradient(0, 0, BAND[0], 0, 0, BAND[1]);
      g.addColorStop(0, rgba(col.map((v) => v * 0.28), 0.95));
      g.addColorStop(1, rgba(col.map((v) => v * 0.62), 0.95));
      c.fillStyle = g;
      c.fill(path);
      // A nebula in the colour of the star.
      c.globalCompositeOperation = "lighter";
      c.globalAlpha = 0.34;
      c.rotate(s * 0.785);
      c.drawImage(tinted(cloud, col), -HALF, -HALF, HALF * 2, HALF * 2);
      c.rotate(-s * 0.785);
      for (let i = 0; i < 46; i++) {
        const [x, y] = point(BAND[0] + rnd() * 66, mid(s) - 22 + rnd() * 44);
        c.globalAlpha = 0.25 + rnd() * 0.6;
        c.fillStyle = "#fff";
        c.beginPath();
        c.arc(x, y, 0.3 + rnd() * 0.7, 0, TAU);
        c.fill();
      }
      c.restore();
      c.strokeStyle = rgba(col.map((v) => Math.min(255, v + 60)), 0.6);
      c.lineWidth = 1.2;
      c.stroke(path);
    }
  }
  function tinted(img, col) {
    return canvas(img.width, img.height, (c) => {
      c.drawImage(img, 0, 0);
      c.globalCompositeOperation = "source-in";
      c.fillStyle = rgba(col, 1);
      c.fillRect(0, 0, img.width, img.height);
    });
  }

  function bakeDisc(c, d, cloud) {
    const rnd = random(200 + d);
    const plate = new Path2D();
    each(d, (_, r, s) => plate.addPath(new Path2D(wedge(R0 + RW * r - (r ? 0.4 : 0), R0 + RW * (r + 1) + 0.4, s, -0.12))));
    const edge = edgeOf(d);
    c.save();
    if (d < 3) {
      c.shadowColor = "rgba(0,0,0,.85)";
      c.shadowBlur = 11 * c.getTransform().a;
    }
    const g = c.createRadialGradient(0, 0, R0, 0, 0, edge);
    const col = DISC[d];
    g.addColorStop(0, rgba(col.map((v) => Math.min(255, Math.round(v * 1.45))), d === 3 ? 0.72 : 1));
    g.addColorStop(1, rgba(col.map((v) => Math.round(v * 0.8)), d === 3 ? 0.72 : 1));
    c.fillStyle = g;
    c.fill(plate);
    c.restore();
    c.save();
    c.clip(plate);
    c.globalCompositeOperation = "lighter";
    c.globalAlpha = 0.2;
    c.rotate(d * 1.3);
    c.drawImage(tinted(cloud, [[255, 170, 90], [255, 110, 190], [100, 150, 255], [70, 60, 190]][d]), -edge, -edge, edge * 2, edge * 2);
    c.rotate(-d * 1.3);
    // Fine grooves, as on a record.
    c.globalAlpha = 1;
    for (let r = R0 + 4; r < edge; r += 3.4) {
      c.beginPath();
      c.arc(0, 0, r + rnd() * 1.6, 0, TAU);
      c.lineWidth = 0.35;
      c.strokeStyle = `rgba(170,200,255,${0.02 + rnd() * 0.07})`;
      c.stroke();
    }
    for (let i = 0; i < 60 + d * 70; i++) {
      const [x, y] = point(R0 + rnd() * (edge - R0), rnd() * 360);
      c.fillStyle = `rgba(255,255,255,${0.12 + rnd() * 0.5})`;
      c.beginPath();
      c.arc(x, y, 0.25 + rnd() * 0.6, 0, TAU);
      c.fill();
    }
    c.restore();
    // Spaces, and a brighter rim where the disc ends.
    each(d, (_, r, s) => {
      const [a, b] = [(mid(s) - 22.5) * RAD, (mid(s) + 22.5) * RAD];
      const line = (style, w, fn) => { c.beginPath(); fn(); c.strokeStyle = style; c.lineWidth = w; c.stroke(); };
      const spoke = (t) => () => { c.moveTo(Math.cos(t) * (R0 + RW * r), Math.sin(t) * (R0 + RW * r)); c.lineTo(Math.cos(t) * (R0 + RW * (r + 1)), Math.sin(t) * (R0 + RW * (r + 1))); };
      const [soft, rim] = [`rgba(${RIM[d] || "150,185,255"},.26)`, `rgba(${RIM[d] || "0,0,0"},.95)`];
      const hole = (rr, ss) => d < 3 && (rr > 3 || printed(d, rr, (ss + 8) % 8) === " ");
      line(hole(r, s - 1) ? rim : soft, hole(r, s - 1) ? 2 : 0.7, spoke(a));
      line(hole(r, s + 1) ? rim : soft, hole(r, s + 1) ? 2 : 0.7, spoke(b));
      line(hole(r + 1, s) ? rim : soft, hole(r + 1, s) ? 2 : 0.8, () => c.arc(0, 0, R0 + RW * (r + 1), a, b));
      if (r && hole(r - 1, s)) line(rim, 2, () => c.arc(0, 0, R0 + RW * r, a, b));
    });
    each(d, (ch, r, s) => { if (ch === "a") bakeRocks(c, r, s, rnd); });
  }

  // Lit from the sun, which stays right however the disc is turned.
  function bakeRocks(c, r, s, rnd) {
    c.save();
    c.rotate((mid(s) + 90) * RAD);
    c.translate(0, -ringAt(r));
    for (let i = 0; i < 26; i++) {
      c.fillStyle = `rgba(214,190,160,${0.15 + rnd() * 0.4})`;
      c.beginPath();
      c.arc((rnd() - 0.5) * 40, (rnd() - 0.5) * 32, 0.3 + rnd() * 0.8, 0, TAU);
      c.fill();
    }
    [[-11, -5, 5.6], [5, -10, 4], [11, 4, 6.6], [-4, 9, 4.8], [-1, -1, 2.6], [16, -6, 2.4], [-16, 6, 2.6]].forEach(([x, y, w]) => {
      const n = 9;
      const at = Array.from({ length: n }, (_, i) => { const q = w * (0.62 + rnd() * 0.52); return [x + Math.cos((i / n) * TAU) * q, y + Math.sin((i / n) * TAU) * q]; });
      const g = c.createLinearGradient(x, y + w, x, y - w); // the sun is below
      const grey = Math.round(rnd() * 26) - 13;
      const tone = (a, b, q) => `rgb(${a + grey},${b + grey},${q + grey})`;
      g.addColorStop(0, tone(206, 190, 170));
      g.addColorStop(0.4, tone(128, 114, 100));
      g.addColorStop(1, tone(38, 33, 32));
      c.fillStyle = g;
      c.beginPath();
      at.forEach(([px, py], i) => {
        const [qx, qy] = at[(i + 1) % n];
        if (!i) c.moveTo((px + qx) / 2, (py + qy) / 2);
        else c.quadraticCurveTo(px, py, (px + qx) / 2, (py + qy) / 2);
      });
      c.quadraticCurveTo(at[0][0], at[0][1], (at[0][0] + at[1][0]) / 2, (at[0][1] + at[1][1]) / 2);
      c.fill();
      c.fillStyle = "rgba(24,20,20,.42)";
      c.beginPath();
      c.arc(x + w * 0.2, y + w * 0.15, w * 0.24, 0, TAU);
      c.arc(x - w * 0.35, y - w * 0.2, w * 0.16, 0, TAU);
      c.fill();
    });
    c.restore();
  }

  function bakeSun(c) {
    const k = c.getTransform().a;
    const n = Math.round(R0 * 2 * k);
    const img = c.createImageData(n, n);
    const R = (R0 - 3) * k;
    for (let j = 0; j < n; j++)
      for (let i = 0; i < n; i++) {
        const [x, y] = [(i - n / 2) / R, (j - n / 2) / R];
        const d = Math.hypot(x, y);
        const a = clamp((1 - d) * R + 0.5);
        if (!a) continue;
        const z = Math.sqrt(Math.max(0, 1 - d * d));
        const grain = fbm(x * 5, y * 5, z * 5, 4);
        const q = mix(mix([255, 128, 24], [255, 206, 74], clamp(z * 1.3)), [255, 250, 206], smooth(0.45, 0.75, grain) * 0.8);
        const o = (j * n + i) * 4;
        img.data[o] = q[0];
        img.data[o + 1] = q[1];
        img.data[o + 2] = q[2];
        img.data[o + 3] = a * 255;
      }
    c.putImageData(img, 0, 0);
  }
  // Flames around the sun; two of them turn against each other.
  function bakeCorona(c, seed) {
    const n = c.canvas.width;
    const img = c.createImageData(n, n);
    const unit = 240 / n;
    for (let j = 0; j < n; j++)
      for (let i = 0; i < n; i++) {
        const [x, y] = [(i - n / 2) * unit, (j - n / 2) * unit];
        const d = Math.hypot(x, y);
        if (d < R0 - 8 || d > 118) continue;
        const [ux, uy] = [x / d, y / d];
        const ray = fbm(ux * 3.2 + seed, uy * 3.2, d / 60, 4);
        const fall = ((118 - d) / (118 - R0 + 4)) ** 2.6;
        const v = clamp(fall * smooth(0.28, 0.8, ray) * 1.5 + clamp(1 - Math.abs(d - R0 + 3) / 5) * 0.5);
        const o = (j * n + i) * 4;
        img.data[o] = 255;
        img.data[o + 1] = 96 + 100 * v;
        img.data[o + 2] = 24 + 50 * v;
        img.data[o + 3] = v * 235;
      }
    c.putImageData(img, 0, 0);
  }

  function twinkles() {
    const rnd = random(5);
    return Array.from({ length: 44 }, () => { const [x, y] = point(BAND[0] + 4 + rnd() * 90, rnd() * 360); return [x, y, 1.2 + rnd() * 2.4, rnd() * TAU, 0.5 + rnd() * 1.6]; });
  }
  function glow(col) {
    return baked.glow[col] || (baked.glow[col] = canvas(48, 48, (c) => {
      const g = c.createRadialGradient(24, 24, 0, 24, 24, 24);
      const q = hex(col);
      g.addColorStop(0, rgba(q, 0.95));
      g.addColorStop(0.4, rgba(q, 0.4));
      g.addColorStop(1, rgba(q, 0));
      c.fillStyle = g;
      c.fillRect(0, 0, 48, 48);
    }));
  }

  function draw(now) {
    if (!baked) baked = bake();
    if (!baked) return;
    const { k } = baked;
    const c = el.paint.getContext("2d");
    const sec = still.matches ? 0 : now / 1000;
    c.setTransform(1, 0, 0, 1, 0, 0);
    c.clearRect(0, 0, el.paint.width, el.paint.height);
    c.setTransform(k, 0, 0, k, el.paint.width / 2, el.paint.height / 2);
    const full = (img, half) => c.drawImage(img, -half, -half, half * 2, half * 2);
    full(baked.stars, HALF);
    for (let d = 3; d >= 0; d--) {
      c.save();
      c.rotate(-45 * turn.at[d] * RAD);
      full(baked.discs[d].c, baked.discs[d].half);
      if (d === sky.next) {
        // The disc that turns next glows along its edge.
        const beat = 0.5 + 0.5 * Math.sin(sec * 2);
        c.strokeStyle = "#ffe08a";
        c.globalAlpha = 0.16 + 0.14 * beat;
        c.lineWidth = 7;
        c.stroke(baked.rims[d]);
        c.globalAlpha = 0.75 + 0.25 * beat;
        c.lineWidth = 2;
        c.stroke(baked.rims[d]);
      }
      c.restore();
      each(d, (ch, r, s) => {
        if (ch !== "c" && !PLANET[ch]) return;
        const sector = s - turn.at[d];
        if (topAt(r, sector, turn.at) !== d) return;
        if (ch === "c") comet(c, r, sector, sec, r * 8 + s);
        else planet(c, ch, r, sector, sec);
      });
    }
    // The sun over all of it.
    c.globalCompositeOperation = "lighter";
    full(baked.light, HALF);
    c.globalAlpha = 0.36 + 0.06 * Math.sin(sec * 1.3);
    [0.05, -0.034].forEach((v, i) => {
      c.save();
      c.rotate(sec * v * TAU * 0.4);
      const z = 1 + 0.03 * Math.sin(sec * (0.9 + i * 0.4) + i);
      c.scale(z, z);
      full(baked.corona[i], 120);
      c.restore();
    });
    c.globalAlpha = 1;
    c.globalCompositeOperation = "source-over";
    c.save();
    c.rotate(sec * 0.04);
    full(baked.sun, R0);
    c.restore();
    c.globalCompositeOperation = "lighter";
    baked.twinkles.forEach(([x, y, w, p, v]) => {
      c.globalAlpha = 0.5 + 0.5 * Math.sin(sec * v + p);
      c.drawImage(baked.spark, x - w, y - w, w * 2, w * 2);
    });
    ships.forEach((q) => {
      const w = q.ms ? 26 : 17 + 1.5 * Math.sin(sec * 3 + q.x);
      c.globalAlpha = q.ms ? 0.95 : 0.7;
      c.drawImage(glow(q.color), q.x - w, q.y - w, w * 2, w * 2);
      // What it burns stays behind for a moment.
      q.trail = (q.trail || []).filter((t) => now - t[2] < 420);
      if (q.burn && !(q.trail.length && now - q.trail[q.trail.length - 1][2] < 30)) q.trail.push([q.x, q.y, now]);
      q.trail.forEach(([x, y, at]) => {
        const age = (now - at) / 420;
        const r = 11 * (1 - age) + 2;
        c.globalAlpha = 0.55 * (1 - age);
        c.drawImage(glow("#ffb45c"), x - r, y - r, r * 2, r * 2);
      });
    });
    // A wave runs out from the sun when the discs turn.
    const t = (now - wave) / (TURN_MS * 0.9);
    if (wave && t < 1) {
      c.globalAlpha = (1 - t) * 0.6;
      c.lineWidth = 2 + 9 * t;
      c.strokeStyle = "#ffcf85";
      c.beginPath();
      c.arc(0, 0, R0 + (BAND[0] - R0) * (1 - (1 - t) ** 2), 0, TAU);
      c.stroke();
    }
    c.globalAlpha = 1;
    c.globalCompositeOperation = "source-over";
  }

  function planet(c, ch, r, sector, sec) {
    const a = mid(sector) * RAD;
    const [x, y] = [Math.cos(a) * ringAt(r), Math.sin(a) * ringAt(r) - 5];
    const size = PLANET[ch][3];
    const b = baked.balls[ch];
    if (ch !== "O") paint(b, (sec * PLANET[ch][5]) / 60, -Math.cos(a) * 0.78, -Math.sin(a) * 0.78, 0.62);
    c.save();
    c.translate(x, y);
    if (AIR[ch]) {
      c.globalCompositeOperation = "lighter";
      c.globalAlpha = 0.35;
      const w = size * 1.75;
      c.drawImage(glow(PLANET[ch][1]), -w, -w, w * 2, w * 2);
      c.globalAlpha = 1;
      c.globalCompositeOperation = "source-over";
    }
    if (ch === "S") rings(c, size, false);
    if (ch === "O") {
      // It drifts without a hand at the helm; the wound in its side still glows.
      c.save();
      c.rotate(0.05 * Math.sin(sec * 0.35));
      const im = ark();
      if (im.naturalWidth) c.drawImage(im, -ARK / 2, -ARK * 0.23, ARK, ARK * 0.46);
      c.globalCompositeOperation = "lighter";
      c.globalAlpha = 0.45 + 0.2 * Math.sin(sec * 1.1);
      c.drawImage(glow(PLANET.O[1]), -22, -17, 34, 34);
      c.restore();
    } else {
      const w = b.n / baked.k;
      c.drawImage(b.c, -w / 2, -w / 2, w, w);
    }
    if (ch === "S") rings(c, size, true);
    // Orbiters circle the planet.
    const list = sky.orbits[ch] || [];
    list.forEach((col, i) => {
      const t = sec * 0.8 + (i / list.length) * TAU;
      const far = size * 1.42 + (ch === "S" ? 8 : 0);
      const [ox, oy] = [Math.cos(t) * far, Math.sin(t) * far * 0.42];
      if (Math.sin(t) < 0 && Math.abs(ox) < size) return; // behind it
      c.drawImage(glow(col), ox - 6, oy - 6, 12, 12);
      c.fillStyle = "#fff";
      c.beginPath();
      c.arc(ox, oy, 1.7, 0, TAU);
      c.fill();
    });
    c.restore();
  }

  function comet(c, r, sector, sec, seed) {
    c.save();
    c.rotate((mid(sector) + 90) * RAD);
    c.translate(0, -ringAt(r) + 7);
    c.globalCompositeOperation = "lighter";
    const g = c.createLinearGradient(0, 2, 0, -29);
    g.addColorStop(0, "rgba(150,228,255,.75)");
    g.addColorStop(1, "rgba(90,150,255,0)");
    c.fillStyle = g;
    c.beginPath();
    c.moveTo(-3.6, 1);
    c.quadraticCurveTo(-4, -14, -9 + Math.sin(sec + seed) * 1.5, -29);
    c.lineTo(8 + Math.sin(sec * 0.8 + seed) * 1.5, -28);
    c.quadraticCurveTo(4, -14, 3.6, 1);
    c.fill();
    for (let i = 0; i < 12; i++) {
      const t = (sec * (0.16 + (i % 4) * 0.05) + i * 0.317 + seed * 0.13) % 1;
      const side = Math.sin(i * 2.4 + seed) * (1.5 + t * 7);
      const w = 2.6 * (1 - t) + 0.6;
      c.globalAlpha = (1 - t) * 0.8;
      c.drawImage(baked.spark, side - w, -t * 28 - w, w * 2, w * 2);
    }
    c.globalAlpha = 1;
    c.drawImage(baked.spark, -10, -10, 20, 20);
    c.globalCompositeOperation = "source-over";
    c.fillStyle = "#f4fdff";
    c.beginPath();
    c.arc(0, 0, 3.1, 0, TAU);
    c.fill();
    c.restore();
  }

  // ==================== BACKGROUND ====================
  // The table itself becomes deep space: painted once for its size.
  let nebula = null;
  function backdrop(c) {
    const [w, h] = [c.clientWidth, c.clientHeight];
    if (!w || !h) return;
    if (!nebula)
      nebula = canvas(360, 240, (x) => {
        const img = x.createImageData(360, 240);
        for (let j = 0; j < 240; j++)
          for (let i = 0; i < 360; i++) {
            const [u, v] = [i / 90, j / 90];
            const q = fbm(u, v, 5, 4);
            const a = smooth(0.42, 0.82, fbm(u + q * 2.4, v + q * 1.7, 2, 6));
            const b = smooth(0.46, 0.84, fbm(u * 0.8 + q * 2 + 9, v * 0.8 + 4, 8, 5));
            const dark = smooth(0.35, 0.7, fbm(u * 1.6 + 30, v * 1.6 + q, 4, 5));
            const o = (j * 360 + i) * 4;
            img.data[o] = 7 + (96 * a + 20 * b) * dark;
            img.data[o + 1] = 10 + (34 * a + 78 * b) * dark;
            img.data[o + 2] = 28 + (128 * a + 112 * b) * dark;
            img.data[o + 3] = 255;
          }
        x.putImageData(img, 0, 0);
      });
    c.width = w;
    c.height = h;
    const x = c.getContext("2d");
    const z = Math.max(w / 360, h / 240);
    x.imageSmoothingQuality = "high";
    x.drawImage(nebula, (w - 360 * z) / 2, 0, 360 * z, 240 * z);
    const rnd = random(31);
    for (let i = 0; i < (w * h) / 1500; i++) {
      const big = rnd() > 0.985;
      const [px, py, s] = [rnd() * w, rnd() * h, big ? 1.5 : 0.3 + rnd() * 0.75];
      x.fillStyle = ["#ffffff", "#cfe0ff", "#ffe6c4"][Math.floor(rnd() * 3)];
      x.globalAlpha = big ? 0.95 : 0.2 + rnd() * 0.65;
      x.beginPath();
      x.arc(px, py, s, 0, TAU);
      x.fill();
      if (big) {
        x.globalAlpha = 0.25;
        x.fillRect(px - 6, py - 0.4, 12, 0.8);
        x.fillRect(px - 0.4, py - 6, 0.8, 12);
      }
    }
    x.globalAlpha = 1;
  }

  // ==================== THE LOOK ====================
  const KEY = "wbg_seti_look";
  function setHigh(on, chosen) {
    if (chosen) {
      auto = false;
      localStorage.setItem(KEY, on ? "high" : "basic");
    }
    high = on;
    fine = 1;
    pace = { n: 0, sum: 0 };
    baked = null;
    if (!box || !sky) return;
    if (!high) el.paint.width = el.paint.height = 1; // gives the memory back
    step(performance.now());
    kick();
  }
  function start(slow) {
    onSlow = slow;
    const saved = localStorage.getItem(KEY);
    auto = !saved;
    const weak = still.matches || (navigator.deviceMemory || 8) < 4 || (navigator.hardwareConcurrency || 8) <= 2;
    high = saved ? saved === "high" : !weak;
    return high;
  }
  document.addEventListener("visibilitychange", () => { if (!document.hidden) kick(); });

  window.SetiSky = { PLANET, R0, RW, BAND, mid, point, wedge, update, portrait, backdrop, setHigh, start, isHigh: () => high };
})();
