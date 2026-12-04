// The toast: what just happened, for a few seconds, in the one ToastHost at
// the bottom of the window, leaving by itself after 6 s, 10 s with a button;
// a failure stays until closed. A step of undo says what it did and offers Undo;
// an undo offers Redo; an undo that went in part, or not at all, leads to the
// history (board 42). It lies over every tab, so its button works over the
// tools too. A failure has the danger bar; the close button takes it away.

import type { JSX } from "preact";
import type { MetadataResult } from "../api";
import * as ex from "../exchange";
import * as fi from "../folderimport";
import { formatDate, formatPercent, formatTime, inside, t } from "../i18n";
import * as jobs from "../jobs";
import * as outside from "../outside";
import { dismiss, notice, noticeKey, type CopiedUp, type Counted, type Notice as Told } from "../notice";
import * as s from "../state";
import * as suggesting from "../suggesting";
import { openFileLog, openHistory, openModels, openQueue, openSequences, openSettingsAt } from "../tabs";
import { Toast, type UiAction } from "../ui";
import * as undo from "../undo";
import * as updates from "../updates";
import * as about from "../about";
import { partlyText, refusedText, stepText } from "./stepText";
import { offText } from "./similarText";

const sentences = {
  copied: "toast.pathsCopied",
  deleted: "toast.deleted",
  skipped: "toast.skipped",
  removed: "toast.missingRemoved",
  back: "toast.missingBack",
  duplicates: "toast.duplicates",
  describing: "toast.describing",
  notThere: "toast.notThere",
  retried: "toast.retried",
} as const satisfies Record<Counted["kind"], string>;

/** A test of whether a toast is of one of these kinds. */
const kindIn =
  <K extends Told["kind"]>(kinds: readonly K[]) =>
  (told: Told): told is Extract<Told, { kind: K }> =>
    kinds.some((k) => k === told.kind);

/** The toasts of undo (board 42) and of adding to a collection (board 41). */
const UNDO = ["step", "added", "undone", "redone", "partly", "refused"] as const;
type UndoTold = Extract<Told, { kind: (typeof UNDO)[number] }>;
const isUndo = kindIn(UNDO);

/** The toasts of work on files: tags confirmed or rejected, copies and moves, imports and exports. */
const FILE_WORK = [
  "confirmedTag",
  "rejectedTag",
  "copiedTo",
  "movedTo",
  "copiedUp",
  "imported",
  "exported",
  "exportImported",
  "importUndone",
  "metadataWritten",
] as const;
type FileWork = Extract<Told, { kind: (typeof FILE_WORK)[number] }>;
const isFileWork = kindIn(FILE_WORK);

/** The toasts of a count alone. */
const isCounted = kindIn([
  "copied",
  "deleted",
  "skipped",
  "removed",
  "back",
  "duplicates",
  "describing",
  "notThere",
  "retried",
] as const);

/** The toasts of what was put on the clipboard or saved, and of a picture not searched with. */
const CLIP = ["imageSearch", "imageSaved", "colourCopied", "descriptionCopied", "addressesCopied"] as const;
type ClipTold = Extract<Told, { kind: (typeof CLIP)[number] }>;
const isClip = kindIn(CLIP);

/** The toasts of the data folder and the models folder. */
const DATA = ["dataMoved", "dataNotMoved", "restored", "restoreDropped", "thumbsRemade", "modelsMoved"] as const;
type DataTold = Extract<Told, { kind: (typeof DATA)[number] }>;
const isData = kindIn(DATA);

/** Every other toast. */
/** The toasts after "Suggest tags" and the checks (board 91). */
const SUGGEST = ["suggested", "checked"] as const;
type SuggestTold = Extract<Told, { kind: (typeof SUGGEST)[number] }>;
const isSuggest = kindIn(SUGGEST);

type OtherTold = Exclude<Told, UndoTold | FileWork | Counted | ClipTold | DataTold | SuggestTold | UpdateTold>;

/** What a toast of undo says: a step made, undone, done again, undone in part, or refused. */
function undoSentence(told: UndoTold): string {
  if (told.kind === "step") return stepText(told.step);
  if (told.kind === "undone") return t("toast.undone", { step: inside(stepText(told.step)) });
  if (told.kind === "redone") return t("toast.redone", { step: inside(stepText(told.step)) });
  if (told.kind === "partly") return partlyText(told.step, told.done, told.left);
  if (told.kind === "refused") return refusedText(told.step, told.reason);
  if (told.favourites) return t("toast.favourited", { count: told.added });
  if (told.already === 0) return t("toast.added", { count: told.added, name: told.name });
  return t("toast.addedAlready", {
    added: t("toast.files", { count: told.added }),
    name: told.name,
    count: told.already,
  });
}

