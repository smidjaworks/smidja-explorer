// Import from a folder (design board 54): the files of a folder copied into
// a library folder with its subfolders, tagged with the tags chosen and the
// names of their subfolders. The dialog of choices, the look, the files
// already there asked about once, the preview with each name and what it
// becomes, then the copy as a transfer (board 23) and its result. Go does
// the work; this keeps what the screens show of it.

import { signal } from "@preact/signals";
import * as api from "./api";
import { isKind } from "./kinds";
import { say } from "./notice";
import * as s from "./state";

/** The choices of the first dialog, while it is open. */
export interface Choices {
  from: string;
  into: string;
  askSame: boolean;
  tags: readonly string[];
  byNames: boolean;
  levels: readonly api.FolderLevel[];
  /** A kind per level; "" is Not a tag. */
  kinds: readonly string[];
}

/** The first dialog, while it is open. */
export const choices = signal<Choices | null>(null);
/** Why Go refused the choices. */
export const refused = signal<api.ApiError | null>(null);
/** The import that runs or ran last, as Go told it. */
export const now = signal<api.FolderImport | null>(null);
/** The look's dialog is open; Hide closes it and the preview opens when the plan is made. */
export const lookShown = signal(false);
/** The preview of the plan is open. */
export const planOpen = signal(false);
/** The answer to "Ask me": true imports the files already there too; null while not asked. */
export const sameAnswer = signal<boolean | null>(null);
/** The owner's answers to subfolder names, by level and name. */
export const answers = signal<ReadonlyMap<string, api.FolderNameAnswer>>(new Map());
/** The name whose "Another tag…" is open. */
export const typing = signal<api.FolderName | null>(null);
/** The result's dialog, and the list of the files skipped. */
export const resultOpen = signal(false);

/** The pictures of the folder an import made, for its result (board 57): every file by name, and the rows of the first shown. */
export interface ResultPictures {
  dest: number;
  ids: readonly number[];
  rows: readonly api.FileRow[];
}
/** The result's pictures, once read; null before. */
export const resultPictures = signal<ResultPictures | null>(null);
/** The result's picture the look-only viewer ended on: chosen when the dialog comes back. */
export const resultChosen = signal(0);
/** How many of the folder's pictures the result shows. */
export const RESULT_SHOWN = 6;

/** Reads the files of the folder an import made, once for each folder. A failure leaves the result without pictures. */
export async function readResultPictures(dest: number): Promise<void> {
  if (dest === 0 || resultPictures.value?.dest === dest) return;
  try {
    const ids = await api.folderFiles(dest);
    const rows = await api.rows(ids.slice(0, RESULT_SHOWN));
    resultPictures.value = { dest, ids, rows };
  } catch {
    // the result is whole without its pictures
  }
}
export const skippedOpen = signal(false);

const empty = (into: string): Choices => ({
  from: "",
  into,
  askSame: false,
  tags: [],
  byNames: false,
  levels: [],
  kinds: [],
});

/** Opens the first dialog; on a folder of the library, Into is that folder and From is asked for first. */
export async function begin(into: string, pickTitle: string): Promise<void> {
  refused.value = null;
  choices.value = empty(into);
  if (into !== "") await chooseFrom(pickTitle);
}

/** Changes the choices of the open dialog. */
function change(patch: Partial<Choices>): void {
  const c = choices.value;
  if (c) choices.value = { ...c, ...patch };
}

/** Asks for From, and reads its subfolders' names by level, with the kinds chosen last for it. */
export async function chooseFrom(title: string): Promise<void> {
  try {
    const from = await api.pickFolder(title);
    if (from === "") return;
    change({ from, levels: [], kinds: [] });
    const got = await api.importLevels(from);
    change({ levels: got.levels, kinds: got.levels.map((l) => l.kind), byNames: got.byNames });
  } catch (err) {
    refused.value = api.toApiError(err);
  }
}

/** Asks for Into. */
export async function chooseInto(title: string): Promise<void> {
  try {
    const into = await api.pickFolder(title);
    if (into !== "") change({ into });
  } catch (err) {
    refused.value = api.toApiError(err);
  }
}

export const setAskSame = (askSame: boolean): void => change({ askSame });
export const setByNames = (byNames: boolean): void => change({ byNames });

/** Adds a tag typed for every file, as the tag field reads it. */
export function addTag(text: string): void {
  const c = choices.value;
  const typed = text.trim();
  if (!c || typed === "" || c.tags.includes(typed)) return;
  change({ tags: [...c.tags, typed] });
}

export function removeTag(text: string): void {
  const c = choices.value;
  if (c) change({ tags: c.tags.filter((tag) => tag !== text) });
}

/** Sets the kind of a level; "" is Not a tag. */
export function setKind(level: number, kind: string): void {
  const c = choices.value;
  if (c) change({ kinds: c.levels.map((_, i) => (i === level ? kind : (c.kinds[i] ?? ""))) });
}

