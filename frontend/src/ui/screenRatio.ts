// The screen's device pixel ratio as a signal (board 136): Windows' scaling
// of the monitor the window is on (100, 125, 150, 200%), times the page's
// zoom. It changes when the window moves to a monitor of another scaling,
// or the scaling changes, which `window.devicePixelRatio` alone does not
// tell a component: the browser's "resolution" query does, once per value,
// so the query is made again for each new ratio.

import { signal } from "@preact/signals";

/** The ratio now: 1 where the browser gives none. */
const read = (): number => (window.devicePixelRatio > 0 ? window.devicePixelRatio : 1);

/** Device pixels per CSS pixel, kept in step while watched. */
export const screenRatio = signal<number>(read());

let unwatch: (() => void) | null = null;

/** Follows the ratio: a change of monitor or of scaling sets screenRatio. Returns the function that stops it. */
export function watchScreenRatio(): () => void {
  unwatch?.();
  let query: MediaQueryList | null = null;
  const changed = (): void => {
    screenRatio.value = read();
    arm();
  };
  const arm = (): void => {
    query?.removeEventListener("change", changed);
    query = typeof window.matchMedia === "function" ? window.matchMedia(`(resolution: ${read()}dppx)`) : null;
    query?.addEventListener("change", changed);
  };
  arm();
  screenRatio.value = read();
  const stop = (): void => {
    query?.removeEventListener("change", changed);
    query = null;
    if (unwatch === stop) unwatch = null;
  };
  unwatch = stop;
  return stop;
}

/** A length in CSS pixels moved onto the device's pixel grid: a layer translated by it is drawn sharp, not between pixels. */
export const onDevicePixels = (px: number, ratio: number): number => (ratio > 0 ? Math.round(px * ratio) / ratio : px);
