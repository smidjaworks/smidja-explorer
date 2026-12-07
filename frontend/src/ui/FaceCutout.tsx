import type { JSX } from "preact";
import { cx, has } from "./cx";

/** Where a picture goes inside a cut-out's frame: its size and its offset from the frame's top left, in px. */
export interface CutoutPlace {
  width: number;
  height: number;
  left: number;
  top: number;
}

export interface FaceCutoutProps {
  /** The picture the face is cut from: the file's own thumbnail. Without one the frame is empty. */
  src?: string;
  /** Where the picture goes in the frame so that the face fills it. Without one the picture covers the frame. */
  place?: CutoutPlace;
  /** The frame's side in px: 20 in a row of a list, 40 in a row of faces, 56 in a tag's faces, 72 beside Why, 96 in the grid of the Faces view. Default 40. */
  size?: number;
  /** `round` where it stands for a person in place of an icon. Default `square`. */
  shape?: "square" | "round";
  /** Dashed and empty: a picture that gave no face yet and waits for the owner's answer. */
  waiting?: boolean;
  /** A flat colour in place of a picture, for a mock-up. */
  tone?: string;
  /** Ticked in a grid of faces (board 151): the 3px accent edge, and `aria-pressed` on the button. Left out where faces are not selected. */
  selected?: boolean;
  /** For a still board: drawn with the ring, the face the keys are on. */
  focused?: boolean;
  /** Makes it a button: opens the face's picture or its menu; in a grid of faces the screen reads Ctrl and Shift from the event. */
  onClick?: (event: MouseEvent) => void;
  /** Names it. Without a name it is decoration beside words that say who it is. */
  "aria-label"?: string;
}

const px = (n: number): string => `${+n.toFixed(2)}px`;

/** The picture inside the frame: placed so the face fills it, or covering it. */
function picture(src: string, place: CutoutPlace | undefined): JSX.Element {
  if (!place) return <img class="ap-cutout__cover" src={src} alt="" draggable={false} />;
  const style = { width: px(place.width), height: px(place.height), left: px(place.left), top: px(place.top) };
  return <img src={src} alt="" draggable={false} style={style} />;
}

/** The frame's classes for its shape and state. */
function classesOf(
  shape: "square" | "round",
  waiting: boolean,
  selected: boolean | undefined,
  focused: boolean,
): string {
  return cx(
    "ap-cutout",
    shape === "round" && "ap-cutout--round",
    waiting && "ap-cutout--waiting",
    selected === true && "is-selected",
    focused && "is-focused",
  );
}

/** A face cut out of a picture: the picture's thumbnail behind a small frame, placed so that the face fills it. */
export function FaceCutout({
  src,
  place,
  size = 40,
  shape = "square",
  waiting = false,
  tone,
  selected,
  focused = false,
  onClick,
  "aria-label": ariaLabel,
}: FaceCutoutProps): JSX.Element {
  const classes = classesOf(shape, waiting, selected, focused);
  const style = { width: px(size), height: px(size), ...(has(tone) ? { background: tone } : {}) };
  const inside = has(src) && !waiting ? picture(src, place) : null;
  if (onClick) {
    return (
      <button
        type="button"
        class={classes}
        style={style}
        aria-label={ariaLabel}
        {...(selected === undefined ? {} : { "aria-pressed": selected })}
        onClick={onClick}
      >
        {inside}
      </button>
    );
  }
  if (has(ariaLabel)) {
    return (
      <span role="img" class={classes} style={style} aria-label={ariaLabel}>
        {inside}
      </span>
    );
  }
  return (
    <span class={classes} style={style} aria-hidden="true">
      {inside}
    </span>
  );
}
