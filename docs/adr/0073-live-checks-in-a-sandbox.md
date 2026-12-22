# 0073: Live checks run in a sandbox

Status: Accepted (the owner, 2026-12-08).

Diagram: [a live check in a sandbox](../diagrams/live-check.svg).

## Context

Unit tests leave some things unchecked: the built app on a real desktop, its web view, the system's dialogs, the installer. A live check that drives a scratch instance of the app on the owner's desktop through UI Automation, even with `REFLIB_BACKGROUND=1` ([build.md](../build.md#running-the-app-on-test-folders-only)), switches the owner's focus: the owner's typing can land in the scratch app, and a system dialog the app opens appears on the owner's screen. Such a check could run only while the owner is away, and only with Invoke and Toggle, never keys, text or the mouse, so it could not reach a table row or a file dialog.

Windows Sandbox (Windows 11 Pro) is a throwaway Windows with its own desktop, keyboard and mouse. It sees only the folders it is given, and nothing it does is kept.

## Decision

- **A live check runs inside a sandbox**, never on the owner's desktop. `wails3 task livecheck CLI_ARGS="-check <name>"` builds the portable folder and writes a small synthetic library (`cmd/synthlib`, 300 files). `cmd/livecheck` then starts the sandbox and waits for the result. It exits 0 when every step passed, 1 when one failed and 2 when it could not run.
- **The sandbox sees only:**
  - the built app, the driver, the library and the recorder, all read only;
  - one results folder, `bin/livecheck/<check>-<time>`, which it may write;
  - for a check that needs one, its fixture, read only: what the check is run against beside the library (the marketplace's check: a static source in three states, made for the run with a throwaway key; the dead-link checker's: the fake websites' program and the checker's package, signed by a throwaway key).

  The network is off unless the run asks for it (`-net`). The clipboard, printers, microphone and camera are kept from the host. The app runs with its own data folder inside.
- **Inside, a check may do what a person does**: press, type, send keys, click, and open the system's dialogs. All of it reaches only the sandbox.
- **A check is data**: `build/livecheck/checks/<name>.json` lists its steps on the app's controls by their accessible names, as the English interface text gives them. The steps are `wait`, `invoke`, `menu` (a control's context menu), `type`, `keys` (on the app, or on a named control focused first), `shot`, `tree` (what UI Automation sees, the controls by kind and name), `pause`, `serve`, which answers a folder of the fixture over HTTP on loopback inside the sandbox, so the app reaches a server there with the network off, `start`, which starts a program of the fixture in the background until the check ends, for a server a folder of files cannot be, and `run`, which runs a script of the driver's own (`scripts/` in its folder) to its end, for what no control shows, such as the files and registry entries an installer leaves. A step's name or text, or a script's argument, may name a value of the fixture's `vars.json` as `${name}`, filled in before the plan is written. A check's `env` is set in the app's environment, so the programs the app starts get it too. `internal/livecheck` validates a check and turns it into the driver's `plan.json`, with every default filled in.
- **The results:**
  - `steps.jsonl`, one line per step;
  - at a failed step, what UI Automation saw (`fail-<n>.txt`), so a name the check expects can be compared with those there are;
  - `done.json`, written last;
  - a picture for each `shot`, and `fail-<n>.png` of the screen at a failed step;
  - the app's logs;
  - with `-record`, `check.mkv`, a video of the sandbox's desktop. It is recorded by ffmpeg from the host's `PATH`, a tool that is never shipped.

  The driver shuts the sandbox down when it is done, unless the run keeps it open (`-keep`).
- **Each system is one part beside the others.**
  - `internal/livecheck` is what every system shares: the checks, the plan, the results, the run and the `Sandbox` interface. It holds no system's code.
  - A system adds three pieces:
    - a package with its `Sandbox` (`internal/livecheck/winsandbox`: the `.wsb` file, starting and stopping Windows Sandbox);
    - a driver folder (`build/livecheck/windows`: PowerShell over UI Automation, screenshots, the keys and the mouse, the recording with `gdigrab`);
    - a row in `cmd/livecheck`'s table, which picks a sandbox by name (`-sandbox`) and never by the operating system.
  - A test holds every driver to every kind of step.
  - depguard keeps `internal/livecheck` from importing a system's package, and the app from importing any of it.
- **The owner turns the sandbox on once**: in an administrator's PowerShell, `Enable-WindowsOptionalFeature -Online -FeatureName Containers-DisposableClientVM -All`, then a restart. Windows runs one sandbox at a time, and the tool refuses to start while one is open.

## Consequences

- A live check no longer waits for the owner to be away, and may use keys, text, clicks and dialogs.
- The sandbox's own window opens on the owner's screen once at the start. It is the only thing a run shows there.
- **The host lends its WebView2 runtime**, mapped read only and registered in the sandbox when the sandbox's own cannot be used: since a Windows update its registry names a runtime whose files are not there (seen 2026-12-21), and the app then draws no window.
- **There is no CUDA in the sandbox.** A check of the models runs on the CPU or is left to `cmd/modelrig`.
- **There is no Docker in the sandbox.** Windows Sandbox gives its Windows no virtualisation of its own (no nested Hyper-V, so no WSL 2 and no Docker engine), and it has no network to install one. An extension that runs in Docker is checked there as its own code built for Windows and started by the app as an `exe` extension, the same protocol and hooks; its image is checked on the host by the extensions' conformance check, without the app's window.
- Each run starts from a clean Windows: about half a minute to start, and nothing carried from the last run.
- Names in a check follow the English interface text. When a label changes, the check changes with it.
- Linux adds its own sandbox, for example a container or a virtual machine with a display. It also adds a driver over AT-SPI and ffmpeg's `x11grab`, and a row in the table. The checks and the runner stay as they are.
