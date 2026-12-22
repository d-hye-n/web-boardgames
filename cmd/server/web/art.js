// Original line art shared by the tables, as one hidden SVG sprite.
// Loaded before the game scripts; use it with WBGArt.use(id) in HTML or
// <use href="#id"> inside an SVG.
(function () {
  const many = (list, draw) => list.map((a) => draw(...a)).join("");

  // ---- 개척의 섬: terrain, drawn around (0,0) for a pointy hex of radius 50.
  // The number token covers the middle, so the detail sits above and below it.
  const pine = (x, y, s = 1) => `<g transform="translate(${x} ${y}) scale(${s})">
      <ellipse cy="1" rx="8" ry="2.4" fill="#0d3b22" opacity=".45"/><path d="M-1.6 1V-4h3.2V1z" fill="#6b4423"/>
      <path d="M0-24 8.5-11H5.5L10.5-3h-21L-5.5-11h-3z" fill="#1c6b3a"/><path d="M0-24 8.5-11H5.5L10.5-3H0z" fill="#114d28"/></g>`;
  const sheepAt = (x, y, s = 1) => `<g transform="translate(${x} ${y}) scale(${s})">
      <ellipse cy="6.5" rx="8" ry="1.8" fill="#3f7424" opacity=".5"/><path d="M-4 2v5M4 2v5" stroke="#3b3b3b" stroke-width="1.8"/>
      <path d="M-8 0a4 4 0 0 1 3-6 5 5 0 0 1 9 0 4 4 0 0 1 3 7 4 4 0 0 1-6 3 6 6 0 0 1-6 0 3.500 3.500 0 0 1-3-4z" fill="#fffdf5"/>
      <ellipse cx="8.500" cy="-2" rx="3" ry="3.600" fill="#3b3b3b"/></g>`;
  const ear = (x, y, s = 1) => `<g transform="translate(${x} ${y}) scale(${s})">
      <path d="M0 2V-12" stroke="#a8781a" stroke-width="1.500"/>
      <path d="M0-22c2 2 2 4 0 6-2-2-2-4 0-6zM0-15c1-3 3-4 5-4 0 3-2 5-5 5zM0-15c-1-3-3-4-5-4 0 3 2 5 5 5zM0-9c1-3 3-4 5-4 0 3-2 5-5 5zM0-9c-1-3-3-4-5-4 0 3 2 5 5 5z" fill="#fff0a8" stroke="#b98316" stroke-width=".7"/></g>`;
  const peak = (x, y, w, h) => `<path d="M${x - w} ${y}L${x} ${y - h}L${x + w} ${y}z" fill="#7d8796"/>
      <path d="M${x} ${y - h}L${x + w} ${y}H${x + w * 0.15}L${x - w * 0.12} ${y - h * 0.5}z" fill="#525c6b"/>
      <path d="M${x} ${y - h}L${x + w * 0.36} ${y - h * 0.64}L${x + w * 0.12} ${y - h * 0.7}L${x - w * 0.05} ${y - h * 0.55}L${x - w * 0.36} ${y - h * 0.64}z" fill="#fff"/>`;
  const bricks = (x, y) => `<g transform="translate(${x} ${y})" stroke="#6e2c16" stroke-width="1">
      ${many([[-15, 0], [-5, 0], [5, 0], [-10, -6], [0, -6], [-5, -12]], (a, b) => `<rect x="${a}" y="${b}" width="10" height="6" rx="1" fill="${b === -6 ? "#d8764a" : "#c65f36"}"/>`)}</g>`;
  const cactus = (x, y) => `<path transform="translate(${x} ${y})" d="M0 0V-17M0-6H-6V-12M0-4H6V-10" fill="none" stroke="#4c7f3d" stroke-width="4" stroke-linecap="round" stroke-linejoin="round"/>`;

  const TERRAIN = {
    wood: `<rect x="-50" y="-52" width="100" height="104" fill="#3b8f50"/><path d="M-50 8Q-20-6 10 8T50 4V52H-50z" fill="#2f7c44"/>
      ${many([[-16, -23, 0.8], [2, -27, 0.95], [19, -22, 0.8], [-31, -8, 1], [32, -7, 1], [-34, 17, 0.95], [35, 17, 0.95], [-20, 34, 1], [20, 34, 1], [0, 43, 1.05]], pine)}`,
    brick: `<rect x="-50" y="-52" width="100" height="104" fill="#d07a4d"/><path d="M-50-14Q-26-40 0-22T50-18V52H-50z" fill="#c0623a"/>
      <path d="M-50 6Q-28-10-6 4T50 2V52H-50z" fill="#a94e2b"/><path d="M-50 24Q-20 12 8 24T50 20V52H-50z" fill="#93401f"/>
      <path d="M-44-4q12-9 24-5M22-8q12-4 22 1M-42 16q10-5 20-2M24 14q10-3 18 0" fill="none" stroke="#e79a6d" stroke-width="1.600" opacity=".7"/>
      ${bricks(0, 38)}${bricks(-3, -22)}`,
    sheep: `<rect x="-50" y="-52" width="100" height="104" fill="#a5d66b"/><path d="M-50-8Q-24-26 6-12T50-14V52H-50z" fill="#8fc653"/>
      <path d="M-50 20Q-18 6 12 20T50 16V52H-50z" fill="#7ab542"/>
      <path d="M-38-14l2-4 2 4M28-18l2-4 2 4M-36 10l2-4 2 4M34 8l2-4 2 4M2 44l2-4 2 4" fill="none" stroke="#5d9630" stroke-width="1.500"/>
      ${sheepAt(-9, -27, 1)}${sheepAt(14, -23, 0.85)}${sheepAt(-20, 27, 1.1)}${sheepAt(14, 32, 1.2)}`,
    wheat: `<rect x="-50" y="-52" width="100" height="104" fill="#f0c64a"/><path d="M-50-12Q0-28 50-12V52H-50z" fill="#e6b433"/>
      <path d="M-50 22Q0 8 50 22V52H-50z" fill="#d69f22"/><path d="M-40-8 -28 40M-24-14-14 44M24-14 14 44M40-8 28 40" stroke="#c08a17" stroke-width="1.400" opacity=".55"/>
      ${many([[-13, -19, 0.9], [0, -22, 1], [13, -19, 0.9], [-33, 4, 1], [33, 4, 1], [-25, 32, 1.1], [-12, 41, 1.1], [1, 45, 1.1], [14, 41, 1.1], [27, 32, 1.1]], ear)}`,
    ore: `<rect x="-50" y="-52" width="100" height="104" fill="#b9c6d4"/>${peak(-22, 6, 24, 34)}${peak(20, 4, 26, 36)}${peak(0, -4, 22, 38)}
      <path d="M-50 4Q-10-4 50 4V52H-50z" fill="#6d7786"/><path d="M-50 26Q0 14 50 26V52H-50z" fill="#5b6472"/>
      <path d="M-26 34l5-8 9 2 3 7-6 5h-8zM8 38l4-9 10 1 4 7-6 6H12z" fill="#97a3b3" stroke="#434b57" stroke-width="1"/>
      <path d="M-21 26l3 6 6-4M12 29l5 5 5-4" fill="none" stroke="#dfe8f2" stroke-width="1.200"/>`,
    desert: `<rect x="-50" y="-52" width="100" height="104" fill="#f1dca4"/><circle cx="16" cy="-27" r="8" fill="#ffb84d"/>
      <path d="M-50-8Q-24-26 4-10T50-12V52H-50z" fill="#e6c987"/><path d="M-50 16Q-14 0 14 16T50 12V52H-50z" fill="#d9b66d"/>
      <path d="M-30 36q14-7 28 0M4 42q12-6 24-1" fill="none" stroke="#bd9850" stroke-width="1.500"/>${cactus(-20, -6)}${cactus(20, 30)}`,
  };

  // Resource icons, 24×24.
  const RESOURCE = {
    wood: `<g stroke="#5a3415" stroke-width="1"><rect x="3" y="13" width="17" height="7" rx="3.500" fill="#9a6233"/><rect x="5" y="5.500" width="17" height="7" rx="3.500" fill="#b0743f"/></g>
      <ellipse cx="19" cy="16.500" rx="2.400" ry="3" fill="#f0cf9a"/><ellipse cx="21" cy="9" rx="2.200" ry="3" fill="#f0cf9a"/><path d="M6 16h7M9 9h7" stroke="#6f4220" stroke-width="1" stroke-linecap="round"/>`,
    brick: `<g stroke="#6e2c16" stroke-width="1"><rect x="2" y="14" width="9.500" height="6" rx="1" fill="#c65f36"/><rect x="12.500" y="14" width="9.500" height="6" rx="1" fill="#d8764a"/><rect x="7" y="7" width="10" height="6" rx="1" fill="#e08a5e"/></g>`,
    sheep: `<path d="M8 16v5M15 16v5" stroke="#3b3b3b" stroke-width="2.200" stroke-linecap="round"/>
      <path d="M4 14a3.800 3.800 0 0 1 .6-6.500A4.500 4.500 0 0 1 12 5a4.500 4.500 0 0 1 6 3.500 4 4 0 0 1-1 8 5 5 0 0 1-6 1 5 5 0 0 1-7-3.500z" fill="#fffdf5" stroke="#9aa08c" stroke-width="1"/><ellipse cx="19" cy="10.500" rx="3" ry="3.800" fill="#3b3b3b"/><circle cx="19.800" cy="9.600" r=".8" fill="#fff"/>`,
    wheat: `<path d="M12 22V9" stroke="#a8781a" stroke-width="1.800" stroke-linecap="round"/><g fill="#ffd95e" stroke="#a8781a" stroke-width=".9">
      <path d="M12 1.500c2.500 2.500 2.500 5 0 7.500-2.500-2.500-2.500-5 0-7.500z"/><path d="M12 13c.5-4 3-5.500 6-5.500 0 3.500-2.500 5.800-6 5.500zM12 13c-.5-4-3-5.500-6-5.500 0 3.500 2.500 5.800 6 5.500zM12 18.500c.5-4 3-5.500 6-5.500 0 3.500-2.500 5.800-6 5.500zM12 18.500c-.5-4-3-5.500-6-5.500 0 3.500 2.500 5.800 6 5.500z"/></g>`,
    ore: `<path d="M3 17l3-9 7-4 7 5 1.500 7-5 5H7z" fill="#8a96a8" stroke="#3f4855" stroke-width="1.100" stroke-linejoin="round"/><path d="M6 8l5 4 9-3-7-5z" fill="#c4cfdd"/><path d="M11 12l-1 9h6.500l5-5L20 9z" fill="#647082"/><path d="M14 14l2.500 1-1.500 2.500z" fill="#e9f1fa"/>`,
    desert: `<path d="M2 20q5-6 10-2t10-1v4H2z" fill="#d9b66d"/><path d="M11 18V5M11 13H6.500V8.500M11 11h4.500V7" fill="none" stroke="#4c7f3d" stroke-width="3" stroke-linecap="round" stroke-linejoin="round"/>`,
  };

  // ---- 미끄럼 로봇: 40×40, painted with the piece's --rc. Each has its own
  // head so colour is not the only difference; the number is on the chest.
  const HEADS = [
    `<path d="M20 8V3" stroke="#1b2130" stroke-width="2"/><circle cx="20" cy="3" r="2.400" fill="#ffd84d"/><rect x="9" y="7" width="22" height="13" rx="6" class="ar-body"/>`,
    `<path d="M13 8 10 2M27 8l3-6" stroke="#1b2130" stroke-width="2" stroke-linecap="round"/><rect x="9" y="7" width="22" height="13" rx="3" class="ar-body"/>`,
    `<path d="M9 20v-3a11 11 0 0 1 22 0v3z" class="ar-body"/><path d="M17 6V2.500h6V6" fill="none" stroke="#1b2130" stroke-width="2"/>`,
    `<path d="M12 7h16l4 7-4 6H12l-4-6z" class="ar-body"/><path d="M20 7V3M15 3h10" stroke="#1b2130" stroke-width="2" stroke-linecap="round"/>`,
    `<path d="M10 20V9l4-5 3 4h6l3-4 4 5v11z" class="ar-body"/>`,
  ];
  const robot = (r) => `<symbol id="art-robot-${r}" viewBox="0 0 40 40">
      <ellipse cx="20" cy="37.500" rx="13" ry="2.200" fill="#000" opacity=".45"/>
      <rect x="9" y="33" width="8" height="5" rx="2" fill="#1b2130"/><rect x="23" y="33" width="8" height="5" rx="2" fill="#1b2130"/>
      <rect x="3.500" y="22" width="5" height="9" rx="2.500" class="ar-body"/><rect x="31.500" y="22" width="5" height="9" rx="2.500" class="ar-body"/>
      ${HEADS[r]}<rect x="7.500" y="18.500" width="25" height="16" rx="4.500" class="ar-body"/>
      <rect x="11.500" y="10" width="17" height="6.500" rx="3.200" fill="#141a28"/><circle cx="16" cy="13.200" r="1.900" fill="#9df3ff"/><circle cx="24" cy="13.200" r="1.900" fill="#9df3ff"/>
      <rect x="12.500" y="20.500" width="15" height="12" rx="3" fill="#fff" opacity=".9"/>
      <text x="20" y="30.600" text-anchor="middle" font-size="12" font-weight="900" fill="#141a28">${r + 1}</text></symbol>`;

  const defs =
    `<clipPath id="art-hex"><path d="M0-50L43.300-25V25L0 50L-43.300 25V-25z"/></clipPath>` +
    Object.keys(TERRAIN).map((k) => `<g id="art-land-${k}" clip-path="url(#art-hex)">${TERRAIN[k]}</g>`).join("") +
    Object.keys(RESOURCE).map((k) => `<symbol id="art-res-${k}" viewBox="0 0 24 24">${RESOURCE[k]}</symbol>`).join("") +
    HEADS.map((_, r) => robot(r)).join("");

  const box = document.createElement("div");
  box.innerHTML = `<svg width="0" height="0" style="position:absolute" aria-hidden="true"><defs>${defs}</defs></svg>`;
  document.body.prepend(box.firstChild);

  window.WBGArt = {
    use: (id, cls = "") => `<svg class="art ${cls}" aria-hidden="true"><use href="#art-${id}"/></svg>`,
  };
})();
