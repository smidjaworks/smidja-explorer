import type { JSX } from "preact";
import { PaletteStrip, type StripColour } from "./PaletteStrip";
import { Swatch } from "./Swatch";

/** One colour of a palette: its band's share in any unit (the API's thousandths), the share as the screen formatted it, and its tooltip. */
export interface PaletteColour extends StripColour {
  /** Shown beside the code at `md`, such as "34%". */
  shareText?: string;
}

export interface PaletteProps {
  /** The palette, largest share first, at most five. */
  colors: readonly PaletteColour[];
  /** `md`: the 24px strip and the codes under it, where the palette is the subject. `sm`: the 8px strip alone, under a tile. Default `md`. */
  size?: "sm" | "md";
  /** The hex of the colour searched by: its band marked. */
  selected?: string;
  /** Makes each band and each code a button: search by that colour. */
  onPick?: (hex: string) => void;
  /** A right click, the menu key or Shift+F10 on a code: the colour's menu. */
  onMenu?: (hex: string, event: MouseEvent) => void;
  /** The keys pressed on a code, such as Ctrl+C to copy it. */
  onCodeKey?: (hex: string, event: KeyboardEvent) => void;
  /** No colours: the sentence under the dashed strip. `md` only. */
  empty?: string;
  /** What the palette is: "Palette of dusk_patrol.png". */
  "aria-label"?: string;
}

export interface PaletteCodesProps {
  colors: readonly PaletteColour[];
  onPick: ((hex: string) => void) | undefined;
  onMenu: ((hex: string, event: MouseEvent) => void) | undefined;
  onCodeKey: ((hex: string, event: KeyboardEvent) => void) | undefined;
}

/** Each colour's swatch with its code and share, in one wrapping line. */
function PaletteCodes({ colors, onPick, onMenu, onCodeKey }: PaletteCodesProps): JSX.Element {
  return (
    <ul class="ap-palette__codes">
      {colors.map((c) => (
        <li key={c.hex} class="ap-palette__code">
          <Swatch
            color={c.hex}
            size="sm"
            label={c.hex}
            {...(c.shareText === undefined ? {} : { share: c.shareText })}
            {...(c.title === undefined ? {} : { title: c.title })}
            {...(onPick ? { onClick: () => onPick(c.hex) } : {})}
            {...(onMenu
              ? {
                  onContextMenu: (e: MouseEvent) => {
                    e.preventDefault();
                    onMenu(c.hex, e);
                  },
                }
              : {})}
            {...(onCodeKey ? { onKeyDown: (e: KeyboardEvent) => onCodeKey(c.hex, e) } : {})}
          />
        </li>
      ))}
    </ul>
  );
}

/** A picture's palette, the one way one is shown: the strip, and at `md` each colour's code and share under it. */
export function Palette({
  colors,
  size = "md",
  selected,
  onPick,
  onMenu,
  onCodeKey,
  empty,
  "aria-label": ariaLabel,
}: PaletteProps): JSX.Element {
  const strip = (
    <PaletteStrip
      colors={colors}
      size={size}
      {...(selected === undefined ? {} : { selected })}
      {...(onPick ? { onPick } : {})}
      {...(ariaLabel === undefined ? {} : { "aria-label": ariaLabel })}
    />
  );
  if (size === "sm") return <div class="ap-palette ap-palette--sm">{strip}</div>;
  let under: JSX.Element | null = null;
  if (colors.length > 0) under = <PaletteCodes colors={colors} onPick={onPick} onMenu={onMenu} onCodeKey={onCodeKey} />;
  else if (empty) under = <span class="ap-palette__empty">{empty}</span>;
  return (
    <div class="ap-palette">
      {strip}
      {under}
    </div>
  );
}
