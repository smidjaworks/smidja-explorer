// The saved views in the sidebar (board 40): a row per view in the
// owner's order, with how many files it finds, under a heading that folds.
// A click opens the view in the tab; a view whose folder is gone is muted
// with "Not found", and its menu can look again or search the whole
// library instead.

import type { JSX } from "preact";
import type { SavedView } from "../api";
import * as folds from "../folds";
import { formatNumber, t, textFor } from "../i18n";
import * as views from "../savedviews";
import * as s from "../state";
import * as tabs from "../tabs";
import { Menu, SidebarRow, type MenuEntry } from "../ui";
import { NameField } from "./Collections";
import { Popover } from "./Popover";
import { SidebarHeading } from "./SidebarHeading";

export interface ViewLineProps {
  view: SavedView;
}

/** The saved views; nothing while there is none. */
export function SavedViews(): JSX.Element | null {
  const list = views.list.value;
  if (list.length === 0) return null;
  return (
    <section class="sidebar__group" aria-label={t("views.title")}>
      <SidebarHeading heading="views" title={t("views.title")} />
      {folds.isFolded("views") ? null : list.map((v) => <ViewLine key={v.id} view={v} />)}
    </section>
  );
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

/** F2 renames, Ctrl+Shift+Up and Down move. */
function onRowKey(event: KeyboardEvent, view: SavedView): void {
  const moving = event.ctrlKey && event.shiftKey && (event.key === "ArrowUp" || event.key === "ArrowDown");
  if (event.key === "F2") views.renaming.value = view.id;
  else if (moving) void views.moveBy(view.id, event.key === "ArrowUp" ? -1 : 1);
  else return;
  event.preventDefault();
}

/** Opens a view in a new tab on the folder the active one is in. */
async function openInNewTab(view: SavedView): Promise<void> {
  await tabs.newTabHere();
  await views.open(view);
}

/** One view: its name and count, muted with "Not found" while its folder is gone. */
function ViewLine({ view }: ViewLineProps): JSX.Element {
  if (views.renaming.value === view.id) {
    return (
      <NameField
        name={view.name}
        label={t("views.rename.label")}
        onKeep={(name) => void views.rename(view.id, name)}
        onCancel={() => (views.renaming.value = 0)}
      />
    );
  }
  const away = view.away !== "";
  const count = views.counts.value.get(view.id);
  return (
    <div
      class="sidebar__line"
      onKeyDown={(e) => onRowKey(e, view)}
      onMouseDown={(e) => e.button === 1 && e.preventDefault()}
      onAuxClick={(e) => {
        if (e.button === 1 && !away) void openInNewTab(view);
      }}
    >
      <SidebarRow
        icon="search"
        label={view.name}
        title={tipOf(view)}
        current={s.filter.value.savedView === view.id}
        muted={away}
        {...(away ? { note: textFor(`tree.away.${view.away}`) ?? t("tree.away.folder") } : {})}
        {...(count !== undefined && !away ? { count: formatNumber(count) } : {})}
        onClick={() => void (away ? views.count() : views.open(view))}
        onContextMenu={(e) => {
          e.preventDefault();
          views.openMenu(view.id, { x: e.clientX, y: e.clientY });
        }}
      />
    </div>
  );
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
  views.closeMenu();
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
    <Popover at={open.at} onClose={views.closeMenu}>
      <Menu
        autoFocus
        aria-label={t("views.menu.label", { name: view.name })}
        items={viewItems(view, list.indexOf(view), list.length)}
        onSelect={(command) => runView(view, command)}
        onClose={views.closeMenu}
      />
    </Popover>
  );
}
