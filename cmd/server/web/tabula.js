// 늑대인간 마을 (Tabula) lobby role toggles & table UI.
(function () {
  const $ = (id) => document.getElementById(id);
  const W = () => window.WBG;
  const esc = (s) => W().escapeHTML(s);
  const sendAction = (type, payload) => W().send({ type: "game_action", action: { type, payload: payload || {} } });

  const PHASE_LABEL = {
    night: "🌙 밤",
    witch: "🌘 새벽",
    hunter: "🏹 사냥꾼 복수 사격",
    day: "☀️ 낮 토론",
    nominate: "⚖️ 1차 지목",
    defense: "🗣️ 최후 변론",
    vote: "🗳️ 투표",
    done: "🏁 게임 종료",
  };

  // Fallback role catalog matching internal/game/tabula/roles.go for lobby rendering.
  const ROLE_CATALOG = [
    { id: "wolf", name: "늑대인간", icon: "🐺", team: "wolf", count: 1, toggleable: false, desc: "밤마다 늑대 채팅으로 상의해 1명을 습격" },
    { id: "stealth_wolf", name: "은신 늑대", icon: "🕶️", team: "wolf", count: 1, toggleable: true, desc: "예언자·영매 조사에 시민으로 보이는 늑대" },
    { id: "shaman_wolf", name: "주술 늑대", icon: "🔮", team: "wolf", count: 1, toggleable: true, desc: "밤마다 생존자 1명의 정확한 직업을 확인" },
    { id: "minion", name: "광인", icon: "🤡", team: "wolf", count: 1, toggleable: true, desc: "늑대 팀 승리 시 승리, 서로 누군지 모름" },
    { id: "seer", name: "예언자", icon: "🌙", team: "village", count: 1, toggleable: true, desc: "매일 밤 1명이 늑대인지 확인 (햄스터 조사 시 사망)" },
    { id: "medium", name: "영매", icon: "🕯️", team: "village", count: 1, toggleable: true, desc: "전날 낮 처형자가 늑대였는지 확인" },
    { id: "bodyguard", name: "보디가드", icon: "🛡️", team: "village", count: 1, toggleable: true, desc: "1명을 늑대 습격에서 보호 (본인·연속 불가)" },
    { id: "mason", name: "프리메이슨 (2명)", icon: "🤝", team: "village", count: 2, toggleable: true, desc: "첫날 밤 서로가 확실한 시민임을 확인" },
    { id: "owl", name: "부엉이", icon: "🦉", team: "village", count: 1, toggleable: true, desc: "1명을 다음 날 결선 후보에 강제 포함 (단순 투표에선 1표 추가)" },
    { id: "witch", name: "마녀", icon: "🧪", team: "village", count: 1, toggleable: true, desc: "회복약 1회 + 독약 1회" },
    { id: "hunter", name: "사냥꾼", icon: "🏹", team: "village", count: 1, toggleable: true, desc: "죽을 때 1명을 지정해 동반 탈락" },
    { id: "cupid", name: "큐피드", icon: "💘", team: "village", count: 1, toggleable: true, desc: "첫날 밤 2명을 연인으로 연결" },
    { id: "elder", name: "장로", icon: "🧓", team: "village", count: 1, toggleable: true, desc: "늑대 습격을 1회 버팀" },
    { id: "mytho", name: "신화광", icon: "🎭", team: "village", count: 1, toggleable: true, desc: "둘째 날 밤 1명의 직업을 복사" },
    { id: "villager", name: "마을주민", icon: "🧑", team: "village", count: 1, toggleable: false, desc: "남은 자리에 자동 배정" },
    { id: "hamster", name: "햄스터인간", icon: "🐹", team: "solo", count: 1, toggleable: true, desc: "습격 면역·조사 시 사망, 끝까지 생존 시 단독 승리" },
    { id: "tanner", name: "무두장이", icon: "🪢", team: "solo", count: 1, toggleable: true, desc: "낮 투표로 처형되면 즉시 단독 승리" },
  ];

  let activeChannel = "";
  let cupidPick = [];
  let witchPoisonPick = -1;
  let lastPhaseKey = "";

  function defaultOpts() {
    return {
      wolfCount: 2,
      roles: { minion: true, seer: true, medium: true, bodyguard: true },
      revealOnDeath: false,
      firstNightAttack: false,
      seerFirstNight: true,
      voteMode: "runoff",
      dayTimer: 180,
      nightTimer: 45,
      voteTimer: 45,
    };
  }

  function currentOpts(room) {
    const base = defaultOpts();
    const o = room.gameOptions || {};
    return {
      ...base,
      ...o,
      roles: { ...(o.roles || base.roles) },
    };
  }

  function countRoles(opts) {
    let extraWolves = 0;
    if (opts.roles.stealth_wolf) extraWolves++;
    if (opts.roles.shaman_wolf) extraWolves++;
    let baseWolves = Math.max(0, (opts.wolfCount || 1) - extraWolves);
    if (extraWolves === 0 && baseWolves < 1) baseWolves = 1;
    const wolves = extraWolves + baseWolves;
    let total = wolves;
    ROLE_CATALOG.forEach((r) => {
      if (r.toggleable && r.id !== "stealth_wolf" && r.id !== "shaman_wolf" && opts.roles[r.id]) {
        total += r.count || 1;
      }
    });
    return { wolves, total };
  }

  function presetFor(n) {
    const roles = {};
    let wolfCount = n >= 12 ? 3 : n >= 7 ? 2 : 1;
    roles.seer = true;
    if (n >= 6) roles.bodyguard = true;
    if (n >= 7) roles.medium = true;
    if (n >= 8) roles.minion = true;
    if (n >= 9) roles.mason = true;
    if (n >= 10) roles.hamster = true;
    if (n >= 11) roles.witch = true;
    if (n >= 12) roles.hunter = true;
    if (n >= 13) roles.stealth_wolf = true;
    if (n >= 14) roles.owl = true;
    return { wolfCount, roles };
  }

  function sendOpts(opts) {
    W().send({ type: "update_settings", gameOptions: opts });
  }

  function renderLobby(room) {
    const wrap = $("lobby-tabula-options");
    if (!wrap) return;
    const show = room.gameId === "tabula";
    wrap.classList.toggle("hidden", !show);
    if (!show) return;

    const isHost = room.hostId === room.myId;
    const opts = currentOpts(room);
    const playerCount = Math.max(room.players.length, room.minPlayers || 5);
    const { wolves, total } = countRoles(opts);
    const villagers = playerCount - total;
    const bad = wolves * 2 >= playerCount || total > playerCount;

    const renderGroup = (team, label) => {
      const list = ROLE_CATALOG.filter((r) => r.team === team && r.toggleable);
      return `
        <div class="tabula-team-label">${label}</div>
        <div class="tabula-role-grid">
          ${list
            .map((r) => {
              const on = !!opts.roles[r.id];
              return `<button type="button" class="tb-role-toggle team-${team} ${on ? "on" : ""}"
                data-tb-role="${r.id}" ${isHost ? "" : "disabled"} title="${esc(r.desc)}">
                <span>${r.icon}</span><span>${esc(r.name)}</span>
                <span class="tb-check">${on ? "ON" : "OFF"}</span>
              </button>`;
            })
            .join("")}
        </div>`;
    };

    wrap.innerHTML = `
      <div class="tabula-lobby-head">
        <strong>🐺 늑대인간 마을 직업·규칙 설정</strong>
        <div style="display:flex;gap:6px;align-items:center;flex-wrap:wrap">
          <span class="tabula-balance ${bad ? "bad" : ""}">
            늑대 ${wolves}명 · 특수합 ${total}/${playerCount} · 마을주민 ${villagers >= 0 ? villagers : 0}명
          </span>
          ${isHost ? `<button type="button" class="btn btn-xs btn-secondary" id="tb-preset-btn">추천 조합</button>` : ""}
        </div>
      </div>
      ${renderGroup("wolf", "늑대 진영 (추가)")}
      ${renderGroup("village", "마을 진영")}
      ${renderGroup("solo", "단독 진영")}
      <div class="tabula-rule-grid">
        <label>총 늑대 수
          <select id="tb-wolf-count" ${isHost ? "" : "disabled"}>
            ${[1, 2, 3, 4].map((v) => `<option value="${v}" ${opts.wolfCount === v ? "selected" : ""}>${v}명</option>`).join("")}
          </select>
        </label>
        <label>투표 방식
          <select id="tb-vote-mode" ${isHost ? "" : "disabled"}>
            <option value="runoff" ${opts.voteMode === "runoff" ? "selected" : ""}>결선 2단계 (원작)</option>
            <option value="simple" ${opts.voteMode === "simple" ? "selected" : ""}>단순 1단계</option>
          </select>
        </label>
        <label>낮 토론 시간
          <select id="tb-day-timer" ${isHost ? "" : "disabled"}>
            ${[60, 120, 180, 240, 300].map((v) => `<option value="${v}" ${opts.dayTimer === v ? "selected" : ""}>${v}초</option>`).join("")}
          </select>
        </label>
        <label>밤 시간
          <select id="tb-night-timer" ${isHost ? "" : "disabled"}>
            ${[20, 30, 45, 60, 90].map((v) => `<option value="${v}" ${opts.nightTimer === v ? "selected" : ""}>${v}초</option>`).join("")}
          </select>
        </label>
        <label>투표 시간
          <select id="tb-vote-timer" ${isHost ? "" : "disabled"}>
            ${[20, 30, 45, 60].map((v) => `<option value="${v}" ${opts.voteTimer === v ? "selected" : ""}>${v}초</option>`).join("")}
          </select>
        </label>
      </div>
      <div class="tabula-rule-checks">
        <label><input type="checkbox" id="tb-reveal" ${opts.revealOnDeath ? "checked" : ""} ${isHost ? "" : "disabled"} /> 사망 시 직업 공개</label>
        <label><input type="checkbox" id="tb-first-attack" ${opts.firstNightAttack ? "checked" : ""} ${isHost ? "" : "disabled"} /> 첫날 밤 늑대 습격</label>
        <label><input type="checkbox" id="tb-seer-first" ${opts.seerFirstNight ? "checked" : ""} ${isHost ? "" : "disabled"} /> 첫날 밤 예언자 조사</label>
      </div>`;

    if (!isHost) return;
    wrap.querySelectorAll("[data-tb-role]").forEach((btn) => {
      btn.addEventListener("click", () => {
        const id = btn.getAttribute("data-tb-role");
        opts.roles[id] = !opts.roles[id];
        sendOpts(opts);
      });
    });
    const presetBtn = $("tb-preset-btn");
    if (presetBtn) {
      presetBtn.addEventListener("click", () => {
        const p = presetFor(playerCount);
        opts.wolfCount = p.wolfCount;
        opts.roles = p.roles;
        sendOpts(opts);
      });
    }
    $("tb-wolf-count").addEventListener("change", (e) => {
      opts.wolfCount = Number(e.target.value);
      sendOpts(opts);
    });
    $("tb-vote-mode").addEventListener("change", (e) => {
      opts.voteMode = e.target.value;
      sendOpts(opts);
    });
    $("tb-day-timer").addEventListener("change", (e) => {
      opts.dayTimer = Number(e.target.value);
      sendOpts(opts);
    });
    $("tb-night-timer").addEventListener("change", (e) => {
      opts.nightTimer = Number(e.target.value);
      sendOpts(opts);
    });
    $("tb-vote-timer").addEventListener("change", (e) => {
      opts.voteTimer = Number(e.target.value);
      sendOpts(opts);
    });
    $("tb-reveal").addEventListener("change", (e) => {
      opts.revealOnDeath = e.target.checked;
      sendOpts(opts);
    });
    $("tb-first-attack").addEventListener("change", (e) => {
      opts.firstNightAttack = e.target.checked;
      sendOpts(opts);
    });
    $("tb-seer-first").addEventListener("change", (e) => {
      opts.seerFirstNight = e.target.checked;
      sendOpts(opts);
    });
  }

  function render(room) {
    const g = room.game;
    if (!g) return;

    const pk = `${g.phase}:${g.day}`;
    if (pk !== lastPhaseKey) {
      lastPhaseKey = pk;
      cupidPick = [];
      witchPoisonPick = -1;
    }

    $("tb-room-badge").textContent = `방 ${room.code}`;
    $("tb-phase-badge").textContent = `${PHASE_LABEL[g.phase] || g.phase} · ${g.day}일차`;
    $("tb-spectator-badge").classList.toggle("hidden", !g.isSpectator);
    const felt = $("tb-table-felt");
    const isDay = g.phase === "day" || g.phase === "nominate" || g.phase === "defense" || g.phase === "vote";
    felt.classList.toggle("is-day", isDay);

    const banner = $("tb-banner");
    const btext = $("tb-banner-text");
    if (g.finished) {
      banner.className = "turn-banner my-turn";
      btext.textContent = g.winReason || "게임 종료!";
    } else if (g.isSpectator) {
      banner.className = "turn-banner";
      btext.textContent = "관전 중 — 공개 정보만 보이며, 유령(관전) 채팅만 사용할 수 있습니다.";
    } else if (!g.myAlive) {
      banner.className = "turn-banner";
      btext.textContent = "사망했습니다 — 유령 채팅으로 대화할 수 있습니다. (생존자에게 안 보임)";
    } else if (g.prompts && g.prompts.length > 0) {
      banner.className = "turn-banner my-turn";
      btext.textContent = `${PHASE_LABEL[g.phase] || ""} — 아래 행동을 선택하세요.`;
    } else {
      banner.className = "turn-banner";
      btext.textContent = `${PHASE_LABEL[g.phase] || ""} 진행 중...`;
    }

    W().updateTimerBadge();

    // My role card (hidden for spectators during play).
    const roleBox = $("tb-my-role");
    if (g.myRole) {
      roleBox.classList.remove("hidden");
      const teamLabel = g.myRole.team === "wolf" ? "늑대 진영" : g.myRole.team === "solo" ? "단독 진영" : "마을 진영";
      const extras = [];
      if (g.wolfTeamNames && g.wolfTeamNames.length > 1) extras.push(`동료 늑대: ${g.wolfTeamNames.join(", ")}`);
      if (g.myLoverName) extras.push(`💘 연인: ${g.myLoverName}`);
      if (g.myRole.id === "witch") {
        extras.push(`회복약: ${g.witchHealLeft ? "보유" : "사용됨"} · 독약: ${g.witchPoisLeft ? "보유" : "사용됨"}`);
      }
      roleBox.className = `tb-role-card team-${g.myRole.team}`;
      roleBox.innerHTML = `
        <div class="tb-role-icon">${g.myRole.icon}</div>
        <div>
          <div class="tb-role-title">${esc(g.myRole.name)} <span class="badge ${g.myRole.team === "wolf" ? "badge-host" : "badge-ready"}">${teamLabel}</span></div>
          <div class="tb-role-desc">${esc(g.myRole.desc)}</div>
          ${extras.length ? `<div class="tb-role-extra">${esc(extras.join(" · "))}</div>` : ""}
        </div>`;
    } else {
      roleBox.classList.add("hidden");
    }

    // Players grid.
    const nameOf = (s) => (g.players[s] ? g.players[s].name : "?");
    $("tb-players").innerHTML = g.players
      .map((p) => {
        const cls = ["tb-seat"];
        if (p.seat === g.mySeat) cls.push("me");
        if (!p.alive) cls.push("dead");
        if (p.isCandidate) cls.push("candidate");
        if (p.winner) cls.push("winner");
        const tags = [];
        if (p.isCandidate) tags.push("후보");
        if (g.owlMarked === p.seat) tags.push("🦉");
        if (!p.alive) tags.push(`${p.deathDay}일 사망`);
        const roleTag = p.roleName ? `${p.roleIcon || ""} ${p.roleName}` : "";
        return `
          <div class="${cls.join(" ")}">
            <div class="tb-seat-top">
              <span>${esc(p.name)}${p.seat === g.mySeat ? " (나)" : ""}</span>
              <span>${p.alive ? "🟢" : "💀"}</span>
            </div>
            <div class="tb-seat-meta">${esc([roleTag, ...tags].filter(Boolean).join(" · ") || "생존")}</div>
          </div>`;
      })
      .join("");

    // Action panel.
    const actEl = $("tb-actions");
    const blocks = [];
    if (!g.finished && (g.phase === "day" || g.phase === "defense") && g.myAlive) {
      blocks.push(`
        <div class="tb-prompt">
          <div class="tb-prompt-title">조기 투표 진행 (${g.skipCount}/${g.skipNeed}명 동의)</div>
          <button type="button" class="tb-target-btn ${g.skipMine ? "chosen" : ""}" id="tb-btn-skip">
            ${g.skipMine ? "✅ 동의 취소" : "⏭ 투표로 넘어가기"}
          </button>
        </div>`);
    }
    (g.prompts || []).forEach((pr, idx) => {
      if (pr.kind === "cupid") {
        blocks.push(`
          <div class="tb-prompt">
            <div class="tb-prompt-title">${esc(pr.label)} (${cupidPick.length}/2)</div>
            <div class="tb-target-btns">
              ${pr.targets
                .map(
                  (t) => `<button type="button" class="tb-target-btn ${cupidPick.includes(t) ? "chosen" : ""}" data-cupid="${t}">${esc(nameOf(t))}</button>`
                )
                .join("")}
              <button type="button" class="btn btn-sm btn-primary" id="tb-cupid-ok" ${cupidPick.length !== 2 ? "disabled" : ""}>연결</button>
            </div>
          </div>`);
      } else if (pr.kind === "witch") {
        blocks.push(`
          <div class="tb-prompt">
            <div class="tb-prompt-title">${esc(pr.label)}${g.witchVictim ? ` — 오늘 밤 습격 대상: ${esc(g.witchVictim)}` : ""}</div>
            <div class="tb-target-btns">
              ${g.witchHealLeft && g.witchVictim ? `<button type="button" class="btn btn-sm btn-primary" id="tb-witch-heal">💚 회복약으로 구출</button>` : ""}
              ${
                g.witchPoisLeft
                  ? pr.targets
                      .map(
                        (t) => `<button type="button" class="tb-target-btn ${witchPoisonPick === t ? "danger" : ""}" data-witch-poison="${t}">☠ ${esc(nameOf(t))}</button>`
                      )
                      .join("")
                  : ""
              }
              <button type="button" class="btn btn-sm btn-secondary" id="tb-witch-pass">넘기기</button>
            </div>
          </div>`);
      } else {
        const chosen = pr.chosen || [];
        const packNote =
          pr.kind === "wolf" && g.wolfPicks && g.wolfPicks.length
            ? `<div class="tb-prompt-note">무리의 선택: ${esc(g.wolfPicks.map((w) => `${w.name} → ${nameOf(w.target)}`).join(", "))}</div>`
            : "";
        blocks.push(`
          <div class="tb-prompt">
            <div class="tb-prompt-title">${esc(pr.label)}</div>
            ${packNote}
            <div class="tb-target-btns">
              ${pr.targets
                .map(
                  (t) => `<button type="button" class="tb-target-btn ${chosen.includes(t) ? "chosen" : ""}" data-act-idx="${idx}" data-act-kind="${pr.kind}" data-act-target="${t}">${esc(nameOf(t))}</button>`
                )
                .join("")}
              ${pr.kind === "vote" ? `<button type="button" class="tb-target-btn ${chosen.includes(-1) ? "chosen" : ""}" data-act-kind="vote" data-act-target="-1">기권</button>` : ""}
            </div>
          </div>`);
      }
    });
    if (blocks.length > 0) {
      actEl.classList.remove("hidden");
      actEl.innerHTML = blocks.join("");
      const skipBtn = $("tb-btn-skip");
      if (skipBtn) skipBtn.addEventListener("click", () => sendAction("skip_vote"));
      actEl.querySelectorAll("[data-act-target]").forEach((btn) => {
        btn.addEventListener("click", () => {
          const kind = btn.getAttribute("data-act-kind");
          const target = Number(btn.getAttribute("data-act-target"));
          if (kind === "hunter") sendAction("hunter_shoot", { target });
          else if (kind === "nominate") sendAction("nominate", { target });
          else if (kind === "vote") sendAction("vote", { target });
          else sendAction("night_target", { kind, target });
        });
      });
      actEl.querySelectorAll("[data-cupid]").forEach((btn) => {
        btn.addEventListener("click", () => {
          const t = Number(btn.getAttribute("data-cupid"));
          if (cupidPick.includes(t)) cupidPick = cupidPick.filter((x) => x !== t);
          else if (cupidPick.length < 2) cupidPick.push(t);
          render(room);
        });
      });
      const cupidOk = $("tb-cupid-ok");
      if (cupidOk) cupidOk.addEventListener("click", () => sendAction("cupid_link", { targets: cupidPick }));
      const healBtn = $("tb-witch-heal");
      if (healBtn) healBtn.addEventListener("click", () => sendAction("witch_action", { heal: true, poison: witchPoisonPick }));
      const passBtn = $("tb-witch-pass");
      if (passBtn) passBtn.addEventListener("click", () => sendAction("witch_action", { heal: false, poison: witchPoisonPick }));
      actEl.querySelectorAll("[data-witch-poison]").forEach((btn) => {
        btn.addEventListener("click", () => {
          const t = Number(btn.getAttribute("data-witch-poison"));
          witchPoisonPick = witchPoisonPick === t ? -1 : t;
          render(room);
        });
      });
    } else {
      actEl.classList.add("hidden");
      actEl.innerHTML = "";
    }

    // Logs & clues.
    $("tb-public-log").innerHTML = (g.publicLog || [])
      .slice()
      .reverse()
      .map((l) => `<div class="tb-log-item">${esc(l.text)}</div>`)
      .join("");
    const clueCard = $("tb-clue-card");
    if (g.clues && g.clues.length > 0) {
      clueCard.classList.remove("hidden");
      $("tb-clues").innerHTML = g.clues
        .slice()
        .reverse()
        .map((c) => `<div class="tb-log-item clue">[${c.day}일차] ${esc(c.text)}</div>`)
        .join("");
    } else {
      clueCard.classList.add("hidden");
    }

    // Chat channels.
    renderChatControls(room);

    // Result modal.
    if (g.finished) {
      const roleLines = g.players
        .map((p) => `${p.winner ? "🏆 " : ""}${p.name}: ${p.roleIcon || ""} ${p.roleName || ""}`)
        .join("\n");
      $("tb-result-roles").textContent = roleLines;
      $("tb-result-roles").classList.remove("hidden");
      const byId = {};
      g.players.forEach((p) => (byId[p.id] = p));
      W().renderResultModal({
        standings: (g.standings || []).map((s) => {
          const p = byId[s.playerId] || {};
          return {
            ...s,
            name: `${s.name} · ${p.roleIcon || ""} ${p.roleName || ""}${p.alive === false ? " 💀" : ""}`,
            medal: s.score === 1 ? "🏆" : "·",
            scoreLabel: s.score === 1 ? "승리" : "패배",
          };
        }),
      });
      $("result-title").textContent = g.winReason || "게임 종료!";
      $("result-subtitle").textContent =
        g.winTeam === "wolf" ? "늑대 진영 승리" : g.winTeam === "solo" ? "단독 진영 승리" : g.winTeam === "village" ? "마을 진영 승리" : "";
    } else {
      $("tb-result-roles").classList.add("hidden");
    }
  }

  function renderChatControls(room) {
    const tabs = $("tb-chat-tabs");
    const locked = $("tb-chat-locked");
    const input = $("tb-chat-input");
    const btn = $("tb-chat-form").querySelector("button[type='submit']");
    const chans = room.chatChannels || [];
    if (chans.length === 0) {
      tabs.innerHTML = "";
      locked.classList.remove("hidden");
      input.disabled = true;
      btn.disabled = true;
      input.placeholder = "밤에는 대화할 수 없습니다...";
      activeChannel = "";
      return;
    }
    locked.classList.add("hidden");
    input.disabled = false;
    btn.disabled = false;
    if (!chans.some((c) => c.id === activeChannel)) activeChannel = chans[0].id;
    tabs.innerHTML = chans
      .map(
        (c) => `<button type="button" class="tb-chan-btn chan-${c.id} ${c.id === activeChannel ? "active" : ""}" data-chan="${c.id}">${esc(c.label)}</button>`
      )
      .join("");
    tabs.querySelectorAll("[data-chan]").forEach((el) => {
      el.addEventListener("click", () => {
        activeChannel = el.getAttribute("data-chan");
        renderChatControls(room);
      });
    });
    const cur = chans.find((c) => c.id === activeChannel);
    input.placeholder = cur ? `[${cur.label}] 메시지 입력...` : "메시지를 입력하세요...";
  }

  function openRules() {
    const body = $("tb-rules-roles");
    if (body && !body.dataset.built) {
      body.dataset.built = "1";
      body.innerHTML = ROLE_CATALOG.map(
        (r) => `<div class="tb-log-item"><strong>${r.icon} ${esc(r.name)}</strong> — ${esc(r.desc)}</div>`
      ).join("");
    }
    $("modal-rules-tabula").classList.remove("hidden");
  }

  window.GameRegistry.register({
    id: "tabula",
    // Lobby badge (original art, not the publisher's).
    icon: `<rect width="40" height="40" rx="10" fill="#1b1f3b"/>
      <path d="M10 7l7 8h6l7-8 1 13-4.5 7L20 33l-6.5-6L9 20z" fill="#9aa3b5"/>
      <path d="M13 12l3 4-3.5 1z M27 12l-3 4 3.5 1z" fill="#5d667a"/>
      <path d="M15.5 24.5L20 33l4.5-8.5L20 22z" fill="#e4e7ee"/>
      <path d="M13.5 19.5l5 1.6-4.6.9z M26.5 19.5l-5 1.6 4.6.9z" fill="#f6d365"/>
      <circle cx="20" cy="27.2" r="1.6" fill="#1b1f3b"/>`,
    view: "tabula",
    prefix: "tb",
    render,
    renderLobby,
    chatChannel: () => activeChannel,
    openRules,
    openTutorial: openRules,
    options: { turnTimer: false, showTips: false, defaultMaxPlayers: 8 },
  });
})();
