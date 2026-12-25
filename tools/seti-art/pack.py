"""Turns the rendered PNGs into the files the page loads (needs Pillow).

python tools/seti-art/pack.py <folder with the PNGs> cmd/server/web/seti
"""
import glob
import os
import re
import sys

from PIL import Image, ImageChops, ImageFilter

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
# three species, and the cards that show 레비아탄 or the lord, are painted with Gemini, not scenes
PAINTED = os.path.join(os.path.dirname(os.path.abspath(__file__)), "painted")
src, out = sys.argv[1:3]
os.makedirs(f"{out}/card", exist_ok=True)

HERE = os.path.dirname(PAINTED)


def behind(name, x, y, h, mirror, size):
    """The part of a painting that a card shows, going dark past its edges."""
    im = Image.open(f"{PAINTED}/{name}.jpg").convert("RGB")
    if mirror:
        im, x = im.transpose(Image.FLIP_LEFT_RIGHT), im.width - x
    w = h * size[0] / size[1]
    box = [round(v) for v in (x - w / 2, y - h / 2, x + w / 2, y + h / 2)]
    whole = Image.new("RGB", (box[2] - box[0], box[3] - box[1]), (8, 8, 13))
    soft = Image.new("L", im.size, 0)
    soft.paste(255, (130, 0 if box[1] >= 0 else 60, im.width - 130, im.height))
    whole.paste(im, (-box[0], -box[1]), soft.filter(ImageFilter.GaussianBlur(55)) if box[0] < 0 or box[2] > im.width or box[1] < 0 else None)
    return whole.resize(size, Image.LANCZOS)


# the cards that stand before a painting
OVER = {}
for block in re.split(r"^@", open(f"{HERE}/cards.txt", encoding="utf-8").read(), flags=re.M)[1:]:
    if m := re.search(r"^over (\S+) (\S+) (\S+) (\S+)( m)?$", block, re.M):
        OVER[block.split()[0]] = (m[1], float(m[2]), float(m[3]), float(m[4]), bool(m[5]))


def card(f):
    im, id = Image.open(f).convert("RGB"), os.path.basename(f)[5:-4]
    if id not in OVER or os.path.dirname(f) == PAINTED:
        return im
    mask = Image.open(f"{os.path.dirname(f)}/cardmask-{id}.png").convert("RGB")
    under = ImageChops.multiply(behind(*OVER[id], im.size), ImageChops.invert(mask))
    return ImageChops.screen(under, im)  # the light around the things falls on the painting


# one picture for every card, by its number
for f in glob.glob(f"{src}/card-*.png") + glob.glob(f"{PAINTED}/card-*.jpg"):
    card(f).save(f"{out}/card/{os.path.basename(f)[5:-4]}.webp", quality=80, method=6)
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
