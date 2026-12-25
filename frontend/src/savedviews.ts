// Saved views (ADR 0046 §1, board 40): a search the owner named, which
// fills itself. A view keeps the search line as typed, tags by name, with
// its scope and folder, the kinds, the sort and the view mode; not the
// selection or the scroll. Go keeps them and says when they change
// (views.changed); this module holds the list and their counts, builds
// what is saved from the search on screen, opens a view in the tab, and
// runs Save, Save changes, Rename, Move and Delete. Each is a step of undo.

import { signal } from "@preact/signals";
import * as api from "./api";
import { errorText } from "./i18n";
import * as flt from "./filter";
import { latest } from "./latest";
import * as ord from "./order";
import { menuState } from "./menus";
import * as scope from "./scope";
import { queryText, readTerm, lastTokenStart, type SearchTerm } from "./searchterms";
import * as s from "./state";
import * as problem from "./problem";
import * as boot from "./boot";
import * as viewmode from "./viewmode";
import * as sorting from "./sorting";
import * as filtering from "./filtering";
import * as tagging from "./tagging";
import * as tiles from "./tilesize";
import { live } from "./live";

/** The saved views in the owner's order. */
export const list = signal<readonly api.SavedView[]>([]);
/** How many files each view finds, by ID, as last counted. */
export const counts = signal<ReadonlyMap<number, number>>(new Map());
/** The view whose name is a field in the sidebar; 0 for none. */
export const renaming = signal(0);

/** The question "Save this search as a view": the name typed, and why Go refused it; null while not asked. */
export interface Saving {
  name: string;
  /** Why the name was refused, as the field says it; "" while none. */
  refused: string;
}
export const saving = signal<Saving | null>(null);

/** The open menu of a view in the sidebar. */
export const { menu, open: openMenu, close: closeMenu } = menuState<{ id: number }>();

/** The counts are read at most this often after tags change (board 40, rule 5). */
export const COUNT_MS = 60_000;

// ---- pure ----

/** The search line as it is saved: tags filtered in the sidebar by name, the site, then the chips and the text typed. */
export function lineOf(f: flt.Filter, tagName: (id: number) => string | undefined): string {
  const tags = f.tags.flatMap((id): SearchTerm[] => {
    const name = tagName(id);
    return name === undefined ? [] : [{ key: "tag", value: name, negated: false }];
  });
  const site: SearchTerm[] = f.site !== "" ? [{ key: "site", value: f.site, negated: false }] : [];
  return queryText([...tags, ...site, ...f.terms], f.text);
}

/** A saved line as the field holds it: its terms of a key as chips, the rest as text typed. */
export function splitLine(line: string): { terms: SearchTerm[]; text: string } {
  const terms: SearchTerm[] = [];
  const rest: string[] = [];
  for (const token of tokens(line)) {
    const read = readTerm(token);
    if (read?.closed && read.value.trim() !== "")
      terms.push({ key: read.key, value: read.value.trim(), negated: read.negated });
    else rest.push(token);
  }
  return { terms, text: rest.join(" ") };
}

/** The pieces of a line, split at the spaces outside quotes. */
function tokens(line: string): string[] {
  const out: string[] = [];
  let left = line.trim();
  while (left !== "") {
    const start = lastTokenStart(left);
    out.unshift(left.slice(start));
    left = left.slice(0, start).trimEnd();
  }
  return out;
}

/** The scope a saved view keeps; one this UI does not know is the default. */
export const scopeOf = (saved: string): scope.Scope => scope.scopes.find((x) => x === saved) ?? "below";

/** The view mode a saved view keeps; one this UI does not know is the grid. */
export const modeOf = (saved: string): viewmode.ViewMode =>
  saved === "cards" || saved === "list" || saved === "details" ? saved : "grid";

/** The tile size a saved view keeps, if it is one the grid has. */
export const sizeOf = (saved: string): tiles.TileSize | undefined => tiles.sizeOf(Number(saved));

/** The filter a saved view opens with: its kinds, chips, text and scope, "Best match" when it was first. */
export function filterOf(view: api.SavedView): flt.Filter {
  const { terms, text } = splitLine(view.query.text);
  const bestMatch = view.query.order[0]?.key === "match";
  return {
    ...flt.none,
    kind: flt.kindFromKinds(view.query.kinds),
    terms,
    text,
    scope: scopeOf(view.query.scope),
    bestMatch,
    savedView: view.id,
  };
}

