// What the browser holds, and the actions that change it. Components read
// the signals and call the actions. Every way into a folder (the tree, the
// breadcrumbs, a folder tile, the address field, back and forward) ends in
// `show`, the one place that opens a folder.
//
// The signals hold the active tab (ADR 0022). A tab that is left keeps its
// part of them as a TabState (`save`), and gets it back when it is shown
// again (`load`), read again from the disk; tabs.ts keeps the tabs.
//
// Beside this module: treeState.ts holds the folder tree, actions.ts what is
// done with the selection, viewer.ts the viewer, settings.ts the settings and
// deleting.ts the question before a delete. Only these call the API.

import { applyTheme, asTheme } from "./theme";
import { batch, computed, signal } from "@preact/signals";
import * as api from "./api";
import * as flt from "./filter";
import * as hist from "./history";
import * as ord from "./order";
import { forgetFailedPictures, mayYetAnimate, picturesReady } from "./picture";
import * as scope from "./scope";
import * as sel from "./selection";
import * as tree from "./treeState";
import * as walking from "./walking";
import { WAIT_SLOW_MS } from "./ui/wait";

export type ViewMode = "grid" | "cards" | "list" | "details";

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

interface Request {
  open: Opener;
  arrival: Arrival;
  /** What the folder is shown with in place of its own filter and order: a saved view (board 40). */
  with?: Shown;
  /** Whether a long listing is of the folder asked for, so its files may be shown as they are found. */
  wants?: (status: api.ListingStatus) => boolean;
}

export const info = signal<api.BootInfo | null>(null);
export const worker = signal<api.WorkerState | null>(null);
export const places = signal<api.Roots | null>(null);

/** The open folder; null until the first one has been read. */
export const location = signal<api.Location | null>(null);
/** Every file of the open folder, in order. Rows come as they scroll into view. */
export const ids = signal<number[]>([]);
/** The date each file is grouped by (board 30), by ID: its date under the first key when that is a date; empty otherwise. */
export const times = signal<ReadonlyMap<number, number>>(new Map());
/** Goes up whenever the list is replaced, even by an equal one: the rows held for the old one are gone. */
export const generation = signal(0);
/** Goes up whenever rows arrive, so the list draws again. */
export const rowsVersion = signal(0);
/** The keys the open folder is listed in, each with its direction (ADR 0035). */
export const order = signal<readonly api.SortBy[]>(ord.fallback);
/** The open folder has an order of its own; otherwise it follows the default order. */
export const ownOrder = signal(false);
/** What the open folder is narrowed to. The text is for that folder alone; the kind stays. */
export const filter = signal<flt.Filter>(flt.none);
/** Goes up when the keys ask for the name filter, so its field takes them. */
export const filterFocus = signal(0);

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
/** The last error. The view turns it into text, so the text follows the language. */
export const problem = signal<api.ApiError | null>(null);
/** The folder asked for could not be shown: it is gone or cannot be read. Drawn in place of its files. */
export const failure = signal<api.ApiError | null>(null);
export const history = signal<hist.History<Visit>>(hist.empty());
/** How the open folder is drawn. Each folder keeps its own for the session. */
export const view = signal<ViewMode>("grid");
/** The tab shows the files of the open folder with everything below it, where that is offered. */
export const expanded = signal(false);
/** What is selected in the open folder, as positions among its entries (entries.ts). */
export const selection = signal<sel.Selection>(sel.none);
/** Where the list on screen starts, in px from its top: 0, or where it was left when coming back. */
export const startTop = signal(0);

/** A read slower than this shows the loading state; a faster one would only flicker: the wait-slow token (board 110). */
export const SLOW_MS = WAIT_SLOW_MS;
/** The list follows the typed name this long after the last key. */
export const FILTER_MS = 200;

/** The reasons that mean "this folder cannot be shown", as opposed to something else going wrong. */
const FOLDER_REASONS: readonly string[] = ["folder_missing", "folder_unreadable", "read_failed", "folder_unknown"];

