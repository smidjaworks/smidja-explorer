// The window's own buttons in the strip (board 33): minimise, maximise and
// close, through the system so that it also shows the snap layouts. A
// refusal shows as the window's problem.

import * as api from "./api";
import * as s from "./state";

/** Minimises the window. */
export const minimise = (): Promise<boolean> => s.attempt(() => api.minimiseWindow());

/** Maximises the window, or gives it back its size. */
export const toggleMaximise = (): Promise<boolean> => s.attempt(() => api.toggleMaximiseWindow());

/** Closes the window: Go decides whether the app goes to the tray or asks first. */
export const close = (): Promise<boolean> => s.attempt(() => api.closeWindow());
