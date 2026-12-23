// 런던 상회 (london): the map, the tiles and the drawings. Shared by the table
// (london.js) and the tutorial (london-tutorial.js).
//
// Places, spaces, roads and tiles must match internal/game/london/data.go;
// web_test.go there compares the two. Only the positions on the map are ours.
(function () {
  const { esc } = window.WBGUtil;

  const [COTTON, BRASS, POTTERY, COAL, IRON, BREWERY] = [0, 1, 2, 3, 4, 5];
  const KINDS = [
    { key: "cotton", name: "방직소", goods: "면직물", color: "#5f87b5" },
    { key: "brass", name: "공장", goods: "공산품", color: "#c08a1e" },
    { key: "pottery", name: "가마", goods: "도자기", color: "#5c9a86" },
    { key: "coal", name: "석탄장", goods: "석탄", color: "#4a4744" },
    { key: "iron", name: "제철소", goods: "철", color: "#c2602f" },
    { key: "brewery", name: "양조장", goods: "맥주", color: "#8a5a3a" },
  ];

  // [level, count, money, coal, iron, beer, points, income, road points, cubes, flag]
  // flag: B = boat era only, R = rail era only, F = cannot be developed away.
  const PILES = [
    [[1, 3, 12, 0, 0, 1, 5, 5, 1, 0, "B"], [2, 2, 14, 1, 0, 1, 5, 4, 2, 0, ""], [3, 3, 16, 1, 1, 1, 9, 3, 1, 0, ""], [4, 3, 18, 1, 1, 1, 12, 2, 1, 0, ""]],
    [[1, 1, 8, 1, 0, 1, 3, 5, 2, 0, "B"], [2, 2, 10, 0, 1, 1, 5, 1, 1, 0, ""], [3, 1, 12, 2, 0, 0, 4, 4, 0, 0, ""], [4, 1, 8, 0, 1, 1, 3, 6, 1, 0, ""], [5, 2, 16, 1, 0, 2, 8, 2, 2, 0, ""], [6, 1, 20, 0, 0, 1, 7, 6, 1, 0, ""], [7, 1, 16, 1, 1, 0, 9, 4, 0, 0, ""], [8, 2, 20, 0, 2, 1, 11, 1, 1, 0, ""]],
    [[1, 1, 17, 0, 1, 1, 10, 5, 1, 0, "F"], [2, 1, 0, 1, 0, 1, 1, 1, 1, 0, ""], [3, 1, 22, 2, 0, 2, 11, 5, 1, 0, "F"], [4, 1, 0, 1, 0, 1, 1, 1, 1, 0, ""], [5, 1, 24, 2, 0, 2, 20, 5, 1, 0, "R"]],
    [[1, 1, 5, 0, 0, 0, 1, 4, 2, 2, "B"], [2, 2, 7, 0, 0, 0, 2, 7, 1, 3, ""], [3, 2, 8, 0, 1, 0, 3, 6, 1, 4, ""], [4, 2, 10, 0, 1, 0, 4, 5, 1, 5, ""]],
    [[1, 1, 5, 1, 0, 0, 3, 3, 1, 4, "B"], [2, 1, 7, 1, 0, 0, 5, 3, 1, 4, ""], [3, 1, 9, 1, 0, 0, 7, 2, 1, 5, ""], [4, 1, 12, 1, 0, 0, 9, 1, 1, 6, ""]],
    [[1, 2, 5, 0, 1, 0, 4, 4, 2, 0, "B"], [2, 2, 7, 0, 1, 0, 5, 5, 2, 0, ""], [3, 2, 9, 0, 1, 0, 7, 5, 2, 0, ""], [4, 1, 9, 0, 1, 0, 10, 5, 2, 0, "R"]],
  ];
  const MAT = PILES.map((pile) =>
    pile.flatMap(([level, count, money, coal, iron, beer, vp, income, link, cubes, flag]) =>
      Array.from({ length: count }, () => ({ level, money, coal, iron, beer, vp, income, link, cubes, boat: flag === "B", rail: flag === "R", fixed: flag === "F" }))
    )
  );
  const tileOf = (kind, level) => MAT[kind].find((s) => s.level === level);

  const REGIONS = {
    south: { name: "남부", color: "#2f7466" },
    outer: { name: "남동부", color: "#3f5f94" },
    river: { name: "강변", color: "#9c4433" },
    north: { name: "북동부", color: "#94691a" },
    west: { name: "중심·서부", color: "#694885" },
    inn: { name: "외곽 양조장", color: "#5f4c38" },
    port: { name: "거래소", color: "#24303c" },
  };

  // key, name, region, x, y, spaces
  const NODES = [
    ["clapham", "클래펌", "south", 205, 968, [[COTTON, BRASS], [COAL], [POTTERY]]],
    ["lambeth", "램버스", "south", 335, 822, [[COTTON, BREWERY], [COTTON, BRASS], [IRON]]],
    ["camberwell", "캠버웰", "outer", 488, 978, [[COTTON, BRASS], [COTTON, COAL]]],
    ["lewisham", "루이셤", "outer", 722, 978, [[COTTON, BRASS], [POTTERY, IRON], [BRASS]]],
    ["deptford", "뎁퍼드", "outer", 812, 846, [[COTTON, BREWERY], [BRASS, COAL]]],
    ["peckham", "페컴", "outer", 590, 872, [[BRASS, BREWERY], [COTTON, BREWERY]]],
    ["greenwich", "그리니치", "river", 893, 712, [[BRASS, BREWERY], [POTTERY]]],
    ["bermondsey", "버몬지", "river", 650, 744, [[BRASS, COAL], [BREWERY]]],
    ["limehouse", "라임하우스", "river", 756, 612, [[BRASS, COAL], [COAL]]],
    ["southwark", "서더크", "river", 452, 700, [[COTTON, COAL], [COTTON, COAL]]],
    ["whitechapel", "화이트채플", "river", 585, 536, [[IRON, BRASS], [BRASS, BREWERY]]],
    ["bow", "보우", "north", 776, 446, [[BRASS], [BRASS, COAL]]],
    ["stratford", "스트랫퍼드", "north", 878, 270, [[IRON, BREWERY], [IRON], [COAL]]],
    ["shoreditch", "쇼디치", "north", 640, 352, [[COAL], [IRON]]],
    ["hackney", "해크니", "north", 652, 205, [[COTTON, COAL], [COTTON]]],
    ["islington", "이즐링턴", "north", 408, 160, [[COTTON], [COTTON]]],
    ["city", "시티", "west", 372, 392, [[COTTON, BRASS], [BRASS], [IRON], [BRASS]]],
    ["kensington", "켄싱턴", "west", 142, 590, [[POTTERY], [BRASS, COAL], [IRON, BRASS]]],
    ["westminster", "웨스트민스터", "west", 336, 594, [[BRASS, BREWERY], [COTTON, COAL]]],
    ["marylebone", "메릴본", "west", 172, 262, [[BRASS, COAL], [IRON]]],
    ["poplar", "포플러 양조장", "inn", 912, 560, [[BREWERY]]],
    ["hoxton", "혹스턴 양조장", "inn", 522, 262, [[BREWERY]]],
    ["tottenham", "토트넘", "port", 640, 62, []],
    ["camden", "캠던", "port", 150, 82, []],
    ["paddington", "패딩턴", "port", 92, 428, []],
    ["woolwich", "울리치", "port", 916, 962, []],
    ["battersea", "배터시", "port", 104, 772, []],
  ].map(([key, name, region, x, y, slots], id) => ({ id, key, name, region, x, y, slots }));
  const FIRST_PORT = 22;
  const node = (key) => NODES.findIndex((n) => n.key === key);

  // What a port pays to whoever drinks its jar, and from how many players it
  // has buyers.
  const PORTS = {
    tottenham: { spaces: 1, from: 2, gift: "4점", kind: "vp" },
    camden: { spaces: 2, from: 2, gift: "개량 1개", kind: "develop" },
    paddington: { spaces: 2, from: 2, gift: "수입 +2칸", kind: "income" },
    woolwich: { spaces: 2, from: 3, gift: "£5", kind: "money" },
    battersea: { spaces: 2, from: 4, gift: "3점", kind: "vp" },
  };

  // ends, boat, rail, bend of the line
  const ROADS = [
    ["clapham lambeth", 1, 1, 14], ["clapham camberwell", 0, 1, 14], ["city kensington", 1, 1, 18], ["city shoreditch", 1, 1, -10],
    ["city westminster", 0, 1, 8], ["city paddington", 1, 1, 14], ["city marylebone", 0, 1, -12], ["city southwark", 1, 1, -18],
    ["city whitechapel", 1, 1, -14], ["city islington", 1, 1, 10], ["bermondsey limehouse", 0, 1, 10], ["bermondsey lambeth", 1, 1, -22],
    ["bermondsey deptford", 1, 1, 12], ["bermondsey southwark", 1, 1, -12], ["bermondsey whitechapel", 1, 0, 10], ["limehouse greenwich", 1, 1, -10],
    ["limehouse poplar", 1, 1, 8], ["limehouse whitechapel", 1, 1, 10], ["limehouse bow", 1, 1, -8], ["stratford hackney", 1, 1, 16],
    ["stratford tottenham", 1, 1, -34], ["stratford bow", 1, 1, 12], ["kensington westminster", 0, 1, -12], ["lambeth battersea", 1, 1, 12],
    ["lambeth peckham", 0, 1, -12], ["shoreditch hackney", 1, 1, -8], ["shoreditch bow", 1, 1, -10], ["camden marylebone", 1, 1, 10],
    ["camden islington", 1, 1, 18], ["hackney islington hoxton", 1, 1, 0], ["camberwell lewisham", 1, 1, 12], ["westminster southwark", 1, 1, -8],
    ["marylebone paddington", 1, 1, 10], ["greenwich deptford", 1, 1, -10], ["lewisham deptford", 1, 1, 10], ["lewisham woolwich", 1, 1, 10],
    ["deptford peckham", 0, 1, 10], ["southwark whitechapel", 0, 1, 8], ["whitechapel bow", 1, 1, -10],
  ].map(([ends, boat, rail, bend], id) => ({ id, ends: ends.split(" ").map(node), boat: !!boat, rail: !!rail, bend }));

  // Building spaces in the server's order.
  const S = 46; // side of a space
  const GAP = 3;
  const SLOTS = [];
  NODES.forEach((n) => {
    n.first = SLOTS.length;
    const cols = n.slots.length === 4 ? 2 : n.slots.length;
    const rows = Math.ceil(n.slots.length / Math.max(1, cols));
    n.w = cols * S + (cols - 1) * GAP;
    n.h = rows * S + (rows - 1) * GAP;
    n.slots.forEach((kinds, i) =>
      SLOTS.push({
        node: n.id,
        kinds,
        x: n.x - n.w / 2 + (i % cols) * (S + GAP),
        y: n.y - n.h / 2 + 8 + Math.floor(i / cols) * (S + GAP),
      })
    );
  });

  // ---------- cards ----------
  const CARD = { iron: 20, coal: 21, pottery: 22, brewery: 23, goods: 24, anyTown: 25, anyKind: 26 };
  const CARD_KINDS = { 20: [IRON], 21: [COAL], 22: [POTTERY], 23: [BREWERY], 24: [COTTON, BRASS], 26: [0, 1, 2, 3, 4, 5] };
  const isWild = (c) => c >= CARD.anyTown;
  const cardName = (c) => (c < 20 ? NODES[c].name : c === CARD.anyTown ? "어느 동네든" : c === CARD.anyKind ? "어느 건물이든" : CARD_KINDS[c].map((k) => KINDS[k].name).join("·"));

  // ---------- drawings ----------
  // Original line art, 32×32.
  const ART = {
    "ld-cotton": `<path d="M5 12.500 22 6.500l6 3.500v12L11 28.500 5 24z" fill="#e9f0f8" stroke="#34506f" stroke-width="1.600" stroke-linejoin="round"/>
      <path d="M11 16.500 28 10M11 16.500v12M11 16.500 5 12.500" fill="none" stroke="#34506f" stroke-width="1.400"/><ellipse cx="8" cy="20" rx="2.200" ry="4" transform="rotate(-8 8 20)" fill="#b9cde4" stroke="#34506f" stroke-width="1.200"/>
      <path d="M14 19.500l10-3.700M14 23.500l10-3.700" stroke="#7f9fc4" stroke-width="1.500"/>`,
    "ld-brass": `<ellipse cx="16" cy="28" rx="12" ry="2" fill="#000" opacity=".25"/><path d="M4 13.500h24V27H4z" fill="#c99552" stroke="#4d2f12" stroke-width="1.600" stroke-linejoin="round"/><path d="M4 18h24M4 22.500h24M9 13.500V27M23 13.500V27" stroke="#80551f" stroke-width="1.200"/>
      <path d="m14.500 2.500 3 0 .5 2.300 1.800.8 2-1.300 2.100 2.100-1.300 2 .8 1.800 2.300.5v3h-2.300H8.600H6.300v-3l2.300-.5.8-1.800-1.300-2 2.100-2.100 2 1.300 1.800-.8z" fill="#e8c052" stroke="#6b4806" stroke-width="1.400" stroke-linejoin="round"/><path d="M12.700 13.500a3.300 3.300 0 0 1 6.600 0z" fill="#4d2f12"/>`,
    "ld-pottery": `<ellipse cx="16" cy="28.500" rx="7" ry="1.800" fill="#000" opacity=".25"/><path d="M12.500 4.500h7v3c5 1.500 8 5 8 10 0 5.500-4 9-7 10.500h-9c-3-1.500-7-5-7-10.500 0-5 3-8.500 8-10z" fill="#cfe6dc" stroke="#2f5f50" stroke-width="1.600"/>
      <path d="M9 20c3-4 5 1 8-2s4-2 6-1M12 14c2-2 4 0 6-1" fill="none" stroke="#4e8f7b" stroke-width="1.500" stroke-linecap="round"/><path d="M8.500 13c-1 1.500-1.500 3-1.500 5" stroke="#fff" stroke-width="1.700" stroke-linecap="round" fill="none"/>`,
    "ld-coal": `<ellipse cx="16" cy="26.500" rx="12" ry="2.200" fill="#000" opacity=".25"/><path d="M3.500 23l3-6 6-1 4 4-1 6-9 .5z" fill="#3b3835" stroke="#14110f" stroke-width="1.300"/><path d="M15 26.500l1.500-7 6-2 6 4.500-1.500 4.500z" fill="#4a4642" stroke="#14110f" stroke-width="1.300"/>
      <path d="M9 16.500l3-8 7-1.500 5 5.500-1.500 5-6 2z" fill="#5a5550" stroke="#14110f" stroke-width="1.300"/><path d="M13 10l5-1M7 19l4-.5M19 20l4-1" stroke="#a9a29a" stroke-width="1.500" stroke-linecap="round"/>`,
    "ld-iron": `<ellipse cx="16" cy="26.500" rx="13" ry="2" fill="#000" opacity=".25"/><path d="M3 24.500l3-7h8l3 7z" fill="#c9622c" stroke="#5e2609" stroke-width="1.400" stroke-linejoin="round"/><path d="M15.500 24.500l3-7h8l3 7z" fill="#d97236" stroke="#5e2609" stroke-width="1.400" stroke-linejoin="round"/>
      <path d="M9 16.500l3-7h8.500l3 7z" fill="#ec8d4c" stroke="#5e2609" stroke-width="1.400" stroke-linejoin="round"/><path d="M13.500 11.500h5.500M7.500 19.500h4.500M20 19.500h4.500" stroke="#ffd9b8" stroke-width="1.500" stroke-linecap="round"/>`,
    "ld-brewery": `<ellipse cx="16" cy="28.500" rx="9" ry="1.900" fill="#000" opacity=".25"/><path d="M8.500 4.500h15c2.500 7.500 2.500 15.500 0 23.500h-15c-2.500-8-2.500-16 0-23.500z" fill="#a9652f" stroke="#3b1f0b" stroke-width="1.600" stroke-linejoin="round"/><path d="M12.500 4.500c-1.300 8-1.300 15.500 0 23.500M19.500 4.500c1.300 8 1.300 15.500 0 23.500" fill="none" stroke="#6d3d18" stroke-width="1.200"/>
      <path d="M7.300 9h17.400M7.300 23.500h17.400" stroke="#d9d3c4" stroke-width="2.600"/><path d="M7.300 9h17.400M7.300 23.500h17.400" stroke="#4a4640" stroke-width="1" opacity=".5"/><circle cx="16" cy="16.300" r="2.300" fill="#3b1f0b"/><path d="M9.700 12c-.5 3-.5 5.500 0 8.500" stroke="#e6ab73" stroke-width="1.500" stroke-linecap="round" fill="none"/>`,
    "ld-coin": `<circle cx="16" cy="16" r="13" fill="#e2b13c" stroke="#6b4806" stroke-width="2"/><circle cx="16" cy="16" r="9.700" fill="#f3cd62" stroke="#9a6c12" stroke-width="1.200"/><path d="M20 11.200c-1-1.700-5.700-2-5.900 1.600-.1 2 1 3.200.6 5.500-.2 1.400-1.100 2.400-2.200 3H20.500M11.800 16.500h6" fill="none" stroke="#6b4806" stroke-width="2.200" stroke-linecap="round"/>`,
    "ld-any": `<path d="M16 3l3.700 8.200 9 .9-6.700 6 1.900 8.900L16 22.400 8.100 27l1.900-8.900-6.700-6 9-.9z" fill="#f3c74c" stroke="#7a5208" stroke-width="1.600" stroke-linejoin="round"/>`,
    "ld-town": `<path d="M4 28V12l6-6 6 6v16z" fill="#b45a3c" stroke="#3a1a0e" stroke-width="1.500" stroke-linejoin="round"/><path d="M16 28V9l6-5.500L28 9v19z" fill="#d9b98a" stroke="#3a1a0e" stroke-width="1.500" stroke-linejoin="round"/><path d="M7 15h2.500v4H7zM11.500 15H14v4h-2.500zM19 13h2v4.500h-2zM23.500 13h2v4.500h-2zM19 20.500h2v3h-2z" fill="#fff0b8" stroke="#3a1a0e" stroke-width=".8"/><path d="M9 28v-5.500h3V28M23 28v-6h3v6" fill="#3a1a0e"/>`,
    "ld-boat": `<path d="M2 19h28l-2.500 6.500H5.500z" fill="var(--rc,#8c5633)" stroke="#1d1a17" stroke-width="1.300" stroke-linejoin="round"/><path d="M8 12.500h16.500V19H8z" fill="#f7ecd0" stroke="#1d1a17" stroke-width="1.300"/><path d="M6.800 10.500h19v2.300h-19z" fill="var(--rc,#8c5633)" stroke="#1d1a17" stroke-width="1.100"/><path d="M10.500 14.500h2.500v2.500h-2.500zM15 14.500h2.500v2.500H15zM19.500 14.500H22v2.500h-2.500z" fill="#35606e"/><path d="M21 10.500V6" stroke="#1d1a17" stroke-width="2.400"/><path d="M1.500 27.500q3.600-2 7.200 0t7.200 0 7.200 0 7.200 0" fill="none" stroke="#4e97ad" stroke-width="1.600" stroke-linecap="round"/>`,
    "ld-train": `<path d="M1 28h30" stroke="#5c554c" stroke-width="1.500"/><path d="M20 7.500h10l-1 2.200H21z" fill="#1d1a17"/><path d="M21.500 9.500H29V23h-7.500z" fill="var(--rc,#444)" stroke="#1d1a17" stroke-width="1.200"/><path d="M23.300 11.500h4v4.500h-4z" fill="#ffe9a8" stroke="#1d1a17" stroke-width=".8"/><path d="M4.500 13h17v8h-17z" fill="var(--rc,#444)" stroke="#1d1a17" stroke-width="1.200"/><path d="M4.500 15h17" stroke="#fff" stroke-opacity=".55" stroke-width="1.400"/><path d="M9.500 13v8M15.500 13v8" stroke="#e8c052" stroke-width="1.300"/>
      <path d="M5.500 13V8.500L4.300 6h5L8 8.500V13z" fill="#1d1a17"/><path d="M12 13c0-4 5-4 5 0z" fill="#e8c052" stroke="#1d1a17" stroke-width="1"/><path d="M4.500 21h24.500v2.500H4.500zM4.500 22 1.500 26.500h4z" fill="#1d1a17"/><g fill="#a8332b" stroke="#1d1a17" stroke-width="1.500"><circle cx="8" cy="25" r="2.700"/><circle cx="15.500" cy="24" r="3.700"/><circle cx="24" cy="24" r="3.700"/></g><path d="M8 24.600h16" stroke="#e9e4d8" stroke-width="1.500"/>`,
  };
  // The first train, for the turn of the era.
  const TRAIN = `<svg viewBox="0 -60 480 150" class="ld-loco" aria-hidden="true"><circle class="ld-steam" cx="426" cy="6" r="9" style="animation-delay:-0.0s"/><circle class="ld-steam" cx="426" cy="6" r="9" style="animation-delay:-0.45s"/><circle class="ld-steam" cx="426" cy="6" r="9" style="animation-delay:-0.9s"/><circle class="ld-steam" cx="426" cy="6" r="9" style="animation-delay:-1.35s"/><circle class="ld-steam" cx="426" cy="6" r="9" style="animation-delay:-1.8s"/><g transform="translate(0)"><path d="M4 30q46-9 92 0v5H4z" fill="#33291f" stroke="#17120e" stroke-width="1.5"/><path d="M6 35h88v32H6z" fill="#7b2430" stroke="#17120e" stroke-width="2"/><path d="M6 53h88" stroke="#e8c052" stroke-width="1.6"/><rect x="12" y="39" width="11" height="11" rx="1.5" fill="#ffe2a0" stroke="#17120e" stroke-width="1.2"/><rect x="29" y="39" width="11" height="11" rx="1.5" fill="#ffe2a0" stroke="#17120e" stroke-width="1.2"/><rect x="46" y="39" width="11" height="11" rx="1.5" fill="#ffe2a0" stroke="#17120e" stroke-width="1.2"/><rect x="63" y="39" width="11" height="11" rx="1.5" fill="#ffe2a0" stroke="#17120e" stroke-width="1.2"/><rect x="80" y="39" width="11" height="11" rx="1.5" fill="#ffe2a0" stroke="#17120e" stroke-width="1.2"/><path d="M2 67h96v5H2z" fill="#17120e"/><g class="ld-wheel" style="transform-origin:22px 76px"><circle cx="22" cy="76" r="8" fill="#a8332b" stroke="#17120e" stroke-width="3"/><path d="M14 76h16M22 68v16" stroke="#17120e" stroke-width="1.6"/><circle cx="22" cy="76" r="2.6" fill="#e8c052"/></g><g class="ld-wheel" style="transform-origin:78px 76px"><circle cx="78" cy="76" r="8" fill="#a8332b" stroke="#17120e" stroke-width="3"/><path d="M70 76h16M78 68v16" stroke="#17120e" stroke-width="1.6"/><circle cx="78" cy="76" r="2.6" fill="#e8c052"/></g></g><g transform="translate(94)"><path d="M4 30q46-9 92 0v5H4z" fill="#33291f" stroke="#17120e" stroke-width="1.5"/><path d="M6 35h88v32H6z" fill="#7b2430" stroke="#17120e" stroke-width="2"/><path d="M6 53h88" stroke="#e8c052" stroke-width="1.6"/><rect x="12" y="39" width="11" height="11" rx="1.5" fill="#ffe2a0" stroke="#17120e" stroke-width="1.2"/><rect x="29" y="39" width="11" height="11" rx="1.5" fill="#ffe2a0" stroke="#17120e" stroke-width="1.2"/><rect x="46" y="39" width="11" height="11" rx="1.5" fill="#ffe2a0" stroke="#17120e" stroke-width="1.2"/><rect x="63" y="39" width="11" height="11" rx="1.5" fill="#ffe2a0" stroke="#17120e" stroke-width="1.2"/><rect x="80" y="39" width="11" height="11" rx="1.5" fill="#ffe2a0" stroke="#17120e" stroke-width="1.2"/><path d="M2 67h96v5H2z" fill="#17120e"/><g class="ld-wheel" style="transform-origin:22px 76px"><circle cx="22" cy="76" r="8" fill="#a8332b" stroke="#17120e" stroke-width="3"/><path d="M14 76h16M22 68v16" stroke="#17120e" stroke-width="1.6"/><circle cx="22" cy="76" r="2.6" fill="#e8c052"/></g><g class="ld-wheel" style="transform-origin:78px 76px"><circle cx="78" cy="76" r="8" fill="#a8332b" stroke="#17120e" stroke-width="3"/><path d="M70 76h16M78 68v16" stroke="#17120e" stroke-width="1.6"/><circle cx="78" cy="76" r="2.6" fill="#e8c052"/></g></g><g transform="translate(188)"><path d="M4 30q46-9 92 0v5H4z" fill="#33291f" stroke="#17120e" stroke-width="1.5"/><path d="M6 35h88v32H6z" fill="#7b2430" stroke="#17120e" stroke-width="2"/><path d="M6 53h88" stroke="#e8c052" stroke-width="1.6"/><rect x="12" y="39" width="11" height="11" rx="1.5" fill="#ffe2a0" stroke="#17120e" stroke-width="1.2"/><rect x="29" y="39" width="11" height="11" rx="1.5" fill="#ffe2a0" stroke="#17120e" stroke-width="1.2"/><rect x="46" y="39" width="11" height="11" rx="1.5" fill="#ffe2a0" stroke="#17120e" stroke-width="1.2"/><rect x="63" y="39" width="11" height="11" rx="1.5" fill="#ffe2a0" stroke="#17120e" stroke-width="1.2"/><rect x="80" y="39" width="11" height="11" rx="1.5" fill="#ffe2a0" stroke="#17120e" stroke-width="1.2"/><path d="M2 67h96v5H2z" fill="#17120e"/><g class="ld-wheel" style="transform-origin:22px 76px"><circle cx="22" cy="76" r="8" fill="#a8332b" stroke="#17120e" stroke-width="3"/><path d="M14 76h16M22 68v16" stroke="#17120e" stroke-width="1.6"/><circle cx="22" cy="76" r="2.6" fill="#e8c052"/></g><g class="ld-wheel" style="transform-origin:78px 76px"><circle cx="78" cy="76" r="8" fill="#a8332b" stroke="#17120e" stroke-width="3"/><path d="M70 76h16M78 68v16" stroke="#17120e" stroke-width="1.6"/><circle cx="78" cy="76" r="2.6" fill="#e8c052"/></g></g><g transform="translate(284)"><path d="M0 40h34v27H0z" fill="#1f5140" stroke="#17120e" stroke-width="2"/><path d="M2 40q8-10 15-4t15 4z" fill="#201b17"/><path d="M0 67h176v6H0z" fill="#17120e"/><path d="M42 18h40v5H42z" fill="#17120e"/><path d="M46 22h32v45H46z" fill="#1f5140" stroke="#17120e" stroke-width="2"/><path d="M52 28h18v15H52z" fill="#ffe2a0" stroke="#17120e" stroke-width="1.6"/><path d="M78 36h76v28H78z" fill="#2a6b54" stroke="#17120e" stroke-width="2"/><path d="M78 41h76" stroke="#8fc7ad" stroke-width="3" opacity=".7"/><path d="M96 36v28M118 36v28M140 36v28" stroke="#e8c052" stroke-width="2.4"/><path d="M154 36c10 0 12 28 0 28z" fill="#17120e"/><path d="M136 36V18l-4-7h20l-4 7v18z" fill="#17120e"/><path d="M130 9h24" stroke="#e8c052" stroke-width="3"/><path d="M96 36c0-15 18-15 18 0z" fill="#e8c052" stroke="#17120e" stroke-width="1.6"/><circle cx="161" cy="38" r="5" fill="#fff3c0" stroke="#17120e" stroke-width="1.6"/><path d="M172 67l14 15h-20z" fill="#a8332b" stroke="#17120e" stroke-width="1.6"/><g class="ld-wheel" style="transform-origin:8px 77px"><circle cx="8" cy="77" r="7" fill="#a8332b" stroke="#17120e" stroke-width="3"/><path d="M1 77h14M8 70v14" stroke="#17120e" stroke-width="1.6"/><circle cx="8" cy="77" r="2.6" fill="#e8c052"/></g><g class="ld-wheel" style="transform-origin:26px 77px"><circle cx="26" cy="77" r="7" fill="#a8332b" stroke="#17120e" stroke-width="3"/><path d="M19 77h14M26 70v14" stroke="#17120e" stroke-width="1.6"/><circle cx="26" cy="77" r="2.6" fill="#e8c052"/></g><g class="ld-wheel" style="transform-origin:62px 71px"><circle cx="62" cy="71" r="13" fill="#a8332b" stroke="#17120e" stroke-width="3"/><path d="M49 71h26M62 58v26" stroke="#17120e" stroke-width="1.6"/><circle cx="62" cy="71" r="2.6" fill="#e8c052"/></g><g class="ld-wheel" style="transform-origin:93px 71px"><circle cx="93" cy="71" r="13" fill="#a8332b" stroke="#17120e" stroke-width="3"/><path d="M80 71h26M93 58v26" stroke="#17120e" stroke-width="1.6"/><circle cx="93" cy="71" r="2.6" fill="#e8c052"/></g><g class="ld-wheel" style="transform-origin:124px 71px"><circle cx="124" cy="71" r="13" fill="#a8332b" stroke="#17120e" stroke-width="3"/><path d="M111 71h26M124 58v26" stroke="#17120e" stroke-width="1.6"/><circle cx="124" cy="71" r="2.6" fill="#e8c052"/></g><g class="ld-wheel" style="transform-origin:154px 76px"><circle cx="154" cy="76" r="8" fill="#a8332b" stroke="#17120e" stroke-width="3"/><path d="M146 76h16M154 68v16" stroke="#17120e" stroke-width="1.6"/><circle cx="154" cy="76" r="2.6" fill="#e8c052"/></g><path d="M62 74h62" stroke="#ded8ca" stroke-width="3.4"/></g><path d="M0 86h480" stroke="#d8cfbd" stroke-width="3"/></svg>`;

  const sprite = document.createElement("div");
  sprite.innerHTML = `<svg width="0" height="0" style="position:absolute" aria-hidden="true"><defs>${Object.keys(ART)
    .map((k) => `<symbol id="art-${k}" viewBox="0 0 32 32">${ART[k]}</symbol>`)
    .join("")}</defs></svg>`;
  if (document.body) document.body.prepend(sprite.firstChild);

  const icon = (name, cls = "") => `<svg class="art ld-ic ${cls}" aria-hidden="true"><use href="#art-ld-${name}"/></svg>`;
  const kindIcon = (k, cls = "") => icon(KINDS[k].key, cls);
  const at = (name, x, y, size, extra = "") => `<use href="#art-ld-${name}" x="${x}" y="${y}" width="${size}" height="${size}" ${extra}/>`;

  // ---------- the map ----------
  const W = 1000;
  const H = 1046;
  // One painted city for each era (internal/game/london/mapart draws them).
  const LAND = `<image href="london/canal.webp" width="${W}" height="${H}" class="ld-city"/><image href="london/rail.webp" width="${W}" height="${H}" class="ld-city late"/>`;

  // The two rails of a road run a little to each side of its line.
  function rails([ax, ay], [cx, cy], [bx, by]) {
    const side = [[], []];
    for (let i = 0; i <= 16; i++) {
      const t = i / 16;
      const x = (1 - t) ** 2 * ax + 2 * t * (1 - t) * cx + t * t * bx;
      const y = (1 - t) ** 2 * ay + 2 * t * (1 - t) * cy + t * t * by;
      const dx = (1 - t) * (cx - ax) + t * (bx - cx);
      const dy = (1 - t) * (cy - ay) + t * (by - cy);
      const n = Math.hypot(dx, dy) || 1;
      side.forEach((s, k) => s.push(`${(x + (dy / n) * (k ? 3.2 : -3.2)).toFixed(1)} ${(y - (dx / n) * (k ? 3.2 : -3.2)).toFixed(1)}`));
    }
    return side.map((s) => `M${s.join("L")}`).join("");
  }

  // The line of a road, its middle, and the branch of the three-way one.
  const path = (r) => {
    const [a, b, c] = r.ends.map((i) => NODES[i]);
    const mx = (a.x + b.x) / 2;
    const my = (a.y + b.y) / 2;
    const len = Math.hypot(b.x - a.x, b.y - a.y) || 1;
    const cx = mx + ((b.y - a.y) / len) * r.bend * 2;
    const cy = my - ((b.x - a.x) / len) * r.bend * 2;
    const mid = [(mx + cx) / 2, (my + cy) / 2];
    // The visible middle lies between the two boxes, not between their centres.
    const steel = rails([a.x, a.y], [cx, cy], [b.x, b.y]) + (c ? rails(mid, [(mid[0] + c.x) / 2, (mid[1] + c.y) / 2], [c.x, c.y]) : "");
    return { steel, d: `M${a.x} ${a.y}Q${cx} ${cy} ${b.x} ${b.y}${c ? `M${mid[0]} ${mid[1]}L${c.x} ${c.y}` : ""}`, mid };
  };
  ROADS.forEach((r) => Object.assign(r, path(r)));

  window.London = {
    COTTON, BRASS, POTTERY, COAL, IRON, BREWERY, KINDS, MAT, REGIONS, NODES, FIRST_PORT, PORTS, ROADS, SLOTS, S, W, H, LAND, TRAIN, rails,
    CARD, CARD_KINDS, isWild, cardName, tileOf, icon, kindIcon, at, node, esc,
    SEATS: ["#c23b3b", "#2b66b8", "#2f8a4e", "#8b45a8"],
  };
})();
