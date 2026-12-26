# Contributing

How to set up and how a change gets in. The rules the code follows, the map of the repository and the design links are in [AGENTS.md](AGENTS.md), with the guides of [internal/app](internal/app/AGENTS.md) and [frontend](frontend/AGENTS.md) and each package's doc comment; where the two files differ, AGENTS.md is right.

## Set up

You need Windows 11, 64-bit Go 1.27, Node 22.12 or later, Zig 0.17.1 exactly (the worker's build checks it against `deps.lock.json`), and two Go tools installed with the 64-bit Go:

```powershell
go install github.com/wailsapp/wails/v3/cmd/wails3@v3.1.0
go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.15.0
```

Then check that everything builds and passes:

```powershell
wails3 build
wails3 task test        # with Docker running; without it: wails3 task test:host
```

The Go tests run in a Linux container, where no antivirus slows them, and those that hold only on Windows on your computer ([ADR 0086](docs/adr/0086-the-go-tests-run-in-linux.md)).

The first build fetches libvips into `worker/deps/`. [docs/build.md](docs/build.md) explains each tool and dependency. To run the app on test folders only, set `REFLIB_DATA` and `REFLIB_PLACES` ([docs/build.md](docs/build.md#running-the-app-on-test-folders-only)).

Before a change, read the decision records it touches ([docs/adr](docs/adr/README.md)) and the area's recent commits; before a larger one, also its part of [docs/plan.md](docs/plan.md).

## Making a change

1. **Work in a worktree on its own branch**, never in the main checkout: `git worktree add .claude/worktrees/<name> -b <type>/<name>`. Branch types: `feat`, `fix`, `chore`, `docs`, `design`, `refactor`, `test`, `perf`, `scaffold`.
2. **Design first, for anything you can see.** A new or changed screen or component is drawn on the design canvas with the design system and agreed before UI code is written.
3. **Write the change with its tests.**
4. **Run the checks**, once: `wails3 task fmt`, `wails3 task lint` (no issues), `wails3 build` and the tests of what the change touches. For a change to the UI or the shell, also start `bin\smidja-explorer.exe` on test folders and look at it. The performance measurement is not a check; it runs only when the owner asks ([ADR 0039](docs/adr/0039-measuring-performance-on-request.md)).
5. **Update the documents in the same change**: `docs/plan.md` and the diagrams follow the code; the plan holds only what is open, so an item that lands leaves it (git and the ADRs keep what was built), and a done phase keeps one line with its ADRs under Done. A new decision gets a new record and a row in [docs/adr/README.md](docs/adr/README.md); a changed decision is edited in its record, stating only the current decision.
6. **Commit, then merge into `main`** with a merge commit once the checks pass, remove the worktree and run the full `wails3 task test` once on `main`. A change to documents that no test reads needs neither build nor tests. Pushing is the owner's call.

Commit messages: the type, the area and what changed ("fix(video): the player keeps its place"), with the types of the branches above, a blank line, then what changed and why as a short list.

## Secrets: gitleaks

Nothing leaves the machine holding a secret or personal information. [gitleaks](https://github.com/gitleaks/gitleaks) checks for it with its own secret rules plus the repository's, in `.gitleaks.toml`: home folders that name a person, and email addresses other than the published author one. It runs before a push and before the installer is built, never at commit time. It is pinned to 8.30.1:

```powershell
go install github.com/zricethezav/gitleaks/v8@v8.30.1   # or: winget install Gitleaks.Gitleaks
wails3 task hooks:push    # once per clone, and again when scripts/git-hooks/pre-push changes
wails3 task secrets       # by hand: all history, then staged and unstaged changes
```

The hook scans only the commits being pushed and stops the push on a finding. A real secret is replaced first, then taken out of history. A false positive, or a finding looked at and allowed to stay, goes in `.gitleaksignore` by its fingerprint, with a comment saying why.

## Notes beside the rules

- Fix the code, not the linter. A `nolint` needs a reason beside it.
- A component takes what it shows as props and knows nothing about the screen it is on.
- A new migration pair: `wails3 task db:new CLI_ARGS=add_something`, or `CLI_ARGS="-store thumbs add_something"` for `thumbs.db` (`vectors` likewise). The tests run the down script, so it has to work.
- The worker speaks JSON lines over stdin and stdout: [docs/design/protocol.md](docs/design/protocol.md).
- Write documents plainly: short sentences, no filler, tables for anything with columns.

## Licence

The project is [MIT](LICENSE). By contributing you agree that your change is released under it and that you have the right to contribute it. A new dependency needs a licence MIT code can ship (MIT, BSD, Apache-2.0, MPL; LGPL only as a separate library; no GPL in the app or the worker) and a row in [THIRD-PARTY-NOTICES.md](THIRD-PARTY-NOTICES.md) and [docs/build.md](docs/build.md) in the same change.

## Reporting a problem

A security problem is reported privately: [SECURITY.md](SECURITY.md). For anything else:

Say what you did, what you expected and what happened, with the commit you built from and, for a crash, the log. A folder or file that reproduces it helps most. Do not attach images you would not want others to see.
