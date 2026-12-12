// A command of the registry (commands.ts) as a line of a menu: its label,
// the key beside it and whether it is greyed come from the registry, and
// the menu runs the one chosen with `run`. A menu is a list of these, with
// a rule or a submenu between them where it has one.

import { definition, enabled, type CommandId, type On, type Scope } from "../commands";
import { hintOf, labelOf } from "../commandtext";
import { t } from "../i18n";
import type { MenuItem } from "../ui";

/** How a line is drawn where its menu says more than the registry does. */
export interface LineLook {
  /** The menu's own words for the command here ("Copy path of this folder"). */
  label?: string;
  /** Another key or text at the right, or false: drawn without its key. */
  hint?: string | false;
  /** Why the line is greyed, in muted words at the right in place of its key (Menu's `reason`). */
  reason?: string;
  /** Drawn highlighted, and where the focus starts: the command Enter would run. */
  active?: boolean;
  /** For a line that destroys something. */
  danger?: boolean;
  /** An on/off line: pressed in while true (Menu's `toggle`). Left out for a plain command. */
  checked?: boolean;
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
  const hint = look.hint === false || look.reason !== undefined ? undefined : (look.hint ?? hintOf(scope, id));
  const off = look.disabled ?? !enabled(scope, id, ...on);
  return {
    label: look.label ?? labelOf(scope, id, ...on),
    ...(hint === undefined ? {} : { hint }),
    ...(look.reason === undefined ? {} : { reason: look.reason }),
    ...(look.active ? { active: true } : {}),
    ...(look.danger ? { danger: true } : {}),
    ...(look.checked === undefined ? {} : { toggle: true, checked: look.checked }),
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

/** A command as a line where the menu itself knows what it is on: the label and the key of its table, greyed only as the menu says. */
export function tableItem<S extends Scope>(scope: S, id: CommandId<S>, look: LineLook = {}): MenuItem<CommandId<S>> {
  const hint = look.hint === false || look.reason !== undefined ? undefined : (look.hint ?? hintOf(scope, id));
  return {
    value: id,
    label: look.label ?? t(definition(scope, id).label),
    ...(hint === undefined ? {} : { hint }),
    ...(look.reason === undefined ? {} : { reason: look.reason }),
    ...(look.active ? { active: true } : {}),
    ...(look.danger ? { danger: true } : {}),
    ...(look.checked === undefined ? {} : { toggle: true, checked: look.checked }),
    ...(look.disabled ? { disabled: true } : {}),
  };
}
