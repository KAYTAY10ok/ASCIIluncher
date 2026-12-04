#!/usr/bin/env python3
"""Build the coloured logo SVGs in assets/logos/ from Simple Icons (CC0-1.0).

Usage: python3 tools/make_logo_svgs.py <simple-icons-dir> <simple-icons-v9-dir>

Both arguments point at an extracted `simple-icons` npm package ("package/"
folder). Some marks (OpenAI, Visual Studio, VS Code, Edge) were removed from
recent Simple Icons releases, so they are taken from v9.21.0, which still
ships them under CC0-1.0:

    npm pack simple-icons@latest && npm pack simple-icons@9.21.0

Each SVG keeps the original 24x24 path and adds brand colours (gradients or
per-sub-path colours). tools/render_logos.mjs then rasterises them to
internal/assets/logos/*.png, which the Go binary embeds.
"""
import os
import re
import sys

OUT = os.path.join(os.path.dirname(__file__), "..", "assets", "logos")


def path_of(pkg, slug):
    with open(os.path.join(pkg, "icons", slug + ".svg")) as f:
        return re.search(r' d="([^"]+)"', f.read()).group(1)


def subpaths(d):
    """Split a compound path into its sub-paths (absolute M starts each one)."""
    parts = re.split(r"(?=M)", d)
    return [p for p in parts if p.strip()]


def lin(id_, stops, x1=0, y1=0, x2=0, y2=1):
    s = "".join(f'<stop offset="{o}" stop-color="{c}"/>' for o, c in stops)
    return (f'<linearGradient id="{id_}" x1="{x1}" y1="{y1}" x2="{x2}" y2="{y2}" '
            f'gradientUnits="objectBoundingBox">{s}</linearGradient>')


def svg(body, defs=""):
    return ('<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24">'
            f"<defs>{defs}</defs>{body}</svg>\n")


def simple(pkg, slug, stops, *xy):
    d = path_of(pkg, slug)
    return svg(f'<path d="{d}" fill="url(#g)"/>', lin("g", stops, *xy))


def split_panel(pkg, slug, arms, panel, cut):
    """VS Code / Visual Studio: darker arms on the left, lit panel on the right."""
    d = path_of(pkg, slug)
    defs = (lin("a", arms, 0, 0, 1, 1) + lin("p", panel, 0, 0, 0, 1) +
            f'<clipPath id="l"><rect x="0" y="0" width="{cut}" height="24"/></clipPath>'
            f'<clipPath id="r"><rect x="{cut}" y="0" width="{24 - cut}" height="24"/></clipPath>')
    body = (f'<path d="{d}" fill="url(#a)" clip-path="url(#l)"/>'
            f'<path d="{d}" fill="url(#p)" clip-path="url(#r)"/>')
    return svg(body, defs)


def chrome(pkg, colors=("#EA4335", "#34A853", "#FBBC04", "#4285F4")):
    d = path_of(pkg, "googlechrome")
    # The third segment starts with a relative "m" after "z": make it absolute
    # (relative to the previous sub-path's start, 1.931,5.47) so it can be split.
    d = d.replace("zm13.342 2.166", "zM15.273 7.636")
    parts = subpaths(d)
    body = "".join(f'<path d="{p}" fill="{c}"/>' for p, c in zip(parts, colors))
    return svg(body)


def globe():
    # Generic browser mark (no brand): a wireframe globe.
    body = ('<g fill="none" stroke="url(#g)" stroke-width="1.7">'
            '<circle cx="12" cy="12" r="10.6"/>'
            '<ellipse cx="12" cy="12" rx="4.6" ry="10.6"/>'
            '<path d="M1.6 8.2h20.8M1.6 15.8h20.8M12 1.4v21.2"/></g>')
    return svg(body, lin("g", [(0, "#9CC9FF"), (1, "#4F7DD8")]))


def main():
    new, old = sys.argv[1], sys.argv[2]
    os.makedirs(OUT, exist_ok=True)
    logos = {
        "claude": simple(new, "claude", [(0, "#EB9677"), (0.55, "#D97757"), (1, "#C2603F")]),
        "chatgpt": simple(old, "openai", [(0, "#FFFFFF"), (1, "#C9C9C9")]),
        "vscode": split_panel(old, "visualstudiocode",
                              [(0, "#0A7BD0"), (1, "#005A9E")],
                              [(0, "#2AA4F4"), (1, "#0071C5")], 16.4),
        "visualstudio": split_panel(old, "visualstudio",
                                    [(0, "#8B5FD6"), (1, "#5B2E9E")],
                                    [(0, "#C4A4FF"), (1, "#8661C5")], 16.4),
        "brave": simple(new, "brave", [(0, "#FF7A2E"), (0.5, "#FB542B"), (1, "#DC2A18")]),
        "helium": simple(new, "heliumbrowser", [(0, "#6C8BFF"), (1, "#3450D1")]),
        "firefox": simple(new, "firefoxbrowser",
                          [(0, "#FFDE45"), (0.35, "#FF7139"), (0.7, "#E31587"), (1, "#7B48F0")],
                          1, 0, 0, 1),
        "chrome": chrome(new),
        "chromium": chrome(new, ("#5B8DEF", "#2F64D3", "#9DB9F7", "#1E4FBF")),
        "edge": simple(old, "microsoftedge", [(0, "#1B9DE2"), (0.55, "#0C59A4"), (1, "#36C17A")],
                       0, 0, 1, 1),
        "opera": simple(new, "opera", [(0, "#FF4B57"), (1, "#B3001B")]),
        "operagx": simple(new, "operagx", [(0, "#FF5A79"), (1, "#C4123F")]),
        "vivaldi": simple(new, "vivaldi", [(0, "#FF5A5A"), (1, "#C92A2A")]),
        "zen": simple(new, "zenbrowser", [(0, "#FFA38E"), (1, "#E0502F")]),
        "arc": simple(new, "arc", [(0, "#FCBFBD"), (0.5, "#F35C8A"), (1, "#3A3CE0")], 0, 0, 1, 1),
        "librewolf": simple(new, "librewolf", [(0, "#4FC4FF"), (1, "#0086D1")]),
        "browser": globe(),
    }
    for name, content in logos.items():
        with open(os.path.join(OUT, name + ".svg"), "w") as f:
            f.write(content)
        print("wrote", name)


if __name__ == "__main__":
    main()
