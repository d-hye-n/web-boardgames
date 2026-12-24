#!/usr/bin/env python3
"""Build Korean-translated official Secret Hitler web assets (CC BY-NC-SA 4.0).

Original artwork & game by Mike Boxleiter, Tommy Maranges, Max Temkin,
and Mac Schubert (https://www.secrethitler.com).
Source PDFs and site SVGs are licensed under CC BY-NC-SA 4.0.
This script extracts the official Print & Play / site artwork, applies the
official retail screenprint color palette, and replaces English text with
Korean translations only. All generated files in cmd/server/web/secrethitler/
are distributed under CC BY-NC-SA 4.0.
"""

from __future__ import annotations

import argparse
import io
import os
import re
import subprocess
import sys
import tempfile
import urllib.request
from pathlib import Path

import numpy as np
import pymupdf
from PIL import Image, ImageDraw, ImageFilter, ImageFont, ImageOps

REPO_ROOT = Path(__file__).resolve().parents[2]
OUT_DIR = REPO_ROOT / "cmd" / "server" / "web" / "secrethitler"
EDGE_CANDIDATES = [
    r"C:\Program Files (x86)\Microsoft\Edge\Application\msedge.exe",
    r"C:\Program Files\Microsoft\Edge\Application\msedge.exe",
]

FONT_SANS_VF = r"C:\Windows\Fonts\NotoSansKR-VF.ttf"
FONT_SERIF_VF = r"C:\Windows\Fonts\NotoSerifKR-VF.ttf"
FONT_FALLBACK = r"C:\Windows\Fonts\malgunbd.ttf"

CREAM = (246, 231, 203)
INK = (35, 31, 32)
LIB_BLUE = (58, 132, 168)
LIB_DARK = (29, 70, 91)
FAS_RED = (203, 67, 45)
FAS_DEEP = (107, 29, 18)
BOX_CORAL = (241, 101, 75)
BOX_BAND = (159, 68, 53)
PILE_TAUPE = (110, 101, 90)
PILE_DARK = (74, 67, 59)


def load_font(path: str, size: int, weight: int = 900) -> ImageFont.FreeTypeFont:
    try:
        font = ImageFont.truetype(path, size)
        if hasattr(font, "set_variation_by_axes"):
            try:
                font.set_variation_by_axes([weight])
            except Exception:
                pass
        return font
    except Exception:
        return ImageFont.truetype(FONT_FALLBACK, size)


def sans(size: int, weight: int = 900) -> ImageFont.FreeTypeFont:
    return load_font(FONT_SANS_VF, size, weight)


def serif(size: int, weight: int = 900) -> ImageFont.FreeTypeFont:
    return load_font(FONT_SERIF_VF, size, weight)


def colorize(gray_img: Image.Image, stops: list[tuple[float, tuple[int, int, int]]]) -> Image.Image:
    """Map greyscale 0..255 smoothly across RGB stops so print textures stay crisp."""
    stops = sorted(stops, key=lambda s: s[0])
    xs = [s[0] for s in stops]
    lut_r = np.interp(np.arange(256), xs, [s[1][0] for s in stops])
    lut_g = np.interp(np.arange(256), xs, [s[1][1] for s in stops])
    lut_b = np.interp(np.arange(256), xs, [s[1][2] for s in stops])
    arr = np.asarray(gray_img.convert("L"), dtype=np.uint8)
    rgb = np.stack([lut_r[arr], lut_g[arr], lut_b[arr]], axis=-1).astype(np.uint8)
    return Image.fromarray(rgb, mode="RGB")


def alpha_from_outer_white(img: Image.Image, threshold: int = 248) -> Image.Image:
    """Flood-fill outer white margins to transparent while keeping interior cream intact."""
    rgba = img.convert("RGBA")
    arr = np.asarray(rgba).copy()
    h, w = arr.shape[:2]
    gray = arr[:, :, :3].mean(axis=2)
    is_bg = gray >= threshold
    visited = np.zeros((h, w), dtype=bool)
    stack = []
    for x in range(w):
        if is_bg[0, x]:
            stack.append((0, x))
        if is_bg[h - 1, x]:
            stack.append((h - 1, x))
    for y in range(h):
        if is_bg[y, 0]:
            stack.append((y, 0))
        if is_bg[y, w - 1]:
            stack.append((y, w - 1))
    while stack:
        y, x = stack.pop()
        if visited[y, x]:
            continue
        visited[y, x] = True
        arr[y, x, 3] = 0
        if y > 0 and not visited[y - 1, x] and is_bg[y - 1, x]:
            stack.append((y - 1, x))
        if y + 1 < h and not visited[y + 1, x] and is_bg[y + 1, x]:
            stack.append((y + 1, x))
        if x > 0 and not visited[y, x - 1] and is_bg[y, x - 1]:
            stack.append((y, x - 1))
        if x + 1 < w and not visited[y, x + 1] and is_bg[y, x + 1]:
            stack.append((y, x + 1))
    return Image.fromarray(arr, mode="RGBA")


def round_alpha(img: Image.Image, radius: int) -> Image.Image:
    rgba = img.convert("RGBA")
    w, h = rgba.size
    scale = 4
    mask = Image.new("L", (w * scale, h * scale), 0)
    d = ImageDraw.Draw(mask)
    d.rounded_rectangle((0, 0, w * scale - 1, h * scale - 1), radius=radius * scale, fill=255)
    mask = mask.resize((w, h), Image.LANCZOS)
    rgba.putalpha(mask)
    return rgba


def draw_centered_text(
    draw: ImageDraw.ImageDraw,
    box: tuple[int, int, int, int],
    text: str,
    font: ImageFont.FreeTypeFont,
    fill: tuple[int, int, int],
    line_spacing: int = 4,
    dy: int = 0,
) -> None:
    x0, y0, x1, y1 = box
    cx = (x0 + x1) / 2
    cy = (y0 + y1) / 2 + dy
    bb = draw.multiline_textbbox((0, 0), text, font=font, align="center", spacing=line_spacing)
    tw = bb[2] - bb[0]
    th = bb[3] - bb[1]
    draw.multiline_text(
        (cx - tw / 2 - bb[0], cy - th / 2 - bb[1]),
        text,
        font=font,
        fill=fill,
        align="center",
        spacing=line_spacing,
    )


def save_webp(img: Image.Image, name: str, size: tuple[int, int] | None = None, quality: int = 86) -> Path:
    OUT_DIR.mkdir(parents=True, exist_ok=True)
    out = img.resize(size, Image.LANCZOS) if size else img
    dest = OUT_DIR / name
    out.save(dest, format="WEBP", quality=quality, method=6)
    return dest


