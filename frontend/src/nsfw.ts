// Files and folders marked NSFW (ADR 0079, boards 232 and 233): whether the
// window shows them, and marking them. A file has the tag NSFW, which comes
// with the app, or lies in a marked folder; Go says which (FileRow.nsfw,
// DirNode.nsfwBy). Shift N, a menu's line and a toast's button come here.
// While they are hidden Go lists none: this module only lets what was just
// marked go at once. nsfwhiding.ts turns the switch and reads again.

import * as api from "./api";
import { tell } from "./live";
import { say } from "./notice";
import { shown } from "./nsfwshown";
import * as problem from "./problem";
import * as rows from "./rows";

/** Whether a tag is the one that comes with the app for this. */
export const isTag = (tag: Pick<api.Tag, "builtin"> | undefined): boolean => tag?.builtin === "nsfw";

// ---- files ----

/** Whether every one of the files counts as NSFW, as their rows say: the line is pressed in. */
export const allMarked = (files: readonly (Pick<api.FileRow, "nsfw"> | undefined)[]): boolean =>
  files.length > 0 && files.every((r) => (r?.nsfw ?? "") !== "");

/** Whether every one of the files is NSFW only by the folder it lies in, so there is no mark of its own to take off. */
export const allByFolder = (files: readonly (Pick<api.FileRow, "nsfw"> | undefined)[]): boolean =>
  files.length > 0 && files.every((r) => r?.nsfw === api.NSFW_BY_FOLDER);

/** Runs a call that changes the marks; a refusal shows as the window's problem. */
async function marking(call: Promise<api.NsfwMarked>): Promise<api.NsfwMarked | undefined> {
  try {
    return await call;
  } catch (err: unknown) {
    problem.complain(err);
    return undefined;
  }
}

/** Says what marking files did. */
function sayFiles(m: api.NsfwMarked): void {
  if (m.files === 0 && m.stay === 0) return;
  say({ kind: "nsfwFiles", on: m.on, count: m.files, stay: m.stay, folder: m.folder, hidden: !shown() });
}

/** Shift N and the menus' NSFW: marks the files, or takes the marks off when every one is NSFW. While such files are hidden, those marked leave every list at once. */
export async function toggleFiles(files: readonly number[]): Promise<void> {
  if (files.length === 0) return;
  const marked = await marking(api.toggleNsfwFiles(files));
  if (!marked) return;
  if (marked.on && !shown()) {
    const gone = new Set(files);
    tell("onHiding", (r) => gone.has(r.id), false);
  } else rows.reread(files);
  sayFiles(marked);
}

// ---- folders ----

/** A folder as its mark is drawn and changed: a folder of the tree, a tile, a pin. */
export interface Markable {
  id: number;
  name: string;
  nsfw: boolean;
  nsfwBy: api.NsfwFolder | null;
}

/** The marked folder this one lies in, when it has no mark of its own: the mark is then not its to take off. */
export const above = (dir: Pick<Markable, "nsfw" | "nsfwBy">): api.NsfwFolder | null => (dir.nsfw ? null : dir.nsfwBy);

/** Marks folders with everything in them, or takes their marks off, and says so. */
export async function setDirs(dirs: readonly Pick<Markable, "id" | "name">[], on: boolean): Promise<void> {
  const first = dirs[0];
  if (!first) return;
  const marked = await marking(
    api.setNsfwDirs(
      dirs.map((d) => d.id),
      on,
    ),
  );
  if (!marked) return;
  say({ kind: "nsfwDirs", on, name: first.name, folders: dirs.length, count: marked.files, hidden: !shown() });
}

/** Shift N on folders: those without a mark get one, or with every one marked the marks go. A folder in a marked one says whose mark it is. */
export async function toggleDirs(dirs: readonly Markable[]): Promise<void> {
  const own = dirs.filter((d) => above(d) === null);
  const by = dirs.map(above).find((f) => f !== null);
  if (own.length === 0) {
    if (by) say({ kind: "nsfwInside", folder: by });
    return;
  }
  const bare = own.filter((d) => !d.nsfw);
  await setDirs(bare.length > 0 ? bare : own, bare.length > 0);
}
