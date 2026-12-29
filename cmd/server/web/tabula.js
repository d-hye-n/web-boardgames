// 늑대인간 마을 (Tabula) lobby role toggles & table UI.
(function () {
  const { $, W, esc, sendAction } = window.WBGUtil;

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
    { id: "traitor_wolf", name: "배신 늑대", icon: "🗡️", team: "wolf", count: 1, toggleable: true, desc: "동료 늑대를 습격 대상으로 고르면 그 늑대가 습격당함" },
    { id: "minion", name: "광인", icon: "🤡", team: "wolf", count: 1, toggleable: true, desc: "늑대 팀 승리 시 승리, 서로 누군지 모름" },
    { id: "werecow", name: "젖소인간", icon: "🐄", team: "wolf", count: 1, toggleable: true, desc: "늑대를 알고 시작(늑대는 모름), 조사엔 늑대·승패 계산엔 시민" },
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
    { id: "fortune", name: "점술가", icon: "🃏", team: "village", count: 1, toggleable: true, desc: "예언자와 같은 능력의 두 번째 조사자 (서로 모름)" },
    { id: "detector", name: "감별사", icon: "🔍", team: "village", count: 1, toggleable: true, desc: "둘째 날 밤부터 살아 있는 악한 존재 수를 앎" },
    { id: "notary", name: "공증인", icon: "📜", team: "village", count: 1, toggleable: true, desc: "모두 유언장을 쓰고, 공증인이 죽으면 그때까지의 유언이 공개" },
    { id: "necro", name: "강령술사", icon: "🧟", team: "village", count: 1, toggleable: true, desc: "1회, 그날 밤 늑대에게 죽은 사람을 되살림 (죽은 뒤에도 사용)" },
    { id: "twofaced", name: "이중인격자", icon: "🌗", team: "village", count: 1, toggleable: true, desc: "둘째 날 밤부터 1회, 보디가드로 못 막는 처치" },
    { id: "portrait", name: "초상화의 주인", icon: "🖼️", team: "village", count: 1, toggleable: true, desc: "첫날 밤 초상화를 주고, 내가 죽을 때 그 사람이 대신 죽음 (1회)" },
    { id: "avenger", name: "해골의 복수자", icon: "☠️", team: "village", count: 1, toggleable: true, desc: "해골 패가 매일 밤 옮겨 다니고, 내가 죽을 때 소지자도 함께 죽음" },
    { id: "deadalive", name: "산송장", icon: "⚰️", team: "village", count: 1, toggleable: true, desc: "처음부터 죽은 사람 취급, 죽어도 끝까지 토론·투표 참여" },
    { id: "villager", name: "마을주민", icon: "🧑", team: "village", count: 1, toggleable: false, desc: "남은 자리에 자동 배정" },
    { id: "hamster", name: "햄스터인간", icon: "🐹", team: "solo", count: 1, toggleable: true, desc: "습격 면역·조사 시 사망, 끝까지 생존 시 단독 승리" },
    { id: "tanner", name: "무두장이", icon: "🪢", team: "solo", count: 1, toggleable: true, desc: "낮 투표로 처형되면 즉시 단독 승리" },
    { id: "devil", name: "악마", icon: "😈", team: "solo", count: 1, toggleable: true, desc: "습격 면역·조사엔 늑대, 습격당한 뒤 처형되면 단독 승리" },
    { id: "dark_seer", name: "사악한 예언자", icon: "👁️", team: "solo", count: 1, toggleable: true, desc: "밤마다 조사, 끝까지 2명 이하로 살아남으면 승리 (먼저 죽으면 마을과 함께)" },
  ];
  const PACK_EXTRAS = ["stealth_wolf", "shaman_wolf", "traitor_wolf"];

  let activeChannel = "";
  let cupidPick = [];
  let witchPoisonPick = -1;
  let lastPhaseKey = "";

  function defaultOpts() {
    return {
      wolfCount: 2,
      roles: { minion: true, seer: true, medium: true, bodyguard: true },
      revealOnDeath: false,
      santa: false,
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
    const extraWolves = PACK_EXTRAS.filter((id) => opts.roles[id]).length;
    let baseWolves = Math.max(0, (opts.wolfCount || 1) - extraWolves);
    if (extraWolves === 0 && baseWolves < 1) baseWolves = 1;
    const wolves = extraWolves + baseWolves;
    let total = wolves;
    ROLE_CATALOG.forEach((r) => {
      if (r.toggleable && !PACK_EXTRAS.includes(r.id) && opts.roles[r.id]) {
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
    // Plan for the room's max players; whoever actually joins is dealt from
    // the switched-on roles at random, so fewer players still works.
    const minP = room.minPlayers || 5;
    const playerCount = Math.max(room.maxPlayers || minP, minP);
    const { wolves, total } = countRoles(opts);
    const villagers = playerCount - total;
    const startFrom = wolves * 2 + 1; // wolves must be under half
    const bad = startFrom > playerCount;
    const drawn = total > playerCount;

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
            최대 ${playerCount}명 기준 · 늑대 ${wolves}명 · ${
              drawn
                ? `🎲 특수 후보 ${total - wolves}명 중 ${playerCount - wolves}자리 무작위`
                : `특수 ${total - wolves}명 · 마을주민 ${villagers}명`
            }${startFrom > minP ? ` · ${bad ? "⚠️ " : ""}늑대가 ${wolves}명이라 ${startFrom}명 이상부터 시작 가능` : ""}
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
        <label title="밤마다 카드를 가진 사람이 1명을 골라 착한 아이/나쁜 아이를 확인하고, 낮이 끝나면 왼쪽 생존자에게 넘깁니다."><input type="checkbox" id="tb-santa" ${opts.santa ? "checked" : ""} ${isHost ? "" : "disabled"} /> 🎅 산타 카드</label>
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
    $("tb-santa").addEventListener("change", (e) => {
      opts.santa = e.target.checked;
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
    } else if (!g.myAlive && g.myVoter) {
      banner.className = g.prompts && g.prompts.length ? "turn-banner my-turn" : "turn-banner";
      btext.textContent = "⚰️ 산송장 — 죽었지만 게임이 끝날 때까지 낮 토론과 투표에 참여합니다.";
    } else if (!g.myAlive && !(g.prompts && g.prompts.length)) {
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
      if (["necro", "twofaced", "portrait"].includes(g.myRole.id)) {
        extras.push(g.myPowerUsed ? "능력: 사용함" : "능력: 남아 있음");
      }
      roleBox.className = `tb-role-card team-${g.myRole.team}`;
      roleBox.innerHTML = `
        <div class="tb-role-icon">${g.myRole.icon}</div>
        <div>
          <div class="tb-role-title">${esc(g.myRole.name)} <span class="badge ${g.myRole.team === "wolf" ? "badge-host" : "badge-ready"}">${teamLabel}</span></div>
          <div class="tb-role-desc">${esc(g.myRole.desc)}</div>
          ${extras.length ? `<div class="tb-role-extra">${esc(extras.join(" · "))}</div>` : ""}
          ${
            g.myTrigger !== undefined && g.myAlive
              ? `<button type="button" class="btn btn-xs ${g.myTrigger ? "btn-primary" : "btn-secondary"}" id="tb-trigger" title="죽게 되었을 때 정체를 밝히고 능력을 쓸지 정합니다">
                  ${g.myRole.id === "portrait" ? "🖼️ 죽을 때 초상화 발동" : "☠️ 죽을 때 해골 발동"}: ${g.myTrigger ? "켬" : "끔"}</button>`
              : ""
          }
        </div>`;
      const trig = $("tb-trigger");
      if (trig) trig.addEventListener("click", () => sendAction("set_trigger", { on: !g.myTrigger }));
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
        if (g.owlMarked === p.seat) tags.push("🦉 부엉이 지목");
        if (g.santaHolder === p.seat) tags.push("🎅 산타 카드");
        if (g.portraitHolder === p.seat) tags.push("🖼️ 초상화");
        if (g.skullHolder === p.seat) tags.push("☠️ 해골 패");
        if (!p.alive) tags.push(`${p.deathDay}일 사망`);
        const roleTag = p.roleName ? `${p.roleIcon || ""} ${p.roleName}` : "";
        return `
          <div class="${cls.join(" ")} tb-house">
            <div class="tb-seat-top">
              <span>${esc(p.name)}${p.seat === g.mySeat ? " (나)" : ""}</span>
              <i class="tb-window" title="${p.alive ? "생존" : "사망"}">${p.alive ? "" : "🪦"}</i>
            </div>
            <div class="tb-seat-meta">${esc([roleTag, ...tags].filter(Boolean).join(" · ") || "생존")}</div>
          </div>`;
      })
      .join("");

    // Action panel.
    const actEl = $("tb-actions");
    const blocks = [];
    if (!g.finished && (g.phase === "day" || g.phase === "defense") && g.myVoter) {
      blocks.push(`
        <div class="tb-prompt">
          <div class="tb-prompt-title">조기 투표 진행 (${g.skipCount}/${g.skipNeed}명 동의)</div>
          <button type="button" class="tb-target-btn ${g.skipMine ? "chosen" : ""}" id="tb-btn-skip">
            ${g.skipMine ? "✅ 동의 취소" : "⏭ 투표로 넘어가기"}
          </button>
          ${g.phase === "day" ? `<button type="button" class="tb-target-btn tb-clock-btn" data-day-clock="extend_day" ${g.changedDay ? "disabled" : ""}>+30초</button>
          <button type="button" class="tb-target-btn tb-clock-btn" data-day-clock="shorten_day" ${g.changedDay ? "disabled" : ""}>-30초</button>` : ""}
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
      } else if (pr.kind === "necro") {
        const using = (pr.chosen || []).length > 0;
        blocks.push(`
          <div class="tb-prompt">
            <div class="tb-prompt-title">${esc(pr.label)}</div>
            <div class="tb-target-btns">
              <button type="button" class="tb-target-btn ${pr.done && using ? "chosen" : ""}" data-act-kind="necro" data-act-target="1">🧟 오늘 밤 사용</button>
              <button type="button" class="tb-target-btn ${pr.done && !using ? "chosen" : ""}" data-act-kind="necro" data-act-target="-1">이번 밤은 쓰지 않기</button>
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
              ${pr.optional ? `<button type="button" class="tb-target-btn ${pr.done && !chosen.length ? "chosen" : ""}" data-act-kind="${pr.kind}" data-act-target="-1">이번 밤은 쓰지 않기</button>` : ""}
            </div>
          </div>`);
      }
    });
    if (blocks.length > 0) {
      actEl.classList.remove("hidden");
      actEl.innerHTML = blocks.join("");
      const skipBtn = $("tb-btn-skip");
      if (skipBtn) skipBtn.addEventListener("click", () => sendAction("skip_vote"));
      actEl.querySelectorAll("[data-day-clock]").forEach((b) => b.addEventListener("click", () => sendAction(b.dataset.dayClock)));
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

    renderWill(g);

    // Chat channels.
    renderChatControls(room);

    // Result modal.
    if (g.finished) {
      const roleLines = g.players
        .map((p) => `${p.winner ? "🏆 " : ""}${p.name}: ${p.roleIcon || ""} ${p.roleName || ""}`)
        .join("\n");
      $("tb-result-roles").textContent = roleLines;
      $("tb-result-roles").classList.remove("hidden");
      renderReview(g);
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
      $("tb-review").classList.add("hidden");
      $("tb-review").innerHTML = "";
    }
  }

  // What everyone did in secret, day by day. Filled once per game so folded
  // days stay folded.
  function renderReview(g) {
    const el = $("tb-review");
    const list = g.review || [];
    el.classList.toggle("hidden", !list.length);
    if (el.innerHTML || !list.length) return;
    const parts = [];
    list.forEach((e) => {
      const last = parts[parts.length - 1];
      if (last && last.day === e.day && last.kind === e.kind) last.items.push(e.text);
      else parts.push({ day: e.day, kind: e.kind, items: [e.text] });
    });
    el.innerHTML = `<h3>🔍 복기</h3>${parts
      .map(
        (p) => `<details open><summary>${p.kind === "night" ? "🌙" : "☀️"} ${p.day}일차 ${p.kind === "night" ? "밤" : "낮 투표"}</summary>
          <div class="tb-log-list">${p.items.map((t) => `<div class="tb-log-item">${esc(t)}</div>`).join("")}</div></details>`
      )
      .join("")}`;
  }

  // The will box keeps what the player is typing: it is only refilled from
  // the server while it is not focused.
  function renderWill(g) {
    const card = $("tb-will-card");
    if (!card) return;
    const show = !!g.willsOpen && g.myAlive && !g.isSpectator && !g.finished;
    card.classList.toggle("hidden", !show);
    if (!show) return;
    const box = $("tb-will-text");
    if (document.activeElement !== box && box.dataset.dirty !== "1") box.value = g.myWill || "";
    $("tb-will-status").textContent = g.myWill ? "저장된 유언장이 있습니다." : "아직 유언장이 비어 있습니다.";
    if (!card.dataset.wired) {
      card.dataset.wired = "1";
      box.addEventListener("input", () => (box.dataset.dirty = "1"));
      $("tb-will-save").addEventListener("click", () => {
        if (sendAction("set_will", { text: box.value })) {
          box.dataset.dirty = "";
          W().showToast("유언장을 저장했습니다.");
        }
      });
    }
  }

  function renderChatControls(room) {
    const tabs = $("tb-chat-tabs");
    const locked = $("tb-chat-locked");
    const input = $("tb-chat-input");
    const btn = $("tb-chat-form").querySelector("button[type='submit']");
    const chans = room.chatChannels || [];
    if (room.chatLocked) {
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
    if (!chans.some((c) => c.id === activeChannel)) activeChannel = chans.length ? chans[0].id : ""; // no channels once it is over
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
      const of = (team) => ROLE_CATALOG.filter((r) => r.team === team);
      body.innerHTML = window.Guide.roleGrid([
        { title: "🐺 늑대 진영", roles: of("wolf") },
        { title: "🧑 마을 진영", roles: of("village") },
        { title: "🎭 제3세력", roles: of("solo") },
      ]);
    }
    $("modal-rules-tabula").classList.remove("hidden");
  }

  // Step tutorial (shared guide): one example game from the first night to the
  // last vote, seen by its seer.
  function openTutorial() {
    const G = window.Guide;
    const { yes, no, say, btn, seat } = G;
    const ALL = ["나", "민수", "지영", "하늘", "도윤", "서아", "유진"];
    // The village: o.dead / o.note by name, o.what makes the living pressable.
    const village = (o = {}) =>
      `<div class="gd-seats">${ALL.map((n) => {
        const dead = (o.dead || []).includes(n);
        const only = o.only && !o.only.includes(n);
        return seat(n, { icon: n === "나" ? "🌙" : "👤", note: dead ? "사망" : (o.note || {})[n] || "", cls: `${dead ? "dead" : ""} ${(o.hot || []).includes(n) ? "hot" : ""} ${(o.bad || []).includes(n) ? "bad" : ""}`, what: dead || n === "나" || only ? "" : o.what, off: o.off });
      }).join("")}</div>`;

    G.open({
      title: "🎓 늑대인간 마을 튜토리얼",
      sub: "타뷸라의 늑대에서 영감을 받은 팬메이드 게임 (공식 아님)",
      steps: [
        {
          h: "예시 한 판을 따라가 봐요",
          d: "7명 사이에 **늑대 2명**이 숨어 있습니다. 마을은 늑대를 **모두 처형**하면 이기고, 늑대는 **늑대 수가 나머지 수와 같아지면** 이겨요. 먼저 내 카드를 뒤집어 보세요.",
          play: {
            init: () => ({}),
            view: (s, done) => G.row(done ? G.card("🌙", "예언자", "village") : `<button type="button" class="gd-pick" data-gd="flip" aria-label="내 카드 뒤집기">${G.back("눌러서 확인")}</button>`) + village(),
            act: () => yes("나는 **예언자**, 마을 편입니다. 내 직업은 나만 알아요. 서로를 아는 것은 늑대들뿐입니다."),
            solve: [["flip"]],
          },
        },
        {
          h: "🌙 첫째 날 밤",
          d: "밤에는 능력이 있는 직업이 몰래 움직입니다. 예언자는 매일 밤 **한 명이 늑대인지** 확인해요. 이번 판에서는 **도윤**을 조사해 보세요.",
          play: {
            init: () => ({}),
            view: (s, done) => G.row(G.chip("🌙 밤: 전체 채팅은 잠깁니다")) + village({ what: "check", off: done, bad: done ? ["도윤"] : [], note: done ? { 도윤: "늑대!" } : {} }),
            act: (s, what, n) => (n === "도윤" ? yes("도윤은 **늑대**입니다! 이 결과는 나만 알아요. 그동안 늑대끼리는 늑대 채팅에서 상의합니다. 습격은 보통 둘째 날 밤부터예요.") : no("누구든 조사할 수 있지만, 이번 이야기에서는 **도윤**을 골라 주세요.")),
            solve: [["check", "도윤"]],
          },
        },
        {
          h: "☀️ 낮: 무엇을 말할까요?",
          d: "낮에는 모두 토론합니다. 거짓말도 됩니다. 나는 도윤이 늑대라는 것을 알지만, 다른 사람은 **내 말이 진짜인지** 모릅니다. 어떻게 말할지 골라 보세요.",
          play: {
            init: () => ({ at: "" }),
            view: (s, done) =>
              `<div class="gd-says">${[
                ["open", "“나 예언자야. 도윤이 늑대야!”"],
                ["hint", "“도윤 말이 좀 수상한데?”"],
                ["none", "(아무 말도 하지 않는다)"],
              ]
                .map(([k, t]) => btn("say", k, t, s.at === k ? "on" : "", done))
                .join("")}</div>`,
            act(s, what, k) {
              s.at = k;
              if (k === "none") return no("그러면 마을은 단서 없이 투표하게 돼요. 알아낸 것을 어떻게든 전해야 합니다.");
              if (k === "open") return yes("효과가 크지만, 오늘 밤 늑대가 **나를 노리게** 됩니다. 늑대가 “내가 진짜 예언자”라고 맞서기도 해요. 언제 밝힐지가 이 게임의 재미입니다.");
              return yes("정체는 숨겼지만 **근거를 대기 어렵습니다**. 급하면 예언자라고 밝혀야 할 수도 있어요. 언제 밝힐지가 이 게임의 재미입니다.");
            },
            solve: [["say", "open"]],
          },
        },
        {
          h: "🗳️ 투표는 두 번",
          d: "먼저 **1차 지목**으로 결선 후보를 뽑고, 후보의 **최후 변론**을 들은 뒤 **결선 투표**로 한 명을 처형합니다. 늑대인 도윤에게 투표해 보세요.",
          play: {
            init: () => ({ part: 0 }),
            view: (s, done) =>
              G.row(G.chip("1차 지목", s.part === 0 ? "gold" : ""), G.arrow(), G.chip("최후 변론"), G.arrow(), G.chip("결선 투표", s.part === 1 && !done ? "gold" : "")) +
              village({ what: "vote", off: done, only: s.part ? ["도윤", "지영"] : null, hot: s.part && !done ? ["도윤", "지영"] : [], dead: done ? ["도윤"] : [], note: s.part && !done ? { 도윤: "3표", 지영: "2표" } : {} }),
            act(s, what, n) {
              if (s.part === 0) {
                if (n !== "도윤") return no("조사에서 늑대로 나온 사람은 **도윤**이었어요.");
                s.part = 1;
                return say("도윤 3표, 지영 2표로 **두 사람이 결선 후보**입니다. 도윤은 “난 평범한 주민이야!”라고 변론했어요. 결선에서 누구에게 투표할까요?");
              }
              if (n !== "도윤") return no("지영은 아직 아무것도 밝혀지지 않았어요. 확실한 쪽에 투표하세요.");
              return yes("도윤이 처형됐습니다! 기본 설정에서는 죽은 사람의 **직업을 알려 주지 않아요**. 결선에서 표가 같으면 아무도 처형되지 않습니다.");
            },
            solve: [["vote", "도윤"], ["vote", "도윤"]],
          },
        },
        {
          h: "마지막 낮: 늑대는 누구?",
          d: "밤과 낮이 반복되어 셋만 남았습니다. 그동안 하늘을 조사했더니 **늑대가 아니었어요**. 이제 누구를 처형해야 할까요?",
          play: {
            init: () => ({}),
            view: (s, done) =>
              G.row(G.chip("🌙 유진 습격"), G.chip("☀️ 지영 처형"), G.chip("🌙 민수 습격")) +
              village({ what: "vote", off: done, dead: ["도윤", "유진", "지영", "민수", ...(done ? ["서아"] : [])], note: { 하늘: "늑대 아님" } }),
            act: (s, what, n) =>
              n === "서아"
                ? yes("서아가 마지막 늑대였어요. **마을 승리!** 조사 결과로 한 명을 지우니 답이 나왔습니다. 이렇게 단서를 모아 좁혀 가는 게임이에요.")
                : no("하늘은 늑대가 아니라고 확인했어요. 하늘을 처형하면 늑대 1 대 나머지 1이 되어 **늑대가 이깁니다**."),
            solve: [["vote", "서아"]],
          },
        },
        {
          h: "더 알아 둘 것",
          d: "죽은 사람은 **유령 채팅**에서 관전자와 계속 이야기할 수 있습니다. 어느 편도 아닌 **제3세력**이 끼면 더 복잡해져요. 직업 설명은 게임 설명의 ‘직업’ 탭에 있습니다.",
          v: () =>
            G.row(G.card("🛡️", "보디가드", "village", "습격 막기"), G.card("🐹", "햄스터인간", "solo", "끝까지 생존"), G.card("🪢", "무두장이", "solo", "처형되면 승리")) +
            G.cap("방장이 로비에서 직업을 고릅니다. 켠 직업이 자리보다 많으면 무작위로 뽑으니, 누가 들어왔는지도 추리해야 해요"),
        },
      ],
    });
  }

  function reset() {
    activeChannel = "";
    lastPhaseKey = ""; // the next render starts new picks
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
    reset,
    renderLobby,
    chatChannel: () => activeChannel,
    openRules,
    openTutorial,
    rulesModal: "modal-rules-tabula",
    brief: {
      lines: [
        "**밤**에는 늑대가 몰래 한 명을 습격하고, 능력이 있는 직업은 능력을 씁니다.",
        "**낮**에는 모두 토론하고 투표로 한 명을 처형합니다. 거짓말도 됩니다.",
        "마을은 **늑대를 모두 없애면**, 늑대는 **나머지 사람 수와 같아지면** 이깁니다.",
      ],
      pic: () => {
        const G = window.Guide;
        return G.row(G.card("🐺", "늑대인간", "wolf"), G.arrow("⚔️"), G.card("🌙", "예언자"), G.card("🧑", "마을주민")) + G.row(G.chip("🌙 습격 → ☀️ 토론 → 🗳️ 처형"));
      },
    },
    options: { turnTimer: false, showTips: false, defaultMaxPlayers: 8 },
  });
})();
