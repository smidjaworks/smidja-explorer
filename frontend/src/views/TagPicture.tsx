// A person tag in a list (board 146, section 6): one of the faces the tag
// is recognised by, round at an icon's size, in place of the kind's icon,
// and the count of pictures that wait for it, found by face, which opens
// the person in Faces (board 172). The only markup written here is layout.

import type { JSX } from "preact";
import type { UsedFace } from "../api";
import { faceCrop } from "../facecrop";
import { formatNumber, t } from "../i18n";
import * as pf from "../personfaces";
import { thumbUrl } from "../picture";
import { Button, FaceCutout, type RelationPicture } from "../ui";

/** The side of a person's face in a list: an icon's. */
export const PERSON_FACE = 16;

/** A face as a list's row takes it: the file's thumbnail, placed so the face fills an icon's frame; empty until the file has a thumbnail. */
export function personPicture(face: UsedFace): RelationPicture {
  if (face.file.thumbV === "" || face.width <= 0 || face.height <= 0) return {};
  return {
    src: thumbUrl(face.file.id, face.file.thumbV),
    place: faceCrop(face.box, face.width, face.height, PERSON_FACE),
  };
}

export interface PersonNameProps {
  /** The tag's name as shown. */
  name: string;
  face: UsedFace;
}

/** A person's name with one of its faces before it. */
export function PersonName({ name, face }: PersonNameProps): JSX.Element {
  return (
    <span class="person-name">
      <FaceCutout size={PERSON_FACE} shape="round" {...personPicture(face)} />
      {name}
    </span>
  );
}

export interface WaitingCountProps {
  tag: number;
  /** The pictures that wait in Review for the tag, found by face. */
  count: number;
}

/** The count of pictures that wait for a person, found by face: a press that opens the person in Faces (board 172). */
export function WaitingCount({ tag, count }: WaitingCountProps): JSX.Element {
  const label = t("tags.face.waiting", { count });
  return (
    <Button size="xs" variant="plain" icon="check" title={label} aria-label={label} onClick={() => pf.openWaiting(tag)}>
      {formatNumber(count)}
    </Button>
  );
}
