// Compare (design board 220): two to four picked files side by side, each
// in a pane on the viewer's picture surface with a zoom of its own
// (viewzoom.zoomOf). "Zoom and move together" is on at first: a zoom or a
// drag in one pane is followed by each other, in proportion (zoom.follow).
// One pane is active: the toolbar's zoom, Enter and the More menu act on
// it. It lies over the browser in the tab it was opened in, like the
// viewer, and Escape goes back with the picked kept. It changes no file.

import { batch, effect, signal } from "@preact/signals";
import * as api from "./api";
import { handle } from "./commands";
import { findSimilarOf } from "./findsimilar";
import { t } from "./i18n";
import { live } from "./live";
import { say } from "./notice";
import * as rows from "./rows";
import * as sel from "./selection";
import * as shellcalls from "./shellcalls";
import * as s from "./state";
import * as tabs from "./tabs";
import { turnedSize, asTurn } from "./transform";
import * as v from "./viewer";
import { dpr, zoomOf, type Zoom } from "./viewzoom";
import * as z from "./zoom";
import type { PointerTarget } from "./views/stagePointer";

/** How many files Compare takes (board 220, D2). */
export const FEWEST = 2;
export const MOST = 4;

/** The files compared, in the order picked; empty while Compare is closed. */
export const files = signal<readonly number[]>([]);
/** The pane the toolbar acts on. */
export const active = signal(0);
/** Zoom and move together (L): on at first (D3). */
export const together = signal(true);
/** Only the facts that differ (D). */
export const onlyDiffer = signal(false);
/** Without colour (G), in every pane. */
export const grey = signal(false);
/** The pictures' own sizes, once each has loaded, by file. */
export const naturals = signal<ReadonlyMap<number, z.Size>>(new Map());
/** The details of the files compared (path, tags, MD5), by file, once read. */
export const details = signal<ReadonlyMap<number, api.FileDetail>>(new Map());

/** Each file's zoom, made when Compare opens on it. */
let zooms = new Map<number, Zoom>();
/** The files before the last was taken out with one left: Undo brings them back (board 220, 5). */
let before: readonly number[] = [];

export const isOpen = (): boolean => files.value.length > 0;

/** Whether this many picked files can be compared. */
export const takes = (count: number): boolean => count >= FEWEST && count <= MOST;

/** Why Compare is greyed for this many picked files; undefined while it takes them. */
export const offReason = (count: number): string | undefined =>
  takes(count) ? undefined : t("comparePicked.off", { count });

/** The row of a file, once read. */
export const rowOf = (id: number): api.FileRow | undefined => rows.row(id);

/** Reads the details of the files compared; a file whose read fails keeps its row's facts. */
function readDetails(ids: readonly number[]): void {
  for (const id of ids) {
    void api.detail(id).then(
      (d) => {
        if (!files.value.includes(id)) return;
        details.value = new Map(details.value).set(id, d);
      },
      () => undefined,
    );
  }
}

/** Opens Compare on the files picked, from the selection bar, a file's menu or C; nothing for fewer than 2 or more than 4. */
export function open(ids: readonly number[]): void {
  if (!takes(ids.length)) return;
  zooms = new Map(ids.map((id) => [id, zoomOf()]));
  batch(() => {
    files.value = [...ids];
    active.value = 0;
    naturals.value = new Map();
    details.value = new Map();
  });
  rows.need(ids);
  readDetails(ids);
}

/** Files are hidden this moment, or were since: those compared go, and with fewer than two left Compare closes. */
function without(gone: (id: number) => boolean): void {
  const kept = files.value.filter((id) => !gone(id));
  if (kept.length === files.value.length) return;
  batch(() => {
    files.value = kept.length < FEWEST ? [] : kept;
    active.value = 0;
  });
}

/** Asks which of the files compared may still be shown. */
async function askAgain(): Promise<void> {
  if (!isOpen()) return;
  try {
    const still = new Set((await api.rows([...files.value])).map((r) => r.id));
    without((id) => !still.has(id));
  } catch {
    close();
  }
}

// Kept up to date with Go (live.ts).
live("compare", {
  onHiding: (gone) => without((id) => gone({ id, nsfw: rowOf(id)?.nsfw ?? "" })),
  onNsfw: () => void askAgain(),
});

/** Back to the grid, the picked as they were. */
export function close(): void {
  files.value = [];
}

/** A pane's zoom; a fresh one for a file not compared. */
export const zoomAt = (id: number): Zoom => zooms.get(id) ?? zoomOf();

/** The picture of a file as drawn, turned as kept; null until it has loaded. */
export function pictureOf(id: number): z.Size | null {
  const natural = naturals.value.get(id);
  return natural ? turnedSize(natural, asTurn(rowOf(id)?.turn ?? 0)) : null;
}

/** A pane's picture loaded: its own size; it follows the active one while they go together. */
export function measured(id: number, size: z.Size): void {
  naturals.value = new Map(naturals.value).set(id, size);
  const lead = files.value[active.value];
  if (together.value && lead !== undefined && lead !== id) followInto(lead, id);
}

