import type { JSX } from "preact";
import { cx } from "./cx";
import { Icon, type IconName } from "./Icon";

/** How much is known of who made an extension. */
export type TrustLevel = "unsigned" | "signed" | "verified" | "reviewed" | "refused" | "revoked";

const ICONS: Readonly<Record<TrustLevel, IconName>> = {
  unsigned: "alert",
  signed: "key",
  verified: "shield",
  reviewed: "check",
  refused: "close",
  revoked: "alert",
};

export interface TrustMarkProps {
  /** Default unsigned. */
  level?: TrustLevel;
  /** The level's word, in the app's language: Not signed, Signed. */
  label: string;
  /** After the level in mute: the key's fingerprint, the publisher's name, the version reviewed. */
  detail?: string;
  /** The detail in mono, for a fingerprint. */
  mono?: boolean;
  /** Tooltip: what the level means, in one line. */
  title?: string;
}

/** How much is known of who made an extension: the one mark wherever an extension is named. */
export function TrustMark({ level = "unsigned", label, detail, mono = false, title }: TrustMarkProps): JSX.Element {
  return (
    <span class={cx("ap-trust", `ap-trust--${level}`)} title={title}>
      <Icon name={ICONS[level]} size={12} />
      <span>{label}</span>
      {detail ? <span class={cx("ap-trust__detail", mono && "ap-mono")}>{detail}</span> : null}
    </span>
  );
}