/** What the toast says of a photo rule set (board 48): the rule, where, and the files it made due or took JoyTag's tags off. */
function photoRuleSentence(told: Extract<Told, { kind: "photoRule" }>): string {
  const where = told.folders > 1 ? t("photo.toast.folders", { count: told.folders }) : told.name;
  if (told.mode === "never") return t("photo.toast.never", { where, count: told.dropped });
  if (told.mode === "always") return t("photo.toast.always", { where, count: told.due });
  return t("photo.toast.found", { where });
}

/** "Tighter: alike from 88 %. 1,120 groups, 48,310 files" (board 11). */
function lookalikesText(told: Extract<Told, { kind: "lookalikes" }>): string {
  const groups = t("lookalikes.toast.groups", { count: told.groups });
  const files = t("lookalikes.toast.files", { count: told.files });
  const values = { alike: formatPercent(told.tau), groups, files };
  return t(told.tighter ? "lookalikes.toast.tighter" : "lookalikes.toast.looser", values);
}

/** Why an outside image was not searched with (board 72). */
const refusalKeys = {
  noCard: "similar.off.noCard",
  noModel: "outside.noModel",
  notImage: "outside.notImage",
  tooMany: "outside.tooMany",
} as const satisfies Record<Extract<Told, { kind: "imageSearch" }>["refusal"], string>;

/** What the toast says after "Suggest tags" and when the checks ran out (board 91). */
function suggestSentence(told: SuggestTold): string {
  if (told.kind === "suggested") return t(`toast.suggested.${told.end}`, { count: told.count, checks: told.checks });
  if (told.failed === 0) return t("toast.checked", { count: told.count });
  return t("toast.checkedFailed", { checked: t("toast.checkedPictures", { count: told.count }), count: told.failed });
}

/** The buttons after "Suggest tags" and the checks: Show them; Models without a description model; Show failures when some could not be read. */
function suggestActions(told: SuggestTold): UiAction[] {
  const checked = told.kind === "checked";
  const show = { label: t("toast.showThem"), onClick: () => suggesting.showSuggested(checked) };
  if (told.kind === "suggested" && told.end === "noModel")
    return [show, { label: t("toast.models"), onClick: openModels }];
  if (checked && told.failed > 0) return [show, { label: t("toast.showFailures"), onClick: suggesting.showFailures }];
  return [show];
}

/** What a toast of work on files says. */
function fileSentence(told: FileWork): string {
  if (told.kind === "confirmedTag" || told.kind === "rejectedTag") {
    const key = told.kind === "confirmedTag" ? "toast.confirmedTag" : "toast.rejectedTag";
    return t(key, { name: told.name, count: told.count });
  }
  if (told.kind === "copiedTo" || told.kind === "movedTo") {
    return t(told.kind === "copiedTo" ? "toast.copiedTo" : "toast.movedTo", { count: told.count, dest: told.dest });
  }
  if (told.kind === "copiedUp") return copiedUpText(told);
  if (told.kind === "imported") return t("toast.imported", { count: told.count, dest: told.dest });
  if (told.kind === "exported") return t("exchange.exported", { count: told.files, name: told.name });
  if (told.kind === "exportImported") return t("exchange.imported", { count: told.files });
  if (told.kind === "metadataWritten") return metadataText(told.result);
  return t("exchange.importUndone");
}

/** What a toast of the clipboard, a saved picture or a picture not searched with says. */
function clipSentence(told: ClipTold): string {
  if (told.kind === "imageSearch") return t(refusalKeys[told.refusal]);
  if (told.kind === "imageSaved") return t("outside.saved", { name: told.name, folder: told.folder });
  if (told.kind === "colourCopied") return t("toast.colourCopied", { hex: told.hex });
  if (told.kind === "descriptionCopied") return t("toast.descriptionCopied");
  return t("toast.addressesCopied", { count: told.count });
}

/** What a toast of the data folder or the models folder says. */
function dataSentence(told: DataTold): string {
  if (told.kind === "dataMoved") return t("toast.dataMoved");
  if (told.kind === "dataNotMoved") return t("toast.dataNotMoved");
  if (told.kind === "restored") return t("toast.restored", { date: formatDate(told.atMs) });
  if (told.kind === "restoreDropped") return t("toast.restoreDropped", { date: formatDate(told.atMs) });
  if (told.kind === "thumbsRemade") return t("toast.thumbsRemade");
  return t(told.binned ? "toast.modelsMovedBinned" : "toast.modelsMoved", { path: told.path });
}

