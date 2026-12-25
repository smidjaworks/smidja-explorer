// Which tags show where (ADR 0054, boards 59 and 89): per kind, whether
// the sidebar's "Tags in this view" takes its tags among the most used,
// what the tiles draw of it (none, the confirmed ones, the suggested ones
// too) and what the viewer's panel shows (the confirmed ones, the
// suggested ones too); the tags the owner chose to come first in "Tags in
// this view", what follows them (the most used, or nothing) and the tags
// left out of the most used. Go stores and checks them; this module reads
// them from the settings, changes them, and works out what each place
// shows. Every change takes effect at once and is saved; none is a step of
// undo.

import { signal } from "@preact/signals";
import * as api from "./api";
import { byName, sortIn } from "./itemorder";
import { KINDS, kindOf, kindOrder } from "./kinds";
import { updateSettings } from "./settings";
import * as boot from "./boot";
import { say } from "./notice";

/** Whether a kind's tags are among the most used of "Tags in this view": "all" yes, "off" no. */
export type SidebarShow = "all" | "off";
/** What the tiles draw of a kind's tags. */
export type TileShow = "none" | "confirmed" | "suggested";
/** What the viewer's panel shows of a kind's tags. */
export type ViewerShow = "confirmed" | "suggested";

/** The choices of the sidebar, the tiles and the viewer, in the order Settings offers them. */
export const SIDEBAR_SHOWS: readonly SidebarShow[] = ["all", "off"];
export const TILE_SHOWS: readonly TileShow[] = ["none", "confirmed", "suggested"];
export const VIEWER_SHOWS: readonly ViewerShow[] = ["confirmed", "suggested"];

/** Where one kind's tags show. */
export interface KindShow {
  sidebar: SidebarShow;
  tiles: TileShow;
  viewer: ViewerShow;
}

/** Every kind's choices, by kind. */
export type Display = Readonly<Record<api.TagKind, KindShow>>;

/** Among the most used in the sidebar, none on the tiles, the suggested ones too in the viewer. */
export const DEFAULT_SHOW: KindShow = { sidebar: "all", tiles: "none", viewer: "suggested" };

/** A kind's choices until the owner changes them: the default, but meta is not among the most used (board 89, D6). */
export const defaultOf = (kind: api.TagKind): KindShow =>
  kind === "meta" ? { ...DEFAULT_SHOW, sidebar: "off" } : DEFAULT_SHOW;

/** A stored value as one of the choices; anything else is the default. */
const choice = <V extends string>(choices: readonly V[], value: string | undefined, fallback: V): V =>
  choices.find((c) => c === value) ?? fallback;

/** The sidebar's stored choice: the old "pinned only" reads as off, as Go reads it. */
const sidebarOf = (value: string | undefined, fallback: SidebarShow): SidebarShow =>
  value === "pinned" ? "off" : choice(SIDEBAR_SHOWS, value, fallback);

/** One kind's stored entry, or its default for a kind never stored. */
function showOf(kind: api.TagKind, stored: api.TagShow | undefined): KindShow {
  const fallback = defaultOf(kind);
  if (!stored) return fallback;
  return {
    sidebar: sidebarOf(stored.sidebar, fallback.sidebar),
    tiles: choice(TILE_SHOWS, stored.tiles, fallback.tiles),
    viewer: choice(VIEWER_SHOWS, stored.viewer, fallback.viewer),
  };
}

/** The setting as stored, every kind filled in. */
export function displayOf(stored: Readonly<Record<string, api.TagShow | undefined>> | null | undefined): Display {
  const of = (kind: api.TagKind): KindShow => showOf(kind, stored?.[kind]);
  return {
    character: of("character"),
    series: of("series"),
    person: of("person"),
    artist: of("artist"),
    medium: of("medium"),
    subject: of("subject"),
    general: of("general"),
    meta: of("meta"),
  };
}

/** The setting in force; the defaults until the settings are read. */
export const display = (): Display => displayOf(boot.info.value?.settings?.tagDisplay);

/** Whether every kind is as it is until the owner changes it. */
export const isDefault = (d: Display): boolean =>
  KINDS.every((k) => {
    const first = defaultOf(k);
    return d[k].sidebar === first.sidebar && d[k].tiles === first.tiles && d[k].viewer === first.viewer;
  });

/** Stores one kind's change with every other kind as it is. */
export async function setKind(kind: api.TagKind, change: Partial<KindShow>): Promise<void> {
  await updateSettings(() => {
    const now = display();
    return { tagDisplay: { ...now, [kind]: { ...now[kind], ...change } } };
  });
}

/** Where the tags showed before the last "Back to the defaults", which the toast's Put back restores; null when there is none. */
let beforeReset: Display | null = null;

/** "Back to the defaults": every kind as until the owner changed it; a toast offers Put back (UX I5). */
export async function resetDefaults(): Promise<void> {
  const was = display();
  if (!(await updateSettings({ tagDisplay: displayOf(null) }))) return;
  beforeReset = was;
  say({ kind: "defaultsBack", what: "tagDisplay" });
}

