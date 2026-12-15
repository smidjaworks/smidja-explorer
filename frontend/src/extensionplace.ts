// A place of an extension's view, whatever it is (step 4.6; core views §5,
// §6, board 198): the view shown and what a reply changes of it. A press
// goes out once while it waits (its control busy, the rest usable); Go's
// checks and the tool's errors go under their fields; a patch replaces the
// blocks it names, keeping the forms, the folds and the ticks; a view of
// the same id keeps the folds and drops the forms' values, one of another id
// starts the place over; the writes are told in the toast, with Undo. The
// dialog (extensiondialog.ts) holds one; the places shown, the viewer's
// part, a tool tab and the settings (extensionshown.ts), hold theirs.

import { signal, type ReadonlySignal } from "@preact/signals";
import * as api from "./api";
import type { ApiError, ExtensionActReply } from "./api";
import { say } from "./notice";
import { thumbUrl } from "./picture";
import * as searchfield from "./searchfield";
import { checkWords } from "./ui/blocks/formwords";
import type { FileInfo, Press } from "./ui/blocks/host";
import type { Block, FormField, View } from "./ui/blocks/types";
import * as viewer from "./viewer";

/** A view's copy and link presses, through the app's own clipboard and browser. */
export const copyText = (text: string): Promise<void> => api.copyText(text);
export const openURL = (url: string): Promise<void> => api.openURL(url);

/** Why a place's last press did not change it: a call that failed (Try again sends it again), a reply that did not fit, the extension switched off. */
export type PlaceProblem =
  | { kind: "failed"; failure: string; code: string; message: string; retry: Press }
  | { kind: "refused"; error: ApiError; retry: Press }
  | { kind: "misfit" }
  | { kind: "off" };

/** What a place shows: its view, the whole views it drew (a new count drops the forms' values), the error lines, and its problem. */
export interface PlaceShown {
  view: View;
  viewCount: number;
  errors: Readonly<Record<string, string>>;
  problem: PlaceProblem | null;
}

/** The blocks with those a patch names replaced, wherever they are (inside a section or a card too). */
export function patched(blocks: readonly Block[], patch: readonly { id: string; block: Block }[]): Block[] {
  return blocks.map((b) => {
    const p = patch.find((x) => x.id === b.id);
    if (p) return p.block;
    if (b.type === "section" || b.type === "card") return { ...b, blocks: patched(b.blocks, patch) };
    return b;
  });
}

/** The field of a view's forms named "<form>.<field>", in a section or a card too. */
function fieldOf(blocks: readonly Block[], key: string): FormField | undefined {
  for (const b of blocks) {
    const group = b.type === "section" || b.type === "card";
    const found = group
      ? fieldOf(b.blocks, key)
      : b.type === "form"
        ? b.fields.find((f) => `${b.id}.${f.name}` === key)
        : undefined;
    if (found) return found;
  }
  return undefined;
}

/** The error lines of a reply to a press in view: Go's checks in the app's words, the tool's as it wrote them. */
export function errorsOf(reply: ExtensionActReply, view: View): Record<string, string> {
  const out: Record<string, string> = { ...reply.errors };
  for (const [key, code] of Object.entries(reply.checks)) out[key] = checkWords(code, fieldOf(view.blocks, key));
  return out;
}

/** The view after a reply: a whole view, or the blocks patched with the names of their tags the library has. */
function viewAfter(shown: PlaceShown, reply: ExtensionActReply): { view: View; whole: boolean } {
  if (reply.view) return { view: reply.view, whole: true };
  if (reply.patch.length === 0) return { view: shown.view, whole: false };
  const known = [...(shown.view.knownTags ?? []), ...reply.knownTags];
  return { view: { ...shown.view, blocks: patched(shown.view.blocks, reply.patch), knownTags: known }, whole: false };
}

/** What a place shows after a reply to a press; a call the app gave up (cancelled) changes nothing. */
export function shownAfter(shown: PlaceShown, reply: ExtensionActReply, press: Press): PlaceShown {
  if (reply.failure === "cancelled") return shown;
  if (reply.failure !== "") {
    const { failure, code, message } = reply;
    return { ...shown, problem: { kind: "failed", failure, code, message, retry: press } };
  }
  if (reply.misfit !== "") return { ...shown, errors: errorsOf(reply, shown.view), problem: { kind: "misfit" } };
  const { view, whole } = viewAfter(shown, reply);
  return { view, viewCount: shown.viewCount + (whole ? 1 : 0), errors: errorsOf(reply, shown.view), problem: null };
}

/** Whether a refusal says the tool could not be reached: its runtime missing, its start failed, no address. */
export const unreachable = (err: ApiError): boolean =>
  err.reason === "extension_runtime" || err.reason === "extension_start" || err.reason === "extension_no_address";

