// The question before a download (boards 9 and 46): the entry's licences,
// each with its plain line and its text on request, accepted together by
// "Accept and download". The first model asks for the GPU pack first, then
// for itself; nothing downloads without its own acceptance. The same
// dialog shows an installed model's licences to read.

import { signal } from "@preact/signals";
import * as api from "./api";
import type { LicenceText, Model } from "./api";
import { packNeeded, packOf } from "./gpupack";
import * as models from "./models";

/** What the dialog asks: the entries still to accept, first shown first; or one entry's licences to read. */
export interface Asking {
  ids: readonly string[];
  read: boolean;
}
export const asking = signal<Asking | null>(null);
/** The licence parts whose text is open, by entry and part. */
export const open = signal<ReadonlySet<string>>(new Set());
/** The texts read so far, by entry and part. */
export const texts = signal<ReadonlyMap<string, LicenceText>>(new Map());
/** Why a text could not be read; null when it was. */
export const failed = signal<api.ApiError | null>(null);

/** The key of an entry's licence part. */
export const partKey = (id: string, part: string): string => `${id}/${part}`;

/** The entry the dialog asks about now. */
export function current(): Model | undefined {
  const id = asking.value?.ids[0];
  return id === undefined ? undefined : models.byId(id);
}

function start(ids: readonly string[], read: boolean): void {
  open.value = new Set();
  failed.value = null;
  asking.value = { ids, read };
}

/** Asks before an entry downloads; the first model asks for the pack before itself. */
export function ask(id: string): void {
  const all = models.list();
  const pack = packOf(all);
  const first = pack && pack.id !== id && byKind(id) === "model" && packNeeded(all) && !models.isWaiting(pack.id);
  start(first ? [pack.id, id] : [id], false);
}

const byKind = (id: string): string => models.byId(id)?.kind ?? "";

/** Shows an installed entry's licences to read. */
export function read(id: string): void {
  start([id], true);
}

/** Opens or closes a part's text, reading it the first time. */
export async function toggle(id: string, part: string): Promise<void> {
  const key = partKey(id, part);
  const next = new Set(open.value);
  if (next.delete(key)) {
    open.value = next;
    return;
  }
  if (!texts.value.has(key) && !(await fetchText(id, part))) return;
  next.add(key);
  open.value = next;
}

async function fetchText(id: string, part: string): Promise<boolean> {
  return api.failInto(failed, async () => {
    const text = await api.licenceText(id, part);
    texts.value = new Map(texts.value).set(partKey(id, part), text);
  });
}

/** "Accept and download": the entry downloads, or waits for the one that runs; the next question follows. */
export async function accept(): Promise<void> {
  const a = asking.value;
  const m = current();
  if (!a || !m) return;
  const rest = a.ids.slice(1);
  if (rest.length > 0) start(rest, false);
  else asking.value = null;
  await models.download(m.id, m.licenceKey);
}

/** Closes the dialog; nothing downloads. */
export function cancel(): void {
  asking.value = null;
}
