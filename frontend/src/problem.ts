// The window's errors: the last thing that went wrong, which the window
// shows until it is closed, and the folder that could not be shown, drawn in
// place of its files. Every module that calls Go hands its failures here
// (`complain`, `attempt`); state.ts, which opens the folders, sets `failure`.

import { signal } from "@preact/signals";
import * as api from "./api";

/** The last error. The view turns it into text, so the text follows the language. */
export const problem = signal<api.ApiError | null>(null);
/** The folder asked for could not be shown: it is gone or cannot be read. Drawn in place of its files. */
export const failure = signal<api.ApiError | null>(null);

/** Shows a failure as the window's problem, whatever its reason. */
export function complain(err: unknown): void {
  problem.value = api.toApiError(err);
}

/** Runs a call; a failure shows as the window's problem. Resolves to whether it worked. */
export const attempt = (call: () => Promise<unknown>): Promise<boolean> => api.failInto(problem, call);
