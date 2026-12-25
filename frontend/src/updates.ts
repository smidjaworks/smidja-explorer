// The app's own updates (ADR 0058, board 120): what Go reports, the row of
// About's Updates part in words, the three dialogs (a version found, a
// version ready, the notes of the version just installed) and the toasts
// at the start after an install. Go asks GitHub; this module only shows.

import { computed, signal } from "@preact/signals";
import * as api from "./api";
import { failure } from "./apiError";
import { formatDate, formatSize, formatTime, t } from "./i18n";
import { say } from "./notice";
import * as lines from "./queuelines";
import { live } from "./live";

/** What Go reported; null until read. */
export const status = signal<api.UpdateStatus | null>(null);
/** The dialog open: a version found, a version ready, or the notes of the version just installed. */
export type UpdateDialog = "found" | "ready" | "notes";
export const dialog = signal<UpdateDialog | null>(null);
/** The notes of the version just installed, for What's new: kept after Go forgets them. */
export const installedNotes = signal<{ version: string; notes: string } | null>(null);
/** The install that did not finish, told at this start (board 120, 16); null when none. */
export const lastFailed = signal<{ from: string; to: string; reason: string } | null>(null);

const refusal = failure();
/** Why the last button failed; null when none did. */
export const refused = refusal.error;
export const dismiss = refusal.dismiss;

/** The kinds of running work Restart and install waits for (rule 7). */
const HOLD_KINDS: readonly string[] = ["export", "import", "transfer", "metadata", "copy"];

/** The first running work the install waits for, read from the Queue's lines; null when none runs. */
export const holding = computed<string | null>(
  () => lines.lines.value.find((l) => HOLD_KINDS.includes(l.kind) && l.state === "working")?.kind ?? null,
);

let stops: (() => void)[] = [];
/** The revision of the status shown; an older one that arrives late is dropped. */
let rev = -1;
/** Whether the refusal shown is a read's that failed, let go once a read works. */
let readFailed = false;

/** Reads the updates, follows their changes, and tells how an install went. Returns the function that stops it. */
export function start(): () => void {
  stops.forEach((stop) => stop());
  rev = -1;
  stops = [api.onUpdatesChanged(changed)];
  void read().then((st) => st && announce(st));
  return () => stops.forEach((stop) => stop());
}

/** Reads the status again, as at the start or after a missed event; a failed read is shown in About, not swallowed. */
export async function read(): Promise<api.UpdateStatus | null> {
  try {
    const st = await api.updateStatus();
    if (readFailed) refusal.dismiss();
    readFailed = false;
    changed(st);
    return st;
  } catch (err: unknown) {
    readFailed = true;
    refusal.fail(err);
    return null;
  }
}

/** A new status, unless older than the one shown: a download that failed its check is told once. */
function changed(next: api.UpdateStatus): void {
  if (next.rev < rev) return;
  rev = next.rev;
  const before = status.value?.download;
  status.value = next;
  const d = next.download;
  if (d.failed === "check_failed" && before?.failed !== "check_failed" && next.found)
    say({ kind: "updateCheckFailed", version: next.found.version });
  if (d.state !== "ready" && dialog.value === "ready") dialog.value = null;
}

/** At the start: Updated to, or the install that did not finish (board 120, 8, 16). */
function announce(st: api.UpdateStatus): void {
  const o = st.outcome;
  if (o.state === "installed") {
    installedNotes.value = { version: o.to, notes: o.notes };
    say({ kind: "updated", version: o.to });
  } else if (o.state === "not_installed") {
    lastFailed.value = { from: o.from, to: o.to, reason: o.reason };
    say({ kind: "updateNotInstalled", from: o.from, to: o.to });
  }
  if (o.state !== "") void api.updateSeen().catch(() => undefined);
}

/** Check for updates: a newer version not skipped opens its dialog. */
export async function check(): Promise<void> {
  await refusal.run(async () => {
    const st = await api.checkForUpdates();
    changed(st);
    if (offered(st)) dialog.value = "found";
  });
}

/** Whether a version is offered: found, not skipped, and not yet downloading. */
export const offered = (st: api.UpdateStatus | null): boolean =>
  !!st?.found && st.found.version !== st.skipped && st.download.state === "";

