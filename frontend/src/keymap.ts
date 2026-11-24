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
  | "filter"
  | "view.grid"
  | "view.list"
  | "view.details";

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

type Held = "" | "ctrl" | "alt" | "ctrl+shift";

const keys: Readonly<Record<string, Command>> = {
  "alt+ArrowLeft": "back",
  "alt+ArrowRight": "forward",
  "alt+ArrowUp": "up",
  Backspace: "back",
  F5: "refresh",
  Escape: "clearSelection",
  Delete: "delete",
  "ctrl+a": "selectAll",
  "ctrl+e": "reveal",
  "ctrl+k": "filter",
  "ctrl+shift+c": "copyPath",
  "ctrl+1": "view.grid",
  "ctrl+2": "view.list",
  "ctrl+3": "view.details",
};

/** The keys held with it, or undefined for a combination the map has no keys for. */
function held({ ctrlKey, altKey, shiftKey }: KeyPress): Held | undefined {
  if (altKey) return ctrlKey || shiftKey ? undefined : "alt";
  if (ctrlKey) return shiftKey ? "ctrl+shift" : "ctrl";
  return shiftKey ? undefined : "";
}

/** The command a key press asks for, or undefined when it is not in the map. */
export function commandFor(press: KeyPress): Command | undefined {
  const with_ = held(press);
  if (with_ === undefined) return undefined;
  // A letter comes in capitals while Shift or Caps Lock is on.
  const key = press.key.length === 1 ? press.key.toLowerCase() : press.key;
  const name = with_ === "" ? key : `${with_}+${key}`;
  return Object.hasOwn(keys, name) ? keys[name] : undefined;
}
