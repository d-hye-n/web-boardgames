// A small QR code maker for invite links: byte mode, error correction M,
// versions 1-6 (up to 106 bytes). QR.matrix(text) gives rows of booleans, or
// null when the text is too long; QR.svg(text) the picture.
(function () {
  // By version: error correction bytes per block, blocks, data bytes per block.
  const SPEC = [null, [10, 1, 16], [16, 1, 28], [26, 1, 44], [18, 2, 32], [24, 2, 43], [16, 4, 27]];

  // Arithmetic in GF(256).
  const EXP = [];
  const LOG = [];
  for (let i = 0, x = 1; i < 255; i++) {
    EXP[i] = x;
    LOG[x] = i;
    x = (x << 1) ^ (x & 128 ? 0x11d : 0);
  }
  const mul = (a, b) => (a && b ? EXP[(LOG[a] + LOG[b]) % 255] : 0);

  function errorBytes(data, n) {
    let gen = [1];
    for (let i = 0; i < n; i++) {
      const next = new Array(gen.length + 1).fill(0);
      gen.forEach((c, j) => {
        next[j] ^= c;
        next[j + 1] ^= mul(c, EXP[i]);
      });
      gen = next;
    }
    const rest = data.concat(new Array(n).fill(0));
    for (let i = 0; i < data.length; i++) {
      const f = rest[i];
      gen.forEach((c, j) => (rest[i + j] ^= mul(c, f)));
    }
    return rest.slice(data.length);
  }

  function codewords(bytes, [ecc, blocks, per]) {
    const bits = [];
    const put = (v, n) => {
      for (let i = n - 1; i >= 0; i--) bits.push((v >> i) & 1);
    };
    put(4, 4);
    put(bytes.length, 8);
    bytes.forEach((b) => put(b, 8));
    const size = blocks * per * 8;
    put(0, Math.min(4, size - bits.length));
    while (bits.length % 8) bits.push(0);
    for (let pad = 0xec; bits.length < size; pad ^= 0xec ^ 0x11) put(pad, 8);
    const data = [];
    for (let i = 0; i < size; i += 8) data.push(parseInt(bits.slice(i, i + 8).join(""), 2));
    const parts = Array.from({ length: blocks }, (_, b) => data.slice(b * per, (b + 1) * per));
    const checks = parts.map((p) => errorBytes(p, ecc));
    const out = [];
    for (let i = 0; i < per; i++) parts.forEach((p) => out.push(p[i]));
    for (let i = 0; i < ecc; i++) checks.forEach((p) => out.push(p[i]));
    return out;
  }

  const MASKS = [
    (r, c) => (r + c) % 2 === 0,
    (r) => r % 2 === 0,
    (r, c) => c % 3 === 0,
    (r, c) => (r + c) % 3 === 0,
    (r, c) => ((r >> 1) + Math.floor(c / 3)) % 2 === 0,
    (r, c) => ((r * c) % 2) + ((r * c) % 3) === 0,
    (r, c) => (((r * c) % 2) + ((r * c) % 3)) % 2 === 0,
    (r, c) => (((r + c) % 2) + ((r * c) % 3)) % 2 === 0,
  ];

  function draw(version, words, mask) {
    const n = 17 + version * 4;
    const grid = Array.from({ length: n }, () => new Array(n).fill(null));
    const set = (r, c, v) => {
      if (r >= 0 && c >= 0 && r < n && c < n) grid[r][c] = v;
    };
    [[3, 3], [3, n - 4], [n - 4, 3]].forEach(([y, x]) => {
      for (let r = -4; r <= 4; r++)
        for (let c = -4; c <= 4; c++) {
          const d = Math.max(Math.abs(r), Math.abs(c));
          set(y + r, x + c, d !== 2 && d !== 4);
        }
    });
    if (version > 1) {
      for (let r = -2; r <= 2; r++) for (let c = -2; c <= 2; c++) set(n - 7 + r, n - 7 + c, Math.max(Math.abs(r), Math.abs(c)) !== 1);
    }
    for (let i = 8; i < n - 8; i++) grid[6][i] = grid[i][6] = i % 2 === 0;
    // Format: level M (00) and the mask, with its own error correction.
    let rem = mask;
    for (let i = 0; i < 10; i++) rem = (rem << 1) ^ (rem >> 9 ? 0x537 : 0);
    const fmt = ((mask << 10) | rem) ^ 0x5412;
    const bit = (i) => ((fmt >> i) & 1) === 1;
    for (let i = 0; i < 6; i++) set(i, 8, bit(i));
    set(7, 8, bit(6));
    set(8, 8, bit(7));
    set(8, 7, bit(8));
    for (let i = 9; i < 15; i++) set(8, 14 - i, bit(i));
    for (let i = 0; i < 8; i++) set(8, n - 1 - i, bit(i));
    for (let i = 8; i < 15; i++) set(n - 15 + i, 8, bit(i));
    set(n - 8, 8, true);
    // The data runs in two-wide columns, up and down from the right.
    let k = 0;
    for (let right = n - 1, up = true; right > 0; right -= 2, up = !up) {
      if (right === 6) right--;
      for (let i = 0; i < n; i++) {
        const r = up ? n - 1 - i : i;
        for (const c of [right, right - 1]) {
          if (grid[r][c] !== null) continue;
          const v = k < words.length * 8 && ((words[k >> 3] >> (7 - (k & 7))) & 1) === 1;
          k++;
          grid[r][c] = v !== MASKS[mask](r, c);
        }
      }
    }
    return grid;
  }

  // The standard's score for how hard a pattern is to read (lower is better).
  function penalty(g) {
    const n = g.length;
    let score = 0;
    let dark = 0;
    for (const line of [...g, ...g.map((_, c) => g.map((row) => row[c]))]) {
      const s = line.map(Number).join("");
      (s.match(/0{5,}|1{5,}/g) || []).forEach((run) => (score += run.length - 2));
      for (let i = 0; i + 11 <= n; i++) {
        const p = s.slice(i, i + 11);
        if (p === "10111010000" || p === "00001011101") score += 40;
      }
    }
    for (let r = 0; r < n; r++)
      for (let c = 0; c < n; c++) {
        if (g[r][c]) dark++;
        if (r && c && g[r][c] === g[r - 1][c] && g[r][c] === g[r][c - 1] && g[r][c] === g[r - 1][c - 1]) score += 3;
      }
    return score + 10 * Math.floor(Math.abs((dark * 20) / (n * n) - 10));
  }

  function matrix(text) {
    const bytes = [...new TextEncoder().encode(text)];
    const version = SPEC.findIndex((s) => s && bytes.length + 2 <= s[1] * s[2]);
    if (version < 0) return null;
    const words = codewords(bytes, SPEC[version]);
    return MASKS.map((_, m) => draw(version, words, m)).reduce((a, b) => (penalty(b) < penalty(a) ? b : a));
  }

  function svg(text) {
    const m = matrix(text);
    if (!m) return "";
    const n = m.length + 8; // the quiet border is part of the code
    let d = "";
    m.forEach((row, r) => row.forEach((v, c) => v && (d += `M${c + 4} ${r + 4}h1v1h-1z`)));
    return `<svg viewBox="0 0 ${n} ${n}" role="img" aria-label="초대 QR 코드" shape-rendering="crispEdges"><rect width="${n}" height="${n}" fill="#fff"/><path d="${d}" fill="#000"/></svg>`;
  }

  window.QR = { matrix, svg };
})();
