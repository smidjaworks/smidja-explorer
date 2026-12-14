// The chooser of an extension's folder and file fields (board 205): the
// app's own dialog over the library, never the system's. A field's Picker
// opens it on the field's value; Go lists what the extension may see, a
// page at a time, and finds by name below the open folder. While another
// folder or other words are read, the rows shown stay until the new ones
// replace them; a reply to a read a later one replaced is dropped. Choose
// answers the field with a folder's path or a file's ID; Cancel and Escape
// with nothing. When Go no longer keeps the field's view, the chooser
// closes and its place shows why at its next press. One is open at a time.

import { signal, type ReadonlySignal } from "@preact/signals";
import * as api from "./api";
import type { ApiError, ChooserField, ChooserPage, ChooserRow } from "./api";
import { isGoneRefusal } from "./extensionplace";
import { thumbUrl } from "./picture";
import type { FileInfo } from "./ui/blocks/host";

/** The field a chooser is for: the ID Go keeps its view by now (a place's view asked again gets another), its form and name, the extension's name and the field's label as the owner reads them, and whether Clear is offered (not required, holding a value). */
export interface ChooserFor {
  kept: () => string;
  form: string;
  field: string;
  name: string;
  label: string;
  clearable: boolean;
}

/** The field as Go is asked about it now. */
const fieldOf = (at: ChooserFor): ChooserField => ({ dialog: at.kept(), form: at.form, field: at.field });

/** The chooser open: its field, what it chooses, the page read last (null until the first read answers), the rows of every page so far, the row picked, the words in the find field and those the rows were found by, and a read that failed. */
export interface ChooserOpen {
  at: ChooserFor;
  pick: "folder" | "file";
  page: ChooserPage | null;
  rows: readonly ChooserRow[];
  value: string;
  query: string;
  found: string;
  failed: ApiError | null;
}

/** How long, in ms, the find field waits for more typing before Go is asked. */
export const FIND_WAIT_MS = 200;

/** What was chosen, or that the field was cleared. */
type Chosen = { folder: string } | { file: number } | { cleared: true };

const opened = signal<ChooserOpen | null>(null);
const chosenFiles = signal<ReadonlyMap<number, FileInfo>>(new Map());

/** The chooser open, null for none. */
export const open: ReadonlySignal<ChooserOpen | null> = opened;

/** The files chosen in a chooser, with their folders: a field shows one before any view names it. */
export const chosen: ReadonlySignal<ReadonlyMap<number, FileInfo>> = chosenFiles;

/** What one read asks, kept for Try again. */
interface Read {
  call: () => Promise<ChooserPage>;
  /** The words the rows are found by. */
  found: string;
  /** The row picked once the rows are in, when the page names none. */
  pick: string;
  /** The rows are added to those shown: the next page. */
  more: boolean;
}

let settle: ((chosen: Chosen | null) => void) | null = null;
let turn = 0; // bumped by every read and by closing: a reply of an earlier turn is dropped
let last: Read | null = null;
let asking = false;
let findTimer: ReturnType<typeof setTimeout> | undefined;

/** The rows of a page put into what is shown. */
function took(now: ChooserOpen, page: ChooserPage, read: Read): ChooserOpen {
  const rows = read.more ? [...now.rows, ...page.items] : page.items;
  const value = read.more ? now.value : page.value || read.pick;
  return { ...now, page, rows, value, found: read.found, failed: null };
}

/** Asks Go and shows its answer, unless a later read or the close came first. */
function ask(read: Read): void {
  const mine = ++turn;
  last = read;
  asking = true;
  const current = (): ChooserOpen | null => (turn === mine ? opened.value : null);
  read.call().then(
    (page) => {
      const now = current();
      if (!now) return;
      asking = false;
      opened.value = took(now, page, read);
    },
    (err: unknown) => {
      const now = current();
      if (!now) return;
      asking = false;
      const failed = api.toApiError(err);
      if (isGoneRefusal(failed)) cancel();
      else opened.value = { ...now, failed };
    },
  );
}

/** Lists a folder, or with words what is found below it, from the first page. */
function list(now: ChooserOpen, folder: string, query: string, pick = ""): void {
  const words = query.trim();
  const call = (): Promise<ChooserPage> =>
    api.extensionChooserList(fieldOf(now.at), { folder, query: words, after: 0 });
  ask({ call, found: words, pick, more: false });
}

/** Opens the chooser for a field on its value; the promise answers with what was chosen, null for nothing. */
function start(
  at: ChooserFor,
  pick: "folder" | "file",
  value: { folder: string; file: number },
): Promise<Chosen | null> {
  cancel();
  opened.value = { at, pick, page: null, rows: [], value: "", query: "", found: "", failed: null };
  const answer = new Promise<Chosen | null>((resolve) => {
    settle = resolve;
  });
  ask({ call: () => api.extensionChooseIn(fieldOf(at), value), found: "", pick: "", more: false });
  return answer;
}

