// 세티 프로젝트 (seti) table UI. Rendered by app.js when room.gameId === "seti".
//
// The server sends every option a player has as { id, text }. This file only
// decides where an option is shown: on the solar system, on a card, on a tile,
// or, if it has no place of its own, as a button in the panel.
(function () {
  const { $, W, esc, sendAction, newcomers } = window.WBGUtil;
  const Sky = window.SetiSky;
  const Alien = window.SetiAlien;
  const { PLANET, R0, RW, BAND, mid, point, wedge } = Sky;
  const PKEYS = "MVERJSUNO"; // planets in the order of the server

  const SEATS = ["#e5484d", "#3e8bff", "#f0b429", "#30a46c"];
  const NEUTRAL = "#b9c2d0";
  const STAR = ["#f2c14e", "#e5604d", "#4f8ff0", "#59607a"]; // yellow, red, blue, black
  const STAR_NAME = ["노랑", "빨강", "파랑", "검정"];
  const TRACE = ["red", "yellow", "blue"];
  const TRACE_NAME = ["분홍 흔적", "노랑 흔적", "파랑 흔적"];
  // The seven signs of the scribe, each in a box from -10 to 10.
  const GLYPH = [
    ["red", "M-6.6 0a6.6 6.6 0 1 0 13.2 0a6.6 6.6 0 1 0-13.2 0z"],
    ["purple", "M4-7.2A8 8 0 1 0 4 7.2A6.4 6.4 0 1 1 4-7.2z"],
    ["blue", "M-8.5-1.6C-6-7-2.5-7 0-3.6S6-.4 8.5-5.2V-1.6C6 3.2 2.5 3.2 0-.2S-6-3-8.5 2zM-8.5 6C-6 .6-2.5.6 0 4S6 7.2 8.5 2.4V6C6 10.8 2.5 10.8 0 7.4S-6 4.6-8.5 9.6z"],
    ["yellow", "M0-8.6L2.3-4L7.4-4.3L4.6 0L7.4 4.3L2.3 4L0 8.6L-2.3 4L-7.4 4.3L-4.6 0L-7.4-4.3L-2.3-4z"],
    ["orange", "M0-7.8L8 6.4H-8z"],
    ["gray", "M-2.5-7.8h5v5.3h5.3v5h-5.3v5.3h-5v-5.3h-5.3v-5h5.3z"],
    ["green", "M0-7.8a7.8 7.8 0 1 0 0 15.6a7.8 7.8 0 1 0 0-15.6zM0-5a5 5 0 1 1 0 10a5 5 0 1 1 0-10zM0-2.5a2.5 2.5 0 1 0 0 5a2.5 2.5 0 1 0 0-5z"],
  ];
  const EGG = "M0-7.5C4.6-7.5 6.8-1.4 6.8 2A6.8 6.3 0 0 1-6.8 2C-6.8-1.4-4.6-7.5 0-7.5z";
  const KIND = ["탐사선", "망원경", "컴퓨터"];

  // Tokens of the server's texts: [pub]2 becomes an icon and a number.
  const ICON = {
    vp: ["★", "점수"], cr: ["💰", "크레딧"], en: ["⚡", "에너지"], pub: ["📣", "명성"], data: ["🔷", "데이터"], card: ["🎴", "무작위 카드"],
    pick: ["🃏", "카드 고르기"], tok: ["📶", "신호 토큰"], exo: ["🏺", "유물"], move: ["👣", "이동"], acard: ["👽", "외계종 카드"],
    income: ["📥", "수입 증가"], launch: ["🚀", "발사"], orbit: ["🛰️", "궤도선"], land: ["🛬", "착륙"], scan: ["🔭", "스캔"], sig: ["📡", "신호"],
    tech: ["🔬", "기술"], rot: ["🔄", "태양계 공전"], "trace-any": ["🔘", "아무 흔적"],
  };
  function icon(key) {
    const g = /^gl-(.+)$/.exec(key);
    if (g) {
      const i = GLYPH.findIndex((x) => x[0] === g[1]);
      return `<i class="se-i se-gl ${g[1]}" title="별의 서기관의 문양"><svg viewBox="-10 -10 20 20"><path fill-rule="evenodd" d="${GLYPH[i][1]}"/></svg></i>`;
    }
    const t = /^(trace|org)-(red|yellow|blue)$/.exec(key);
    if (t) return `<i class="se-i se-dot ${t[2]}" title="${TRACE_NAME[TRACE.indexOf(t[2])]}">${t[1] === "org" ? "◎" : "●"}</i>`;
    const x = ICON[key];
    return x ? `<i class="se-i se-ic-${key}" title="${x[1]}">${x[0]}</i>` : `[${key}]`;
  }
  const rich = (s) => esc(s || "").replace(/\[([a-z-]+)\](\d*)/g, (_, k, n) => `<span class="se-t">${icon(k)}${n ? `<b>${n}</b>` : ""}</span>`);
  const plain = (s) => String(s || "").replace(/\[([a-z-]+)\](\d*)/g, (_, k, n) => `${(ICON[k] || ["", k.startsWith("trace") ? "흔적" : "토큰"])[1]}${n ? " " + n : ""}`);

  let lastRoom = null;
  let sentSeq = -1; // state my last click was about: ignore a second click
  let tab = "lab"; // "pick" while a question shows cards of its own
  let seat = -1; // whose institute is shown, -1 for my own
  let flyer = null; // probe picked to move
  let asked = ""; // question the boards were last opened for
  let menu = null; // actions opened in the dock, null for all tiles
  let aside = false; // the tiles instead of the question
  let peek = null; // card held up over the shelf: { at: "hand"|"row"|"open", n }
  let hover = null; // the same for the mouse, without buttons
  let seen = ""; // planet or star looked up on the map
  let alienOn = -1; // the species opened by hand where only one has room
  let turnSeq = -1;
  const fresh = newcomers(900);

  const color = (s) => (s < 0 ? NEUTRAL : SEATS[s]);
  const dot = (s, title = "", cls = "") => `<span class="se-mark ${cls}" style="--c:${color(s)}" title="${esc(title)}"></span>`;
  const nameOf = (g, s) => (s < 0 ? "중립" : g.players[s].name);
  const marks = (g, list) => list.map((s) => dot(s, nameOf(g, s))).join("");
  // One style attribute for what is new and what is always there.
  const styled = (style, key, kind) => fresh.attr(key, kind).replace('style="', `style="${style};`) || `style="${style}"`;

  function choose(id) {
    const g = lastRoom && lastRoom.game;
    if (!g || sentSeq === g.seq) return;
    if (sendAction("choose", { id }) !== false) sentSeq = g.seq;
    peek = null;
    renderPeek(g);
  }

  // ==================== OPTIONS ====================
  const allOpts = (g) => [...((g.ask && g.ask.opts) || []), ...(g.acts || [])];
  const isAsk = (g, o) => !!g.ask && g.ask.opts.includes(o);
  const ROW = /^(?:row|rs|scan:row|scan:tok):(\d+)(?::|$)/;
  const HAND = /^(?:inc|dis|tri|di|day|sw|hs|scan:hand|play|corner|prep):(\d+)(?::|$)/;
  const SKY = /^(?:sig|full|scan:earth|scan:merc):(\d+)$/;
  const BOARD = [[/^tk:/, "tech"], [/^(tr|am|dec):/, "alien"], [/^slot:/, "lab"], [/^gold:/, "goal"], [/^(ec|rec|open|blind|ag|qs|exr):/, "pick"]];
  // Every option of a question has one place: the map, a card, a board, or else
  // a button in the dock.
  function placeOf(g, id) {
    if (id.startsWith("mv:")) return "map";
    if (ROW.test(id)) return "row";
    const m = HAND.exec(id);
    const me = g.players[g.mySeat];
    if (m && me && (me.hand || []).includes(Number(m[1]))) return "hand";
    const b = BOARD.find(([re]) => re.test(id));
    return b ? b[1] : "";
  }
  const at = (g, re, n) => allOpts(g).filter((o) => { const m = re.exec(o.id); return m && Number(m[1]) === n; });
  const has = (g, id) => allOpts(g).find((o) => o.id === id);
  const pickAttr = (g, o, cls = "") => (o ? `data-pick="${esc(o.id)}" role="button" tabindex="0" title="${esc(plain(o.text))}" class="${cls} se-can ${isAsk(g, o) ? "ask" : ""}"` : `class="${cls}"`);
  const button = (g, o, text, cls = "") => `<button type="button" class="se-btn ${cls} ${g.tip && g.tip.id === o.id ? "tip" : ""}" data-pick="${esc(o.id)}">${text || rich(o.text)}</button>`;

  // ==================== RENDER ====================
  function render(room) {
    lastRoom = room;
    const g = room.game;
    if (!g) return;
    sentSeq = -1; // also after a reconnect that lost the click
    if (g.seq !== turnSeq) {
      turnSeq = g.seq;
      menu = null;
      aside = false;
    }
    if (flyer !== null && ((g.ask && g.ask.kind !== "move") || !allOpts(g).some((o) => o.id.startsWith(`mv:${flyer}:`)))) flyer = null;
    const key = g.ask ? `${g.ask.kind}|${g.ask.title}` : "";
    if (key !== asked) {
      asked = key;
      alienOn = -1;
      const boards = g.ask ? g.ask.opts.map((o) => placeOf(g, o.id)).filter((x) => TABS.some(([k]) => k === x) || x === "pick") : [];
      const to = boards[0] || (g.ask && { land: "planet", remove: "planet", specimen: "alien", task: "goal", sig: "star", star: "star" }[g.ask.kind]);
      if (to) tab = to;
      if (to === "lab") seat = -1;
    }
    if (tab === "pick" && !(g.ask && g.ask.opts.some((o) => placeOf(g, o.id) === "pick"))) tab = "lab";

    $("se-room-badge").textContent = `방 ${room.code}`;
    $("se-round-badge").textContent = g.finished ? "게임 종료" : g.phase === "setup" ? "준비" : `${g.round} / ${g.rounds} 라운드`;
    $("se-spectator-badge").classList.toggle("hidden", g.mySeat >= 0);
    W().updateTimerBadge();
    $("se-news").classList.toggle("my-turn", !!g.isMyTurn);
    $("se-banner").className = "se-turn" + (g.isMyTurn ? " my-turn" : "");
    $("se-banner-text").innerHTML = bannerText(g);
    $("view-seti").classList.toggle("se-no-tip", !room.showTips);
    $("se-tip").innerHTML = !g.tip ? `<span class="se-tip-wait">💡 추천은 내 차례에 여기 나와요</span>` : `<button type="button" class="se-tip-go" data-pick="${esc(g.tip.id)}" title="${esc(plain(g.tip.text))}"><b>💡 추천</b><span>${rich(g.tip.text)}</span></button>`;

    const me = g.players[g.mySeat];
    fresh.see(`${room.code}`, [...g.row, ...((me && me.hand) || [])].map((c) => `c${c}`).concat(me ? resources(g, me).map((r) => `${r[1]}${r[2]}`) : []), 60);
    $("view-seti").classList.toggle("se-seated", !!me);
    renderMap(g);
    $("se-seats").innerHTML = seats(g);
    $("se-res").innerHTML = me ? resources(g, me).map(([i, name, n, of]) => `<div title="${name}"><small><i>${i}</i> ${name}</small><b ${fresh.attr(`${name}${n}`, "bump")}>${n}</b>${of ? `<i>/${of}</i>` : ""}</div>`).join("") : "";
    renderDock(g);
    renderCards(g);
    renderSide(g);
    renderPeek(g);
    greet(room, g);
    $("se-log").innerHTML = (g.log || [])
      .slice()
      .reverse()
      .map((l) => `<div class="tb-log-item ${l.seat < 0 ? "se-log-all" : ""}">${l.seat < 0 ? "" : `${dot(l.seat)} <b>${esc(g.players[l.seat].name)}</b> `}${rich(l.text)}</div>`)
      .join("");

    if (g.finished) W().renderResultModal(g);
    else $("modal-result").classList.add("hidden");
  }

  // A species that has just been found shows itself over the map for a moment.
  // It never takes a click, so nobody has to wait for it.
  let met = null; // { room, keys } known so far
  function greet(room, g) {
    const keys = g.aliens.filter((a) => a.found).map((a) => a.key);
    const old = met && met.room === room.code && keys.length >= met.keys.length ? met.keys : null;
    met = { room: room.code, keys };
    const box = $("se-found");
    if (!old) return void (box.innerHTML = "");
    const a = g.aliens.find((x) => x.found && !old.includes(x.key));
    if (!a) return;
    // The small picture is there at once; the large one takes its place.
    box.innerHTML = `<div class="se-found-card" style="${Alien.css(a.key)};background-image:url(${Alien.portrait(a.key, true)})"><img src="${Alien.portrait(a.key)}" alt=""><div><small>미지의 존재와 접촉</small><b>${esc(a.name)}</b><span>${Alien.LOOK[a.key][0]}</span></div></div>`;
    box.firstChild.addEventListener("animationend", (e) => { if (e.target === e.currentTarget) e.currentTarget.remove(); });
    window.SoundFX.bonus();
  }

  function bannerText(g) {
    if (g.finished) return "탐사가 끝났습니다. 최종 점수가 공개됐어요.";
    if (g.isMyTurn) {
      if (g.phase === "setup") return "🏗️ <b>준비</b> · 아래에서 골라 주세요";
      if (g.ask) return "🔭 <b>내 차례</b> · 골라야 할 것이 있어요";
      return g.main ? "🔭 <b>내 차례</b> · 주요 행동을 마쳤어요" : "🔭 <b>내 차례</b> · 주요 행동을 하나 고르세요";
    }
    if (g.phase === "setup") return "다른 연구소가 준비하는 중입니다…";
    const who = g.active.map((s) => g.players[s].name)[0];
    return `${esc(who || "")}님의 차례입니다…`;
  }

  const resources = (g, p) => [
    ["💰", "크레딧", p.cr],
    ["⚡", "에너지", p.en],
    ["📣", "명성", p.pub, 10],
    ["🔷", "데이터", p.data, 6],
    ["💻", "컴퓨터", p.top, 6],
    ["🚀", "탐사선", p.probes.length, p.probeLimit],
    p.exo || g.aliens.some((a) => a.key === "oumu") ? ["🏺", "유물", p.exo] : ["📶", "토큰", p.tok],
  ];

  // ==================== DOCK ====================
  // The place where a turn is played. Its tiles never move: what cannot be done
  // now is dimmed and says why. A question takes the same room.
  const MAIN = { launch: ["🚀", "탐사선 발사"], orbit: ["🛰️", "궤도 탐사"], land: ["🛬", "착륙"], scan: ["🔭", "별 스캔"], analyze: ["🧬", "데이터 분석"], tech: ["🔬", "기술 개발"], play: ["🃏", "카드 사용"] };
  const FREE = {
    move: ["👣", "이동", /^mv:/],
    data: ["🔷", "데이터 놓기", /^data:/],
    buy: ["🛒", "카드 구매", /^buy$/],
    ex: ["🔁", "자원 교환", /^ex:/],
    done: ["🎯", "임무 완료", /^done:/],
    power: ["✨", "특수 능력", /^(once$|glyph:|xeno:|future$)/],
  };
  const actOpts = (g, k) => (g.acts || []).filter((o) => (FREE[k] ? FREE[k][2].test(o.id) : o.id === k || o.id.startsWith(`${k}:`)));

  function freeNote(g, me, k, n) {
    if (k === "move") return n ? icon("en") + "1" : me.probes.length ? `${icon("en")} 부족` : "탐사선 없음";
    if (k === "data") return n ? `${me.data}개 있음` : me.data ? "놓을 칸 없음" : "데이터 없음";
    if (k === "buy") return n ? icon("pub") + "3" : `${icon("pub")}3 필요`;
    if (k === "ex") return n ? "2개 → 1개" : "같은 것 2개 필요";
    if (k === "done") return n ? `${n}개 가능` : (me.missions || []).length ? "조건을 채우면" : "임무 없음";
    return n ? `${n}개 가능` : "없음";
  }

  function tile(g, key, art, name, note, on, cls = "") {
    const tip = g.tip && (g.tip.id === key || g.tip.id.startsWith(`${key}:`) || (FREE[key] && FREE[key][2].test(g.tip.id)));
    return `<button type="button" class="se-act ${cls} ${tip ? "tip" : ""}" data-act="${key}" ${on ? "" : "disabled"}><i>${art}</i><b>${name}</b><small>${note}</small></button>`;
  }

  function tiles(g, me) {
    const mine = g.isMyTurn && g.phase === "play";
    const open = mine && !g.ask && !g.main;
    const main = (g.mains || []).map((m) => tile(g, m.key, MAIN[m.key][0], MAIN[m.key][1], open && m.why ? rich(m.why) : m.key === "play" && open ? `${actOpts(g, "play").length}장 가능` : rich(m.cost), open && !m.why, "main")).join("");
    const free = Object.keys(FREE).map((k) => {
      const n = mine ? actOpts(g, k).length : 0;
      return tile(g, k, FREE[k][0], FREE[k][1], mine ? freeNote(g, me, k, n) : "", n > 0, k === "move" && flyer !== null && !g.ask ? "on" : "");
    }).join("");
    const last = g.ask && mine
      ? `<button type="button" class="se-act gold" data-act="back"><i>↩</i><b>고르던 것으로</b><small></small></button>`
      : g.main && has(g, "end")
        ? `<button type="button" class="se-act gold" data-pick="end"><i>✔</i><b>차례 끝내기</b><small>Enter</small></button>`
        : tile(g, "pass", "🌙", "라운드 패스", "쉬기", !!has(g, "pass"), "ghost");
    return `<div class="se-line-name">주요</div><div class="se-acts">${main}</div><div class="se-line-name">보조</div><div class="se-acts">${free}${last}</div>`;
  }

  // A list of buttons in place of the tiles.
  const sheet = (title, body, side = "") => `<div class="se-sheet"><div class="se-sheet-head"><b>${title}</b><span>${side}</span></div><div class="se-opts">${body}</div></div>`;
  const BACK = `<button type="button" class="se-btn ghost" data-act="back">↩ 뒤로</button>`;

  function menuView(g, me) {
    if (menu === "pass")
      return sheet("이번 라운드를 마칠까요?", `${button(g, has(g, "pass"), "🌙 패스하기", "gold")}<span class="se-note">남은 라운드 동안 차례가 오지 않습니다.${g.players.some((p) => p.passed) ? "" : " 처음 패스하면 태양계가 공전해요."}</span>`, BACK);
    if (menu === "play")
      return sheet("쓸 카드를 고르세요", actOpts(g, "play").map((o) => { const c = Number(o.id.split(":")[1]); return `<button type="button" class="se-btn" data-peek="hand:${c}">${esc(g.cards[c].name)} ${icon("cr")}<b>${g.cards[c].cost}</b></button>`; }).join(""), BACK);
    const name = (MAIN[menu] || FREE[menu])[1];
    return sheet(name, actOpts(g, menu).map((o) => button(g, o, menu === "ex" ? rich(o.text.replace("교환: ", "")) : "")).join(""), BACK);
  }

  const WHERE = { map: "🪐 태양계에서 빛나는 칸", row: "🃏 공개된 카드", hand: "🖐️ 내 손 카드", tech: "🔬 기술 판", alien: "👽 외계종 판", lab: "💻 내 컴퓨터", goal: "🏅 금색 타일", pick: "🃏 카드 보기" };
  function askView(g) {
    const rest = g.ask.opts.filter((o) => !placeOf(g, o.id) && o.id !== "skip");
    const where = [...new Set(g.ask.opts.map((o) => placeOf(g, o.id)).filter(Boolean))];
    const spots = where.map((w) => (TABS.some(([k]) => k === w) || w === "pick" ? `<button type="button" class="se-where" data-tab-to="${w}">${WHERE[w]}${tab === w ? "에서 고르세요 👇" : " 열기 ▸"}</button>` : `<span class="se-where">${WHERE[w]}에서 고르세요</span>`)).join("");
    const skip = g.ask.opts.find((o) => o.id === "skip");
    const free = (g.acts || []).length ? `<button type="button" class="se-btn ghost" data-act="aside">보조 행동 먼저</button>` : "";
    return sheet(rich(g.ask.title), spots + rest.map((o) => button(g, o, optText(g, o))).join(""), `${free}${skip ? button(g, skip, "", "ghost") : ""}`);
  }
  // The star an option is about, by its colour.
  function optText(g, o) {
    const m = SKY.exec(o.id);
    return m ? `<i class="se-star-dot" style="--s:${STAR[g.book.stars[m[1]].color] || "#c9a27a"}"></i>${rich(o.text)}` : "";
  }

  function renderDock(g) {
    const me = g.players[g.mySeat];
    const list = menu && (menu === "pass" ? !!has(g, "pass") : actOpts(g, menu).length > 0);
    if (!list) menu = null;
    $("se-dock").innerHTML = !me ? "" : g.finished ? sheet("탐사가 끝났습니다", `<span class="se-note">‘연구소’와 ‘점수’에서 서로의 결과를 볼 수 있어요. 점수를 누르면 그 사람의 연구소가 열립니다.</span>`) : menu ? menuView(g, me) : g.ask && !aside ? askView(g) : tiles(g, me);
  }

  const agencyRows = (a) => `${a.always ? `<span><i>늘</i>${rich(a.always)}</span>` : ""}${a.once ? `<span><i>라운드마다</i>${rich(a.once)}</span>` : ""}`;
  const agencyText = (a) => `<strong>${esc(a.name)}${a.easy ? ` <em>추천</em>` : ""}</strong>${agencyRows(a)}<div class="se-ag-sum"><div><i class="tag">시작</i>${rich(a.start)}</div><div><i class="tag">수입</i>${rich(a.income.replace(/ · /g, " "))}</div></div>`;

  // The stars are real, and each has a card with its picture.
  const STAR_CARD = { "프록시마 센타우리": 37, 바너드별: 38, "처녀자리 61": 39, "케플러 22": 40, "시리우스 A": 41, 프로키온: 42, "화가자리 베타": 43, 직녀성: 44 };
  const starPic = (g, k) => (STAR_CARD[g.book.stars[k].name] ? `seti/card/${STAR_CARD[g.book.stars[k].name]}.webp` : Alien.portrait("oumu", true));
  // A quick start: what was done, with its picture, and what it earned.
  function startCard(g, o) {
    const [first, ...rest] = o.text.split(" · ");
    const star = g.book.stars.findIndex((s) => first.startsWith(s.name));
    const pl = g.book.planets.findIndex((p) => first.startsWith(p.name));
    const mark = star >= 0 || pl >= 0 || first.includes("외계종");
    const pic = star >= 0 ? `<img src="${starPic(g, star)}" alt="">` : pl >= 0 ? `<img class="ball" src="${Sky.portrait(PKEYS[pl])}" alt="">` : `<img src="${Alien.unknown()}" alt="">`;
    return `${pic}<strong>${mark ? rich(first) : "준비된 자원"}</strong><span class="se-start-get">${rich((mark ? rest : [first, ...rest]).join("  "))}</span>`;
  }

  // What a question shows of its own: cards nobody holds, agencies, starts.
  function pickTab(g) {
    return `<div class="se-picks">${g.ask.opts.filter((o) => placeOf(g, o.id) === "pick").map((o) => {
      const [k, n] = o.id.split(":");
      const tip = g.tip && g.tip.id === o.id;
      if (k === "ag") return button(g, o, `<img src="seti/agency/${Number(n) + 1}.webp" alt="">${agencyText(g.book.agencies[Number(n)])}`, "agency");
      const c = k === "ec" || k === "rec" ? Number(n) : k === "open" ? g.aliens[Number(n)].open : -1;
      if (g.cards[c]) return `<div class="se-choice ${tip ? "tip" : ""}">${card(g, c)}${button(g, o, "이 카드 고르기", "gold")}</div>`;
      if (k === "blind") {
        const a = g.aliens[Number(n)];
        return `<div class="se-choice ${tip ? "tip" : ""}"><div class="se-back" style="${Alien.css(a.key)};background-image:linear-gradient(rgba(5,8,24,.6),rgba(5,8,24,.88)),url(${Alien.portrait(a.key, true)})"><b>?</b><span>${esc(a.name)} 덱 맨 위 카드</span></div>${button(g, o, "덱에서 받기", "gold")}</div>`;
      }
      if (k === "qs") return button(g, o, startCard(g, o), "start");
      return button(g, o, `<span>${rich(o.text)}</span>`, "agency plain");
    }).join("")}</div>`;
  }

  // ==================== SOLAR SYSTEM ====================
  // The picture itself is drawn by seti-sky.js; here is what can be clicked.
  function renderMap(g) {
    const moves = {};
    // Only while somebody is moving: other choices should not compete with it.
    if (flyer !== null || (g.ask && g.ask.kind === "move")) allOpts(g).forEach((o) => {
      const m = /^mv:(\d+):(\d+):(\d+)$/.exec(o.id);
      if (m && (flyer === null || Number(m[1]) === flyer)) (moves[`${m[2]}:${m[3]}`] = moves[`${m[2]}:${m[3]}`] || []).push(o);
    });
    const cells = [];
    g.space.forEach((ring, r) =>
      ring.forEach((c, s) => {
        const can = moves[`${r}:${s}`];
        const see = !can && PLANET[c.k] && c.k !== "E" ? `data-see="planet:${PKEYS.indexOf(c.k)}"` : "";
        cells.push(`<path d="${wedge(R0 + RW * r, R0 + RW * (r + 1), s)}" ${see} ${pickAttr(g, can && can[0], "se-cell")}/>`);
      })
    );
    const glyphs = g.aliens.map((a) => a.extra && a.extra.planets).find(Boolean) || [];
    const pool = g.aliens.map((a) => a.extra && a.extra.pool).find(Boolean);
    Sky.update($("se-map"), {
      key: lastRoom.code,
      discs: g.book.discs,
      angle: g.angle,
      next: g.nextDisc,
      oum: g.aliens.some((a) => a.key === "oumu"),
      sky: g.sky.map((star) => STAR[g.book.stars[star].color]),
      bands: g.sky.map((star, s) => band(g, star, s)).join(""),
      cells: cells.join(""),
      extras: extras(g),
      runes: Object.fromEntries([...PKEYS].map((k, i) => [k, planetSign(glyphs[i], pool && { J: pool[0], S: pool[1] }[k])])),
      golds: golds(g),
      orbits: Object.fromEntries([...PKEYS].map((k, i) => [k, g.players.flatMap((p) => Array(p.orbits[i] || 0).fill(color(p.seat)))])),
      marks: g.sky.map((star, s) => g.tracks[star].marks.map((who, i) => { const [x, y] = spotAt(g, star, s, i); return { x, y, color: color(who) }; })),
      ships: ships(g),
    });
  }

  // Where the signals of a star lie: as large as their number allows.
  const SPOT = 11;
  function spotAt(g, star, s, i) {
    const n = Math.max(g.book.stars[star].size, g.tracks[star].marks.length);
    return point(279, mid(s) + (i - (n - 1) / 2) * Math.min(7, 38 / n));
  }

  // One star and its data track.
  function band(g, star, s) {
    const b = g.book.stars[star];
    const t = g.tracks[star];
    const opts = at(g, SKY, star);
    const n = Math.max(b.size, t.marks.length);
    const spots = Array.from({ length: n }, (_, i) => {
      const [x, y] = spotAt(g, star, s, i);
      const who = t.marks[i];
      return `<circle cx="${x}" cy="${y}" r="${n > 7 ? 9 : SPOT}" class="se-spot" fill="${who === undefined ? (i < b.size ? "rgba(10,18,48,.45)" : "none") : color(who)}"/>${who === undefined && i === 1 ? `<text x="${x}" y="${y + 3.8}" class="se-spot-t">+2</text>` : ""}`;
    }).join("");
    // The name follows the band; below the sun it runs the other way round.
    const lower = s > 2 && s < 6;
    const r = lower ? 256 : 246;
    const [a, b2] = [point(r, mid(s) - 22), point(r, mid(s) + 22)];
    const line = lower ? `M${b2} A${r} ${r} 0 0 0 ${a}` : `M${a} A${r} ${r} 0 0 1 ${b2}`;
    const wins = t.wins.map((w, i) => { const [wx, wy] = point(294, mid(s) - 19 + i * 5); return `<rect x="${wx - 4}" y="${wy - 4}" width="8" height="8" rx="2" fill="${color(w)}" stroke="#fff"/>`; }).join("");
    return `<g ${opts[0] ? "" : `data-see="star:${star}"`} ${pickAttr(g, opts[0], "se-star")}><title>${esc(b.name)} · 첫 승리 ${esc(plain(b.first))} · 다음 승리 ${esc(plain(b.again))}</title>
      <path d="${wedge(BAND[0], BAND[1], s, 0.6)}" fill="${STAR[b.color]}" class="se-band"/>
      <path id="se-arc-${s}" d="${line}" fill="none"/><text class="se-star-name"><textPath href="#se-arc-${s}" startOffset="50%">${esc(b.name)}</textPath></text>${spots}${wins}</g>`;
  }

  // What a species left at a planet: a sign, eggs, or both.
  const sign = (n) => `<path class="se-rune ${GLYPH[n - 1][0]}" fill-rule="evenodd" d="${GLYPH[n - 1][1]}"/>`;
  const planetSign = (glyph, eggs) => `${glyph ? sign(glyph) : ""}${eggs ? `<g transform="translate(${glyph ? 19 : 0} 0)"><path class="se-egg" d="${EGG}"/><text class="se-egg-n" x="10" y="5.5">${eggs}</text></g>` : ""}`;

  // The four gold tiles fill the corners around the round map.
  const GOLD_ICON = ["🔬", "🎯", "📥", "👽"];
  function golds(g) {
    const me = g.players[g.mySeat];
    return g.gold.map((t, i) => {
      const [sx, sy] = [i % 2 ? 1 : -1, i > 1 ? 1 : -1];
      // Places are counted from the corner inwards, whichever corner it is.
      const at = (x, y) => [sx * (304 - x), sy * (304 - y)];
      const p = (x, y) => at(x, y).join(" ");
      const sweep = sx * sy > 0 ? 0 : 1;
      const o = has(g, `gold:${i}`);
      const text = (x, y, cls, s) => { const [a, b] = at(x, y); return `<text x="${a}" y="${b + 5}" class="${cls}" text-anchor="${sx < 0 ? "start" : "end"}">${s}</text>`; };
      const cells = t.pts.map((v, k) => {
        const [x, y] = at(sx < 0 ? 25 + k * 34 : 93 - k * 34, 46);
        const who = g.players.filter((q) => q.gold[i] === k).map((q) => q.seat);
        const one = who.length ? `style="--c:${color(who[0])}"` : "";
        const more = who.slice(1).map((s, n) => `<rect x="${x - 13 + n * 9}" y="${y + 6}" width="8" height="8" rx="2" fill="${color(s)}" stroke="#fff"/>`).join("");
        return `<g class="se-gc ${who.length ? "got" : k === Math.min(2, t.taken) ? "now" : ""}" ${one}><rect x="${x - 15}" y="${y - 12}" width="30" height="24" rx="6"/><text x="${x}" y="${y + 5.5}" text-anchor="middle">${v}</text>${more}</g>`;
      }).join("");
      const n = me ? me.goldNow[i] : 0;
      const mine = me && me.gold[i] >= 0;
      return `<g ${o ? "" : `data-see="goal:${i}"`} ${pickAttr(g, o, `se-corner-tile ${mine ? "mine" : ""}`)}><title>${esc(t.name)} — ${esc(plain(t.text))} · 1등 ${t.pts[0]}점, 2등 ${t.pts[1]}점, 그 뒤 ${t.pts[2]}점</title>
        <path d="M${p(12, 0)}L${p(184, 0)}Q${p(191, 1)} ${p(188, 16.5)}A310 310 0 0 ${sweep} ${p(16.5, 188)}Q${p(1, 191)} ${p(0, 184)}L${p(0, 12)}Q${p(0, 0)} ${p(12, 0)}Z"/>
        ${text(10, 17, "se-gt", `${GOLD_ICON[i]}<tspan class="long"> ${esc(t.short)}</tspan>`)}${cells}
        ${me ? text(10, 74, "se-gn", `내 세트 ${n}`) + text(10, 93, `se-gn ${mine ? "won" : "dim"}`, mine ? `= ${n * t.pts[me.gold[i]]}점` : "") : ""}</g>`;
    }).join("");
  }

  // Tokens that a species puts on the map.
  function extras(g) {
    const out = [];
    g.aliens.forEach((a) => {
      const x = a.extra;
      if (!x) return;
      (x.anomalies || []).forEach((n) => {
        const [px, py] = point(226, mid(n.sector) - 15);
        // A rift that looks back: an eye with a slit for a pupil.
        out.push(`<g class="se-anom ${TRACE[n.color]} ${x.next === n.color ? "next" : ""}" transform="translate(${px} ${py})"><title>균열 (${TRACE_NAME[n.color]}): ${esc(plain(n.text))}</title><path d="M-17 0Q0-16 17 0Q0 16-17 0z" class="rim"/><circle r="7.6" class="in"/><ellipse rx="2.1" ry="6.4" class="slit"/></g>`);
      });
      (x.stars || []).forEach((c, s) => {
        if (!c) return;
        const [px, py] = point(242, mid(s) + 18);
        out.push(`<g transform="translate(${px} ${py})">${sign(c)}</g>`);
      });
    });
    return out.join("");
  }

  function ships(g) {
    const by = {};
    g.players.forEach((p) => {
      p.probes.forEach((c, k) => (by[`${c.r}:${c.s}`] = by[`${c.r}:${c.s}`] || []).push({ seat: p.seat, k }));
      (p.caps || []).forEach((c, k) => (by[`${c.r}:${c.s}`] = by[`${c.r}:${c.s}`] || []).push({ seat: p.seat, k: 100 + k, item: c.item }));
    });
    return Object.entries(by).flatMap(([key, list]) => {
      const [r, s] = key.split(":").map(Number);
      return list.map((q, i) => {
        const mine = q.seat === g.mySeat && allOpts(g).some((o) => o.id.startsWith(`mv:${q.k}:`));
        // Drawn around its own middle, nose up; seti-sky.js turns it.
        const shape = `<path d="M-4 5Q0 9 4 5L0 25z" class="se-flame"/>${q.k >= 100 ? `<path d="M-7 7V-3Q0-14 7-3V7z"/>` : `<path d="M0-12l9 20-9-4.5-9 4.5z"/><path d="M0-7v9" class="se-ship-line"/>`}`;
        const html = `<g class="se-ship ${mine ? "mine" : ""} ${mine && flyer === q.k ? "on" : ""}" style="--c:${color(q.seat)}" ${mine ? `data-flyer="${q.k}" role="button" tabindex="0"` : ""}><title>${esc(nameOf(g, q.seat))}의 ${q.k >= 100 ? `캡슐 ${esc(plain(q.item || ""))}` : "탐사선"}</title>${shape}</g>`;
        return { id: `${q.seat}:${q.k}`, r, s, dx: (i - (list.length - 1) / 2) * 15, color: color(q.seat), html };
      });
    });
  }

  // ==================== CARDS ====================
  // "(this) or (that) or (those)" reads best with a line for each.
  const either = (t) => (/^\(.*\) 또는 \(.*\)$/.test(t) ? t.slice(1, -1).split(") 또는 (").map((x) => `<p class="se-or">${rich(x)}</p>`).join("") : `<p>${rich(t)}</p>`);
  const lines = (c) => [
    c.text && either(c.text),
    ...(c.circles || []).map((x) => `<p class="se-mis">◯ ${rich(x.on)} → ${rich(x.fx)}</p>`),
    c.cond && `<p class="se-mis">🎯 ${rich(c.cond)} → ${rich(c.reward)}</p>`,
    c.message && `<p class="se-mis">📨 15점 뒤에 → ${rich(c.reward)}</p>`,
    c.end && `<p class="se-end">🏁 ${rich(c.end)}</p>`,
  ].filter(Boolean).join("");

  // Every card has a picture of its own, named by its number (tools/seti-art).
  const cardArt = (c) => `<img class="se-card-art" src="seti/card/${c.no}.webp" alt="" decoding="sync">`;

  // The cards of a species wear its colours.
  const alienStyle = (c) => (c.alien ? `;${Alien.css(c.alien)}` : "");

  // A card in full, with a word for every sign on it.
  const card = (g, id, foot = "") => (g.cards[id] ? face(g.cards[id], foot) : "");
  function face(c, foot = "") {
    return `<div class="se-card ${c.alien ? "alien" : ""}" style="--s:${STAR[c.sector]}${alienStyle(c)}">
      ${cardArt(c)}
      <div class="se-card-name"><b>${esc(c.name)}</b><span class="se-cost">${icon("cr")}${c.cost}</span></div>
      <div class="se-card-body">${lines(c)}</div>
      <dl class="se-facts"><div><dt>버리면</dt><dd>${rich(c.corner)}</dd></div><div><dt>수입</dt><dd>${icon(c.income)}</dd></div><div><dt>별 색</dt><dd><i class="se-star-dot"></i>${STAR_NAME[c.sector]}</dd></div></dl>
      ${foot}</div>`;
  }

  // ==================== CARD LIST ====================
  // Every card of the game in the rules window, to look things up. The texts come
  // from seti/cards.json, which a test keeps the same as the server's.
  const KINDS = [["base", "기본 카드"], ["expand", "확장 카드"], ["masca", "레비아탄"], ["anomaly", "공허의 눈"], ["oumu", "잠든 방주"], ["centa", "빛의 전령"], ["glyph", "별의 서기관"], ["amoeba", "살아 있는 성운"], ["pact", "검은 태양의 군주 · 밀약"]];
  const HAS = [["circles", "◯ 발동형 임무"], ["cond", "🎯 조건부 임무"], ["end", "🏁 게임 종료 점수"], ["message", "📨 전언"]];
  let dex = null; // [{ kind, c, html, text }]
  const pact = (c, i) => `<div class="se-card alien" style="${Alien.css("exert")}"><img class="se-card-art" src="seti/card/X${i + 1}.webp" alt="" decoding="sync">
      <div class="se-card-name"><b>${esc(c.name)}</b><span class="se-cost">${icon("vp")}${c.points}</span></div>
      <div class="se-card-body"><p>🎯 ${rich(c.cond)}</p></div><dl class="se-facts"><div><dt>채우면</dt><dd>${icon("vp")}${c.points}</dd></div><div><dt>대가</dt><dd>${c.danger}</dd></div></dl></div>`;
  const squash = (s) => s.toLowerCase().replace(/\s+/g, "");
  const asText = (html) => new DOMParser().parseFromString(html.replace(/<i class="se-i[^>]*title="([^"]*)"[^>]*>.*?<\/i>/g, " $1 "), "text/html").body.textContent;
  async function openDex() {
    if (dex) return;
    const list = $("se-dex-list");
    try {
      const res = await fetch("seti/cards.json");
      if (!res.ok) throw new Error(res.status);
      const { cards, pacts } = await res.json();
      dex = [
        ...cards.map((c) => ({ kind: c.alien || (c.expand ? "expand" : "base"), c, html: face(c) })),
        ...pacts.map((c, i) => ({ kind: "pact", c, html: pact(c, i) })),
      ].map((x) => ({ ...x, html: x.html.replace('decoding="sync"', 'loading="lazy" decoding="async"'), text: squash(KINDS.find(([k]) => k === x.kind)[1] + asText(x.html)) }));
    } catch {
      list.innerHTML = `<p class="muted">카드를 불러오지 못했습니다. 탭을 다시 눌러 주세요.</p>`;
      return;
    }
    const opts = (all, xs) => `<option value="">${all}</option>` + xs.map(([v, n]) => `<option value="${v}">${n}</option>`).join("");
    $("se-dex-kind").innerHTML = opts("모든 종류", KINDS);
    $("se-dex-star").innerHTML = opts("모든 별 색", STAR_NAME.map((n, i) => [i, n]));
    $("se-dex-cost").innerHTML = opts("모든 비용", [...new Set(dex.filter((x) => x.c.cost != null).map((x) => x.c.cost))].sort().map((n) => [n, `크레딧 ${n}`]));
    $("se-dex-has").innerHTML = opts("모든 효과", HAS);
    drawDex();
  }
  function drawDex() {
    if (!dex) return;
    const [kind, star, cost, has] = ["kind", "star", "cost", "has"].map((k) => $(`se-dex-${k}`).value);
    const words = $("se-dex-find").value.trim().split(/\s+/).map(squash).filter(Boolean);
    const hit = dex.filter(({ kind: k, c, text }) =>
      (!kind || k === kind) && (star === "" || c.sector === Number(star)) && (cost === "" || c.cost === Number(cost)) && (!has || (has === "cond" ? k !== "pact" && c.cond : c[has])) && words.every((w) => text.includes(w)));
    $("se-dex-count").textContent = `${hit.length}장`;
    $("se-dex-list").innerHTML = KINDS.map(([k, name]) => {
      const part = hit.filter((x) => x.kind === k);
      return part.length ? `<h4>${name} <small>${part.length}장</small></h4>${part.map((x) => x.html).join("")}` : "";
    }).join("") || `<p class="muted">맞는 카드가 없습니다.</p>`;
  }
  document.querySelector('[data-tab="se-cards"]').addEventListener("click", openDex);
  $("se-dex").addEventListener("input", drawDex);

  // On the shelf a card is small; it is held up in full when pointed at.
  function small(g, id, where, n, list, pos = "") {
    const c = g.cards[id];
    const ask = list.some((o) => isAsk(g, o));
    const ready = !g.ask && list.some((o) => o.id.startsWith("play:"));
    const on = peek && peek.at === where && peek.n === n;
    const tip = g.tip && list.some((o) => o.id === g.tip.id);
    return `<button type="button" class="se-mini ${c.alien ? "alien" : ""} ${ask ? "ask" : ""} ${ready ? "ready" : ""} ${on ? "on" : ""} ${tip ? "tip" : ""}" data-peek="${where}:${n}" ${styled(`--s:${STAR[c.sector]}${alienStyle(c)}${pos}`, `c${id}`, "deal")}>
      <span class="se-mini-head">${cardArt(c)}<span class="se-mini-top"><span class="se-corner">${rich(c.corner)}</span><span class="se-cost">${icon("cr")}${c.cost}</span></span>
      <b>${esc(c.name)}</b></span><span class="se-mini-text">${lines(c)}</span></button>`;
  }

  // What can be done with a card.
  function cardButtons(g, list, c) {
    return list
      .map((o) => {
        const k = o.id.split(":");
        const star = k[k.length - 1];
        const label =
          { play: `카드 사용 ${icon("cr")}${c.cost}`, corner: `버리고 ${rich(c.corner)} 받기`, prep: "준비해 두기", row: "이 카드 가져오기", inc: `수입으로 묻기 (${icon(c.income)})`, dis: "이 카드 버리기", tri: `버리고 ${rich(c.corner)} 3번`, di: `버리고 ${icon(c.income)} 받기`, day: "버리고 받기", sw: "이 카드와 바꾸기", open: "이 카드 가져오기" }[k[0]] ||
          `${k[1] === "tok" ? "📶 토큰으로 " : ""}📡 ${esc(g.book.stars[star].name)}에 신호`;
        return button(g, o, label, isAsk(g, o) || k[0] === "play" ? "gold" : "");
      })
      .join("");
  }

  function held(g, p) {
    if (!p) return null;
    if (p.at === "hand") return { id: p.n, list: at(g, HAND, p.n) };
    if (p.at === "open") return { id: g.aliens[p.n].open, list: [has(g, `open:${p.n}`)].filter(Boolean) };
    return { id: g.row[p.n], list: at(g, ROW, p.n) };
  }

  function renderPeek(g) {
    const box = $("se-peek");
    const show = peek || hover;
    const h = held(g, show);
    const spot = h && document.querySelector(`#view-seti .se-mini[data-peek="${show.at}:${show.n}"], #view-seti .se-open[data-peek="${show.at}:${show.n}"]`);
    if (!h || !g.cards[h.id] || !spot) {
      peek = hover = null;
      box.className = "se-peek hidden";
      return;
    }
    const c = g.cards[h.id];
    const why = peek && show.at === "hand" && g.isMyTurn && !g.ask && !g.main && c.cost > g.players[g.mySeat].cr ? `<p class="se-why">크레딧이 ${c.cost - g.players[g.mySeat].cr} 모자라 지금은 쓸 수 없어요.</p>` : "";
    box.innerHTML = card(g, h.id, peek ? `${why}<div class="se-card-do">${cardButtons(g, h.list, c)}</div>` : "");
    box.className = `se-peek ${peek ? "" : "glance"}`;
    // Over the shelf, level with its card.
    const [felt, r] = [box.parentElement.getBoundingClientRect(), spot.getBoundingClientRect()];
    box.style.left = `${Math.max(8, Math.min(felt.width - 332, r.left - felt.left + r.width / 2 - 160))}px`;
    if (show.at === "open") Object.assign(box.style, { top: "56px", bottom: "auto" });
    else Object.assign(box.style, { top: "auto", bottom: `${felt.bottom - $("se-shelf").getBoundingClientRect().top + 4}px` });
  }

  function renderCards(g) {
    const me = g.mySeat >= 0 ? g.players[g.mySeat] : null;
    const deck = g.ask && has(g, "deck");
    $("se-row").innerHTML = `<h3>공개된 카드</h3><div class="se-minis">${g.row
      .map((c, i) => (c < 0 ? `<div class="se-mini gap">빈칸</div>` : small(g, c, "row", i, at(g, ROW, i))))
      .join("")}<button type="button" class="se-mini back ${deck ? "ask" : ""}" ${deck ? `data-pick="deck"` : "disabled"}><span>덱<br/><b>${g.deck}</b>장</span></button></div>`;
    const hand = (me && me.hand) || [];
    $("se-hand").innerHTML = !me ? `<h3>관전 중</h3><p class="se-empty">손 카드는 본인에게만 보입니다.</p>` : `<h3>내 손 <small>${me.handCount}장${me.handCount > 4 ? " · 패스하면 4장까지 줄입니다" : ""}</small></h3><div class="se-fan" style="--n:${Math.max(1, hand.length - 1)}">${
      hand.map((c, i) => small(g, c, "hand", c, at(g, HAND, c), `;--i:${i}`)).join("") || `<p class="se-empty se-no-hand"><b>손패 없음</b><span>카드 구매나 보상으로 받을 수 있어요</span></p>`
    }</div>`;
  }

  // ==================== PLAYERS ====================
  function seats(g) {
    const few = ["cr", "en", "data", "tok", "exo"];
    return g.players
      .map((p) => {
        const on = g.active.includes(p.seat);
        const t = (k, n) => `<span class="se-t">${k}<b>${n}</b></span>`;
        const res = p.rival
          ? t("📈", g.rival.progress) + t("🔷", g.rival.data) + t(icon("pub"), p.pub)
          : few.filter((k) => p[k] || (k !== "tok" && k !== "exo")).map((k) => t(icon(k), p[k])).join("") + t(icon("pick"), p.handCount) + t(icon("pub"), p.pub) + `<span class="se-seat-more">${t("🔬", (p.techs || []).length)}${t("🎯", p.done)}</span>`;
        return `<button type="button" class="se-seat ${on ? "on" : ""} ${p.passed ? "passed" : ""} ${shown(g) === p.seat && (tab === "lab" || tab === "goal") ? "shown" : ""}" data-seat="${p.seat}" style="--c:${SEATS[p.seat]}" title="${esc(p.name)}의 연구소 보기"><span class="se-seat-in">
          <span class="se-seat-name">${g.start === p.seat ? `<i title="시작 플레이어">🚩</i>` : ""}${p.passed ? `<i title="패스함">🌙</i>` : ""}${esc(p.name)}${p.seat === g.mySeat ? " (나)" : ""}</span>
          <span class="se-seat-score">${p.score}<small>점</small></span>
          <span class="se-seat-res">${res}</span></span></button>`;
      })
      .join("");
  }
  const shown = (g) => (seat >= 0 && seat < g.players.length ? seat : Math.max(0, g.mySeat));

  const TABS = [["lab", "연구소"], ["planet", "행성"], ["star", "별"], ["tech", "기술"], ["alien", "외계종"], ["goal", "점수"]];
  function renderSide(g) {
    const lit = new Set(g.ask ? g.ask.opts.map((o) => placeOf(g, o.id)) : []);
    const now = shown(g);
    $("se-tabs").innerHTML = TABS.map(([k, t]) => `<button type="button" class="se-tab ${tab === k ? "on" : ""} ${lit.has(k) ? "lit" : ""}" data-tab-to="${k}">${k === "lab" && now !== g.mySeat ? `${esc(g.players[now].name)}` : t}</button>`).join("");
    const box = $("se-side");
    const top = box.dataset.tab === tab ? box.scrollTop : 0;
    box.innerHTML = `<div class="se-board b-${tab}">${{ lab, planet: planetTab, star: starTab, tech: techTab, alien: alienTab, goal: goalTab, pick: pickTab }[tab](g)}</div>`;
    fit();
    if (!$("se-hint").classList.contains("hidden")) showHint(document.elementFromPoint(...mouse));
    box.dataset.tab = tab;
    box.scrollTop = top;
    // What a question asks for should not hide below the edge.
    const first = box.querySelector(".se-can.ask, .se-look");
    if (first) {
      const [r, f] = [box.getBoundingClientRect(), first.getBoundingClientRect()];
      if (f.bottom > r.bottom || f.top < r.top) box.scrollTop += f.top - r.top - 8;
    }
  }

  // The words of data-hint, beside what the mouse rests on.
  let mouse = [0, 0];
  function showHint(at) {
    const box = $("se-hint");
    const el = at && at.closest && at.closest("#view-seti [data-hint]");
    if (!el) return void box.classList.add("hidden");
    // Its own words are enough: no second box from the browser.
    [el, ...el.querySelectorAll("[title]")].forEach((x) => x.removeAttribute("title"));
    box.innerHTML = el.dataset.hint;
    box.classList.remove("hidden");
    const r = el.getBoundingClientRect();
    const [w, h] = [box.offsetWidth, box.offsetHeight];
    const left = r.left - w - 8 > 8 ? r.left - w - 8 : r.right + w + 8 < innerWidth ? r.right + 8 : Math.max(8, Math.min(innerWidth - w - 8, r.left));
    const beside = left + w <= r.left || left >= r.right;
    const top = beside ? r.top + r.height / 2 - h / 2 : r.top - h - 8;
    Object.assign(box.style, { left: `${left}px`, top: `${Math.max(8, Math.min(innerHeight - h - 8, top))}px` });
  }

  // A board fills its frame. One with a lot to say gets smaller letters, and
  // scrolls only when these would be too small to read.
  function fit() {
    const box = $("se-side");
    const b = box && box.firstElementChild;
    if (!b) return;
    const long = () => [box, ...b.querySelectorAll(".se-memos")].some((e) => e.scrollHeight > e.clientHeight + 1);
    b.style.removeProperty("--fz");
    for (let z = 0.95; z > 0.6 && long() && parseFloat(getComputedStyle(b).fontSize) > 10.9; z -= 0.05) b.style.setProperty("--fz", z);
    if (long()) b.style.removeProperty("--fz"); // it scrolls anyway: then readable
  }

  function lab(g) {
    const p = g.players[shown(g)];
    if (p.rival) return rivalTab(g, p);
    const mine = p.seat === g.mySeat;
    const inc = ["cr", "en", "card", "pub", "data", "tok"].filter((k) => p.income[k]).map((k) => `<span class="se-t">${icon(k)}<b>${p.income[k]}</b></span>`).join(" ");
    const slots = [0, 1, 2, 3, 4, 5].map((i) => {
      const full = i < p.top;
      const top = mine && i === p.top ? has(g, "data:t") : null;
      const low = mine ? has(g, `data:b:${i}`) || has(g, `slot:${i}`) : null;
      const t = p.slots[i];
      const gift = { 1: rich("[pub]1"), 3: rich("[income]") }[i] || (t >= 0 ? rich("[vp]2") : "");
      return `<div class="se-col"><div ${pickAttr(g, top, `se-bit ${full ? "full" : ""}`)}>${full ? "🔷" : gift || "·"}</div>
        ${i === 1 || i === 3 ? `<div class="se-low none"></div>` : `<div ${pickAttr(g, low, `se-low ${t >= 0 ? "has" : ""} ${p.low[i] ? "full" : ""}`)}>${t < 0 ? "기술 칸" : p.low[i] ? "🔷" : rich(["[cr]1", "[en]1", "[card]1", "[pub]1"][t - 8])}</div>`}</div>`;
    }).join("");
    const memo = (title, body, cls = "", art = -1) => `<section class="se-memo ${cls}">${art >= 0 ? `<i class="se-memo-art" style="background-image:url(seti/card/${g.cards[art].no}.webp)"></i>` : ""}<h4>${title}</h4>${body}</section>`;
    const missions = (p.missions || []).map((m) => {
      const done = mine && has(g, `done:${m.card}`);
      const c = g.cards[m.card];
      const list = c.circles ? c.circles.map((x, i) => `<p class="se-mis ${(m.done || []).includes(i) ? "did" : ""}">${(m.done || []).includes(i) ? "◉" : "◯"} ${rich(x.on)} → ${rich(x.fx)}</p>`).join("") : "";
      return memo(`🎯 ${esc(c.name)}`, `${list}${c.cond ? `<p class="se-mis">${rich(c.cond)} → ${rich(c.reward)}</p>` : ""}${done ? button(g, done, "완료", "sm gold") : ""}`, m.ready ? "ready" : "", m.card);
    }).join("");
    const ag = p.agency >= 0 ? g.book.agencies[p.agency] : null;
    const racks = [0, 1, 2].map((k) => `<div class="k${k}"><b>${KIND[k]}</b>${[0, 1, 2, 3].map((i) => {
      const t = k * 4 + i;
      const lent = p.borrowed === t;
      return `<span class="${lent ? "on lent" : p.techs.includes(t) ? "on" : ""}" title="${esc(plain(g.book.techs[t].text))}${lent ? " (이번 차례만)" : ""}">${esc(g.book.techs[t].name)}</span>`;
    }).join("")}</div>`).join("");
    const left = `<div class="se-pc ${p.top === 6 ? "ready" : ""}"><header><i></i><b>컴퓨터</b><span>${p.top === 6 ? "데이터 6/6 · 분석할 수 있어요" : `데이터 ${p.top}/6 · 윗줄을 다 채우면 분석`}</span></header><div class="se-comp">${slots}</div></div>
      <div class="se-racks">${racks}</div><p class="se-inc"><b>📥 라운드마다 수입</b><span>${inc || "없음"}</span></p>`;
    const rows = [
      missions || memo("🎯 임무", `<p class="se-lead">진행 중인 임무가 없습니다.<br>임무가 있는 카드를 쓰면 여기에 놓여요.</p>`, "none"),
      ag && memo(`🏢 ${esc(ag.name)}`, `<img src="seti/agency/${p.agency + 1}.webp" alt=""><div class="se-agency">${agencyRows(ag)}<small>${[ag.once && (p.onceUsed ? "이번 라운드 능력을 썼습니다" : "라운드 능력을 쓸 수 있습니다"), (p.marks || []).some(Boolean) && `채운 칸 ${p.marks.filter(Boolean).length}`, p.prepared >= 0 && g.cards[p.prepared] && `준비: ${esc(g.cards[p.prepared].name)} (${p.preparedAt}점)`].filter(Boolean).join(" · ")}</small></div>`, "wide se-ag"),
      ...(p.ends || []).map((e) => memo(`🏁 ${esc(g.cards[e.card].name)}`, `<p>${rich(g.cards[e.card].end)} <em>지금 ${e.at}점</em></p>`, "end", e.card)),
      p.messages && memo("💫 기다리는 전언", p.messages.map((m) => `<p><b>${m.at}점</b> ${m.card >= 0 ? rich(g.cards[m.card].reward) : "빛의 전령의 전언"}</p>`).join("")),
      p.glyphs && memo("모은 문양", `<p>${p.glyphs.map((n, i) => (n ? `<span class="se-t">${icon(`gl-${GLYPH[i][0]}`)}<b>${n}</b></span>` : "")).filter(Boolean).join(" ") || "아직 없음"}</p>`),
      p.security && memo("🔒 거신의 봉인", `<p>${p.security.map((b, i) => `<span class="se-t">${icon(`trace-${TRACE[i]}`)}${b ? "풀림" : "그대로"}</span>`).join(" ")}</p>`),
      (p.exertCount > 0 || p.exertDown > 0) && memo(`📜 밀약 <small>대가 ${p.danger}${mine || g.finished ? "" : " + 비밀"}</small>`, `${(p.exert || []).map((t) => `<p>${rich(t)}</p>`).join("")}<p>맺은 밀약 ${p.exertDown}장, 손에 ${p.exertCount}장</p>`),
      (p.caps || []).length && memo("🧬 캡슐", `<p>${p.caps.map((c) => (c.item ? rich(c.item) : "아직 모르는 알")).join(", ")}</p>`),
    ];
    return `<div class="se-lab"><div class="se-lab-pc">${left}</div><div class="se-memos">${rows.filter(Boolean).join("")}</div></div>`;
  }

  // Left, one line for every planet, in signs only, to compare them; right, the
  // chosen one in words.
  function planetTab(g) {
    const list = g.book.planets.map((_, i) => i).filter((i) => i !== 2 && (i !== 8 || g.aliens.some((a) => a.key === "oumu")));
    const me = g.players[g.mySeat];
    const here = new Set(((me && me.probes) || []).map((c) => PKEYS.indexOf(g.space[c.r][c.s].k)));
    const m = /^planet:(\d+)$/.exec(seen);
    const now = m && list.includes(Number(m[1])) ? Number(m[1]) : list.find((i) => here.has(i)) ?? list[0];
    const own = (k, i) => g.players.flatMap((p) => Array(p[k][i] || 0).fill(p.seat));
    const signs = (text) => rich((text.match(/\[[a-z-]+\]\d*|×\d+/g) || []).join(" "));
    const rows = list.map((i) => {
      const pl = g.book.planets[i];
      const data = (pl.data || [])[g.firstLand[i]];
      return `<button type="button" class="se-pl-row ${i === now ? "on" : ""}" data-see="planet:${i}" title="${esc(pl.name)} 자세히">
        <img src="${Sky.portrait(PKEYS[i])}" alt=""/><b>${esc(PLANET[PKEYS[i]][0])}${here.has(i) ? `<i title="내 탐사선이 있음">🚀</i>` : ""}</b>
        <span>${signs(pl.orbit)}${g.firstOrbit[i] ? "" : `<em>+${signs(pl.first)}</em>`}<u>${marks(g, own("orbits", i))}</u></span>
        <span>${signs(pl.land)}${data ? `<em>+${rich(`[data]${data}`)}</em>` : ""}<u>${marks(g, own("lands", i))}</u></span></button>`;
    }).join("");
    return `<div class="se-pl"><div class="se-pl-list"><div class="se-pl-row head"><span></span><span></span><span>🛰️ 궤도</span><span>🛬 착륙</span></div>${rows}</div>${planetView(g, now, here.has(now), own)}</div>`;
  }

  function planetView(g, i, here, own) {
    const pl = g.book.planets[i];
    const items = (text) => `<ul>${text.split(" · ").map((t) => `<li>${rich(t)}</li>`).join("")}</ul>`;
    const who = (list) => (list.length ? `<p class="se-pl-who">${marks(g, list)}</p>` : "");
    const left = (pl.data || []).slice(g.firstLand[i]);
    const cost = g.landCost ? g.landCost[i] : g.firstOrbit[i] ? 2 : 3;
    const moons = g.book.moons.map((m, k) => ({ ...m, k })).filter((m) => m.planet === i);
    return `<div class="se-pl-view">
      <div class="se-pl-head"><img src="${Sky.portrait(PKEYS[i])}" alt=""/><b>${esc(pl.name)}</b>${here ? `<span>🚀 내 탐사선이 와 있어요</span>` : ""}</div>
      <div class="se-pl-two">
        <section><h5>🛰️ 궤도 <span>${rich("[cr]1 [en]1")}</span></h5>${items(pl.orbit)}${g.firstOrbit[i] ? "" : `<p class="se-pl-first">첫 번째면 ${rich(pl.first)} 더</p>`}${who(own("orbits", i))}</section>
        <section><h5>🛬 착륙 <span title="궤도선이 있는 행성은 1 쌉니다">${rich(`[en]${cost}`)}</span></h5>${items(pl.land)}${left.length ? `<p class="se-pl-first">다음 착륙 ${rich(`[data]${left[0]}`)} 더${left.length > 1 ? `, 그다음 ${left.slice(1).map((n) => rich(`[data]${n}`)).join(", ")}` : ""}</p>` : ""}${who(own("lands", i))}</section>
      </div>
      ${moons.length ? `<h5>🌑 위성 <small>‘위성 착륙’ 기술로 행성 대신</small></h5><div class="se-pl-moons">${moons.map((m) => `<div class="${g.moons[m.k] >= 0 ? "gone" : ""}"><b>${esc(m.name)}</b> ${g.moons[m.k] >= 0 ? dot(g.moons[m.k], nameOf(g, g.moons[m.k])) : rich(m.text)}</div>`).join("")}</div>` : ""}</div>`;
  }

  function starTab(g) {
    const list = g.sky.map((s) => s).concat(g.aliens.some((a) => a.key === "oumu") ? [8] : []);
    return `<p class="se-lead">칸이 다 차면 신호가 가장 많은 사람이 이깁니다(같으면 나중에 놓은 사람). 신호마다 ${rich("[data]1")}, 두 번째 칸은 ${rich("[vp]2")}.</p><div class="se-stars n${list.length}">${list.map((k) => {
      const b = g.book.stars[k];
      const t = g.tracks[k];
      const pips = Array.from({ length: b.size }, (_, i) => (i < t.marks.length ? `<i class="full" style="--c:${color(t.marks[i])}" title="${esc(nameOf(g, t.marks[i]))}"></i>` : `<i>${i === 1 ? "+2" : ""}</i>`)).join("");
      return `<div class="se-star-tile ${seen === `star:${k}` ? "se-look" : ""}" style="--s:${STAR[b.color] || "#a0785a"};background-image:linear-gradient(rgba(5,8,24,.25),rgba(5,8,24,.55) 45%,rgba(5,8,24,.9)),url(${starPic(g, k)})"><b><i class="se-star-dot"></i>${esc(b.name)}</b>
        <div class="se-pips">${pips}</div><p>🏆 ${rich(t.wins.length ? b.again : b.first)}${t.wins.length ? ` <span>승리 ${marks(g, t.wins)}</span>` : b.again !== b.first ? ` <span>다음부터 ${rich(b.again)}</span>` : ""}</p></div>`;
    }).join("")}</div>`;
  }

  function techTab(g) {
    return `<div class="se-techs">${[0, 1, 2].map((k) => `<b class="se-tech-kind k${k}">${KIND[k]}</b>${[0, 1, 2, 3].map((i) => {
      const t = k * 4 + i;
      const st = g.tech[t];
      const own = g.players.filter((p) => p.techs.includes(t)).map((p) => p.seat);
      return `<div ${pickAttr(g, has(g, `tk:${t}`), `se-tech k${k} ${st.left ? "" : "gone"}`)} data-sign="${["🚀", "🔭", "💻"][k]}"><b>${esc(g.book.techs[t].name)}<small title="처음 받는 보너스">${st.left ? `${rich(st.bonus)}${st.first ? rich(" [vp]2") : ""}` : "없음"}</small></b><p>${rich(g.book.techs[t].text)}</p><u>${marks(g, own)}</u></div>`;
    }).join("")}`).join("")}</div>`;
  }

  function alienTab(g) {
    // Both side by side where there is room; else one of them is a strip.
    const wanted = g.aliens.findIndex((a, i) => (g.tip && new RegExp(`^(tr|dec):${i}:`).test(g.tip.id)) || g.aliens.every((_, j) => (j === i) === allOpts(g).some((o) => o.id.startsWith(`tr:${j}:`))));
    const found = g.aliens.map((a) => a.found);
    const open = alienOn >= 0 ? alienOn : wanted >= 0 ? wanted : Math.max(0, found.lastIndexOf(true));
    return `<div class="se-aliens ${found.some(Boolean) ? "met" : ""}">${g.aliens.map((a, i) => alien(g, a, i, i !== open)).join("")}</div>`;
  }
  // What a thing on a board means, for the mouse that rests on it.
  const hint = (title, ...rows) => `data-hint="${esc(`<b>${title}</b>${rows.filter(Boolean).map((x) => `<p>${x}</p>`).join("")}`)}"`;
  const words = (t) => rich(t).replace(/<span class="se-t">(<i class="se-i[^"]*" title="([^"]*)">.*?<\/i>)/g, (_, i, name) => `<span class="se-t">${i}&nbsp;${name}&nbsp;`);
  const HOW = ["별 구역에서 신호 싸움을 이기면 얻습니다.", "행성에 착륙하면 얻습니다.", "컴퓨터 윗줄을 다 채워 데이터를 분석하면 얻습니다."];
  function alien(g, a, i, fold) {
    const tell = (c, slot) => {
      const name = TRACE_NAME[c];
      const who = (list) => list.map((s) => `${dot(s)}${esc(nameOf(g, s))}`).join(", ");
      if (slot === "d") {
        if (a.disc[c] !== -1) return [`${name} 발견 칸`, `${who([a.disc[c]])}: 이 색 흔적을 가장 먼저 찾았습니다.`];
        return [`${name} 발견 칸`, `이 색 흔적을 가장 먼저 놓는 사람이 받습니다: ${words(a.reward)}`, `${name}은 ${HOW[c]}`, "세 색이 다 차면 정체가 드러나고, 찾은 사람은 외계종 카드를 받습니다."];
      }
      if (slot === "o") return ["과잉 칸", `다른 칸 대신 놓고 ${words("[vp]3")}을 받습니다. 몇 번이든 놓을 수 있어요.`, a.over[c].length ? `놓은 사람: ${who(a.over[c])}` : ""];
      const s = a.spaces[c][slot];
      return [`${name} 칸`,
        s.marks.length ? `놓은 사람: ${who(s.marks)}` : "",
        s.text ? `${name}을 여기에 놓으면: ${words(s.text)}` : "",
        s.data ? `놓을 때 데이터 ${s.data}개를 냅니다.` : s.exo ? `놓을 때 유물 ${s.exo}개를 냅니다.` : "",
        s.glyph ? "여기 있는 문양 토큰도 가져갑니다." : "",
        s.danger ? `🩸 대가 ${s.danger}: 끝날 때 대가의 합이 가장 큰 사람은 점수의 10%를 잃습니다.` : "",
        s.level ? `🔓 봉인을 ${s.level}개 이상 푼 사람만 놓을 수 있습니다.` : "",
        s.repeat ? "∞ 몇 번이든, 누구나 놓을 수 있습니다." : s.marks.length ? "이미 찬 칸이라 더 놓을 수 없습니다." : "먼저 놓는 한 사람만 차지합니다."];
    };
    const spot = (c, slot, body, cls = "") => {
      const o = has(g, `tr:${i}:${TRACE[c]}:${slot}`) || (slot !== "d" && slot !== "o" ? has(g, `am:${c}:${slot}`) : null);
      return `<div ${hint(...tell(c, slot), o ? "누르면 여기에 놓습니다." : "")} ${pickAttr(g, o, `se-space ${TRACE[c]} ${cls}`)}>${body}</div>`;
    };
    const over = (c) => spot(c, "o", `<small>과잉 ${rich("[vp]3")}</small> ${marks(g, a.over[c])}`, "over") + (has(g, `tr:${i}:${TRACE[c]}:b`) ? button(g, has(g, `tr:${i}:${TRACE[c]}:b`), "🔓 봉인 풀기", "sm gold") : "");
    const disc = (c) => spot(c, "d", a.disc[c] === -1 ? rich(a.reward) : dot(a.disc[c], nameOf(g, a.disc[c]), "lg"), "disc");
    const n = a.disc.filter((d) => d !== -1).length;
    const lamps = `<span class="se-lamps" title="찾은 흔적 ${n}/3">${[0, 1, 2].map((c) => `<i class="${TRACE[c]} ${a.disc[c] !== -1 ? "on" : ""}"></i>`).join("")}</span>`;
    const pic = a.found ? Alien.portrait(a.key) : Alien.unknown();
    const strip = `<button type="button" class="se-al-strip ${allOpts(g).some((o) => o.id.startsWith(`tr:${i}:`)) ? "lit" : ""}" data-alien-to="${i}" style="background-image:linear-gradient(rgba(5,8,24,.35),rgba(5,8,24,.8)),url(${pic})"><b>${a.found ? esc(a.name) : `외계종 ${i + 1}`}</b>${a.found ? "" : lamps}<small>펼치기</small></button>`;
    if (!a.found)
      return `<div class="se-alien unknown ${fold ? "fold" : ""}">${strip}<div class="se-al-body"><img src="${pic}" alt=""><div class="se-al-title"><h4>외계종 ${i + 1}</h4><b>흔적 <em>${n}</em> / 3</b></div>
        <div class="se-cols">${[0, 1, 2].map((c) => `<div>${spot(c, "d", `<b>${TRACE_NAME[c]}</b><span>${a.disc[c] === -1 ? rich(a.reward) : `${dot(a.disc[c], nameOf(g, a.disc[c]), "lg")} 찾음`}</span>`, `disc ${a.disc[c] === -1 ? "" : "lit"}`)}${over(c)}</div>`).join("")}</div><p class="se-lead">세 색의 흔적이 모두 차면 정체가 드러나요.</p></div></div>`;
    // The colour of the column says the rest.
    const short = (t) => t.replace(/ · /g, " ").replace(/\S+ 구역 핵 보상/, "핵").replace("작은 유산", "유산");
    // Places that only open when an egg hatches are shown as one.
    const shut = (c, s, k) => !s.text && !s.marks.length && !s.glyph && !s.repeat && !has(g, `tr:${i}:${TRACE[c]}:${k}`) && !has(g, `am:${c}:${k}`);
    const eggs = (c) => { const m = a.spaces[c].filter((s, k) => shut(c, s, k)).length; return m ? `<div class="se-space ${TRACE[c]} over" ${hint("알에서 열리는 칸", "캡슐로 가져온 알이 부화하면 새 칸이 됩니다.")}>🥚 ×${m}</div>` : ""; };
    const cols = [0, 1, 2].map((c) => `<div>${eggs(c)}${a.spaces[c]
      .map((s, k) => {
        if (shut(c, s, k)) return "";
        const pay = s.data ? rich(`[data]${s.data}→ `) : s.exo ? rich(`[exo]${s.exo}→ `) : "";
        const more = `${s.glyph ? icon(`gl-${GLYPH[s.glyph - 1][0]}`) : ""}${s.danger ? `<small title="치를 대가">🩸${s.danger}</small>` : ""}${s.level ? `<small title="푼 봉인 수">🔓${s.level}</small>` : ""}${s.repeat ? `<small title="몇 번이든">∞</small>` : ""}`;
        return spot(c, k, `${s.repeat || !s.marks.length ? `${pay}${rich(short(s.text))} ${more}` : ""}${marks(g, s.marks)}`);
      })
      .reverse()
      .join("")}${disc(c)}${over(c)}</div>`);
    const x = a.extra || {};
    const info = [
      x.anomalies && x.anomalies.map((n) => `<p ${hint(`${TRACE_NAME[n.color]} 균열 · ${esc(g.book.stars[g.sky[n.sector]].name)} 구역`, `공전으로 지구가 이 구역에 들어오면 보상을 줍니다: ${words(n.text)}`, n.holder >= 0 ? `지금 받을 사람: ${dot(n.holder)}${esc(nameOf(g, n.holder))}` : "아직 받을 사람이 없습니다.", `${TRACE_NAME[n.color]} 줄에서 가장 높은 칸을 차지한 사람이 받습니다.`, x.next === n.color ? "지구가 다음에 닿을 균열입니다." : "")} class="se-line ${x.next === n.color ? "next" : ""}">${icon(`trace-${TRACE[n.color]}`)} ${esc(g.book.stars[g.sky[n.sector]].name)} ${rich(n.text)} ${n.holder >= 0 ? `→ ${dot(n.holder, nameOf(g, n.holder))}` : ""}${x.next === n.color ? " <em>다음</em>" : ""}</p>`).join(""),
      x.pool && `<p ${hint("숨은 알", "외계종 카드로 알을 캡슐에 싣고 지구(또는 화성)로 데려오면 부화해서 보상을 줍니다.")}>숨은 알: 목성 ${x.pool[0]}개, 토성 ${x.pool[1]}개</p>`,
      x.messages && `<p ${hint("남은 전언", "전언을 받으면 지금 점수보다 15점 뒤에 놓이고, 그 점수에 닿으면 보상을 받습니다.")}>남은 전언: ${x.messages.map(rich).join(" / ") || "없음"}</p>`,
      x.exertAt && `<p ${hint("밀약", "이 점수를 넘을 때 밀약을 하나 더 맺습니다. 조건을 채우면 끝날 때 점수를 얻지만 대가도 쌓입니다.")}>밀약을 더 맺는 점수: ${x.exertAt.join("점, ")}점</p>`,
      x.slots && `<div class="se-decoder">${x.slots.map((c, k) => { const o = has(g, `dec:${k}`); return `<div ${hint("해독판", c >= 0 ? `이 문양 토큰은 이 보상으로 바꿀 수 있습니다: ${words(g.book.decoder[k])}` : `아직 빈칸입니다. 처음 나온 문양을 여기 놓으면 그 문양의 보상이 정해집니다: ${words(g.book.decoder[k])}`)} ${pickAttr(g, o, "se-dec")}>${c >= 0 ? icon(`gl-${GLYPH[c][0]}`) : "빈칸"}<span>${rich(g.book.decoder[k])}</span></div>`; }).join("")}</div>`,
      x.organelles && `<div class="se-organ">${[0, 1, 2].map((c) => `<span ${hint(`${TRACE_NAME[c].split(" ")[0]} 구역의 핵`, `${TRACE_NAME[c]}을 놓는 사람이 이 보상을 모두 받습니다.`, "받은 핵은 한 칸씩 옆으로 흘러갑니다.")} class="${TRACE[c]}">${icon(`org-${TRACE[c]}`)} ${x.organelles.map((p, k) => (x.sections[p] === c ? rich(g.book.organ[k]) : "")).filter(Boolean).join(" ") || "비어 있음"}</span>`).join("")}</div>`,
      x.explore && `<p ${hint("다음 유산", `작은 유산: ${words(x.explore[0])}`, `큰 유산: ${words(x.explore[1])}`, "칸에 놓으면 작은 것을, 봉인을 풀면 큰 것을 받습니다.")}>🗝️ 다음 유산: 작은 것 ${rich(x.explore[0])} · 큰 것 ${rich(x.explore[1])}</p>`,
    ].filter(Boolean).join("");
    return `<div class="se-alien found ${fold ? "fold" : ""}" style="${Alien.css(a.key)}">${strip}<div class="se-al-body"><img src="${pic}" alt=""><div class="se-al-face"><h4>${esc(a.name)}</h4><small>${Alien.LOOK[a.key][0]}</small><div class="se-al-info"><p class="se-lead">${esc(a.hint)}</p>${info}</div>
      ${a.open >= 0 ? `<button type="button" class="se-open" data-peek="open:${i}">🎴 공개 카드: <b>${esc(g.cards[a.open].name)}</b> <small>덱 ${a.deck}장</small></button>` : ""}</div><div class="se-cols">${cols.join("")}</div></div></div>`;
  }

  function goalTab(g) {
    const p = g.players[shown(g)];
    const gold = g.gold.map((t, i) => {
      const cells = t.pts.map((v, k) => {
        const who = g.players.filter((q) => q.gold[i] === k).map((q) => q.seat);
        return `<span class="se-gold-cell ${k === Math.min(2, t.taken) ? "now" : ""}">${v}${marks(g, who)}</span>`;
      }).join("");
      return `<div ${pickAttr(g, has(g, `gold:${i}`), "se-gold")}><b>${esc(t.name)}<small>${esc(p.name)} ${p.goldNow[i]}세트${p.gold[i] >= 0 ? ` = ${p.goldNow[i] * t.pts[p.gold[i]]}점` : ""}</small></b><p>${rich(t.text)}</p><div>${cells}</div></div>`;
    }).join("");
    const neutral = g.neutral[0] || g.neutral[1] ? ` <span ${hint("중립 마커", "누군가 이 점수에 닿으면 중립 마커가 외계종의 빈 발견 칸을 채웁니다.")}>⚪ 중립: 20점 ${g.neutral[0]}개, 30점 ${g.neutral[1]}개</span>` : "";
    const duo = g.rival && g.rival.objectives;
    return `<div class="se-goalboard ${duo ? "duo" : ""}"><section><h4>🏅 금색 타일 <small ${hint("금색 타일", "25점, 50점, 70점을 넘을 때마다 하나를 골라 가장 왼쪽 빈칸을 차지합니다.", "끝날 때 세트마다 그 칸의 점수를 받습니다.")}>25·50·70점마다 하나씩</small><small>${neutral}</small></h4><div class="se-golds">${gold}</div></section>${duo ? objectives(g) : ""}</div>`;
  }
  const LEVEL = ["", "I", "II", "III", "장기"];
  const objectives = (g) => (g.rival.objectives ? `<section><h4 ${hint("목표", "라운드가 끝날 때 라운드 수만큼 완료한 목표를 냅니다. 모자라면 라이벌이 강해집니다.", "끝까지 남은 목표마다 라이벌이 5점을 얻습니다.")}>🎯 목표 <small>완료 ${g.rival.done}개 · 더미 ${g.rival.stack}개</small></h4><div class="se-goals n${g.rival.objectives.length}">${g.rival.objectives.map((o) => `<div class="se-goal"><b>${LEVEL[o.level]}</b><div>${o.tasks.map((t) => `<span class="${t.done ? "did" : ""}">${t.done ? "☑" : "☐"} ${rich(t.text)}</span>`).join("")}</div></div>`).join("")}</div></section>` : "");

  function rivalTab(g, p) {
    const r = g.rival;
    return `<div class="se-goalboard duo"><section><h4>🛰️ 라이벌 연구소 <small>난이도 ${r.level}</small></h4>
      <div class="se-track">${Array.from({ length: 12 }, (_, i) => `<span class="${i + 1 === r.progress ? "on" : ""}" title="진보 ${i + 1}">${["💻", "🔭", "🚀"][Math.floor(i / 4)]}</span>`).join("")}</div>
      <p class="se-lead">진보 마커가 한 바퀴를 돌 때마다 상급 행동 카드를 얻습니다. 칸의 그림은 먼저 노리는 기술입니다.</p>
      <p>컴퓨터 데이터 ${r.data}개 (6개면 분석) · 쓸 수 있는 기술 탐사선 ${r.tech[0]}, 망원경 ${r.tech[1]}, 컴퓨터 ${r.tech[2]}</p>
      <p>행동 카드: 남은 ${r.deck}장, 쓴 ${r.used}장${p.exo ? ` · 유물 ${p.exo}` : ""}</p>
      ${r.card ? `<h4>마지막 행동 카드</h4><ol class="se-rcard">${r.card.map((t) => `<li>${rich(t)}</li>`).join("")}</ol>` : ""}</section>${objectives(g)}</div>`;
  }

  // ==================== EVENTS ====================
  document.addEventListener("DOMContentLoaded", () => {
    const view = $("view-seti");
    const press = (e) => {
      const g = lastRoom && lastRoom.game;
      if (!g) return false;
      const hit = (attr) => { const el = e.target.closest(`[data-${attr}]`); return el && !el.disabled ? el.getAttribute(`data-${attr}`) : null; };
      const board = (to) => {
        tab = to;
        renderSide(g);
        $("se-seats").innerHTML = seats(g);
        renderDock(g);
      };
      let v;
      if ((v = hit("pick")) !== null) return choose(v), true;
      if ((v = hit("alien-to")) !== null) {
        alienOn = Number(v);
        renderSide(g);
        return true;
      }
      if ((v = hit("peek")) !== null) {
        const [where, n] = v.split(":");
        peek = peek && peek.at === where && peek.n === Number(n) ? null : { at: where, n: Number(n) };
        hover = null;
        renderCards(g);
        renderPeek(g);
        return true;
      }
      if ((v = hit("flyer")) !== null) {
        flyer = flyer === Number(v) ? null : Number(v);
        renderMap(g);
        renderDock(g);
        return true;
      }
      if ((v = hit("act")) !== null) return act(g, v), true;
      if ((v = hit("see")) !== null) return (seen = v), board(v.split(":")[0]), true;
      if ((v = hit("seat")) !== null) return (seat = Number(v)), board(tab === "goal" ? "goal" : "lab"), true;
      if ((v = hit("tab-to")) !== null) {
        if (v === "lab") seat = -1;
        seen = "";
        return board(v), true;
      }
      return false;
    };
    // A tile of the dock: one option is taken at once, several are listed.
    function act(g, k) {
      if (k === "back") {
        if (menu) menu = null;
        else aside = false;
      } else if (k === "aside") aside = true;
      else if (k === "move") {
        const can = [...new Set(actOpts(g, "move").map((o) => Number(o.id.split(":")[1])))];
        const i = can.indexOf(flyer);
        flyer = i + 1 < can.length ? can[i + 1] : null;
        renderMap(g);
      } else {
        const list = actOpts(g, k);
        // Ending the round, or a power one has not read, is worth a second look.
        if (list.length === 1 && !["play", "power", "pass"].includes(k)) return choose(list[0].id);
        menu = k;
        flyer = null;
        renderMap(g);
      }
      renderDock(g);
    }
    const lower = () => {
      if (!peek || !lastRoom || !lastRoom.game) return;
      peek = null;
      renderCards(lastRoom.game);
      renderPeek(lastRoom.game);
    };
    document.addEventListener("click", (e) => { if (peek && !e.target.closest("[data-peek], #se-peek")) lower(); });
    // With a mouse, pointing at a card is enough to read it.
    // With a finger it opens on a touch and goes with the next one.
    view.addEventListener("pointerover", (e) => {
      mouse = [e.clientX, e.clientY];
      showHint(e.target);
    });
    view.addEventListener("pointerleave", (e) => { if (e.pointerType === "mouse") showHint(null); });
    if (matchMedia("(hover: hover)").matches) {
      view.addEventListener("mouseover", (e) => {
        const g = lastRoom && lastRoom.game;
        if (!g || peek) return;
        const el = e.target.closest("[data-peek]");
        const [where, n] = el ? el.dataset.peek.split(":") : [];
        if (!el && !hover) return;
        hover = el && !el.classList.contains("se-btn") ? { at: where, n: Number(n) } : null;
        renderPeek(g);
      });
      view.addEventListener("mouseleave", () => {
        if (!hover || !lastRoom || !lastRoom.game) return;
        hover = null;
        renderPeek(lastRoom.game);
      });
    }
    view.addEventListener("click", press);

    // How the solar system looks: the choice stays in this browser.
    const back = $("se-deep");
    const paintBack = () => { if (Sky.isHigh() && back.offsetParent) Sky.backdrop(back); };
    const look = () => {
      const on = Sky.isHigh();
      view.classList.toggle("se-high", on);
      const b = $("btn-se-look");
      b.innerHTML = `${on ? "✨" : "▫️"}<span> ${on ? "고사양" : "기본"}</span>`;
      b.setAttribute("aria-pressed", String(on));
      b.title = on ? "고사양 그래픽 사용 중. 느리면 눌러서 기본 화면으로 바꾸세요." : "기본 화면 사용 중. 누르면 고사양 그래픽으로 바꿉니다.";
      paintBack();
    };
    Sky.start(() => {
      Sky.setHigh(false);
      look();
      W().showToast("기기가 느려져 기본 화면으로 바꿨어요. 위의 버튼으로 되돌릴 수 있습니다.", "info");
    });
    $("btn-se-look").addEventListener("click", () => {
      Sky.setHigh(!Sky.isHigh(), true);
      look();
    });
    if (window.ResizeObserver) new ResizeObserver(paintBack).observe(back.parentElement);
    look();
    view.addEventListener("keydown", (e) => {
      // Spots that are not buttons still work from the keyboard.
      if ((e.key === "Enter" || e.key === " ") && e.target.getAttribute("role") === "button" && press(e)) {
        e.preventDefault();
        e.stopPropagation();
      }
    });
    document.addEventListener("keydown", (e) => {
      const g = lastRoom && lastRoom.game;
      if (e.key === "Escape" && g && !view.classList.contains("hidden") && !document.querySelector(".modal:not(.hidden)")) {
        lower();
        if (menu) act(g, "back");
        return;
      }
      if (e.key !== "Enter" || !g || !g.isMyTurn || view.classList.contains("hidden") || W().isConfirmOpen()) return;
      if (e.target.closest("input, textarea, button, [role=button]") || document.querySelector(".modal:not(.hidden)")) return;
      if (has(g, "end")) choose("end");
    });
  });

  function reset() {
    lastRoom = null;
    sentSeq = -1;
    tab = "lab";
    seat = -1;
    flyer = null;
    asked = "";
    menu = null;
    aside = false;
    peek = null;
    hover = null;
    seen = "";
    turnSeq = -1;
    alienOn = -1;
  }

  // ==================== LOBBY ====================
  const OPTIONS = [
    { key: "cards", title: "확장 카드 42장", desc: "우주 기관 확장의 카드를 덱에 섞습니다" },
    { key: "species", title: "확장 외계종 3종", desc: "별의 서기관, 살아 있는 성운, 봉인의 거신이 숨어 있을 수 있습니다" },
    { key: "agencies", title: "우주 기관", desc: "저마다 능력이 다른 기관과 빠른 시작 카드를 골라, 2라운드부터 네 라운드만 합니다" },
    { key: "neutral", title: "중립 빠른 시작", desc: "1~2명이 우주 기관으로 할 때, 중립 말이 몇 자리를 먼저 차지합니다" },
  ];
  const LEVELS = ["처음 해 보기: 목표 없음", "보통: 목표 10개", "어려움: 목표 12개", "아주 어려움: 목표 15개", "극한: 목표 17개"];

  function renderLobby(room) {
    const wrap = $("lobby-seti-options");
    if (!wrap) return;
    const show = room.gameId === "seti";
    wrap.classList.toggle("hidden", !show);
    if (!show) return;
    const isHost = room.hostId === room.myId;
    const opts = { cards: true, species: true, agencies: false, neutral: false, level: 2, ...(room.gameOptions || {}) };
    const dis = isHost ? "" : "disabled";
    const alone = room.players.length === 1;
    wrap.innerHTML = `
      <div class="tabula-lobby-head"><strong>🔭 세티 프로젝트 설정</strong>
        <span class="tabula-balance">${opts.agencies ? "네 라운드" : "다섯 라운드"}</span></div>
      <div class="rb-toggles">${OPTIONS.map((o) => {
        const off = o.key === "neutral" && (!opts.agencies || room.players.length > 2);
        return `<label class="${off ? "se-off" : ""}"><input type="checkbox" data-se-opt="${o.key}" ${opts[o.key] ? "checked" : ""} ${dis || (off ? "disabled" : "")} /><span><b>${o.title}</b> — ${o.desc}</span></label>`;
      }).join("")}</div>
      ${alone ? `<label class="se-level"><b>라이벌 난이도</b><select data-se-level ${dis}>${LEVELS.map((t, i) => `<option value="${i + 1}" ${opts.level === i + 1 ? "selected" : ""}>${i + 1} · ${t}</option>`).join("")}</select></label>
        <p class="se-lobby-note">혼자 시작하면 라이벌 연구소와 겨룹니다.</p>` : ""}`;
    if (!isHost) return;
    const send = () => W().send({ type: "update_settings", gameOptions: opts });
    wrap.querySelectorAll("[data-se-opt]").forEach((box) =>
      box.addEventListener("change", () => {
        opts[box.dataset.seOpt] = box.checked;
        send();
      })
    );
    const level = wrap.querySelector("[data-se-level]");
    if (level)
      level.addEventListener("change", () => {
        opts.level = Number(level.value);
        send();
      });
  }

  // ==================== TUTORIAL ====================
  function openTutorial() {
    const G = window.Guide;
    const { yes, no, say, btn } = G;
    const t = (s) => `<span class="se-gd">${rich(s)}</span>`;
    // A strip of space: every step is one space of the solar system.
    const strip = (cells, at, o = {}) =>
      `<div class="se-gd-strip">${cells
        .map((c, i) => {
          const body = `<span>${c}</span>${i === at ? `<i style="--c:${SEATS[1]}">▲</i>` : ""}`;
          return o.go && !o.off && i !== at ? `<button type="button" data-gd="go" data-arg="${i}">${body}</button>` : `<div class="${i === at ? "on" : ""}">${body}</div>`;
        })
        .join("")}</div>`;
    const track = (list) => `<div class="se-gd-track">${list.map((s) => `<i style="--c:${s === null ? "transparent" : color(s)}"></i>`).join("")}</div>`;
    G.open({
      title: "🎓 세티 프로젝트 튜토리얼",
      sub: "‘세티: 외계의 지성체를 찾아서’에서 영감을 받은 팬메이드 게임 (공식 아님)",
      steps: [
        {
          h: "외계 생명체를 찾는 연구소",
          d: "탐사선을 보내고, 별을 스캔하고, 데이터를 분석해 **생명체의 흔적**을 찾습니다. 다섯 라운드가 끝났을 때 **점수가 가장 높은 연구소**가 이겨요.",
          v: () => G.row(t("[launch] 탐사선"), G.arrow(), t("[trace-yellow] 노랑 흔적")) + G.row(t("[scan] 망원경"), G.arrow(), t("[trace-red] 분홍 흔적")) + G.row(t("[data] 데이터"), G.arrow(), t("[trace-blue] 파랑 흔적")),
        },
        {
          h: "차례에는 주요 행동 하나",
          d: "내 차례에는 **주요 행동을 하나** 하고, **보조 행동은 몇 번이든** 할 수 있습니다. 다음 중 보조 행동은 무엇일까요?",
          play: {
            init: () => ({}),
            view: (s, done) => G.row(btn("who", "launch", t("[launch] 탐사선 발사"), "", done), btn("who", "move", t("[en]1로 탐사선 이동"), done ? "on" : "", done), btn("who", "scan", t("[scan] 별 스캔"), "", done)),
            act(s, what, k) {
              if (k !== "move") return no("그건 **주요 행동**이에요. 차례마다 하나만 할 수 있습니다.");
              return yes("에너지 1개로 한 칸 이동하기는 보조 행동입니다. 데이터 놓기, 카드 귀퉁이 쓰기, 자원 교환도 보조 행동이라 주요 행동 앞뒤 어디서나 할 수 있어요.");
            },
            solve: [["who", "move"]],
          },
        },
        {
          h: "탐사선으로 금성까지",
          d: "탐사선은 지구에서 출발해 한 칸씩 움직입니다. **행성(지구 제외)이나 혜성에 닿으면 명성**을 얻어요. 옆 칸을 눌러 금성까지 가 보세요.",
          play: {
            init: () => ({ at: 0 }),
            view: (s, done) => strip(["🌍 지구", "☄️ 혜성", "빈 우주", "🟡 금성"], s.at, { go: true, off: done }) + G.row(t(`[en]${3 - s.at}`), t(`[pub]${(s.at >= 1 ? 1 : 0) + (s.at >= 3 ? 1 : 0)}`)),
            act(s, what, i) {
              if (Number(i) !== s.at + 1) return no("한 번에 **옆 칸**으로만 갈 수 있어요. 금성 쪽으로 한 칸씩 가 봅시다.");
              s.at++;
              if (s.at === 1) return say("혜성을 지나며 명성 1을 얻었어요. 계속 가 보세요.");
              if (s.at === 2) return say("빈 우주에서는 얻는 것이 없습니다. 한 칸 더!");
              return yes("금성 도착! 명성을 또 얻었어요. 소행성 칸은 **떠날 때 이동력이 하나 더** 듭니다.");
            },
            solve: [["go", 1], ["go", 2], ["go", 3]],
          },
        },
        {
          h: "궤도선일까, 착륙일까?",
          d: "행성에 닿은 탐사선은 궤도선이나 착륙선이 됩니다. **생명체의 흔적**을 얻으려면 어느 쪽일까요?",
          play: {
            init: () => ({}),
            view: (s, done) => G.row(btn("do", "orbit", t("[orbit] 궤도 탐사 [cr]1 [en]1 → [vp]6 [income]"), "", done), btn("do", "land", t("[land] 착륙 [en]3 → [vp]5 [trace-yellow]"), done ? "on" : "", done)),
            act(s, what, k) {
              if (k === "orbit") return no("궤도선은 점수와 **수입 증가**를 줍니다. 좋은 행동이지만 흔적은 주지 않아요.");
              return yes("착륙하면 노랑 흔적을 얻습니다. 누군가의 **궤도선이 이미 있으면** 착륙 비용이 에너지 1만큼 싸져요.");
            },
            solve: [["do", "land"]],
          },
        },
        {
          h: "별의 신호를 모으기",
          d: "스캔하면 지구가 있는 구역과, 공개된 카드 한 장의 색 구역에 신호를 놓습니다. 칸이 다 차면 **신호가 가장 많은 사람**이 이겨요. 이 별은 누가 이길까요?",
          play: {
            init: () => ({}),
            view: (s, done) => track([0, 1, 1, 0, 1]) + G.row(btn("who", 0, "빨강 2개", "", done), btn("who", 1, "파랑 3개", done ? "on" : "", done)),
            act(s, what, i) {
              if (i !== "1") return no("빨강은 2개, 파랑은 3개예요.");
              return yes("파랑이 이겨 분홍 흔적을 얻습니다. **개수가 같으면 마지막에 놓은 사람**이 이겨요. 신호를 놓을 때마다 데이터도 1개씩 얻습니다.");
            },
            solve: [["who", 1]],
          },
        },
        {
          h: "데이터를 채워 분석하기",
          d: "모은 데이터는 컴퓨터 윗줄에 왼쪽부터 놓습니다. **여섯 칸을 다 채우면** 분석해서 파랑 흔적을 얻어요. 데이터를 놓아 보세요.",
          play: {
            init: () => ({ n: 4 }),
            view: (s, done) => `<div class="se-comp">${[0, 1, 2, 3, 4, 5].map((i) => `<div class="se-col"><div class="se-bit ${i < s.n ? "full" : ""}">${i < s.n ? "🔷" : "·"}</div></div>`).join("")}</div>` + G.row(s.n < 6 ? btn("put", "", "🔷 데이터 놓기", "gold", done) : btn("run", "", t("[en]1로 분석하기"), "gold", done)),
            act(s, what) {
              if (what === "put") {
                s.n++;
                return say(s.n < 6 ? "한 칸 남았어요." : "다 찼습니다! 이제 분석할 수 있어요.");
              }
              s.n = 0;
              return yes("파랑 흔적을 얻고 컴퓨터가 비었습니다. 컴퓨터 기술을 달면 아랫칸에도 데이터를 놓아 자원을 더 받아요.");
            },
            solve: [["put"], ["put"], ["run"]],
          },
        },
        {
          h: "카드 한 장, 세 가지 쓰임",
          d: "카드는 비용을 내고 **사용**하거나, 버려서 **귀퉁이 효과**를 받거나, **수입**으로 묻습니다. 크레딧이 하나도 없는데 데이터가 필요해요. 이 카드를 어떻게 할까요?",
          play: {
            init: () => ({}),
            view: (s, done) => G.row(t("[cr]0"), G.chip("내 크레딧")) + G.row(btn("use", "play", t("[cr]3 사용"), "", done), btn("use", "corner", t("버리기 → [data]1"), done ? "on" : "", done), btn("use", "income", t("수입 → [en]1"), "", done)),
            act(s, what, k) {
              if (k === "play") return no("사용은 **주요 행동**이고 비용이 듭니다. 지금은 크레딧 3이 모자라요.");
              if (k === "income") return no("수입으로는 아무 때나 묻지 못해요. 궤도 탐사처럼 **‘수입 증가’를 받았을 때** 묻고, 그 뒤로 라운드마다 자원을 더 받습니다.");
              return yes("버리기는 보조 행동이라 비용 없이 데이터를 얻습니다. 사용한 카드에 **임무**가 있으면 내 앞에 남고, 조건을 채우면 보상을 받아요.");
            },
            solve: [["use", "corner"]],
          },
        },
        {
          h: "기술을 개발하면 태양계가 돈다",
          d: "명성 6으로 **기술**을 개발하면 늘 쓰는 능력이 생깁니다. 그때마다 태양계 원판이 한 칸 **공전**해요. 원판 위에 있던 내 탐사선은 어떻게 될까요?",
          play: {
            init: () => ({ on: false }),
            view: (s, done) => strip(s.on ? ["빈 우주", "🟡 금성", "빈 우주", "☄️ 혜성"] : ["🟡 금성", "빈 우주", "☄️ 혜성", "빈 우주"], s.on ? 1 : 0) + G.row(btn("turn", "stay", "제자리에 남는다", "", done), btn("turn", "ride", "금성과 함께 돈다", done ? "on" : "", done)),
            act(s, what, k) {
              if (k === "stay") return no("탐사선은 원판 위에 놓여 있어요. 원판이 돌면 그 위의 것도 같이 움직입니다.");
              s.on = true;
              return yes("원판에 실려 함께 돌았어요. 공전하면 행성까지의 거리도, 스캔할 **지구의 구역**도 바뀌니 순서를 잘 골라 보세요.");
            },
            solve: [["turn", "ride"]],
          },
        },
        {
          h: "외계종 발견!",
          d: "한 외계종에서 **세 색의 흔적이 모두** 나오면 정체가 드러나고 새 규칙과 카드가 열립니다. 찾아낸 사람들은 외계종 카드를 받아요. 게임마다 두 종이 숨어 있습니다.",
          v: () => G.row(t("[trace-red]"), t("[trace-yellow]"), t("[trace-blue]"), G.arrow(), G.chip("👽 외계종 공개", "gold")) + `<div class="se-gd-aliens">${Object.keys(Alien.LOOK).map((k) => `<img src="${Alien.portrait(k, true)}" alt="" style="${Alien.css(k)}">`).join("")}</div>` + G.cap("규칙은 ‘외계종’ 탭과 게임 설명에서 볼 수 있어요."),
        },
        {
          h: "패스하고 다음 라운드로",
          d: "할 것이 없으면 **패스**합니다. 그 라운드에는 더 할 수 없고, 손 카드는 4장까지만 남아요. 모두 패스하면 **수입**을 받고 다음 라운드가 됩니다. 점수가 **25, 50, 70점**을 넘으면 금색 타일을 하나씩 골라 두세요.",
          v: () => G.row(G.chip("🌙 패스"), G.arrow(), G.chip("라운드 종료 카드 1장 고르기")) + G.row(G.chip("모두 패스"), G.arrow(), t("[income] 수입 받기")) + G.row(G.chip("🏅 금색 타일", "gold"), G.arrow(), G.chip("끝날 때 추가 점수")),
        },
        {
          h: "이제 준비 끝!",
          d: "행동은 **늘 같은 자리의 칸**에 있습니다. 못 하는 행동은 흐려지고 **모자란 것**이 적혀요. 처음이라면 우주 기관을 끄고, 혼자서는 라이벌 난이도 1로 시작해 보세요.",
          v: () => G.row(G.chip("카드를 누르면 설명과 할 수 있는 일")) + G.row(G.chip("탐사선이나 ‘이동’을 누르고, 빛나는 칸으로")) + G.row(G.chip("행성과 별을 누르면 보상")) + G.row(G.chip("느린 기기는 위의 ‘고사양’을 눌러 기본 화면으로")),
        },
      ],
    });
  }

  window.GameRegistry.register({
    id: "seti",
    // Lobby badge: a dish listening to a star (original art).
    icon: `<rect width="40" height="40" rx="10" fill="#101a3a"/>
      <circle cx="29" cy="10" r="2.6" fill="#ffd84d"/><path d="M24 15a7 7 0 0 1 3-9M34 5a7 7 0 0 1-1 11" fill="none" stroke="#7fd0ff" stroke-width="1.6" stroke-linecap="round"/>
      <path d="M8 13a13 13 0 0 0 18 18z" fill="#e8eef8"/><path d="M8 13 26 31" stroke="#9fb0cc" stroke-width="2" stroke-linecap="round"/>
      <path d="M17 22 24 15" stroke="#e8eef8" stroke-width="2" stroke-linecap="round"/><circle cx="24" cy="15" r="1.8" fill="#ff7d6b"/>
      <path d="M14 28 11 35h11l-4-5" fill="#7d8fb0"/>`,
    view: "seti",
    prefix: "se",
    render,
    renderLobby,
    reset,
    // The news line has tokens such as [pub]2, which become icons here.
    handleEvent: (ev) => {
      if (ev.kind !== "info" || !ev.text) return false;
      $("se-event-bar").innerHTML = rich(ev.text.replace(/^[—\s]+|[—\s]+$/g, ""));
      return true;
    },
    rulesModal: "modal-rules-seti",
    openTutorial,
    seatColors: SEATS,
    brief: {
      lines: [
        "내 차례마다 **주요 행동을 하나** 하고, 보조 행동은 몇 번이든 합니다.",
        "착륙, 별 구역 승리, 데이터 분석으로 **세 가지 색의 흔적**을 찾으면 숨은 외계종이 드러납니다.",
        "마지막 라운드 뒤 금색 타일과 종료 카드까지 더해 **점수가 가장 높은 연구소**가 이깁니다.",
      ],
      pic: () => {
        const G = window.Guide;
        const t = (s) => `<span class="se-gd">${rich(s)}</span>`;
        return G.row(t("[launch]"), G.arrow(), t("[land]"), G.arrow(), t("[trace-yellow]"), G.chip("착륙하면 노랑 흔적", "good")) + G.row(t("[trace-red] [trace-yellow] [trace-blue]"), G.arrow(), G.chip("👽 외계종 발견", "gold"));
      },
    },
    options: { defaultMaxPlayers: 4 },
  });
})();
