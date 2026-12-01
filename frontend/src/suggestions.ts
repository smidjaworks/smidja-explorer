// The suggestions in the viewer's panel (design board 39, ADR 0045 §7
// "Viewer panel"): what the merge proposed for the file shown, answered in
// place. A click on a suggested chip confirms it and its cross rejects it,
// with no question: one file, one tag. "Confirm all" (and A) confirms every
// suggestion on the file in one call, leaving Not sure items out. A conflict
// is answered with one of its candidates or Neither; a new name is made a
// tag or ignored here, and mapped to a tag in the review tab.
//
// Only library files get suggestions (ADR 0043); for another file nothing
// is read. What waits on the file is read when it is shown, after each
// answer, and again on tags.changed naming it and on counts.changed with review counts.

import { batch, signal } from "@preact/signals";
import * as api from "./api";
import { latest } from "./latest";
import * as meta from "./metadata";
import * as s from "./state";
import { display, forViewer, type Display } from "./tagdisplay";
import { readVocabulary, withSeries } from "./tagging";
import { isKind, KINDS } from "./tagmanager";

/** What waits on the file, in the panel's parts. */
export interface Parts {
  suggested: readonly api.ReviewEntry[];
  unsure: readonly api.ReviewEntry[];
  conflicts: readonly api.ReviewEntry[];
  names: readonly api.ReviewEntry[];
  ignored: readonly api.ReviewEntry[];
}

/**
 * How the tags part stands: outside the library; being read; not read by
 * the merge yet; nothing waiting; or something to answer.
 */
export type Standing = "outside" | "reading" | "due" | "none" | "waiting";

/** A suggested chip's menu, where it was opened. */
export interface ChipMenu {
  tag: number;
  at: { x: number; y: number };
}

/** What waits on the file shown; null while it is read, and for a file outside the library. */
export const shown = signal<api.FileReview | null>(null);
/** The file shown is a library file: suggestions are read for it. */
export const inLibrary = signal(false);
/** The key of the new name the buttons act on; "" for the first. */
export const chosenName = signal("");
/** The tag whose evidence Why spells out, from a chip's menu; 0 for none. */
export const whyTag = signal(0);
/** The fold of the ignored names; closed at first, and not kept. */
export const ignoredOpen = signal(false);
/** The open menu of a suggested chip, or null. */
export const menu = signal<ChipMenu | null>(null);
/** The owner answered on the file shown: its new mark for the merge is not "not read yet". */
export const answered = signal(false);

/** The file whose suggestions are wanted; an answer for another is dropped. */
let wanted: number | undefined;
/** Called with the file after an answer, so the viewer reads its tags again. */
let afterAnswer: (file: number) => void = () => undefined;

const reads = latest();

/** The tag an entry proposes: its first candidate's. */
export const tagOf = (e: api.ReviewEntry): number => e.candidates[0]?.tag ?? 0;

/** Sorts what waits into the panel's parts, each in the order Go gave; the suggestions of a kind the viewer shows confirmed only are left out (ADR 0054). */
export function partsOf(entries: readonly api.ReviewEntry[], shown: Display = display()): Parts {
  const kept = forViewer(entries, shown);
  const of = (kind: api.EntryKind): api.ReviewEntry[] => kept.filter((e) => e.kind === kind);
  return {
    suggested: of("suggested"),
    unsure: of("unsure"),
    conflicts: of("conflict"),
    names: of("unresolved"),
    ignored: of("ignored"),
  };
}

/** Whether anything waits for an answer; ignored names do not. */
export const waits = (entries: readonly api.ReviewEntry[]): boolean => entries.some((e) => e.kind !== "ignored");

/**
 * How the tags part stands for a file, in the library or not, with what was
 * read of it. An answer marks the file for the merge again: after one, it
 * is not "not read yet".
 */
export function standing(library: boolean, review: api.FileReview | null, afterAnswer = false): Standing {
  if (!library) return "outside";
  if (!review) return "reading";
  if (waits(review.entries)) return "waiting";
  return review.due && !afterAnswer ? "due" : "none";
}

/** The tags part of the file shown, as it stands now. */
export const standingNow = (): Standing => standing(inLibrary.value, shown.value, answered.value);

/** The tags "Confirm all" confirms: every suggestion, no Not sure item. */
export const confirmable = (entries: readonly api.ReviewEntry[]): number[] =>
  entries
    .filter((e) => e.kind === "suggested")
    .map(tagOf)
    .filter((t) => t !== 0);

/** Where an entry comes on the review screen: by kind (Suggested, Not sure, Conflicts, New names), then by the kind of its tag. */
function screenRank(e: api.ReviewEntry): [number, number] {
  const kind = api.REVIEW_KINDS.findIndex((k) => k === e.kind);
  const type = KINDS.findIndex((k) => k === e.type);
  return [kind, type < 0 ? KINDS.length : type];
}

