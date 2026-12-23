// An extension's page as board 226 lays it out, the same from Discover
// and installed: the head (the mark at 64 px, the name with its meta, the
// marks, and the action at its end), what stands under the head over
// both columns, then the two columns. The only markup written here is
// layout; each page fills it.

import type { ComponentChildren, JSX } from "preact";
import { ExtensionIcon, Heading, type IconName } from "../ui";

export interface ExtensionLayoutProps {
  /** The icon of the system it names; left out, the extension icon. */
  icon?: IconName;
  /** Its own picture, in the icon's place. */
  src?: string;
  title: string;
  /** Beside the title: its publisher and version, or where it came from. */
  meta: string;
  /** Under the title: its level and its state. */
  marks: ComponentChildren;
  /** The head's end: Install, Open and the switch, or how it stands. */
  action: ComponentChildren;
  /** Under the head, over both columns: the banners and dialogs of its state. */
  notices?: ComponentChildren;
  /** What it does and what it asks for, or is given. */
  left: ComponentChildren;
  /** Who made and checked it, what it needs, its versions. */
  right: ComponentChildren;
}

/** An extension's head and its two columns (board 226). */
export function ExtensionLayout({
  icon,
  src,
  title,
  meta,
  marks,
  action,
  notices,
  left,
  right,
}: ExtensionLayoutProps): JSX.Element {
  return (
    <>
      <div class="market__head">
        <ExtensionIcon
          {...(icon !== undefined ? { name: icon } : {})}
          {...(src !== undefined ? { src } : {})}
          size={64}
        />
        <div class="market__title">
          <Heading level={1} title={title} meta={meta} />
          {marks}
        </div>
        <div class="market__action">{action}</div>
      </div>
      {notices}
      <div class="market__columns">
        <div class="settings__part">{left}</div>
        <div class="settings__part">{right}</div>
      </div>
    </>
  );
}
