import type { ComponentChildren, CSSProperties, JSX } from "preact";
import { Checkbox } from "./Checkbox";
import { cx, has } from "./cx";
import { keepPress } from "./keys";
import { useTilePlays } from "./tileplays";
import { MediumBadge, type MediumState } from "./MediumBadge";

export interface GridTileProps {
  /** The thumbnail. Without one the tile is a flat placeholder. */
  src?: string;
  alt?: string;
  /**
   * hover and focus only show the state; the real ones come from the pointer and the keyboard. cut: on the
   * clipboard, waiting for paste. gone: no longer there or cannot be reached, its picture grey under a veil.
   */
  state?: "default" | "hover" | "selected" | "focus" | "loading" | "error" | "cut" | "gone";
  /** CSS aspect ratio of the image. Default 3 / 4. */
  ratio?: string;
  /** Format badge, bottom left: GIF, a video length, a page count. */
  badge?: string;
  /** The file's tags as small Chips on the foot of the picture, beside the badge: one line, clear of the corner's controls, so they take no room under the tile (board 154). Their box has the class ap-tile__tags. */
  tags?: ComponentChildren;
  /** The medium's group as a MediumBadge, top right: Photo, Art, AI-generated, Screenshot. */
  medium?: string;
  /** Filled when confirmed, dashed when only suggested. Default confirmed. */
  mediumState?: MediumState;
  /** The state in words, for the badge's tooltip. */
  mediumStateLabel?: string;
  /** The badge's tooltip in full, such as "Art: sketch, suggested"; default the medium and the state. */
  mediumTitle?: string;
  /** Caption under the tile; off in the default grid. A Marked marks the words a search matched. */
  label?: string | JSX.Element;
  /** Placeholder colour for mockups. */
  tone?: string;
  /** Fixed height in px, for rows of one height; replaces ratio. */
  height?: number;
  /** For a file that is not an image: its type, shown in place of a picture. */
  kind?: string;
  /** For a file that is not an image: the system's icon of its type, centred above the type. */
  icon?: string;
  /** File name under the tile, in text colour. */
  name?: string;
  /**
   * For error: why, in a few words. For gone: where it went, at the top left, such as "In the recycle bin";
   * leave it out in a small grid, where the screen's banner says it once.
   */
  reason?: string;
  /** Tooltip, such as the full name. */
  title?: string;
  onDblClick?: () => void;
  /** The picture did not load. */
  onPictureError?: () => void;
  /** The icon did not load; the tile keeps the type alone. */
  onIconError?: () => void;
  /** Overlay inside the image box. */
  children?: ComponentChildren;
  /**
   * One control in the bottom-right corner, such as the favourites heart (a
   * small plain icon Button with pressed). Shown while the pointer is over the
   * tile or the focus is in it; its presses, clicks and Enter or Space stay in
   * it, so they neither select nor open the file.
   */
  corner?: ComponentChildren;
  /** Keep the corner control shown without the pointer, such as the filled heart of a favourite. */
  cornerShown?: boolean;
  /**
   * The tile's own action, left of the corner control in the same corner:
   * Find similar, the smallest plain icon Button with the find-similar icon.
   * Shown only while the pointer is over the tile or the focus is in it,
   * never by cornerShown; Tab reaches it before the corner control, and its
   * presses stay in it, as the corner's do.
   */
  action?: ComponentChildren;
  /** Only suggested, not yet the owner's: a sequence's offered step (board 117), drawn with a dashed edge inside the picture. */
  suggested?: boolean;
  /**
   * A group folded into this one tile, such as a confirmed sequence (board 128): the tile is drawn as a stack, two
   * sheets' edges behind the picture at its top right, and this control sits at its top left, the smallest Button
   * with the group's count that opens it. Its presses stay in it, as the corner's do.
   */
  stack?: ComponentChildren;
  /**
   * The owner's turn of the picture (ADR 0042), in degrees clockwise: the thumbnail is drawn turned, a quarter turn
   * fitted to the tile's box; the thumbnail itself is not made again.
   */
  turn?: 0 | 90 | 180 | 270;
  /**
   * For an animated file (ADR 0068, board 150): the animated preview. It is fetched and drawn over the still only
   * while the tile plays: 300 ms after the pointer came over it, or by playing. One tile plays at a time, the one
   * under the pointer first; leaving it brings the still back. Leave it out to keep the tile still, as with reduced
   * motion or the setting off; the badge says the file is animated either way.
   */
  animation?: string;
  /** Play without the pointer, while it is over no other animated tile: the cursor's tile. */
  playing?: boolean;
  /** The animation did not load; the tile keeps its still. */
  onAnimationError?: () => void;
  /** A tick at the top left of the picture, such as Review's and Tag match's (boards 109, 134): its clicks are kept from the tile's. */
  tick?: TileTick;
}

