import type { JSX } from "preact";
import { Button, type ActionState } from "./Button";
import { cx, has } from "./cx";
import { ExtensionIcon } from "./ExtensionIcon";
import type { IconName } from "./Icon";
import { Status, type Tone } from "./Status";
import { TrustMark, type TrustLevel } from "./TrustMark";

/** How a listed extension stands on this computer: at most one Status, in this order of winning. */
export type ListingState = "none" | "installed" | "update" | "revoked" | "below" | "needs";

const LOOKS: Readonly<Record<Exclude<ListingState, "none">, { tone: Tone; icon?: IconName }>> = {
  installed: { tone: "ok" },
  update: { tone: "idle", icon: "download" },
  revoked: { tone: "danger", icon: "alert" },
  below: { tone: "warn" },
  needs: { tone: "warn" },
};

export interface ExtensionCardProps {
  /** The extension's title in the app's language; its press opens the extension's page, and covers the card. */
  name: string;
  /** The publisher's name, after it in mute. */
  publisher?: string;
  /** Where it is listed, after the publisher: give it while more than one source is on. */
  source?: string;
  /** One line of what it does: two lines at most on a card, one on a row. */
  summary?: string;
  /** As ExtensionIcon name. */
  icon?: IconName;
  /** As ExtensionIcon src. */
  src?: string;
  /** The level of the version it would install. */
  level?: TrustLevel;
  /** The level's word, in the app's language. */
  levelLabel?: string;
  /** After the level: the version reviewed, the publisher verified, a fingerprint. */
  levelDetail?: string;
  /** What the level means, in one line. */
  levelTitle?: string;
  /** How it stands here. Default none: nothing drawn. */
  state?: ListingState;
  /** The state's words. */
  stateLabel?: string;
  /** One quiet button at the foot: Install, Update, Open. Its press opens the review, never installs. */
  action?: string;
  actionState?: ActionState;
  onAction?: () => void;
  /** The name pressed, or Enter on it: the extension's page. */
  onOpen: () => void;
  /** card (default) in Browse's grid; row, one line, under 720 px and in a list of results. */
  layout?: "card" | "row";
  /** Name and line in mute: listed, but cannot be installed here. */
  muted?: boolean;
}

/** The mark, the name (the card's one press) and who publishes it, where it is listed. */
function CardHead({ name, publisher, source, icon, src, onOpen, layout }: ExtensionCardProps): JSX.Element {
  const by = [publisher, source].filter((s): s is string => has(s)).join(" · ");
  return (
    <div class="ap-extcard__head">
      <ExtensionIcon {...(icon ? { name: icon } : {})} {...(src ? { src } : {})} size={layout === "row" ? 32 : 48} />
      <div class="ap-extcard__names">
        <button type="button" class="ap-extcard__open" onClick={onOpen}>
          {name}
        </button>
        {by !== "" ? <span class="ap-extcard__by">{by}</span> : null}
      </div>
    </div>
  );
}

/** The level as a TrustMark, nothing without one. */
function CardLevel({ level, levelLabel = "", levelDetail, levelTitle }: ExtensionCardProps): JSX.Element | null {
  if (!level) return null;
  return (
    <TrustMark
      level={level}
      label={levelLabel}
      mono={level === "signed"}
      {...(levelDetail ? { detail: levelDetail } : {})}
      {...(levelTitle ? { title: levelTitle } : {})}
    />
  );
}

/** The foot: the level, at most one Status, the one quiet button. */
function CardFoot(props: ExtensionCardProps): JSX.Element {
  const { state = "none", stateLabel = "", action, actionState, onAction } = props;
  const look = state === "none" ? undefined : LOOKS[state];
  return (
    <div class="ap-extcard__foot">
      <CardLevel {...props} />
      {look ? (
        <span class="ap-extcard__state">
          <Status tone={look.tone} {...(look.icon ? { icon: look.icon } : {})}>
            {stateLabel}
          </Status>
        </span>
      ) : null}
      {action ? (
        <span class="ap-extcard__action">
          <Button size="sm" {...actionState} {...(onAction ? { onClick: onAction } : {})}>
            {action}
          </Button>
        </span>
      ) : null}
    </div>
  );
}

/** An extension as the marketplace lists it, in Browse: its mark, name, publisher and source, a line, its level, how it stands here and one quiet button. */
export function ExtensionCard(props: ExtensionCardProps): JSX.Element {
  const { name, summary, layout = "card", muted = false } = props;
  return (
    <article class={cx("ap-extcard", layout === "row" && "ap-extcard--row", muted && "is-muted")} aria-label={name}>
      <CardHead {...props} />
      {has(summary) ? <span class="ap-extcard__line">{summary}</span> : null}
      <CardFoot {...props} />
    </article>
  );
}