/** Look for updates. */
export const setEvery = (every: api.UpdateEvery): Promise<boolean> => refusal.run(() => api.setUpdateEvery(every));
/** Install in the found dialog: the download starts, on the Queue. */
export async function install(): Promise<void> {
  dialog.value = null;
  await refusal.run(api.downloadUpdate);
}
/** Skip this version. */
export async function skip(): Promise<void> {
  dialog.value = null;
  await refusal.run(api.skipUpdate);
}
export const unskip = (): Promise<boolean> => refusal.run(api.unskipUpdate);
export const openPage = (): Promise<boolean> => refusal.run(api.openReleasePage);
export const pause = (): Promise<boolean> => refusal.run(api.pauseUpdate);
export const resume = (): Promise<boolean> => refusal.run(api.resumeUpdate);
export const stop = (): Promise<boolean> => refusal.run(api.stopUpdate);
/** Restart and install is asked of Go: the button waits for the answer. */
export const restarting = signal(false);
/** Restart and install. */
export async function restart(): Promise<void> {
  if (restarting.value) return;
  restarting.value = true;
  await refusal.run(api.installUpdate, () => void (dialog.value = null));
  restarting.value = false;
}
/** Install when the app quits, or not. */
export const atQuit = (on: boolean): Promise<boolean> => refusal.run(() => api.installUpdateAtQuit(on));

/** Opens a dialog, an earlier refusal let go: the dialog shows only its own. */
export function open(which: UpdateDialog): void {
  refusal.dismiss();
  dialog.value = which;
}
/** Closes the dialog: Later, Not now, Close. */
export const close = (): void => void (dialog.value = null);

/** When a check last worked, in words: today at a time, else a date. */
function checkedWhen(ms: number, now: number): string {
  const today = new Date(now);
  today.setHours(0, 0, 0, 0);
  return ms >= today.getTime()
    ? t("updates.checkedToday", { time: formatTime(ms) })
    : t("updates.checkedOn", { date: formatDate(ms) });
}

/** What the About row says after the version (board 120, 1, 3, 9 to 11). */
export function rowText(st: api.UpdateStatus, now: number = Date.now()): string {
  if (!st.on) return t("updates.off");
  if (st.checking) return t("updates.checking");
  const found = st.found;
  if (found && st.portable) return t("updates.portable", { version: found.version });
  if (found && found.version === st.skipped) return t("updates.skipped", { version: found.version });
  if (found && st.download.state === "ready") return t("updates.ready", { version: found.version });
  if (found) return t("updates.found", { version: found.version });
  if (st.checkedMs > 0) return t("updates.newest", { when: checkedWhen(st.checkedMs, now) });
  return t("updates.never");
}

/** Why the last check the owner asked for failed, in words; "" when it did not (board 120, 13). */
export function failedText(st: api.UpdateStatus): string {
  if (st.failed === "wait") return t("updates.failed.wait", { time: formatTime(st.waitMs) });
  if (st.failed === "bad_reply") return t("updates.failed.badReply");
  return st.failed === "" ? "" : t("updates.failed.unreachable");
}

/** Why the download failed, in words; "" when it did not (board 120, 14, 15). */
export function downloadFailedText(st: api.UpdateStatus): string {
  const d = st.download;
  if (d.state !== "failed") return "";
  if (d.failed === "no_room") return t("updates.download.noRoom", { drive: d.drive, size: formatSize(d.need) });
  if (d.failed === "check_failed") return t("updates.download.checkFailed", { version: st.found?.version ?? "" });
  if (d.failed === "file_error") return t("updates.download.fileError");
  if (d.failed === "bad_reply") return t("updates.download.badReply");
  if (d.done > 0 && d.total > 0) {
    return t("updates.download.lostAt", { done: formatSize(d.done), total: formatSize(d.total) });
  }
  return t("updates.download.lost");
}

/** Why an install did not go in, in words, from the installer's exit code (ADR 0058; board 120, 16). */
export function failedInstallText(failed: { from: string; reason: string }): string {
  const version = failed.from;
  switch (failed.reason) {
    case "cancelled":
      return t("updates.failedInstall.cancelled", { version });
    case "app_open":
      return t("updates.failedInstall.appOpen", { version });
    case "newer_installed":
      return t("updates.failedInstall.newer", { version });
    case "files_not_written":
      return t("updates.failedInstall.files", { version });
    default:
      return t("updates.failedInstall.body", { version });
  }
}

// Kept up to date with Go (live.ts).
live("updates", { listen: start, readAgain: () => void read() });
