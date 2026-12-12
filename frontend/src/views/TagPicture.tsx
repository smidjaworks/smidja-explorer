// What stands for a tag before its name (boards 146, 172 and 230): the
// picture the owner gave it, else the face it is recognised by, else its
// kind's icon (tagpicture.ts), round at 20 px in a list and square at 72 px
// where the tag is shown alone; and the count of pictures that wait for a
// person, found by face, which opens the person in Faces. The picture is
// decoration beside the name. The only markup written here is layout.

import type { JSX } from "preact";
import type { Tag } from "../api";
import { formatNumber, t } from "../i18n";
import * as pf from "../personfaces";
import { pictureOf, SHOWN_LARGE, SHOWN_SMALL } from "../tagpicture";
import { Button, FaceCutout } from "../ui";

export interface TagPictureProps {
  tag: Tag;
  /** Square at 72 px, for the tag shown alone; else round at 20 px, for a list. */
  large?: boolean;
  /** Makes it a button, with the name it is given. */
  onClick?: (event: MouseEvent) => void;
  "aria-label"?: string;
}

/** A tag's picture. */
export function TagPicture({ tag, large = false, onClick, "aria-label": ariaLabel }: TagPictureProps): JSX.Element {
  const size = large ? SHOWN_LARGE : SHOWN_SMALL;
  return (
    <FaceCutout
      size={size}
      shape={large ? "square" : "round"}
      {...pictureOf(tag, size)}
      {...(onClick ? { onClick } : {})}
      {...(ariaLabel === undefined ? {} : { "aria-label": ariaLabel })}
    />
  );
}

export interface PicturedNameProps {
  tag: Tag;
  /** The tag's name as shown. */
  name: string;
}

/** A tag's name in a list with its picture before it. */
export function PicturedName({ tag, name }: PicturedNameProps): JSX.Element {
  return (
    <span class="pictured-name">
      <TagPicture tag={tag} />
      <span class="pictured-name__text">{name}</span>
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
