// The browser's folder: which one is open, the list of its files, and the
// ways to another. Components read the signals and call the actions. Every
// way into a folder (the tree, the breadcrumbs, a folder tile, the address
// field, back and forward) ends in `show`, the one place that opens a folder.
//
// The signals hold the active tab (ADR 0022); tabstate.ts keeps a tab's part
// of them while another is shown, and tabs.ts keeps the tabs.
//
// Beside this module, each with its own signals: boot.ts (what is read once
// at the start), problem.ts (the window's errors), rows.ts (the rows of the
// list), sorting.ts and filtering.ts (how the folder is listed; they ask for
// a new list through relisting.ts, which this module answers), viewmode.ts
// (how it is drawn and where it stands), shellcalls.ts (what Windows is asked
// to do with a file). treeState.ts holds the folder tree, actions.ts what is
// done with the selection. Any module of src/ may call Go, through ./api; a
// view calls none.

import { parentPath, samePath } from "./folderpath";
import { batch, computed, signal } from "@preact/signals";
import * as api from "./api";
import * as boot from "./boot";
import { roots, startDir } from "./boot";
import * as flt from "./filter";
import { changeFilter, filter } from "./filtering";
import * as hist from "./history";
import * as ord from "./order";
import { failure, problem } from "./problem";
import { listedBy } from "./relisting";
import * as rows from "./rows";
import * as scope from "./scope";
import * as sel from "./selection";
import * as sorting from "./sorting";
import { order, type Sorted } from "./sorting";
import * as tree from "./treeState";
import * as viewmode from "./viewmode";
import * as walking from "./walking";
import { WAIT_SLOW_MS } from "./ui/wait";
import { live } from "./live";

/** One stop in the history: a folder, and how far down it was scrolled when it was left. */
export interface Visit {
  dir: number;
  top: number;
}

/** A filter and an order a folder is opened with, in place of its own. */
export interface Shown {
  filter: flt.Filter;
  /** The keys; none for the folder's own order. */
  order: readonly api.SortBy[];
}

/** How a folder comes on screen, which decides what the history and the scroll position do. */
type Arrival = "visit" | "back" | "forward" | "sorted" | "refreshed";
type Opener = () => Promise<api.Location> | api.Stoppable<api.Location>;

/** One ask for a folder: how to open it, and how it arrives. A tab keeps the one under way and the one that failed. */
export interface Request {
  open: Opener;
  arrival: Arrival;
  /** What the folder is shown with in place of its own filter and order: a saved view (board 40). */
  with?: Shown;
  /** Whether a long listing is of the folder asked for, so its files may be shown as they are found. */
  wants?: (status: api.ListingStatus) => boolean;
  /** Back or forward past folders hidden since: how many steps, 1 without it. */
  steps?: number;
}

/** The open folder; null until the first one has been read. */
export const location = signal<api.Location | null>(null);
/** Every file of the open folder, in order. Rows come as they scroll into view. */
export const ids = signal<number[]>([]);
/**
 * The date each file is grouped by (board 30), in the order of `ids`, place for place: its date under the
 * first key when that is a date; empty otherwise. Whatever sets `ids` sets it in the same batch.
 */
export const times = signal<readonly number[]>([]);
/** What the list on screen searched for (ADR 0045): Go's answer, the text sent, and the listing, to count it over the library. */
export interface Searched {
  search: api.SearchState;
  text: string;
  dir: number;
  listing: api.Listing | null;
  /** With a sentence: how well each file found fits it, 0 to 1, by ID (board 73); empty otherwise. */
  fit: ReadonlyMap<number, number>;
  /** With a sentence: each source that found a file, with its own estimate, by ID (board 86); empty otherwise. */
  fitBy: ReadonlyMap<number, readonly api.SourceFit[]>;
}
/** What the list on screen searched for; nothing while no search is typed. */
export const searched = signal<Searched>({
  search: api.notSearched,
  text: "",
  dir: 0,
  listing: null,
  fit: new Map(),
  fitBy: new Map(),
});

