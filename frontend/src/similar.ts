// Find similar (ADR 0047 §5, design board 25): each search is a tab of its
// own, "Similar to a file" or "Like these 6 files", with the best 200 files
// most alike first and the likeness on each tile. The scope is the whole
// library, the folder it was asked from, or that folder and below it. There
// is no closeness control: the results are ordered, not cut (board 25, Q4).
// A file not yet read by the model cannot be found; the tab says how many
// of the scope are read. Like this palette (board 80) is the same tab over
// the palettes: the files whose colours are like one picture's, no likeness
// on the tiles but each one's strip. The state of each tab is kept here by
// its ID.

import { batch, signal } from "@preact/signals";
import { menuState } from "./menus";
import type { Point } from "./ui";
import * as api from "./api";
import { formatPercent } from "./i18n";
import { latest, type Latest } from "./latest";
import { live } from "./live";
import * as sel from "./selection";
import { screen, type SimilarOn } from "./tabs";

/** Why an outside image could not be searched with (board 72): it could not be read, or its tab outlived it. */
export const REASON_CANNOT_READ = "cannot_read";
export const REASON_OUTSIDE_GONE = "outside_gone";

/** What a find similar tab asked and found. */
export interface SimilarSearch {
  /** The files asked about. */
  files: readonly number[];
  /** The name of the one file asked about; empty for several. */
  name: string;
  /** The folder it was asked from, for the scope; 0 when there was none. */
  dir: number;
  /** That folder's name. */
  dirName: string;
  /** The rows of the files asked about that the caller had, for their pictures; at most SHOWN_ASKED are drawn. */
  rows: readonly api.FileRow[];
  scope: api.SimilarScope;
  /** What a plain search orders by (board 221): the model's likeness or the layout; content when missing. */
  by?: api.SimilarBy;
  /** What was found; null while it is looked for. */
  found: api.Similar | null;
  /** Why nothing could be looked for, a reason code; empty when nothing failed. */
  failed: string;
  /** A look that failed for any other reason, shown with Try again; null or missing when none did. */
  failure?: api.ApiError | null;
  /** The files selected among those found. */
  selection: sel.Selection;
  /** A look-alike group opened as a view (board 11): its files as they are, no likeness, no scope. */
  group: boolean;
  /** A view of files that names itself (the comparison's groups, board 47): its title and the line under it; empty for a look-alike group. */
  view?: GroupView;
  /** An image from outside the library searched with (board 72): what Go holds of it, read or not yet; files are those of it the library has. */
  outside?: api.OutsideImage;
  /** That image once saved to a folder (board 72): the tab is the saved file's Find similar, still searching with the image held. */
  saved?: SavedFile;
  /** Like this palette (board 80): the tab looks by the palettes, not the image model. */
  palette?: PaletteLook;
  /** Find pictures with this face (board 147, Q4): the tab looks by one face of the file asked about, not the whole picture. */
  face?: FaceLook;
}

/** The face a tab looks by: its number in its file, its box and the size of the picture it was found in; and the box of the face most alike in each file found. */
export interface FaceLook {
  face: number;
  box: api.FaceBox;
  width: number;
  height: number;
  boxes: readonly api.FaceBox[];
}

/** What Like this palette found besides the files: the picture's own palette, whether it is read, and each file's closeness and palette. */
export interface PaletteLook {
  /** The palette of the picture asked about; null until read. */
  own: api.FilePalette | null;
  /** False while the picture's own colours are not read yet. */
  made: boolean;
  closeness: readonly api.Closeness[];
  palettes: readonly api.FilePalette[];
}

/** A palette look with nothing found yet. */
const noPalette: PaletteLook = { own: null, made: true, closeness: [], palettes: [] };

/** The file an outside image was saved as: its ID, 0 when the library has no row of it yet, and its name. */
export interface SavedFile {
  file: number;
  name: string;
}

/** The title and the line under it of a view of files opened from elsewhere. */
export interface GroupView {
  title: string;
  body: string;
}

