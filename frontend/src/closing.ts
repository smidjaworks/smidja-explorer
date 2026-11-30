// The app in the tray (design board 33, ADR 0040): the text of the tray's
// menu, which Go shows but the catalogue holds, and the questions Go asks
// before the window goes or the app ends. Go decides when to ask; this
// keeps the question on screen and sends the answer.

import { effect, signal } from "@preact/signals";
import * as api from "./api";
import { formsFor, language, t, type MessageKey } from "./i18n";
import * as tabs from "./tabs";

/** A question Go asked: the first close, or quitting while a copy or move runs. */
export type Question = "close" | "quit";

/** The question on screen, or null. */
export const asking = signal<Question | null>(null);

/** Does what Go asks: a question, or the queue for "Show what failed". */
export function take(kind: string): void {
  if (kind === api.ASK_CLOSE) asking.value = "close";
  else if (kind === api.ASK_QUIT) asking.value = "quit";
  else if (kind === api.SHOW_QUEUE) tabs.openQueue();
}

/** Listens to what Go asks. Call it before Boot, which hands over what was asked before. */
export function listen(): () => void {
  return api.onAppRequest(take);
}

/** The tray's state lines by Go's code (api.Tray*), each with its catalogue key. */
const lines: Readonly<Record<string, MessageKey>> = {
  idle: "tray.line.idle",
  thumbnails: "tray.line.thumbnails",
  paused: "tray.line.paused",
  "held.game": "tray.line.held.game",
  "held.battery": "tray.line.held.battery",
  failed: "tray.line.failed",
  "stopped.disk_full": "tray.line.stopped.disk_full",
  "stopped.write_failed": "tray.line.stopped.write_failed",
  "stopped.worker": "tray.line.stopped.worker",
  "stopped.library_damaged": "tray.line.stopped.library_damaged",
};

/** The text of the tray icon and its menu in the active language; Go fills in the counts. */
export function trayText(): api.TrayText {
  return {
    locale: language.value,
    title: t("tray.title"),
    open: t("tray.open"),
    showFailed: t("tray.showFailed"),
    pause: t("tray.pause"),
    resume: t("tray.resume"),
    quit: t("tray.quit"),
    lines: Object.fromEntries(Object.entries(lines).map(([code, key]) => [code, { ...formsFor(key) }])),
  };
}

/** Once Boot has answered: what Go asked before, and the tray's text, sent again when the language changes. */
export function booted(boot: api.BootInfo | null): void {
  (boot?.requests ?? []).forEach(take);
  effect(() => {
    void api.setTray(trayText()).catch(() => undefined); // the tray keeps the text of the last start
  });
}

/** Keeps the app running in the tray; the window goes. */
export async function keepRunning(dontAsk: boolean): Promise<void> {
  asking.value = null;
  await api.answerClose(true, dontAsk).catch(() => undefined);
}

/** Quits instead, and makes quitting what closing does. */
export async function quitInstead(dontAsk: boolean): Promise<void> {
  asking.value = null;
  await api.answerClose(false, dontAsk).catch(() => undefined);
}

/** Ctrl+Q: ends the app as Quit in the tray's menu does; Go asks first while a copy or move runs. */
export async function quit(): Promise<void> {
  await api.quit().catch(() => undefined);
}

/** The answer Quit to quitting while a copy or move runs. */
export async function quitNow(): Promise<void> {
  asking.value = null;
  await api.quitNow().catch(() => undefined);
}

/** The answer Keep running to quitting while a copy or move runs. */
export function keepCopying(): void {
  asking.value = null;
}