/** Counts the asks to put the cursor into the address field (Ctrl+L). */
export const addressFocus = signal(0);
export const busy = signal(false);
/** A folder is being read and it is taking long enough to say so. */
export const loading = signal(false);
/** How many files the folder being read has so far, while a long listing of it is written; null otherwise. */
export const listed = signal<number | null>(null);
/** The files a long first listing found so far are on screen while it goes on (board 8). */
export const filling = signal(false);
export const history = signal<hist.History<Visit>>(hist.empty());
/** The tab shows the files of the open folder with everything below it, where that is offered. */
export const expanded = signal(false);
/** What is selected in the open folder, as positions among its entries (entries.ts). */
export const selection = signal<sel.Selection>(sel.none);
/** A read slower than this shows the loading state; a faster one would only flicker: the wait-slow token (board 110). */
export const SLOW_MS = WAIT_SLOW_MS;
/** The reasons that mean "this folder cannot be shown", as opposed to something else going wrong. */
const FOLDER_REASONS: readonly string[] = [
  "folder_missing",
  "folder_unreadable",
  "read_failed",
  "folder_unknown",
  api.NSFW_HIDDEN,
];

let opening = 0; // a newer open makes the answer of an older one unwanted
let current: Opener | null = null; // opens the folder on screen again
let pending: Request | null = null; // the open still under way, if any
let failed: Request | null = null; // the open behind `failure`, to try again
let stopRead: (() => void) | null = null; // stops the read of the open under way, when it can be stopped
let walked: number | null = null; // the folder whose walk this visit asked for
let relisted = 0; // when the list last followed a walk, in ms
let peeked = 0; // when the list last followed a long first listing, in ms
let partly = 0; // the open (its number) whose folder is on screen, first from what its listing found so far
let slow: ReturnType<typeof setTimeout> | undefined;
let typing: ReturnType<typeof setTimeout> | undefined; // the list waiting for the typing to stop

/**
 * The expanded view is offered on every folder. A library folder's folders
 * below are stored by its own walk; one outside the library is walked when
 * the view is shown (walking.ts).
 */
export const canExpand = (loc: api.Location | null): boolean => loc !== null;

/** The list follows a walk at most this often while it runs. */
export const WALK_RELIST_MS = 1000;
/** The list follows a long first listing at most this often while it runs. */
export const LISTING_RELIST_MS = 500;

/** The folder is listed with everything below it. */
const expands = (loc: api.Location | null): boolean => expanded.value && canExpand(loc);

/** How the open folder stands for the scope of a search: in the library or not, expanded or not. */
const placeOf = (loc: api.Location | null, expanded = expands(loc)): scope.Place => ({
  inLibrary: Boolean(loc?.dir.library && !loc.dir.excluded),
  expanded,
});

/** The files listed are library files: the open folder is in the library and not excluded, or a site or a batch lists files from across the library. */
export const listsLibraryFiles = (): boolean => placeOf(location.value).inLibrary || flt.acrossLibrary(filter.value);

/** The subfolders the name filter leaves; the files are filtered by the query. The expanded view has none: their files are in the list; nor has a site or a batch, whose files come from across the library, nor a search below the folder or across the library. */
const shownDirs = computed<readonly api.DirNode[]>(() =>
  expands(location.value) ||
  flt.acrossLibrary(filter.value) ||
  flt.listsCollection(filter.value) ||
  !scope.listsOwnFolders(filter.value, placeOf(location.value))
    ? []
    : flt.byName(location.value?.dirs ?? [], filter.value.text),
);

/** The open folder is shown with everything below it. */
export const isExpanded = (): boolean => expands(location.value);

/** The subfolders of the open folder that the filter shows. */
export const dirs = (): readonly api.DirNode[] => shownDirs.value;

/** Where files stand among the entries of the open folder, its subfolders counted first (entries.ts): what the selection holds. A file the folder does not show has no place. */
export function placesOf(files: readonly number[]): number[] {
  const folders = dirs().length;
  return files.flatMap((id) => {
    const at = ids.value.indexOf(id);
    return at < 0 ? [] : [folders + at];
  });
}

/** Where a file stands among the entries of the open folder; -1 when the folder does not show it. */
export const placeOfFile = (file: number): number => placesOf([file])[0] ?? -1;

/** Selects a file of the open folder alone, the cursor on it; nothing when the folder does not show it. */
export function selectFile(file: number): void {
  const at = placeOfFile(file);
  if (at >= 0) selection.value = sel.only(at);
}

/** Sorting, filtering and refreshing stay in the folder. Anything else leaves it, and the name typed for it. */
const stays = (arrival: Arrival): boolean => arrival === "sorted" || arrival === "refreshed";

