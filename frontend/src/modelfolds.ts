// The folds of Settings › Models (board 99): each role's "Other choices",
// closed at first and kept per role between runs, in the settings' lists
// under one name, a role's filter "open" while its fold is open.

import * as api from "./api";
import * as problem from "./problem";
import * as boot from "./boot";

/** The list the folds are kept under. */
const LIST = "models.others";
const OPEN = "open";

/** The roles whose "Other choices" are open, as kept. */
const kept = (): Readonly<Record<string, string | undefined>> =>
  boot.info.value?.settings?.lists?.[LIST]?.filters ?? {};

/** Whether a role's "Other choices" are open. */
export const othersOpen = (role: string): boolean => kept()[role] === OPEN;

/** Opens or folds a role's "Other choices" at once, and keeps it. */
export function setOthersOpen(role: string, open: boolean): void {
  const held = boot.info.value;
  if (!held) return;
  const others = Object.entries(kept()).filter((e): e is [string, string] => e[0] !== role && e[1] !== undefined);
  const filters: Record<string, string> = Object.fromEntries(others);
  if (open) filters[role] = OPEN;
  const view: api.ListView = { sort: "", desc: false, filters };
  boot.info.value = { ...held, settings: { ...held.settings, lists: { ...held.settings.lists, [LIST]: view } } };
  api.saveList(LIST, view).catch(problem.complain);
}
