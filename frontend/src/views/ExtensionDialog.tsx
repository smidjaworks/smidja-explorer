// An extension's dialog (step 4.6, board 198): a command's view over the
// window at dialog-wide, its title the view's, "From <extension>" at the
// start of its foot; the last actions block with align end forms the foot,
// its primary as the confirm (busy while it waits) and its first quiet item
// as the other button, the rest of it a row at the end of the body. Cancel
// (when the view has no quiet item) and Escape close it and send nothing.
// A press's failure, a reply that did not fit and the extension switched
// off show as a Banner over the foot; a press of a file, a tag or a colour
// that leads elsewhere in the window closes it first. The only markup
// written here is layout.

import type { JSX } from "preact";
import * as api from "../api";
import * as colours from "../colours";
import { close, dialogPlace, openDialog, type OpenDialog } from "../extensiondialog";
import type { PlaceProblem, PlaceShown } from "../extensionplace";
import { failureWords } from "../extensionstate";
import { errorText, t } from "../i18n";
import * as problem from "../problem";
import * as tabs from "../tabs";
import * as tagging from "../tagging";
import { Banner, Dialog, DIALOG_WIDE } from "../ui";
import type { BlockEnv } from "../ui/blocks/env";
import { ActionsBlockView } from "../ui/blocks/GroupBlocks";
import { pressKey, type BlockHost } from "../ui/blocks/host";
import { useItemPress } from "../ui/blocks/parts/ActionButton";
import type { ActionItem, ActionsBlock } from "../ui/blocks/types";
import { ViewBlocks, type FootFrame } from "../ui/blocks/ViewBlocks";
import * as viewer from "../viewer";
import { ExtensionTagInput } from "./ExtensionTagInput";

/** The extension's dialog while one is open. */
export function ExtensionDialog(): JSX.Element | null {
  const open = openDialog.value;
  const shown = dialogPlace.shown.value;
  if (!open || !shown) return null;
  // A view of another id starts the dialog over; the same id keeps its folds.
  return <DialogView key={`${open.dialog}/${shown.view.id}`} open={open} shown={shown} />;
}

/** Closes the dialog, then does what leads elsewhere in the window. */
const away =
  <A extends unknown[]>(go: (...args: A) => void) =>
  (...args: A): void => {
    close();
    go(...args);
  };

/** What the dialog hands its blocks. */
function dialogHost(): BlockHost {
  const files = dialogPlace.files.value;
  return {
    place: "dialog",
    press: dialogPlace.press,
    busy: dialogPlace.busy.value,
    copy: (text) => void problem.attempt(() => api.copyText(text)),
    openLink: (url) => void problem.attempt(() => api.openURL(url)),
    file: (ref) => files.get(ref),
    openFile: away((ref: number) => viewer.openInItsFolder(ref)),
    knownTags: new Set(tagging.vocabulary.value.map((tag) => tag.name)),
    openTag: away((name: string) => {
      const tag = tagging.vocabulary.value.find((x) => x.name === name);
      if (tag) void tabs.showTagged(tag.id);
    }),
    searchColour: away((hex: string) => colours.add(hex)),
    tagInput: (props) => <ExtensionTagInput {...props} />,
  };
}

export interface DialogViewProps {
  open: OpenDialog;
  shown: PlaceShown;
}

/** The dialog's view in its Dialog. */
function DialogView({ open, shown }: DialogViewProps): JSX.Element {
  const frame: FootFrame = (body, foot, env) => (
    <DialogFrame open={open} shown={shown} body={body} foot={foot} env={env} />
  );
  return (
    <ViewBlocks
      blocks={shown.view.blocks}
      host={dialogHost()}
      errors={shown.errors}
      viewCount={shown.viewCount}
      frame={frame}
    />
  );
}

/** The foot's items: the primary as the confirm, the first quiet one as the other button, the rest left in the body. */
export function footParts(foot: ActionsBlock | undefined): {
  confirm: ActionItem | undefined;
  cancel: ActionItem | undefined;
  rest: ActionsBlock | undefined;
} {
  const items = foot?.items ?? [];
  const confirm = items.find((a) => a.variant === "primary");
  const cancel = items.find((a) => a !== confirm && a.variant !== "danger" && a.disabled !== true);
  const [first, ...more] = items.filter((a) => a !== confirm && a !== cancel);
  return { confirm, cancel, rest: first ? { type: "actions", align: "end", items: [first, ...more] } : undefined };
}

/** What the problem says over the foot, and its Try again. */
function problemWords(p: PlaceProblem, name: string): { text: string; retry: boolean } {
  switch (p.kind) {
    case "failed": {
      const { key, values } = failureWords(p.failure, p.code);
      const said = p.failure === "error" && p.message !== "" ? p.message : t(key);
      const why = values.code === "" ? said : t("ext.failure.withCode", { failure: said, code: values.code });
      return { text: t("ext.dialog.failed", { name, why }), retry: true };
    }
    case "refused":
      return { text: t("ext.dialog.refused", { name, why: errorText(p.error) }), retry: true };
    case "misfit":
      return { text: t("ext.dialog.misfit"), retry: false };
    case "off":
      return { text: t("ext.dialog.off", { name }), retry: false };
  }
}

export interface DialogProblemProps {
  problem: PlaceProblem;
  name: string;
}

/** The problem of the last press, over the foot. */
function DialogProblem({ problem: p, name }: DialogProblemProps): JSX.Element {
  const { text, retry } = problemWords(p, name);
  return (
    <Banner
      tone={p.kind === "misfit" ? "warn" : "danger"}
      {...(retry ? { action: t("ext.frame.tryAgain"), onAction: dialogPlace.retry } : {})}
    >
      {text}
    </Banner>
  );
}

const NONE: ActionItem = { id: "", label: "" };

export interface DialogFrameProps {
  open: OpenDialog;
  shown: PlaceShown;
  body: JSX.Element;
  foot: ActionsBlock | undefined;
  env: BlockEnv;
}

/** The Dialog around the view: its title, its body, the foot's buttons, From. */
function DialogFrame({ open, shown, body, foot, env }: DialogFrameProps): JSX.Element {
  const { confirm, cancel, rest } = footParts(foot);
  const off = shown.problem?.kind === "off";
  const ok = useItemPress(confirm ?? NONE, env, () => env.forms.loose());
  const other = useItemPress(cancel ?? NONE, env);
  return (
    <Dialog
      title={shown.view.title ?? open.label}
      width={DIALOG_WIDE}
      from={t("ext.frame.from", { name: open.name })}
      {...(confirm
        ? {
            confirm: confirm.label,
            confirmDisabled: off || confirm.disabled === true,
            confirmBusy: env.busy.has(pressKey(confirm.id)),
            onConfirm: ok.press,
          }
        : {})}
      cancel={cancel && !off ? cancel.label : t("ext.dialog.close")}
      onCancel={cancel && !off ? other.press : close}
      onClose={close}
    >
      <div class="xb-view">
        {body}
        {rest ? <ActionsBlockView block={rest} env={env} /> : null}
        {shown.problem ? <DialogProblem problem={shown.problem} name={open.name} /> : null}
      </div>
      {ok.dialog}
      {other.dialog}
    </Dialog>
  );
}