/** The query of a folder: the filter's search in its syntax, with its scope and "Best match" while it searches. */
const listing = (
  f: flt.Filter,
  by: readonly api.SortBy[],
  loc: api.Location | null,
  expanded = expands(loc),
): api.Listing => ({
  order: ord.listedOrder(by, f.bestMatch && flt.searching(f), f.yourOrder && flt.listsCollection(f)),
  text: flt.searchText(f),
  kinds: flt.kindsOf(f.kind),
  ...flt.tagsSent(f),
  recursive: expanded,
  site: f.site,
  batch: f.batch,
  scope: scope.scopeSent(f, placeOf(loc, expanded)),
  collection: f.collection,
});

/** The listing of the open folder with the filter as it is: what the sidebar counts tags over. */
export const currentListing = (): api.Listing => listing(filter.value, order.value, location.value);

/** A list of files with what it was asked as. */
interface Listed extends api.FileList {
  dir: number;
  listing: api.Listing;
}

/** Lists a folder's files as the filter and the order ask; `expanded` false lists the folder alone. */
async function listFiles(
  loc: api.Location,
  f: flt.Filter,
  by: readonly api.SortBy[],
  expanded = expands(loc),
): Promise<Listed> {
  const asked = listing(f, by, loc, expanded);
  const list = await api.filesIn(loc.dir.id, asked);
  return { ...list, dir: loc.dir.id, listing: asked };
}

/** Keeps what the list on screen searched for; "Best match" stays picked only while words or a sentence are searched. */
function keepSearched(list: Listed): void {
  const fit = new Map(list.fit.map((v, i): [number, number] => [list.ids[i] ?? 0, v]));
  const fitBy = new Map(list.fitBy.map((by, i): [number, readonly api.SourceFit[]] => [list.ids[i] ?? 0, by]));
  searched.value = { search: list.search, text: list.listing.text, dir: list.dir, listing: list.listing, fit, fitBy };
  const f = filter.value;
  if (f.bestMatch && !ord.keepsBestMatch(f.bestMatch, ord.ranked(list.search)))
    filter.value = { ...f, bestMatch: false };
}

/**
 * Starts the browser: it listens for the long listings and the walks, and
 * reads what the app reads once (boot.ts). Once that is there, `first` opens
 * what is shown first: by default the start folder. Returns the boot
 * information once Boot has answered, null when it failed.
 */
export function start(first: (info: api.BootInfo | null) => void = () => openStart()): Promise<api.BootInfo | null> {
  api.onListing(listingFound);
  walking.listen(walkFound);
  return boot.start(first);
}

/** Opens the start folder, unless a folder is open or opening. */
export function openStart(): void {
  const first = startDir();
  if (first && !location.value && !pending) void openDir(first.id);
}

/**
 * Shows why opening a folder failed: in place of the folder when it is why the folder cannot be shown, else as the
 * window's problem. Only for opening a folder; any other failure goes through complain, so a reason that names a
 * folder elsewhere never replaces the folder open in the tab.
 */
function reportOpen(err: unknown): void {
  const e = api.toApiError(err);
  if (e.reason !== undefined && FOLDER_REASONS.includes(e.reason)) failure.value = e;
  else problem.value = e;
}

/** The history after arriving, and where the list starts. */
function arrive(dir: number, { arrival, steps = 1 }: Pick<Request, "arrival" | "steps">): void {
  const left = hist.amend(history.value, (visit) => ({ ...visit, top: viewmode.scrolledTo() }));
  if (arrival === "back" || arrival === "forward") history.value = hist.step(left, arrival === "back" ? -steps : steps);
  else if (arrival === "visit" && hist.current(left)?.dir !== dir) history.value = hist.visit(left, { dir, top: 0 });
  else history.value = left;
  viewmode.startAt(arrival === "sorted" ? 0 : (hist.current(history.value)?.top ?? 0));
}

/** Replaces the list and drops everything held for the old one: its rows and its selection. */
function replace(
  loc: api.Location,
  list: Listed,
  request: Pick<Request, "arrival" | "steps">,
  sorted: Sorted,
  kept: flt.Filter,
): void {
  const { arrival } = request;
  if (!stays(arrival)) filter.value = kept;
  keepSearched(list);
  rows.forget();
  batch(() => {
    arrive(loc.dir.id, request);
    location.value = loc;
    ids.value = list.ids;
    times.value = list.times;
    sorting.put(sorted);
    selection.value = sel.none;
    viewmode.enter(loc.dir.id);
    failure.value = null;
    rows.listReplaced();
  });
  tree.opened(loc, new Set(roots().map((d) => d.id)));
  followWalk(arrival !== "sorted");
  leaveSourceOutsideLibrary(loc);
}

