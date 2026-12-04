// The saved views in the sidebar (board 40): a row per view in the
// owner's order, with how many files it finds, under a heading that folds;
// a drag of a view or Ctrl+Shift+Up and Down move it (a ReorderList, board
// 123).
// A click opens the view in the tab; a view whose folder is gone is muted
// with "Not found", and its menu can look again or search the whole
// library instead.

import type { JSX } from "preact";
import type { SavedView } from "../api";
import { formatNumber, t, textFor } from "../i18n";
import * as views from "../savedviews";
import * as s from "../state";
import * as tabs from "../tabs";
import { pointOf, ReorderList, type MenuEntry, type ReorderEditing, type ReorderItem } from "../ui";
import { MenuAt } from "./MenuAt";
import { SidebarSection } from "./SidebarHeading";
import { SidebarNameField } from "./SidebarNameField";

/** The saved views; nothing while there is none. */
export function SavedViews(): JSX.Element | null {
  const list = views.list.value;
  if (list.length === 0) return null;
  const editing = renameField(list);
  return (
    <SidebarSection heading="views" title={t("views.title")}>
      <ReorderList
        aria-label={t("views.title")}
        items={list.map(itemOf)}
        onMove={(id, to) => void views.moveTo(id, to)}
        onPress={(id) => withView(id, (v) => void (v.away !== "" ? views.count() : views.open(v)))}
        onMiddleClick={(id) => withView(id, (v) => (v.away === "" ? void openInNewTab(v) : undefined))}
        onContextMenu={(id, e) => {
          e.preventDefault();
          views.openMenu({ id }, pointOf(e));
        }}
        onKeyDown={(id, e) => {
          if (e.key !== "F2") return;
          e.preventDefault();
          views.renaming.value = id;
        }}
        {...(editing ? { editing } : {})}
      />
    </SidebarSection>
  );
}

/** Runs `act` on a view of the list, while it is still there. */
function withView(id: number, act: (view: SavedView) => void): void {
  const view = views.list.value.find((v) => v.id === id);
  if (view) act(view);
}

/** The tooltip of a view: its line and where it looks. */
function tipOf(view: SavedView): string {
  const line = view.query.text.trim() === "" ? t("views.tip.nothing") : view.query.text.trim();
  if (view.query.scope === "library" || view.dir === 0) return t("views.tip.library", { line });
  const folder = view.path === "" ? view.name : view.path;
  return view.query.scope === "folder"
    ? t("views.tip.folder", { line, folder })
    : t("views.tip.below", { line, folder });
}

/** Opens a view in a new tab on the folder the active one is in. */
async function openInNewTab(view: SavedView): Promise<void> {
  await tabs.newTabHere();
  await views.open(view);
}

/** One view as a row: its name and count, muted with "Not found" while its folder is gone. */
function itemOf(view: SavedView): ReorderItem<number> {
  const away = view.away !== "";
  const count = views.counts.value.get(view.id);
  return {
    key: view.id,
    label: view.name,
    icon: "search",
    title: tipOf(view),
    current: s.filter.value.savedView === view.id,
    muted: away,
    ...(away ? { note: textFor(`tree.away.${view.away}`) ?? t("tree.away.folder") } : {}),
    ...(count !== undefined && !away ? { count: formatNumber(count) } : {}),
  };
}

/** The field of the view being renamed, in place of its row. */
function renameField(list: readonly SavedView[]): ReorderEditing<number> | undefined {
  const view = list.find((v) => v.id === views.renaming.value);
  if (!view) return undefined;
  const field = (
    <SidebarNameField
      name={view.name}
      label={t("views.rename.label")}
      onKeep={(name) => void views.rename(view.id, name)}
      onCancel={() => (views.renaming.value = 0)}
    />
  );
  return { key: view.id, field };
}

/** What the menu of a view runs. */
export type ViewCommand = "open" | "newTab" | "rename" | "up" | "down" | "delete" | "lookAgain" | "wholeLibrary";

/** The menu of a view in the order of board 40; a view whose folder is gone has Look again and Search the whole library instead. */
export function viewItems(view: SavedView, at: number, count: number): MenuEntry<ViewCommand>[] {
  const rename: MenuEntry<ViewCommand> = { value: "rename", label: t("views.menu.rename"), hint: t("key.rename") };
  const remove: MenuEntry<ViewCommand> = { value: "delete", label: t("views.menu.delete"), danger: true };
  if (view.away !== "") {
    return [
      { value: "lookAgain", label: t("views.menu.lookAgain"), active: true },
      { value: "wholeLibrary", label: t("views.menu.wholeLibrary") },
      "-",
      rename,
      "-",
      remove,
    ];
  }
  return [
    { value: "open", label: t("views.menu.open"), hint: t("key.open"), active: true },
    { value: "newTab", label: t("views.menu.newTab"), hint: t("key.middleClick") },
    "-",
    rename,
    { value: "up", label: t("views.menu.up"), hint: t("key.pinUp"), disabled: at <= 0 },
    { value: "down", label: t("views.menu.down"), hint: t("key.pinDown"), disabled: at >= count - 1 },
    "-",
    remove,
  ];
}

/** Runs a command of a view's menu. */
function runView(view: SavedView, command: ViewCommand): void {
  if (command === "open") void views.open(view);
  else if (command === "newTab") void openInNewTab(view);
  else if (command === "rename") views.renaming.value = view.id;
  else if (command === "up" || command === "down") void views.moveBy(view.id, command === "up" ? -1 : 1);
  else if (command === "lookAgain") void views.load();
  else if (command === "wholeLibrary") void views.wholeLibrary(view.id);
  else void views.remove(view.id);
}

/** The open menu of a view in the sidebar; nothing while none is open. */
export function ViewMenu(): JSX.Element | null {
  const open = views.menu.value;
  const list = views.list.value;
  const view = open ? list.find((v) => v.id === open.id) : undefined;
  if (!open || !view) return null;
  return (
    <MenuAt
      at={open.at}
      label={t("views.menu.label", { name: view.name })}
      items={viewItems(view, list.indexOf(view), list.length)}
      onSelect={(command) => runView(view, command)}
      onClose={views.closeMenu}
    />
  );
}
