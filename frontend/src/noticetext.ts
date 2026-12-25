// What a toast says and offers, as data: for each kind of notice
// (notice.ts) the sentence of the catalogue with its values, the buttons
// with what each does, and whether it says something failed. Pure: nothing
// is written in a language here, and nothing is done. views/Notice.tsx
// writes the sentences in the reader's language and runs what a button does.

import type { MetadataResult, NsfwPlace, Step, UndoLeft } from "./api";
import type { MessageKey, MessageValues } from "./i18n";
import type { PlainKey } from "./commands/define";
import { failureWords } from "./extensionstate";
import type {
  BulkKept,
  CopiedUp,
  Counted,
  DefaultsBack,
  ExtensionRanTold,
  FilesClipped,
  Hinted,
  Notice,
  PlaceReplied,
  Renamed,
  Reviewed,
  WebRefused,
} from "./notice";

/** A value written in the reader's language when its sentence is: a date, a time of day, a share, an extension's permission by its name, or another sentence, as it stands or set inside after a colon. */
export type Written =
  | { write: "date" | "time" | "percent"; value: number }
  | { write: "permission"; name: string }
  | { write: "sentence"; said: Said; inside: boolean };

/** The values of a sentence, by name. */
export type SentenceValues = Readonly<Record<string, string | number | Written>>;

/** A sentence of the catalogue with its values. */
export interface Sentence {
  key: MessageKey;
  values: SentenceValues;
}

/** What a toast says: a sentence of the catalogue, or a text the views write from an undo step. */
export type Said =
  | Sentence
  | { text: "step"; step: Step }
  | { text: "partly"; step: Step; done: number; left: readonly UndoLeft[] }
  | { text: "refused"; step: Step; reason: string };

/** A message's values, where a text may also be one written later; a count stays a number. */
type Later<V> = { readonly [N in keyof V]: V[N] extends number ? V[N] : V[N] | Written };

/** What follows the key: nothing for a message without values, else its values. */
type SayArgs<K extends MessageKey> = [keyof MessageValues<K>] extends [never] ? [] : [values: Later<MessageValues<K>>];

/** A sentence of the catalogue: the key with the values its text names, as `t` takes them. */
export function say<K extends MessageKey>(key: K, ...args: SayArgs<K>): Sentence;
export function say(key: MessageKey, values: SentenceValues = {}): Sentence {
  return { key, values };
}

const date = (ms: number): Written => ({ write: "date", value: ms });
const time = (ms: number): Written => ({ write: "time", value: ms });
const percent = (share: number): Written => ({ write: "percent", value: share });
/** Another sentence as a value, as it stands. */
const within = (said: Said): Written => ({ write: "sentence", said, inside: false });
/** Another sentence as a value, set inside after a colon. */
const inside = (said: Said): Written => ({ write: "sentence", said, inside: true });

/** What a button of a toast does: an id, with what it is done to where the notice names it. */
export type Act =
  | { id: PlainAct }
  | { id: "openFolder"; dir: number }
  | { id: "openFileLog"; step: number }
  | { id: "undoImport"; step: number }
  | { id: "showMetaFailures"; result: MetadataResult }
  | { id: "showSaved"; folder: string; dir: number }
  | { id: "openSettings"; section: "files" | "updates" | "privacy" }
  | { id: "showSuggested"; checked: boolean }
  | { id: "putBackDefaults"; what: "limits" | "tagDisplay" }
  | { id: "switchOnExtension"; extension: string }
  | { id: "openExtension"; extension: string }
  | { id: "nsfwOff"; dir: number; name: string };

/** The buttons that need nothing from the notice. */
export type PlainAct =
  | "undo"
  | "redo"
  | "showImport"
  | "showImportTagged"
  | "compareAgain"
  | "revealExport"
  | "stopRunNow"
  | "openQueue"
  | "openHistory"
  | "openModels"
  | "showCheckFailures"
  | "whatsNew"
  | "openLogFolder"
  | "openSequences"
  | "openPeople"
  | "switchOffExtensions"
  | "keepExtensionsOn"
  | "openExtensionUpdates"
  | "showNsfw";

/** A button of a toast: its label and what it does. */
export interface Offered {
  label: Sentence;
  act: Act;
}

type Told = Notice;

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
  confirmedAll: "toast.confirmedAll",
} as const satisfies Record<Counted["kind"], MessageKey>;

/** A test of whether a toast is of one of these kinds. */
const kindIn =
  <K extends Told["kind"]>(kinds: readonly K[]) =>
  (told: Told): told is Extract<Told, { kind: K }> =>
    kinds.some((k) => k === told.kind);