/** A site or a batch filters only while the open folder is in the library (ADR 0043): one that is no longer, or is excluded, loses them, and is listed again. */
function leaveSourceOutsideLibrary(loc: api.Location): void {
  if (!flt.acrossLibrary(filter.value) || (loc.dir.library && !loc.dir.excluded)) return;
  filter.value = flt.withoutSource(filter.value);
  relist();
}

/**
 * Walks the open folder when its expanded view is shown and it is outside
 * the library, and stops the walk of a folder no longer shown. A visit asks
 * once (`fresh`); sorting and filtering in it do not walk it again.
 */
function followWalk(fresh: boolean): void {
  const loc = location.value;
  const target = loc && expands(loc) && !loc.dir.library && !loc.dir.unreachable ? loc.dir.id : null;
  if (!fresh && target === walked) return;
  walked = target;
  walking.follow(target);
}

/** A walk found more: the open folder's list follows it, now and then while it runs and once at its end. */
function walkFound(dir: number, done: boolean): void {
  if (location.value?.dir.id !== dir || !isExpanded()) return;
  const now = Date.now();
  if (!done && now - relisted < WALK_RELIST_MS) return;
  relisted = now;
  void readAgain(false);
}

/** A long listing wrote more: the count follows it, and the list now and then when it is of the folder asked for. */
function listingFound(status: api.ListingStatus): void {
  if (!pending) return;
  listed.value = status.files;
  if (status.dir === 0 || !pending.wants?.(status)) return;
  const now = Date.now();
  if (now - peeked < LISTING_RELIST_MS) return;
  peeked = now;
  void showSoFar(status.dir);
}

/** Shows the files a long first listing has written so far, while it goes on. The first time, as a visit; then keeping what can be kept. */
async function showSoFar(dir: number): Promise<void> {
  const mine = opening;
  const request = pending;
  if (!request) return;
  try {
    const loc = await api.stored(dir);
    const first = partly !== mine;
    const staying = !first || stays(request.arrival);
    const kept = staying ? filter.value : (request.with?.filter ?? flt.forAnotherFolder(loc.shows));
    const sorted = sortedFor(loc, staying, request.with);
    const list = await listFiles(loc, kept, sorted.order, false);
    if (mine !== opening || !pending) return;
    partly = mine; // before the list is put on screen, which may ask for it again (leaveSourceOutsideLibrary)
    if (first) replace(loc, list, { arrival: staying ? request.arrival : "visit" }, sorted, kept);
    else carryOver(loc, list);
    current = () => api.openDir(dir);
    clearTimeout(slow);
    batch(() => {
      loading.value = false;
      filling.value = true;
    });
  } catch {
    // Nothing to say: the end of the listing shows the folder.
  }
}

function begin(request: Request): void {
  pending = request;
  clearTimeout(typing);
  busy.value = true;
  problem.value = null;
  clearTimeout(slow);
  slow = setTimeout(() => (loading.value = true), SLOW_MS);
}

function end(): void {
  pending = null;
  stopRead = null;
  clearTimeout(slow);
  batch(() => {
    busy.value = false;
    loading.value = false;
    listed.value = null;
    filling.value = false;
  });
}

/** Stops reading the folder asked for (board 8, "Stop"): the folder on screen stays, with what was read of the other kept for next time. */
export function stopReading(): void {
  if (!pending) return;
  stopRead?.();
  opening++;
  end();
}

/** The order a folder is listed in: the one on screen while it stays, the one it is shown with, else its own. */
function sortedFor(loc: api.Location, keep: boolean, shown: Shown | undefined): Sorted {
  if (keep) return sorting.shown();
  const own = sorting.arriving(loc);
  return shown && shown.order.length > 0 ? { order: shown.order, own: own.own } : own;
}

/**
 * Opens a folder and lists its files. Every navigation goes through here. Resolves to whether the folder came on
 * screen: false when it could not be shown, or when another tab or folder was asked for meanwhile, so what the caller
 * does next to the folder it opened must not be done to the one shown.
 */
