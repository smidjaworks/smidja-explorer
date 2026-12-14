// Copies and moves as the screens show them (design board 23): the one that
// runs, its dialog or pill, the question when a name is taken, the toast at
// the end, and the banner when some files failed. Go does the work; this
// keeps the last state of each transfer it reported.

import { joinPath } from "./folderpath";
import { computed, signal } from "@preact/signals";
import * as api from "./api";
import { subfoldersOf } from "./copyup";
import { t } from "./i18n";
import { say } from "./notice";
import { named } from "./nsfwshown";
import * as s from "./state";
import * as problem from "./problem";
import { live } from "./live";

/** The last state of each transfer Go reported that is still wanted, oldest first: an ended one goes once nothing shows it. */
export const all = signal<readonly api.Transfer[]>([]);
/** The transfer whose progress dialog is open; it can be closed while the work goes on. */
export const shown = signal<number | null>(null);
/** The ended transfer whose failures the banner shows, and whether the list is open. */
export const failedOf = signal<number | null>(null);
export const listOpen = signal(false);

/** A transfer that runs this long gets its dialog; a quick one only its toast. */
export const SHOW_AFTER_MS = 600;

const ended = (p: string): boolean => p === "done" || p === "cancelled";

/** The transfer the pill and the dialog are about: the first that has not ended. */
export const current = computed<api.Transfer | undefined>(() => all.value.find((tr) => !ended(tr.phase)));
/** The transfer asking about a taken name, if one is. */
export const asking = computed<api.Transfer | undefined>(() => all.value.find((tr) => tr.phase === "asking"));
/** The transfer the banner is about. */
export const failed = computed<api.Transfer | undefined>(() => all.value.find((tr) => tr.id === failedOf.value));

const dismissed = new Set<number>();
/** The folder each transfer was started from, so its list is read again at the end. */
const origins = new Map<number, number>();
/** The last transfers that ended and were let go: a late event of one is not taken for a new transfer. */
const gone = new Set<number>();
/** How many of them are remembered; transfers run one at a time, so a late event is of one of the last few. */
const GONE_KEPT = 32;
let timer: ReturnType<typeof setTimeout> | undefined;

/** Reads the transfers Go has and listens for their changes. */
export function listen(): () => void {
  void api.transfers().then(merge, problem.complain);
  return api.onTransfer(take);
}

/** The transfers Go listed at the start, under those an event has told of since: of each, the newest state. An ended one is not wanted. */
function merge(listed: readonly api.Transfer[]): void {
  const byId = new Map(all.value.map((tr) => [tr.id, tr]));
  for (const tr of listed) {
    const had = byId.get(tr.id);
    if (!ended(tr.phase) && !gone.has(tr.id) && (!had || had.rev < tr.rev)) byId.set(tr.id, tr);
  }
  all.value = [...byId.values()].sort((a, b) => a.id - b.id);
}

/** Lets go of the ended transfers nothing shows any more: the banner's stays until it is closed. */
function prune(): void {
  const kept = all.value.filter((tr) => !ended(tr.phase) || tr.id === failedOf.value);
  for (const tr of all.value) if (!kept.includes(tr)) letGo(tr.id);
  if (kept.length !== all.value.length) all.value = kept;
}

function letGo(id: number): void {
  dismissed.delete(id);
  gone.add(id);
  for (const old of gone) {
    if (gone.size <= GONE_KEPT) break;
    gone.delete(old);
  }
}

/** A transfer with a folder Go left unnamed, as it is hidden, said in words. */
const inWords = (tr: api.Transfer): api.Transfer => ({ ...tr, destName: named(tr.destName, "folder") });

/** One change of a transfer. */
export function take(sent: api.Transfer): void {
  const next = inWords(sent);
  if (gone.has(next.id)) return; // a late event of a transfer that ended
  const before = all.value.find((tr) => tr.id === next.id);
  if (before && before.rev > next.rev) return; // an older event, late
  all.value = before ? all.value.map((tr) => (tr.id === next.id ? next : tr)) : [...all.value, next];
  if (ended(next.phase)) {
    if (!before || !ended(before.phase)) finished(next);
    return;
  }
  if (shown.value === null && !dismissed.has(next.id)) showLater(next);
}

/** Opens the dialog of a transfer still running after SHOW_AFTER_MS. */
function showLater(tr: api.Transfer): void {
  clearTimeout(timer);
  const wait = Math.max(0, tr.startedMs + SHOW_AFTER_MS - Date.now());
  timer = setTimeout(() => {
    const now = all.value.find((x) => x.id === tr.id);
    if (now && !ended(now.phase) && !dismissed.has(now.id)) shown.value = now.id;
  }, wait);
}

/** The transfers whose dialog was open when they ended, lately. */
const watchedToEnd = new Set<number>();

/** Whether the transfer's dialog was open when it ended, or is open now: an import then shows its result in a dialog (board 54). */
export const wasWatched = (id: number): boolean => shown.value === id || watchedToEnd.has(id);

