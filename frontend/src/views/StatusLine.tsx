// The line under the panels: how many folders and files, how many are
// selected, the keys of the views, the background work with its pause
// button, the worker's state, the version. The background work's pill moves
// to the tab strip when there is one (design board 10).

import type { JSX } from "preact";
import { t, textFor } from "../i18n";
import * as jobs from "../jobs";
import { size } from "../selection";
import * as s from "../state";
import { Status, StatusPill, type Tone } from "../ui";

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
        <span>{t("key.views")}</span>
        <BackgroundWork />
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
  if (!s.location.value) return <span class="status-line__start" />;
  return (
    <span class="status-line__start">
      {folders > 0 ? <span>{t("folders.count", { count: folders })}</span> : null}
      <span>{t("files.count", { count: s.ids.value.length })}</span>
      {selected > 0 ? <span>{t("selection.count", { count: selected })}</span> : null}
    </span>
  );
}

/** How far the thumbnails are, with the pause button, or the owner's pause; nothing when there is no backlog. */
function BackgroundWork(): JSX.Element | null {
  const pill = jobs.pill();
  if (!pill) return null;
  if (pill.kind === "paused") {
    return (
      <StatusPill tone="warn" icon="pause" action={t("jobs.resume")} onAction={() => void jobs.resume()}>
        {t("jobs.paused")}
      </StatusPill>
    );
  }
  return (
    <StatusPill tone="ok" action={t("jobs.pause")} onAction={() => void jobs.pause()}>
      {t("jobs.thumbnails", { done: pill.done, total: pill.total })}
    </StatusPill>
  );
}

/** The worker's state as a dot and a word; nothing until it is known. */
function Worker(): JSX.Element | null {
  const state = s.worker.value?.state;
  if (!state) return null;
  return <Status tone={workerTone[state] ?? "idle"}>{textFor(`worker.state.${state}`) ?? state}</Status>;
}