/** A typed tag as its kind and name: a kind before a colon sets it. */
export function splitTyped(text: string): { kind: string; name: string } {
  const at = text.indexOf(":");
  const kind = at > 0 ? text.slice(0, at).trim().toLowerCase() : "";
  return isKind(kind) ? { kind, name: text.slice(at + 1).trim() } : { kind: "", name: text };
}

export function close(): void {
  choices.value = null;
  refused.value = null;
}

/** The last choices looked through: Back opens them again. */
let looked: Choices | null = null;

/** Hands the choices to Go, which looks through From; the dialog closes once it starts. */
export async function look(): Promise<void> {
  const c = choices.value;
  if (!c) return;
  refused.value = null;
  try {
    await api.planFolderImport({
      from: c.from,
      into: c.into,
      askSame: c.askSame,
      tags: [...c.tags],
      byNames: c.byNames,
      kinds: c.byNames ? c.levels.map((_, i) => c.kinds[i] ?? "") : [],
    });
  } catch (err) {
    refused.value = api.toApiError(err);
    return;
  }
  looked = c;
  choices.value = null;
  sameAnswer.value = null;
  answers.value = new Map();
  lookShown.value = true;
}

/** Back from the preview: the first dialog with the choices looked through. */
export function back(): void {
  planOpen.value = false;
  sameAnswer.value = null;
  choices.value = looked;
}

export function hideLook(): void {
  lookShown.value = false;
}

/** Stops the look, or the copy. */
export function stop(): void {
  void api.stopFolderImport().catch(s.report);
}

/** The key of a subfolder name's answer. */
export const nameKey = (n: { level: number; name: string }): string => `${n.level}/${n.name}`;

/** Answers a subfolder name. */
export function answer(n: api.FolderName, given: Omit<api.FolderNameAnswer, "level" | "name">): void {
  const next = new Map(answers.value);
  next.set(nameKey(n), { level: n.level, name: n.name, ...given });
  answers.value = next;
}

/** The names that still wait for an answer: those a tag of another kind has. */
export function unanswered(plan: api.FolderImportPlan, given: ReadonlyMap<string, api.FolderNameAnswer>): number {
  return plan.names.filter((n) => n.becomes === "other_kind" && !given.has(nameKey(n))).length;
}

/** The files copied: without those already there unless the owner imports them too. */
export function copies(plan: api.FolderImportPlan, importSame: boolean): number {
  return plan.files - plan.twins - (importSame ? 0 : plan.same.length);
}

/** Answers "Ask me": the files already there are skipped, or imported too. */
export function answerSame(importThem: boolean): void {
  sameAnswer.value = importThem;
}

/** Starts the copy with the answers given; the batches it makes get the label. */
export async function start(label: string): Promise<void> {
  const plan = now.value?.plan;
  if (!plan) return;
  planOpen.value = false;
  try {
    await api.startFolderImport(plan.id, sameAnswer.value === true, [...answers.value.values()], label);
  } catch (err) {
    planOpen.value = true;
    s.complain(err);
  }
}

/** Whether a transfer's dialog was open at its end: the result is then shown in a dialog. */
let watching: (transfer: number) => boolean = () => false;

/** Takes one change of the import. */
export function take(next: api.FolderImport): void {
  const before = now.value;
  if (before && before.id === next.id && before.rev > next.rev) return;
  now.value = next;
  const was = before?.id === next.id ? before.phase : "";
  if (next.phase === was) return;
  if (next.phase !== "looking" && next.phase !== "waiting") lookShown.value = false;
  if (next.phase === "ready") planOpen.value = true;
  if (next.phase === "done") ended(next);
  if (next.phase === "failed" && next.failure) s.complain(next.failure);
}

/** The import ended: the toast, and the result's dialog when it was watched or nothing was copied. */
function ended(f: api.FolderImport): void {
  const r = f.result;
  if (!r) return;
  if (r.copied > 0) say({ kind: "imported", count: r.copied, dest: f.intoName });
  resultOpen.value = r.copied === 0 || watching(f.transfer);
  if (r.dest !== 0) s.changedOnDisk([r.dest]);
}

/** Puts the import's tags on the files it skipped (Q5). */
export async function tagSkipped(): Promise<void> {
  try {
    await api.tagSkipped();
  } catch (err) {
    s.complain(err);
  }
}

/** Saves the list of the skipped files where the owner picks. */
export async function saveSkipped(title: string, name: string): Promise<void> {
  try {
    await api.saveSkipped(title, name);
  } catch (err) {
    s.complain(err);
  }
}

/** Reads the import that runs or ran, and listens for its changes. */
export function listen(watched: (transfer: number) => boolean): () => void {
  watching = watched;
  void api.folderImportState().then((f) => {
    if (f.id === 0 || now.value) return;
    now.value = f;
    planOpen.value = f.phase === "ready";
  }, s.report);
  return api.onFolderImport(take);
}
