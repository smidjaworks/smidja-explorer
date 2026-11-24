// The toast: what just happened, shown for a few seconds.

import { signal } from "@preact/signals";

/** What just happened, for the toast: paths copied, files moved to the recycle bin, files left alone. */
export interface Counted {
  kind: "copied" | "deleted" | "skipped";
  count: number;
}

/** A file or folder renamed: its new name. */
export interface Renamed {
  kind: "renamed";
  name: string;
}

export type Notice = Counted | Renamed;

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
