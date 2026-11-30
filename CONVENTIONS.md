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
| `README.md` | The idea, how the simulation shows it, how to run it, sample output copied from `out.txt` |
| `go.mod` | Module `github.com/NivRave/Distributed-Systems-Simplified/NN-topic` |
| `main.go` and other `*.go` | `package main`, standard library only |
| `*_test.go` | Tests for the behaviour the post talks about |
| `out.txt` | The unedited output of `go run .` |
| `slides.pdf` | The LinkedIn carousel, as posted |

Parts made before these rules have gaps: 01, 02 and 05 have no `out.txt`
because their output changes from run to run, and 02 to 05 have no tests.
New parts have all six files.

## Numbers come from out.txt

Every number in a README or on a slide comes from `out.txt`. Never type a
number by hand.

- The simulation must print the same output on every run: use a simulated
  clock or a fixed random seed, and do not print timestamps or measured times.
- After any change to the code, regenerate it with `go run . > out.txt` and
  copy any sample output in the README from it again.

## Slides

- Source is in `slides/`: HTML templates in `slides/templates/`, one folder
  per episode in `slides/episodes/` with an `episode.json`. Its
  `source_folder` is the part folder, for example `06-load-balancing`.
- Build the images with `python slides/build.py slides/episodes/NN-topic`.
  Code images are cut from the Go files and terminal images from `out.txt`.
  See `slides/README.md` for setup.
- Images are written to `slides/out/`, which is not committed. The carousel
  is assembled from them and exported as `NN-topic/slides.pdf`.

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
5. Create `slides/episodes/NN-topic/episode.json` and build the images.
6. Export the carousel to `NN-topic/slides.pdf`.
7. In the root `README.md`, add the row to the Parts table and mark the part
   done in the roadmap. Add the LinkedIn post link once it is published.
8. Open a pull request. CI runs vet, build and tests for every part folder.