/** The rows fetched, least recently wanted first; past ROWS_KEPT the oldest go, and come again when wanted. */
const rowCache = new Map<number, api.FileRow>();
// The rows held before a change on disk: shown until each is fetched again, so nothing blinks.
let staleRows = new Map<number, api.FileRow>();
const asked = new Set<number>();
/** How many rows are held at most: many screens of a big folder, far fewer than its files. */
export const ROWS_KEPT = 5000;
const views = new Map<number, ViewMode>(); // the view each folder was last given
let lastView: ViewMode = "grid"; // a folder never seen takes the view chosen last
let scrollTop = 0; // of the list on screen, as the grid reports it
let opening = 0; // a newer open makes the answer of an older one unwanted
let current: Opener | null = null; // opens the folder on screen again
let pending: Request | null = null; // the open still under way, if any
let failed: Request | null = null; // the open behind `failure`, to try again
let stopRead: (() => void) | null = null; // stops the read of the open under way, when it can be stopped
let walked: number | null = null; // the folder whose walk this visit asked for
let relisted = 0; // when the list last followed a walk, in ms
let peeked = 0; // when the list last followed a long first listing, in ms
let partly = 0; // the open (its number) whose folder is on screen from what its listing found so far
let slow: ReturnType<typeof setTimeout> | undefined;
let typing: ReturnType<typeof setTimeout> | undefined;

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

/**
 * The row of a file, once it is here. Reading it subscribes to the arrival
 * of rows: a component that reads a signal is drawn again only for its own
 * signals and props, so one waiting for its row must listen for it itself.
 */
export function row(id: number): api.FileRow | undefined {
  void rowsVersion.value;
  return rowCache.get(id) ?? staleRows.get(id);
}

/** The subfolders of the open folder that the filter shows. */
export const dirs = (): readonly api.DirNode[] => shownDirs.value;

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

/** "Your order" orders the list: a collection is listed in the owner's order. */
export const yourOrder = (): boolean => filter.value.yourOrder && flt.listsCollection(filter.value);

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

/** How a folder is ordered: by its own order, or by the default one. */
interface Sorted {
  order: readonly api.SortBy[];
  own: boolean;
}

/** The order every folder without one of its own follows, as the settings hold it. */
export function defaultOrder(): readonly api.SortBy[] {
  const kept = ord.valid(info.value?.settings?.defaultOrder);
  return kept.length > 0 ? kept : ord.fallback;
}

/** The order a folder arrives in. */
function orderOf(loc: api.Location): Sorted {
  const own = ord.valid(loc.order);
  return own.length > 0 ? { order: own, own: true } : { order: defaultOrder(), own: false };
}

/** The top of the tree: the standard folders, then the drives. */
export function roots(): readonly api.DirNode[] {
  const p = places.value;
  return p ? [...(p.known ?? []), ...(p.drives ?? [])] : [];
}

/**
 * Starts reading. Once the boot information and the top of the tree are
 * there, `first` opens what is shown first: by default the start folder.
 * Returns the boot information once Boot has answered, null when it failed;
 * Go sends events only from Boot on (docs/wails.md).
 */
export function start(first: (boot: api.BootInfo | null) => void = () => openStart()): Promise<api.BootInfo | null> {
  api.onWorkerState((next) => {
    if (!worker.value || next.rev > worker.value.rev) worker.value = next;
  });
  api.onListing(listingFound);
  walking.listen(walkFound);
  const booted = api.boot().then(
    (b) => {
      info.value = b;
      applyTheme(asTheme(b.settings.theme));
      if (!worker.value || b.worker.rev > worker.value.rev) worker.value = b.worker;
      return b;
    },
    (err: unknown) => {
      complain(err);
      return null;
    },
  );
  api
    .roots()
    .then(async (r) => {
      places.value = r;
      first(await booted);
    })
    .catch(complain);
  return booted;
}

/** Reads the top of the tree again, after the library folders changed. */
export async function reloadRoots(): Promise<void> {
  places.value = await api.roots();
}

/** The start folder: the first standard folder (pictures), or the first drive. */
export const startDir = (): api.DirNode | undefined => roots()[0];

