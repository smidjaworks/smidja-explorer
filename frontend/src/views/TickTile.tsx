// A picture with its tick at the top left, as Review's groups and Tag match
// draw them (boards 109, 134): the tile's own click and menu, and the box's
// click kept apart from the tile's.

import type { JSX } from "preact";
import { Checkbox, GridTile, type GridTileProps } from "../ui";

export interface TileTick {
  checked: boolean;
  /** Names the box: the file's name. */
  label: string;
  /** A click on the box; it stops the tile's own click from following. */
  onBoxClick: (e: MouseEvent) => void;
  /** The box's own change, where the screen answers it apart from the click. */
  onChange?: () => void;
}

export interface TickTileProps {
  /** The tile as drawn: its picture, state, badge, action and double click. */
  tile: GridTileProps;
  /** The tick over it; null for a tile without one. */
  tick: TileTick | null;
  onClick: (e: MouseEvent) => void;
  onContextMenu: (e: MouseEvent) => void;
  /** The file's ID, for a screen that finds its tile in the page. */
  file?: number;
}

/** A picture and its tick at the top left, the box's clicks kept from the tile's. */
export function TickTile({ tile, tick, onClick, onContextMenu, file }: TickTileProps): JSX.Element {
  return (
    <div class="review__tile" data-file={file} onClick={onClick} onContextMenu={onContextMenu}>
      <GridTile {...tile}>
        {tick ? (
          <span class="review__over" onClickCapture={tick.onBoxClick}>
            <Checkbox
              onPicture
              checked={tick.checked}
              aria-label={tick.label}
              {...(tick.onChange ? { onChange: tick.onChange } : {})}
            />
          </span>
        ) : null}
      </GridTile>
    </div>
  );
}
