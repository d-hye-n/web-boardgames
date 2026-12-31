// The five dice on the front page: a click throws them, for fun. A
// straight and a full house get small fireworks, five of a kind large ones.
(function () {
  const TILTS = [-11, 8, -4, 12, -7]; // as .die-tilt-1 to 5 in styles.css, in degrees
  const SHELLS = [[0, 0, -0.2, 1.3], [0.15, -2.6, -0.6, 0.9], [0.28, 1.7, -0.9, 1], [0.45, -4.6, 0.3, 0.85], [0.58, -1, -1.3, 1.05], [0.75, 0.6, 0.2, 0.9]];
  const HUES = [45, 350, 200, 130, 285, 30];

  // What a throw is called and how many shells it is worth: about 7 in 100 get any.
  function hand(faces) {
    const kinds = new Set(faces).size;
    if (kinds === 1) return ["요트!!", 6];
    if (kinds === 5 && Math.max(...faces) - Math.min(...faces) === 4) return ["스트레이트!", 3]; // all in a row
    const first = faces.filter((f) => f === faces[0]).length;
    return kinds === 2 && (first === 2 || first === 3) ? ["풀하우스!", 2] : null;
  }

  document.addEventListener("DOMContentLoaded", () => {
    const { calm, still } = window.WBGUtil;
    const box = document.getElementById("hero-dice");
    const hero = box.closest(".hero");
    const spots = [...box.querySelectorAll(".mini-die")];
    // The first and the last one are the ends of the upper row: the table looks
    // from between them.
    const order = [0, 3, 1, 4, 2];
    const pick = (list) => order.map((i) => list[i]);
    let faces = [6, 5, 1, 6, 6];
    let table; // undefined before the first throw, null without 3D
    let rolling = false;

    const label = () => box.setAttribute("aria-label", `주사위 굴리기 (지금 ${faces.join(", ")})`);
    const flat = (list) => spots.forEach((el, i) => (el.innerHTML = window.WBG.renderDiePips(list[i])));
    const any = () => spots.map(() => 1 + Math.floor(Math.random() * 6));

    // The name of the throw over the dice, for a moment.
    let word = null;
    function say(name) {
      if (word) word.remove();
      word = null;
      if (!name) return;
      const el = (word = document.createElement("b"));
      el.className = "hero-word";
      el.textContent = name;
      box.append(el);
      setTimeout(() => el.remove(), 2400);
    }

    function done() {
      rolling = false;
      flat(faces);
      label();
      const made = hand(faces);
      if (!made) return;
      const [name, n] = made;
      say(name);
      if (n === 6) window.SoundFX.yacht();
      else window.SoundFX.bonus();
      if (!still()) window.Fireworks.burst(hero, { at: box.getBoundingClientRect(), unit: 62, shells: SHELLS.slice(0, n), hues: HUES, sparks: 64 });
    }

    // Without 3D the faces only change for a moment.
    function shuffle(left) {
      window.SoundFX.clack();
      if (!left) return done();
      flat(any());
      setTimeout(() => shuffle(left - 1), 70);
    }

    function roll() {
      if (rolling) return;
      rolling = true;
      say("");
      const before = faces;
      faces = any();
      if (table === undefined) {
        table = window.Dice3D.create({ felt: hero, stage: hero, banner: hero, count: 5, slots: () => pick(spots), tilts: pick(TILTS).map((d) => (-d * Math.PI) / 180) });
        if (table) {
          box.classList.add("is-3d");
          table.set({ dice: pick(before), held: [] });
        }
      }
      if (!table) return shuffle(calm.matches ? 0 : 8);
      // Two frames later the dice that are picked up have been drawn.
      requestAnimationFrame(() => requestAnimationFrame(() => table.roll({ dice: pick(faces), held: Array(5).fill(false), mine: true, onHit: window.SoundFX.dieHit, onDone: done })));
    }

    box.addEventListener("click", roll);
    flat(faces);
    label();
  });
})();