/** The toasts of undo (board 42) and of adding to a collection (board 41). */
const UNDO = ["step", "added", "undone", "undoneSteps", "redone", "partly", "refused"] as const;
type UndoTold = Extract<Told, { kind: (typeof UNDO)[number] }>;
const isUndo = kindIn(UNDO);
/** Whether a toast is one of undo's: an undo or redo just run replaces the toast whose Undo it answers. */
export const isUndoToast = (told: Told): boolean => isUndo(told);

/** The toasts of work on files: tags confirmed or rejected, copies and moves, imports and exports. */
const FILE_WORK = [
  "confirmedTag",
  "rejectedTag",
  "confirmedAll",
  "copiedTo",
  "movedTo",
  "webSaved",
  "copiedUp",
  "imported",
  "importTagged",
  "exported",
  "exportImported",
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
  "confirmedAll",
] as const);

/** The toasts of what was put on the clipboard or saved, and of a picture not searched with. */
const CLIP = [
  "imageSearch",
  "imageSaved",
  "webRefused",
  "colourCopied",
  "descriptionCopied",
  "addressesCopied",
  "shaCopied",
  "filesClipped",
] as const;
type ClipTold = Extract<Told, { kind: (typeof CLIP)[number] }>;
const isClip = kindIn(CLIP);

/** The toasts of the data folder and the models folder. */
const DATA = [
  "dataMoved",
  "dataNotMoved",
  "restored",
  "restoreDropped",
  "thumbsRemade",
  "vectorsRemade",
  "modelsMoved",
  "libraryAdded",
] as const;
type DataTold = Extract<Told, { kind: (typeof DATA)[number] }>;
const isData = kindIn(DATA);

/** The toasts after "Suggest tags" and the checks (board 91). */
const SUGGEST = ["suggested", "checked"] as const;
type SuggestTold = Extract<Told, { kind: (typeof SUGGEST)[number] }>;
const isSuggest = kindIn(SUGGEST);

/** The toasts of the app's updates (board 120). */
const UPDATES = ["updated", "updateNotInstalled", "updateCheckFailed"] as const;
type UpdateTold = Extract<Told, { kind: (typeof UPDATES)[number] }>;
const isUpdate = kindIn(UPDATES);

/** The toasts of extensions (boards 190 and 193). */
const EXTENSIONS = [
  "extensionOff",
  "extensionRevoked",
  "extensionUpdates",
  "extensionMisfit",
  "extensionAdded",
  "extensionVersion",
  "extensionsCrashed",
] as const;
type ExtensionTold = Extract<Told, { kind: (typeof EXTENSIONS)[number] }>;
const isExtension = kindIn(EXTENSIONS);

/** The toasts of files and folders marked NSFW (board 232). */
const NSFW = ["nsfwFiles", "nsfwDirs", "nsfwInside"] as const;
type NsfwTold = Extract<Told, { kind: (typeof NSFW)[number] }>;
const isNsfw = kindIn(NSFW);

/** Files still NSFW because of the folder they lie in. */
const staySentence = (count: number, folder: string): Sentence => say("nsfw.toast.stay", { count, folder });

/** What the toast of files marked says: how many, that they are hidden now, and those whose folder keeps them so. */
function nsfwFilesSentence(told: Extract<Told, { kind: "nsfwFiles" }>): Sentence {
  const { count, stay } = told;
  if (told.on) return say(told.hidden ? "nsfw.toast.files.hidden" : "nsfw.toast.files", { count });
  const folder = told.folder?.name ?? "";
  if (stay === 0) return say("nsfw.toast.filesOff", { count });
  if (count === 0) return stay === 1 ? say("nsfw.toast.because", { folder }) : staySentence(stay, folder);
  return say("nsfw.toast.two", {
    first: within(say("nsfw.toast.filesOff", { count })),
    second: within(staySentence(stay, folder)),
  });
}

/** What a toast of the marks says. */
function nsfwSentence(told: NsfwTold): Sentence {
  if (told.kind === "nsfwFiles") return nsfwFilesSentence(told);
  if (told.kind === "nsfwInside") return say("nsfw.toast.inside", { folder: told.folder.name });
  if (told.folders > 1) {
    const folders = told.folders;
    if (!told.on) return say("nsfw.toast.dirsOff", { count: folders });
    if (told.hidden) return say("nsfw.toast.dirs.hidden", { count: folders });
    return say("nsfw.toast.dirs", { folders, count: told.count });
  }
  if (!told.on) return say("nsfw.toast.dirOff", { name: told.name });
  if (told.hidden) return say("nsfw.toast.dir.hidden", { name: told.name });
  return say("nsfw.toast.dir", { name: told.name, count: told.count });
}

