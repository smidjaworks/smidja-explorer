// The line under the panels: how many files, the worker's state, the version.

import * as s from "../state";
import { Status, type Tone } from "../ui";

const workerText: Readonly<Record<string, string>> = {
  starting: "Worker starting",
  ready: "Worker ready",
  restarting: "Worker restarting",
  failed: "Worker not running",
};

const workerTone: Readonly<Record<string, Tone>> = {
  ready: "ok",
  restarting: "warn",
  failed: "danger",
};

export function StatusLine() {
  const count = s.location.value ? `${s.ids.value.length.toLocaleString()} files` : "";
  return (
    <footer class="status-line">
      <span>{count}</span>
      <span class="status-line__end">
        <Worker />
        {s.info.value ? <span>{s.info.value.appVersion}</span> : null}
      </span>
    </footer>
  );
}

function Worker() {
  const state = s.worker.value?.state;
  if (!state) return null;
  return <Status tone={workerTone[state] ?? "idle"}>{workerText[state] ?? state}</Status>;
}
