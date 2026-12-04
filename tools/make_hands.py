#!/usr/bin/env python3
"""Extract the two hands from a reference clip into internal/assets/hands/.

Usage: python3 tools/make_hands.py <video.mp4> [start_s] [duration_s]

The clip must show both hands static on a black background (a "Creation of
Adam" composition). Frames are sampled with ffmpeg, the per-pixel median
removes anything that moves (the spinning logo, its glow), then each hand is
matted from the black background. The PNGs store the shading in the grey
channel and the matte in alpha; the launcher turns them into ASCII at runtime.
"""
import os
import subprocess
import sys
import tempfile

import numpy as np
from PIL import Image

OUT = os.path.join(os.path.dirname(__file__), "..", "internal", "assets", "hands")


def frames(video, start, dur):
    with tempfile.TemporaryDirectory() as d:
        subprocess.run(["ffmpeg", "-v", "error", "-ss", str(start), "-i", video, "-t", str(dur),
                        "-vf", "fps=4", os.path.join(d, "f_%03d.png")], check=True)
        return np.stack([np.asarray(Image.open(os.path.join(d, f)).convert("RGB"), dtype=np.float32)
                         for f in sorted(os.listdir(d))])


def largest_component(mask):
    """Keep the biggest 4-connected blob (drops glow specks and noise)."""
    h, w = mask.shape
    label = np.zeros((h, w), np.int32)
    best, best_n, cur = 0, 0, 0
    for y0 in range(h):
        for x0 in range(w):
            if not mask[y0, x0] or label[y0, x0]:
                continue
            cur += 1
            stack, n = [(y0, x0)], 0
            label[y0, x0] = cur
            while stack:
                y, x = stack.pop()
                n += 1
                for yy, xx in ((y + 1, x), (y - 1, x), (y, x + 1), (y, x - 1)):
                    if 0 <= yy < h and 0 <= xx < w and mask[yy, xx] and not label[yy, xx]:
                        label[yy, xx] = cur
                        stack.append((yy, xx))
            if n > best_n:
                best, best_n = cur, n
    return label == best


def main():
    video = sys.argv[1]
    start = float(sys.argv[2]) if len(sys.argv) > 2 else 1.0
    dur = float(sys.argv[3]) if len(sys.argv) > 3 else 8.0
    med = np.median(frames(video, start, dur), axis=0)
    lum = 0.2126 * med[..., 0] + 0.7152 * med[..., 1] + 0.0722 * med[..., 2]
    h, w = lum.shape
    os.makedirs(OUT, exist_ok=True)
    for name, (x0, x1) in {"left": (0, int(w * 0.40)), "right": (int(w * 0.62), w)}.items():
        region = lum[:, x0:x1]
        keep = largest_component(region > 16)
        ys, xs = np.where(keep)
        pad = 3
        y0, y1 = max(ys.min() - pad, 0), min(ys.max() + pad + 1, h)
        cx0, cx1 = max(xs.min() - pad, 0), min(xs.max() + pad + 1, x1 - x0)
        l = region[y0:y1, cx0:cx1]
        k = keep[y0:y1, cx0:cx1]
        # Soft matte: 0 below 12, 1 above 40, only inside the kept blob (grown by 1px).
        grown = k.copy()
        grown[1:, :] |= k[:-1, :]; grown[:-1, :] |= k[1:, :]
        grown[:, 1:] |= k[:, :-1]; grown[:, :-1] |= k[:, 1:]
        t = np.clip((l - 12) / 28.0, 0, 1)
        alpha = (t * t * (3 - 2 * t)) * grown
        inside = l[alpha > 0.5]
        lo, hi = np.percentile(inside, 3), np.percentile(inside, 99)
        shade = np.clip((l - lo) / (hi - lo), 0, 1)
        img = np.dstack([shade * 255, shade * 255, shade * 255, alpha * 255]).astype(np.uint8)
        im = Image.fromarray(img, "RGBA")
        im = im.resize((im.width * 2, im.height * 2), Image.LANCZOS)
        im.save(os.path.join(OUT, name + ".png"))
        print(name, im.size)


if __name__ == "__main__":
    main()
