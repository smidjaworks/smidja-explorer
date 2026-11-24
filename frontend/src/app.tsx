// The entry of the UI: the window, and what starts its state.

import * as jobs from "./jobs";
import * as library from "./library";
import * as state from "./state";

export { App } from "./views/App";

/** Starts the state of the screens, and the listening to the library's walks and the background work. */
export function start(): void {
  state.start();
  library.start();
  jobs.start();
}
