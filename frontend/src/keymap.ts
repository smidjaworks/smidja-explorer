// The keys that work anywhere in the browser, as the key map draws them
// (design board 13, docs/wails.md), and those of the viewer and of each tool
// tab. Pure: a key press in, a command out. The keys that move the cursor
// through the files belong to the grid itself, and Enter and Space to the
// list of files.

export type Command =
  | "back"
  | "forward"
  | "up"
  | "refresh"
  | "selectAll"
  | "clearSelection"
  | "copyPath"
  | "reveal"
  | "delete"
  | "rename"
  | "newFolder"
  | "importHere"
  | "cut"
  | "copy"
  | "paste"
  | "pasteInto"
  | "tags"
  | "filter"
  | "address"
  | "bigger"
  | "smaller"
  | "view.grid"
  | "view.list"
  | "view.details"
  | "view.cards"
  | "groupPrevious"
  | "groupNext"
  | "togglePin"
  | "favourite"
  | "saveView"
  | "similar"
  | "palette";

/** True while the keys go into a text: there Backspace deletes and Ctrl+A selects the text. */
export function isTyping(target: EventTarget | null): boolean {
  if (target instanceof HTMLInputElement || target instanceof HTMLTextAreaElement) return true;
  return target instanceof HTMLElement && target.isContentEditable;
}

/** What of a keyboard event the map reads. */
export interface KeyPress {
  key: string;
  ctrlKey: boolean;
  altKey: boolean;
  shiftKey: boolean;
  /** The Windows key; the maps leave it out, a tab's keys may not take it. */
  metaKey?: boolean;
}

type Held = "" | "ctrl" | "alt" | "alt+shift" | "ctrl+shift" | "shift";

const keys: Readonly<Record<string, Command>> = {
  "alt+ArrowLeft": "back",
  "alt+ArrowRight": "forward",
  "alt+ArrowUp": "up",
  Backspace: "back",
  F5: "refresh",
  Escape: "clearSelection",
  Delete: "delete",
  F2: "rename",
  t: "tags",
  "ctrl+a": "selectAll",
  "ctrl+e": "reveal",
  "ctrl+k": "filter",
  "ctrl+l": "address",
  "ctrl+=": "bigger",
  "ctrl++": "bigger",
  "ctrl+shift++": "bigger",
  "ctrl+-": "smaller",
  "ctrl+shift+c": "copyPath",
  "ctrl+shift+n": "newFolder",
  "ctrl+i": "importHere", // import a folder here, with tags (board 90)
  "ctrl+x": "cut",
  "ctrl+c": "copy",
  "ctrl+v": "paste",
  "ctrl+1": "view.grid",
  "ctrl+2": "view.list",
  "ctrl+3": "view.details",
  "ctrl+4": "view.cards", // after the three it had before Cards (board 115)
  "ctrl+ArrowUp": "groupPrevious",
  "ctrl+ArrowDown": "groupNext",
  "ctrl+d": "togglePin",
  s: "favourite",
  "ctrl+s": "saveView",
  "shift+s": "similar", // find similar (board 25); S alone is favourites (board 41)
  "shift+c": "palette", // like this palette (board 80); Ctrl+Shift+C copies the path
};

/** The keys held with it, or undefined for a combination the map has no keys for. */
function held({ ctrlKey, altKey, shiftKey }: KeyPress): Held | undefined {
  if (altKey) return ctrlKey ? undefined : shiftKey ? "alt+shift" : "alt";
  if (ctrlKey) return shiftKey ? "ctrl+shift" : "ctrl";
  return shiftKey ? "shift" : "";
}

export type TabCommand =
  | "tab.new"
  | "tab.close"
  | "tab.next"
  | "tab.previous"
  | "tab.settings"
  | "tab.descriptions"
  | "tab.queue"
  | "tab.review"
  | "tab.tags"
  | "tab.duplicates"
  | "tab.history"
  | "app.quit"
  | "edit.undo"
  | "edit.redo";

/** The keys of the tabs, those that open the settings', the Descriptions (board 96), the Queue's tab (board 110) and Review, Tags, Duplicates and History (board 130), Quit (board 33), and undo and redo (board 42). They work on every tab, the settings' too. */
const tabKeys: Readonly<Record<string, TabCommand>> = {
  "ctrl+t": "tab.new",
  "ctrl+w": "tab.close",
  "ctrl+Tab": "tab.next",
  "ctrl+shift+Tab": "tab.previous",
  "ctrl+,": "tab.settings",
  "ctrl+shift+d": "tab.descriptions", // Ctrl+D pins (board 34)
  "ctrl+j": "tab.queue", // as a browser's downloads (board 110)
  "ctrl+shift+r": "tab.review", // the tools' keys (board 130)
  "ctrl+shift+t": "tab.tags",
  "ctrl+shift+u": "tab.duplicates", // Ctrl+Shift+D is Descriptions
  "ctrl+h": "tab.history",
  "ctrl+q": "app.quit",
  "ctrl+z": "edit.undo",
  "ctrl+y": "edit.redo",
  "ctrl+shift+z": "edit.redo",
};