async function show(request: Request): Promise<boolean> {
  const mine = ++opening;
  begin(request);
  try {
    const asked = request.open();
    stopRead = "cancel" in asked ? () => asked.cancel() : null;
    const loc = await asked;
    const early = partly === mine; // on screen already, from what its listing found so far
    const keep = stays(request.arrival) || early;
    const kept: flt.Filter = keep ? filter.value : (request.with?.filter ?? flt.forAnotherFolder(loc.shows));
    const sorted = sortedFor(loc, keep, request.with);
    const list = await listFiles(loc, kept, sorted.order);
    if (mine !== opening) return false;
    current = () => api.openDir(loc.dir.id);
    partly = mine; // on screen from here on: asked for again, it stays
    if (early) carryOver(loc, list);
    else replace(loc, list, request, sorted, kept);
    return true;
  } catch (err) {
    if (mine !== opening || passed(request, err)) return false;
    failed = request;
    reportOpen(err);
    return false;
  } finally {
    if (mine === opening) end();
  }
}

/** Back or forward came to a folder hidden now (NSFW): the one past it is opened instead, and with none the folder open stays. Whether that was why it failed. */
function passed({ arrival, steps = 1 }: Request, err: unknown): boolean {
  if ((arrival !== "back" && arrival !== "forward") || api.toApiError(err).reason !== api.NSFW_HIDDEN) return false;
  travel(arrival, steps + 1);
  return true;
}

/** A listing is of the folder at this path. */
const listingAt =
  (path: string) =>
  (status: api.ListingStatus): boolean =>
    samePath(status.path, path.trim());

export const openPath = (path: string): Promise<boolean> =>
  show({ open: () => api.openPath(path.trim()), arrival: "visit", wants: listingAt(path) });

/** The folder above a path; the same path at the top of a drive. */
export { parentPath };

/** Opens a path, or the nearest folder above it that is still there. */
async function nearest(path: string): Promise<api.Location> {
  for (let at = path; ;) {
    try {
      return await api.openPath(at);
    } catch (err) {
      const up = parentPath(at);
      if (api.toApiError(err).reason !== "folder_missing" || up === at) throw err;
      at = up;
    }
  }
}

/** Opens a folder kept from an earlier run; if it is gone, the nearest one above it (ADR 0022). */
export const openNearest = (path: string): Promise<boolean> =>
  show({ open: () => nearest(path), arrival: "visit", wants: listingAt(path) });
export const openDir = (dir: number): Promise<boolean> =>
  show({ open: () => api.openDir(dir), arrival: "visit", wants: (status) => status.dir === dir });

/** Opens a folder with a filter and an order of its own: a saved view (board 40). */
export const openDirWith = (dir: number, shown: Shown): Promise<boolean> =>
  show({ open: () => api.openDir(dir), arrival: "visit", wants: (status) => status.dir === dir, with: shown });

function travel(arrival: "back" | "forward", steps = 1): void {
  const to = hist.peek(history.value, arrival === "back" ? -steps : steps);
  if (to) void show({ open: () => api.openDir(to.dir), arrival, steps });
}

export const goBack = (): void => travel("back");
export const goForward = (): void => travel("forward");

export function goUp(): void {
  const parent = location.value?.dir.parent;
  if (parent) void openDir(parent);
}

/** Asks again for the folder that could not be shown. */
export function retry(): void {
  if (failed) void show(failed);
}

/** Reads the open folder again and keeps the place in it. */
export function refresh(): void {
  if (current) void show({ open: current, arrival: "refreshed" });
}

/**
 * Something in these folders changed on disk. The open folder is read
 * again when it is one of them, and the tree's lists of their subfolders.
 */
export function changedOnDisk(dirIds: readonly number[]): void {
  const changed = new Set(dirIds);
  const open = location.value?.dir.id;
  if (open !== undefined && changed.has(open)) void readAgain();
  for (const id of changed) if (tree.children.value.has(id)) tree.load(id);
}

/**
 * What is shown changed (the switch for hidden files): the tree's lists of
 * subfolders and the open folder are read again.
 */
export function reloadShown(): void {
  for (const id of tree.children.value.keys()) tree.load(id);
  void readAgain();
}

/** Too much changed on disk to name it: the open folder is read again. */
export function reloadAfterDisk(): void {
  void readAgain();
}

