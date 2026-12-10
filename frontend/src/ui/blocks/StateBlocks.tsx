// The facts and states of a view (components §5): fields, facts, status,
// notice, progress, empty.

import type { ComponentChildren, JSX } from "preact";
import { t } from "../../i18n";
import { Banner, type BannerProps } from "../Banner";
import { Button } from "../Button";
import { EmptyState } from "../EmptyState";
import { Facts, type FactItem } from "../Facts";
import { isIconName } from "../Icon";
import { Progress } from "../Progress";
import { PropertyList, type PropertyItem } from "../PropertyList";
import { Status, type Tone } from "../Status";
import type { BlockEnv, BlockProps } from "./env";
import { ActionButton, useItemPress } from "./parts/ActionButton";
import { ExtLink } from "./parts/ExtLink";
import type {
  ActionItem,
  EmptyBlock,
  FactsBlock,
  FieldsBlock,
  NoticeBlock,
  ProgressBlock,
  StatusBlock,
  StatusValue,
} from "./types";

/** A tone of a block: a status, a notice, a fact, a progress or a cell. */
type BlockTone = NonNullable<StatusValue["tone"]> | "idle";

/** A tone as each component draws it: Status, Banner (info and success neutral), Facts (none for info), Progress (warn or accent). */
interface ToneLook {
  status: Tone;
  banner: NonNullable<BannerProps["tone"]>;
  fact?: NonNullable<FactItem["tone"]>;
  progress: "accent" | "warn";
}

/** The one table of the blocks' tones (components §5). */
const TONES: Readonly<Record<BlockTone, ToneLook>> = {
  info: { status: "idle", banner: "info", progress: "accent" },
  idle: { status: "idle", banner: "info", progress: "accent" },
  success: { status: "ok", banner: "info", fact: "ok", progress: "accent" },
  warning: { status: "warn", banner: "warn", fact: "warn", progress: "warn" },
  error: { status: "danger", banner: "danger", fact: "danger", progress: "accent" },
};

/** How each component draws a block's tone; none is info. */
const toneLook = (tone: BlockTone | undefined): ToneLook => TONES[tone ?? "info"];

/** A status's tone as Status draws it: info neutral, success ok, warning warn, error danger. */
export const statusTone = (tone: BlockTone | undefined): Tone => toneLook(tone).status;

/** Labels and their values, one pair a row; a long value clamped to three lines with Show all. */
export function FieldsBlockView({ block, env }: BlockProps<FieldsBlock>): JSX.Element {
  const items: PropertyItem[] = block.items.map((item) => ({
    label: item.label,
    value: <FieldValue item={item} env={env} />,
    mono: item.mono === true,
    clamp: 3,
  }));
  return <PropertyList items={items} moreLabel={t("ext.showAll")} />;
}

export interface FieldValueProps {
  item: FieldsBlock["items"][number];
  env: BlockEnv;
}

/** A field's value: a link that opens in the default browser, then Copy when it has one. */
function FieldValue({ item, env }: FieldValueProps): JSX.Element {
  const link = item.link;
  const value: ComponentChildren =
    link === undefined ? (
      item.value
    ) : (
      <ExtLink href={link} openLink={env.openLink}>
        {item.value}
      </ExtLink>
    );
  if (item.copy !== true) return <>{value}</>;
  return (
    <span class="xb-row">
      {value}
      <Button size="xs" variant="plain" onClick={() => env.copy(item.value)}>
        {t("ext.copy")}
      </Button>
    </span>
  );
}

/** A few numbers or short facts side by side, each in a raised box; at most two columns in the viewer's panel. */
export function FactsBlockView({ block, env }: BlockProps<FactsBlock>): JSX.Element {
  const items: FactItem[] = block.items.map((f) => {
    const tone = toneLook(f.tone).fact;
    return { label: f.label, value: f.value, ...(f.note ? { note: f.note } : {}), ...(tone ? { tone } : {}) };
  });
  const asked = block.columns ?? 3;
  return <Facts items={items} columns={env.place === "viewer" ? Math.min(asked, 2) : asked} />;
}

/** One state in words, with one small plain button after it. */
export function StatusBlockView({ block, env }: BlockProps<StatusBlock>): JSX.Element {
  const tone = statusTone(block.tone);
  const detail = block.detail ? { detail: block.detail } : {};
  if (!block.action) {
    return (
      <Status tone={tone} {...detail}>
        {block.text}
      </Status>
    );
  }
  return <StatusWithAction block={block} tone={tone} action={block.action} env={env} />;
}

