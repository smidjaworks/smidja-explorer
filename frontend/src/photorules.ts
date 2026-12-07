// The photo tagger's rule on library folders (board 48, ADR 0047 §3): a
// folder's menu sets "As found", "Always" or "Never" for it and every
// folder below, until one below has its own. The rule in force is the
// nearest folder's; the folder that holds a rule shows a note in the
// sidebar. A change is one step of undo, with Undo in the toast.

import { signal } from "@preact/signals";
import * as api from "./api";
import { say } from "./notice";
import * as problem from "./problem";
import { live } from "./live";

/** The photo tagger's rules, by folder; empty until read. */
export const rules = signal<readonly api.RoleRule[]>([]);

/** The photo rules of the list. */
const photoRules = (list: readonly api.RoleRule[]): api.RoleRule[] => list.filter((r) => r.role === api.ROLE_PHOTO);

/** Reads the rules again; a failure leaves them as they were. */
export async function load(): Promise<void> {
  try {
    rules.value = photoRules(await api.roleRules());
  } catch {
    // the sidebar is no place for it; the next change reads them again
  }
}

let listening = false;

/** Reads them again whenever a step of undo is made, undone or done again: a rule may have changed with it. */
export function listen(): void {
  if (listening) return;
  listening = true;
  api.onUndoChanged(() => void load());
}

/** A path compared: back slashes, no slash at the end, any case. */
const key = (path: string): string => path.replace(/\//g, "\\").replace(/\\+$/, "").toLowerCase();

/** Whether `inner` is `outer` or a folder below it. */
export function within(inner: string, outer: string): boolean {
  const a = key(inner);
  const b = key(outer);
  return a === b || a.startsWith(`${b}\\`);
}

/** The rule a folder holds itself, or undefined. */
export const ownRule = (dir: number, list: readonly api.RoleRule[] = rules.value): api.RoleRule | undefined =>
  list.find((r) => r.dir === dir);

/** The rule in force on a folder: its own, or the nearest folder's above it; undefined for as found. */
export function ruleInForce(path: string, list: readonly api.RoleRule[] = rules.value): api.RoleRule | undefined {
  let best: api.RoleRule | undefined;
  for (const r of list) if (within(path, r.path) && (!best || key(r.path).length > key(best.path).length)) best = r;
  return best;
}

/** The mode in force on folders: the one they share, or "" (as found) when they differ or have none. */
export function modeOf(paths: readonly string[], list: readonly api.RoleRule[] = rules.value): api.RoleMode {
  const modes = new Set(paths.map((p) => ruleInForce(p, list)?.mode ?? ""));
  const [only] = [...modes];
  return modes.size === 1 && only !== undefined ? only : "";
}

/** The last part of a folder's path, for the toast. */
export function folderName(path: string): string {
  const parts = path.split(/[\\/]/).filter((p) => p !== "");
  return parts[parts.length - 1] ?? path;
}

/** The folders a rule is set on: their IDs, and the name of the first for the toast. */
export interface Target {
  dirs: readonly number[];
  name: string;
}

/** Sets the rule on the folders and says what it did; a refusal shows as the window's problem. */
export async function set(target: Target, mode: api.RoleMode): Promise<void> {
  if (target.dirs.length === 0) return;
  await problem.attempt(async () => {
    const change = await api.setRoleRule(target.dirs, api.ROLE_PHOTO, mode);
    say({ kind: "photoRule", mode, name: target.name, folders: target.dirs.length, ...change });
  });
  await load();
}

// Kept up to date with Go (live.ts).
live("photorules", {
  listen: () => {
    listen();
    void load();
  },
  readAgain: () => void load(),
  after: ["undo"],
});
