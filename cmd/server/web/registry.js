// Game registry: each game's UI file registers how the shared shell (app.js)
// should drive it, so adding a game never means editing app.js.
//
// GameRegistry.register({
//   id,             // server game id ("yacht", "tabula", ...)
//   view,           // section id suffix: <section id="view-<view>">
//   prefix,         // DOM id prefix: <prefix>-chat-log/-chat-form/-chat-input,
//                   //   <prefix>-timer-badge, <prefix>-event-bar, btn-copy-invite-<prefix>
//   render(room),   // draw the in-game view
//   renderLobby?(room),   // called on every lobby render (for every game: hide yours if not current)
//   handleEvent?(ev),     // return true to swallow a server event
//   resultNote?(room),    // a line of html under the standings of the result window, or ""
//   peopleOnly?(room),    // the chosen mode is for two or more people, without bots
//   reset?(),             // leaving a room or going back to its waiting room
//   chatChannel?(),       // channel for the in-game chat form
//   rulesModal,           // id of the rules modal, opened by the rules button
//   openRules?(),         //   (or by this, when it has to be filled in first)
//   brief?: { lines, pic },   // three lines and a picture on top of the rules
//   openTutorial?(),
//   seatColors?,          // player colors by seat, used for the lines in the match stats
//   options?: {           // which shared room options apply (defaults below)
//     ruleset: false, handView: false, turnTimer: true, showTips: true,
//     defaultMaxPlayers: 4,
//   },
// })
(function () {
  const OPTION_DEFAULTS = { ruleset: false, handView: false, turnTimer: true, showTips: true, defaultMaxPlayers: 4 };
  const games = [];

  window.GameRegistry = {
    register(def) {
      if (!def || !def.id || !def.view || !def.prefix || typeof def.render !== "function") {
        throw new Error("GameRegistry.register: id, view, prefix and render are required");
      }
      if (games.some((g) => g.id === def.id)) throw new Error(`GameRegistry: ${def.id} registered twice`);
      games.push({ ...def, options: { ...OPTION_DEFAULTS, ...(def.options || {}) } });
    },
    get(id) {
      return games.find((g) => g.id === id) || null;
    },
    all() {
      return games.slice();
    },
  };
})();
