// Saves of one kind run one after another: calls to Go may overlap
// (docs/wails.md), so of two under way at once the older could be the one
// stored last, and come back at the next start.

import { attempt } from "./problem";

/** A queue of saves: each starts once those before it have ended, the first at once. It resolves to whether the save worked; a failure shows as the window's problem and holds up none after it. */
export function inTurn(): (save: () => Promise<unknown>) => Promise<boolean> {
  let last: Promise<boolean> | null = null;
  return (save) => {
    const run = last ? last.then(() => attempt(save)) : attempt(save);
    last = run;
    void run.then(() => {
      if (last === run) last = null;
    });
    return run;
  };
}
