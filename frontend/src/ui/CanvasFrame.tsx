import type { ComponentChildren, JSX } from "preact";
import { cx, has } from "./cx";
import { Icon } from "./Icon";

export interface CanvasFrameProps {
  /** The extension's component: in the app, its sandboxed iframe. */
  children?: ComponentChildren;
  /** The component's height in px, 40 to 2,000. Default 320. */
  height?: number;
  /** The extension's name, shown in the corner while the pointer is over it. */
  from?: string;
  /** Shows the corner name without the pointer: for a board, and while the focus is inside. */
  hovered?: boolean;
  /** The focus is inside: the ring on its edge. */
  focused?: boolean;
  /** While focused, bottom left: Esc gives the focus back. */
  escapeHint?: string;
  /** The component asked past the place's limit: a warn line at the foot. */
  resizing?: boolean;
  class?: string;
}

/**
 * The frame around an extension's own canvas component (board 199): the one
 * place a picture is not drawn by the system. A fine edge, the extension's
 * name in the corner while the pointer is over it, the ring while the focus
 * is inside with the hint that Escape gives it back, and a warn line at the
 * foot when the component asked for more height than its place gives.
 */
export function CanvasFrame(props: CanvasFrameProps): JSX.Element {
  const { children, height = 320, from, hovered, focused, escapeHint, resizing } = props;
  return (
    <div
      class={cx("ap-canvas", focused && "is-focus", hovered && "is-hover", props.class)}
      style={{ height: `${height}px` }}
    >
      <div class="ap-canvas__content">{children}</div>
      {has(from) ? (
        <span class="ap-canvas__from">
          <Icon name="extension" size={12} />
          {from}
        </span>
      ) : null}
      {focused && has(escapeHint) ? <span class="ap-canvas__hint">{escapeHint}</span> : null}
      {resizing ? <span class="ap-canvas__limit" /> : null}
    </div>
  );
}
