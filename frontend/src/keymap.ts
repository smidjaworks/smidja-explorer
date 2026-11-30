// The keys that work anywhere in the browser, as the key map draws them
// (design board 13, docs/wails.md). Pure: a key press in, a command out. The
// keys that move the cursor through the files belong to the grid itself, and
// Enter and Space to the list of files.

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
  | "groupPrevious"
  | "groupNext"
  | "togglePin"
  | "favourite"
  | "saveView"
  | "similar";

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
}

type Held = "" | "ctrl" | "alt" | "ctrl+shift" | "shift";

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
  "ctrl+x": "cut",
  "ctrl+c": "copy",
  "ctrl+v": "paste",
  "ctrl+1": "view.grid",
  "ctrl+2": "view.list",
  "ctrl+3": "view.details",
  "ctrl+ArrowUp": "groupPrevious",
  "ctrl+ArrowDown": "groupNext",
  "ctrl+d": "togglePin",
  s: "favourite",
  "ctrl+s": "saveView",
  "shift+s": "similar", // find similar (board 25); S alone is favourites (board 41)
};

/** The keys held with it, or undefined for a combination the map has no keys for. */
function held({ ctrlKey, altKey, shiftKey }: KeyPress): Held | undefined {
  if (altKey) return ctrlKey || shiftKey ? undefined : "alt";
  if (ctrlKey) return shiftKey ? "ctrl+shift" : "ctrl";
  return shiftKey ? "shift" : "";
}

export type TabCommand =
  "tab.new" | "tab.close" | "tab.next" | "tab.previous" | "tab.settings" | "app.quit" | "edit.undo" | "edit.redo";

/** The keys of the tabs, the one that opens the settings' tab, Quit (board 33), and undo and redo (board 42). They work on every tab, the settings' too. */
const tabKeys: Readonly<Record<string, TabCommand>> = {
  "ctrl+t": "tab.new",
  "ctrl+w": "tab.close",
  "ctrl+Tab": "tab.next",
  "ctrl+shift+Tab": "tab.previous",
  "ctrl+,": "tab.settings",
  "ctrl+q": "app.quit",
  "ctrl+z": "edit.undo",
  "ctrl+y": "edit.redo",
  "ctrl+shift+z": "edit.redo",
};

/** The tab commands a text field keeps for itself: there Ctrl+Z and Ctrl+Y are the field's own undo. */
const fieldOwns: ReadonlySet<TabCommand> = new Set<TabCommand>(["edit.undo", "edit.redo"]);

/** The command a key press asks for, or undefined when it is not in the map. */
export function commandFor(press: KeyPress): Command | undefined {
  const name = nameOf(press);
  return name !== undefined && Object.hasOwn(keys, name) ? keys[name] : undefined;
}

/** The tab command a key press asks for, or undefined. */
export function tabCommandFor(press: KeyPress): TabCommand | undefined {
  const name = nameOf(press);
  return name !== undefined && Object.hasOwn(tabKeys, name) ? tabKeys[name] : undefined;
}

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

// ---- the viewer (boards 5 and 35) ----

/** What a key asks of the viewer while it is open. The keys above are not the viewer's, but the tabs' are. */
export type ViewerCommand =
  | "previous"
  | "next"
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
  | "fullScreen"
  | "back"
  | "delete"
  | "tag"
  | "confirmAll"
  | "favourite"
  | "similar";

const viewerKeys: Readonly<Record<string, ViewerCommand>> = {
  ArrowLeft: "previous",
  ArrowRight: "next",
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
  F11: "fullScreen",
  Enter: "fullScreen",
  Escape: "back",
  Delete: "delete",
  t: "tag",
  a: "confirmAll",
  s: "favourite",
  "shift+s": "similar", // find similar (board 25)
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

/** What a key asks of the review screen: its key hints. The arrow keys move through the files in the grid itself. */
export type ReviewCommand = "tick" | "confirm" | "reject" | "nextGroup" | "previousGroup" | "open";

const reviewKeys: Readonly<Record<string, ReviewCommand>> = {
  " ": "tick",
  a: "confirm",
  r: "reject",
  j: "nextGroup",
  k: "previousGroup",
  Enter: "open",
};

/** The command a key asks of the review screen, or undefined. Only a key pressed alone counts; Ctrl and Alt stay the tabs'. */
export function reviewCommandFor(press: KeyPress): ReviewCommand | undefined {
  if (press.ctrlKey || press.altKey || press.shiftKey) return undefined;
  const key = press.key.length === 1 ? press.key.toLowerCase() : press.key;
  return Object.hasOwn(reviewKeys, key) ? reviewKeys[key] : undefined;
}
