#!/usr/bin/env python3
"""Render the slide images for one episode of Distributed Systems Simplified.

    python slides/build.py slides/episodes/06-load-balancing

Writes PNGs to slides/out/<episode>/:
  cover.png, bg-01.png ... bg-NN.png, summary.png   full slides, 768 x 911 CSS px at 2x
  code-*.png, out-*.png, diagram-*.png               images to place on the content slides

Code is read from the Go files and terminal output from out.txt, so the
slides cannot drift from the repo.

Needs: pip install playwright pygments, then `playwright install chromium`
(or set CHROME_PATH to an installed Chrome). Fonts: Inter, plus a monospace
font (Cascadia Mono, Consolas or DejaVu Sans Mono).
"""
import html
import json
import os
import random
import re
import sys
from pathlib import Path

from playwright.sync_api import sync_playwright
from pygments import lex
from pygments.lexers import GoLexer
from pygments.token import Comment, Keyword, Name, Number, String

HERE = Path(__file__).resolve().parent
REPO = HERE.parent
TEMPLATES = HERE / "templates"
SLIDE = {"width": 768, "height": 911}   # the size the original artwork was drawn at
PAGE_SCALE = 2                          # 1536 x 1822 px, above the 1200 x 1500 Canva page
WINDOW_SCALE = 3                        # code, terminal and diagram images

CHECK = ('<span class="check"><svg viewBox="0 0 12 12" fill="none" stroke="#fff" stroke-width="2.2" '
         'stroke-linecap="round" stroke-linejoin="round"><path d="M2.2 6.4 4.9 9 9.8 3.4"/></svg></span>')


def fill(template: str, **values: str) -> str:
    text = (TEMPLATES / template).read_text(encoding="utf-8")
    for key, value in values.items():
        text = text.replace("{{%s}}" % key, value)
    left = re.findall(r"\{\{\w+\}\}", text)
    if left:
        raise SystemExit(f"{template}: unfilled placeholders {left}")
    return text


def network(seed: int, w: int = 768, h: int = 911, n: int = 46) -> str:
    """Faint dots joined to their nearest neighbours. Seeded, so a rebuild gives the same picture."""
    rnd = random.Random(seed)
    pts = [(rnd.uniform(-20, w + 20), rnd.uniform(-20, h + 20)) for _ in range(n)]

    def nearest(i):
        x, y = pts[i]
        return sorted(range(n), key=lambda j: (pts[j][0] - x) ** 2 + (pts[j][1] - y) ** 2)[1:3]

    parts = [f'<svg class="network" viewBox="0 0 {w} {h}" xmlns="http://www.w3.org/2000/svg">']
    for i in range(n):
        for j in nearest(i):
            if i < j or i not in nearest(j):
                (x1, y1), (x2, y2) = pts[i], pts[j]
                if ((x1 - x2) ** 2 + (y1 - y2) ** 2) ** 0.5 < 190:
                    parts.append(f'<line x1="{x1:.1f}" y1="{y1:.1f}" x2="{x2:.1f}" y2="{y2:.1f}" '
                                 f'stroke="#3b82f6" stroke-width="0.5" opacity="{rnd.uniform(0.06, 0.20):.2f}"/>')
    for x, y in pts:
        parts.append(f'<circle cx="{x:.1f}" cy="{y:.1f}" r="1.3" fill="#3b82f6" opacity="{rnd.uniform(0.18, 0.42):.2f}"/>')
    parts.append("</svg>")
    return "".join(parts)


def go_function(path: Path, signature: str) -> str:
    """Return one whole function, from its `func` line to the closing brace in column 0."""
    lines = path.read_text(encoding="utf-8").splitlines()
    start = next((i for i, line in enumerate(lines) if line.startswith(signature)), None)
    if start is None:
        raise SystemExit(f"{path.name}: no line starts with {signature!r}")
    end = next(i for i in range(start, len(lines)) if lines[i] == "}")
    return "\n".join(lines[start:end + 1])


def highlight_go(code: str) -> str:
    out = []
    for token, value in lex(code, GoLexer()):
        text = html.escape(value, quote=False)
        if token in Comment:
            out.append(f'<span class="c">{text}</span>')
        elif token in Keyword:
            out.append(f'<span class="k">{text}</span>')
        elif token in String:
            out.append(f'<span class="s">{text}</span>')
        elif token in Number:
            out.append(f'<span class="m">{text}</span>')
        elif token in Name and token not in Name.Builtin:
            out.append(f'<span class="n">{text}</span>')
        else:
            out.append(text)
    return "".join(out).rstrip("\n")


