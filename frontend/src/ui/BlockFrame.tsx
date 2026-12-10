import type { ComponentChildren, JSX } from "preact";
import { Button } from "./Button";
import { cx } from "./cx";
import { ExtensionIcon } from "./ExtensionIcon";
import { useFold } from "./fold";
import { Icon, type IconName } from "./Icon";
import { MenuButton } from "./MenuButton";
import type { MenuEntry } from "./Menu";
import { Snippet } from "./Snippet";

/** What the frame shows: the view, or one of its states in place of it. */
export type FrameState = "ready" | "loading" | "failed" | "unreachable" | "needs" | "off";

/** A state's icon and tone; loading and ready draw none. */
const STATES: Readonly<Record<Exclude<FrameState, "ready" | "loading">, { icon: IconName; tone: string }>> = {
  failed: { icon: "alert", tone: "danger" },
  unreachable: { icon: "alert", tone: "warn" },
  needs: { icon: "info", tone: "warn" },
  off: { icon: "pause", tone: "idle" },
};

/** The head's menu: Refresh, Open log, Settings of this extension, as the place hands them in its words. */
export type FrameMenuValue = "refresh" | "log" | "settings";

export interface BlockFrameProps {
  /** The place's title, from the extension's manifest: Source lookup. */
  title: string;
  /** The view's own title, in mute after the place's. */
  viewTitle?: string;
  /** The extension's icon of the system. Default extension. */
  icon?: IconName;
  /** Or the extension's own picture; falls back to icon. */
  iconSrc?: string;
  /** 3 in a panel (the viewer's info panel), 2 in a tool tab. Default 3. */
  level?: 2 | 3;
  /** Default ready. loading with children keeps the last view under a dimmed body; without, three bars. */
  state?: FrameState;
  /** The state's line: Source lookup could not answer, Not reachable. */
  stateTitle?: string;
  /** Under it in mute: the reason, the extension's own message. */
  reason?: string;
  /** With needs: what to run, as a Snippet to copy. */
  needs?: string;
  /** The words of the needs Snippet's button and of its two seconds after a copy. */
  copyLabel?: string;
  copiedLabel?: string;
  onCopy?: () => void;
  /** The state's one button: Try again, Start again, Switch on. */
  action?: string;
  onAction?: () => void;
  /** The head's menu, in the place's words; leave out for none. */
  menu?: readonly MenuEntry<FrameMenuValue>[];
  /** Names the head's menu button. */
  menuLabel?: string;
  onMenu?: (value: FrameMenuValue) => void;
  /** Under the body in mute: From Source lookup, in a dialog. */
  from?: string;
  /** A raised panel with its own edge, for a tool tab. */
  panel?: boolean;
  /** Said while a refresh loads over the last view, and names the bars. */
  loadingLabel: string;
  /** Folds as a part of the viewer's panel does; folded, only the head is drawn. */
  open?: boolean;
  defaultOpen?: boolean;
  onToggle?: (open: boolean) => void;
  /** While folded, in mute in place of the view's title: Not looked up yet. */
  summary?: string;
  /** The view's blocks. */
  children?: ComponentChildren;
}

/** The app's frame around an extension's view, the same in every place: the head, then the blocks or a state. */
export function BlockFrame(props: BlockFrameProps): JSX.Element {
  const { title, state = "ready", panel = false, from, open, defaultOpen, onToggle } = props;
  const fold = useFold(open, defaultOpen, onToggle);
  const shown = !fold.folds || fold.open;
  return (
    <section
      class={cx("ap-bframe", panel && "ap-bframe--panel")}
      aria-label={title}
      aria-busy={state === "loading" || undefined}
    >
      <FrameHead {...props} folds={fold.folds} shown={shown} toggle={fold.toggle} />
      {shown ? <FrameBody {...props} /> : null}
      {shown && from ? <span class="ap-bframe__from">{from}</span> : null}
    </section>
  );
}

export interface FrameHeadProps extends BlockFrameProps {
  folds: boolean;
  shown: boolean;
  toggle: () => void;
}

