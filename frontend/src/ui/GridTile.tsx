import type { ComponentChildren } from "preact";
import { cx, has } from "./cx";

export interface GridTileProps {
  /** The thumbnail. Without one the tile is a flat placeholder. */
  src?: string;
  alt?: string;
  /** hover and focus only show the state; the real ones come from the pointer and the keyboard. */
  state?: "default" | "hover" | "selected" | "focus" | "loading" | "error" | "cut";
  /** CSS aspect ratio of the image. Default 3 / 4. */
  ratio?: string;
  /** Format badge, bottom left: GIF, a video length, a page count. */
  badge?: string;
  /** Caption under the tile; off in the default grid. */
  label?: string;
  /** Placeholder colour for mockups. */
  tone?: string;
  /** Fixed height in px, for rows of one height; replaces ratio. */
  height?: number;
  /** For a file that is not an image: its type, shown in place of a picture. */
  kind?: string;
  /** File name under the tile, in text colour. */
  name?: string;
  /** For error: why. Default "No preview". */
  reason?: string;
  /** Tooltip, such as the full name. */
  title?: string;
  onDblClick?: () => void;
  /** Overlay inside the image box. */
  children?: ComponentChildren;
}

/** Loading, failed and non-image tiles are flat: no picture, no tone, no overlay. */
const isFlat = (p: GridTileProps): boolean => p.state === "loading" || p.state === "error" || has(p.kind);

function boxStyle(p: GridTileProps) {
  const shape = has(p.height) ? { height: `${p.height}px` } : { aspectRatio: p.ratio ?? "3 / 4" };
  return p.tone && !isFlat(p) ? { ...shape, background: p.tone } : shape;
}

function Picture(p: GridTileProps) {
  const flat = isFlat(p);
  return (
    <div class="ap-tile__img" style={boxStyle(p)}>
      {p.src && !flat ? <img src={p.src} alt={p.alt ?? ""} loading="lazy" decoding="async" draggable={false} /> : null}
      {flat ? null : p.children}
      {p.state === "error" ? <span>{p.reason ?? "No preview"}</span> : null}
      {p.state !== "error" && has(p.kind) ? <span class="ap-mono">{p.kind}</span> : null}
      {p.badge ? <span class="ap-tile__badge">{p.badge}</span> : null}
    </div>
  );
}

export function GridTile(p: GridTileProps) {
  const classes = cx("ap-tile", `ap-tile--${p.state ?? "default"}`, has(p.kind) && "ap-tile--kind");
  return (
    <div class={classes} title={p.title} onDblClick={p.onDblClick}>
      <Picture {...p} />
      {p.name ? <span class="ap-tile__name">{p.name}</span> : null}
      {p.label ? <span class="ap-tile__label">{p.label}</span> : null}
    </div>
  );
}
