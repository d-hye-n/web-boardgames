// Main client for Web Boardgames Lounge (WebSocket + shared hub/lobby UI).
(function () {
  const NICK_KEY = "wbg_nickname";
  const TOKEN_KEY = "wbg_session_token";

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
  let myToken = sessionStorage.getItem(TOKEN_KEY) || "";
  // A token already in this tab plus ?room= means the page was refreshed while
  // in that room (leaving clears ?room=), so rejoin on the first welcome.
  let resumeRoomCode = myToken ? new URLSearchParams(location.search).get("room") : null;
  let myClientId = "";
  let room = null;
  let catalog = [];
  let selectedGameId = "yacht";
  let timerInterval = null;
  let lastTickSecond = -1;

  // ==================== DOM HELPERS ====================
  const $ = (id) => document.getElementById(id);

  // Folder of the current page ("/" or e.g. "/boardgame/"), so the app also works under a sub-path.
  const basePath = () => location.pathname.replace(/[^/]*$/, "");

  function escapeHTML(str) {
    return String(str ?? "")
      .replaceAll("&", "&amp;")
      .replaceAll("<", "&lt;")
      .replaceAll(">", "&gt;")
      .replaceAll('"', "&quot;")
      .replaceAll("'", "&#39;");
  }

  function showToast(msg, kind = "") {
    const root = $("toast-root");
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

  function spawnReaction(emoji, name) {
    const layer = $("reaction-layer");
    const el = document.createElement("div");
    el.className = "floating-reaction";
    el.style.left = `${15 + Math.random() * 70}%`;
    el.innerHTML = `${escapeHTML(emoji)}<span>${escapeHTML(name)}</span>`;
    layer.appendChild(el);
    setTimeout(() => el.remove(), 2200);
  }

  function setView(name) {
    ["home", "lobby", "game", "blind", "splendor", "island", "tabula"].forEach((v) => {
      $(`view-${v}`).classList.toggle("hidden", v !== name);
    });
    $("btn-leave-room").classList.toggle("hidden", name === "home");
    if (name === "home") setTimeout(loadRoomList, 0); // after `room` is cleared
    if (name !== "game") {
      $("modal-result").classList.add("hidden");
    }
  }

  function updateConnBadge(state) {
    const b = $("conn-badge");
    if (state === "open") {
      b.textContent = "온라인";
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
    const qs = myToken ? `?token=${encodeURIComponent(myToken)}` : "";
    ws = new WebSocket(`${proto}://${location.host}${basePath()}ws${qs}`);

    ws.addEventListener("open", () => {
      updateConnBadge("open");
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
        if (msg.token) {
          myToken = msg.token;
          sessionStorage.setItem(TOKEN_KEY, myToken);
        }
        // Page refreshed inside a room: take the seat back without a click.
        if (!room && resumeRoomCode) {
          send({ type: "join_room", code: resumeRoomCode, nickname: getNickname() });
        }
        resumeRoomCode = null;
        break;
      case "room_state":
        room = msg.room;
        renderRoom();
        break;
      case "event":
        handleGameEvent(msg.event);
        break;
      case "chat":
        if (room) {
          room.chat = room.chat || [];
          room.chat.push(msg.message);
          renderChat();
        }
        break;
      case "reaction":
        spawnReaction(msg.emoji, msg.fromName);
        break;
      case "error":
        showToast(msg.message || "오류가 발생했습니다", "error");
        // Forward onto a room that is gone or full: drop the dead ?room= so
        // the address bar matches the home screen.
        if (!room && history.state && history.state.wbgRoom) {
          const url = new URL(location.href);
          url.searchParams.delete("room");
          history.replaceState({ wbgHome: true }, "", url.toString());
        }
        break;
      case "left_room": {
        room = null;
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
        if (window.YachtUI) window.YachtUI.reset();
        setView("home");
        break;
      }
    }
  }

  function handleGameEvent(ev) {
    if (!ev) return;
    if (window.YachtUI && window.YachtUI.handleEvent(ev)) return;
    applyGameEvent(ev);
  }

  function applyGameEvent(ev, afterReveal = false) {
    if (ev.text) {
      ["last-event-bar", "blind-event-bar", "sp-event-bar", "is-event-bar", "tb-event-bar"].forEach((id) => {
        const bar = $(id);
        if (bar) bar.textContent = ev.text;
      });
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
        // Same rule as the server: watchers hold free seats, no seat = no entry.
        const full = r.players + r.spectators >= r.maxPlayers;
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
          duration: "10~20분",
        },
      ];
    }
    renderCatalog();
    syncHomeOptions();
  }

  // Small drawn badges so each game is recognisable at a glance (original art,
  // not the publishers').
  const GAME_ICONS = {
    yacht: `<rect width="40" height="40" rx="10" fill="#1f7a5a"/>
      <rect x="9" y="9" width="22" height="22" rx="5" fill="#fff"/>
      <g fill="#1f7a5a"><circle cx="14.5" cy="14.5" r="2.4"/><circle cx="25.5" cy="14.5" r="2.4"/>
      <circle cx="20" cy="20" r="2.4"/><circle cx="14.5" cy="25.5" r="2.4"/><circle cx="25.5" cy="25.5" r="2.4"/></g>`,
    blinddice: `<rect width="40" height="40" rx="10" fill="#3d2f66"/>
      <rect x="12" y="23" width="16" height="11" rx="3" fill="#fff"/>
      <circle cx="16.5" cy="29.5" r="1.8" fill="#3d2f66"/><circle cx="23.5" cy="29.5" r="1.8" fill="#3d2f66"/>
      <path d="M9 7h22l-3 19H12z" fill="#9b8cf0"/>
      <text x="20" y="21" text-anchor="middle" font-size="13" font-weight="900" fill="#fff" font-family="sans-serif">?</text>`,
    splendor: `<rect width="40" height="40" rx="10" fill="#173a5e"/>
      <path d="M11 15l5-6h8l5 6-9 17z" fill="#3fd0c2"/>
      <path d="M11 15h18l-9 17z" fill="#22a99c"/>
      <path d="M16 9h8l-2 6h-4z" fill="#a8f4ec"/>
      <circle cx="31" cy="30" r="3.2" fill="#f2c14e"/>`,
    island: `<rect width="40" height="40" rx="10" fill="#2a6f97"/>
      <path d="M20 7l11 6.5v13L20 33 9 26.5v-13z" fill="#e6c24a"/>
      <path d="M20 7l11 6.5L20 20 9 13.5z" fill="#2e7d4f"/>
      <path d="M20 20l11-6.5v13L20 33z" fill="#b65a35"/>
      <path d="M14 24.5v-3.5l3-2.6 3 2.6v3.5z" fill="#fff"/>`,
    tabula: `<rect width="40" height="40" rx="10" fill="#1b1f3b"/>
      <path d="M10 7l7 8h6l7-8 1 13-4.5 7L20 33l-6.5-6L9 20z" fill="#9aa3b5"/>
      <path d="M13 12l3 4-3.5 1z M27 12l-3 4 3.5 1z" fill="#5d667a"/>
      <path d="M15.5 24.5L20 33l4.5-8.5L20 22z" fill="#e4e7ee"/>
      <path d="M13.5 19.5l5 1.6-4.6.9z M26.5 19.5l-5 1.6 4.6.9z" fill="#f6d365"/>
      <circle cx="20" cy="27.2" r="1.6" fill="#1b1f3b"/>`,
  };
  const ICON_UPCOMING = `<rect x="1" y="1" width="38" height="38" rx="9" fill="none" stroke="#b9b2a2" stroke-width="2" stroke-dasharray="4 3"/>
      <path d="M20 13v14M13 20h14" stroke="#b9b2a2" stroke-width="3" stroke-linecap="round"/>`;

  function gameIcon(id, cls = "game-icon") {
    const body = GAME_ICONS[id] || (id ? GAME_ICONS.yacht : ICON_UPCOMING);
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
            <span class="badge badge-ready">${g.minPlayers === g.maxPlayers ? g.minPlayers : `${g.minPlayers}~${g.maxPlayers}`}인</span>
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

  function syncHomeOptions() {
    const def = catalog.find((g) => g.id === selectedGameId);
    const isTabula = selectedGameId === "tabula";
    $("home-ruleset-field").classList.toggle("hidden", selectedGameId !== "yacht");
    $("home-hand-view-field").classList.toggle("hidden", selectedGameId !== "island");
    $("home-max-field").classList.toggle("hidden", !!def && def.minPlayers === def.maxPlayers);
    $("select-turn-timer").closest(".field").classList.toggle("hidden", isTabula);
    $("check-show-tips").closest(".switch-row").classList.toggle("hidden", isTabula);
    if (def) {
      populateMaxPlayers($("select-max-players"), def, isTabula ? 8 : Math.min(4, def.maxPlayers));
    }
  }

  function currentGameId() {
    return room ? room.gameId : selectedGameId;
  }

  function openRules() {
    if (currentGameId() === "tabula") {
      window.TabulaUI.openRules();
      return;
    }
    const id =
      currentGameId() === "blinddice"
        ? "modal-rules-blind"
        : currentGameId() === "splendor"
        ? "modal-rules-splendor"
        : currentGameId() === "island"
        ? "modal-rules-island"
        : "modal-rules";
    $(id).classList.remove("hidden");
  }

  function openTutorial() {
    if (currentGameId() === "blinddice") window.BlindDiceUI.openTutorial();
    else if (currentGameId() === "splendor") window.SplendorUI.openTutorial();
    else if (currentGameId() === "island") window.IslandUI.openTutorial();
    else if (currentGameId() === "tabula") window.TabulaUI.openTutorial();
    else window.Tutorial.open();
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

  // Leaving mid-match costs the seat, so ask first; leaving a lobby or
  // stopping watching does not.
  async function leaveRoom({ always = false } = {}) {
    if (!room) return;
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

  function getNickname() {
    const val = $("input-nickname").value.trim();
    const nick = val || "플레이어";
    localStorage.setItem(NICK_KEY, nick);
    return nick;
  }

  // ==================== ROOM RENDERING ====================
  function renderRoom() {
    if (!room) {
      setView("home");
      return;
    }
    // The room gets its own history entry (?room=CODE) on top of a home entry,
    // so the browser's Back button leaves the room instead of the site, and a
    // refresh keeps the room code. A reload keeps history.state, so it does not
    // stack a second entry.
    if (!(history.state && history.state.wbgRoom === room.code)) {
      const home = new URL(location.href);
      home.searchParams.delete("room");
      history.replaceState({ wbgHome: true }, "", home.toString());
      history.pushState({ wbgRoom: room.code }, "", roomURL(room.code));
    }

    if (room.status === "lobby") {
      setView("lobby");
      renderLobby();
    } else if (room.gameId === "blinddice") {
      setView("blind");
      window.BlindDiceUI.render(room);
    } else if (room.gameId === "splendor") {
      setView("splendor");
      window.SplendorUI.render(room);
    } else if (room.gameId === "island") {
      setView("island");
      window.IslandUI.render(room);
    } else if (room.gameId === "tabula") {
      setView("tabula");
      window.TabulaUI.render(room);
    } else {
      setView("game");
      window.YachtUI.render(room);
    }
    renderChat();
  }

  function renderLobby() {
    $("lobby-game-name").textContent = room.gameName || "요트 다이스";
    const isYacht = room.gameId === "yacht";
    $("lobby-ruleset-badge").textContent = room.ruleset === "classic" ? "클래식 룰" : "아소비 51 룰";
    $("lobby-ruleset-badge").classList.toggle("hidden", !isYacht);
    $("lobby-ruleset-field").classList.toggle("hidden", !isYacht);
    $("lobby-hand-view-field").classList.toggle("hidden", room.gameId !== "island");
    $("lobby-max-field").classList.toggle("hidden", room.minPlayers === room.maxPlayers);
    $("lobby-room-code").textContent = room.code;
    $("lobby-player-count").textContent = `${room.players.length} / ${room.maxPlayers}`;

    const isHost = room.hostId === room.myId;
    const myMem = room.players.find((p) => p.id === room.myId);

    $("lobby-players").innerHTML = room.players
      .map((p) => {
        const cls = ["player-item"];
        if (p.id === room.myId) cls.push("me");
        if (!p.connected && !p.isBot) cls.push("offline");
        const badges = [];
        if (p.isHost) badges.push(`<span class="badge badge-host">방장</span>`);
        if (p.isBot) badges.push(`<span class="badge badge-bot">AI 봇${p.botLevel === "hard" ? " · 어려움" : p.botLevel === "easy" ? " · 쉬움" : ""}</span>`);
        if (!p.connected && !p.isBot) badges.push(`<span class="badge badge-off">연결 끊김</span>`);
        else if (p.ready || p.isHost || p.isBot) badges.push(`<span class="badge badge-ready">준비 완료</span>`);
        else badges.push(`<span class="badge badge-wait">대기 중</span>`);

        let actionBtn = "";
        if (isHost && p.isBot) {
          actionBtn = `<button class="btn btn-xs btn-ghost-dark" data-remove-bot="${escapeHTML(p.id)}" type="button">제거</button>`;
        } else if (isHost && !p.isHost && p.id !== room.myId) {
          actionBtn = `<button class="btn btn-xs btn-ghost-dark" data-kick="${escapeHTML(p.id)}" type="button">내보내기</button>`;
        }

        return `
          <div class="${cls.join(" ")}">
            <div>
              <div class="player-name">${p.isBot ? "🤖" : "👤"} ${escapeHTML(p.name)}${p.id === room.myId ? " (나)" : ""}</div>
              <div class="player-badges">${badges.join("")}</div>
            </div>
            ${actionBtn}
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
    if (room.spectators && room.spectators.length > 0) {
      specWrap.classList.remove("hidden");
      $("lobby-spectators").innerHTML = room.spectators
        .map((s) => `<span class="badge badge-wait">👀 ${escapeHTML(s.name)}</span>`)
        .join("");
    } else {
      specWrap.classList.add("hidden");
    }

    $("host-controls").classList.toggle("hidden", !isHost);
    $("guest-controls").classList.toggle("hidden", isHost || room.isSpectator);

    const def = catalog.find((g) => g.id === room.gameId);
    if (window.TabulaUI) window.TabulaUI.renderLobby(room);
    const isTabula = room.gameId === "tabula";
    $("lobby-turn-timer").closest(".field").classList.toggle("hidden", isTabula);
    $("lobby-show-tips").closest(".switch-row").classList.toggle("hidden", isTabula);
    $("btn-add-bot").classList.toggle("hidden", !!def && !def.supportsBot);

    if (isHost) {
      populateMaxPlayers($("lobby-max-players"), def || { minPlayers: room.minPlayers, maxPlayers: room.maxPlayers }, room.maxPlayers);
      $("lobby-turn-timer").value = String(room.turnTimer || 0);
      $("lobby-ruleset").value = room.ruleset || "clubhouse";
      $("lobby-hand-view").value = room.handView || "tracked";
      $("lobby-show-tips").checked = !!room.showTips;
      $("lobby-show-tips").disabled = !!room.tipsLocked;
      $("lobby-tips-note").classList.toggle("hidden", !room.tipsLocked || isTabula);
      $("btn-add-bot").disabled = room.players.length >= room.maxPlayers;
      const levels = !!def?.botLevels;
      $("lobby-bot-level").classList.toggle("hidden", !levels);
      $("btn-start-game").disabled = room.players.length < room.minPlayers;
    } else if (myMem) {
      const readyBtn = $("btn-toggle-ready");
      readyBtn.textContent = myMem.ready ? "준비 취소" : "준비 완료";
      readyBtn.className = myMem.ready ? "btn btn-secondary btn-lg btn-block" : "btn btn-primary btn-lg btn-block";
    }
  }

  const CHAN_LABEL = { wolf: "늑대", lovers: "연인", ghost: "유령" };

  function renderChat() {
    const html = (room?.chat || [])
      .map((m) => {
        if (m.system) return `<div class="chat-msg system">${escapeHTML(m.text)}</div>`;
        const ch = m.channel && m.channel !== "public" ? m.channel : "";
        const tag = ch ? `<span class="chat-chan-tag">${CHAN_LABEL[ch] || ch}</span>` : "";
        return `<div class="chat-msg${ch ? ` ch-${ch}` : ""}">${tag}<span class="chat-author">${escapeHTML(m.name)}</span>${escapeHTML(m.text)}</div>`;
      })
      .join("");
    ["lobby-chat-log", "game-chat-log", "blind-chat-log", "sp-chat-log", "is-chat-log", "tb-chat-log"].forEach((id) => {
      const el = $(id);
      if (!el) return;
      el.innerHTML = html;
      el.scrollTop = el.scrollHeight;
    });
  }

  function renderResultModal(g) {
    const standings = g.standings || [];
    const winner = standings[0];
    const tie = standings.length > 1 && standings[1].rank === 1;
    $("result-title").textContent = tie ? "무승부!" : winner ? `🏆 ${winner.name}님 승리!` : "게임 종료!";
    $("result-subtitle").textContent = winner ? (tie ? `${winner.score}점 동점` : `최고 점수 ${winner.score}점`) : "";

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

    const isHost = room.hostId === room.myId;
    $("btn-rematch").classList.toggle("hidden", !isHost);
    $("result-guest-note").classList.toggle("hidden", isHost);
    $("modal-result").classList.remove("hidden");
  }

  function updateTimerBadge() {
    clearInterval(timerInterval);
    const timerId =
      room && room.gameId === "blinddice"
        ? "blind-timer-badge"
        : room && room.gameId === "splendor"
        ? "sp-timer-badge"
        : room && room.gameId === "island"
        ? "is-timer-badge"
        : room && room.gameId === "tabula"
        ? "tb-timer-badge"
        : "game-timer-badge";
    const badge = $(timerId);
    if (!room || room.status !== "playing" || !room.turnDeadline) {
      badge.classList.add("hidden");
      return;
    }
    const tick = () => {
      if (!room || !room.turnDeadline) {
        clearInterval(timerInterval);
        return;
      }
      const left = Math.max(0, Math.ceil((room.turnDeadline - Date.now()) / 1000));
      badge.textContent = `⏱ ${left}초`;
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

  function copyInviteLink() {
    if (!room) return;
    const link = `${location.origin}${basePath()}?room=${room.code}`;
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
    applyGameEvent,
    askConfirm,
    isConfirmOpen: () => !!confirmResolve,
    get room() {
      return room;
    },
  };

  // ==================== WIRE EVENTS ====================
  document.addEventListener("DOMContentLoaded", () => {
    // Showcase dice pips.
    document.querySelectorAll("[data-showcase-face]").forEach((el) => {
      const face = Number(el.getAttribute("data-showcase-face"));
      el.innerHTML = renderDiePips(face);
    });

    // Restore nickname & sound state.
    const savedNick = localStorage.getItem(NICK_KEY);
    if (savedNick) $("input-nickname").value = savedNick;
    $("btn-toggle-sound").textContent = window.SoundFX.isEnabled() ? "🔊 소리" : "🔇 음소거";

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
      if (e.key === "Escape" && confirmResolve) closeConfirm(false);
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

    // Topbar modals & controls.
    $("btn-open-rules").addEventListener("click", openRules);
    $("btn-hero-rules").addEventListener("click", openRules);
    $("btn-open-tutorial").addEventListener("click", openTutorial);
    $("btn-hero-tutorial").addEventListener("click", openTutorial);
    $("btn-toggle-sound").addEventListener("click", () => {
      const on = window.SoundFX.toggle();
      $("btn-toggle-sound").textContent = on ? "🔊 소리" : "🔇 음소거";
    });
    $("btn-leave-room").addEventListener("click", () => leaveRoom());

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
      });
    });

    // Lobby controls.
    $("btn-copy-invite").addEventListener("click", copyInviteLink);
    $("btn-copy-invite-game").addEventListener("click", copyInviteLink);
    $("btn-copy-invite-blind").addEventListener("click", copyInviteLink);
    $("btn-copy-invite-sp").addEventListener("click", copyInviteLink);
    $("btn-copy-invite-is").addEventListener("click", copyInviteLink);
    $("btn-copy-invite-tb").addEventListener("click", copyInviteLink);
    $("btn-toggle-ready").addEventListener("click", () => send({ type: "toggle_ready" }));
    $("btn-add-bot").addEventListener("click", () => {
      const sel = $("lobby-bot-level");
      send({ type: "add_bot", botLevel: sel.classList.contains("hidden") ? "" : sel.value });
    });
    $("btn-start-game").addEventListener("click", () => send({ type: "start_game" }));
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
    $("btn-result-home").addEventListener("click", () => send({ type: "leave_room" }));

    // Chat forms.
    ["lobby", "game", "blind", "sp", "is", "tb"].forEach((prefix) => {
      $(`${prefix}-chat-form`).addEventListener("submit", (e) => {
        e.preventDefault();
        const input = $(`${prefix}-chat-input`);
        const text = input.value.trim();
        if (!text) return;
        const payload = { type: "chat", text };
        if (prefix === "tb" && window.TabulaUI) {
          const ch = window.TabulaUI.activeChatChannel();
          if (ch) payload.channel = ch;
        }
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
    $("btn-refresh-rooms").addEventListener("click", loadRoomList);
    window.addEventListener("popstate", onHistoryNav);
    document.addEventListener("visibilitychange", loadRoomList);
    setInterval(loadRoomList, 5000);

    loadCatalog();
    loadRoomList();
    connectWS();
  });
})();
