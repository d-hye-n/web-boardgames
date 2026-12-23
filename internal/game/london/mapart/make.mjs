// Saves the map pictures of 런던 상회: node internal/game/london/mapart/make.mjs
// Needs Google Chrome; CHROME names another path to it.
import { spawnSync } from "node:child_process";
import { mkdtempSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";

const here = dirname(fileURLToPath(import.meta.url));
const web = join(here, "../../../../cmd/server/web");
const chrome = process.env.CHROME || "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome";
const dir = mkdtempSync(join(tmpdir(), "london-"));
const script = (file) => `<script>${readFileSync(file, "utf8")}</script>`;
for (const era of ["canal", "rail"]) {
  const page = join(dir, `${era}.html`);
  writeFileSync(page, `<!doctype html><meta charset="utf-8"><body><script>window.WBGUtil = { esc: (s) => s };</script>${script(join(web, "london-core.js"))}${script(join(here, "draw.js"))}
    <script>const c = document.createElement("canvas"); drawLondon(c, ${era === "rail"}); document.body.innerHTML = "<pre>" + c.toDataURL("image/webp", 0.72) + "</pre>";</script>`);
  const out = spawnSync(chrome, ["--headless=new", `--user-data-dir=${join(dir, "profile")}`, "--no-first-run", "--virtual-time-budget=60000", "--dump-dom", `file://${page}`], { encoding: "utf8", maxBuffer: 1 << 26 });
  const data = /data:image\/webp;base64,([^<]+)/.exec(out.stdout);
  if (!data) throw new Error(`${era}: no picture\n${out.stderr.slice(-800)}`);
  const bytes = Buffer.from(data[1], "base64");
  writeFileSync(join(web, "london", `${era}.webp`), bytes);
  console.log(era, Math.round(bytes.length / 1024), "KB");
}
rmSync(dir, { recursive: true, force: true });
