// The UI's calls to Go: the bridge of an extension's own component (stage
// 6, board 199): one of the bridge's operations, the component's call of
// its own tool, whether it may open a file, and that it grew past its
// place. Go checks each against the extension's permissions at the moment
// of the call and logs it; a picture comes back as base64 and is made a
// Blob here, as the bridge hands it to the component.
// Only the files of this folder talk to Go (ADR 0019).

import type { ExtensionBridgeReply as ReplyDTO } from "../../bindings/reflib/internal/api/models";
import * as ExtensionService from "../../bindings/reflib/internal/app/feature/extensions/extensionservice";
import type { ExtensionRan } from "./extensioncommands";

/** How a bridge call ended: its value, or one of the bridge's codes with the permission a denied call lacks; what a write wrote and what was refused, as an action's reply says it. */
export interface ExtensionBridgeReply {
  value: unknown;
  error: string;
  permission: string;
  written: ExtensionRan["written"];
  refused: ExtensionRan["refused"];
}

const isObject = (v: unknown): v is Readonly<Record<string, unknown>> => typeof v === "object" && v !== null;

/** The picture types a component is handed; any other is not made a Blob. */
const PICTURES: readonly string[] = ["image/webp", "image/jpeg", "image/png"];

/** A picture Go sent as {"mime", "data"} in base64, as a Blob; null for anything else. */
export function pictureBlob(value: unknown): Blob | null {
  if (!isObject(value)) return null;
  const { mime, data } = value;
  if (typeof mime !== "string" || typeof data !== "string" || !PICTURES.includes(mime)) return null;
  try {
    const bytes = Uint8Array.from(atob(data), (ch) => ch.charCodeAt(0));
    return new Blob([bytes], { type: mime });
  } catch {
    return null;
  }
}

const replyOf = (r: ReplyDTO): ExtensionBridgeReply => {
  const value: unknown = r.value;
  return {
    value: value ?? null,
    error: r.error,
    permission: r.permission,
    written: { ...r.written, made: r.written.made ?? [] },
    refused: (r.refused ?? []).map((x) => ({ ...x, names: x.names ?? [] })),
  };
};

/** One of the bridge's operations for the place's view; a refusal before the call (the place gone, the extension off) is the error. */
export const extensionBridge = async (
  shown: string,
  op: string,
  args: Readonly<Record<string, unknown>>,
): Promise<ExtensionBridgeReply> => replyOf(await ExtensionService.Bridge({ shown, op, args: { ...args } }));

/** A component's call of its own tool (canvas.call); Go gives it up when the place closes. */
export const extensionCanvasCall = async (
  shown: string,
  component: string,
  name: string,
  payload: unknown,
): Promise<ExtensionBridgeReply> => replyOf(await ExtensionService.CanvasCall({ shown, component, name, payload }));

/** Whether a component of the place's view may open the file in the viewer. */
export const extensionCanvasOpens = (shown: string, ref: number): Promise<boolean> =>
  ExtensionService.CanvasOpens(shown, ref);

/** Tells Go a component asked for more height than its place gives; logged once for the view. */
export const extensionCanvasGrew = (shown: string, height: number): Promise<void> =>
  ExtensionService.CanvasGrew(shown, height);
