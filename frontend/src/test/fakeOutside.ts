// The search with an outside image of the fake API (board 72): what Go
// holds, read as a test sets it, the files found, and the drops sent as
// similar.outside.

import { vi } from "vitest";
import type { OutsideDrop, OutsideImage, OutsideSaved, Similar, SimilarScope } from "../api";

/** What the fake answers, set by a test. */
export interface OutsideData {
  /** "" when an image can be searched with, else the reason. */
  blocked: string;
  /** The picture on the clipboard: what PasteImage holds; null for none. */
  clipboard: Partial<OutsideImage> | null;
  /** What the dialog chooses: null for cancelled. */
  chosen: Partial<OutsideImage> | null;
  /** What reading fails with; null reads it as 1280 × 720. */
  readFails: Error | null;
  /** What is found, by the query. */
  found: (q: { id: number; scope: SimilarScope; dir: number }) => Similar;
  /** Where Save writes; an empty path is cancelled. */
  saved: OutsideSaved;
  /** The IDs let go. */
  forgotten: number[];
}

const empty = (): OutsideData => ({
  blocked: "",
  clipboard: null,
  chosen: null,
  readFails: null,
  found: () => ({ files: [], similarity: [], inScope: 0, read: 0 }),
  saved: { path: "", name: "", folder: "", dir: 0, file: 0 },
  forgotten: [],
});

/** An image held as Go says it: one pasted image unless the test says otherwise. */
export function outsideImage(id: number, over: Partial<OutsideImage> = {}): OutsideImage {
  return {
    id,
    origin: "pasted",
    name: "",
    from: "",
    count: 1,
    outside: 1,
    files: [],
    width: 0,
    height: 0,
    pictures: 0,
    atMs: Date.UTC(2026, 11, 2, 13, 2),
    read: false,
    savable: true,
    ...over,
  };
}

export function fakeOutside(act: () => Promise<void>, reject: (code: string, reason: string) => Error) {
  const data = empty();
  const held = new Map<number, OutsideImage>();
  const listeners = new Set<(d: OutsideDrop) => void>();
  let next = 0;
  const hold = (over: Partial<OutsideImage>): OutsideImage => {
    const img = outsideImage(++next, over);
    held.set(img.id, img);
    return img;
  };
  const spies = {
    outsideReady: vi.fn(async (): Promise<string> => data.blocked),
    pasteImage: vi.fn(async (): Promise<OutsideImage> => {
      await act();
      if (!data.clipboard) throw reject("invalid", "no_picture");
      if (data.blocked) throw reject("unavailable", data.blocked);
      return hold(data.clipboard);
    }),
    chooseImage: vi.fn(async (): Promise<OutsideImage> => (data.chosen ? hold(data.chosen) : outsideImage(0))),
    readOutside: vi.fn(async (id: number): Promise<OutsideImage> => {
      await act();
      const img = held.get(id);
      if (!img) throw reject("not_found", "outside_gone");
      if (data.readFails) throw data.readFails;
      const read = { ...img, read: true, width: 1280, height: 720, pictures: Math.min(img.outside, 6) };
      held.set(id, read);
      return read;
    }),
    findSimilarOutside: vi.fn(async (q: { id: number; scope: SimilarScope; dir: number }): Promise<Similar> => {
      await act();
      if (!held.has(q.id)) throw reject("not_found", "outside_gone");
      return data.found(q);
    }),
    saveOutside: vi.fn(async (): Promise<OutsideSaved> => data.saved),
    forgetOutside: vi.fn(async (id: number): Promise<void> => {
      held.delete(id);
      data.forgotten.push(id);
    }),
    onOutsideDropped: vi.fn((fn: (d: OutsideDrop) => void): (() => void) => {
      listeners.add(fn);
      return () => listeners.delete(fn);
    }),
    outsidePictureUrl: vi.fn((id: number, n: number): string => `/outside/${id}/${n}`),
  };
  /** Sends similar.outside: files dropped on the search field, held as an image unless a reason is given. */
  const dropped = (over: Partial<OutsideImage>, reason = ""): void => {
    const image = reason ? outsideImage(0) : hold({ origin: "dropped", ...over });
    listeners.forEach((fn) => fn({ image, reason, values: {} }));
  };
  const reset = (): void => {
    Object.assign(data, empty());
    held.clear();
    listeners.clear();
    next = 0;
  };
  return { spies, data, dropped, reset };
}
