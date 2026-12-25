// The eight species of 세티 프로젝트: who they are and what they look like.
//
// Five of the pictures are 3D scenes written as shaders and rendered once; 레비아탄, 공허의 눈 and
// 검은 태양의 군주 were painted with Gemini (all in tools/seti-art). The page only
// shows a finished image: seti/<key>.webp, and for cards and lists the small
// seti/<key>-s.webp.
(function () {
  // motto, light and deep colour of its boards, and the height of the picture
  // that has to stay in sight when it is cut to a strip (and its side, if not the middle)
  const LOOK = {
    masca: ["폭풍 속을 헤엄치는 거수", "#7fe0ff", "#2c1b3d", 32, 88],
    anomaly: ["균열 너머에서 지켜보는 시선", "#ee92ff", "#2a0f45", 46],
    oumu: ["주인을 잃고 떠도는 도시", "#5ff0b4", "#0e2f40", 48],
    centa: ["빛과 고리로 이루어진 목소리", "#ffd98a", "#142350", 44],
    exert: ["빛을 삼키며 넓혀 온 제국", "#ffa15c", "#3d1309", 30],
    glyph: ["우주의 역사를 새기는 거석", "#b3bdff", "#1c1b40", 42],
    amoeba: ["별보다 큰 몸에 빛을 품은 생명", "#dba2ff", "#211248", 22],
    arkhos: ["잊힌 금고의 마지막 파수꾼", "#ffc678", "#10302f", 8],
  };

  const held = {}; // pictures stay in memory, so that drawing a board again loads nothing
  function file(name) {
    if (!held[name]) (held[name] = new Image()).src = `seti/${name}.webp`;
    return `seti/${name}.webp`;
  }
  const portrait = (key, small) => file(small ? `${key}-s` : key);
  const css = (key) => `--a:${LOOK[key][1]};--d:${LOOK[key][2]};--at:${LOOK[key][3]}%;--side:${LOOK[key][4] ?? 50}%`;

  // Nobody knows who it is yet: something vast stands in the dark.
  const unknown = () => file("unknown");

  window.SetiAlien = { LOOK, portrait, css, unknown };
})();
