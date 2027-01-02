// Main client for Web Boardgames Lounge (WebSocket + shared hub/lobby UI).
(function () {
  const NICK_KEY = "wbg_nickname";
  const TOKEN_KEY = "wbg_session_token";
  // A random number for counting visitors; it says nothing about the person.
  const BROWSER_KEY = "wbg_browser";
  function browserNumber() {
    try {
      let n = localStorage.getItem(BROWSER_KEY);
      if (!n) {
        n = Array.from(crypto.getRandomValues(new Uint8Array(12)), (b) => b.toString(16).padStart(2, "0")).join("");
        localStorage.setItem(BROWSER_KEY, n);
      }
      return n;
    } catch {
      return ""; // storage is off: this visit is not counted
    }
  }

  const PIP_MAP = {
    1: [4],
    2: [0, 8],
    3: [0, 4, 8],
    4: [0, 2, 6, 8],
    5: [0, 2, 4, 6, 8],
    6: [0, 2, 3, 5, 6, 8],
  };

  let ws = null;
  let reconnectTimer = null;
  let reviewing = false; // looking over a finished table
  let myToken = sessionStorage.getItem(TOKEN_KEY) || "";
  // ?room= is an invite link, or a refresh inside a room (leaving clears it):
  // go straight in on the first welcome.
  let entryCode = new URLSearchParams(location.search).get("room");
  let myClientId = "";
  // ?peek= is the owner looking in from the usage page: watch only, and nobody
  // in the room can tell.
  const peekCode = new URLSearchParams(location.search).get("peek");
  if (peekCode) document.documentElement.classList.add("peeking");
  const stopPeeking = () => location.replace("usage.html");
  let peekAs = ""; // whose view, or a spectator's
  function askPeek() {
    if (ws && ws.readyState === WebSocket.OPEN) ws.send(JSON.stringify({ type: "peek_room", code: peekCode, playerId: peekAs, key: localStorage.getItem("wbg_stats_key") || "" }));
  }
  function renderPeekBar() {
    let bar = $("peek-bar");
    if (!bar) {
      bar = document.createElement("div");
      bar.id = "peek-bar";
      bar.className = "peek-bar";
      document.querySelector(".topbar").after(bar);
      bar.addEventListener("click", (e) => {
        const btn = e.target.closest("[data-peek-as]");
        if (!btn) return;
        peekAs = btn.dataset.peekAs;
        askPeek();
      });
    }
    const seat = (id, name, on) => `<button type="button" class="btn btn-sm ${on ? "btn-primary" : "btn-secondary"}" data-peek-as="${escapeHTML(id)}" aria-pressed="${on}">${name}</button>`;
    const as = room.players.some((p) => p.id === room.myId) ? room.myId : "";
    bar.innerHTML = `<b>시점</b>${seat("", "관전자", !as)}${room.players.map((p) => seat(p.id, `${p.isBot ? "🤖 " : ""}${escapeHTML(p.name)}`, p.id === as)).join("")}`;
  }
  let room = null;
  let catalog = [];
  let selectedGameId = "yacht";
  let timerInterval = null;
  let lastTickSecond = -1;

  // ==================== DOM HELPERS ====================
  const { $, escapeHTML } = window.WBGUtil;

  // Per-game hooks registered by each game's UI file (see registry.js).
  const Games = window.GameRegistry;
  const gameOf = (id) => Games.get(id);

  // Folder of the current page ("/" or e.g. "/boardgame/"), so the app also works under a sub-path.
  const basePath = () => location.pathname.replace(/[^/]*$/, "");

  function showToast(msg, kind = "") {
    const root = $("toast-root");
    // Repeated taps must not stack the same message.
    if ([...root.children].some((t) => t.textContent === String(msg))) return;
    const el = document.createElement("div");
    el.className = "toast" + (kind ? ` ${kind}` : "");
    el.textContent = msg;
    root.appendChild(el);
    setTimeout(() => {
      el.style.opacity = "0";
      el.style.transition = "opacity 0.25s ease";
      setTimeout(() => el.remove(), 260);
    }, 3200);
  }

  // What someone wrote, while the chat itself is out of sight (below the table).
  function showChatToast(m) {
    if (m.system || m.senderId === room.myId) return;
    const log = [...document.querySelectorAll(".chat-log")].find((el) => el.offsetParent !== null);
    if (log) {
      const r = log.getBoundingClientRect();
      if (r.bottom <= innerHeight && r.bottom > 0) return; // the newest line is at the bottom
    }
    const root = $("chat-toasts");
    if (root.children.length > 1) root.firstChild.remove();
    const el = document.createElement("div");
    el.className = "chat-toast";
    el.innerHTML = `<p>💬 <b>${escapeHTML(m.name)}</b>${m.channel ? ` <small>${CHAN_LABEL[m.channel] || escapeHTML(m.channel)}</small>` : ""} ${escapeHTML(m.text)}</p>`;
    root.appendChild(el);
    setTimeout(() => {
      el.style.transition = "opacity 0.25s ease";
      el.style.opacity = "0";
      setTimeout(() => el.remove(), 260);
    }, 5000);
  }

  function spawnReaction(emoji, name) {
    const layer = $("reaction-layer");
    const el = document.createElement("div");
    el.className = "floating-reaction";
    el.style.left = `${15 + Math.random() * 70}%`;
    el.innerHTML = `${escapeHTML(emoji)}<span>${escapeHTML(name)}</span>`;
    layer.appendChild(el);
    setTimeout(() => el.remove(), 2200);
  }

  // After a match the result covers the table; reviewing puts it aside so the
  // opened hands and records can be read. Games may ask for the result again on
  // any update, so the choice is remembered here.
  function setReviewing(on) {
    reviewing = on;
    $("review-bar").classList.toggle("hidden", !on);
    $("btn-stats").classList.toggle("hidden", !room?.stats?.length);
    if (!on) $("modal-stats").classList.add("hidden");
    document.documentElement.classList.toggle("reviewing", on);
  }

  function setView(name) {
    document.documentElement.dataset.view = name; // each table has its own backdrop
    ["home", "lobby", ...Games.all().map((g) => g.view)].forEach((v) => {
      $(`view-${v}`).classList.toggle("hidden", v !== name);
    });
    $("btn-leave-room").classList.toggle("hidden", name === "home");
    $("btn-give-up").classList.toggle("hidden", !canGiveUp());
    if (name === "home") setTimeout(loadRoomList, 0); // after `room` is cleared
    if (name !== "lobby") {
      openGameMenu(false);
      $("modal-qr").classList.add("hidden");
    }
    if (name === "home" || name === "lobby") {
      $("modal-result").classList.add("hidden");
      setReviewing(false);
    }
  }

  function updateConnBadge(state) {
    const b = $("conn-badge");
    if (state === "open") {
      b.textContent = peekCode ? "👁 몰래 관전 중" : "온라인";
      b.className = "conn-badge conn-ok";
    } else if (state === "connecting") {
      b.textContent = "연결 중...";
      b.className = "conn-badge conn-connecting";
    } else {
      b.textContent = "재연결 중";
      b.className = "conn-badge conn-bad";
    }
  }

  function renderDiePips(face) {
    const pips = PIP_MAP[face] || [];
    let html = "";
    for (let i = 0; i < 9; i++) {
      if (pips.includes(i)) {
        html += `<span class="pip${face === 1 ? " one" : ""}"></span>`;
      } else {
        html += `<span></span>`;
      }
    }
    return html;
  }

  // ==================== WEBSOCKET ====================
  function connectWS() {
    if (ws && (ws.readyState === WebSocket.OPEN || ws.readyState === WebSocket.CONNECTING)) {
      return;
    }
    updateConnBadge("connecting");
    const proto = location.protocol === "https:" ? "wss" : "ws";
    const qs = `?browser=${browserNumber()}${peekCode ? "&peek" : myToken ? `&token=${encodeURIComponent(myToken)}` : ""}`;
    ws = new WebSocket(`${proto}://${location.host}${basePath()}ws${qs}`);

    ws.addEventListener("open", () => {
      updateConnBadge("open");
      if (peekCode) {
        askPeek();
        return;
      }
      if (room && room.code) {
        send({
          type: "join_room",
          code: room.code,
          nickname: getNickname(),
        });
      }
    });

    ws.addEventListener("message", (ev) => {
      let msg;
      try {
        msg = JSON.parse(ev.data);
      } catch {
        return;
      }
      handleServerMessage(msg);
    });

    ws.addEventListener("close", () => {
      updateConnBadge("closed");
      clearTimeout(reconnectTimer);
      reconnectTimer = setTimeout(connectWS, 1800);
    });

    ws.addEventListener("error", () => {
      updateConnBadge("closed");
    });
  }

  function send(payload) {
    if (peekCode) {
      if (payload.type === "leave_room") stopPeeking();
      else showToast("몰래 관전 중에는 보기만 할 수 있어요.");
      return false;
    }
    if (!ws || ws.readyState !== WebSocket.OPEN) {
      showToast("서버에 연결 중입니다. 잠시 후 다시 시도해주세요.", "error");
      return false;
    }
    ws.send(JSON.stringify(payload));
    return true;
  }

  function handleServerMessage(msg) {
    switch (msg.type) {
      case "welcome":
        myClientId = msg.clientId;
        if (peekCode) break; // this tab has no seat to keep
        if (msg.token) {
          myToken = msg.token;
          sessionStorage.setItem(TOKEN_KEY, myToken);
        }
        if (!room && entryCode) enterByLink(entryCode.toUpperCase());
        entryCode = null;
        break;
      case "room_state":
        // Leaving a table, for the waiting room (after the match or by giving
        // up) or a new match: its last news goes, and the waiting room forgets
        // the table too.
        if (room && (room.status === "finished" ? msg.room.status !== "finished" : room.status === "playing" && msg.room.status === "lobby")) {
          const old = gameOf(room.gameId);
          if (msg.room.status === "lobby" && old && old.reset) old.reset();
          const bar = old && $(`${old.prefix}-event-bar`);
          if (bar) bar.textContent = "";
        }
        // Another person's view: nothing half chosen or remembered carries over.
        if (peekCode && room && room.myId !== msg.room.myId) {
          const g = gameOf(room.gameId);
          if (g && g.reset) g.reset();
        }
        room = msg.room;
        if (peekCode) renderPeekBar();
        renderRoom();
        break;
      case "confirm_change_game":
        confirmChangeGame(msg.gameId, msg.watchers || []);
        break;
      case "event":
        handleGameEvent(msg.event);
        break;
      case "chat":
        if (room) {
          room.chat = room.chat || [];
          room.chat.push(msg.message);
          renderChat();
          showChatToast(msg.message);
        }
        break;
      case "reaction":
        spawnReaction(msg.emoji, msg.fromName);
        break;
      case "error":
        showToast(msg.message || "오류가 발생했습니다", "error");
        if (peekCode) setTimeout(stopPeeking, 2500); // the room is gone, or the key is wrong
        // A link or Forward to a room that is gone or full: drop the dead
        // ?room= so the address bar matches the home screen.
        if (!room && new URLSearchParams(location.search).has("room")) {
          $("modal-invite").classList.add("hidden");
          const url = new URL(location.href);
          url.searchParams.delete("room");
          history.replaceState({ wbgHome: true }, "", url.toString());
        }
        break;
      case "left_room": {
        if (peekCode) {
          showToast("방이 닫혔어요.");
          setTimeout(stopPeeking, 2500);
          break;
        }
        room = null;
        renderAway();
        renderHostNotes();
        const url = new URL(location.href);
        if (url.searchParams.has("room")) {
          // Left with a button: step back onto the home entry renderRoom put
          // under the room, so Forward can re-enter. Left with Back: already there.
          if (history.state && history.state.wbgRoom) history.back();
          else {
            url.searchParams.delete("room");
            history.replaceState({}, "", url.toString());
          }
        }
        clearInterval(timerInterval);
        Games.all().forEach((g) => {
          if (g.reset) g.reset();
          const bar = $(`${g.prefix}-event-bar`);
          if (bar) bar.textContent = ""; // or the next room shows this one's last line
        });
        setView("home");
        break;
      }
    }
  }

  function handleGameEvent(ev) {
    if (!ev) return;
    const g = room && gameOf(room.gameId);
    if (g && g.handleEvent && g.handleEvent(ev)) return;
    applyGameEvent(ev);
  }

  function applyGameEvent(ev, afterReveal = false) {
    if (ev.text) {
      const g = room && gameOf(room.gameId);
      const bar = g && $(`${g.prefix}-event-bar`);
      if (bar) bar.textContent = ev.text;
    }
    if (ev.kind === "reveal") window.SoundFX.roll();
    if (ev.kind === "fix" || ev.kind === "picked") window.SoundFX.hold(true);
    if (ev.kind === "yacht") {
      window.SoundFX.yacht();
      showToast(ev.text, "highlight");
    } else if (ev.kind === "roll" && afterReveal) {
      if (ev.highlight) showToast(ev.text, "highlight");
    } else if (ev.kind === "bonus") {
      window.SoundFX.bonus();
      showToast(ev.text, "highlight");
    } else if (ev.kind === "score") {
      window.SoundFX.score();
      if (ev.highlight) showToast(ev.text, "highlight");
    } else if (ev.kind === "noble") {
      window.SoundFX.bonus();
      showToast(ev.text, "highlight");
    } else if (ev.kind === "buy") {
      window.SoundFX.score();
    } else if (ev.kind === "take" || ev.kind === "reserve" || ev.kind === "discard") {
      window.SoundFX.hold(true);
    } else if (ev.kind === "dice") {
      window.SoundFX.roll(); // the island view pops the dice up itself
    } else if (ev.kind === "award") {
      window.SoundFX.bonus();
      showToast(ev.text, "highlight");
    } else if (ev.kind === "build") {
      window.SoundFX.score();
    } else if (ev.kind === "trade" || ev.kind === "steal" || ev.kind === "robber" || ev.kind === "dev") {
      window.SoundFX.hold(true);
    } else if (ev.kind === "finish") {
      window.SoundFX.yacht();
      showToast(ev.text, "highlight");
    }
  }

  // ==================== OPEN ROOM LIST ====================
  const ROOM_STATUS = { lobby: ["대기 중", "badge-ready"], playing: ["게임 중", "badge-host"], finished: ["게임 끝", "badge-wait"] };

  async function loadRoomList() {
    if (room || document.hidden) return; // only while on the home screen
    const el = $("room-list");
    try {
      const res = await fetch("api/rooms", { cache: "no-store" });
      if (!res.ok) throw new Error(`HTTP ${res.status}`);
      const data = await res.json();
      renderRoomList(data.rooms || []);
    } catch (err) {
      el.innerHTML = `<li class="room-list-empty muted small">방 목록을 불러오지 못했어요 (${escapeHTML(err.message)})</li>`;
    }
  }

  function renderRoomList(rooms) {
    const el = $("room-list");
    if (!rooms.length) {
      el.innerHTML = `<li class="room-list-empty muted small">지금 열린 방이 없어요. 왼쪽에서 새로 만들어 보세요!</li>`;
      return;
    }
    el.innerHTML = rooms
      .map((r) => {
        const [label, cls] = ROOM_STATUS[r.status] || [r.status, "badge-wait"];
        // Same rule as the server: watchers have a claim on a seat, no seat = no entry.
        const full = r.players - r.bots + r.spectators >= r.maxPlayers; // a bot gives up its seat
        const canSit = r.status === "lobby" && !full;
        const btn = full
          ? `<button type="button" class="btn btn-sm btn-ghost-dark" disabled>만석</button>`
          : `<button type="button" class="btn btn-sm ${canSit ? "btn-primary" : "btn-ghost-dark"}" data-join-code="${escapeHTML(r.code)}">${canSit ? "입장" : "관전"}</button>`;
        const people = [`${r.players}/${r.maxPlayers}명`];
        if (r.bots) people.push(`봇 ${r.bots}`);
        if (r.spectators) people.push(`관전 ${r.spectators}`);
        return `
        <li class="room-row">
          ${gameIcon(r.gameId, "game-icon game-icon-sm")}
          <div class="room-row-main">
            <div class="room-row-title">
              <span>${escapeHTML(r.gameName)}</span>
              <span class="badge ${cls}">${label}</span>
              <span class="room-row-code">${escapeHTML(r.code)}</span>
            </div>
            <div class="room-row-meta">방장 ${escapeHTML(r.hostName || "-")} · ${people.join(" · ")}</div>
          </div>
          ${btn}
        </li>`;
      })
      .join("");
  }

  // ==================== CATALOG ====================
  async function loadCatalog() {
    try {
      const res = await fetch("api/games");
      const data = await res.json();
      catalog = data.games || [];
    } catch {
      catalog = [
        {
          id: "yacht",
          name: "Yacht Dice",
          subtitle: "요트 다이스",
          minPlayers: 1,
          maxPlayers: 8,
          duration: "10-20분",
        },
      ];
    }
    renderCatalog();
    syncHomeOptions();
  }

  // Small drawn badges so each game is recognisable at a glance (original art,
  // not the publishers').
  const ICON_UPCOMING = `<rect x="1" y="1" width="38" height="38" rx="9" fill="none" stroke="#b9b2a2" stroke-width="2" stroke-dasharray="4 3"/>
      <path d="M20 13v14M13 20h14" stroke="#b9b2a2" stroke-width="3" stroke-linecap="round"/>`;

  function gameIcon(id, cls = "game-icon") {
    const g = id && (gameOf(id) || Games.all()[0]);
    const body = g ? g.icon || "" : ICON_UPCOMING;
    return `<svg class="${cls}" viewBox="0 0 40 40" aria-hidden="true">${body}</svg>`;
  }

  function renderCatalog() {
    const el = $("game-catalog");
    const playable = catalog
      .map(
        (g) => `
      <button type="button" class="game-tile ${g.id === selectedGameId ? "selected" : ""}" data-game-id="${escapeHTML(g.id)}">
        ${gameIcon(g.id)}
        <div class="game-tile-body">
          <div class="game-tile-title">
            <span>${escapeHTML(g.subtitle)}</span>
            <span class="badge badge-ready">${g.minPlayers === g.maxPlayers ? g.minPlayers : `${g.minPlayers}-${g.maxPlayers}`}인</span>
          </div>
          <div class="game-tile-meta">${escapeHTML(g.name)} · ${escapeHTML(g.duration)}</div>
        </div>
      </button>`
      )
      .join("");

    const upcoming = `
      <div class="game-tile coming-soon">
        ${gameIcon("")}
        <div class="game-tile-body">
          <div class="game-tile-title">
            <span>다음 게임 예정</span>
            <span class="badge badge-wait">준비 중</span>
          </div>
        </div>
      </div>`;

    el.innerHTML = playable + upcoming;
    el.querySelectorAll("[data-game-id]").forEach((btn) => {
      btn.addEventListener("click", () => {
        selectedGameId = btn.getAttribute("data-game-id");
        renderCatalog();
        syncHomeOptions();
      });
    });
  }

  function populateMaxPlayers(selectEl, def, value) {
    if (!selectEl || !def) return;
    const min = def.minPlayers || 1;
    const max = def.maxPlayers || 8;
    const opts = [];
    for (let n = min; n <= max; n++) {
      opts.push(`<option value="${n}">${n}명${n === 1 ? " (솔로)" : n === 2 ? " (1대1)" : ""}</option>`);
    }
    selectEl.innerHTML = opts.join("");
    const clamped = Math.max(min, Math.min(max, Number(value) || max));
    selectEl.value = String(clamped);
  }

  // The game's own turn limits; the choice stays when the new game has it too.
  function populateTurnTimers(selectEl, def, value) {
    const limits = def?.turnTimers || [30, 60, 90];
    selectEl.innerHTML = [0, ...limits]
      .map((s) => `<option value="${s}">${s === 0 ? "무제한" : s >= 120 ? `${s / 60}분` : `${s}초`}</option>`)
      .join("");
    selectEl.value = String(limits.includes(Number(value)) ? value : 0);
  }

  function syncHomeOptions() {
    const def = catalog.find((g) => g.id === selectedGameId);
    const opts = gameOptions(selectedGameId);
    $("home-ruleset-field").classList.toggle("hidden", !opts.ruleset);
    $("home-hand-view-field").classList.toggle("hidden", !opts.handView);
    $("home-max-field").classList.toggle("hidden", !!def && def.minPlayers === def.maxPlayers);
    $("select-turn-timer").closest(".field").classList.toggle("hidden", !opts.turnTimer);
    $("check-show-tips").closest(".switch-row").classList.toggle("hidden", !opts.showTips);
    if (def) {
      populateTurnTimers($("select-turn-timer"), def, $("select-turn-timer").value);
      populateMaxPlayers($("select-max-players"), def, Math.min(opts.defaultMaxPlayers, def.maxPlayers));
    }
  }

  // Shared room options a game uses; an unknown id gets the defaults.
  function gameOptions(id) {
    const g = gameOf(id);
    return g ? g.options : { ruleset: false, handView: false, turnTimer: true, showTips: true, defaultMaxPlayers: 4 };
  }

  // The game the rules/tutorial buttons are about; the first registered
  // game stands in when nothing is selected.
  function currentGame() {
    return gameOf(room ? room.gameId : selectedGameId) || Games.all()[0];
  }

  function openRules() {
    const g = currentGame();
    if (g.openRules) g.openRules();
    else if (g.rulesModal) $(g.rulesModal).classList.remove("hidden");
  }

  function openTutorial() {
    const g = currentGame();
    if (g.openTutorial) g.openTutorial();
  }

  function roomURL(code) {
    const url = new URL(location.href);
    url.searchParams.set("room", code);
    return url.toString();
  }

  // In-page replacement for window.confirm (whose title shows the raw
  // punycode host). Resolves true for OK; backdrop, Cancel and Esc give false.
  let confirmResolve = null;
  function askConfirm({ title, body = "", ok = "확인", cancel = "취소" }) {
    if (confirmResolve) confirmResolve(false);
    $("confirm-title").textContent = title;
    $("confirm-body").textContent = body;
    $("confirm-body").classList.toggle("hidden", !body);
    $("btn-confirm-ok").textContent = ok;
    $("btn-confirm-cancel").textContent = cancel;
    $("modal-confirm").classList.remove("hidden");
    $("btn-confirm-ok").focus();
    return new Promise((resolve) => {
      confirmResolve = resolve;
    });
  }
  function closeConfirm(answer) {
    $("modal-confirm").classList.add("hidden");
    const resolve = confirmResolve;
    confirmResolve = null;
    if (resolve) resolve(answer);
  }

  // Alone or against bots only, a match can be dropped without hurting anyone.
  const canGiveUp = () =>
    !!room && !peekCode && room.status === "playing" && !room.isSpectator && room.players.filter((p) => !p.isBot).length === 1;

  async function giveUp() {
    if (!canGiveUp()) return;
    const sure = await askConfirm({
      title: "기권할까요?",
      body: "이 판을 여기서 끝내고 대기실로 돌아가요. 전적에는 남지 않습니다.",
      ok: "기권",
      cancel: "계속하기",
    });
    if (sure && canGiveUp()) send({ type: "give_up" });
  }

  // Leaving mid-match costs the seat, so ask first; leaving a lobby or
  // stopping watching does not.
  async function leaveRoom({ always = false } = {}) {
    if (!room) return;
    if (peekCode) return stopPeeking();
    const seated = room.status === "playing" && !room.isSpectator;
    if (seated || always) {
      const sure = await askConfirm({
        title: "방에서 나갈까요?",
        body: seated ? "게임이 진행 중이에요. 나가면 자리를 비운 채로 게임이 계속됩니다." : "",
        ok: "나가기",
        cancel: "계속 있기",
      });
      if (!sure || !room) return;
    }
    send({ type: "leave_room" });
  }

  // Back/Forward between the home entry and a room entry.
  function onHistoryNav() {
    if (peekCode) return;
    const code = new URLSearchParams(location.search).get("room");
    if (room && code !== room.code) {
      // Stay on the room entry while asking; left_room steps back once it is done.
      history.pushState({ wbgRoom: room.code }, "", roomURL(room.code));
      leaveRoom();
      return;
    }
    if (!room && code && history.state && history.state.wbgRoom === code) {
      send({ type: "join_room", code, nickname: getNickname() });
    }
  }

  // Only a name someone typed is kept, so an invite link knows whom to ask.
  function getNickname() {
    const nick = $("input-nickname").value.trim();
    if (nick) localStorage.setItem(NICK_KEY, nick);
    return nick || "플레이어";
  }

  // Refreshing in a room takes the seat back; an invite link asks newcomers
  // for a nickname and nothing else.
  function enterByLink(code) {
    const refreshed = history.state && history.state.wbgRoom === code;
    if (refreshed || $("input-nickname").value.trim()) {
      send({ type: "join_room", code, nickname: getNickname() });
      return;
    }
    $("invite-info").textContent = `방 코드 ${code}`;
    $("invite-form").dataset.code = code;
    $("modal-invite").classList.remove("hidden");
    $("invite-nickname").focus();
    fetch("api/rooms")
      .then((r) => r.json())
      .then((d) => {
        const r = (Array.isArray(d) ? d : d.rooms || []).find((x) => x.code === code);
        if (r) $("invite-info").textContent = `${r.hostName}님의 ${r.gameName} 방 · ${r.players}/${r.maxPlayers}명${r.status === "lobby" ? "" : " · 게임 중이라 관전으로 들어가요"}`;
      })
      .catch(() => {}); // the code is enough
  }

  // ==================== ROOM RENDERING ====================
  function renderRoom() {
    renderAway();
    renderHostNotes();
    if (!room) {
      setView("home");
      return;
    }
    $("modal-invite").classList.add("hidden");
    // The room gets its own history entry (?room=CODE) on top of a home entry,
    // so the browser's Back button leaves the room instead of the site, and a
    // refresh keeps the room code. A reload keeps history.state, so it does not
    // stack a second entry.
    if (!peekCode && !(history.state && history.state.wbgRoom === room.code)) {
      const home = new URL(location.href);
      home.searchParams.delete("room");
      history.replaceState({ wbgHome: true }, "", home.toString());
      history.pushState({ wbgRoom: room.code }, "", roomURL(room.code));
    }

    if (room.status === "lobby" || waitingAhead()) {
      $("modal-result").classList.add("hidden");
      setView("lobby");
      renderLobby();
    } else {
      const g = gameOf(room.gameId);
      if (!g) {
        showToast(`이 게임 화면을 불러오지 못했어요 (${room.gameId})`, "error");
        return;
      }
      setView(g.view);
      if (room.status !== "finished") {
        $("modal-result").classList.add("hidden");
        setReviewing(false);
      }
      g.render(room);
    }
    renderChat();
  }

  // Ask for the size the home screen would pick; the server widens it when more
  // people are here.
  function changeGame(id, confirm) {
    const def = catalog.find((g) => g.id === id);
    const size = Math.min(gameOptions(id).defaultMaxPlayers, def ? def.maxPlayers : 8);
    return send({ type: "change_game", gameId: id, maxPlayers: size, confirm: !!confirm });
  }

  // The new game has fewer seats than there are people.
  async function confirmChangeGame(id, watchers) {
    const def = catalog.find((g) => g.id === id);
    if (!def) return;
    const yes = await askConfirm({
      title: `${def.subtitle}: 최대 ${def.maxPlayers}명`,
      body: `자리가 부족해서 ${watchers.join(", ")}님은 관전하게 됩니다. 누가 앉을지는 바꾼 뒤에 대기실에서 조정할 수 있어요.`,
      ok: "바꾸기",
    });
    if (yes) changeGame(id, true);
  }

  function openGameMenu(open) {
    if (open) {
      $("games-search").value = "";
      renderGameList();
    }
    $("modal-games").classList.toggle("hidden", !open);
    if (open) $("games-list").scrollTop = 0; // only works once it is visible
  }

  // Every game, the ones that suit the people here first.
  function renderGameList() {
    const people = room.players.filter((p) => !p.isBot).length + (room.spectators || []).filter((p) => p.connected).length;
    const plain = (t) => String(t).toLowerCase().replace(/\s/g, "");
    const q = plain($("games-search").value);
    const fits = [];
    const others = [];
    catalog.forEach((g) => {
      if (q && !plain(g.subtitle + g.name).includes(q)) return;
      const short = g.minPlayers - people;
      const over = people - g.maxPlayers;
      const note = over > 0 ? `${over}명 관전` : short > 0 ? (g.supportsBot ? `봇 ${short}명 필요` : `${short}명 더 필요`) : "";
      const now = g.id === room.gameId;
      const html = `
        <button type="button" class="lobby-game-option ${now ? "selected" : ""}" data-change-game="${escapeHTML(g.id)}" ${now ? 'aria-current="true"' : ""}>
          ${gameIcon(g.id, "game-icon game-icon-sm")}
          <span>${escapeHTML(g.subtitle)}<small>${g.minPlayers === g.maxPlayers ? g.minPlayers : `${g.minPlayers}-${g.maxPlayers}`}명${note ? ` · <b>${note}</b>` : ""}</small></span>
        </button>`;
      (over > 0 || (short > 0 && !g.supportsBot) ? others : fits).push(html);
    });
    const group = (title, list) => (list.length ? `<h3>${title}</h3><div class="games-grid">${list.join("")}</div>` : "");
    $("games-list").innerHTML =
      group(`지금 ${people}명이 할 수 있는 게임`, fits) + group("인원이 안 맞는 게임", others) || `<p class="muted center">찾는 게임이 없어요.</p>`;
  }

  // The current game with its picture; the host can open the list and switch.
  function renderGamePicker(isHost) {
    $("lobby-game-icon").innerHTML = gameIcon(room.gameId, "game-icon game-icon-sm");
    $("lobby-game").disabled = !isHost;
    $("lobby-game-change").classList.toggle("hidden", !isHost);
    if (!isHost) openGameMenu(false);
    else if (!$("modal-games").classList.contains("hidden")) renderGameList();
  }

  // Went back to the waiting room while the finished table is still open.
  function waitingAhead() {
    if (!room || room.status !== "finished") return false;
    return [...room.players, ...(room.spectators || [])].some((p) => p.id === room.myId && p.waiting);
  }

  function renderLobby() {
    // Until the room itself is back, nothing can be set up, by the host either.
    const waiting = room.status === "finished";
    const owner = room.hostId === room.myId;
    $("lobby-game-name").textContent = room.gameName || room.gameId;
    renderGamePicker(owner && !waiting);
    const opts = gameOptions(room.gameId);
    $("lobby-ruleset-badge").textContent = room.ruleset === "classic" ? "클래식 룰" : "아소비 51 룰";
    $("lobby-ruleset-badge").classList.toggle("hidden", !opts.ruleset);
    $("lobby-ruleset-field").classList.toggle("hidden", !opts.ruleset);
    $("lobby-hand-view-field").classList.toggle("hidden", !opts.handView);
    // Hide only for fixed-size games: comparing against room.maxPlayers hid the
    // picker for good once the host chose the minimum.
    const gameDef = catalog.find((g) => g.id === room.gameId);
    $("lobby-max-field").classList.toggle("hidden", !!gameDef && gameDef.minPlayers === gameDef.maxPlayers);
    $("lobby-room-code").textContent = room.code;
    $("lobby-player-count").textContent = `${room.players.length} / ${room.maxPlayers}`;

    const isHost = owner && !waiting;
    const myMem = room.players.find((p) => p.id === room.myId);

    const watchers = room.spectators || [];
    // Seats can be traded while someone is watching.
    const seatOpen = room.players.length < room.maxPlayers || room.players.some((p) => p.isBot);

    $("lobby-players").innerHTML = room.players
      .map((p) => {
        const cls = ["player-item"];
        if (p.id === room.myId) cls.push("me");
        if (!p.connected && !p.isBot) cls.push("offline");
        const badges = [];
        if (p.isHost) badges.push(`<span class="badge badge-host">방장</span>`);
        if (p.isBot) badges.push(`<span class="badge badge-bot">AI 봇${LEVEL_NAME[p.botLevel] ? ` · ${LEVEL_NAME[p.botLevel]}` : ""}</span>`);
        if (!p.connected && !p.isBot) badges.push(`<span class="badge badge-off">연결 끊김</span>`);
        else if (waiting && !p.isBot && !p.waiting) badges.push(`<span class="badge badge-wait">결과 보는 중</span>`);
        else if (p.ready || p.isHost || p.isBot) badges.push(`<span class="badge badge-ready">준비 완료</span>`);
        else badges.push(`<span class="badge badge-wait">대기 중</span>`);

        let actionBtn = "";
        if (isHost && p.isBot) {
          actionBtn = `<button class="btn btn-xs btn-ghost-dark" data-remove-bot="${escapeHTML(p.id)}" type="button">제거</button>`;
        } else if (isHost && !p.isHost && p.id !== room.myId) {
          actionBtn = `<button class="btn btn-xs btn-ghost-dark" data-kick="${escapeHTML(p.id)}" type="button">내보내기</button>`;
        }
        if (!waiting && watchers.length && !p.isBot && (isHost || p.id === room.myId)) {
          actionBtn = `<button class="btn btn-xs btn-ghost-dark" data-watch="${escapeHTML(p.id)}" type="button">관전으로</button>${actionBtn}`;
        }

        return `
          <div class="${cls.join(" ")}">
            <div>
              <div class="player-name">${p.isBot ? "🤖" : "👤"} ${escapeHTML(p.name)}${p.id === room.myId ? " (나)" : ""}</div>
              <div class="player-badges">${badges.join("")}</div>
            </div>
            <div class="player-actions">${actionBtn}</div>
          </div>`;
      })
      .join("");

    $("lobby-players").querySelectorAll("[data-remove-bot]").forEach((btn) => {
      btn.addEventListener("click", () => {
        send({ type: "remove_bot", botId: btn.getAttribute("data-remove-bot") });
      });
    });
    $("lobby-players").querySelectorAll("[data-kick]").forEach((btn) => {
      btn.addEventListener("click", () => {
        send({ type: "kick_player", playerId: btn.getAttribute("data-kick") });
      });
    });

    const specWrap = $("lobby-spectators-wrap");
    if (watchers.length > 0) {
      specWrap.classList.remove("hidden");
      $("lobby-spectators").innerHTML = watchers
        .map((s) => {
          const mine = s.id === room.myId;
          const btn =
            !waiting && (isHost || mine)
              ? `<button class="btn btn-xs btn-secondary" data-sit="${escapeHTML(s.id)}" type="button" ${seatOpen && s.connected ? "" : "disabled"}>${mine ? "앉기" : "앉히기"}</button>`
              : "";
          return `<span class="watcher">👀 ${escapeHTML(s.name)}${mine ? " (나)" : ""}${s.connected ? "" : " · 연결 끊김"}${btn}</span>`;
        })
        .join("");
      $("lobby-seat-note").classList.toggle("hidden", seatOpen || waiting);
    } else {
      specWrap.classList.add("hidden");
    }

    $("view-lobby").querySelectorAll("[data-watch], [data-sit]").forEach((btn) => {
      const watch = btn.hasAttribute("data-watch");
      btn.addEventListener("click", () => {
        send({ type: "set_seat", playerId: btn.getAttribute(watch ? "data-watch" : "data-sit"), watch });
      });
    });

    renderRecord();
    $("host-controls").classList.toggle("hidden", !isHost);
    $("guest-controls").classList.toggle("hidden", owner || room.isSpectator);
    $("guest-note").classList.toggle("hidden", waiting);
    $("waiting-controls").classList.toggle("hidden", !waiting);
    $("waiting-host-buttons").classList.toggle("hidden", !owner);

    const def = catalog.find((g) => g.id === room.gameId);
    Games.all().forEach((g) => g.renderLobby && g.renderLobby(waiting ? { ...room, hostId: "" } : room));
    $("lobby-turn-timer").closest(".field").classList.toggle("hidden", !opts.turnTimer);
    $("lobby-show-tips").closest(".switch-row").classList.toggle("hidden", !opts.showTips);
    $("btn-add-bot").classList.toggle("hidden", !!def && !def.supportsBot);
    const peopleOnly = !!gameOf(room.gameId)?.peopleOnly?.(room);

    if (isHost) {
      populateMaxPlayers($("lobby-max-players"), def || { minPlayers: room.minPlayers, maxPlayers: room.maxPlayers }, room.maxPlayers);
      populateTurnTimers($("lobby-turn-timer"), def, room.turnTimer || 0);
      $("lobby-ruleset").value = room.ruleset || "clubhouse";
      $("lobby-hand-view").value = room.handView || "tracked";
      $("lobby-show-tips").checked = !!room.showTips;
      $("lobby-show-tips").disabled = !!room.tipsLocked;
      $("lobby-tips-note").classList.toggle("hidden", !room.tipsLocked || !opts.showTips);
      $("btn-add-bot").disabled = room.players.length >= room.maxPlayers || peopleOnly;
      const levels = !!def?.botLevels;
      const pick = $("lobby-bot-level");
      pick.classList.toggle("hidden", !levels);
      const middle = pick.querySelector('[value="normal"]');
      if (def?.botNormal && !middle) pick.options[0].insertAdjacentHTML("afterend", `<option value="normal">${LEVEL_NAME.normal}</option>`);
      else if (!def?.botNormal && middle) middle.remove();
      $("btn-start-game").disabled = room.players.length < room.minPlayers || (peopleOnly && room.players.some((p) => p.isBot));
    } else if (myMem && !owner) {
      const readyBtn = $("btn-toggle-ready");
      readyBtn.textContent = myMem.ready ? "준비 취소" : "준비 완료";
      readyBtn.className = myMem.ready ? "btn btn-secondary btn-lg btn-block" : "btn btn-primary btn-lg btn-block";
    }
  }

  const CHAN_LABEL = { wolf: "늑대", lovers: "연인", ghost: "유령", spec: "관전", shame: "🙈" };

  function renderChat() {
    const html = (room?.chat || [])
      .map((m) => {
        if (m.system) return `<div class="chat-msg system">${escapeHTML(m.text)}</div>`;
        const ch = m.channel && m.channel !== "public" ? m.channel : "";
        const tag = ch ? `<span class="chat-chan-tag">${CHAN_LABEL[ch] || ch}</span>` : "";
        return `<div class="chat-msg${ch ? ` ch-${ch}` : ""}">${tag}<span class="chat-author">${escapeHTML(m.name)}</span>${escapeHTML(m.text)}</div>`;
      })
      .join("");
    ["lobby", ...Games.all().map((g) => g.prefix)].forEach((prefix) => {
      const id = `${prefix}-chat-log`;
      const el = $(id);
      if (!el) return;
      el.innerHTML = html;
      el.scrollTop = el.scrollHeight;
    });
  }

  const LEVEL_NAME = { easy: "쉬움", normal: "보통", hard: "어려움" };
  const recordName = (e) => `${escapeHTML(e.name)}${e.botLevel && e.botLevel !== "easy" ? ` · ${LEVEL_NAME[e.botLevel]}` : ""}${e.id && e.id === room.myId ? " (나)" : ""}`;

  // Wins in this room so far, over every game played here.
  function renderRecord() {
    const list = room.record || [];
    $("lobby-record-wrap").classList.toggle("hidden", !list.length);
    $("lobby-record-count").textContent = `${room.matches || 0}판`;
    $("lobby-record").innerHTML = list
      .map((e) => `<div class="record-row${e.id ? "" : " gone"}"><span>${e.isBot ? "🤖" : "👤"} ${recordName(e)}</span><b>${e.wins}승</b><small>${e.games}판</small></div>`)
      .join("");
  }

  function renderResultModal(g) {
    if (waitingAhead()) return;
    const standings = g.standings || [];
    const winner = standings[0];
    const first = standings.filter((s) => s.rank === 1);
    const tie = first.length > 1;
    // As in the record: a draw only if nobody is below them.
    $("result-title").textContent = tie && first.length === standings.length ? "무승부!" : tie ? `🏆 ${first.map((s) => `${s.name}님`).join(", ")} 공동 승리!` : winner ? `🏆 ${winner.name}님 승리!` : "게임 종료!";
    $("result-subtitle").textContent = winner ? (tie ? `${winner.score}점 동점` : standings.some((s) => s.score > winner.score) ? `${winner.score}점` : `최고 점수 ${winner.score}점`) : "";

    $("result-standings").innerHTML = standings
      .map((s) => {
        const medal = s.medal || (s.rank === 1 ? "🥇" : s.rank === 2 ? "🥈" : s.rank === 3 ? "🥉" : `${s.rank}위`);
        return `
          <div class="standing-row ${s.rank === 1 ? "rank-1" : ""}">
            <span class="standing-rank">${medal}</span>
            <span class="standing-name">${escapeHTML(s.name)}${s.playerId === room.myId ? " (나)" : ""}</span>
            <span class="standing-score">${s.scoreLabel ? escapeHTML(s.scoreLabel) : `${s.score}점`}</span>
          </div>`;
      })
      .join("");

    const def = gameOf(room.gameId);
    const note = def && def.resultNote ? def.resultNote(room) : "";
    $("result-note").classList.toggle("hidden", !note);
    $("result-note").innerHTML = note;

    // From the second match on: the first one is the standings above.
    const record = room.matches > 1 ? room.record || [] : [];
    $("result-record").classList.toggle("hidden", !record.length);
    $("result-record").innerHTML = `<b>이 방 전적 ${room.matches || 0}판</b> ${record.map((e) => `<span>${recordName(e)} <b>${e.wins}승</b></span>`).join("")}`;

    const isHost = room.hostId === room.myId;
    $("btn-rematch").classList.toggle("hidden", !isHost);
    $("result-guest-note").classList.toggle("hidden", isHost);
    $("modal-result").classList.toggle("hidden", reviewing);
  }

  const clock = (sec) => `${Math.floor(sec / 60)}:${String(sec % 60).padStart(2, "0")}`;

  // Who the table is waiting for although their connection dropped.
  let awayInterval = null;
  function renderAway() {
    clearInterval(awayInterval);
    const list = (room && room.status === "playing" && room.away) || [];
    $("away-bar").classList.toggle("hidden", !list.length);
    if (!list.length) return;
    const first = list.reduce((a, b) => (b.deadline < a.deadline ? b : a));
    $("away-name").textContent = `${first.name}님${list.length > 1 ? ` 외 ${list.length - 1}명` : ""} 연결 끊김`;
    $("btn-skip-away").classList.toggle("hidden", room.hostId !== room.myId);
    $("btn-skip-away").dataset.player = first.id;
    const tick = () => {
      const left = Math.max(0, Math.ceil((first.deadline - Date.now()) / 1000));
      $("away-left").textContent = `${clock(left)} 뒤 자동 진행`;
    };
    tick();
    awayInterval = setInterval(tick, 500);
  }

  // What people who wait for the host read. The room keeps a host whose
  // connection dropped for a while, then the next one takes over.
  let hostInterval = null;
  function renderHostNotes() {
    clearInterval(hostInterval);
    if (!room) return;
    const until = room.hostAwayUntil;
    const owner = room.hostId === room.myId;
    const say = () => {
      const left = Math.max(0, Math.ceil((until - Date.now()) / 1000));
      const gone = until ? `방장 연결 끊김 · ${clock(left)} 뒤 다음 사람이 방장을 맡아요.` : "";
      $("guest-note").textContent = gone || "방장이 게임을 시작하면 바로 진행됩니다.";
      $("waiting-note").textContent =
        gone ||
        (owner
          ? "방장이 되었어요. 아직 결과를 보는 사람이 있을 수 있습니다."
          : "방장이 대기실로 오거나 다음 판을 시작하기를 기다리고 있어요.");
      $("result-guest-note").textContent =
        gone || "대기실에서 먼저 기다릴 수 있어요. 방장이 다음 판을 시작하면 함께 시작합니다.";
    };
    say();
    if (until) hostInterval = setInterval(say, 500);
  }

  async function skipAway() {
    const id = $("btn-skip-away").dataset.player;
    const gone = room?.away?.find((a) => a.id === id);
    if (!gone) return;
    const sure = await askConfirm({
      title: `${gone.name}님 차례를 바로 넘길까요?`,
      body: "기다리지 않고 자동으로 진행합니다. 되돌릴 수 없어요.",
      ok: "바로 넘기기",
      cancel: "기다리기",
    });
    if (sure) send({ type: "skip_away", playerId: id });
  }

  function updateTimerBadge() {
    clearInterval(timerInterval);
    const g = room && gameOf(room.gameId);
    const badge = g && $(`${g.prefix}-timer-badge`);
    if (!badge) return;
    if (room.status !== "playing" || !room.turnDeadline) {
      badge.classList.add("hidden");
      return;
    }
    const tick = () => {
      if (!room || !room.turnDeadline) {
        clearInterval(timerInterval);
        return;
      }
      const left = Math.max(0, Math.ceil((room.turnDeadline - Date.now()) / 1000));
      badge.textContent = `⏱ ${room.turnTimer >= 120 ? clock(left) : `${left}초`}`;
      badge.classList.remove("hidden");
      badge.classList.toggle("urgent", left <= 10);
      if (left > 0 && left <= 5 && left !== lastTickSecond && room.game && room.game.isMyTurn) {
        lastTickSecond = left;
        window.SoundFX.tick(left <= 3);
      }
      if (left <= 0) clearInterval(timerInterval);
    };
    tick();
    timerInterval = setInterval(tick, 500);
  }

  const inviteLink = () => `${location.origin}${basePath()}?room=${room.code}`;

  function openInviteQR() {
    if (!room) return;
    $("qr-code").innerHTML = window.QR.svg(inviteLink());
    $("qr-room-code").textContent = room.code;
    $("btn-qr-share").classList.toggle("hidden", !navigator.share);
    $("modal-qr").classList.remove("hidden");
  }

  function shareInvite() {
    if (!room) return;
    navigator
      .share({ title: "웹 보드게임 라운지", text: `${room.gameName} 같이 해요! 방 코드 ${room.code}`, url: inviteLink() })
      .catch(() => {}); // closed without sharing
  }

  function copyInviteLink() {
    if (!room) return;
    const link = inviteLink();
    if (navigator.clipboard && navigator.clipboard.writeText) {
      navigator.clipboard
        .writeText(link)
        .then(() => showToast(`초대 링크를 복사했습니다! (${room.code})`))
        .catch(() => showToast(`방 코드: ${room.code}`));
    } else {
      showToast(`방 코드: ${room.code}`);
    }
  }

  window.WBG = {
    send,
    escapeHTML,
    renderDiePips,
    showToast,
    updateTimerBadge,
    renderResultModal,
    closeReview: () => setReviewing(false),
    applyGameEvent,
    askConfirm,
    isConfirmOpen: () => !!confirmResolve,
    get room() {
      return room;
    },
  };

  // ==================== WIRE EVENTS ====================
  function showVolume() {
    const v = window.SoundFX.volume();
    $("sound-volume").value = v;
    $("sound-volume").style.setProperty("--v", `${v}%`);
    $("btn-toggle-sound").textContent = v === 0 ? "🔇" : v < 40 ? "🔉" : "🔊";
  }

  function showMotion() {
    const on = !window.WBGUtil.calm.matches;
    const b = $("btn-motion");
    b.title = on ? "애니메이션 켜짐" : "애니메이션 꺼짐";
    b.setAttribute("aria-label", "애니메이션");
    b.setAttribute("aria-pressed", on);
  }

  document.addEventListener("DOMContentLoaded", () => {
    // Restore nickname & sound state.
    const savedNick = localStorage.getItem(NICK_KEY);
    // Older pages saved the stand-in name as if it had been typed.
    if (savedNick && savedNick !== "플레이어") $("input-nickname").value = savedNick;
    showVolume();

    // Pre-fill room code from URL invite link (?room=XXXX).
    const params = new URLSearchParams(location.search);
    const urlRoom = params.get("room");
    if (urlRoom) {
      $("input-room-code").value = urlRoom.toUpperCase().slice(0, 4);
    }

    // Home actions.
    // The logo is easy to hit by accident, so it always asks.
    $("btn-brand").addEventListener("click", () => leaveRoom({ always: true }));
    $("btn-confirm-ok").addEventListener("click", () => closeConfirm(true));
    document.querySelectorAll("[data-confirm-cancel]").forEach((el) =>
      el.addEventListener("click", () => closeConfirm(false))
    );
    document.addEventListener("keydown", (e) => {
      if (e.key !== "Escape") return;
      if (confirmResolve) closeConfirm(false);
      openGameMenu(false);
    });
    $("btn-create-room").addEventListener("click", () => {
      send({
        type: "create_room",
        nickname: getNickname(),
        gameId: selectedGameId,
        maxPlayers: Number($("select-max-players").value),
        showTips: $("check-show-tips").checked,
        turnTimer: Number($("select-turn-timer").value),
        ruleset: $("select-ruleset").value,
        handView: $("select-hand-view").value,
      });
    });
    $("btn-join-room").addEventListener("click", () => {
      const code = $("input-room-code").value.trim().toUpperCase();
      if (!code) {
        showToast("4자리 방 코드를 입력해주세요.", "error");
        return;
      }
      send({
        type: "join_room",
        code,
        nickname: getNickname(),
      });
    });
    $("input-room-code").addEventListener("keydown", (e) => {
      if (e.key === "Enter") $("btn-join-room").click();
    });

    $("invite-form").addEventListener("submit", (e) => {
      e.preventDefault();
      const nick = $("invite-nickname").value.trim();
      if (!nick) return;
      $("input-nickname").value = nick;
      send({ type: "join_room", code: e.target.dataset.code, nickname: getNickname() });
    });

    // Topbar modals & controls.
    $("btn-open-rules").addEventListener("click", openRules);
    $("btn-hero-rules").addEventListener("click", openRules);
    $("btn-open-tutorial").addEventListener("click", openTutorial);
    $("btn-hero-tutorial").addEventListener("click", openTutorial);
    $("btn-toggle-sound").addEventListener("click", () => {
      // The mouse opens the slider by being there, and mutes with a click. A
      // finger opens it with a tap.
      if (matchMedia("(hover: hover)").matches) window.SoundFX.toggle();
      else $("sound-control").classList.toggle("open");
      showVolume();
    });
    showMotion();
    $("btn-motion").addEventListener("click", () => {
      const calm = window.WBGUtil.calm;
      calm.set(!calm.matches);
      showMotion();
      showToast(calm.matches ? "애니메이션을 껐어요" : "애니메이션을 켰어요");
      if (room) renderRoom();
    });
    const slider = $("sound-volume");
    slider.addEventListener("input", () => {
      window.SoundFX.setVolume(Number(slider.value));
      showVolume();
    });
    slider.addEventListener("change", () => window.SoundFX.sample());
    slider.addEventListener("pointerup", () => slider.blur());
    slider.addEventListener("keydown", (e) => e.stopPropagation()); // arrows are keys of some games
    document.addEventListener("pointerdown", (e) => !e.target.closest("#sound-control") && $("sound-control").classList.remove("open"));
    $("btn-leave-room").addEventListener("click", () => leaveRoom());
    $("btn-give-up").addEventListener("click", giveUp);

    // Close modals.
    document.querySelectorAll("[data-close-modal]").forEach((el) => {
      el.addEventListener("click", () => {
        $(el.getAttribute("data-close-modal")).classList.add("hidden");
      });
    });

    // Rules tabs.
    document.querySelectorAll(".tab-btn").forEach((btn) => {
      btn.addEventListener("click", () => {
        const tab = btn.getAttribute("data-tab");
        const panel = btn.closest(".modal-panel") || document;
        panel.querySelectorAll(".tab-btn").forEach((b) => b.classList.toggle("active", b === btn));
        panel.querySelectorAll(".tab-pane").forEach((p) => p.classList.toggle("active", p.id === `tab-${tab}`));
        if (panel !== document) panel.scrollTop = 0; // a tab opens at its top, and brings back there when pressed again
        btn.scrollIntoView({ block: "nearest", inline: "nearest" });
      });
    });

    // Lobby controls.
    $("btn-copy-invite").addEventListener("click", copyInviteLink);
    $("btn-qr-copy").addEventListener("click", copyInviteLink);
    $("btn-qr-share").addEventListener("click", shareInvite);
    $("btn-invite-qr").addEventListener("click", openInviteQR);
    Games.all().forEach((g) => $(`btn-copy-invite-${g.prefix}`).addEventListener("click", copyInviteLink));
    $("btn-toggle-ready").addEventListener("click", () => send({ type: "toggle_ready" }));
    $("btn-add-bot").addEventListener("click", () => {
      const sel = $("lobby-bot-level");
      send({ type: "add_bot", botLevel: sel.classList.contains("hidden") ? "" : sel.value });
    });
    $("btn-start-game").addEventListener("click", () => send({ type: "start_game" }));
    $("lobby-game").addEventListener("click", () => openGameMenu(true));
    $("games-search").addEventListener("input", renderGameList);
    $("games-list").addEventListener("click", (e) => {
      const btn = e.target.closest("[data-change-game]");
      if (!btn) return;
      openGameMenu(false);
      const id = btn.getAttribute("data-change-game");
      if (id !== room.gameId) changeGame(id, false);
    });
    $("lobby-max-players").addEventListener("change", () =>
      send({ type: "update_settings", maxPlayers: Number($("lobby-max-players").value) })
    );
    $("lobby-turn-timer").addEventListener("change", () =>
      send({ type: "update_settings", turnTimer: Number($("lobby-turn-timer").value) })
    );
    $("lobby-ruleset").addEventListener("change", () =>
      send({ type: "update_settings", ruleset: $("lobby-ruleset").value })
    );
    $("lobby-hand-view").addEventListener("change", () =>
      send({ type: "update_settings", handView: $("lobby-hand-view").value })
    );
    $("lobby-show-tips").addEventListener("change", () =>
      send({ type: "update_settings", showTips: $("lobby-show-tips").checked })
    );

    // Result modal actions.
    $("btn-rematch").addEventListener("click", () => send({ type: "rematch" }));
    $("btn-return-lobby").addEventListener("click", () => send({ type: "return_lobby" }));
    $("btn-waiting-rematch").addEventListener("click", () => send({ type: "rematch" }));
    $("btn-waiting-open").addEventListener("click", () => send({ type: "return_lobby" }));
    const openReview = () => {
      $("modal-result").classList.add("hidden");
      setReviewing(true);
      window.scrollTo({ top: 0 });
    };
    $("btn-review").addEventListener("click", openReview);
    $("btn-stats").addEventListener("click", () => {
      if (!room?.stats?.length) return;
      $("modal-stats").classList.remove("hidden"); // first, so the charts know their width
      window.MatchStats.render($("stats-body"), room.stats, gameOf(room.gameId)?.seatColors);
    });
    $("btn-review-close").addEventListener("click", () => {
      setReviewing(false);
      $("modal-result").classList.remove("hidden");
    });
    $("btn-result-home").addEventListener("click", () => send({ type: "leave_room" }));

    // Chat forms.
    [{ prefix: "lobby" }, ...Games.all()].forEach((g) => {
      $(`${g.prefix}-chat-form`).addEventListener("submit", (e) => {
        e.preventDefault();
        const input = $(`${g.prefix}-chat-input`);
        const text = input.value.trim();
        if (!text) return;
        const payload = { type: "chat", text };
        const ch = g.chatChannel && g.chatChannel();
        if (ch) payload.channel = ch;
        send(payload);
        input.value = "";
      });
    });

    // Quick reactions.
    document.querySelectorAll(".react-btn").forEach((btn) => {
      btn.addEventListener("click", () => {
        send({ type: "reaction", emoji: btn.getAttribute("data-emoji") });
      });
    });

    // Open-room list: join or watch with one click; refreshes while on home.
    $("room-list").addEventListener("click", (e) => {
      const btn = e.target.closest("[data-join-code]");
      if (!btn) return;
      send({ type: "join_room", code: btn.dataset.joinCode, nickname: getNickname() });
    });
    $("btn-skip-away").addEventListener("click", skipAway);
    $("btn-refresh-rooms").addEventListener("click", loadRoomList);
    window.addEventListener("popstate", onHistoryNav);
    document.addEventListener("visibilitychange", loadRoomList);
    setInterval(loadRoomList, 5000);

    Games.all().forEach(window.Guide.brief);
    loadCatalog();
    loadRoomList();
    connectWS();
  });
})();
