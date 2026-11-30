// The collections in the sidebar (board 40): Favourites first, then the
// owner's collections in their order, then "New collection", under a
// heading that folds. Files dragged onto a row go to that collection's end,
// and the row under the pointer is drawn as current (board 41). A right
// click opens the row's menu; F2 renames, Ctrl+Shift+Up and Down move.

import type { JSX } from "preact";
import { useLayoutEffect, useRef, useState } from "preact/hooks";
import type { Collection } from "../api";
import * as coll from "../collections";
import * as drag from "../dragging";
import * as ex from "../exchange";
import * as folds from "../folds";
import { formatNumber, t } from "../i18n";
import * as tabs from "../tabs";
import { Field, Menu, SidebarRow, type MenuEntry } from "../ui";
import { Popover } from "./Popover";
import { SidebarHeading } from "./SidebarHeading";

export interface CollectionLineProps {
  collection: Collection;
}

export interface NameFieldProps {
  /** The name as it is now. */
  name: string;
  label: string;
  onKeep: (name: string) => void;
  onCancel: () => void;
}

/** Favourites, the owner's collections and "New collection"; nothing until they have been read. */
export function Collections(): JSX.Element | null {
  const list = coll.list.value;
  if (list.length === 0) return null;
  return (
    <section class="sidebar__group" aria-label={t("collections.title")}>
      <SidebarHeading heading="collections" title={t("collections.title")} />
      {folds.isFolded("collections") ? null : (
        <>
          {list.map((c) => (
            <CollectionLine key={c.id} collection={c} />
          ))}
          <SidebarRow icon="plus" label={t("collections.new")} muted onClick={() => coll.askNew([])} />
        </>
      )}
    </section>
  );
}

/** A drag of files of the app over a row: it takes them, and is drawn as current. */
function onOver(event: DragEvent, id: number): void {
  const items = drag.carriedItems();
  if (!items || items.files.length === 0) return;
  event.preventDefault();
  drag.hint.value = null;
  if (event.dataTransfer) event.dataTransfer.dropEffect = "copy";
  coll.dropOn.value = id;
}

/** The pointer left the row, not for a place inside it. */
function onLeave(event: DragEvent): void {
  const { currentTarget: place, relatedTarget: to } = event;
  if (place instanceof Node && to instanceof Node && place.contains(to)) return;
  coll.dropOn.value = 0;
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
      <NameField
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
          coll.openMenu(c.id, { x: e.clientX, y: e.clientY });
        }}
      />
    </div>
  );
}

/** Enter keeps the name, Escape goes back; every key stays in the field. */
function onNameKey(event: KeyboardEvent, keep: () => void, cancel: () => void): void {
  event.stopPropagation();
  if (event.key === "Escape") {
    event.preventDefault();
    cancel();
  } else if (event.key === "Enter") {
    event.preventDefault();
    keep();
  }
}

/** A name in the sidebar as a field: Enter or leaving it keeps the name, Escape goes back. */
export function NameField({ name, label, onKeep, onCancel }: NameFieldProps): JSX.Element {
  const [draft, setDraft] = useState<string>(name);
  const box = useRef<HTMLDivElement>(null);
  useLayoutEffect(() => {
    const input = box.current?.querySelector("input");
    input?.focus();
    input?.select();
  }, []);
  const keep = (): void => onKeep(draft);
  return (
    <div class="pins__rename" ref={box} onKeyDown={(e) => onNameKey(e, keep, onCancel)} onFocusOut={keep}>
      <Field aria-label={label} value={draft} spellcheck={false} onChange={setDraft} />
    </div>
  );
}

/** What the menu of a collection runs. */
export type CollectionCommand = "open" | "newTab" | "rename" | "up" | "down" | "export" | "delete";

/** The entries of a collection's menu, in the order of board 40; Favourites cannot be renamed, moved or deleted. */
export function collectionItems(c: Collection, at: number, count: number): MenuEntry<CollectionCommand>[] {
  const own = !coll.isFavourites(c);
  const entries: MenuEntry<CollectionCommand>[] = [
    { value: "open", label: t("collections.menu.open"), hint: t("key.open"), active: true },
    { value: "newTab", label: t("collections.menu.newTab"), hint: t("key.middleClick") },
  ];
  if (!own) return entries;
  return [
    ...entries,
    "-",
    { value: "rename", label: t("collections.menu.rename"), hint: t("key.rename") },
    { value: "up", label: t("collections.menu.up"), hint: t("key.pinUp"), disabled: at <= 1 },
    { value: "down", label: t("collections.menu.down"), hint: t("key.pinDown"), disabled: at >= count - 1 },
    { value: "export", label: t("collections.menu.export") },
    "-",
    { value: "delete", label: t("collections.menu.delete"), danger: true },
  ];
}

/** Runs a command of a collection's menu. */
function runCollection(id: number, command: CollectionCommand): void {
  coll.closeMenu();
  if (command === "open") void tabs.showCollection(id);
  else if (command === "newTab") void tabs.showCollectionInNewTab(id);
  else if (command === "rename") coll.renaming.value = id;
  else if (command === "up" || command === "down") void coll.moveBy(id, command === "up" ? -1 : 1);
  else if (command === "export") void ex.beginExport(id);
  else void coll.remove(id);
}

/** The open menu of a collection in the sidebar; nothing while none is open. */
export function CollectionMenu(): JSX.Element | null {
  const open = coll.menu.value;
  const c = open ? coll.byId(open.id) : undefined;
  if (!open || !c) return null;
  const all = coll.list.value;
  return (
    <Popover at={open.at} onClose={coll.closeMenu}>
      <Menu
        autoFocus
        aria-label={t("collections.menu.label", { name: nameOf(c) })}
        items={collectionItems(c, all.indexOf(c), all.length)}
        onSelect={(command) => runCollection(c.id, command)}
        onClose={coll.closeMenu}
      />
    </Popover>
  );
}
