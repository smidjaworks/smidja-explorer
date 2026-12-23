# 0021: Background work yields to the user and to other programs

Status: Accepted. The behaviour and its detection in Go are decided; the signals and thresholds are a proposal.

## Context

Tagging, embedding and captioning 150,000 files takes the GPU and CPU for hours. It must not run while a game or another important program does, and the app detects that itself.

## Decision

### A governor in the Go app decides when background work may run

The scheduler asks the governor before handing out any background job. It answers **run**, **reduced** (fewer requests in flight) or **paused** per class of work.

| Class            | Examples                                                                                                                                               | When it runs                                                           |
|------------------|--------------------------------------------------------------------------------------------------------------------------------------------------------|------------------------------------------------------------------------|
| Interactive      | Every thumbnail and preview on screen, in a library folder or not ([0026](0026-thumbnail-sizes-and-on-screen-priority.md)); anything asked for by hand | Always; no pause applies                                               |
| Light background | Folder listing, reading the download origin, thumbnail backlog                                                                                         | Unless the machine is busy; fewer threads while the user is active     |
| Heavy background | Tagger, embeddings, captions, re-embedding after a model change                                                                                        | Only when the machine is free, in the scheduled hours, or on "run now" |

### Signals

Read from Go through Windows system calls, without cgo, behind the platform interface ([0011](0011-windows-first-portable.md)).

| Signal                                    | Source on Windows                                                                                                                                                               | Used for                                           |
|-------------------------------------------|---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|----------------------------------------------------|
| Full-screen game or presentation in front | The shell's notification-state query                                                                                                                                            | Pause heavy and light background                   |
| A listed program is running               | Process list against user-added names                                                                                                                                           | Pause heavy background                             |
| GPU used by others                        | NVIDIA's management library per process; Windows' GPU Engine counters per process where NVML gives none; the whole card, read only while our worker is idle, as the last resort | Pause heavy background; whether a model fits       |
| CPU load from others                      | System time counters, less our own processes                                                                                                                                    | Reduce light background                            |
| User activity                             | Time since last keyboard or mouse input                                                                                                                                         | Light background runs fuller when the user is away |
| On battery                                | Power status                                                                                                                                                                    | Pause all background work                          |
| Time of day                               | The clock                                                                                                                                                                       | Scheduled hours                                    |

The app's own processes are always subtracted: the app, the worker, and the WebView2 processes of its window; resuming depends only on what other programs do. Each signal holds the classes the table names, not all background work at once: others' GPU use holds the models and leaves the thumbnail backlog running ([0047](0047-phase-4-fast-models.md) §12).

### Modes

| Mode                       | Heavy background runs                                             |
|----------------------------|-------------------------------------------------------------------|
| Automatic (default)        | No game or listed program, GPU free of other work, on mains power |
| Scheduled                  | Only inside chosen hours, and not during a game                   |
| Only when I say (`manual`) | Only on "run now"                                                 |

The controls sit in the status pill at the right of the tab strip ([0022](0022-tabs-and-window-chrome.md)), which always says why work is paused.

### The owner's pauses

