// The one wait of the tests for work already started: the promises it left
// settle and one turn of the event loop passes. The turn is taken on the real
// clock, kept when this module loads, so a test on the fake clock can flush too
// without moving its timers.

import { act } from "@testing-library/preact";

const realTimeout = globalThis.setTimeout;

/** Lets the pending promises settle and one turn of the event loop pass. */
export async function flush(): Promise<void> {
  await Promise.resolve();
  await new Promise<void>((done) => realTimeout(done, 0));
}

/** flush inside act, so what it changed is drawn before the test reads the page. */
export function actFlush(): Promise<void> {
  return act(flush);
}
