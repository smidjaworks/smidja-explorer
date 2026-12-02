import type { JSX } from "preact";
import { cx, has } from "./cx";
import { Icon } from "./Icon";

/** 12, 20, 28 or 40px: in a Chip, in a row of text, in the viewer's panel, in the picker's grid. */
export type SwatchSize = "xs" | "sm" | "md" | "lg";

export interface SwatchProps {
  /** The colour as `#rrggbb`. Left out: no colour, a dashed empty square. */
  color?: string;
  /** Default `md`. */
  size?: SwatchSize;
  /** Beside it in mono: the hex code. */
  label?: string;
  /** After the label in mute: how much of the image it covers, formatted by the screen. */
  share?: string;
  /** Picked: a check on the colour. Makes a pressable swatch a toggle (`aria-pressed`). */
  selected?: boolean;
  /** Makes it a button: search by the colour, or pick it. */
  onClick?: () => void;
  /** A right click, the menu key or Shift+F10 on a pressable swatch: its menu. */
  onContextMenu?: (event: MouseEvent) => void;
  /** The keys pressed on a pressable swatch, such as Ctrl+C. */
  onKeyDown?: (event: KeyboardEvent) => void;
  /** Tooltip: what a press does. */
  title?: string;
  /** Names it when it has no label. */
  "aria-label"?: string;
  /** For a grid of swatches that moves the focus itself: -1 leaves it out of Tab. */
  tabIndex?: number;
}

/** Whether text on a colour reads better dark than light: the colour's relative luminance against the middle. */
export function darkOn(hex: string): boolean {
  const m = /^#?([0-9a-f]{6})$/i.exec(hex);
  if (!m?.[1]) return true;
  const n = parseInt(m[1], 16);
  const lin = [n >> 16, (n >> 8) & 255, n & 255].map((c) => {
    const v = c / 255;
    return v <= 0.04045 ? v / 12.92 : Math.pow((v + 0.055) / 1.055, 2.4);
  });
  const [r = 0, g = 0, b = 0] = lin;
  return 0.2126 * r + 0.7152 * g + 0.0722 * b > 0.18;
}

export interface SwatchSquareProps {
  color: string | undefined;
  size: SwatchSize;
  selected: boolean;
}

/** The square of the colour, the check on it when picked; dashed when there is no colour. */
function SwatchSquare({ color, size, selected }: SwatchSquareProps): JSX.Element {
  const none = color === undefined || color === "";
  const check = selected && !none && size !== "xs" ? <Icon name="check" size={size === "lg" ? 16 : 12} /> : null;
  const style = none ? undefined : { background: color, color: darkOn(color) ? "var(--text)" : "var(--panel)" };
  return (
    <span class={cx("ap-swatch__colour", none && "is-none")} aria-hidden="true" style={style}>
      {check}
    </span>
  );
}

/** One colour: a square of it, and when given its hex code and how much of the image it covers. The one way the app shows a colour. */
export function Swatch({
  color,
  size = "md",
  label,
  share,
  selected,
  onClick,
  onContextMenu,
  onKeyDown,
  title,
  "aria-label": ariaLabel,
  tabIndex,
}: SwatchProps): JSX.Element {
  const square = <SwatchSquare color={color} size={size} selected={selected === true} />;
  const text =
    has(label) || has(share) ? (
      <span class="ap-swatch__text">
        {has(label) ? <span class="ap-swatch__label">{label}</span> : null}
        {has(share) ? <span class="ap-swatch__share">{share}</span> : null}
      </span>
    ) : null;
  const cls = cx("ap-swatch", `ap-swatch--${size}`, selected && "is-selected", onClick && "is-pressable");
  if (onClick) {
    return (
      <button
        type="button"
        class={cls}
        onClick={onClick}
        onContextMenu={onContextMenu}
        onKeyDown={onKeyDown}
        title={title}
        aria-label={ariaLabel}
        aria-pressed={selected === undefined ? undefined : selected}
        tabIndex={tabIndex}
      >
        {square}
        {text}
      </button>
    );
  }
  return (
    <span class={cls} title={title} role={has(ariaLabel) ? "img" : undefined} aria-label={ariaLabel}>
      {square}
      {text}
    </span>
  );
}
