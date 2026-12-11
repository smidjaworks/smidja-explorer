// Install from a source (board 209): the package downloaded and checked
// against the source's list by Go, then the same review as a file: a new
// extension is added off and gets board 190's review (Cancel takes it
// back), an update gets board 192's (Cancel drops the download). Nothing
// installs without the review.

import { signal } from "@preact/signals";
import * as api from "./api";
import { reviewInstalled } from "./extensiondialogs";
import { openUpdate } from "./extensionupdates";
import { marketChange } from "./market";

/** The item whose package is being downloaded and checked; null while none is. */
export interface Installing {
  source: string;
  name: string;
}
export const installing = signal<Installing | null>(null);

/** Downloads a version ("" the one offered) and opens its review; a refusal shows in the section. */
export async function install(source: string, name: string, version = ""): Promise<boolean> {
  if (installing.value !== null) return false;
  installing.value = { source, name };
  try {
    return await marketChange(async () => {
      const review = await api.reviewMarketItem(source, name, version);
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

/** Whether this item's package is on its way. */
export const isInstalling = (source: string, name: string): boolean =>
  installing.value?.source === source && installing.value.name === name;
