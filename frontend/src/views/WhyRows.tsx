// Why an item is on a file (boards 4, 39 and 60): the evidence in one
// PropertyList; an item found by face has the matched face beside it, cut
// out of the picture at 72 px (board 146, section 3). The only markup
// written here is layout.

import type { JSX } from "preact";
import type { FileRow, ReviewEntry } from "../api";
import { t } from "../i18n";
import { PropertyList } from "../ui";
import { FaceCut } from "./FaceCut";
import { matchedFace, whyRows } from "./reviewText";

/** The side of the matched face's cut-out. */
export const WHY_FACE = 72;

export interface WhyRowsProps {
  entry: ReviewEntry;
  /** The file the item is on, for the matched face; undefined until its row is here. */
  file: Pick<FileRow, "id" | "thumbV"> | undefined;
}

/** The evidence of an item, with the face that matched when a face found it. */
export function WhyRows({ entry, file }: WhyRowsProps): JSX.Element {
  const rows = <PropertyList items={whyRows(entry)} />;
  const face = matchedFace(entry);
  if (!face || !file) return rows;
  return (
    <div class="why-face">
      <FaceCut file={file} box={face} size={WHY_FACE} aria-label={t("review.why.faceCut")} />
      {rows}
    </div>
  );
}
