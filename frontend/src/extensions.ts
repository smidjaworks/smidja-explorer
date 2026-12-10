// Settings › Extensions (ADR 0072, boards 189 to 201): the one door the
// views use to the list (extensionlist.ts), the page (extensionpage.ts) and
// the dialogs (extensiondialogs.ts), kept up to date through
// extensions.changed. Every change of the owner's is followed by that
// event, so it is the one refresh after a change: the list read again, and
// the calls of the page shown.

import * as api from "./api";
import type { ExtensionNotice } from "./api";
import { byId, load, nameOf, resetList } from "./extensionlist";
import { leave, readCalls } from "./extensionpage";
import { live } from "./live";
import { say } from "./notice";

export * from "./extensiondialogs";
export * from "./extensionlist";
export * from "./extensionpage";

/** Reads the list again, then the calls of the page shown, if one is. */
export async function refresh(): Promise<void> {
  await load();
  await readCalls();
}

/** A notice of extensions.changed: an extension switched off after failing, said as a toast wherever the owner is. */
function heard(notice: ExtensionNotice | null): void {
  void refresh().then(() => {
    if (notice?.code !== "switched_off") return;
    const e = byId(notice.extension);
    say({ kind: "extensionOff", id: notice.extension, name: e ? nameOf(e) : notice.extension });
  });
}

/** For the tests: no page shown, and the notice of a crash may be said again. */
export function reset(): void {
  leave();
  resetList();
}

live("extensions", {
  listen: () => {
    void api.onExtensionsChanged(heard); // the one listener, for the whole app
    void refresh(); // the notice of a crash is in the list, so it is read at the start
  },
  readAgain: () => void refresh(),
});
