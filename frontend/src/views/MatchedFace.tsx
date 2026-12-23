// The face that matched, on a picture's tile: dashed as a suggestion is and
// without a name, on a picture found by a person searched (board 159) and on
// an image ranked by its faces in Images for a tag (board 27).

import type { JSX } from "preact";
import type { FaceBox as FaceBoxValue, FileRow } from "../api";
import { t } from "../i18n";
import { boxOnTile } from "../personsearch";
import { shownSize } from "../sizes";
import { FaceBox } from "../ui";

/** The tile's width over its height: four thirds (tilesize.tileWidth). */
const TILE_RATIO = 4 / 3;

export interface MatchedFaceProps {
  file: FileRow;
  box: FaceBoxValue;
  /** The quarter turns the tile draws the picture at. */
  turn: number;
}

/** The face's box, placed where the tile shows it. */
export function MatchedFace({ file, box, turn }: MatchedFaceProps): JSX.Element {
  const shown = shownSize({ ...file, turn });
  const b = boxOnTile(box, turn, shown ? shown.width / shown.height : 0, TILE_RATIO);
  return <FaceBox x={b.x} y={b.y} width={b.w} height={b.h} look="suggested" aria-label={t("person.box")} />;
}
