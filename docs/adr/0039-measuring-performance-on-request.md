# 0039: Performance is measured only when the owner asks

Status: Accepted.

## Context

The phase 0 targets ([plan](../plan.md#phase-0-prove-the-risky-parts)) are measured by `cmd/measure` on a synthetic library of 150,000 images written by `cmd/synthlib` ([measured-targets.md](../measured-targets.md)). A run takes about 20 minutes at full CPU and leaves a data folder of about 400 MB; the library is 2.7 GB. It is the only honest check of the targets, too heavy to run by accident.

## Decision

- **It runs only on the owner's explicit request.** No agent starts `cmd/measure`, `wails3 task measure` or `wails3 task perf` on its own, not to check a change, not in a review. An agent that thinks a run is needed proposes it and waits.
- **It is never part of a check**: not in `wails3 task test`, `test:full`, `lint` or `build`, nor in any hook or CI job.
- **Its folder is outside the repository**: the one named by `REFLIB_PERF` (on the owner's machine `J:\reflib-perf`), holding `lib150k/` (the synthetic library, `-seed 1 -n 150000`) and `runs/` (one data folder per run with its `measure.json`). `wails3 task perf` runs the measurement there; `wails3 task synthlib` writes the library again when it is missing (6 minutes, the same bytes for the same seed).
- **The owner's real folders are measured only by the owner.** No agent points the tool at them.
- The tools do not remove old runs; the owner does. Results worth keeping go into `measured-targets.md`, with the date.

## Consequences

- Performance changes are checked by unit tests and short checks first; the full measurement confirms them when the owner asks.
- A regression can go unnoticed between runs. The owner runs it before a release and after changes to the backlog, the worker or the databases.
