// "Find images for this tag" (board 27, ADR 0036, 0047 §8): on demand, the
// library's images most like a tag, by the faces in them for a person
// recognised by face, else from its rule when it has examples, else its
// description; the files that have the tag or rejected it are
// left out. A tab of its own (tabs.ts), answered as Review (board 134): the
// files are ticked, then the tag is confirmed or rejected on them, kept as
// Review keeps its answers, so a rejected file is not offered again. The
// files are ticks (ADR 0060 §1): a click ticks, and the keys are Review's
// files' (board 113, D5): the arrows move the cursor, Space ticks, Shift
// and an arrow gives the run the anchor's tick, Ctrl+A ticks every file, A
// confirms and R rejects.

import { batch, signal } from "@preact/signals";
import * as api from "./api";
import { latest } from "./latest";
import { live } from "./live";
import { say } from "./notice";
import { given, run } from "./reviewTicks";
import { toggled } from "./sets";
import { attempt } from "./problem";
import { screen } from "./tabs";

/** How many images are found at most. */
export const LIMIT = 200;

/** The tag the tab is for; 0 before one was asked for. */
export const tag = signal(0);
/** What was found; null while it is looked for. */
export const found = signal<api.TagMatches | null>(null);
/** Why nothing could be found: no image similarity model, or a tag with neither description nor examples. */
export const problem = signal<"no_embedder" | "not_described" | "failed" | null>(null);
/** Why the look failed, when it was not one of the reasons the tab explains. */
export const failure = signal<api.ApiError | null>(null);
/** The files picked, by ID. */
export const picked = signal<ReadonlySet<number>>(new Set());

const reads = latest();

/** The place of the file under the cursor; -1 before one. */
export const cursor = signal(-1);

/** Where a Shift+click picks from: the place of the file clicked or ticked last; -1 before one, and once the list changed. */
let anchor = -1;

/** The reason of a refusal as the tab says it. */
function problemOf(err: unknown): "no_embedder" | "not_described" | "failed" {
  const e = api.toApiError(err);
  if (e.reason === "no_embedder") return "no_embedder";
  return e.reason === "tag_not_described" ? "not_described" : "failed";
}

/** Looks for the images of a tag afresh. */
export function find(id: number): Promise<void> {
  batch(() => {
    tag.value = id;
    found.value = null;
    problem.value = null;
    failure.value = null;
    picked.value = new Set();
    cursor.value = -1;
  });
  anchor = -1;
  return reads.read(
    () => api.findImages(id, LIMIT),
    (m) => {
      found.value = m;
    },
    (err) => {
      batch(() => {
        problem.value = problemOf(err);
        failure.value = problem.value === "failed" ? api.toApiError(err) : null;
      });
    },
  );
}

/** Looks again for the tag shown. */
export const again = (): Promise<void> => (tag.value === 0 ? Promise.resolve() : find(tag.value));

/** Picks a file, or takes it out of the pick. */
export function toggle(file: number): void {
  picked.value = toggled(picked.value, file);
}

/**
 * A click on the file at place `at` in the list: picks it or takes it out of the pick, as Ctrl+click
 * does; with Shift, every file from the one clicked last to it takes that file's state, picked or not,
 * the rest kept, as Review's ticks run (board 109, D7). A run does not move where the next starts.
 */
export function click(at: number, held: { readonly shiftKey: boolean }): void {
  const files = found.value?.files ?? [];
  const file = files[at];
  if (file === undefined) return;
  if (held.shiftKey && anchor >= 0 && anchor < files.length) {
    picked.value = run(
      picked.value,
      files.map((f) => f.id),
      anchor,
      at,
    );
    return;
  }
  anchor = at;
  cursor.value = at;
  toggle(file.id);
}

/** The IDs of the files found, in their order. */
const ids = (): number[] => (found.value?.files ?? []).map((f) => f.id);

/**
 * The arrow keys took the cursor to the file at `to`; with Shift every file
 * it passes takes the anchor's tick, as Review's files (board 109, D7).
 */
