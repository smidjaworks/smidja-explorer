// The folder tree: a row per folder, each with a button that shows or hides
// the folders inside it. It is put together from the design system's parts
// (SidebarRow, and the smallest icon Button as the expander); which rows show
// is worked out by tree.ts from what treeState.ts holds.

import type { JSX } from "preact";
import { useEffect, useRef } from "preact/hooks";
import type { DirNode } from "../api";
import { t } from "../i18n";
import * as s from "../state";
import * as tabs from "../tabs";
import { visibleRows, type TreeRow } from "../tree";
import * as tree from "../treeState";
import { Button, SidebarRow, type SidebarRowProps } from "../ui";

export interface FolderTreeProps {
  roots: readonly DirNode[];
}

export interface TreeLineProps {
  row: TreeRow<DirNode>;
  /** The open folder. */
  current: boolean;
}

export interface ExpanderProps {
  node: DirNode;
  depth: number;
  expanded: boolean;
}

/** What SidebarRow indents a level by. The expander sits in the indent its row leaves. */
const INDENT = 16;

/** False once a folder has been read and nothing was in it: the guess that it has folders was wrong. */
function hasFolders(node: DirNode): boolean {
  const kids = tree.children.value.get(node.id);
  return node.hasChildren && (kids === undefined || kids.length > 0);
}

/** The tree below some roots. It keeps the row of the open folder in sight. */
export function FolderTree({ roots }: FolderTreeProps): JSX.Element {
  const rows = visibleRows(roots, tree.expanded.value, tree.children.value);
  const here = s.location.value?.dir.id;
  const shown = rows.some((r) => r.node.id === here);
  const box = useRef<HTMLDivElement>(null);
  // Also when the row first shows: the folders above it are read after the folder itself.
  useEffect(() => {
    box.current!.querySelector('[aria-current="page"]')?.scrollIntoView({ block: "nearest" });
  }, [here, shown]);
  return (
    <div class="tree" ref={box}>
      {rows.map((r) => (
        <TreeLine key={r.key} row={r} current={r.node.id === here} />
      ))}
    </div>
  );
}

/** One folder of the tree: its row, and the expander when it has folders inside. */
function TreeLine({ row, current }: TreeLineProps): JSX.Element {
  const { node, depth, expanded } = row;
  const locked = node.denied || tree.unreadable.value.has(node.id);
  const lock: Pick<SidebarRowProps, "icon"> = locked ? { icon: "lock" } : {};
  return (
    <div
      class="tree__line"
      onMouseDown={(e) => e.button === 1 && e.preventDefault()}
      onAuxClick={(e) => {
        if (e.button === 1 && !locked) void tabs.openFolder(node.path, node.name);
      }}
    >
      {hasFolders(node) && !locked ? <Expander node={node} depth={depth} expanded={expanded} /> : null}
      <SidebarRow
        label={node.name}
        level={depth + 1}
        current={current}
        muted={locked}
        title={node.path}
        onClick={() => void s.openDir(node.id)}
        {...lock}
      />
    </div>
  );
}

/** Shows or hides the folders inside one folder, without opening it. */
function Expander({ node, depth, expanded }: ExpanderProps): JSX.Element {
  return (
    <span class="tree__expander" style={{ left: `${depth * INDENT}px` }}>
      <Button
        variant="plain"
        size="xs"
        iconOnly
        icon={expanded ? "chevron-down" : "chevron-right"}
        aria-label={t(expanded ? "tree.collapse" : "tree.expand", { name: node.name })}
        onClick={() => tree.toggle(node.id)}
      />
    </span>
  );
}
