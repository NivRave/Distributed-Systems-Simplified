# Conventions

## Folder names

- One folder per part: `NN-topic`. `NN` is the two-digit part number, `topic`
  is lowercase words joined by hyphens: `06-load-balancing`.
- Part numbers follow publishing order. A published number is never reused or
  renumbered, because LinkedIn posts link to it.
- The slide episode for a part uses the same name:
  `slides/episodes/06-load-balancing/`.

## Files in every part

| File | What it is |
| :-- | :-- |
| `README.md` | The idea, how the simulation shows it, how to run it, sample output copied from `out.txt`, and a "What is simplified" section |
| `go.mod` | Module `github.com/NivRave/Distributed-Systems-Simplified/NN-topic` |
| `main.go` and other `*.go` | `package main`, standard library only |
| `*_test.go` | Tests for the behaviour the post talks about |
| `out.txt` | The unedited output of `go run .` |
| `slides.pdf` | The LinkedIn carousel, as posted. From part 07 on it is written by `slides/build.py` |

Parts made before these rules have gaps: 01, 02 and 05 have no `out.txt`
because their output changes from run to run, and 02 to 05 have no tests.
New parts have all six files.

The "What is simplified" section says what the simulation leaves out or
chooses in order to make its point: the simulated clock, the timing of a
fault, what a real system would also do.

## Numbers come from out.txt

Every number in a README or on a slide comes from `out.txt`. Never type a
number by hand.

- The simulation must print the same output on every run: use a simulated
  clock or a fixed random seed, and do not print timestamps or measured times.
- Keep output lines to 64 characters or fewer, and print no emoji. The lines
  are shown on slides, and emoji look different on every machine.
- A number is what the program printed for these settings. Do not call it
  measured, and say what the settings were wherever the number is used.
- After any change to the code, regenerate it with `go run . > out.txt` and
  copy any sample output in the README from it again.

## Slides

From part 07 on, a carousel is built from the repo. Parts 01 to 06 were
assembled by hand and their `slides.pdf` files are kept as posted.

- The templates, fonts and build script are in `slides/` and are shared by
  every part. A part does not change them. If a part needs something the
  templates cannot do, that is a change to `slides/` in its own pull request.
- A part adds one folder, `slides/episodes/NN-topic/`, with an `episode.json`
  (the text of every slide and which code and output to show) and one `.svg`
  file per diagram.
- Build with `python slides/build.py slides/episodes/NN-topic`. It writes
  `NN-topic/slides.pdf` and a preview image of every slide in `slides/out/`,
  which is not committed. See `slides/README.md` for setup and the format.
- Code on a slide is cut from the Go files and terminal output from
  `out.txt`. A function shown on a slide is a whole function of about 15
  lines.
- A number in slide text must be in `out.txt`, or be a setting listed under
  `settings_numbers` in `episode.json`. The build fails otherwise.
- A deck has 10 to 13 slides: the cover, 7 to 10 content slides, the summary
  and the closing card. Each content slide carries one idea and is filled,
  like the slides of parts 01 to 05: a picture and the output that proves it
  go on the same slide.
- Look at every preview before committing the PDF.

## Writing

Plain wording in READMEs and commit messages: say what the code does and what
the output shows. No emoji in the root README.

## Adding a part

1. Create `NN-topic/` with the next free number and run
   `go mod init github.com/NivRave/Distributed-Systems-Simplified/NN-topic`.
2. Write the simulation and tests. Run `go vet ./...` and `go test ./...`.
3. Run `go run .` twice and check the outputs are identical, then save it
   with `go run . > out.txt`.
4. Write `README.md`, copying sample output from `out.txt`.
5. Create `slides/episodes/NN-topic/episode.json` and its diagrams.
6. Build the carousel with `python slides/build.py slides/episodes/NN-topic`.
   Fix anything it reports, look at every preview, and commit
   `NN-topic/slides.pdf`.
7. In the root `README.md`, add the row to the Parts table and mark the part
   done in the roadmap. Add the LinkedIn post link once it is published.
8. Open a pull request. CI runs vet, build and tests for every part folder.
