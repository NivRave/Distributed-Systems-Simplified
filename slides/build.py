#!/usr/bin/env python3
"""Build the carousel for one part of Distributed Systems Simplified.

    python slides/build.py slides/episodes/07-rate-limiting

Reads the episode's episode.json and writes:

  <part folder>/slides.pdf            the carousel, one 1200 x 1500 px page per slide
  slides/out/<episode>/slide-NN.jpg   every slide as an image, for checking by eye
  slides/out/<episode>/deck.html      the slides as a web page, for inspecting one

Each page of the PDF is one flat image, the same slide-NN.jpg you check, as
in the decks of parts 01 to 05. A PDF with live text, glows and gradients is
drawn differently by different viewers; a picture is not.

Code on a slide is cut from the part's Go files and terminal output from its
out.txt, so a slide cannot show code or numbers that are not in the repo.

The build also checks the deck and exits with status 1 if it finds a problem:
a picture that had to shrink too far, text that runs into the footer, a font
that did not load, or a number in the slide text that is neither in out.txt
nor listed under "settings_numbers" in episode.json.

Needs: pip install playwright pygments, then `playwright install chromium`
(or set CHROME_PATH to an installed Chrome). The fonts are in slides/fonts/.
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
FONTS = HERE / "fonts"
PAGE_W, PAGE_H = 1200, 1500      # one slide, in px; 4:5, the size of the earlier decks
IMAGE_SCALE = 2                  # slides are rendered at 2400 x 3000 px, as JPEG so the PDF stays small
ART_W, ART_H = 768, 911          # the size the cover, summary and closing card are drawn at
ART_SCALE = PAGE_H / ART_H       # they are scaled to the page height and cropped at the sides
ART_LEFT = (PAGE_W - ART_W * ART_SCALE) / 2

CHECK = ('<span class="check"><svg viewBox="0 0 12 12" fill="none" stroke="#fff" stroke-width="2.2" '
         'stroke-linecap="round" stroke-linejoin="round"><path d="M2.2 6.4 4.9 9 9.8 3.4"/></svg></span>')
LIGHTS = '<div class="lights"><i></i><i></i><i></i></div>'
ARROWS = "".join(
    f'<marker id="{name}" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="7" markerHeight="7" orient="auto">'
    f'<path d="M0 0 10 5 0 10z" fill="{colour}"/></marker>'
    for name, colour in (("arrow", "#60a5fa"), ("arrow-red", "#f14c4c"), ("arrow-grey", "#94a3b8")))
NUMBER = re.compile(r"\d+(?:\.\d+)?")


def fill(template: str, **values: str) -> str:
    text = (TEMPLATES / template).read_text(encoding="utf-8")
    for key, value in values.items():
        text = text.replace("{{%s}}" % key, value)
    left = re.findall(r"\{\{\w+\}\}", text)
    if left:
        raise SystemExit(f"{template}: unfilled placeholders {left}")
    return text


def font_css() -> str:
    """@font-face rules for the fonts in slides/fonts/, so every machine renders the same text."""
    def face(family: str, file: str, extra: str) -> str:
        if not (FONTS / file).is_file():
            raise SystemExit(f"missing font: {FONTS / file}")
        return f'  @font-face {{ font-family: "{family}"; src: url("{(FONTS / file).as_uri()}") format("woff2"); {extra} }}'
    return "\n".join([
        face("Inter", "Inter.woff2", "font-weight: 100 900; font-style: normal;"),
        face("Inter", "Inter-Italic.woff2", "font-weight: 100 900; font-style: italic;"),
        face("Open Sans", "OpenSans.woff2", "font-weight: 300 800; font-stretch: 75% 100%; font-style: normal;"),
        face("Open Sans", "OpenSans-Italic.woff2", "font-weight: 300 800; font-stretch: 75% 100%; font-style: italic;"),
        face("DejaVu Sans Mono", "DejaVuSansMono.woff2", "font-weight: 400; font-style: normal;"),
        face("DM Sans", "DMSans.woff2", "font-weight: 100 1000; font-style: normal;"),
    ])


def network(seed: int, w: int = ART_W, h: int = ART_H, n: int = 46) -> str:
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


# --- pictures: code, terminal output, diagrams -------------------------------------------------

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


def terminal_lines(path: Path, start: str, until) -> list:
    """Lines of real program output, from the first line containing `start` up to (not including)
    the first later line containing `until`. Blank lines and the dashed rule that opens the next
    scenario are dropped from the end."""
    lines = path.read_text(encoding="utf-8").splitlines()
    first = next((i for i, line in enumerate(lines) if start in line), None)
    if first is None:
        raise SystemExit(f"{path.name}: no line contains {start!r}")
    last = len(lines)
    if until:
        last = next((i for i in range(first + 1, len(lines)) if until in lines[i]), None)
        if last is None:
            raise SystemExit(f"{path.name}: no line after {start!r} contains {until!r}")
    chunk = lines[first:last]
    while chunk and (not chunk[-1].strip() or set(chunk[-1].strip()) == {"-"}):
        chunk.pop()
    return chunk


def highlight_terminal(lines: list, highlight=None) -> str:
    if highlight and not any(highlight in line for line in lines):
        raise SystemExit(f"terminal picture: no line contains the highlight {highlight!r}")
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


def picture(spec: dict, src: Path, ep_dir: Path) -> str:
    """The markup of one slide's picture: a code window, a terminal window or a diagram."""
    kind = spec["type"]
    if kind == "code":
        code = highlight_go(go_function(src / spec["file"], spec["func"]))
        return f'<div class="window code">{LIGHTS}{code}</div>'
    if kind == "terminal":
        lines = terminal_lines(src / spec.get("file", "out.txt"), spec["from"], spec.get("until"))
        return f'<div class="window terminal">{LIGHTS}{highlight_terminal(lines, spec.get("highlight"))}</div>'
    if kind == "diagram":
        svg = (ep_dir / spec["file"]).read_text(encoding="utf-8").strip()
        if not svg.startswith("<svg"):
            raise SystemExit(f'{spec["file"]}: a diagram file holds one <svg> element and nothing else')
        head, rest = svg.split(">", 1)
        return f'<div class="window diagram">{head}><defs>{ARROWS}</defs>{rest}</div>'
    raise SystemExit(f"unknown picture type {kind!r}")


