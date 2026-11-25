import type { JSX } from "preact";
import { cx, has } from "./cx";

export interface GroupHeaderProps {
  /** The name of the group, in the strong body weight. */
  name: string;
  /** How many items it holds, as a count badge. */
  count?: string | number;
  /** Short text at the right, in mute. */
  note?: string;
  /** Stays at the top of the scrolling panel while its group is scrolled. */
  sticky?: boolean;
  /** Tooltip. */
  title?: string;
  /** Makes the whole header a button. The event tells whether Ctrl or Shift was held. */
  onClick?: (event: MouseEvent) => void;
}

/** The heading over a group of items in a grid or a list. */
export function GroupHeader({ name, count, note, sticky = false, title, onClick }: GroupHeaderProps): JSX.Element {
  const className = cx("ap-group", sticky && "ap-group--sticky", onClick && "ap-group--button");
  const parts = (
    <>
      <span class="ap-group__name">{name}</span>
      {has(count) ? <span class="ap-badge ap-badge--count">{count}</span> : null}
      {note ? <span class="ap-group__note">{note}</span> : null}
    </>
  );
  if (!onClick) {
    return (
      <div class={className} title={title}>
        {parts}
      </div>
    );
  }
  return (
    <button type="button" class={className} title={title} onClick={onClick}>
      {parts}
    </button>
  );
}
