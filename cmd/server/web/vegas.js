// 더 베가스 (vegas) table UI. Rendered by app.js when room.gameId === "vegas".
(function () {
  const { $, W, esc, sendAction, newcomers } = window.WBGUtil;

  const SLOT = 7;
  // Made-up casinos, by number.
  const CASINOS = [
    ["럭키 문", "#8ab4ff"],
    ["네온 선인장", "#5fe3a1"],
    ["사막의 별", "#ffb35c"],
    ["로열 팰리스", "#c79bff"],
    ["골든 휠", "#ffd84d"],
    ["잭팟 타워", "#ff7d9c"],
    ["슬롯머신", "#ffa3f0"],
  ];

  // Action cards: icon, name, what it does.
  const CARDS = {
    tie: ["🥇", "동점 승리", "내 첫 차례에만 쓸 수 있어요. 이번 라운드 정산 때 동점 하나를 이깁니다. 가장 득이 되는 곳에 자동으로 적용돼요."],
    reroll: ["🔁", "다시 굴리기", "이번 라운드 동안 차례마다 한 번, 굴린 주사위를 전부 다시 굴릴 수 있습니다."],
    two: ["✌️", "두 곳에 놓기", "내 다음 차례 전까지 다른 사람들은 차례마다 카지노 두 곳에 놓아야 합니다."],
    back: ["↩️", "되가져오기", "방금 놓은 내 주사위를 원하는 만큼 되가져옵니다."],
    double: ["👯", "더블 이동", "굴린 결과에서 정확히 2개 나온 숫자를 골라 아무 카지노에나 놓습니다."],
    early: ["⏰", "조기 정산", "방금 놓은 카지노를 내 다음 차례가 될 때 먼저 정산합니다. 주사위는 그대로 남아요."],
    pick: ["💵", "지폐 추가", "지폐 3장을 뽑아 가운데 금액을 원하는 카지노에 더합니다. 깔린 무지개 지폐는 모두 공개돼요."],
    swap: ["🔄", "지폐 교환", "정산 화면에서, 이번 라운드에 번 지폐 하나를 더미 맨 위 지폐와 바꿉니다."],
    skip: ["⏭️", "건너뛰기", "굴리지 않고 차례를 넘깁니다. 원하면 놓아 둔 내 주사위 하나를 되가져옵니다."],
    turn: ["🎯", "주사위 돌리기", "남은 주사위 중 숫자 하나를 골라, 방금 놓은 카지노에 더 놓습니다."],
  };

  let lastRoom = null;
  let seenRoll = -1; // last roll animated
  let sentSeq = -1; // state my last click was about: ignore a second click
  let armed = null; // action card being played: { id, seq, face }

  // Money comes in units of $10,000.
  const won = (n) => (n ? `${n}만` : "0");
  const colorCls = (seat) => (seat < 0 ? "vg-cn" : `vg-c${seat}`);
  const die = (seat, face, cls = "") => `<span class="vg-die ${colorCls(seat)} ${cls}">${W().renderDiePips(face)}</span>`;
  const kicker = (seat, face, cls = "") =>
    `<span class="vg-die kick ${colorCls(seat)} ${cls}" title="킥 주사위">${face ? W().renderDiePips(face) : "<b>K</b>"}</span>`;
  const times = (n, fn) => Array.from({ length: n }, fn).join("");
  const dice = (seat, face, n, cls = "") => times(n, () => die(seat, face, cls));
  // Everything of one kind of roll or hand: big, regular, kickers, neutral.
  const diceList = (seat, face, o, cls = "") => [
    ...(o.big ? [die(seat, face, `${cls} big`)] : []),
    ...Array.from({ length: o.reg || 0 }, () => die(seat, face, cls)),
    ...Array.from({ length: o.kick || 0 }, () => kicker(seat, face, cls)),
    ...Array.from({ length: o.white || 0 }, () => die(-1, face, cls)),
  ];
  const diceSet = (seat, face, o, cls) => diceList(seat, face, o, cls).join("");
  // One line of dice that overlap when there is no room: never a second line.
  const line = (list, cls = "", at = null) => `<span class="vg-line ${cls}">${list.map((d, i) => `<i ${at ? at(i) : ""}>${d}</i>`).join("")}</span>`;
  // A banknote; 0 is a rainbow, whose worth nobody knows yet.
  const note = (v, attr = "") => `<span ${typeof attr === "string" ? attr : ""} class="vg-note ${v === 0 ? "rainbow" : v >= 10 ? "rich" : v >= 7 ? "high" : ""}">${v === 0 ? "🌈 ?" : won(v)}</span>`;
  const nameOf = (g, seat) => (seat < 0 ? "중립" : g.players[seat].name);
  const placeName = (c) => (c === SLOT ? "슬롯머신" : `${c}번 카지노`);

  // Notes are dealt, dice land and winnings are paid out one after another.
  const newNotes = newcomers(600);
  const newDice = newcomers(600);
  const newPay = newcomers(600);
  const noteKeys = (g, c) => {
    const nth = {};
    return c.notes.map((v) => `${g.round}|${c.num}|${v}|${(nth[v] = (nth[v] || 0) + 1)}`);
  };
  function seeNew(g) {
    const at = lastRoom.code;
    newNotes.see(at, g.casinos.flatMap((c) => noteKeys(g, c)), 45);
    const dice = g.casinos.flatMap((c) => [
      ...c.dice.flatMap((d) => Array.from({ length: d.count }, (_, k) => `${g.round}|${c.num}|${d.seat}|${k}`)),
      ...(c.slot || []).map((x) => `${g.round}|slot|${x.face}`),
    ]);
    newDice.see(at, dice, 80).slice(0, 8).forEach((_, i) => setTimeout(() => window.SoundFX.clack(), i * 80));
    newPay.see(at, g.casinos.flatMap((c) => (c.payout || []).filter((p) => p.note || p.tied).map((p) => `${g.round}|${c.num}|${p.seat}`)), 110);
  }

  // One send per game state, so a double click cannot act twice.
  function act(type, payload) {
    const g = lastRoom && lastRoom.game;
    if (!g || sentSeq === g.seq) return;
    if (sendAction(type, payload) !== false) sentSeq = g.seq;
  }
  const place = (face, casino) => act("place", { face, casino });
  const playCard = (payload) => act("card", { card: armed.id, ...payload });
  const slotFree = (g, face) => {
    const slot = g.casinos.find((c) => c.num === SLOT);
    return !!slot && !(slot.slot || []).some((r) => r.face === face);
  };
  const doubles = (g) => g.roll.filter((o) => o.reg + o.white + o.kick + (o.big ? 1 : 0) === 2).map((o) => o.face);

  // Fills el and wires its [data-do="i"] buttons to the handlers in `todo`.
  function fill(el, html, todo) {
    el.innerHTML = html;
    el.querySelectorAll("[data-do]").forEach((b) => b.addEventListener("click", todo[Number(b.dataset.do)]));
  }

  // Collects handlers for fill(): on(fn) returns the button's attributes.
  function handlers() {
    const todo = [];
    return { todo, on: (fn) => `type="button" data-do="${todo.push(fn) - 1}"` };
  }

  // ==================== RENDER ====================
  function render(room) {
    lastRoom = room;
    const g = room.game;
    if (!g) return;
    const me = g.mySeat;
    sentSeq = -1; // also after a reconnect that lost the click
    if (armed && (armed.seq !== g.seq || !(g.cards || []).some((c) => c.id === armed.id && c.playable))) armed = null;

    $("vg-room-badge").textContent = `방 ${room.code}`;
    $("vg-round-badge").textContent = g.finished ? "게임 종료" : `${g.round} / ${g.rounds} 라운드`;
    // Secret cards take the space beside the casinos; the players go below.
    $("view-vegas").classList.toggle("vg-cards", !!(g.options && (g.options.action || g.options.bonus)));
    const beggar = !!(g.options && g.options.beggar); // the least money wins
    $("vg-beggar-badge").classList.toggle("hidden", !beggar);
    const extras = OPTIONS.filter((o) => o.key !== "beggar" && g.options[o.key]).map((o) => o.short);
    $("vg-extra").textContent = extras.length ? `켠 룰: ${extras.join(" · ")}` : "";
    $("vg-spectator-badge").classList.toggle("hidden", me >= 0);
    W().updateTimerBadge();

    $("vg-banner").className = "turn-banner" + (g.isMyTurn ? " my-turn" : "");
    $("vg-banner-text").innerHTML = bannerText(g);
    seeNew(g);
    renderTable(g);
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
      $("result-subtitle").textContent = tie ? `${top.scoreLabel} 동점` : beggar ? `가장 가난한 사람 · ${top.scoreLabel}` : `번 돈 ${top.scoreLabel}`;
    } else $("modal-result").classList.add("hidden");
  }

  // What changes when a card is picked up or put back.
  function renderTable(g) {
    renderCasinos(g);
    renderTray(g);
    renderHand(g);
  }

  function arm(id) {
    const g = lastRoom.game;
    armed = !id || (armed && armed.id === id) ? null : { id, seq: g.seq };
    if (armed && id === "double" && doubles(g).length === 1) armed.face = doubles(g)[0];
    renderTable(g);
  }

  function bannerText(g) {
    if (g.finished) return "게임이 끝났습니다. 모두의 돈이 공개됐어요.";
    if (g.phase === "payout") return `💵 <b>${g.round}라운드 정산</b> — 개수가 같은 사람은 탈락, 많은 순서대로 큰 지폐를 가져갑니다.`;
    const p = g.players[g.turn];
    const two = p.two ? " <b>(이번엔 두 곳에 놓아야 해요)</b>" : "";
    if (g.isMyTurn)
      return {
        roll: `🎲 <b>내 차례</b>입니다. 주사위를 굴리세요.${two}`,
        place: `놓을 숫자를 고르세요. 그 숫자의 주사위를 <b>모두</b> 놓습니다.${two}`,
        kick: `🦵 ${g.last ? placeName(g.last.casino) : ""}에서 <b>내보낼 주사위</b>를 고르세요.`,
        note: "💵 뽑은 지폐를 놓을 <b>카지노</b>를 고르세요.",
        after: "🃏 카드를 쓰거나 <b>차례를 끝내세요</b>.",
      }[g.phase];
    const doing = {
      roll: "주사위를 굴릴 차례입니다…",
      place: "놓을 카지노를 고르는 중…",
      kick: "내보낼 주사위를 고르는 중…",
      note: "지폐를 놓을 카지노를 고르는 중…",
      after: "차례를 마무리하는 중…",
    }[g.phase];
    return `${esc(p.name)}님이 ${doing}${two}`;
  }

  // What the dice of one group are, in words.
  function groupText(o) {
    const own = o.reg + (o.big ? 1 : 0);
    const parts = [];
    if (own) parts.push(`내 주사위 ${own}개${o.big ? " (왕 포함)" : ""}`);
    if (o.kick) parts.push(`킥 ${o.kick}개`);
    if (o.white) parts.push(`중립 ${o.white}개`);
    return parts.join(" + ");
  }

  // What clicking a casino does now: { run, text }, or null.
  function casinoMove(g, num) {
    if (!g.isMyTurn) return null;
    if (g.phase === "note") return { run: () => act("note", { casino: num }), text: `${won(g.drawn)} 지폐 놓기` };
    if (armed) {
      const f = armed.face;
      if (armed.id !== "double" || !f || (num === SLOT && !slotFree(g, f))) return null;
      return { run: () => playCard({ face: f, casino: num }), text: `${f} 두 개 놓기` };
    }
    if (g.phase !== "place" || num === SLOT) return null; // the slot machine has a button per number
    const o = g.roll.find((x) => x.face === num && x.to.includes(num));
    return o ? { run: () => place(num, num), text: `주사위 ${o.reg + o.kick + o.white + (o.big ? 1 : 0)}개 놓기`, tip: groupText(o) } : null;
  }

  function renderCasinos(g) {
    const { todo, on } = handlers();
    const html = g.casinos
      .map((c) => {
        const [name, neon] = CASINOS[c.num - 1];
        const move = casinoMove(g, c.num);
        const tag = move ? "button" : "div";
        const cls = `vg-casino ${c.num === SLOT ? "slot" : ""} ${g.last && g.last.casino === c.num ? "last" : ""}`;
        const early = g.earlyAt === c.num ? `<div class="vg-early">⏰ ${esc(nameOf(g, g.earlySeat))}님의 다음 차례에 정산</div>` : "";
        return `<${tag} ${move ? on(move.run) : ""} ${move && move.tip ? `title="${move.tip}"` : ""} class="${cls}" style="--neon:${neon};--art:url('vegas/${c.num}.svg')">
            <div class="vg-casino-head"><span class="vg-num">${c.num}</span><span class="vg-sign">${name}</span></div>
            <div class="vg-notes ${c.notes.length > 3 ? "many" : ""}">${c.notes.map((v, i) => note(v, newNotes.attr(noteKeys(g, c)[i], "deal"))).join("")}</div>
            ${early}
            ${c.num === SLOT ? slotCells(g, c, !move && !armed ? on : null) : ""}
            <div class="vg-piles ${c.dice.length > 3 && c.num !== SLOT ? "many" : ""}">${pilesOf(g, c)}</div>
            ${c.num === SLOT && !move ? "" : `<div class="vg-add">${move ? `▶ ${move.text}` : ""}</div>`}
          </${tag}>`;
      })
      .join("");
    fill($("vg-casinos"), html, todo);
  }

  // The slot machine's six numbers; free ones I rolled are buttons.
  function slotCells(g, c, on) {
    const cells = [1, 2, 3, 4, 5, 6].map((f) => {
      const row = (c.slot || []).find((r) => r.face === f);
      if (row) {
        const small = row.count - (row.big ? 1 : 0);
        return `<span class="vg-cell"><span class="vg-cell-dice" ${newDice.attr(`${g.round}|slot|${f}`, "drop")}>${row.big ? die(row.seat, f, "big") : ""}${dice(row.seat, f, small)}${dice(-1, f, row.white)}</span></span>`;
      }
      const o = on && g.isMyTurn && g.phase === "place" && g.roll.find((x) => x.face === f && x.to.includes(SLOT));
      if (o) return `<button ${on(() => place(f, SLOT))} class="vg-cell open" aria-label="슬롯머신에 ${f} 놓기">${f}<small>놓기</small></button>`;
      return `<span class="vg-cell free">${f}</span>`;
    });
    return `<div class="vg-cells">${cells.join("")}</div>`;
  }

  function pilesOf(g, c) {
    const pay = c.payout || [];
    // Slot machine: ties on count go to the higher sum, then the higher die.
    const sum = (seat) =>
      (c.slot || []).reduce((n, r) => n + r.face * (seat < 0 ? r.white : r.seat === seat ? r.count + (r.big ? 1 : 0) : 0), 0);
    const top = (seat) => Math.max(0, ...(c.slot || []).filter((r) => (seat < 0 ? r.white : r.seat === seat && r.count)).map((r) => r.face));
    const slot = c.num === SLOT;
    const many = c.dice.length > 3; // two columns: the count stands for the dice
    const order = (a, b) => b.power - a.power || (slot ? sum(b.seat) - sum(a.seat) || top(b.seat) - top(a.seat) : 0);
    return c.dice
      .slice()
      .sort(order)
      .map((d) => {
        const p = pay.find((x) => x.seat === d.seat);
        const paid = newPay.attr(`${g.round}|${c.num}|${d.seat}`, "pop");
        const result = !p ? "" : p.tied ? `<em ${paid}>탈락</em>` : p.note ? note(p.note, paid) : "";
        const landed = (i) => newDice.attr(`${g.round}|${c.num}|${d.seat}|${i}`, "drop");
        const shown = slot
          ? `<span class="vg-die ${colorCls(d.seat)}"></span><small>합 ${sum(d.seat)}</small>`
          : many
            ? `<i class="vg-one" ${landed(d.count - 1)}><span class="vg-die ${colorCls(d.seat)}"></span></i>`
            : line(diceList(d.seat, c.num, { big: d.big, reg: d.count - (d.big ? 1 : 0) }), "", landed);
        return `<div class="vg-pile ${p && p.tied ? "tied" : ""}">
            <b>${d.power}</b>${shown}
            <span class="vg-who">${esc(nameOf(g, d.seat))}</span>${result}
          </div>`;
      })
      .join("");
  }

  function renderTray(g) {
    const el = $("vg-tray");
    const { todo, on } = handlers();
    const fresh = g.phase === "place" && g.seq !== seenRoll && !armed;
    if (g.phase === "place") seenRoll = g.seq;
    el.classList.remove("rolling");
    let html;
    if (g.finished) html = `<b>🏆 최종 결과가 나왔습니다.</b>`;
    else if (armed) html = cardTray(g, on);
    else if (g.phase === "payout") html = payoutTray(g, on);
    else if (g.phase === "roll") {
      const p = g.players[g.turn];
      html = `<div class="vg-group-dice">${diceSet(p.seat, 0, p)}</div>
        ${g.isMyTurn ? `<button ${on(() => act("roll"))} class="btn btn-gold btn-roll">🎲 주사위 굴리기</button>` : ""}`;
    } else if (g.phase === "note") html = `<span>뽑은 지폐</span>${note(g.drawn)}${g.isMyTurn ? "<span>위에서 카지노를 누르세요</span>" : ""}`;
    else if (g.phase === "kick") html = g.kicks.map((x) => targetButton(g, x, g.isMyTurn && on(() => act("kick", { seat: x.seat, big: x.big, face: x.face })))).join("");
    else html = rollTray(g, on);
    if (!armed) html += cardChips(g, on);
    fill(el, html, todo);
    if (fresh) {
      void el.offsetWidth; // restart the animation for a new roll
      el.classList.add("rolling");
    }
  }

  // Shortcuts to the cards that can be played now; the hand may be off screen.
  function cardChips(g, on) {
    const chips = (g.cards || []).filter((c) => c.playable).map((c) => `<button ${on(() => arm(c.id))} class="btn btn-xs btn-secondary">${CARDS[c.id][0]} ${CARDS[c.id][1]}</button>`);
    return chips.length ? `<div class="vg-chips">🃏 쓸 수 있는 카드 ${chips.join("")}</div>` : "";
  }

  // One die on the table to pick; attrs is falsy for people only watching.
  function targetButton(g, x, attrs, label) {
    const tag = attrs ? "button" : "div";
    return `<${tag} ${attrs || ""} class="vg-group">${die(x.seat, x.face || x.casino, x.big ? "lg big" : "lg")}<small>${label || esc(nameOf(g, x.seat))}</small></${tag}>`;
  }

  // The dice rolled: a line per number, always all six at the same place, with
  // where each may go. Only what is on a line changes, never its size.
  function rollTray(g, on) {
    const slot = g.casinos.some((c) => c.num === SLOT);
    const cell = (o, c) => {
      const i = o ? o.to.indexOf(c) : -1;
      if (i < 0) return `<span class="vg-to none"></span>`;
      const best = o.best === c;
      const worth = o.expect ? `<small class="vg-tip">${best ? "👍 " : ""}${slot ? "" : "예상 "}${o.expect[i].toFixed(1)}만</small>` : "";
      const name = `<small>${c === SLOT ? "🎰 슬롯" : slot ? `${c}번` : placeName(c)}</small>`;
      if (!g.isMyTurn) return `<span class="vg-to">${name}${worth}</span>`;
      return `<button ${on(() => place(o.face, c))} class="vg-to ${best ? "best" : ""}" aria-label="${o.face}: ${placeName(c)}에 놓기">${name}${worth}</button>`;
    };
    const rows = [1, 2, 3, 4, 5, 6].map((f) => {
      const o = g.roll.find((x) => x.face === f);
      return `<div class="vg-row ${o ? "" : "none"}"><b>${f}</b>${line(o ? diceList(g.turn, f, o, "md") : [])}
          ${cell(o, f)}${slot ? cell(o, SLOT) : ""}</div>`;
    });
    const foot = [];
    if (g.isMyTurn && g.canReroll) foot.push(`<button ${on(() => act("reroll"))} class="btn btn-secondary btn-sm">🔁 전부 다시 굴리기</button>`);
    if (g.isMyTurn && g.phase === "after") foot.push(`<button ${on(() => act("end"))} class="btn btn-gold btn-sm">차례 끝내기</button>`);
    if (!foot.length && g.roll.some((o) => o.expect)) foot.push(`<small class="vg-tip">금액은 이번 라운드 예상 수입, 👍는 추천</small>`);
    return `<div class="vg-rows ${slot ? "two" : ""}">${rows.join("")}</div><div class="vg-foot">${foot.join("")}</div>`;
  }

  function payoutTray(g, on) {
    if (g.mySeat < 0) return `<b>잠시 뒤 넘어갑니다.</b>`;
    const gain = g.won || [];
    const ready = g.players[g.mySeat].ready;
    return `<div>이번 라운드에 번 돈: ${gain.length ? gain.map(note).join(" ") : "<b>없음</b>"}</div>
      ${
        ready
          ? `<span class="muted">다른 사람을 기다리는 중… (잠시 뒤 자동으로 넘어갑니다)</span>`
          : `<button ${on(() => sendAction("next"))} class="btn btn-gold">${g.round === g.rounds ? "최종 결과 보기" : "다음 라운드"}</button>`
      }`;
  }

  // The card in play: what it does and the choices it needs.
  function cardTray(g, on) {
    const [icon, name, text] = CARDS[armed.id];
    const pick = (label, payload) => `<button ${on(() => playCard(payload))} class="btn btn-gold btn-sm">${label}</button>`;
    let choices;
    if (armed.id === "back") {
      const { reg, big } = g.placed;
      const some = [];
      for (let b = 0; b <= (big ? 1 : 0); b++)
        for (let n = b ? 0 : 1; n <= reg; n++) some.push(pick([b ? "왕 주사위" : "", n ? `${n}개` : ""].filter(Boolean).join(" + "), { n, big: !!b }));
      choices = some.join("");
    } else if (armed.id === "double") {
      const faces = doubles(g).map(
        (f) => `<button ${on(() => ((armed.face = f), renderTable(g)))} class="vg-group ${armed.face === f ? "best" : ""}"><span class="vg-group-dice">${diceSet(g.turn, f, g.roll.find((o) => o.face === f), "lg")}</span></button>`
      );
      choices = faces.join("") + `<span>${armed.face ? "이제 위에서 카지노를 누르세요" : "숫자를 고르세요"}</span>`;
    } else if (armed.id === "turn") {
      choices = g.roll
        .map((o) => `<button ${on(() => playCard({ face: o.face }))} class="vg-group"><span class="vg-group-dice">${diceSet(g.turn, o.face, o, "lg")}</span></button>`)
        .join("");
    } else if (armed.id === "swap") {
      choices = g.won.map((v) => `<button ${on(() => playCard({ note: v }))} class="vg-group">${note(v)}<small>바꾸기</small></button>`).join("");
    } else if (armed.id === "skip") {
      const back = (g.mine || []).map((x) => targetButton(g, x, on(() => playCard({ casino: x.casino, big: x.big, face: x.face })), placeName(x.casino)));
      choices = back.join("") + pick("그냥 건너뛰기", {});
    } else choices = pick("사용하기", {});
    return `<div class="vg-card-play"><b>${icon} ${name}</b><p>${text}</p>
        <div class="vg-choices">${choices}<button ${on(() => arm(null))} class="btn btn-ghost btn-sm">취소</button></div></div>`;
  }

  // My secret cards.
  function renderHand(g) {
    const { todo, on } = handlers();
    const cards = (g.cards || []).map((c) => {
      const [icon, name, text] = CARDS[c.id];
      return `<button ${on(() => arm(c.id))} ${c.playable ? "" : "disabled"} class="vg-card ${armed && armed.id === c.id ? "armed" : ""}">
          <b>${icon} ${name}</b><small>${text}</small></button>`;
    });
    // Used cards leave their place empty, so the rest stays where it is.
    const dealt = g.options.action && g.mySeat >= 0 ? (g.players.length <= 5 ? 2 : 1) : 0;
    while (cards.length < dealt) cards.push(`<div class="vg-card empty"><small>쓴 카드 자리</small></div>`);
    $("vg-hand").classList.toggle("one", dealt === 1);
    if (g.bonus && g.bonus.length) {
      const got = g.won || [];
      cards.push(`<div class="vg-card bonus"><b>🎁 보너스 카드</b>
          <span class="vg-notes">${g.bonus.map((v) => `<span class="${got.includes(v) ? "vg-hit" : ""}">${note(v)}</span>`).join("")}</span>
          <small>이번 라운드에 이 금액을 벌면 보너스 한 단계 (단계마다 5만)</small></div>`);
    }
    const el = $("vg-hand");
    el.classList.toggle("hidden", !cards.length);
    fill(el, cards.join(""), todo);
  }

  function renderPlayers(g) {
    const n = g.players.length;
    $("vg-players").style.setProperty("--cols", n <= 6 ? n : Math.ceil(n / 2));
    $("vg-players").classList.toggle("two-lines", n > 5 || !!g.options.bonus); // facts too long for one
    $("vg-players").innerHTML = g.players
      .map((p) => {
        const badges = [];
        if (p.two && !g.finished) badges.push(`<span class="badge badge-ready" title="이번 차례에 두 곳에 놓아야 합니다">✌️ 두 곳</span>`);
        if (g.phase === "payout" && p.ready && !p.isBot) badges.push(`<span class="badge badge-ready">확인</span>`);
        if (p.seat === g.starter && !g.finished) badges.push(`<span class="badge badge-host">시작</span>`);
        const facts = [p.money >= 0 ? `💰 <b>${p.money ? `${p.money}만 달러` : "0달러"}</b> (${p.notes}장${p.level && n <= 5 ? ", 보너스 포함" : ""})` : `💰 지폐 ${p.notes}장`];
        if (p.level) facts.push(`🎁 ${p.level}단계 (+${p.level * 5}만)`);
        if (p.cards && !g.finished) facts.push(`🃏 ${p.cards}장`);
        return `<div class="vg-player ${colorCls(p.seat)} ${p.seat === g.turn ? "acting" : ""}">
            <div class="vg-player-head"><span>${p.isBot ? "🤖 " : ""}${esc(p.name)}${p.seat === g.mySeat ? " (나)" : ""}</span><span>${badges.join("")}</span></div>
            <div class="vg-player-dice">${line(diceList(p.seat, 0, p))}</div>
            <div class="small vg-facts">${facts.join(" · ")}</div>
          </div>`;
      })
      .join("");
  }

  function reset() {
    lastRoom = null;
    seenRoll = -1;
    sentSeq = -1;
    armed = null;
  }

  // Space rolls or ends the turn, 1-6 places, Shift+1-6 places on the slot
  // machine, Escape puts a card back.
  document.addEventListener("keydown", (e) => {
    const room = W() && W().room;
    if (!room || room.gameId !== "vegas" || room.status !== "playing" || !room.game) return;
    if (e.repeat || e.ctrlKey || e.metaKey || e.altKey || /^(INPUT|TEXTAREA|SELECT)$/.test(e.target.tagName)) return;
    if (document.querySelector(".modal:not(.hidden)")) return;
    const g = room.game;
    if (armed) {
      if (e.key === "Escape") arm(null);
      return;
    }
    if (!g.isMyTurn) return;
    if (e.code === "Space" && (g.phase === "roll" || g.phase === "after")) {
      e.preventDefault();
      act(g.phase === "roll" ? "roll" : "end");
      return;
    }
    const key = /^(?:Digit|Numpad)([1-6])$/.exec(e.code);
    if (!key) return;
    const num = Number(key[1]);
    if (g.phase === "note") return act("note", { casino: num });
    const o = g.phase === "place" && g.roll.find((x) => x.face === num);
    const to = e.shiftKey ? SLOT : num;
    if (o && o.to.includes(to)) place(num, to);
  });

  // ==================== LOBBY ====================
  const OPTIONS = [
    { key: "neutral", group: "기본판", title: "중립 주사위", short: "중립", desc: "흰 주사위를 함께 굴려 놓습니다. 가상의 플레이어처럼 돈을 가로채거나 동점을 만들어요" },
    { key: "biggie", group: "확장", title: "왕 주사위", short: "왕 주사위", desc: "각자 주사위 하나가 왕 주사위로 바뀝니다. 정산할 때 2개로 쳐요" },
    { key: "kicker", group: "확장", title: "킥 주사위", short: "킥", desc: "주사위 2개(6명부터 1개)가 킥 주사위로 바뀝니다. 놓으면 그 카지노의 주사위 하나를 주인에게 돌려보내요" },
    { key: "slot", group: "확장", title: "7번째 카지노", short: "7번째 카지노", desc: "아무 숫자나 놓을 수 있는 슬롯머신입니다. 단, 숫자마다 한 번만 놓을 수 있어요" },
    { key: "rich", group: "확장", title: "10만 달러 지폐", short: "10만 지폐", desc: "10만 달러 지폐 5장을 더미에 섞습니다" },
    { key: "rainbow", group: "확장", title: "무지개 지폐", short: "무지개", desc: "정산할 때가 되어야 금액이 밝혀지는 지폐 6장을 섞습니다" },
    { key: "bonus", group: "확장", title: "보너스 카드", short: "보너스", desc: "비밀 카드에 적힌 금액의 지폐를 벌면 단계가 올라, 끝날 때 단계마다 5만 달러를 받습니다" },
    { key: "action", group: "확장", title: "액션 카드", short: "액션 카드", desc: "라운드마다 비밀 카드 2장(6명부터 1장)을 받아 내 차례에 씁니다. 카드는 10종류예요" },
    { key: "scaled", group: "확장", title: "인원별 배당금", short: "인원별 배당", desc: "카지노마다 까는 금액이 인원에 따라 달라집니다 (2명 3만, 3명 4만, 4명 5만, 5명 6만 … 8명 9만 이상)" },
    { key: "beggar", group: "로컬 룰", title: "거지 룰", short: "거지", desc: "반대로 돈이 가장 적은 사람이 이깁니다. 지폐를 피하고 남에게 떠넘기세요" },
  ];

  function renderLobby(room) {
    const wrap = $("lobby-vegas-options");
    if (!wrap) return;
    const show = room.gameId === "vegas";
    wrap.classList.toggle("hidden", !show);
    if (!show) return;
    const isHost = room.hostId === room.myId;
    const saved = room.gameOptions || {};
    const opts = Object.fromEntries(OPTIONS.map((o) => [o.key, !!saved[o.key]]));
    const few = room.players.length <= 3 && !opts.neutral;
    const dis = isHost ? "" : "disabled";
    const expansion = OPTIONS.filter((o) => o.group === "확장");
    const all = expansion.every((o) => opts[o.key]);
    const rows = (group) =>
      OPTIONS.filter((o) => o.group === group)
        .map((o) => `<label><input type="checkbox" data-vg-opt="${o.key}" ${opts[o.key] ? "checked" : ""} ${dis} /><span><b>${o.title}</b> — ${o.desc}</span></label>`)
        .join("");
    wrap.innerHTML = `
      <div class="tabula-lobby-head"><strong>🎰 더 베가스 설정</strong>
        ${few ? `<span class="tabula-balance">2-3명이면 중립 주사위를 켜는 걸 권해요</span>` : ""}</div>
      <div class="rb-toggles">${rows("기본판")}</div>
      <div class="vg-opt-head"><b>확장 룰</b>${isHost ? `<button type="button" class="btn btn-xs btn-secondary" id="vg-opt-all">${all ? "모두 끄기" : "모두 켜기"}</button>` : ""}</div>
      <div class="rb-toggles vg-opts">${rows("확장")}</div>
      <div class="vg-opt-head"><b>로컬 룰</b></div>
      <div class="rb-toggles">${rows("로컬 룰")}</div>`;
    if (!isHost) return;
    const send = () => W().send({ type: "update_settings", gameOptions: opts });
    wrap.querySelectorAll("[data-vg-opt]").forEach((box) =>
      box.addEventListener("change", () => {
        opts[box.dataset.vgOpt] = box.checked;
        send();
      })
    );
    $("vg-opt-all").addEventListener("click", () => {
      expansion.forEach((o) => (opts[o.key] = !all));
      send();
    });
  }

  // ==================== TUTORIAL ====================
  function openTutorial() {
    const G = window.Guide;
    const { yes, no, say, btn } = G;
    const NAMES = ["빨강", "파랑", "노랑"];
    // One casino: its notes and the dice on it; what makes it pressable.
    const casino = (num, notes, on, o = {}) =>
      `<${o.what ? `button type="button" data-gd="${o.what}" data-arg="${num}" ${o.off ? "disabled" : ""}` : "div"} class="vg-gd-casino ${o.hot ? "hot" : ""}"><b>${num}번</b><span>${notes.map((n) => note(n)).join("")}</span><span class="vg-gd-dice">${on || "<em>비어 있음</em>"}</span></${o.what ? "button" : "div"}>`;
    const grid = (...list) => `<div class="vg-gd-grid">${list.join("")}</div>`;

    G.open({
      title: "🎓 더 베가스 튜토리얼",
      sub: "라스베가스에서 영감을 받은 팬메이드 게임 (공식 아님)",
      steps: [
        {
          h: "카지노에서 지폐 따내기",
          d: "1번부터 6번까지 카지노마다 지폐가 걸려 있습니다. 주사위를 놓아 지폐를 따내고, **4라운드 동안 돈을 가장 많이 번 사람**이 이겨요.",
          v: () => grid(casino(1, [6]), casino(2, [8]), casino(3, [4, 2]), casino(4, [9]), casino(5, [3, 2]), casino(6, [5])) + G.cap("카지노마다 지폐 합계는 5만 달러 이상"),
        },
        {
          h: "굴리고, 숫자 하나를 골라 놓기",
          d: "내 차례에는 남은 주사위를 **모두 굴리고**, 나온 숫자 하나를 고릅니다. 그 숫자의 주사위는 **전부** 같은 번호의 카지노에 놓아야 해요. 굴린 다음 골라 보세요.",
          play: (() => {
            const roll = { 2: 3, 3: 1, 5: 2, 6: 2 };
            const prize = { 2: [8], 3: [4, 2], 5: [3, 2], 6: [5] };
            return {
              init: () => ({ rolled: false, at: 0 }),
              view: (s, done) =>
                grid(...[2, 3, 5, 6].map((n) => casino(n, prize[n], s.at === n ? dice(0, n, roll[n]) : "", { hot: s.at === n }))) +
                `<div class="vg-gd-hand">${
                  s.rolled
                    ? [2, 3, 5, 6].filter((n) => n !== s.at).map((n) => `<button type="button" class="gd-pick" data-gd="put" data-arg="${n}" aria-label="${n} ${roll[n]}개" ${done ? "disabled" : ""}>${dice(0, n, roll[n], "lg")}</button>`).join("")
                    : btn("roll", "", "🎲 주사위 8개 굴리기", "gold")
                }</div>`,
              act(s, what, arg) {
                if (what === "roll") {
                  s.rolled = true;
                  return say("2가 셋, 3이 하나, 5가 둘, 6이 둘 나왔어요. 놓을 숫자를 눌러 보세요. 큰 지폐가 걸린 곳은 어디인가요?");
                }
                s.at = Number(arg);
                return yes(`${arg}${"25".includes(arg) ? "가" : "이"} 나온 **${roll[s.at]}개를 모두** ${arg}번에 놓았어요. 일부만 놓거나 차례를 넘길 수는 없습니다. 남은 ${8 - roll[s.at]}개는 다음 차례에 다시 굴려요.`);
              },
              solve: [["roll"], ["put", 2]],
            };
          })(),
        },
        {
          h: "정산: 많이 놓은 순서대로",
          d: "모두의 주사위가 떨어지면 정산합니다. 주사위가 **가장 많은 사람이 가장 큰 지폐**, 다음 사람이 그다음 지폐를 한 장씩 가져가요. **파랑은 얼마**를 받을까요?",
          play: {
            init: () => ({ part: 0 }),
            view: (s, done) =>
              grid(casino(2, [8, 3], dice(0, 2, 4) + dice(1, 2, 2) + dice(2, 2, 1), { hot: true })) +
              G.row(G.chip("빨강 4개"), G.chip("파랑 2개", s.part === 0 ? "gold" : ""), G.chip("노랑 1개", s.part === 1 ? "gold" : "")) +
              G.row(...[["8", "8만"], ["3", "3만"], ["0", "못 받음"]].map(([v, t]) => btn("pay", v, t, "", done))),
            act(s, what, v) {
              if (s.part === 0) {
                if (v === "8") return no("8만은 4개를 놓은 **빨강**이 가져가요. 파랑은 두 번째입니다.");
                if (v === "0") return no("지폐가 두 장이라 2등도 받을 수 있어요.");
                s.part = 1;
                return say("맞아요, 두 번째로 큰 3만! 그럼 **노랑**은 얼마를 받을까요?");
              }
              if (v !== "0") return no("지폐 두 장은 빨강과 파랑이 이미 가져갔어요.");
              return yes("지폐가 두 장뿐이라 3등은 받지 못합니다. 지폐가 몇 장 걸려 있는지도 잘 보세요.");
            },
            solve: [["pay", 3], ["pay", 0]],
          },
        },
        {
          h: "💥 개수가 같으면 서로 탈락",
          d: "이 게임에서 가장 중요한 규칙입니다. 한 카지노에서 **개수가 같은 사람들은 모두 탈락**해요. 그렇다면 이 **9만은 누가** 가져갈까요?",
          play: {
            init: () => ({}),
            view: (s, done) => grid(casino(4, [9], dice(0, 4, 3) + dice(1, 4, 3) + dice(2, 4, 1), { hot: true })) + G.row(...NAMES.map((n, i) => btn("who", i, `${n} ${[3, 3, 1][i]}개`, done && i === 2 ? "on" : "", done))),
            act(s, what, i) {
              if (i !== "2") return no(`${NAMES[i]}은 ${NAMES[1 - i]}과 **3개로 같아서** 둘 다 탈락이에요. 남은 사람은?`);
              return yes("하나만 놓은 노랑이 9만! 큰돈을 두고 둘이 다투면 엉뚱한 사람이 가져가기도 합니다. 일부러 개수를 맞춰 상대를 탈락시킬 수도 있어요.");
            },
            solve: [["who", 2]],
          },
        },
        {
          h: "어디에 놓을까요?",
          d: "나는 **빨강**이고, 1이 셋, 4가 둘, 5가 하나 나왔습니다. 다른 사람은 주사위를 다 썼어요. **지금 놓아서 가장 많이 버는** 카지노를 눌러 보세요.",
          play: {
            init: () => ({ at: 0 }),
            view: (s, done) =>
              G.row(dice(0, 1, 3, "lg"), dice(0, 4, 2, "lg"), dice(0, 5, 1, "lg")) +
              grid(
                casino(1, [6], dice(1, 1, 2) + (s.at === 1 ? dice(0, 1, 3) : ""), { what: "go", off: done, hot: s.at === 1 }),
                casino(4, [9], dice(1, 4, 2) + (s.at === 4 ? dice(0, 4, 2) : ""), { what: "go", off: done, hot: s.at === 4 }),
                casino(5, [3, 2], dice(2, 5, 2) + (s.at === 5 ? dice(0, 5, 1) : ""), { what: "go", off: done, hot: s.at === 5 })
              ),
            act(s, what, n) {
              s.at = Number(n);
              if (n === "4") return no("9만이 탐나지만 파랑도 2개라 **2 대 2로 둘 다 탈락**해요. 나는 0원입니다.");
              if (n === "5") return no("노랑이 2개라 나는 2등, 2만을 받아요. 더 벌 수 있는 곳이 있습니다.");
              return yes("3 대 2로 앞서서 6만! 가장 큰 지폐보다 **확실히 이기는 곳**이 나을 때가 많습니다.");
            },
            solve: [["go", 1]],
          },
        },
        {
          h: "이제 준비 끝!",
          d: "처음에는 추가 룰을 끄고 기본 규칙으로 해 보세요. 익숙해지면 방 설정에서 하나씩 켜면 됩니다. 추가 룰은 게임 설명의 ‘추가 룰’과 ‘카드’ 탭에 있어요.",
          v: () =>
            G.row(G.chip("Space 굴리기"), G.chip("숫자키 1-6 놓기")) +
            G.row(G.chip("⚪ 2-3명이면 중립 주사위 추천", "gold")) +
            G.row(G.chip("🎲 왕 주사위", "dim"), G.chip("🦵 킥 주사위", "dim"), G.chip("🎰 7번째 카지노", "dim"), G.chip("🃏 액션 카드", "dim"), G.chip("🥣 거지 룰", "dim")),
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
    brief: {
      lines: [
        "남은 주사위를 모두 굴리고, 숫자 하나를 골라 **그 숫자를 전부** 같은 번호의 카지노에 놓습니다.",
        "카지노마다 주사위가 **많은 순서대로 큰 지폐**를 가져가요. 개수가 같은 사람들은 모두 탈락합니다.",
        "4라운드 뒤 **돈이 가장 많은 사람**이 이깁니다.",
      ],
      pic: () => {
        const G = window.Guide;
        return G.row(dice(0, 4, 3), dice(1, 4, 3), G.chip("똑같아서 탈락", "bad")) + G.row(dice(2, 4, 1), G.arrow(), note(9), G.chip("하나로 9만!", "good"));
      },
    },
    options: { defaultMaxPlayers: 4 },
  });
})();
