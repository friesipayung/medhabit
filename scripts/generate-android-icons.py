#!/usr/bin/env python3
"""Generate Android launcher icons for MedHabit.

The adaptive icon uses a cream background and the pill with a sunflower
foreground. Legacy PNGs are kept for launchers that do not support adaptive
icons.

Usage:
    python3 scripts/generate-android-icons.py

Requires Pillow. The generated files are committed, so CI does not need to
run this script.
"""

from __future__ import annotations

import math
from pathlib import Path

from PIL import Image, ImageDraw

ROOT = Path(__file__).resolve().parents[1]
RES = ROOT / "apps" / "mobile" / "build" / "android" / "app" / "src" / "main" / "res"

CREAM = (251, 248, 242, 255)
RED_LEFT = (212, 70, 61, 255)
RED_STROKE = (165, 28, 22, 255)
WHITE = (255, 255, 255, 255)
YELLOW = (255, 200, 61, 255)
YELLOW_STROKE = (138, 82, 0, 255)
BROWN = (107, 62, 29, 255)
BROWN_DARK = (68, 37, 15, 255)
BROWN_LIGHT = (165, 107, 49, 255)

DENSITIES = {
    "mdpi": 1.0,
    "hdpi": 1.5,
    "xhdpi": 2.0,
    "xxhdpi": 3.0,
    "xxxhdpi": 4.0,
}


def draw_logo(image: Image.Image, center_x: float, center_y: float, width: float) -> None:
    """Draw the MedHabit logo into an RGBA image."""
    scale = width / 64.0
    height = 36.0 * scale

    def xy(x: float, y: float) -> tuple[float, float]:
        return (
            center_x + (x - 32.0) * scale,
            center_y + (y - 18.0) * scale,
        )

    draw = ImageDraw.Draw(image)

    left, top = xy(1.25, 5.25)
    right, bottom = xy(62.75, 30.75)
    radius = 12.75 * scale
    stroke = max(1, round(2.5 * scale))

    # White pill body and outline.
    draw.rounded_rectangle(
        (left, top, right, bottom),
        radius=radius,
        fill=WHITE,
        outline=RED_STROKE,
        width=stroke,
    )

    # Red left half, clipped to the pill shape.
    red_layer = Image.new("RGBA", image.size, (0, 0, 0, 0))
    red_draw = ImageDraw.Draw(red_layer)
    red_draw.rounded_rectangle(
        (left, top, right, bottom),
        radius=radius,
        fill=RED_LEFT,
    )
    mask = Image.new("L", image.size, 0)
    mask_draw = ImageDraw.Draw(mask)
    mask_draw.rounded_rectangle((left, top, right, bottom), radius=radius, fill=255)
    split_x = xy(32.0, 0.0)[0]
    mask_draw.rectangle((split_x, 0, image.width, image.height), fill=0)
    image.paste(red_layer, (0, 0), mask)

    # Sunflower petals.
    petals = 12
    for index in range(petals):
        angle = index * 30.0
        tile = Image.new("RGBA", (image.width, image.height), (0, 0, 0, 0))
        tile_draw = ImageDraw.Draw(tile)
        petal_center_x = center_x
        petal_center_y = center_y + (8.7 - 18.0) * scale
        rx = 1.8 * scale
        ry = 3.0 * scale
        petal_stroke = max(1, round(0.5 * scale))
        tile_draw.ellipse(
            (
                petal_center_x - rx,
                petal_center_y - ry,
                petal_center_x + rx,
                petal_center_y + ry,
            ),
            fill=YELLOW,
            outline=YELLOW_STROKE,
            width=petal_stroke,
        )
        if angle:
            tile = tile.rotate(
                angle,
                resample=Image.Resampling.BICUBIC,
                center=(center_x, center_y),
            )
        image.alpha_composite(tile)

    # Flower center.
    cx, cy = xy(32.0, 18.0)
    outer = 4.2 * scale
    inner = 1.9 * scale
    draw.ellipse(
        (cx - outer, cy - outer, cx + outer, cy + outer),
        fill=BROWN,
        outline=BROWN_DARK,
        width=max(1, round(0.5 * scale)),
    )
    draw.ellipse((cx - inner, cy - inner, cx + inner, cy + inner), fill=BROWN_LIGHT)

    # Redraw the pill outline so it stays crisp above the red half and petals.
    draw.rounded_rectangle(
        (left, top, right, bottom),
        radius=radius,
        outline=RED_STROKE,
        width=stroke,
    )


def make_adaptive_foreground(px: int) -> Image.Image:
    ss = 4
    canvas = Image.new("RGBA", (px * ss, px * ss), (0, 0, 0, 0))
    center = (px * ss) / 2.0
    logo_width = 52.0 * (px / 108.0) * ss  # within the 66dp adaptive safe zone
    draw_logo(canvas, center, center, logo_width)
    return canvas.resize((px, px), Image.Resampling.LANCZOS)


def make_legacy(px: int, round_icon: bool) -> Image.Image:
    ss = 4
    size = px * ss
    canvas = Image.new("RGBA", (size, size), (0, 0, 0, 0))
    draw = ImageDraw.Draw(canvas)
    if round_icon:
        draw.ellipse((0, 0, size - 1, size - 1), fill=CREAM)
    else:
        radius = round(size * 0.22)
        draw.rounded_rectangle((0, 0, size - 1, size - 1), radius=radius, fill=CREAM)
    draw_logo(canvas, size / 2.0, size / 2.0, 68.0 * (px / 108.0) * ss)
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
