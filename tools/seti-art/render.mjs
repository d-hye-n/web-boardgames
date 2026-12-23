// Renders the pictures of the alien species in SETI Project.
//
//   node tools/seti-art/render.mjs <folder for the PNGs> [picture ... | cards | agencies]
//   python tools/seti-art/pack.py <the same folder> cmd/server/web/seti
//
// Every picture is a 3D scene written as a shader (scenes/*.glsl). Edge or Chrome
// runs it on the graphics card, sample by sample, and hands back the image. All of
// them take a few minutes on a laptop card. BROWSER=<path> picks another browser.
import fs from "node:fs";
import os from "node:os";
import path from "node:path";
import { spawn } from "node:child_process";
import { fileURLToPath } from "node:url";

const PICTURES = {
  leviathan: { samples: 120 },
  eye: { samples: 120 },
  ark: { samples: 220 },
  herald: { samples: 200 },
  lord: { samples: 200 },
  scribe: { samples: 150 },
  nebula: { samples: 150 },
  titan: { samples: 190 },
  unknown: { samples: 48 },
  // the ark that drifts over the map, and its outline
  arksprite: { scene: "scenes/ark", size: [640, 320], samples: 160, define: ["SPRITE"], post: { bloom: 0.08, expo: 1.5, sat: 1.25, grain: 0 } },
  arkmask: { scene: "scenes/ark", size: [640, 320], samples: 64, define: ["SPRITE", "MASK"], post: { bloom: 0, grain: 0, raw: 1 } },
};
// The cards are listed in cards.txt: a line "@<number> <name>", then lines that
// begin with bg (the sky), map (what stands in it), fg (light over it) and def
// (camera, lamps). card.glsl puts the four together. A line "use <scene>" takes a
// scene of a species instead, with another camera and light over it. A line
// "over <painting> <x> <y> <height> [m]" sets it before a painting (m: mirrored):
// that point in the middle, that much of it in view. It gets a mask for pack.py.
const listed = (file, prefix, more) => {
  for (const block of fs.readFileSync(new URL(file, import.meta.url), "utf8").replace(/\r/g, "").split(/^@/m).slice(1)) {
    const [head, ...lines] = block.trim().split("\n");
    const part = { bg: "", map: "", fg: "", def: "" };
    let scene = "card", over = false;
    for (const l of lines) {
      const [, k, code] = /^(bg|map|fg|def|use|over) (.*)$/.exec(l) ?? [];
      if (k === "use") scene = `scenes/${code.trim()}`;
      else if (k === "over") over = true;
      else if (k) part[k] += code + "\n";
      else if (l.trim() && !l.startsWith("//")) throw new Error(`${file}, ${head}: ${l}`);
    }
    const id = head.split(" ")[0];
    PICTURES[`${prefix}-${id}`] = { scene, part, ...more };
    if (over) PICTURES[`${prefix}mask-${id}`] = { scene, part, ...more, define: ["MASK"], post: { bloom: 0, grain: 0, raw: 1 } };
  }
};
listed("cards.txt", "card", { size: [480, 200], samples: 56 });
listed("agencies.txt", "agency", { size: [800, 500], samples: 90 }); // written the same way
const BROWSERS = [
  process.env.BROWSER,
  "C:/Program Files (x86)/Microsoft/Edge/Application/msedge.exe",
  "C:/Program Files/Google/Chrome/Application/chrome.exe",
  "/usr/bin/google-chrome",
  "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
];

let [out, ...names] = process.argv.slice(2);
const group = { cards: "card-", agencies: "agency-" }[names[0]];
if (group) names = Object.keys(PICTURES).filter((n) => n.startsWith(group) || n.startsWith(group.replace("-", "mask-")));
const unknown = names.filter((n) => !PICTURES[n]);
if (!out || unknown.length) {
  console.error(unknown.length ? `no such picture: ${unknown.join(", ")}` : "usage: node render.mjs <folder> [picture ...]");
  console.error(`pictures: ${Object.keys(PICTURES).join(", ")}`);
  process.exit(1);
}
const browser = BROWSERS.find((b) => b && fs.existsSync(b));
if (!browser) throw new Error("no Edge or Chrome found, set BROWSER to its path");

