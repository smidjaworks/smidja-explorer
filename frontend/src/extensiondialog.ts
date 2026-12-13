// An extension's dialog (step 4.6, board 198): a command whose last reply
// holds a view opens it over the window when its run ends, the view in hand
// (no loading state). Its presses are actions (extensionplace.ts); a reply's
// close, Cancel and Escape close it, sending nothing more, and Go drops a
// press still waiting; a reply that opens a search or a file closes it
// first, so what it opens is not behind it. One dialog is open at a time; a later one takes its
// place.

import { signal, type ReadonlySignal } from "@preact/signals";
import * as api from "./api";
import type { ExtensionActReply, ExtensionRan } from "./api";
import * as ext from "./extensioncommands";
import { ownText } from "./extensionlist";
import { openReplied, place, toastReplied } from "./extensionplace";
import { say } from "./notice";
import * as problem from "./problem";
import type { Press } from "./ui/blocks/host";

/** The dialog open: its ID in Go, the extension and the command, with their names as the owner reads them. */
export interface OpenDialog {
  dialog: string;
  extension: string;
  name: string;
  command: string;
  label: string;
  /** The extension's icon by name. */
  icon: string;
}

const opened = signal<OpenDialog | null>(null);

/** The dialog open, null for none. */
export const openDialog: ReadonlySignal<OpenDialog | null> = opened;

/** The dialog let go last (closed, or replaced by another): a reply to a press of it that wrote is still told in its name. */
let left: OpenDialog | null = null;

/** The dialog's view and its presses. */
export const dialogPlace = place({ send, replied, told, kept: () => opened.value?.dialog ?? "" });

/** A reply to a dialog let go that wrote or had a write refused: its toast, with Undo, in that dialog's names. */
function told(reply: ExtensionActReply): void {
  const d = left ?? opened.value;
  if (d) toastReplied(reply, d.name, d.label);
}

/** A press of the open dialog's view, sent as an action. */
function send(press: Press): Promise<ExtensionActReply> {
  const d = opened.value;
  const view = dialogPlace.shown.value?.view;
  if (!d || !view) return Promise.reject(new Error("no dialog is open"));
  return api.extensionAct({ dialog: d.dialog, view: view.id, action: press.action, values: press.values });
}

/** Whether a reply opens something elsewhere in the window: a search or a file. */
const opensElsewhere = (reply: ExtensionActReply): boolean =>
  reply.failure === "" && reply.misfit === "" && (reply.openSearch !== "" || reply.openFile !== 0);

/** A reply taken: close, its toast, and what it opens, which the dialog makes way for (closed first, as a press that leads elsewhere). */
function replied(reply: ExtensionActReply): void {
  const d = opened.value;
  if (!d) return;
  const opens = opensElsewhere(reply);
  if (reply.close) shut();
  else if (opens) close();
  toastReplied(reply, d.name, d.label);
  if (opens) openReplied(reply.openSearch, reply.openFile);
}

/** Takes the dialog away here; Go has let it go already or is told by close. */
function shut(): void {
  left = opened.value ?? left;
  opened.value = null;
  dialogPlace.clear();
}

/** Cancel, Escape, or the dialog's own close: nothing is sent to the tool; a press waiting is dropped. */
export function close(): void {
  const d = opened.value;
  shut();
  if (d) void problem.attempt(() => api.closeExtensionDialog(d.dialog));
}

/** A run ended with a view: its dialog opens; a view the app did not draw is said. */
export async function openFrom(ran: ExtensionRan): Promise<void> {
  if (!ran.hasView || ran.state !== "done") return;
  const c = ext.find(ext.keyOf(ran.extension, ran.command));
  const name = c ? ownText(c.extensionName) : ran.extension;
  const got = ran.dialog === "" ? null : await api.extensionDialog(ran.dialog).catch(() => null);
  if (!got) {
    say({ kind: "extensionMisfit", id: ran.extension, name });
    return;
  }
  const prev = opened.value;
  if (prev && prev.dialog !== got.dialog) {
    left = prev;
    void problem.attempt(() => api.closeExtensionDialog(prev.dialog));
  }
  opened.value = {
    dialog: got.dialog,
    extension: got.extension,
    name,
    command: got.command,
    label: c ? ownText(c.label) : got.command,
    icon: c?.icon ?? "",
  };
  dialogPlace.show(got.view);
}