/** The keys a saved view sorts by, without "Best match"; none for the folder's own. */
export const orderOf = (view: api.SavedView): api.SortBy[] => ord.valid(view.query.order);

/** The saved query of a search: its line, scope, kinds, order, view mode and tile size. */
export function queryOf(
  f: flt.Filter,
  order: readonly api.SortBy[],
  mode: viewmode.ViewMode,
  size: number,
  line: string,
): api.SavedQuery {
  return {
    text: line,
    scope: scope.shownScope(f),
    kinds: flt.kindsOf(f.kind),
    order: ord.listedOrder(order, f.bestMatch && flt.searching(f)).map(({ key, ascending }) => ({ key, ascending })),
    view: mode,
    size: String(size),
  };
}

/** Whether the search on screen differs from what the view keeps: its line, scope or sort (board 40). */
export function differs(saved: api.SavedQuery, now: api.SavedQuery): boolean {
  const sameOrder =
    saved.order.length === now.order.length &&
    saved.order.every((by, i) => by.key === now.order[i]?.key && by.ascending === now.order[i]?.ascending);
  return saved.text.trim() !== now.text.trim() || saved.scope !== now.scope || !sameOrder;
}

/** The listing a view counts its files with. */
export function listingOf(view: api.SavedView): api.Listing {
  return {
    order: [],
    text: view.query.text,
    kinds: [...view.query.kinds],
    allTags: [],
    suggestedTags: [],
    recursive: false,
    site: "",
    batch: 0,
    scope: view.query.scope,
    collection: 0,
  };
}

// ---- what is on screen ----

/** The search on screen as a view keeps it. */
export function queryNow(): api.SavedQuery {
  const f = filtering.filter.value;
  const line = lineOf(f, (id) => tagging.tagById(id)?.name);
  return queryOf(f, sorting.order.value, viewmode.view.value, tiles.size.value, line);
}

/** The folder a view of the search on screen keeps: none for the whole library. */
const dirNow = (q: api.SavedQuery): number => (q.scope === "library" ? 0 : (s.location.value?.dir.id ?? 0));

/** A view can be saved: the open folder is a library folder and no collection is listed. */
export function canSave(): boolean {
  const dir = s.location.value?.dir;
  return Boolean(dir?.library && !dir.excluded) && !flt.listsCollection(filtering.filter.value);
}

/** The view the open tab shows, if any. */
export const shown = (): api.SavedView | undefined => list.value.find((v) => v.id === filtering.filter.value.savedView);

/** The open tab is a view whose search, scope or sort was changed since: "Save changes" shows. */
export function changed(): boolean {
  const view = shown();
  return view !== undefined && differs(view.query, queryNow());
}

// ---- reading ----

const reads = latest();
const countReads = latest();
let counted = 0; // when the counts were last read, in ms

/** Reads the views, then counts their files; only the newest answer is taken. */
export function load(): Promise<void> {
  return reads.read(
    api.savedViews,
    (got) => {
      list.value = got;
      void count();
    },
    problem.complain,
  );
}

/** A library folder to count or open a view of the whole library in: the open one, else the first. */
function libraryDir(): number | undefined {
  const here = s.location.value?.dir;
  if (here?.library && !here.excluded) return here.id;
  return boot.places.value?.library?.[0]?.id;
}

/** The folder a view is listed in: its own, else a library folder. */
const dirFor = (view: api.SavedView): number | undefined => (view.dir !== 0 ? view.dir : libraryDir());

/** Counts the files of every view whose folder is there. */
export function count(): Promise<void> {
  counted = Date.now();
  const views = list.value;
  return countReads.read(
    async () => {
      const out = new Map<number, number>();
      for (const view of views) {
        const dir = dirFor(view);
        if (view.away !== "" || dir === undefined) continue;
        out.set(view.id, (await api.filesIn(dir, listingOf(view))).ids.length);
      }
      return out;
    },
    (got) => (counts.value = got),
    () => undefined,
  );
}

