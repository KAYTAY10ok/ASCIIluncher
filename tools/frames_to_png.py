#!/usr/bin/env python3
"""Draw frames dumped by tools/framedump into one PNG (stacked vertically).

Usage: go run ./tools/framedump ... | python3 tools/frames_to_png.py out.png [font_px]
"""
import json
import sys

from PIL import Image, ImageDraw, ImageFont

FONT = "/usr/share/fonts/truetype/dejavu/DejaVuSansMono.ttf"


def main():
    out = sys.argv[1]
    px = int(sys.argv[2]) if len(sys.argv) > 2 else 12
    frames = json.load(sys.stdin)
    font = ImageFont.truetype(FONT, px)
    cw = font.getbbox("M")[2]
    ch = int(px * 1.2)
    h = len(frames[0]["rows"])
    w = len(frames[0]["rows"][0])
    img = Image.new("RGB", (w * cw, (h * ch + 18) * len(frames)), (8, 8, 10))
    d = ImageDraw.Draw(img)
    for i, fr in enumerate(frames):
        oy = i * (h * ch + 18)
        d.text((4, oy + 2), f"t={fr['t']:.2f}s", fill=(255, 80, 80), font=font)
        d.line([(0, oy + h * ch + 17), (w * cw, oy + h * ch + 17)], fill=(60, 0, 0))
        for y, row in enumerate(fr["rows"]):
            for x, c in enumerate(row):
                if c != " ":
                    v = fr["colors"][y][x]
                    d.text((x * cw, oy + 16 + y * ch), c, fill=((v >> 16) & 255, (v >> 8) & 255, v & 255), font=font)
    img.save(out)


if __name__ == "__main__":
    main()
