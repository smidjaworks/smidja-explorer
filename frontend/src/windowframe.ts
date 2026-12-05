// The window's own buttons in the strip (board 33): minimise, maximise and
// close, through the system so that it also shows the snap layouts. A
// refusal shows as the window's problem.

import * as api from "./api";
import * as problem from "./problem";

/** Minimises the window. */
export const minimise = (): Promise<boolean> => problem.attempt(() => api.minimiseWindow());

/** Maximises the window, or gives it back its size. */
export const toggleMaximise = (): Promise<boolean> => problem.attempt(() => api.toggleMaximiseWindow());

/** Closes the window: Go decides whether the app goes to the tray or asks first. */
export const close = (): Promise<boolean> => problem.attempt(() => api.closeWindow());
