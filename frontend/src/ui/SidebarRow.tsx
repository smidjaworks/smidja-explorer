import type { ComponentChildren, CSSProperties, JSX } from "preact";
import { cx, has } from "./cx";
import { Icon, type IconName } from "./Icon";

export interface SidebarRowProps {
  label: string;
  /** Left of the label; dropped on nested rows. */
  icon?: IconName;
  /** Shown right in count type. */
  count?: string;
  /** The place the user is in. */
  current?: boolean;
  /**
   * Makes the row a toggle, such as a tag that filters the view: `aria-pressed`, drawn as `current` while true.
   * Leave out for a place.
   */
  pressed?: boolean;
  /** Depth in the folder tree: 0, 1, 2. Each level indents by the `tree-indent` token. */
  level?: number;
  /** Show the count as something that needs attention. */
  alert?: boolean;
  /** Short word at the right, such as offline. */
  note?: string;
  /** A second, muted line under the label, such as when a source was read; it wraps, so the label keeps the row's width. */
  detail?: string;
  /** For a place that cannot be opened now. */
  muted?: boolean;
  /** Colour of the icon, for a pin the owner coloured. The text colour without it; a muted row stays muted. */
  tint?: "cool" | "warm";
  /** Tooltip, such as the full path. */
  title?: string;
  /** A press; the event says whether Ctrl was held, as a click that adds to a filter asks. */
  onClick?: (event: MouseEvent) => void;
  /** A right click, such as for the menu of a tag. */
  onContextMenu?: (event: MouseEvent) => void;
  /** Drawn in place of the icon, such as a person's face. */
  lead?: ComponentChildren;
  /** What a list that holds the row adds to its press, such as ReorderList's keys and drag. */
  press?: SidebarRowPress;
}

/** The row as an item of a tree (role treeitem): its level from 1, whether it is unfolded (undefined for one with nothing inside), and whether the tree's one tab stop is on it. */
export interface SidebarRowTreeItem {
  readonly level: number;
  readonly expanded: boolean | undefined;
  readonly tabStop: boolean;
}

/** What a list adds to a row's press: its own classes, a description, its keys, the middle button, and its place in a tree. The Chooser's rows also take the list's one tab stop, a double click and their key (as data-key) through it (board 205). */
export interface SidebarRowPress {
  readonly class: string;
  readonly tree?: SidebarRowTreeItem | undefined;
  readonly describedBy?: string | undefined;
  readonly onKeyDown?: (event: KeyboardEvent) => void;
  readonly onMouseDown?: ((event: MouseEvent) => void) | undefined;
  readonly onAuxClick?: ((event: MouseEvent) => void) | undefined;
  readonly onDoubleClick?: ((event: MouseEvent) => void) | undefined;
  /** Whether the list's one tab stop is on the row; a tree's row says so in `tree`. */
  readonly tabStop?: boolean | undefined;
  /** Names the row among the list's, as data-key. */
  readonly key?: string | undefined;
}

const SIDE = 10; // the row's own side padding in components.css

/** The row's padding at a depth of the tree: its own side and a `tree-indent` per level. */
function indent(level: number): CSSProperties | undefined {
  return level ? { paddingLeft: `calc(${SIDE}px + var(--tree-indent) * ${level})` } : undefined;
}

/** The row's classes: current or pressed, muted, its tint, and what a holding list adds. */
function rowClass(
  on: boolean,
  muted: boolean,
  tint: SidebarRowProps["tint"],
  press: SidebarRowPress | undefined,
  two: boolean,
): string {
  return cx(
    "ap-row",
    two && "ap-row--two",
    on && "is-current",
    muted && "is-muted",
    tint && `ap-row--${tint}`,
    press?.class,
  );
}

export interface RowTextProps {
  label: string;
  detail: string | undefined;
}

/** The label, with the detail on a line under it when there is one. */
function RowText({ label, detail }: RowTextProps): JSX.Element {
  if (!detail) return <span class="ap-row__label">{label}</span>;
  return (
    <span class="ap-row__text">
      <span class="ap-row__label">{label}</span>
      <span class="ap-row__detail">{detail}</span>
    </span>
  );
}

/** What pressHandlers gives the row's button. */
interface PressHandlers extends TreeItemAttributes {
  "aria-describedby"?: string | undefined;
  onKeyDown?: ((event: KeyboardEvent) => void) | undefined;
  onMouseDown?: ((event: MouseEvent) => void) | undefined;
  onAuxClick?: ((event: MouseEvent) => void) | undefined;
  onDblClick?: ((event: MouseEvent) => void) | undefined;
  "data-key"?: string | undefined;
}

/** What a tree's row says of itself: a treeitem, its level, unfolded or not, selected while current, and one tab stop for the tree. */
interface TreeItemAttributes {
  role?: "treeitem";
  "aria-level"?: number;
  "aria-expanded"?: boolean | undefined;
  "aria-selected"?: boolean;
  tabIndex?: number;
}

function treeItem(tree: SidebarRowTreeItem | undefined, current: boolean): TreeItemAttributes {
  if (!tree) return {};
  return {
    role: "treeitem",
    "aria-level": tree.level,
    "aria-expanded": tree.expanded,
    "aria-selected": current,
    tabIndex: tree.tabStop ? 0 : -1,
  };
}

/** The description and handlers a holding list adds to the row's press. */
function pressHandlers(press: SidebarRowPress | undefined, current: boolean): PressHandlers {
  if (!press) return {};
  return {
    ...(press.tabStop === undefined ? {} : { tabIndex: press.tabStop ? 0 : -1 }),
    ...treeItem(press.tree, current),
    "aria-describedby": press.describedBy,
    onKeyDown: press.onKeyDown,
    onMouseDown: press.onMouseDown,
    onAuxClick: press.onAuxClick,
    onDblClick: press.onDoubleClick, // the DOM's event is dblclick: Preact listens for no "doubleclick"
    "data-key": press.key,
  };
}

/** One place, folder, tag or saved search in a list; or, with `pressed`, a filter turned on and off. */
export function SidebarRow({
  label,
  icon,
  count,
  current = false,
  pressed,
  level = 0,
  alert = false,
  note,
  detail,
  muted = false,
  tint,
  title,
  onClick,
  onContextMenu,
  lead,
  press,
}: SidebarRowProps): JSX.Element {
  return (
    <button
      type="button"
      class={rowClass(current || pressed === true, muted, tint, press, has(detail))}
      style={indent(level)}
      aria-current={current ? "page" : undefined}
      aria-pressed={pressed}
      title={title}
      onClick={onClick}
      onContextMenu={onContextMenu}
      {...pressHandlers(press, current)}
    >
      {lead ?? (icon ? <Icon name={icon} /> : null)}
      <RowText label={label} detail={detail} />
      {note ? <span class="ap-row__note">{note}</span> : null}
      {has(count) ? <span class={alert ? "ap-badge ap-badge--alert" : "ap-row__count"}>{count}</span> : null}
    </button>
  );
}