/** Where a find similar is asked from: the files, the name of the one, and the folder open. */
export interface Asked {
  files: readonly number[];
  name: string;
  dir: number;
  dirName: string;
  /** The rows of those files the caller has. */
  rows: readonly api.FileRow[];
  /** What to order by first (board 221): layout while the image model cannot run; content when missing. */
  by?: api.SimilarBy;
}

/** How many of the files asked about the heading shows (board 25). */
export const SHOWN_ASKED = 6;

const fileMenu = menuState<object>();
/** The menu of the files found that is open, at the pointer; null while none is. */
export const { menu, close: closeMenu } = fileMenu;

/** Each find similar tab's search, by the tab's ID. */
export const searches = signal<ReadonlyMap<number, SimilarSearch>>(new Map());

/** The reasons a tab shows in place of the files; any other failure is the window's problem. */
const SHOWN_REASONS: readonly string[] = [
  api.REASON_NO_EMBEDDER,
  api.REASON_NOT_EMBEDDED,
  REASON_CANNOT_READ,
  REASON_OUTSIDE_GONE,
  api.REASON_NO_FACE_MODELS,
  api.REASON_FACE_NOT_READ,
  api.REASON_LAYOUT_NOT_READ,
];

const reads = new Map<number, Latest>();

/** The search of a tab, if it is one. */
export const searchOf = (tab: number): SimilarSearch | undefined => searches.value.get(tab);

/** Changes a tab's search; nothing when the tab has none. */
function change(tab: number, edit: (now: SimilarSearch) => SimilarSearch): void {
  const now = searches.value.get(tab);
  if (!now) return;
  const next = new Map(searches.value);
  next.set(tab, edit(now));
  searches.value = next;
}

/** The scopes a search offers: the library always, the folder and below it only when it was asked from one. */
export const scopesOf = (search: SimilarSearch): readonly api.SimilarScope[] =>
  search.dir > 0 ? api.SIMILAR_SCOPES : ["library"];

/** The likeness of a file found, as its tile's badge: its cosine similarity as a percentage, never below 0. */
export const badgeOf = (similarity: number): string => formatPercent(Math.max(0, similarity));

/** Takes a failed look: a reason the tab explains is kept, anything else goes to the window's problem. */
function failed(tab: number, err: unknown): void {
  const reason = api.toApiError(err).reason ?? "";
  const shown = SHOWN_REASONS.includes(reason);
  change(tab, (now) => ({
    ...now,
    found: null,
    failed: shown ? reason : "",
    failure: shown ? null : api.toApiError(err),
  }));
}

/** Looks again for the files like a tab's, in its scope; only the newest answer is taken. */
export function look(tab: number): Promise<void> {
  const search = searchOf(tab);
  if (!search || search.group) return Promise.resolve();
  change(tab, (now) => ({ ...now, found: null, failed: "", failure: null, selection: sel.none }));
  const read = reads.get(tab) ?? latest();
  reads.set(tab, read);
  const query: api.SimilarQuery = { files: search.files, scope: search.scope, dir: search.dir };
  const outside = search.outside;
  if (search.palette) return lookByPalette(tab, read, query);
  if (search.face) return lookByFace(tab, read, query, search.face.face);
  return read.read(
    () => (outside ? readThenFind(tab, outside, query) : findBy(search.by)(query)),
    (found) => change(tab, (now) => ({ ...now, found: leftOut(found, now.saved) })),
    (err) => failed(tab, err),
  );
}

/** The call that finds files like others: by the image model, or by layout (board 221). */
const findBy = (by: api.SimilarBy | undefined): ((q: api.SimilarQuery) => Promise<api.Similar>) =>
  by === "layout" ? api.findSimilarByLayout : api.findSimilar;

/** Looks for the files whose palette is like the picture's (board 80); what is found keeps each one's closeness and palette. */
function lookByPalette(tab: number, read: Latest, query: api.SimilarQuery): Promise<void> {
  const file = query.files[0] ?? 0;
  return read.read(
    () => api.paletteLike(file, query.scope, query.dir),
    (got) =>
      change(tab, (now) => ({
        ...now,
        found: { files: got.files, similarity: [], inScope: got.files.length, read: got.files.length },
        palette: { ...(now.palette ?? noPalette), made: got.made, closeness: got.closeness, palettes: got.palettes },
      })),
    (err) => failed(tab, err),
  );
}

