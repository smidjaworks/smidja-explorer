// Import from a folder (design board 116): the files of a folder copied into
// a library folder with its subfolders, tagged with the tags chosen and the
// names of their subfolders. The dialog of choices, the look, the files
// already there asked about once, the preview with each name and what it
// becomes, then the copy as a transfer (board 23) and its result. Go does
// the work; this keeps what the screens show of it.

import { signal } from "@preact/signals";
import * as api from "./api";
import { isKind } from "./kinds";
import { latest } from "./latest";
import { say } from "./notice";
import * as s from "./state";
import * as problem from "./problem";
import { live } from "./live";
import { wasWatched } from "./transfers";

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
/** The tag being typed for every file, not yet added with Enter; Look adds it. */
export const typedTag = signal("");
/** Why Go refused the choices. */
export const refused = signal<api.ApiError | null>(null);

/** The picker a refusal is about, which it shows under (board 116, D4): From for From inside Into or holding it, Into for anything else. */
export const refusalPlace = (err: api.ApiError): "from" | "into" =>
  err.reason === "import_from_into" ? "from" : "into";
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
/** The result's dialog of the import that ran last, and the list of the files skipped. */
export const resultOpen = signal(false);
/** "Import done" stays in the pill, with Show, after an import whose dialog was not open at its end (board 54). */
export const donePill = signal(false);

/** An import's result read again from History (board 63): the step it is kept with, and what Go kept. */
export interface Kept {
  step: number;
  result: api.FolderImportResult;
}
/** The result read again whose dialog is open; null while none is. */
export const kept = signal<Kept | null>(null);

/** The pictures of the folder an import made, for its result (board 57): every file by name, and the rows of the first shown. */
export interface ResultPictures {
  /** What they were read for: the folder, and the step's state when read again. */
  key: string;
  ids: readonly number[];
  rows: readonly api.FileRow[];
}
/** The result's pictures, once read; null before. */
export const resultPictures = signal<ResultPictures | null>(null);
/** The result's picture the look-only viewer ended on: chosen when the dialog comes back. */
export const resultChosen = signal(0);
/** How many of the folder's pictures the result shows: two rows of 8 (board 63, Q5). */
export const RESULT_SHOWN = 16;

const pictureReads = latest();

/** The files of the folder an import made and the rows of the first shown. */
async function picturesOf(dest: number, key: string): Promise<ResultPictures> {
  const ids = await api.folderFiles(dest);
  return { key, ids, rows: await api.rows(ids.slice(0, RESULT_SHOWN)) };
}

/** Reads the files of the folder an import made, once for each key; only the newest read's answer is taken. A failure leaves the result without pictures. */
export function readResultPictures(dest: number, key: string): Promise<void> {
  if (dest === 0 || resultPictures.value?.key === key) return Promise.resolve();
  return pictureReads.read(
    () => picturesOf(dest, key),
    (got) => (resultPictures.value = got),
    () => undefined, // the result is whole without its pictures
  );
}

/** Shows the result of the import that ran last again: from its toast or the pill. */
export function showLast(): void {
  donePill.value = false;
  kept.value = null;
  if (now.value?.result) resultOpen.value = true;
}

/** Reads the result kept with an import's step and opens its dialog (board 63): from History. */
export async function showKept(step: number): Promise<void> {
  await problem.attempt(async () => {
    const result = await api.folderImportResult(step);
    resultOpen.value = false;
    resultChosen.value = 0;
    kept.value = { step, result };
  });
}

/** Closes the dialog of a result read again. */
export function closeKept(): void {
  kept.value = null;
}

/** A result as its dialog says it: of the import that ran last, or read again from History. */
export interface ResultView {
  result: api.FolderImportResult;
  /** The library folder imported into, by name. */
  intoName: string;
  /** The folder the import made, as "Into\From". */
  place: string;
  /** Where the files came from: the path when kept, else the folder's name. */
  from: string;
  /** The library folder the files already there are in. */
  library: string;
  /** The files listed as already there ("Show them"): only the import that ran last has the list. */
  same: number;
  /** The step it was read again from; null for the import that ran last. */
  step: api.Step | null;
}

/** The library folder and the folder made in it, from the folder's path: its last two names. */
export function placeOf(destPath: string): { intoName: string; place: string } {
  const parts = destPath.split(/[\\/]+/).filter((part) => part !== "");
  const name = parts[parts.length - 1] ?? "";
  const intoName = parts[parts.length - 2] ?? "";
  return { intoName, place: intoName === "" ? name : `${intoName}\\${name}` };
}

