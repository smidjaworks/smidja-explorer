// The export, the import and the writing of metadata files as the screens
// show them (design boards 43 and 118): the dialog open, the job that runs
// or ran last as Go reported it, whether its dialog or only the pill shows
// it, and the toast at its end. Go does the
// work and words nothing; this keeps the state between its events.

import { signal } from "@preact/signals";
import * as api from "./api";
import { toApiError, type ApiError } from "./api";
import { dismiss, say } from "./notice";
import * as problem from "./problem";
import * as undo from "./undo";
import { live } from "./live";
import { lastPart } from "./folderpath";

/** Where a folder of the export is on this computer, or that it is left out. */
export interface RootChoice {
  id: number;
  path: string;
  leftOut: boolean;
}

/** The export's dialog: what is in it, and the folder and name it is written under. */
export interface ExportDialog {
  kind: "export";
  plan: api.ExportPlan;
  collection: number;
  folder: string;
  name: string;
  error: ApiError | null;
}

/** The import's first dialog: what the export holds and where each of its folders is now. */
export interface RootsDialog {
  kind: "roots";
  header: api.ExportHeader;
  choices: readonly RootChoice[];
  error: ApiError | null;
}

/** An export that is refused before anything is imported: of a newer version, or not an export. */
export interface RefusedDialog {
  kind: "refused";
  reason: "newer" | "notExport";
  path: string;
  version: string;
  supported: string;
}

/** The files the last import did not match (board 43 panel 8). */
export interface NotFoundDialog {
  kind: "notFound";
  files: readonly api.UnmatchedFile[];
}

/** The kinds of job. */
export type Job = "export" | "import" | "metadata";

/** A job that failed, with Go's error. */
export interface FailedDialog {
  kind: "failed";
  job: Job;
  error: ApiError;
}

/** The metadata files that could not be written (board 118, panel 8). */
export interface MetaFailuresDialog {
  kind: "metaFailures";
  result: api.MetadataResult;
}

export type Dialog = ExportDialog | RootsDialog | RefusedDialog | NotFoundDialog | FailedDialog | MetaFailuresDialog;

/** The dialog open, if one is. */
export const dialog = signal<Dialog | null>(null);
/** The job that runs or ran last, as Go last reported it. */
export const now = signal<api.Exchange | null>(null);
/** Whether the job's dialog is open: its progress, or once an import is done, its result. */
export const shown = signal(false);
/** The last export of the library, for the settings. */
export const last = signal<api.LastExport | null>(null);

/** Whether the last import left files not found, kept so their list can be opened again from Settings › Backup and transfer. */
export const notFoundKept = signal(false);

/** How many files the list of those not found shows; Save the list writes them all. */
export const NOT_FOUND_SHOWN = 500;

/** Whether the job runs, waiting or not. */
export const running = (x: api.Exchange | null): boolean =>
  !!x && x.id !== 0 && x.state !== "done" && x.state !== "stopped" && x.state !== "failed";

/** How far the job is, 0 to 1: the files written, or for an import its files read, matched and saved. */
export function share(x: api.Exchange): number {
  if (x.kind !== "import") return x.total > 0 ? Math.min(x.done / x.total, 1) : 0;
  const part = (done: number, total: number): number => (total > 0 ? Math.min(done / total, 1) : 0);
  if (x.state === "reading" || x.state === "") return part(x.hashed, x.toHash) / 3;
  if (x.state === "matching") return 1 / 3 + part(x.done, x.total) / 3;
  return 2 / 3 + part(x.done, x.total) / 3;
}

/** Whether the import can start: no folder left without a choice, and not all left out. */
export const canImport = (choices: readonly RootChoice[]): boolean =>
  choices.every((c) => c.leftOut || c.path !== "") && choices.some((c) => !c.leftOut);

/** The choices an export's folders start with: the same folder here when it exists. */
export const firstChoices = (header: api.ExportHeader): RootChoice[] =>
  header.roots.map((r) => ({ id: r.id, path: r.here, leftOut: false }));

