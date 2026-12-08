import type { CSSProperties, JSX } from "preact";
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
}

const SIDE = 10; // the row's own side padding in components.css

/** The row's padding at a depth of the tree: its own side and a `tree-indent` per level. */
function indent(level: number): CSSProperties | undefined {
  return level ? { paddingLeft: `calc(${SIDE}px + var(--tree-indent) * ${level})` } : undefined;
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
  muted = false,
  tint,
  title,
  onClick,
  onContextMenu,
}: SidebarRowProps): JSX.Element {
  return (
    <button
      type="button"
      class={cx("ap-row", (current || pressed) && "is-current", muted && "is-muted", tint && `ap-row--${tint}`)}
      style={indent(level)}
      aria-current={current ? "page" : undefined}
      aria-pressed={pressed}
      title={title}
      onClick={onClick}
      onContextMenu={onContextMenu}
    >
      {icon ? <Icon name={icon} /> : null}
      <span class="ap-row__label">{label}</span>
      {note ? <span class="ap-row__note">{note}</span> : null}
      {has(count) ? <span class={alert ? "ap-badge ap-badge--alert" : "ap-row__count"}>{count}</span> : null}
    </button>
  );
}