/** The result of the import that ran last. */
export function lastView(f: api.FolderImport, result: api.FolderImportResult): ResultView {
  return {
    result,
    intoName: f.intoName,
    place: `${f.intoName}\\${f.fromName}`,
    from: result.from || f.from,
    library: result.library || f.library,
    same: f.plan?.same.length ?? 0,
    step: null,
  };
}

/** A result read again from its step; the list of the files already there only when it is of the import that ran last. */
export function keptView(k: Kept, step: api.Step | null, last: api.FolderImport | null): ResultView {
  const r = k.result;
  const isLast = last?.result?.destPath === r.destPath && r.destPath !== "";
  return {
    result: r,
    ...placeOf(r.destPath),
    from: r.from || (step?.args["from"] ?? ""),
    library: r.library,
    same: isLast ? (last.plan?.same.length ?? 0) : 0,
    step,
  };
}

/** Whether "Redo the import" can be offered: the step is the one Ctrl+Y would do again (Q4). */
export const redoable = (h: api.UndoHistory | null, step: number): boolean => h?.redo.id === step && step !== 0;

/** Whether a result's dialog is open: it takes the keys from the screen under it. */
export const resultShown = (): boolean => resultOpen.value || kept.value !== null;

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

/** Whether a folder takes an import: in the library and not left out (board 90, rule 3); files imported elsewhere could not be tagged. */
export const takesImport = (dir: Pick<api.DirNode, "library" | "excluded"> | undefined): dir is api.DirNode =>
  dir !== undefined && dir.library && !dir.excluded;

/** Opens the first dialog; on a folder of the library, Into is that folder and From is asked for first. */
export async function begin(into: string, pickTitle: string): Promise<void> {
  refused.value = null;
  donePill.value = false;
  choices.value = empty(into);
  typedTag.value = "";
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
    if (from !== "") await takeFrom(from);
  } catch (err) {
    refused.value = api.toApiError(err);
  }
}

/** Sets From and reads its subfolders' names by level, with the kinds chosen last for it. */
async function takeFrom(from: string): Promise<void> {
  change({ from, levels: [], kinds: [] });
  const got = await api.importLevels(from);
  change({ levels: got.levels, kinds: got.levels.map((l) => l.kind), byNames: got.byNames });
}

/** A folder from outside the library dropped on a library folder (board 90): the first dialog with From and Into filled. */
export async function dropped(drop: api.FolderImportDrop): Promise<void> {
  refused.value = null;
  donePill.value = false;
  choices.value = empty(drop.into);
  typedTag.value = "";
  try {
    await takeFrom(drop.from);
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
  typedTag.value = "";
  refused.value = null;
}

/** The last choices looked through: Back opens them again. */
let looked: Choices | null = null;

/** Hands the choices to Go, which looks through From; the dialog closes once it starts. */
export async function look(): Promise<void> {
  addTag(typedTag.value);
  typedTag.value = "";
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
  void api.stopFolderImport().catch(problem.complain);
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
    problem.complain(err);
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
  if (next.phase === "failed" && next.failure) problem.complain(next.failure);
}

/** The import ended: the toast, and the result's dialog when it was watched or nothing was copied. */
function ended(f: api.FolderImport): void {
  const r = f.result;
  if (!r) return;
  if (r.copied > 0) say({ kind: "imported", count: r.copied, dest: f.intoName });
  resultOpen.value = r.copied === 0 || watching(f.transfer);
  donePill.value = !resultOpen.value;
  if (r.dest !== 0) s.changedOnDisk([r.dest]);
}

/** Puts the import's tags on the files it skipped (Q5). */
export async function tagSkipped(): Promise<void> {
  await problem.attempt(async () => {
    await api.tagSkipped();
  });
}

/** Saves the list of the skipped files where the owner picks. */
export async function saveSkipped(title: string, name: string): Promise<void> {
  await problem.attempt(async () => {
    await api.saveSkipped(title, name);
  });
}

/** Reads the import that runs or ran, and listens for its changes and for the folders dropped to import. */
export function listen(watched: (transfer: number) => boolean): () => void {
  watching = watched;
  void api.folderImportState().then((f) => {
    if (f.id === 0 || now.value) return;
    now.value = f;
    planOpen.value = f.phase === "ready";
  }, problem.complain);
  const stops = [api.onFolderImport(take), api.onFolderImportDropped((d) => void dropped(d))];
  return () => stops.forEach((stop) => stop());
}

// Kept up to date with Go (live.ts).
live("folderimport", { listen: () => listen(wasWatched) });