- **Pause and resume all.** The status pill's one button pauses all background work; its Resume ends that pause and every pause of a kind.
- **Pause and resume one kind.** Each kind of background work with a line in the Queue ([0048](0048-one-line-per-kind-of-background-work.md)) that waits on the backlog's hold has a pause of its own: thumbnails, sources, fingerprints, palettes, layouts, the models, the classifier, tags from descriptions, the merge, the census, look-alike groups, description groups, sequences, the search index, the clean-up, the library's copy and the comparison (`job.PausableKinds`). The models' pause is the mode "Only when I say" (`manual` above), and resuming them puts back the mode before it ([0047](0047-phase-4-fast-models.md) §12). The backlog keeps the set of kinds paused, and the background state lists them. Scans, the library check and the pruning are not held by a pause; the work started elsewhere (export, import, download, transfer) has its own controls; Go refuses a pause of them. Resuming one kind while all work is paused turns that pause into a pause of every other kind, so only that kind goes on.
- **Resume now and Run now.** "Resume now" is on a paused card, as the card's pause toggle: the button that reads Pause (pause icon) while the kind can run reads Resume (play icon, pressed) in the same place while the owner paused it. It ends that kind's pause and a timed pause ("pause for an hour"), and nothing more; the models go back to the mode they had, and keep their program list, GPU check and set hours. "Run now" is on a held card and the other held states: it runs the models now whatever those say, until the run-now limit, and also ends when their work runs out. While a full-screen program or the battery holds the work, either one asks first; on yes all background work runs past those two holds until the run-now limit. That run past the holds is kept apart from "Run now": the models' work running out does not end it, and it lifts no hold of the models' own. Stop, "pause for an hour" and a lower run-now limit end or shorten both.
- **Kept across a restart.** The pause of all work and the kinds paused one by one are stored in `library.db`'s settings (`background.ownerPause`) each time the owner changes them, from the status pill, the Queue or the tray, and given back to the backlog at the start, before any job runs; Resume is kept the same way. "Pause for an hour" is not kept: it ends with the app.
- **Since when.** Each card of the Queue says since when its kind is paused or held (board 61): the job board dates the state of each line, and keeps the date while the state and its reason last; turning a pause of all work into a pause of every other kind keeps it ([0048](0048-one-line-per-kind-of-background-work.md)).

### Limits

The governor's numbers are a setting, `backgroundLimits`, which the governor follows at once, without a restart. Go checks each against its bounds and refuses a value outside them; Reset goes back to the defaults. A stored value outside its bounds reads as its default.

| Limit                                                                   | Default  | Bounds         |
|-------------------------------------------------------------------------|----------|----------------|
| Quiet period before resuming                                            | 2 min    | 10 s to 30 min |
| Others' GPU use that holds the models                                   | 15 %     | 1 to 100 %     |
| Others' encoder use that holds them                                     | 10 %     | 1 to 100 %     |
| Use under which the card is quiet                                       | 5 %      | 0 to 100 %     |
| Window others' use is averaged over                                     | 10 s     | 4 s to 2 min   |
| Longest "Run now", and a run past a full-screen program and the battery | 2 h      | 5 min to 24 h  |
| Card memory a model leaves free                                         | 1,024 MB | 0 to 16,384 MB |

Lowering the run-now limit shortens a "Run now" and a run past the holds in force.

### Reacting

- Pausing is immediate: no new job is handed out; jobs in flight finish (a GPU batch takes seconds).
- Resuming waits for a quiet period, so a game's loading screen does not restart the work.
- When heavy work is held, the app frees the graphics card at once: once the batch in flight ends, it unloads the models and restarts the worker without the runtime, which ends the CUDA context too; thumbnails pause for about a second. The models load again with the first heavy job after the hold ([0047](0047-phase-4-fast-models.md) §12).
- A model server the app runs is stopped, which frees the card, and starts again with the next batch after the hold; a server the owner runs is left alone and only gets no requests ([0059](0059-model-contracts-and-search-by-meaning.md) §2).
- The worker always runs at below-normal priority.

### The two holds' switches

The holds for a full-screen program and for the battery each have a switch in the settings' section "Background work" (board 7): "Pause while a full-screen program is in front" and "Pause on battery", both on by default. The governor still looks; a signal whose switch is off holds nothing, and turning a switch off during its hold ends it at the next look, without the quiet period.

The governor, signals, schedule and policy are Go; the worker needs no change ([0005](0005-worker-process.md)).

The thumbnail backlog does not wait for the user to be away: it runs below normal priority whenever the governor does not hold it, and what is on screen comes first.

## Alternatives considered

Rejected: low priority alone (nothing for the GPU), manual start or a schedule alone, detection in the worker (no view of the queue).

## Consequences

- The backlog takes longer in calendar time but is never noticed.
- Loading and unloading models is routine, so it must be reliable and fast.
- Not verified: that the shell's state reports borderless-window games (fallback: GPU use and the program list).

## Not decided

- The thresholds' measured values: the defaults are 15 % of others' GPU use over 10 seconds and a quiet period of 2 minutes ([0047](0047-phase-4-fast-models.md) §12), to be measured on the owner's machine only when the owner asks; until then the owner may change them under Limits.
- Whether game launchers are pre-filled in the program list.
