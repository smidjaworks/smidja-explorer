// Which tags show where (ADR 0054, board 59): per kind, what the sidebar's
// "Tags in this view" lists (all its tags, only its pinned ones, or none of
// it), drawn on the tiles (none, the
// confirmed ones, the suggested ones too) and in the viewer's panel (the
// confirmed ones, the suggested ones too); and the tags pinned to the top of
// "Tags in this view". Go stores and checks them; this module reads them
// from the settings, changes them, and works out what each place shows.
// Every change takes effect at once and is saved; none is a step of undo.

import { signal } from "@preact/signals";
import * as api from "./api";
import { KINDS, kindOf } from "./kinds";
import { updateSettings } from "./settings";
import * as s from "./state";

/** What "Tags in this view" lists of a kind: its heading with every tag, its heading with only its pinned tags, or nothing of it. */
export type SidebarShow = "all" | "pinned" | "off";
/** What the tiles draw of a kind's tags. */
export type TileShow = "none" | "confirmed" | "suggested";
/** What the viewer's panel shows of a kind's tags. */
export type ViewerShow = "confirmed" | "suggested";

/** The choices of the sidebar, the tiles and the viewer, in the order Settings offers them. */
export const SIDEBAR_SHOWS: readonly SidebarShow[] = ["all", "pinned", "off"];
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

/** As before the setting: all listed in the sidebar, none on the tiles, the suggested ones too in the viewer. */
export const DEFAULT_SHOW: KindShow = { sidebar: "all", tiles: "none", viewer: "suggested" };

/** A stored value as one of the choices; anything else is the default. */
const choice = <V extends string>(choices: readonly V[], value: string | undefined, fallback: V): V =>
  choices.find((c) => c === value) ?? fallback;

/** One kind's stored entry, or the default for a kind never stored. */
function showOf(stored: api.TagShow | undefined): KindShow {
  if (!stored) return DEFAULT_SHOW;
  return {
    sidebar: choice(SIDEBAR_SHOWS, stored.sidebar, DEFAULT_SHOW.sidebar),
    tiles: choice(TILE_SHOWS, stored.tiles, DEFAULT_SHOW.tiles),
    viewer: choice(VIEWER_SHOWS, stored.viewer, DEFAULT_SHOW.viewer),
  };
}

