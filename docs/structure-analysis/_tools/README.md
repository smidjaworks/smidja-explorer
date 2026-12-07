# The analyses' tools

The programs, scripts, inputs and trial resolutions the six analyses of 2026-12-06 were made with, copied from the session's scratch folder so they outlive it. Binaries and outputs were left out (`xref.exe`, `an.exe`, `edges.exe`, `gopls.exe`, the `*.out` files, `edges.tsv`, `rep/`); rerun the programs to get them again. The leading underscore of this folder keeps the Go tool out of it: `go vet ./...`, `go test ./...` and lint do not see these files, and each Go program here is a module of its own.

Use the 64-bit Go (`C:\Program Files\Go\bin`, `GOARCH=amd64`) for every Go program, and run them against a worktree checked out at the commit to analyse, never the main checkout.

## Go programs

| Folder | What it does | How to run |
|---|---|---|
| `xref/` | Loads `internal/app` with its tests through `go/packages` and reports, for a spec of declarations to move, the names that cross the border, split methods and composite literals; `-helpers` reports a helper's users by cluster, `-fields Core` every field of `Core` by cluster | `cd xref && go build -o xref.exe .`, then `xref.exe -dir <worktree>/internal/app -spec ../step4d.spec [-lower ../lower4.spec]`; `-helpers ../base.helpers -clusters ../clusters.txt`; `-fields Core -clusters ../clusters.txt` |
| `edges/` | Dumps every use in one file of `internal/app` of a name declared in another file of it (`edges.tsv`; with `tests`, the tests' uses too) | `cd edges && go build -o edges.exe .`, then `edges.exe <worktree>/internal/app > edges.tsv` and `edges.exe <worktree>/internal/app tests > edges_tests.tsv` |
| `an/` | Groups `edges.tsv` by `groups.tsv` (file to step) and `overrides.tsv` (names moved by name), and prints a step's ties, the matrix, the `Core` fields, and the tests per group | `cd an && go build -o an.exe .`, then `an.exe edges.tsv <group>`, `matrix`, `corefields`, `tests:<group>`, `testfiles:<group>` |

## Scripts

| File | What it does |
|---|---|
| `rename.sh <list>` | Dry-runs renames (`file\|regex of the declaration line\|identifier\|NewName`) with `gopls rename -d`, writing nothing. Needs `GOPLS`, a gopls v0.24.0 or newer (build it from the module cache: `go build -o gopls.exe golang.org/x/tools/gopls@v0.24.0`; the v0.8.0 on `PATH` cannot read this code), and `APP`, the `internal/app` folder of a worktree. Lists: `step4.renames`, `step4b.renames`, `step6.renames`, `s6b.renames`, `step7.renames`, `step89.renames` |
| `canvasmerge.py BASE BRANCH [THEIRS=main]` | The three-way merge of `design/canvas/project/canvas.json` by board, to standard output |
| `starthere.py [REV]` | Checks Start here against `canvas.json`; run from the repository root |
| `canvasdiff.py`, `canvas2.py`, `canvas3.py` | The boards, order and overlaps a branch and `main` changed |
| `keys.py BASE TIP` | Catalogue keys a branch adds, uses that `main` removed, or lacks in `cs.ts` |
| `stateuse.py BASE TIP` | A branch's new uses of `state.ts` exports that `main` moved |
| `apiuse.cjs <frontend folder>` | Lists the views' value imports of `../api` and whether each export reaches a binding; needs the folder's `node_modules` |
| `ties.awk` | Summarises an `an` report |

## Inputs

`*.spec` (the declarations of a step), `*.helpers` (the base's helper lists), `clusters.txt` (file name to cluster), `groups.tsv`, `overrides.tsv`, `testgroups.tsv` (the groups of the features analysis).

## Trial resolutions

`trial-ff-conflicts-resolved.patch`, `trial-seq-sequences.go.merged`, `trial-small-open-go-on-main.patch`, `trial-all-three-go-on-main.patch`: the Go side of the paused branches' trial merges on `main` at `029c41ca`. For reference only: their non-Go conflicts took `main`'s side.
