// A face of a file as the app shows it outside the picture (ADR 0065 §8,
// boards 146 and 147): the design system's FaceCutout over the file's own
// thumbnail, placed by the face's box. No picture of a face is made; where
// Go gave no size of the picture, the thumbnail's own shape is used.

import type { ComponentChildren, JSX } from "preact";
import type { FaceBox, FileRow } from "../api";
import { faceCrop } from "../facecrop";
import { thumbUrl } from "../picture";
import { sizeOf } from "../thumbsize";
import { FaceCutout } from "../ui";

export interface FaceCutProps {
  /** The file the face is in: its ID and its thumbnail's version. */
  file: Pick<FileRow, "id" | "thumbV">;
  /** The face's box, as fractions of the picture after orientation. */
  box: FaceBox;
  /** The picture's size as the detector read it; 0 or left out, the thumbnail's own shape is measured. */
  width?: number;
  height?: number;
  /** The frame's side in px. */
  size: number;
  shape?: "square" | "round";
  /** Cut from the large thumbnail (default), or from the small one a tile already shows. */
  large?: boolean;
  onClick?: (event: MouseEvent) => void;
  /** Selected in a grid that selects; left out where faces are not selected. */
  selected?: boolean;
  /** Only suggested, not yet the owner's (board 163): dashed inside. */
  suggested?: boolean;
  /** The match's score of a suggested face, formatted. */
  badge?: string;
  /** Review's tick over the face (board 163). */
  children?: ComponentChildren;
  "aria-label"?: string;
}

/** The cut-out's picture: the thumbnail and where the face is in it, or nothing until both are known. */
function pictureOf(
  file: FaceCutProps["file"],
  box: FaceBox,
  width: number,
  height: number,
  size: number,
  large: boolean,
) {
  const src = file.thumbV === "" ? undefined : thumbUrl(file.id, file.thumbV, large);
  if (src === undefined) return {};
  const known = width > 0 && height > 0 ? { width, height } : sizeOf(src);
  return known ? { src, place: faceCrop(box, known.width, known.height, size) } : {};
}

/** A face cut out of its file's thumbnail; an empty frame until the thumbnail and its shape are known. */
export function FaceCut({
  file,
  box,
  width = 0,
  height = 0,
  size,
  shape = "square",
  large = true,
  selected,
  suggested = false,
  badge,
  children,
  onClick,
  "aria-label": ariaLabel,
}: FaceCutProps): JSX.Element {
  const picture = pictureOf(file, box, width, height, size, large);
  return (
    <FaceCutout
      size={size}
      shape={shape}
      {...picture}
      {...(onClick ? { onClick } : {})}
      {...(selected === undefined ? {} : { selected })}
      {...(ariaLabel === undefined ? {} : { "aria-label": ariaLabel })}
      {...(badge === undefined ? {} : { badge })}
      suggested={suggested}
    >
      {children}
    </FaceCutout>
  );
}
