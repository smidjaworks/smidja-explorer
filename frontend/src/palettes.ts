// The colour palettes the screens show (ADR 0057): the strip under each
// tile while a colour is searched (board 78), asked for the rows on screen
// only as the matches of words are; how many images have theirs, for the
// banner while the palette job reads them; the palette of the file the
// viewer shows (board 79), asked again while the job has not reached it.

import { effect, signal, untracked } from "@preact/signals";
import * as api from "./api";
import { formatPercent, t } from "./i18n";
import { latest } from "./latest";
import { lines } from "./queuelines";
import * as similar from "./similar";
import * as s from "./state";
import * as problem from "./problem";
import type { StripColour } from "./ui";
import { live } from "./live";

// ---- the strips under the tiles ----

const held = new Map<number, api.FilePalette>();
const asked = new Set<number>();
let heldFor = "";
/** Goes up when palettes arrive, so the tiles draw again. */
export const palettesVersion = signal(0);

/** The palettes held are for another search than the one on screen: they go. */
function followText(text: string): void {
  if (text === heldFor) return;
  heldFor = text;
  held.clear();
  asked.clear();
  palettesVersion.value++;
}

/** Asks for the palettes of these rows, for the rows on screen only and only while a colour is searched; each row once for the text listed. */
export function needPalettes(ids: readonly number[]): void {
  const { search, text } = s.searched.value;
  followText(search.colours ? text : "");
  if (!search.colours) return;
  const missing = ids.filter((id) => !held.has(id) && !asked.has(id));
  if (missing.length === 0) return;
  for (const id of missing) asked.add(id);
  api
    .palettes(missing, text)
    .then((got) => {
      if (text !== heldFor) return;
      for (const p of got) held.set(p.file, p);
      palettesVersion.value++;
    })
    .catch((err: unknown) => {
      for (const id of missing) asked.delete(id);
      problem.complain(err);
    });
}

/** The palette of a row while a colour is searched; undefined while not known, or with no colour searched. */
export function rowPalette(id: number): api.FilePalette | undefined {
  void palettesVersion.value;
  const { search, text } = s.searched.value;
  if (!search.colours || text !== heldFor) return undefined;
  return held.get(id);
}

/** A share in thousandths as a percentage: "38%". */
export const shareText = (share: number): string => formatPercent(share / 1000);

/** A palette as a strip's bands, each named by its code and share. */
export const stripOf = (swatches: readonly api.PaletteSwatch[]): StripColour[] =>
  swatches.map((sw) => ({
    hex: sw.hex,
    share: sw.share,
    title: t("palette.band", { hex: sw.hex, share: shareText(sw.share) }),
  }));

// ---- how many images have theirs ----

/** How many images get a palette and how many have theirs; null until read. */
export const coverage = signal<api.PaletteCoverage | null>(null);

const coverageReads = latest();

/** Reads how many images have their palette: when a colour is searched, and as the palette job works. */
export function readCoverage(): void {
  void coverageReads.read(
    api.paletteCoverage,
    (c) => (coverage.value = c),
    () => undefined,
  );
}

/** The palette job's line in the Queue; undefined until the lines are read. */
export const paletteLine = (): api.JobStatus | undefined => lines.value.find((l) => l.kind === "palette");

/** "The colours of N of M images are read so far": while the job has images left; null once every image has its palette, or until known. */
export function readSoFar(): string | null {
  const c = coverage.value;
  if (!c || c.read >= c.images) return null;
  return t("colour.partly", { read: c.read, count: c.images });
}

/** The banner of a colour search (board 78): how many palettes are read, while a colour is searched. */
export const partlyText = (): string | null => (s.searched.value.search.colours ? readSoFar() : null);

// ---- the viewer's palette ----

/** What the viewer's Colours shows for its file: the palette, or that it could not be loaded. */
export interface Shown {
  file: number;
  palette: api.FilePalette | null;
  failed: boolean;
}

/** The palette of the file the viewer shows; null until read. */
export const shown = signal<Shown | null>(null);

let wanted: number | undefined;
const reads = latest();

/** Reads the palette of a file; only the newest read is taken, and only while the file is wanted. */
function fetchFor(id: number): void {
  void reads.read(
    () => api.palette(id),
    (palette) => {
      if (wanted === id) shown.value = { file: id, palette, failed: false };
    },
    () => {
      if (wanted === id) shown.value = { file: id, palette: null, failed: true };
    },
  );
}

/** Reads the palette of the file the viewer now shows; a file that is no image has none to read. */
export function read(id: number): void {
  if (wanted === id) return;
  wanted = id;
  shown.value = null;
  fetchFor(id);
}

/** The viewer closed: nothing is wanted. */
export function forget(): void {
  wanted = undefined;
  shown.value = null;
  reads.drop();
}

/** Asks again for the palette of the file shown: after it failed (Try again), or as the job works while it has none yet. */
export function readAgain(): void {
  if (wanted !== undefined) fetchFor(wanted);
}

/** The palette job moved on: a file shown without its palette is asked again, and the count of the banner read again. */
export function jobMoved(): void {
  const now = shown.value;
  if (wanted !== undefined && now?.file === wanted && now.palette && !now.palette.made) fetchFor(wanted);
  if (s.searched.value.search.colours || anyPaletteTab()) readCoverage();
  similar.paletteJobMoved();
}

/** A Like this palette tab is open: its banner counts the palettes read too. */
const anyPaletteTab = (): boolean => [...similar.searches.value.values()].some((x) => x.palette !== undefined);

/** Follows the palette job: each step of it asks again what waits on it. Returns the function that stops it. */
export function listen(): () => void {
  let done = -1;
  const stopJob = effect(() => {
    const line = paletteLine();
    const now = line ? line.done + line.total : -1;
    if (now === done) return;
    done = now;
    untracked(jobMoved);
  });
  const stopSearch = effect(() => {
    if (s.searched.value.search.colours) untracked(readCoverage);
  });
  return () => {
    stopJob();
    stopSearch();
  };
}

// Kept up to date with Go (live.ts).
live("palettes", { listen });
