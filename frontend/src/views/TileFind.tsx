// The tile's Find similar (design board 71): GridTile's action, the same
// button on every grid of pictures, left of the heart. It runs on every
// computer, on Layout while the image model cannot (board 221); a file
// that is not an image, or is gone, has none.

import type { JSX } from "preact";
import type { FileRow, SimilarFolder } from "../api";
import * as fs from "../findsimilar";
import { t } from "../i18n";
import { Button } from "../ui";

export interface TileFindProps {
  row: FileRow;
  /** The folder of the scope, when the screen has one open; else the one the file is in. */
  folder?: SimilarFolder | undefined;
  /** Called before the tab opens: a dialog the tile is in closes. */
  leave?: (() => void) | undefined;
}

/** Find similar on one file, as GridTile's action; nothing for a file it cannot be offered on. */
export function TileFind({ row, folder, leave }: TileFindProps): JSX.Element | null {
  if (!fs.offered(row)) return null;
  const find = (): void => {
    leave?.();
    void fs.findSimilarOf([row], folder);
  };
  return (
    <Button
      variant="plain"
      size="xs"
      icon="find-similar"
      iconOnly
      aria-label={t("action.findSimilar")}
      title={t("action.findSimilar")}
      onClick={find}
    />
  );
}

/** The action of a file's tile, or none: what GridTile's action prop takes. */
export function tileAction(row: FileRow, folder?: SimilarFolder, leave?: () => void): { action?: JSX.Element } {
  return fs.offered(row) ? { action: <TileFind row={row} folder={folder} leave={leave} /> } : {};
}