# --- slides ---------------------------------------------------------------------------------------

def inline(text: str) -> str:
    """**bold** and *italic* in slide text."""
    text = html.escape(text, quote=False)
    text = re.sub(r"\*\*(.+?)\*\*", r"<b>\1</b>", text)
    return re.sub(r"\*(.+?)\*", r"<i>\1</i>", text)


def body_html(lines: list) -> str:
    """Body text: one paragraph per line, "- " starts a bullet, an empty line leaves a gap."""
    out, bullets = [], []

    def flush():
        if bullets:
            out.append("<ul>" + "".join(f"<li>{b}</li>" for b in bullets) + "</ul>")
            bullets.clear()

    for line in lines:
        if line.startswith("- "):
            bullets.append(inline(line[2:]))
            continue
        flush()
        out.append("<p>&nbsp;</p>" if not line.strip() else f"<p>{inline(line)}</p>")
    flush()
    return "".join(out)


def summary_items(items: list) -> str:
    return "".join(f'<div class="item">{CHECK}<div><h2>{html.escape(title)}</h2><p>{html.escape(body)}</p></div></div>'
                   for title, body in items)


def build_pages(ep: dict, src: Path, ep_dir: Path) -> list:
    """Every slide of the deck as (kind, markup). "art" pages are drawn at 768 x 911 and scaled."""
    fonts = font_css()
    diagram_css = (TEMPLATES / "diagram.css").read_text(encoding="utf-8")
    pages = [("art", fill("cover.html", fonts=fonts, network=network(int(ep["part"])),
                          title=ep["cover"]["title"], hook=ep["cover"]["hook"]))]
    for n, slide in enumerate(ep["slides"], start=1):
        specs = slide.get("pictures") or ([slide["picture"]] if slide.get("picture") else [])
        shots = "".join(f'<div class="shot">{picture(spec, src, ep_dir)}</div>' for spec in specs)
        pages.append(("page", fill(
            "slide.html", fonts=fonts, diagram_css=diagram_css, topic=html.escape(ep["topic"]), number=f"{n:02d}",
            layout=slide.get("align", "center" if specs else "left"),
            title=html.escape(slide["title"]), subtitle=html.escape(slide["subtitle"]),
            body=body_html(slide.get("body", [])), pictures=shots)))
    half = (len(ep["summary"]) + 1) // 2
    pages.append(("art", fill("summary.html", fonts=fonts, topic=html.escape(ep["topic"]),
                              items_left=summary_items(ep["summary"][:half]),
                              items_right=summary_items(ep["summary"][half:]))))
    pages.append(("art", fill("closing.html", fonts=fonts)))
    return pages


