import type { ComponentChildren, JSX } from "preact";
import { t } from "../../i18n";
import { BlockFrame, type BlockFrameProps, type FrameMenuValue } from "../BlockFrame";
import { isIconName } from "../Icon";
import type { MenuEntry } from "../Menu";
import type { BlockHost } from "./host";
import type { View } from "./types";
import { ViewBlocks } from "./ViewBlocks";
import { copyWords } from "./copywords";

/** Where a place's view is: shown, on its way, or one of the frame's states (components §2), with what each says. */
export type FrameStatus =
  | { state: "ready" }
  | { state: "loading" }
  | { state: "failed"; reason?: string }
  | { state: "unreachable"; reason?: string; canStart: boolean }
  | { state: "needs"; message: string; how: readonly string[] }
  | { state: "off" };

export interface ViewFrameProps {
  /** The extension's name, in the frame's own words: "<name> could not answer". */
  name: string;
  /** The place's title, from the manifest. */
  title: string;
  /** The manifest's icon by name; an unknown name draws the extension icon. */
  icon?: string;
  /** Or the extension's own picture, from the app's route. */
  iconSrc?: string;
  /** The last view, kept under a refresh that loads; none before the first. */
  view?: View;
  status: FrameStatus;
  host: BlockHost;
  /** The last reply's errors, by "<form>.<field>" (ViewBlocks). */
  errors?: Readonly<Record<string, string>>;
  /** Counts the whole views the place drew; a new count drops the forms' values (ViewBlocks). */
  viewCount?: number;
  /** Try again (failed, not reachable), Start again (a tool the app starts), Switch on (off). */
  onRetry: () => void;
  onStart?: () => void;
  onSwitchOn?: () => void;
  onMenu?: (value: FrameMenuValue) => void;
  /** The viewer's part folds; its summary while folded. */
  open?: boolean;
  onToggle?: (open: boolean) => void;
  summary?: string;
  /** The app's own lines after the view's blocks, or in their place: the last press's problem, a file not given. */
  children?: ComponentChildren;
}

/** The menu of the head, in the app's words. */
function frameMenu(): MenuEntry<FrameMenuValue>[] {
  return [
    { value: "refresh", label: t("ext.frame.refresh") },
    { value: "log", label: t("ext.frame.log") },
    { value: "settings", label: t("ext.frame.settings") },
  ];
}

/** What a state says and its one button, in the app's words. */
function stateWords(props: ViewFrameProps): Partial<BlockFrameProps> {
  const { status, name, onRetry, onStart, onSwitchOn } = props;
  switch (status.state) {
    case "failed":
      return { stateTitle: t("ext.frame.failed", { name }), action: t("ext.frame.tryAgain"), onAction: onRetry };
    case "unreachable":
      return status.canStart && onStart
        ? { stateTitle: t("ext.frame.unreachable"), action: t("ext.frame.startAgain"), onAction: onStart }
        : { stateTitle: t("ext.frame.unreachable"), action: t("ext.frame.tryAgain"), onAction: onRetry };
    case "needs":
      return { stateTitle: t("ext.frame.needs"), reason: status.message, needs: status.how.join("\n") };
    case "off":
      return {
        stateTitle: t("ext.frame.off", { name }),
        ...(onSwitchOn ? { action: t("ext.frame.switchOn"), onAction: onSwitchOn } : {}),
      };
    default:
      return {};
  }
}

/** The frame's head and fold as the place gives them, each left out when not given. */
function headOf(props: ViewFrameProps): Partial<BlockFrameProps> {
  const { name, icon, iconSrc, view, host, onMenu, open, onToggle, summary } = props;
  return {
    ...(view?.title ? { viewTitle: view.title } : {}),
    ...(icon !== undefined && isIconName(icon) ? { icon } : {}),
    ...(iconSrc ? { iconSrc } : {}),
    ...(onMenu ? { menu: frameMenu(), onMenu } : {}),
    ...(host.place === "dialog" ? { from: t("ext.frame.from", { name }) } : {}),
    ...(open !== undefined ? { open } : {}),
    ...(onToggle ? { onToggle } : {}),
    ...(summary ? { summary } : {}),
  };
}

/** What the frame's state says: its words, the reason, and the copy of what to run. */
function stateOf(props: ViewFrameProps): Partial<BlockFrameProps> {
  const { status, host } = props;
  const words = stateWords(props);
  const needs = words.needs;
  return {
    ...("reason" in status && status.reason ? { reason: status.reason } : {}),
    ...words,
    ...(needs ? { ...copyWords(), onCopy: () => host.copy(needs) } : {}),
  };
}

/** The host with the names the view's check found in the library added to the place's own. */
export function withViewTags(host: BlockHost, view: View): BlockHost {
  const more = view.knownTags ?? [];
  if (more.length === 0) return host;
  return { ...host, knownTags: new Set([...host.knownTags, ...more]) };
}

/** An extension's view in its place: the app's frame, its states in the app's words, and the view's blocks. */
export function ViewFrame(props: ViewFrameProps): JSX.Element {
  const { name, title, view, status, host, errors, viewCount, children } = props;
  return (
    <BlockFrame
      title={title}
      level={host.place === "tab" ? 2 : 3}
      panel={host.place === "tab"}
      state={status.state}
      loadingLabel={t("ext.frame.loading")}
      menuLabel={t("ext.frame.menu", { name })}
      {...headOf(props)}
      {...stateOf(props)}
    >
      {view || children ? (
        <>
          {view ? (
            <ViewBlocks
              blocks={view.blocks}
              host={withViewTags(host, view)}
              viewId={view.id}
              {...(errors ? { errors } : {})}
              {...(viewCount !== undefined ? { viewCount } : {})}
            />
          ) : null}
          {children}
        </>
      ) : null}
    </BlockFrame>
  );
}