/** Looks for the pictures with a face like one face of the file asked about (board 147); each file found keeps the box of its face most alike. Nothing is stored. */
function lookByFace(tab: number, read: Latest, query: api.SimilarQuery, face: number): Promise<void> {
  const file = query.files[0] ?? 0;
  return read.read(
    () => api.findSimilarFace({ file, face, scope: query.scope, dir: query.dir }),
    (got) =>
      change(tab, (now) => ({
        ...now,
        found: { files: got.files, similarity: got.similarity, inScope: got.inScope, read: got.read },
        ...(now.face ? { face: { ...now.face, boxes: got.faces } } : {}),
      })),
    (err) => failed(tab, err),
  );
}

/** Opens Find pictures with this face in a new tab: the face asked about, then the pictures with a face like it in the whole library. */
export function beginFace(tab: number, asked: Asked, face: Omit<FaceLook, "boxes">): Promise<void> {
  const next = new Map(searches.value);
  next.set(tab, {
    ...asked,
    scope: "library",
    found: null,
    failed: "",
    selection: sel.none,
    group: false,
    face: { ...face, boxes: [] },
  });
  searches.value = next;
  return Promise.all([readAsked(tab, asked), look(tab)]).then(() => undefined);
}

/** Reads the picture's own palette, for the strip under the heading. */
async function readOwn(tab: number, file: number): Promise<void> {
  try {
    const own = await api.palette(file);
    change(tab, (now) => ({ ...now, palette: { ...(now.palette ?? noPalette), own } }));
  } catch {
    // the heading goes without the strip
  }
}

/** Opens Like this palette in a new tab (board 80): the picture's palette, then the files like it in the whole library. */
export function beginPalette(tab: number, asked: Asked): Promise<void> {
  const next = new Map(searches.value);
  next.set(tab, {
    ...asked,
    scope: "library",
    found: null,
    failed: "",
    selection: sel.none,
    group: false,
    palette: noPalette,
  });
  searches.value = next;
  const file = asked.files[0] ?? 0;
  return Promise.all([readAsked(tab, asked), readOwn(tab, file), look(tab)]).then(() => undefined);
}

/** The palette job moved on: a Like this palette tab whose picture had no palette yet looks again, and fills in once it has. */
export function paletteJobMoved(): void {
  for (const [tab, search] of searches.value) {
    if (search.palette && !search.palette.made) {
      void readOwn(tab, search.files[0] ?? 0);
      void look(tab);
    }
  }
}

/** What was found without the saved file itself,
 which is left out as any file asked about is; once read, it is alike to the image held. */
function leftOut(found: api.Similar, saved: SavedFile | undefined): api.Similar {
  const at = saved && saved.file > 0 ? found.files.findIndex((f) => f.id === saved.file) : -1;
  if (at < 0) return found;
  const keep = (_: unknown, i: number): boolean => i !== at;
  return { ...found, files: found.files.filter(keep), similarity: found.similarity.filter(keep) };
}

/**
 * The image held was saved to a folder (board 72): its tab becomes the saved file's Find similar. The results,
 * the scope and the selection stay, nothing is searched again; a scope chosen later still searches with the
 * image held, until the tab closes. The file's row is read for its picture.
 */
export function savedAs(image: number, saved: SavedFile): Promise<void> {
  const tab = [...searches.value].find(([, search]) => search.outside?.id === image)?.[0];
  if (tab === undefined) return Promise.resolve();
  const files = saved.file > 0 ? [saved.file] : [];
  change(tab, (now) => ({ ...now, files, name: saved.name, rows: [], saved }));
  const search = searchOf(tab);
  return search ? readAsked(tab, search) : Promise.resolve();
}

/** An outside image is read by the worker first, once, and its header shows it; then the files like it are looked for. */
async function readThenFind(tab: number, img: api.OutsideImage, query: api.SimilarQuery): Promise<api.Similar> {
  if (!img.read) {
    const read = await api.readOutside(img.id);
    change(tab, (now) => ({ ...now, outside: read }));
  }
  return api.findSimilarOutside({ id: img.id, scope: query.scope, dir: query.dir });
}

