// The folder tree of the sidebar: which nodes are open and what is below
// them. A node's children are read when it is opened, not before. The rows
// themselves are worked out by tree.ts.

import { signal } from "@preact/signals";
import * as api from "./api";
import { ancestorsOf, type Children } from "./tree";

/** The nodes that are open, by folder ID. */
export const expanded = signal<ReadonlySet<number>>(new Set());
/** The subfolders read so far, by the ID of their folder. */
export const children = signal<Children<api.DirNode>>(new Map());
/** Folders whose subfolders could not be read: drawn with a lock. */
export const unreadable = signal<ReadonlySet<number>>(new Set());

const asking = new Set<number>();

function setChildren(dir: number, kids: readonly api.DirNode[]): void {
  children.value = new Map(children.value).set(dir, kids);
  if (unreadable.value.has(dir)) unreadable.value = new Set([...unreadable.value].filter((id) => id !== dir));
}

/** Reads the subfolders of a folder from the disk. An answer already on its way is not asked for twice. */
export function load(dir: number): void {
  if (asking.has(dir)) return;
  asking.add(dir);
  api
    .children(dir)
    .then((kids) => setChildren(dir, kids))
    // No message: the row itself says that the folder cannot be read.
    .catch(() => (unreadable.value = new Set(unreadable.value).add(dir)))
    .finally(() => asking.delete(dir));
}

/** Opens a closed node and reads what is below it; closes an open one. */
export function toggle(dir: number): void {
  const open = new Set(expanded.value);
  if (open.delete(dir)) {
    expanded.value = open;
    return;
  }
  expanded.value = open.add(dir);
  load(dir);
}

/**
 * A folder was opened: its subfolders are known now, and every node on the
 * way to it from the root above it opens, so its row shows.
 */
export function opened(loc: api.Location, roots: ReadonlySet<number>): void {
  setChildren(loc.dir.id, loc.dirs ?? []);
  const crumbs = (loc.crumbs ?? []).map((c) => c.id);
  const way = ancestorsOf(roots, crumbs);
  const closed = way.filter((id) => !expanded.value.has(id));
  if (closed.length > 0) expanded.value = new Set([...expanded.value, ...closed]);
  for (const id of way) if (!children.value.has(id)) load(id);
}