/** Reads the job Go has and the last export, listens for the job's changes, and offers the import the start-up window chose. */
export function listen(): () => void {
  void api.exchange().then(seed, problem.complain);
  void loadLast();
  void api.pendingImport().then((path) => (path ? readImport(path) : undefined), problem.complain);
  return api.onExchange(take);
}

/** Reads the job again after a missed event: an end missed is told as it would have been. */
export function reread(): void {
  void api.exchange().then(take, problem.complain);
}

/** Reads when the library was last exported. */
export async function loadLast(): Promise<void> {
  try {
    last.value = await api.lastExport();
  } catch (err) {
    problem.complain(err);
  }
}

/** The job Go had at the start: one that ended before is shown as it is, with no toast. */
export function seed(first: api.Exchange): void {
  const before = now.value;
  if (first.id !== 0 && (!before || before.id < first.id)) now.value = first;
}

/** One report of the job: a late one of an older job, or an older report, is passed over. */
export function take(next: api.Exchange): void {
  const before = now.value;
  if (next.id === 0) return;
  if (before && (next.id < before.id || (next.id === before.id && next.rev < before.rev))) return;
  now.value = next;
  if (running(next) || (before?.id === next.id && !running(before))) return;
  ended(next);
}

/** A job ended: the toast, the result, or the failure. */
function ended(x: api.Exchange): void {
  if (x.state === "failed" && x.failure) {
    shown.value = false;
    dialog.value = { kind: "failed", job: jobOf(x.kind), error: fromFailure(x.failure) };
    return;
  }
  if (x.kind === "metadata") {
    shown.value = false;
    if (x.metadata) say({ kind: "metadataWritten", result: x.metadata });
    return;
  }
  if (x.kind === "export") {
    shown.value = false;
    if (x.state === "done" && x.export) say({ kind: "exported", files: x.export.files, name: lastPart(x.export.path) });
    void loadLast();
    return;
  }
  if (x.import && x.import.step !== 0) say({ kind: "exportImported", files: x.import.matched, step: x.import.step });
  void loadNotFound();
  // The result is shown even when the progress was hidden: it leads to the files not found.
  shown.value = x.state === "done";
}

/** The job of a report's kind. */
export const jobOf = (kind: string): Job => (kind === "export" || kind === "metadata" ? kind : "import");

/** Go's error in a report, as the screens word errors. */
export function fromFailure(f: NonNullable<api.Exchange["failure"]>): ApiError {
  const values: Record<string, string> = {};
  for (const [k, v] of Object.entries(f.values ?? {})) if (v !== undefined) values[k] = v;
  const e: ApiError = { code: f.code, message: f.message, values };
  return f.reason === undefined ? e : { ...e, reason: f.reason };
}

/** Opens the export's dialog for the library, or for one collection (not 0). */
export async function beginExport(collection = 0): Promise<void> {
  try {
    const plan = await api.exportPlan(collection);
    dialog.value = { kind: "export", plan, collection, folder: plan.folder, name: plan.name, error: null };
  } catch (err) {
    problem.complain(err);
  }
}

/** Changes the export's dialog, when it is open. */
function editExport(change: Partial<ExportDialog>): void {
  const d = dialog.value;
  if (d?.kind === "export") dialog.value = { ...d, ...change };
}

/** Asks for the folder the export goes into with the dialog of the system. */
export async function chooseFolder(title: string): Promise<void> {
  const folder = await api.pickFolder(title).catch((err: unknown) => (problem.complain(err), ""));
  if (folder) editExport({ folder, error: null });
}

/** The export's file name as typed. */
export const setName = (name: string): void => editExport({ name, error: null });

/** Starts the export; a folder or name refused keeps the dialog open with why. */
export async function confirmExport(): Promise<void> {
  const d = dialog.value;
  if (d?.kind !== "export") return;
  try {
    await api.startExport(d.collection, d.folder, d.name.trim());
    dialog.value = null;
    shown.value = true;
  } catch (err) {
    editExport({ error: toApiError(err) });
  }
}

