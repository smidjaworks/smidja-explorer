# 0075: A structured log and local metrics

Status: Accepted (the owner, 2026-12-09). Built: the structured log, and the metrics (board 218).

## Context

The app already had one log: the standard `log` went to `logs/reflib.log` in the data folder and to stderr. Wails' warnings, the worker's stderr and llama-server's output went there too, and a crash of the Go runtime went to `crash.log`. But there were about 420 `log.Printf` calls in about 95 files. They had no level, no area and no fields, so the log could only be read, never filtered or counted.

There were no metrics either. The Queue's board shows the background work as it runs, `REFLIB_SLOW_QUERY_MS` logs slow queries, and `cmd/measure` runs only on request (ADR 0039). How long the worker's calls take, how many queries each store runs, and how the heap grows over a day were all unknown.

Telemetry, data sent off the owner's machine, stays on the plan's "Not doing" list.

## Decision

### The log

- **The app logs through `log/slog`, by `internal/applog`.** Each package takes one logger at package level, `var logger = applog.For("<area>")`, and writes `logger.Error("what failed", "err", err)`.
  - The message is a constant phrase.
  - Every value is a field: `err`, `path`, `file`, `kind`, `model`, `op`, `took`, `n`.
  - A logger taken before the log opens finds the log's handler at each record.
- **`reflib.log` holds one JSON line per record**: `time`, `level`, `msg`, `area` and the fields. stderr gets the same records as text. The file keeps its rotation (5 MB, one old file) and `crash.log` is unchanged.
- **The levels:**
  - Error: a failure.
  - Warn: something odd the app carries on past.
  - Info: a start, an end, an outcome worth keeping.
  - Debug: detail per item.

  `REFLIB_LOG_LEVEL` sets the lowest level kept (`info` by default). There is no setting in the interface.
- **The programs the app starts log into it with their name and process ID**: the worker and llama-server, each line one record with `area=worker`, `program` and `pid`. They are handed `applog.Sink` where a writer is asked for.
- **The linter keeps it so**: depguard's `structured-log` rule refuses the standard `log` outside tests and `cmd/`.

### The metrics

- **Kept on this machine only, with the standard library**: counters and timings in memory, in `internal/metrics`; the runtime's own figures (heap, GC, goroutines) from `runtime/metrics`. No Prometheus client, no OpenTelemetry, no port.
- **Named as Prometheus names them**:
  - `<subsystem>_<name>_<unit>`;
  - counters end in `_total` and timings in `_seconds`;
  - a label only of a small fixed set (method, store, kind), never a path or a tag.

  A later export would then be only a formatter.
- **Cheap where it counts**: a timing is a handful of atomic adds, no lock: a count, the slowest, the last, and fixed buckets a quarter of a doubling wide from 0.1 ms to about 60 s. The median and the 95th of a hundred are read from the buckets, off by at most a tenth.
- **Measured where everything passes**:
  - the worker client's calls, from the request sent to its reply (`worker_call_seconds`, label the protocol's method);
  - a query hook on every database `internal/sqlitedb` opens, the migrations and the checkpoints left out (`store_query_seconds` and `store_query_slow_total`, label the file's name without `.db`); slow is past `REFLIB_SLOW_QUERY_MS`, 250 ms without it;
  - the end of every background pass, at the Queue's board (`job_pass_seconds` and `job_pass_files_total`, label the job's kind);
  - the thumbnail route (`thumb_serve_seconds`).
- **Read where the owner looks**:
  - a snapshot every five minutes and at quit, one JSON line in `logs/metrics.jsonl` (the figures since the start and the runtime's), rotated like `mcp.jsonl`; the last 288 steps (24 hours) are kept in memory for the lines on screen;
  - the card Measured on this computer in About and diagnostics (board 218): the worker, the databases, the memory and threads, the background work and the thumbnails, each row with its Sparkline of the day; read when the page opens and on Refresh, never polled; Copy details includes the figures without the lines.

## Consequences

- The log can be filtered by level and area, and read by a program, without parsing sentences.
- A package that logs imports `internal/applog`, which imports nothing of this module.
- The metrics answer "how often" and "how long" without parsing the log, and leave the machine only when the owner copies them.
