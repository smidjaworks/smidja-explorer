// What a command is in the registry's tables (commands.ts): what it is
// called, the keys that ask for it, and how its scope reads a key press.
// Pure: the tables name catalogue keys and bindings, nothing else.

import type { MessageArgs, MessageKey } from "../i18n";

/** A key of the catalogue whose message takes no values: a command's label is one. */
export type PlainKey = { [K in MessageKey]: MessageArgs<K> extends [] ? K : never }[MessageKey];

/**
 * One command of a scope. A binding is written as the key map reads a
 * press: what is held (`alt+`, `alt+shift+`, `ctrl+`, `ctrl+shift+`,
 * `shift+`), then the key as the browser names it, a letter in lower case.
 */
export interface Definition {
  /** What the command is called where nothing says it otherwise. */
  readonly label: PlainKey;
  /** The keys that ask for it in its scope; none for a command of the menus alone. */
  readonly keys?: readonly string[];
  /**
   * The key written beside it, where that is not its first key: the form
   * the key help writes (Ctrl + for Ctrl =), or a key the list under the
   * cursor answers itself (Enter in the grid).
   */
  readonly hint?: string;
  /** Left to a text field while the keys go into one: the field's own undo and redo. */
  readonly fields?: true;
}

/** The commands of one scope, in the order the registry lists them. */
export type Table = Readonly<Record<string, Definition>>;

/** Keeps a table's ids and holds every command to Definition. */
export function table<const T extends Table>(commands: T): T {
  return commands;
}

/**
 * How a scope reads a press.
 * - `exact`: the press is the binding, with just what it names held.
 * - `viewer`: Shift counts only with a letter, and a letter without a Shift
 *   binding is the letter; Ctrl counts only with a key that is not a
 *   letter; Alt is never the scope's.
 * - `loose`: the key, whatever is held with it; a binding that names Ctrl
 *   needs Ctrl.
 */
export type Match = "exact" | "viewer" | "loose";

/** The rules of a scope. */
export interface Rules {
  readonly match: Match;
  /** The commands that do not take the Windows key: all of them, or those named; none when left out. */
  readonly noWindows?: "all" | readonly string[];
}
