// The worker's state and its tone, one table read by the Queue's worker card
// and the status bar (board 167, proposal 4): starting and resting are idle,
// warn is kept for what holds or failed.

import type { Tone } from "./ui";

const workerTones: Readonly<Record<string, Tone>> = {
  starting: "idle",
  resting: "idle",
  ready: "ok",
  restarting: "warn",
  failed: "danger",
};

/** The tone of the worker's state; idle for a state the table does not know. */
export function workerTone(state: string): Tone {
  return workerTones[state] ?? "idle";
}
