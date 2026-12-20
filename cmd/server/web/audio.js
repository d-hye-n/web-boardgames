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
    turn() {
      tone(587, 0.09, "sine", 0.06, 0);
      tone(880, 0.12, "sine", 0.06, 0.08);
    },
    // A single die landing on the felt.
    clack() {
      tone(260 + Math.random() * 120, 0.05, "square", 0.05);
      tone(140, 0.06, "sine", 0.06, 0.01);
    },
    // Low double-thump used while the decisive die is still spinning.
    heartbeat() {
      tone(70, 0.12, "sine", 0.22, 0);
      tone(62, 0.14, "sine", 0.18, 0.16);
    },
    // Countdown tick; urgent = higher and louder.
    tick(urgent) {
      tone(urgent ? 1320 : 990, 0.04, "square", urgent ? 0.06 : 0.035);
    },
    leadChange() {
      [392, 523, 659, 880].forEach((f, i) => tone(f, 0.13, "sawtooth", 0.05, i * 0.06));
      tone(1046, 0.3, "triangle", 0.08, 0.26);
    },
    finalRound() {
      [880, 660, 880, 660].forEach((f, i) => tone(f, 0.16, "square", 0.045, i * 0.18));
    },
    nearMiss() {
      [440, 392, 330, 247].forEach((f, i) => tone(f, 0.2, "triangle", 0.07, i * 0.13));
    },
  };
})();