def extract_pnp_pages(pnp_path: Path) -> dict[int, Image.Image]:
    doc = pymupdf.open(str(pnp_path))
    pages: dict[int, Image.Image] = {}
    for pno in [2, 3, 4, 6, 7, 8, 9, 10, 11, 12, 13]:
        info = doc.extract_image(doc[pno - 1].get_images(full=True)[0][0])
        pages[pno] = Image.open(io.BytesIO(info["image"])).convert("L")
    return pages


def find_edge() -> str:
    for c in EDGE_CANDIDATES:
        if os.path.exists(c):
            return c
    raise FileNotFoundError("Microsoft Edge not found for rendering official site SVGs")


def render_html_png(html_path: Path, png_path: Path, width: int, height: int, scale: int = 2) -> None:
    edge = find_edge()
    with tempfile.TemporaryDirectory(prefix="sh-edge-") as prof:
        cmd = [
            edge,
            "--headless=new",
            f"--user-data-dir={prof}",
            f"--force-device-scale-factor={scale}",
            "--default-background-color=00000000",
            f"--window-size={width},{height}",
            f"--screenshot={png_path}",
            html_path.as_uri(),
        ]
        subprocess.run(cmd, check=True, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)


def ensure_sources(args: argparse.Namespace, work: Path) -> tuple[Path, Path, Path, Path]:
    pnp = Path(args.pnp) if args.pnp else work / "pnp.pdf"
    rules = Path(args.rules) if args.rules else work / "rules.pdf"
    site_html = Path(args.site_html) if args.site_html else work / "site.html"
    site_css = Path(args.site_css) if args.site_css else work / "secret.css"

    urls = [
        (pnp, "https://www.secrethitler.com/assets/Secret_Hitler_Print_and_Play.pdf"),
        (rules, "https://www.secrethitler.com/assets/Secret_Hitler_Rules.pdf"),
        (site_html, "https://www.secrethitler.com"),
        (site_css, "https://www.secrethitler.com/stylesheets/secret.css"),
    ]
    for path, url in urls:
        if not path.exists():
            path.parent.mkdir(parents=True, exist_ok=True)
            print(f"Downloading {url} -> {path}")
            urllib.request.urlretrieve(url, path)
    return pnp, rules, site_html, site_css