/** Starts the search with an image from outside the library in a new tab (board 72): it is read, then searched in the whole library. */
export function beginOutside(
  tab: number,
  img: api.OutsideImage,
  from: { dir: number; dirName: string },
): Promise<void> {
  const next = new Map(searches.value);
  const asked: Asked = { files: img.files, name: img.name, rows: [], ...from };
  next.set(tab, {
    ...asked,
    scope: "library",
    found: null,
    failed: "",
    selection: sel.none,
    group: false,
    outside: img,
  });
  searches.value = next;
  return Promise.all([readAsked(tab, asked), look(tab)]).then(() => undefined);
}

/** Reads the rows of the files asked about that the caller did not have, for the heading's pictures and name. */
async function readAsked(tab: number, asked: Asked): Promise<void> {
  const want = asked.files.slice(0, SHOWN_ASKED);
  if (want.every((id) => asked.rows.some((r) => r.id === id))) return;
  try {
    const rows = await api.rows([...want]);
    const name = asked.files.length === 1 ? (rows[0]?.name ?? asked.name) : "";
    change(tab, (now) => ({ ...now, rows, name }));
  } catch {
    // the heading goes without the pictures
  }
}

/** Starts the search of a new tab, in the whole library. */
export function begin(tab: number, asked: Asked): Promise<void> {
  const next = new Map(searches.value);
  next.set(tab, {
    ...asked,
    by: asked.by ?? "content",
    scope: "library",
    found: null,
    failed: "",
    selection: sel.none,
    group: false,
  });
  searches.value = next;
  return Promise.all([readAsked(tab, asked), look(tab)]).then(() => undefined);
}

/** Shows a look-alike group's files in a new tab, as a view of their own (board 11), or other files under a view's own title. */
export function showGroup(tab: number, rows: readonly api.FileRow[], view?: GroupView): void {
  const next = new Map(searches.value);
  const found: api.Similar = { files: [...rows], similarity: [], inScope: rows.length, read: rows.length };
  const files = rows.map((r) => r.id);
  next.set(tab, {
    files,
    name: "",
    dir: 0,
    dirName: "",
    rows: [],
    scope: "library",
    found,
    failed: "",
    selection: sel.none,
    group: true,
    ...(view ? { view } : {}),
  });
  searches.value = next;
}

/** Looks in another scope; one the search does not offer is not taken. */
export function setScope(tab: number, scope: api.SimilarScope): Promise<void> {
  const search = searchOf(tab);
  if (!search || search.scope === scope || !scopesOf(search).includes(scope)) return Promise.resolve();
  change(tab, (now) => ({ ...now, scope }));
  return look(tab);
}

/** Orders by the model's likeness or by layout (board 221), looking again; the same choice changes nothing. */
export function setBy(tab: number, by: api.SimilarBy): Promise<void> {
  const search = searchOf(tab);
  if (!search || (search.by ?? "content") === by || !offersBy(search)) return Promise.resolve();
  change(tab, (now) => ({ ...now, by }));
  return look(tab);
}

/** "Why it is here" by layout for one file found (board 221), while it is open: the tab, the file, where it opens, and what Go said; got is null while it is read, and failed when it could not be. */
export interface LayoutWhyOpen {
  tab: number;
  file: number;
  at: Point;
  got: api.LayoutWhy | null;
  failed: boolean;
}

/** The layout's "Why it is here" that is open; null while none is. */
export const layoutWhy = signal<LayoutWhyOpen | null>(null);

/** Opens "Why it is here" by layout for a file found on a tab that looks by layout, and reads the two layouts. */
export async function openLayoutWhy(tab: number, file: number, at: Point): Promise<void> {
  const search = searchOf(tab);
  if (search?.by !== "layout") return;
  const open = { tab, file, at, got: null, failed: false };
  layoutWhy.value = open;
  const still = (): boolean => layoutWhy.value?.tab === tab && layoutWhy.value.file === file;
  try {
    const got = await api.layoutWhy(search.files, file);
    if (still()) layoutWhy.value = { ...open, got };
  } catch {
    if (still()) layoutWhy.value = { ...open, failed: true };
  }
}

