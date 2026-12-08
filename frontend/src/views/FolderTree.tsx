// The folder tree: a row per folder, each with a button that shows or hides
// the folders inside it. It is put together from the design system's parts
// (SidebarRow, and the smallest icon Button as the expander); which rows show
// is worked out by tree.ts from what treeState.ts holds.

import type { JSX } from "preact";
import { useEffect, useRef } from "preact/hooks";
import * as photo from "../photorules";
import type { DirNode } from "../api";
import * as fi from "../folderimport";
import { t, textFor } from "../i18n";
import { listsCollection } from "../filter";
import * as s from "../state";
import * as filtering from "../filtering";
import * as tabs from "../tabs";
import * as rn from "../renaming";
import { visibleRows, type TreeRow } from "../tree";
import * as tm from "../treemenu";
import * as tree from "../treeState";
import * as drag from "../dragging";
import { Button, pointOf, SidebarRow, useDrop, type DropProps, type SidebarRowProps } from "../ui";
import { cx } from "../ui/cx";
import { NameField } from "./NameField";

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

/** The indent of `depth` levels of the tree, by the token SidebarRow indents a level by. The expander sits in the indent its row leaves. */
function indentOf(depth: number): string {
  return `calc(var(--tree-indent) * ${depth})`;
}

/** False once a folder has been read and nothing was in it: the guess that it has folders was wrong. */
function hasFolders(node: DirNode): boolean {
  const kids = tree.children.value.get(node.id);
  return node.hasChildren && (kids === undefined || kids.length > 0);
}

/** The tree below some roots. It keeps the row of the open folder in sight; a collection listed is the current row in its stead. */
export function FolderTree({ roots }: FolderTreeProps): JSX.Element {
  const rows = visibleRows(roots, tree.expanded.value, tree.children.value);
  const here = listsCollection(filtering.filter.value) ? undefined : s.location.value?.dir.id;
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

/** F2 on a folder of the tree, not a drive: its name becomes a field in its row. */
function onTreeKey(event: KeyboardEvent, row: TreeRow<DirNode>, locked: boolean): void {
  const { node } = row;
  if (event.key !== "F2" || event.ctrlKey || event.altKey || event.shiftKey || locked || node.parent === 0) return;
  event.preventDefault();
  rn.start({ kind: "dir", id: node.id, parent: node.parent, name: node.name, where: "tree", place: row.key });
}

export interface RenamingLineProps {
  /** How deep the folder is in the tree. */
  depth: number;
}

/** The row of a folder being renamed: the name field, indented as the row is. */
function RenamingLine({ depth }: RenamingLineProps): JSX.Element {
  return (
    <div class="tree__rename" style={{ paddingLeft: indentOf(depth + 1) }}>
      <NameField ground="panel" />
    </div>
  );
}

/** What a row of a library folder that cannot be reached says at its right: not connected, or not found. */
function awayNote(node: DirNode): Pick<SidebarRowProps, "note"> {
  if (!node.unreachable) return photoNote(node);
  return { note: textFor(`tree.away.${node.unreachable}`) ?? t("tree.away.folder") };
}

/** "Photos" or "No photos" on the folder that holds a rule of the photo tagger (board 48, Q2). */
function photoNote(node: DirNode): Pick<SidebarRowProps, "note"> {
  const mode = photo.ownRule(node.id)?.mode;
  if (mode === "always") return { note: t("photo.note.always") };
  return mode === "never" ? { note: t("photo.note.never") } : {};
}

/** What a folder of the tree takes: the app's items and Explorer's files (a DropTarget, edge inside). */
function folderDrop(node: DirNode): DropProps {
  const dest = { id: node.id, name: node.name, library: fi.takesImport(node) };
  return {
    files: drag.dropTarget({ id: node.id }),
    onDragOver: (e) => drag.over(e, dest),
    onDragLeave: drag.leave,
    onDrop: (e) => drag.drop(e, dest),
  };
}

/** One folder of the tree: its row, and the expander when it has folders inside. A folder that cannot be reached is greyed out, and takes no drop. */
function TreeLine({ row, current }: TreeLineProps): JSX.Element {
  const { node, depth, expanded } = row;
  const locked = node.denied || tree.unreadable.value.has(node.id);
  const lock: Pick<SidebarRowProps, "icon"> = locked ? { icon: "lock" } : {};
  const away = node.unreachable !== "";
  const takes = !locked && !away;
  const drop = useDrop<HTMLDivElement>(takes ? folderDrop(node) : { onDragLeave: drag.leave });
  const renaming = rn.target.value;
  if (renaming?.where === "tree" && renaming.place === row.key) return <RenamingLine depth={depth} />;
  return (
    <div
      ref={drop.ref}
      {...drop.attributes}
      {...drop.handlers}
      class={cx("tree__line", drop.classes)}
      onMouseDown={(e) => e.button === 1 && e.preventDefault()}
      onAuxClick={(e) => {
        if (e.button === 1 && !locked) void tabs.openFolder(node.path, node.name);
      }}
      onKeyDown={(e) => onTreeKey(e, row, locked)}
      onContextMenu={(e) => {
        e.preventDefault();
        if (!locked) tm.open({ node }, pointOf(e));
      }}
    >
      {hasFolders(node) && !locked ? <Expander node={node} depth={depth} expanded={expanded} /> : null}
      <SidebarRow
        label={node.name}
        level={depth + 1}
        current={current}
        muted={locked || away}
        title={node.path}
        onClick={() => void s.openDir(node.id)}
        {...lock}
        {...awayNote(node)}
      />
    </div>
  );
}

/** Shows or hides the folders inside one folder, without opening it. */
function Expander({ node, depth, expanded }: ExpanderProps): JSX.Element {
  return (
    <span class="tree__expander" style={{ left: indentOf(depth) }}>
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
