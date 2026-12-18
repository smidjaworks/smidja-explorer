// The UI's calls to Go: the window; the tray, closing and quitting (ADR 0040).
// Only the files of this folder talk to Go (ADR 0019).

import { Window } from "@wailsio/runtime";
import {
  AppRequest as AppRequestEvent,
  WindowFiledrag as FileDragEvent,
  WindowWebpicture as WebPictureEvent,
} from "../../bindings/events";
import type {
  FileDrag,
  TrayText,
  WebPictureDrop as WebPictureDropDTO,
} from "../../bindings/reflib/internal/api/models";
import * as AppService from "../../bindings/reflib/internal/app/appservice";
import * as SettingsService from "../../bindings/reflib/internal/app/settingsservice";
import { on } from "./internal";

export const minimiseWindow = (): Promise<void> => Window.Minimise();
export const toggleMaximiseWindow = (): Promise<void> => Window.ToggleMaximise();
export const closeWindow = (): Promise<void> => Window.Close();
/** Whether the window is maximised, so its maximise button reads Restore. */
export const isWindowMaximised = (): Promise<boolean> => Window.IsMaximised();
/** The window over the whole screen, taskbar too, for the viewer's full screen (ADR 0042). */
export const fullScreen = (): Promise<void> => Window.Fullscreen();
export const leaveFullScreen = (): Promise<void> => Window.UnFullscreen();

/** What Go asks of the UI (api.AskClose, AskQuit, AskUnsaved, ShowQueue, ShowAssistants). */
export const ASK_CLOSE = "ask_close";
export const ASK_QUIT = "ask_quit";
export const ASK_UNSAVED = "ask_unsaved";
export const SHOW_QUEUE = "show_queue";
export const SHOW_ASSISTANTS = "show_assistants";
/** What closing the window does (Settings.closeAction). */
export const CLOSE_TO_TRAY = "tray";
export const CLOSE_QUITS = "quit";

/** Hands Go the text of the tray icon and its menu, from the catalogue. */
export const setTray = (text: TrayText): Promise<void> => AppService.SetTray(text);
/** Answers the first close: keep running in the tray, or quit; with dontAsk it is not asked again. */
export const answerClose = (keep: boolean, dontAsk: boolean): Promise<void> => AppService.AnswerClose(keep, dontAsk);
/** Tells Go whether a text is typed and not saved: every way out of the app then asks first. */
export const setUnsaved = (unsaved: boolean): Promise<void> => AppService.SetUnsaved(unsaved);
/** The text was saved or let go: the quit or restart that asked goes on. */
export const leaveNow = (): Promise<void> => AppService.LeaveNow();
/** Ends the app as Quit in the tray's menu does: Go asks first for a text not saved and while a copy or move runs. */
export const quit = (): Promise<void> => AppService.Quit();
/** Ends the app without asking. */
export const quitNow = (): Promise<void> => AppService.QuitNow();
/** The queue was opened: the tray stops asking for attention for the files failed so far. */
export const queueSeen = (): Promise<void> => AppService.QueueSeen();
/** Has the app start with Windows, in the tray, or not. */
export const setStartWithWindows = (on: boolean): Promise<void> => SettingsService.SetStartWithWindows(on);
/** Calls back with what Go asks of the UI. Returns the function that stops it. */
export const onAppRequest = (fn: (kind: string) => void): (() => void) => on(AppRequestEvent, (r) => fn(r.kind));

// ---- files dragged in from Explorer (board 23, board 72) ----

/** One step of a drag of files from Explorer over the window: where the pointer is, in the window's pixels, the keys, and on entering and dropping the paths, with their types on entering. */
export interface FileDragStep extends Omit<FileDrag, "paths" | "types" | "files" | "web" | "extension" | "unsearched"> {
  paths: string[];
  types: string[];
  /** On entering: the library's files among the paths, by ID (board 104). */
  files: number[];
  /** A picture from a web browser, without a path (board 136): paths holds the name it would be saved under. */
  web?: boolean;
  /** On entering: the way Add takes what is dragged when it is one extension, "file" or "folder" (board 189, 3); else empty. */
  extension?: string;
  /** On entering: an image dragged is outside the library and of a format not searched with (ADR 0056). */
  unsearched?: boolean;
}
/** The steps of a drag from Explorer (FileDrag.phase). */
export const DRAG_ENTER = "enter";
export const DRAG_OVER = "over";
export const DRAG_LEAVE = "leave";
export const DRAG_DROP = "drop";
/** Calls back with each step of a drag of files from Explorer over the window, which Go takes for the web view (ADR 0022). */
export const onFileDrag = (fn: (d: FileDragStep) => void): (() => void) =>
  on(FileDragEvent, (d) => fn({ ...d, paths: d.paths ?? [], types: d.types ?? [], files: d.files ?? [] }));
/** A picture dragged from a web browser not saved, and why (board 136). */
export interface WebPictureDrop extends Omit<WebPictureDropDTO, "values"> {
  values: Readonly<Record<string, string | undefined>>;
}
/** Calls back when a picture dragged from a web browser was not saved (board 136), with why. */
export const onWebPicture = (fn: (d: WebPictureDrop) => void): (() => void) =>
  on(WebPictureEvent, (d) => fn({ reason: d.reason, values: d.values ?? {} }));
/** Tells Go whether the place under the pointer takes the files dragged: where it does not, Explorer shows "no drop". */
export const fileDragTaken = (taken: boolean): Promise<void> => AppService.FileDragTaken(taken);

/** A function of the Wails runtime's own, on window._wails, called with it as this; undefined when it has none. */
function runtimeCall(name: string): ((...args: unknown[]) => void) | undefined {
  const runtime: unknown = Reflect.get(window, "_wails");
  if (typeof runtime !== "object" || runtime === null) return undefined;
  const fn: unknown = Reflect.get(runtime, name);
  if (typeof fn !== "function") return undefined;
  return (...args: unknown[]): void => {
    Reflect.apply(fn, runtime, args);
  };
}

/**
 * Hands the files dropped at (x, y), in CSS pixels, to Wails: it names the drop target there and reports the drop to
 * Go as one it saw. The point goes in whole pixels: Wails' Go side reads it into ints, and a point between pixels (the
 * window's pixels over a scaled screen's ratio) fails to decode there, losing the drop without a word.
 */
export function dropFilesAt(paths: readonly string[], x: number, y: number): void {
  runtimeCall("handlePlatformFileDrop")?.([...paths], Math.round(x), Math.round(y));
}

/** The drag left the window: Wails takes its mark off the drop target. */
export function endFileDrag(): void {
  runtimeCall("handleDragLeave")?.();
}
