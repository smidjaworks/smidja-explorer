// The line under the panels: how many files, the worker's state, the version.

import type { JSX } from "preact";
import { t, textFor } from "../i18n";
import * as s from "../state";
import { Status, type Tone } from "../ui";

const workerTone: Readonly<Record<string, Tone>> = {
  ready: "ok",
  restarting: "warn",
  failed: "danger",
};

/** The line under the panels: how many files, the worker's state, the version. */
export function StatusLine(): JSX.Element {
  const count = s.location.value ? t("files.count", { count: s.ids.value.length }) : "";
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

/** The worker's state as a dot and a word; nothing until it is known. */
function Worker(): JSX.Element | null {
  const state = s.worker.value?.state;
  if (!state) return null;
  return <Status tone={workerTone[state] ?? "idle"}>{textFor(`worker.state.${state}`) ?? state}</Status>;
}
