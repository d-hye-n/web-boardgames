// Lightweight synthesized Web Audio effects. Only the playing card is a recording.
(function () {
  const STORAGE_KEY = "wbg_sound_enabled";
  let ctx = null;
  let enabled = localStorage.getItem(STORAGE_KEY) !== "false";

  function ensureCtx() {
    if (!enabled) return null;
    if (!ctx) {
      const AC = window.AudioContext || window.webkitAudioContext;
      if (!AC) return null;
      ctx = new AC();
    }
    if (ctx.state === "suspended") {
      ctx.resume().catch(() => {});
    }
    return ctx;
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
    gain.connect(c.destination);
    osc.start(t);
    osc.stop(t + dur + 0.02);
  }

  // What a thrown die sounds like: a dull knock that drops from one pitch to
  // another, and a rustle through a filter. Each with seconds and loudness. Lower
  // knocks are lost on the small speakers of a laptop or a phone.
  const KNOCKS = {
    felt: { knock: [300, 170, 0.12, 0.09], rustle: ["lowpass", 900, 0.1, 0.28] },
    die: { knock: [2500, 2200, 0.025, 0.018], rustle: ["bandpass", 3200, 0.022, 0.1] },
  };
  let noise = null;

  // A real playing card put down, from Kenney's Casino Audio (CC0).
  // It is loudest CARD_HIT seconds in, which is when the card touches the table.
  const CARD_HIT = 0.077;
  let cardFile = null;
  let cardSound = null;

  function fetchCard() {
    cardFile ||= fetch("blackjack/card.wav").then((res) => (res.ok ? res.arrayBuffer() : Promise.reject(new Error(`card.wav: ${res.status}`))));
    return cardFile;
  }

  function loadCard(c) {
    cardSound ||= fetchCard().then((data) => new Promise((done, fail) => c.decodeAudioData(data, done, fail)));
    return cardSound;
  }

  function putCard(lands) {
    const c = ensureCtx();
    if (!c) return;
    // Speakers lag behind, wireless ones a good deal.
    const at = c.currentTime + lands - CARD_HIT - (c.outputLatency || c.baseLatency || 0);
    loadCard(c).then(
      (sound) => {
        const src = c.createBufferSource();
        src.buffer = sound;
        // No two cards sound quite the same.
        src.playbackRate.value = 0.97 + Math.random() * 0.06;
        src.connect(c.destination);
        src.start(Math.max(at, c.currentTime));
      },
      (err) => {
        cardFile = cardSound = null; // try again with the next card
        console.warn(err);
      }
    );
  }

  function thud(what, hard, side) {
    const c = ensureCtx();
    if (!c) return;
    if (!noise) {
      noise = c.createBuffer(1, c.sampleRate / 4, c.sampleRate);
      const data = noise.getChannelData(0);
      for (let i = 0; i < data.length; i++) data[i] = Math.random() * 2 - 1;
    }
    const { knock, rustle } = KNOCKS[what];
    const t = c.currentTime;
    const pitch = 0.9 + Math.random() * 0.2;
    let out = c.destination;
    if (c.createStereoPanner) {
      out = c.createStereoPanner();
      out.pan.value = side * 0.5;
      out.connect(c.destination);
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
    const src = c.createBufferSource();
    src.buffer = noise;
    const filter = c.createBiquadFilter();
    filter.type = type;
    filter.frequency.value = freq * pitch;
    src.connect(filter);
    filter.connect(play(src, rub, rough, Math.random() * 0.2));
  }

  window.SoundFX = {
    isEnabled() {
      return enabled;
    },
    // A card that touches the table some seconds from now.
    card(lands = 0) {
      putCard(lands);
    },
    // Fetches the card sound ahead, so that the first card is not late.
    readyCard() {
      if (enabled) fetchCard().catch(() => (cardFile = null));
    },
    toggle() {
      enabled = !enabled;
      localStorage.setItem(STORAGE_KEY, String(enabled));
      if (enabled) tone(520, 0.08, "triangle", 0.07);
      return enabled;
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