/** A key of the Queue's sections (board 110): the section before or after, or between the list of sections and the page. */
export type QueueCommand = "section.previous" | "section.next" | "section.focus";

/** Ctrl+Up and Ctrl+Down move between the Queue's sections, as between date groups; F6 between its list and its page. */
const queueKeys: Readonly<Record<string, QueueCommand>> = {
  "ctrl+ArrowUp": "section.previous",
  "ctrl+ArrowDown": "section.next",
  F6: "section.focus",
};

/** The Queue's command a key press asks for, or undefined. */
export const queueCommandFor = (press: KeyPress): QueueCommand | undefined => lookup(queueKeys, press);

/** The tab commands a text field keeps for itself: there Ctrl+Z and Ctrl+Y are the field's own undo. */
const fieldOwns: ReadonlySet<TabCommand> = new Set<TabCommand>(["edit.undo", "edit.redo"]);

/** The command a press asks for in a map that names presses as nameOf does, or undefined when the map does not have it. */
export function lookup<C>(map: Readonly<Record<string, C>>, press: KeyPress): C | undefined {
  const name = nameOf(press);
  return name !== undefined && Object.hasOwn(map, name) ? map[name] : undefined;
}

/** The command a key press asks for, or undefined when it is not in the map. */
export const commandFor = (press: KeyPress): Command | undefined => lookup(keys, press);

/** The tab command a key press asks for, or undefined. */
export const tabCommandFor = (press: KeyPress): TabCommand | undefined => lookup(tabKeys, press);

/** The tab command a key press asks for where it was pressed: undo and redo are left to a text field. */
export function tabCommandAt(press: KeyPress, target: EventTarget | null): TabCommand | undefined {
  const command = tabCommandFor(press);
  return command !== undefined && fieldOwns.has(command) && isTyping(target) ? undefined : command;
}

/** The press as the maps name it, such as ctrl+shift+c; undefined for keys held together that no map uses. */
function nameOf(press: KeyPress): string | undefined {
  const with_ = held(press);
  if (with_ === undefined) return undefined;
  // A letter comes in capitals while Shift or Caps Lock is on.
  const key = press.key.length === 1 ? press.key.toLowerCase() : press.key;
  return with_ === "" ? key : `${with_}+${key}`;
}

/** Alt+1 to Alt+9 (board 34): the number of the pin to open, or undefined for any other press. */
export function pinNumberFor(press: KeyPress): number | undefined {
  const name = nameOf(press);
  const digit = name?.match(/^alt\+([1-9])$/)?.[1];
  return digit === undefined ? undefined : Number(digit);
}

// ---- the viewer (boards 3 and 35) ----

/** What a key asks of the viewer while it is open. The keys above are not the viewer's, but the tabs' are. */
export type ViewerCommand =
  | "previous"
  | "next"
  | "stepUp"
  | "stepDown"
  | "fit"
  | "fill"
  | "full"
  | "zoomIn"
  | "zoomOut"
  | "turnRight"
  | "turnLeft"
  | "flipX"
  | "flipY"
  | "grey"
  | "navigator"
  | "faces"
  | "fullScreen"
  | "back"
  | "delete"
  | "tag"
  | "confirmAll"
  | "favourite"
  | "similar"
  | "palette";

const viewerKeys: Readonly<Record<string, ViewerCommand>> = {
  ArrowLeft: "previous",
  ArrowRight: "next",
  ArrowUp: "stepUp", // the sequence's step before (board 117, D7)
  ArrowDown: "stepDown",
  f: "fit",
  "0": "fit",
  "shift+f": "fill",
  "1": "full",
  "+": "zoomIn",
  "=": "zoomIn",
  "-": "zoomOut",
  "ctrl+=": "zoomIn",
  "ctrl++": "zoomIn",
  "ctrl+-": "zoomOut",
  r: "turnRight",
  "shift+r": "turnLeft",
  h: "flipX",
  v: "flipY",
  g: "grey",
  n: "navigator",
  p: "faces", // the faces on the picture (board 147); F is Fit
  F11: "fullScreen",
  Enter: "fullScreen",
  Escape: "back",
  Delete: "delete",
  t: "tag",
  a: "confirmAll",
  s: "favourite",
  "shift+s": "similar", // find similar (board 25)
  "shift+c": "palette", // like this palette (board 80)
};

/**
 * The names the viewer's map may know a press by, the closest first. Shift
 * counts only with a letter, and a letter the map has no Shift for is the
 * letter: + is Shift and = on many keyboards. Ctrl counts only with a key
 * that is not a letter, so Ctrl and a letter stay the tabs'. Alt is never
 * the viewer's.
 */
