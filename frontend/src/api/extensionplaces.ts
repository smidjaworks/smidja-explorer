// The UI's calls to Go: an extension's places (steps 4.6 and 4.7, boards
// 196 to 198): the dialog a command's last reply opened, a place's view
// asked of its tool, a press of a view sent as an action, the dialog or the
// place forgotten, and the rows of the chooser of a view's folder and file
// fields (board 205). Go checked every view and block it hands over;
// the shapes are narrowed here once.
// Only the files of this folder talk to Go (ADR 0019).

import type {
  ExtensionActReply as ReplyDTO,
  ExtensionChooserPage as ChooserPageDTO,
  ExtensionShown as ShownDTO,
} from "../../bindings/reflib/internal/api/models";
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
export const VALUE_CHECKS = [
  "required",
  "number",
  "range",
  "step",
  "length",
  "option",
  "tags",
  "pattern",
  "unknown_tag",
  "outside",
] as const;
export type ValueCheck = (typeof VALUE_CHECKS)[number];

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
  /** What the reply hands the place's canvases (any JSON); null for none. */
  data: unknown;
}

const isObject = (v: unknown): v is Readonly<Record<string, unknown>> => typeof v === "object" && v !== null;

/** A block as Go sends it, checked: an object with a type. */
const isBlock = (v: unknown): v is Block => isObject(v) && typeof v["type"] === "string";

/** A view as Go sends it, checked: an id and its blocks. */
function isView(v: unknown): v is View {
  return isObject(v) && typeof v["id"] === "string" && Array.isArray(v["blocks"]) && v["blocks"].every(isBlock);
}

/** Any JSON Go sent as it is, null for none. */
const jsonOf = (v: unknown): unknown => v ?? null;

const viewOf = (v: unknown): View | null => (isView(v) ? v : null);

const checkOf = (code: string): ValueCheck => VALUE_CHECKS.find((c) => c === code) ?? "required";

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
    data: jsonOf(r.data),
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
  /** Where a clickable image was pressed outside its hotspots, in its own pixels. */
  point?: { x: number; y: number } | undefined;
}): Promise<ExtensionActReply> =>
  replyOf(await ExtensionService.Act({ ...act, values: { ...act.values }, point: act.point ?? null }));

/** Forgets the dialog, or the place shown, in Go; a press waiting is dropped. */
export const closeExtensionDialog = (dialog: string): Promise<void> => ExtensionService.CloseDialog(dialog);

/** Why a place's view is asked: shown, its refresh, Try again, the viewer's file changed. */
export type ShowWhy = "shown" | "refresh" | "again" | "file";

/** What a place's view is asked with: the extension and the place's id, the viewer's file (0 for none), a tab's aim, why, the place's width and the theme. */
export interface ShowPlaceAsk {
  extension: string;
  place: string;
  file: number;
  aim: string;
  why: ShowWhy;
  width: number;
  theme: "light" | "dark";
}

/** How a place's view was asked: its ID in Go and the view; the viewer's file held back or outside the extension's folders (not asked); a call's failure; a view the app does not draw. */
export interface ExtensionShown {
  shown: string;
  view: View | null;
  held: boolean;
  outside: boolean;
  failure: string;
  code: string;
  message: string;
  misfit: boolean;
  /** With misfit, when a canvas names a component whose entry is not in the extension's folder (board 199): its ID and the entry; "" otherwise. */
  missingComponent: string;
  missingEntry: string;
}

const shownOf = (s: ShownDTO): ExtensionShown => ({ ...s, view: viewOf(s.view) });

/** Asks a place's view of its tool; the call can be given up (the file changed), and a refusal before it (the extension off) is the error. */
export function showExtensionPlace(ask: ShowPlaceAsk): { done: Promise<ExtensionShown>; cancel: () => void } {
  const call = ExtensionService.ShowPlace(ask);
  return { done: call.then(shownOf), cancel: () => void call.cancel() };
}

/** A folder or file field of a view Go keeps: the dialog's ID or a place's shown, the form's id and the field's name. */
export interface ChooserField {
  dialog: string;
  form: string;
  field: string;
}

/** A row of an extension's chooser (board 205): a folder by its path as a folder field holds it, or a file by its ID. */
export interface ChooserRow {
  key: string;
  name: string;
  kind: "folder" | "file";
  /** A folder's files, those directly in it that the extension may see. */
  count: number;
  /** A file's ID and its thumbnail's version ("" until one is made). */
  file: number;
  thumbV: string;
  /** A found row's folder below the open one. */
  detail: string;
  /** The whole path, from its library folder's name. */
  path: string;
}

/** A page of a chooser's rows: only what the extension may see, as Go listed it. */
export interface ChooserPage {
  pick: "folder" | "file";
  /** The extension was given picked folders: they are the top. */
  scoped: boolean;
  /** Never-send rules apply to what is listed. */
  held: boolean;
  /** The folder open, "" the top, and its names from the top down. */
  folder: string;
  crumbs: readonly string[];
  items: readonly ChooserRow[];
  /** How many folders and files there are in all, over every page. */
  folders: number;
  files: number;
  /** What the next page is asked with; 0 at the end. */
  after: number;
  /** The key of the field's value, on the page a chooser opens with. */
  value: string;
}

const chooserPage = (p: ChooserPageDTO): ChooserPage => ({
  pick: p.pick === "file" ? "file" : "folder",
  scoped: p.scoped,
  held: p.held,
  folder: p.folder,
  crumbs: p.crumbs ?? [],
  items: (p.items ?? []).map((it) => ({ ...it, kind: it.kind === "file" ? "file" : "folder" })),
  folders: p.folders,
  files: p.files,
  after: p.after,
  value: p.value,
});

/** Opens the chooser of a folder or file field on the field's value (a folder's path, or a file's ID; "" and 0 for none): its folder's first page, the top when the extension may not see it. */
export const extensionChooseIn = (at: ChooserField, value: { folder: string; file: number }): Promise<ChooserPage> =>
  ExtensionService.ChooseIn({ ...at, ...value }).then(chooserPage);

/** A page of a chooser's rows: the folder's ("" the top), or with words those found by name below it; `after` is the last page's. */
export const extensionChooserList = (
  at: ChooserField,
  ask: { folder: string; query: string; after: number },
): Promise<ChooserPage> => ExtensionService.ChooserList({ ...at, ...ask }).then(chooserPage);
