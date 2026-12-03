# Slides

Templates, fonts and the build script for the carousels of Distributed Systems Simplified.

From part 07 on, a carousel is built from this folder: one command writes the part's `slides.pdf`. Parts 01 to 06 were assembled by hand, and their PDFs are kept as posted. `episodes/06-load-balancing/` is the source of the Part 06 images in the older format; the build script no longer reads it.

Everything here is shared by all parts. A part adds only its own folder under `episodes/`.

## Setup

```bash
pip install playwright pygments
playwright install chromium
```

The fonts are in `fonts/`, so nothing has to be installed on the machine.

## Build one part

```bash
python slides/build.py slides/episodes/07-rate-limiting
```

| Written | What it is |
| :--- | :--- |
| `NN-topic/slides.pdf` | The carousel: one 1200 x 1500 px page per slide. Each page is one flat image |
| `slides/out/NN-topic/slide-01.jpg` ... | Every slide as a 2400 x 3000 px image. These are the images in the PDF. Look at each one |
| `slides/out/NN-topic/deck.html` | The slides as a web page. Open it in a browser to inspect a slide |

`slides/out/` is not committed.

The PDF holds pictures of the slides, not live text, as the decks of parts 01 to 05 do. A PDF with live text, glows and gradients is drawn differently by different viewers, and LinkedIn turns every page into a picture anyway. With flat images, what you check in `slides/out/` is exactly what a reader sees. The links on the closing card stay clickable: the build lays an invisible link over each one, and fails if the closing card ends up without its two links.

The build exits with status 1 and prints a line starting with `PROBLEM:` when:

- a code or terminal picture had to shrink below a readable size to fit. Shorten it or split the slide.
- text runs into the footer.
- a font did not load.
- a number in slide text is neither in the part's `out.txt` nor listed under `settings_numbers`.

## A deck

| Slide | Template | Comes from |
| :--- | :--- | :--- |
| Cover | `templates/cover.html` | `cover.title` and `cover.hook` |
| Content slides | `templates/slide.html` | One entry in `slides` each |
| Summary | `templates/summary.html` | `summary`, four takeaways |
| Closing card | `templates/closing.html` | Nothing. It is the same in every part |

The cover, summary and closing card are drawn at 768 x 911 CSS px, the size of the original artwork, and scaled to the page. Content slides are drawn at the page size. Every slide is rendered in its own frame, so a template's styles and scripts cannot reach another slide.

## episode.json

```json
{
  "format": 2,
  "part": "07",
  "topic": "Rate Limiting",
  "source_folder": "07-rate-limiting",
  "document_title": "Rate limiting in Go: token bucket",
  "cover": {"title": "Rate Limiting:", "hook": "The limit allowed 109.<br>327 got through."},
  "settings_numbers": ["06"],
  "slides": [ ... ],
  "summary": [["Title", "One or two sentences."], ...]
}
```

- `topic` is the name in the footer of every content slide.
- `document_title` becomes the title of the PDF.
- `settings_numbers` lists numbers that may appear in slide text although the program does not print them, such as the number of an earlier part.

One content slide:

```json
{
  "title": "Code: The Bucket",
  "subtitle": "The Whole Limiter in One Function",
  "body": [
    "When a request arrives, top the bucket up, then try to take a token.",
    "- **Top up:** Add the tokens earned since the last request.",
    "",
    "Below is the implementation under *bucket.go*:"
  ],
  "picture": {"type": "code", "file": "bucket.go", "func": "func (b *Bucket) Allow("}
}
```

- `body` is one paragraph per line. A line starting with `- ` is a bullet, an empty line leaves a gap, `**text**` is bold and `*text*` is italic.
- `picture` is optional. It goes under the text.
- A slide can carry two pictures: use `"pictures": [ {...}, {...} ]` instead of `picture`. They are stacked in that order, for example a diagram and then the output that proves it.
- Text is centred on a slide with a picture and left-aligned on a slide of text only, as in Parts 01 to 05. `"align": "left"` or `"align": "center"` overrides that for one slide.

The three kinds of picture:

| `type` | Fields | Shows |
| :--- | :--- | :--- |
| `code` | `file`, `func` | One whole function from a Go file in the part folder. `func` is the start of its first line |
| `terminal` | `from`, `until`, optional `highlight`, optional `file` | Lines of `out.txt`, from the first line containing `from` up to the first later line containing `until` (`null` for the end of the file). The line containing `highlight` is marked |
| `diagram` | `file` | An `.svg` file in the episode folder |

A code or terminal window is shown 742 px wide, the size used in Parts 01 to 05, or wider when its lines are long, so its text is never smaller than 22 px. A diagram is shown at the full width. When the pictures on a slide would reach the footer, a diagram gives up some of its width first; if that is not enough, everything shrinks and the build reports it.

## Diagrams

A diagram is one `<svg>` element in its own file, 720 units wide, styled with the classes in `templates/diagram.css` so that every part draws the same things the same way. The build adds the arrowheads.

| Class | Use it for |
| :--- | :--- |
| `box` | A server, a client, a service |
| `box-grey` | A helper that is not the subject |
| `box-bad` | Something that failed or is wrong |
| `store` | State: a bucket, a cache, a queue, a database |
| `token` | One unit of what a store holds |
| `label`, `small` | The name of a thing, and a detail under it |
| `note`, `good` | One short phrase for what went wrong, or for what fixed it |
| `flow`, `flow-bad` | A request, and a request that fails. Both end in an arrowhead |
| `link` | A lookup or a probe, dotted |
| `wire` | "Belongs to", a plain line |

The pieces:

```svg
<!-- a box with a name and a detail -->
<rect class="box" x="24" y="128" width="116" height="74" rx="12"/>
<text class="label" x="82" y="162">Client</text>
<text class="small" x="82" y="184">100 req/s</text>

<!-- a request from one box to the next -->
<path class="flow" d="M140 165H202"/>

<!-- a request that fans out to a box above -->
<path class="flow" d="M370 146C416 146 410 57 452 57"/>
```

Rules for diagrams:

- A diagram explains; it does not report. Put no number from the run in it. Run numbers belong in the terminal pictures and the slide text, where the build can check them.
- When two diagrams show before and after, copy the first and change only what changed, so flipping between the slides shows the difference.
- Keep text at the sizes `label` and `small` give. Smaller text cannot be read on a phone.

## Fonts

| File | Used for | Licence |
| :--- | :--- | :--- |
| `Inter.woff2`, `Inter-Italic.woff2` | Cover, summary, closing card, footers, diagrams | SIL Open Font License, `LICENSE-Inter.txt` |
| `DMSans.woff2` | The two links on the closing card | SIL Open Font License, `LICENSE-DMSans.txt` |
| `OpenSans.woff2`, `OpenSans-Italic.woff2` | Titles and body text of content slides. The body uses its condensed width | SIL Open Font License, `LICENSE-OpenSans.txt` |
| `DejaVuSansMono.woff2` | Code and terminal windows | `LICENSE-DejaVuSansMono.txt` |

They hold the Latin character set. A character outside it, such as an arrow or an emoji, falls back to a font on the machine and can look different from one machine to the next, so keep them out of slide text and program output.
