// The line under the panels: how many folders and files, how many are
// selected, the keys of the views, the worker's state, the version.

import type { JSX } from "preact";
import { t, textFor } from "../i18n";
import * as missing from "../missing";
import { size } from "../selection";
import * as s from "../state";
import { Status, type Tone } from "../ui";

const workerTone: Readonly<Record<string, Tone>> = {
  ready: "ok",
  restarting: "warn",
  failed: "danger",
};

/** The line under the panels: the counts at the left, the app's own state at the right. */
export function StatusLine(): JSX.Element {
  return (
    <footer class="status-line">
      <Counts />
      <span class="status-line__end">
        {missing.shown.value ? <span>{t("missing.keepsNothing")}</span> : <span>{t("status.viewKeys")}</span>}
        <Worker />
        {s.info.value ? <span>{s.info.value.appVersion}</span> : null}
      </span>
    </footer>
  );
}

/** What the open folder holds and how much of it is selected; empty until a folder is open. */
function Counts(): JSX.Element {
  const folders = s.dirs().length;
  const selected = size(s.selection.value);
  if (missing.shown.value) return <MissingCounts />;
  if (!s.location.value) return <span class="status-line__start" />;
  return (
    <span class="status-line__start">
      {folders > 0 ? <span>{t("folders.count", { count: folders })}</span> : null}
      <span>{t("files.count", { count: s.ids.value.length })}</span>
      {selected > 0 ? <span>{t("selection.count", { count: selected })}</span> : null}
    </span>
  );
}

/** While the missing files are shown: how many, and how many are chosen. */
function MissingCounts(): JSX.Element {
  const count = missing.list.value?.length ?? missing.count.value;
  return (
    <span class="status-line__start">
      <span>{t("missing.status", { count, chosen: missing.chosen.value.size })}</span>
    </span>
  );
}

/** The worker's state as a dot and a word; nothing until it is known. */
function Worker(): JSX.Element | null {
  const state = s.worker.value?.state;
  if (!state) return null;
  return <Status tone={workerTone[state] ?? "idle"}>{textFor(`worker.state.${state}`) ?? state}</Status>;
}