def build_box_and_icon(box_png: Path) -> tuple[Image.Image, Image.Image]:
    """Translate bottom band & interior text on the official box SVG render and crop icon."""
    raw = Image.open(box_png).convert("RGBA")
    w, h = raw.size  # expected ~2560 x 1322
    sx = w / 2560.0
    sy = h / 1322.0

    # Icon centerpiece: official cream skull & coiled black snake on coral-vermilion.
    icon_crop = raw.crop((int(945 * sx), int(155 * sy), int(1835 * sx), int(1045 * sy)))
    icon_rgb = Image.new("RGBA", icon_crop.size, (*BOX_CORAL, 255))
    icon_rgb.alpha_composite(icon_crop)
    icon_sq = icon_rgb.resize((160, 160), Image.LANCZOS)
    # Subtle dark charcoal framing rim to match the box trim at 30-40px catalog scale.
    idraw = ImageDraw.Draw(icon_sq)
    idraw.rounded_rectangle((1, 1, 158, 158), radius=35, outline=(*INK, 230), width=5)
    icon_final = round_alpha(icon_sq, 36)

    # Create Korean-translated box illustration on clean opaque canvas.
    box = raw.copy()
    d = ImageDraw.Draw(box)

    # 1. Translate tiny "PRESIDENT" ribbon (tilted ~-6 deg) cleanly over cream ribbon.
    rib_x0, rib_y0, rib_x1, rib_y1 = int(532 * sx), int(350 * sy), int(964 * sx), int(424 * sy)
    rib_layer = Image.new("RGBA", (int(445 * sx), int(76 * sy)), (0, 0, 0, 0))
    rd = ImageDraw.Draw(rib_layer)
    rd.rectangle((0, 0, rib_layer.width - 1, rib_layer.height - 1), fill=(*CREAM, 255))
    draw_centered_text(
        rd,
        (0, 0, rib_layer.width, rib_layer.height),
        "대 통 령",
        sans(int(44 * sy), 900),
        (216, 126, 98, 255),
    )
    rib_rot = rib_layer.rotate(5.0, resample=Image.BICUBIC, expand=True)
    # Keep ribbon overlay centered on the original tilted label without spilling.
    rcx = (rib_x0 + rib_x1) // 2
    rcy = (rib_y0 + rib_y1) // 2
    box.alpha_composite(rib_rot, (rcx - rib_rot.width // 2, rcy - rib_rot.height // 2))

    # 2. Translate tilted "BALLOT / JA / NEIN" card on the right.
    bal = Image.new("RGBA", (int(156 * sx), int(218 * sy)), (0, 0, 0, 0))
    bd = ImageDraw.Draw(bal)
    bd.rectangle((0, 0, bal.width - 1, bal.height - 1), fill=(*CREAM, 255))
    bd.text((int(26 * sx), int(22 * sy)), "투표용지", font=sans(int(27 * sy), 900), fill=(214, 108, 86, 255))
    bd.rectangle((int(14 * sx), int(84 * sy), int(44 * sx), int(114 * sy)), outline=(214, 108, 86, 255), width=3)
    bd.line((int(16 * sx), int(99 * sy), int(28 * sx), int(112 * sy), int(48 * sx), int(79 * sy)), fill=(*INK, 255), width=5)
    bd.text((int(54 * sx), int(81 * sy)), "찬성", font=sans(int(34 * sy), 900), fill=(214, 108, 86, 255))
    bd.rectangle((int(14 * sx), int(146 * sy), int(44 * sx), int(176 * sy)), outline=(214, 108, 86, 255), width=3)
    bd.text((int(54 * sx), int(143 * sy)), "반대", font=sans(int(34 * sy), 900), fill=(214, 108, 86, 255))
    bal_rot = bal.rotate(-17.5, resample=Image.BICUBIC, expand=True)
    # Mask precisely onto the cream area of the ballot paper.
    box.alpha_composite(bal_rot, (int(2028 * sx), int(356 * sy)))

    # 3. Bottom band Korean translations (matching exact box strip colors).
    # Sample exact band color from clean pixel inside bottom strip.
    band_px = box.getpixel((int(600 * sx), int(1120 * sy)))[:3]
    pill_px = box.getpixel((int(1000 * sx), int(1042 * sy)))[:3]
    # Top pill: "CAN YOU FIND AND STOP THE..."
    d.rounded_rectangle(
        (int(976 * sx), int(1022 * sy), int(1588 * sx), int(1062 * sy)),
        radius=int(8 * sy),
        fill=(*pill_px, 255),
    )
    draw_centered_text(
        d,
        (int(976 * sx), int(1022 * sy), int(1588 * sx), int(1062 * sy)),
        "숨어든 파시스트와 히틀러를 찾아 막아라",
        sans(int(24 * sy), 800),
        (78, 52, 46, 255),
    )

    # Left dark stamp interior: "PARLIAMENTARY PROCEDURE!"
    d.rectangle((int(128 * sx), int(1098 * sy), int(514 * sx), int(1192 * sy)), fill=(63, 60, 58, 255))
    draw_centered_text(
        d,
        (int(128 * sx), int(1098 * sy), int(514 * sx), int(1192 * sy)),
        "의회 정치\n추리 게임!",
        sans(int(31 * sy), 900),
        (203, 189, 165, 255),
        line_spacing=4,
    )

    # Center 3D block title: "시크릿 [💀] 히틀러"
    d.rectangle((int(640 * sx), int(1070 * sy), int(1920 * sx), int(1240 * sy)), fill=(*band_px, 255))
    # Preserve a crisp miniature skull badge between 시크릿 and 히틀러.
    title_font = sans(int(114 * sy), 900)
    left_txt = "시크릿"
    right_txt = "히틀러"
    lb = d.textbbox((0, 0), left_txt, font=title_font)
    rb = d.textbbox((0, 0), right_txt, font=title_font)
    lw, lh = lb[2] - lb[0], lb[3] - lb[1]
    rw = rb[2] - rb[0]
    skull_gap = int(96 * sx)
    total_w = lw + skull_gap + rw
    tx0 = int(1280 * sx - total_w / 2)
    ty0 = int(1142 * sy - lh / 2) - lb[1]

    # Extruded dark block shadow (tilted diagonally like the original 3D logo).
    shadow_col = (60, 56, 54, 255)
    for step in range(int(14 * sy), 0, -1):
        d.text((tx0 + step, ty0 + step), left_txt, font=title_font, fill=shadow_col)
        d.text((tx0 + lw + skull_gap + step, ty0 + step), right_txt, font=title_font, fill=shadow_col)
    # Mini dark plaque connecting behind skull.
    sk_cx = tx0 + lw + skull_gap // 2
    sk_cy = int(1146 * sy)
    d.ellipse((sk_cx - int(32 * sx), sk_cy - int(32 * sy), sk_cx + int(32 * sx), sk_cy + int(32 * sy)), fill=shadow_col)
    # Cream foreground title text.
    d.text((tx0, ty0), left_txt, font=title_font, fill=(214, 198, 172, 255))
    d.text((tx0 + lw + skull_gap, ty0), right_txt, font=title_font, fill=(214, 198, 172, 255))
    # Mini cream skull emblem.
    d.ellipse((sk_cx - int(22 * sx), sk_cy - int(22 * sy), sk_cx + int(22 * sx), sk_cy + int(16 * sy)), fill=(214, 198, 172, 255))
    d.rectangle((sk_cx - int(13 * sx), sk_cy + int(4 * sy), sk_cx + int(13 * sx), sk_cy + int(22 * sy)), fill=(214, 198, 172, 255))
    d.ellipse((sk_cx - int(13 * sx), sk_cy - int(8 * sy), sk_cx - int(3 * sx), sk_cy + int(3 * sy)), fill=shadow_col)
    d.ellipse((sk_cx + int(3 * sx), sk_cy - int(8 * sy), sk_cx + int(13 * sx), sk_cy + int(3 * sy)), fill=shadow_col)

    # Right specs labels: "5-10인", "17세 이상", "30-45분"
    d.rectangle((int(2238 * sx), int(1082 * sy), int(2485 * sx), int(1218 * sy)), fill=(*band_px, 255))
    spec_font = sans(int(24 * sy), 800)
    spec_col = (214, 198, 172, 255)
    d.text((int(2252 * sx), int(1089 * sy)), "5-10인 플레이", font=spec_font, fill=spec_col)
    d.text((int(2252 * sx), int(1131 * sy)), "17세 이상", font=spec_font, fill=spec_col)
    d.text((int(2252 * sx), int(1173 * sy)), "30-45분", font=spec_font, fill=spec_col)

    box_rgb = Image.new("RGB", box.size, BOX_CORAL)
    box_rgb.paste(box, mask=box.split()[3])
    return box_rgb, icon_final


def build_board_liberal(p10: Image.Image) -> Image.Image:
    bl = p10.crop((1650, 218, 3149, 2328)).transpose(Image.ROTATE_270)
    br = p10.crop((146, 218, 1645, 2328)).transpose(Image.ROTATE_90)
    canvas = Image.new("L", (bl.width + br.width, bl.height), 255)
    canvas.paste(bl, (0, 0))
    canvas.paste(br, (bl.width, 0))
    a = np.asarray(canvas)
    ys, xs = np.where(a < 180)
    cropped = canvas.crop((int(xs.min()), int(ys.min()), int(xs.max()) + 1, int(ys.max()) + 1))

    # Colorize using official Liberal Teal-Blue & Warm Cream palette.
    img = colorize(cropped, [(60, LIB_DARK), (145, LIB_BLUE), (175, (72, 147, 182)), (255, CREAM)])
    rgb = np.asarray(img)
    left_teal = tuple(int(v) for v in rgb[500, 45])
    right_teal = tuple(int(v) for v in rgb[500, 3935])
    d = ImageDraw.Draw(img)

    # Top header cutout: LIBERAL -> 자유주의 (extend to y=210 to remove bottom serif bar).
    d.rectangle((1568, 36, 2388, 210), fill=CREAM)
    draw_centered_text(d, (1568, 36, 2388, 204), "자유주의", sans(144, 900), LIB_BLUE, dy=-4)

    # Left DRAW PILE wing: sample exact wing teal so the patch is seamless.
    d.rectangle((66, 340, 306, 920), fill=left_teal)
    draw_centered_text(d, (66, 380, 306, 880), "법률\n덱", sans(78, 900), CREAM, line_spacing=24)

    # Right DISCARD PILE wing: erase through y=965 to remove stray sliver.
    d.rectangle((3684, 310, 3924, 965), fill=right_teal)
    draw_centered_text(d, (3684, 380, 3924, 880), "버린\n더미", sans(72, 900), CREAM, line_spacing=24)

    # Bottom Election Tracker labels (erase full inner width inside brackets).
    d.rectangle((886, 1084, 1228, 1200), fill=CREAM)
    draw_centered_text(d, (886, 1084, 1228, 1200), "선거\n트래커", sans(42, 900), LIB_DARK, line_spacing=4)

    for fx0, fx1 in [(1468, 1598), (1860, 1990), (2250, 2380)]:
        d.rectangle((fx0, 1106, fx1, 1168), fill=CREAM)
        draw_centered_text(d, (fx0, 1106, fx1, 1168), "부결", sans(42, 900), LIB_DARK, dy=-2)

    d.rectangle((2634, 1084, 3082, 1200), fill=CREAM)
    draw_centered_text(d, (2634, 1084, 3082, 1200), "맨 위 법률\n강제 제정", sans(41, 900), LIB_DARK, line_spacing=5)

    return img


def fill_white_pill_interior(arr_gray: np.ndarray, rgb: np.ndarray, x0: int, y0: int, x1: int, y1: int, fill_col: tuple[int, int, int], thresh: int = 215) -> None:
    """Erase text inside a bright pill bar while preserving rounded edges."""
    region = arr_gray[y0:y1, x0:x1]
    # Include bright background AND thin dark text glyphs strictly between pill top & bottom.
    # Determine inner rectangle safely from columns/rows with >85% bright pixels.
    bright_cols = np.where((region > thresh).mean(axis=0) > 0.45)[0]
    if len(bright_cols) == 0:
        return
    px0, px1 = x0 + int(bright_cols[0]), x0 + int(bright_cols[-1])
    rgb[y0:y1, px0:px1] = fill_col


def build_board_fascist(page: Image.Image, player_label: str, slot_texts: dict[int, str]) -> Image.Image:
    fl = page.crop((146, 218, 1645, 2328)).transpose(Image.ROTATE_270)
    fr = page.crop((1650, 218, 3149, 2328)).transpose(Image.ROTATE_90)
    canvas = Image.new("L", (fl.width + fr.width, fl.height), 255)
    canvas.paste(fl, (0, 0))
    canvas.paste(fr, (fl.width, 0))
    a = np.asarray(canvas)
    ys, xs = np.where(a < 180)
    cropped = canvas.crop((int(xs.min()), int(ys.min()), int(xs.max()) + 1, int(ys.max()) + 1))
    arr_gray = np.asarray(cropped)

    img = colorize(cropped, [(55, FAS_DEEP), (138, (170, 50, 34)), (175, FAS_RED), (255, CREAM)])
    rgb = np.asarray(img).copy()

    # Keep top header & danger bar & bottom bar cleanly painted with CREAM without touching frames.
    rgb[36:210, 1574:2386] = CREAM
    # Danger pill bar interior above slots 4-6 (exact cream pill lies at y=302..348).
    rgb[302:348, 2065:3662] = CREAM
    # Detect bottom player-count cream bar dynamically for 5-6 / 7-8 / 9-10 widths.
    bar_ws = np.where(arr_gray[1118, :] > 235)[0]
    segs = []
    for x in bar_ws:
        if not segs or x - segs[-1][1] > 10:
            segs.append([int(x), int(x)])
        else:
            segs[-1][1] = int(x)
    bx0, bx1 = max(segs, key=lambda s: s[1] - s[0])
    rgb[1120:1174, bx0 + 4 : bx1 - 4] = CREAM

    img = Image.fromarray(rgb, mode="RGB")
    d = ImageDraw.Draw(img)

    # Top title: FASCIST -> 파시스트
    draw_centered_text(d, (1574, 36, 2386, 204), "파시스트", sans(144, 900), FAS_RED, dy=-4)

    # Danger Zone bar: FASCISTS WIN IF HITLER IS ELECTED CHANCELLOR
    draw_centered_text(
        d,
        (2065, 302, 3662, 348),
        "히틀러가 수상으로 선출되면 파시스트 즉시 승리",
        sans(33, 900),
        FAS_DEEP,
        dy=-1,
    )

    # Power slot captions (icons stay completely above y=700).
    for slot_idx, caption in slot_texts.items():
        sx0 = 265 + slot_idx * 582
        sx1 = sx0 + 510
        if slot_idx < 3:
            # Cream card background, dark crimson text.
            d.rectangle((sx0, 718, sx1, 938), fill=CREAM)
            draw_centered_text(d, (sx0 + 16, 720, sx1 - 16, 920), caption, sans(40, 900), FAS_DEEP, line_spacing=8)
        else:
            # Dark crimson background, cream text (stay well below bullets ending ~670).
            bg_dark = tuple(int(v) for v in rgb[820, sx0 + 15])
            d.rectangle((sx0, 718, sx1, 956), fill=bg_dark)
            draw_centered_text(d, (sx0 + 16, 720, sx1 - 16, 948), caption, sans(39, 900), CREAM, line_spacing=8)

    # Bottom player-count bar.
    draw_centered_text(d, (bx0 + 8, 1120, bx1 - 8, 1174), player_label, sans(32, 900), FAS_DEEP, dy=-1)

    return img


def build_policy_tile(gray_crop: Image.Image, is_liberal: bool) -> Image.Image:
    ink = LIB_BLUE if is_liberal else FAS_RED
    dark = LIB_DARK if is_liberal else FAS_DEEP
    img = colorize(gray_crop, [(130, dark), (144, ink), (255, CREAM)])
    d = ImageDraw.Draw(img)

    title = "자유주의" if is_liberal else "파시스트"
    # Replace LIBERAL / FASCIST (y=292..386, x=68..452).
    d.rectangle((66, 290, 456, 386), fill=CREAM)
    draw_centered_text(d, (66, 290, 456, 386), title, sans(84, 900), ink, dy=-3)

    # Replace ARTICLE (left of the 3 horizontal bars).
    d.rectangle((90, 412, 336, 470), fill=CREAM)
    draw_centered_text(d, (92, 412, 334, 470), "법  률", sans(44, 900), ink, dy=-2)

    return alpha_from_outer_white(round_alpha(img, 24), threshold=250) if False else alpha_from_outer_white(img, threshold=250)


def build_tile_clean(gray_crop: Image.Image, is_liberal: bool) -> Image.Image:
    # Make outer white margin transparent before drawing cream text box.
    rgba = alpha_from_outer_white(colorize(gray_crop, [(130, LIB_DARK if is_liberal else FAS_DEEP), (144, LIB_BLUE if is_liberal else FAS_RED), (255, CREAM)]), threshold=245)
    # Wait: threshold on RGB mean — CREAM mean is (246+231+203)/3 = 226.7, so alpha_from_outer_white needs a gray mask!
    arr_g = np.asarray(gray_crop)
    h, w = arr_g.shape
    mask = arr_g >= 246
    vis = np.zeros((h, w), dtype=bool)
    stack = [(0, x) for x in range(w) if mask[0, x]] + [(h - 1, x) for x in range(w) if mask[h - 1, x]]
    stack += [(y, 0) for y in range(h) if mask[y, 0]] + [(y, w - 1) for y in range(h) if mask[y, w - 1]]
    while stack:
        y, x = stack.pop()
        if vis[y, x]:
            continue
        vis[y, x] = True
        if y > 0 and not vis[y - 1, x] and mask[y - 1, x]:
            stack.append((y - 1, x))
        if y + 1 < h and not vis[y + 1, x] and mask[y + 1, x]:
            stack.append((y + 1, x))
        if x > 0 and not vis[y, x - 1] and mask[y, x - 1]:
            stack.append((y, x - 1))
        if x + 1 < w and not vis[y, x + 1] and mask[y, x + 1]:
            stack.append((y, x + 1))

    ink = LIB_BLUE if is_liberal else FAS_RED
    dark = LIB_DARK if is_liberal else FAS_DEEP
    img = colorize(gray_crop, [(130, dark), (144, ink), (255, CREAM)])
    d = ImageDraw.Draw(img)
    title = "자유주의" if is_liberal else "파시스트"
    d.rectangle((66, 290, 456, 386), fill=CREAM)
    draw_centered_text(d, (66, 290, 456, 386), title, sans(86, 900), ink, dy=-3)
    d.rectangle((92, 412, 336, 470), fill=CREAM)
    draw_centered_text(d, (92, 412, 334, 470), "법  률", sans(44, 900), ink, dy=-2)

    out = img.convert("RGBA")
    arr_out = np.asarray(out).copy()
    arr_out[vis, 3] = 0
    # Cut lines of the neighbouring tiles at the very edge of the crop.
    arr_out[:6, :, 3] = arr_out[-6:, :, 3] = 0
    arr_out[:, :6, 3] = arr_out[:, -6:, 3] = 0
    return Image.fromarray(arr_out, mode="RGBA")


def build_board_tile(tile: Image.Image, is_liberal: bool) -> Image.Image:
    """The policy tile as it lies on the board: no worn margin, so it covers its whole slot."""
    ink = LIB_BLUE if is_liberal else FAS_RED
    base = Image.new("RGBA", tile.size, (*ink, 255))
    base.alpha_composite(tile)
    d = ImageDraw.Draw(base)
    w, h = tile.size
    k = w / 320
    left, top, right, bottom = [v * k for v in ((51, 53, 267, 409) if is_liberal else (49, 49, 264, 405))]
    d.rectangle((0, 0, w, top), fill=ink)
    d.rectangle((0, bottom, w, h), fill=ink)
    for y0, y1 in ((0, 177 * k), (238 * k, h)):  # the name band sticks out of the sheet
        d.rectangle((0, y0, left, y1), fill=ink)
        d.rectangle((right, y0, w, y1), fill=ink)
    d.rectangle((0, 0, 40 * k, h), fill=ink)
    d.rectangle((280 * k, 0, w, h), fill=ink)
    margin = 26 * k
    return round_alpha(base.crop((int(margin), int(top - 22 * k), int(w - margin), int(bottom + 22 * k))), 14)


def build_ballot(gray_crop: Image.Image, is_yes: bool) -> Image.Image:
    # Crop outer white margins tight to dark ballot border.
    arr = np.asarray(gray_crop)
    ys, xs = np.where(arr < 200)
    cropped = gray_crop.crop((int(xs.min()), int(ys.min()), int(xs.max()) + 1, int(ys.max()) + 1))
    img = colorize(cropped, [(60, INK), (255, CREAM)])
    d = ImageDraw.Draw(img)
    h, w = img.height, img.width
    if is_yes:
        # Erase all of "(YES)" beneath "a", right of the "j" curl.
        d.rectangle((int(w * 0.413), int(h * 0.748), int(w * 0.61), int(h * 0.86)), fill=CREAM)
        draw_centered_text(d, (int(w * 0.413), int(h * 0.75), int(w * 0.61), int(h * 0.86)), "(찬성)", sans(46, 900), INK)
    else:
        # Erase only "(NO)" centered under "nein", in the card's own printed black.
        d.rectangle((int(w * 0.41), int(h * 0.74), int(w * 0.64), int(h * 0.86)), fill=img.getpixel((int(w * 0.38), int(h * 0.80))))
        draw_centered_text(d, (int(w * 0.40), int(h * 0.73), int(w * 0.65), int(h * 0.86)), "(반대)", sans(48, 900), CREAM)
    return round_alpha(img, 18)


def largest_dark_shape(gray: np.ndarray) -> np.ndarray:
    """Mask of the biggest connected dark shape: the ribbon's outline without the letters on it."""
    dark = gray < 150
    seen = np.zeros_like(dark)
    best: list[tuple[int, int]] = []
    h, w = dark.shape
    for sy, sx in zip(*np.where(dark)):
        if seen[sy, sx]:
            continue
        seen[sy, sx] = True
        shape = [(sy, sx)]
        for y, x in shape:  # grows while it is walked
            for ny, nx in ((y - 1, x), (y + 1, x), (y, x - 1), (y, x + 1)):
                if 0 <= ny < h and 0 <= nx < w and dark[ny, nx] and not seen[ny, nx]:
                    seen[ny, nx] = True
                    shape.append((ny, nx))
        if len(shape) > len(best):
            best = shape
    out = np.zeros_like(dark)
    out[tuple(np.array(best).T)] = True
    return out


def cut_outside(img: Image.Image, gray: np.ndarray) -> Image.Image:
    """Transparent paper outside the ornament's outer edge."""
    paper = Image.fromarray(np.where(gray > 150, 255, 0).astype(np.uint8))
    paper = ImageOps.expand(paper, 1, 255)
    ImageDraw.floodfill(paper, (0, 0), 128)
    alpha = np.where(np.asarray(paper)[1:-1, 1:-1] == 128, 0, 255).astype(np.uint8)
    out = img.convert("RGBA")
    out.putalpha(Image.fromarray(alpha))
    return out


def build_placard(gray_crop: Image.Image, is_president: bool) -> Image.Image:
    """The official placard with its ornaments, made shorter: two or three Korean
    letters need less room than PRESIDENT and CHANCELLOR, and stay readable small."""
    rot = gray_crop.transpose(Image.ROTATE_270)
    if is_president:
        a = np.asarray(rot)
        ys, xs = np.where(a < 200)
        a = a[ys.min() : ys.max() + 1, xs.min() : xs.max() + 1].copy()
        # Ribbon: nine folds, one every 154px. Keep the outer ones and one between.
        ribbon = a[140:492, 300:1800].copy()
        line = Image.fromarray((largest_dark_shape(ribbon) * 255).astype(np.uint8)).filter(ImageFilter.MaxFilter(7))
        ribbon[np.asarray(line) == 0] = 255
        ribbon = np.concatenate([ribbon[:, :320], ribbon[:, 320 + 154 * 6 :]], axis=1)
        # Woven double frame: cut its middle out of both axes.
        frame = a[50:576, 46:2032].copy()
        frame[42:-42, 42:-42] = 255
        fh, fw = ribbon.shape[0] + 100, ribbon.shape[1] + 110
        frame = np.concatenate([frame[:, : fw // 2], frame[:, fw // 2 - fw :]], axis=1)
        frame = np.concatenate([frame[: fh // 2], frame[fh // 2 - fh :]], axis=0)
        frame[50 : 50 + ribbon.shape[0], 55 : 55 + ribbon.shape[1]] = ribbon
        img = colorize(Image.fromarray(frame), [(62, INK), (255, CREAM)])
        d = ImageDraw.Draw(img)
        for ch, x in zip("대통령", (196, 374, 528)):
            draw_centered_text(d, (x - 90, 130, x + 90, 330), ch, serif(150, 900), INK, dy=-6)
        return cut_outside(img, frame)

    a = np.asarray(rot)[:, :].copy()
    ys, xs = np.where(a < 200)
    a = a[ys.min() : ys.max() + 1, xs.min() : xs.max() + 1][46:583, 41:2036].copy()
    ground = int(np.median(a[80:180, 300:1700]))
    a[90:-90, 90:-90] = ground  # CHANCELLOR and the worn spots around it
    # The scalloped edge repeats every 66.4px across and 67px down.
    cut = round(66.4 * 19)
    a = np.concatenate([a[:, :430], a[:, 430 + cut :]], axis=1)
    a = np.concatenate([a[:200], a[267:]], axis=0)
    img = colorize(Image.fromarray(a), [(61, INK), (255, CREAM)])
    d = ImageDraw.Draw(img)
    draw_centered_text(d, (60, 60, img.width - 60, img.height - 60), "수 상", sans(210, 900), CREAM, dy=-10)
    # A cream rim keeps the scallops visible on the dark table.
    return round_alpha(ImageOps.expand(img, 16, CREAM), 34)


def build_party_card(gray_crop: Image.Image, is_liberal: bool) -> Image.Image:
    ink = LIB_BLUE if is_liberal else FAS_RED
    dark = LIB_DARK if is_liberal else FAS_DEEP
    img = colorize(gray_crop, [(68, INK), (168, ink), (255, CREAM)])
    d = ImageDraw.Draw(img)

    # Top header: keep magnifying glass (x=224..322) and the dotted line (y>=150) untouched.
    d.rectangle((48, 82, 224, 143), fill=CREAM)
    draw_centered_text(d, (48, 80, 224, 132), "정당", sans(44, 900), INK, dy=-2)
    d.rectangle((328, 82, 698, 143), fill=CREAM)
    draw_centered_text(d, (328, 80, 698, 132), "당원증", sans(44, 900), INK, dy=-2)

    # Bottom banner: LIBERAL / FASCIST -> 자유주의 / 파시스트.
    label = "자유주의" if is_liberal else "파시스트"
    d.rectangle((110, 868, 636, 996), fill=CREAM)
    draw_centered_text(d, (110, 868, 636, 996), label, sans(98, 900), ink, dy=-4)

    return round_alpha(img, 24)


def build_pile_card(gray_crop: Image.Image, is_draw: bool) -> Image.Image:
    img = colorize(gray_crop, [(165, PILE_DARK), (176, PILE_TAUPE), (255, CREAM)])
    d = ImageDraw.Draw(img)

    # Inside folded white page icon (x=202..546, y=384..582).
    d.rectangle((202, 384, 546, 582), fill=CREAM)
    page_txt = "법률\n덱" if is_draw else "버린\n더미"
    draw_centered_text(d, (202, 384, 546, 582), page_txt, sans(78, 900), PILE_TAUPE, line_spacing=8)

    # Bottom label ("DRAW 3" -> "3장 뽑기", "DISCARD 2" -> "비공개 폐기").
    d.rectangle((165, 868, 580, 966), fill=PILE_TAUPE)
    bot_txt = "3장 뽑기" if is_draw else "비공개 폐기"
    draw_centered_text(d, (165, 868, 580, 966), bot_txt, sans(56, 900), CREAM, dy=-2)

    return round_alpha(img, 24)


def build_role_portrait(
    gray_crop: Image.Image,
    title: str,
    stops: list[tuple[float, tuple[int, int, int]]],
    bg_gray: int = 220,
    crown_kind: str = "",
) -> Image.Image:
    """Erase punched-out English header letters, restore smooth crown silhouette, and typeset Korean."""
    arr = np.asarray(gray_crop).copy()
    hdr = arr[52:290, 56:690]
    white = hdr > 228
    dilated = Image.fromarray((white * 255).astype(np.uint8)).filter(ImageFilter.MaxFilter(5))
    erase = (np.asarray(dilated) > 0) & (hdr > 195)
    hdr[erase] = bg_gray
    arr[52:290, 56:690] = hdr

    band = arr[150:290, 60:685]
    dark = band < 130
    dark_val = int(np.median(band[dark])) if dark.any() else 58

    # Replace the letter-shaped silhouette notch at the very top of each crown
    # with a smooth curve in the exact original dark grey level.
    clean = Image.fromarray(arr, mode="L")
    cd = ImageDraw.Draw(clean)
    if crown_kind == "liberal":
        # Clear letter-shaped notches above the pompadour sweep and draw a smooth hair crest.
        cd.rectangle((260, 150, 585, 224), fill=bg_gray)
        cd.ellipse((275, 206, 566, 358), fill=dark_val)
    elif crown_kind == "fascist":
        # Smooth angled officer cap crown peaking slightly on the right.
        cd.rectangle((250, 150, 650, 220), fill=bg_gray)
        cap_layer = Image.new("L", clean.size, 0)
        cap_d = ImageDraw.Draw(cap_layer)
        cap_d.rounded_rectangle((260, 198, 636, 340), radius=62, fill=255)
        cap_rot = cap_layer.rotate(10, center=(450, 290), resample=Image.BICUBIC)
        clean.paste(dark_val, (0, 0), cap_rot)
        # Re-clear anything above the top border frame just in case.
        cd.rectangle((0, 0, clean.width, 46), fill=255)
    elif crown_kind == "hitler":
        # Smooth angled officer cap crown peaking slightly left-of-center.
        cd.rectangle((160, 150, 630, 226), fill=bg_gray)
        cap_layer = Image.new("L", clean.size, 0)
        cap_d = ImageDraw.Draw(cap_layer)
        cap_d.rounded_rectangle((196, 202, 578, 342), radius=58, fill=255)
        cap_rot = cap_layer.rotate(-7, center=(388, 290), resample=Image.BICUBIC)
        clean.paste(dark_val, (0, 0), cap_rot)
        cd.rectangle((0, 0, clean.width, 46), fill=255)

    img = colorize(clean, stops)
    d = ImageDraw.Draw(img)

    # Set Korean title cleanly in the open sky above the healed crown.
    draw_centered_text(d, (60, 56, 685, 102), "당신의 비밀 역할", sans(36, 900), CREAM, dy=-2)
    draw_centered_text(d, (55, 98, 690, 198), title, sans(96, 900), CREAM, dy=-4)

    return round_alpha(img, 26)


def build_toad_portrait(toad_png: Path) -> Image.Image:
    """Colorize official secrethitler.com toad Fascist card and translate header."""
    raw = Image.open(toad_png).convert("L")
    arr = np.asarray(raw).copy()
    # Resize height to match 745x1044 role card proportion cleanly.
    h, w = arr.shape
    # Sample sky grey (~175) and toad crest dark (~90) in upper area.
    sky_val = int(np.median(arr[20:80, 20:100]))
    # Replace light cream English letters (>195) in y=0..460 with sky color.
    # For the tiny overlapping crest peak under "FASCIST" (y=340..460), keep dark crest intact.
    hdr = arr[0:480, :]
    white = hdr > 195
    dil = Image.fromarray((white * 255).astype(np.uint8)).filter(ImageFilter.MaxFilter(5))
    erase = (np.asarray(dil) > 0) & (hdr > 160)
    hdr[erase] = sky_val
    arr[0:480, :] = hdr

    # Slightly patch the clipped center spike of the toad crest where "SC" punched through.
    col_sky = Image.fromarray(arr, mode="L")
    img = colorize(
        col_sky,
        [(55, (36, 22, 20)), (105, (118, 44, 32)), (145, (165, 68, 50)), (sky_val, (216, 103, 78)), (255, CREAM)],
    )
    # Add matching cream frame border like the PnP role cards.
    framed = Image.new("RGB", (745, 1044), CREAM)
    inner = img.resize((675, 974), Image.LANCZOS)
    framed.paste(inner, (35, 35))
    d = ImageDraw.Draw(framed)
    draw_centered_text(d, (50, 62, 695, 126), "당신의 비밀 역할", sans(42, 900), CREAM, dy=-2)
    draw_centered_text(d, (50, 122, 695, 250), "파시스트", sans(112, 900), CREAM, dy=-6)
    return round_alpha(framed, 26)


def build_envelope(rules_path: Path) -> Image.Image:
    """Kraft manila secret envelope stamped with official rules cover emblem."""
    w, h = 360, 504
    base = Image.new("RGBA", (w, h), (213, 180, 121, 255))
    # Subtle kraft paper grain.
    rng = np.random.default_rng(1932)
    grain = rng.normal(0, 4.5, (h, w, 1))
    arr = np.clip(np.asarray(base, dtype=np.float32)[:, :, :3] + grain, 0, 255).astype(np.uint8)
    env = Image.fromarray(arr, mode="RGB").convert("RGBA")
    d = ImageDraw.Draw(env)

    # Outer envelope shadow rim & triangular flap.
    d.rounded_rectangle((6, 6, w - 7, h - 7), radius=18, outline=(128, 95, 50, 220), width=4)
    flap = [(10, 16), (w // 2, 168), (w - 10, 16)]
    d.polygon(flap, fill=(198, 163, 103, 255))
    d.line([(10, 16), (w // 2, 168), (w - 10, 16)], fill=(122, 89, 46, 220), width=3)
    # Red wax-like seal dot.
    d.ellipse((w // 2 - 22, 146, w // 2 + 22, 190), fill=(176, 48, 34, 255), outline=(107, 29, 18, 255), width=3)
    d.ellipse((w // 2 - 14, 154, w // 2 + 14, 182), outline=(246, 231, 203, 160), width=2)

    # Official skull + crossed sword & laurel + dove emblem from Rules PDF page 1!
    doc = pymupdf.open(str(rules_path))
    p1 = doc[0]
    rect = pymupdf.Rect(185, 575, 425, 705)
    pix = p1.get_pixmap(clip=rect, dpi=240, alpha=False)
    emb = Image.open(io.BytesIO(pix.tobytes("png"))).convert("L")
    # Convert dark emblem pixels into deep charcoal ink with transparent background.
    ea = np.asarray(emb)
    alpha_mask = np.clip((235 - ea.astype(np.float32)) * 2.2, 0, 255).astype(np.uint8)
    emb_rgba = Image.new("RGBA", emb.size, (*INK, 0))
    emb_rgba.putalpha(Image.fromarray(alpha_mask))
    emb_rgba.thumbnail((250, 150), Image.LANCZOS)
    env.alpha_composite(emb_rgba, ((w - emb_rgba.width) // 2, 212))

    # Stamp box below emblem.
    d.rounded_rectangle((36, 368, w - 36, 456), radius=10, outline=(*FAS_DEEP, 230), width=4)
    draw_centered_text(d, (36, 372, w - 36, 422), "시크릿 히틀러", sans(34, 900), FAS_DEEP)
    draw_centered_text(d, (36, 418, w - 36, 454), "극비 정체 봉투", sans(20, 900), INK)

    return round_alpha(env, 20)


def make_contact_sheet(dest: Path) -> None:
    """Create a visual review sheet of all 21 generated assets."""
    names = sorted(p.name for p in OUT_DIR.glob("*.webp"))
    sheet = Image.new("RGB", (1920, 1560), (48, 42, 40))
    d = ImageDraw.Draw(sheet)
    x, y, row_h = 20, 20, 0
    for nm in names:
        im = Image.open(OUT_DIR / nm).convert("RGBA")
        # Size boards wide, cards compact.
        max_w = 600 if nm.startswith("board-") or nm == "box.webp" else 220
        max_h = 220
        th = im.copy()
        th.thumbnail((max_w, max_h), Image.LANCZOS)
        if x + th.width + 20 > sheet.width:
            x = 20
            y += row_h + 38
            row_h = 0
        # Checker-free warm dark tile backdrop.
        d.rectangle((x - 4, y - 4, x + th.width + 4, y + th.height + 24), fill=(72, 65, 62))
        bg = Image.new("RGBA", th.size, (72, 65, 62, 255))
        bg.alpha_composite(th)
        sheet.paste(bg.convert("RGB"), (x, y))
        d.text((x, y + th.height + 4), nm, font=sans(14, 700), fill=CREAM)
        x += th.width + 22
        row_h = max(row_h, th.height)
    dest.parent.mkdir(parents=True, exist_ok=True)
    sheet.save(dest)
    print("Preview contact sheet:", dest)


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--work-dir", default=str(Path(tempfile.gettempdir()) / "sh-art-work"))
    ap.add_argument("--pnp")
    ap.add_argument("--rules")
    ap.add_argument("--site-html")
    ap.add_argument("--site-css")
    ap.add_argument("--preview")
    args = ap.parse_args()

    work = Path(args.work_dir)
    work.mkdir(parents=True, exist_ok=True)
    pnp_path, rules_path, site_html, site_css = ensure_sources(args, work)

    # Render official site SVGs (box cover & toad Fascist portrait) via headless Edge.
    html = site_html.read_text(encoding="utf-8", errors="ignore")
    css = site_css.read_text(encoding="utf-8", errors="ignore")
    svgs = re.findall(r"<svg[^>]*>.*?</svg>", html, re.S)
    if len(svgs) < 2:
        raise RuntimeError("Could not find official box & toad SVGs on secrethitler.com")

    box_html = work / "box_render.html"
    toad_html = work / "toad_render.html"
    box_png = work / "box_raw.png"
    toad_png = work / "toad_raw.png"

    for out_html, svg, rw, rh in [(box_html, svgs[0], 1280, 661), (toad_html, svgs[1], 640, 935)]:
        s = re.sub(r"width='[^']*'", f"width='{rw}'", svg, count=1)
        s = re.sub(r"height='[^']*'", f"height='{rh}'", s, count=1)
        out_html.write_text(
            f"<!doctype html><html><head><meta charset='utf-8'><style>{css} html,body{{margin:0;padding:0;background:transparent!important;overflow:hidden;}} svg{{display:block;}}</style></head><body>{s}</body></html>",
            encoding="utf-8",
        )
    if not box_png.exists():
        render_html_png(box_html, box_png, 1280, 661, scale=2)
    if not toad_png.exists():
        render_html_png(toad_html, toad_png, 640, 935, scale=2)

    pages = extract_pnp_pages(pnp_path)

    # 1. Box illustration & catalog icon (대표 이미지)
    box_img, icon_img = build_box_and_icon(box_png)
    save_webp(box_img, "box.webp", (960, 496), quality=86)
    save_webp(icon_img, "icon.webp", (160, 160), quality=90)

    # 2. Boards (Liberal + Fascist 5-6 / 7-8 / 9-10)
    save_webp(build_board_liberal(pages[10]), "board-liberal.webp", (1600, 506), quality=86)
    save_webp(
        build_board_fascist(
            pages[11],
            "5-6인용: 파시스트 1명 + 히틀러 · 히틀러도 파시스트가 누구인지 압니다.",
            {
                2: "대통령이 덱 맨 위\n법률 3장을 확인합니다.",
                3: "대통령이 반드시\n한 명을 처형합니다.",
                4: "대통령이 반드시\n한 명을 처형합니다.\n거부권이 해금됩니다.",
            },
        ),
        "board-fascist-56.webp",
        (1600, 508),
        quality=86,
    )
    save_webp(
        build_board_fascist(
            pages[12],
            "7-8인용: 파시스트 2명 + 히틀러 · 히틀러는 파시스트가 누구인지 모릅니다.",
            {
                1: "대통령이 한 명의\n당적 카드를 조사합니다.",
                2: "대통령이 다음\n대통령 후보를 지목합니다.",
                3: "대통령이 반드시\n한 명을 처형합니다.",
                4: "대통령이 반드시\n한 명을 처형합니다.\n거부권이 해금됩니다.",
            },
        ),
        "board-fascist-78.webp",
        (1600, 508),
        quality=86,
    )
    save_webp(
        build_board_fascist(
            pages[13],
            "9-10인용: 파시스트 3명 + 히틀러 · 히틀러는 파시스트가 누구인지 모릅니다.",
            {
                0: "대통령이 한 명의\n당적 카드를 조사합니다.",
                1: "대통령이 한 명의\n당적 카드를 조사합니다.",
                2: "대통령이 다음\n대통령 후보를 지목합니다.",
                3: "대통령이 반드시\n한 명을 처형합니다.",
                4: "대통령이 반드시\n한 명을 처형합니다.\n거부권이 해금됩니다.",
            },
        ),
        "board-fascist-910.webp",
        (1600, 508),
        quality=86,
    )

    # 3. Policy tiles
    tile_lib = build_tile_clean(pages[4].crop((1253, 572, 1774, 1319)), True)
    tile_fas = build_tile_clean(pages[2].crop((415, 228, 1161, 750)).transpose(Image.ROTATE_270), False)
    save_webp(tile_lib, "tile-liberal.webp", (320, 458), quality=88)
    save_webp(tile_fas, "tile-fascist.webp", (320, 458), quality=88)
    save_webp(build_board_tile(tile_lib, True), "tile-liberal-board.webp", (288, 392), quality=88)
    save_webp(build_board_tile(tile_fas, False), "tile-fascist-board.webp", (288, 392), quality=88)

    # 4. Draw & Discard pile cards
    save_webp(build_pile_card(pages[8].crop((902, 1276, 1647, 2320)), True), "pile-draw.webp", (320, 448), quality=84)
    save_webp(build_pile_card(pages[8].crop((902, 228, 1647, 1272)), False), "pile-discard.webp", (320, 448), quality=84)

    # 5. Party membership cards
    save_webp(build_party_card(pages[9].crop((1651, 228, 2396, 1272)), True), "party-liberal.webp", (360, 504), quality=86)
    save_webp(build_party_card(pages[9].crop((153, 228, 898, 1272)), False), "party-fascist.webp", (360, 504), quality=86)

    # 6. Secret Role portrait cards
    save_webp(
        build_role_portrait(
            pages[7].crop((153, 228, 898, 1272)),
            "자유주의자",
            [(58, (27, 45, 56)), (140, (53, 107, 133)), (220, (102, 172, 200)), (255, CREAM)],
            crown_kind="liberal",
        ),
        "role-liberal.webp",
        (380, 532),
        quality=86,
    )
    save_webp(
        build_role_portrait(
            pages[8].crop((2400, 228, 3145, 1272)),
            "파시스트",
            [(58, (36, 22, 20)), (130, (125, 48, 34)), (220, (216, 103, 78)), (255, CREAM)],
            crown_kind="fascist",
        ),
        "role-fascist.webp",
        (380, 532),
        quality=86,
    )
    save_webp(build_toad_portrait(toad_png), "role-fascist-toad.webp", (380, 532), quality=86)
    save_webp(
        build_role_portrait(
            pages[8].crop((1651, 228, 2396, 1272)),
            "히틀러",
            [(58, (25, 14, 14)), (120, (92, 27, 19)), (220, (182, 55, 38)), (255, CREAM)],
            crown_kind="hitler",
        ),
        "role-hitler.webp",
        (380, 532),
        quality=86,
    )

    # 7. Secret Envelope
    save_webp(build_envelope(rules_path), "envelope.webp", (360, 504), quality=86)

    # 8. Ballots
    save_webp(build_ballot(pages[4].crop((153, 228, 898, 1272)).transpose(Image.ROTATE_270), True), "ballot-ja.webp", (440, 314), quality=86)
    save_webp(build_ballot(pages[6].crop((153, 228, 898, 1272)).transpose(Image.ROTATE_270), False), "ballot-nein.webp", (440, 314), quality=86)

    # 9. Placards
    save_webp(build_placard(pages[3].crop((2305, 277, 2940, 2353)), True), "placard-president.webp", (300, 198), quality=90)
    save_webp(build_placard(pages[3].crop((1081, 277, 1705, 2353)), False), "placard-chancellor.webp", (300, 194), quality=90)

    total = 0
    for p in sorted(OUT_DIR.glob("*.webp")):
        sz = p.stat().st_size
        total += sz
        print(f"  {p.name:26s} {sz // 1024:4d} KB")
    print(f"TOTAL: {len(list(OUT_DIR.glob('*.webp')))} files, {total / 1024:.1f} KB")

    if args.preview:
        make_contact_sheet(Path(args.preview))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
