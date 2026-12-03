import type { JSX } from "preact";
import { cx, has } from "./cx";

export interface FolderTileProps {
  name: string;
  /** What is inside, such as 640 images. */
  count?: string;
  selected?: boolean;
  /** On the clipboard, waiting for paste: the opacity-cut token, as an image tile's cut. */
  cut?: boolean;
  /** Tooltip, such as the full path. */
  title?: string;
  /** Makes the tile a button of its own. Without it, the grid around it takes the clicks and the keys. */
  onClick?: () => void;
}

/** The folder drawn on a folder tile. */
function FolderGlyph(): JSX.Element {
  return (
    <svg
      width="22"
      height="18"
      viewBox="0 0 22 18"
      fill="none"
      stroke="currentColor"
      stroke-width="1.5"
      stroke-linejoin="round"
      aria-hidden
    >
      <path d="M1 3h7l2 2h11v12H1z" />
    </svg>
  );
}

/** A folder in the grid view. */
export function FolderTile({
  name,
  count,
  selected = false,
  cut = false,
  title,
  onClick,
}: FolderTileProps): JSX.Element {
  const classes = cx("ap-folder", selected && "is-selected", cut && "is-cut");
  const inside = (
    <>
      <FolderGlyph />
      <span class="ap-folder__text">
        <span class="ap-folder__name">{name}</span>
        {has(count) ? <span class="ap-mono ap-folder__count">{count}</span> : null}
      </span>
    </>
  );
  if (!onClick) {
    return (
      <div class={classes} title={title}>
        {inside}
      </div>
    );
  }
  return (
    <button type="button" class={classes} title={title} onClick={onClick}>
      {inside}
    </button>
  );
}
