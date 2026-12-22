// 흑백 숫자 대결 (bwduel) table UI. Rendered by app.js when room.gameId === "bwduel".
(function () {
  const { $, W, esc, sendAction } = window.WBGUtil;

  let lastRoom = null;
  let pick = 0;
  let pickKey = "";
  let seenRounds = -1;
  let resultUntil = 0;
  let resultTimer = 0;
  let revRound = -1; // round shown while going over a finished match

  const colorOf = (n) => (n % 2 === 1 ? 0 : 1); // odd black, even white
  const CNAME = ["흑", "백"];

  // A tile: color 0 black / 1 white, num 0 = face down.
  function tile(color, num, cls = "", attrs = "") {
    const tag = attrs.includes("data-") ? "button" : "span";
    return `<${tag} ${tag === "button" ? 'type="button"' : ""} class="bw-tile ${color ? "white" : "black"} ${cls}" ${attrs}><b>${num > 0 ? num : ""}</b></${tag}>`;
  }

  // ==================== RENDER ====================
  function render(room) {
    lastRoom = room;
    const g = room.game;
    if (!g) return;
    const me = g.mySeat;
    const opp = me >= 0 ? 1 - me : 1;
    const view = me >= 0 ? me : 0;
    const myTurn = me >= 0 && g.actor === me && !g.finished;
    const key = `${g.round}|${g.phase}`;
    if (key !== pickKey) {
      pickKey = key;
      pick = 0;
    }
    if (seenRounds >= 0 && g.history.length > seenRounds && window.SoundFX) {
      const r = g.history[g.history.length - 1];
      r.winner === me ? window.SoundFX.bonus() : r.winner < 0 ? window.SoundFX.turn() : window.SoundFX.hold(false);
    }
    const reveal = seenRounds >= 0 && g.history.length > seenRounds;
    if (reveal) {
      // Keep the result on stage for a moment, even if the next tile is led at once.
      resultUntil = Date.now() + 2000;
      clearTimeout(resultTimer);
      resultTimer = setTimeout(() => lastRoom && !lastRoom.game.finished && render(lastRoom), 2050);
    }
    seenRounds = g.history.length;

    $("bw-room-badge").textContent = `방 ${room.code}`;
    $("bw-round-badge").textContent = g.finished ? "게임 종료" : `${g.round} / 9 라운드`;
    $("bw-spectator-badge").classList.toggle("hidden", me >= 0);
    W().updateTimerBadge();

    const actorName = g.actor >= 0 ? g.players[g.actor].name : "";
    let banner;
    if (g.finished) banner = "게임이 끝났습니다. 모든 숫자가 공개됐어요.";
    else if (myTurn && g.phase === "lead") banner = "⚔️ 내가 <b>선</b>입니다. 낼 타일을 고르세요. 상대는 색만 보게 돼요.";
    else if (myTurn) banner = `상대가 <b>${CNAME[g.leadColor]}</b> 타일을 냈습니다. 이길 수 있는 타일로 받아치거나, 작은 수를 버리세요.`;
    else banner = `${esc(actorName)}님이 ${g.phase === "lead" ? "선으로 낼 타일을" : "받아칠 타일을"} 고르는 중…`;
    $("bw-banner").className = "turn-banner" + (myTurn ? " my-turn" : "");
    $("bw-banner-text").innerHTML = banner;

    renderScore(g, view, opp);
    if (!g.finished) revRound = -1;
    else if (revRound < 0 || revRound >= g.history.length) revRound = g.history.length - 1;
    renderArena(g, me, view, opp, reveal);
    if (g.finished) renderReview(g, me, view, opp);
    else renderHand(g, me, view, myTurn);
    renderHistory(g, me, view);
    renderTip(g);
    $("bw-log").innerHTML = (g.log || [])
      .slice()
      .reverse()
      .map((l) => `<div class="tb-log-item">${esc(l)}</div>`)
      .join("");

    if (g.finished) W().renderResultModal(g);
    else $("modal-result").classList.add("hidden");
  }

  function backs(p) {
    return (
      Array.from({ length: p.black }, () => tile(0, 0, "sm")).join("") + Array.from({ length: p.white }, () => tile(1, 0, "sm")).join("")
    );
  }

  function renderScore(g, view, opp) {
    const card = (p, who) => `<div class="bw-side ${g.actor === p.seat && !g.finished ? "acting" : ""}">
        <div class="bw-side-head">
          <span class="bw-name">${p.isBot ? "🤖 " : ""}${esc(p.name)}${who}</span>
          ${g.leader === p.seat && !g.finished ? `<span class="badge badge-host">선</span>` : ""}
        </div>
        <div class="bw-wins">${"●".repeat(p.wins)}<span>${"○".repeat(Math.max(0, 5 - p.wins))}</span></div>
        <div class="bw-backs">${backs(p)}</div>
        <div class="muted small">남은 타일 흑 ${p.black} · 백 ${p.white}</div>
      </div>`;
    const a = g.players[opp];
    const b = g.players[view];
    $("bw-score").innerHTML =
      card(a, g.mySeat >= 0 ? " (상대)" : "") + `<div class="bw-vs"><b>${a.wins}</b> : <b>${b.wins}</b></div>` + card(b, g.mySeat >= 0 ? " (나)" : "");
  }

  // The stage always has both seats: the other side on the dark half, mine on
  // the light half. `reveal` flips the tiles of a round that just ended.
  function renderArena(g, me, view, opp, reveal) {
    const lead = `<em class="bw-lead">선</em>`;
    const seat = (s, body, cls = "", isLead = false) =>
      `<div class="bw-slot ${s === opp ? "far" : "near"} ${cls}"><small>${esc(g.players[s].name)}${isLead ? lead : ""}</small>${body}</div>`;
    const ghost = `<span class="bw-tile ghost big"><b>?</b></span>`;
    const vs = `<div class="bw-versus" aria-hidden="true">VS</div>`;
    let html = "";
    if (g.phase === "follow" && Date.now() >= resultUntil) {
      const at = (s) => (s === g.leader ? seat(s, tile(g.leadColor, 0, "big"), "", true) : seat(s, ghost, "empty"));
      html = `${at(opp)}${vs}${at(view)}<div class="bw-result">${esc(g.players[g.leader].name)}님이 ${CNAME[g.leadColor]} 타일을 냈습니다</div>`;
    } else if (g.history.length) {
      const r = g.history[g.finished ? revRound : g.history.length - 1];
      const res = r.winner < 0 ? "무승부" : r.winner === me ? "내가 이겼어요!" : me < 0 ? `${esc(g.players[r.winner].name)}님 승리` : "상대가 이겼어요";
      const side = (s) =>
        seat(s, tile(r.colors[s], r.tiles[s], `big ${reveal ? "flip" : ""}`), r.winner === s ? "won" : r.winner < 0 ? "" : "lost", s === r.leader);
      html = `${side(opp)}${vs}${side(view)}<div class="bw-result ${r.winner === me ? "good" : r.winner < 0 ? "" : "bad"}">${r.no}라운드 · ${res}</div>`;
    } else {
      const at = (s) => seat(s, ghost, "empty", s === g.leader);
      html = `${at(opp)}${vs}${at(view)}<div class="bw-result">첫 라운드 — ${esc(g.players[g.leader].name)}님이 선</div>`;
    }
    $("bw-arena").innerHTML = html;
  }

  function renderHand(g, me, view, myTurn) {
    const el = $("bw-hand");
    if (me < 0) {
      el.innerHTML = `<p class="muted small center">관전 중에는 손패가 보이지 않습니다.</p>`;
      return;
    }
    const hand = g.players[me].hand;
    el.innerHTML = `<div class="bw-hand-row">${hand
      .map((n) => tile(colorOf(n), n, `${myTurn ? "pickable" : ""} ${pick === n ? "sel" : ""}`, myTurn ? `data-tile="${n}"` : ""))
      .join("")}</div>
      <button type="button" class="btn btn-primary" id="bw-play" ${myTurn && pick ? "" : "disabled"}>${!myTurn ? "상대 차례" : pick ? `${CNAME[colorOf(pick)]} ${pick} 내기` : "타일을 고르세요"}</button>`;
    el.querySelectorAll("[data-tile]").forEach((b) =>
      b.addEventListener("click", () => {
        const n = Number(b.dataset.tile);
        pick = pick === n ? 0 : n;
        if (window.SoundFX) window.SoundFX.hold(!!pick);
        render(lastRoom);
      })
    );
    const pb = $("bw-play");
    if (pb)
      pb.addEventListener("click", () => {
        if (!pick) return;
        sendAction("play", { tile: pick });
        pick = 0;
      });
  }

  // Going over the match: both hands as they stood in the chosen round.
  function renderReview(g, me, view, opp) {
    const now = g.history[revRound];
    const score = (s) => g.history.slice(0, revRound + 1).filter((r) => r.winner === s).length;
    const row = (s) => {
      const usedAt = {};
      g.history.forEach((r, i) => (usedAt[r.tiles[s]] = i));
      const tiles = Array.from({ length: 9 }, (_, i) => i + 1)
        .map((n) => tile(colorOf(n), n, `rev ${usedAt[n] === revRound ? "now" : usedAt[n] < revRound ? "used" : ""}`))
        .join("");
      return `<div class="bw-rev-row"><small>${esc(g.players[s].name)}${s === me ? " (나)" : ""} · ${score(s)}승</small><div>${tiles}</div></div>`;
    };
    const el = $("bw-hand");
    el.innerHTML = `<div class="bw-rev">
        <div class="bw-rev-nav">
          <button type="button" class="btn btn-sm btn-secondary" data-rev="${revRound - 1}" ${revRound ? "" : "disabled"}>◀ 이전</button>
          <b>${now.no} / ${g.history.length} 라운드</b>
          <button type="button" class="btn btn-sm btn-secondary" data-rev="${revRound + 1}" ${revRound < g.history.length - 1 ? "" : "disabled"}>다음 ▶</button>
        </div>
        ${row(opp)}${row(view)}
        <p class="muted small">노란 테두리는 이 라운드에 낸 타일, 흐린 타일은 이미 쓴 타일입니다.</p>
      </div>`;
    el.querySelectorAll("[data-rev]").forEach((b) =>
      b.addEventListener("click", () => {
        revRound = Number(b.dataset.rev);
        render(lastRoom);
      })
    );
  }

  function renderHistory(g, me, view) {
    const opp = 1 - view;
    const rows = g.history
      .map((r) => {
        const cell = (s) => `${tile(r.colors[s], r.tiles[s], "xs")}${s === r.leader ? "<sup>선</sup>" : ""}`;
        const res = r.winner < 0 ? "무" : r.winner === view ? (me >= 0 ? "승" : g.players[view].name) : me >= 0 ? "패" : g.players[opp].name;
        const maybe = r.maybe && r.maybe.length ? `<span class="muted small">${r.maybe.join("·")}</span>` : "";
        return `<tr class="${r.winner === view ? "won" : r.winner < 0 ? "" : "lost"}"><td>${r.no}</td><td>${cell(view)}</td><td>${cell(opp)} ${maybe}</td><td><b>${esc(res)}</b></td></tr>`;
      })
      .join("");
    // Nine lines from the start: the table does not grow round by round.
    const rest = Array.from({ length: Math.max(0, 9 - g.history.length) }, (_, i) => `<tr class="todo"><td>${g.history.length + i + 1}</td><td></td><td></td><td></td></tr>`).join("");
    $("bw-history").innerHTML =
      `<table class="bw-table"><thead><tr><th>R</th><th>${me >= 0 ? "나" : esc(g.players[view].name)}</th><th>${me >= 0 ? "상대 (가능한 수)" : esc(g.players[opp].name)}</th><th>결과</th></tr></thead><tbody>${rows}${rest}</tbody></table>`;
  }

  function renderTip(g) {
    const el = $("bw-tip");
    const t = g.tip;
    window.WBGUtil.tipSlot(el, !!t && !g.finished, lastRoom);
    if (!t || g.finished) {
      el.innerHTML = "";
      return;
    }
    const bar = (p) => `<span class="bw-prob" style="--p:${Math.round(p.p * 100)}%">${tile(colorOf(p.n), p.n, "xs")}<i></i><em>${Math.round(p.p * 100)}%</em></span>`;
    el.innerHTML = `<h3>💡 추리 도우미</h3>
      <div class="muted small">${t.leadMaybe ? `상대가 낸 ${CNAME[g.leadColor]} 타일 후보` : "상대가 타일을 내면 후보가 여기에 나와요"}</div>
      <div class="bw-probs">${t.leadMaybe ? t.leadMaybe.map(bar).join("") : ""}</div>
      <div class="muted small">상대가 아직 가지고 있을 타일</div>
      <div class="bw-probs">${t.holds.map(bar).join("")}</div>`;
  }

  function reset() {
    pick = 0;
    pickKey = "";
    seenRounds = -1;
    revRound = -1;
    lastRoom = null;
    resultUntil = 0;
    clearTimeout(resultTimer);
  }

  // ==================== TUTORIAL ====================
  function openTutorial() {
    const G = window.Guide;
    G.open({
      title: "🎓 흑백 숫자 대결 튜토리얼",
      sub: "더 지니어스 '구룡투'에서 영감을 받은 팬메이드 게임 (공식 아님)",
      steps: [
        {
          h: "1-9 타일, 홀수는 흑 · 짝수는 백",
          d: "두 사람이 똑같이 1-9 타일을 가지고 시작합니다. **홀수(1·3·5·7·9)는 흑**, **짝수(2·4·6·8)는 백**이에요. 한 번 낸 타일은 다시 못 씁니다.",
          v: () => G.row(...[1, 2, 3, 4, 5, 6, 7, 8, 9].map((n) => tile(colorOf(n), n))),
        },
        {
          h: "선이 먼저 한 장",
          d: "**선**인 사람이 타일을 엎어서 냅니다. 상대에게는 **색만** 보여요. 흑이면 1·3·5·7·9 중 하나라는 뜻이죠.",
          v: () => G.row(tile(0, 0, "big"), G.arrow(), G.chip("흑이니까 1·3·5·7·9 중 하나")),
        },
        {
          h: "후가 받아치기",
          d: "상대는 그 색을 보고 자기 타일을 냅니다. **큰 수가 1승**, 같으면 무승부예요. 상대에게 남은 흑은 **1·3·5뿐**입니다. **확실히 이기면서 큰 타일은 아끼려면** 무엇을 내야 할까요?",
          play: {
            init: () => ({ at: 0 }),
            view: (s, done) =>
              G.row(tile(0, 0, "big"), G.chip("vs"), s.at ? tile(1, s.at, `big ${done ? "won" : ""}`) : G.chip("내 타일은?")) +
              G.row(...[2, 6, 8].map((n) => `<button type="button" class="gd-pick" data-gd="put" data-arg="${n}" aria-label="백 ${n}" ${done ? "disabled" : ""}>${tile(1, n)}</button>`)) +
              G.cap("내 손에 남은 백: 2 · 6 · 8"),
            act(s, what, n) {
              s.at = Number(n);
              if (n === "2") return G.no("2로는 흑 1밖에 못 이겨요. 상대가 3이나 5를 냈다면 집니다.");
              if (n === "8") return G.no("이기기는 하지만 아까워요. **더 작은 수**로도 확실히 이길 수 있습니다.");
              return G.yes("6이면 1·3·5를 모두 이기고, 8은 다음에 쓸 수 있어요. 반대로 질 것 같을 때는 **가장 작은 타일을 버리세요**.");
            },
            solve: [["put", 6]],
          },
        },
        {
          h: "숫자는 끝까지 비밀",
          d: "승패만 알려 주고 **숫자는 공개하지 않습니다**. 그래도 추리할 수 있어요. 첫 라운드에 내 6이 상대의 흑을 이겼습니다. 그 흑이 **될 수 있는 숫자를 모두** 고르고 확인하세요.",
          play: {
            init: () => ({ on: [] }),
            view: (s, done) =>
              G.row(tile(1, 6, "won"), G.chip("승", "good"), tile(0, 0)) +
              G.row(...[1, 3, 5, 7, 9].map((n) => G.btn("num", n, n, s.on.includes(n) ? "on" : "", done))) +
              G.btn("check", "", "확인", "gold", done || !s.on.length),
            act(s, what, arg) {
              if (what === "num") {
                const n = Number(arg);
                s.on = s.on.includes(n) ? s.on.filter((x) => x !== n) : [...s.on, n];
                return null;
              }
              if (s.on.some((n) => n > 6)) return G.no("7이나 9였다면 내 6이 졌을 거예요.");
              if (s.on.length < 3) return G.no("더 있어요. 6보다 작은 홀수를 모두 골라 보세요.");
              return G.yes("1·3·5 중 하나! 그렇다면 상대는 **7과 9를 아직 갖고 있어요**. 라운드가 쌓일수록 상대 패가 좁혀집니다.");
            },
            solve: [["num", 1], ["num", 3], ["num", 5], ["check"]],
          },
        },
        {
          h: "이긴 사람이 다음 선 · 먼저 5승",
          d: "라운드를 이긴 사람이 다음 라운드의 선이 되고, 무승부면 선이 그대로입니다. **먼저 5승**하면 승리(9라운드 뒤엔 승수가 많은 쪽). 팁을 켜두면 상대 패를 확률로 추리해 줘요.",
          v: () => G.row(G.chip("●●●●●", "gold"), G.chip("🏆 승리")),
        },
      ],
    });
  }

  window.GameRegistry.register({
    id: "bwduel",
    // Lobby badge: a black and a white tile (original art).
    icon: `<rect width="40" height="40" rx="10" fill="#1f2937"/>
      <rect x="6" y="10" width="13" height="20" rx="3" fill="#0b0f19" stroke="#e5e7eb" stroke-width="1.4"/>
      <rect x="21" y="10" width="13" height="20" rx="3" fill="#f8f5ec"/>
      <text x="12.5" y="25" text-anchor="middle" font-size="11" font-weight="900" fill="#f8f5ec" font-family="sans-serif">9</text>
      <text x="27.5" y="25" text-anchor="middle" font-size="11" font-weight="900" fill="#0b0f19" font-family="sans-serif">8</text>`,
    view: "bwduel",
    prefix: "bw",
    render,
    reset,
    rulesModal: "modal-rules-bwduel",
    openTutorial,
    brief: {
      lines: [
        "두 사람이 똑같이 **1-9 타일**을 가지고 한 장씩 냅니다. 홀수는 흑, 짝수는 백이에요.",
        "**큰 수가 1승**입니다. 상대가 낸 타일은 색만 보이고, 숫자는 끝까지 알려 주지 않아요.",
        "색과 승패로 상대의 남은 타일을 추리해 **먼저 5승**하면 이깁니다.",
      ],
      pic: () => {
        const G = window.Guide;
        return G.row(tile(0, 0, "big"), G.chip("vs"), tile(1, 6, "big")) + G.row(G.chip("6이 이겼다면 흑은 1·3·5", "gold"));
      },
    },
    options: { defaultMaxPlayers: 2 },
  });
})();
