// Lightweight synthesized Web Audio effects (zero external assets).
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

  window.SoundFX = {
    isEnabled() {
      return enabled;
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
