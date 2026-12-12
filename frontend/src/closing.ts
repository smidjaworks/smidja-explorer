// The app in the tray (design board 33, ADR 0040): the text of the tray's
// menu, which Go shows but the catalogue holds, and the questions Go asks
// before the window goes or the app ends. Go decides when to ask; this
// keeps the question on screen and sends the answer. It also tells Go while
// a text is not saved (unsaved.ts): every way out of the app then asks, with
// the question the tab asks.

import { effect, signal } from "@preact/signals";
import * as api from "./api";
import { openAssistants } from "./assistants";
import { heldText, stoppedText } from "./holds";
import { formsFor, language, t, type MessageKey } from "./i18n";
import * as tabs from "./tabs";
import { anyUnsaved, leaveAll } from "./unsaved";

/** A question Go asked: the first close, or quitting while a copy or move runs. */
export type Question = "close" | "quit";

/** The question on screen, or null. */
export const asking = signal<Question | null>(null);

/** Does what Go asks: a question, or the queue for "Show what failed". */
export function take(kind: string): void {
  if (kind === api.ASK_CLOSE) asking.value = "close";
  else if (kind === api.ASK_QUIT) asking.value = "quit";
  else if (kind === api.ASK_UNSAVED) leaveAll(() => void api.leaveNow().catch(() => undefined));
  else if (kind === api.SHOW_QUEUE) tabs.openQueue();
  else if (kind === api.SHOW_ASSISTANTS) openAssistants();
}

let told: Promise<void> = Promise.resolve();

/** Tells Go as a text stops or starts being saved, one call after the other so the last one holds. */
function tellUnsaved(): void {
  let before = false;
  effect(() => {
    const now = anyUnsaved();
    if (now === before) return;
    before = now;
    told = told.then(() => api.setUnsaved(now)).catch(() => undefined);
  });
}

/** Listens to what Go asks. Call it before Boot, which hands over what was asked before. */
export function listen(): () => void {
  return api.onAppRequest(take);
}

/** A tray line with a count Go fills in: the plural forms of its key. */
const counted = (key: MessageKey): Readonly<Record<string, string>> => ({ ...formsFor(key) });

/** A tray line without a count: its sentence, under "other" alone. */
const plain = (text: string): Readonly<Record<string, string>> => ({ other: text });

/** The tray's state lines by Go's code (api.Tray*): the holds and stops in the words the pill uses (holds.ts). */
const lines = (): Record<string, Readonly<Record<string, string>>> => ({
  idle: counted("tray.line.idle"),
  thumbnails: counted("tray.line.thumbnails"),
  paused: plain(heldText("user_pause")),
  "held.game": plain(heldText("game")),
  "held.battery": plain(heldText("battery")),
  failed: counted("tray.line.failed"),
  "stopped.disk_full": plain(stoppedText("disk_full")),
  "stopped.write_failed": plain(stoppedText("write_failed")),
  "stopped.worker": plain(stoppedText("worker")),
  "stopped.library_damaged": plain(stoppedText("library_damaged")),
});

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
    lines: lines(),
    assistantsOn: t("tray.assistants.on"),
    assistantsConnected: t("tray.assistants.connected", { client: "{client}" }),
  };
}

/** Once Boot has answered: what Go asked before, and the tray's text, sent again when the language changes. */
export function booted(boot: api.BootInfo | null): void {
  (boot?.requests ?? []).forEach(take);
  effect(() => {
    void api.setTray(trayText()).catch(() => undefined); // the tray keeps the text of the last start
  });
  tellUnsaved();
}

/** Keeps the app running in the tray; the window goes. */
export async function keepRunning(dontAsk: boolean): Promise<void> {
  asking.value = null;
  await api.answerClose(true, dontAsk).catch(() => undefined);
}

/** Quits instead: this once, or, with Don't ask again, every close from then on. */
export async function quitInstead(dontAsk: boolean): Promise<void> {
  asking.value = null;
  await api.answerClose(false, dontAsk).catch(() => undefined);
}

/** Ctrl+Q: ends the app as Quit in the tray's menu does; Go asks first for a text not saved and while a copy or move runs. */
export async function quit(): Promise<void> {
  await told;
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
