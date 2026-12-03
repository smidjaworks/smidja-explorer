// "Find images for this tag" (board 27, ADR 0036, 0047 §8): on demand, the
// library's images most like a tag, from its rule when it has examples,
// else its description; the files that have the tag or rejected it are
// left out. A tab of its own (tabs.ts), like the duplicates: the files are
// picked and the tag is added to them; nothing is tagged until then.

import { batch, signal } from "@preact/signals";
import * as api from "./api";
import { latest } from "./latest";
import { run } from "./reviewTicks";
import { toggled } from "./sets";
import * as s from "./state";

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

/** Where a Shift+click picks from: the place of the file clicked last; -1 before one, and once the list changed. */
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
  toggle(file.id);
}

/** Picks every file found, or none. */
/** Escape: nothing picked; false when nothing was. */
export function unpick(): boolean {
  if (picked.value.size === 0) return false;
  picked.value = new Set();
  return true;
}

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

/** Adds the tag to the files picked; they leave the list, which no longer offers them. */
export const addToPicked = (): Promise<void> => addTo(pickedFiles());

/** The files a picture's menu acts on (board 71): those picked when the file is one of them, else the file alone. */
export const menuFiles = (file: api.FileRow): api.FileRow[] => (picked.value.has(file.id) ? pickedRows() : [file]);

/** Adds the tag to the files; they leave the list and the pick. */
export async function addTo(files: readonly number[]): Promise<void> {
  if (files.length === 0 || tag.value === 0) return;
  if (!(await s.attempt(() => api.addTag(files, tag.value)))) return;
  const gone = new Set(files);
  const now = found.value;
  anchor = -1; // the places move up
  batch(() => {
    if (now) found.value = withoutFiles(now, gone);
    picked.value = new Set([...picked.value].filter((id) => !gone.has(id)));
  });
}

/** The matches without some files, their scores kept in step. */
export function withoutFiles(m: api.TagMatches, gone: ReadonlySet<number>): api.TagMatches {
  const keep = m.files.map((f, i) => ({ f, sim: m.similarity[i] ?? 0 })).filter(({ f }) => !gone.has(f.id));
  return { ...m, files: keep.map((k) => k.f), similarity: keep.map((k) => k.sim) };
}