/** The zoom of one file follows another's, in proportion. */
function followInto(lead: number, id: number): void {
  const from = pictureOf(lead);
  const to = pictureOf(id);
  if (!from || !to) return;
  const zl = zoomAt(lead);
  const zo = zoomAt(id);
  const next = z.follow(
    { picture: from, stage: zl.stage.value, mode: zl.mode.value, scale: zl.scale(from), pan: zl.panNow(from) },
    { picture: to, stage: zo.stage.value },
    dpr(),
  );
  batch(() => {
    zo.mode.value = next.mode;
    zo.custom.value = next.scale;
    zo.pan.value = next.pan;
  });
}

/** Every other pane follows this file's zoom, while they go together. */
function followFrom(lead: number): void {
  if (!together.value) return;
  for (const id of files.value) if (id !== lead) followInto(lead, id);
}

/** Does something to one pane's zoom, then the others follow. */
function act(id: number, change: (zoom: Zoom, picture: z.Size) => void): void {
  const picture = pictureOf(id);
  if (!picture) return;
  change(zoomAt(id), picture);
  followFrom(id);
}

/** The file of the active pane. */
export const activeFile = (): number | undefined => files.value[active.value];

/** Fit, Fill or 100%: on the active pane, and each with it while together. */
export function setMode(mode: Exclude<z.ZoomMode, "custom">): void {
  const id = activeFile();
  if (id !== undefined) act(id, (zoom) => zoom.setMode(mode));
}

/** + and −: a step on the active pane. */
export function zoomStep(by: 1 | -1): void {
  const id = activeFile();
  if (id !== undefined) act(id, (zoom, picture) => (by > 0 ? zoom.zoomIn(picture) : zoom.zoomOut(picture)));
}

/** What the pointer does on a pane: the pane becomes the active one, and the others follow what it does. */
export function paneTarget(id: number): PointerTarget {
  return {
    picture: () => pictureOf(id),
    pressed: () => choose(files.value.indexOf(id)),
    zoom: {
      larger: (picture) => zoomAt(id).larger(picture),
      wheel: (_picture, deltaY, at) => act(id, (zoom, picture) => zoom.wheel(picture, deltaY, at)),
      panBy: (_picture, by) => act(id, (zoom, picture) => zoom.panBy(picture, by)),
      toggleFull: (_picture, at) => act(id, (zoom, picture) => zoom.toggleFull(picture, at)),
    },
  };
}

/** A pane chosen: by a click, or Left and Right. */
export function choose(index: number): void {
  if (index >= 0 && index < files.value.length) active.value = index;
}

/** Left and Right: the pane before or after; the ends stop it. */
export const step = (by: -1 | 1): void => choose(active.value + by);

/** L: zoom and move together, or each alone; turned on, the others follow the active pane. */
export function setTogether(on: boolean): void {
  together.value = on;
  const id = activeFile();
  if (on && id !== undefined) followFrom(id);
}

/** Takes a file out: the rest stay side by side, the active file still active (the one after it when it was taken out); with one left, Compare closes on it picked, and the toast's Undo brings the comparison back. */
export function takeOut(id: number): void {
  const left = files.value.filter((f) => f !== id);
  if (left.length >= FEWEST) {
    const kept = left.indexOf(activeFile() ?? id);
    batch(() => {
      files.value = left;
      active.value = kept >= 0 ? kept : Math.min(active.value, left.length - 1);
    });
    return;
  }
  before = files.value;
  close();
  const at = left[0] === undefined ? -1 : s.ids.value.indexOf(left[0]);
  if (at >= 0) s.selection.value = sel.only(s.dirs().length + at);
  say({ kind: "compareClosed" });
}

/** Undo of the toast after Compare closed on one file: the comparison back as it was. */
export function openAgain(): void {
  if (before.length > 0) open(before);
}

/** Enter: the active file in the viewer, over Compare, walking the files compared; closed, its pane is the active one. */
export function openInViewer(): void {
  const id = activeFile();
  if (id === undefined) return;
  const listed = files.value;
  v.openOver(
    {
      ids: () => listed,
      mode: "full",
      rows: listed.map(rowOf).filter((r): r is api.FileRow => r !== undefined),
      closed: (shown) => choose(files.value.indexOf(shown)),
    },
    id,
  );
}

/** The More menu's Show in Explorer, on the active file. */
export function reveal(): void {
  const id = activeFile();
  if (id !== undefined) void shellcalls.revealFile(id);
}

/** The More menu's Find similar, on the active file, in a new tab; Compare closes. */
export function findSimilar(): void {
  const id = activeFile();
  const row = id === undefined ? undefined : rowOf(id);
  const dir = s.location.value?.dir;
  if (!row) return;
  close();
  void findSimilarOf([row], dir ? { dir: dir.id, name: dir.name } : undefined);
}

handle("compare", {
  previous: () => step(-1),
  next: () => step(1),
  fit: () => setMode("fit"),
  fill: () => setMode("fill"),
  full: () => setMode("full"),
  zoomIn: () => zoomStep(1),
  zoomOut: () => zoomStep(-1),
  together: () => setTogether(!together.value),
  differ: () => void (onlyDiffer.value = !onlyDiffer.value),
  grey: () => void (grey.value = !grey.value),
  open: openInViewer,
  back: close,
});

// Compare belongs to the tab it was opened in: it closes when another tab is shown.
let shownTab = tabs.active.peek();
effect(() => {
  const now = tabs.active.value;
  if (now !== shownTab && files.peek().length > 0) close();
  shownTab = now;
});