export function moveTo(to: number, extend = false): void {
  const list = ids();
  if (to < 0 || to >= list.length) return;
  const from = anchor >= 0 ? anchor : cursor.value;
  const item = list[from];
  if (extend && item !== undefined && cursor.value >= 0) {
    picked.value = given(picked.value, list, cursor.value, to, picked.value.has(item));
  }
  cursor.value = to;
}

/** Space: the file under the cursor is ticked or unticked; the next run starts there. */
export function toggleCursor(): void {
  const file = ids()[cursor.value];
  if (file === undefined) return;
  anchor = cursor.value;
  toggle(file);
}

/** The file under the cursor, for Enter. */
export const cursorRow = (): api.FileRow | undefined => found.value?.files[cursor.value];

/** Escape and the bar's Clear: nothing picked; false when nothing was. */
export function unpick(): boolean {
  if (picked.value.size === 0) return false;
  picked.value = new Set();
  return true;
}

/** Ctrl+A: every file found ticked, or none. */
export function pickAll(on: boolean): void {
  picked.value = on ? new Set((found.value?.files ?? []).map((f) => f.id)) : new Set();
}

/** The rows of the files picked, in the order found. */
export const pickedRows = (): api.FileRow[] => (found.value?.files ?? []).filter((f) => picked.value.has(f.id));

/** The files found that are picked, in the order found. */
export const pickedFiles = (): number[] =>
  (found.value?.files ?? []).map((f) => f.id).filter((id) => picked.value.has(id));

/** Whether the image similarity model has not read every image yet: the others are not in the results. */
export const partly = (m: api.TagMatches): boolean => m.embedded < m.images;

/** How the owner answers the tag on files: confirmed, or rejected. */
export type Act = "confirm" | "reject";

/** The files A and R answer: those ticked, else the file under the cursor. */
export function answerable(): number[] {
  const ticked = pickedFiles();
  if (ticked.length > 0) return ticked;
  const at = cursorRow();
  return at ? [at.id] : [];
}

/** Confirms or rejects the tag on the files ticked, else the file under the cursor; they leave the list. */
export const answerTicked = (act: Act, name: string): Promise<void> => answer(act, answerable(), name);

/** The files a picture's menu acts on (board 71): those picked when the file is one of them, else the file alone. */
export const menuFiles = (file: api.FileRow): api.FileRow[] => (picked.value.has(file.id) ? pickedRows() : [file]);

/**
 * Confirms or rejects the tag on the files in one call, as Review answers (board 134): a rejection is
 * kept, so the file is not offered for the tag again. They leave the list and the pick; the toast has Undo.
 */
export async function answer(act: Act, files: readonly number[], name: string): Promise<void> {
  if (files.length === 0 || tag.value === 0) return;
  const call = act === "confirm" ? api.confirmTag : api.rejectTag;
  if (!(await attempt(() => call(files, tag.value)))) return;
  say({ kind: act === "confirm" ? "confirmedTag" : "rejectedTag", name, count: files.length });
  const gone = new Set(files);
  const now = found.value;
  anchor = -1; // the places move up
  batch(() => {
    if (now) found.value = withoutFiles(now, gone);
    cursor.value = Math.min(cursor.value, (found.value?.files.length ?? 0) - 1);
    picked.value = new Set([...picked.value].filter((id) => !gone.has(id)));
  });
}

/** The matches without some files, their scores and faces kept in step. */
export function withoutFiles(m: api.TagMatches, gone: ReadonlySet<number>): api.TagMatches {
  const kept = <T>(list: readonly T[]): T[] => list.filter((_, i) => !gone.has(m.files[i]?.id ?? 0));
  return { ...m, files: kept(m.files), similarity: kept(m.similarity), faces: kept(m.faces) };
}

/** Files are hidden this moment: they leave what was found. */
function hide(gone: (row: api.FileRow) => boolean): void {
  const now = found.value;
  const out = new Set((now?.files ?? []).filter(gone).map((f) => f.id));
  if (now && out.size > 0) found.value = withoutFiles(now, out);
}

// Kept up to date with Go (live.ts).
live("tagmatch", { onHiding: hide, onNsfw: () => void again() });

// The tab of the images for a tag (board 27): it looks afresh for the tag it is opened on.
screen("tagmatch", { aim: (id) => void find(id) });