/** The file's first item in the review screen's order, where "Review this file" opens; undefined when nothing waits. */
export function firstItem(entries: readonly api.ReviewEntry[]): api.ReviewEntry | undefined {
  const ranked = entries
    .filter((e) => e.kind !== "ignored")
    .map((e, i) => ({ e, i, r: screenRank(e) }))
    .sort((a, b) => a.r[0] - b.r[0] || a.r[1] - b.r[1] || a.i - b.i);
  return ranked[0]?.e;
}

/** The new name the buttons act on: the one chosen, else the first. */
export function chosen(names: readonly api.ReviewEntry[]): api.ReviewEntry | undefined {
  return names.find((e) => e.key === chosenName.value) ?? names[0];
}

/** The kind a new name proposes; general when it proposes none. */
export const kindOf = (type: string): api.TagKind => (isKind(type) ? type : "general");

// ---- reading ----

/** Reads what waits on the wanted file; only the newest read is taken. */
function fetch(id: number): Promise<void> {
  return reads.read(
    () => api.fileReview(id),
    (r) => {
      if (wanted === id) shown.value = r;
    },
    (err) => {
      if (wanted === id) s.report(err);
    },
  );
}

/** The viewer shows a file: what waits on it is read when it is a library file. */
export function read(id: number, library: boolean): void {
  wanted = id;
  reads.drop();
  batch(() => {
    inLibrary.value = library;
    shown.value = null;
    chosenName.value = "";
    whyTag.value = 0;
    menu.value = null;
    answered.value = false;
  });
  if (library) void fetch(id);
}

/** The viewer closed: nothing is wanted. */
export function forget(): void {
  wanted = undefined;
  reads.drop();
  batch(() => {
    shown.value = null;
    menu.value = null;
  });
}

/** Tags of files changed (tags.changed): the file shown is read again when it is one of them. */
export function tagsChanged(files: readonly number[], all: boolean): void {
  if (wanted !== undefined && inLibrary.value && (all || files.includes(wanted))) void fetch(wanted);
}

/** The review counts changed (counts.changed): what waits on the file shown may have too. */
export function countsChanged(): void {
  if (wanted !== undefined && inLibrary.value) void fetch(wanted);
}

/** Sets what runs after an answer, with the file: the viewer reads its tags again. */
export function whenAnswered(fn: (file: number) => void): void {
  afterAnswer = fn;
}

// ---- answers ----

/** Runs an answer on the file shown, then reads it and its tags again; a refusal shows as the problem. */
async function answer(call: (file: number) => Promise<unknown>): Promise<void> {
  const id = wanted;
  if (id === undefined || !inLibrary.value) return;
  menu.value = null;
  try {
    await call(id);
  } catch (err) {
    s.complain(err);
  }
  if (wanted !== id) return;
  answered.value = true;
  afterAnswer(id);
  await fetch(id);
}

/** A click on a suggested chip: the tag is confirmed on the file. */
export const confirm = (tag: number): Promise<void> => answer((id) => api.confirmTag([id], tag));

/** The cross of a suggested chip: the tag is rejected on the file, and never suggested on it again. */
export const reject = (tag: number): Promise<void> => answer((id) => api.rejectTag([id], tag));

/** "Confirm all" and A: every suggestion on the file, in one call; Not sure items are left out. */
export function confirmAll(): Promise<void> {
  const tags = confirmable(shown.value?.entries ?? []);
  if (tags.length === 0) return Promise.resolve();
  return answer((id) => api.confirmFile(id, tags));
}

/** A conflict answered on the file: the tag picked, or 0 for Neither. */
export const pick = (key: string, tag: number): Promise<void> => answer((id) => api.pickTag([id], key, tag));

/** "Create the tag": the new name as found, of the kind proposed; a tagger's character with the series it proposed. */
export function createTag(e: api.ReviewEntry): Promise<void> {
  return answer(async () => {
    const made = await api.createTags([{ key: e.key, name: e.name, kind: kindOf(e.type) }]);
    const series = e.series?.[0] ?? "";
    if (kindOf(e.type) === "character" && series !== "") await withSeries(made, series);
    await readVocabulary();
  });
}

/** "Not a tag": the name is ignored from then on. */
export const notATag = (e: api.ReviewEntry): Promise<void> => answer(() => api.notATag([e.key]));

// ---- Why and the menu ----

/** Opens or folds Why; it is kept with the panel's other folds. */
export function setWhyOpen(open: boolean): void {
  if (!open) whyTag.value = 0;
  meta.setOpen("why", open);
}

/** "Why" in a chip's menu: the fold opens on the tag's evidence. */
export function explain(tag: number): void {
  batch(() => {
    menu.value = null;
    whyTag.value = tag;
  });
  if (!meta.panel.value.why) meta.setOpen("why", true);
}

/** A right click on a suggested chip opens its menu there. */
export function openMenu(tag: number, at: { x: number; y: number }): void {
  menu.value = { tag, at };
}

export function closeMenu(): void {
  menu.value = null;
}
