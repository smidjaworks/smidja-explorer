import type { JSX } from "preact";
import { cx, has } from "./cx";

export interface FolderTileProps {
  name: string;
  /** What is inside, such as 640 images. */
  count?: string;
  selected?: boolean;
  /** Tooltip, such as the full path. */
  title?: string;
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
export function FolderTile({ name, count, selected = false, title, onClick }: FolderTileProps): JSX.Element {
  return (
    <button type="button" class={cx("ap-folder", selected && "is-selected")} title={title} onClick={onClick}>
      <FolderGlyph />
      <span class="ap-folder__text">
        <span class="ap-folder__name">{name}</span>
        {has(count) ? <span class="ap-mono ap-folder__count">{count}</span> : null}
      </span>
    </button>
  );
}
