// The toast: what just happened, for a few seconds, in the one ToastHost at
// the bottom of the window, leaving by itself after 6 s, 10 s with a button;
// a failure stays until closed. A step of undo says what it did and offers Undo;
// an undo offers Redo; an undo that went in part, or not at all, leads to the
// history (board 42). It lies over every tab, so its button works over the
// tools too. A failure has the danger bar; the close button takes it away.
//
// What each kind of notice says and offers is noticetext.ts, as data. Here
// the sentences are written in the reader's language, a button's id is
// turned into what it does, and the toast is drawn.

import type { JSX } from "preact";
import * as about from "../about";
import * as compare from "../compare";
import { hintPartsOf, titleWith } from "../commandtext";
import * as ex from "../exchange";
import * as extensions from "../extensions";
import * as fi from "../folderimport";
import { formatDate, formatPercent, formatTime, inside, t, textFor } from "../i18n";
import * as jobs from "../jobs";
import * as limits from "../limits";
import { dismiss, notice, noticeKey, type Notice as Told } from "../notice";
import {
  isBulkStep,
  isFailure,
  offersOf,
  sentenceOf,
  type Act,
  type PlainAct,
  type Said,
  type Sentence,
  type Written,
} from "../noticetext";
import * as nsfw from "../nsfw";
import * as hiding from "../nsfwhiding";
import * as outside from "../outside";
import * as s from "../state";
import * as suggesting from "../suggesting";
import * as tagDisplay from "../tagdisplay";
import { openFileLog, openHistory, openModels, openQueue, openSequences, openSettingsAt } from "../tabs";
import { Toast, type UiAction } from "../ui";
import * as tm from "../tagmanager";
import * as undo from "../undo";
import * as updates from "../updates";
import { permissionLabel } from "./extensionText";
import { openExtensionPage, openExtensionUpdates } from "./openExtension";
import { partlyText, refusedText, stepText } from "./stepText";

/** How a number of a sentence is written: a date, a time of day, a share. */
const formats = { date: formatDate, time: formatTime, percent: formatPercent } as const;

/** A value of a sentence, written: a date, a time of day, a share, a permission by its name, or another sentence. */
function valueText(value: string | number | Written): string | number {
  if (typeof value !== "object") return value;
  if (value.write === "permission") return permissionLabel(value.name);
  if (value.write !== "sentence") return formats[value.write](value.value);
  return value.inside ? inside(written(value.said)) : written(value.said);
}

/** A sentence of the catalogue in the reader's language, its values written first. */
function sentenceText({ key, values }: Sentence): string {
  const texts = Object.fromEntries(Object.entries(values).map(([name, value]) => [name, valueText(value)]));
  return textFor(key, texts) ?? key;
}

/** What a toast says, in the reader's language. */
export function written(said: Said): string {
  if ("key" in said) return sentenceText(said);
  if (said.text === "step") return stepText(said.step);
  if (said.text === "partly") return partlyText(said.step, said.done, said.left);
  return refusedText(said.step, said.reason);
}

/** What the buttons that need nothing from the notice do. */
const plain: Readonly<Record<PlainAct, () => void>> = {
  undo: () => void undo.undo(),
  redo: () => void undo.redo(),
  showImport: fi.showLast,
  showImportTagged: () => void fi.showTagged(),
  compareAgain: compare.openAgain,
  revealExport: ex.reveal,
  stopRunNow: () => void jobs.stopRunNow(),
  openQueue,
  openHistory,
  openModels,
  showCheckFailures: suggesting.showFailures,
  whatsNew: () => updates.open("notes"),
  openLogFolder: () => void about.openLogFolder(),
  openSequences,
  openPeople: () => tm.openKind("person"),
  switchOffExtensions: () => void extensions.fromToast.switchAll(false),
  keepExtensionsOn: () => void extensions.fromToast.keepOn(),
  openExtensionUpdates,
  showNsfw: hiding.show,
};

/** Does what a button of a toast does. */
export function run(act: Act): void {
  switch (act.id) {
    case "openFolder":
      return void s.openDir(act.dir);
    case "openFileLog":
      return openFileLog(act.step);
    case "undoImport":
      return void ex.undoImport(act.step);
    case "showMetaFailures":
      return ex.showMetaFailures(act.result);
    case "showSaved":
      return outside.showSaved(act.folder, act.dir);
    case "openSettings":
      return openSettingsAt(act.section);
    case "showSuggested":
      return suggesting.showSuggested(act.checked);
    case "switchOnExtension":
      return void extensions.fromToast.switchOne(act.extension, true);
    case "openExtension":
      return openExtensionPage(act.extension);
    case "nsfwOff":
      return void nsfw.setDirs([{ id: act.dir, name: act.name }], false);
    case "putBackDefaults":
      return void (act.what === "limits" ? limits.putBack() : tagDisplay.putBack());
    default:
      return plain[act.id]();
  }
}

/** What the toast says. */
export const sentence = (told: Told): string => written(sentenceOf(told));

/** A button of a toast with its label written and what it does; Undo also shows its key, Ctrl+Z, in the button and its tooltip (board 184). */
function actionOf(label: string, act: Act): UiAction {
  const action: UiAction = { label, onClick: () => run(act) };
  if (act.id !== "undo") return action;
  return { ...action, keys: hintPartsOf("tabs", "edit.undo"), title: titleWith(label, "tabs", "edit.undo") };
}

/** The buttons a toast has, each with its label written and what it does. */
export const actionsOf = (told: Told): readonly UiAction[] =>
  offersOf(told).map(({ label, act }) => actionOf(written(label), act));

/** The toast for the last thing done, or nothing. It goes in the one ToastHost. */
export function Notice(): JSX.Element | null {
  const now = notice.value;
  if (!now) return null;
  return (
    <Toast
      key={noticeKey()}
      actions={actionsOf(now)}
      {...(isFailure(now) ? { tone: "danger" as const } : {})}
      onClose={dismiss}
      onTimeout={dismiss}
      closeLabel={t("toast.close")}
      long={isBulkStep(now)}
    >
      {sentence(now)}
    </Toast>
  );
}