/** The toast's Put back: every kind as it was before "Back to the defaults". */
export async function putBack(): Promise<void> {
  const was = beforeReset;
  if (!was) return;
  if (await updateSettings({ tagDisplay: was })) beforeReset = null;
}

/** Whether a kind's tags are among the most used of "Tags in this view"; the medium never is, having its own section. */
export const amongMostUsed = (d: Display, kind: api.TagKind): boolean => kind !== "medium" && d[kind].sidebar === "all";

/** Takes a kind among the most used, or leaves it out. */
export const setAmongMostUsed = (kind: api.TagKind, on: boolean): Promise<void> =>
  setKind(kind, { sidebar: on ? "all" : "off" });

// ---- the tags chosen to come first ----

/** Shows a list of tags at once, and keeps it. */
type KeepTags = (next: readonly number[]) => Promise<void>;

/**
 * Keeps one of the two lists of tags with its own call: shown at once, so the next change is built from it, and shown
 * as Go has it again when Go refuses the last change (a tag deleted meanwhile).
 */
function keptTags(
  now: () => readonly number[],
  patch: (list: number[]) => Partial<api.Settings>,
  save: (list: readonly number[]) => Promise<void>,
): KeepTags {
  let waiting = 0; // the changes Go has not answered yet
  let stored: readonly number[] = []; // the list as Go has it, while some wait
  return (next) => {
    if (!boot.info.value) return Promise.resolve();
    if (waiting++ === 0) stored = now();
    return boot.keep(patch([...next]), async () => {
      try {
        await save(next);
        stored = next;
      } catch (err) {
        if (waiting === 1) boot.show(patch([...stored]));
        throw err;
      } finally {
        waiting--;
      }
    });
  };
}

/** The tags the owner chose to come first in "Tags in this view", in the owner's order. */
export const pinned = (): readonly number[] => boot.info.value?.settings?.sidebarTags ?? [];

/** Shows the chosen tags at once and keeps them. */
export const setPinned: KeepTags = keptTags(
  pinned,
  (sidebarTags) => ({ sidebarTags }),
  (list) => api.saveSidebarTags(list),
);

export const isPinned = (tag: number): boolean => pinned().includes(tag);

/** Chooses a tag last, or takes it off the chosen. */
export function togglePin(tag: number): Promise<void> {
  const now = pinned();
  return setPinned(now.includes(tag) ? now.filter((t) => t !== tag) : [...now, tag]);
}

/** Moves a chosen tag to the place of the one at position `to` among those drawn (`drawn`), as a drag in the sidebar does; those not drawn keep their places. */
export function movePinnedAmong(drawn: readonly number[], tag: number, to: number): Promise<void> {
  const there = drawn[to];
  if (there === undefined || there === tag) return Promise.resolve();
  return movePinnedTo(tag, pinned().indexOf(there));
}

/** Moves a chosen tag to position `to`, as a drag or Ctrl+Shift+Up and Down in the list of the chosen do; nothing past the ends. */
export function movePinnedTo(tag: number, to: number): Promise<void> {
  const now = pinned();
  const from = now.indexOf(tag);
  if (from < 0 || to === from || to < 0 || to >= now.length) return Promise.resolve();
  const rest = now.filter((t) => t !== tag);
  return setPinned([...rest.slice(0, to), tag, ...rest.slice(to)]);
}

// ---- what follows them, and the tags left out ----

/** What follows the chosen tags: the most used here, or nothing. */
export type Fill = "top" | "none";

/** What follows the chosen tags; the most used until the owner changes it. */
export const fill = (): Fill => (boot.info.value?.settings?.sidebarTagsFill === "none" ? "none" : "top");

/** Stores what follows the chosen tags. */
export async function setFill(next: Fill): Promise<void> {
  await updateSettings({ sidebarTagsFill: next });
}

/** The tags left out of the most used. */
export const leftOut = (): readonly number[] => boot.info.value?.settings?.sidebarTagsOut ?? [];

export const isLeftOut = (tag: number): boolean => leftOut().includes(tag);

const keepLeftOut = keptTags(
  leftOut,
  (sidebarTagsOut) => ({ sidebarTagsOut }),
  (list) => api.saveSidebarTagsOut(list),
);

/** Leaves a tag out of the most used, or takes it back among them, at once, and keeps it. */
export function toggleLeftOut(tag: number): Promise<void> {
  const now = leftOut();
  return keepLeftOut(now.includes(tag) ? now.filter((t) => t !== tag) : [...now, tag]);
}

// ---- the sidebar: "Tags in this view" ----

/** How many rows the chosen tags and the most used fill (board 89, D1). */
export const MOST_USED = 10;

/** The files here a press on a tag shows: those with it confirmed or suggested. */
export const filesOf = (u: api.TagInView): number => u.count + u.suggested;

