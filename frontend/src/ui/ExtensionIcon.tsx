import type { JSX } from "preact";
import { useEffect, useState } from "preact/hooks";
import { cx } from "./cx";
import { Icon, type IconName } from "./Icon";

/** The sizes the mark is drawn at: 16 in a row, a menu and a frame's head; 32 on a row of a list; 48 on a card; 64 on a large card and an extension's page. */
export type ExtensionIconSize = 16 | 20 | 24 | 32 | 48 | 64;

export interface ExtensionIconProps {
  /** An icon of the system, as the manifest's `icon` names it; also what shows when `src` fails. Default extension. */
  name?: IconName;
  /** The extension's own picture, served from the app's own route after the app's check. */
  src?: string;
  /** Default 16. From 24 up the mark sits on a tile, so a row of them lines up. */
  size?: ExtensionIconSize;
  /** Alternative text; without it the mark is decorative, as the name stands beside it. */
  label?: string;
  /** Tooltip. */
  title?: string;
}

/** An extension's mark wherever the extension as a whole is named: an icon of the system, or its own picture. */
export function ExtensionIcon({ name = "extension", src, size = 16, label, title }: ExtensionIconProps): JSX.Element {
  const [broken, setBroken] = useState(false);
  useEffect(() => setBroken(false), [src]); // a new picture is tried again
  const pic = src !== undefined && src !== "" && !broken;
  const tile = size >= 24;
  return (
    <span
      class={cx("ap-exticon", tile && "ap-exticon--tile", pic && "ap-exticon--pic")}
      style={{ width: `${size}px`, height: `${size}px` }}
      role={label ? "img" : undefined}
      aria-label={label}
      aria-hidden={label ? undefined : true}
      title={title}
    >
      {pic ? (
        <img src={src} alt="" width={size} height={size} draggable={false} onError={() => setBroken(true)} />
      ) : (
        <Icon name={name} size={tile ? Math.round(size / 2) : size} />
      )}
    </span>
  );
}
