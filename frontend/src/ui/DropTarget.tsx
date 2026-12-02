import type { ComponentChildren, JSX } from "preact";
import { cx, has } from "./cx";
import { useDrop, type DropProps } from "./drop";

export interface DropTargetProps extends DropProps {
  /** inside (default): the outline 2px within the edge, for rows, tiles, tabs, a tree line, a sidebar section. outside: 2px beyond it, for a field or a button whose own edge stays seen. area: a dashed box that waits for a drop and darkens under one. */
  edge?: "inside" | "outside" | "area";
  /** What the drop does, on a veil over the target while over, such as Copy 14 items to Characters: for a large target, the open folder. */
  veil?: string;
  /** A line under the veil's words, in mute, such as Hold Shift to move them instead. */
  how?: string;
  /** The element. Default div; main for the open folder, the window's main landmark. */
  as?: "div" | "span" | "main";
  /** The screen's own classes for its layout, beside the drop's. */
  class?: string;
  /** Names it, when it is a region of its own. */
  "aria-label"?: string;
  /** What takes the drop. */
  children?: ComponentChildren;
}

export interface DropVeilProps {
  veil: string;
  how: string | undefined;
}

/** The veil over a large target while something is over it: what the drop does and how to change it. */
function DropVeil({ veil, how }: DropVeilProps): JSX.Element {
  return (
    <div class="ap-drop__veil">
      <span class="ap-drop__what">{veil}</span>
      {has(how) ? <span class="ap-drop__how">{how}</span> : null}
    </div>
  );
}

/**
 * Where a drag can be let go: the dashed outline in text while something it
 * takes is over it, as the screen says with `over` or Wails marks it while
 * files from Explorer are held over it (`files`). One look for every drop.
 */
export function DropTarget(props: DropTargetProps): JSX.Element {
  const { edge = "inside", veil, how, as = "div", class: own, "aria-label": ariaLabel, children } = props;
  const drop = useDrop<HTMLElement>(props);
  const Tag = as;
  const veiled = has(veil);
  return (
    <Tag
      {...drop.attributes}
      ref={(el: HTMLElement | null) => {
        drop.ref.current = el;
      }}
      class={cx("ap-droptarget", drop.classes, `ap-drop--${edge}`, veiled && "ap-drop--veil", own)}
      aria-label={ariaLabel}
      {...drop.handlers}
    >
      {children}
      {veiled && drop.over ? <DropVeil veil={veil} how={how} /> : null}
    </Tag>
  );
}
