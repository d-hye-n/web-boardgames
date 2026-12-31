// Fireworks over a part of the page, on a canvas of their own because what is
// under them may be redrawn. Where a spark is follows from its age alone.
(function () {
  const DRAG = 3.4;
  const skies = new Map(); // element -> { canvas, sparks, frame }

  function skyOver(el) {
    let sky = skies.get(el);
    if (!sky) {
      const canvas = document.createElement("canvas");
      canvas.className = "sky";
      canvas.setAttribute("aria-hidden", "true");
      el.append(canvas);
      sky = { canvas, sparks: [], frame: 0 };
      skies.set(el, sky);
    }
    return sky;
  }

  // Around the middle of at, a box on the screen. shells: when each one bursts,
  // where (in units from the middle) and how big; hues has the colour of each and
  // sparks says how many a shell of size 1 has. wait: seconds until the first.
  function burst(el, { at, unit, wait = 0, shells, hues, sparks }) {
    const sky = skyOver(el);
    const box = sky.canvas.getBoundingClientRect();
    const now = performance.now() / 1000;
    shells.forEach(([later, dx, dy, size], s) => {
      const count = Math.round(sparks * size);
      for (let i = 0; i < count; i++) {
        const a = ((i + Math.random() * 0.7) / count) * Math.PI * 2;
        const v = unit * size * (i % 3 ? 5.6 + Math.random() * 1.6 : 2.6 + Math.random() * 1.8);
        sky.sparks.push({
          born: now + wait + later,
          life: 0.65 + Math.random() * 0.4,
          x: at.left + at.width / 2 - box.left + dx * unit,
          y: at.top + at.height / 2 - box.top + dy * unit,
          vx: Math.cos(a) * v,
          vy: Math.sin(a) * v,
          fall: unit * 2.4,
          wide: Math.max(1.2, unit * 0.03),
          hue: hues[s] + Math.random() * 16 - 8,
        });
      }
    });
    if (!sky.frame) sky.frame = requestAnimationFrame(() => burn(sky));
  }

  function burn(sky) {
    const { canvas } = sky;
    const scale = Math.min(2, window.devicePixelRatio || 1);
    const W = Math.round(canvas.clientWidth * scale);
    const H = Math.round(canvas.clientHeight * scale);
    if (canvas.width !== W || canvas.height !== H) [canvas.width, canvas.height] = [W, H];
    const c = canvas.getContext("2d");
    c.setTransform(scale, 0, 0, scale, 0, 0);
    c.clearRect(0, 0, W, H);
    c.globalCompositeOperation = "lighter";
    c.lineCap = "round";
    const now = performance.now() / 1000;
    sky.sparks = sky.sparks.filter((p) => now < p.born + p.life);
    for (const p of sky.sparks) {
      const t = now - p.born;
      if (t < 0) continue;
      const place = (t) => {
        const run = (1 - Math.exp(-DRAG * t)) / DRAG;
        return [p.x + p.vx * run, p.y + p.vy * run + (p.fall * (t - run)) / DRAG * 2];
      };
      const old = t / p.life;
      const glow = (1 - old * old) * (old > 0.55 ? 0.55 + Math.random() * 0.45 : 1);
      c.beginPath();
      c.moveTo(...place(Math.max(0, t - 0.09)));
      c.lineTo(...place(t));
      c.lineWidth = p.wide * 2.6;
      c.strokeStyle = `hsla(${p.hue}, 100%, 55%, ${glow * 0.3})`;
      c.stroke();
      c.lineWidth = p.wide;
      c.strokeStyle = `hsla(${p.hue}, 100%, ${88 - old * 28}%, ${glow})`;
      c.stroke();
    }
    sky.frame = sky.sparks.length ? requestAnimationFrame(() => burn(sky)) : 0;
  }

  // Puts them all out.
  function clear() {
    skies.forEach((sky) => (sky.sparks = []));
  }

  window.Fireworks = { burst, clear };
})();