/** What the toast says after an ask (board 97): what goes in the line, or that all were described already. */
function askedSentence(told: Extract<Told, { kind: "asked" }>): string {
  if (told.count === 0) return t("toast.asked.nothing", { count: told.already });
  if (told.name === "") return t("toast.asked.picked", { count: told.count });
  return t("toast.asked", { count: told.count, name: told.name });
}

/** The toasts of the app's updates (board 120). */
const UPDATES = ["updated", "updateNotInstalled", "updateCheckFailed"] as const;
type UpdateTold = Extract<Told, { kind: (typeof UPDATES)[number] }>;
const isUpdate = kindIn(UPDATES);

/** What a toast of an update says. */
function updateSentence(told: UpdateTold): string {
  if (told.kind === "updated") return t("updates.toast.updated", { version: told.version });
  if (told.kind === "updateNotInstalled") return t("updates.toast.notInstalled", { to: told.to, from: told.from });
  return t("updates.toast.checkFailed", { version: told.version });
}

/** The button of a toast of an update: What's new, Open the log folder, Show the details. */
function updateActions(told: UpdateTold): UiAction[] {
  if (told.kind === "updated") return [{ label: t("updates.whatsNew"), onClick: () => updates.open("notes") }];
  if (told.kind === "updateNotInstalled")
    return [{ label: t("action.openLogFolder"), onClick: () => void about.openLogFolder() }];
  return [{ label: t("updates.toast.details"), onClick: () => openSettingsAt("about") }];
}

/** What any other toast says. */
function otherSentence(told: OtherTold): string {
  if (told.kind === "asked") return askedSentence(told);
  if (told.kind === "similarOff") return offText(told.block);
  if (told.kind === "deletingOff") return t("toast.deletingOff");
  if (told.kind === "photoRule") return photoRuleSentence(told);
  if (told.kind === "renamed") return t("toast.renamed", { name: told.name });
  if (told.kind === "unignored") return t("toast.unignored", { name: told.name });
  if (told.kind === "lookalikes") return lookalikesText(told);
  if (told.kind === "sequencesLooked") return lookedText(told);
  if (told.kind === "resumed") return t("toast.resumed", { name: told.name });
  if (told.kind === "runningNow") return t("toast.runningNow", { time: formatTime(told.untilMs) });
  return t(told.made ? "toast.taggerMade" : "toast.taggerKept", { name: told.name });
}

/** A folder looked at for sequences: how many suggested, and how many of them only maybe (board 126). */
function lookedText(told: Extract<Told, { kind: "sequencesLooked" }>): string {
  if (told.suggested === 0) return t("sequences.look.none");
  if (told.maybe === 0) return t("sequences.look.found", { count: told.suggested });
  return t("sequences.look.foundMaybe", { count: told.suggested, maybe: told.maybe });
}

/** What the toast says. */
export function sentence(told: Told): string {
  if (isUpdate(told)) return updateSentence(told);
  if (isSuggest(told)) return suggestSentence(told);
  if (isUndo(told)) return undoSentence(told);
  if (isFileWork(told)) return fileSentence(told);
  if (isCounted(told)) return t(sentences[told.kind], { count: told.count });
  if (isClip(told)) return clipSentence(told);
  if (isData(told)) return dataSentence(told);
  return otherSentence(told);
}

/** Metadata files written: how many, how many could not be, or that every one was there already (board 118). */
function metadataText(r: MetadataResult): string {
  const written = r.written + r.again;
  if (r.failed > 0) {
    return t("metafiles.toast.failed", { written: t("metafiles.toast.written", { count: written }), count: r.failed });
  }
  if (written === 0) return t("metafiles.toast.none", { count: r.skipped });
  return t("metafiles.toast.written", { count: written });
}

/** Files copied from subfolders: from how many. */
function copiedUpText(told: CopiedUp): string {
  const values = { count: told.count, dest: told.dest };
  if (told.subfolders === 1) return t("toast.copiedUpOne", values);
  return t("toast.copiedUp", { ...values, folders: told.subfolders });
}

/** The toasts of steps that can be undone: their one button is Undo (ADR 0046 §3). */
const undoable: ReadonlySet<Told["kind"]> = new Set<Told["kind"]>([
  "step",
  "added",
  "redone",
  "deleted",
  "renamed",
  "confirmedTag",
  "rejectedTag",
  "unignored",
  "photoRule",
  "copiedUp",
  "imported",
]);

