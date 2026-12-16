// The folder tree: a row per folder, each with a button that shows or hides
// the folders inside it. It is put together from the design system's parts
// (SidebarRow, and the smallest icon Button's look as the expander); which
// rows show is worked out by tree.ts from what treeState.ts holds. It is a
// tree to the keyboard and to a screen reader: one tab stop, the arrows,
// Home, End and typing a name move through it (treekeys.ts), and each row
// says its level and whether it is unfolded.

import type { JSX } from "preact";
import { useEffect, useRef, useState } from "preact/hooks";
import * as photo from "../photorules";
import type { DirNode } from "../api";
import * as fi from "../folderimport";
import { t, textFor } from "../i18n";
import { listsCollection } from "../filter";
import { enabled, handle, run } from "../commands";
import { commandFor } from "../keymap";
import * as nsfw from "../nsfw";
import * as s from "../state";
import * as filtering from "../filtering";
import * as tabs from "../tabs";
import * as rn from "../renaming";
import { visibleRows, type TreeRow } from "../tree";
import { treeMove, typedTo, typesALetter, TYPE_AHEAD_MS, type KeyRow, type TreeMove } from "../treekeys";
import * as tm from "../treemenu";
import * as tree from "../treeState";
import * as drag from "../dragging";
import { buttonClass, Icon, pointOf, SidebarRow, useDrop, type DropProps, type SidebarRowProps } from "../ui";
import { cx } from "../ui/cx";
import { NameField } from "./NameField";
import { takeFocus } from "../ui/focus";

export interface FolderTreeProps {
  roots: readonly DirNode[];
}

