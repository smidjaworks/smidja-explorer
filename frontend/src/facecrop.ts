// A face's cut-out (boards 146 and 147): the file's own thumbnail, placed
// in a square frame so that the face's box fills it. Go serves no picture
// of a face; the frame hides the rest of the thumbnail.

import type { FaceBox } from "./api";

/** Where a picture goes in a square frame of side px: its size and its offset, in px. */
export interface FaceCrop {
  width: number;
  height: number;
  left: number;
  top: number;
}

/** How much of the box's side is shown around a face, each way: a cut-out is a little wider than the detector's box. */
export const FACE_MARGIN = 0.15;

/**
 * Places a picture of width by height (any unit: only the shape counts) in a
 * frame of side px so that the box, a square around its centre with the
 * margin, fills the frame. A box at the picture's edge is shown as far as the
 * picture goes: the frame is never left empty where the picture has pixels.
 */
export function faceCrop(box: FaceBox, width: number, height: number, side: number): FaceCrop {
  if (!(width > 0) || !(height > 0) || !(box.w > 0) || !(box.h > 0))
    return { width: side, height: side, left: 0, top: 0 };
  const shown = Math.min(Math.max(box.w * width, box.h * height) * (1 + 2 * FACE_MARGIN), width, height);
  const scale = side / shown;
  const w = width * scale;
  const h = height * scale;
  const within = (at: number, most: number): number => Math.min(0, Math.max(at, most));
  return {
    width: w,
    height: h,
    left: within(side / 2 - (box.x + box.w / 2) * w, side - w),
    top: within(side / 2 - (box.y + box.h / 2) * h, side - h),
  };
}
