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

  window.WBGUtil = { $, W, escapeHTML, esc: escapeHTML, sendAction };
})();
