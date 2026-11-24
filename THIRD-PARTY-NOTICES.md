# Third-party notices

Reference library is released under the [MIT licence](LICENSE). It is built from other people's work, which stays under its own licences. This file lists what a build contains today and what later phases add.

It is a summary, not legal advice. The licence text of each component is in that component's own source, which the build downloads; a packaged release must carry those texts in a `licenses` folder ([docs/build.md](docs/build.md), step 5). That step is not built yet, and no release has been made.

## Compiled into the app today

| Component | Used for | Licence |
|---|---|---|
| [Wails v3](https://github.com/wailsapp/wails) and `@wailsio/runtime` | The window and the bridge between Go and the UI | MIT |
| [Bun](https://github.com/uptrace/bun) and its SQLite dialect | Reading and writing the library | BSD-2-Clause |
| [modernc.org/sqlite](https://gitlab.com/cznic/sqlite) | SQLite, translated to Go | BSD-3-Clause; SQLite itself is in the public domain |
| [golang.org/x/sys](https://pkg.go.dev/golang.org/x/sys) | Windows system calls | BSD-3-Clause |
| [Preact](https://github.com/preactjs/preact) and `@preact/signals` | The UI | MIT |
| [Geist and Geist Mono](https://github.com/vercel/geist-font) | The interface's fonts, shipped as files | SIL Open Font License 1.1; the text is `frontend/src/ui/fonts/OFL.txt` |
| The Go and Zig standard libraries | Everything else | BSD-3-Clause; MIT |

These bring further modules with them (listed as indirect in `go.mod` and in `frontend/package-lock.json`). Their licences have not been reviewed one by one; that review is part of the packaging step.

## Used to build, not shipped

Vite, TypeScript, Prettier, golangci-lint and the Wails tools. For the UI's unit tests: Vitest, `@testing-library/preact` and happy-dom (all MIT).

## Planned, not in a build yet

| Component | Phase | Licence | What it asks of us |
|---|---|---|---|
| libvips and its decoders (8.18.7, the `web` build as one DLL, `libvips-42.dll`) | 1a, in use | LGPL-2.1 or later; the decoders LGPL, MIT, BSD, MPL | Kept as a separate DLL a user can replace; their licences shipped |
| ONNX Runtime | 4 | MIT | Notice |
| CUDA and cuDNN | 4 | NVIDIA's licences | Downloaded onto the user's machine, not shipped; to be read before any release |
| gallery-dl | 5 | GPL-2.0 | A separate program the user downloads; not linked, not shipped |
| Models | 4 and 5 | Per model | Shown in the catalogue before download |

The MIT licence covers this repository's own code only. It does not change the terms of anything above, and a release that includes libvips has to meet the LGPL for that part.
