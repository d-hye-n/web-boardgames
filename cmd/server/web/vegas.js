// 더 베가스 (vegas) table UI. Rendered by app.js when room.gameId === "vegas".
(function () {
  const $ = (id) => document.getElementById(id);
  const W = () => window.WBG;
  const esc = (s) => W().escapeHTML(s);
  const sendAction = (type, payload) => W().send({ type: "game_action", action: { type, payload: payload || {} } });

  // Made-up casinos, by number.
  const CASINOS = [
    ["럭키 문", "#8ab4ff"],
    ["네온 선인장", "#5fe3a1"],
    ["사막의 별", "#ffb35c"],
    ["로열 팰리스", "#c79bff"],
    ["골든 휠", "#ffd84d"],
    ["잭팟 타워", "#ff7d9c"],
  ];

  let lastRoom = null;
  let seenSeq = -1; // last roll animated
  let sentSeq = -1; // state my last click was about: ignore a second click

  // Money comes in units of $10,000.
  const won = (n) => (n ? `${n}만` : "0");
  const colorCls = (seat) => (seat < 0 ? "vg-cn" : `vg-c${seat}`);
  const die = (seat, face, cls = "") => `<span class="vg-die ${colorCls(seat)} ${cls}">${W().renderDiePips(face)}</span>`;
  const dice = (seat, face, n, cls = "") => Array.from({ length: n }, () => die(seat, face, cls)).join("");
  const note = (v) => `<span class="vg-note ${v >= 7 ? "high" : ""}">${won(v)}</span>`;
  const nameOf = (g, seat) => (seat < 0 ? "중립" : g.players[seat].name);

  // One send per game state, so a double click cannot act twice.
  function act(type, payload) {
    const g = lastRoom && lastRoom.game;
    if (!g || sentSeq === g.seq) return;
    if (sendAction(type, payload) !== false) sentSeq = g.seq;
  }
  const place = (casino) => act("place", { casino });

  // ==================== RENDER ====================
  function render(room) {
    lastRoom = room;
    const g = room.game;
    if (!g) return;
    const me = g.mySeat;
    sentSeq = -1; // also after a reconnect that lost the click

    $("vg-room-badge").textContent = `방 ${room.code}`;
    $("vg-round-badge").textContent = g.finished ? "게임 종료" : `${g.round} / ${g.rounds} 라운드`;
    $("vg-spectator-badge").classList.toggle("hidden", me >= 0);
    W().updateTimerBadge();

    const actor = g.turn >= 0 ? g.players[g.turn].name : "";
    let banner;
    if (g.finished) banner = "게임이 끝났습니다. 모두의 돈이 공개됐어요.";
    else if (g.phase === "payout") banner = `💵 <b>${g.round}라운드 정산</b> — 개수가 같은 사람은 탈락, 많은 순서대로 큰 지폐를 가져갑니다.`;
    else if (g.isMyTurn && g.phase === "roll") banner = "🎲 <b>내 차례</b>입니다. 주사위를 굴리세요.";
    else if (g.isMyTurn) banner = "놓을 숫자를 고르세요. 그 숫자의 주사위를 <b>모두</b> 놓습니다.";
    else banner = `${esc(actor)}님이 ${g.phase === "roll" ? "주사위를 굴릴 차례입니다…" : "놓을 카지노를 고르는 중…"}`;
    $("vg-banner").className = "turn-banner" + (g.isMyTurn ? " my-turn" : "");
    $("vg-banner-text").innerHTML = banner;

    renderCasinos(g);
    renderTray(g);
    renderPlayers(g);
    $("vg-log").innerHTML = (g.log || [])
      .slice()
      .reverse()
      .map((l) => `<div class="tb-log-item">${esc(l)}</div>`)
      .join("");

    if (g.finished) {
      W().renderResultModal(g);
      const top = g.standings[0];
      const tie = g.standings.length > 1 && g.standings[1].rank === 1;
      $("result-subtitle").textContent = tie ? `${top.scoreLabel} 동점` : `번 돈 ${top.scoreLabel}`;
    } else $("modal-result").classList.add("hidden");
  }

  // What the dice of one group are, in words.
  function groupText(o) {
    const own = o.reg + (o.big ? 1 : 0);
    const parts = [];
    if (own) parts.push(`내 주사위 ${own}개${o.big ? " (큰 것 포함)" : ""}`);
    if (o.white) parts.push(`중립 ${o.white}개`);
    return parts.join(" + ");
  }

  function renderCasinos(g) {
    const el = $("vg-casinos");
    el.innerHTML = g.casinos
      .map((c) => {
        const [name, neon] = CASINOS[c.num - 1];
        const opt = g.isMyTurn && g.roll.find((o) => o.casino === c.num);
        const pay = c.payout || [];
        const byPower = c.dice.slice().sort((a, b) => b.power - a.power);
        const piles = byPower
          .map((d) => {
            const p = pay.find((x) => x.seat === d.seat);
            const result = !p ? "" : p.tied ? `<em>탈락</em>` : p.note ? note(p.note) : "";
            return `<div class="vg-pile ${p && p.tied ? "tied" : ""}">
                <b>${d.power}</b>${d.big ? die(d.seat, c.num, "big") : ""}${dice(d.seat, c.num, d.count - (d.big ? 1 : 0))}
                <span class="vg-who">${esc(nameOf(g, d.seat))}</span>${result}
              </div>`;
          })
          .join("");
        const tag = opt ? "button" : "div";
        const cls = `vg-casino ${g.last && g.last.casino === c.num ? "last" : ""}`;
        return `<${tag} ${opt ? `type="button" data-casino="${c.num}"` : ""} class="${cls}" style="--neon:${neon}">
            <div class="vg-casino-head"><span class="vg-num">${c.num}</span><span>${name}</span></div>
            <div class="vg-notes">${c.notes.map(note).join("")}</div>
            <div class="vg-piles">${piles}</div>
            ${opt ? `<div class="vg-add">▶ ${groupText(opt)} 놓기</div>` : ""}
          </${tag}>`;
      })
      .join("");
    el.querySelectorAll("[data-casino]").forEach((b) => b.addEventListener("click", () => place(Number(b.dataset.casino))));
  }

  function renderTray(g) {
    const el = $("vg-tray");
    const fresh = g.phase === "place" && g.seq !== seenSeq;
    seenSeq = g.seq;
    el.classList.remove("rolling");
    if (g.finished) {
      el.innerHTML = `<b>🏆 최종 결과가 나왔습니다.</b>`;
      return;
    }
    if (g.phase === "payout") {
      const mine = g.mySeat >= 0 ? g.players[g.mySeat] : null;
      const gain = g.casinos.flatMap((c) => c.payout || []).filter((p) => p.seat === g.mySeat && p.note);
      const label = g.round === g.rounds ? "최종 결과 보기" : "다음 라운드";
      el.innerHTML = !mine
        ? `<b>잠시 뒤 넘어갑니다.</b>`
        : `<div>이번 라운드에 번 돈: ${gain.length ? gain.map((p) => note(p.note)).join(" ") : "<b>없음</b>"}</div>
          ${
            mine.ready
              ? `<span class="muted">다른 사람을 기다리는 중… (잠시 뒤 자동으로 넘어갑니다)</span>`
              : `<button type="button" class="btn btn-gold" id="vg-next">${label}</button>`
          }`;
      const nb = $("vg-next");
      if (nb) nb.addEventListener("click", () => sendAction("next"));
      return;
    }
    if (g.phase === "roll") {
      const p = g.players[g.turn];
      const hand = `${p.big ? die(p.seat, 0, "big") : ""}${dice(p.seat, 0, p.reg)}${dice(-1, 0, p.white)}`;
      el.innerHTML = `<div class="vg-group-dice">${hand}</div>
        ${g.isMyTurn ? `<button type="button" class="btn btn-gold btn-roll" id="vg-roll">🎲 주사위 굴리기</button>` : ""}`;
      const rb = $("vg-roll");
      if (rb) rb.addEventListener("click", () => act("roll"));
      return;
    }
    el.innerHTML = g.roll
      .map((o) => {
        const tag = g.isMyTurn ? "button" : "div";
        const tip = o.expect === undefined ? "" : `<small class="vg-tip">${o.best ? "👍 추천 · " : ""}예상 ${o.expect.toFixed(1)}만</small>`;
        return `<${tag} ${g.isMyTurn ? `type="button" data-casino="${o.casino}"` : ""} class="vg-group ${o.best ? "best" : ""}">
            <span class="vg-group-dice">${o.big ? die(g.turn, o.casino, "lg big") : ""}${dice(g.turn, o.casino, o.reg, "lg")}${dice(-1, o.casino, o.white, "lg")}</span>
            <small>${o.casino}번 카지노</small>${tip}
          </${tag}>`;
      })
      .join("");
    if (fresh) {
      void el.offsetWidth; // restart the animation for a new roll
      el.classList.add("rolling");
    }
    el.querySelectorAll("[data-casino]").forEach((b) => b.addEventListener("click", () => place(Number(b.dataset.casino))));
  }

  function renderPlayers(g) {
    $("vg-players").innerHTML = g.players
      .map((p) => {
        const left = p.reg + p.white + (p.big ? 1 : 0);
        const badges = [];
        if (g.phase === "payout" && p.ready && !p.isBot) badges.push(`<span class="badge badge-ready">확인</span>`);
        if (p.seat === g.starter && !g.finished) badges.push(`<span class="badge badge-host">시작</span>`);
        const money = p.money >= 0 ? `💰 <b>${p.money ? `${p.money}만 달러` : "0달러"}</b> · 지폐 ${p.notes}장` : `💰 지폐 ${p.notes}장 (금액 비공개)`;
        return `<div class="vg-player ${colorCls(p.seat)} ${p.seat === g.turn ? "acting" : ""}">
            <div class="vg-player-head"><span>${p.isBot ? "🤖 " : ""}${esc(p.name)}${p.seat === g.mySeat ? " (나)" : ""}</span><span>${badges.join("")}</span></div>
            <div class="vg-player-dice">${
              left
                ? `${p.big ? die(p.seat, 0, "big") : ""}${dice(p.seat, 0, p.reg)}${dice(-1, 0, p.white)}`
                : `<span class="muted small">주사위를 다 썼습니다</span>`
            }</div>
            <div class="small">${money}</div>
          </div>`;
      })
      .join("");
  }

  function reset() {
    lastRoom = null;
    seenSeq = -1;
    sentSeq = -1;
  }

  // Space rolls, 1-6 places.
  document.addEventListener("keydown", (e) => {
    const room = W() && W().room;
    if (!room || room.gameId !== "vegas" || room.status !== "playing" || !room.game || !room.game.isMyTurn) return;
    if (e.repeat || e.ctrlKey || e.metaKey || e.altKey || /^(INPUT|TEXTAREA|SELECT)$/.test(e.target.tagName)) return;
    if (document.querySelector(".modal:not(.hidden)")) return;
    const g = room.game;
    if (e.code === "Space" && g.phase === "roll") {
      e.preventDefault();
      act("roll");
    } else if (/^[1-6]$/.test(e.key) && g.phase === "place" && g.roll.some((o) => o.casino === Number(e.key))) {
      place(Number(e.key));
    }
  });

  // ==================== LOBBY ====================
  function renderLobby(room) {
    const wrap = $("lobby-vegas-options");
    if (!wrap) return;
    const show = room.gameId === "vegas";
    wrap.classList.toggle("hidden", !show);
    if (!show) return;
    const isHost = room.hostId === room.myId;
    const o = room.gameOptions || {};
    const opts = { neutral: !!o.neutral, biggie: !!o.biggie };
    const few = room.players.length <= 3 && !opts.neutral;
    const row = (key, title, desc) => `<label><input type="checkbox" data-vg-opt="${key}" ${opts[key] ? "checked" : ""} ${isHost ? "" : "disabled"} />
          <span><b>${title}</b> — ${desc}</span></label>`;
    wrap.innerHTML = `
      <div class="tabula-lobby-head"><strong>🎰 더 베가스 설정</strong>
        ${few ? `<span class="tabula-balance">2~3명이면 중립 주사위를 켜는 걸 권해요</span>` : ""}</div>
      <div class="rb-toggles">
        ${row("neutral", "중립 주사위", "흰 주사위를 함께 굴려 놓습니다. 가상의 플레이어처럼 돈을 가로채거나 동점을 만들어요")}
        ${row("biggie", "큰 주사위", "각자 주사위 하나가 큰 주사위로 바뀝니다. 정산할 때 2개로 쳐요")}
      </div>`;
    if (!isHost) return;
    wrap.querySelectorAll("[data-vg-opt]").forEach((box) =>
      box.addEventListener("change", () => {
        opts[box.dataset.vgOpt] = box.checked;
        W().send({ type: "update_settings", gameOptions: opts });
      })
    );
  }

  // ==================== TUTORIAL ====================
  function openTutorial() {
    const G = window.Guide;
    G.open({
      title: "🎓 더 베가스 튜토리얼",
      sub: "라스베가스에서 영감을 받은 팬메이드 게임 (공식 아님)",
      steps: [
        {
          h: "카지노 6곳, 지폐가 걸려 있어요",
          d: "카지노는 1번부터 6번까지, 주사위 눈과 짝이 맞습니다. 라운드마다 카지노에 **합계 5만 달러 이상**의 지폐가 깔려요. 4라운드 동안 돈을 가장 많이 번 사람이 이깁니다.",
          v: () => G.row(G.chip("1번"), note(8), G.chip("2번"), note(4), note(3), G.chip("3번"), note(6)) + G.cap("지폐는 1만~9만 달러"),
        },
        {
          h: "남은 주사위를 모두 굴리기",
          d: "각자 **주사위 8개**를 가지고 시작합니다. 내 차례가 되면 남은 주사위를 전부 굴려요.",
          v: () => G.row([2, 2, 2, 3, 5, 5, 6, 6].map((f) => die(0, f, "lg")).join("")),
        },
        {
          h: "숫자 하나를 골라 전부 놓기",
          d: "나온 숫자 중 하나를 고르고, 그 숫자의 주사위를 **모두** 같은 번호의 카지노에 놓습니다. 일부만 놓거나 차례를 넘길 수는 없어요.",
          v: () => G.row(dice(0, 2, 3, "lg"), G.arrow(), G.chip("2번 카지노", "gold")) + G.cap("2를 고르면 2가 나온 3개를 다 놓아요"),
        },
        {
          h: "많이 놓은 순서대로 큰 지폐",
          d: "모두의 주사위가 떨어지면 정산합니다. 카지노마다 주사위가 **가장 많은 사람이 가장 큰 지폐**, 다음 사람이 그다음 지폐를 가져가요. 한 곳에서 한 사람이 한 장씩입니다.",
          v: () => G.row(dice(0, 2, 4), G.arrow(), note(8)) + G.row(dice(1, 2, 2), G.arrow(), note(3)),
        },
        {
          h: "💥 개수가 같으면 서로 탈락",
          d: "가장 중요한 규칙이에요. 한 카지노에서 **개수가 같은 사람들은 모두 탈락**합니다. 큰돈을 두고 둘이 다투다가 하나만 놓은 사람이 가져가기도 해요.",
          v: () =>
            G.row(dice(0, 4, 3), G.chip("탈락", "bad"), dice(1, 4, 3), G.chip("탈락", "bad")) +
            G.row(dice(2, 4, 1), G.arrow(), note(9), G.chip("1개로 9만!", "good")),
        },
        {
          h: "방 설정: 중립 주사위와 큰 주사위",
          d: "**중립 주사위**(흰색)는 내 주사위와 함께 굴려 놓지만, 정산할 때는 가상의 플레이어로 칩니다. 상대를 동점으로 떨어뜨리는 데 써 보세요. 2~3명이면 켜는 걸 권해요. **큰 주사위**는 2개로 칩니다.",
          v: () => G.row(dice(0, 5, 2, "lg"), die(-1, 5, "lg"), G.chip("함께 놓기")) + G.row(die(0, 5, "lg big"), G.arrow("="), dice(0, 5, 2, "lg")),
        },
        {
          h: "조작과 팁",
          d: "**스페이스바**로 굴리고 **숫자키 1~6**으로 놓을 수 있어요. 다른 사람이 번 돈은 끝날 때까지 장수만 보입니다. AI 봇과 할 때 팁을 켜면 숫자마다 예상 수입을 보여 줘요.",
          v: () => G.row(G.chip("Space 굴리기"), G.chip("1~6 놓기"), G.chip("👍 추천 · 예상 9.4만", "good")),
        },
      ],
    });
  }

  window.GameRegistry.register({
    id: "vegas",
    // Lobby badge: a die under a neon arch (original art).
    icon: `<rect width="40" height="40" rx="10" fill="#1a1030"/>
      <path d="M6 32V19a14 14 0 0 1 28 0v13" fill="none" stroke="#ff7d9c" stroke-width="2.6" stroke-linecap="round"/>
      <path d="M10.5 32V20a9.5 9.5 0 0 1 19 0v12" fill="none" stroke="#ffd84d" stroke-width="1.8" stroke-linecap="round"/>
      <rect x="13.5" y="19" width="13" height="13" rx="3" fill="#f8f5ec"/>
      <circle cx="17" cy="22.5" r="1.5" fill="#1a1030"/><circle cx="23" cy="22.5" r="1.5" fill="#1a1030"/>
      <circle cx="20" cy="25.5" r="1.5" fill="#e5484d"/>
      <circle cx="17" cy="28.5" r="1.5" fill="#1a1030"/><circle cx="23" cy="28.5" r="1.5" fill="#1a1030"/>`,
    view: "vegas",
    prefix: "vg",
    render,
    renderLobby,
    reset,
    rulesModal: "modal-rules-vegas",
    openTutorial,
    options: { defaultMaxPlayers: 4 },
  });
})();
