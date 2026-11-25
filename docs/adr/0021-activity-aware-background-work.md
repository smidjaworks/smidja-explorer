# 0021: Background work yields to the user and to other programs

Status: Accepted in principle (2026-11-22). The owner asked for the behaviour and for the detection to be in Go; the signals and thresholds below are a proposal.

## Context

Tagging, embedding and captioning 150,000 files uses the GPU and the CPU for hours. The owner does not want that to run while a game or another important program is using the machine. The work should happen periodically or when the machine is otherwise unloaded, and the app has to detect that itself.

## Decision

### A governor in the Go app decides when background work may run

The scheduler asks one component, the governor, before handing out any background job. The governor watches the machine and answers with one of three states per class of work.

| Class | Examples | When it runs |
|---|---|---|
| Interactive | Thumbnails and previews for what is on screen; anything the user asked for by hand | Always |
| Light background | Folder listing, reading the download origin, thumbnail backlog | Unless the machine is busy; with fewer threads while the user is active |
| Heavy background | Tagger, embeddings, captions, re-embedding after a model change | Only when the machine is free, or in the scheduled hours, or when the user says "run now" |

States: **run**, **reduced** (fewer requests in flight), **paused**.

### Signals

All are read from Go through Windows system calls, without cgo. Each sits behind the platform interface ([0011](0011-windows-first-portable.md)).

| Signal | Source on Windows | Used for |
|---|---|---|
| A full-screen game or presentation is in front | The shell's notification-state query, which reports full-screen Direct3D, busy and presentation modes | Pause heavy and light background at once |
| A listed program is running | The process list, matched against names the user has added | Pause heavy background |
| GPU is in use by others | NVIDIA's management library, which the driver installs: utilisation, and memory held per process, leaving out our own processes | Pause heavy background; decide whether a model fits |
| CPU load from others | System time counters, minus our own processes | Reduce light background |
| User activity | Time since the last keyboard or mouse input | Light background runs fuller when the user is away |
| On battery | Power status | Pause all background work |
| Time of day | The clock | Scheduled hours |

The app's own load would make the GPU and CPU look busy. So the governor always subtracts the app's and the worker's own processes, and takes the decision to resume only from what other programs are doing.

### Modes the user can choose

| Mode | Heavy background runs |
|---|---|
| Automatic (default) | When no game or listed program is running, the GPU is free of other work, and the machine is on mains power |
| Scheduled | Only inside chosen hours, and still not during a game |
| Manual | Only when the user presses "run now" |

"Run now" and "pause for an hour" are available from the status pill from phase 4; the pill always says why work is paused. Phase 1a has one pause and resume button only.

### Reacting

- Pausing is immediate: no new job is handed out. Jobs in flight finish; a GPU batch takes at most a few seconds.
- Resuming waits for a quiet period, so a game's loading screen does not start the work again.
- After a pause of more than a short time the app unloads its models with `unload_model`, so the GPU memory goes back to the game. Loading them again costs seconds.
- The caption model lives in a separate server. The app stops sending requests; whether it can also ask that server to release its memory depends on the server and is not verified.
- The worker process runs at below-normal priority all the time, so even when work is allowed it gives way to whatever the user is doing.

### Zig and Go

The governor, its signals, the schedule and the policy are Go. The worker needs no change: the app already controls how many requests are in flight and which models are loaded. This follows the rule the owner set for the whole project: **anything that can be done in Go is done in Go; Zig holds only what needs the C libraries** ([0005](0005-worker-process.md)).

## Alternatives considered

- **Always run at low priority and rely on the operating system**: process priority shares the CPU fairly well, but it does nothing for the GPU. A game would lose frame rate and GPU memory.
- **Only manual start**: simplest, but the backlog never gets done unless the owner remembers.
- **Only a schedule**: predictable, but wrong whenever the owner plays in the scheduled hours or the machine is off at night.
- **Detection in the worker**: the worker has no view of the queue and is restarted at will; the decision belongs where the queue is.

## Consequences

- The backlog takes longer in calendar time, in exchange for never being noticed.
- A new component, a few system calls per platform, and settings for the mode, the hours and the program list.
- Loading and unloading models becomes routine, so it must be reliable and reasonably fast.
- On Linux the signals differ (no shell notification state; the NVIDIA library exists); the policy is unchanged.
- Not verified: that the shell's notification state reports borderless-window games, which many games use, and that NVIDIA's library can be called from Go without cgo and reports per-process use on consumer cards. Both are phase 0 checks. If borderless games are missed, the fallback is the GPU-use signal and the program list.

## Not decided

| Question | Needed by |
|---|---|
| Thresholds: how free the GPU must be, how long the quiet period is | Phase 4, by trying |
| Whether the thumbnail backlog should also wait for the user to be away, or only slow down | Phase 1 |
| Whether known game launchers are pre-filled in the program list | Phase 4 |

## Amended 2026-11-23

- Phase 1a builds a small part of this: automatic pause of the backlog for a full-screen game and on battery, the worker at below-normal priority, and one pause and resume button. The modes, the program list, GPU use by others and the scheduled hours are phase 4.
- "Interactive" is confirmed to cover every thumbnail and preview on screen, in a library folder or not, and no pause applies to it ([0026](0026-thumbnail-sizes-and-on-screen-priority.md)).
- The controls sit in the status pill at the right of the tab strip, not in a status bar ([0022](0022-tabs-and-window-chrome.md)).

## Amended 2026-11-25

- Each of the two holds of phase 1a has a switch in the settings' section "Background work" (board 7): "Pause while a full-screen program is in front" and "Pause on battery". Both are on until the owner turns one off; the governor still looks, and a signal whose switch is off holds nothing. Turning a switch off during its hold ends the hold at the next look, without the quiet period.