/** The folder chooser of a field, opened on the folder it holds: its path, "" when it was cleared, or null when nothing was chosen. */
export const chooseFolder = (at: ChooserFor, current: string): Promise<string | null> =>
  start(at, "folder", { folder: current, file: 0 }).then((c) =>
    c && "folder" in c ? c.folder : c && "cleared" in c ? "" : null,
  );

/** The file chooser of a field, opened on the file it holds: its ID, undefined when it was cleared, or null when nothing was chosen. */
export const chooseFile = (at: ChooserFor, current: number | undefined): Promise<number | undefined | null> =>
  start(at, "file", { folder: "", file: current ?? 0 }).then((c) =>
    c && "file" in c ? c.file : c && "cleared" in c ? undefined : null,
  );

/** Closes the chooser with what was chosen, or nothing. */
function done(result: Chosen | null): void {
  turn++;
  asking = false;
  last = null;
  clearTimeout(findTimer);
  opened.value = null;
  const tell = settle;
  settle = null;
  tell?.(result);
}

/** Clear, offered for a field that is not required and holds a value: the field is emptied and the chooser closes. */
export function clear(): void {
  if (opened.value?.at.clearable) done({ cleared: true });
}

/** Cancel and Escape: nothing is chosen. */
export function cancel(): void {
  if (opened.value || settle) done(null);
}

/** Opens a folder by its path ("" the top), the find words dropped; `pick` is the row picked once it is listed. */
export function go(folder: string, pick = ""): void {
  const now = opened.value;
  if (!now) return;
  clearTimeout(findTimer);
  opened.value = { ...now, query: "" };
  list(now, folder, "", pick);
}

/** A crumb pressed: the top for the first, else the folder of that many names. */
export function navigate(index: number): void {
  const page = opened.value?.page;
  if (page) go(page.crumbs.slice(0, index).join("/"));
}

/** The folder above, with the one left picked; nothing at the top. */
export function up(): void {
  const folder = opened.value?.page?.folder ?? "";
  if (folder === "") return;
  go(folder.slice(0, Math.max(folder.lastIndexOf("/"), 0)), folder);
}

/** The find field typed in: Go is asked once the typing rests; no words lists the folder again. */
export function find(text: string): void {
  const now = opened.value;
  if (!now?.page) return;
  const folder = now.page.folder;
  opened.value = { ...now, query: text };
  clearTimeout(findTimer);
  findTimer = setTimeout(() => {
    const at = opened.value;
    if (at) list(at, folder, text);
  }, FIND_WAIT_MS);
}

/** A row picked. */
export function pick(key: string): void {
  const now = opened.value;
  if (now) opened.value = { ...now, value: key };
}

/** The next page of the rows, when there is one and none is being read. */
export function more(): void {
  const now = opened.value;
  const page = now?.page;
  if (!now || !page || page.after === 0 || asking || now.failed) return;
  const { folder, after } = page;
  const query = now.found;
  const call = (): Promise<ChooserPage> => api.extensionChooserList(fieldOf(now.at), { folder, query, after });
  ask({ call, found: query, pick: "", more: true });
}

/** Try again: the read that failed, asked again. */
export function retry(): void {
  if (opened.value && last) ask(last);
}

/** What Choose would take now: the folder picked or, with none picked, the open one (not the top, which is no folder); the file picked. Null when there is nothing to take. */
export function choice(now: ChooserOpen, key: string = now.value): Chosen | null {
  const row = now.rows.find((r) => r.key === key);
  if (now.pick === "file") return row?.kind === "file" ? { file: row.file } : null;
  if (row?.kind === "folder") return { folder: row.key };
  const folder = now.page?.folder ?? "";
  return folder === "" ? null : { folder };
}

/** A file's folder, from its whole path. */
const folderOf = (path: string): string => path.slice(0, Math.max(path.lastIndexOf("/"), 0));

/** Choose, or Enter or a double click on a row (`key`): the field is answered and the chooser closes; nothing when there is nothing to take. */
export function choose(key?: string): void {
  const now = opened.value;
  const taken = now ? choice(now, key) : null;
  if (!now || !taken) return;
  if ("file" in taken) {
    const row = now.rows.find((r) => r.kind === "file" && r.file === taken.file);
    if (row) {
      const info: FileInfo = {
        name: row.name,
        folder: folderOf(row.path),
        ...(row.thumbV ? { src: thumbUrl(row.file, row.thumbV) } : {}),
      };
      chosenFiles.value = new Map(chosenFiles.value).set(taken.file, info);
    }
  }
  done(taken);
}
