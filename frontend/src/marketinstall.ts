// Install from a source (board 209): the package downloaded and checked
// against the source's list by Go, its bytes shown as they come with
// Cancel, then the same review as a file: a new extension is added off and
// gets board 190's review (Cancel takes it back), an update gets board
// 192's (Cancel drops the download). Nothing installs without the review.
// A download that stops short, while its page is open, stays on its row
// (board 209): the source not answering, paused where it stopped (Try
// again goes on from there: Go keeps the bytes), or the package refused.

import { signal } from "@preact/signals";
import * as api from "./api";
import type { ExtensionReview, MarketItemDetails } from "./api";
import { reviewInstalled } from "./extensiondialogs";
import { openUpdate } from "./extensionupdates";
import { whenFree } from "./dialogsession";
import { live } from "./live";
import { item, marketChange } from "./market";

/** The item whose package is being downloaded and checked, its version ("" the one offered), with the bytes come of its size (0 until Go tells it); null while none is. */
export interface Installing {
  source: string;
  name: string;
  version: string;
  got: number;
  size: number;
}
export const installing = signal<Installing | null>(null);

/** A download that stopped short of its review, kept on its row with how far it came and why; null while none is. */
export interface DownloadFailed extends Installing {
  error: api.ApiError;
}
export const failed = signal<DownloadFailed | null>(null);

/** The refusals of the download itself, said on its row: the source stopped answering, the bytes not the package listed, its check. */
const ROW_REASONS: readonly string[] = ["market_unreachable", "market_package", "extension_refused"];

/** Whether the item's page is open: only there has the download a row to keep its failure on. */
const onPage = (source: string, name: string): boolean => item.value?.source === source && item.value.name === name;

/** Keeps a download's failure on its row when it has one; false when it is said in the section instead. */
function keptOnRow(source: string, name: string, version: string, error: api.ApiError): boolean {
  if (!ROW_REASONS.includes(error.reason ?? "") || !onPage(source, name)) return false;
  const i = installing.value;
  failed.value = { source, name, version, got: i?.got ?? 0, size: i?.size ?? 0, error };
  return true;
}

/** Downloads a version ("" the one offered); null when it was cancelled, or its failure is kept on its row. */
async function download(source: string, name: string, version: string): Promise<ExtensionReview | null> {
  try {
    return await api.reviewMarketItem(source, name, version);
  } catch (err) {
    const error = api.toApiError(err);
    if (error.reason === "market_canceled" || keptOnRow(source, name, version, error)) return null;
    throw err;
  }
}

/** Forgets a download's failure: its page was left. */
export const dropFailed = (): void => {
  failed.value = null;
};

/** Downloads a version ("" the one offered) and opens its review; a refusal shows over the tab. One runs at a time: the others are locked meanwhile (otherInstalling). */
export async function install(source: string, name: string, version = ""): Promise<boolean> {
  if (installing.value !== null) return false;
  const before = failed.value;
  failed.value = null;
  const same = before?.source === source && before.name === name && before.version === version;
  installing.value = { source, name, version, got: same ? before.got : 0, size: same ? before.size : 0 };
  try {
    return await marketChange(async () => {
      const review = await download(source, name, version);
      if (review === null) return;
      if (review.case !== "new") {
        await whenFree();
        openUpdate(review, { source, name });
        return;
      }
      await reviewInstalled(await api.installMarketItem(source, name, []), review.checks);
    });
  } finally {
    installing.value = null;
  }
}

/** The version a download on the item's page is of, and its size: what Go told, else the size the item lists for that version. */
export function downloadOf(i: MarketItemDetails, d: Installing): { version: string; size: number } {
  const version = d.version === "" ? i.version : d.version;
  if (d.size > 0) return { version, size: d.size };
  const listed = i.versions.find((v) => v.version === version)?.size;
  return { version, size: listed ?? (version === i.version ? i.size : 0) };
}

/** Cancel on the download's row: Go stops the request; nothing is kept. */
export async function cancelInstall(): Promise<void> {
  const i = installing.value;
  if (i === null) return;
  await marketChange(() => api.cancelMarketItem(i.source, i.name));
}

/** Whether this item's package is on its way. */
export const isInstalling = (source: string, name: string): boolean =>
  installing.value?.source === source && installing.value.name === name;

/** Whether another item's package is on its way: this one cannot be installed until it ends. */
export const otherInstalling = (source: string, name: string): boolean =>
  installing.value !== null && !isInstalling(source, name);

/** The bytes of the download under way, as Go tells them. */
function heard(d: api.MarketDownload): void {
  const i = installing.value;
  if (i?.source === d.source && i.name === d.name) installing.value = { ...i, got: d.got, size: d.size };
}

live("marketinstall", { listen: () => void api.onMarketDownload(heard) });
