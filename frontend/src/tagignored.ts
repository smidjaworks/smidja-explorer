// The tag manager's ignored names (board 38, ADR 0045 §3, §9): the
// built-in housekeeping names and the owner's "Not a tag" answers, each
// with "Stop ignoring", which is not asked first; a name can also be
// ignored by hand. Either change has the library merged again in the
// background. The list is read with the tags (tagmanager.ts load).

import { signal } from "@preact/signals";
import * as api from "./api";
import { latest } from "./latest";
import { say } from "./notice";
import * as problem from "./problem";

/** The ignored names: the owner's, then the built-in ones. */
export const names = signal<readonly api.IgnoredName[]>([]);

const reads = latest();

/** Reads the list again; an older read that answers late is dropped. */
export function load(): Promise<void> {
  return reads.read(api.ignoredNames, (list) => (names.value = list), problem.complain);
}

/** Runs a change, then reads the list again; a refusal is the window's problem. */
async function change(call: () => Promise<unknown>): Promise<boolean> {
  try {
    await call();
  } catch (err) {
    problem.problem.value = api.toApiError(err);
    return false;
  }
  await load();
  return true;
}

/** Stops ignoring a name, without asking; the toast says the library is merged again. */
export async function stop(key: string): Promise<boolean> {
  const done = await change(() => api.stopIgnoring(key));
  if (done) say({ kind: "unignored", name: key });
  return done;
}

/** Ignores a name typed by hand, as "Not a tag" does; an empty one, or one ignored already, changes nothing. */
export function add(text: string): Promise<boolean> {
  const name = text.trim();
  if (name === "") return Promise.resolve(false);
  return change(() => api.notATag([name]));
}
