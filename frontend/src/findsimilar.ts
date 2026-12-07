// Find similar from any picture (ADR 0055 §1, design board 71): the one
// command every screen calls with its files and, when it has one, the
// folder for the scope; and whether it can run. Without an image
// similarity model in use, or on files the model has not read yet, the
// menu's line and the tile's button stay disabled with the reason, and
// Shift+S says it in a toast. What Go said of each file is kept until the
// backlog reads more or the models change.

import { signal } from "@preact/signals";
import * as api from "./api";
import { featureLook } from "./gpupack";
import * as models from "./models";
import { say } from "./notice";
import { openSimilar } from "./tabs";
import { live } from "./live";

/**
 * Why Find similar cannot run: no supported graphics card (the model
 * features are off, ADR 0047 §16), no image similarity model in use, or none
 * of the files read by it yet. The search with an outside image (board 72)
 * says the card's reason in the same words.
 */
export type Block = "noCard" | "noModel" | "notRead";

/** Whether the model features are off on this computer: no supported NVIDIA card, driver or runtime, as Models says. Unknown until Models is read. */
export function cardOff(): boolean {
  const features = models.state.value?.features;
  return features !== undefined && featureLook(features) !== "on";
}

/** What Go said: whether the model is in use (null until asked), and of each file asked about, whether it is read. */
export interface Known {
  inUse: boolean | null;
  read: ReadonlyMap<number, boolean>;
}

const nothing = (): Known => ({ inUse: null, read: new Map() });

/** What is known so far. */
export const known = signal<Known>(nothing());

/** The files asked about in this turn, sent together. */
const asking = new Set<number>();
let queued = false;

/** Asks Go about the files not known yet, together once the turn ends. */
function need(files: readonly number[]): void {
  const k = known.value;
  for (const f of files) if (!k.read.has(f)) asking.add(f);
  if (asking.size === 0 || queued) return;
  queued = true;
  queueMicrotask(() => void ask());
}

/** Sends the files gathered; a failure leaves them unknown, the button usable, and the tab says why. */
async function ask(): Promise<void> {
  queued = false;
  const files = [...asking];
  asking.clear();
  try {
    const got = await api.similarReady(files);
    const read = new Set(got.read);
    const next = new Map(known.value.read);
    for (const f of files) next.set(f, read.has(f));
    known.value = { inUse: got.inUse, read: next };
  } catch {
    // unknown stays usable: the tab of board 25 explains a failure
  }
}

/** Whether a file can be found from at all: an image that is there. A file of another kind or gone has no line and no button. */
export const offered = (row: api.FileRow): boolean => row.kind === "image" && !row.missing;

/** The files Find similar is offered on: those whose row is not known yet, and the images that are there. */
export function findable(files: readonly number[], rows: readonly api.FileRow[]): number[] {
  const byId = new Map(rows.map((r) => [r.id, r]));
  return files.filter((f) => {
    const r = byId.get(f);
    return r === undefined || offered(r);
  });
}

/** Why Find similar on these files cannot run; undefined while it can, or while Go has not said yet. Asks about the files not known. */
export function blockOf(files: readonly number[]): Block | undefined {
  if (cardOff()) return "noCard";
  const k = known.value;
  if (k.inUse === false) return "noModel";
  need(files);
  if (files.length > 0 && files.every((f) => k.read.get(f) === false)) return "notRead";
  return undefined;
}

/** How often the files not read are asked about again while the backlog works. */
const AGAIN_MS = 5000;
let again = 0;

/** The backlog moved: the files not read are asked about again, at most every five seconds. */
export function readMore(now: number = Date.now()): void {
  if (now - again < AGAIN_MS) return;
  again = now;
  const k = known.value;
  const kept = [...k.read].filter(([, read]) => read);
  if (kept.length < k.read.size) known.value = { inUse: k.inUse, read: new Map(kept) };
}

/** The models changed: everything is asked again. */
export function forget(): void {
  known.value = nothing();
}

/** The folder a file is in; none when it cannot be read, which leaves the whole library as the scope. */
async function folderOf(file: number): Promise<api.SimilarFolder> {
  try {
    return await api.similarFolder(file);
  } catch {
    return { dir: 0, name: "" };
  }
}

/**
 * Find similar on one file, "Find images like these" on several, from any
 * screen: board 25's tab opens after the active one, the screen it came from
 * left as it was. The scope's folder is the one given, else the one the first
 * file is in. While it cannot run, a toast says why and nothing opens.
 */
export const findSimilarOf = (rows: readonly api.FileRow[], folder?: api.SimilarFolder): Promise<void> =>
  findSimilarOfFiles(
    rows.map((r) => r.id),
    rows,
    folder,
  );

/**
 * findSimilarOf for files of which the screen may not have every row yet,
 * such as a selection of the whole folder: a file whose row is known is left
 * out when it is no image or is gone.
 */
export async function findSimilarOfFiles(
  asked: readonly number[],
  rows: readonly api.FileRow[],
  folder?: api.SimilarFolder,
): Promise<void> {
  const byId = new Map(rows.map((r) => [r.id, r]));
  const files = findable(asked, rows);
  const first = files[0];
  if (first === undefined) return;
  const block = blockOf(files);
  if (block) {
    say({ kind: "similarOff", block });
    return;
  }
  const dir = folder ?? (await folderOf(first));
  const name = files.length === 1 ? (byId.get(first)?.name ?? "") : "";
  const picked = files.map((f) => byId.get(f)).filter((r): r is api.FileRow => r !== undefined);
  openSimilar({ files, name, dir: dir.dir, dirName: dir.name, rows: picked });
}

/** Shift+S, without Ctrl or Alt: S alone is favourites (board 41). */
export const isFindKey = (e: KeyboardEvent): boolean =>
  e.shiftKey && !e.ctrlKey && !e.altKey && !e.metaKey && e.key.toLowerCase() === "s";

/** Forgets everything; for the tests. */
export function reset(): void {
  asking.clear();
  queued = false;
  again = 0;
  known.value = nothing();
}

/** Listens to the backlog and the models (board 71). */
export function listen(): void {
  api.onJobsProgress(() => readMore());
  api.onModelsChanged(forget);
}

// Kept up to date with Go (live.ts).
live("findsimilar", { listen, readAgain: forget, after: ["jobs", "queuelines", "outside", "models"] });
