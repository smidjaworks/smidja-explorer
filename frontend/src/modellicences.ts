// About › Licences, "Downloaded models and runtime" (board 17): a row per
// licence part of each installed model and of the pack, read from the
// models folder; with the folder away, the rows the library keeps,
// greyed. A row opens its licence with its text.

import { signal } from "@preact/signals";
import * as api from "./api";
import type { DownloadedLicence } from "./api";

/** The rows; null until they are read. */
export const rows = signal<readonly DownloadedLicence[] | null>(null);
/** Why they could not be read; null when they were. */
export const failed = signal<api.ApiError | null>(null);
/** The row open, by its key; empty when none. */
export const opened = signal("");
/** The open row's text. */
export const text = signal("");

/** A row's key: its entry and part. */
export const keyOf = (r: DownloadedLicence): string => `${r.id}/${r.part}`;

/** Reads the rows. */
export async function load(): Promise<void> {
  if (await api.failInto(failed, async () => (rows.value = await api.downloadedLicences()))) failed.value = null;
}

/** Whether the models folder is away: its rows come from the library, greyed. */
export const away = (list: readonly DownloadedLicence[]): boolean => list.some((r) => r.missing);

/** Opens a row with its text, or closes it when it is open. */
export async function toggle(r: DownloadedLicence): Promise<void> {
  const key = keyOf(r);
  if (opened.value === key) {
    opened.value = "";
    return;
  }
  text.value = "";
  opened.value = key;
  if (r.missing) return;
  await api.failInto(failed, async () => (text.value = (await api.licenceText(r.id, r.part)).text));
}
