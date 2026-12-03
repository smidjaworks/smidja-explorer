// A sidebar heading's menu (board 103, rule 5): a right click on a
// heading, the menu key or Shift+F10 on it. Move up and Move down move the
// section one place among those shown, Hide hides it, Show a hidden section
// lists them, Sidebar settings opens Settings › Sidebar. The same on every
// heading; a heading with a menu of its own (Library folders, Tags in this
// view) puts these items after its own, under a divider.

import type { JSX } from "preact";
import { t } from "../i18n";
import { menuState } from "../menus";
import * as order from "../sidebarorder";
import { openSettingsAt } from "../tabs";
import { pointOf, under, type MenuEntry, type Point } from "../ui";
import { MenuAt } from "./MenuAt";

/** What the menu does: a move, Hide, a hidden section shown again, or Settings › Sidebar. */
export type SectionCommand = "up" | "down" | "hide" | "settings" | `show.${order.Section}`;

/** The heading whose menu is open, and where. */
const headingMenu = menuState<{ section: order.Section }>();

/** A section's name, as its heading says it. */
export const sectionName = (key: order.Section): string => t(`sidebar.name.${key}`);

/** A hidden section in "Show a hidden section". */
function showItem(key: order.Section): MenuEntry<SectionCommand> {
  const value: SectionCommand = `show.${key}`;
  return { value, label: sectionName(key) };
}

/**
 * The sections the sidebar draws now, as its headings say: a section shown
 * only at times (To sort out, Sites, Batches) is not among them while it
 * has nothing; before the sidebar is drawn, those not hidden.
 */
function drawnNow(): order.Section[] {
  const marked = [...document.querySelectorAll<HTMLElement>(".sidebar__section[data-section]")];
  const drawn = order.SECTIONS.filter((k) => marked.some((el) => el.dataset["section"] === k));
  return drawn.length > 0 ? drawn : order.shown();
}

/** The items of a heading's menu, those that do nothing now turned off. */
export function sectionMenuItems(key: order.Section): MenuEntry<SectionCommand>[] {
  const hidden = order.hidden();
  const drawn = drawnNow();
  return [
    { value: "up", label: t("sidebar.section.up"), disabled: !order.canMoveBy(key, -1, drawn) },
    { value: "down", label: t("sidebar.section.down"), disabled: !order.canMoveBy(key, 1, drawn) },
    { value: "hide", label: t("sidebar.section.hide", { name: sectionName(key) }) },
    "-",
    {
      label: t("sidebar.section.showHidden"),
      disabled: hidden.length === 0,
      items: hidden.map((k) => showItem(k)),
    },
    { value: "settings", label: t("sidebar.section.settings") },
  ];
}

/** Whether a menu's choice is one of a heading's commands. */
export const isSectionCommand = (value: string): value is SectionCommand =>
  ["up", "down", "hide", "settings"].includes(value) || order.SECTIONS.some((k) => value === `show.${k}`);

/** Runs a command of a heading's menu. */
export function runSectionCommand(key: order.Section, command: SectionCommand): void {
  if (command === "up" || command === "down") void order.moveBy(key, command === "up" ? -1 : 1, drawnNow());
  else if (command === "hide") void order.hide(key);
  else if (command === "settings") openSettingsAt("sidebar");
  else {
    const shown = order.SECTIONS.find((k) => command === `show.${k}`);
    if (shown) void order.show(shown);
  }
}

/** Where a heading's menu opens: at the pointer, or under the heading for the menu key. */
function menuPoint(event: MouseEvent): Point {
  if (event.clientX !== 0 || event.clientY !== 0) return pointOf(event);
  return under(event.target instanceof Element ? event.target : null);
}

/** A right click, the menu key or Shift+F10 on a heading opens its menu; elsewhere in the section it is the rows'. */
export function onHeadingMenu(key: order.Section, event: MouseEvent): void {
  if (event.defaultPrevented || !(event.target instanceof Element) || !event.target.closest(".ap-heading")) return;
  if (event.target.closest(".ap-disclosure__body")) return;
  event.preventDefault();
  headingMenu.open({ section: key }, menuPoint(event));
}

/** The open heading's menu, floating; nothing while none is open. */
export function SidebarHeadingMenu(): JSX.Element | null {
  const open = headingMenu.menu.value;
  if (!open) return null;
  return (
    <MenuAt
      at={open.at}
      label={sectionName(open.section)}
      items={sectionMenuItems(open.section)}
      onSelect={(command) => runSectionCommand(open.section, command)}
      onClose={headingMenu.close}
    />
  );
}
