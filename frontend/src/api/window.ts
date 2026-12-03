// The UI's calls to Go: the window; the tray, closing and quitting (ADR 0040).
// Only the files of this folder talk to Go (ADR 0019).

import { Window } from "@wailsio/runtime";
import { AppRequest as AppRequestEvent } from "../../bindings/events";
import type { TrayText } from "../../bindings/reflib/internal/api/models";
import * as AppService from "../../bindings/reflib/internal/app/appservice";
import * as SettingsService from "../../bindings/reflib/internal/app/settingsservice";
import { on } from "./internal";

export const minimiseWindow = (): Promise<void> => Window.Minimise();
export const toggleMaximiseWindow = (): Promise<void> => Window.ToggleMaximise();
export const closeWindow = (): Promise<void> => Window.Close();
/** The window over the whole screen, taskbar too, for the viewer's full screen (ADR 0042). */
export const fullScreen = (): Promise<void> => Window.Fullscreen();
export const leaveFullScreen = (): Promise<void> => Window.UnFullscreen();

/** What Go asks of the UI (api.AskClose, AskQuit, ShowQueue, ShowAssistants). */
export const ASK_CLOSE = "ask_close";
export const ASK_QUIT = "ask_quit";
export const SHOW_QUEUE = "show_queue";
export const SHOW_ASSISTANTS = "show_assistants";
/** What closing the window does (Settings.closeAction). */
export const CLOSE_TO_TRAY = "tray";
export const CLOSE_QUITS = "quit";

/** Hands Go the text of the tray icon and its menu, from the catalogue. */
export const setTray = (text: TrayText): Promise<void> => AppService.SetTray(text);
/** Answers the first close: keep running in the tray, or quit; with dontAsk it is not asked again. */
export const answerClose = (keep: boolean, dontAsk: boolean): Promise<void> => AppService.AnswerClose(keep, dontAsk);
/** Ends the app as Quit in the tray's menu does: Go asks first while a copy or move runs. */
export const quit = (): Promise<void> => AppService.Quit();
/** Ends the app without asking. */
export const quitNow = (): Promise<void> => AppService.QuitNow();
/** The queue was opened: the tray stops asking for attention for the files failed so far. */
export const queueSeen = (): Promise<void> => AppService.QueueSeen();
/** Has the app start with Windows, in the tray, or not. */
export const setStartWithWindows = (on: boolean): Promise<void> => SettingsService.SetStartWithWindows(on);
/** Calls back with what Go asks of the UI. Returns the function that stops it. */
export const onAppRequest = (fn: (kind: string) => void): (() => void) => on(AppRequestEvent, (r) => fn(r.kind));
