#!/usr/bin/env python3
"""Rasterise printable ASCII with a monospace font into a coverage atlas for
tools/overlaypreview (mimics the glyph atlas the Windows overlay builds).

Usage: python3 tools/make_atlas.py atlas.bin [pixel_size] [font.ttf]
"""
import struct
import sys

from PIL import Image, ImageDraw, ImageFont

out = sys.argv[1]
size = int(sys.argv[2]) if len(sys.argv) > 2 else 13
path = sys.argv[3] if len(sys.argv) > 3 else "/usr/share/fonts/truetype/dejavu/DejaVuSansMono.ttf"
font = ImageFont.truetype(path, size)
asc, desc = font.getmetrics()
cw = round(font.getlength("M"))
ch = asc + desc
data = bytearray(struct.pack("<HH", cw, ch))
for c in range(32, 127):
    im = Image.new("L", (cw, ch), 0)
    ImageDraw.Draw(im).text((0, 0), chr(c), fill=255, font=font)
    data += im.tobytes()
open(out, "wb").write(data)
print(f"atlas {cw}x{ch}")
