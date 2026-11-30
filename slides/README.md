# Slides

Source for the slide artwork of Distributed Systems Simplified.

The cover, the content background (title rule, footer, slide number) and the
summary slide are HTML templates in `templates/`. They are laid out at
768 x 911 CSS px, the size of the original artwork, and rendered at 2x
(1536 x 1822 px).

Code and terminal images are generated from the Go files and from `out.txt`,
so a slide cannot show code or numbers that are not in the repo.

## Build one episode

```bash
pip install playwright pygments
playwright install chromium
python slides/build.py slides/episodes/06-load-balancing
```

Images are written to `slides/out/<episode>/`.

| File | Use |
| :--- | :--- |
| `cover.png` | Slide 1 |
| `bg-01.png` ... | Background of each content slide; the footer carries the topic and slide number |
| `summary.png` | Summary & Takeaways |
| `code-*.png`, `out-*.png`, `diagram-*.png` | Images placed on the content slides |

## New episode

Copy `episodes/06-load-balancing/` and edit `episode.json`: topic, cover text,
number of content slides, which functions and which part of `out.txt` to show,
and the four takeaways.

Fonts: Inter, and a monospace font (Cascadia Mono, Consolas or DejaVu Sans Mono).
