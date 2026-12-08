// The window's own buttons in the title bar (boards 33 and 180): minimise,
// maximise and close, through the system so that it also shows the snap
// layouts. A refusal shows as the window's problem. The window's width and
// whether it is maximised, which the title bar reads: below 1,000 px the
// name goes, and a maximised window's button is Restore, two boxes. Every
// maximise and restore, by the button, a double click on the caption or
// Windows' snap, resizes the window, and each resize reads the state again.

import { signal } from "@preact/signals";
import * as api from "./api";
import * as problem from "./problem";

/** Minimises the window. */
export const minimise = (): Promise<boolean> => problem.attempt(() => api.minimiseWindow());

/** Maximises the window, or gives it back its size, then reads its state again so the button follows at once. */
export async function toggleMaximise(): Promise<boolean> {
  const done = await problem.attempt(() => api.toggleMaximiseWindow());
  await read();
  return done;
}

/** Closes the window: Go decides whether the app goes to the tray or asks first. */
export const close = (): Promise<boolean> => problem.attempt(() => api.closeWindow());

/** The window's width in CSS pixels. */
export const width = signal(window.innerWidth);

/** Whether the window is maximised. */
export const maximised = signal(false);

/** Reads the width and asks Go whether the window is maximised; an answer that fails keeps the last one. */
async function read(): Promise<void> {
  width.value = window.innerWidth;
  try {
    maximised.value = await api.isWindowMaximised();
  } catch {
    // The runtime is gone or not there yet: the label stays as it was.
  }
}

const onResize = (): void => void read();

/** Follows the window's size and its maximised state from now on. Returns the function that stops it. */
export function follow(): () => void {
  void read();
  window.addEventListener("resize", onResize);
  return () => window.removeEventListener("resize", onResize);
}