/** Take the mark off the folder that has it. */
const offFolder = (folder: { id: number; name: string }): Offered => ({
  label: say("nsfw.toast.takeOff", { folder: folder.name }),
  act: { id: "nsfwOff", dir: folder.id, name: folder.name },
});

/** The buttons of the marks' toasts: Undo, and the way to show what was just hidden; or the mark of the folder that keeps them NSFW. */
function nsfwOffers(told: NsfwTold): Offered[] {
  if (told.kind === "nsfwInside") return [offFolder(told.folder)];
  if (told.kind === "nsfwFiles" && told.count === 0) return told.folder ? [offFolder(told.folder)] : [];
  const show: Offered = { label: say("nsfw.show"), act: { id: "showNsfw" } };
  return told.on && told.hidden ? [undoOffer(), show] : [undoOffer()];
}

/** What a copy or a move says of the files' marks by the folder they went to: they count as NSFW there, no longer do, or some stay so by their own. */
function movedSentence(moved: Sentence, place: NsfwPlace | undefined): Sentence {
  const { began = 0, ceased = 0, stay = 0 } = place ?? {};
  const two = (second: Sentence): Sentence => say("nsfw.toast.two", { first: within(moved), second: within(second) });
  if (began > 0) return two(say("nsfw.toast.began", { count: began }));
  if (stay > 0) return two(say("nsfw.toast.stayOwn", { count: stay }));
  return ceased > 0 ? two(say("nsfw.toast.ceased", { count: ceased })) : moved;
}

/** The toasts of an extension's own component (board 199). */
type CanvasTold = Extract<Told, { kind: "canvasSaid" | "canvasDenied" }>;
const isCanvas = kindIn(["canvasSaid", "canvasDenied"] as const);

/** What a component's toast says: its own words with the extension named, or the app's words for a call refused. */
function canvasSentence(told: CanvasTold): Sentence {
  if (told.kind === "canvasSaid") return say("ext.ran.from", { text: told.text, extension: told.extension });
  return say("ext.canvas.denied", { name: told.name, permission: { write: "permission", name: told.permission } });
}

/** A call refused offers the way to the extension's permissions; a component's own toast has no button. */
function canvasOffers(told: CanvasTold): Offered[] {
  if (told.kind === "canvasSaid") return [];
  return [{ label: say("ext.canvas.openPermissions"), act: { id: "openExtension", extension: told.id } }];
}

/** What an extension's toast says. */
function extensionSentence(told: ExtensionTold): Sentence {
  if (told.kind === "extensionOff") return say("ext.toast.off", { name: told.name });
  if (told.kind === "extensionsCrashed") return say("ext.toast.crashed", { name: told.name });
  if (told.kind === "extensionUpdates") return say("market.toast.updates", { count: told.count });
  if (told.kind === "extensionRevoked")
    return told.version === ""
      ? say("ext.toast.revokedKey", { name: told.name, source: told.source })
      : say("ext.toast.revoked", { name: told.name, source: told.source, version: told.version });
  if (told.kind === "extensionMisfit") return say("ext.toast.misfit", { name: told.name });
  if (told.kind === "extensionVersion")
    return say(told.back ? "ext.toast.wentBack" : "ext.toast.updated", { name: told.name, version: told.version });
  return say(told.on ? "ext.toast.addedOn" : "ext.toast.addedOff", { name: told.name });
}

/** An extension's buttons: Switch on again and Open after a switch-off, Open after an install. */
function extensionOffers(told: ExtensionTold): Offered[] {
  if (told.kind === "extensionUpdates")
    return [{ label: say("market.toast.openUpdates"), act: { id: "openExtensionUpdates" } }];
  const open: Offered = { label: say("ext.toast.open"), act: { id: "openExtension", extension: told.id } };
  if (
    told.kind === "extensionAdded" ||
    told.kind === "extensionVersion" ||
    told.kind === "extensionMisfit" ||
    told.kind === "extensionRevoked"
  )
    return [open];
  if (told.kind === "extensionsCrashed") {
    return [
      { label: say("ext.toast.allOff"), act: { id: "switchOffExtensions" } },
      { label: say("ext.toast.keepOn"), act: { id: "keepExtensionsOn" } },
    ];
  }
  return [{ label: say("ext.toast.switchOn"), act: { id: "switchOnExtension", extension: told.id } }, open];
}

/** Every other toast. */
type OtherTold = Exclude<
  Told,
  | UndoTold
  | FileWork
  | Counted
  | ClipTold
  | DataTold
  | SuggestTold
  | UpdateTold
  | DefaultsBack
  | BulkKept
  | ExtensionRanTold
  | PlaceReplied
  | CanvasTold
  | ExtensionTold
  | NsfwTold
