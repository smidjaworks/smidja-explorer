// A command of the registry (commands.ts) as a line of a menu: its label,
// the key beside it and whether it is greyed come from the registry, and
// choosing it runs the command. A menu is a list of these, with a rule or a
// submenu between them where it has one.

import { enabled, run, type CommandId, type On, type Scope } from "../commands";
import { hintOf, labelOf } from "../commandtext";
import type { MenuItem } from "../ui";

/** How a line is drawn where its menu says more than the registry does. */
export interface LineLook {
  /** The menu's own words for the command here ("Copy path of this folder"). */
  label?: string;
  /** Another text at the right (why the line is greyed), or false: drawn without its key. */
  hint?: string | false;
  /** Drawn highlighted, and where the focus starts: the command Enter would run. */
  active?: boolean;
  /** For a line that destroys something. */
  danger?: boolean;
  /** Greyed whatever the registry says: the menu knows more of what it is on. */
  disabled?: boolean;
}

/** The parts of a line the registry gives, under what the menu says of it. */
function drawn<S extends Scope>(
  scope: S,
  id: CommandId<S>,
  look: LineLook,
  on: On<S>,
): Omit<MenuItem<string>, "value"> {
  const hint = look.hint === false ? undefined : (look.hint ?? hintOf(scope, id));
  const off = look.disabled ?? !enabled(scope, id, ...on);
  return {
    label: look.label ?? labelOf(scope, id, ...on),
    ...(hint === undefined ? {} : { hint }),
    ...(look.active ? { active: true } : {}),
    ...(look.danger ? { danger: true } : {}),
    ...(off ? { disabled: true } : {}),
  };
}

/** A command as a line of a menu of its scope: the line's value is the command's id, for `run(scope, id)`. */
export function commandItem<S extends Scope>(
  scope: S,
  id: CommandId<S>,
  look: LineLook = {},
  ...on: On<S>
): MenuItem<CommandId<S>> {
  return { value: id, ...drawn(scope, id, look, on) };
}

/** The lines of one scope in a menu of several: a command's id, and how the menu draws it. */
export type LinesOf<S extends Scope> = (id: CommandId<S>, look?: LineLook) => MenuItem<string>;

/** The command lines of one open menu whose lines are of several scopes: it makes them, and runs the one chosen. */
export interface CommandLines {
  /** The lines of a scope, on what its commands act on. */
  of: <S extends Scope>(scope: S, ...on: On<S>) => LinesOf<S>;
  /** Runs the line of this value; false when the value is no command's line (a submenu's pick). */
  run: (value: string) => boolean;
}

/** The command lines of a menu, as it is drawn now. */
export function commandLines(): CommandLines {
  const runs = new Map<string, () => void>();
  return {
    of:
      (scope, ...on) =>
      (id, look = {}) => {
        const value = `${scope}/${id}`;
        runs.set(value, () => run(scope, id, ...on));
        return { value, ...drawn(scope, id, look, on) };
      },
    run: (value) => {
      const chosen = runs.get(value);
      chosen?.();
      return chosen !== undefined;
    },
  };
}
