// Splendor table UI. Rendered by app.js when room.gameId === "splendor".
(function () {
  const { $, W, esc, sendAction, newcomers } = window.WBGUtil;
  const newCards = newcomers(600); // dealt to the board or to my reserve
  const newCounts = newcomers(750); // numbers that just changed, whoever did it

  const GEMS = ["white", "blue", "green", "red", "black"];
  const GEM_LABEL = {
    white: "다이아",
    blue: "사파이어",
    green: "에메랄드",
    red: "루비",
    black: "오닉스",
    gold: "황금",
  };

  let lastRoom = null;
  let draftKey = "";
  let selColors = []; // selected bank colors for "take 3 different"
  let discardSel = {}; // color -> count to discard
  let tipNow = null; // current tip when shown (highlights its card / colors)
  let lastMine = false; // play the turn chime only when my turn starts


  function nameOf(g, id) {
    const p = g.players.find((x) => x.id === id);
    return p ? p.name : "?";
  }

  function costPips(cost) {
    if (!cost || cost.length === 0) return `<span class="sp-cost sp-free">무료</span>`;
    return cost.map((c) => `<span class="sp-cost sp-${c.color}">${c.count}</span>`).join("");
  }

  // ==================== RENDER ====================
  function render(room) {
    lastRoom = room;
    const g = room.game;
    if (!g) return;
    const mine = !!g.isMyTurn && !room.isSpectator;

    const key = `${g.round}|${g.currentPlayerId}|${g.phase}`;
    if (key !== draftKey) {
      draftKey = key;
      selColors = [];
      discardSel = {};
    }

    $("sp-room-badge").textContent = `방 ${room.code}`;
    $("sp-round-badge").textContent = `R ${g.round}`;
    $("sp-win-badge").textContent = `목표 ${g.winPoints}점`;
    $("sp-spectator-badge").classList.toggle("hidden", !room.isSpectator);

    tipNow = mine && room.showTips && g.tip ? g.tip : null;
    if (mine && !lastMine && g.phase === "action") window.SoundFX.turn();
    lastMine = mine;

    const meNow = g.players.find((p) => p.id === room.myId);
    const deck = GEMS.concat(["gold"]);
    newCards.see(room.code, [...g.board.flatMap((row) => row.filter(Boolean).map((c) => `b${c.id}`)), ...((meNow && meNow.reserved) || []).map((c) => `r${c.id}`)], 60);
    newCounts.see(room.code, [
      ...deck.map((c) => `bank|${c}|${g.bank[c] || 0}`),
      ...g.players.flatMap((p) => [`${p.id}|pts|${p.points}`, ...deck.flatMap((c) => [`${p.id}|t|${c}|${p.tokens[c] || 0}`, `${p.id}|b|${c}|${p.bonuses[c] || 0}`])]),
    ]);
    renderBanner(g, mine);
    renderNobles(g);
    renderBoard(g, mine);
    renderBank(g, mine);
    renderMyStrip(g);
    renderActionBar(g, mine);
    renderPlayers(g, room.myId);
    renderReserved(g, room.myId, mine);
    renderTip(g, mine, room.showTips);
    W().updateTimerBadge();

    if (g.phase === "finished") W().renderResultModal(g);
    else $("modal-result").classList.add("hidden");
  }

  function renderBanner(g, mine) {
    const banner = $("sp-banner");
    const text = $("sp-banner-text");
    banner.className = "turn-banner" + (mine ? " my-turn" : "");
    const cur = nameOf(g, g.currentPlayerId);
    if (g.phase === "finished") {
      text.textContent = "🎊 게임 종료! 결과를 확인하세요.";
    } else if (g.phase === "discard") {
      text.textContent = mine ? `토큰이 10개를 넘었습니다. ${g.discardNeed}개를 반납하세요.` : `${cur}님이 토큰을 반납하는 중입니다.`;
    } else if (g.phase === "noble") {
      text.textContent = mine ? "방문할 귀족을 선택하세요." : `${cur}님이 귀족을 선택하는 중입니다.`;
    } else if (mine) {
      text.textContent = "⭐ 내 차례! 토큰을 가져오거나 카드를 구매·예약하세요.";
    } else {
      text.textContent = `${cur}님의 차례입니다...`;
    }
  }

  function renderNobles(g) {
    $("sp-nobles").innerHTML = g.nobles
      .map(
        (n) => `
        <div class="sp-noble" title="보너스 조건 충족 시 방문">
          <div class="sp-noble-pts">${n.points}</div>
          <div class="sp-noble-req">${n.requires.map((r) => `<span class="sp-cost sp-${r.color}">${r.count}</span>`).join("")}</div>
        </div>`
      )
      .join("");
  }

  function cardHTML(card, opts) {
    if (!card) return `<div class="sp-card sp-empty">빈 자리</div>`;
    const buyable = opts.canBuy && opts.canBuy.includes(card.id);
    const needGold = opts.needGold && opts.needGold.includes(card.id);
    const actions = [];
    if (opts.mine && opts.phase === "action") {
      if (opts.allowBuy) {
        actions.push(
          `<button type="button" class="btn btn-xs ${buyable ? "btn-gold" : "btn-ghost-dark"} sp-buy" data-buy="${card.id}" ${buyable ? "" : "disabled"}>${buyable && needGold ? "구매(황금)" : "구매"}</button>`
        );
      }
      if (opts.allowReserve) {
        actions.push(`<button type="button" class="btn btn-xs btn-secondary sp-reserve" data-reserve="${card.id}">예약</button>`);
      }
    }
    return `
      <div ${newCards.attr((opts.reserve ? "r" : "b") + card.id, "deal")} class="sp-card sp-bonus-${card.bonus} ${buyable && opts.mine ? "sp-affordable" : ""} ${tipNow && tipNow.suggestBuy === card.id ? "sp-suggested" : ""}">
        ${tipNow && tipNow.suggestBuy === card.id ? `<span class="sp-rec">추천</span>` : ""}
        <div class="sp-card-top">
          <span class="sp-card-pts">${card.points > 0 ? card.points : ""}</span>
          <span class="sp-card-bonus sp-${card.bonus}" title="${GEM_LABEL[card.bonus]} 보너스"></span>
        </div>
        <div class="sp-card-cost">${costPips(card.cost)}</div>
        <div class="sp-card-actions">${actions.join("")}</div>
      </div>`;
  }

  function renderBoard(g, mine) {
    const opts = {
      mine,
      phase: g.phase,
      canBuy: g.canBuy || [],
      needGold: g.needGold || [],
      allowBuy: true,
      allowReserve: mine && myReservedCount(g) < 3,
    };
    const rows = [2, 1, 0]
      .map((t) => {
        const deckCount = g.decks[t];
        const canReserveBlind = opts.allowReserve && deckCount > 0 && g.phase === "action";
        const deck = `
          <div class="sp-deck sp-deck-${t + 1}">
            <div class="sp-deck-tier">${["I", "II", "III"][t]}</div>
            <div class="sp-deck-count">${deckCount}장</div>
            ${canReserveBlind ? `<button type="button" class="btn btn-xs btn-ghost-dark sp-reserve-blind" data-tier="${t + 1}" title="더미 맨 위 카드를 내용 비공개로 예약">더미 예약</button>` : ""}
          </div>`;
        const slots = g.board[t].map((c) => cardHTML(c, opts)).join("");
        return `<div class="sp-tier-row">${deck}<div class="sp-tier-cards">${slots}</div></div>`;
      })
      .join("");
    const wrap = $("sp-board");
    wrap.innerHTML = rows;

    wrap.querySelectorAll("[data-buy]").forEach((b) =>
      b.addEventListener("click", () => {
        if (b.disabled) return;
        sendAction("buy", { cardId: Number(b.dataset.buy) });
      })
    );
    wrap.querySelectorAll("[data-reserve]").forEach((b) =>
      b.addEventListener("click", () => sendAction("reserve", { cardId: Number(b.dataset.reserve) }))
    );
    wrap.querySelectorAll("[data-tier]").forEach((b) =>
      b.addEventListener("click", () => sendAction("reserve", { tier: Number(b.dataset.tier), blind: true }))
    );
  }

  function myReservedCount(g) {
    const me = g.players.find((p) => p.id === (lastRoom && lastRoom.myId));
    return me ? me.reservedCount : 0;
  }

  function renderBank(g, mine) {
    const canTake = mine && g.phase === "action";
    const all = GEMS.concat(["gold"]);
    $("sp-bank").innerHTML = all
      .map((c) => {
        const count = g.bank[c] || 0;
        const isGold = c === "gold";
        const selected = selColors.includes(c);
        const canPick = canTake && !isGold && count > 0;
        const canTwo = canTake && !isGold && count >= 4;
        return `
          <div class="sp-bank-pile ${selected ? "sel" : ""} ${tipNow && (tipNow.suggestColors || []).includes(c) && canPick ? "sp-suggest" : ""}">
            <button type="button" class="sp-token sp-${c} ${canPick ? "clickable" : ""}" data-pick="${c}" ${canPick ? "" : "disabled"} title="${GEM_LABEL[c]}">
              <span class="sp-token-count" ${newCounts.attr(`bank|${c}|${count}`, "bump")}>${count}</span>
            </button>
            <span class="sp-token-label">${GEM_LABEL[c]}</span>
            ${canTwo ? `<button type="button" class="btn btn-xs btn-ghost-dark sp-two" data-two="${c}">2개</button>` : ""}
          </div>`;
      })
      .join("");

    $("sp-bank").querySelectorAll("[data-pick]").forEach((b) =>
      b.addEventListener("click", () => {
        if (b.disabled) return;
        toggleColor(b.dataset.pick);
      })
    );
    $("sp-bank").querySelectorAll("[data-two]").forEach((b) =>
      b.addEventListener("click", () => sendAction("take_two", { color: b.dataset.two }))
    );
  }

  function toggleColor(c) {
    const i = selColors.indexOf(c);
    if (i >= 0) selColors.splice(i, 1);
    else if (selColors.length < 3) selColors.push(c);
    window.SoundFX.hold(true);
    render(lastRoom);
  }

  function distinctAvailable(g) {
    return GEMS.filter((c) => (g.bank[c] || 0) > 0).length;
  }

  function renderMyStrip(g) {
    const me = g.players.find((p) => p.id === lastRoom.myId);
    const strip = $("sp-my-tokens");
    if (!me) {
      strip.innerHTML = "";
      return;
    }
    const all = GEMS.concat(["gold"]);
    strip.innerHTML =
      `<span class="sp-strip-label">내 토큰</span>` +
      all.map((c) => `<span class="sp-chip sp-${c} ${me.tokens[c] ? "" : "zero"}">${me.tokens[c] || 0}</span>`).join("");
  }

  function renderActionBar(g, mine) {
    const bar = $("sp-action-bar");
    bar.classList.toggle("hidden", !g.players.some((p) => p.id === lastRoom.myId));
    bar.classList.toggle("idle", !mine);
    if (!mine) {
      bar.innerHTML = `<p class="sp-hint">내 차례가 되면 여기에서 토큰을 가져와요.</p>`;
      return;
    }

    if (g.phase === "discard") {
      renderDiscardBar(g);
      return;
    }
    if (g.phase === "noble") {
      renderNobleBar(g);
      return;
    }

    if (g.mustPass) {
      bar.innerHTML = `
        <div class="sp-take-row">
          <span class="sp-strip-label">할 수 있는 행동이 없어요</span>
          <button id="sp-pass" class="btn btn-gold btn-sm">차례 넘기기</button>
        </div>
        <p class="sp-hint">은행에 색 토큰이 없고, 예약도 꽉 찼고, 살 수 있는 카드도 없을 때만 넘길 수 있어요.</p>`;
      $("sp-pass").addEventListener("click", () => sendAction("pass"));
      return;
    }

    const want = Math.min(3, distinctAvailable(g));
    const picked =
      selColors.map((c) => `<span class="sp-chip sp-${c}">1</span>`).join("") ||
      `<span class="muted small">고를 색을 토큰에서 눌러주세요</span>`;
    const ready = selColors.length === want && want > 0;
    bar.innerHTML = `
      <div class="sp-take-row">
        <span class="sp-strip-label">가져올 토큰</span>
        <div class="sp-take-sel">${picked}</div>
        <button id="sp-take-confirm" class="btn btn-gold btn-sm" ${ready ? "" : "disabled"}>서로 다른 ${want || 0}색 가져오기</button>
        <button id="sp-take-clear" class="btn btn-ghost-dark btn-sm" ${selColors.length ? "" : "disabled"}>지우기</button>
      </div>
      <p class="sp-hint">서로 다른 색 ${want}개를 고르거나, 4개 이상 남은 색의 <strong>2개</strong> 버튼으로 같은 색 2개를 가져올 수 있어요. 카드는 바로 구매·예약하세요.</p>`;
    $("sp-take-confirm").addEventListener("click", () => {
      if (selColors.length !== want || want === 0) return;
      sendAction("take_gems", { colors: selColors.slice() });
    });
    $("sp-take-clear").addEventListener("click", () => {
      selColors = [];
      render(lastRoom);
    });
  }

  function renderDiscardBar(g) {
    const me = g.players.find((p) => p.id === lastRoom.myId);
    const all = GEMS.concat(["gold"]);
    const chosen = all.reduce((s, c) => s + (discardSel[c] || 0), 0);
    const need = g.discardNeed;
    $("sp-action-bar").innerHTML = `
      <div class="sp-take-row">
        <span class="sp-strip-label">반납 (${chosen}/${need})</span>
        <div class="sp-discard-pick">
          ${all
            .map((c) => {
              const have = me.tokens[c] || 0;
              const sel = discardSel[c] || 0;
              if (have === 0) return "";
              return `<button type="button" class="sp-chip sp-${c} ${sel ? "sel" : ""}" data-disc="${c}">${sel}/${have}</button>`;
            })
            .join("")}
        </div>
        <button id="sp-discard-confirm" class="btn btn-gold btn-sm" ${chosen === need ? "" : "disabled"}>반납 확정</button>
      </div>
      <p class="sp-hint">반납할 토큰 칩을 눌러 수량을 늘리세요. 정확히 ${need}개를 반납해야 합니다.</p>`;
    $("sp-action-bar")
      .querySelectorAll("[data-disc]")
      .forEach((b) =>
        b.addEventListener("click", () => {
          const c = b.dataset.disc;
          const have = me.tokens[c] || 0;
          const cur = discardSel[c] || 0;
          const total = all.reduce((s, k) => s + (discardSel[k] || 0), 0);
          if (cur < have && total < need) discardSel[c] = cur + 1;
          else discardSel[c] = 0;
          render(lastRoom);
        })
      );
    $("sp-discard-confirm").addEventListener("click", () => {
      const gems = {};
      Object.keys(discardSel).forEach((c) => {
        if (discardSel[c] > 0) gems[c] = discardSel[c];
      });
      sendAction("discard", { gems });
    });
  }

  function renderNobleBar(g) {
    $("sp-action-bar").innerHTML = `
      <div class="sp-take-row">
        <span class="sp-strip-label">귀족 선택</span>
        <div class="sp-noble-choices">
          ${(g.pendingNobles || [])
            .map(
              (n) => `<button type="button" class="sp-noble sp-noble-choose" data-noble="${n.id}">
                <div class="sp-noble-pts">${n.points}</div>
                <div class="sp-noble-req">${n.requires.map((r) => `<span class="sp-cost sp-${r.color}">${r.count}</span>`).join("")}</div>
              </button>`
            )
            .join("")}
        </div>
      </div>`;
    $("sp-action-bar")
      .querySelectorAll("[data-noble]")
      .forEach((b) => b.addEventListener("click", () => sendAction("choose_noble", { nobleId: Number(b.dataset.noble) })));
  }

  function renderPlayers(g, myId) {
    $("sp-players").innerHTML = g.players
      .map((p) => {
        // Two aligned rows per player: permanent card bonuses and tokens in hand,
        // so you can read at a glance what an opponent can afford next turn.
        const bonusCells = GEMS.map((c) => {
          const n = p.bonuses[c] || 0;
          return `<span ${newCounts.attr(`${p.id}|b|${c}|${n}`, "bump")} class="sp-bonus-chip sp-${c} ${n ? "" : "zero"}" title="${GEM_LABEL[c]} 보너스">${n}</span>`;
        }).join("");
        const tokenCells = GEMS.concat(["gold"]).map((c) => {
          const n = p.tokens[c] || 0;
          return `<span ${newCounts.attr(`${p.id}|t|${c}|${n}`, "bump")} class="sp-chip sp-${c} ${n ? "" : "zero"}" title="${GEM_LABEL[c]} 토큰">${n}</span>`;
        }).join("");
        const tokenTotal = GEMS.concat(["gold"]).reduce((s, c) => s + (p.tokens[c] || 0), 0);
        return `
          <div class="sp-player ${p.isCurrent ? "active" : ""} ${p.id === myId ? "me" : ""}">
            <div class="sp-player-head">
              <span class="sp-player-name">${p.isCurrent ? "▶ " : ""}${p.isBot ? "🤖 " : ""}${esc(p.name)}${p.id === myId ? " (나)" : ""}</span>
              <span class="sp-player-pts" ${newCounts.attr(`${p.id}|pts|${p.points}`, "bump")}>${p.points}<small>점</small></span>
            </div>
            <div class="sp-player-grid">
              <span class="sp-grid-label">카드</span>${bonusCells}<span></span>
              <span class="sp-grid-label">토큰</span>${tokenCells}
            </div>
            <div class="sp-player-meta">
              <span title="보유 토큰 (최대 10)">토큰 ${tokenTotal}/10</span>
              <span title="구매 카드">카드 ${p.cards}장</span>
              <span title="예약">예약 ${p.reservedCount}</span>
              <span title="귀족">👑 ${p.nobles}</span>
            </div>
          </div>`;
      })
      .join("");
  }

  function renderReserved(g, myId, mine) {
    const me = g.players.find((p) => p.id === myId);
    const wrap = $("sp-reserved");
    const section = $("sp-reserved-section");
    section.querySelector("h3").textContent = g.phase === "finished" ? "모두의 예약 카드" : "내 예약 카드";
    if (g.phase === "finished") {
      // The game is over: everyone's reserved cards are open.
      const open = g.players.filter((p) => (p.reserved || []).length);
      section.classList.toggle("hidden", !open.length);
      wrap.innerHTML = open
        .map((p) => `<div class="sp-open-reserved"><small>${esc(p.name)}</small><div>${p.reserved.map((c) => cardHTML(c, { mine: false, phase: g.phase, canBuy: [], needGold: [] })).join("")}</div></div>`)
        .join("");
      return;
    }
    if (!me || !me.reserved) {
      section.classList.add("hidden");
      wrap.innerHTML = "";
      return;
    }
    section.classList.remove("hidden");
    const opts = {
      mine,
      phase: g.phase,
      canBuy: g.canBuy || [],
      needGold: g.needGold || [],
      allowBuy: true,
      allowReserve: false,
      reserve: true,
    };
    const free = Array.from({ length: Math.max(0, 3 - me.reserved.length) }, () => `<div class="sp-card sp-empty">예약 자리</div>`);
    wrap.innerHTML = me.reserved.map((c) => cardHTML(c, opts)).concat(free).join("");
    wrap.querySelectorAll("[data-buy]").forEach((b) =>
      b.addEventListener("click", () => {
        if (b.disabled) return;
        sendAction("buy", { cardId: Number(b.dataset.buy) });
      })
    );
  }

  function renderTip(g, mine, showTips) {
    const card = $("sp-tip-card");
    const show = !!(g.tip && mine && showTips);
    window.WBGUtil.tipSlot(card, show, lastRoom);
    if (!show) return;
    $("sp-tip-title").textContent = g.tip.title || "";
    $("sp-tip-detail").textContent = g.tip.detail || "";
  }

  // ==================== TUTORIAL ====================
  // ==================== TUTORIAL (shared guide) ====================
  // Pictures reuse the table's own card, token and noble markup.
  const tok = (c, n = "") => `<div class="sp-token sp-${c}" title="${GEM_LABEL[c]}"><span class="sp-token-count">${n}</span></div>`;
  const pcard = (bonus, pts, cost) =>
    `<div class="sp-card sp-bonus-${bonus} gd-sp-card"><div class="sp-card-top"><span class="sp-card-pts">${pts || ""}</span><span class="sp-card-bonus sp-${bonus}"></span></div><div class="sp-card-cost">${costPips(cost)}</div></div>`;
  const noble = (req) =>
    `<div class="sp-noble"><div class="sp-noble-pts">3</div><div class="sp-noble-req">${req.map((r) => `<span class="sp-cost sp-${r.color}">${r.count}</span>`).join("")}</div></div>`;
  function openTutorial() {
    const G = window.Guide;
    G.open({
      title: "🎓 보석 길드 튜토리얼",
      sub: "Splendor에서 영감을 받은 팬메이드 게임 (공식 아님)",
      steps: [
        {
          h: "목표: 명성 15점",
          d: "보석 토큰을 모아 **개발 카드**를 사고, 카드의 점수와 귀족 점수를 쌓습니다. 누군가 15점에 도달하면 그 라운드까지 진행하고, 점수가 가장 높은 사람이 이겨요.",
          v: () =>
            G.row(pcard("green", 0, [{ color: "red", count: 3 }]), pcard("blue", 2, [{ color: "white", count: 5 }]), pcard("red", 4, [{ color: "black", count: 7 }]), noble([{ color: "white", count: 4 }, { color: "blue", count: 4 }])) +
            G.cap("왼쪽 위 숫자가 점수, 오른쪽 위 보석이 보너스"),
        },
        {
          h: "내 차례엔 행동 하나",
          d: "① **서로 다른 색 3개**를 가져오거나, ② 4개 이상 남은 **한 색 2개**를 가져오거나, ③ 카드를 **예약**하거나, ④ 카드를 **구매**합니다. 토큰은 10개까지만 가질 수 있어요.",
          v: () => G.row(tok("white", 1), tok("blue", 1), tok("red", 1)) + G.cap("서로 다른 3개") + G.row(tok("green", 2)) + G.cap("또는 같은 색 2개 (그 색이 4개 이상 남았을 때)"),
        },
        {
          h: "카드 = 영구 할인",
          d: "카드를 사면 그 카드의 **보너스 보석**이 생깁니다. 보너스는 다음 구매부터 그 색 비용을 영구히 1씩 깎아 줘요. 보너스가 쌓이면 비싼 카드도 토큰 없이 살 수 있습니다.",
          v: () =>
            G.row(pcard("green", 0, [{ color: "red", count: 3 }]), G.arrow("−"), G.chip("내 빨강 보너스 ×2", "gold"), G.arrow("="), tok("red", 1)) +
            G.cap("빨강 3개짜리 카드를 빨강 토큰 **1개**로 구매"),
        },
        {
          h: "예약과 황금",
          d: "카드를 **예약**하면 비공개로 손에 넣고 **황금(조커)** 1개를 받습니다. 황금은 어떤 색 대신으로도 쓸 수 있어요. 예약은 최대 3장이고, 상대가 노리는 카드를 가로챌 때도 씁니다.",
          v: () => G.row(G.back("예약"), G.arrow("+"), tok("gold", 1)) + G.cap("예약한 카드는 나만 보고, 나중에 구매할 수 있습니다"),
        },
        {
          h: "귀족의 방문",
          d: "보너스가 귀족의 조건을 채우면 턴이 끝날 때 귀족이 찾아와 **3점**을 줍니다. 토큰이 아니라 **보너스 카드 수**로 판정해요.",
          v: () =>
            G.row(noble([{ color: "white", count: 4 }, { color: "blue", count: 4 }]), G.arrow("←"), G.chip("다이아 보너스 4"), G.chip("사파이어 보너스 4")) + G.cap("조건 충족 → 자동 방문, **+3점**"),
        },
      ],
    });
  }

  window.GameRegistry.register({
    id: "splendor",
    // Lobby badge (original art, not the publisher's).
    icon: `<rect width="40" height="40" rx="10" fill="#173a5e"/>
      <path d="M11 15l5-6h8l5 6-9 17z" fill="#3fd0c2"/>
      <path d="M11 15h18l-9 17z" fill="#22a99c"/>
      <path d="M16 9h8l-2 6h-4z" fill="#a8f4ec"/>
      <circle cx="31" cy="30" r="3.2" fill="#f2c14e"/>`,
    view: "splendor",
    prefix: "sp",
    render,
    rulesModal: "modal-rules-splendor",
    openTutorial,
  });
})();