>;

/** A failure in words as a sentence, the twin of extensionstate's failureText: the tool's own message for an error when it sent one, else the app's words for its kind, with the tool's code. */
export function failureSentence(kind: string, code: string, message = ""): Sentence {
  const { key, values } = failureWords(kind, code);
  const said = kind === "error" && message !== "" ? say("ext.failure.said", { message }) : say(key);
  return values.code === "" ? said : say("ext.failure.withCode", { failure: within(said), code: values.code });
}

/** What a reply or a run wrote, said, and refused, as the toast reads it. */
type Replied = Pick<PlaceReplied["reply"], "toast" | "written" | "refused">;

/** What the replies wrote: the files tagged, the files Find source online found a source for (step 2.3), or the tool's own words; null for nothing. */
function writtenSentence(r: Replied, extension: string): Sentence | null {
  if (r.toast !== "") return say("ext.ran.from", { text: r.toast, extension });
  if (r.written.files > 0) return say("ext.ran.tagged", { extension, count: r.written.files });
  if (r.written.claims > 0) return say("ext.ran.found", { extension, count: r.written.claims });
  return null;
}

/** What was refused, one refusal named: a write that failed before all, else the first; null for none. */
function refusedSentence(r: Replied, extension: string): Sentence | null {
  const first = r.refused.find((x) => x.why === "failed") ?? r.refused[0];
  if (!first) return null;
  if (first.why === "denied")
    return say("ext.ran.denied", { extension, permission: { write: "permission", name: first.permission } });
  if (first.why === "failed") return say("ext.ran.failedWrites", { count: first.count });
  if (first.why === "not_given") return say("ext.ran.notGiven", { count: first.count });
  return say("ext.ran.unknownNames", { count: first.names.length });
}

/** What a reply said: what it wrote or the tool's words, else done, and the first refusal. */
function repliedSentence(r: Replied, extension: string, command: string): Sentence {
  const said = writtenSentence(r, extension) ?? say("ext.ran.done", { extension, command });
  const refused = refusedSentence(r, extension);
  return refused ? say("ext.ran.withRefused", { said: within(said), refused: within(refused) }) : said;
}

/** What the toast of a run says (board 195, 5, 6 and 9). */
function extensionRanSentence(told: ExtensionRanTold): Sentence {
  const { ran, command, extension } = told;
  if (ran.state === "cancelled") return say("ext.ran.cancelled", { command });
  if (ran.state === "failed")
    return say("ext.ran.failed", { command, why: inside(failureSentence(ran.failure, ran.code, ran.message)) });
  const said = repliedSentence(ran, extension, command);
  if (ran.failed === 0) return said;
  const missed = say("ext.ran.missed", { count: ran.failed });
  return say("ext.ran.withRefused", { said: within(said), refused: within(missed) });
}

/** A step of more files than this keeps its toast TOAST_LONG_MS and says Ctrl+Z (board 172). */
export const BULK_STEP_FILES = 100;

/** Whether a toast is the undo of a step of many files. */
export const isBulkStep = (told: Told): boolean => told.kind === "step" && told.step.files > BULK_STEP_FILES;

/** What the toast of a step made says; a step of many files adds that Ctrl+Z undoes it all. */
function stepSaid(step: Step): Said {
  if (step.files <= BULK_STEP_FILES) return { text: "step", step };
  return say("toast.stepBulk", { step: within({ text: "step", step }) });
}

/** What a toast of undo says: a step made, undone, done again, undone in part, or refused. */
function undoSentence(told: UndoTold): Said {
  if (told.kind === "step") return stepSaid(told.step);
  if (told.kind === "undone") return say("toast.undone", { step: inside({ text: "step", step: told.step }) });
  if (told.kind === "redone") return say("toast.redone", { step: inside({ text: "step", step: told.step }) });
  if (told.kind === "undoneSteps") return say("toast.undoneSteps", { count: told.count });
  if (told.kind === "partly") return { text: "partly", step: told.step, done: told.done, left: told.left };
  if (told.kind === "refused") return { text: "refused", step: told.step, reason: told.reason };
  if (told.favourites) return say("toast.favourited", { count: told.added });
  if (told.already === 0) return say("toast.added", { count: told.added, name: told.name });
  return say("toast.addedAlready", {
    added: within(say("toast.files", { count: told.added })),
    name: told.name,
    count: told.already,
  });
}

