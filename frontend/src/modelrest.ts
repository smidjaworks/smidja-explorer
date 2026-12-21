// Model work given a rest (board 184): when the image engine stopped three
// times in a few minutes with the model runtime loaded, it goes on without
// it, and model work rests 15 minutes, then 30, up to 4 hours. Go says until
// when (WorkerState.runtimeUntilMs); the status bar, the Queue's banner, the
// image engine's facts and each model in the engine read it from here.

import * as api from "./api";
import * as boot from "./boot";
import * as models from "./models";

/** How many stops in a few minutes give the runtime a rest (internal/worker's giveUpAfter). */
export const STOPS = 3;

/** When model work may load the runtime again, in Unix ms, while it rests; 0 while it does not or the rest is over. */
export function restUntil(now: number = Date.now()): number {
  const w = boot.worker.value;
  if (!w || w.runtime !== api.RUNTIME_FAILED || w.runtimeUntilMs <= now) return 0;
  return w.runtimeUntilMs;
}

/** Whether model work rests now. */
export const resting = (now: number = Date.now()): boolean => restUntil(now) > 0;

/** How long the rest after the next giving up would be, in ms; 0 for not known. */
export const nextRest = (): number => boot.worker.value?.runtimeNextMs ?? 0;

/** Whether a model rests with the engine: one that runs in it, not on the model server; a model not read yet counts as the engine's. */
export const restsWith = (model: string): boolean => resting() && models.byId(model)?.served !== true;