def deck_html(title: str, pages: list) -> str:
    """One document with every slide in its own frame, so no slide's styles or scripts reach another."""
    frames = []
    for n, (kind, markup) in enumerate(pages, start=1):
        frames.append(f'<div class="page" id="slide-{n:02d}"><iframe class="{kind}" name="slide-{n:02d}" '
                      f'srcdoc="{html.escape(markup, quote=True)}"></iframe></div>')
    return f"""<!DOCTYPE html>
<html lang="en"><head><meta charset="utf-8"><title>{html.escape(title)}</title>
<style>
  @page {{ size: {PAGE_W}px {PAGE_H}px; margin: 0; }}
  html, body {{ margin: 0; background: #020617; }}
  .page {{ position: relative; width: {PAGE_W}px; height: {PAGE_H}px; overflow: hidden; break-after: page; }}
  .page:last-child {{ break-after: auto; }}
  iframe {{ display: block; border: 0; }}
  iframe.page {{ position: static; width: {PAGE_W}px; height: {PAGE_H}px; }}
  iframe.art {{ position: absolute; left: {ART_LEFT:.2f}px; top: 0; width: {ART_W}px; height: {ART_H}px;
               transform: scale({ART_SCALE:.6f}); transform-origin: 0 0; }}
</style></head>
<body>
{chr(10).join(frames)}
</body></html>
"""


def flat_html(title: str, count: int, links: dict) -> str:
    """A page with one full-size image per slide. The PDF is printed from it.

    A flat image has no links of its own, so every link of a slide gets an empty,
    invisible link of the same size on top of the image. That keeps the links on
    the closing card clickable in the PDF."""
    sheets = []
    for n in range(1, count + 1):
        spots = "".join(
            f'<a href="{html.escape(href, quote=True)}" style="left:{x:.1f}px;top:{y:.1f}px;width:{w:.1f}px;height:{h:.1f}px"></a>'
            for href, x, y, w, h in links.get(n, []))
        sheets.append(f'<div class="sheet"><img src="slide-{n:02d}.jpg" alt="Slide {n}">{spots}</div>')
    images = "\n".join(sheets)
    return f"""<!DOCTYPE html>
<html lang="en"><head><meta charset="utf-8"><title>{html.escape(title)}</title>
<style>
  @page {{ size: {PAGE_W}px {PAGE_H}px; margin: 0; }}
  html, body {{ margin: 0; background: #020617; }}
  .sheet {{ position: relative; width: {PAGE_W}px; height: {PAGE_H}px; overflow: hidden; break-after: page; }}
  .sheet:last-child {{ break-after: auto; }}
  img {{ display: block; width: {PAGE_W}px; height: {PAGE_H}px; }}
  a {{ position: absolute; display: block; }}
</style></head>
<body>
{images}
</body></html>
"""


# --- checks ---------------------------------------------------------------------------------------

def slide_texts(ep: dict) -> list:
    """Every piece of text the episode puts on a slide, as (where, text)."""
    texts = [("cover", re.sub(r"<[^>]+>", " ", ep["cover"]["title"] + " " + ep["cover"]["hook"]))]
    for n, slide in enumerate(ep["slides"], start=2):
        texts.append((f"slide {n}", " ".join([slide["title"], slide["subtitle"], *slide.get("body", [])])))
    for title, body in ep["summary"]:
        texts.append(("summary", f"{title} {body}"))
    return texts