/** What the toast says of a photo rule set (board 48): the rule, where, and the files it made due or took JoyTag's tags off. */
function photoRuleSentence(told: Extract<Told, { kind: "photoRule" }>): Sentence {
  const where = told.folders > 1 ? within(say("photo.toast.folders", { count: told.folders })) : told.name;
  if (told.mode === "never") return say("photo.toast.never", { where, count: told.dropped });
  if (told.mode === "always") return say("photo.toast.always", { where, count: told.due });
  return say("photo.toast.found", { where });
}

/** "Tighter: alike from 88 %. 1,120 groups, 48,310 files" (board 11). */
function lookalikesSentence(told: Extract<Told, { kind: "lookalikes" }>): Sentence {
  const groups = within(say("lookalikes.toast.groups", { count: told.groups }));
  const files = within(say("lookalikes.toast.files", { count: told.files }));
  const values = { alike: percent(told.tau), groups, files };
  return say(told.tighter ? "lookalikes.toast.tighter" : "lookalikes.toast.looser", values);
}

/** A folder looked at for sequences: how many suggested, and how many of them only maybe (board 126). */
function lookedSentence(told: Extract<Told, { kind: "sequencesLooked" }>): Sentence {
  if (told.suggested === 0) return say("sequences.look.none");
  if (told.maybe === 0) return say("sequences.look.found", { count: told.suggested });
  return say("sequences.look.foundMaybe", { count: told.suggested, maybe: told.maybe });
}

/** Why an outside image was not searched with (board 72). */
const refusalKeys = {
  noCard: "similar.off.noCard",
  noModel: "outside.noModel",
  notImage: "outside.notImage",
  notSearched: "outside.notSearched",
  tooMany: "outside.tooMany",
} as const satisfies Record<Extract<Told, { kind: "imageSearch" }>["refusal"], MessageKey>;

/** What the toast says after "Suggest tags" and when the checks ran out (board 91). */
function suggestSentence(told: SuggestTold): Sentence {
  if (told.kind === "suggested") return say(`toast.suggested.${told.end}`, { count: told.count, checks: told.checks });
  if (told.failed === 0) return say("toast.checked", { count: told.count });
  return say("toast.checkedFailed", {
    checked: within(say("toast.checkedPictures", { count: told.count })),
    count: told.failed,
  });
}

/** The buttons after "Suggest tags" and the checks: Show them; Models without a description model; Show failures when some could not be read. */
function suggestOffers(told: SuggestTold): Offered[] {
  const checked = told.kind === "checked";
  const show: Offered = { label: say("toast.showThem"), act: { id: "showSuggested", checked } };
  if (told.kind === "suggested" && told.end === "noModel")
    return [show, { label: say("toast.models"), act: { id: "openModels" } }];
  if (checked && told.failed > 0) return [show, { label: say("toast.showFailures"), act: { id: "showCheckFailures" } }];
  return [show];
}

/** Metadata files written: how many, how many could not be, or that every one was there already (board 118). */
function metadataSentence(r: MetadataResult): Sentence {
  const written = r.written + r.again;
  if (r.failed > 0) {
    return say("metafiles.toast.failed", {
      written: within(say("metafiles.toast.written", { count: written })),
      count: r.failed,
    });
  }
  if (written === 0) return say("metafiles.toast.none", { count: r.skipped });
  return say("metafiles.toast.written", { count: written });
}

/** Files copied from subfolders: from how many. */
function copiedUpSentence(told: CopiedUp): Sentence {
  const values = { count: told.count, dest: told.dest };
  if (told.subfolders === 1) return say("toast.copiedUpOne", values);
  return say("toast.copiedUp", { ...values, folders: told.subfolders });
}

/** A tag confirmed or rejected; of a conflict answered for some of its files, the files it is now, and how many stay (board 152). */
function reviewedSentence(told: Reviewed): Sentence {
  const values = { name: told.name, count: told.count };
  if (told.left === undefined)
    return say(told.kind === "confirmedTag" ? "toast.confirmedTag" : "toast.rejectedTag", values);
  const answered = say(told.kind === "confirmedTag" ? "toast.conflictPicked" : "toast.conflictNeither", values);
  return say("toast.conflictLeft", { answered: within(answered), count: told.left });
}

const isReviewed = kindIn(["confirmedTag", "rejectedTag"]);
const isTransferred = kindIn(["copiedTo", "movedTo", "webSaved"]);