/** Undo, the first button of a step that can be undone. */
const undoAction = (): UiAction => ({ label: t("toast.undo"), onClick: () => void undo.undo() });

/** The buttons of the toasts that have their own: after Suggest tags and the checks, of an update, and after a look for sequences (Show them, board 126); null for the others. */
function groupActions(told: Told): readonly UiAction[] | null {
  if (isSuggest(told)) return suggestActions(told);
  if (isUpdate(told)) return updateActions(told);
  if (told.kind === "sequencesLooked") {
    return told.suggested > 0 ? [{ label: t("toast.showThem"), onClick: openSequences }] : [];
  }
  return null;
}

/** The buttons after metadata files were written: Undo, and Show the failures or the file log's entries. */
function metadataActions(r: MetadataResult): UiAction[] {
  const step = r.step;
  const out: UiAction[] = step ? [undoAction()] : [];
  if (r.failed > 0)
    out.push({ label: t("metafiles.toast.show", { count: r.failed }), onClick: () => ex.showMetaFailures(r) });
  else if (step) out.push({ label: t("metafiles.toast.fileLog"), onClick: () => openFileLog(step) });
  return out;
}

/** The buttons after an export, an import of one, or metadata files written; null for any other toast. */
function exchangeActions(told: Told): UiAction[] | null {
  if (told.kind === "exported") return [{ label: t("exchange.showInExplorer"), onClick: ex.reveal }];
  if (told.kind === "metadataWritten") return metadataActions(told.result);
  if (told.kind !== "exportImported") return null;
  const step = told.step;
  return [{ label: t("exchange.undo"), onClick: () => void ex.undoImport(step) }];
}

/** The buttons a toast has: Undo, Redo, or the way to the history. Files copied or moved somewhere have Undo and Show, which opens that folder (board 23); an import has Undo and Show the result (board 63). */
export function actionsOf(told: Told): readonly UiAction[] {
  const own = groupActions(told);
  if (own) return own;
  if (told.kind === "copiedTo" || told.kind === "movedTo") {
    const dir = told.dir;
    return [undoAction(), { label: t("toast.show"), onClick: () => void s.openDir(dir) }];
  }
  if (told.kind === "imported") return [undoAction(), { label: t("folderImport.result.show"), onClick: fi.showLast }];
  const exchanged = exchangeActions(told);
  if (exchanged) return exchanged;
  if (told.kind === "imageSaved") {
    const { folder, dir } = told;
    return [{ label: t("toast.show"), onClick: () => outside.showSaved(folder, dir) }];
  }
  if (undoable.has(told.kind)) return [undoAction()];
  if (told.kind === "undone") return [{ label: t("toast.redo"), onClick: () => void undo.redo() }];
  if (told.kind === "runningNow") return [{ label: t("work.stop"), onClick: () => void jobs.stopRunNow() }];
  if (told.kind === "asked") return [{ label: t("toast.openQueue"), onClick: openQueue }];
  if (told.kind === "deletingOff") return [{ label: t("toast.openSettings"), onClick: () => openSettingsAt("files") }];
  if (told.kind === "partly") return [{ label: t("toast.showThem"), onClick: openHistory }];
  if (told.kind === "refused" || told.kind === "restored") {
    return [{ label: t("toast.showHistory"), onClick: openHistory }];
  }
  return [];
}

/** The toasts that say something failed: an undo refused, a move of the data folder that did not happen. */
const failures: ReadonlySet<Told["kind"]> = new Set<Told["kind"]>([
  "refused",
  "dataNotMoved",
  "restoreDropped",
  "updateNotInstalled",
  "updateCheckFailed",
]);

/** Whether a toast says something failed: the checks with files that could not be read too (board 91, 5). */
const failed = (told: Told): boolean =>
  failures.has(told.kind) ||
  (told.kind === "checked" && told.failed > 0) ||
  (told.kind === "metadataWritten" && told.result.failed > 0);

/** The toast for the last thing done, or nothing. It goes in the one ToastHost. */
export function Notice(): JSX.Element | null {
  const now = notice.value;
  if (!now) return null;
  return (
    <Toast
      key={noticeKey()}
      actions={actionsOf(now)}
      {...(failed(now) ? { tone: "danger" as const } : {})}
      onClose={dismiss}
      onTimeout={dismiss}
      closeLabel={t("toast.close")}
    >
      {sentence(now)}
    </Toast>
  );
}