/** Closes the layout's "Why it is here". */
export function closeLayoutWhy(): void {
  layoutWhy.value = null;
}

/** Whether a search offers Alike by (board 221): a plain search of files of the library, not a palette, a face, an image from outside or a view. */
export const offersBy = (search: SimilarSearch): boolean =>
  !search.group && !search.palette && !search.face && !search.outside;

/** The tab closed: its search goes, and an answer still to come is dropped. */
export function forget(tab: number): void {
  reads.get(tab)?.drop();
  if (layoutWhy.value?.tab === tab) layoutWhy.value = null;
  reads.delete(tab);
  const held = searches.value.get(tab)?.outside;
  if (held) void api.forgetOutside(held.id).catch(() => undefined); // Go lets the image go with its tab
  if (!searches.value.has(tab)) return;
  const next = new Map(searches.value);
  next.delete(tab);
  searches.value = next;
}

/** Some of the scope's files are not read by the model yet, so they cannot be found. */
export const partlyRead = (found: api.Similar): boolean => found.read < found.inScope;

// ---- the selection among the files found ----

/** How many files were found. */
const countOf = (search: SimilarSearch): number => search.found?.files.length ?? 0;

/** What a click reads of its event. */
export interface Held {
  ctrlKey: boolean;
  shiftKey: boolean;
}

/** A click on a file found: alone, with Ctrl to add or take out, with Shift to stretch. */
export function click(tab: number, index: number, held: Held): void {
  change(tab, (now) => {
    const was = now.selection;
    const selection = held.shiftKey
      ? sel.extendTo(was, index)
      : held.ctrlKey
        ? sel.toggle(was, index)
        : sel.only(index);
    return { ...now, selection };
  });
}

/** The arrow keys took the cursor to a file; with Shift the selection stretches to it. */
export const moveTo = (tab: number, index: number, extend = false): void =>
  change(tab, (now) => ({
    ...now,
    selection: extend ? sel.extendTo(now.selection, index) : sel.moveTo(now.selection, index),
  }));

/** Space and Ctrl+Space (board 113, D2): the file under the cursor joins the selection or leaves it. */
export function toggleCursor(tab: number): void {
  change(tab, (now) => {
    const at = now.selection.cursor;
    return at >= 0 && at < countOf(now) ? { ...now, selection: sel.toggle(now.selection, at) } : now;
  });
}

/** Ctrl+A: every file found. */
export const selectAll = (tab: number): void =>
  change(tab, (now) => ({ ...now, selection: sel.all(now.selection, countOf(now)) }));

/** Escape: nothing selected. Whether something was. */
export function clearSelection(tab: number): boolean {
  const search = searchOf(tab);
  if (!search || sel.size(search.selection) === 0) return false;
  change(tab, (now) => ({ ...now, selection: sel.clear(now.selection) }));
  return true;
}

/** The files selected, in the order found. */
export function selectedFiles(tab: number): api.FileRow[] {
  const search = searchOf(tab);
  if (!search?.found) return [];
  return search.found.files.filter((_, i) => sel.has(search.selection, i));
}

/** The files a command acts on: those selected, else the one under the cursor. */
export function targets(tab: number): api.FileRow[] {
  const picked = selectedFiles(tab);
  if (picked.length > 0) return picked;
  const search = searchOf(tab);
  const at = search?.found?.files[search.selection.cursor];
  return at ? [at] : [];
}

/** A right click on a file found: it is selected unless it is already, and the menu opens. */
export function openMenu(tab: number, index: number, at: Point): void {
  const search = searchOf(tab);
  if (search && !sel.has(search.selection, index)) click(tab, index, { ctrlKey: false, shiftKey: false });
  fileMenu.open({}, at);
}

/** What a find similar from a tab's files asks: the files, the name of the one, and the tab's own folder. */
export function askedFrom(tab: number, files: readonly api.FileRow[]): Asked | undefined {
  const search = searchOf(tab);
  if (!search || files.length === 0) return undefined;
  const name = files.length === 1 ? (files[0]?.name ?? "") : "";
  return { files: files.map((f) => f.id), name, dir: search.dir, dirName: search.dirName, rows: files };
}

