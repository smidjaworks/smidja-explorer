// The tile's Find similar (design board 71): GridTile's action, the same
// button on every grid of pictures, left of the heart. While it cannot run
// it stays in its place, disabled, with the reason as its tooltip; a file
// that is not an image, or is gone, has none.

import type { JSX } from "preact";
import type { FileRow, SimilarFolder } from "../api";
import * as fs from "../findsimilar";
import { t } from "../i18n";
import { Button } from "../ui";
import { offText } from "./similarText";

export interface TileFindProps {
  row: FileRow;
  /** The folder of the scope, when the screen has one open; else the one the file is in. */
  folder?: SimilarFolder | undefined;
  /** Called before the tab opens: a dialog the tile is in closes. */
  leave?: (() => void) | undefined;
}

/** The tooltip: what it does, or why it cannot run. No key: Shift S finds from the selection, not from the tile. */
function titleOf(block: fs.Block | undefined): string {
  return block === undefined ? t("action.findSimilar") : offText(block);
}

/** Find similar on one file, as GridTile's action; nothing for a file it cannot be offered on. */
export function TileFind({ row, folder, leave }: TileFindProps): JSX.Element | null {
  if (!fs.offered(row)) return null;
  const block = fs.blockOf([row.id]);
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
      title={titleOf(block)}
      disabled={block !== undefined}
      onClick={find}
    />
  );
}

/** The action of a file's tile, or none: what GridTile's action prop takes. */
export function tileAction(row: FileRow, folder?: SimilarFolder, leave?: () => void): { action?: JSX.Element } {
  return fs.offered(row) ? { action: <TileFind row={row} folder={folder} leave={leave} /> } : {};
}
