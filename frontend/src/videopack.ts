// The ffmpeg the app downloads for the videos (ADR 0082, board 255), as
// Settings › Thumbnails shows it: offered, on its way, in use, or why it is
// not. What the videos are read with now is videos.ts's.

import { signal } from "@preact/signals";
import * as api from "./api";
import * as problem from "./problem";

/** The download, offered or installed; null until it is known. */
export const pack = signal<api.VideoDownload | null>(null);

/** The question open: before the download, before it is updated, or before it is removed. */
export const asking = signal<"" | "download" | "update" | "remove">("");

let reads = 0;

/** Reads the download; an answer older than a later read is dropped. */
async function read(): Promise<void> {
  const mine = ++reads;
  try {
    const now = await api.videoPack();
    if (mine === reads) pack.value = now;
  } catch (err) {
    problem.complain(err);
  }
}

/** Reads the download and follows it. Returns the function that stops following. */
export function watch(): () => void {
  asking.value = "";
  const off = api.onModelsChanged((e) => {
    const now = pack.value;
    if (e.id === "" || now === null || e.id === now.id || e.id === now.update?.id) void read();
  });
  void read();
  return off;
}

async function act(run: () => Promise<unknown>): Promise<void> {
  await problem.attempt(async () => void (await run()));
  await read();
}

/** The question was answered yes: downloads, updates, or removes. */
export async function confirm(): Promise<void> {
  const what = asking.value;
  const now = pack.value;
  asking.value = "";
  if (!now || what === "") return;
  const wanted = what === "update" ? now.update : now;
  if (!wanted) return;
  await act(() => (what === "remove" ? api.removeModel(now.id) : api.downloadModel(wanted.id, wanted.licenceKey)));
}

/** Gives up the download, an update's alone; nothing that came of it is kept, and one in use stays. */
export const cancel = (): Promise<void> => act(api.cancelVideoPack);

/** Goes on with a download that stopped, or starts one that failed again. */
export const again = (now: api.VideoDownload): Promise<void> =>
  act(() => (now.state === "paused" ? api.resumeModel(now.id) : api.retryModel(now.id)));

/** Where the download is. */
export type Stage =
  "unavailable" | "offered" | "queued" | "loading" | "stopped" | "damaged" | "changed" | "inTheWay" | "ready";

/** Where the download is, by its state and why it has it. */
export function stage(now: api.VideoDownload): Stage {
  if (now.id === "") return "unavailable";
  switch (now.state) {
    case "":
      return "offered";
    case "queued":
      return "queued";
    case "downloading":
      return "loading";
    case "ready":
      return "ready";
    case "failed":
      return failure(now.detail);
    default:
      return "stopped";
  }
}

function failure(detail: string): Stage {
  if (detail.startsWith("sha256:")) return "damaged";
  if (detail.startsWith("pack_file:")) return "changed";
  return detail.startsWith("file_in_the_way") ? "inTheWay" : "stopped";
}

/** What follows the first colon of a detail: a file's name. */
export const detailFile = (detail: string): string => detail.slice(detail.indexOf(":") + 1);
