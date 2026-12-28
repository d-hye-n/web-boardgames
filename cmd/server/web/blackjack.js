// 블랙잭 (blackjack) table UI. Rendered by app.js when room.gameId === "blackjack".
(function () {
  const { $, W, esc, sendAction, newcomers, tipSlot, still } = window.WBGUtil;

  const RANKS = ["A", "2", "3", "4", "5", "6", "7", "8", "9", "10", "J", "Q", "K"];
  const SUITS = ["♠", "♥", "♦", "♣"];
  const DEALERS = {
    kind: ["순한 딜러", "17부터는 무조건 멈추고, 서렌더(절반만 잃고 포기)를 받아 줍니다. 처음이라면 여기부터", "소프트 17에서 멈춤 · 서렌더 가능 · 블랙잭 3:2", "쉬움"],
    casino: ["카지노 딜러", "A가 든 17에서는 한 장 더 받습니다. 서렌더는 없어요. 실제 카지노에서 흔한 규칙", "소프트 17에서 히트 · 서렌더 없음 · 블랙잭 3:2", "보통"],
    master: ["승부사 딜러", "17 규칙 없이, 테이블의 모든 패와 베팅을 보고 더 받을지 스스로 정합니다. 대신 블랙잭은 2배로 줘요", "딜러 마음대로 · 서렌더 없음 · 블랙잭 2:1", "어려움"],
  };
  const MOVES = {
    hit: ["히트", "한 장 더", "H"],
    stand: ["스탠드", "여기서 멈춤", "S"],
    double: ["더블", "두 배 걸고 딱 한 장", "D"],
    split: ["스플릿", "두 패로 나누기", "P"],
    surrender: ["서렌더", "절반만 잃고 포기", "R"],
  };
  const RESULTS = { blackjack: "블랙잭!", win: "승", push: "무승부", lose: "패", bust: "버스트", surrender: "서렌더" };
  const COLORS = ["#ff7b72", "#6cb6ff", "#ffd257", "#63d297", "#c79bff", "#4fd6de", "#ffa3d1"];

  let lastRoom = null;
  let amount = 0; // the bet being made up
  let editing = false; // changing a bet already placed
  let lastBet = 0; // my bet of the hand before
  let sentSeq = -1; // state my last click was about: ignore a second click
  let heard = ""; // last payout that made a sound

  const num = (n) => Number(n).toLocaleString("ko-KR");
  const signed = (n) => (n > 0 ? `+${num(n)}` : num(n));
  const me = (g) => (g.mySeat >= 0 ? g.players[g.mySeat] : null);

  // ==================== CARDS AND CHIPS ====================
  const newCards = newcomers(700);
  const LANDS = 0.24; // seconds a card is in the air, as in blackjack.css

  const naturals = newcomers(1600);
  const natKey = (g, who) => `${g.hand}|${who}|natural`;

  // One card; c = -1 is face down.
  function card(c, attr = "") {
    if (c < 0) return `<span class="bj-card back" ${attr} role="img" aria-label="뒷면 카드"></span>`;
    const r = c % 13;
    const s = Math.floor(c / 13);
    const court = r > 9 ? `<i class="bj-court" style="background-image:url('blackjack/${"jqk"[r - 10]}.webp')"></i>` : `<i class="bj-pip">${SUITS[s]}</i>`;
    return `<span class="bj-card ${s === 1 || s === 2 ? "red" : ""}" ${attr} role="img" aria-label="${SUITS[s]}${RANKS[r]}"><b>${RANKS[r]}<small>${SUITS[s]}</small></b>${court}</span>`;
  }

  const cardKey = (g, who, h, i, c) => `${g.hand}|${who}|${h}|${i}|${c}`;

  // When each card in the air lands. Numbers count only what lies on the table,
  // and what a hand came to is told once every card is down.
  const due = new Map();
  let landings = [];
  const landed = (k) => !(due.get(k) > performance.now());
  const settled = () => [...due.keys()].every(landed);

  // A hand as far as it has been dealt.
  function sofar(g, who, j, h) {
    const down = h.cards.filter((c, i) => landed(cardKey(g, who, j, i, c)));
    if (down.length === h.cards.length) return h;
    const hard = down.reduce((sum, c) => sum + (c < 0 ? 0 : Math.min(10, (c % 13) + 1)), 0);
    const soft = hard <= 11 && down.some((c) => c >= 0 && c % 13 === 0);
    return { ...h, total: hard + (soft ? 10 : 0), soft, natural: false, result: "" };
  }

  function seeCards(g) {
    window.SoundFX.readyCard();
    // Cards come out the way they are dealt: round the table, the dealer last.
    const keys = [];
    const n = g.players.length;
    for (let i = 0; i < 12; i++) {
      for (let k = 0; k < n; k++) {
        const p = g.players[(g.first + k) % n];
        p.hands.forEach((h, j) => i < h.cards.length && keys.push(cardKey(g, p.seat, j, i, h.cards[i])));
      }
      if (i < g.dealer.cards.length) keys.push(cardKey(g, "d", 0, i, g.dealer.cards[i]));
    }
    const lands = new Map();
    const now = performance.now();
    due.forEach((t, k) => t <= now && due.delete(k));
    newCards.see(lastRoom.code, keys, 140).forEach((k, i) => {
      lands.set(k, LANDS + i * 0.14);
      due.set(k, now + (LANDS + i * 0.14) * 1000);
      window.SoundFX.card(LANDS + i * 0.14);
    });

    // A blackjack is celebrated once the last card of the hand is on the table.
    const at = new Map();
    const natural = (who, h) => h && h.natural && at.set(natKey(g, who), Math.max(0, ...h.cards.map((c, i) => lands.get(cardKey(g, who, 0, i, c)) || 0)));
    g.players.forEach((p) => natural(p.seat, p.hands[0]));
    natural("d", g.dealer);
    const fresh = naturals.see(lastRoom.code, [...at.keys()], (k) => at.get(k) * 1000);
    if (fresh.length) fireworks(fresh.map((k) => ({ key: k, mine: k === natKey(g, g.mySeat), dealer: k === natKey(g, "d"), at: at.get(k) })));
  }

  // Fireworks over new blackjacks, on a canvas of their own because the table is
  // redrawn under them. Where a spark is follows from its age alone.
  const SHELLS = {
    // When each shell bursts, where (in card widths from the middle of the hand)
    // and how big.
    mine: [[0, 0, -0.1, 1.25], [0.12, -1.9, -0.7, 0.9], [0.22, 1.9, -0.9, 1], [0.36, -1.2, -1.5, 0.8], [0.48, 1.1, -1.4, 0.95]],
    dealer: [[0, 0, 0, 1], [0.25, -1.5, -0.1, 0.7], [0.4, 1.5, -0.1, 0.7]],
    other: [[0, 0, 0, 0.95], [0.25, 0.9, -0.4, 0.7]],
  };
  const HUES = { mine: [45, 350, 200, 130, 285], dealer: [355, 12, 340], other: [45, 200] };
  let sparks = [];
  let burning = 0;

  function fireworks(list) {
    const felt = $("bj-dealer").closest(".bj-felt");
    let sky = felt.querySelector(".bj-sky");
    if (!sky) {
      sky = document.createElement("canvas");
      sky.className = "bj-sky";
      sky.setAttribute("aria-hidden", "true");
      felt.append(sky);
    }
    const now = performance.now() / 1000;
    // Once this redraw is done, so that the hands are where they will be.
    requestAnimationFrame(() => {
      const box = sky.getBoundingClientRect();
      for (const n of list) {
        const hand = [...felt.querySelectorAll("[data-nat]")].find((e) => e.dataset.nat === n.key);
        const at = hand && hand.querySelector(".bj-cards").getBoundingClientRect();
        if (!at) continue;
        const w = at.height / 1.42;
        const kind = n.mine ? "mine" : n.dealer ? "dealer" : "other";
        SHELLS[kind].forEach(([wait, dx, dy, size], s) => {
          const count = Math.round((n.mine ? 64 : 40) * size);
          for (let i = 0; i < count; i++) {
            const a = ((i + Math.random() * 0.7) / count) * Math.PI * 2;
            const v = w * size * (i % 3 ? 5.6 + Math.random() * 1.6 : 2.6 + Math.random() * 1.8);
            sparks.push({
              born: now + n.at + wait,
              life: 0.65 + Math.random() * 0.4,
              x: at.left + at.width / 2 - box.left + dx * w,
              y: at.top + at.height / 2 - box.top + dy * w,
              vx: Math.cos(a) * v,
              vy: Math.sin(a) * v,
              fall: w * 2.4,
              wide: Math.max(1.2, w * 0.03),
              hue: HUES[kind][s] + Math.random() * 16 - 8,
            });
          }
        });
      }
      if (!burning) burning = requestAnimationFrame(() => burn(sky));
    });
  }

  const DRAG = 3.4;
  function burn(sky) {
    const scale = Math.min(2, window.devicePixelRatio || 1);
    const W = Math.round(sky.clientWidth * scale);
    const H = Math.round(sky.clientHeight * scale);
    if (sky.width !== W || sky.height !== H) [sky.width, sky.height] = [W, H];
    const c = sky.getContext("2d");
    c.setTransform(scale, 0, 0, scale, 0, 0);
    c.clearRect(0, 0, W, H);
    c.globalCompositeOperation = "lighter";
    c.lineCap = "round";
    const now = performance.now() / 1000;
    sparks = sparks.filter((p) => now < p.born + p.life);
    for (const p of sparks) {
      const t = now - p.born;
      if (t < 0) continue;
      const place = (t) => {
        const run = (1 - Math.exp(-DRAG * t)) / DRAG;
        return [p.x + p.vx * run, p.y + p.vy * run + (p.fall * (t - run)) / DRAG * 2];
      };
      const old = t / p.life;
      const glow = (1 - old * old) * (old > 0.55 ? 0.55 + Math.random() * 0.45 : 1);
      c.beginPath();
      c.moveTo(...place(Math.max(0, t - 0.09)));
      c.lineTo(...place(t));
      c.lineWidth = p.wide * 2.6;
      c.strokeStyle = `hsla(${p.hue}, 100%, 55%, ${glow * 0.3})`;
      c.stroke();
      c.lineWidth = p.wide;
      c.strokeStyle = `hsla(${p.hue}, 100%, ${88 - old * 28}%, ${glow})`;
      c.stroke();
    }
    burning = sparks.length ? requestAnimationFrame(() => burn(sky)) : 0;
  }

  // Marks a blackjack; the gold waits for its last card as well.
  const gold = (g, who) => {
    const when = naturals.attr(natKey(g, who), "natural").match(/--fx:(-?\d+ms)/);
    return `natural" data-nat="${natKey(g, who)}"${when ? ` style="--nat:${when[1]}"` : ""}`;
  };

  // The burst over a hand that has just made a blackjack.
  function burst(g, who) {
    const fx = naturals.attr(natKey(g, who), "natural");
    if (!fx) return "";
    return `<span class="bj-burst" ${fx} aria-hidden="true"><b>블랙잭!</b></span>`;
  }

  const cards = (g, who, j, list) =>
    `<span class="bj-cards" style="--n:${list.length}">${list.map((c, i) => card(c, newCards.attr(cardKey(g, who, j, i, c), who === "d" && i === 1 && c >= 0 ? "flip" : "deal"))).join("")}</span>`;

  // A small stack of chips for an amount, with the amount next to it.
  function chips(n, cls = "") {
    if (!n) return "";
    const list = [];
    let left = n;
    for (const v of [500, 100, 50, 10]) for (; left >= v && list.length < 5; left -= v) list.push(v);
    return `<span class="bj-bet ${cls}"><span class="bj-stack">${list.map((v) => `<i class="c${v}"></i>`).join("")}</span><b>${num(n)}</b></span>`;
  }

  const totalText = (h) => (h.natural ? "블랙잭" : h.total > 21 ? `${h.total} 버스트` : h.soft && h.total < 21 ? `${h.total - 10}/${h.total}` : `${h.total}`);

  function handHTML(g, p, full, j) {
    const h = sofar(g, p.seat, j, full);
    const live = g.phase === "play" && g.turn === p.seat && g.at === j;
    const tag = h.result && settled()
      ? `<em class="bj-res ${h.net > 0 ? "good" : h.net < 0 ? "bad" : ""}">${RESULTS[h.result]} ${h.net ? signed(h.net) : ""}</em>`
      : h.gaveUp
        ? `<em class="bj-res">서렌더</em>`
        : "";
    return `<div class="bj-hand ${live ? "live" : ""} ${h.total > 21 || h.gaveUp ? "dead" : ""} ${full.natural ? gold(g, p.seat) : `"`}>
        ${cards(g, p.seat, j, h.cards)}${full.natural ? burst(g, p.seat) : ""}
        <span class="bj-under"><strong class="bj-total ${h.natural ? "nat" : h.total > 21 ? "over" : ""} ${h.total ? "" : "none"}">${totalText(h)}</strong>${chips(h.bet)}${h.doubled ? `<small class="bj-x2">×2</small>` : ""}${tag}</span>
      </div>`;
  }

  // ==================== RENDER ====================
  function render(room) {
    lastRoom = room;
    const g = room.game;
    if (!g) return;
    sentSeq = -1;
    const mine = me(g);
    if (g.phase !== "bet") {
      editing = false;
      if (mine && mine.bet) lastBet = mine.bet;
    } else if (mine && !mine.placed) amount = clamp(g, amount || lastBet || 100);

    $("bj-room-badge").textContent = `방 ${room.code}`;
    $("bj-hand-badge").textContent = g.finished ? "게임 종료" : `${g.hand} / ${g.hands} 판`;
    $("bj-last-badge").classList.toggle("hidden", g.finished || g.hand !== g.hands);
    $("bj-spectator-badge").classList.toggle("hidden", !!mine);
    W().updateTimerBadge();
    const view = $("view-blackjack");
    view.classList.toggle("bj-alone", g.players.length === 1);
    view.classList.toggle("bj-crowd", g.players.length > 4);
    view.dataset.dealer = g.options.dealer;

    seeCards(g);
    renderTable();
    landings.forEach(clearTimeout);
    landings = [...new Set(due.values())].map((t) => setTimeout(renderTable, t - performance.now() + 2));
    renderControls(g);
    renderCount(g, room);
    if (g.finished) {
      W().renderResultModal(g);
      if (g.standings.length === 1) {
        $("result-title").textContent = grade(g.standings[0].score)[1];
        $("result-subtitle").textContent = `1,000칩으로 시작해 ${num(g.standings[0].score)}칩으로 끝났습니다`;
      } else {
        const tie = g.standings[1].rank === 1;
        $("result-subtitle").textContent = `${tie ? "동점 " : ""}${g.standings[0].scoreLabel}`;
      }
    } else $("modal-result").classList.add("hidden");
  }

  // The hands, and once all cards are down what they mean. Runs again for every
  // card that lands.
  function renderTable() {
    const g = lastRoom && lastRoom.game;
    if (!g) return;
    renderDealer(g);
    renderSeats(g);
    renderMine(g);
    if (!settled()) return;
    $("bj-banner").className = "turn-banner" + (owes(g) ? " my-turn" : "");
    $("bj-banner-text").innerHTML = banner(g);
    renderRank(g);
    $("bj-log").innerHTML = (g.log || [])
      .slice()
      .reverse()
      .map((l) => `<div class="tb-log-item">${esc(l)}</div>`)
      .join("");
    sound(g, me(g));
  }

  // Whether the table waits for me.
  function owes(g) {
    const p = me(g);
    if (!p || p.out) return false;
    return { bet: !p.placed, insurance: !p.asked, play: g.isMyTurn, payout: !p.ready }[g.phase] || false;
  }

  function sound(g, mine) {
    const key = `${lastRoom.code}|${g.hand}|${g.phase}`;
    if (g.phase !== "payout" || heard === key) return;
    heard = key;
    if (!mine || still()) return;
    if (mine.hands.some((h) => h.natural)) return; // the burst was enough
    if (mine.net > 0) window.SoundFX.score();
    else if (mine.net < 0) window.SoundFX.hold(false);
  }

  function banner(g) {
    const p = me(g);
    const sub = `<small class="bj-say">${esc(g.say)}</small>`;
    const line = (t) => `<span>${t}</span>${sub}`;
    if (g.phase === "bet") {
      const wait = g.players.filter((x) => !x.out && !x.placed).length;
      if (owes(g)) return line(g.hand === g.hands ? "🔥 <b>마지막 판!</b> 가진 칩을 전부 걸 수도 있어요." : "💰 <b>베팅할 칩</b>을 고르세요.");
      return line(`${wait}명이 베팅하는 중… 금액은 모두 정하면 공개됩니다.`);
    }
    if (g.phase === "insurance") return line(owes(g) ? "🛡️ 딜러가 A를 보였어요. <b>보험</b>을 들까요?" : "다른 사람이 보험을 고르는 중…");
    if (g.phase === "play") {
      const t = g.players[g.turn];
      const h = t.hands[g.at];
      const which = t.hands.length > 1 ? ` (${g.at + 1}번째 패)` : "";
      return line(g.isMyTurn ? `🃏 <b>내 차례</b>${which}: 내 패 <b>${totalText(h)}</b>, 딜러 <b>${g.dealer.total}</b>` : `${esc(t.name)}님이 고르는 중…${which}`);
    }
    if (g.phase === "dealer") return `<span>🎩 <b>${esc(g.dealerName)}</b>의 차례</span>${sub}`;
    if (g.phase === "payout" && p && !p.out) return `<span>${p.net > 0 ? "🎉" : p.net < 0 ? "💸" : "🤝"} 이번 판 <b>${signed(p.net)}칩</b></span>${sub}`;
    return `<span>${esc(g.say)}</span>`;
  }

  function renderDealer(g) {
    const key = g.options.dealer;
    const d = g.dealer;
    const h = sofar(g, "d", 0, d);
    const total = d.cards.length ? `<strong class="bj-total big ${h.natural ? "nat" : h.total > 21 ? "over" : ""} ${h.total ? "" : "none"}">${totalText(h)}</strong>` : "";
    $("bj-dealer").innerHTML = `
      <div class="bj-face"><img src="blackjack/${key}.webp" alt="" /><b>${esc(g.dealerName)}</b></div>
      <div class="bj-dealer-hand ${d.natural ? gold(g, "d") : `"`}>${d.natural ? burst(g, "d") : ""}${d.cards.length ? cards(g, "d", 0, d.cards) : `<span class="bj-cards"><span class="bj-card slot"></span><span class="bj-card slot"></span></span>`}<span class="bj-under">${total}</span></div>
      <div class="bj-shoe" title="카드가 표시선까지 줄면 새로 섞습니다"><div class="bj-shoe-box"><i style="height:${(100 * g.shoeLeft) / g.shoeAll}%"></i><u style="bottom:${(100 * g.cut) / g.shoeAll}%"></u></div><small>남은 카드<b>${g.shoeLeft}장</b></small></div>`;
    $("bj-rule").textContent = DEALERS[key][2];
  }

  function status(g, p) {
    if (p.out) return "탈락";
    if (g.phase === "bet") return p.placed ? "✔ 베팅함" : "고르는 중…";
    if (g.phase === "insurance") return p.asked ? (p.insured ? "🛡️ 보험" : "보험 없음") : "고르는 중…";
    if ((g.phase === "payout" || g.finished) && !settled()) return "";
    if (g.phase === "payout" || g.finished) {
      const one = p.hands.length === 1 ? `${RESULTS[p.hands[0].result]} ` : "";
      return `<em class="bj-res ${p.net > 0 ? "good" : p.net < 0 ? "bad" : ""}">${one}${signed(p.net)}</em>`;
    }
    return p.insured ? `🛡️ ${p.insured}` : "";
  }

  function renderSeats(g) {
    const others = g.players.filter((p) => p.seat !== g.mySeat);
    const el = $("bj-seats");
    el.classList.toggle("hidden", !others.length);
    el.style.setProperty("--k", others.length);
    el.style.setProperty("--k2", Math.min(others.length, Math.max(2, Math.ceil(others.length / 2))));
    el.innerHTML = others
      .map((p) => {
        const many = p.hands.length > 1 ? ` split s${p.hands.length}` : "";
        return `<div class="bj-seat ${g.turn === p.seat ? "live" : ""} ${p.out ? "out" : ""}" style="--pc:${COLORS[p.seat]}">
            <div class="bj-name"><b>${esc(p.name)}</b><small>${status(g, p)}</small></div>
            <div class="bj-hands${many}">${p.hands.map((h, j) => handHTML(g, p, h, j)).join("")}</div>
          </div>`;
      })
      .join("");
  }

  function renderMine(g) {
    const p = me(g);
    $("bj-mine").classList.toggle("hidden", !p);
    $("bj-controls").classList.toggle("hidden", !p);
    if (!p) return;
    const empty = p.out
      ? `<p class="bj-empty">칩을 다 잃어 이번 게임은 구경만 할 수 있어요.</p>`
      : `<div class="bj-hand"><span class="bj-cards"><span class="bj-card slot"></span><span class="bj-card slot"></span></span><span class="bj-under">${chips(p.bet)}</span></div>`;
    $("bj-mine").innerHTML = `<div class="bj-hands ${p.hands.length > 1 ? `split s${p.hands.length}` : ""}">${p.hands.length ? p.hands.map((h, j) => handHTML(g, p, h, j)).join("") : empty}</div>`;
  }

  // One send per game state, so a double click cannot act twice.
  function act(type, payload) {
    const g = lastRoom && lastRoom.game;
    if (!g || sentSeq === g.seq) return;
    if (sendAction(type, payload) !== false) sentSeq = g.seq;
  }

  const clamp = (g, n) => Math.max(g.minBet, Math.min(g.maxBet, Math.round(n / 10) * 10));

  function setAmount(n) {
    const g = lastRoom.game;
    amount = clamp(g, n);
    renderControls(g);
  }

  function placeBet() {
    // Not through act(): a bet may be changed while the state stays the same.
    editing = false;
    sendAction("bet", { amount });
  }

  function renderControls(g) {
    const el = $("bj-controls");
    const p = me(g);
    if (!p) return;
    const wait = (text) => `<p class="bj-wait">${text}</p>`;
    const btn = (what, arg, html, cls = "", off = false) => `<button type="button" class="${cls}" data-bj="${what}" data-arg="${arg}" ${off ? "disabled" : ""}>${html}</button>`;
    let html = "";
    if (g.finished) html = wait("게임이 끝났습니다.");
    else if (p.out) html = wait("탈락했습니다. 남은 판을 지켜보세요.");
    else if (g.phase === "bet" && (!p.placed || editing)) {
      const tip = g.count && g.count.bet;
      const quick = [50, 100, 200, 300, 500].filter((v) => v <= g.maxBet);
      html = `<div class="bj-betting">
          <div class="bj-quick">${quick.map((v) => btn("set", v, num(v), `bj-chip c${v >= 500 ? 500 : v >= 100 ? 100 : 50} ${amount === v ? "on" : ""}`)).join("")}${btn("set", g.maxBet, g.hand === g.hands ? "올인" : "최대", `bj-chip max ${amount === g.maxBet ? "on" : ""}`)}</div>
          <div class="bj-amount">${btn("add", -10, "−", "bj-step", amount <= g.minBet)}
            <input id="bj-range" type="range" min="${g.minBet}" max="${g.maxBet}" step="10" value="${amount}" aria-label="베팅 금액" />
            ${btn("add", 10, "+", "bj-step", amount >= g.maxBet)}
            ${tip ? btn("set", tip, `💡 ${num(tip)}`, "btn btn-xs btn-secondary bj-tipbet") : ""}</div>
        </div>${btn("place", "", `<b id="bj-sum">${num(amount)}칩</b><small>베팅 <kbd>Space</kbd></small>`, "btn btn-gold bj-go")}`;
    } else if (g.phase === "bet") html = `${wait(`<b>${num(p.bet)}칩</b>을 걸었습니다.`)}${btn("edit", "", "바꾸기", "btn btn-ghost btn-sm")}`;
    else if (g.phase === "insurance" && !p.asked) {
      const cost = Math.floor(p.bet / 2);
      const ten = g.count ? `<small>10 나올 확률 ${g.count.ten}% (33.3%를 넘으면 이득)</small>` : `<small>딜러가 블랙잭이면 ${num(cost * 2)}칩</small>`;
      html = btn("insurance", "1", `<b>보험 들기 (${num(cost)}칩)</b>${ten}`, "btn bj-move") + btn("insurance", "", "<b>안 들기</b><small>그대로 진행</small>", "btn bj-move");
    } else if (g.phase === "play") {
      const list = ["hit", "stand", "double", "split", ...(g.options.dealer === "kind" ? ["surrender"] : [])];
      html = list
        .map((k) => {
          const m = g.isMyTurn && (g.moves || []).find((x) => x.act === k);
          const [name, what, key] = MOVES[k];
          const ev = m && m.ev !== undefined ? `<em>${m.best ? "👍 " : ""}${signed(m.ev)}</em>` : "";
          return btn("move", k, `<b>${name} <kbd>${key}</kbd></b><small>${m && m.cost ? `+${num(m.cost)}칩 걸고` : what}</small>${ev}`, `btn bj-move ${m && m.best ? "best" : ""}`, !m);
        })
        .join("");
    } else if (g.phase === "payout") {
      const humans = g.players.filter((x) => !x.isBot && !x.out);
      const ready = humans.filter((x) => x.ready).length;
      const who = humans.length > 1 ? ` (${ready}/${humans.length})` : "";
      html = p.ready ? wait(`다른 사람을 기다리는 중${who}`) : btn("next", "", `<b>${g.hand === g.hands ? "결과 보기" : "다음 판"}${who}</b><small><kbd>Space</kbd></small>`, "btn btn-gold bj-go wide");
    } else html = wait(g.phase === "dealer" ? "딜러가 카드를 확인하고 있어요." : "기다리는 중…");
    // Dragging the slider must not replace it.
    const range = $("bj-range");
    if (range && document.activeElement === range && html.includes("bj-range")) {
      range.value = amount;
      $("bj-sum").textContent = `${num(amount)}칩`;
      el.querySelectorAll(".bj-chip").forEach((b) => b.classList.toggle("on", Number(b.dataset.arg) === amount));
      return;
    }
    el.innerHTML = html;
  }

  function press(what, arg) {
    const g = lastRoom && lastRoom.game;
    if (!g) return;
    if (what === "set") setAmount(Number(arg));
    else if (what === "add") setAmount(amount + Number(arg));
    else if (what === "place") placeBet();
    else if (what === "edit") {
      editing = true;
      setAmount(me(g).bet);
    } else if (what === "insurance") sendAction("insurance", { take: !!arg });
    else if (what === "move") act(arg);
    else if (what === "next") sendAction("next");
  }

  function renderRank(g) {
    const top = Math.max(1000, ...g.players.map((p) => p.score));
    $("bj-rank").innerHTML = g.players
      .map((p) => {
        const rank = 1 + g.players.filter((o) => o.score > p.score).length;
        const debt = p.borrowed ? `<small class="bj-debt" title="재기 칩: 마지막에 갚습니다">빌린 칩 ${p.borrowed}</small>` : "";
        return `<div class="bj-row ${p.seat === g.mySeat ? "mine" : ""} ${p.out ? "out" : ""}" style="--pc:${COLORS[p.seat]}">
            <span class="bj-place">${g.players.length > 1 ? rank : "🪙"}</span>
            <span class="bj-who"><b>${p.isBot ? "🤖 " : ""}${esc(p.name)}${p.seat === g.first && g.players.length > 1 ? ` <i title="이번 판에 먼저 하는 사람">선</i>` : ""}</b>${debt}<i class="bj-bar"><u style="width:${Math.max(0, (100 * p.score) / top)}%"></u></i></span>
            <span class="bj-score">${num(p.score)}</span>
          </div>`;
      })
      .join("");
    // My hands so far (a spectator sees the leader's), one box per hand.
    const p = me(g) || g.players.reduce((a, b) => (b.score > a.score ? b : a));
    $("bj-trail-title").textContent = me(g) ? "내 판별 손익" : `${p.name}님의 판별 손익`;
    $("bj-trail").innerHTML = Array.from({ length: g.hands }, (_, i) => {
      const d = i + 1 < p.trail.length ? p.trail[i + 1] - p.trail[i] : null;
      return `<span class="${d === null ? (i + 1 === g.hand && !g.finished ? "now" : "") : d > 0 ? "good" : d < 0 ? "bad" : "even"}"><small>${i + 1}</small>${d === null ? "" : signed(d)}</span>`;
    }).join("");
  }

  function renderCount(g, room) {
    const c = g.count;
    tipSlot($("bj-count"), !!c, room);
    if (!c) return;
    const good = c.edge > 0;
    $("bj-count-body").innerHTML = `
      <div class="bj-gauge"><span>이번 판 유불리${g.players.length > 1 && g.options.dealer === "master" ? " (딜러와 1:1이면)" : ""}</span><b class="${good ? "good" : "bad"}">${c.edge > 0 ? "+" : ""}${c.edge.toFixed(2)}%</b></div>
      <div class="bj-gauge"><span title="남은 카드에 10과 A가 많을수록 올라갑니다">트루 카운트</span><b>${c.true > 0 ? "+" : ""}${c.true.toFixed(1)}</b></div>
      <div class="bj-gauge"><span>다음 카드가 10일 확률</span><b>${c.ten.toFixed(1)}%</b></div>
      <p class="tip-detail">${
        g.phase === "play" && g.isMyTurn
          ? "버튼의 숫자는 그 선택으로 평균 몇 칩을 따거나 잃는지입니다."
          : good
            ? "10과 A가 많이 남아 유리해요. 크게 걸 때입니다."
            : "딜러가 조금 유리합니다. 순위가 급하지 않으면 작게 거세요."
      }</p>`;
  }

  // ==================== RESULT ====================
  const GRADES = [
    [3000, "🏆 전설의 승부사", 5],
    [2000, "🎩 카지노의 단골손님", 4],
    [1500, "🎉 두둑한 주머니", 3],
    [1000, "🙂 본전은 지켰다", 2],
    [500, "😅 수업료를 냈다", 1],
    [50, "😵 지갑이 얇아졌다", 0],
    [-Infinity, "💸 빈손으로 귀가", 0],
  ];
  const grade = (score) => GRADES.find((x) => score >= x[0]);
  let noted = null; // { key, html }: the record is compared once per match

  function resultNote(room) {
    const g = room.game;
    if (!g || g.standings.length !== 1 || g.mySeat < 0) return "";
    const score = g.standings[0].score;
    const key = `${room.code}|${room.matches}|${score}`;
    if (noted && noted.key === key) return noted.html;
    const at = `blackjack-best-${g.options.dealer}-${g.hands}`;
    const saved = localStorage.getItem(at);
    const best = saved === null ? null : Number(saved);
    const record = best === null || score > best;
    if (record) localStorage.setItem(at, String(score));
    const stars = grade(score)[2];
    noted = {
      key,
      html: `<b class="bj-stars">${"★".repeat(stars)}${"☆".repeat(5 - stars)}</b> ${esc(g.dealerName)} · ${g.hands}판 ${best === null ? "첫 기록" : record ? "<b>새 기록!</b>" : `최고 기록 ${num(best)}칩`}`,
    };
    return noted.html;
  }

  // ==================== INPUT ====================
  document.addEventListener("DOMContentLoaded", () => {
    $("bj-chart").innerHTML = `<table class="bj-chart"><tr><th>내 패</th>${["2", "3", "4", "5", "6", "7", "8", "9", "10", "A"].map((x) => `<th>${x}</th>`).join("")}</tr>${CHART.map(([name, row]) => `<tr><th>${name}</th>${[...row].map((x) => `<td class="${x.toLowerCase()}">${x}</td>`).join("")}</tr>`).join("")}</table>`;
    const el = $("bj-controls");
    el.addEventListener("click", (e) => {
      const b = e.target.closest("[data-bj]");
      if (b && !b.disabled) press(b.dataset.bj, b.dataset.arg);
    });
    el.addEventListener("input", (e) => e.target.id === "bj-range" && setAmount(Number(e.target.value)));
    el.addEventListener("change", (e) => {
      if (e.target.id !== "bj-range") return;
      e.target.blur();
      setAmount(Number(e.target.value));
    });
  });

  document.addEventListener("keydown", (e) => {
    const room = W() && W().room;
    if (!room || room.gameId !== "blackjack" || room.status !== "playing" || !room.game) return;
    if (e.repeat && !e.key.startsWith("Arrow")) return;
    if (e.ctrlKey || e.metaKey || e.altKey || (/^(INPUT|TEXTAREA|SELECT)$/.test(e.target.tagName) && e.target.type !== "range")) return;
    if (document.querySelector(".modal:not(.hidden)")) return;
    const g = room.game;
    const p = me(g);
    if (!p || p.out) return;
    const betting = g.phase === "bet" && (!p.placed || editing);
    if (e.code === "Space" || e.key === "Enter") {
      if (!betting && g.phase !== "payout") return;
      e.preventDefault();
      if (betting) placeBet();
      else if (!p.ready) press("next");
      return;
    }
    const step = { ArrowUp: 50, ArrowRight: 10, ArrowDown: -50, ArrowLeft: -10 }[e.key];
    if (betting && step) {
      e.preventDefault();
      setAmount(amount + step);
      return;
    }
    const kind = Object.keys(MOVES).find((k) => e.code === `Key${MOVES[k][2]}`);
    if (kind && g.isMyTurn && (g.moves || []).some((m) => m.act === kind)) act(kind);
  });

  // ==================== LOBBY ====================
  function renderLobby(room) {
    const wrap = $("lobby-blackjack-options");
    if (!wrap) return;
    const show = room.gameId === "blackjack";
    wrap.classList.toggle("hidden", !show);
    if (!show) return;
    const dis = room.hostId === room.myId ? "" : "disabled";
    const opts = { dealer: "casino", hands: 10, decks: 6, ...(room.gameOptions || {}) };
    const pick = (key, list, unit) =>
      `<select data-bj-opt="${key}" ${dis}>${list.map(([v, t]) => `<option value="${v}" ${opts[key] === v ? "selected" : ""}>${t || v + unit}</option>`).join("")}</select>`;
    wrap.innerHTML = `
      <div class="tabula-lobby-head"><strong>🃏 블랙잭 설정</strong>
        <span class="tabula-balance">${room.players.length === 1 ? "혼자 하면 칩을 얼마나 불리는지 기록을 겨룹니다" : "칩이 가장 많은 사람이 이깁니다"}</span></div>
      <div class="bj-dealers" role="radiogroup" aria-label="딜러">${Object.entries(DEALERS)
        .map(
          ([k, [name, desc, , lv]]) =>
            `<button type="button" role="radio" aria-checked="${opts.dealer === k}" class="bj-pick ${opts.dealer === k ? "on" : ""}" data-bj-dealer="${k}" ${dis}><img src="blackjack/${k}.webp" alt="" /><span><b>${name} <i>${lv}</i></b><small>${desc}</small></span></button>`
        )
        .join("")}</div>
      <div class="bj-selects"><label><b>판 수</b>${pick("hands", [[10], [15], [20]], "판")}</label>
        <label><b>카드</b>${pick("decks", [[1, "1벌 (카드 세기 쉬움)"], [2, "2벌"], [6, "6벌 (카지노 방식)"]])}</label></div>`;
    if (dis) return;
    const send = (more) => W().send({ type: "update_settings", gameOptions: { ...opts, ...more } });
    wrap.querySelectorAll("[data-bj-dealer]").forEach((b) => b.addEventListener("click", () => send({ dealer: b.dataset.bjDealer })));
    wrap.querySelectorAll("[data-bj-opt]").forEach((s) => s.addEventListener("change", () => send({ [s.dataset.bjOpt]: Number(s.value) })));
  }

  // ==================== TUTORIAL ====================
  const C = (rank, suit = 0) => suit * 13 + ["A", "2", "3", "4", "5", "6", "7", "8", "9", "10", "J", "Q", "K"].indexOf(rank);
  const show = (...list) => `<span class="bj-cards bj-guide">${list.map((c) => card(c)).join("")}</span>`;
  const side = (name, list, total) => `<div class="bj-gd-side"><small>${name}</small>${show(...list)}<b>${total}</b></div>`;

  function openTutorial() {
    const G = window.Guide;
    const { yes, no, say, btn } = G;
    const table = (...sides) => `<div class="bj-gd-table">${sides.join("")}</div>`;
    G.open({
      title: "🎓 블랙잭 튜토리얼",
      sub: "",
      steps: [
        {
          h: "21에 가깝게, 넘지는 않게",
          d: "카드 합이 **21을 넘지 않으면서 딜러보다 높으면** 이깁니다. J·Q·K는 10이고, **A는 1이나 11** 중 유리한 쪽으로 셉니다. 이 패는 **몇 점**일까요?",
          play: {
            init: () => ({}),
            view: (s, done) => table(side("내 패", [C("A", 1), C("6"), C("K", 3)], done ? "17" : "?")) + G.row(...["17", "27", "26"].map((n) => btn("sum", n, n, done && n === "17" ? "on" : "", done))),
            act: (s, what, n) => (n === "17" ? yes("A를 11로 세면 27이라 넘치니 1로 셉니다. 1 + 6 + 10 = **17**.") : no("21을 넘으면 A는 11이 아니라 **1**로 셉니다.")),
            solve: [["sum", "17"]],
          },
        },
        {
          h: "히트와 스탠드",
          d: "**히트**는 한 장 더, **스탠드**는 멈추기입니다. 21을 넘으면(버스트) 딜러 패와 상관없이 바로 집니다. 내 패는 12, 딜러가 보여 준 카드는 10. 어떻게 할까요?",
          play: {
            init: () => ({ mine: [C("7", 2), C("5", 3)] }),
            view: (s, done) => table(side("딜러", [C("K", 1), -1], "10 + ?"), side("내 패", s.mine, s.mine.length > 2 ? "20" : "12")) + G.row(btn("go", "hit", "히트", "", done), btn("go", "stand", "스탠드", "", done)),
            act(s, what, m) {
              if (m === "stand") return no("딜러가 10을 들고 있으면 17 이상이 될 때가 많아요. 12로 멈추면 거의 집니다.");
              s.mine.push(C("8"));
              return yes("8을 받아 20! 딜러 카드가 **7 이상이면 17이 될 때까지** 받는 것이 기본입니다.");
            },
            solve: [["go", "hit"]],
          },
        },
        {
          h: "딜러가 약할 때는 기다리기",
          d: "딜러는 17이 될 때까지 받아야 해서, **4-6을 보이면 버스트할 때가 많아요**. 내 패는 13, 딜러는 6. 이번에는?",
          play: {
            init: () => ({ d: [C("6", 1), -1] }),
            view: (s, done) => table(side("딜러", s.d, done ? "26 버스트" : "6 + ?"), side("내 패", [C("10", 2), C("3")], "13")) + G.row(btn("go", "hit", "히트", "", done), btn("go", "stand", "스탠드", "", done)),
            act(s, what, m) {
              if (m === "hit") return no("9 이상이 나오면 내가 먼저 버스트예요. 딜러가 먼저 넘치게 두는 편이 낫습니다.");
              s.d = [C("6", 1), C("Q"), C("10", 3)];
              return yes("딜러가 16에서 10을 받아 버스트! 13으로도 이겼어요.");
            },
            solve: [["go", "stand"]],
          },
        },
        {
          h: "더블과 스플릿",
          d: "첫 두 장에서만 쓸 수 있습니다. **더블**은 두 배를 걸고 딱 한 장만, **스플릿**은 같은 점수 두 장을 두 패로 나눠 하나씩 겨룹니다. 내 패가 **8 두 장(16)**이라면?",
          play: {
            init: () => ({ on: false }),
            view: (s, done) =>
              table(side("딜러", [C("7", 1), -1], "7 + ?"), ...(s.on ? [side("첫째 패", [C("8", 1), C("10", 3)], "18"), side("둘째 패", [C("8"), C("J", 2)], "18")] : [side("내 패", [C("8", 1), C("8")], "16")])) +
              G.row(btn("go", "hit", "히트", "", done), btn("go", "double", "더블", "", done), btn("go", "split", "스플릿", "", done)),
            act(s, what, m) {
              if (m === "double") return no("16에서 한 장을 받으면 버스트할 때가 많은데, 거기에 두 배를 걸면 아까워요. 더블은 **10이나 11일 때** 가장 좋습니다.");
              if (m === "hit") return no("16은 가장 나쁜 패예요. 나쁜 패 하나를 **괜찮은 패 둘**로 바꿀 수 있습니다.");
              s.on = true;
              return yes("8에서 다시 시작해 18이 두 개! **A 두 장과 8 두 장은 항상 나누고**, 10 두 장은 나누지 마세요.");
            },
            solve: [["go", "split"]],
          },
        },
        {
          h: "마지막에 칩이 가장 많으면 승리",
          d: "모두 1,000칩으로 시작하고, 베팅은 **몰래 동시에** 정합니다. 마지막 판은 상한이 없어요. 마지막 판인데 나는 800칩, 1등은 1,000칩이고 1등은 50칩만 걸 것 같다면?",
          play: {
            init: () => ({}),
            view: (s, done) => G.row(G.chip("1등 1,000칩"), G.chip("나 800칩", "gold")) + G.row(...["50", "100", "300"].map((n) => btn("bet", n, `${n}칩 걸기`, done && n === "300" ? "on" : "", done))),
            act: (s, what, n) => (n === "300" ? yes("이기면 1,100칩! 1등이 50칩을 따도 1,050칩이라 앞섭니다. 뒤처졌을 때는 **따라잡을 만큼** 걸어야 해요.") : no(`이겨도 ${800 + Number(n)}칩이라 1등을 넘지 못해요.`)),
            solve: [["bet", "300"]],
          },
        },
        {
          h: "딜러 고르기",
          d: "방 설정에서 딜러를 고릅니다. **승부사 딜러**는 17 규칙을 따르지 않아요. 내가 19로 멈추면 18에서도 더 받습니다. 여럿이 할 때는 **큰돈이 걸린 패**를 노려요. 딜러도 앞으로 나올 카드는 모릅니다.",
          v: () => `<div class="bj-gd-dealers">${Object.entries(DEALERS).map(([k, d]) => `<div><img src="blackjack/${k}.webp" alt="" /><b>${d[0]}</b><small>${d[2].split(" · ")[0]}</small></div>`).join("")}</div>`,
        },
      ],
    });
  }

  // Basic strategy against the casino dealer: the table the normal bot plays by
  // (chart in ev.go), dealer 2-10 and A from left to right.
  const CHART = [
    ["8 이하", "HHHHHHHHHH"], ["9", "HDDDDHHHHH"], ["10", "DDDDDDDDHH"], ["11", "DDDDDDDDDD"], ["12", "HHSSSHHHHH"], ["13-16", "SSSSSHHHHH"], ["17 이상", "SSSSSSSSSS"],
    ["A+2", "HHHHDHHHHH"], ["A+3", "HHHDDHHHHH"], ["A+4, A+5", "HHDDDHHHHH"], ["A+6", "HDDDDHHHHH"], ["A+7", "DDDDDSSHHH"], ["A+8", "SSSSDSSSSS"], ["A+9", "SSSSSSSSSS"],
    ["A A, 8 8", "PPPPPPPPPP"], ["2 2, 3 3, 7 7", "PPPPPPHHHH"], ["4 4", "HHHPPHHHHH"], ["5 5", "DDDDDDDDHH"], ["6 6", "PPPPPHHHHH"], ["9 9", "PPPPPSPPSS"], ["10 10", "SSSSSSSSSS"],
  ];

  function reset() {
    lastRoom = null;
    amount = lastBet = 0;
    editing = false;
    sentSeq = -1;
    sparks = [];
    due.clear();
    landings.forEach(clearTimeout);
  }

  window.GameRegistry.register({
    id: "blackjack",
    // Lobby badge: an ace and a ten on green felt (original art).
    icon: `<rect width="40" height="40" rx="10" fill="#0e4a35"/>
      <g transform="rotate(-10 15 21)"><rect x="7" y="9" width="16" height="23" rx="3" fill="#fbf7ec"/><path d="M15 14.5c2 3 5 4.600 5 7.200a2.500 2.500 0 0 1-4.200 1.800l.8 3h-3.200l.8-3A2.500 2.500 0 0 1 10 21.700c0-2.600 3-4.200 5-7.200z" fill="#1b2430"/></g>
      <g transform="rotate(12 26 22)"><rect x="18.500" y="10" width="16" height="23" rx="3" fill="#fbf7ec" stroke="#0e4a35" stroke-width="1.200"/><path d="M26.500 27.500c-2.500-2.600-5-4.300-5-6.700a2.500 2.500 0 0 1 5-.9 2.500 2.500 0 0 1 5 .9c0 2.400-2.500 4.100-5 6.700z" fill="#d23c3c"/></g>`,
    view: "blackjack",
    prefix: "bj",
    render,
    renderLobby,
    reset,
    resultNote,
    rulesModal: "modal-rules-blackjack",
    openTutorial,
    seatColors: COLORS,
    brief: {
      lines: [
        "카드 합이 **21을 넘지 않으면서** 딜러보다 높으면 건 만큼 땁니다.",
        "한 장 더 받거나(**히트**) 멈추고(**스탠드**), 좋은 기회에는 두 배로 겁니다(**더블**).",
        "정해진 판이 끝났을 때 **칩이 가장 많은 사람**이 이깁니다.",
      ],
      pic: () => `<div class="bj-gd-table">${side("나", [C("A"), C("K", 1)], "블랙잭!")}${side("딜러", [C("10", 3), C("9", 2)], "19")}</div>`,
    },
    options: { showTips: true, turnTimer: true, defaultMaxPlayers: 4 },
  });
})();