def terminal_lines(path: Path, start: str, until, drop_trailing_rule: bool = False) -> list:
    """Lines of real program output from the first line containing `start` up to (not including) `until`."""
    lines = path.read_text(encoding="utf-8").splitlines()
    first = next((i for i, line in enumerate(lines) if start in line), None)
    if first is None:
        raise SystemExit(f"{path.name}: no line contains {start!r}")
    last = len(lines)
    if until:
        last = next(i for i in range(first, len(lines)) if until in lines[i])
    chunk = lines[first:last]
    if drop_trailing_rule:   # the dashed rule that opens the next scenario
        while chunk and (not chunk[-1].strip() or set(chunk[-1].strip()) == {"-"}):
            chunk.pop()
    while chunk and not chunk[-1].strip():
        chunk.pop()
    return chunk


def highlight_terminal(lines: list, highlight=None) -> str:
    out = []
    for line in lines:
        text = html.escape(line, quote=False)
        marked = highlight and highlight in line
        # The program's own ANSI colours first, so the number pass cannot touch the escape codes.
        text = text.replace("\x1b[31m", '<span class="red">').replace("\x1b[32m", '<span class="green">')
        text = text.replace("\x1b[0m", "</span>")
        text = re.sub(r"(?<![\w.])\d+(?:\.\d+)*", lambda m: f'<span class="num">{m.group(0)}</span>', text)
        if marked:
            indent = len(text) - len(text.lstrip(" "))
            text = text[:indent] + f'<span class="hl">{text[indent:]}</span>'
        out.append(text)
    return "\n".join(out)


def summary_items(items: list) -> str:
    return "".join(f'<div class="item">{CHECK}<div><h2>{html.escape(title)}</h2><p>{html.escape(body)}</p></div></div>'
                   for title, body in items)


def main(episode_dir: str) -> None:
    ep_dir = Path(episode_dir).resolve()
    ep = json.loads((ep_dir / "episode.json").read_text(encoding="utf-8"))
    src = REPO / ep["source_folder"]
    out = HERE / "out" / ep_dir.name
    out.mkdir(parents=True, exist_ok=True)

    pages = {"cover.png": fill("cover.html", network=network(int(ep["part"])),
                               title=ep["cover"]["title"], hook=ep["cover"]["hook"])}
    for n in range(1, ep["content_slides"] + 1):
        pages[f"bg-{n:02d}.png"] = fill("content-bg.html", topic=ep["topic"], number=f"{n:02d}")
    half = (len(ep["summary"]) + 1) // 2
    pages["summary.png"] = fill("summary.html", topic=ep["topic"],
                                items_left=summary_items(ep["summary"][:half]),
                                items_right=summary_items(ep["summary"][half:]))

    windows = {}
    for item in ep.get("code", []):
        code = go_function(src / item["file"], item["func"])
        windows[item["name"] + ".png"] = fill("code.html", code=highlight_go(code))
    for item in ep.get("output", []):
        lines = terminal_lines(src / item["file"], item["from"], item.get("until"), item.get("drop_trailing_rule", False))
        windows[item["name"] + ".png"] = fill("terminal.html", output=highlight_terminal(lines, item.get("highlight")))
    for item in ep.get("diagrams", []):
        windows[item["name"] + ".png"] = (ep_dir / item["file"]).read_text(encoding="utf-8")

    with sync_playwright() as p:
        chrome = os.environ.get("CHROME_PATH")
        browser = p.chromium.launch(executable_path=chrome, args=["--no-sandbox"]) if chrome else p.chromium.launch()
        page = browser.new_page(viewport=SLIDE, device_scale_factor=PAGE_SCALE)
        for name, markup in pages.items():
            page.set_content(markup)
            page.wait_for_timeout(150)
            page.screenshot(path=str(out / name))
            print("wrote", out / name)
        wide = browser.new_page(viewport={"width": 1600, "height": 1200}, device_scale_factor=WINDOW_SCALE)
        for name, markup in windows.items():
            wide.set_content(markup)
            wide.wait_for_timeout(150)
            wide.locator("#window").screenshot(path=str(out / name), omit_background=True)
            print("wrote", out / name)
        browser.close()


if __name__ == "__main__":
    if len(sys.argv) != 2:
        raise SystemExit(__doc__)
    main(sys.argv[1])
