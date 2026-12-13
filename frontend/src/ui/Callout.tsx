import type { ComponentChildren, JSX } from "preact";
import { has } from "./cx";
import { Icon, type IconName } from "./Icon";

/** The callouts' tones: only caution takes a colour. */
export type CalloutTone = "note" | "tip" | "caution";

const ICONS: Readonly<Record<CalloutTone, IconName>> = { note: "info", tip: "sparkle", caution: "alert" };

export interface CalloutProps {
  tone: CalloutTone;
  /** Its kind in a word (Note, Tip, Caution), beside the icon. */
  label: string;
  /** A caution's title. */
  title?: string;
  children: ComponentChildren;
}

/** A box beside the text of an article: a note, a tip or a caution, its kind said in a word as well as by its icon. */
export function Callout({ tone, label, title, children }: CalloutProps): JSX.Element {
  return (
    <aside class={`ap-callout ap-callout--${tone}`} role="note">
      <Icon name={ICONS[tone]} />
      <div class="ap-callout__text">
        <span class="ap-callout__label">{label}</span>
        {has(title) ? <span class="ap-callout__title">{title}</span> : null}
        <div class="ap-callout__body">{children}</div>
      </div>
    </aside>
  );
}