const here = path.dirname(fileURLToPath(import.meta.url));
const read = (f) => fs.readFileSync(path.join(here, f), "utf8");
const nap = (ms) => new Promise((r) => setTimeout(r, ms));
const profile = fs.mkdtempSync(path.join(os.tmpdir(), "seti-art-"));
const gone = new Promise((r) => {
  // Vulkan reaches the fast card at once where a laptop has two
  const p = spawn(browser, ["--headless=new", "--use-angle=vulkan", "--enable-gpu", "--ignore-gpu-blocklist", "--force_high_performance_gpu", "--remote-debugging-port=0", `--user-data-dir=${profile}`, "about:blank"], { stdio: "ignore" });
  p.on("exit", r);
});

async function connect() {
  const file = path.join(profile, "DevToolsActivePort");
  for (let i = 0; i < 80 && !fs.existsSync(file); i++) await nap(250);
  const port = fs.readFileSync(file, "utf8").split("\n")[0].trim();
  const [page] = (await (await fetch(`http://127.0.0.1:${port}/json/list`)).json()).filter((t) => t.type === "page");
  const ws = new WebSocket(page.webSocketDebuggerUrl);
  await new Promise((r, no) => { ws.onopen = r; ws.onerror = no; });
  const waiting = new Map();
  let id = 0;
  ws.onmessage = (e) => { const m = JSON.parse(e.data); waiting.get(m.id)?.(m); waiting.delete(m.id); };
  return (method, params = {}) => new Promise((r) => { waiting.set(++id, r); ws.send(JSON.stringify({ id, method, params })); });
}

let failed = false;
const send = await connect();
const run = async (expression) => {
  const { result, error } = await send("Runtime.evaluate", { expression, awaitPromise: true, returnByValue: true });
  if (error) throw new Error(error.message);
  if (result.exceptionDetails) throw new Error(result.exceptionDetails.exception?.description ?? result.exceptionDetails.text);
  return result.result.value;
};
try {
  fs.mkdirSync(out, { recursive: true });
  await run(`${read("engine.js")};0`);
  for (const name of names.length ? names : Object.keys(PICTURES)) {
    const { scene = `scenes/${name}`, size = [960, 600], samples, define = [], post, part } = PICTURES[name];
    const src = (post ? `//@post ${JSON.stringify(post)}\n` : "") + define.map((d) => `#define ${d}\n`).join("") + read(`${scene}.glsl`).replace(/#include (\w+)/g, (_, k) => (["bg", "map", "fg", "def"].includes(k) ? part?.[k] ?? "" : read(`${k}.glsl`)));
    const draw = () => run(`renderScene(${JSON.stringify(read("lib.glsl"))},${JSON.stringify(src)},${size},${samples})`);
    const again = (e) => { if (/context lost/.test(e.message)) return nap(3000).then(draw); throw e; };
    const start = Date.now();
    const card = await draw().catch(again); // a browser that has just started drops its first picture
    const png = await run(`document.querySelector("canvas").toDataURL("image/png")`);
    fs.writeFileSync(path.join(out, `${name}.png`), Buffer.from(png.split(",")[1], "base64"));
    console.log(`${name} ${((Date.now() - start) / 1000).toFixed(1)}s · ${card}`);
  }
} catch (e) {
  failed = true;
  console.error(String(e.message).slice(0, 2000));
}
send("Browser.close");
await Promise.race([gone, nap(5000)]);
fs.rmSync(profile, { recursive: true, force: true, maxRetries: 10, retryDelay: 200 });
process.exit(failed ? 1 : 0);