/** Tags changed: the counts are read again, at most once a minute. */
export function tagsChanged(): void {
  if (Date.now() - counted >= COUNT_MS) void count();
}

let listening = false;

/** Reads the views, and again whenever they change. */
export function listen(): void {
  void load();
  if (listening) return;
  listening = true;
  api.onViewsChanged(() => void load());
}

// ---- opening ----

/** Opens a view in the tab: its folder, its search, scope strip, sort and view mode. A view whose folder is gone does nothing. */
export async function open(view: api.SavedView): Promise<void> {
  const dir = dirFor(view);
  if (view.away !== "" || dir === undefined) return;
  if (!(await s.openDirWith(dir, { filter: filterOf(view), order: orderOf(view) }))) return;
  viewmode.setView(modeOf(view.query.view));
  const size = sizeOf(view.query.size);
  if (size !== undefined) tiles.setSize(size); // the one size of every grid, kept (board 66)
}

// ---- saving and changing ----

/** Ctrl+S or "Save as a view": asks the name, with what is kept shown under it. */
export function askSave(): void {
  if (canSave()) saving.value = { name: "", refused: "" };
}

/** The name typed in the question. */
export function typeName(name: string): void {
  if (saving.value) saving.value = { name, refused: "" };
}

/** The input of a view of the search on screen, named. */
function inputNow(name: string): api.ViewInput {
  const query = queryNow();
  return { name, query, dir: dirNow(query) };
}

/** Saves the view asked for; the tab is it from now on. A name another view has is said under the field. */
export async function save(): Promise<void> {
  const asked = saving.value;
  if (!asked) return;
  try {
    const made = await api.saveView(inputNow(asked.name.trim()));
    saving.value = null;
    filtering.filter.value = { ...filtering.filter.value, savedView: made.id };
  } catch (err) {
    saving.value = { ...asked, refused: errorText(api.toApiError(err)) };
  } finally {
    void load();
  }
}

/** Runs a call that changes the views; a refusal shows as the window's problem. */
async function change(call: () => Promise<unknown>): Promise<void> {
  await problem.attempt(call);
  await load();
}

/** "Save changes": the open view keeps the search on screen. */
export async function saveChanges(): Promise<void> {
  const view = shown();
  if (view) await change(() => api.updateView(view.id, inputNow(view.name)));
}

/** A view as it is saved again, with another name or another query. */
const inputOf = (view: api.SavedView, name: string, query = view.query): api.ViewInput => ({
  name,
  query,
  dir: query.scope === "library" ? 0 : view.dir,
});

/** Gives the view being renamed another name; an empty one keeps the old. Nothing once its field was closed. */
export async function rename(id: number, name: string): Promise<void> {
  if (renaming.value !== id) return;
  renaming.value = 0;
  const view = list.value.find((v) => v.id === id);
  if (!view || name.trim() === "" || name.trim() === view.name) return;
  await change(() => api.updateView(id, inputOf(view, name.trim())));
}

/** A view whose folder is gone searches the whole library instead, and opens. */
export async function wholeLibrary(id: number): Promise<void> {
  const view = list.value.find((v) => v.id === id);
  if (!view) return;
  const query = { ...view.query, scope: "library" };
  await change(() => api.updateView(id, inputOf(view, view.name, query)));
  await open({ ...view, query, dir: 0, away: "" });
}

/** Moves a view one place up or down. */
export async function moveBy(id: number, by: -1 | 1): Promise<void> {
  const at = list.value.findIndex((v) => v.id === id);
  if (at < 0 || at + by < 0 || at + by >= list.value.length) return;
  await change(() => api.moveView(id, at + by));
}

/** Moves a view to position `to`, by a drag or the keys (board 123). */
export async function moveTo(id: number, to: number): Promise<void> {
  const at = list.value.findIndex((v) => v.id === id);
  if (at < 0 || to < 0 || to >= list.value.length || at === to) return;
  await change(() => api.moveView(id, to));
}

/** Deletes a view, never a file; it does not ask: the toast has Undo. */
export async function remove(id: number): Promise<void> {
  await change(() => api.deleteView(id));
}

// Kept up to date with Go (live.ts).
live("savedviews", { listen, readAgain: () => void load(), onTags: tagsChanged });
