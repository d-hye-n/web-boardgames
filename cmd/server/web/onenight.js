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
  // The order roles wake up in, as buildPlan in internal/game/onenight/night.go
  // calls them. With vampires about, the doppelganger is up at dusk already.
  const WAKE_ORDER = [
    "copycat", "vampire", "master", "count", "servant", "diseased", "cupid", "instigator", "priest", "assassin", "apprentice_assassin",
    "sentinel", "doppelganger", "werewolf", "alpha_wolf", "mystic_wolf", "minion", "apprentice_tanner", "mason", "tapper",
    "seer", "apprentice_seer", "investigator", "marksman", "robber", "witch", "pickpocket", "troublemaker", "village_idiot",
    "aura_seer", "gremlin", "drunk", "insomniac", "squire", "beholder", "revealer", "curator",
  ];
  // Whoever sleeps through the night comes last.
  function wakeRank(id, vampires) {
    if (vampires && id === "doppelganger") return 0.5; // right after the copycat
    const i = WAKE_ORDER.indexOf(id);
    return i < 0 ? WAKE_ORDER.length : i;
  }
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
    before = "lobby";
    window.SoundFX.readyCard();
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

  // ---- Dealing: the deck lies where the middle card goes. A card flies to
  // each player in turn, and the three that are left are spread out. ----
  const DEAL = { start: 350, each: 150, fly: 420, rest: 150, spread: 380, turn: 420 }; // ms
  let before = ""; // what was on the screen last: "lobby", "over" or "match"
  let dealAt = 0; // when the deal on the screen began

  // The table is drawn from scratch every time, so every redraw puts the cards
  // back to where they are in the deal by now.
  function drawDeal(g) {
    if (!dealAt) return;
    const { still } = window.WBGUtil;
    const now = performance.now() - dealAt;
    const n = g.players.length;
    const spread = DEAL.start + (n - 1) * DEAL.each + DEAL.fly + DEAL.rest;
    const mine = spread + DEAL.spread;
    const run = (el, frames, delay, duration, easing = "ease-out") => {
      el.getAnimations().forEach((a) => a.cancel());
      if (still() || g.finished || now >= mine + DEAL.turn) return;
      el.animate(frames, { delay, duration, easing, fill: "backwards" }).currentTime = Math.max(0, now);
    };
    const center = [...$("on-center").children];
    const box = (el) => el.getBoundingClientRect();
    const deck = box(center[1]);
    const toDeck = (el) => {
      const r = box(el);
      return { x: deck.left + deck.width / 2 - r.left - r.width / 2, y: deck.top + deck.height / 2 - r.top - r.height / 2, s: deck.height / r.height };
    };
    // Measure everything before anything moves.
    const minis = [...$("on-players").querySelectorAll(".on-mini")].map((el) => [el, toDeck(el)]);
    const rest = center.map((el) => [el, toDeck(el)]);
    minis.forEach(([el, d], i) =>
      run(
        el,
        [
          { transform: `translate(${d.x}px, ${d.y}px) scale(${d.s})` },
          { transform: `translate(${d.x * 0.35}px, ${d.y * 0.35 - 14}px) rotate(${d.x > 0 ? -200 : 200}deg) scale(${1 + (d.s - 1) * 0.45})`, offset: 0.6 },
          { transform: "none" },
        ],
        DEAL.start + i * DEAL.each,
        DEAL.fly
      )
    );
    rest.forEach(([el, d], i) => {
      run(el, [{ transform: `translate(${d.x + (i - 1) * 2}px, ${(i - 1) * -2}px)` }, { transform: "none" }], spread, DEAL.spread);
      run(el.firstElementChild, [{ opacity: 0 }, { opacity: 1 }], mine - 100, 200);
    });
    // Nobody knows their card before everyone has one.
    run($("on-my-card"), [{ opacity: 0, transform: "perspective(700px) rotateY(70deg)" }, { opacity: 1, transform: "none" }], mine, DEAL.turn);
    run($("on-clues"), [{ opacity: 0 }, { opacity: 1 }], mine, DEAL.turn);
  }

  function startDeal(n) {
    dealAt = performance.now();
    for (let i = 0; i < n; i++) window.SoundFX.card((DEAL.start + i * DEAL.each + DEAL.fly) / 1000);
    window.SoundFX.card((DEAL.start + (n - 1) * DEAL.each + DEAL.fly + DEAL.rest + DEAL.spread) / 1000);
  }

  function render(room) {
    const g = room.game;
    if (!g) return;
    // Only for those who saw it begin, not after a refresh.
    const fresh = g.phase === "deal" && (before === "lobby" || before === "over");
    before = g.finished ? "over" : "match";
    if (g.phase === "deal" ? fresh : g.finished) dealAt = 0;
    if (fresh && !window.WBGUtil.still()) startDeal(g.players.length);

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
        if (p.faceUp) tags.push(meta(p.faceUp).name);
        if (g.phase === "deal" && p.ready) tags.push("✅ 확인");
        if (g.phase === "day" && p.voteReady) tags.push("⏭ 투표 동의");
        if (g.phase === "vote" && p.voted) tags.push("🗳️ 투표함");
        return `
          <div class="${cls.join(" ")} on-seat">
            <i class="on-mini ${p.faceUp ? "open" : ""}" ${p.faceUp ? 'title="공개된 카드"' : ""}>${p.faceUp ? meta(p.faceUp).icon : ""}</i>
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
    drawDeal(g);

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
      .sort((a, b) => wakeRank(a, g.vampireMode) - wakeRank(b, g.vampireMode))
      .map((id) => `<span class="on-chip" title="${esc(meta(id).desc)}">${meta(id).icon} ${esc(meta(id).name)}${counts[id] > 1 ? ` ×${counts[id]}` : ""}</span>`)
      .join("");
    const used = (g.players || []).length + 3;
    if ((g.deck || []).length > used) {
      $("on-deck").innerHTML += `<p class="muted small" style="margin:6px 0 0;width:100%">🎲 후보 ${g.deck.length}장 중 ${used}장만 무작위로 쓰였습니다. 어떤 카드가 빠졌는지는 아무도 모릅니다.</p>`;
    }
    // Newest at the bottom, and kept in sight unless someone scrolled up to read.
    const log = $("on-log");
    const atEnd = log.scrollHeight - log.scrollTop - log.clientHeight < 24;
    const top = log.scrollTop;
    log.innerHTML = (g.log || []).map((l) => `<div class="tb-log-item">${esc(l)}</div>`).join("");
    log.scrollTop = atEnd ? log.scrollHeight : top;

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
          <button type="button" class="tb-target-btn ${g.myReady ? "chosen" : ""}" id="on-vote-ready">${g.myReady ? "✅ 동의 취소" : "⏭ 투표로 넘어가기"}</button>
          <button type="button" class="tb-target-btn tb-clock-btn" data-day-clock="extend_day" ${g.changedDay ? "disabled" : ""}>+30초</button>
          <button type="button" class="tb-target-btn tb-clock-btn" data-day-clock="shorten_day" ${g.changedDay ? "disabled" : ""}>-30초</button></div>`);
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
    el.querySelectorAll("[data-day-clock]").forEach((b) => b.addEventListener("click", () => sendAction(b.dataset.dayClock)));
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

  // Step tutorial (shared guide): one example night, followed card by card, and
  // the vote after it.
  function openTutorial() {
    const G = window.Guide;
    const { yes, no, say, btn, seat } = G;
    const ALL = ["나", "민수", "지영", "하늘"];
    const CARD = { seer: ["🔮", "예언자"], robber: ["🦹", "강도"], wolf: ["🐺", "늑대인간"], trouble: ["🃏", "말썽쟁이"] };
    // The table: a card under each name. o.up: { name: card } face up.
    const table = (o = {}) =>
      `<div class="gd-seats">${ALL.map((n) => {
        const up = (o.up || {})[n];
        const [icon, label] = up ? CARD[up] : ["🂠", (o.note || {})[n] || "?"];
        return seat(n, { icon, note: label, cls: `${up === "wolf" ? "bad" : ""} ${(o.hot || []).includes(n) ? "hot" : ""} ${o.dead === n ? "dead" : ""}`, what: n === "나" && !o.me ? "" : o.what, off: o.off });
      }).join("")}</div>`;

    G.open({
      title: "🎓 하룻밤 늑대인간 튜토리얼",
      sub: "한밤의 늑대인간에서 영감을 받은 팬메이드 게임 (공식 아님)",
      steps: [
        {
          h: "밤 한 번, 투표 한 번",
          d: "카드를 한 장씩 받고 **3장은 가운데**에 엎어 둡니다. 밤이 한 번 지나면 토론하고, 투표 한 번으로 끝나요. 늑대를 **한 명이라도** 죽이면 마을 승리! 내 카드를 뒤집어 보세요.",
          play: {
            init: () => ({}),
            view: (s, done) =>
              table({ me: true, what: done ? "" : "flip", up: done ? { 나: "robber" } : {}, hot: done ? [] : ["나"], note: { 나: "눌러 보기" } }) + G.row(G.back(), G.back(), G.back()) + G.cap("가운데 3장: 아무도 갖지 않은 카드"),
            act: (s, what, n) => (n === "나" ? yes("나는 **강도**, 마을 편입니다. 이제 이 넷의 하룻밤을 따라가 볼게요. 늑대 카드가 가운데에 있을 수도 있습니다.") : no("남의 카드는 볼 수 없어요. **내 카드**를 누르세요.")),
            solve: [["flip", "나"]],
          },
        },
        {
          h: "🌙 밤: 강도의 차례",
          d: "밤에는 정해진 순서대로 능력을 씁니다. 강도는 **내 카드를 다른 사람 카드와 바꾸고** 새 카드를 봐요. 이번에는 **지영**과 바꿔 보세요.",
          play: {
            init: () => ({ part: 0 }),
            view: (s, done) =>
              table({ what: s.part ? "" : "rob", up: s.part ? { 나: "wolf", 지영: "robber" } : { 나: "robber" }, hot: s.part ? ["나", "지영"] : [] }) +
              G.row(btn("team", "village", "🧑 마을 편", "", done || !s.part), btn("team", "wolf", "🐺 늑대 편", done ? "on" : "", done || !s.part)),
            act(s, what, x) {
              if (what === "rob") {
                if (x !== "지영") return no("누구와도 바꿀 수 있지만, 이번 이야기에서는 **지영**을 골라 주세요.");
                s.part = 1;
                return say("앗, 지영의 카드는 **늑대인간**이었어요! 지영은 바뀐 줄 모릅니다. 그럼 지금 나는 **어느 편**일까요?");
              }
              if (x === "village") return no("처음엔 마을 편이었죠. 하지만 승패는 **마지막에 들고 있는 카드**로 정합니다.");
              return yes("늑대 카드를 들고 있으니 이제 늑대 편입니다! 능력은 처음 카드로 쓰지만, **편은 마지막 카드**로 정해요.");
            },
            solve: [["rob", "지영"], ["team", "wolf"]],
          },
        },
        {
          h: "🌙 말썽쟁이가 또 바꿨어요",
          d: "강도 다음은 말썽쟁이입니다. 하늘이 **나와 민수의 카드**를 몰래 맞바꿨어요. 나는 내 카드를 다시 볼 수 없습니다. **늑대 카드는 지금 누구**에게 있을까요?",
          play: {
            init: () => ({}),
            view: (s, done) =>
              table({ me: true, what: "who", off: done, up: done ? { 나: "seer", 민수: "wolf", 지영: "robber", 하늘: "trouble" } : {}, hot: done ? [] : ["나", "민수"] }) + G.row(G.chip("① 강도: 나 ⇄ 지영"), G.arrow(), G.chip("② 말썽쟁이: 나 ⇄ 민수", "gold")),
            act(s, what, n) {
              if (n === "나") return no("①까지는 맞아요. 하지만 ②에서 그 카드가 **다시 바뀌었습니다**.");
              if (n === "지영") return no("지영은 ①에서 늑대 카드를 나에게 뺏겼어요. 지금은 강도 카드를 들고 있습니다.");
              if (n === "하늘") return no("말썽쟁이는 남의 카드만 바꿔요. 하늘의 카드는 그대로입니다.");
              return yes("지영 → 나 → 민수! 나는 민수가 갖고 있던 **예언자** 카드를 받아 다시 마을 편이 됐어요. 하지만 나는 아직 이걸 모릅니다.");
            },
            solve: [["who", "민수"]],
          },
        },
        {
          h: "☀️ 토론하고 한 번에 투표",
          d: "아침입니다. 나는 내가 늑대라고 알고 있어요. 그런데 **하늘의 말이 사실이라면**? 세 사람의 말을 맞춰 보고, 늑대 카드를 든 사람에게 투표하세요.",
          play: {
            init: () => ({}),
            view: (s, done) =>
              `<div class="gd-says"><p><b>민수</b> 난 예언자야. 밤에 지영 카드를 봤는데 늑대였어!</p><p><b>지영</b> 아니야, 난 그냥 마을주민이야.</p><p><b>하늘</b> 난 말썽쟁이. 너랑 민수 카드를 바꿨어.</p></div>` +
              table({ what: "vote", off: done, up: done ? { 나: "seer", 민수: "wolf", 지영: "robber", 하늘: "trouble" } : {}, dead: done ? "민수" : "" }),
            act(s, what, n) {
              if (n === "지영") return no("민수의 말은 사실이지만, 그 뒤에 내가 지영의 늑대 카드를 **훔쳤어요**. 그 카드는 어디로 갔을까요?");
              if (n === "하늘") return no("하늘의 말이 사실이라면 하늘은 말썽쟁이 그대로예요.");
              return yes("민수가 늑대 카드를 들고 있었어요. **마을 승리!** 민수 자신도 몰랐던 일입니다. 누가 무엇을 했는지 순서대로 맞추는 것이 핵심이에요.");
            },
            solve: [["vote", "민수"]],
          },
        },
        {
          h: "승리 판정",
          d: "가장 표를 많이 받은 사람이 죽고, 동률이면 **모두** 죽습니다. 모두 1표씩이면 아무도 죽지 않아요. 플레이어 중에 늑대가 없다면 **아무도 죽지 않아야** 마을이 이깁니다.",
          v: () =>
            G.row(G.card("🧑", "마을", "village", "늑대 1명 이상 사망"), G.card("🐺", "늑대", "wolf", "늑대 전원 생존"), G.card("🪢", "무두장이", "tanner", "내가 죽음")) +
            G.cap("무두장이가 죽으면 늑대는 이길 수 없습니다"),
        },
        {
          h: "직업은 방장이 고릅니다",
          d: "처음에는 기본 카드로 해 보세요. 익숙해지면 확장 직업을 카드 단위로 넣을 수 있습니다. 직업과 표식·유물 설명은 게임 설명에 있어요. 이제 준비 끝!",
          v: () => G.row(G.card("🔮", "예언자"), G.card("🍺", "주정뱅이"), G.card("🥱", "불면증환자"), G.card("🤡", "하수인", "wolf")) + G.cap("인원보다 3장 많게 고르고, 더 많이 고르면 그중에서 무작위로 뽑습니다"),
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
    before = "";
    dealAt = 0;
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
    rulesModal: "modal-rules-onenight",
    brief: {
      lines: [
        "카드를 한 장씩 받고 밤을 **딱 한 번** 보냅니다. 밤새 누군가 내 카드를 바꿨을 수도 있어요.",
        "아침에 토론하고 **투표도 한 번**만 합니다. 표를 가장 많이 받은 사람이 죽어요.",
        "**마지막에 들고 있는 카드**가 내 편입니다. 늑대가 한 명이라도 죽으면 마을, 모두 살면 늑대가 이겨요.",
      ],
      pic: () => {
        const G = window.Guide;
        return G.row(G.card("🦹", "강도"), G.arrow("⇄"), G.card("🐺", "늑대인간", "wolf")) + G.row(G.chip("바꾸고 나면 강도가 늑대 편!", "bad"));
      },
    },
    options: { turnTimer: false, showTips: false, defaultMaxPlayers: 8 },
  });
})();
