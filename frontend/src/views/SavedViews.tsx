// The saved views in the sidebar (board 40): a row per view in the
// owner's order, with how many files it finds, under a heading that folds;
// a drag of a view or Ctrl+Shift+Up and Down move it (a ReorderList, board
// 123).
// A click opens the view in the tab; a view whose folder is gone is muted
// with "Not found", and its menu can look again or search the whole
// library instead.

import type { JSX } from "preact";
import type { SavedView } from "../api";
import { handle, run, type CommandId } from "../commands";
import { commandFor } from "../keymap";
import { formatNumber, t, textFor } from "../i18n";
import * as views from "../savedviews";
import * as filtering from "../filtering";
import * as tabs from "../tabs";
import { pointOf, ReorderList, type MenuEntry, type ReorderEditing, type ReorderItem } from "../ui";
import { commandItem, type LineLook } from "./commandLines";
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
        onKeyDown={(id, e) => withView(id, (v) => onRowKey(e, v))}
        {...(editing ? { editing } : {})}
      />
    </SidebarSection>
  );
}

/** A key on a view's row: F2 renames; the list moves it on Ctrl+Shift+Up and Down. */
function onRowKey(event: KeyboardEvent, view: SavedView): void {
  if (commandFor("savedView", event) !== "rename") return;
  event.preventDefault();
  run("savedView", "rename", view);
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
  if (await tabs.newTabHere()) await views.open(view);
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
    current: filtering.filter.value.savedView === view.id,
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

/** What the menu of a view runs: the commands of a saved view (commands.ts). */
export type ViewCommand = CommandId<"savedView">;

/** Where a view is in the list; -1 for one not there. */
const placeOf = (view: SavedView): number => views.list.value.findIndex((v) => v.id === view.id);

handle("savedView", {
  open: (view) => void views.open(view),
  newTab: (view) => void openInNewTab(view),
  rename: (view) => void (views.renaming.value = view.id),
  up: { run: (view) => void views.moveBy(view.id, -1), enabled: (view) => placeOf(view) > 0 },
  down: {
    run: (view) => void views.moveBy(view.id, 1),
    enabled: (view) => placeOf(view) < views.list.value.length - 1,
  },
  delete: (view) => void views.remove(view.id),
  lookAgain: () => void views.load(),
  wholeLibrary: (view) => void views.wholeLibrary(view.id),
});

/** The menu of a view in the order of board 40; a view whose folder is gone has Look again and Search the whole library instead. A middle click is no key: its words are the catalogue's. */
export function viewItems(view: SavedView): MenuEntry<ViewCommand>[] {
  const line = (id: ViewCommand, look?: LineLook): MenuEntry<ViewCommand> => commandItem("savedView", id, look, view);
  const remove = line("delete", { danger: true });
  if (view.away !== "") {
    return [line("lookAgain", { active: true }), line("wholeLibrary"), "-", line("rename"), "-", remove];
  }
  return [
    line("open", { active: true }),
    line("newTab", { hint: t("key.middleClick") }),
    "-",
    line("rename"),
    line("up"),
    line("down"),
    "-",
    remove,
  ];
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
      items={viewItems(view)}
      onSelect={(command) => run("savedView", command, view)}
      onClose={views.closeMenu}
    />
  );
}