/** What "Tags in this view" lists: the chosen tags here, then the rest; how many tags are here; whether more are. */
export interface InViewLayout {
  chosen: api.TagInView[];
  rest: api.TagInView[];
  /** Every tag here but the media. */
  total: number;
  /** Some tag here is not listed: Show all lists it. */
  more: boolean;
}

/** The choices "Tags in this view" follows. */
export interface InViewChoices {
  display: Display;
  chosen: readonly number[];
  fill: Fill;
  leftOut: readonly number[];
  /** Show all: every tag here, most used first. */
  all: boolean;
  /** How the rest is ordered once taken (board 123): the most used first, the default, or by name. */
  restBy?: "count" | "name";
  /** A tag's name, for the rest by name. */
  nameOf?: (tag: number) => string;
}

/** The choices in force, all or not. */
export const choices = (all: boolean, nameOf?: (tag: number) => string): InViewChoices => ({
  display: display(),
  chosen: pinned(),
  fill: fill(),
  leftOut: leftOut(),
  all,
  restBy: sortIn("tags") === "name" ? "name" : "count",
  ...(nameOf ? { nameOf } : {}),
});

/**
 * Lays out the tags in view (board 89): one flat list, the media left to
 * their own section. The chosen tags here come first, in the owner's
 * order; then, unless only they are asked for, the most used here up to
 * MOST_USED rows in all, from the kinds among the most used and not left
 * out. Show all lists every other tag here, most used first. The rest is
 * then by name when the owner asked (board 123).
 */
export function inViewLayout(list: readonly api.TagInView[], c: InViewChoices): InViewLayout {
  const here = list.filter((u) => kindOf(u.kind) !== "medium");
  const byTag = new Map(here.map((u) => [u.tag, u]));
  const chosen = c.chosen.flatMap((id) => byTag.get(id) ?? []);
  const others = here.filter((u) => !c.chosen.includes(u.tag)).sort((a, b) => filesOf(b) - filesOf(a));
  const taken = c.all ? others : mostUsed(others, c, MOST_USED - chosen.length);
  const name = c.nameOf;
  const rest = c.restBy === "name" && name ? taken.sort((a, b) => byName(name(a.tag), name(b.tag))) : taken;
  return { chosen, rest, total: here.length, more: chosen.length + rest.length < here.length };
}

/** The most used of the other tags, of the kinds among the most used and not left out, at most `room`. */
function mostUsed(others: readonly api.TagInView[], c: InViewChoices, room: number): api.TagInView[] {
  if (c.fill === "none" || room <= 0) return [];
  return others.filter((u) => amongMostUsed(c.display, kindOf(u.kind)) && !c.leftOut.includes(u.tag)).slice(0, room);
}

// ---- the tiles ----

/** A tag drawn on a tile: filled when confirmed, dashed when suggested. */
export interface TileTag {
  id: number;
  name: string;
  suggested: boolean;
}

/** Whether a kind's tags are drawn as chips on the tiles; the medium is its badge, not a chip (board 59). */
const chipsOf = (d: Display, kind: api.TagKind, suggested: boolean): boolean =>
  kind !== "medium" && (suggested ? d[kind].tiles === "suggested" : d[kind].tiles !== "none");

/** Whether any tile draws chips: a card is then taller by their two lines; on a tile they lie on the picture. */
export const tilesHaveChips = (d: Display): boolean => KINDS.some((k) => chipsOf(d, k, false));

/** The chips of a file's tile: its confirmed tags, then its suggested ones, of the kinds set to show them, each in the kind order. */
export function tileTags(
  row: Pick<api.FileRow, "tags" | "suggested">,
  tagOf: (id: number) => api.Tag | undefined,
  d: Display,
  order: readonly api.TagKind[] = kindOrder(),
): TileTag[] {
  const known = (ids: readonly number[] | null): api.Tag[] => (ids ?? []).flatMap((id) => tagOf(id) ?? []);
  const lists = [
    { suggested: false, tags: known(row.tags) },
    { suggested: true, tags: known(row.suggested) },
  ];
  return lists.flatMap(({ suggested, tags }) =>
    order
      .filter((kind) => chipsOf(d, kind, suggested))
      .flatMap((kind) =>
        tags.filter((tag) => kindOf(tag.type) === kind).map((tag) => ({ id: tag.id, name: tag.name, suggested })),
      ),
  );
}

// ---- the viewer ----

/** What waits on a file without the suggested and Not sure items of the kinds the viewer shows confirmed only; "Review this file" still finds them. */
export function forViewer<E extends { kind: string; type: string }>(entries: readonly E[], d: Display): E[] {
  return entries.filter(
    (e) => (e.kind !== "suggested" && e.kind !== "unsure") || d[kindOf(e.type)].viewer === "suggested",
  );
}

// ---- Settings › Tags at a kind's row ----

/** The kind whose row Settings › Tags brings into sight and focuses; null once done. */
export const focusKind = signal<api.TagKind | null>(null);
