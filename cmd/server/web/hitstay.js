// 히트 스테이 (hitstay) table UI. Rendered by app.js when room.gameId === "hitstay".
// The chips list, the buttons and the lobby selects look as in blackjack.css.
(function () {
  const { $, W, esc, sendAction, newcomers, tipSlot, still } = window.WBGUtil;

  const DECK = [[-1, 7], [1, 7], [2, 6], [3, 5], [4, 4], [5, 3], [6, 2], [7, 1]];
  const RESULTS = { win: "승리", draw: "무승부", lose: "패", over: "초과", fold: "폴드" };
  const COLORS = ["#ff7b72", "#6cb6ff", "#ffd257", "#63d297", "#c79bff", "#4fd6de", "#ffa3d1"];

  let lastRoom = null;
  let raiseTo = 0; // the raise being made up
  let sentSeq = -1; // state my last click was about: ignore a second click
  let heard = ""; // last result that made a sound
  let lobbyOf = ""; // the room whose lobby was here: its first round is new to me
  let pot = ""; // chips that went in: round and how many
  let betKey = ""; // the bet the raise was made up for

  const signed = (n) => (n > 0 ? `+${n}` : `${n}`).replace("-", "−");
  const face = (v) => (v < 0 ? `−${-v}` : `${v}`);
  const me = (g) => (g.mySeat >= 0 ? g.players[g.mySeat] : null);
  const betting = (g) => g.phase === "bet1" || g.phase === "bet2";
  const over = (g) => g.phase === "show" || g.finished;

  // ==================== CARDS ====================
  const LANDS = 0.24; // seconds a card is in the air, as in hitstay.css
  const dealt = newcomers(700); // cards that come to the table
  const turned = newcomers(700); // cards of others that are turned over
  const rolled = newcomers(900);

  const HIDDEN = 0; // no card has this value
  function card(c, attr = "", cls = "") {
    if (c.v === HIDDEN) return `<span class="hs-card back ${cls}" ${attr} role="img" aria-label="뒷면 카드"></span>`;
    return `<span class="hs-card ${c.v < 0 ? "neg" : ""} ${cls}" ${attr} role="img" aria-label="${face(c.v)}"><b>${face(c.v)}</b></span>`;
  }

  const cardKey = (g, seat, i) => `${g.round}|${seat}|${i}`;

  const dieKey = (g) => `${g.round}|die`;
  const known = (g) => landed(dieKey(g)); // the limit

  // When the die stops and each card in the air lands or lies open. Sums count
  // only what is on the table, and who won is told once every card is.
  const due = new Map();
  let landings = [];
  const landed = (k) => !(due.get(k) > performance.now());
  const settled = () => [...due.keys()].every(landed);

  function seeCards(g) {
    window.SoundFX.readyCard();
    window.SoundFX.readyChips();
    if (lobbyOf === lastRoom.code) {
      // Nothing was on the table before the match.
      for (const seen of [rolled, dealt, turned]) seen.see(lastRoom.code, []);
      lobbyOf = "";
    }
    const now = performance.now();
    due.forEach((t, k) => t <= now && due.delete(k));
    const n = g.players.length;
    const order = Array.from({ length: n }, (_, k) => g.players[(g.first + k) % n]);
    const keys = [];
    for (let i = 0; i < 40; i++) order.forEach((p) => i < p.cards.length && keys.push(cardKey(g, p.seat, i)));
    // The die is thrown first. Nobody is told the limit before it lies still, and
    // then the cards come.
    let roll = 0;
    if (rolled.see(lastRoom.code, [`${g.round}`]).length) {
      const { stops, clear } = window.HitDie.roll(g.limit, `${lastRoom.code}|${lastRoom.matches}|${g.round}`, (hard, side) => window.SoundFX.dieHit("felt", hard, side));
      roll = clear;
      due.set(dieKey(g), now + stops * 1000);
    } else window.HitDie.show(g.limit);
    const step = 0.11;
    const at = new Map();
    dealt.see(lastRoom.code, keys, (k) => {
      if (!at.has(k)) at.set(k, roll + at.size * step);
      return at.get(k) * 1000;
    }).forEach((k) => {
      due.set(k, now + (at.get(k) + LANDS) * 1000);
      window.SoundFX.card(at.get(k) + LANDS);
    });
    // Others turn their cards over one player after the other.
    const flips = [];
    order.forEach((p) => p.seat !== g.mySeat && p.cards.forEach((c, i) => i < 3 && c.v !== HIDDEN && flips.push(`${cardKey(g, p.seat, i)}|open`)));
    const seats = [];
    const when = (k) => {
      const seat = k.split("|")[1];
      if (!seats.includes(seat)) seats.push(seat);
      return seats.indexOf(seat) * (g.shown ? 0.45 : 0.14);
    };
    const wait = new Map();
    turned.see(lastRoom.code, flips, (k) => {
      wait.set(k, when(k));
      return wait.get(k) * 1000;
    }).forEach((k) => {
      due.set(k, now + (wait.get(k) + LANDS) * 1000);
      window.SoundFX.card(wait.get(k) + LANDS);
    });
  }

  // What lies on the table by now: the sum anyone can see, and the whole one if I
  // may know it.
  function sums(g, p) {
    let seen = 0;
    let total = 0;
    let known = p.cards.some((_, i) => landed(cardKey(g, p.seat, i)));
    p.cards.forEach((c, i) => {
      const there = landed(cardKey(g, p.seat, i));
      if (!there) return;
      if (c.v === HIDDEN || !landed(`${cardKey(g, p.seat, i)}|open`)) {
        known = false;
        return;
      }
      total += c.v;
      if (c.open) seen += c.v;
    });
    return { seen, total: known ? total : null };
  }

  function hand(g, p, pick) {
    const n = p.cards.length;
    return `<span class="hs-cards" style="--n:${n};--m:${Math.ceil(n / 2)}">${p.cards
      .map((c, i) => {
        const k = cardKey(g, p.seat, i);
        const fx = turned.attr(`${k}|open`, "flip") || dealt.attr(k, "deal");
        const mine = p.seat === g.mySeat;
        const cls = `${c.hit ? "hit" : ""} ${mine && c.open && i < 3 && !g.shown ? "shown" : ""}`;
        if (pick) return `<button type="button" class="hs-pick" data-hs="open" data-arg="${i}" aria-label="${face(c.v)} 공개">${card(c, fx, cls)}<kbd>${i + 1}</kbd></button>`;
        return card(c, fx, cls);
      })
      .join("")}</span>`;
  }

  // ==================== RENDER ====================
  function render(room) {
    lastRoom = room;
    const g = room.game;
    if (!g) return;
    sentSeq = -1;
    const mine = me(g);
    const key = `${g.round}|${g.phase}|${g.high}|${g.isMyTurn}`;
    if (key !== betKey) {
      betKey = key;
      raiseTo = lowRaise(g);
    }
    $("hs-room-badge").textContent = `방 ${room.code}`;
    $("hs-round-badge").textContent = g.finished ? "게임 종료" : g.rounds ? `${g.round} / ${g.rounds} 라운드` : `${g.round} 라운드`;
    $("hs-spectator-badge").classList.toggle("hidden", !!mine);
    W().updateTimerBadge();
    $("view-hitstay").classList.toggle("bj-crowd", g.players.length > 4);

    hearChips(g);
    if (!document.querySelector("#hs-middle .hs-die")) renderMiddle(g); // the die is thrown to its place
    seeCards(g);
    renderTable();
    landings.forEach(clearTimeout);
    landings = [...new Set(due.values())].map((t) => setTimeout(renderTable, t - performance.now() + 2));
    renderControls(g);
    renderDeck(g);
    renderTip(g, room);
    if (g.finished) {
      W().renderResultModal(g);
      $("result-subtitle").textContent = `${g.standings[1].rank === 1 ? "동점 " : ""}${g.standings[0].scoreLabel} · ${g.round}라운드`;
    } else $("modal-result").classList.add("hidden");
  }

  // Every bet is heard, whoever makes it.
  function hearChips(g) {
    const paid = g.players.reduce((sum, p) => sum + p.paid, 0);
    const [round, before] = pot.split("|");
    if (round === `${lastRoom.code}${g.round}` && paid > before && !document.hidden) window.SoundFX.chips();
    pot = `${lastRoom.code}${g.round}|${paid}`;
  }

  // Runs again for every card that lands.
  function renderTable() {
    const g = lastRoom && lastRoom.game;
    if (!g) return;
    renderMiddle(g);
    renderSeats(g);
    renderMine(g);
    if (over(g) && !settled()) return;
    $("hs-banner").className = "turn-banner" + (owes(g) ? " my-turn" : "");
    $("hs-banner-text").innerHTML = banner(g);
    renderRank(g);
    $("hs-log").innerHTML = (g.log || [])
      .slice(0, known(g) ? undefined : g.log.findLastIndex((l) => l.startsWith("🎲")))
      .reverse()
      .map((l) => `<div class="tb-log-item">${esc(l)}</div>`)
      .join("");
    sound(g, me(g));
  }

  // Whether the table waits for me.
  function owes(g) {
    const p = me(g);
    if (!p || p.out) return false;
    if (g.phase === "open") return !p.picked;
    if (g.phase === "show") return !p.ready;
    return g.isMyTurn;
  }

  function sound(g, p) {
    const key = `${lastRoom.code}|${g.round}|${g.phase}`;
    if (g.phase !== "show" || heard === key) return;
    heard = key;
    if (!p || !p.result || still()) return;
    if (p.net > 0) window.SoundFX.score();
    else if (p.net < 0) window.SoundFX.hold(false);
  }

  function banner(g) {
    const p = me(g);
    const sub = `<small class="bj-say">${esc(g.say)}</small>`;
    const line = (t) => `<span>${t}</span>${sub}`;
    if (!known(g)) return `<span>🎲 <b>${g.round}라운드</b>, 한계 숫자를 정합니다.</span><small class="bj-say">&nbsp;</small>`;
    if (g.finished) return `<span>${esc(g.say)}</span>`;
    if (g.phase === "open") {
      if (owes(g)) return line("👁️ 공개할 <b>카드 한 장</b>을 고르세요.");
      return line(`${g.players.filter((x) => !x.out && !x.picked).length}명이 공개할 카드를 고르는 중… 모두 고르면 함께 뒤집습니다.`);
    }
    if (g.phase === "show") {
      if (p && p.result) return `<span>${p.net > 0 ? "🎉" : p.net < 0 ? "💸" : "🤝"} ${RESULTS[p.result]} <b>${signed(p.net)}개</b></span>${sub}`;
      return `<span>${esc(g.say)}</span>`;
    }
    const what = g.phase === "bet1" ? "1차 베팅" : g.phase === "bet2" ? "2차 베팅" : "히트 · 스테이";
    if (!g.isMyTurn) return line(`${what}: ${esc(g.players[g.turn].name)}님이 고르는 중…`);
    if (g.phase === "draw") return line(`🃏 <b>내 차례</b>: 한 장 더 받을까요?`);
    const cost = Math.max(g.high, 1) - p.bet;
    return line(`💰 <b>${what}, 내 차례</b>: ${g.high ? `따라가려면 <b>${cost}개</b>` : "적어도 <b>1개</b>는 걸어야 해요"}`);
  }

  // ---- limit, pot ----
  function renderMiddle(g) {
    const up = g.rise - ((g.round - 1) % g.rise);
    const rising = g.rounds && g.round + up > g.rounds ? "" : `${up}라운드 뒤 +1`;
    const paid = over(g);
    $("hs-middle").innerHTML = `
      <div class="hs-ante"><small>기본 칩</small><b>${g.ante}개</b><small>${rising}&nbsp;</small></div>
      <div class="hs-limit"><div class="hs-die" role="img" aria-label="${known(g) ? `한계 ${g.limit}` : "주사위를 굴리는 중"}" title="8면 주사위: 5-12"></div><small>한계</small></div>
      <div class="hs-pot ${paid && settled() ? "paid" : ""}"><small>쌓인 칩</small><b>${coins(g.pot, 6)}<span>${g.pot}개</span></b><em class="${betting(g) && g.high && known(g) ? "" : "none"}">지금 베팅 <b>${g.high}개</b></em></div>`;
  }

  // What someone has bet, as a plate that is there all round: gold for the bet to
  // match, and what is missing for those who have not matched it.
  function stake(g, p) {
    const plate = (cls, n, text) => `<div class="hs-stake ${cls}"><u></u><b>${n}</b><span>${text}</span></div>`;
    if (!p.cards.length) return "";
    if (p.folded) return plate("past", p.paid, "폴드");
    if (!betting(g)) return plate("past", p.paid, "낸 칩");
    if (!p.bet) return plate("none", 0, g.high ? `${g.high} 부족` : "아직");
    if (p.bet < g.high) return plate("short", p.bet, `${g.high - p.bet} 부족`);
    const did = p.did.split(" ")[0];
    return plate(did === "콜" ? "even" : "top", p.bet, did || "베팅");
  }

  const coins = (n, most) => `<i class="hs-coins">${"<u></u>".repeat(Math.min(most, Math.ceil(n / 4)))}</i>`;

  // Chips as they were before the pot is handed out, until every card is open.
  const chipsNow = (g, p) => (over(g) && !settled() && !g.finished ? p.chips - p.net - p.paid : p.chips);

  function sumText(g, p) {
    const s = sums(g, p);
    if (s.total !== null) return { text: s.total > g.limit ? `${s.total} 초과` : face(s.total), cls: s.total > g.limit ? "over" : s.total === g.limit ? "exact" : "" };
    return { text: p.cards.some((c) => c.open) ? `${face(s.seen)} + ?` : "?", cls: "" };
  }

  function tag(g, p) {
    if (p.out && !p.cards.length) return "탈락";
    if (p.folded && !over(g)) return ""; // on the plate
    if (over(g)) return p.result && settled() ? `<em class="bj-res ${p.net > 0 ? "good" : p.net < 0 ? "bad" : ""}">${RESULTS[p.result]} ${signed(p.net)}</em>` : "";
    if (g.phase === "open") return p.picked ? "✔ 골랐음" : "고르는 중…";
    if (g.turn === p.seat) return "고르는 중…";
    return p.did && !betting(g) ? `<em class="hs-did">${esc(p.did)}</em>` : "";
  }

  function renderSeats(g) {
    const others = [];
    const n = g.players.length;
    for (let k = 1; k <= n; k++) {
      const p = g.players[(Math.max(0, g.mySeat) + k) % n];
      if (p.seat !== g.mySeat) others.push(p);
    }
    const el = $("hs-seats");
    el.style.setProperty("--k", others.length);
    el.style.setProperty("--k2", others.length > 3 ? 3 : others.length);
    el.dataset.k = others.length;
    el.innerHTML = others
      .map((p) => {
        const t = sumText(g, p);
        const best = over(g) && settled() && (p.result === "win" || p.result === "draw");
        return `<div class="hs-seat ${g.turn === p.seat ? "live" : ""} ${p.folded ? "folded" : ""} ${p.out && !p.cards.length ? "out" : ""} ${best ? "won" : ""}" style="--pc:${COLORS[p.seat]}">
            <div class="hs-name"><b>${p.seat === g.first ? `<i title="이번 라운드에 먼저 하는 사람">선</i>` : ""}${esc(p.name)}</b><small>🪙 ${chipsNow(g, p)}</small></div>
            ${hand(g, p)}
            <div class="hs-under">${p.cards.length ? `<strong class="bj-total ${t.cls}">${t.text}</strong>` : ""}<span class="hs-tag">${tag(g, p)}</span></div>
            ${stake(g, p)}
          </div>`;
      })
      .join("");
  }

  function renderMine(g) {
    const p = me(g);
    $("hs-mine").classList.toggle("hidden", !p);
    $("hs-controls").classList.toggle("hidden", !p);
    if (!p) return;
    if (!p.cards.length) {
      $("hs-mine").innerHTML = `<p class="bj-empty">칩을 다 잃었어요. 남은 라운드를 지켜보세요.</p>`;
      return;
    }
    const pick = g.phase === "open" && !p.picked;
    const s = known(g) ? sums(g, p) : { total: null };
    const gap = g.limit - s.total;
    const word = s.total === null ? "" : gap < 0 ? `${-gap} 초과` : gap === 0 ? "딱 맞음!" : `${gap} 남음`;
    const won = over(g) && settled() && (p.result === "win" || p.result === "draw");
    const held = document.activeElement && $("hs-mine").contains(document.activeElement) ? document.activeElement.dataset.arg : null;
    $("hs-mine").innerHTML = `
      <div class="hs-side"><small>${p.seat === g.first ? `<i class="hs-lead">선</i> ` : ""}내 칩</small><b>🪙 ${chipsNow(g, p)}</b>${stake(g, p)}</div>
      <div class="hs-hand ${p.folded ? "folded" : ""} ${won ? "won" : ""}">${hand(g, p, pick)}</div>
      <div class="hs-side hs-sum ${s.total === null ? "" : gap < 0 ? "over" : gap === 0 ? "exact" : ""}"><small>내 합 / 한계</small><b>${s.total === null ? "" : face(s.total)} / ${known(g) ? g.limit : "?"}</b><small>${p.folded ? "폴드함" : word}&nbsp;</small></div>`;
    if (held !== null) {
      const b = $("hs-mine").querySelector(`[data-arg="${held}"]`);
      if (b) b.focus({ preventScroll: true });
    }
  }

  // ---- buttons ----
  const lowRaise = (g) => Math.min(g.cap, Math.max(g.high, 1) + 1);
  const clamp = (g, n) => Math.max(lowRaise(g), Math.min(g.cap, Math.round(n)));

  function renderControls(g) {
    const el = $("hs-controls");
    const p = me(g);
    if (!p) return;
    const wait = (text) => `<p class="bj-wait">${text}</p>`;
    const btn = (what, arg, html, cls = "", off = false) => `<button type="button" class="${cls}" data-hs="${what}" data-arg="${arg}" ${off ? "disabled" : ""}>${html}</button>`;
    let html = "";
    if (g.finished) html = wait("게임이 끝났습니다.");
    else if (g.phase === "show" && !p.out) {
      const people = g.players.filter((x) => !x.isBot && !x.out);
      const who = people.length > 1 ? ` (${people.filter((x) => x.ready).length}/${people.length})` : "";
      html = p.ready ? wait(`다른 사람을 기다리는 중${who}`) : btn("next", "", `<b>${g.rounds && g.round === g.rounds ? "결과 보기" : "다음 라운드"}${who}</b><small><kbd>Space</kbd></small>`, "btn btn-gold bj-go wide");
    } else if (p.out) html = wait("탈락했습니다.");
    else if (p.folded) html = wait("이번 라운드는 폴드했습니다.");
    else if (g.phase === "open") html = wait(p.picked ? "모두 고르면 함께 공개합니다." : "위에서 공개할 카드를 누르세요. 나머지 두 장은 나만 봅니다.");
    else if (g.phase === "draw") {
      const t = g.tip;
      if (p.stayed) html = wait("스테이했습니다.");
      else
        html =
          btn("hit", "", `<b>히트 <kbd>H</kbd></b><small>공개로 한 장 더</small>${t && g.isMyTurn ? `<em>이길 확률 ${t.hit}%</em>` : ""}`, "btn bj-move", !g.isMyTurn) +
          btn("stay", "", `<b>스테이 <kbd>S</kbd></b><small>이번 라운드는 그만 받기</small>${t && g.isMyTurn ? `<em>이길 확률 ${t.stay}%</em>` : ""}`, "btn bj-move", !g.isMyTurn);
    } else {
      const call = Math.max(g.high, 1);
      const cost = call - p.bet;
      const can = g.isMyTurn && g.cap > call;
      const min = lowRaise(g);
      const quick = [["½팟", call + Math.ceil((g.pot + cost) / 2)], ["팟", call + g.pot + cost], ["최대", g.cap]];
      html = `${btn("fold", "", `<b>폴드 <kbd>F</kbd></b><small>포기하기</small>`, "btn bj-move hs-fold", !g.isMyTurn)}
        ${btn("call", "", `<b>${g.high ? "콜" : "1개 걸기"} <kbd>C</kbd></b><small>${g.high ? (cost ? `${cost}개 더 걸기` : "그대로") : "체크 대신 최소 베팅"}</small>`, "btn bj-move", !g.isMyTurn)}
        <div class="hs-raise"><div class="hs-quick">${quick.map(([t, v]) => btn("set", v, t, `hs-size ${can && raiseTo === clamp(g, v) ? "on" : ""}`, !can)).join("")}</div>
          <div class="bj-amount">${btn("add", -1, "−", "bj-step", !can || raiseTo <= min)}<input id="hs-range" type="range" min="${min}" max="${Math.max(min, g.cap)}" value="${raiseTo}" aria-label="레이즈할 칩" ${can ? "" : "disabled"} />${btn("add", 1, "+", "bj-step", !can || raiseTo >= g.cap)}</div></div>
        ${btn("raise", "", can ? `<b id="hs-to">${raiseTo}개로</b><small>${g.high ? "레이즈" : "베팅"} <kbd>R</kbd></small>` : `<b>레이즈</b><small>${g.isMyTurn ? "더 걸 수 없음" : "내 차례에"}</small>`, "btn btn-gold bj-go hs-go", !can)}`;
    }
    // Dragging the slider must not replace it.
    const range = $("hs-range");
    if (range && document.activeElement === range && !range.disabled && html.includes("hs-range") && g.isMyTurn) {
      range.value = raiseTo;
      if ($("hs-to")) $("hs-to").textContent = `${raiseTo}개로`;
      el.querySelectorAll(".hs-size").forEach((b) => b.classList.toggle("on", clamp(g, Number(b.dataset.arg)) === raiseTo));
      return;
    }
    el.innerHTML = html;
  }

  // One send per game state, so a double click cannot act twice.
  function send(type, payload) {
    const g = lastRoom && lastRoom.game;
    if (!g || sentSeq === g.seq) return;
    if (sendAction(type, payload) !== false) sentSeq = g.seq;
  }

  function setRaise(n) {
    const g = lastRoom.game;
    raiseTo = clamp(g, n);
    renderControls(g);
  }

  function press(what, arg) {
    const g = lastRoom && lastRoom.game;
    if (!g) return;
    if (what === "set") setRaise(Number(arg));
    else if (what === "add") setRaise(raiseTo + Number(arg));
    else if (what === "open") send("open", { card: Number(arg) });
    else if (what === "call") send("bet", { to: Math.max(g.high, 1) });
    else if (what === "raise") send("bet", { to: raiseTo });
    else send(what);
  }

  // ---- beside the table ----
  function renderRank(g) {
    const top = Math.max(g.options.chips, ...g.players.map((p) => p.chips));
    $("hs-rank").innerHTML = g.players
      .map((p) => {
        const rank = 1 + g.players.filter((o) => o.chips > p.chips).length;
        return `<div class="bj-row ${p.seat === g.mySeat ? "mine" : ""} ${p.out ? "out" : ""}" style="--pc:${COLORS[p.seat]}">
            <span class="bj-place">${rank}</span>
            <span class="bj-who"><b>${p.isBot ? "🤖 " : ""}${esc(p.name)}</b><i class="bj-bar"><u style="width:${(100 * p.chips) / top}%"></u></i></span>
            <span class="bj-score">${p.out ? "탈락" : p.chips}</span>
          </div>`;
      })
      .join("");
  }

  // The whole deck; what I have seen this round is dimmed.
  function renderDeck(g) {
    const seen = {};
    g.players.forEach((p) => p.cards.forEach((c) => c.v !== HIDDEN && (seen[c.v] = (seen[c.v] || 0) + 1)));
    $("hs-deck").innerHTML = DECK.map(([v, n]) => {
      const gone = seen[v] || 0;
      return `<div class="hs-kind" title="${face(v)} 카드 ${n}장 중 ${gone}장이 보임"><b>${face(v)}</b><span>${`<u></u>`.repeat(n - gone)}${`<u class="gone"></u>`.repeat(gone)}</span><small>${n - gone}</small></div>`;
    }).join("");
  }

  function renderTip(g, room) {
    const t = g.tip;
    tipSlot($("hs-tip"), !!t, room);
    if (!t) return;
    const row = (a, b, cls = "") => `<div class="bj-gauge"><span>${a}</span><b class="${cls}">${b}%</b></div>`;
    $("hs-tip-body").innerHTML = `${row("지금 이길 확률", t.win, betting(g) ? (t.win >= t.fair ? "good" : "bad") : "")}
      ${betting(g) ? row("콜이 이득인 기준", t.fair) : row("다음 카드로 안 넘칠 확률", t.safe)}
      <p class="tip-detail">${betting(g) ? (t.win >= t.fair ? "확률이 기준보다 높아 따라갈 만해요." : "기준보다 낮아요. 블러핑이 아니라면 폴드가 낫습니다.") : "공개된 카드와 상대의 베팅까지 보고 계산한 값입니다."}</p>`;
  }

  // ==================== INPUT ====================
  document.addEventListener("DOMContentLoaded", () => {
    for (const id of ["hs-controls", "hs-mine"])
      $(id).addEventListener("click", (e) => {
        const b = e.target.closest("[data-hs]");
        if (b && !b.disabled) press(b.dataset.hs, b.dataset.arg);
      });
    const el = $("hs-controls");
    el.addEventListener("input", (e) => e.target.id === "hs-range" && setRaise(Number(e.target.value)));
    el.addEventListener("change", (e) => {
      if (e.target.id !== "hs-range") return;
      e.target.blur();
      setRaise(Number(e.target.value));
    });
  });

  document.addEventListener("keydown", (e) => {
    const room = W() && W().room;
    if (!room || room.gameId !== "hitstay" || room.status !== "playing" || !room.game) return;
    if (e.repeat && !e.key.startsWith("Arrow")) return;
    if (e.ctrlKey || e.metaKey || e.altKey || (/^(INPUT|TEXTAREA|SELECT)$/.test(e.target.tagName) && e.target.type !== "range")) return;
    if (document.querySelector(".modal:not(.hidden)")) return;
    const g = room.game;
    if (!owes(g)) return;
    const go = (what, arg) => {
      e.preventDefault();
      press(what, arg);
    };
    if (g.phase === "show" && (e.code === "Space" || e.key === "Enter")) go("next");
    else if (g.phase === "open" && /^(Digit|Numpad)[123]$/.test(e.code)) go("open", Number(e.code.slice(-1)) - 1);
    else if (g.phase === "draw" && e.code === "KeyH") go("hit");
    else if (g.phase === "draw" && e.code === "KeyS") go("stay");
    else if (betting(g)) {
      const step = { ArrowUp: 5, ArrowRight: 1, ArrowDown: -5, ArrowLeft: -1 }[e.key];
      const can = g.cap > Math.max(g.high, 1);
      if (step && can) go("add", step);
      else if (e.code === "KeyF") go("fold");
      else if (e.code === "KeyC") go("call");
      else if (e.code === "KeyR" && can) go("raise");
    }
  });

  // ==================== LOBBY ====================
  function renderLobby(room) {
    const wrap = $("lobby-hitstay-options");
    if (!wrap) return;
    const show = room.gameId === "hitstay";
    if (show) lobbyOf = room.code;
    wrap.classList.toggle("hidden", !show);
    if (!show) return;
    const dis = room.hostId === room.myId ? "" : "disabled";
    const opts = { rounds: 20, chips: 30, ...(room.gameOptions || {}) };
    const pick = (key, list) => `<select data-hs-opt="${key}" ${dis}>${list.map(([v, t]) => `<option value="${v}" ${opts[key] === v ? "selected" : ""}>${t}</option>`).join("")}</select>`;
    wrap.innerHTML = `
      <div class="tabula-lobby-head"><strong>🎲 히트 스테이 설정</strong>
        <span class="tabula-balance">${opts.rounds ? `${opts.rounds}라운드 뒤 칩이 가장 많은 사람이 이깁니다` : "한 명이 칩을 모두 모을 때까지 합니다"}</span></div>
      <div class="bj-selects"><label><b>길이</b>${pick("rounds", [[10, "10라운드 (기본 칩이 5라운드마다 +1)"], [20, "20라운드"], [0, "한 명이 남을 때까지"]])}</label>
        <label><b>시작 칩</b>${pick("chips", [[20, "20개"], [30, "30개"], [50, "50개"]])}</label></div>`;
    if (dis) return;
    wrap.querySelectorAll("[data-hs-opt]").forEach((s) => s.addEventListener("change", () => W().send({ type: "update_settings", gameOptions: { ...opts, [s.dataset.hsOpt]: Number(s.value) } })));
  }

  // ==================== TUTORIAL ====================
  const show = (...list) => `<span class="hs-cards" style="--n:${list.length};--m:${list.length}">${list.map((v) => card({ v })).join("")}</span>`;
  const side = (name, list, total) => `<div class="hs-gd-side"><small>${name}</small>${show(...list)}<b>${total}</b></div>`;
  const table = (limit, ...sides) => `<div class="hs-gd-table"><div class="hs-gd-limit"><small>한계</small><b>${limit}</b></div>${sides.join("")}</div>`;

  function openTutorial() {
    const G = window.Guide;
    const { yes, no, btn } = G;
    G.open({
      title: "🎓 히트 스테이 튜토리얼",
      sub: "",
      steps: [
        {
          h: "한계에 가장 가깝게",
          d: "라운드마다 8면 주사위가 **한계 숫자(5-12)**를 정합니다. 카드 합이 한계를 **넘지 않으면서 가장 가까운** 사람이 쌓인 칩을 가져갑니다. 누가 이겼을까요?",
          play: {
            init: () => ({}),
            view: (s, done) => table(10, side("A", [7, 4, 2], "13"), side("B", [5, 3, 1], "9"), side("C", [2, 3, 2], "7")) + G.row(...["A", "B", "C"].map((n) => btn("who", n, n, done && n === "B" ? "on" : "", done))),
            act: (s, what, n) => (n === "B" ? yes("9는 10까지 **1만 남아** 가장 가깝습니다. 13은 한계를 넘어 꼴찌예요.") : no(n === "A" ? "13은 한계 10을 넘었어요." : "7보다 더 가까운 사람이 있어요.")),
            solve: [["who", "B"]],
          },
        },
        {
          h: "합이 같으면 카드가 많은 쪽",
          d: "합이 같을 때는 **카드를 더 많이 쓴 사람**이 이깁니다. 장수까지 같으면 칩을 나눕니다. 이번에는?",
          play: {
            init: () => ({}),
            view: (s, done) => table(8, side("A", [5, 2, 1], "8"), side("B", [4, 3, -1, 2], "8")) + G.row(...["A", "B"].map((n) => btn("who", n, n, done && n === "B" ? "on" : "", done))),
            act: (s, what, n) => (n === "B" ? yes("둘 다 8이지만 B는 **네 장**. **−1 카드**가 7장이나 있어서 이런 역전이 자주 나와요.") : no("장수를 세어 보세요.")),
            solve: [["who", "B"]],
          },
        },
        {
          h: "히트냐 스테이냐",
          d: "세 장을 받아 한 장을 공개하고, 1차 베팅 뒤에 **히트**(공개로 한 장 더)나 **스테이**(그만)를 고릅니다. 카드 35장은 **낮은 숫자일수록 많아요**(1은 7장, 7은 1장). 한계 12, 내 합은 4라면?",
          play: {
            init: () => ({ mine: [2, 3, -1] }),
            view: (s, done) => table(12, side("내 패", s.mine, s.mine.length > 3 ? "10" : "4")) + G.row(btn("go", "hit", "히트", "", done), btn("go", "stay", "스테이", "", done)),
            act(s, what, m) {
              if (m === "stay") return no("8이나 남았어요. 한 장을 받아도 **절대 넘지 않습니다**.");
              s.mine.push(6);
              return yes("6을 받아 10! 이제 2만 남아서 3 이상이 나오면 넘칩니다. 한 바퀴 돌 때마다 한 장씩, 모두 스테이할 때까지 이어집니다.");
            },
            solve: [["go", "hit"]],
          },
        },
        {
          h: "베팅: 콜, 레이즈, 폴드",
          d: "베팅은 두 번, 히트 전과 뒤에 합니다. 첫 사람은 **적어도 1개**를 걸고, 다음부터는 **콜**(똑같이), **레이즈**(더 많이), **폴드**(포기) 중 하나예요. 나는 1개를 걸었는데 상대가 **5개로 레이즈**했습니다. 콜하려면 몇 개를 더 내야 할까요?",
          play: {
            init: () => ({}),
            view: (s, done) => G.row(G.chip("나 1개"), G.chip("상대 5개", "gold")) + G.row(...["1", "4", "5"].map((n) => btn("pay", n, `${n}개`, done && n === "4" ? "on" : "", done))),
            act: (s, what, n) => (n === "4" ? yes("5 − 1 = **4개**. 베팅은 **칩이 가장 적은 사람**이 낼 수 있는 만큼까지만 올릴 수 있어요.") : no("이미 낸 1개는 빼고 5개를 맞추면 됩니다.")),
            solve: [["pay", "4"]],
          },
        },
        {
          h: "보이는 카드로 읽기",
          d: "한계는 5, 상대가 공개한 카드는 **7**이고 스테이했습니다. 상대가 한계를 넘지 않았을 수도 있을까요?",
          play: {
            init: () => ({ v: [7, 0, 0] }),
            view: (s, done) => table(5, side("상대", s.v, done ? "5" : "7 + ?")) + G.row(btn("may", "yes", "있다", "", done), btn("may", "no", "없다", "", done)),
            act(s, what, m) {
              if (m === "no") return no("**−1** 카드를 떠올려 보세요. 숨은 카드는 두 장입니다.");
              s.v = [7, -1, -1];
              return yes("숨은 두 장이 모두 −1이면 딱 5! 하지만 아주 드물어요. 화면의 **카드 구성표**에서 안 나온 카드를 세어 보세요.");
            },
            solve: [["may", "yes"]],
          },
        },
        {
          h: "넘어도 끝이 아니다",
          d: "숨은 두 장은 나만 알기 때문에 한계를 넘어도 **아무도 모릅니다**. 한계 9, 내 합은 13. 상대는 자신 없어 보이고 1개만 걸었어요. 이길 수 있는 방법은?",
          play: {
            init: () => ({}),
            view: (s, done) => table(9, side("내 패", [2, 6, 5], "13")) + G.row(btn("go", "call", "콜", "", done), btn("go", "raise", "크게 레이즈", "", done), btn("go", "fold", "폴드", "", done)),
            act(s, what, m) {
              if (m === "call") return no("패를 까면 13이라 집니다.");
              if (m === "fold") return no("잃는 칩은 적지만 이길 수는 없어요. 상대가 **포기하게** 만들려면?");
              return yes("상대가 폴드하면 **패를 보여 주지 않고** 칩을 가져옵니다. 물론 상대가 따라오면 크게 잃어요. 남은 사람이 모두 넘었다면 칩을 나눕니다.");
            },
            solve: [["go", "raise"]],
          },
        },
      ],
    });
  }

  function reset() {
    lastRoom = null;
    raiseTo = 0;
    sentSeq = -1;
    betKey = pot = lobbyOf = "";
    window.HitDie.clear();
    due.clear();
    landings.forEach(clearTimeout);
  }

  window.GameRegistry.register({
    id: "hitstay",
    // Lobby badge: an eight-sided die showing 8 between two cards (original art).
    icon: `<rect width="40" height="40" rx="10" fill="#0f4a33"/>
      <g transform="rotate(-14 11 24)"><rect x="4" y="13" width="13" height="19" rx="2.500" fill="#1d1d1f" stroke="#55555a" stroke-width=".8"/><path d="M8 18h5.500l-3.200 9" fill="none" stroke="#fff" stroke-width="2.200" stroke-linecap="round" stroke-linejoin="round"/></g>
      <g transform="rotate(14 29 24)"><rect x="23" y="13" width="13" height="19" rx="2.500" fill="#1d1d1f" stroke="#55555a" stroke-width=".8"/><path d="M26 22.500h3M31.500 19.500v6.500" stroke="#fff" stroke-width="2" stroke-linecap="round"/></g>
      <path d="M20 5 31 11.500v13L20 31 9 24.500v-13z" fill="#8a111b" stroke="#0a3324" stroke-width="1.600" stroke-linejoin="round"/><path d="M20 5 31 24.500H9z" fill="#e0303a"/><circle cx="20" cy="15.300" r="2.500" fill="none" stroke="#fff" stroke-width="1.800"/><circle cx="20" cy="20.600" r="2.900" fill="none" stroke="#fff" stroke-width="1.800"/>`,
    view: "hitstay",
    prefix: "hs",
    render,
    renderLobby,
    reset,
    rulesModal: "modal-rules-hitstay",
    openTutorial,
    seatColors: COLORS,
    brief: {
      lines: [
        "카드 합이 주사위가 정한 **한계를 넘지 않으면서** 가장 가까우면 칩을 가져갑니다.",
        "세 장 중 **한 장만 공개**하고 베팅한 뒤, 더 받거나(**히트**) 멈추고(**스테이**) 다시 베팅합니다.",
        "한계를 넘었어도 **모두 폴드시키면** 이깁니다.",
      ],
      pic: () => table(10, side("나", [7, 4, -1], "10"), side("상대", [6, 0, 0], "6 + ?")),
    },
    options: { showTips: true, turnTimer: true, defaultMaxPlayers: 5 },
  });
})();