/** Whether a refusal says the extension, or every extension, is switched off. */
export const isOffRefusal = (err: ApiError): boolean =>
  err.reason === "extension_off" || err.reason === "extensions_off";

/** Whether a refusal says Go no longer keeps the view pressed: the extension's dialogs and places were let go. */
export const isGoneRefusal = (err: ApiError): boolean => err.reason === "extension_dialog_gone";

/** Whether a problem leaves the place unable to send anything more: switched off, or its view no longer kept. */
export const isStopped = (p: PlaceProblem | null | undefined): boolean =>
  p?.kind === "off" || (p?.kind === "refused" && isGoneRefusal(p.error));

/** What a place shows when a press was refused before it left: switched off, or the error to try again. */
export function shownRefused(shown: PlaceShown, error: ApiError, press: Press): PlaceShown {
  return { ...shown, problem: isOffRefusal(error) ? { kind: "off" } : { kind: "refused", error, retry: press } };
}

/** What a press sends: its action and values, and the point of a press on a clickable image. */
export const sent = (
  press: Press,
): { action: string; values: Press["values"]; point?: NonNullable<Press["point"]> } => ({
  action: press.action,
  values: press.values,
  ...(press.point ? { point: press.point } : {}),
});

/** The refs of a table's ref columns. */
function tableRefs(b: Extract<Block, { type: "table" }>): number[] {
  const cols = b.columns.filter((c) => c.kind === "ref").map((c) => c.id);
  return b.rows.flatMap((r) => cols.map((c) => r.cells[c]).filter((v): v is number => typeof v === "number"));
}

/** The files a block names: a files block's, a row's, a table's ref cells, an image's hotspots (for their previews), inside groups too. */
function blockRefs(b: Block): number[] {
  switch (b.type) {
    case "files":
      return [...b.refs];
    case "list":
      return b.items.flatMap((i) => (i.ref === undefined ? [] : [i.ref]));
    case "table":
      return tableRefs(b);
    case "section":
    case "card":
      return b.blocks.flatMap(blockRefs);
    case "form":
      return b.fields.flatMap((f) => (f.kind === "file" && typeof f.value === "number" ? [f.value] : []));
    case "image":
      return (b.hotspots ?? []).flatMap((h) => (h.ref === undefined ? [] : [h.ref]));
    default:
      return [];
  }
}

/** The files a view names, once each. */
export const refsOf = (view: View): number[] => [...new Set(view.blocks.flatMap(blockRefs))];

/** The names and thumbnails of files, read from the library. */
export async function filesOf(ids: readonly number[]): Promise<Map<number, FileInfo>> {
  const out = new Map<number, FileInfo>();
  if (ids.length === 0) return out;
  for (const r of await api.rows([...ids])) {
    out.set(r.id, { name: r.name, ...(r.thumbV ? { src: thumbUrl(r.id, r.thumbV) } : {}) });
  }
  return out;
}

/** What a reply asked to open: a search in the tab shown, or a file in the viewer. */
export function openReplied(search: string, file: number): void {
  if (search !== "") {
    searchfield.typeText(search);
    searchfield.enter();
  } else if (file !== 0) viewer.openInItsFolder(file);
}

/** The toast of a reply: the tool's words "(from <extension>)", what it wrote with Undo, and the first refusal; none when it said and wrote nothing. */
export function toastReplied(reply: ExtensionActReply, extension: string, command: string): void {
  if (reply.toast === "" && reply.written.step === 0 && reply.refused.length === 0) return;
  const { toast, written, refused } = reply;
  say({ kind: "placeReplied", reply: { toast, written, refused }, extension, command });
}

/** Whether a reply wrote to the library or had a write refused: what its toast must still say when the place dropped it. */
export const wrote = (reply: ExtensionActReply): boolean => reply.written.step !== 0 || reply.refused.length > 0;

/** How a place sends a press and is told the reply: the call, and what to do once it took the reply (close it). */
export interface PlaceWays {
  send: (press: Press) => Promise<ExtensionActReply>;
  /** The reply taken: shown already; close, toast and opening are the holder's. Not called for a press the place dropped. */
  replied: (reply: ExtensionActReply) => void;
  /** A press is done, taken or dropped; the place may be busy with others still. */
  settled?: () => void;
  /** A reply the place dropped (shown or cleared since) that wrote or had a write refused: its toast, with Undo, still told. */
  told?: (reply: ExtensionActReply) => void;
  /** Go no longer keeps the view pressed (extension_dialog_gone): the place asks its view again instead of showing the problem. Without it the problem is shown. */
  gone?: () => void;
  /** Whether the view shown is no longer what the place is for (the viewer moved to another file, its view on the way): a press is then not sent, as it would act on the file before. */
  stale?: () => boolean;
  /** The ID Go keeps the place's view by now (a dialog's, a place's shown); "" for none. */
  kept?: () => string;
}

