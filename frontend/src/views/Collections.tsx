// The collections in the sidebar (board 40): Favourites first, then the
// owner's collections in their order, then "New collection", under a
// heading that folds. Files dragged onto a row go to that collection's end,
// and the row under the pointer is drawn as current (board 41). A right
// click opens the row's menu; F2 renames; a drag of a collection or
// Ctrl+Shift+Up and Down move it (a ReorderList, board 123).

import type { JSX } from "preact";
import type { Collection } from "../api";
import * as coll from "../collections";
import { handle, run, type CommandId } from "../commands";
import * as drag from "../dragging";
import * as ex from "../exchange";
import { formatNumber, t } from "../i18n";
import * as tabs from "../tabs";
import {
  pointOf,
  ReorderList,
  SidebarRow,
  type DropProps,
  type MenuEntry,
  type ReorderEditing,
  type ReorderItem,
} from "../ui";
import { commandItem, type LineLook } from "./commandLines";
import { MenuAt } from "./MenuAt";
import { SidebarSection } from "./SidebarHeading";
import { SidebarNameField } from "./SidebarNameField";

export interface CollectionLineProps {
  collection: Collection;
}

export interface OwnCollectionsProps {
  list: readonly Collection[];
}

/** Favourites, the owner's collections and "New collection"; nothing until they have been read. */
export function Collections(): JSX.Element | null {
  const list = coll.list.value;
  if (list.length === 0) return null;
  return (
    <SidebarSection heading="collections" title={t("collections.title")}>
      {list.filter(coll.isFavourites).map((c) => (
        <CollectionLine key={c.id} collection={c} />
      ))}
      <OwnCollections list={list.filter((c) => !coll.isFavourites(c))} />
      <SidebarRow icon="plus" label={t("collections.new")} muted onClick={() => coll.askNew([])} />
    </SidebarSection>
  );
}

/** What a collection's row takes: files of the app, to its end. */
const collectionDrop = (id: number): DropProps => ({
  onDragOver: (e) => onOver(e, id),
  onDragLeave: onLeave,
  onDrop: (e) => onDrop(e, id),
});

/** A collection as a row of the list: current while it is shown or files are held over it. */
const itemOf = (c: Collection): ReorderItem<number> => ({
  key: c.id,
  label: nameOf(c),
  icon: "images",
  count: formatNumber(c.files),
  current: coll.dropOn.value === c.id || coll.shown()?.id === c.id,
  drop: collectionDrop(c.id),
});

/** The field of the collection being renamed, in place of its row. */
function renameField(list: readonly Collection[]): ReorderEditing<number> | undefined {
  const c = list.find((x) => x.id === coll.renaming.value);
  if (!c) return undefined;
  const field = (
    <SidebarNameField
      name={c.name}
      label={t("collections.rename.label")}
      onKeep={(name) => void coll.rename(c.id, name)}
      onCancel={() => (coll.renaming.value = 0)}
    />
  );
  return { key: c.id, field };
}

/** The owner's collections in their order: a click opens one, a middle click in a new tab, a right click its menu, F2 renames; a drag or Ctrl+Shift+Up and Down moves it. */
function OwnCollections({ list }: OwnCollectionsProps): JSX.Element | null {
  if (list.length === 0) return null;
  const editing = renameField(list);
  return (
    <ReorderList
      aria-label={t("collections.title")}
      items={list.map(itemOf)}
      onMove={(id, to) => void coll.moveTo(id, to)}
      onPress={(id) => void tabs.showCollection(id)}
      onMiddleClick={(id) => void tabs.showCollectionInNewTab(id)}
      onContextMenu={(id, e) => {
        e.preventDefault();
        coll.openMenu({ id }, pointOf(e));
      }}
      onKeyDown={(id, e) => {
        if (e.key !== "F2") return;
        e.preventDefault();
        coll.renaming.value = id;
      }}
      {...(editing ? { editing } : {})}
    />
  );
}

/** A drag of files of the app over a row: it takes them, and is drawn as current. */
function onOver(event: DragEvent, id: number): void {
  const items = drag.carriedItems();
  if (!items || items.files.length === 0) return;
  drag.takeOver(event, "copy");
  coll.dropOn.value = id;
}

/** The pointer left the row, not for a place inside it. */
function onLeave(event: DragEvent): void {
  if (!drag.leftForInside(event)) coll.dropOn.value = 0;
}