/** What a toast of work on files says. */
function fileSentence(told: FileWork): Sentence {
  if (isReviewed(told)) return reviewedSentence(told);
  if (isTransferred(told)) {
    if (told.kind === "webSaved") return say("toast.webSaved", { dest: told.dest });
    const moved = say(told.kind === "copiedTo" ? "toast.copiedTo" : "toast.movedTo", {
      count: told.count,
      dest: told.dest,
    });
    return movedSentence(moved, told.nsfw);
  }
  if (told.kind === "copiedUp") return copiedUpSentence(told);
  if (told.kind === "imported") return say("toast.imported", { count: told.count, dest: told.dest });
  if (told.kind === "importTagged") return say("undo.step.import.tagSkipped", { count: told.count, from: told.from });
  if (told.kind === "exported") return say("exchange.exported", { count: told.files, name: told.name });
  if (told.kind === "exportImported") return say("exchange.imported", { count: told.files });
  return metadataSentence(told.result);
}

/** The sentences of a browser's picture not saved (board 136) that take no value, by Go's reason. */
type WebRefusalKey =
  "toast.web.web_no_picture" | "toast.web.web_fetch_off" | "toast.web.web_too_large" | "toast.web.web_not_saved";
const webRefusalKeys: ReadonlyMap<string, WebRefusalKey> = new Map<string, WebRefusalKey>([
  ["web_no_picture", "toast.web.web_no_picture"],
  ["web_fetch_off", "toast.web.web_fetch_off"],
  ["web_too_large", "toast.web.web_too_large"],
  ["web_not_saved", "toast.web.web_not_saved"],
]);

/** What a toast of a browser's picture not saved says: why, the host of a fetch that failed named. */
function webRefusedSentence(told: WebRefused): Sentence {
  if (told.reason === "web_fetch_failed") return say("toast.web.web_fetch_failed", { host: told.host });
  return say(webRefusalKeys.get(told.reason) ?? "toast.web.web_not_saved");
}

/** What the toast of files cut or copied says: where they paste. */
function clippedSentence(told: FilesClipped): Sentence {
  if (told.appOnly) return say("toast.filesClipped.appOnly", { count: told.count });
  return say(told.cut ? "toast.filesClipped.cut" : "toast.filesClipped.copy", { count: told.count });
}

/** What a toast of the clipboard, a saved picture, a picture not searched with or a browser's picture not saved says. */
function clipSentence(told: ClipTold): Sentence {
  if (told.kind === "imageSearch") return say(refusalKeys[told.refusal]);
  if (told.kind === "webRefused") return webRefusedSentence(told);
  if (told.kind === "imageSaved") return say("outside.saved", { name: told.name, folder: told.folder });
  if (told.kind === "colourCopied") return say("toast.colourCopied", { hex: told.hex });
  if (told.kind === "descriptionCopied") return say("toast.descriptionCopied");
  if (told.kind === "filesClipped") return clippedSentence(told);
  if (told.kind === "shaCopied") return say("toast.shaCopied", { name: told.name });
  return say("toast.addressesCopied", { count: told.count });
}

/** What a toast of the data folder or the models folder says. */
function dataSentence(told: DataTold): Sentence {
  if (told.kind === "dataMoved") return say("toast.dataMoved");
  if (told.kind === "dataNotMoved") return say("toast.dataNotMoved");
  if (told.kind === "restored") return say("toast.restored", { date: date(told.atMs) });
  if (told.kind === "restoreDropped") return say("toast.restoreDropped", { date: date(told.atMs) });
  if (told.kind === "thumbsRemade") return say("toast.thumbsRemade");
  if (told.kind === "vectorsRemade") return say("toast.vectorsRemade");
  if (told.kind === "libraryAdded") return say("toast.libraryAdded");
  return say(told.binned ? "toast.modelsMovedBinned" : "toast.modelsMoved", { path: told.path });
}

/** What the toast says after an ask (board 97): what goes in the line, or that all were described already. */
function askedSentence(told: Extract<Told, { kind: "asked" }>): Sentence {
  if (told.count === 0) return say("toast.asked.nothing", { count: told.already });
  if (told.name === "") return say("toast.asked.picked", { count: told.count });
  return say("toast.asked", { count: told.count, name: told.name });
}

/** What a toast of an update says. */
function updateSentence(told: UpdateTold): Sentence {
  if (told.kind === "updated") return say("updates.toast.updated", { version: told.version });
  if (told.kind === "updateNotInstalled") return say("updates.toast.notInstalled", { to: told.to, from: told.from });
  return say("updates.toast.checkFailed", { version: told.version });
}

/** The button of a toast of an update: What's new, Open the log folder, Show the details. */
function updateOffers(told: UpdateTold): Offered[] {
  if (told.kind === "updated") return [{ label: say("updates.whatsNew"), act: { id: "whatsNew" } }];
  if (told.kind === "updateNotInstalled") return [{ label: say("action.openLogFolder"), act: { id: "openLogFolder" } }];
  return [{ label: say("updates.toast.details"), act: { id: "openSettings", section: "updates" } }];
}

