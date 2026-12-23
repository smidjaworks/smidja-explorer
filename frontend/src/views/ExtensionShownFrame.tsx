// An extension's place shown, in the app's frame (boards 196, 197 and the
// settings place of 191): ViewFrame with the place's state in the app's
// words (loading only past wait-slow, the last view kept under it), the
// view's blocks with the host every place hands, then the problem of the
// last press; a viewer's file the tool was not given says why instead.
// The frame's menu: Refresh, Open log (its page at Activity) and Settings
// of this extension (its page). Start again and Switch on are the place's
// own calls: a refusal shows in the frame, and a second press while one
// runs does nothing. A place asked before is asked again when its
// extension becomes callable (switched on here or elsewhere); a folded
// part is not. The only markup written here is layout.

import { canvasHost } from "../extensioncanvas";
import { useEffect, useRef } from "preact/hooks";
import type { JSX } from "preact";
import type { Extension } from "../api";
import * as x from "../extensions";
import type { ShownPlace, ShownState } from "../extensionshown";
import { stateOf } from "../extensionstate";
import { t } from "../i18n";
import { openSettingsAt } from "../tabs";
import { openExtensionLog, openExtensionPage } from "./openExtension";
import { EmptyState, useWaited } from "../ui";
import type { FrameMenuValue } from "../ui/BlockFrame";
import { ViewFrame, type FrameStatus } from "../ui/blocks/ViewFrame";
import { placeHost } from "./placeHost";
import { PlaceProblemLine } from "./PlaceProblem";

/** What the frame shows: a refused Start again or Switch on first, then the extension off or lacking something, then the place's own state; loading only once it is slow. */
export function frameStatus(st: ShownState, e: Extension, allOn: boolean, slow: boolean): FrameStatus {
  if ((st.kind === "failed" || st.kind === "unreachable") && st.woke) return { state: "failed", reason: st.reason };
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

/** The extension's place asked again when it becomes callable (false to true), if it was asked before and is not folded. */
function useAskWhenCallable(shown: ShownPlace, callable: boolean, open: boolean | undefined): void {
  const was = useRef(callable);
  useEffect(() => {
    const before = was.current;
    was.current = callable;
    if (!before && callable && open !== false && shown.state.peek().kind !== "idle") shown.show("again");
  }, [callable, shown, open]);
}

/** The frame's menu: Refresh asks again; Open log opens the page at Activity; Settings of this extension its page. */
function onMenu(v: FrameMenuValue, shown: ShownPlace, id: string): void {
  if (v === "refresh") shown.show("refresh");
  else if (v === "log") openExtensionLog(id);
  else openExtensionPage(id);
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
      onAction={() => openExtensionPage(e.id)}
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
  useAskWhenCallable(shown, e.on && x.allOn.value, open);
  const name = x.nameOf(e);
  const again = (): void => shown.show("again");
  const canvas = canvasHost({
    shown: shown.id,
    extension: e.id,
    name,
    title,
    place: shown.place,
    item: shown.file.value,
  });
  const notGiven = st.kind === "held" || st.kind === "outside";
  const lines =
    notGiven || now?.problem ? (
      <>
        {notGiven ? <NotGiven state={st} e={e} /> : null}
        {now?.problem ? (
          <PlaceProblemLine
            problem={now.problem}
            name={name}
            extension={e.id}
            onRetry={shown.place.retry}
            onShowAgain={again}
          />
        ) : null}
      </>
    ) : null;
  return (
    <ViewFrame
      name={name}
      title={title}
      icon={e.icon}
      iconSrc={e.iconSrc}
      {...(now ? { view: now.view, errors: now.errors, viewCount: now.viewCount } : {})}
      status={frameStatus(st, e, x.allOn.value, slow)}
      host={placeHost(shown.place, shown.spec.in, name, undefined, canvas)}
      onRetry={again}
      onStart={() => shown.wake("start")}
      onSwitchOn={() => shown.wake("switchOn")}
      onMenu={(v) => onMenu(v, shown, e.id)}
      {...(open !== undefined ? { open } : {})}
      {...(onToggle ? { onToggle } : {})}
      {...(summary ? { summary } : {})}
    >
      {lines}
    </ViewFrame>
  );
}