/** The setting as stored, every kind filled in. */
export function displayOf(stored: Readonly<Record<string, api.TagShow | undefined>> | null | undefined): Display {
  const of = (kind: api.TagKind): KindShow => showOf(stored?.[kind]);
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
export const display = (): Display => displayOf(s.info.value?.settings?.tagDisplay);

/** Whether every kind is as it was before the setting. */
export const isDefault = (d: Display): boolean =>
  KINDS.every(
    (k) =>
      d[k].sidebar === DEFAULT_SHOW.sidebar && d[k].tiles === DEFAULT_SHOW.tiles && d[k].viewer === DEFAULT_SHOW.viewer,
  );

/** Stores one kind's change with every other kind as it is. */
export async function setKind(kind: api.TagKind, change: Partial<KindShow>): Promise<void> {
  const now = display();
  await updateSettings({ tagDisplay: { ...now, [kind]: { ...now[kind], ...change } } });
}

/** "Back to the defaults": every kind as before the setting. */
export async function resetDefaults(): Promise<void> {
  await updateSettings({ tagDisplay: displayOf(null) });
}

// ---- pinned tags ----

/** The tags pinned to the top of "Tags in this view", in the owner's order. */
export const pinned = (): readonly number[] => s.info.value?.settings?.sidebarTags ?? [];

/** Stores the pinned tags with their own call; they show once Go has them. */
export async function setPinned(next: readonly number[]): Promise<void> {
  try {
    await api.saveSidebarTags(next);
  } catch (err) {
    s.complain(err);
    return;
  }
  const now = s.info.value;
  if (now) s.info.value = { ...now, settings: { ...now.settings, sidebarTags: [...next] } };
}

export const isPinned = (tag: number): boolean => pinned().includes(tag);

/** Pins a tag last, or unpins it. */
export function togglePin(tag: number): Promise<void> {
  const now = pinned();
  return setPinned(now.includes(tag) ? now.filter((t) => t !== tag) : [...now, tag]);
}

// ---- the sidebar: "Tags in this view" ----

/** The tags of one kind under its heading; `pinnedOnly` when the kind lists only its pinned tags, which then carry the pin. */
export interface KindTags {
  kind: api.TagKind;
  tags: api.TagInView[];
  pinnedOnly: boolean;
}

/** What "Tags in this view" lists: the pinned tags of the kinds listed whole, then the kinds that show, and the kinds hidden here. */
export interface InViewLayout {
  pinned: api.TagInView[];
  groups: KindTags[];
  /** The kinds a file here has that the setting leaves out, in the kind order. */
  hidden: api.TagKind[];
}

/**
 * Lays out the tags in view (ADR 0054). The pinned tags of the kinds set to
 * All come first, in the owner's order; then each kind in the kind order:
 * one set to All with its other tags, one set to Pinned only with its
 * pinned tags alone, in the owner's order. A kind set to Off is named in
 * `hidden`, its pinned tags too, and its tags are listed whole only when
 * `showHidden` (the folded line opened for now).
 */
export function inViewLayout(
  list: readonly api.TagInView[],
  d: Display,
  pins: readonly number[],
  showHidden: boolean,
): InViewLayout {
  const byTag = new Map(list.map((u) => [u.tag, u]));
  const pinsHere = pins.flatMap((id) => byTag.get(id) ?? []);
  const of =
    (kind: api.TagKind) =>
    (u: api.TagInView): boolean =>
      kindOf(u.kind) === kind;
  const out: InViewLayout = {
    pinned: pinsHere.filter((u) => d[kindOf(u.kind)].sidebar === "all"),
    groups: [],
    hidden: [],
  };
  for (const kind of KINDS) {
    const mine = list.filter(of(kind));
    if (mine.length === 0) continue;
    const group = groupOf(kind, d[kind].sidebar, mine, pinsHere.filter(of(kind)), showHidden);
    if (d[kind].sidebar === "off") out.hidden.push(kind);
    if (group) out.groups.push(group);
  }
  return out;
}

/** The group of one kind with tags here: All lists those not pinned (none when all are), Pinned only its pinned ones, Off all of them while shown for now. */
function groupOf(
  kind: api.TagKind,
  choice: SidebarShow,
  mine: readonly api.TagInView[],
  pinnedMine: readonly api.TagInView[],
  showHidden: boolean,
): KindTags | null {
  if (choice === "pinned") return { kind, tags: [...pinnedMine], pinnedOnly: true };
  if (choice === "off") return showHidden ? { kind, tags: [...mine], pinnedOnly: false } : null;
  const rest = mine.filter((u) => !pinnedMine.includes(u));
  return rest.length === 0 ? null : { kind, tags: rest, pinnedOnly: false };
}

/** The hidden kinds' tags are listed for now: the folded "Hidden here" line opened. Forgotten when the app starts again. */
export const hiddenShown = signal(false);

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

/** Whether any tile draws chips: the tiles are then taller by two lines of them. */
export const tilesHaveChips = (d: Display): boolean => KINDS.some((k) => chipsOf(d, k, false));

/** The chips of a file's tile: its confirmed tags, then its suggested ones, of the kinds set to show them, each in the kind order. */
export function tileTags(
  row: Pick<api.FileRow, "tags" | "suggested">,
  tagOf: (id: number) => api.Tag | undefined,
  d: Display,
): TileTag[] {
  const known = (ids: readonly number[] | null): api.Tag[] => (ids ?? []).flatMap((id) => tagOf(id) ?? []);
  const lists = [
    { suggested: false, tags: known(row.tags) },
    { suggested: true, tags: known(row.suggested) },
  ];
  return lists.flatMap(({ suggested, tags }) =>
    KINDS.filter((kind) => chipsOf(d, kind, suggested)).flatMap((kind) =>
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
