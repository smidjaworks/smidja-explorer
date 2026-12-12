// What stands for a tag before its name (ADR 0078, board 230): the picture
// the owner gave it, else one of the faces it is recognised by, cut from
// the file's thumbnail, else its kind's icon. The one place that decides
// it: the tag manager, the sidebar, the tag field's list, About this tag
// and the choice of a picture all read it here.

import type { Tag, UsedFace } from "./api";
import { faceCrop } from "./facecrop";
import { KIND_ICONS, kindOf } from "./kinds";
import * as pf from "./personfaces";
import { thumbUrl } from "./picture";
import type { RelationPicture } from "./ui";

/** The side of a tag's picture in a list, and where the tag is shown alone. */
export const SHOWN_SMALL = 20;
export const SHOWN_LARGE = 72;

/** Which of the three a tag shows: the owner's picture, its face, its kind's icon. */
export type Shown = "yours" | "face" | "icon";

/** The address of the app's copy of a tag's picture; the version names it, so the webview may keep the answer. */
export const tagPictureUrl = (tag: number, version: string): string =>
  `/tagpicture/${tag}?v=${encodeURIComponent(version)}`;

/** The face a tag is recognised by, when one can be drawn: none before its file has a thumbnail. */
export function faceOf(tag: Tag): UsedFace | undefined {
  const face = tag.byFace ? pf.faceOf.value.get(tag.id) : undefined;
  return face && face.file.thumbV !== "" && face.width > 0 && face.height > 0 ? face : undefined;
}

/** Which of the three a tag shows. */
export const shownOf = (tag: Tag): Shown => (tag.picture ? "yours" : faceOf(tag) ? "face" : "icon");

/** A tag's picture as a frame of `side` px takes it: the owner's fills it, the face is placed so that it does. */
export function pictureOf(tag: Tag, side: number = SHOWN_SMALL): RelationPicture {
  if (tag.picture) return { src: tagPictureUrl(tag.id, tag.picture.version) };
  const face = faceOf(tag);
  if (!face) return { icon: KIND_ICONS[kindOf(tag.type)] };
  return {
    src: thumbUrl(face.file.id, face.file.thumbV, side > SHOWN_SMALL),
    place: faceCrop(face.box, face.width, face.height, side),
  };
}
