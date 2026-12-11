// Install from a source (board 209): the package downloaded and checked
// against the source's list by Go, its bytes shown as they come with
// Cancel, then the same review as a file: a new extension is added off and
// gets board 190's review (Cancel takes it back), an update gets board
// 192's (Cancel drops the download). Nothing installs without the review.

import { signal } from "@preact/signals";
import * as api from "./api";
import type { ExtensionReview } from "./api";
import { reviewInstalled } from "./extensiondialogs";
import { openUpdate } from "./extensionupdates";
import { live } from "./live";
import { marketChange } from "./market";

/** The item whose package is being downloaded and checked, with the bytes come of its size; null while none is. */
export interface Installing {
  source: string;
  name: string;
  got: number;
  size: number;
}
export const installing = signal<Installing | null>(null);

/** Whether an error is the download's Cancel: said by nothing, the row just goes. */
const cancelled = (err: unknown): boolean => api.toApiError(err).reason === "market_canceled";

/** Downloads a version ("" the one offered); null when it was cancelled. */
async function download(source: string, name: string, version: string): Promise<ExtensionReview | null> {
  try {
    return await api.reviewMarketItem(source, name, version);
  } catch (err) {
    if (cancelled(err)) return null;
    throw err;
  }
}

/** Downloads a version ("" the one offered) and opens its review; a refusal shows in the section. */
export async function install(source: string, name: string, version = ""): Promise<boolean> {
  if (installing.value !== null) return false;
  installing.value = { source, name, got: 0, size: 0 };
  try {
    return await marketChange(async () => {
      const review = await download(source, name, version);
      if (review === null) return;
      if (review.case !== "new") {
        openUpdate(review, { source, name });
        return;
      }
      await reviewInstalled(await api.installMarketItem(source, name, []));
    });
  } finally {
    installing.value = null;
  }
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

/** The bytes of the download under way, as Go tells them. */
function heard(d: api.MarketDownload): void {
  const i = installing.value;
  if (i?.source === d.source && i.name === d.name) installing.value = { ...i, got: d.got, size: d.size };
}

live("marketinstall", { listen: () => void api.onMarketDownload(heard) });
