// The owner's page: visitors, matches and the state of the server.
(function () {
  const KEY = "wbg_stats_key";
  const $ = (id) => document.getElementById(id);
  const num = (n) => Math.round(n).toLocaleString("ko-KR");
  const kst = (sec, opts) => new Date(sec * 1000).toLocaleString("ko-KR", { timeZone: "Asia/Seoul", ...opts });
  let last = null;
  let range = 30;

  // The key may come in the link, after #, which browsers never send anywhere.
  if (location.hash.length > 1) {
    localStorage.setItem(KEY, decodeURIComponent(location.hash.slice(1)));
    history.replaceState(null, "", location.pathname);
  }

  function gate(msg) {
    $("main").hidden = true;
    $("gate").hidden = false;
    if (msg) $("gate-msg").textContent = msg;
  }
  $("gate-form").addEventListener("submit", (e) => {
    e.preventDefault();
    localStorage.setItem(KEY, $("gate-key").value.trim());
    load();
  });

  async function load() {
    const key = localStorage.getItem(KEY);
    if (!key) return gate();
    let res;
    try {
      res = await fetch("api/usage", { headers: { Authorization: `Bearer ${key}` }, cache: "no-store" });
    } catch {
      if (last) $("fresh").textContent = "서버에 닿지 않아요. 다시 시도하는 중";
      else gate("서버에 닿지 않습니다. 잠시 뒤 다시 열어 주세요.");
      return;
    }
    if (res.status === 401) {
      localStorage.removeItem(KEY);
      return gate("열쇠가 맞지 않습니다.");
    }
    if (res.status === 403) return gate("안전한 주소(https)로 열어야 볼 수 있습니다.");
    if (res.status === 404) return gate("서버에 열쇠(STATS_KEY)가 설정되지 않았습니다.");
    if (!res.ok) return gate(`서버 오류입니다 (${res.status}).`);
    last = await res.json();
    $("gate").hidden = true;
    $("main").hidden = false;
    draw();
  }

  // ==================== DRAWING ====================
  const el = (tag, props = {}, ...kids) => {
    const x = Object.assign(document.createElement(tag), props);
    x.append(...kids);
    return x;
  };
  const svg = (tag, attrs = {}, ...kids) => {
    const x = document.createElementNS("http://www.w3.org/2000/svg", tag);
    Object.entries(attrs).forEach(([k, v]) => x.setAttribute(k, v));
    x.append(...kids);
    return x;
  };

  function showTip(title, rows, x, y) {
    const tip = $("tip");
    tip.replaceChildren(
      el("div", { textContent: title }),
      ...rows.map(([value, name, color]) => {
        const key = el("i");
        key.style.background = color;
        return el("div", {}, key, el("b", { textContent: value }), name);
      })
    );
    tip.hidden = false;
    const box = tip.getBoundingClientRect();
    tip.style.left = `${Math.max(6, Math.min(innerWidth - box.width - 6, x - box.width / 2))}px`;
    tip.style.top = `${y - box.height - 12 < 6 ? y + 18 : y - box.height - 12}px`;
  }
  const hideTip = () => ($("tip").hidden = true);

  // A round top for the axis, and its steps.
  function scale(most, whole) {
    const raw = Math.max(most, whole ? 4 : 1) / 4;
    const p = 10 ** Math.floor(Math.log10(raw));
    const step = [1, 2, 2.5, 5, 10].map((k) => k * p).find((s) => s >= raw && (!whole || Number.isInteger(s)));
    return { step, top: step * Math.ceil(Math.max(most, 1e-9) / step) };
  }

  const L = 40;
  const T = 16;
  const B = 24;
  function frame(box, most, whole = true) {
    const w = box.clientWidth;
    const h = box.clientHeight;
    const s = scale(most, whole);
    const y = (v) => T + (h - T - B) * (1 - v / s.top);
    const root = svg("svg", { viewBox: `0 0 ${w} ${h}` });
    for (let v = 0; v <= s.top + s.step / 2; v += s.step) {
      root.append(svg("line", { class: "grid", x1: L, x2: w, y1: y(v), y2: y(v) }), Object.assign(svg("text", { x: L - 8, y: y(v) + 4, "text-anchor": "end" }), { textContent: num(v) }));
    }
    box.replaceChildren(root);
    return { root, w, h, y };
  }
  const label = (root, x, y, text, anchor = "middle") => root.append(Object.assign(svg("text", { x, y, "text-anchor": anchor }), { textContent: text }));

  // Columns: rows of { name, title, parts: [[value, name, color]] }.
  function columns(id, rows) {
    const total = (r) => r.parts.reduce((n, p) => n + p[0], 0);
    const box = $(id);
    const most = Math.max(...rows.map(total));
    const { root, w, h, y } = frame(box, most);
    const band = (w - L) / rows.length;
    const thick = Math.min(24, Math.max(2, band - Math.max(2, band * 0.3)));
    const every = Math.ceil(46 / band);
    const best = rows.findIndex((r) => total(r) === most);
    rows.forEach((r, i) => {
      const x = L + band * i;
      const g = svg("g", { class: "band" });
      const hit = svg("rect", { class: "hit", x, y: T - 8, width: band, height: h - T - B + 8, tabindex: 0, role: "img", "aria-label": `${r.title}: ${r.parts.map((p) => `${p[1]} ${p[0]}`).join(", ")}` });
      g.append(hit);
      let from = 0;
      const shown = r.parts.filter((p) => p[0] > 0);
      shown.forEach(([v, , color], k) => {
        const end = k === shown.length - 1;
        const y1 = y(from) - (k ? 2 : 0);
        const y2 = Math.min(y(from + v), y1 - 1);
        const c = end ? Math.min(4, thick / 2, y1 - y2) : 0;
        const x1 = x + (band - thick) / 2;
        g.append(svg("path", { d: `M${x1},${y1}V${y2 + c}q0,${-c} ${c},${-c}h${thick - 2 * c}q${c},0 ${c},${c}V${y1}Z`, style: `fill:${color}`, "pointer-events": "none" }));
        from += v;
      });
      if (i === best && most > 0) label(g, x + band / 2, y(most) - 5, num(most));
      if ((rows.length - 1 - i) % every === 0) label(g, x + band / 2, h - 6, r.name);
      const tip = () => {
        const b = hit.getBoundingClientRect();
        showTip(r.title, r.parts.map((p) => [num(p[0]), p[1], p[2]]), b.left + b.width / 2, b.top + 20);
      };
      hit.addEventListener("pointerenter", tip);
      hit.addEventListener("focus", tip);
      hit.addEventListener("pointerleave", hideTip);
      hit.addEventListener("blur", hideTip);
      root.append(g);
    });
  }

  function line(id, points, unit, whole) {
    const box = $(id);
    if (points.length < 2) {
      box.replaceChildren(el("div", { className: "none", textContent: "5분마다 기록합니다. 조금 뒤부터 보여요." }));
      return;
    }
    const { root, w, h, y } = frame(box, Math.max(...points.map((p) => p.v)), whole);
    const t0 = points[0].at;
    const t1 = points[points.length - 1].at;
    const x = (at) => L + 4 + ((w - L - 12) * (at - t0)) / (t1 - t0);
    const hour = (at) => kst(at, { hour: "2-digit", minute: "2-digit", hour12: false });
    const d = points.map((p, i) => `${i ? "L" : "M"}${x(p.at).toFixed(1)},${y(p.v).toFixed(1)}`).join("");
    const end = points[points.length - 1];
    root.append(
      svg("path", { d: `${d}L${x(t1)},${y(0)}L${x(t0)},${y(0)}Z`, style: "fill:var(--s1);opacity:.1" }),
      svg("path", { d, style: "fill:none;stroke:var(--s1);stroke-width:2;stroke-linejoin:round;stroke-linecap:round" }),
      svg("circle", { cx: x(t1), cy: y(end.v), r: 4, style: "fill:var(--s1);stroke:var(--surface);stroke-width:2" })
    );
    label(root, x(t0), h - 6, hour(t0), "start");
    label(root, x(t1), h - 6, hour(t1), "end");
    const cross = svg("line", { y1: T, y2: h - B, style: "stroke:var(--soft);stroke-width:1", visibility: "hidden" });
    const area = svg("rect", { x: L, y: 0, width: w - L, height: h, fill: "transparent" });
    area.addEventListener("pointermove", (e) => {
      const px = e.clientX - box.getBoundingClientRect().left;
      const p = points.reduce((a, b) => (Math.abs(x(b.at) - px) < Math.abs(x(a.at) - px) ? b : a));
      cross.setAttribute("x1", x(p.at));
      cross.setAttribute("x2", x(p.at));
      cross.setAttribute("visibility", "visible");
      const b = box.getBoundingClientRect();
      showTip(hour(p.at), [[whole ? num(p.v) : p.v.toFixed(1), unit, "var(--s1)"]], b.left + x(p.at), b.top + y(p.v));
    });
    area.addEventListener("pointerleave", () => {
      cross.setAttribute("visibility", "hidden");
      hideTip();
    });
    root.append(cross, area);
  }

  const tiles = (id, list) =>
    $(id).replaceChildren(...list.map(([name, value, unit, note]) => el("div", { className: "card tile" }, el("span", { className: "soft", textContent: name }), el("b", {}, value, el("small", { textContent: unit })), el("span", { className: "soft", textContent: note }))));

  function table(id, head, rows) {
    $(id).replaceChildren(
      el("thead", {}, el("tr", {}, ...head.map((x) => el("th", { textContent: x })))),
      el("tbody", {}, ...rows.map((r) => el("tr", {}, ...r.map((x) => (x instanceof Node ? x : el("td", { textContent: x }))))))
    );
  }

  const span = (sec) => (sec < 3600 ? [num(sec / 60), "분"] : sec < 86400 * 2 ? [(sec / 3600).toFixed(1), "시간"] : [num(sec / 86400), "일"]);
  const add = (list, f) => list.reduce((n, x) => n + f(x), 0);
  const games = (d) => Object.values(d.games);
  const mean = (t) => (t.n ? t.sumMs / t.n : 0);
  const ms = (x) => (x >= 100 ? num(x) : x.toFixed(x < 1 ? 2 : 1));

  // Every date up to today, also those on which nobody came.
  function allDays(days) {
    const have = new Map(days.map((d) => [d.date, d]));
    const out = [];
    const end = new Date(`${days[days.length - 1].date}T00:00Z`);
    for (let t = new Date(`${days[0].date}T00:00Z`); t <= end; t.setUTCDate(t.getUTCDate() + 1)) {
      const date = t.toISOString().slice(0, 10);
      out.push(have.get(date) || { date, visitors: 0, new: 0, players: 0, peak: 0, games: {}, requests: { n: 0, sumMs: 0, maxMs: 0 }, bots: { n: 0, sumMs: 0, maxMs: 0 }, errors: 0 });
    }
    return out;
  }

  function draw() {
    if (!last) return;
    hideTip();
    const u = last.usage;
    const all = allDays(u.days);
    const today = all[all.length - 1];
    const count = (days, k) => add(days, (d) => add(games(d), (c) => c[k]));
    $("since").textContent = `${kst(u.since, { dateStyle: "long" })}부터 셌어요`;
    $("fresh").textContent = `${new Date().toLocaleTimeString("ko-KR")} 기준 · 30초마다 새로 고침`;

    const playing = last.rooms.filter((r) => r.status === "playing").length;
    tiles("top", [
      ["총 접속자", num(u.visitors), "명", `오늘 ${num(today.visitors)}명 (처음 온 사람 ${num(today.new)}명)`],
      ["게임해 본 사람", num(u.players), "명", `오늘 ${num(today.players)}명`],
      ["끝까지 한 판", num(count(all, "finished")), "판", `시작한 판 ${num(count(all, "started"))} · 오늘 ${num(count([today], "finished"))}`],
      ["논 시간", ...span(count(all, "seconds")), "끝까지 한 판의 길이 합계"],
      ["지금 접속", num(u.online), "창", `방 ${last.rooms.length}개 · 진행 중 ${playing}판`],
      ["최고 동시 접속", num(u.peak), "창", u.peakAt ? kst(u.peakAt, { month: "long", day: "numeric", hour: "numeric", minute: "2-digit" }) : ""],
    ]);

    $("no-rooms").hidden = last.rooms.length > 0;
    $("t-rooms").hidden = !last.rooms.length;
    table(
      "t-rooms",
      ["게임", "상태", "방장", "사람", "봇", "관전", "방 코드", ""],
      last.rooms.map((r) => [
        r.gameName,
        { lobby: "대기 중", playing: "게임 중", finished: "게임 끝" }[r.status],
        r.hostName,
        num(r.players - r.bots),
        num(r.bots),
        num(r.spectators),
        r.code,
        el("td", {}, el("a", { href: `./?peek=${r.code}`, target: "_blank", rel: "noopener", textContent: "몰래 관전" })),
      ])
    );

    document.querySelectorAll(".ranges button").forEach((b) => b.setAttribute("aria-pressed", String(Number(b.dataset.days) === range)));
    const days = range ? all.slice(-range) : all;
    const short = (d) => `${Number(d.date.slice(5, 7))}/${Number(d.date.slice(8))}`;
    columns("c-visitors", days.map((d) => ({ name: short(d), title: d.date, parts: [[d.visitors, "명", "var(--s1)"]] })));
    columns(
      "c-games",
      days.map((d) => {
        const alone = count([d], "alone");
        return { name: short(d), title: d.date, parts: [[count([d], "finished") - alone, "여럿이", "var(--s1)"], [alone, "혼자·봇과", "var(--s2)"]] };
      })
    );

    const per = Object.keys(last.names)
      .map((id) => ({ name: last.names[id], c: ["started", "finished", "alone", "seconds", "togetherSeconds", "togetherTimed"].map((k) => add(days, (d) => (d.games[id] ? d.games[id][k] : 0))) }))
      .sort((a, b) => b.c[1] - a.c[1] || b.c[0] - a.c[0]);
    const most = Math.max(1, ...per.map((p) => p.c[1]));
    table(
      "t-games",
      ["게임", "끝까지 한 판", "여럿이", "혼자·봇과", "시작한 판", "한 판 평균", "여럿이 평균"],
      per.map(({ name, c: [started, finished, alone, seconds, together, timed] }) => {
        const bar = el("i");
        bar.style.width = `${(finished / most) * 75}%`;
        return [name, el("td", { className: "bar" }, el("div", {}, bar, num(finished))), num(finished - alone), num(alone), num(started), finished ? `${(seconds / finished / 60).toFixed(1)}분` : "–", timed ? `${(together / timed / 60).toFixed(1)}분 (${num(timed)}판)` : "–"];
      })
    );
    const cards = Object.entries((u.cards || {})["yacht-mayhem"] || {}).sort(([, a], [, b]) => b.picked - a.picked || b.seen - a.seen);
    $("cards").hidden = !cards.length;
    const share = (n, of) => (of ? `${num((100 * n) / of)}%` : "–");
    table(
      "t-cards",
      ["증강", "나온 횟수", "고른 횟수", "고른 비율", "고르고 1등", "1등 비율"],
      cards.map(([name, c]) => [name, num(c.seen), num(c.picked), share(c.picked, c.seen), num(c.won), share(c.won, c.picked)])
    );
    table(
      "t-days",
      ["날짜", "접속자", "처음 온 사람", "게임한 사람", "시작한 판", "끝까지 한 판", "최고 동시 접속", "요청", "요청 평균", "봇이 둔 수", "봇 평균"],
      days.slice().reverse().map((d) => [d.date, num(d.visitors), num(d.new), num(d.players), num(count([d], "started")), num(count([d], "finished")), num(d.peak), num(d.requests.n), `${ms(mean(d.requests))}ms`, num(d.bots.n), `${ms(mean(d.bots))}ms`])
    );

    columns("c-hours", u.hours.map((n, h) => ({ name: `${h}시`, title: `${h}시-${h + 1}시`, parts: [[n, "판", "var(--s1)"]] })));

    const s = u.server;
    tiles("server", [
      ["켜진 시간", ...span(s.upSeconds), `센 뒤로 ${num(s.starts)}번 켜짐 · ${last.version}`],
      ["CPU 부하 (1분 평균)", s.load.toFixed(2), "", `코어 ${s.cpus}개 · 코어 수를 넘으면 밀리는 것`],
      ["서버 메모리", num(s.usedMB), "MB", s.totalMB ? `전체 ${num(s.totalMB)}MB의 ${num((100 * s.usedMB) / s.totalMB)}%` : "이 컴퓨터에서는 알 수 없음"],
      ["게임 서버 메모리", num(s.memMB || s.heapMB), "MB", `200MB를 넘으면 다시 켜짐 · 작업 ${num(s.goroutines)}개`],
      ["오늘 처리한 요청", num(today.requests.n), "건", `평균 ${ms(mean(today.requests))}ms · 최대 ${ms(today.requests.maxMs)}ms`],
      ["오늘 봇이 둔 수", num(today.bots.n), "수", `평균 ${ms(mean(today.bots))}ms · 최대 ${ms(today.bots.maxMs)}ms · 오류 ${num(today.errors)}`],
    ]);
    const recent = u.samples.filter((p) => p.at > Date.now() / 1000 - 86400);
    line("c-online", recent.map((p) => ({ at: p.at, v: p.online })), "창", true);
    line("c-cpu", recent.map((p) => ({ at: p.at, v: p.cpu })), "%", false);
  }

  document.querySelectorAll(".ranges button").forEach((b) =>
    b.addEventListener("click", () => {
      range = Number(b.dataset.days);
      draw();
    })
  );
  let timer = 0;
  addEventListener("resize", () => {
    clearTimeout(timer);
    timer = setTimeout(draw, 150);
  });
  setInterval(() => !document.hidden && !$("main").hidden && load(), 30000);
  load();
})();
