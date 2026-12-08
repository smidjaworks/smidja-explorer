import type { JSX } from "preact";
import { cx, has } from "./cx";

/** One band: its colour, its share in any unit (the API's thousandths), and its tooltip. */
export interface StripColour {
  hex: string;
  share: number;
  title?: string;
}

export interface PaletteStripProps {
  /** The palette, largest share first. Empty: a dashed bar, no colour. */
  colors: readonly StripColour[];
  /** 8px under a tile, 24px in a panel or a heading. Default `md`. */
  size?: "sm" | "md";
  /** The hex of the band picked: a panel and accent edge inside it. */
  selected?: string;
  /** Makes each band a button: search by that colour. */
  onPick?: (hex: string) => void;
  /** What the palette is: "Palette of dusk_patrol.png". */
  "aria-label"?: string;
}

/** A palette as one bar: each colour as wide as the share of the image it covers; with onPick each band searches by its colour. */
export function PaletteStrip({
  colors,
  size = "md",
  selected,
  onPick,
  "aria-label": ariaLabel,
}: PaletteStripProps): JSX.Element {
  const cls = cx("ap-strip", size === "sm" && "ap-strip--sm", colors.length === 0 && "is-none");
  return (
    <div
      class={cls}
      role={onPick ? "group" : has(ariaLabel) ? "img" : undefined}
      aria-label={ariaLabel}
      aria-hidden={onPick || has(ariaLabel) ? undefined : true}
    >
      {colors.map((c, i) => {
        const style = { flexGrow: Math.max(c.share, 0.0001), background: c.hex };
        const band = cx("ap-strip__band", onPick && "is-pressable", c.hex === selected && "is-selected");
        if (!onPick) return <span key={i} class={band} style={style} title={c.title} />;
        return (
          <button
            key={i}
            type="button"
            class={band}
            style={style}
            title={c.title}
            aria-label={c.title ?? c.hex}
            onClick={() => onPick(c.hex)}
          />
        );
      })}
    </div>
  );
}
