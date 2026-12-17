// The words of undo (board 42): a step's label from its action code and
// the names and counts Go kept with it, what its state is in the history,
// and what an undo that went only in part, or not at all, says. Go sends
// codes; every sentence is in the catalogue.

import type { Step, UndoHistory, UndoLeft } from "../api";
import { dayFrom } from "../days";
import { formatDayMonth, formatTime, inside, t, textFor } from "../i18n";
import { named } from "../nsfwshown";

/** A menu entry names the step cut at this many characters. */
export const MENU_CHARS = 48;

/** The actions whose names are files' and folders': Go leaves out those of what is hidden (ADR 0079). */
const ofFiles = (action: string): boolean => /^(files?|group|library|nsfw)\./.test(action);

/** The actions whose name is a folder's. */
const FOLDERS: ReadonlySet<string> = new Set(["library.remove", "library.exclude", "file.newFolder", "nsfw.dirs"]);

/** A name of a step, or "an NSFW file" for one hidden. */
function nameOf(action: string, name: string, value: string): string {
  if (name === "dest" || name === "from" || name === "path" || name === "folder") return named(value, "folder");
  if (name !== "name" && name !== "newName") return value;
  return named(value, FOLDERS.has(action) ? "folder" : "file");
}

/** The values a step's label reads: the names Go kept, and how many files. */
export function valuesOf(step: Step): Record<string, string | number> {
  const out: Record<string, string | number> = {};
  for (const [name, value] of Object.entries(step.args))
    if (value !== undefined) out[name] = ofFiles(step.action) ? nameOf(step.action, name, value) : value;
  const kind = step.args["tagKind"];
  if (kind !== undefined) out["tagKindWord"] = textFor(`tags.kindWord.${kind}`) ?? kind;
  const groups = Number(step.args["groups"]);
  if (Number.isFinite(groups) && groups > 0) out["groups"] = groups;
  const counted = Number(step.args["count"]);
  out["count"] = Number.isFinite(counted) && counted > 0 ? counted : step.files;
  return out;
}

/** Two tags at once, both named (board 64): the action that names them. */
const TWO: Readonly<Record<string, string>> = { "tags.addMany": "tags.addTwo", "tags.offMany": "tags.offTwo" };

/** The key of a step's label: its action, for favourites its own words, two tags at once both named (board 64), and an assistant's step naming the program (board 106). */
export function labelKey(step: Step): string {
  if (step.args["builtin"] === "favourites") return `undo.step.${step.action}.favourites`;
  const two = TWO[step.action];
  let action = two !== undefined && step.args["tags"] === "2" && step.args["second"] ? two : step.action;
  if (action === "nsfw.dirs" && Number(step.args["count"]) > 1) action = "nsfw.dirsMany"; // one folder by its name
  if (action === "group.end" && step.files > 1) action = "group.endMany";
  return step.args["by"] === "mcp" ? `undo.step.mcp.${action}` : `undo.step.${action}`;
}

/** A step's label in its own words for the state it left, when the catalogue has them: "Recognise by face is on for …" (board 214). */
function labelOfState(step: Step, values: Record<string, string | number>): string | undefined {
  const state = step.args["state"] ?? step.args["on"]; // a mark put on or taken off (nsfw.files, nsfw.dirs)
  return state === undefined ? undefined : textFor(`${labelKey(step)}.${state}`, values);
}

/** What a step did, as one sentence: "Added "rim light" to 500 files", "Claude Desktop added "cat" to 12 files", "dead-links: Added "cat" to 3 files" for an extension's. */
export function stepText(step: Step): string {
  const values = valuesOf(step);
  const text =
    labelOfState(step, values) ?? textFor(labelKey(step), values) ?? t("undo.step.other", { count: step.files });
  const extension = step.args["by"] === "extension" ? step.args["extension"] : undefined;
  return extension ? t("undo.step.extension", { extension, step: text }) : text;
}

/** When a step was made, as the history's first column says it: the time today, "Yesterday", else the day. */
export function whenText(ms: number, now = Date.now()): string {
  const day = dayFrom(ms, now);
  if (day === "today") return formatTime(ms);
  return day === "yesterday" ? t("history.yesterday") : formatDayMonth(ms);
}

/** A text cut to at most `max` characters, with an ellipsis where it was cut. */
export function cut(text: string, max: number): string {
  return text.length <= max ? text : `${text.slice(0, max - 1).trimEnd()}…`;
}

/** The menu's entry for Ctrl+Z: "Undo: added …", or "Nothing to undo". */
export function undoEntry(h: UndoHistory | null): string {
  const step = h?.undo;
  if (!step || step.id === 0) return t("undo.menu.nothingToUndo");
  return t("undo.menu.undo", { step: cut(inside(stepText(step)), MENU_CHARS) });
}

/** The menu's entry for Ctrl+Y: "Redo: moved …", or "Nothing to redo". */
export function redoEntry(h: UndoHistory | null): string {
  const step = h?.redo;
  if (!step || step.id === 0) return t("undo.menu.nothingToRedo");
  return t("undo.menu.redo", { step: cut(inside(stepText(step)), MENU_CHARS) });
}

/** What the history says of a step's state: done, undone, or why it can't be or couldn't be undone. */
export function stateText(step: Step): string {
  if (!step.undoable) return textFor(`undo.state.cannot.${step.reason}`) ?? t("undo.state.cannot.other");
  if (step.state === "blocked") return textFor(`undo.state.blocked.${step.reason}`) ?? t("undo.state.blocked.other");
  if (step.hasResult) return step.state === "undone" ? t("undo.state.undoneKept") : t("undo.state.doneKept");
  return step.state === "undone" ? t("undo.state.undone") : t("undo.state.done");
}

/** The kind of rows a step changed, for "Couldn't undo: the tags changed since". */
export function rowsOf(action: string): "tags" | "collections" | "views" | "notes" | "other" {
  const head = action.slice(0, action.indexOf("."));
  if (head === "tags" || head === "tag" || head === "review") return "tags";
  if (head === "collection") return "collections";
  if (head === "view") return "views";
  return action === "file.note" ? "notes" : "other";
}

/** The toast of an undo or a redo that changed nothing, by its reason. */
export function refusedText(step: Step, reason: string): string {
  if (reason === "changed") return t(`undo.refused.changed.${rowsOf(step.action)}`);
  return textFor(`undo.refused.${reason}`) ?? t("undo.refused.other");
}

/** The reason most of the files left share. */
export function mostLeftFor(left: readonly UndoLeft[]): string {
  const counts = new Map<string, number>();
  for (const f of left) counts.set(f.reason, (counts.get(f.reason) ?? 0) + 1);
  return [...counts.entries()].sort((a, b) => b[1] - a[1])[0]?.[0] ?? "failed";
}

/** The toast of a file step undone in part: what was turned, in the sentence of why the rest was left. */
export function partlyText(step: Step, done: number, left: readonly UndoLeft[]): string {
  const counts = { done, count: done + left.length };
  const turned = textFor(`undo.partly.done.${step.action}`, counts) ?? t("undo.partly.done.other", counts);
  const values = { turned, count: left.length };
  return textFor(`undo.partly.why.${mostLeftFor(left)}`, values) ?? t("undo.partly.why.failed", values);
}

/** Why one file was left, in a few words, for the list "Show them" opens. */
export const leftText = (reason: string): string => textFor(`undo.left.${reason}`) ?? t("undo.left.failed");