/** Opens the start folder, unless a folder is open or opening. */
export function openStart(): void {
  const first = startDir();
  if (first && !location.value && !pending) void openDir(first.id);
}

/** Shows a failure as the window's problem, whatever its reason. */
export function complain(err: unknown): void {
  problem.value = api.toApiError(err);
}

/** Runs a call; a failure shows as the window's problem. Resolves to whether it worked. */
export const attempt = (call: () => Promise<unknown>): Promise<boolean> => api.failInto(problem, call);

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
function arrive(dir: number, arrival: Arrival): void {
  const left = hist.amend(history.value, (visit) => ({ ...visit, top: scrollTop }));
  if (arrival === "back" || arrival === "forward") history.value = hist.step(left, arrival === "back" ? -1 : 1);
  else if (arrival === "visit" && hist.current(left)?.dir !== dir) history.value = hist.visit(left, { dir, top: 0 });
  else history.value = left;
  startTop.value = arrival === "sorted" ? 0 : (hist.current(history.value)?.top ?? 0);
  scrollTop = startTop.value;
}

/**
 * Lets go of the rows held for the list shown, and of what was asked for it.
 * `keep` are rows shown until they are fetched again; the pictures that
 * failed are forgotten with a list of their own.
 */
function dropRows(keep: Map<number, api.FileRow> = new Map(), pictures = true): void {
  staleRows = keep;
  rowCache.clear();
  asked.clear();
  if (pictures) forgetFailedPictures();
}

/** The dates of a listing by ID; empty when it came without them. */
function timesOf(list: api.FileList): Map<number, number> {
  const out = new Map<number, number>();
  list.times.forEach((ms, i) => {
    const id = list.ids[i];
    if (id !== undefined) out.set(id, ms);
  });
  return out;
}