/**
 * Reads the open folder again after a change on disk, or only its list from
 * the library when not `fromDisk`. The place in it, the filter and the
 * selection of what is still there stay, and nothing shows as loading. A
 * navigation under way, or one that starts meanwhile, wins.
 */
async function readAgain(fromDisk = true): Promise<void> {
  const loc = location.value;
  if (!loc || pending) return;
  const mine = ++opening;
  try {
    const next = fromDisk ? await api.openDir(loc.dir.id) : loc;
    const list = await listFiles(next, filter.value, order.value);
    if (mine === opening && !pending) carryOver(next, list);
  } catch {
    // Nothing to say: the next change, or the next visit, reads it again.
  }
}

/** The key an entry has in every list of its folder; the selection follows it. */
function entryKey(dirIds: readonly number[], files: readonly number[], index: number): string | undefined {
  const dir = dirIds[index];
  if (dir !== undefined) return `d${dir}`;
  const file = files[index - dirIds.length];
  return file === undefined ? undefined : `f${file}`;
}

/** Whether a selection holds nothing: no entry picked, nor an anchor or a cursor to follow. */
const empty = (s: sel.Selection): boolean => s.ranges.length === 0 && s.anchor < 0 && s.cursor < 0;

/** The selection carried from the entries as they were to the folder as it is now; one that holds nothing stays so without a look at the entries. */
function carriedTo(
  before: sel.Selection,
  oldDirs: readonly number[],
  oldFiles: readonly number[],
  list: readonly number[],
): sel.Selection {
  if (empty(before)) return { ranges: [], anchor: -1, cursor: -1 }; // what sel.carried makes of it
  const newDirs = dirs().map((d) => d.id);
  const at = new Map<string, number>();
  for (let i = 0; i < newDirs.length + list.length; i++) at.set(entryKey(newDirs, list, i) ?? "", i);
  return sel.carried(before, (i) => entryKey(oldDirs, oldFiles, i), at);
}

/** Puts the folder as it is now in place of the one shown, keeping what can be kept. */
function carryOver(next: api.Location, listed: Listed): void {
  keepSearched(listed);
  const list = listed.ids;
  const oldDirs = dirs().map((d) => d.id);
  const oldFiles = ids.value;
  const before = selection.value;
  rows.keepOnly(new Set(list)); // rows of files that left go
  viewmode.follow(next.dir.id);
  batch(() => {
    location.value = next;
    ids.value = list;
    times.value = listed.times;
    selection.value = carriedTo(before, oldDirs, oldFiles, list);
  });
  tree.opened(next, new Set(roots().map((d) => d.id)));
  leaveSourceOutsideLibrary(next);
}

/**
 * The open under way, to ask for again with the filter and the order now chosen; null with none. Once its folder is on
 * screen from what its listing found so far, it stays there: the filter typed in it is the folder's.
 */
function underWay(): Request | null {
  if (!pending || partly !== opening) return pending;
  const { with: _shown, ...asked } = pending; // on screen already
  return { ...asked, arrival: "sorted" };
}

/** Lists the open folder again in the order now chosen. A navigation under way wins: sorting must not take the user back. */
function resort(): void {
  const again: Request | null = underWay() ?? (current ? { open: current, arrival: "sorted" } : null);
  if (again) void show(again);
}

/**
 * Lists the open folder again, from the top, without reading it from the
 * disk. A navigation under way wins, as with the sort.
 */
function relist(): void {
  const loc = location.value;
  const again: Request | null = underWay() ?? (loc ? { open: () => Promise.resolve(loc), arrival: "sorted" } : null);
  if (again) void show(again);
}

/** Lists it again once the typing has stopped this long; a navigation that starts first lets the wait go. */
function relistAfter(ms: number): void {
  clearTimeout(typing);
  typing = setTimeout(relist, ms);
}

/** Lists it again now; a list waiting for the typing is let go. */
function relistNow(): void {
  clearTimeout(typing);
  relist();
}

listedBy({ dir: () => location.value?.dir.id, relist: relistNow, relistAfter, resort });

/** Lists a collection in place of the open folder's files: in "Your order", or the order last picked in it. */
export function showCollection(collection: number): void {
  let yours = true;
  batch(() => {
    yours = sorting.enterCollection(collection).yourOrder;
    selection.value = sel.none;
    viewmode.startTop.value = 0;
  });
  changeFilter(flt.ofCollection(filter.value, collection, yours));
}

