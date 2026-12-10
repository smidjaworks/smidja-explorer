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
import { close, dialogPlace, openDialog, type OpenDialog } from "../extensiondialog";
import type { PlaceShown } from "../extensionplace";
import { t } from "../i18n";
import { Dialog, DIALOG_WIDE } from "../ui";
import type { BlockEnv } from "../ui/blocks/env";
import { ActionsBlockView } from "../ui/blocks/GroupBlocks";
import { pressKey } from "../ui/blocks/host";
import { useItemPress } from "../ui/blocks/parts/ActionButton";
import type { ActionItem, ActionsBlock } from "../ui/blocks/types";
import { ViewBlocks, type FootFrame } from "../ui/blocks/ViewBlocks";
import { withViewTags } from "../ui/blocks/ViewFrame";
import { placeHost } from "./placeHost";
import { PlaceProblemBanner } from "./PlaceProblem";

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

/** The dialog's view in its Dialog, with the names of tags its check found in the library, as every place has them. */
function DialogView({ open, shown }: DialogViewProps): JSX.Element {
  const frame: FootFrame = (body, foot, env) => (
    <DialogFrame open={open} shown={shown} body={body} foot={foot} env={env} />
  );
  return (
    <ViewBlocks
      blocks={shown.view.blocks}
      host={withViewTags(placeHost(dialogPlace, "dialog", close), shown.view)}
      errors={shown.errors}
      viewCount={shown.viewCount}
      viewId={shown.view.id}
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
        {shown.problem ? (
          <PlaceProblemBanner problem={shown.problem} name={open.name} onRetry={dialogPlace.retry} />
        ) : null}
      </div>
      {ok.dialog}
      {other.dialog}
    </Dialog>
  );
}