/** Replaces every search at once; for the tests. */
export function reset(): void {
  batch(() => {
    reads.forEach((r) => r.drop());
    reads.clear();
    searches.value = new Map();
    layoutWhy.value = null;
  });
}

/** Starts what a find similar tab is opened on: a search, a palette's like, a face's like, an image from outside, or files as they are. */
function aim(on: SimilarOn, tab: number): void {
  if (on.how === "similar") void begin(tab, on.asked);
  else if (on.how === "palette") void beginPalette(tab, on.asked);
  else if (on.how === "face") void beginFace(tab, on.asked, on.face);
  else if (on.how === "outside") void beginOutside(tab, on.img, on.from);
  else showGroup(tab, on.rows, on.view);
}

/** A search without the files the test names: among those found, with what is kept beside each, those asked about and their rows. */
function withoutFiles(now: SimilarSearch, gone: (row: api.FileRow) => boolean): SimilarSearch {
  const found = now.found;
  const keep = found ? found.files.map((f) => !gone(f)) : [];
  const kept = <T>(list: readonly T[]): T[] => list.filter((_, i) => keep[i] !== false);
  const { palette, face } = now;
  return {
    ...now,
    rows: now.rows.filter((r) => !gone(r)),
    found: found && { ...found, files: kept(found.files), similarity: kept(found.similarity) },
    ...(palette
      ? { palette: { ...palette, closeness: kept(palette.closeness), palettes: kept(palette.palettes) } }
      : {}),
    ...(face ? { face: { ...face, boxes: kept(face.boxes) } } : {}),
    selection: sel.none,
  };
}

/** Files are hidden this moment: they leave every tab at once. */
function hide(gone: (row: api.FileRow) => boolean): void {
  for (const tab of searches.value.keys()) change(tab, (now) => withoutFiles(now, gone));
}

/** The files of a group opened as a view, as they may be shown now: those hidden go, those shown again come back. */
async function readGroup(tab: number, files: readonly number[]): Promise<void> {
  try {
    const rows = await api.rows([...files]);
    change(tab, (now) => ({
      ...now,
      found: { files: rows, similarity: [], inScope: rows.length, read: rows.length },
      selection: sel.none,
    }));
  } catch (err: unknown) {
    failed(tab, err);
  }
}

/** The marks changed: the rows of the files found are read again, each in its place. */
function readRows(): void {
  for (const [tab, { found }] of searches.value) if (found) void readMarks(tab, found.files);
}

/** Reads the rows of a tab's files again, for their badges. */
async function readMarks(tab: number, files: readonly api.FileRow[]): Promise<void> {
  if (files.length === 0) return;
  try {
    const now = new Map((await api.rows(files.map((f) => f.id))).map((r) => [r.id, r]));
    change(tab, (was) =>
      was.found ? { ...was, found: { ...was.found, files: was.found.files.map((f) => now.get(f.id) ?? f) } } : was,
    );
  } catch {
    // the badges stay as they were
  }
}

/** What is marked NSFW, or whether it is shown, changed: every tab looks again. */
function lookAgain(): void {
  for (const [tab, search] of searches.value) {
    if (search.group) void readGroup(tab, search.files);
    else void Promise.all([readHeading(tab, search), look(tab)]);
  }
}

/** The pictures over a tab's files, those asked about, as they may be shown now; the name of a file hidden goes with it. */
async function readHeading(tab: number, search: SimilarSearch): Promise<void> {
  if (search.files.length === 0 || search.outside) return;
  try {
    const rows = await api.rows(search.files.slice(0, SHOWN_ASKED));
    change(tab, (now) => ({ ...now, rows, name: now.files.length === 1 ? (rows[0]?.name ?? "") : "" }));
  } catch {
    change(tab, (now) => ({ ...now, rows: [], name: "" }));
  }
}

// Kept up to date with Go (live.ts).
live("similar", { onHiding: hide, onNsfw: lookAgain, onMarked: readRows });

// Find similar's tabs (board 25): each starts what it is opened on, and its search goes with it when it closes.
screen("similar", { aim, closed: forget });
