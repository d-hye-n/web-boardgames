// 하룻밤 늑대인간 (One Night) lobby card picker & table UI.
(function () {
  const { $, W, esc, sendAction } = window.WBGUtil;

  // Role catalog for the lobby, kept equal to internal/game/onenight/roles.go
  // AllRoles by cmd/server/onenight_catalog_test.go.
  window.ONENIGHT_ROLES = [
    {"id": "villager", "name": "마을주민", "icon": "🧑", "team": "village", "pack": "base", "max": 3, "desc": "능력 없음. 말로 늑대를 찾아내세요"},
    {"id": "werewolf", "name": "늑대인간", "icon": "🐺", "team": "wolf", "pack": "base", "max": 2, "desc": "밤에 다른 늑대를 확인. 혼자면 가운데 카드 1장을 볼 수 있음"},
    {"id": "seer", "name": "예언자", "icon": "🔮", "team": "village", "pack": "base", "max": 1, "desc": "다른 사람 카드 1장 또는 가운데 카드 2장을 봄"},
    {"id": "robber", "name": "강도", "icon": "🦹", "team": "village", "pack": "base", "max": 1, "desc": "다른 사람과 내 카드를 바꾸고 새 카드를 확인"},
    {"id": "troublemaker", "name": "말썽쟁이", "icon": "🃏", "team": "village", "pack": "base", "max": 1, "desc": "다른 두 사람의 카드를 몰래 맞바꿈 (내용은 못 봄)"},
    {"id": "tanner", "name": "무두장이", "icon": "🪢", "team": "tanner", "pack": "base", "max": 1, "desc": "내가 죽으면 혼자 승리. 무두장이가 죽으면 늑대·뱀파이어는 이길 수 없음"},
    {"id": "drunk", "name": "주정뱅이", "icon": "🍺", "team": "village", "pack": "base", "max": 1, "desc": "가운데 카드 1장과 내 카드를 반드시 바꿈 (새 카드는 못 봄)"},
    {"id": "hunter", "name": "사냥꾼", "icon": "🏹", "team": "village", "pack": "base", "max": 1, "desc": "내가 죽으면 내가 투표한 사람도 함께 죽음"},
    {"id": "mason", "name": "프리메이슨", "icon": "🤝", "team": "village", "pack": "base", "max": 2, "desc": "밤에 다른 프리메이슨을 확인"},
    {"id": "insomniac", "name": "불면증환자", "icon": "🥱", "team": "village", "pack": "base", "max": 1, "desc": "밤 끝 무렵 내 카드를 다시 확인"},
    {"id": "minion", "name": "하수인", "icon": "🤡", "team": "wolf", "pack": "base", "max": 1, "desc": "늑대가 누군지 앎. 늑대가 안 죽으면 승리 (내가 죽어도 됨)"},
    {"id": "doppelganger", "name": "도플갱어", "icon": "🎭", "team": "village", "pack": "base", "max": 1, "desc": "다른 사람 카드 1장을 보고 그 직업이 되어 능력과 진영을 따라감"},
    {"id": "sentinel", "name": "경비병", "icon": "🛡️", "team": "village", "pack": "daybreak", "max": 1, "desc": "다른 사람 1명 카드에 방패: 아무도 보거나 옮길 수 없음"},
    {"id": "alpha_wolf", "name": "태초의 늑대인간", "icon": "🌑", "team": "wolf", "pack": "daybreak", "max": 1, "desc": "늑대인간이며, 가운데의 여분 늑대 카드를 늑대 아닌 사람과 반드시 바꿈"},
    {"id": "mystic_wolf", "name": "신비한 늑대인간", "icon": "🌒", "team": "wolf", "pack": "daybreak", "max": 1, "desc": "늑대인간이며, 다른 사람 카드 1장을 볼 수 있음"},
    {"id": "apprentice_seer", "name": "견습 예언자", "icon": "🔍", "team": "village", "pack": "daybreak", "max": 1, "desc": "가운데 카드 1장을 봄"},
    {"id": "investigator", "name": "심령 수사관", "icon": "🕵️", "team": "village", "pack": "daybreak", "max": 1, "desc": "다른 사람 카드를 최대 2장 봄. 늑대·무두장이·뱀파이어를 보면 그 직업이 되고 멈춤"},
    {"id": "witch", "name": "마녀", "icon": "🧹", "team": "village", "pack": "daybreak", "max": 1, "desc": "가운데 카드 1장을 보면 그 카드를 아무나(나 포함)와 반드시 바꿈"},
    {"id": "village_idiot", "name": "동네 얼간이", "icon": "🤪", "team": "village", "pack": "daybreak", "max": 1, "desc": "나를 뺀 모두의 카드를 한 칸씩 왼쪽/오른쪽으로 옮길 수 있음"},
    {"id": "revealer", "name": "계시자", "icon": "💡", "team": "village", "pack": "daybreak", "max": 1, "desc": "다른 사람 카드 1장을 뒤집음. 늑대·무두장이·뱀파이어가 아니면 공개된 채로 둠"},
    {"id": "curator", "name": "유물 관리자", "icon": "🏺", "team": "village", "pack": "daybreak", "max": 1, "desc": "아무 사람(나 포함) 카드에 정체 모를 유물을 올려 둠"},
    {"id": "dream_wolf", "name": "잠자는 늑대인간", "icon": "😴", "team": "wolf", "pack": "daybreak", "max": 1, "desc": "늑대인간이지만 밤에 깨지 않음 (다른 늑대는 나를 앎)"},
    {"id": "bodyguard", "name": "호위병", "icon": "💂", "team": "village", "pack": "daybreak", "max": 1, "desc": "내가 투표한 사람은 죽지 않음 (그 사람이 1위면 다음 순위가 죽음)"},
    {"id": "aura_seer", "name": "영기 예언자", "icon": "✨", "team": "village", "pack": "bonus1", "max": 1, "desc": "밤에 카드를 보거나 옮긴 사람이 누군지 앎"},
    {"id": "prince", "name": "왕자", "icon": "🤴", "team": "village", "pack": "bonus1", "max": 1, "desc": "투표로 죽지 않음 (1위면 다음 순위가 죽음)"},
    {"id": "cursed", "name": "저주받은 자", "icon": "🌘", "team": "village", "pack": "bonus1", "max": 1, "desc": "늑대인간이 한 명이라도 나에게 투표하면 늑대인간이 됨"},
    {"id": "copycat", "name": "카피캣", "icon": "🐈", "team": "village", "pack": "vampire", "max": 1, "desc": "황혼에 가운데 카드 1장을 보고 그 직업이 됨 (그 순서에 행동)"},
    {"id": "vampire", "name": "뱀파이어", "icon": "🧛", "team": "vampire", "pack": "vampire", "max": 2, "desc": "황혼에 다른 뱀파이어를 확인하고, 뱀파이어 아닌 1명에게 뱀파이어 표식을 줌"},
    {"id": "count", "name": "백작", "icon": "🦇", "team": "vampire", "pack": "vampire", "max": 1, "desc": "뱀파이어이며, 1명에게 공포 표식을 줌 (그 사람은 밤 행동 불가)"},
    {"id": "servant", "name": "흡혈귀 시종", "icon": "🩸", "team": "vampire", "pack": "vampire", "max": 1, "desc": "뱀파이어와 표식 받은 사람을 앎. 뱀파이어 팀이지만 뱀파이어는 아님"},
    {"id": "diseased", "name": "감염자", "icon": "🤢", "team": "village", "pack": "vampire", "max": 1, "desc": "옆 사람에게 질병 표식: 그 사람에게 투표한 사람은 무조건 패배"},
    {"id": "cupid", "name": "큐피드", "icon": "💘", "team": "village", "pack": "vampire", "max": 1, "desc": "2명에게 사랑 표식: 한 명이 죽으면 다른 한 명도 죽음"},
    {"id": "instigator", "name": "선동가", "icon": "📣", "team": "village", "pack": "vampire", "max": 1, "desc": "1명에게 배신 표식: 자기 팀원이 죽고 자신은 살아야 승리"},
    {"id": "priest", "name": "성직자", "icon": "✝️", "team": "village", "pack": "vampire", "max": 1, "desc": "나와 원하는 1명의 표식을 결백 표식으로 바꿈"},
    {"id": "assassin", "name": "암살자", "icon": "🗡️", "team": "assassin", "pack": "vampire", "max": 1, "desc": "1명에게 암살 표식: 그 사람이 죽으면 혼자 승리"},
    {"id": "apprentice_assassin", "name": "견습 암살자", "icon": "🔪", "team": "assassin", "pack": "vampire", "max": 1, "desc": "암살자를 앎. 암살자가 죽으면 승리 (없으면 직접 암살 표식을 줌)"},
    {"id": "marksman", "name": "저격수", "icon": "🎯", "team": "village", "pack": "vampire", "max": 1, "desc": "1명의 카드와 다른 1명의 표식을 봄"},
    {"id": "pickpocket", "name": "소매치기", "icon": "👛", "team": "village", "pack": "vampire", "max": 1, "desc": "다른 사람과 내 표식을 바꾸고 새 표식을 확인"},
    {"id": "gremlin", "name": "그렘린", "icon": "👺", "team": "village", "pack": "vampire", "max": 1, "desc": "두 사람(나 포함)의 카드 또는 표식을 몰래 맞바꿈"},
    {"id": "master", "name": "뱀파이어 군주", "icon": "👑", "team": "vampire", "pack": "vampire", "max": 1, "desc": "뱀파이어이며, 뱀파이어가 나에게 투표하면 죽지 않음"},
    {"id": "apprentice_tanner", "name": "견습 무두장이", "icon": "🧵", "team": "tanner", "pack": "bonus2", "max": 1, "desc": "무두장이를 앎. 무두장이가 죽으면 승리 (없으면 내가 죽어야 승리)"},
    {"id": "tapper", "name": "툭툭이", "icon": "👉", "team": "village", "pack": "bonus2", "max": 1, "desc": "왼쪽 또는 오른쪽 사람의 어깨를 두드려 내가 옆에 있음을 알림"},
    {"id": "squire", "name": "종자", "icon": "🛡", "team": "wolf", "pack": "bonus2", "max": 1, "desc": "늑대가 누군지와 그들의 지금 카드를 봄. 늑대 팀"},
    {"id": "beholder", "name": "주시자", "icon": "👁️", "team": "village", "pack": "bonus2", "max": 1, "desc": "예언자·견습 예언자가 누군지와 그들의 지금 카드를 봄"},
  ];

  const PACKS = [
    { id: "base", label: "기본판" },
    { id: "daybreak", label: "데이브레이크" },
    { id: "bonus1", label: "보너스 팩 1" },
    { id: "vampire", label: "뱀파이어 (황혼·표식 규칙 추가)" },
    { id: "bonus2", label: "보너스 팩 2" },
  ];
  const TEAM_LABEL = { village: "마을 팀", wolf: "늑대 팀", vampire: "뱀파이어 팀", tanner: "무두장이", assassin: "암살자" };
  const PHASE_LABEL = { deal: "🃏 카드 확인", night: "🌙 밤", day: "☀️ 토론", vote: "🗳️ 투표", done: "🏁 게임 종료" };
  const MARK_LABEL = {
    clarity: "🤍 결백",
    vampire: "🧛 뱀파이어",
    fear: "😱 공포",
    bat: "🦇 박쥐",
    disease: "🤢 질병",
    love: "💘 사랑",
    traitor: "🐍 배신",
    assassin: "🎯 암살",
  };
  const PRESETS = {
    base: ["werewolf", "werewolf", "seer", "robber", "troublemaker", "villager", "drunk", "insomniac", "tanner", "hunter", "mason", "mason", "minion", "villager", "villager"],
    daybreak: ["werewolf", "mystic_wolf", "seer", "apprentice_seer", "robber", "witch", "troublemaker", "sentinel", "revealer", "insomniac", "tanner", "dream_wolf", "investigator", "village_idiot", "curator"],
    vampire: ["vampire", "vampire", "count", "priest", "cupid", "marksman", "pickpocket", "servant", "copycat", "instigator", "gremlin", "master", "assassin", "diseased", "villager"],
  };

  let clockTimer = null;
  let picks = [];
  let pickKey = "";
  let playedIn = null; // room whose match was seen going on here
  let shown = false; // the end of this match is on screen

  const ROLES = window.ONENIGHT_ROLES;
  const meta = (id) => ROLES.find((r) => r.id === id) || { id, name: id, icon: "❔", team: "village", desc: "" };
  const roleLabel = (id) => `${meta(id).icon} ${meta(id).name}`;
  const markLabel = (id) => MARK_LABEL[id] || id;
  const teamClass = (team) => (team === "wolf" || team === "vampire" ? "wolf" : team === "village" ? "village" : "solo");

  function currentOpts(room) {
    const o = room.gameOptions || {};
    return { cards: { ...(o.cards || {}) }, dayTimer: o.dayTimer || 300, voteTimer: o.voteTimer || 45, stepTimer: o.stepTimer || 20 };
  }

  function sendOpts(opts) {
    W().send({ type: "update_settings", gameOptions: opts });
  }

  function renderLobby(room) {
    const wrap = $("lobby-onenight-options");
    if (!wrap) return;
    const show = room.gameId === "onenight";
    wrap.classList.toggle("hidden", !show);
    if (!show) return;
    const isHost = room.hostId === room.myId;
    const opts = currentOpts(room);
    // Plan for the room's max players; with fewer players the extra cards are
    // simply left out at random, so only the current count is a hard minimum.
    const minP = room.minPlayers || 3;
    const n = Math.max(room.maxPlayers || minP, minP);
    const need = n + 3;
    const nowNeed = Math.max(room.players.length, minP) + 3;
    const total = Object.values(opts.cards).reduce((a, b) => a + b, 0);
    const vampMode = ROLES.some((r) => r.pack === "vampire" && opts.cards[r.id] > 0);
    const hasAlpha = opts.cards.alpha_wolf > 0;

    wrap.innerHTML = `
      <div class="tabula-lobby-head">
        <strong>🌕 하룻밤 늑대인간 카드 고르기</strong>
        <div style="display:flex;gap:6px;align-items:center;flex-wrap:wrap">
          <span class="tabula-balance ${total < nowNeed ? "bad" : ""}">선택 ${total}장 · 최대 ${n}명이면 ${need}장 필요${
            total < nowNeed
              ? ` · ⚠️ 지금 인원으로도 ${nowNeed}장은 있어야 시작`
              : total < need
                ? ` · 지금 인원(${nowNeed}장)으로는 시작 가능`
                : total > nowNeed
                  ? ` · 🎲 실제 인원 + 3장만 무작위로 씀`
                  : ""
          }</span>
          ${
            isHost
              ? `<button type="button" class="btn btn-xs btn-secondary" data-on-preset="base">기본판 추천</button>
                 <button type="button" class="btn btn-xs btn-secondary" data-on-preset="daybreak">데이브레이크 추천</button>
                 <button type="button" class="btn btn-xs btn-secondary" data-on-preset="vampire">뱀파이어 추천</button>
                 <button type="button" class="btn btn-xs btn-ghost" id="on-clear">비우기</button>`
              : ""
          }
        </div>
      </div>
      <p class="muted small" style="margin:0 0 6px">카드를 누를 때마다 한 장씩 늘고, 최대 장수를 넘기면 0장으로 돌아갑니다. 필요한 장수보다 많이 고르면 그중에서 무작위로 뽑아 씁니다(밤 순서는 고른 카드 전부를 부르므로 빠진 카드는 알 수 없음).${
        hasAlpha ? " 태초의 늑대인간이 있으면 가운데 늑대 카드 1장이 자동으로 더해집니다." : ""
      }${vampMode ? " <b>🌆 뱀파이어 카드가 있어 황혼·표식·정상결전 규칙이 켜집니다.</b>" : ""}</p>
      ${PACKS.map(
        (pk) => `
          <div class="tabula-team-label">${esc(pk.label)}</div>
          <div class="tabula-role-grid">
            ${ROLES.filter((r) => r.pack === pk.id)
              .map((r) => {
                const c = opts.cards[r.id] || 0;
                return `<button type="button" class="tb-role-toggle team-${teamClass(r.team)} ${c ? "on" : ""}" data-on-card="${r.id}"
                  ${isHost ? "" : "disabled"} title="${esc(r.desc)}">
                  <span>${r.icon}</span><span>${esc(r.name)}</span>
                  <span class="tb-check">${c}/${r.max}</span>
                </button>`;
              })
              .join("")}
          </div>`
      ).join("")}
      <div class="tabula-rule-grid">
        <label>밤 한 순서 시간
          <select id="on-step-timer" ${isHost ? "" : "disabled"}>
            ${[15, 20, 30, 45].map((v) => `<option value="${v}" ${opts.stepTimer === v ? "selected" : ""}>${v}초</option>`).join("")}
          </select>
        </label>
        <label>토론 시간
          <select id="on-day-timer" ${isHost ? "" : "disabled"}>
            ${[120, 180, 240, 300, 420, 600].map((v) => `<option value="${v}" ${opts.dayTimer === v ? "selected" : ""}>${v / 60}분</option>`).join("")}
          </select>
        </label>
        <label>투표 시간
          <select id="on-vote-timer" ${isHost ? "" : "disabled"}>
            ${[30, 45, 60, 90].map((v) => `<option value="${v}" ${opts.voteTimer === v ? "selected" : ""}>${v}초</option>`).join("")}
          </select>
        </label>
      </div>`;

    if (!isHost) return;
    wrap.querySelectorAll("[data-on-card]").forEach((btn) => {
      btn.addEventListener("click", () => {
        const id = btn.getAttribute("data-on-card");
        const c = (opts.cards[id] || 0) + 1;
        if (c > meta(id).max) delete opts.cards[id];
        else opts.cards[id] = c;
        sendOpts(opts);
      });
    });
    wrap.querySelectorAll("[data-on-preset]").forEach((btn) => {
      btn.addEventListener("click", () => {
        opts.cards = {};
        PRESETS[btn.getAttribute("data-on-preset")].slice(0, need).forEach((id) => (opts.cards[id] = (opts.cards[id] || 0) + 1));
        sendOpts(opts);
      });
    });
    $("on-clear").addEventListener("click", () => {
      opts.cards = {};
      sendOpts(opts);
    });
    [
      ["on-step-timer", "stepTimer"],
      ["on-day-timer", "dayTimer"],
      ["on-vote-timer", "voteTimer"],
    ].forEach(([id, key]) =>
      $(id).addEventListener("change", (e) => {
        opts[key] = Number(e.target.value);
        sendOpts(opts);
      })
    );
  }

  // Only a player who owes something sees the clock: a night step's countdown
  // would otherwise tell everyone whether anyone holds that role.
  function renderClock(room) {
    const el = $("on-clock");
    clearInterval(clockTimer);
    const g = room.game;
    if (!g || g.finished || !g.myTimer || !room.turnDeadline) {
      el.classList.add("hidden");
      return;
    }
    const tick = () => {
      const left = Math.max(0, Math.ceil((room.turnDeadline - Date.now()) / 1000));
      el.textContent = `⏱ ${left}초`;
      el.classList.remove("hidden");
      el.classList.toggle("urgent", left <= 10);
      if (left <= 0) clearInterval(clockTimer);
    };
    tick();
    clockTimer = setInterval(tick, 500);
  }

  function posLabel(g, pos) {
    const n = g.players.length;
    if (pos < n) return g.players[pos].name;
    if (pos === n + 3) return "늑대 자리 카드";
    return `가운데 ${pos - n + 1}번`;
  }

  function render(room) {
    const g = room.game;
    if (!g) return;

    $("on-room-badge").textContent = `방 ${room.code}`;
    let phase = PHASE_LABEL[g.phase] || g.phase;
    if (g.phase === "night" && g.step && g.step.dusk) phase = "🌆 황혼";
    $("on-phase-badge").textContent = phase;
    $("on-spectator-badge").classList.toggle("hidden", !g.isSpectator);
    if (!g.finished) $("on-table-felt").classList.toggle("is-day", g.phase === "day" || g.phase === "vote");
    $("on-table-felt").classList.toggle("replaying", g.finished);
    ["on-players", "on-center"].forEach((id) => $(id).classList.toggle("hidden", g.finished));
    document.querySelectorAll("#view-onenight [data-on-playing]").forEach((el) => el.classList.toggle("hidden", g.finished));
    renderClock(room);

    const banner = $("on-banner");
    const btext = $("on-banner-text");
    if (!g.finished) banner.className = "turn-banner";
    if (g.finished) {
      // The replay writes here what is happening.
    } else if (g.isSpectator) {
      btext.textContent = "관전 중 — 공개 정보만 보입니다. 관전 채팅은 플레이어에게 보이지 않습니다.";
    } else if (g.phase === "deal") {
      btext.textContent = `내 카드를 확인하세요. 모두 확인하면 밤이 시작됩니다. (${g.readyCount}/${g.readyNeed})`;
    } else if (g.phase === "night") {
      if (g.prompt) {
        banner.className = "turn-banner my-turn";
        btext.textContent = "내 차례입니다 — 아래에서 행동을 고르세요.";
      } else {
        btext.textContent = "눈을 감고 기다리세요... 내 순서가 오면 알려 드립니다.";
      }
    } else if (g.phase === "day") {
      btext.textContent = `토론하세요! 과반이 동의하면 바로 투표합니다. (${g.readyCount}/${g.readyNeed})`;
    } else if (g.phase === "vote") {
      banner.className = "turn-banner my-turn";
      btext.textContent =
        g.myVote >= 0 ? `${g.players[g.myVote].name}님에게 투표했습니다. 모두 투표하기 전까지 바꿀 수 있습니다.` : "죽일 사람에게 투표하세요.";
    }

    const stepEl = $("on-step");
    if (g.phase === "night" && g.step) {
      stepEl.classList.remove("hidden");
      stepEl.innerHTML = `${g.step.dusk ? "🌆" : "🌙"} 지금 일어난 직업: <b>${esc(g.step.label)}</b> <span class="muted">(${g.step.index}/${g.step.total})</span>`;
    } else {
      stepEl.classList.add("hidden");
    }

    const cardEl = $("on-my-card");
    if (g.myCard && !g.finished) {
      const extras = ["밤 사이 카드가 바뀌었을 수 있습니다. 승패는 마지막에 든 카드로 정해집니다."];
      if (g.myMark) extras.push(`내 표식: ${markLabel(g.myMark)}`);
      if (g.myArtifact) extras.push(`내 유물: ${g.myArtifact}`);
      cardEl.className = `tb-role-card team-${teamClass(g.myCard.team)}`;
      cardEl.innerHTML = `
        <div class="tb-role-icon">${g.myCard.icon}</div>
        <div>
          <div class="tb-role-title">처음 받은 카드: ${esc(g.myCard.name)} <span class="badge">${esc(TEAM_LABEL[g.myCard.team] || "")}</span></div>
          <div class="tb-role-desc">${esc(g.myCard.desc)}</div>
          <div class="tb-role-extra">${esc(extras.join(" · "))}</div>
        </div>`;
    } else {
      cardEl.className = "tb-role-card hidden";
    }

    $("on-players").innerHTML = g.players
      .map((p) => {
        const cls = ["tb-seat"];
        if (p.seat === g.mySeat) cls.push("me");
        const tags = [];
        if (p.shield) tags.push("🛡️ 방패");
        if (p.artifact) tags.push("🏺 유물");
        if (p.faceUp) tags.push(`공개: ${roleLabel(p.faceUp)}`);
        if (g.phase === "deal" && p.ready) tags.push("✅ 확인");
        if (g.phase === "day" && p.voteReady) tags.push("⏭ 투표 동의");
        if (g.phase === "vote" && p.voted) tags.push("🗳️ 투표함");
        return `
          <div class="${cls.join(" ")} on-seat">
            <i class="on-mini ${p.faceUp ? "open" : ""}">${p.faceUp ? meta(p.faceUp).icon : ""}</i>
            <div class="tb-seat-top">
              <span>${esc(p.name)}${p.seat === g.mySeat ? " (나)" : ""}</span>
            </div>
            <div class="tb-seat-meta">${esc(tags.join(" · ") || "\u00a0")}</div>
          </div>`;
      })
      .join("");

    const n = g.players.length;
    const centerN = g.centerCount + (g.hasSlot ? 1 : 0);
    $("on-center").innerHTML = Array.from({ length: centerN }, (_, i) => {
      return `<div class="on-card ${i === 3 ? "slot" : ""}"><div class="on-card-name">${esc(posLabel(g, n + i))}</div></div>`;
    }).join("");

    renderActions(room, g);

    const clueCard = $("on-clue-card");
    if (g.clues && g.clues.length && !g.finished) {
      clueCard.classList.remove("hidden");
      $("on-clues").innerHTML = g.clues
        .slice()
        .reverse()
        .map((c) => `<div class="tb-log-item clue">${esc(c.text)}</div>`)
        .join("");
    } else {
      clueCard.classList.add("hidden");
    }
    const counts = {};
    (g.deck || []).forEach((id) => (counts[id] = (counts[id] || 0) + 1));
    $("on-deck").innerHTML = Object.keys(counts)
      .map((id) => `<span class="on-chip" title="${esc(meta(id).desc)}">${meta(id).icon} ${esc(meta(id).name)}${counts[id] > 1 ? ` ×${counts[id]}` : ""}</span>`)
      .join("");
    const used = (g.players || []).length + 3;
    if ((g.deck || []).length > used) {
      $("on-deck").innerHTML += `<p class="muted small" style="margin:6px 0 0;width:100%">🎲 후보 ${g.deck.length}장 중 ${used}장만 무작위로 쓰였습니다. 어떤 카드가 빠졌는지는 아무도 모릅니다.</p>`;
    }
    $("on-log").innerHTML = (g.log || [])
      .slice()
      .reverse()
      .map((l) => `<div class="tb-log-item">${esc(l)}</div>`)
      .join("");

    renderChatControls(room);
    renderResult(room, g);
  }

  function renderActions(room, g) {
    const el = $("on-actions");
    const blocks = [];
    const pr = g.prompt;
    if (!g.finished && !g.isSpectator) {
      if (g.phase === "deal") {
        blocks.push(`<div class="tb-prompt"><div class="tb-prompt-title">카드를 확인했나요?</div>
          <button type="button" class="tb-target-btn ${g.myReady ? "chosen" : ""}" id="on-ready" ${g.myReady ? "disabled" : ""}>${
          g.myReady ? "✅ 확인 완료" : "확인했어요"
        }</button></div>`);
      }
      if (g.phase === "day") {
        blocks.push(`<div class="tb-prompt"><div class="tb-prompt-title">조기 투표 (${g.readyCount}/${g.readyNeed}명 동의)</div>
          <button type="button" class="tb-target-btn ${g.myReady ? "chosen" : ""}" id="on-vote-ready">${g.myReady ? "✅ 동의 취소" : "⏭ 투표로 넘어가기"}</button></div>`);
      }
      if (g.phase === "vote") {
        blocks.push(`<div class="tb-prompt"><div class="tb-prompt-title">🗳️ 누구를 죽일까요?</div><div class="tb-target-btns">
          ${g.players
            .filter((p) => p.seat !== g.mySeat)
            .map((p) => `<button type="button" class="tb-target-btn ${g.myVote === p.seat ? "chosen" : ""}" data-on-vote="${p.seat}">${esc(p.name)}</button>`)
            .join("")}</div></div>`);
      }
      if (g.phase === "night" && pr) {
        const key = `${g.step && g.step.index}:${pr.label}`;
        if (key !== pickKey) {
          pickKey = key;
          picks = [];
        }
        const multi = (pr.count || 0) > 1;
        blocks.push(`<div class="tb-prompt">
          <div class="tb-prompt-title">${esc(pr.label)}${multi ? ` (${picks.length}/${pr.count})` : ""}</div>
          ${pr.note ? `<div class="tb-prompt-note">${esc(pr.note)}</div>` : ""}
          <div class="tb-target-btns">
            ${(pr.choices || []).map((c) => `<button type="button" class="tb-target-btn" data-on-choice="${esc(c.id)}">${esc(c.label)}</button>`).join("")}
            ${(pr.targets || [])
              .map((t) => `<button type="button" class="tb-target-btn ${picks.includes(t) ? "chosen" : ""}" data-on-target="${t}">${esc(posLabel(g, t))}</button>`)
              .join("")}
            ${multi ? `<button type="button" class="btn btn-sm btn-primary" id="on-confirm" ${picks.length !== pr.count ? "disabled" : ""}>확인</button>` : ""}
            ${pr.optional ? `<button type="button" class="tb-target-btn" data-on-choice="skip">하지 않기</button>` : ""}
          </div></div>`);
      }
    }
    if (!blocks.length) {
      el.classList.add("hidden");
      el.innerHTML = "";
      return;
    }
    el.classList.remove("hidden");
    el.innerHTML = blocks.join("");
    const ready = $("on-ready");
    if (ready) ready.addEventListener("click", () => sendAction("ready"));
    const vr = $("on-vote-ready");
    if (vr) vr.addEventListener("click", () => sendAction("vote_ready"));
    el.querySelectorAll("[data-on-vote]").forEach((b) =>
      b.addEventListener("click", () => sendAction("vote", { target: Number(b.getAttribute("data-on-vote")) }))
    );
    el.querySelectorAll("[data-on-choice]").forEach((b) =>
      b.addEventListener("click", () => {
        picks = [];
        sendAction("night", { choice: b.getAttribute("data-on-choice") });
      })
    );
    el.querySelectorAll("[data-on-target]").forEach((b) =>
      b.addEventListener("click", () => {
        const t = Number(b.getAttribute("data-on-target"));
        if ((pr.count || 1) === 1) {
          picks = [];
          sendAction("night", { targets: [t] });
          return;
        }
        if (picks.includes(t)) picks = picks.filter((x) => x !== t);
        else if (picks.length < pr.count) picks.push(t);
        render(room);
      })
    );
    const ok = $("on-confirm");
    if (ok)
      ok.addEventListener("click", () => {
        const ts = picks.slice();
        picks = [];
        sendAction("night", { targets: ts });
      });
  }

  // The end: the night is played again, then the result comes up.
  function renderResult(room, g) {
    $("on-replay").classList.toggle("hidden", !g.finished);
    $("on-story-card").classList.toggle("hidden", !g.finished);
    if (!g.finished) {
      playedIn = room.code;
      if (shown) window.OneNightReplay.end();
      shown = false;
      return;
    }
    if (shown) return;
    shown = true;
    const live = playedIn === room.code;
    const ui = {
      meta,
      role: roleLabel,
      mark: markLabel,
      team: teamClass,
      caption(b, night) {
        $("on-banner").className = `turn-banner ${b.kind === "end" ? "my-turn" : ""}`;
        $("on-banner-text").textContent = `${b.icon} ${b.text}`;
        $("on-table-felt").classList.toggle("is-day", !night);
        $("on-phase-badge").textContent = b.kind === "end" ? "🏁 게임 종료" : "🔁 되짚어 보기";
      },
      result: () => showResult(g),
    };
    window.OneNightReplay.start(g, $("on-replay"), $("on-story"), ui, live);
    if (!live) showResult(g);
  }

  function showResult(g) {
    const res = {};
    (g.results || []).forEach((r) => (res[r.seat] = r));
    const seatOf = {};
    g.players.forEach((p) => (seatOf[p.id] = p.seat));
    W().closeReview();
    W().renderResultModal({
      standings: (g.standings || []).map((s) => {
        const r = res[seatOf[s.playerId]] || {};
        const role = r.dealt === r.final ? roleLabel(r.final) : `${roleLabel(r.dealt)} → ${roleLabel(r.final)}`;
        return {
          ...s,
          name: `${s.name} · ${role}${r.dead ? " 💀" : ""}`,
          medal: s.score === 1 ? "🏆" : "·",
          scoreLabel: s.score === 1 ? "승리" : "패배",
        };
      }),
    });
    $("result-title").textContent = g.winReason || "게임 종료!";
    $("result-subtitle").textContent = "";
  }

  function renderChatControls(room) {
    const locked = $("on-chat-locked");
    const input = $("on-chat-input");
    const btn = $("on-chat-form").querySelector("button[type='submit']");
    const chans = room.chatChannels || [];
    const g = room.game || {};
    if (room.chatLocked) {
      locked.classList.remove("hidden");
      locked.textContent = g.phase === "day" || g.phase === "vote" ? "🤐 침묵의 가면 때문에 말할 수 없습니다." : "🌙 밤에는 말할 수 없습니다.";
      input.disabled = true;
      btn.disabled = true;
      return;
    }
    locked.classList.add("hidden");
    input.disabled = false;
    btn.disabled = false;
    input.placeholder = chans.length && chans[0].id === "spec" ? "[관전] 메시지 입력..." : "메시지를 입력하세요...";
  }

  function openRules() {
    const body = $("on-rules-roles");
    if (body && !body.dataset.built) {
      body.dataset.built = "1";
      body.innerHTML = window.Guide.roleGrid(
        PACKS.map((pk) => ({
          title: pk.label,
          roles: ROLES.filter((r) => r.pack === pk.id).map((r) => ({
            ...r,
            note: `${TEAM_LABEL[r.team] || ""}${r.max > 1 ? ` · 최대 ${r.max}장` : ""}`,
          })),
        }))
      );
    }
    $("modal-rules-onenight").classList.remove("hidden");
  }

  // Step tutorial (shared guide).
  function openTutorial() {
    const G = window.Guide;
    G.open({
      title: "🎓 하룻밤 늑대인간 튜토리얼",
      sub: "한밤의 늑대인간에서 영감을 받은 팬메이드 게임 (공식 아님)",
      steps: [
        {
          h: "밤은 딱 한 번",
          d: "한 판은 **밤 한 번 → 토론 → 투표 한 번**으로 끝납니다. 투표로 늑대를 한 명이라도 죽이면 마을이, 늑대가 모두 살아남으면 늑대가 이겨요.",
          v: () => G.row(G.chip("🌙 밤"), G.arrow(), G.chip("☀️ 토론"), G.arrow(), G.chip("🗳️ 투표 한 번", "gold"), G.arrow(), G.chip("🏁 끝")),
        },
        {
          h: "카드 받기 + 가운데 3장",
          d: "방장이 인원보다 **3장 많게** 카드를 고릅니다. 한 장씩 받고 남은 3장은 가운데에 엎어 둡니다. 그래서 어떤 직업이 판에 없는지도 모릅니다.",
          v: () =>
            G.row(G.card("🔮", "예언자", "village", "나"), G.back("친구1"), G.back("친구2"), G.back("친구3")) +
            G.row(G.back("가운데"), G.back("가운데"), G.back("가운데")) +
            G.cap("내 카드만 보고 시작합니다"),
        },
        {
          h: "🌙 밤: 순서대로 능력 사용",
          d: "서버가 사회자가 되어 직업을 순서대로 부릅니다. 늑대는 서로를 확인하고, 예언자는 카드를 엿보고, 강도와 말썽쟁이는 **카드를 몰래 바꿉니다.**",
          v: () =>
            G.row(G.card("🦹", "강도"), G.arrow("⇄"), G.card("🐺", "늑대인간", "wolf")) +
            G.cap("강도가 늑대와 카드를 바꾸면, 강도가 늑대가 되고 원래 늑대는 강도가 됩니다"),
        },
        {
          h: "내 카드가 바뀌었을 수도",
          d: "능력은 **처음 받은 카드**로 쓰지만, 밤새 바뀐 내 카드는 다시 볼 수 없습니다. 그래서 늑대였던 사람이 아침엔 마을 편일 수도 있어요.",
          v: () => G.row(G.card("🐺", "늑대인간", "wolf", "처음"), G.arrow("→"), G.back("지금은?")) + G.cap("승패는 마지막에 들고 있는 카드로 정해집니다"),
        },
        {
          h: "☀️ 토론하고 동시에 투표",
          d: "누가 무엇을 했는지 말로 맞춰 봅니다. 거짓말도 됩니다. 모두 **동시에** 다른 한 명을 가리키고, 최다 득표자가 죽습니다. 동률이면 모두 죽고, 모두 1표씩이면 아무도 죽지 않아요.",
          v: () => G.row(G.player("친구1", " ← 2표"), G.player("친구2", " ← 1표"), G.player("나", " ← 0표")) + G.cap("**친구1** 처형 → 카드를 뒤집어 판정"),
        },
        {
          h: "승리 판정",
          d: "마지막 카드로 팀을 정합니다. 마을은 늑대가 한 명이라도 죽으면 이기고, 늑대는 **늑대가 한 명도 안 죽으면** 이깁니다. **무두장이**는 자기가 죽으면 혼자 이기고, 이때 늑대는 집니다. 아무도 늑대가 아니면 마을은 **아무도 죽이지 않아야** 이겨요.",
          v: () => G.row(G.card("🧑", "마을", "village", "늑대 1명 이상 사망"), G.card("🐺", "늑대", "wolf", "늑대 전원 생존"), G.card("🪢", "무두장이", "tanner", "내가 죽음")),
        },
        {
          h: "확장 카드",
          d: "데이브레이크·뱀파이어·보너스 팩 직업 44종을 카드 단위로 넣을 수 있어요. 뱀파이어 카드를 넣으면 **황혼과 표식**이 생기고, 유물 관리자는 **유물**을 올립니다. 자세한 건 게임 설명의 '직업'과 '뱀파이어 · 유물' 탭에 있어요.",
          v: () => G.row(G.card("🧛", "뱀파이어", "vampire"), G.card("🏺", "유물 관리자"), G.card("🛡️", "경비병"), G.card("✨", "영기 예언자")),
        },
      ],
    });
  }

  function reset() {
    clearInterval(clockTimer);
    picks = [];
    pickKey = "";
    playedIn = null;
    shown = false;
    window.OneNightReplay.end();
  }

  window.GameRegistry.register({
    id: "onenight",
    // Lobby badge (original art).
    icon: `<rect width="40" height="40" rx="10" fill="#14183a"/>
      <circle cx="27" cy="12" r="6" fill="#f6d365"/><circle cx="29.5" cy="10.5" r="5" fill="#14183a"/>
      <rect x="8" y="16" width="12" height="17" rx="2" fill="#e4e7ee" transform="rotate(-10 14 24)"/>
      <rect x="18" y="17" width="12" height="17" rx="2" fill="#9aa3b5" transform="rotate(8 24 25)"/>
      <path d="M21 22l2 3h2l2-3 .5 5-2 2.5h-3l-2-2.5z" fill="#14183a"/>`,
    view: "onenight",
    prefix: "on",
    render,
    renderLobby,
    reset,
    openRules,
    openTutorial,
    options: { turnTimer: false, showTips: false, defaultMaxPlayers: 8 },
  });
})();
