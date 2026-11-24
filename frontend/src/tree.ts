// The folder tree as the rows it shows. Pure: the tree is its roots, the set
// of nodes that are open and the children that have been loaded so far; the
// rows are worked out from those. A node may be shown in two places (a
// standard folder is also below its drive), so a row's key is its place.

export interface TreeItem {
  readonly id: number;
}

export interface TreeRow<T extends TreeItem> {
  readonly node: T;
  /** 0 for a root. */
  readonly depth: number;
  /** Open: its children, as far as they are loaded, follow it. */
  readonly expanded: boolean;
  /** The ids from the root down to this node, joined: the same node in another place has another key. */
  readonly key: string;
}

export type Children<T extends TreeItem> = ReadonlyMap<number, readonly T[]>;

function rowsBelow<T extends TreeItem>(
  nodes: readonly T[],
  depth: number,
  parentKey: string,
  expanded: ReadonlySet<number>,
  children: Children<T>,
): TreeRow<T>[] {
  return nodes.flatMap((node) => {
    const key = `${parentKey}/${node.id}`;
    const open = expanded.has(node.id);
    const row: TreeRow<T> = { node, depth, expanded: open, key };
    if (!open) return [row];
    return [row, ...rowsBelow(children.get(node.id) ?? [], depth + 1, key, expanded, children)];
  });
}

/** Every row on show, top to bottom: the roots, and below each open node its loaded children. */
export function visibleRows<T extends TreeItem>(
  roots: readonly T[],
  expanded: ReadonlySet<number>,
  children: Children<T>,
): TreeRow<T>[] {
  return rowsBelow(roots, 0, "", expanded, children);
}

/**
 * The way to a folder inside the tree: from the root nearest above it down to
 * the folder itself. `crumbs` are the ids from the drive down to the folder.
 * Empty when no root is above it, as for a path on a network share.
 */
export function pathFrom(roots: ReadonlySet<number>, crumbs: readonly number[]): number[] {
  const from = crumbs.findLastIndex((id) => roots.has(id));
  return from < 0 ? [] : crumbs.slice(from);
}

/** The nodes to open so that a folder shows: everything on the way to it, but not itself. */
export function ancestorsOf(roots: ReadonlySet<number>, crumbs: readonly number[]): number[] {
  return pathFrom(roots, crumbs).slice(0, -1);
}
