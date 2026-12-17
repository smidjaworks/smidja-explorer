// From a key press and the scope that has the keys to a command, by the
// bindings of the registry's tables (commands.ts, design board 13). Pure: a
// press in, a command's id out. The keys that move the cursor through the
// files belong to the grid itself, and Enter and Space to the list of files.

import { definition, idsOf, isCommand, keysOf, rulesOf, type CommandId, type Scope } from "./commands";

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
  /** The physical key (Digit1): a digit is read by it, whatever the layout types there. */
  code?: string;
}

/**
 * The press with a key of the number row read as its digit. On a Czech
 * keyboard the row types + ě š č ř ž ý á í é and the digits with Shift, so
 * a digit is the key's place: alone it is the digit, and Shift that typed
 * the digit is not held. Shift typing anything else (! on a US keyboard)
 * stays as it was.
 */
function physical(press: KeyPress): KeyPress {
  const digit = press.code?.match(/^Digit([0-9])$/)?.[1];
  if (digit === undefined) return press;
  if (press.key === digit) return { ...press, shiftKey: false };
  return press.shiftKey ? press : { ...press, key: digit };
}

type Held = "" | "ctrl" | "alt" | "alt+shift" | "ctrl+shift" | "shift";

/** The keys held with it, or undefined for a combination no binding has. */
function held({ ctrlKey, altKey, shiftKey }: KeyPress): Held | undefined {
  if (altKey) return ctrlKey ? undefined : shiftKey ? "alt+shift" : "alt";
  if (ctrlKey) return shiftKey ? "ctrl+shift" : "ctrl";
  return shiftKey ? "shift" : "";
}

/** The press as a binding names it, such as ctrl+shift+c; undefined for keys held together that no binding uses. */
function nameOf(press: KeyPress): string | undefined {
  const with_ = held(press);
  if (with_ === undefined) return undefined;
  // A letter comes in capitals while Shift or Caps Lock is on.
  const key = press.key.length === 1 ? press.key.toLowerCase() : press.key;
  return with_ === "" ? key : `${with_}+${key}`;
}

/**
 * The names the viewer's bindings may know a press by, the closest first.
 * Shift counts only with a letter, and a letter the scope has no Shift for
 * is the letter: + is Shift and = on many keyboards. Ctrl counts only with
 * a key that is not a letter, so Ctrl and a letter stay the tabs'. Alt is
 * never the viewer's.
 */
function viewerNames({ key, ctrlKey, altKey, shiftKey }: KeyPress): string[] {
  if (altKey) return [];
  const letter = key.length === 1 && key.toLowerCase() !== key.toUpperCase();
  const name = letter ? key.toLowerCase() : key;
  if (ctrlKey) return letter ? [] : [`ctrl+${name}`];
  if (shiftKey && key.length > 1) return [`shift+${key}`]; // never the key alone: Shift+Delete deletes for good in Explorer; the app has no such thing (ADR 0033)
  return shiftKey && letter ? [`shift+${name}`, name] : [name];
}

/** The names a loose scope may know a press by: the key with Ctrl while it is held, then the key alone, whatever else is held. */
function looseNames({ key, ctrlKey }: KeyPress): string[] {
  const name = key.length === 1 ? key.toLowerCase() : key;
  return ctrlKey ? [`ctrl+${name}`, name] : [name];
}

/** The names a scope may know a press by, the closest first. */
function namesIn(scope: Scope, press: KeyPress): string[] {
  const match = rulesOf(scope).match;
  if (match === "viewer") return viewerNames(press);
  if (match === "loose") return looseNames(press);
  const name = nameOf(press);
  return name === undefined ? [] : [name];
}

const bound = new Map<Scope, ReadonlyMap<string, string>>();

/** A scope's bindings: each to the id of its command. Built once from the registry's table. */
function bindingsOf(scope: Scope): ReadonlyMap<string, string> {
  let map = bound.get(scope);
  if (map === undefined) {
    map = new Map(idsOf(scope).flatMap((id) => keysOf(scope, id).map((key): [string, string] => [key, id])));
    bound.set(scope, map);
  }
  return map;
}

/** Whether a command does not take the Windows key. */
function refusesWindows(scope: Scope, id: string): boolean {
  const refused = rulesOf(scope).noWindows;
  return refused === "all" || (refused?.includes(id) ?? false);
}

/** The command a key press asks for in a scope, or undefined when the scope has no binding for it. */
export function commandFor<S extends Scope>(scope: S, typed: KeyPress): CommandId<S> | undefined {
  const bindings = bindingsOf(scope);
  const press = physical(typed);
  const id = namesIn(scope, press)
    .map((name) => bindings.get(name))
    .find((found) => found !== undefined);
  if (id === undefined || !isCommand(scope, id)) return undefined;
  return press.metaKey && refusesWindows(scope, id) ? undefined : id;
}

/** The command a key press asks for where it was pressed: a command a text field keeps for itself (its own undo and redo) is left to the field. */
export function commandAt<S extends Scope>(
  scope: S,
  press: KeyPress,
  target: EventTarget | null,
): CommandId<S> | undefined {
  const id = commandFor(scope, press);
  return id !== undefined && definition(scope, id).fields && isTyping(target) ? undefined : id;
}

/** Alt+1 to Alt+9 (board 34): the number of the pin to open, or undefined for any other press. */
export function pinNumberFor(press: KeyPress): number | undefined {
  const name = nameOf(physical(press));
  const digit = name?.match(/^alt\+([1-9])$/)?.[1];
  return digit === undefined ? undefined : Number(digit);
}
