// An extension's place shown, in the app's frame (boards 196, 197 and the
// settings place of 191): ViewFrame with the place's state in the app's
// words (loading only past wait-slow, the last view kept under it), the
// view's blocks with the host every place hands, then the problem of the
// last press; a viewer's file the tool was not given says why instead.
// The frame's menu: Refresh, and Open log and Settings of this extension,
// which open its page. A place found off is asked again once the extension
// is on (Switch on only switches it; the effect asks, once). The only markup written here is layout.

import { useEffect } from "preact/hooks";
import type { JSX } from "preact";
import type { Extension } from "../api";
import * as x from "../extensions";
import type { ShownPlace, ShownState } from "../extensionshown";
import { stateOf } from "../extensionstate";
import { t } from "../i18n";
import { openSettingsAt } from "../tabs";
import { EmptyState, useWaited } from "../ui";
import type { FrameMenuValue } from "../ui/BlockFrame";
import { ViewFrame, type FrameStatus } from "../ui/blocks/ViewFrame";
import { placeHost } from "./placeHost";
import { PlaceProblemBanner } from "./PlaceProblem";

/** What the frame shows: the extension off or lacking something first, then the place's own state; loading only once it is slow. */
export function frameStatus(st: ShownState, e: Extension, allOn: boolean, slow: boolean): FrameStatus {
  const code = stateOf(e, allOn);
  if (code === "allOff" || !e.on || st.kind === "off") return { state: "off" };
  if (code === "needs" && e.needs.length > 0) {
    return { state: "needs", message: e.needs.map((n) => n.what).join(" "), how: e.needs.map((n) => n.how) };
  }
  switch (st.kind) {
    case "loading":
      return slow ? { state: "loading" } : { state: "ready" };
    case "failed":
      return { state: "failed", reason: st.reason };
    case "unreachable":
      return { state: "unreachable", reason: st.reason, canStart: e.run.runtime !== "" };
    default:
      return { state: "ready" };
  }
}

/** Opens the extension's page in Settings › Extensions: its log, its settings. */
function openPage(id: string): void {
  openSettingsAt("extensions");
  x.open(id);
}

export interface NotGivenProps {
  state: ShownState;
  e: Extension;
}

/** The viewer's file the tool was not given: held back by the privacy rules (Open Privacy), or outside its folders. */
function NotGiven({ state, e }: NotGivenProps): JSX.Element | null {
  const name = x.nameOf(e);
  if (state.kind === "held") {
    return (
      <EmptyState
        plain
        icon="shield"
        title={t("ext.part.held", { name })}
        action={t("ext.part.openPrivacy")}
        onAction={() => openSettingsAt("privacy")}
      >
        {t("ext.part.heldText")}
      </EmptyState>
    );
  }
  if (state.kind !== "outside") return null;
  return (
    <EmptyState
      plain
      icon="folder"
      title={t("ext.part.outside", { name })}
      action={t("ext.part.openFolders")}
      onAction={() => openPage(e.id)}
    >
      {t("ext.part.outsideText", { name })}
    </EmptyState>
  );
}

export interface ExtensionShownFrameProps {
  shown: ShownPlace;
  e: Extension;
  /** The place's title, from the manifest. */
  title: string;
  /** The viewer's part folds: open, its toggle, its summary while folded. */
  open?: boolean;
  onToggle?: (open: boolean) => void;
  summary?: string;
}

/** An extension's place shown, in its frame. */
export function ExtensionShownFrame(props: ExtensionShownFrameProps): JSX.Element {
  const { shown, e, title, open, onToggle, summary } = props;
  const st = shown.state.value;
  const now = shown.place.shown.value;
  const slow = useWaited(st.kind === "loading");
  const callable = e.on && x.allOn.value;
  useEffect(() => {
    if (callable && shown.state.peek().kind === "off") shown.show("again"); // switched on elsewhere: shown again
  }, [callable, shown]);
  const name = x.nameOf(e);
  const again = (): void => shown.show("again");
  const onMenu = (v: FrameMenuValue): void => (v === "refresh" ? shown.show("refresh") : openPage(e.id));
  const notGiven = st.kind === "held" || st.kind === "outside";
  const lines =
    notGiven || now?.problem ? (
      <>
        {notGiven ? <NotGiven state={st} e={e} /> : null}
        {now?.problem ? (
          <PlaceProblemBanner problem={now.problem} name={name} onRetry={shown.place.retry} onShowAgain={again} />
        ) : null}
      </>
    ) : null;
  return (
    <ViewFrame
      name={name}
      title={title}
      icon={e.icon}
      {...(now ? { view: now.view, errors: now.errors, viewCount: now.viewCount } : {})}
      status={frameStatus(st, e, x.allOn.value, slow)}
      host={placeHost(shown.place, shown.spec.in)}
      onRetry={again}
      onStart={() => void x.reach(e.id).then((ok) => ok && again())}
      onSwitchOn={() => void x.switchOne(e.id, true)}
      onMenu={onMenu}
      {...(open !== undefined ? { open } : {})}
      {...(onToggle ? { onToggle } : {})}
      {...(summary ? { summary } : {})}
    >
      {lines}
    </ViewFrame>
  );
}