/** The tick of a tile: a box on the picture, named by the file. */
export interface TileTick {
  checked: boolean;
  /** Names the box: the file's name. */
  label: string;
  /** A click on the box, before the tile's own; the screen stops the tile's click from following. */
  onTick: (event: MouseEvent) => void;
  /** The box's own change, where the screen answers it apart from the click. */
  onChange?: () => void;
}

export interface TileTickBoxProps {
  tick: TileTick;
}

/** The box at the top left of a tile's picture. */
function TileTickBox({ tick }: TileTickBoxProps): JSX.Element {
  return (
    <span class="ap-tile__tick" onClickCapture={tick.onTick}>
      <Checkbox
        onPicture
        checked={tick.checked}
        aria-label={tick.label}
        {...(tick.onChange ? { onChange: tick.onChange } : {})}
      />
    </span>
  );
}

export interface TileCornerProps {
  /** Shown without the pointer too; the action is not. */
  shown: boolean;
  action: ComponentChildren;
  children: ComponentChildren;
}

/** Stops an event at the corner, so the grid under it does not select or open the file. */
const keep = (event: Event): void => event.stopPropagation();

/** The corner of a tile that holds its controls: the action, then the corner control. */
function TileCorner({ shown, action, children }: TileCornerProps): JSX.Element {
  return (
    <span
      class={cx("ap-tile__corner", shown && "is-shown")}
      onMouseDown={keep}
      onClick={keep}
      onDblClick={keep}
      onKeyDown={keepPress}
    >
      {action ? <span class="ap-tile__action">{action}</span> : null}
      {children}
    </span>
  );
}

export interface TileMediumProps {
  medium: string | undefined;
  state: MediumState | undefined;
  stateLabel: string | undefined;
  title: string | undefined;
}

/** The medium badge in the top right corner of a tile, when the file has a medium. */
function TileMedium({ medium, state, stateLabel, title }: TileMediumProps): JSX.Element | null {
  if (!has(medium)) return null;
  return (
    <span class="ap-tile__medium">
      <MediumBadge
        state={state ?? "confirmed"}
        {...(has(stateLabel) ? { stateLabel } : {})}
        {...(has(title) ? { title } : {})}
      >
        {medium}
      </MediumBadge>
    </span>
  );
}

/** A file that is not an image: it has a type or an icon in place of a picture. */
const isKind = (kind: string | undefined, icon: string | undefined): boolean => has(kind) || has(icon);

/** Loading, failed and non-image tiles are flat: no picture, no tone, no overlay. */
const isFlat = (state: GridTileProps["state"], kind: boolean): boolean =>
  state === "loading" || state === "error" || kind;

/** The size of the image box, and its colour when it has one. */
function boxStyle(height: number | undefined, ratio: string, background: string | undefined): CSSProperties {
  const shape = has(height) ? { height: `${height}px` } : { aspectRatio: ratio };
  return background ? { ...shape, background } : shape;
}

export interface TileStandInProps {
  state: GridTileProps["state"];
  reason: string | undefined;
  kind: string | undefined;
  icon: string | undefined;
  onIconError: GridTileProps["onIconError"];
}

/** What stands in for a picture: why it failed or went, the file type's icon, its type. */
function TileStandIn({ state, reason, kind, icon, onIconError }: TileStandInProps): JSX.Element {
  const shown = state !== "error";
  return (
    <>
      {state === "error" && has(reason) ? <span>{reason}</span> : null}
      {state === "gone" && has(reason) ? <span class="ap-tile__gone">{reason}</span> : null}
      {shown && has(icon) ? (
        <img class="ap-tile__icon" src={icon} alt="" draggable={false} onError={onIconError} />
      ) : null}
      {shown && has(kind) ? <span class="ap-mono">{kind}</span> : null}
    </>
  );
}

/** Marks a picture loaded: it fades in over motion-quick (board 110). */
function markLoaded(e: Event): void {
  if (e.currentTarget instanceof HTMLImageElement) e.currentTarget.setAttribute("data-loaded", "");
}

/** A picture already decoded, as when a tile is drawn again, shows at once, before it is painted. */
function shownAtOnce(img: HTMLImageElement | null): void {
  if (img?.complete && img.naturalWidth > 0) img.setAttribute("data-loaded", "");
}

export interface TileStackProps {
  children: ComponentChildren;
}

/** The control of a folded group at the top left of a tile; its presses stay in it. */
function TileStack({ children }: TileStackProps): JSX.Element {
  return (
    <span class="ap-tile__stack" onMouseDown={keep} onClick={keep} onDblClick={keep} onKeyDown={keepPress}>
      {children}
    </span>
  );
}

