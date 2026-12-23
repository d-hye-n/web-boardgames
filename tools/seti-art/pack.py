"""Turns the rendered PNGs into the files the page loads (needs Pillow).

python tools/seti-art/pack.py <folder with the PNGs> cmd/server/web/seti
"""
import glob
import os
import sys

from PIL import Image

# the scene of each species, and the key the game knows it by
NAMES = {
    "leviathan": "masca",
    "eye": "anomaly",
    "ark": "oumu",
    "herald": "centa",
    "lord": "exert",
    "scribe": "glyph",
    "nebula": "amoeba",
    "titan": "arkhos",
    "unknown": "unknown",
}
# two species are painted pictures made with Gemini, not scenes
PAINTED = os.path.join(os.path.dirname(os.path.abspath(__file__)), "painted")
src, out = sys.argv[1:3]
os.makedirs(f"{out}/card", exist_ok=True)

# one picture for every card, by its number
for f in glob.glob(f"{src}/card-*.png"):
    Image.open(f).convert("RGB").save(f"{out}/card/{os.path.basename(f)[5:-4]}.webp", quality=80, method=6)
# and one for every agency
os.makedirs(f"{out}/agency", exist_ok=True)
for f in glob.glob(f"{src}/agency-*.png"):
    Image.open(f).convert("RGB").save(f"{out}/agency/{os.path.basename(f)[7:-4]}.webp", quality=82, method=6)

for scene, key in NAMES.items():
    f = f"{PAINTED}/{scene}.jpg"
    if not os.path.exists(f):
        f = f"{src}/{scene}.png"
    if not os.path.exists(f):  # not rendered this time
        continue
    im = Image.open(f).convert("RGB")
    if im.size != (960, 600):
        im = im.resize((960, 600), Image.LANCZOS)
    im.save(f"{out}/{key}.webp", quality=84, method=6)
    if key != "unknown":  # a small one for cards and lists
        im.resize((320, 200), Image.LANCZOS).save(f"{out}/{key}-s.webp", quality=80, method=6)

# the ark on the map: brightened, cut out along its outline, ten wide and 4.6 high
if not os.path.exists(f"{src}/arksprite.png"):
    sys.exit()
ark = Image.open(f"{src}/arksprite.png").convert("RGB").point(lambda v: min(255, round(255 * (v / 255) ** 0.72)))
ark.putalpha(Image.open(f"{src}/arkmask.png").convert("L"))
x0, y0, x1, y1 = ark.getbbox()
w = x1 - x0
h = round(w * 0.46)
top = (y0 + y1) // 2 - h // 2
ark.crop((x0, top, x1, top + h)).resize((360, 166), Image.LANCZOS).save(f"{out}/ark.webp", quality=88, method=6)