/** The frame's head: the mark, the titles, the wait word and the menu; with a fold, the mark and titles are one button inside the heading. */
export function FrameHead(props: FrameHeadProps): JSX.Element {
  const {
    icon,
    iconSrc,
    folds,
    shown,
    toggle,
    state,
    children,
    loadingLabel,
    menu,
    menuLabel,
    onMenu,
    level = 3,
  } = props;
  const mark = <ExtensionIcon {...(icon ? { name: icon } : {})} {...(iconSrc ? { src: iconSrc } : {})} />;
  const titles = <FrameTitle {...props} heading={!folds} />;
  return (
    <div class="ap-bframe__head">
      {folds ? (
        <span class="ap-bframe__heading" role="heading" aria-level={level}>
          <button type="button" class="ap-bframe__fold ap-ring" aria-expanded={shown} onClick={toggle}>
            <Icon name={shown ? "chevron-down" : "chevron-right"} size={12} />
            {mark}
            {titles}
          </button>
        </span>
      ) : (
        <>
          {mark}
          {titles}
        </>
      )}
      {state === "loading" && children ? (
        <span class="ap-bframe__wait" aria-live="polite">
          {loadingLabel}
        </span>
      ) : null}
      {menu && menu.length > 0 && onMenu ? (
        <MenuButton<FrameMenuValue>
          iconOnly
          icon="more"
          size="xs"
          variant="plain"
          align="end"
          {...(menuLabel ? { "aria-label": menuLabel } : {})}
          items={menu}
          onSelect={onMenu}
        />
      ) : null}
    </div>
  );
}

export interface FrameTitleProps extends FrameHeadProps {
  /** The title is the heading itself; with a fold the heading holds the button instead. */
  heading: boolean;
}

/** The place's title as the frame's heading, the view's title (or the summary while folded) after it in mute. */
function FrameTitle({ title, viewTitle, summary, level = 3, shown, heading }: FrameTitleProps): JSX.Element {
  const after = !shown && summary ? summary : viewTitle;
  return (
    <span
      class={cx("ap-bframe__title", level === 2 && "ap-bframe__title--l2")}
      role={heading ? "heading" : undefined}
      aria-level={heading ? level : undefined}
    >
      {title}
      {after ? <span class="ap-bframe__view">{after}</span> : null}
    </span>
  );
}

/** The body: the view's blocks, dimmed while a refresh loads, the bars of a first load, or a state's box. */
export function FrameBody(props: BlockFrameProps): JSX.Element {
  const { state = "ready", children, loadingLabel } = props;
  if (state === "ready" || (state === "loading" && children)) {
    return <div class={cx("ap-bframe__body", state === "loading" && "is-waiting")}>{children}</div>;
  }
  if (state === "loading") {
    return (
      <div class="ap-bframe__body">
        <div class="ap-bframe__skeleton" role="status" aria-label={loadingLabel}>
          <span />
          <span />
          <span />
        </div>
      </div>
    );
  }
  return <FrameStateBox {...props} state={state} />;
}

export interface FrameStateBoxProps extends BlockFrameProps {
  state: Exclude<FrameState, "ready" | "loading">;
}

/** One of the frame's states on raised: its icon in the tone's colour, the line, the reason, what to run, one button. */
export function FrameStateBox(props: FrameStateBoxProps): JSX.Element {
  const { state, stateTitle, reason, needs, copyLabel = "", copiedLabel = "", onCopy, action, onAction } = props;
  const look = STATES[state];
  return (
    <div
      class={cx("ap-bframe__state", `ap-bframe__state--${look.tone}`)}
      role={state === "failed" ? "alert" : "status"}
    >
      <Icon name={look.icon} />
      <div class="ap-bframe__statetext">
        <span class="ap-bframe__statetitle">{stateTitle}</span>
        {reason ? <span class="ap-bframe__reason">{reason}</span> : null}
        {needs ? (
          <Snippet
            {...(stateTitle ? { "aria-label": stateTitle } : {})}
            copyLabel={copyLabel}
            copiedLabel={copiedLabel}
            onCopy={() => onCopy?.()}
          >
            {needs}
          </Snippet>
        ) : null}
      </div>
      {action ? (
        <Button size="sm" onClick={() => onAction?.()}>
          {action}
        </Button>
      ) : null}
    </div>
  );
}
