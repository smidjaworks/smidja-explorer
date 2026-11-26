// The toast: what just happened, shown for a few seconds.

import { signal } from "@preact/signals";

/** What just happened, for the toast: paths copied, files moved to the recycle bin, files left alone, missing files removed or found again, copies of a duplicate moved to the recycle bin. */
export interface Counted {
  kind: "copied" | "deleted" | "skipped" | "removed" | "back" | "duplicates";
  count: number;
}

/** A file or folder renamed: its new name. */
export interface Renamed {
  kind: "renamed";
  name: string;
}

/** Files copied or moved into a folder: how many, and the folder, which Show opens. */
export interface Transferred {
  kind: "copiedTo" | "movedTo";
  count: number;
  dest: string;
  dir: number;
}

/** The data folder was moved, on the first start after it. */
export interface DataMoved {
  kind: "dataMoved";
}

/** A move of the data folder did not happen, on the first start after it. */
export interface DataNotMoved {
  kind: "dataNotMoved";
}

/** A tag answered in the review screen (board 4): its name and on how many files. */
export interface Reviewed {
  kind: "confirmedTag" | "rejectedTag";
  name: string;
  count: number;
}

/** A name no longer ignored (board 38): the library is merged again. */
export interface Unignored {
  kind: "unignored";
  name: string;
}

export type Notice = Counted | Renamed | Transferred | DataMoved | DataNotMoved | Reviewed | Unignored;

export const notice = signal<Notice | null>(null);

/** How long a toast stays. */
export const NOTICE_MS = 3000;
let fading: ReturnType<typeof setTimeout> | undefined;

/** Shows a toast, in place of the one that is there. */
export function say(next: Notice): void {
  notice.value = next;
  clearTimeout(fading);
  fading = setTimeout(() => (notice.value = null), NOTICE_MS);
}