function viewerNames({ key, ctrlKey, altKey, shiftKey }: KeyPress): string[] {
  if (altKey) return [];
  const letter = key.length === 1 && key.toLowerCase() !== key.toUpperCase();
  const name = letter ? key.toLowerCase() : key;
  if (ctrlKey) return letter ? [] : [`ctrl+${name}`];
  if (shiftKey && key.length > 1) return []; // Shift+Delete deletes for good in Explorer; the app has no such thing (ADR 0033)
  return shiftKey && letter ? [`shift+${name}`, name] : [name];
}

/** The command a key asks of the viewer, or undefined when it is not the viewer's. */
export function viewerCommandFor(press: KeyPress): ViewerCommand | undefined {
  const name = viewerNames(press).find((n) => Object.hasOwn(viewerKeys, n));
  return name === undefined ? undefined : viewerKeys[name];
}

// ---- the review screen (board 4) ----

/** What a key asks of the review screen: its key hints, and find similar (board 71). The arrow keys move through the files in the grid itself. */
export type ReviewCommand = "tick" | "confirm" | "reject" | "nextGroup" | "previousGroup" | "open" | "similar";

const reviewKeys: Readonly<Record<string, ReviewCommand>> = {
  " ": "tick",
  a: "confirm",
  r: "reject",
  j: "nextGroup",
  k: "previousGroup",
  Enter: "open",
  "shift+s": "similar",
};

/** The command a key asks of the review screen, or undefined. Only a key pressed alone counts, but Shift+S; Ctrl and Alt stay the tabs'. */
export function reviewCommandFor(press: KeyPress): ReviewCommand | undefined {
  return withoutWindows(lookup(reviewKeys, press), press, ["similar"]);
}

// ---- Images for a tag (board 27) ----

/** What a key asks of Images for a tag, as of Review's files (board 113, D5, board 134): tick the file under the cursor, tick every file, confirm or reject, open it, find similar. */
export type TagMatchCommand = "tick" | "tickAll" | "confirm" | "reject" | "open" | "similar";

const tagMatchKeys: Readonly<Record<string, TagMatchCommand>> = {
  " ": "tick",
  "ctrl+a": "tickAll",
  a: "confirm",
  r: "reject",
  Enter: "open",
  "shift+s": "similar",
};

/** The command a key asks of Images for a tag; none with the Windows key. */
export const tagMatchCommandFor = (press: KeyPress): TagMatchCommand | undefined =>
  withoutWindows(lookup(tagMatchKeys, press), press);

// ---- the tool tabs ----

/** The command, unless the Windows key is held and the command does not take it: those `refused`, or any when none are named. */
function withoutWindows<C>(command: C | undefined, press: KeyPress, refused?: readonly C[]): C | undefined {
  if (!press.metaKey || command === undefined) return command;
  return refused === undefined || refused.includes(command) ? undefined : command;
}

/** The key alone, whatever is held with it: for the keys of a list that act the same with Ctrl, Alt or Shift. */
const alone = ({ key }: KeyPress): KeyPress => ({ key, ctrlKey: false, altKey: false, shiftKey: false });

/** Up and Down through a list: the file log's entries, the batches. */
export type ListCommand = "previous" | "next";

const listKeys: Readonly<Record<string, ListCommand>> = { ArrowUp: "previous", ArrowDown: "next" };

/** The command a key asks of the file log (board 62), with whatever held: Up and Down choose an entry. */
export const fileLogCommandFor = (press: KeyPress): ListCommand | undefined => lookup(listKeys, alone(press));

/** What a key asks of the Batches tab (board 52). */
export type BatchesCommand = ListCommand | "find" | "open" | "rename";

const batchesKeys: Readonly<Record<string, BatchesCommand>> = { ...listKeys, Enter: "open", F2: "rename", k: "find" };

/** The command a key asks of the Batches tab, with whatever held: Up and Down choose, Enter opens (Ctrl in a new tab), F2 renames; Ctrl+K finds, K alone is nothing. */
export function batchesCommandFor(press: KeyPress): BatchesCommand | undefined {
  const command = lookup(batchesKeys, alone(press));
  return command === "find" && !press.ctrlKey ? undefined : command;
}

/** Enter in the History tab (board 62), with whatever held: the import chosen shows its result. */
export const historyCommandFor = (press: KeyPress): "showResult" | undefined => lookup(historyKeys, alone(press));

const historyKeys: Readonly<Record<string, "showResult">> = { Enter: "showResult" };

/** Ctrl+N alone in the tag manager: "New tag" (board 49, Q1). */
export const tagManagerCommandFor = (press: KeyPress): "newTag" | undefined =>
  withoutWindows(lookup(tagManagerKeys, press), press);

