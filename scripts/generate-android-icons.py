#!/usr/bin/env python3
"""Generate Android launcher icons for MedHabit.

The adaptive icon uses a cream background and the flower-and-capsule mark
as foreground. Legacy PNGs are kept for launchers that do not support
adaptive icons.

Usage:
    python3 scripts/generate-android-icons.py

Requires Pillow and CairoSVG. The generated files are committed, so CI
does not need to run this script.
"""

from __future__ import annotations

from io import BytesIO
from pathlib import Path

import cairosvg
from PIL import Image, ImageDraw

ROOT = Path(__file__).resolve().parents[1]
RES = ROOT / "apps" / "mobile" / "build" / "android" / "app" / "src" / "main" / "res"
MARK = ROOT / "apps" / "mobile" / "frontend" / "static" / "logo-mark.svg"

CREAM = (254, 248, 237, 255)

DENSITIES = {
    "mdpi": 1.0,
    "hdpi": 1.5,
    "xhdpi": 2.0,
    "xxhdpi": 3.0,
    "xxxhdpi": 4.0,
}

# Visible mark spans 848 / 1000 of the square SVG viewBox.
MARK_SPAN = 0.848


def render_mark(size: int) -> Image.Image:
    png = cairosvg.svg2png(url=str(MARK), output_width=size, output_height=size)
    return Image.open(BytesIO(png)).convert("RGBA")


def make_legacy(px: int, round_icon: bool) -> Image.Image:
    ss = 3
    size = px * ss
    canvas = Image.new("RGBA", (size, size), (0, 0, 0, 0))
    draw = ImageDraw.Draw(canvas)
    if round_icon:
        draw.ellipse((0, 0, size - 1, size - 1), fill=CREAM)
    else:
        radius = round(size * 0.22)
        draw.rounded_rectangle((0, 0, size - 1, size - 1), radius=radius, fill=CREAM)

    rendered = size * 0.61 / MARK_SPAN
    mark = render_mark(round(rendered))
    canvas.alpha_composite(
        mark,
        ((size - mark.width) // 2, (size - mark.height) // 2),
    )
    return canvas.resize((px, px), Image.Resampling.LANCZOS)


def make_adaptive_foreground(px: int) -> Image.Image:
    ss = 3
    size = px * ss
    canvas = Image.new("RGBA", (size, size), (0, 0, 0, 0))
    rendered = size * 0.58 / MARK_SPAN
    mark = render_mark(round(rendered))
    canvas.alpha_composite(
        mark,
        ((size - mark.width) // 2, (size - mark.height) // 2),
    )
    return canvas.resize((px, px), Image.Resampling.LANCZOS)


def main() -> None:
    for density, factor in DENSITIES.items():
        folder = RES / f"mipmap-{density}"
        folder.mkdir(parents=True, exist_ok=True)
        size = round(108 * factor)
        make_adaptive_foreground(size).save(folder / "ic_launcher_foreground.png")
        make_legacy(size, round_icon=False).save(folder / "ic_launcher.png")
        make_legacy(size, round_icon=True).save(folder / "ic_launcher_round.png")
        print(f"{density}: {size}x{size}")


if __name__ == "__main__":
    main()
