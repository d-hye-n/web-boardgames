// Main client for Web Boardgames Lounge (WebSocket + Yacht Dice UI).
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
  let lastRollCount = -1;
  let lastTurnWasMine = false;
  let pendingZeroCat = null;
  let timerInterval = null;
  let lastTickSecond = -1;

  // Dice reveal ("one-by-one landing") animation state.
  let rollAnim = null;
  let deferredRollEvents = [];
  const REVEAL_BASE_MS = 150;
  const REVEAL_STEP_MS = 60;

  function isRevealing() {
    return !!rollAnim;
  }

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
    ["home", "lobby", "game", "blind", "splendor", "island"].forEach((v) => {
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
        pendingZeroCat = null;
        lastRollCount = -1;
        lastTurnWasMine = false;
        clearInterval(timerInterval);
        stopRollAnim();
        deferredRollEvents = [];
        setView("home");
        break;
      }
    }
  }

  function handleGameEvent(ev) {
    if (!ev) return;
    // Roll results would spoil the dice reveal: hold them until the dice land.
    if (ev.kind === "roll") {
      window.SoundFX.roll();
      deferredRollEvents.push(ev);
      return;
    }
    applyGameEvent(ev);
  }

  function flushDeferredRollEvents() {
    const list = deferredRollEvents;
    deferredRollEvents = [];
    list.forEach((ev) => applyGameEvent(ev, true));
  }

  function applyGameEvent(ev, afterReveal = false) {
    if (ev.text) {
      ["last-event-bar", "blind-event-bar", "sp-event-bar", "is-event-bar"].forEach((id) => {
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

  function syncHomeOptions() {
    const def = catalog.find((g) => g.id === selectedGameId);
    $("home-ruleset-field").classList.toggle("hidden", selectedGameId !== "yacht");
    $("home-hand-view-field").classList.toggle("hidden", selectedGameId !== "island");
    $("home-max-field").classList.toggle("hidden", !!def && def.minPlayers === def.maxPlayers);
  }

  function currentGameId() {
    return room ? room.gameId : selectedGameId;
  }

  function openRules() {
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
    } else {
      setView("game");
      renderGame();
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

    if (isHost) {
      $("lobby-max-players").value = String(room.maxPlayers);
      $("lobby-turn-timer").value = String(room.turnTimer || 0);
      $("lobby-ruleset").value = room.ruleset || "clubhouse";
      $("lobby-hand-view").value = room.handView || "tracked";
      $("lobby-show-tips").checked = !!room.showTips;
      $("lobby-show-tips").disabled = !!room.tipsLocked;
      $("lobby-tips-note").classList.toggle("hidden", !room.tipsLocked);
      $("btn-add-bot").disabled = room.players.length >= room.maxPlayers;
      const levels = !!catalog.find((g) => g.id === room.gameId)?.botLevels;
      $("lobby-bot-level").classList.toggle("hidden", !levels);
      $("btn-start-game").disabled = room.players.length < room.minPlayers;
    } else if (myMem) {
      const readyBtn = $("btn-toggle-ready");
      readyBtn.textContent = myMem.ready ? "준비 취소" : "준비 완료";
      readyBtn.className = myMem.ready ? "btn btn-secondary btn-lg btn-block" : "btn btn-primary btn-lg btn-block";
    }
  }

  function renderChat() {
    const html = (room?.chat || [])
      .map((m) =>
        m.system
          ? `<div class="chat-msg system">${escapeHTML(m.text)}</div>`
          : `<div class="chat-msg"><span class="chat-author">${escapeHTML(m.name)}</span>${escapeHTML(m.text)}</div>`
      )
      .join("");
    ["lobby-chat-log", "game-chat-log", "blind-chat-log", "sp-chat-log", "is-chat-log"].forEach((id) => {
      const el = $(id);
      if (!el) return;
      el.innerHTML = html;
      el.scrollTop = el.scrollHeight;
    });
  }

  // ==================== GAME RENDERING ====================
  function renderGame() {
    const g = room.game;
    if (!g) return;

    $("game-room-badge").textContent = `방 ${room.code}`;
    $("game-ruleset-badge").textContent = g.rulesetLabel || (g.ruleset === "classic" ? "클래식 룰" : "아소비 51 룰");
    $("game-round-badge").textContent = `R ${g.round} / ${g.totalRounds}`;
    $("spectator-badge").classList.toggle("hidden", !room.isSpectator);

    const curPlayer = g.players.find((p) => p.id === g.currentPlayerId);
    const banner = $("turn-banner");
    const bannerText = $("turn-banner-text");
    if (g.phase === "finished") {
      banner.className = "turn-banner";
      bannerText.textContent = "🎊 게임 종료! 결과를 확인해보세요.";
    } else if (g.isMyTurn) {
      banner.className = "turn-banner my-turn";
      bannerText.textContent = g.hasRolled
        ? "⭐ 내 차례! 주사위를 고정해 다시 굴리거나 점수 칸을 선택하세요."
        : "⭐ 내 차례! 주사위를 굴려주세요.";
      if (!lastTurnWasMine) {
        window.SoundFX.turn();
      }
    } else {
      banner.className = "turn-banner";
      bannerText.textContent = `${curPlayer ? curPlayer.name : "상대"}님의 차례입니다...`;
      pendingZeroCat = null;
    }
    lastTurnWasMine = !!g.isMyTurn;

    // Timer countdown.
    updateTimerBadge();

    // Detect fresh roll -> one-by-one dice reveal.
    if (g.hasRolled && g.rollCount !== lastRollCount) {
      startRollReveal(g);
    } else if (!g.hasRolled && rollAnim) {
      stopRollAnim(); // turn moved on mid-reveal
    }
    lastRollCount = g.rollCount;
    if (!rollAnim && deferredRollEvents.length) flushDeferredRollEvents();

    renderDiceTray(g);
    renderRaceStrip(g);

    // Hint below dice.
    const hint = $("dice-hint");
    if (isRevealing()) {
      hint.textContent = "주사위가 굴러갑니다...";
    } else if (g.phase === "finished") {
      hint.textContent = "모든 라운드가 끝났습니다.";
    } else if (!g.isMyTurn) {
      hint.textContent = "상대가 주사위를 굴리고 점수를 고르는 중입니다.";
    } else if (!g.hasRolled) {
      hint.textContent = "주사위를 굴려 차례를 시작하세요 (Space)";
    } else if (g.rollsLeft > 0) {
      hint.textContent = "원하는 주사위를 클릭(1~5)해 고정 후 다시 굴리거나, 바로 점수 칸을 눌러 확정하세요.";
    } else {
      hint.textContent = "굴리기 기회를 모두 사용했습니다. 오른쪽 점수판에서 칸을 선택하세요!";
    }

    // Roll pips & button.
    const pips = $("roll-pips");
    let pipHTML = "";
    for (let i = 0; i < 3; i++) {
      pipHTML += `<span class="roll-dot ${i < g.rollsLeft ? "active" : ""}"></span>`;
    }
    pips.innerHTML = pipHTML;

    const allHeld = g.hasRolled && g.held.every(Boolean);
    const rollBtn = $("btn-roll");
    rollBtn.disabled = !g.isMyTurn || g.phase === "finished" || g.rollsLeft <= 0 || allHeld || isRevealing();
    rollBtn.textContent = !g.hasRolled
      ? "🎲 주사위 굴리기"
      : g.rollsLeft > 0
      ? `🎲 다시 굴리기 (${g.rollsLeft})`
      : "점수 칸 선택";

    // Live Tip Card.
    const tipCard = $("live-tip-card");
    if (g.isMyTurn && g.tip && room.showTips && !isRevealing()) {
      tipCard.classList.remove("hidden");
      $("tip-badge").textContent = g.tip.badge || "팁";
      $("tip-title").textContent = g.tip.title || "";
      $("tip-detail").textContent = g.tip.detail || "";
      $("tip-bonus-pace").textContent = g.tip.bonusPace || "";
      const applyBtn = $("btn-apply-tip-hold");
      const hasSuggest = Array.isArray(g.tip.suggestHold) && g.tip.suggestHold.length > 0 && g.rollsLeft > 0;
      applyBtn.classList.toggle("hidden", !hasSuggest);
      applyBtn.onclick = () => {
        const holds = [false, false, false, false, false];
        g.tip.suggestHold.forEach((idx) => {
          if (idx >= 0 && idx < 5) holds[idx] = true;
        });
        window.SoundFX.hold(true);
        send({
          type: "game_action",
          action: { type: "set_holds", payload: { held: holds } },
        });
      };
    } else {
      tipCard.classList.add("hidden");
    }

    renderScoreboard(g);

    // Zero confirm banner.
    const zeroBanner = $("pending-zero-banner");
    if (pendingZeroCat && g.isMyTurn && g.potentialScores && g.potentialScores[pendingZeroCat] === 0) {
      const meta = g.categories.find((c) => c.id === pendingZeroCat);
      zeroBanner.classList.remove("hidden");
      $("pending-zero-text").textContent = `${meta ? meta.label : pendingZeroCat} 칸에 0점으로 기록하려면 한 번 더 클릭하세요.`;
    } else {
      pendingZeroCat = null;
      zeroBanner.classList.add("hidden");
    }

    // Result modal.
    if (g.phase === "finished") {
      renderResultModal(g);
    } else {
      $("modal-result").classList.add("hidden");
    }
  }

  // ==================== TENSION: DICE REVEAL ====================
  function randomFace() {
    return 1 + Math.floor(Math.random() * 6);
  }

  function spinTransform() {
    const r = Math.round(Math.random() * 50 - 25);
    const y = Math.round(Math.random() * -10);
    return `rotate(${r}deg) translateY(${y}px)`;
  }

  function startRollReveal(g) {
    stopRollAnim();
    const revealed = g.held.map((h) => !!h);
    const order = [];
    revealed.forEach((r, i) => {
      if (!r) order.push(i);
    });
    if (order.length === 0) return;

    const revealAt = [0, 0, 0, 0, 0];
    order.forEach((idx, k) => {
      revealAt[idx] = REVEAL_BASE_MS + k * REVEAL_STEP_MS;
    });

    rollAnim = {
      start: performance.now(),
      revealAt,
      revealed,
      timer: null,
    };
    rollAnim.timer = setInterval(tickRollAnim, 70);
  }

  function stopRollAnim() {
    if (rollAnim && rollAnim.timer) clearInterval(rollAnim.timer);
    rollAnim = null;
  }

  function tickRollAnim() {
    if (!rollAnim || !room || !room.game) {
      stopRollAnim();
      return;
    }
    const g = room.game;
    const tray = $("dice-tray");
    const t = performance.now() - rollAnim.start;
    let pending = false;

    for (let i = 0; i < 5; i++) {
      if (rollAnim.revealed[i]) continue;
      const btn = tray.querySelector(`[data-die-idx="${i}"]`);
      if (t >= rollAnim.revealAt[i]) {
        rollAnim.revealed[i] = true;
        window.SoundFX.clack();
        if (btn) {
          btn.innerHTML = renderDiePips(g.dice[i]);
          btn.style.transform = "";
          btn.classList.remove("spinning");
          btn.classList.add("landed");
        }
      } else {
        pending = true;
        if (btn) {
          btn.innerHTML = renderDiePips(randomFace());
          btn.style.transform = spinTransform();
        }
      }
    }

    if (!pending) finishRollReveal();
  }

  function finishRollReveal() {
    stopRollAnim();
    flushDeferredRollEvents();
    renderGame();
  }

  function renderDiceTray(g) {
    const suggestSet = new Set(
      g.isMyTurn && g.tip && Array.isArray(g.tip.suggestHold) && !isRevealing() ? g.tip.suggestHold : []
    );
    const tray = $("dice-tray");
    tray.innerHTML = g.dice
      .map((val, i) => {
        const empty = !g.hasRolled || val === 0;
        const held = !!g.held[i];
        const spinning = isRevealing() && !rollAnim.revealed[i];
        const suggested = !empty && g.rollsLeft > 0 && suggestSet.has(i);
        const canClick = g.isMyTurn && g.hasRolled && g.rollsLeft > 0 && !isRevealing();
        const cls = ["die-btn"];
        if (empty) cls.push("empty");
        if (held) cls.push("held");
        if (suggested) cls.push("suggested");
        if (spinning) cls.push("spinning");
        // Held dice still show the tip's verdict: keep it, or release it.
        const hasSuggest = suggestSet.size > 0 && !empty && g.rollsLeft > 0;
        let tagClass = "";
        let tagText = "";
        if (held && suggested) {
          tagClass = "show-held";
          tagText = "고정 · 추천";
        } else if (held && hasSuggest) {
          tagClass = "show-release";
          tagText = "해제 추천";
        } else if (held) {
          tagClass = "show-held";
          tagText = "고정";
        } else if (suggested) {
          tagClass = "show-suggest";
          tagText = "추천";
        }
        const face = spinning ? randomFace() : val;
        return `
          <div class="die-slot">
            <button type="button" class="${cls.join(" ")}" data-die-idx="${i}" ${canClick ? "" : "disabled"} ${spinning ? `style="transform:${spinTransform()}"` : ""} title="${canClick ? `주사위 ${i + 1} 고정/해제 (키보드 ${i + 1})` : ""}">
              ${canClick ? `<span class="die-key">${i + 1}</span>` : ""}
              ${empty ? "?" : renderDiePips(face)}
            </button>
            <span class="die-tag ${tagClass}">${tagText}</span>
          </div>`;
      })
      .join("");

    tray.querySelectorAll("[data-die-idx]").forEach((btn) => {
      btn.addEventListener("click", () => {
        if (!g.isMyTurn || !g.hasRolled || g.rollsLeft <= 0 || isRevealing()) return;
        const idx = Number(btn.getAttribute("data-die-idx"));
        window.SoundFX.hold(!g.held[idx]);
        send({
          type: "game_action",
          action: { type: "toggle_hold", payload: { index: idx } },
        });
      });
    });
  }

  // ==================== TENSION: RACE STRIP ====================
  function renderRaceStrip(g) {
    const strip = $("race-strip");
    if (!strip) return;
    const top = Math.max(1, ...g.players.map((p) => p.total));
    const leaderTotal = Math.max(...g.players.map((p) => p.total));
    const leaders = g.players.filter((p) => p.total === leaderTotal);

    const key = g.players.map((p) => p.id).join("|");
    if (strip.dataset.key !== key) {
      strip.dataset.key = key;
      strip.innerHTML = g.players
        .map(
          (p) => `
        <div class="race-row" data-pid="${escapeHTML(p.id)}">
          <span class="race-name"></span>
          <div class="race-track"><div class="race-fill"></div></div>
          <span class="race-total"></span>
          <span class="race-gap"></span>
        </div>`
        )
        .join("");
    }

    g.players.forEach((p) => {
      const row = strip.querySelector(`[data-pid="${CSS.escape(p.id)}"]`);
      if (!row) return;
      const isLeader = p.total === leaderTotal && leaderTotal > 0;
      const me = p.id === room.myId;
      const active = g.phase === "playing" && p.id === g.currentPlayerId;
      row.classList.toggle("leader", isLeader);
      row.classList.toggle("me", me);
      row.classList.toggle("active", active);

      row.querySelector(".race-name").textContent = `${p.name}${me ? " (나)" : ""}`;
      row.querySelector(".race-fill").style.width = `${Math.round((p.total / top) * 100)}%`;
      row.querySelector(".race-total").textContent = String(p.total);

      const gapEl = row.querySelector(".race-gap");
      const gap = leaderTotal - p.total;
      gapEl.className = "race-gap";
      if (g.players.length < 2) {
        gapEl.textContent = "";
      } else if (gap === 0) {
        gapEl.textContent = leaders.length > 1 ? "동점" : leaderTotal > 0 ? "1위" : "";
      } else {
        gapEl.textContent = `-${gap}`;
      }
    });
  }

  function renderScoreboard(g) {
    const upper = g.categories.filter((c) => c.section === "upper");
    const lower = g.categories.filter((c) => c.section === "lower");
    const bestCat = g.isMyTurn && g.tip && room.showTips ? g.tip.bestCategory : "";

    const headerCols = g.players
      .map((p) => {
        const active = g.phase === "playing" && p.id === g.currentPlayerId;
        const me = p.id === room.myId;
        return `<th class="${active ? "active-col" : ""}">${p.isBot ? "🤖 " : ""}${escapeHTML(p.name)}${me ? " (나)" : ""}</th>`;
      })
      .join("");

    function renderCatRow(cat) {
      const cells = g.players
        .map((p) => {
          const isActiveCol = g.phase === "playing" && p.id === g.currentPlayerId;
          const val = p.scores[cat.id];
          const isLast = g.lastScore && g.lastScore.playerId === p.id && g.lastScore.category === cat.id;

          if (val !== null && val !== undefined) {
            return `<td class="score-cell filled ${val === 0 ? "zero" : ""} ${isActiveCol ? "active-col" : ""} ${isLast ? "last-scored" : ""}">${val}</td>`;
          }

          if (isActiveCol && g.hasRolled && isRevealing()) {
            return `<td class="score-cell active-col"><span class="muted pending-dots">…</span></td>`;
          }

          if (isActiveCol && g.isMyTurn && g.hasRolled && g.potentialScores && cat.id in g.potentialScores) {
            const pot = g.potentialScores[cat.id];
            const isRec = cat.id === bestCat;
            const isConfirming = pendingZeroCat === cat.id && pot === 0;
            const cls = ["score-pick-btn"];
            if (pot === 0) cls.push("zero");
            if (isRec) cls.push("recommended");
            if (isConfirming) cls.push("confirming");
            return `<td class="score-cell active-col">
              <button type="button" class="${cls.join(" ")}" data-score-cat="${escapeHTML(cat.id)}" data-score-val="${pot}" title="${escapeHTML(cat.rule)}">
                ${isConfirming ? "0점 확정" : pot}
                ${isRec && !isConfirming ? `<span class="rec-dot">추천</span>` : ""}
              </button>
            </td>`;
          }

          return `<td class="score-cell ${isActiveCol ? "active-col" : ""}"><span class="muted">-</span></td>`;
        })
        .join("");

      return `
        <tr>
          <td class="cat-col" title="${escapeHTML(cat.rule)}">
            <span class="cat-name">${escapeHTML(cat.label)}</span>
            <span class="cat-rule">${escapeHTML(cat.rule)}</span>
          </td>
          ${cells}
        </tr>`;
    }

    const hasBonus = g.upperBonusTarget > 0;
    const upperSubCells = g.players
      .map((p) => {
        if (!hasBonus) {
          return `<td>${p.upperSubtotal}</td>`;
        }
        const pct = Math.min(100, Math.round((p.upperSubtotal / g.upperBonusTarget) * 100));
        return `<td>
          ${p.upperSubtotal} / ${g.upperBonusTarget}
          <div class="bonus-bar-wrap"><div class="bonus-bar-fill" style="width:${pct}%"></div></div>
        </td>`;
      })
      .join("");

    const bonusCells = g.players
      .map((p) => `<td>${p.upperBonus > 0 ? `🎁 +${p.upperBonus}` : "0"}</td>`)
      .join("");

    const bonusRow = hasBonus
      ? `<tr class="summary-row">
            <td class="cat-col">상단 보너스 (+${g.upperBonusPoints})</td>
            ${bonusCells}
          </tr>`
      : "";

    const totalCells = g.players.map((p) => `<td>${p.total}</td>`).join("");

    const html = `
      <table class="score-table">
        <thead>
          <tr>
            <th class="cat-col">족보</th>
            ${headerCols}
          </tr>
        </thead>
        <tbody>
          ${upper.map(renderCatRow).join("")}
          <tr class="summary-row">
            <td class="cat-col">상단 합계</td>
            ${upperSubCells}
          </tr>
          ${bonusRow}
          ${lower.map(renderCatRow).join("")}
          <tr class="total-row">
            <td class="cat-col">총점</td>
            ${totalCells}
          </tr>
        </tbody>
      </table>`;

    const wrap = $("scoreboard-wrap");
    wrap.innerHTML = html;

    wrap.querySelectorAll("[data-score-cat]").forEach((btn) => {
      btn.addEventListener("click", () => {
        const cat = btn.getAttribute("data-score-cat");
        const val = Number(btn.getAttribute("data-score-val"));
        if (val === 0 && pendingZeroCat !== cat) {
          pendingZeroCat = cat;
          renderGame();
          return;
        }
        pendingZeroCat = null;
        send({
          type: "game_action",
          action: { type: "score", payload: { category: cat } },
        });
      });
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
        const medal = s.rank === 1 ? "🥇" : s.rank === 2 ? "🥈" : s.rank === 3 ? "🥉" : `${s.rank}위`;
        return `
          <div class="standing-row ${s.rank === 1 ? "rank-1" : ""}">
            <span class="standing-rank">${medal}</span>
            <span class="standing-name">${escapeHTML(s.name)}${s.playerId === room.myId ? " (나)" : ""}</span>
            <span class="standing-score">${s.score}점</span>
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
    askConfirm,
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

    // Game controls.
    $("btn-roll").addEventListener("click", () => {
      send({ type: "game_action", action: { type: "roll" } });
    });
    $("btn-cancel-zero").addEventListener("click", () => {
      pendingZeroCat = null;
      renderGame();
    });
    $("btn-rematch").addEventListener("click", () => send({ type: "rematch" }));
    $("btn-result-home").addEventListener("click", () => send({ type: "leave_room" }));

    // Chat forms.
    ["lobby", "game", "blind", "sp", "is"].forEach((prefix) => {
      $(`${prefix}-chat-form`).addEventListener("submit", (e) => {
        e.preventDefault();
        const input = $(`${prefix}-chat-input`);
        const text = input.value.trim();
        if (!text) return;
        send({ type: "chat", text });
        input.value = "";
      });
    });

    // Quick reactions.
    document.querySelectorAll(".react-btn").forEach((btn) => {
      btn.addEventListener("click", () => {
        send({ type: "reaction", emoji: btn.getAttribute("data-emoji") });
      });
    });

    // Keyboard shortcuts (Space = roll, 1-5 = hold dice).
    document.addEventListener("keydown", (e) => {
      if (!room || room.status !== "playing" || room.gameId !== "yacht" || !room.game || !room.game.isMyTurn) return;
      const tag = (e.target && e.target.tagName) || "";
      if (tag === "INPUT" || tag === "TEXTAREA" || tag === "SELECT") return;
      if (!$("modal-tutorial").classList.contains("hidden") || !$("modal-rules").classList.contains("hidden")) return;
      if (confirmResolve) return;
      if (isRevealing()) return;

      if (e.code === "Space") {
        e.preventDefault();
        if (!$("btn-roll").disabled) $("btn-roll").click();
      } else if (e.key >= "1" && e.key <= "5") {
        const idx = Number(e.key) - 1;
        if (room.game.hasRolled && room.game.rollsLeft > 0) {
          window.SoundFX.hold(!room.game.held[idx]);
          send({
            type: "game_action",
            action: { type: "toggle_hold", payload: { index: idx } },
          });
        }
      }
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
