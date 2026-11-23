import { signal } from "@preact/signals";
import { boot, onWorkerState, toApiError, type ApiError, type BootInfo, type WorkerState } from "./api";

const info = signal<BootInfo | null>(null);
const worker = signal<WorkerState | null>(null);
const failure = signal<ApiError | null>(null);

/** Loads the first frame's data and follows the worker's state. Called once. */
export function start(): void {
  onWorkerState((next) => {
    // An event older than what we hold is dropped; rev only goes up.
    if (!worker.value || next.rev > worker.value.rev) worker.value = next;
  });
  boot()
    .then((b) => {
      info.value = b;
      if (!worker.value || b.worker.rev > worker.value.rev) worker.value = b.worker;
    })
    .catch((err) => (failure.value = toApiError(err)));
}

const workerText: Record<string, string> = {
  starting: "Starting",
  ready: "Ready",
  restarting: "Restarting",
  failed: "Not running",
};

export function App() {
  if (failure.value) {
    return (
      <main class="shell">
        <h1>Could not start</h1>
        <p class="mute">{failure.value.message}</p>
      </main>
    );
  }
  const b = info.value;
  const w = worker.value;
  return (
    <main class="shell">
      <h1>Reference library</h1>
      <p class="mute">The base app. Screens arrive in phase 1a.</p>
      <dl class="facts">
        <dt>App</dt>
        <dd>{b ? b.appVersion : "…"}</dd>
        <dt>Worker</dt>
        <dd>
          <span class={`dot ${w?.state ?? "starting"}`} />
          {w ? (workerText[w.state] ?? w.state) : "…"}
          {w?.message ? <span class="mute"> · {w.message}</span> : null}
        </dd>
      </dl>
    </main>
  );
}