/** The end of a transfer: the toast (not for one that undoes a step: "Undid" says it; an import says its own), or the banner when files failed, and the open folder read again. */
function finished(tr: api.Transfer): void {
  if (shown.value === tr.id) {
    shown.value = null;
    watchedToEnd.add(tr.id);
    for (const old of watchedToEnd) if (watchedToEnd.size > GONE_KEPT) watchedToEnd.delete(old);
  }
  if ((tr.failed ?? []).length > 0) {
    failedOf.value = tr.id;
    listOpen.value = false;
  } else if (tr.done > 0 && !tr.undoing) {
    sayDone(tr);
  }
  const from = origins.get(tr.id);
  origins.delete(tr.id);
  const touched = from === undefined ? [tr.dest] : [tr.dest, from];
  s.changedOnDisk(touched); // reads the open folder again when it is one of them
  const open = s.location.value?.dir.id;
  if (open !== undefined && !touched.includes(open)) void s.readOpenAgain();
  prune();
}

/** The toast of a transfer that ended well: copied, moved, or copied from subfolders. */
function sayDone(tr: api.Transfer): void {
  const subfolders = subfoldersOf(tr.id);
  if (tr.kind === "import") return;
  if (tr.kind === "web") {
    say({ kind: "webSaved", count: tr.done, dest: tr.destName, dir: tr.dest });
    return;
  }
  if (tr.kind === "copyup" && subfolders !== undefined) {
    say({ kind: "copiedUp", count: tr.done, dest: tr.destName, subfolders });
    return;
  }
  const kind = tr.op === "move" ? "movedTo" : "copiedTo";
  say({ kind, count: tr.done, dest: tr.destName, dir: tr.dest, nsfw: tr.nsfw });
}

/** What a transfer takes: files and folders, by ID, and the folder they are in. */
export interface Items {
  files: readonly number[];
  dirs: readonly number[];
  from: number | undefined;
}

/** Copies or moves the items into a folder. */
export async function start(op: "copy" | "move", items: Items, dest: number): Promise<void> {
  try {
    const id = await (op === "copy" ? api.copyTo : api.moveTo)(items.files, items.dirs, dest);
    if (items.from !== undefined) origins.set(id, items.from);
  } catch (err) {
    problem.complain(err);
  }
}

/** Ctrl+V: the files on the system's clipboard into a folder, moved when they were cut; false when it holds none. from is the folder a cut in the app came from, listed again at the end. */
export async function pasteFrom(dest: number, from: number | undefined): Promise<boolean> {
  try {
    const id = await api.pasteFiles(dest);
    if (from !== undefined) origins.set(id, from);
  } catch (err) {
    if (api.toApiError(err).reason === "no_clip_files") return false;
    problem.complain(err);
  }
  return true;
}

/** Opens the dialog of the transfer that runs: the pill's Show. */
export function show(): void {
  const tr = current.value;
  if (!tr) return;
  dismissed.delete(tr.id);
  shown.value = tr.id;
}

/** Closes the dialog; the work goes on and the pill shows it. */
export function hide(): void {
  if (shown.value !== null) dismissed.add(shown.value);
  shown.value = null;
}

export function cancel(): void {
  const tr = current.value;
  if (tr) void api.cancelTransfer(tr.id).catch(problem.complain);
}

/** The clash last answered, as "transfer:seq": a second click on the question sends nothing. */
let answered = "";

/** Answers the question about a taken name: that clash, and only once. */
export function answer(choice: api.ClashChoice, forAll: boolean): void {
  const tr = asking.value;
  if (!tr?.clash) return;
  const key = `${tr.id}:${tr.clash.seq}`;
  if (key === answered) return;
  answered = key;
  void api.answerClash(tr.id, tr.clash.seq, choice, forAll).catch(problem.complain);
}

/** Starts the failed files again and closes the banner. */
export function tryAgain(): void {
  const id = failedOf.value;
  closeBanner();
  if (id !== null) void api.retryTransfer(id).catch(problem.complain);
}

export function closeBanner(): void {
  failedOf.value = null;
  listOpen.value = false;
  prune();
}

/** The failures as lines of text: the path, then why. */
export function failureText(tr: api.Transfer): string {
  const line = (f: api.TransferFailure): string =>
    t("transfer.failureLine", { path: joinPath(f.dirPath, f.name), why: t(`transfer.code.${codeOf(f.code)}`) });
  return (tr.failed ?? []).map(line).join("\n");
}

/** Puts the list of failures on the clipboard. */
export function copyList(): void {
  const tr = failed.value;
  if (tr) void api.copyText(failureText(tr)).catch(problem.complain);
}

const CODES = [
  "in_use",
  "denied",
  "disk_full",
  "too_long",
  "name_taken",
  "into_itself",
  "not_found",
  "not_recycled",
  "same_file",
  "audit_unwritten",
  "failed",
] as const;
export type FailureCode = (typeof CODES)[number];

/** A failure's code as the catalogue knows it; one it does not know is "failed". */
export function codeOf(code: string): FailureCode {
  return CODES.find((c) => c === code) ?? "failed";
}

/** The time left at the rate so far, in seconds; undefined until it can be told. */
export function secondsLeft(tr: api.Transfer, now: number): number | undefined {
  const spent = (now - tr.startedMs) / 1000;
  if (tr.bytesDone <= 0 || spent < 1 || tr.bytes <= tr.bytesDone) return undefined;
  return Math.ceil(((tr.bytes - tr.bytesDone) / tr.bytesDone) * spent);
}

// Kept up to date with Go (live.ts).
live("transfers", { listen });