/** Replaces the list and drops everything held for the old one: its rows and its selection. */
function replace(loc: api.Location, list: Listed, arrival: Arrival, sorted: Sorted, kept: flt.Filter): void {
  if (!stays(arrival)) filter.value = kept;
  keepSearched(list);
  dropRows();
  batch(() => {
    arrive(loc.dir.id, arrival);
    location.value = loc;
    ids.value = list.ids;
    times.value = timesOf(list);
    order.value = sorted.order;
    ownOrder.value = sorted.own;
    selection.value = sel.none;
    view.value = views.get(loc.dir.id) ?? lastView;
    failure.value = null;
    generation.value++;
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
  try {
    const loc = await api.stored(dir);
    const first = partly !== mine;
    const kept = first ? flt.forAnotherFolder(loc.shows) : filter.value;
    const sorted = first ? orderOf(loc) : { order: order.value, own: ownOrder.value };
    const list = await listFiles(loc, kept, sorted.order, false);
    if (mine !== opening || !pending) return;
    if (first) replace(loc, list, "visit", sorted, kept);
    else carryOver(loc, list);
    partly = mine;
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
  if (keep) return { order: order.value, own: ownOrder.value };
  const own = orderOf(loc);
  return shown && shown.order.length > 0 ? { order: shown.order, own: own.own } : own;
}

/** Opens a folder and lists its files. Every navigation goes through here. */
async function show(request: Request): Promise<void> {
  const mine = ++opening;
  begin(request);
  try {
    const asked = request.open();
    stopRead = "cancel" in asked ? () => asked.cancel() : null;
    const loc = await asked;
    const early = partly === mine; // on screen already, from what its listing found so far
    const keep = stays(request.arrival) || early;
    const kept: flt.Filter = request.with?.filter ?? (keep ? filter.value : flt.forAnotherFolder(loc.shows));
    const sorted = sortedFor(loc, keep, request.with);
    const list = await listFiles(loc, kept, sorted.order);
    if (mine !== opening) return;
    current = () => api.openDir(loc.dir.id);
    if (early) carryOver(loc, list);
    else replace(loc, list, request.arrival, sorted, kept);
  } catch (err) {
    if (mine !== opening) return;
    failed = request;
    reportOpen(err);
  } finally {
    if (mine === opening) end();
  }
}

/** A listing is of the folder at this path. */
const listingAt =
  (path: string) =>
  (status: api.ListingStatus): boolean =>
    status.path.replace(/\\+$/, "").toLowerCase() === path.trim().replace(/\\+$/, "").toLowerCase();

export const openPath = (path: string): Promise<void> =>
  show({ open: () => api.openPath(path.trim()), arrival: "visit", wants: listingAt(path) });

/** The folder above a path; the same path at the top of a drive. */
export function parentPath(path: string): string {
  const trimmed = path.replace(/\\+$/, "");
  const cut = trimmed.lastIndexOf("\\");
  if (cut < 0) return path;
  const up = trimmed.slice(0, cut);
  return up.endsWith(":") ? `${up}\\` : up;
}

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
export const openNearest = (path: string): Promise<void> =>
  show({ open: () => nearest(path), arrival: "visit", wants: listingAt(path) });
export const openDir = (dir: number): Promise<void> =>
  show({ open: () => api.openDir(dir), arrival: "visit", wants: (status) => status.dir === dir });

/** Opens a folder with a filter and an order of its own: a saved view (board 40). */
export const openDirWith = (dir: number, shown: Shown): Promise<void> =>
  show({ open: () => api.openDir(dir), arrival: "visit", wants: (status) => status.dir === dir, with: shown });

function travel(arrival: "back" | "forward"): void {
  const to = hist.peek(history.value, arrival === "back" ? -1 : 1);
  if (to) void show({ open: () => api.openDir(to.dir), arrival });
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

/** Puts the folder as it is now in place of the one shown, keeping what can be kept. */
function carryOver(next: api.Location, listed: Listed): void {
  keepSearched(listed);
  const list = listed.ids;
  const oldDirs = dirs().map((d) => d.id);
  const oldFiles = ids.value;
  const before = selection.value;
  const still = new Set(list);
  const held = [...staleRows, ...rowCache].filter(([id]) => still.has(id)); // rows of files that left go
  dropRows(new Map(held), false);
  batch(() => {
    location.value = next;
    ids.value = list;
    times.value = timesOf(listed);
    const newDirs = dirs().map((d) => d.id);
    const at = new Map<string, number>();
    for (let i = 0; i < newDirs.length + list.length; i++) at.set(entryKey(newDirs, list, i) ?? "", i);
    selection.value = sel.carried(before, (i) => entryKey(oldDirs, oldFiles, i), at);
  });
  tree.opened(next, new Set(roots().map((d) => d.id)));
  leaveSourceOutsideLibrary(next);
}

/** Lists the open folder again in the order now chosen. A navigation under way wins: sorting must not take the user back. */
function resort(): void {
  const again: Request | null = pending ?? (current ? { open: current, arrival: "sorted" } : null);
  if (again) void show(again);
}

/** The open folder is listed in this order from now on, and it is stored with the folder (ADR 0035). */
export function pickOrder(next: readonly api.SortBy[]): void {
  const dir = location.value?.dir.id;
  const inCollection = flt.listsCollection(filter.value);
  batch(() => {
    order.value = next;
    if (!inCollection) ownOrder.value = true;
    if (filter.value.bestMatch || filter.value.yourOrder)
      filter.value = { ...filter.value, bestMatch: false, yourOrder: false };
  });
  if (inCollection) collectionOrders.set(filter.value.collection, { yourOrder: false, order: next });
  else if (dir !== undefined) api.setOrder(dir, next).catch(complain);
  resort();
}

/** The order last picked in each collection this session: "Your order", or keys (ADR 0046 §2). */
const collectionOrders = new Map<number, { yourOrder: boolean; order: readonly api.SortBy[] }>();

/** "Your order" orders the collection listed again, and is kept for it. */
export function setYourOrder(): void {
  const f = filter.value;
  if (!flt.listsCollection(f) || f.yourOrder) return;
  collectionOrders.set(f.collection, { yourOrder: true, order: order.value });
  changeFilter({ ...f, yourOrder: true, bestMatch: false });
}

/** Lists a collection in place of the open folder's files: in "Your order", or the order last picked in it. */
export function showCollection(collection: number): void {
  const kept = collectionOrders.get(collection);
  batch(() => {
    if (kept && !kept.yourOrder) order.value = kept.order;
    selection.value = sel.none;
    startTop.value = 0;
  });
  changeFilter(flt.ofCollection(filter.value, collection, kept?.yourOrder ?? true));
}

/** A quick key, or a click on a column: that key alone. Choosing the key that is already alone turns it round. */
export const setSort = (key: api.SortKey): void => pickOrder(ord.only(order.value, key));

/** A quick key while "Best match" orders a search: the folder's order again when it is that key alone; else that key alone, as setSort. */
export function quickSort(key: api.SortKey): void {
  if (filter.value.bestMatch && ord.single(order.value)?.key === key) setBestMatch(false);
  else setSort(key);
}

/** Shift and a click on a column: the key goes after the others. */
export const thenSort = (key: api.SortKey): void => pickOrder(ord.after(order.value, key));

/** The open folder gives up its own order and follows the default again. */
export function useDefaultOrder(): void {
  const dir = location.value?.dir.id;
  batch(() => {
    order.value = defaultOrder();
    ownOrder.value = false;
  });
  if (dir !== undefined) api.setOrder(dir, []).catch(complain);
  resort();
}

/** The default order changed: the open folder follows it unless it has its own. */
export function followDefault(): void {
  if (ownOrder.value || ord.same(order.value, defaultOrder())) return;
  order.value = defaultOrder();
  resort();
}

/**
 * Lists the open folder again, from the top, without reading it from the
 * disk. A navigation under way wins, as with the sort.
 */
function relist(): void {
  const loc = location.value;
  const again: Request | null = pending ?? (loc ? { open: () => Promise.resolve(loc), arrival: "sorted" } : null);
  if (again) void show(again);
}

/** The typed part of a name. The folders follow at once, the files a moment after the last key. */
export function setFilterText(text: string): void {
  filter.value = { ...filter.value, text };
  clearTimeout(typing);
  typing = setTimeout(relist, text === "" ? 0 : FILTER_MS);
}

/** The search field changed (ADR 0045): its text, its chips, its scope or "Best match". With `typed` the files follow a moment after the last key. */
export function changeFilter(next: flt.Filter, typed = false): void {
  filter.value = next;
  clearTimeout(typing);
  if (typed) typing = setTimeout(relist, flt.searching(next) ? FILTER_MS : 0);
  else relist();
}

/** Where the search looks, as the strip chooses it; it lists again only when it changes what is searched. */
export function setScope(choice: scope.Scope): void {
  if (filter.value.scope === choice) return;
  changeFilter(scope.withScope(filter.value, choice));
}

/** Orders the search by best match, or by the folder's order again; never stored with the folder. */
export function setBestMatch(on: boolean): void {
  if (filter.value.bestMatch === on) return;
  changeFilter({ ...filter.value, bestMatch: on });
}

/** Shows one kind of file, or every kind, and stores the choice with the folder (ADR 0020). */
export function setFilterKind(kind: flt.KindFilter): void {
  filter.value = { ...filter.value, kind };
  relist();
  const dir = location.value?.dir.id;
  if (dir !== undefined) api.setShows(dir, flt.showsOf(kind)).catch(complain);
}

/** Shows only the files with this tag, as well as those of the filter already; or takes the tag out of it. With suggested, files with the tag suggested or Not sure come in too (board 53). */
export function toggleTagFilter(tag: number, suggested = false): void {
  filter.value = flt.toggleTag(filter.value, tag, suggested);
  relist();
}

/** A tag of the filter takes files with it suggested too, or confirmed only (the chip's menu, board 53). */
export function setTagSuggested(tag: number, suggested: boolean): void {
  if (flt.takesSuggested(filter.value, tag) === suggested) return;
  filter.value = flt.withTagSuggested(filter.value, tag, suggested);
  relist();
}

/** Shows only the files of this site, across the library, or takes it out of the filter (board 36). */
export function toggleSiteFilter(site: string): void {
  filter.value = flt.toggleSite(filter.value, site);
  relist();
}

/** Shows only the files of this batch, across the library, or takes it out of the filter (board 36). */
export function toggleBatchFilter(batch: number): void {
  filter.value = flt.toggleBatch(filter.value, batch);
  relist();
}

/** Shows the files of this batch, whatever the filter showed before by site or batch. */
export function showBatch(batch: number): void {
  if (filter.value.batch !== batch) toggleBatchFilter(batch);
}

/** Lists the open folder alone, or with everything below it; the tab keeps the choice as it goes to other folders. */
export function setExpanded(on: boolean): void {
  if (expanded.value === on) return;
  expanded.value = on;
  relist();
}

/** Shows everything the folder holds again. */
export function clearFilter(): void {
  filter.value = flt.none;
  relist();
}

/** Puts the cursor into the address field, its text selected. */
export function focusAddress(): void {
  addressFocus.value++;
}

/** Puts the cursor into the name filter. */
export function focusFilter(): void {
  filterFocus.value++;
}

/** The open folder is drawn this way from now on, and so is every folder not seen yet. */
export function setView(mode: ViewMode): void {
  const dir = location.value?.dir.id;
  if (dir !== undefined) views.set(dir, mode);
  lastView = mode;
  // The same list drawn another way has other heights: the old scroll position means nothing in it.
  batch(() => {
    startTop.value = 0;
    view.value = mode;
  });
}

/** The grid tells how far down it is, so the place can be found again when coming back. */
export function scrolled(top: number): void {
  scrollTop = top;
}

/** A file's row changed: renamed (the row Go returned) or turned. It keeps its place until the folder is sorted again. */
export function rowChanged(r: api.FileRow): void {
  rowCache.set(r.id, r);
  staleRows.delete(r.id);
  rowsVersion.value++;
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
  const kept = ids.value.filter((id) => !out.has(id));
  if (kept.length === ids.value.length) return;
  batch(() => {
    ids.value = kept;
    selection.value = sel.none;
  });
}

// ---- tabs ----

/** A tab's part of the state, kept while another tab is shown. */
export interface TabState {
  location: api.Location | null;
  ids: number[];
  times: ReadonlyMap<number, number>;
  order: readonly api.SortBy[];
  ownOrder: boolean;
  filter: flt.Filter;
  /** The tab shows folders with everything below them. */
  expanded: boolean;
  history: hist.History<Visit>;
  selection: sel.Selection;
  /** How far down the list was scrolled. */
  top: number;
  failure: api.ApiError | null;
  failed: Request | null;
  /** The open that was under way when the tab was left; it runs again when the tab comes back. */
  resume: Request | null;
}

/** The state of a new tab: nothing open yet. */
export function blank(): TabState {
  return {
    location: null,
    ids: [],
    times: new Map(),
    order: defaultOrder(),
    ownOrder: false,
    filter: flt.none,
    expanded: false,
    history: hist.empty(),
    selection: sel.none,
    top: 0,
    failure: null,
    failed: null,
    resume: null,
  };
}

/** The active tab's part of the state, as it is now. */
export function save(): TabState {
  return {
    location: location.value,
    ids: ids.value,
    times: times.value,
    order: order.value,
    ownOrder: ownOrder.value,
    filter: filter.value,
    expanded: expanded.value,
    history: hist.amend(history.value, (visit) => ({ ...visit, top: scrollTop })),
    selection: selection.value,
    top: scrollTop,
    failure: failure.value,
    failed,
    resume: pending,
  };
}

/** Puts a tab's state in place of the active one's, then reads its folder again: it may have changed while hidden. */
export function load(t: TabState): void {
  opening++; // an answer for the tab that was left is not wanted any more
  end();
  clearTimeout(typing);
  dropRows();
  batch(() => {
    location.value = t.location;
    ids.value = t.ids;
    times.value = t.times;
    order.value = t.order;
    ownOrder.value = t.ownOrder;
    filter.value = t.filter;
    expanded.value = t.expanded;
    history.value = t.history;
    selection.value = t.selection;
    startTop.value = t.top;
    view.value = t.location ? (views.get(t.location.dir.id) ?? lastView) : lastView;
    failure.value = t.failure;
    problem.value = null;
    generation.value++;
  });
  arrived(t);
}

/** After a tab's state is back: its open runs again, or its folder is read again. */
function arrived(t: TabState): void {
  scrollTop = t.top;
  failed = t.failed;
  const loc = t.location;
  current = loc ? () => api.openDir(loc.dir.id) : null;
  if (t.resume) {
    void show(t.resume);
    return;
  }
  if (loc) {
    tree.opened(loc, new Set(roots().map((d) => d.id)));
    void readAgain();
  }
  followWalk(true);
}

// What is done to files and folders. A failure shows as the problem; the
// promise tells the caller whether it worked.

function done(call: Promise<void>): Promise<boolean> {
  return call.then(
    () => true,
    (err: unknown) => {
      complain(err);
      return false;
    },
  );
}

/** Opens a file with the program Windows has for its type. */
export const openFile = (id: number): Promise<boolean> => done(api.openExternal(id));
export const revealFile = (id: number): Promise<boolean> => done(api.reveal(id));
export const revealDir = (dir: number): Promise<boolean> => done(api.revealDir(dir));
/** Puts the paths on the clipboard, one per line. */
export const copyPaths = (files: number[], folders: number[]): Promise<boolean> => done(api.copyPaths(files, folders));

/** Reads the rows of these files again, held or asked for: something on them changed, such as their tags. */
export function reread(changed: readonly number[]): void {
  const held = changed.filter((id) => rowCache.has(id) || asked.has(id));
  if (held.length === 0) return;
  const mine = generation.value;
  api
    .rows(held)
    .then((got) => {
      if (mine !== generation.value) return;
      for (const r of got) rowCache.set(r.id, r);
      rowsVersion.value++;
    })
    .catch(complain);
}

/** Reads every row held or asked for again: too much changed on them to name. */
export function rereadAll(): void {
  reread([...rowCache.keys(), ...asked]);
}

/**
 * Thumbnails of these files were stored (thumbs.ready), all of them when too many to name. A tile that
 * fell back to the file's type loads its picture again; a file marked as failed for good reads its row
 * again, as after Retry all, and so does a GIF or WebP listed before it was read, which may now be
 * animated (board 150). Nothing else is drawn again.
 */
export function thumbsReady(files: readonly number[], all: boolean): void {
  if (all) {
    forgetFailedPictures();
    reread([...rowCache.values()].filter(staleOnceMade).map((r) => r.id));
    return;
  }
  picturesReady(files);
  reread(files.filter((id) => staleOnceMade(row(id))));
}

/** A row that a made thumbnail leaves behind: it says the thumbnail failed, or it may yet be animated. */
const staleOnceMade = (r: api.FileRow | undefined): boolean =>
  r !== undefined && (r.thumbFailed !== "" || mayYetAnimate(r));

/** The rows wanted now become the newest held; past ROWS_KEPT, the least recently wanted go. */
function keepRecent(wanted: readonly number[]): void {
  for (const id of wanted) {
    const r = rowCache.get(id);
    if (r === undefined) continue;
    rowCache.delete(id);
    rowCache.set(id, r);
  }
  for (const id of rowCache.keys()) {
    if (rowCache.size <= ROWS_KEPT) break;
    rowCache.delete(id);
    asked.delete(id);
  }
}

/** Fetches the rows of these IDs that are not held yet. */
export function need(wanted: readonly number[]): void {
  keepRecent(wanted);
  const missing = wanted.filter((id) => !rowCache.has(id) && !asked.has(id));
  if (missing.length === 0) return;
  for (const id of missing) asked.add(id);
  // The guard is the list, not the navigation: a navigation that failed
  // left the list, and the rows asked for it, in place.
  const mine = generation.value;
  api
    .rows(missing)
    .then((got) => {
      if (mine !== generation.value) return;
      for (const r of got) rowCache.set(r.id, r);
      keepRecent([]);
      rowsVersion.value++;
    })
    .catch((err: unknown) => {
      if (mine !== generation.value) return;
      for (const id of missing) asked.delete(id);
      complain(err);
    });
}