/** Files dropped on a row go to that collection's end. */
function onDrop(event: DragEvent, id: number): void {
  const items = drag.carriedItems();
  coll.dropOn.value = 0;
  if (!items || items.files.length === 0) return;
  event.preventDefault();
  drag.end();
  void coll.addTo(id, items.files);
}

/** F2 renames, Ctrl+Shift+Up and Down move, the menu key opens the menu. */
function onRowKey(event: KeyboardEvent, c: Collection): void {
  const moving = event.ctrlKey && event.shiftKey && (event.key === "ArrowUp" || event.key === "ArrowDown");
  if (event.key === "F2" && !coll.isFavourites(c)) coll.renaming.value = c.id;
  else if (moving && !coll.isFavourites(c)) void coll.moveBy(c.id, event.key === "ArrowUp" ? -1 : 1);
  else return;
  event.preventDefault();
}

/** The name a row shows: Favourites in the language of the app, a collection as the owner named it. */
export const nameOf = (c: Collection): string => (coll.isFavourites(c) ? t("collections.favourites") : c.name);

/** One collection: a click opens it in the tab, a middle click in a new one, a right click its menu; a drop adds to it. */
function CollectionLine({ collection: c }: CollectionLineProps): JSX.Element {
  if (coll.renaming.value === c.id) {
    return (
      <SidebarNameField
        name={c.name}
        label={t("collections.rename.label")}
        onKeep={(name) => void coll.rename(c.id, name)}
        onCancel={() => (coll.renaming.value = 0)}
      />
    );
  }
  return (
    <div
      class="sidebar__line"
      onDragOver={(e) => onOver(e, c.id)}
      onDragLeave={onLeave}
      onDrop={(e) => onDrop(e, c.id)}
      onKeyDown={(e) => onRowKey(e, c)}
      onMouseDown={(e) => e.button === 1 && e.preventDefault()}
      onAuxClick={(e) => {
        if (e.button === 1) void tabs.showCollectionInNewTab(c.id);
      }}
    >
      <SidebarRow
        icon={coll.isFavourites(c) ? "heart" : "images"}
        label={nameOf(c)}
        count={formatNumber(c.files)}
        current={coll.dropOn.value === c.id || coll.shown()?.id === c.id}
        onClick={() => void tabs.showCollection(c.id)}
        onContextMenu={(e) => {
          e.preventDefault();
          coll.openMenu({ id: c.id }, pointOf(e));
        }}
      />
    </div>
  );
}

/** What the menu of a collection runs: the commands of a collection (commands.ts). */
export type CollectionCommand = CommandId<"collection">;

/** Where a collection is in the list, Favourites first; -1 for one not there. */
const placeOf = (c: Collection): number => coll.list.value.findIndex((x) => x.id === c.id);

handle("collection", {
  open: (c) => void tabs.showCollection(c.id),
  newTab: (c) => void tabs.showCollectionInNewTab(c.id),
  rename: (c) => void (coll.renaming.value = c.id),
  up: { run: (c) => void coll.moveBy(c.id, -1), enabled: (c) => placeOf(c) > 1 },
  down: { run: (c) => void coll.moveBy(c.id, 1), enabled: (c) => placeOf(c) < coll.list.value.length - 1 },
  export: (c) => void ex.beginExport(c.id),
  delete: (c) => void coll.remove(c.id),
});

/** The entries of a collection's menu, in the order of board 40; Favourites cannot be renamed, moved or deleted. A middle click is no key: its words are the catalogue's. */
export function collectionItems(c: Collection): MenuEntry<CollectionCommand>[] {
  const line = (id: CollectionCommand, look?: LineLook): MenuEntry<CollectionCommand> =>
    commandItem("collection", id, look, c);
  const entries = [line("open", { active: true }), line("newTab", { hint: t("key.middleClick") })];
  if (coll.isFavourites(c)) return entries;
  return [
    ...entries,
    "-",
    line("rename"),
    line("up"),
    line("down"),
    line("export"),
    "-",
    line("delete", { danger: true }),
  ];
}

/** The open menu of a collection in the sidebar; nothing while none is open. */
export function CollectionMenu(): JSX.Element | null {
  const open = coll.menu.value;
  const c = open ? coll.byId(open.id) : undefined;
  if (!open || !c) return null;
  return (
    <MenuAt
      at={open.at}
      label={t("collections.menu.label", { name: nameOf(c) })}
      items={collectionItems(c)}
      onSelect={(command) => run("collection", command, c)}
      onClose={coll.closeMenu}
    />
  );
}