const tagManagerKeys: Readonly<Record<string, "newTag">> = { "ctrl+n": "newTag" };

/**
 * What a key asks of the duplicates (boards 51 and 107): the keys move
 * through the copies of the group shown as in the browse grid (alone they
 * pick the copy, with Shift they stretch the run, with Ctrl they move the
 * keys only), Ctrl+A and Ctrl+Space pick, K, Delete and N answer the copies
 * picked, Enter opens, Shift+S finds similar (board 71).
 */
export type DupesCommand =
  | "previousCopy"
  | "nextCopy"
  | "copyAbove"
  | "copyBelow"
  | "pickAll"
  | "togglePick"
  | "keep"
  | "bin"
  | "notDuplicate"
  | "open"
  | "similar";

/** The four arrows, alone, with Shift and with Ctrl. */
function dupesMoves(): Record<string, DupesCommand> {
  const arrows: Readonly<Record<string, DupesCommand>> = {
    ArrowLeft: "previousCopy",
    ArrowRight: "nextCopy",
    ArrowUp: "copyAbove",
    ArrowDown: "copyBelow",
  };
  const out: Record<string, DupesCommand> = {};
  for (const [key, command] of Object.entries(arrows)) {
    for (const name of [key, `shift+${key}`, `ctrl+${key}`]) out[name] = command;
  }
  return out;
}

const dupesKeys: Readonly<Record<string, DupesCommand>> = {
  ...dupesMoves(),
  "ctrl+a": "pickAll",
  " ": "togglePick",
  "ctrl+ ": "togglePick",
  k: "keep",
  Delete: "bin",
  n: "notDuplicate",
  Enter: "open",
  "shift+s": "similar",
};

/** The command a key asks of the duplicates: a key alone, or Shift+S; none with the Windows key. */
export const dupesCommandFor = (press: KeyPress): DupesCommand | undefined =>
  withoutWindows(lookup(dupesKeys, press), press);

/**
 * What a key asks of the Sequences tab (board 125): Up and Down, or J and
 * K as in Review, choose a sequence, Left and Right a step; A and R answer
 * as Review's confirm and reject; Delete is Not a step of this for the
 * step under the keys; Enter opens the film.
 */
export type SequencesCommand =
  "previous" | "next" | "previousStep" | "nextStep" | "confirm" | "reject" | "notStep" | "open";

const sequencesKeys: Readonly<Record<string, SequencesCommand>> = {
  ArrowUp: "previous",
  ArrowDown: "next",
  k: "previous",
  j: "next",
  ArrowLeft: "previousStep",
  ArrowRight: "nextStep",
  a: "confirm",
  r: "reject",
  Delete: "notStep",
  Enter: "open",
};

/** The command a key asks of the Sequences tab: a key alone; none with the Windows key. */
export const sequencesCommandFor = (press: KeyPress): SequencesCommand | undefined =>
  withoutWindows(lookup(sequencesKeys, press), press);

/** What a key asks of the look-alike groups (board 11): select all, Space and Ctrl+Space pick the file under the cursor (board 113, D2), open the file, find similar, why it is here (board 64), Tags and favourites on the files picked (board 112). */
export type LookalikesCommand = "selectAll" | "toggle" | "open" | "similar" | "why" | "tags" | "favourite";

const lookalikesKeys: Readonly<Record<string, LookalikesCommand>> = {
  "ctrl+a": "selectAll",
  " ": "toggle",
  "ctrl+ ": "toggle",
  Enter: "open",
  "shift+Enter": "open",
  "alt+Enter": "open",
  "alt+shift+Enter": "open",
  "shift+s": "similar",
  i: "why",
  "shift+i": "why",
  t: "tags",
  s: "favourite",
};

/** The command a key asks of the look-alike groups; Shift+S and I do not take the Windows key. */
export const lookalikesCommandFor = (press: KeyPress): LookalikesCommand | undefined =>
  withoutWindows(lookup(lookalikesKeys, press), press, ["similar", "why", "tags", "favourite"]);

/** What a key asks of a find similar tab (board 25): open the first file, select all, Space and Ctrl+Space pick the file under the cursor (board 113, D2), find again from those selected, like the palette of the first (board 80), Tags and favourites on the files picked (board 112). */
export type SimilarCommand = "open" | "selectAll" | "toggle" | "findAgain" | "palette" | "tags" | "favourite";

const similarKeys: Readonly<Record<string, SimilarCommand>> = {
  Enter: "open",
  "shift+Enter": "open",
  "ctrl+a": "selectAll",
  " ": "toggle",
  "ctrl+ ": "toggle",
  "shift+s": "findAgain",
  "shift+c": "palette",
  t: "tags",
  s: "favourite",
};

/** The command a key asks of a find similar tab. */
export const similarCommandFor = (press: KeyPress): SimilarCommand | undefined => lookup(similarKeys, press);
