# 0039: Performance is measured only when the owner asks

Status: Accepted (2026-11-25). The owner decided that the performance measurement runs only when they say so explicitly, never on an agent's own initiative and never automatically, and that the synthetic library lives in a folder of its own outside the repository.

## Context

The phase 0 targets ([plan](../plan.md#phase-0-prove-the-risky-parts)) are measured by `cmd/measure` on a synthetic library of 150,000 images written by `cmd/synthlib` ([measured-targets.md](../measured-targets.md)). A run takes about 20 minutes at full CPU and leaves a data folder of about 400 MB; the library is 2.7 GB. It is the only honest check of the targets, and too heavy to run often or by accident.

## Decision

- **It runs only on the owner's explicit request.** No agent starts `cmd/measure`, `wails3 task measure` or `wails3 task perf` on its own, not to check a change, not as part of a review. An agent that thinks a run is needed proposes it and waits.
- **It is never part of a check.** Not in `wails3 task test`, `test:full`, `lint` or `build`, and not in any hook or CI job.
- **Its folder is outside the repository:** the folder named by `REFLIB_PERF` (on the owner's machine `J:\reflib-perf`), holding `lib150k/` (the synthetic library, `-seed 1 -n 150000`) and `runs/` (one data folder per run with its `measure.json`). `wails3 task perf` runs the measurement there; `wails3 task synthlib` writes the library again when it is missing (6 minutes, the same bytes for the same seed).
- **The owner's real folders are measured only by the owner.** The script only reads the library it is given, but no agent points it at the owner's folders.
- Old runs are not removed by the tools: the owner deletes a run folder when it is no longer wanted. The results worth keeping go into `measured-targets.md`.

## Consequences

- Performance changes are checked by unit tests and short checks first; the full measurement confirms them when the owner asks, and its result is written into `measured-targets.md` with the date.
- A regression can go unnoticed between runs. The owner runs it before a release and after changes to the backlog, the worker or the databases.
