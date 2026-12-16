// The videos (ADR 0082, boards 253 to 255): why one has no picture, the
// address of its still in the viewer, and the ffmpeg that reads them, as
// Settings › Thumbnails shows it. Nothing here plays one.

import { signal } from "@preact/signals";
import * as api from "./api";
import type { FileRow } from "./api";
import { live } from "./live";
import { failedPictures, pictureFailed, thumbUrl } from "./picture";
import * as problem from "./problem";
import { reread } from "./rows";

export const isVideo = (r: Pick<FileRow, "kind">): boolean => r.kind === "video";

/** Why a video has no picture: no ffmpeg, not reached yet, damaged, or sound alone. */
export type Unframed = "no_tool" | "waiting" | "unreadable" | "none";

/** The address of a video's still in the viewer, the large thumbnail; undefined while it has none or it failed. */
export function stillUrl(r: FileRow, failures: ReadonlySet<string> = failedPictures.value): string | undefined {
  if (r.thumbV === "" || r.undrawn !== "") return undefined;
  const url = thumbUrl(r.id, r.thumbV, true);
  return failures.has(url) ? undefined : url;
}

/** Why a video drawn without a picture has none. */
export const unframed = (r: Pick<FileRow, "undrawn">): Unframed =>
  (["no_tool", "unreadable", "none"] as const).find((u) => u === r.undrawn) ?? "waiting";

/** A video's picture did not load: its row is read again, which says why. */
export function frameFailed(r: FileRow, url: string): void {
  pictureFailed(url);
  reread([r.id]);
}

/** The ffmpeg in use; null until it is known. */
export const support = signal<api.VideoSupport | null>(null);

/** Takes what is in use, unless it is older than what is shown. */
function take(now: api.VideoSupport): void {
  if (support.value === null || now.rev >= support.value.rev) support.value = now;
}

/** Reads what is in use. */
async function read(): Promise<void> {
  try {
    take(await api.videoSupport());
  } catch (err) {
    problem.complain(err);
  }
}

// Kept up to date with Go (live.ts).
live("videos", { booted: () => void read(), listen: () => api.onVideoSupport(take), readAgain: () => void read() });
