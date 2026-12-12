import type { ComponentChildren, JSX } from "preact";
import { cx, has } from "./cx";
import type { IconName } from "./Icon";
import { Status, type Tone } from "./Status";

/** One segment of the status bar: a part of the background work, said as a Status. */
export interface StatusBarItem {
  /** Names the segment; the order is the screen's. */
  readonly key: string;
  readonly tone: Tone;
  /** In place of the dot, such as pause or alert. */
  readonly icon?: IconName;
  /** The state in a word or two. */
  readonly label: string;
  /** A few words after it, in mute: how far, why, since when. */
  readonly detail?: string;
  /** The tooltip: the facts the section's heading gives, a line each. */
  readonly title?: string;
  /** Makes the segment a button: a click, Enter or Space opens the place that says the rest, or a Popover over the button it is handed. */
  readonly onOpen?: (button: HTMLElement) => void;
}

export interface StatusBarProps {
  /** The segments at the right, in a fixed order. */
  items: readonly StatusBarItem[];
  /** The screen's own counts at the left. */
  start?: ComponentChildren;
  /** The app's version at the right. */
  end?: string;
  /** Names the line. */
  "aria-label": string;
}

export interface StatusBarSegmentProps {
  item: StatusBarItem;
}

/** One segment: a button when it opens something, else its Status alone. */
function StatusBarSegment({ item }: StatusBarSegmentProps): JSX.Element {
  const status = (
    <Status
      tone={item.tone}
      {...(item.icon ? { icon: item.icon } : {})}
      {...(has(item.detail) ? { detail: item.detail } : {})}
    >
      {item.label}
    </Status>
  );
  const title = has(item.title) ? item.title : undefined;
  const { onOpen } = item;
  if (!onOpen) {
    return (
      <span class="ap-statusbar__seg" title={title}>
        {status}
      </span>
    );
  }
  return (
    <button type="button" class="ap-statusbar__seg" title={title} onClick={(e) => onOpen(e.currentTarget)}>
      {status}
    </button>
  );
}

/** The window's last line: the screen's counts at the left, a segment per part of the background work, the version. */
export function StatusBar({ items, start, end, "aria-label": ariaLabel }: StatusBarProps): JSX.Element {
  return (
    <footer class={cx("ap-statusbar")} aria-label={ariaLabel}>
      <span class="ap-statusbar__start">{start}</span>
      {items.map((item) => (
        <StatusBarSegment key={item.key} item={item} />
      ))}
      {has(end) ? <span class="ap-statusbar__end ap-mono">{end}</span> : null}
    </footer>
  );
}