def check_numbers(ep: dict, src: Path) -> list:
    """A number in slide text must be printed by the program or be a declared setting."""
    out_txt = src / "out.txt"
    printed = set(NUMBER.findall(re.sub(r"\x1b\[[0-9;]*m", "", out_txt.read_text(encoding="utf-8")))) if out_txt.is_file() else set()
    known = printed | {str(n) for n in ep.get("settings_numbers", [])}
    problems = []
    for where, text in slide_texts(ep):
        for number in NUMBER.findall(text):
            if number not in known:
                problems.append(f'{where}: the number {number} is not in out.txt and not in "settings_numbers"')
    return problems


def main(episode_dir: str) -> int:
    ep_dir = Path(episode_dir).resolve()
    ep = json.loads((ep_dir / "episode.json").read_text(encoding="utf-8"))
    if ep.get("format") != 2:
        raise SystemExit(f"{ep_dir.name}: episode.json is not format 2. Parts up to 06 were assembled by hand "
                         "and cannot be rebuilt; see slides/README.md.")
    src = REPO / ep["source_folder"]
    out = HERE / "out" / ep_dir.name
    out.mkdir(parents=True, exist_ok=True)

    pages = build_pages(ep, src, ep_dir)
    deck = out / "deck.html"
    deck_title = ep.get("document_title", f'{ep["topic"]} - Distributed Systems Simplified')
    deck.write_text(deck_html(deck_title, pages), encoding="utf-8")
    problems = check_numbers(ep, src)

    with sync_playwright() as p:
        chrome = os.environ.get("CHROME_PATH")
        browser = p.chromium.launch(executable_path=chrome, args=["--no-sandbox"]) if chrome else p.chromium.launch()
        page = browser.new_page(viewport={"width": PAGE_W, "height": PAGE_H}, device_scale_factor=IMAGE_SCALE)
        page.goto(deck.as_uri())
        links = {}
        for frame in page.frames[1:]:
            frame.wait_for_function("document.fonts.status === 'loaded' && "
                                    "(!document.getElementById('body') || document.documentElement.dataset.ready === '1')")
            failed = frame.evaluate("[...document.fonts].filter(f => f.status === 'error').map(f => f.family)")
            if failed:
                problems.append(f"{frame.name}: font did not load: {', '.join(sorted(set(failed)))}")
            found = frame.evaluate("document.documentElement.dataset.problems || ''")
            if found:
                problems.append(f"{frame.name}: {found}")
            # Where the slide's links are, in page pixels. An "art" slide is drawn smaller and scaled up.
            n = int(frame.name.rsplit("-", 1)[1])
            scale, left = (ART_SCALE, ART_LEFT) if pages[n - 1][0] == "art" else (1, 0)
            for href, x, y, w, h in frame.evaluate(
                    "[...document.querySelectorAll('a[href]')].map(a => { const r = a.getBoundingClientRect();"
                    " return [a.href, r.x, r.y, r.width, r.height]; })"):
                if href.startswith("http") and w and h:
                    links.setdefault(n, []).append((href, left + x * scale, y * scale, w * scale, h * scale))
        for n in range(1, len(pages) + 1):
            page.locator(f"#slide-{n:02d}").screenshot(path=str(out / f"slide-{n:02d}.jpg"), type="jpeg", quality=92)
        # The PDF is printed from a page that holds nothing but those images.
        flat = out / "flat.html"
        flat.write_text(flat_html(deck_title, len(pages), links), encoding="utf-8")
        printer = browser.new_page(viewport={"width": PAGE_W, "height": PAGE_H})
        printer.goto(flat.as_uri())
        printer.wait_for_function("[...document.images].every(i => i.complete && i.naturalWidth > 0)")
        pdf = src / "slides.pdf"
        printer.pdf(path=str(pdf), width=f"{PAGE_W}px", height=f"{PAGE_H}px", print_background=True)
        browser.close()
    if len(links.get(len(pages), [])) < 2:
        problems.append("the closing card should carry two links (GitHub and LinkedIn) and does not")

    print(f"wrote {pdf.relative_to(REPO)} ({len(pages)} slides) and previews in {out.relative_to(REPO)}/")
    for problem in problems:
        print("PROBLEM:", problem)
    return 1 if problems else 0


if __name__ == "__main__":
    if len(sys.argv) != 2:
        raise SystemExit(__doc__)
    sys.exit(main(sys.argv[1]))
