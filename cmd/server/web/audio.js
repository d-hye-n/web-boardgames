// Lightweight synthesized Web Audio effects. Only playing cards and chips are recordings.
(function () {
  const STORAGE_KEY = "wbg_sound_enabled";
  const VOLUME_KEY = "wbg_sound_volume";
  const NORMAL = 70; // the volume the sounds were made at
  let ctx = null;
  let master = null; // every sound goes through here
  let enabled = localStorage.getItem(STORAGE_KEY) !== "false";
  let volume = Number(localStorage.getItem(VOLUME_KEY) ?? NORMAL);
  if (!(volume > 0 && volume <= 100)) volume = NORMAL;

  // Squared, because loudness is not heard in proportion.
  const setGain = () => master && (master.gain.value = enabled ? (volume / NORMAL) ** 2 : 0);

  // After a refresh the browser keeps the page silent until it is touched. Some
  // only let go of it inside the touch itself, and most sounds come later, with
  // the server's answer: so the first click or key anywhere wakes it. The phone
  // may silence it again (a call, another app), so every touch checks.
  let touched = false;
  function wake() {
    if (!ctx) {
      const AC = window.AudioContext || window.webkitAudioContext;
      if (!AC) return;
      ctx = new AC();
      master = ctx.createGain();
      master.connect(ctx.destination);
      setGain();
    }
    if (ctx.state !== "running") ctx.resume().catch(() => {});
  }
  ["pointerdown", "pointerup", "touchend", "click", "keydown"].forEach((kind) =>
    window.addEventListener(
      kind,
      () => {
        touched = true;
        if (enabled) wake();
      },
      { capture: true, passive: true }
    )
  );

  function ensureCtx() {
    if (!enabled) return null;
    wake();
    // Sounds made before the first touch would all burst out together at it.
    return ctx && (touched || ctx.state === "running") ? ctx : null;
  }

  function tone(freq, dur, type = "sine", gainVal = 0.08, delay = 0) {
    const c = ensureCtx();
    if (!c) return;
    const t = c.currentTime + delay;
    const osc = c.createOscillator();
    const gain = c.createGain();
    osc.type = type;
    osc.frequency.setValueAtTime(freq, t);
    gain.gain.setValueAtTime(0.0001, t);
    gain.gain.exponentialRampToValueAtTime(gainVal, t + 0.01);
    gain.gain.exponentialRampToValueAtTime(0.0001, t + dur);
    osc.connect(gain);
    gain.connect(master);
    osc.start(t);
    osc.stop(t + dur + 0.02);
  }

  // What a thrown die sounds like: a dull knock that drops from one pitch to
  // another, and a rustle through a filter. Each with seconds and loudness. Lower
  // knocks are lost on the small speakers of a laptop or a phone.
  const KNOCKS = {
    felt: { knock: [300, 170, 0.12, 0.09], rustle: ["lowpass", 900, 0.1, 0.28] },
    die: { knock: [2500, 2200, 0.025, 0.018], rustle: ["bandpass", 3200, 0.022, 0.1] },
    // A die set down, but much duller: a wooden wall pushed into its groove.
    plank: { knock: [130, 75, 0.07, 0.4], rustle: ["lowpass", 340, 0.045, 1.15] },
    // The wall broken, and its pieces falling.
    smash: { knock: [150, 65, 0.16, 0.34], rustle: ["lowpass", 480, 0.12, 0.8] },
    chunk: { knock: [190, 110, 0.055, 0.2], rustle: ["lowpass", 520, 0.035, 0.6] },
    wall: { knock: [420, 210, 0.09, 0.11], rustle: ["lowpass", 1400, 0.05, 0.22] },
  };
  let noise = null;
  function hiss(c) {
    if (!noise) {
      noise = c.createBuffer(1, c.sampleRate / 4, c.sampleRate);
      const data = noise.getChannelData(0);
      for (let i = 0; i < data.length; i++) data[i] = Math.random() * 2 - 1;
    }
    const src = c.createBufferSource();
    src.buffer = noise;
    return src;
  }

  // Real recordings from Kenney's Casino Audio (CC0). One is loudest `hit` seconds
  // in, which is when the thing touches the table.
  function recording(url, hit) {
    let file = null;
    let sound = null;
    const fetchFile = () => (file ||= fetch(url).then((res) => (res.ok ? res.arrayBuffer() : Promise.reject(new Error(`${url}: ${res.status}`)))));
    const load = (c) => (sound ||= fetchFile().then((data) => new Promise((done, fail) => c.decodeAudioData(data, done, fail))));
    return {
      // Fetches it ahead, so that the first one is not late.
      ready() {
        if (enabled) fetchFile().catch(() => (file = null));
      },
      // Touches the table some seconds from now.
      play(lands) {
        const c = ensureCtx();
        if (!c) return;
        // Speakers lag behind, wireless ones a good deal.
        const at = c.currentTime + lands - hit - (c.outputLatency || c.baseLatency || 0);
        load(c).then(
          (data) => {
            const src = c.createBufferSource();
            src.buffer = data;
            // No two of them sound quite the same.
            src.playbackRate.value = 0.97 + Math.random() * 0.06;
            src.connect(master);
            src.start(Math.max(at, c.currentTime));
          },
          (err) => {
            file = sound = null; // try again with the next one
            console.warn(err);
          }
        );
      },
    };
  }
  const cardDown = recording("blackjack/card.wav", 0.077);
  const chipDown = recording("hitstay/chip.wav", 0);

  function thud(what, hard, side, later = 0) {
    const c = ensureCtx();
    if (!c) return;
    const { knock, rustle } = KNOCKS[what];
    const t = c.currentTime + later;
    const pitch = 0.9 + Math.random() * 0.2;
    let out = master;
    if (c.createStereoPanner) {
      out = c.createStereoPanner();
      out.pan.value = side * 0.5;
      out.connect(master);
    }
    const play = (source, dur, loud, offset = 0) => {
      const gain = c.createGain();
      gain.gain.setValueAtTime(loud * hard, t);
      gain.gain.exponentialRampToValueAtTime(0.0001, t + dur);
      gain.connect(out);
      source.start(t, offset);
      source.stop(t + dur);
      return gain;
    };

    const [from, to, ring, loud] = knock;
    const osc = c.createOscillator();
    osc.frequency.setValueAtTime(from * pitch, t);
    osc.frequency.exponentialRampToValueAtTime(to * pitch, t + ring);
    osc.connect(play(osc, ring, loud));

    const [type, freq, rub, rough] = rustle;
    const src = hiss(c);
    const filter = c.createBiquadFilter();
    filter.type = type;
    filter.frequency.value = freq * pitch;
    src.connect(filter);
    filter.connect(play(src, rub, rough, Math.random() * 0.2));
  }

  // Something slides over the board for some seconds, and bumps into a wall.
  function slide(dur) {
    const c = ensureCtx();
    if (!c) return;
    const t = c.currentTime;
    const fade = (loud) => {
      const gain = c.createGain();
      const up = Math.min(0.03, dur / 2);
      gain.gain.setValueAtTime(0.0001, t);
      gain.gain.exponentialRampToValueAtTime(loud, t + up);
      gain.gain.setValueAtTime(loud, t + Math.max(up, dur - 0.02));
      gain.gain.exponentialRampToValueAtTime(0.0001, t + dur + 0.02);
      gain.connect(master);
      return gain;
    };
    const run = (source, from, to, freq, through) => {
      freq.setValueAtTime(from, t);
      freq.exponentialRampToValueAtTime(to, t + dur);
      source.connect(through);
      source.start(t);
      source.stop(t + dur + 0.03);
    };
    const src = hiss(c);
    src.loop = true;
    const filter = c.createBiquadFilter();
    filter.type = "bandpass";
    filter.connect(fade(0.09));
    run(src, 700, 1500, filter.frequency, filter);
    const osc = c.createOscillator();
    osc.type = "triangle";
    run(osc, 230, 340, osc.frequency, fade(0.014));
    thud("wall", Math.min(1, 0.6 + dur) * 0.45, 0, dur);
  }

  window.SoundFX = {
    slide,
    // A card that touches the table some seconds from now.
    card(lands = 0) {
      cardDown.play(lands);
    },
    // Fetches the card sound ahead, so that the first card is not late.
    readyCard() {
      cardDown.ready();
    },
    // A bet put down: one sound, however many chips.
    chips() {
      chipDown.play(0.05);
    },
    readyChips() {
      chipDown.ready();
    },
    toggle() {
      enabled = !enabled;
      localStorage.setItem(STORAGE_KEY, String(enabled));
      setGain();
      this.sample();
    },
    // 0-100, 0 when muted.
    volume() {
      return enabled ? volume : 0;
    },
    // 0 mutes; unmuting goes back to the volume before.
    setVolume(v) {
      enabled = v > 0;
      if (enabled) volume = v;
      localStorage.setItem(STORAGE_KEY, String(enabled));
      localStorage.setItem(VOLUME_KEY, String(volume));
      setGain();
    },
    // Lets one hear how loud it is.
    sample() {
      tone(520, 0.08, "triangle", 0.07);
    },
    roll() {
      for (let i = 0; i < 6; i++) {
        tone(180 + Math.random() * 240, 0.045, "square", 0.035, i * 0.055);
      }
    },
    hold(on) {
      tone(on ? 640 : 420, 0.07, "triangle", 0.07);
    },
    score() {
      tone(523, 0.11, "triangle", 0.08, 0);
      tone(659, 0.14, "triangle", 0.08, 0.07);
    },
    bonus() {
      [523, 659, 784, 1046].forEach((f, i) => tone(f, 0.16, "triangle", 0.09, i * 0.08));
    },
    yacht() {
      [523, 659, 784, 1046, 784, 1046].forEach((f, i) => tone(f, 0.22, "triangle", 0.1, i * 0.09));
    },
    // Cards of 아수라장 are dealt: silver, gold or prism.
    augment(tier) {
      const notes = [[659, 880], [523, 659, 988], [523, 784, 1046, 1318, 1568]][tier - 1];
      notes.forEach((f, i) => tone(f, 0.2 + tier * 0.05, "triangle", 0.07 + tier * 0.01, 0.15 + i * 0.11));
    },
    // A clock running backwards: the ticks get quicker, then it stops.
    rewind() {
      [0, 0.17, 0.32, 0.45, 0.56, 0.65, 0.73, 0.8].forEach((at, i) => tone(i % 2 ? 1150 : 1500, 0.035, "square", 0.028, at));
      tone(392, 0.28, "triangle", 0.07, 0.95);
    },
    // Countdown tick; the last one is higher.
    tick(last) {
      tone(last ? 1175 : 880, last ? 0.16 : 0.06, "square", 0.05);
    },
    turn() {
      tone(587, 0.09, "sine", 0.06, 0);
      tone(880, 0.12, "sine", 0.06, 0.08);
    },
    // A thrown die hits the "felt" or another "die": how hard (0-1) and where (-1
    // left to 1 right).
    dieHit(what, hard, side) {
      thud(what, hard, side);
    },
    // A wooden wall is smashed, and its pieces fall.
    smash(side) {
      thud("smash", 0.55, side);
      thud("chunk", 0.25, side - 0.4, 0.085);
      thud("chunk", 0.16, side + 0.5, 0.15);
    },
    // A single die landing on the felt.
    clack() {
      tone(260 + Math.random() * 120, 0.04, "square", 0.04);
    },
    // Countdown tick in the last seconds of a timed turn.
    tick(urgent) {
      tone(urgent ? 1320 : 990, 0.04, "square", urgent ? 0.05 : 0.03);
    },
  };
})();
