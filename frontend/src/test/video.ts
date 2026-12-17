// A <video> for jsdom, which plays nothing: it remembers whether it plays
// and where it is, and says so by its events, as the web engine does.

import { afterEach, beforeEach, vi } from "vitest";

/** What the file opens as; set it before the metadata is loaded. */
export interface FakeFilm {
  duration: number;
  width: number;
}

export const film: FakeFilm = { duration: 84, width: 640 };

/** Gives every video of the tests of this file the fake's play, pause and facts. */
export function videoEachTest(): void {
  beforeEach(() => {
    Object.assign(film, { duration: 84, width: 640 });
    const proto = HTMLMediaElement.prototype;
    const on = new WeakSet<HTMLMediaElement>();
    vi.spyOn(proto, "paused", "get").mockImplementation(function (this: HTMLMediaElement) {
      return !on.has(this);
    });
    vi.spyOn(proto, "play").mockImplementation(function (this: HTMLMediaElement) {
      on.add(this);
      this.dispatchEvent(new Event("play"));
      return Promise.resolve();
    });
    vi.spyOn(proto, "pause").mockImplementation(function (this: HTMLMediaElement) {
      if (!on.delete(this)) return;
      this.dispatchEvent(new Event("pause"));
    });
    vi.spyOn(proto, "load").mockImplementation(() => undefined);
    vi.spyOn(proto, "readyState", "get").mockReturnValue(4);
    vi.spyOn(proto, "duration", "get").mockImplementation(() => film.duration);
    // jsdom has no videoWidth to spy on.
    Object.defineProperty(HTMLVideoElement.prototype, "videoWidth", { configurable: true, get: () => film.width });
  });
  afterEach(() => void vi.restoreAllMocks());
}

/** The video on the page. */
export function videoShown(): HTMLVideoElement {
  const el = document.querySelector("video");
  if (!el) throw new Error("no video");
  return el;
}