/** One place's view and its presses: what it shows, the presses waiting, a press, Try again. */
export interface Place {
  shown: ReadonlySignal<PlaceShown | null>;
  /** The files the view names, as the library has them; read again after each view or patch. */
  files: ReadonlySignal<ReadonlyMap<number, FileInfo>>;
  busy: ReadonlySignal<ReadonlySet<string>>;
  /** The data of the last reply that handed some to the place's canvases, counted (stage 6). */
  handed: ReadonlySignal<{ count: number; data: unknown } | undefined>;
  show: (view: View) => void;
  press: (press: Press) => void;
  /** A press whose reply is waited for, as a canvas's action is: the reply taken, or null when it was not sent, dropped or refused. */
  act: (press: Press) => Promise<ExtensionActReply | null>;
  retry: () => void;
  clear: () => void;
  /** The ID Go keeps the view by now, "" for none: what the chooser of its folder and file fields names it by (board 205). */
  kept: () => string;
}

/** The place's view as a press finds it when its reply comes: still the one it was pressed on, or another (shown or cleared since). */
interface Turn {
  shown: { value: PlaceShown | null };
  /** Whether the place still shows what the press was pressed on. */
  current: () => boolean;
}

/** Reads the files the view shown names, kept if the place still shows that view when they come. */
function readFilesOf(
  shown: { readonly value: PlaceShown | null },
  files: { value: ReadonlyMap<number, FileInfo> },
): void {
  const now = shown.value;
  if (now)
    void filesOf(refsOf(now.view))
      .then((got) => shown.value === now && (files.value = got))
      .catch(() => undefined);
}

/** A place: its view and its presses, each sent once while it waits; a reply to a view shown or cleared since is dropped. */
export function place(ways: PlaceWays): Place {
  const shown = signal<PlaceShown | null>(null);
  const busy = signal<ReadonlySet<string>>(new Set());
  const files = signal<ReadonlyMap<number, FileInfo>>(new Map());
  const handed = signal<{ count: number; data: unknown } | undefined>(undefined);
  let turn = 0; // bumped by show and clear: a press of an earlier turn is dropped
  const readFiles = (): void => readFilesOf(shown, files);
  const settle = (key: string): void => {
    const next = new Set(busy.value);
    next.delete(key);
    busy.value = next;
  };
  const anew = (): void => {
    turn++;
    busy.value = new Set();
  };
  const act = async (p: Press): Promise<ExtensionActReply | null> => {
    if (busy.value.has(p.key) || shown.value === null || ways.stale?.()) return null;
    busy.value = new Set(busy.value).add(p.key);
    const mine = turn;
    try {
      const reply = await sendPress(ways, { shown, current: () => turn === mine }, p);
      if (reply && reply.data !== null) handed.value = { count: (handed.value?.count ?? 0) + 1, data: reply.data };
      return reply;
    } finally {
      if (turn === mine) {
        settle(p.key);
        readFiles();
      }
      ways.settled?.();
    }
  };
  const press = (p: Press): void => void act(p);
  return {
    shown,
    files,
    busy,
    handed,
    act,
    show: (view) => {
      anew();
      shown.value = { view, viewCount: (shown.value?.viewCount ?? -1) + 1, errors: {}, problem: null };
      readFiles();
    },
    press,
    retry: () => {
      const p = shown.value?.problem;
      if (p && (p.kind === "failed" || p.kind === "refused")) press(p.retry);
    },
    clear: () => {
      anew();
      shown.value = null;
    },
    kept: () => ways.kept?.() ?? "",
  };
}

/** Sends a press and puts its reply into the place, if the place still shows what it was pressed on; the reply taken, or null for one dropped or refused. */
async function sendPress(ways: PlaceWays, at: Turn, press: Press): Promise<ExtensionActReply | null> {
  try {
    const reply = await ways.send(press);
    if (!at.current() || at.shown.value === null) {
      if (wrote(reply)) ways.told?.(reply);
      return null;
    }
    at.shown.value = shownAfter(at.shown.value, reply, press);
    if (reply.failure !== "cancelled") ways.replied(reply);
    return reply;
  } catch (err) {
    if (!at.current() || at.shown.value === null) return null;
    const error = api.toApiError(err);
    if (isGoneRefusal(error) && ways.gone) ways.gone();
    else at.shown.value = shownRefused(at.shown.value, error, press);
    return null;
  }
}
