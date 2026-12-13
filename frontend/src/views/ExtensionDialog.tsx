// An extension's dialog (step 4.6, board 198): a command's view over the
// window at dialog-wide, its title the view's, "From <extension>" at the
// start of its foot; the last actions block with align end forms the foot,
// its primary as the confirm (busy while it waits) and its first quiet item
// as the other button, the rest of it a row at the end of the body. Cancel
// (when the view has no quiet item) and Escape close it and send nothing.
// A press's failure, a refusal and a reply that did not fit show as an
// InlineError over the foot. The extension switched off (as the list says
// now, or a press refused so) is a warn Banner at the top of the body; off,
// or its view gone in Go (or the extension removed), nothing more is
// pressed: the confirm disabled, the other button Close. A press of a file,
// a tag or a colour that leads elsewhere in the window closes it first.
// The only markup written here is layout.

import { canvasHost } from "../extensioncanvas";
import type { JSX } from "preact";
import { close, dialogPlace, openDialog, type OpenDialog } from "../extensiondialog";
import { isGoneRefusal, type PlaceShown } from "../extensionplace";
import * as x from "../extensions";
import { t } from "../i18n";
import { Dialog, DIALOG_WIDE } from "../ui";
import type { BlockEnv } from "../ui/blocks/env";
import { ActionsBlockView } from "../ui/blocks/GroupBlocks";
import { pressKey } from "../ui/blocks/host";
import { useItemPress, variantOf } from "../ui/blocks/parts/ActionButton";
import type { ActionItem, ActionsBlock } from "../ui/blocks/types";
import { ViewBlocks, type FootFrame } from "../ui/blocks/ViewBlocks";
import { withViewTags } from "../ui/blocks/ViewFrame";
import { placeHost } from "./placeHost";
import { OffBanner, PlaceProblemLine } from "./PlaceProblem";

/** The extension's dialog while one is open. */
export function ExtensionDialog(): JSX.Element | null {
  const open = openDialog.value;
  const shown = dialogPlace.shown.value;
  if (!open || !shown) return null;
  // Another dialog starts over; a view of another id starts only its blocks over (ViewBlocks' viewId), the Dialog stays open.
  return <DialogView key={open.dialog} open={open} shown={shown} />;
}

export interface DialogViewProps {
  open: OpenDialog;
  shown: PlaceShown;
}

/** Whether the dialog can send nothing more: its extension off (now, as the list says, or as a press was told), or its view gone (Go let it go, or the extension was removed). */
export function dialogStopped(open: OpenDialog, shown: PlaceShown): { off: boolean; gone: boolean } {
  const read = x.list.value !== null;
  const e = x.byId(open.extension);
  const p = shown.problem;
  const gone = (read && !e) || (p?.kind === "refused" && isGoneRefusal(p.error));
  const off = !gone && ((read && (!e?.on || !x.allOn.value)) || p?.kind === "off");
  return { off, gone };
}

/** The dialog's view in its Dialog, with the names of tags its check found in the library, as every place has them; off or gone, its presses send nothing. */
function DialogView({ open, shown }: DialogViewProps): JSX.Element {
  const { off, gone } = dialogStopped(open, shown);
  const frame: FootFrame = (body, foot, env) => (
    <DialogFrame open={open} shown={shown} off={off} stopped={off || gone} body={body} foot={foot} env={env} />
  );
  const canvas = canvasHost({
    shown: () => open.dialog,
    extension: open.extension,
    name: open.name,
    title: open.label,
    place: dialogPlace,
    item: 0,
    leave: close,
  });
  const host = placeHost(dialogPlace, "dialog", open.name, close, canvas);
  return (
    <ViewBlocks
      blocks={shown.view.blocks}
      host={withViewTags(off || gone ? { ...host, press: () => undefined, canvas: undefined } : host, shown.view)}
      errors={shown.errors}
      viewCount={shown.viewCount}
      viewId={shown.view.id}
      frame={frame}
    />
  );
}

/** The foot's items: the primary as the confirm, the first quiet one as the other button (drawn quiet: secondary or no variant; board 198, rule 3), the rest left in the body. */
export function footParts(foot: ActionsBlock | undefined): {
  confirm: ActionItem | undefined;
  cancel: ActionItem | undefined;
  rest: ActionsBlock | undefined;
} {
  const items = foot?.items ?? [];
  const confirm = items.find((a) => a.variant === "primary");
  const cancel = items.find((a) => a !== confirm && variantOf(a) === "quiet" && a.disabled !== true);
  const [first, ...more] = items.filter((a) => a !== confirm && a !== cancel);
  return { confirm, cancel, rest: first ? { type: "actions", align: "end", items: [first, ...more] } : undefined };
}

const NONE: ActionItem = { id: "", label: "" };

/** The other button: the view's quiet item while presses go; Close once nothing more is sent; the app's Cancel without a quiet item. */
function cancelOf(
  cancel: ActionItem | undefined,
  stopped: boolean,
  press: () => void,
): { cancel: string; onCancel: () => void } {
  if (stopped) return { cancel: t("ext.dialog.close"), onCancel: close };
  if (cancel) return { cancel: cancel.label, onCancel: press };
  return { cancel: t("ext.cancel"), onCancel: close };
}

export interface DialogFrameProps {
  open: OpenDialog;
  shown: PlaceShown;
  /** The extension is off: the Banner at the top of the body. */
  off: boolean;
  /** Nothing more is sent: off, or the view gone. */
  stopped: boolean;
  body: JSX.Element;
  foot: ActionsBlock | undefined;
  env: BlockEnv;
}

/** The Dialog around the view: its title, its body, the foot's buttons, From. */
function DialogFrame({ open, shown, off, stopped, body, foot, env }: DialogFrameProps): JSX.Element {
  const { confirm, cancel, rest } = footParts(foot);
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
            confirmDisabled: stopped || confirm.disabled === true,
            confirmBusy: env.busy.has(pressKey(confirm.id)),
            onConfirm: ok.press,
          }
        : {})}
      {...cancelOf(cancel, stopped, other.press)}
      onClose={close}
    >
      <div class="xb-view">
        {off ? <OffBanner name={open.name} extension={open.extension} /> : null}
        {body}
        {rest ? <ActionsBlockView block={rest} env={env} /> : null}
        {shown.problem && shown.problem.kind !== "off" ? (
          <PlaceProblemLine
            problem={shown.problem}
            name={open.name}
            extension={open.extension}
            onRetry={dialogPlace.retry}
          />
        ) : null}
      </div>
      {ok.dialog}
      {other.dialog}
    </Dialog>
  );
}