/** Lists the open folder alone, or with everything below it; the tab keeps the choice as it goes to other folders. */
export function setExpanded(on: boolean): void {
  if (expanded.value === on) return;
  expanded.value = on;
  relist();
}

/** Puts the cursor into the address field, its text selected. */
export function focusAddress(): void {
  addressFocus.value++;
}

/**
 * A folder was renamed: the folder it is in is read again, and the open
 * folder when the renamed one is it or lies above it, so its path is new.
 */
export function renamedDir(d: api.DirNode): Promise<void> {
  const loc = location.value;
  const above = loc?.crumbs?.some((c) => c.id === d.id) ?? false;
  if (tree.children.value.has(d.parent)) tree.load(d.parent);
  return loc && (loc.dir.id === d.parent || above) ? readAgain() : Promise.resolve();
}

/** Lists the open folder again from the library, keeping the place in it: after the sites or batches changed, for a view across the library. */
export const relistShown = (): Promise<void> => readAgain(false);

/** Reads the open folder again now, as after a change on disk: a new folder shows. */
export const readOpenAgain = (): Promise<void> => readAgain();

/** Files left the open folder: they go from its list, and the selection with them. Files of another folder change nothing. */
export function removed(gone: readonly number[]): void {
  const out = new Set(gone);
  const was = ids.value;
  const kept = was.filter((id) => !out.has(id));
  if (kept.length === was.length) return;
  batch(() => {
    ids.value = kept;
    times.value = times.value.filter((_, i) => !out.has(was[i] ?? -1)); // place for place with the ids
    selection.value = sel.none;
  });
}

// ---- tabs ----

/** The folder's part of a tab's state, kept while another tab is shown (tabstate.ts). */
export interface Place {
  location: api.Location | null;
  ids: number[];
  /** Place for place with `ids`. */
  times: readonly number[];
  /** The tab shows folders with everything below them. */
  expanded: boolean;
  history: hist.History<Visit>;
  selection: sel.Selection;
  failed: Request | null;
  /** The open that was under way when the tab was left; it runs again when the tab comes back. */
  resume: Request | null;
}

/** The place of a new tab: nothing open yet. */
export const nowhere = (): Place => ({
  location: null,
  ids: [],
  times: [],
  expanded: false,
  history: hist.empty(),
  selection: sel.none,
  failed: null,
  resume: null,
});

/** The active tab's place, as it is now. */
export function leave(): Place {
  return {
    location: location.value,
    ids: ids.value,
    times: times.value,
    expanded: expanded.value,
    history: hist.amend(history.value, (visit) => ({ ...visit, top: viewmode.scrolledTo() })),
    selection: selection.value,
    failed,
    resume: pending,
  };
}

/** The tab on screen is left: an answer for it is not wanted any more, nor a list waiting for the typing. */
export function halt(): void {
  opening++;
  end();
  clearTimeout(typing);
}

/** Puts a tab's place on screen; with the other signals of the tab, in their batch. */
export function comeBack(p: Place): void {
  location.value = p.location;
  ids.value = p.ids;
  times.value = p.times;
  expanded.value = p.expanded;
  history.value = p.history;
  selection.value = p.selection;
}

/** After a tab's state is back: its open runs again, or its folder is read again. */
export function resume(p: Place): void {
  failed = p.failed;
  const loc = p.location;
  current = loc ? () => api.openDir(loc.dir.id) : null;
  if (p.resume) {
    void show(p.resume);
    return;
  }
  if (loc) {
    tree.opened(loc, new Set(roots().map((d) => d.id)));
    void readAgain();
  }
  followWalk(true);
}

/** Files are hidden this moment: they and the marked folders go from the list before the folder is read again. */
function hide(gone: (row: Pick<api.FileRow, "id" | "nsfw">) => boolean, all: boolean): void {
  removed(ids.value.filter((id) => gone({ id, nsfw: rows.row(id)?.nsfw ?? "" })));
  const loc = location.value;
  if (loc && all) location.value = { ...loc, dirs: (loc.dirs ?? []).filter((d) => d.nsfwBy === null) };
}

/** What is marked NSFW, or whether it is shown, changed: a folder refused for it is asked for again. */
function marksChanged(): void {
  if (failure.value?.reason === api.NSFW_HIDDEN) retry();
}

// Kept up to date with Go (live.ts).
live("state", { readAgain: reloadShown, onHiding: hide, onNsfw: marksChanged });
