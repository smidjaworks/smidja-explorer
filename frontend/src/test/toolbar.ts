// The toolbar's menus (board 168) as a test uses them: open the menu by its
// button's name, then read or press a line of it.

import { fireEvent, screen, within } from "@testing-library/preact";

/** Opens the toolbar's menu whose button is named `menu` and returns the menu. */
export async function openMenu(menu: string | RegExp): Promise<HTMLElement> {
  fireEvent.click(await screen.findByRole("button", { name: menu }));
  return screen.findByRole("menu", { name: menu });
}

/** A line's name starts with its label; its key, when it has one, follows. */
const startsWith = (label: string): RegExp => new RegExp(`^${label.replace(/[.*+?^${}()|[\]\\]/g, "\\$&")}`);

/** A line of the menu open now, a choice, a switch or a command, by its label. */
export function menuLine(menu: HTMLElement, name: string): HTMLElement {
  const roles = ["menuitem", "menuitemradio", "menuitemcheckbox"] as const;
  const line = roles.flatMap((role) => within(menu).queryAllByRole(role, { name: startsWith(name) }))[0];
  if (line === undefined) throw new Error(`no line named ${name}`);
  return line;
}

/** Opens a menu of the toolbar and presses one of its lines. */
export async function chooseIn(menu: string | RegExp, line: string): Promise<void> {
  fireEvent.click(menuLine(await openMenu(menu), line));
}

/** Whether a line of a toolbar's menu is checked: opens the menu, reads the line, and closes it with Escape. */
export async function isChecked(menu: string | RegExp, line: string): Promise<boolean> {
  const open = await openMenu(menu);
  const checked = menuLine(open, line).getAttribute("aria-checked") === "true";
  fireEvent.keyDown(open, { key: "Escape" });
  return checked;
}
