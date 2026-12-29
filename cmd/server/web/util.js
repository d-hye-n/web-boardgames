// Small helpers every UI file uses. Loaded first:
//   const { $, W, esc, sendAction } = window.WBGUtil;
(function () {
  const $ = (id) => document.getElementById(id);
  // The shared shell from app.js; it loads last, so look it up when needed.
  const W = () => window.WBG;

  function escapeHTML(str) {
    return String(str ?? "")
      .replaceAll("&", "&amp;")
      .replaceAll("<", "&lt;")
      .replaceAll(">", "&gt;")
      .replaceAll('"', "&quot;")
      .replaceAll("'", "&#39;");
  }

  const sendAction = (type, payload) => W().send({ type: "game_action", action: { type, payload: payload || {} } });

  // A tip card keeps its place while it has nothing to say, so the table under
  // it stays put. It is gone only for people who never get tips.
  function tipSlot(card, showing, room) {
    card.classList.toggle("hidden", !showing && (!room.showTips || room.isSpectator));
    card.classList.toggle("idle", !showing);
  }

  // Whether to leave animations out: what the player chose with the ✨ button,
  // or until then what their computer asks for. The class is for the style sheets.
  const MOTION_KEY = "wbg_motion"; // "on" | "off"
  const wantsLess = matchMedia("(prefers-reduced-motion: reduce)");
  const calm = {
    get matches() {
      const chosen = localStorage.getItem(MOTION_KEY);
      return chosen ? chosen === "off" : wantsLess.matches;
    },
    set(on) {
      localStorage.setItem(MOTION_KEY, on ? "off" : "on");
      markCalm();
    },
  };
  const markCalm = () => document.documentElement.classList.toggle("calm", calm.matches);
  wantsLess.addEventListener("change", markCalm);
  markCalm();

  // No animations wanted, or nobody looking at this tab.
  const still = () => document.hidden || calm.matches;

  // Animates what is new on a table that is redrawn from scratch every time.
  // see() takes the keys of everything there now; attr() marks an element while
  // it is new. A redraw halfway goes on where the animation was.
  function newcomers(ms) {
    let scope = null;
    let seen = new Set();
    const born = new Map();
    return {
      // step: delay between one new thing and the next, or a function that gives
      // the delay of a key. Returns the new keys.
      see(where, keys, step = 0) {
        const now = performance.now();
        const next = new Set(keys);
        const fresh = where === scope && !still() ? [...next].filter((k) => !seen.has(k)) : [];
        born.forEach((t, k) => (!next.has(k) || where !== scope || now - t > ms) && born.delete(k));
        fresh.forEach((k, i) => born.set(k, now + (typeof step === "function" ? step(k) : i * step)));
        scope = where;
        seen = next;
        return fresh;
      },
      attr(key, kind) {
        const t = born.get(key);
        return t === undefined ? "" : `data-fx="${kind}" style="--fx:${Math.round(t - performance.now())}ms"`;
      },
    };
  }

  window.WBGUtil = { $, W, escapeHTML, esc: escapeHTML, sendAction, tipSlot, still, calm, newcomers };
})();
