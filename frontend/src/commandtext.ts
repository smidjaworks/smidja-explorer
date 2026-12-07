// A command of the registry (commands.ts) in words: its label and the key
// written beside it, in the language shown. Call these while drawing, as
// `t` is called, so the text follows the language.

import { definition, hintKey, ownLabel, type CommandId, type On, type Scope } from "./commands";
import { formatChoices, formatKey, formatKeyParts, formatKeys, t } from "./i18n";

/** What a command is called: what it says of itself for what it is on, else its table's label. */
export function labelOf<S extends Scope>(scope: S, id: CommandId<S>, ...on: On<S>): string {
  return ownLabel(scope, id, ...on) ?? t(definition(scope, id).label);
}

/** The key written beside a command, as "Ctrl Shift C"; undefined for a command without a key. */
export function hintOf<S extends Scope>(scope: S, id: CommandId<S>): string | undefined {
  const key = hintKey(scope, id);
  return key === undefined ? undefined : formatKey(key);
}

/** A tooltip: the text with the command's key after it, "Turn left (Shift R)"; the text alone for a command without a key. */
export function titleWith<S extends Scope>(text: string, scope: S, id: CommandId<S>): string {
  const key = hintOf(scope, id);
  return key === undefined ? text : t("command.title", { label: text, key });
}

/** A command's tooltip: its label with its key after it. */
export function titleOf<S extends Scope>(scope: S, id: CommandId<S>, ...on: On<S>): string {
  return titleWith(labelOf(scope, id, ...on), scope, id);
}

/** The key of a command as a strip of key hints draws it, one text per key: ["Ctrl", "K"]; none for a command without a key. */
export function hintPartsOf<S extends Scope>(scope: S, id: CommandId<S>): string[] {
  const key = hintKey(scope, id);
  return key === undefined ? [] : formatKeyParts(key);
}

/** The keys of a row of the key help, each a binding or several of which any one will do: "F or 0, 1". */
export function keysText(keys: readonly (string | readonly string[])[]): string {
  return formatKeys(keys.map((key) => (typeof key === "string" ? formatKey(key) : formatChoices(key.map(formatKey)))));
}