/** What a toast of a key that did nothing says. */
const hints = {
  tickFirst: "toast.hint.tickFirst",
  nothingToUndo: "undo.menu.nothingToUndo",
  foldersKept: "toast.hint.foldersKept",
  nothingToPaste: "toast.hint.nothingToPaste",
  facesOff: "toast.hint.facesOff",
  facesNotPhoto: "toast.hint.facesNotPhoto",
} as const satisfies Record<Hinted["hint"], PlainKey>;

/** A rename, with the files of its group (board 257). */
const renamedSentence = ({ name, also = 0, kept = 0 }: Renamed): Said =>
  kept > 0
    ? say("toast.renamedKept", { name, count: kept })
    : also > 0
      ? say("toast.renamedWith", { name, count: also })
      : say("toast.renamed", { name });

/** What any other toast says. */
function otherSentence(told: OtherTold): Said {
  if (told.kind === "asked") return askedSentence(told);
  if (told.kind === "deletingOff") return say("toast.deletingOff");
  if (told.kind === "compareClosed") return say("comparePicked.closed");
  if (told.kind === "hint") return say(hints[told.hint]);
  if (told.kind === "photoRule") return photoRuleSentence(told);
  if (told.kind === "renamed") return renamedSentence(told);
  if (told.kind === "missingKept")
    return say("toast.missingKept", {
      removed: within(say("toast.missingRemoved", { count: told.removed })),
      count: told.back,
    });
  if (told.kind === "unignored") return say("toast.unignored", { name: told.name });
  if (told.kind === "lookalikes") return lookalikesSentence(told);
  if (told.kind === "sequencesLooked") return lookedSentence(told);
  if (told.kind === "resumed") return say("toast.resumed", { name: told.name });
  if (told.kind === "subtitlesFailed") return say("toast.subtitlesFailed", { name: told.name });
  if (told.kind === "runningNow") return say("toast.runningNow", { time: time(told.untilMs) });
  return say(told.made ? "toast.taggerMade" : "toast.taggerKept", { name: told.name });
}

/** What the toast says after Keep the suggested copy in every exact group (board 173): the copies moved, and those that stayed. */
function bulkKeptSentence(told: BulkKept): Sentence {
  const groups = within(say("toast.exactGroups", { count: told.groups }));
  const moved = say("toast.bulkKept", { count: told.recycled, groups });
  if (told.left === 0) return moved;
  if (told.recycled === 0) return say("toast.bulkKept.none", { count: told.left });
  return say("toast.bulkKept.left", { moved: within(moved), count: told.left });
}