export interface TileAnimationProps {
  src: string;
  onError: GridTileProps["onAnimationError"];
}

/** The animated preview over the still of a tile that plays; it fades in once it has loaded. */
function TileAnimation({ src, onError }: TileAnimationProps): JSX.Element {
  return (
    <img
      class="ap-tile__anim"
      src={src}
      alt=""
      decoding="async"
      draggable={false}
      ref={shownAtOnce}
      onLoad={markLoaded}
      onError={onError}
    />
  );
}

export interface PictureProps extends GridTileProps {
  /** The tile plays: its animation is drawn over the still. */
  plays: boolean;
}

export interface TileStillProps {
  src: string;
  alt: string;
  onError: GridTileProps["onPictureError"];
}

/** The tile's still picture; it fades in once it has loaded. */
function TileStill({ src, alt, onError }: TileStillProps): JSX.Element {
  return (
    <img
      src={src}
      alt={alt}
      loading="lazy"
      decoding="async"
      draggable={false}
      ref={shownAtOnce}
      onLoad={markLoaded}
      onError={onError}
    />
  );
}

export interface TileMarksProps extends Pick<
  GridTileProps,
  "badge" | "tags" | "stack" | "medium" | "mediumState" | "mediumStateLabel" | "mediumTitle" | "corner" | "action"
> {
  /** A flat tile (a kind's icon, a stand-in) shows no medium. */
  flat: boolean;
  cornerShown: boolean;
}

/** What lies over a tile's picture: the badge and the tags, the folded group, the medium and the corner. */
function TileMarks({
  badge,
  tags,
  stack,
  medium,
  mediumState,
  mediumStateLabel,
  mediumTitle,
  corner,
  cornerShown,
  action,
  flat,
}: TileMarksProps): JSX.Element {
  return (
    <>
      {badge || tags ? (
        <div class="ap-tile__foot">
          {badge ? <span class="ap-tile__badge">{badge}</span> : null}
          {tags}
        </div>
      ) : null}
      {stack ? <TileStack>{stack}</TileStack> : null}
      {flat ? null : (
        <TileMedium medium={medium} state={mediumState} stateLabel={mediumStateLabel} title={mediumTitle} />
      )}
      {corner || action ? (
        <TileCorner shown={cornerShown} action={action}>
          {corner}
        </TileCorner>
      ) : null}
    </>
  );
}

/** The image box of a tile: the picture, or what stands in for it. */
function Picture(props: PictureProps): JSX.Element {
  const { src, alt = "", state, ratio = "3 / 4", tone, height, kind, icon, reason, children, plays, animation } = props;
  const { onPictureError, onIconError, onAnimationError, cornerShown = false } = props;
  const flat = isFlat(state, isKind(kind, icon));
  return (
    <div class="ap-tile__img" style={boxStyle(height, ratio, flat ? undefined : tone)}>
      {src && !flat ? <TileStill src={src} alt={alt} onError={onPictureError} /> : null}
      {plays && has(animation) ? <TileAnimation src={animation} onError={onAnimationError} /> : null}
      {flat ? null : children}
      {props.tick ? <TileTickBox tick={props.tick} /> : null}
      <TileStandIn state={state} reason={reason} kind={kind} icon={icon} onIconError={onIconError} />
      <TileMarks {...props} flat={flat} cornerShown={cornerShown} />
    </div>
  );
}

/** The classes and the angle of a turned tile: a quarter turn is measured to fit the box. */
function turnOf(turn: GridTileProps["turn"]): { classes: string; style: CSSProperties | undefined } {
  if (!turn) return { classes: "", style: undefined };
  return { classes: cx("ap-tile--turn", turn % 180 !== 0 && "ap-tile--side"), style: { "--tile-turn": `${turn}deg` } };
}

/** One image or file in the grid. */
export function GridTile(props: GridTileProps): JSX.Element {
  const { state = "default", suggested = false, kind, icon, name, label, title, onDblClick, turn, stack } = props;
  const turned = turnOf(turn);
  const still = isFlat(state, isKind(kind, icon)) || state === "gone";
  const anim = useTilePlays(still ? undefined : props.animation, props.playing ?? false);
  return (
    <div
      class={cx(
        "ap-tile",
        `ap-tile--${state}`,
        suggested && "ap-tile--suggested",
        stack ? "ap-tile--stack" : false,
        isKind(kind, icon) && "ap-tile--kind",
        turned.classes,
      )}
      style={turned.style}
      title={title}
      onDblClick={onDblClick}
      {...anim.pointer}
    >
      <Picture {...props} plays={anim.plays} />
      {name ? <span class="ap-tile__name">{name}</span> : null}
      {label ? <span class="ap-tile__label">{label}</span> : null}
    </div>
  );
}
