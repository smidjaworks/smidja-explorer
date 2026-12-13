// The bridge of an extension's own component, as a place hands it to its
// canvases (stage 6; board 199): each ask goes to Go, which checks it
// against the extension's permissions at the moment of the call and logs
// it; here the answers are made what the component is told, and the app's
// own doings are done: a write's toast with Undo, the toast of a call
// refused (at most one a minute per extension), the component's own toast
// with the extension named, a file opened in the viewer once Go said it may
// be. The same for the viewer's part, a tool tab and the dialog.

import * as api from "./api";
import type { ExtensionBridgeReply } from "./api";
import type { Place } from "./extensionplace";
import { themeNow } from "./extensionshown";
import { say } from "./notice";
import * as settings from "./settings";
import { pressKey, type CanvasAnswer, type CanvasHost } from "./ui/blocks/host";
import * as viewer from "./viewer";

/** Which place's canvases: the view's ID in Go now, the extension and the names its toasts say, the place and its file. */
export interface CanvasOf {
  /** The view's ID as Go keeps it now; "" when it keeps none. */
  shown: () => string;
  /** The extension's ID, and its name and the place's title as the owner reads them. */
  extension: string;
  name: string;
  title: string;
  place: Place;
  /** The viewer's file the place is of; 0 for another place. */
  item: number;
  /** Runs before the viewer opens a file: the dialog closes. */
  leave?: () => void;
}

/** A refused call is said at most once in this long per extension (board 199). */
export const DENIED_EVERY_MS = 60_000;

const deniedAt = new Map<string, number>();

/** Says a call was refused for a permission, unless the same extension was told so within the last minute; whether it was said. */
export function tellDenied(id: string, name: string, permission: string, now: number = Date.now()): boolean {
  const last = deniedAt.get(id);
  if (last !== undefined && now - last < DENIED_EVERY_MS) return false;
  deniedAt.set(id, now);
  say({ kind: "canvasDenied", id, name, permission });
  return true;
}

/** Forgets when each extension was last told of a refusal; for the tests. */
export function resetDenied(): void {
  deniedAt.clear();
}

/** The operations whose value is a picture, handed to the component as a Blob. */
const PICTURES: readonly string[] = ["file.thumbnail", "file.preview"];

/** What a component is told of Go's reply: its value, or the code; a refusal for a permission and a write are said in the app's words. */
function answerOf(of: CanvasOf, op: string, r: ExtensionBridgeReply): CanvasAnswer {
  if (r.error === "denied" && r.permission !== "") tellDenied(of.extension, of.name, r.permission);
  else if (r.written.step !== 0 || r.refused.length > 0) {
    const { written, refused } = r;
    say({ kind: "placeReplied", reply: { toast: "", written, refused }, extension: of.name, command: of.title });
  }
  if (r.error !== "") return { error: r.error };
  if (!PICTURES.includes(op)) return { value: r.value };
  const blob = api.pictureBlob(r.value);
  return blob ? { value: blob } : { error: "failed" };
}

/** An ask sent to Go for the view kept now; with none kept, or refused before the call (the place gone, the extension off), the component is told so by a code. */
async function asked(of: CanvasOf, send: (shown: string) => Promise<CanvasAnswer>): Promise<CanvasAnswer> {
  const shown = of.shown();
  if (shown === "") return { error: "cancelled" };
  try {
    return await send(shown);
  } catch {
    return { error: "failed" };
  }
}

/** An action of the place, as a button's press: its reply applies there, and its data is the component's answer. */
async function acted(of: CanvasOf, id: string, values: Readonly<Record<string, unknown>>): Promise<CanvasAnswer> {
  const reply = await of.place.act({ action: id, values, key: pressKey(id, "canvas") });
  if (!reply || reply.failure === "cancelled") return { error: "cancelled" };
  if (reply.failure !== "" || reply.misfit !== "") return { error: "failed" };
  return { value: reply.data };
}

/** Opens a file in the viewer once Go said the component may: one the app shows, inside the extension's folders. */
function opened(of: CanvasOf, ref: number): void {
  const shown = of.shown();
  if (shown === "") return;
  api
    .extensionCanvasOpens(shown, ref)
    .then((may) => {
      if (!may || of.shown() !== shown) return;
      of.leave?.();
      viewer.openInItsFolder(ref);
    })
    .catch(() => undefined);
}

/** The theme shown; read from the settings too, so a place is drawn again when the owner changes it. */
function themeShown(): "light" | "dark" {
  settings.theme();
  return themeNow();
}

/** What a place hands the canvases of its view. */
export function canvasHost(of: CanvasOf): CanvasHost {
  return {
    from: of.name,
    theme: themeShown(),
    item: of.item,
    handed: of.place.handed.value,
    call: (op, args) => asked(of, async (shown) => answerOf(of, op, await api.extensionBridge(shown, op, args))),
    tool: (component, name, payload) =>
      asked(of, async (shown) => answerOf(of, "", await api.extensionCanvasCall(shown, component, name, payload))),
    action: (id, values) => acted(of, id, values),
    open: (ref) => opened(of, ref),
    toast: (text) => say({ kind: "canvasSaid", text, extension: of.name }),
    overgrown: (height) => {
      const shown = of.shown();
      if (shown !== "") api.extensionCanvasGrew(shown, height).catch(() => undefined);
    },
  };
}
