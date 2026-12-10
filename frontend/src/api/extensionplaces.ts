// The UI's calls to Go: an extension's places (step 4.6, board 198): the
// dialog a command's last reply opened, a press of its view sent as an
// action, and the dialog closed. Go checked every view and block it hands
// over; the shapes are narrowed here once.
// Only the files of this folder talk to Go (ADR 0019).

import type { ExtensionActReply as ReplyDTO } from "../../bindings/reflib/internal/api/models";
import * as ExtensionService from "../../bindings/reflib/internal/app/feature/extensions/extensionservice";
import type { Block, View } from "../ui/blocks/types";
import type { ExtensionRan } from "./extensioncommands";

/** A dialog a command's last reply opened, with its view as Go checked it. */
export interface ExtensionDialogOpen {
  dialog: string;
  extension: string;
  command: string;
  view: View;
}

/** Go's own refusal of a value, before anything was sent: the words are the UI's. */
export type ValueCheck = "required" | "pattern" | "unknown_tag" | "outside";

/** How an action ended: Go's checks, a failure, a reply that did not fit, or what the reply changes. */
export interface ExtensionActReply {
  checks: Readonly<Record<string, ValueCheck>>;
  /** A call's failure kind ("" for none), the tool's code and its message. */
  failure: string;
  code: string;
  message: string;
  /** "view" or "patch" when the app did not take the reply; the view stays. */
  misfit: "" | "view" | "patch";
  view: View | null;
  patch: readonly { id: string; block: Block }[];
  close: boolean;
  /** The tool's error lines, by "<form>.<field>". */
  errors: Readonly<Record<string, string>>;
  toast: string;
  openSearch: string;
  openFile: number;
  knownTags: readonly string[];
  written: ExtensionRan["written"];
  refused: ExtensionRan["refused"];
}

const isObject = (v: unknown): v is Readonly<Record<string, unknown>> => typeof v === "object" && v !== null;

/** A block as Go sends it, checked: an object with a type. */
const isBlock = (v: unknown): v is Block => isObject(v) && typeof v["type"] === "string";

/** A view as Go sends it, checked: an id and its blocks. */
function isView(v: unknown): v is View {
  return isObject(v) && typeof v["id"] === "string" && Array.isArray(v["blocks"]) && v["blocks"].every(isBlock);
}

const viewOf = (v: unknown): View | null => (isView(v) ? v : null);

const checkOf = (code: string): ValueCheck =>
  code === "pattern" || code === "unknown_tag" || code === "outside" ? code : "required";

const misfitOf = (m: string): ExtensionActReply["misfit"] => (m === "view" || m === "patch" ? m : "");

/** The texts of a map Go sent, those it left out dropped. */
function textsOf(m: { [_ in string]?: string } | null): Record<string, string> {
  const out: Record<string, string> = {};
  for (const [k, v] of Object.entries(m ?? {})) if (v !== undefined) out[k] = v;
  return out;
}

function replyOf(r: ReplyDTO): ExtensionActReply {
  const checks: Record<string, ValueCheck> = {};
  for (const [k, v] of Object.entries(textsOf(r.checks))) checks[k] = checkOf(v);
  const patch = (r.patch ?? []).flatMap((p) => {
    const block: unknown = p.block;
    return isBlock(block) ? [{ id: p.id, block }] : [];
  });
  return {
    ...r,
    checks,
    misfit: misfitOf(r.misfit),
    view: viewOf(r.view),
    patch,
    errors: textsOf(r.errors),
    knownTags: r.knownTags ?? [],
    written: { ...r.written, made: r.written.made ?? [] },
    refused: (r.refused ?? []).map((x) => ({ ...x, names: x.names ?? [] })),
  };
}

/** The dialog a run's last reply opened; null when Go keeps none (its view was not drawn, or it was closed). */
export async function extensionDialog(dialog: string): Promise<ExtensionDialogOpen | null> {
  const d = await ExtensionService.Dialog(dialog);
  const view = viewOf(d.view);
  return view ? { dialog: d.dialog, extension: d.extension, command: d.command, view } : null;
}

/** Sends a press of the dialog's view to its tool; a refusal before the call (the extension off) is the error. */
export const extensionAct = async (act: {
  dialog: string;
  view: string;
  action: string;
  values: Readonly<Record<string, unknown>>;
}): Promise<ExtensionActReply> => replyOf(await ExtensionService.Act({ ...act, values: { ...act.values } }));

/** Forgets the dialog in Go; a press waiting is dropped. */
export const closeExtensionDialog = (dialog: string): Promise<void> => ExtensionService.CloseDialog(dialog);