/** Asks for an export with the dialog of the system and reads it. */
export async function beginImport(title: string, filter: string): Promise<void> {
  const path = await api.pickExport(title, filter).catch((err: unknown) => (problem.complain(err), ""));
  if (path) await readImport(path);
}

/** Reads what an export holds and opens the import's dialog, or says why it is refused. */
export async function readImport(path: string): Promise<void> {
  try {
    const header = await api.exportHeader(path);
    dialog.value = { kind: "roots", header, choices: firstChoices(header), error: null };
  } catch (err) {
    const e = toApiError(err);
    if (e.reason === "export_newer" || e.reason === "not_export") {
      const v = e.values ?? {};
      dialog.value = {
        kind: "refused",
        reason: e.reason === "export_newer" ? "newer" : "notExport",
        path,
        version: String(v.version ?? ""),
        supported: String(v.supported ?? ""),
      };
      return;
    }
    problem.complain(err);
  }
}

/** Changes one folder's choice in the import's dialog. */
function editRoot(id: number, change: Partial<RootChoice>): void {
  const d = dialog.value;
  if (d?.kind !== "roots") return;
  dialog.value = { ...d, error: null, choices: d.choices.map((c) => (c.id === id ? { ...c, ...change } : c)) };
}

/** Asks where a folder of the export is now. */
export async function chooseRoot(id: number, title: string): Promise<void> {
  const path = await api.pickFolder(title).catch((err: unknown) => (problem.complain(err), ""));
  if (path) editRoot(id, { path, leftOut: false });
}

/** Leaves a folder of the export out of the import, or takes it in again. */
export const leaveOut = (id: number, out: boolean): void => editRoot(id, { leftOut: out });

/** Starts the import with the folders chosen. */
export async function confirmImport(): Promise<void> {
  const d = dialog.value;
  if (d?.kind !== "roots" || !canImport(d.choices)) return;
  const roots = d.choices.map((c) => ({ id: c.id, path: c.leftOut ? "" : c.path }));
  try {
    await api.startImport(d.header.path, roots);
    dialog.value = null;
    shown.value = true;
  } catch (err) {
    dialog.value = { ...d, error: toApiError(err) };
  }
}

/** Closes the dialog open. */
export const close = (): void => void (dialog.value = null);
/** Closes the job's dialog; the pill shows the job while it runs. */
export const hide = (): void => void (shown.value = false);
/** Opens the job's dialog again. */
export const show = (): void => void (shown.value = true);
/** Stops the job between two chunks. */
export const stop = (): void => void api.stopExchange().catch(problem.complain);

/** Reads whether the last import left files not found. */
export async function loadNotFound(): Promise<void> {
  try {
    notFoundKept.value = (await api.unmatched(1)).length > 0;
  } catch (err) {
    problem.complain(err);
  }
}

/** Lists the files the last import did not match. */
export async function showNotFound(): Promise<void> {
  try {
    const files = await api.unmatched(NOT_FOUND_SHOWN);
    shown.value = false;
    dialog.value = { kind: "notFound", files };
  } catch (err) {
    problem.complain(err);
  }
}

/** Imports the files not found again, once they may have arrived. */
export async function lookAgain(): Promise<void> {
  try {
    await api.lookAgain();
    dialog.value = null;
    shown.value = true;
  } catch (err) {
    problem.complain(err);
  }
}

/** Writes the list of the files not found where the owner picks. */
export const saveList = (title: string, name: string): void =>
  void api.saveUnmatched(title, name).catch(problem.complain);
/** Shows the last export in Explorer. */
export const reveal = (): void => void api.revealExport().catch(problem.complain);

/** Lists the metadata files the last writing could not write. */
export function showMetaFailures(result: api.MetadataResult): void {
  dismiss();
  dialog.value = { kind: "metaFailures", result };
}

/** Undoes the import the toast is about, when it is still the last step. */
export async function undoImport(step: number): Promise<void> {
  dismiss();
  try {
    await undo.undoOne(step);
  } catch (err) {
    problem.complain(err);
  }
}

// Kept up to date with Go (live.ts).
live("exchange", { listen, readAgain: reread });
