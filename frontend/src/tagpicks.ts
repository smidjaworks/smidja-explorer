// Several tags picked in the tag manager (board 74, ADR 0047 question 18):
// Ctrl and a click or Ctrl+Space picks another tag, the chosen one counting
// among them. Two or more picked, the panel shows them, the name to keep
// (the tag on most files at first), what the merge will do, and the one
// button: one step of undo, not asked first; the toast has Undo.

import { batch, signal } from "@preact/signals";
import * as api from "./api";
import * as problem from "./problem";
import * as tm from "./tagmanager";
import { menuState } from "./menus";
import { normal } from "./tagging";
import { compareText } from "./i18n";

/** The tags picked together, by ID; empty while one tag is chosen. */
export const picked = signal<ReadonlySet<number>>(new Set());
/** The tag whose name is kept; 0 for the tag on most files. */
export const keepId = signal(0);
/** "Another name…": the name typed for the tag kept; null while it is closed. */
export const otherName = signal<string | null>(null);
/** The tag Go said has the name typed, when the list did not know it yet. */
export const refusedBy = signal<api.Tag | null>(null);
/** The menu of a picked row, at the pointer; null when closed. */
export const { menu, open: openMenu, close: closeMenu } = menuState<object>();

/** Picks a tag beside the others, or leaves it out; the tag chosen counts as picked until another is added. A tag left out stops being the one chosen, so its row is not drawn picked. */
export function pick(id: number): void {
  const from = new Set(picked.value.size === 0 && tm.chosen.value !== 0 ? [tm.chosen.value] : picked.value);
  const out = from.delete(id);
  if (!out) from.add(id);
  const chosen = out ? ([...from].at(-1) ?? id) : id;
  batch(() => {
    if (chosen !== tm.chosen.value) tm.choose(chosen);
    picked.value = from;
  });
}

/** Picks these tags in place of those picked: Shift and a click or the keys, Ctrl+A (board 76). The tag chosen stays chosen; a run of one is that tag alone. */
export function pickRun(ids: readonly number[]): void {
  picked.value = new Set(ids.length > 1 ? ids : []);
}

/** Clears the picks: the panel shows the tag chosen again. */
export function clear(): void {
  batch(() => {
    picked.value = new Set();
    keepId.value = 0;
    otherName.value = null;
    refusedBy.value = null;
    menu.value = null;
  });
}

/** The tags picked that are still there, most files first: none when fewer than two. */
export function pickedTags(
  tags: readonly api.Tag[] = tm.tags.value,
  ids: ReadonlySet<number> = picked.value,
): api.Tag[] {
  const list = tags.filter((t) => ids.has(t.id));
  if (list.length < 2) return [];
  return list.sort((a, b) => b.count - a.count || compareText(a.name, b.name));
}

/** The tag kept: the one asked for, else the one on most files. */
export const kept = (list: readonly api.Tag[], id: number = keepId.value): api.Tag | undefined =>
  list.find((t) => t.id === id) ?? list[0];

/** The kinds among the tags, each once, in the order met. */
export const kindsOf = (list: readonly api.Tag[]): string[] => [...new Set(list.map((t) => t.type))];

/** A name as Go keeps it: trimmed, its spaces one. */
const clean = (name: string): string => name.trim().replace(/\s+/g, " ");

/** The name the kept tag ends with: the one typed under "Another name…", else its own. */
export function finalName(list: readonly api.Tag[], typed: string | null = otherName.value): string {
  const name = typed === null ? "" : clean(typed);
  return name === "" ? (kept(list)?.name ?? "") : name;
}

/** A tag of the kind, not picked, that has the name typed: it is offered to be picked too. */
export function takenBy(list: readonly api.Tag[], tags: readonly api.Tag[] = tm.tags.value): api.Tag | undefined {
  const typed = otherName.value === null ? "" : normal(otherName.value);
  const kind = list[0]?.type;
  if (typed === "" || kind === undefined) return undefined;
  const ids = new Set(list.map((t) => t.id));
  return tags.find((t) => t.type === kind && !ids.has(t.id) && normal(t.name) === typed);
}

/** What the merge will do, as the panel tells it before the press. */
export interface AfterMerge {
  /** At most this many files: a file that has two of them counts once. */
  files: number;
  suggested: number;
  /** The names that become other names of the tag kept. */
  names: string[];
  /** The series a character keeps, by name; null when the tags are not characters. */
  series: string[] | null;
  /** The tag whose description stays; null when none of them has one. */
  description: api.Tag | null;
}

/** What the merge of the tags into the one kept does, under the name it ends with. */
export function afterMerge(
  list: readonly api.Tag[],
  into: api.Tag,
  name: string,
  tags: readonly api.Tag[] = tm.tags.value,
): AfterMerge {
  const others = list.filter((t) => t.id !== into.id);
  const names = name === into.name ? others.map((t) => t.name) : [into, ...others].map((t) => t.name);
  const kept = names.filter((n) => normal(n) !== normal(name));
  return {
    files: list.reduce((n, t) => n + t.count, 0),
    suggested: list.reduce((n, t) => n + t.suggested, 0),
    names: kept,
    series: into.type === "character" ? seriesNames(list, tags) : null,
    description: [into, ...others].find((t) => t.description.trim() !== "") ?? null,
  };
}

/** The series of every tag, by name, each once. */
function seriesNames(list: readonly api.Tag[], tags: readonly api.Tag[]): string[] {
  const ids = new Set(list.flatMap((t) => t.series ?? []));
  return tags.filter((t) => ids.has(t.id)).map((t) => t.name);
}

/** Opens "Another name…", or closes it: the tag kept keeps its own name. */
export function typeName(text: string | null): void {
  batch(() => {
    otherName.value = text;
    refusedBy.value = null;
  });
}

/** Keeps the name of one of the tags picked. */
export function keep(id: number): void {
  batch(() => {
    keepId.value = id;
    typeName(null);
  });
}

/** "Pick it too": the tag that has the name typed is picked, and its name kept. */
export function pickToo(tag: api.Tag): void {
  batch(() => {
    picked.value = new Set([...picked.value, tag.id]);
    keep(tag.id);
  });
}

/** Merges the tags picked into the one kept, under the name it ends with; the tag kept is chosen after. */
export async function mergePicked(): Promise<boolean> {
  const list = pickedTags();
  const into = kept(list);
  if (!into || kindsOf(list).length > 1) return false;
  const name = otherName.value === null ? "" : clean(otherName.value);
  const from = list.filter((t) => t.id !== into.id).map((t) => t.id);
  const stays = list.find((t) => name !== "" && normal(t.name) === normal(name)) ?? into;
  try {
    await api.mergeManyTags(from, into.id, name);
  } catch (err) {
    refused(api.toApiError(err));
    return false;
  }
  clear();
  tm.choose(stays.id);
  await tm.load();
  return true;
}

/** A refusal: a name another tag has shows under the field, any other in the window's problem. */
function refused(e: api.ApiError): void {
  const other = e.reason === "tag_name_taken" ? tm.tagById(Number(e.values?.tag ?? 0)) : undefined;
  if (other) refusedBy.value = other;
  else problem.problem.value = e;
}
