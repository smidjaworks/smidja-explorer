import type { JSX } from "preact";
import { Button, type ActionState } from "./Button";
import { cx, has } from "./cx";
import { ExtensionIcon, type ExtensionIconSize } from "./ExtensionIcon";
import { Icon, type IconName } from "./Icon";
import { Status, type Tone } from "./Status";
import { Switch } from "./Switch";
import { TrustMark, type TrustLevel } from "./TrustMark";

/** How a listed extension stands on this computer: at most one Status, in this order of winning; off and failed on Installed's rows. */
export type ListingState = "none" | "installed" | "update" | "revoked" | "below" | "needs" | "off" | "failed";

/** One thing it asks for at a glance (size lg): a short label with an icon, shield without one. */
export interface ExtensionAsk {
  icon?: IconName;
  label: string;
}

/** The extension's own on and off on Installed's row (layout list). */
export interface ExtensionToggle {
  checked: boolean;
  /** Names the switch: Source lookup on. */
  label: string;
  onChange?: (on: boolean) => void;
  disabled?: boolean;
  /** Why it is disabled: its tooltip. */
  reason?: string;
}

const LOOKS: Readonly<Record<Exclude<ListingState, "none">, { tone: Tone; icon?: IconName }>> = {
  installed: { tone: "ok" },
  update: { tone: "idle", icon: "download" },
  revoked: { tone: "danger", icon: "alert" },
  below: { tone: "warn" },
  needs: { tone: "warn" },
  off: { tone: "idle" },
  failed: { tone: "danger", icon: "alert" },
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
  /** card (default) in Discover's grid; row, one line, under 720 px and in a list of results; list, Installed's row with its switch. */
  layout?: "card" | "row" | "list";
  /** Card only: lg in Discover's gallery, the mark at 64 and what it asks for. Default md. */
  size?: "md" | "lg";
  /** lg only: what it asks for at a glance, two or three short items. */
  asks?: readonly ExtensionAsk[];
  /** The installed version, after the publisher (list). */
  version?: string;
  /** list only: the extension's own switch, before Open. */
  toggle?: ExtensionToggle;
  /** Name and line in mute: listed, but cannot be installed here; on a list row, switched off. */
  muted?: boolean;
}

/** The mark's size: 64 on a large card, 48 on a card, 32 in a row. */
const iconSize = (layout: ExtensionCardProps["layout"], lg: boolean): ExtensionIconSize =>
  lg ? 64 : layout === "row" || layout === "list" ? 32 : 48;

/** The mark, the name (the card's one press) and who publishes it, where it is listed. */
function CardHead(props: ExtensionCardProps): JSX.Element {
  const { name, publisher, source, version, icon, src, onOpen, layout, size } = props;
  const by = [publisher, source, version].filter((s): s is string => has(s)).join(" · ");
  const lg = (layout ?? "card") === "card" && size === "lg";
  return (
    <div class="ap-extcard__head">
      <ExtensionIcon {...(icon ? { name: icon } : {})} {...(src ? { src } : {})} size={iconSize(layout, lg)} />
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

export interface CardAsksProps {
  asks: readonly ExtensionAsk[];
}

/** What it asks for at a glance, each with its icon; nothing when it asks for nothing. */
function CardAsks({ asks }: CardAsksProps): JSX.Element | null {
  if (asks.length === 0) return null;
  return (
    <ul class="ap-extcard__asks">
      {asks.map((a) => (
        <li key={a.label}>
          <Icon name={a.icon ?? "shield"} size={12} />
          <span>{a.label}</span>
        </li>
      ))}
    </ul>
  );
}

export interface CardToggleProps {
  toggle: ExtensionToggle;
}

/** The row's own switch, a Tab stop of its own above the row's press. */
function CardToggle({ toggle }: CardToggleProps): JSX.Element {
  return (
    <span class="ap-extcard__toggle">
      <Switch
        checked={toggle.checked}
        {...(toggle.onChange ? { onChange: toggle.onChange } : {})}
        {...(toggle.disabled ? { disabled: true } : {})}
        {...(toggle.reason ? { title: toggle.reason } : {})}
        aria-label={toggle.label}
      />
    </span>
  );
}

/** The foot: the level, at most one Status, the switch on a list row, the one quiet button. */
function CardFoot(props: ExtensionCardProps): JSX.Element {
  const { state = "none", stateLabel = "", action, actionState, onAction, layout, toggle } = props;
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
      {layout === "list" && toggle ? <CardToggle toggle={toggle} /> : null}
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

/** An extension as the marketplace lists it (Discover) or as it is installed here (Installed): its mark, name, publisher and source, a line, its level, how it stands here, its switch on a list row and one quiet button. */
export function ExtensionCard(props: ExtensionCardProps): JSX.Element {
  const { name, summary, layout = "card", size = "md", asks = [], muted = false } = props;
  const lg = layout === "card" && size === "lg";
  return (
    <article
      class={cx(
        "ap-extcard",
        layout !== "card" && `ap-extcard--${layout}`,
        lg && "ap-extcard--lg",
        muted && "is-muted",
      )}
      aria-label={name}
    >
      <CardHead {...props} />
      {has(summary) ? <span class="ap-extcard__line">{summary}</span> : null}
      {lg ? <CardAsks asks={asks} /> : null}
      <CardFoot {...props} />
    </article>
  );
}