export interface TreeLineProps {
  row: TreeRow<DirNode>;
  /** The open folder. */
  current: boolean;
  /** The tree's one tab stop is on this row. */
  tabStop: boolean;
  /** The focus came to the row, by a click or a key. */
  onFocused: (key: string) => void;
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

/** Whether a folder's row folds and unfolds: it has folders inside and can be read. */
function folds(node: DirNode): boolean {
  return hasFolders(node) && !isLocked(node);
}

/** A folder that cannot be read: it has a lock and no menu. */
function isLocked(node: DirNode): boolean {
  return node.denied || tree.unreadable.value.has(node.id);
}

/** The row the tab stop is on: the one the focus was last on, else the open folder, else the first. */
function tabStopOf(rows: readonly TreeRow<DirNode>[], cursor: string | null, here: number | undefined): number {
  const at = rows.findIndex((r) => r.key === cursor);
  if (at >= 0) return at;
  return Math.max(
    0,
    rows.findIndex((r) => r.node.id === here),
  );
}

/** What the keys read of the rows. */
const keyRows = (rows: readonly TreeRow<DirNode>[]): KeyRow[] =>
  rows.map((r) => ({ name: r.node.name, depth: r.depth, expanded: r.expanded, folds: folds(r.node) }));

/** Puts the focus on the row at an index of the tree's box. */
function focusRow(box: HTMLElement | null, at: number): void {
  takeFocus(box?.children[at]?.querySelector<HTMLElement>('[role="treeitem"]'));
}

/** What has been typed for the type-ahead, and when the last letter came. */
const typing = { text: "", at: 0 };

/** The type-ahead: the letters typed close together are one name. */
function typeAhead(rows: readonly KeyRow[], at: number, key: string): number {
  const now = Date.now();
  typing.text = now - typing.at > TYPE_AHEAD_MS ? key : typing.text + key;
  typing.at = now;
  return typedTo(rows, at, typing.text);
}

/** Does what a key asks of the tree: moves the focus, or unfolds or folds a row. */
function apply(move: TreeMove, rows: readonly TreeRow<DirNode>[], box: HTMLElement | null): void {
  if ("focus" in move) {
    focusRow(box, move.focus);
    return;
  }
  const row = rows["unfold" in move ? move.unfold : move.fold];
  if (row) tree.toggle(row.node.id);
}

/** A key on a row of the tree: the arrows, Home and End, and a letter of a name. */
function onTreeKeys(
  event: KeyboardEvent,
  rows: readonly TreeRow<DirNode>[],
  at: number,
  box: HTMLElement | null,
): void {
  if (event.defaultPrevented || event.ctrlKey || event.altKey || event.metaKey) return;
  const keys = keyRows(rows);
  const move = event.shiftKey ? undefined : treeMove(keys, at, event.key);
  if (move !== undefined) {
    event.preventDefault();
    apply(move, rows, box);
    return;
  }
  if (!typesALetter(event)) return;
  event.preventDefault();
  const to = typeAhead(keys, at, event.key);
  if (to >= 0) focusRow(box, to);
}

/** The tree below some roots. It keeps the row of the open folder in sight; a collection listed is the current row in its stead. */
export function FolderTree({ roots }: FolderTreeProps): JSX.Element {
  const rows = visibleRows(roots, tree.expanded.value, tree.children.value);
  const here = listsCollection(filtering.filter.value) ? undefined : s.location.value?.dir.id;
  const shown = rows.some((r) => r.node.id === here);
  const box = useRef<HTMLDivElement>(null);
  const [cursor, setCursor] = useState<string | null>(null);
  const stop = tabStopOf(rows, cursor, here);
  // Also when the row first shows: the folders above it are read after the folder itself.
  useEffect(() => {
    box.current!.querySelector('[aria-current="page"]')?.scrollIntoView({ block: "nearest" });
  }, [here, shown]);
  return (
    <div
      class="tree"
      ref={box}
      role="tree"
      aria-label={t("tree.label")}
      onKeyDown={(e) => onTreeKeys(e, rows, stop, box.current)}
    >
      {rows.map((r, i) => (
        <TreeLine key={r.key} row={r} current={r.node.id === here} tabStop={i === stop} onFocused={setCursor} />
      ))}
    </div>
  );
}

handle("treeRow", {
  rename: {
    run: ({ node, key }) =>
      rn.start({ kind: "dir", id: node.id, parent: node.parent, name: node.name, where: "tree", place: key }),
    enabled: ({ node }) => node.parent !== 0, // a drive has no name to change
  },
});

/** Shift N on a folder of the tree marks it NSFW or takes its mark off (board 232); F2 on one, not a drive: its name becomes a field in its row. */
function onTreeKey(event: KeyboardEvent, row: TreeRow<DirNode>, locked: boolean): void {
  if (locked) return;
  if (commandFor("tree", event) === "nsfw") {
    event.preventDefault(); // before the type-ahead takes the N
    void nsfw.toggleDirs([row.node]);
  } else if (commandFor("treeRow", event) === "rename" && enabled("treeRow", "rename", row)) {
    event.preventDefault();
    run("treeRow", "rename", row);
  }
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

/** What a row says at its right: a library folder that cannot be reached, not connected or not found; then NSFW on the folder that has the mark, not on those in it (board 232); then its photo rule. */
function awayNote(node: DirNode): Pick<SidebarRowProps, "note"> {
  if (!node.unreachable) return node.nsfw ? { note: t("nsfw.files") } : photoNote(node);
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
function TreeLine({ row, current, tabStop, onFocused }: TreeLineProps): JSX.Element {
  const { node, depth, expanded } = row;
  const locked = isLocked(node);
  const lock: Pick<SidebarRowProps, "icon"> = locked ? { icon: "lock" } : {};
  const away = node.unreachable !== "";
  const takes = !locked && !away;
  const drop = useDrop<HTMLDivElement>(takes ? folderDrop(node) : { onDragLeave: drag.leave });
  const renaming = rn.target.value;
  if (renaming?.where === "tree" && renaming.place === row.key) return <RenamingLine depth={depth} />;
  const unfolds = folds(node);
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
      onFocusIn={() => onFocused(row.key)}
      onContextMenu={(e) => {
        e.preventDefault();
        if (!locked) tm.open({ node }, pointOf(e));
      }}
    >
      {unfolds ? <Expander node={node} depth={depth} expanded={expanded} /> : null}
      <SidebarRow
        label={node.name}
        level={depth + 1}
        current={current}
        muted={locked || away}
        title={node.path}
        onClick={() => void s.openDir(node.id)}
        press={{ class: "", tree: { level: depth + 1, expanded: unfolds ? expanded : undefined, tabStop } }}
        {...lock}
        {...awayNote(node)}
      />
    </div>
  );
}

/** Shows or hides the folders inside one folder, without opening it: for the pointer, the look of the smallest icon button; the keys and a screen reader have the row's Right and Left and its aria-expanded. */
function Expander({ node, depth, expanded }: ExpanderProps): JSX.Element {
  return (
    <span class="tree__expander" style={{ left: indentOf(depth) }}>
      <span
        class={buttonClass({ variant: "plain", size: "xs", iconOnly: true })}
        aria-hidden="true"
        title={t(expanded ? "tree.collapse" : "tree.expand", { name: node.name })}
        onClick={() => tree.toggle(node.id)}
      >
        <Icon name={expanded ? "chevron-down" : "chevron-right"} />
      </span>
    </span>
  );
}
