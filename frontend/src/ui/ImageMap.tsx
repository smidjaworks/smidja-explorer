import type { ComponentChildren, JSX } from "preact";
import { useState } from "preact/hooks";
import { cx } from "./cx";

/** A place to press on an ImageMap, in the picture's own pixels. */
export interface ImageMapHotspot {
  /** `rect` is `[x1, y1, x2, y2]`, `poly` is `[x, y, …]`. */
  readonly shape: "rect" | "poly";
  readonly coords: readonly number[];
  /** Names it: its tooltip and its name for a screen reader. */
  readonly label: string;
  /** A CSS background shown over the label in the tooltip: the preview of the file it names. */
  readonly preview?: string;
}

export interface ImageMapProps {
  /** The picture the extension made, from the app's route. */
  src?: string;
  /** Required by the block: what the picture shows. */
  alt: string;
  /** The picture's own width in pixels: the hotspots' coordinates are in these. */
  width: number;
  /** The picture's own height in pixels. */
  height: number;
  /** Places to press, each a button in this order. */
  hotspots?: readonly ImageMapHotspot[];
  /** For a board: the hotspot under the pointer. */
  hovered?: number;
  /** For a board: the hotspot with the focus ring. */
  focused?: number;
  /** A press, Enter or Space on a hotspot. */
  onHotspot?: (index: number) => void;
  /** For a board without a picture: the stage's colour. */
  tone?: string;
  /** Under the picture in `mute`. */
  caption?: string;
  /** For a board without a picture: drawn on the stage. */
  children?: ComponentChildren;
}

/** Whether the focus an element took is one to show: the keyboard's. A browser without the selector shows it. */
function focusShows(el: Element): boolean {
  try {
    return el.matches(":focus-visible");
  } catch {
    return true;
  }
}

/** A polygon's points as SVG takes them. */
function pointsOf(coords: readonly number[]): string {
  const pts: string[] = [];
  for (let k = 0; k + 1 < coords.length; k += 2) pts.push(`${coords[k]},${coords[k + 1]}`);
  return pts.join(" ");
}

/** Where a hotspot's tooltip goes: under its left foot, in shares of the picture. */
function tipPlace(coords: readonly number[], width: number, height: number): { left: string; top: string } {
  const xs = coords.filter((_, k) => k % 2 === 0);
  const ys = coords.filter((_, k) => k % 2 === 1);
  const left = (Math.min(...xs, width) / width) * 100;
  const top = (Math.max(...ys, 0) / height) * 100;
  return { left: `${left}%`, top: `calc(${top}% + 6px)` };
}

interface SpotProps {
  spot: ImageMapHotspot;
  /** Under the pointer or with the focus: the accent edge and the veil. */
  on: boolean;
  /** With the focus ring. */
  ring: boolean;
  onOver: (over: boolean) => void;
  onFocus: (focused: boolean, shows: boolean) => void;
  onPress: () => void;
}

/** One hotspot: its shape as a button. */
function Spot({ spot, on, ring, onOver, onFocus, onPress }: SpotProps): JSX.Element {
  const c = spot.coords;
  const common = {
    class: cx("ap-imap__spot", on && "is-on", ring && "is-focus"),
    tabindex: 0, // lower case: an SVG element takes the attribute as it is spelled
    role: "button" as const,
    "aria-label": spot.label,
    onMouseEnter: (): void => onOver(true),
    onMouseLeave: (): void => onOver(false),
    onFocus: (e: FocusEvent): void => onFocus(true, e.currentTarget instanceof Element && focusShows(e.currentTarget)),
    onBlur: (): void => onFocus(false, false),
    onClick: (e: MouseEvent): void => {
      e.stopPropagation();
      onPress();
    },
    onKeyDown: (e: KeyboardEvent): void => {
      if (e.key !== "Enter" && e.key !== " ") return;
      e.preventDefault();
      onPress();
    },
  };
  if (spot.shape === "poly") return <polygon points={pointsOf(c)} {...common} />;
  const [x1 = 0, y1 = 0, x2 = 0, y2 = 0] = c;
  return <rect x={x1} y={y1} width={x2 - x1} height={y2 - y1} rx={2} {...common} />;
}

/**
 * A picture an extension made, with places on it to press: rectangles and polygons in the picture's own pixels,
 * scaled with it. Each hotspot is a button in its order; the one under the pointer or with the focus is named in a
 * tooltip, with the preview of the file it names.
 */
export function ImageMap({
  src,
  alt,
  width,
  height,
  hotspots = [],
  hovered,
  focused,
  onHotspot,
  tone,
  caption,
  children,
}: ImageMapProps): JSX.Element {
  const [over, setOver] = useState<number | null>(null);
  const [focus, setFocus] = useState<{ at: number; shows: boolean } | null>(null);
  const ring = focused ?? (focus?.shows ? focus.at : undefined);
  const at = hovered ?? focused ?? over ?? focus?.at;
  const named = at === undefined ? undefined : hotspots[at];
  return (
    <figure class="ap-imap">
      <div class="ap-imap__stage" style={{ aspectRatio: `${width} / ${height}` }}>
        {src ? (
          <img src={src} alt={alt} class="ap-imap__img" />
        ) : (
          <div class="ap-imap__img" role="img" aria-label={alt} style={{ background: tone ?? "var(--raised)" }}>
            {children}
          </div>
        )}
        <svg class="ap-imap__layer" viewBox={`0 0 ${width} ${height}`} preserveAspectRatio="none">
          {hotspots.map((spot, i) => (
            <Spot
              key={i}
              spot={spot}
              on={at === i || ring === i}
              ring={ring === i}
              onOver={(is) => setOver(is ? i : null)}
              onFocus={(is, shows) => setFocus(is ? { at: i, shows } : null)}
              onPress={() => onHotspot?.(i)}
            />
          ))}
        </svg>
        {named ? (
          <div class="ap-imap__tip" style={tipPlace(named.coords, width, height)}>
            {named.preview ? <div class="ap-imap__preview" style={{ background: named.preview }} /> : null}
            <span>{named.label}</span>
          </div>
        ) : null}
      </div>
      {caption ? <figcaption class="ap-imap__caption">{caption}</figcaption> : null}
    </figure>
  );
}