export interface StatusWithActionProps extends BlockProps<StatusBlock> {
  /** The tone, as the status worked it out. */
  tone: Tone;
  action: ActionItem;
}

/** Status with its small button pressing the action. */
function StatusWithAction({ block, tone, action, env }: StatusWithActionProps): JSX.Element {
  const { state, press, dialog } = useItemPress(action, env);
  return (
    <>
      <Status
        tone={tone}
        {...(block.detail ? { detail: block.detail } : {})}
        action={action.label}
        actionState={state}
        onAction={press}
      >
        {block.text}
      </Status>
      {dialog}
    </>
  );
}

/** A notice's words: the tool's text, or the app's own for its code. */
function noticeText(block: NoticeBlock): string {
  if (block.code === "newer") return t("ext.notice.newer");
  if (block.code === "place") return t("ext.notice.place");
  if (block.code === "image") return t("ext.notice.image", { alt: block.text ?? "" });
  return block.text ?? "";
}

/** A message that belongs to the view and stays until it changes; past three a view, one says how many more. */
export function NoticeBlockView({ block, env }: BlockProps<NoticeBlock>): JSX.Element {
  const more = block.more ?? 0;
  const text = noticeText(block);
  return (
    <NoticeBanner tone={toneLook(block.code ? "info" : block.tone).banner} action={block.action} env={env}>
      {more > 0 ? t("ext.block.noticeMore", { text, count: more }) : text}
    </NoticeBanner>
  );
}

export interface NoticeBannerProps {
  tone: NonNullable<BannerProps["tone"]>;
  action: ActionItem | undefined;
  env: BlockEnv;
  children: ComponentChildren;
}

/** A Banner whose one button is an action item. */
function NoticeBanner({ tone, action, env, children }: NoticeBannerProps): JSX.Element {
  if (!action) return <Banner tone={tone}>{children}</Banner>;
  return (
    <ItemBanner tone={tone} action={action} env={env}>
      {children}
    </ItemBanner>
  );
}

/** The Banner with its action's press (and its confirm). */
function ItemBanner({ tone, action, env, children }: NoticeBannerProps & { action: ActionItem }): JSX.Element {
  const { state, press, dialog } = useItemPress(action, env);
  return (
    <>
      <Banner
        tone={tone}
        action={action.label}
        primary={action.variant === "primary"}
        actionState={state}
        onAction={press}
      >
        {children}
      </Banner>
      {dialog}
    </>
  );
}

/** How far something is; with no value, going with its length unknown: the bar moves. */
export function ProgressBlockView({ block, env }: BlockProps<ProgressBlock>): JSX.Element {
  const text = block.text ?? "";
  const bar = (
    <Progress
      {...(block.value === null ? {} : { value: block.value * 100 })}
      tone={toneLook(block.tone).progress}
      {...(text
        ? { label: text }
        : { "aria-label": t(block.value === null ? "ext.progress.going" : "ext.progress.label") })}
    />
  );
  if (!block.cancel) return bar;
  return (
    <div class="xb-row">
      <span class="xb-grow">{bar}</span>
      <ActionButton item={{ variant: "plain", ...block.cancel }} env={env} />
    </div>
  );
}

/** What the view shows when it has nothing: plain in a viewer part, raised elsewhere. */
export function EmptyBlockView({ block, env }: BlockProps<EmptyBlock>): JSX.Element {
  const icon = block.icon !== undefined && isIconName(block.icon) ? block.icon : "search";
  const action = block.action;
  if (!action) {
    return (
      <EmptyState title={block.title} icon={icon} plain={env.place === "viewer"}>
        {block.text}
      </EmptyState>
    );
  }
  return <EmptyWithAction block={block} action={action} env={env} icon={icon} />;
}

export interface EmptyWithActionProps extends BlockProps<EmptyBlock> {
  action: ActionItem;
  icon: NonNullable<Parameters<typeof EmptyState>[0]["icon"]>;
}

/** EmptyState with its one button pressing the action. */
function EmptyWithAction({ block, action, env, icon }: EmptyWithActionProps): JSX.Element {
  const { state, press, dialog } = useItemPress(action, env);
  return (
    <>
      <EmptyState
        title={block.title}
        icon={icon}
        plain={env.place === "viewer"}
        action={action.label}
        actionState={state}
        onAction={press}
      >
        {block.text}
      </EmptyState>
      {dialog}
    </>
  );
}