/** What the toast says. */
export function sentenceOf(told: Told): Said {
  if (told.kind === "extensionRan") return extensionRanSentence(told);
  if (told.kind === "placeReplied") return repliedSentence(told.reply, told.extension, told.command);
  if (told.kind === "defaultsBack") return say(`toast.defaultsBack.${told.what}`);
  if (told.kind === "bulkKept") return bulkKeptSentence(told);
  if (isCanvas(told)) return canvasSentence(told);
  if (isExtension(told)) return extensionSentence(told);
  if (isNsfw(told)) return nsfwSentence(told);
  if (isUpdate(told)) return updateSentence(told);
  if (isSuggest(told)) return suggestSentence(told);
  if (isUndo(told)) return undoSentence(told);
  if (isFileWork(told)) return fileSentence(told);
  if (isCounted(told)) return say(sentences[told.kind], { count: told.count });
  if (isClip(told)) return clipSentence(told);
  if (isData(told)) return dataSentence(told);
  return otherSentence(told);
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
const undoOffer = (): Offered => ({ label: say("toast.undo"), act: { id: "undo" } });

/** The buttons of the toasts that have their own: after Suggest tags and the checks, and of an update; null for the others. */
function groupOffers(told: Told): Offered[] | null {
  if (told.kind === "defaultsBack")
    return [{ label: say("toast.putBack"), act: { id: "putBackDefaults", what: told.what } }];
  if (told.kind === "bulkKept") return told.recycled > 0 ? [undoOffer()] : [];
  if (isSuggest(told)) return suggestOffers(told);
  if (isUpdate(told)) return updateOffers(told);
  if (isCanvas(told)) return canvasOffers(told);
  if (isExtension(told)) return extensionOffers(told);
  if (isNsfw(told)) return nsfwOffers(told);
  return null;
}

/** The buttons after metadata files were written: Undo, and Show the failures or the file log's entries. */
function metadataOffers(r: MetadataResult): Offered[] {
  const step = r.step;
  const out: Offered[] = step ? [undoOffer()] : [];
  if (r.failed > 0)
    out.push({ label: say("metafiles.toast.show", { count: r.failed }), act: { id: "showMetaFailures", result: r } });
  else if (step) out.push({ label: say("metafiles.toast.fileLog"), act: { id: "openFileLog", step } });
  return out;
}

/** The buttons after an export, an import of one, or metadata files written; null for any other toast. */
function exchangeOffers(told: Told): Offered[] | null {
  if (told.kind === "exported") return [{ label: say("exchange.showInExplorer"), act: { id: "revealExport" } }];
  if (told.kind === "metadataWritten") return metadataOffers(told.result);
  if (told.kind !== "exportImported") return null;
  return [{ label: say("exchange.undo"), act: { id: "undoImport", step: told.step } }];
}

/** The one button of the toasts that lead somewhere: Redo, Stop, the queue, the settings, the history, the sequences found (board 126); none for the others. */
function leadOffers(told: Told): Offered[] {
  if (told.kind === "undone") return [{ label: say("toast.redo"), act: { id: "redo" } }];
  if (told.kind === "runningNow") return [{ label: say("work.stop"), act: { id: "stopRunNow" } }];
  if (told.kind === "asked" || told.kind === "libraryAdded")
    return [{ label: say("toast.openQueue"), act: { id: "openQueue" } }];
  if (told.kind === "sequencesLooked") {
    return told.suggested > 0 ? [{ label: say("toast.showThem"), act: { id: "openSequences" } }] : [];
  }
  if (told.kind === "deletingOff")
    return [{ label: say("toast.openSettings"), act: { id: "openSettings", section: "files" } }];
  if (told.kind === "webRefused" && told.reason === "web_fetch_off")
    return [{ label: say("toast.privacySettings"), act: { id: "openSettings", section: "privacy" } }];
  if (told.kind === "partly") return [{ label: say("toast.showThem"), act: { id: "openHistory" } }];
  if (told.kind === "hint" && told.hint === "facesOff")
    return [{ label: say("toast.openPeople"), act: { id: "openPeople" } }];
  if (told.kind === "refused" || told.kind === "restored") {
    return [{ label: say("toast.showHistory"), act: { id: "openHistory" } }];
  }
  return [];
}

/** The buttons a toast has: Undo, Redo, or the way to the history. Files copied or moved somewhere have Undo and Show, which opens that folder (board 23); an import has Undo and Show the result (board 63). */
export function offersOf(told: Told): readonly Offered[] {
  if (told.kind === "extensionRan") return told.ran.written.step > 0 ? [undoOffer()] : [];
  if (told.kind === "placeReplied") return told.reply.written.step > 0 ? [undoOffer()] : [];
  const own = groupOffers(told);
  if (own) return own;
  if (told.kind === "copiedTo" || told.kind === "movedTo" || told.kind === "webSaved") {
    return [undoOffer(), { label: say("toast.show"), act: { id: "openFolder", dir: told.dir } }];
  }
  if (told.kind === "imported")
    return [undoOffer(), { label: say("folderImport.result.show"), act: { id: "showImport" } }];
  if (told.kind === "compareClosed") return [{ label: say("toast.undo"), act: { id: "compareAgain" } }];
  if (told.kind === "importTagged")
    return [{ label: say("toast.showThem"), act: { id: "showImportTagged" } }, undoOffer()];
  const exchanged = exchangeOffers(told);
  if (exchanged) return exchanged;
  if (told.kind === "imageSaved") {
    return [{ label: say("toast.show"), act: { id: "showSaved", folder: told.folder, dir: told.dir } }];
  }
  if (undoable.has(told.kind)) return [undoOffer()];
  return leadOffers(told);
}

/** The toasts that say something failed: an undo refused, a move of the data folder that did not happen. */
const failures: ReadonlySet<Told["kind"]> = new Set<Told["kind"]>([
  "refused",
  "dataNotMoved",
  "restoreDropped",
  "updateNotInstalled",
  "updateCheckFailed",
  "webRefused",
  "extensionOff",
  "extensionRevoked",
  "extensionMisfit",
  "extensionsCrashed",
]);

/** Whether a toast says something failed: the checks with files that could not be read too (board 91, 5). */
export const isFailure = (told: Told): boolean =>
  failures.has(told.kind) ||
  (told.kind === "extensionRan" && told.ran.state === "failed") ||
  (told.kind === "checked" && told.failed > 0) ||
  (told.kind === "metadataWritten" && told.result.failed > 0);
