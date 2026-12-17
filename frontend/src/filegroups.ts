// File groups (ADR 0083, board 257): several files of one folder shown and
// handled as one. The grid draws a group as one tile, a stack with how many
// files it holds; the number opens them in a popover, from which they are
// shown in Explorer or taken apart. Files picked in one folder are grouped by
// hand, with the one shown picked in a dialog. Go finds the groups by name,
// folds them in the lists and takes their files along.

import { signal } from "@preact/signals";
import * as api from "./api";
import * as boot from "./boot";
import { takesImport } from "./folderimport";
import { live } from "./live";
import { fileRead } from "./fileread";
import { latest } from "./latest";
import * as problem from "./problem";
import * as rows from "./rows";
import { updateSettings } from "./settings";
import * as s from "./state";
import type { Point } from "./ui";

// ---- the switches ----

/** The switches of what is grouped by name, by their settings. */
export const GROUPED = ["groupSubtitles", "groupSidecars", "groupRaws"] as const;
export type Grouped = (typeof GROUPED)[number];

/** Whether a group shows as one tile. On until the owner turns it off. */
export const foldShown = (): boolean => boot.info.value?.settings?.foldGroups ?? true;

/** Stores the switch and reads the folder again, which leaves out or brings back the files of the groups. */
export async function setFoldShown(on: boolean): Promise<void> {
  await updateSettings({ foldGroups: on }, () => s.reloadShown());
}

/** Whether files are grouped by name in one of the ways; raws with their JPEG only once turned on. */
export const isGrouped = (by: Grouped): boolean => boot.info.value?.settings?.[by] ?? by !== "groupRaws";

/** Stores one of them; Go looks at the library folders again, and the open folder is read again. */
export async function setGrouped(by: Grouped, on: boolean): Promise<void> {
  await updateSettings({ [by]: on }, () => s.refresh());
}

// ---- a group's files ----

/** The mark of the group a tile stands for; null while the groups are not folded, and on a file in none. */
export function foldedMark(r: api.FileRow): api.GroupMark | null {
  return foldShown() && r.group?.lead === r.id ? r.group : null;
}

/** How many files go when these do: those picked, and the files of the groups they lead, each once. */
export function filesWith(ids: readonly number[]): number {
  const picked = new Set(ids);
  let count = 0;
  for (const id of ids) {
    const mark = rows.row(id)?.group;
    if (mark?.lead === id) count += mark.files;
    else if (!mark || !picked.has(mark.lead)) count++;
  }
  return count;
}

/** The group open in the popover, where, and its files once read. */
export interface Opened {
  at: Point;
  group: api.FileGroup | null;
}
export const opened = signal<Opened | null>(null);
const reads = latest();

/** Opens the files of the group a tile stands for. */
export function open(lead: number, at: Point): void {
  opened.value = { at, group: null };
  readOpened(lead, at);
}

/** Reads the group of the popover, which stays as it is until then. */
function readOpened(lead: number, at: Point): void {
  void reads.read(
    () => api.groupOfFile(lead),
    (group) => {
      opened.value = group && { at, group }; // none left: nothing to show
    },
    (err) => {
      opened.value = null;
      problem.complain(err);
    },
  );
}

/** Closes the popover. */
export function close(): void {
  reads.drop();
  opened.value = null;
}

/** Runs a call to Go; a refusal shows as the window's problem. */
async function attempt(call: () => Promise<void>): Promise<void> {
  try {
    await call();
  } catch (err) {
    problem.complain(err);
  }
}

/** Show in Explorer. */
export const reveal = (file: number): Promise<void> => attempt(() => api.reveal(file));

/** Opens a file of a group with its own program. */
export const openFile = (file: number): Promise<void> => attempt(() => api.openExternal(file));

/** Ungroup: the files have their own tiles again; a step of undo, whose toast says it. */
export async function ungroup(files: readonly number[]): Promise<void> {
  close();
  await attempt(() => api.ungroupFiles(files));
}

// ---- the file the viewer shows ----

const reader = fileRead((id) => api.groupOfFile(id), problem.complain);

/** The group of the file the viewer shows (board 258); its data null for a file in none. */
export const shown = reader.shown;

/** Reads it for the file shown now. */
export const read = (id: number): void => void reader.read(id);

/** The viewer closed. */
export const forget = (): void => reader.forget();

/** Reads the group of the file shown and the one open in the popover again. */
function again(): void {
  void reader.again();
  const now = opened.value;
  if (now?.group) readOpened(now.group.lead, now.at);
}

/** Reads them again when files changed on disk or groups were made or ended. Returns the call that stops it. */
export function listen(): () => void {
  const stops = [api.onFilesReset(again), api.onDirsChanged(again)];
  return () => stops.forEach((stop) => stop());
}

live("filegroups", { listen, readAgain: again });

// ---- by hand ----

/** Why the files picked cannot be one group; undefined while they can. */
export type GroupOff = "folders" | "outside" | "many";

/** The most files a group made by hand holds (contracts.MaxGroupFiles). */
const MOST = 100;

/** Whether Group as one file is offered for the files, and why it is off. */
export function offReason(files: readonly number[]): GroupOff | undefined {
  if (files.length > MOST) return "many";
  const dirs = new Set(files.map((f) => rows.row(f)?.dir).filter((d) => d !== undefined));
  if (dirs.size > 1) return "folders";
  // Of files listed from elsewhere, in a search or a collection, Go says whether their folder is the library's.
  const here = s.location.value?.dir;
  return here && dirs.has(here.id) && !takesImport(here) ? "outside" : undefined;
}

/** Whether every file picked is in a group, as far as the rows are read, so Ungroup is offered. */
export function canUngroup(files: readonly number[]): boolean {
  const read = files.map((f) => rows.row(f)).filter((r) => r !== undefined);
  return read.length > 0 && read.every((r) => Boolean(r.group));
}

/** The files asked about, and the one to show for them. */
export interface Asked {
  files: readonly number[];
  lead: number;
}
export const asking = signal<Asked | null>(null);

/** Group as one file…: asks which file is shown, the first picked at first. */
export function ask(files: readonly number[]): void {
  const [lead] = files;
  if (lead === undefined || files.length < 2 || offReason(files) !== undefined) return;
  rows.need(files); // the dialog names them all
  asking.value = { files, lead };
}

/** Another file is the one to show. */
export function show(lead: number): void {
  if (asking.value) asking.value = { ...asking.value, lead };
}

/** Cancel. */
export function cancel(): void {
  asking.value = null;
}

/** Group: a step of undo, whose toast says it. */
export async function confirm(): Promise<void> {
  const now = asking.value;
  asking.value = null;
  if (now) await attempt(() => api.groupFiles(now.lead, now.files));
}
