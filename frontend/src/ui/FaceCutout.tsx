import type { ComponentChildren, CSSProperties, JSX } from "preact";
import { cx, has } from "./cx";
import { Icon, type IconName } from "./Icon";

/** Where a picture goes inside a cut-out's frame: its size and its offset from the frame's top left, in px. */
export interface CutoutPlace {
  width: number;
  height: number;
  left: number;
  top: number;
}

/** Quarter turns clockwise a picture is drawn with. */
export type CutoutTurn = 0 | 1 | 2 | 3;

export interface FaceCutoutProps {
  /** The picture the face is cut from: the file's own thumbnail. Without one the frame is empty. */
  src?: string;
  /** Where the picture goes in the frame so that the face fills it. Without one the picture covers the frame. */
  place?: CutoutPlace;
  /** Quarter turns clockwise the picture is drawn with (ADR 0042); `place` is where it goes once turned. Default 0. */
  turn?: CutoutTurn;
  /** Without a picture: the icon in its middle at 16 px, such as a tag's kind. Round it has no ground, so a list of pictures and icons keeps one edge. */
  icon?: IconName;
  /** The frame's side in px: 20 in a row of a list, 40 in a row of faces, 56 in a tag's faces, 72 beside Why, 96 in the grid of the Faces view. Default 40. */
  size?: number;
  /** `round` where it stands for a person in place of an icon. Default `square`. */
  shape?: "square" | "round";
  /** Dashed and empty: a picture that gave no face yet and waits for the owner's answer. */
  waiting?: boolean;
  /** A flat colour in place of a picture, for a mock-up. */
  tone?: string;
  /** Selected in a grid that selects: the 3px accent edge, and `aria-pressed` on the button. Left out where faces are not selected; a grid that ticks (board 163) uses `children`. */
  selected?: boolean;
  /** Only suggested, not yet the owner's (board 163): a dashed edge inside the frame, as GridTile's `suggested`. */
  suggested?: boolean;
  /** In a grid of faces: a short word at the bottom left, as GridTile's badge: the match's score of a suggested face. */
  badge?: string;
  /** In a grid of faces: one control at the top left over the face, as GridTile's overlay: Review's tick. Its presses stay in it. */
  children?: ComponentChildren;
  /** For a still board: drawn with the ring, the face the keys are on. */
  focused?: boolean;
  /** Makes it a button: opens the face's picture or its menu; in a grid of faces the screen reads Ctrl and Shift from the event. */
  onClick?: (event: MouseEvent) => void;
  /** Names it. Without a name it is decoration beside words that say who it is. */
  "aria-label"?: string;
}

const px = (n: number): string => `${+n.toFixed(2)}px`;

/** The style of a picture that fills `place` once turned by quarter turns: its own box has the sides swapped for a quarter, about the same middle. */
export function turnedStyle(place: CutoutPlace, turn: CutoutTurn): CSSProperties {
  const swap = turn % 2 === 1;
  const width = swap ? place.height : place.width;
  const height = swap ? place.width : place.height;
  return {
    width: px(width),
    height: px(height),
    left: px(place.left + (place.width - width) / 2),
    top: px(place.top + (place.height - height) / 2),
    ...(turn === 0 ? {} : { transform: `rotate(${turn * 90}deg)` }),
  };
}

/** What is inside the frame: the picture placed so the face fills it, or covering it; else the icon; else nothing. */
function contents({ src, place, turn = 0, icon, waiting }: FaceCutoutProps): JSX.Element | null {
  if (waiting) return null;
  if (!has(src)) return icon ? <Icon name={icon} /> : null;
  if (!place) return <img class="ap-cutout__cover" src={src} alt="" loading="lazy" draggable={false} />;
  return <img src={src} alt="" loading="lazy" draggable={false} style={turnedStyle(place, turn)} />;
}

/** What the frame's classes are made of. */
interface Looks {
  shape: "square" | "round";
  waiting: boolean;
  suggested: boolean;
  selected: boolean | undefined;
  focused: boolean;
  icon: boolean;
}

/** The frame's classes for its shape and state. */
function classesOf({ shape, waiting, suggested, selected, focused, icon }: Looks): string {
  return cx(
    "ap-cutout",
    shape === "round" && "ap-cutout--round",
    waiting && "ap-cutout--waiting",
    icon && "ap-cutout--icon",
    suggested && "ap-cutout--suggested",
    selected === true && "is-selected",
    focused && "is-focused",
  );
}

/** A press inside the tick stays there: the face's button under it does not hear it. */
const stay = (e: Event): void => e.stopPropagation();

/** The cut-out with its tick over it and its badge, in a positioned box of its size: the tick is never inside the button. */
function tiled(cut: JSX.Element, children: ComponentChildren, badge: string | undefined): JSX.Element {
  return (
    <span class="ap-cutout-tile">
      {cut}
      {children == null ? null : (
        <span class="ap-cutout__over" onClick={stay} onDblClick={stay}>
          {children}
        </span>
      )}
      {has(badge) ? <span class="ap-cutout__badge">{badge}</span> : null}
    </span>
  );
}

/** A face cut out of a picture: the picture's thumbnail behind a small frame, placed so that the face fills it. */
export function FaceCutout(props: FaceCutoutProps): JSX.Element {
  const { src, icon, size = 40, shape = "square", waiting = false, tone, selected, suggested = false } = props;
  const { badge, children, focused = false, onClick, "aria-label": ariaLabel } = props;
  const bare = icon !== undefined && !has(src) && !waiting;
  const classes = classesOf({ shape, waiting, suggested, selected, focused, icon: bare });
  const style = { width: px(size), height: px(size), ...(has(tone) ? { background: tone } : {}) };
  const inside = contents(props);
  const cut = frame({ classes, style, inside, selected, onClick, ariaLabel });
  return children != null || has(badge) ? tiled(cut, children, badge) : cut;
}

/** What the frame is drawn from. */
interface FrameParts {
  classes: string;
  style: CSSProperties;
  inside: JSX.Element | null;
  selected: boolean | undefined;
  onClick: ((event: MouseEvent) => void) | undefined;
  ariaLabel: string | undefined;
}

/** The frame: a button with onClick, a picture with a name, else decoration. */
function frame({ classes, style, inside, selected, onClick, ariaLabel }: FrameParts): JSX.Element {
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
