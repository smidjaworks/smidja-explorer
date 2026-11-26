// The entries of the open folder (its subfolders, then its files) in the
// chosen view. The three views share everything here: one virtualised list
// of two sections, the selection, the cursor and the keys. What differs is
// how a section is measured and how one entry is drawn.

import type { ComponentChildren, JSX } from "preact";
import * as act from "../actions";
import type { DirNode } from "../api";
import { isCutDir, isCutFile } from "../clipboard";
import * as drag from "../dragging";
import { groups } from "../grouping";
import { t } from "../i18n";
import * as rn from "../renaming";
import { matchesVersion, needMatches } from "../searching";
import { has } from "../selection";
import * as s from "../state";
import { VirtualGrid, type DrawnRange, type GridSection } from "../ui";
import { DetailsHead, DetailsRow, detailsSections } from "./Details";
import { GridCell, gridSections } from "./GridView";
import { ListCell, listSections } from "./ListView";
import { FOLDERS, type CellProps, type Files, type Item } from "./sections";

export interface EntryProps {
  index: number;
  /** The folder it is, which takes what is dropped on it; undefined for a file. */
  folder: DirNode | undefined;
  /** The keyboard is on it. */
  cursor: boolean;
  /** It was cut: dimmed until pasted. */
  cut: boolean;
  children: ComponentChildren;
}

function sectionsFor(mode: s.ViewMode, dirs: readonly DirNode[], files: Files): GridSection<Item>[] {
  if (mode === "details") return detailsSections(dirs, files);
  return mode === "list" ? listSections(dirs, files) : gridSections(dirs, files);
}

function cellFor(mode: s.ViewMode, props: CellProps): JSX.Element {
  if (mode === "details") return <DetailsRow {...props} />;
  return mode === "list" ? <ListCell {...props} /> : <GridCell {...props} />;
}

const keyOf = (item: Item): number => (typeof item === "number" ? item : item.id);

/** Asks for the rows of the files that are drawn, in whichever sections of files they are. */
function wanted(sections: readonly GridSection<Item>[], drawn: readonly DrawnRange[]): void {
  const ids = drawn.flatMap(({ section, start, end }) => {
    const items = section === FOLDERS ? undefined : sections.find((x) => x.key === section)?.items;
    return (items ?? []).slice(start, end).filter((item) => typeof item === "number");
  });
  if (ids.length === 0) return;
  s.need(ids);
  needMatches(ids);
}

/** The index of the entry an event happened in, or -1 outside every entry. */
function indexAt(target: EventTarget | null): number {
  const box = target instanceof Element ? target.closest<HTMLElement>("[data-index]") : null;
  return box ? Number(box.dataset["index"]) : -1;
}

/** Enter opens the entry it was pressed on, else the one under the cursor; Space selects or clears it. */
function onKeyDown(event: KeyboardEvent): void {
  if (event.ctrlKey || event.altKey || event.metaKey) return;
  if (event.key === "Enter") {
    event.preventDefault();
    const at = indexAt(event.target);
    act.open(at >= 0 ? at : s.selection.value.cursor);
  } else if (event.key === " " && !(event.target instanceof HTMLButtonElement)) {
    event.preventDefault();
    act.toggleCursor();
  }
}

/** A click on the empty part clears the selection. */
function onClick(event: MouseEvent): void {
  if (indexAt(event.target) < 0) act.clearSelection();
}

/** The middle button opens a folder in a new tab. Its press must not start the page's scrolling by mouse. */
function onMiddleDown(event: MouseEvent): void {
  if (event.button === 1) event.preventDefault();
}

function onAuxClick(event: MouseEvent): void {
  if (event.button !== 1) return;
  const at = indexAt(event.target);
  if (at >= 0) act.openInNewTab(at);
}

function onContextMenu(event: MouseEvent): void {
  event.preventDefault();
  act.openMenu(indexAt(event.target), { x: event.clientX, y: event.clientY });
}

/** A drag starts on an entry: the selection goes, or this entry alone when it is not selected. */
function startDrag(index: number, event: DragEvent): void {
  if (!has(s.selection.value, index)) act.click(index, { ctrlKey: false, shiftKey: false });
  drag.begin(event, act.selectedItems());
}

/** One entry: what takes the clicks and the drags, and shows where the keyboard is. A folder takes drops. */
function Entry({ index, folder, cursor, cut, children }: EntryProps): JSX.Element {
  const target = folder ? { id: folder.id, name: folder.name } : undefined;
  return (
    <div
      {...(folder ? drag.dropTarget({ id: folder.id }) : {})}
      class={`entry${cursor ? " is-cursor" : ""}${cut ? " is-cut" : ""}`}
      data-index={index}
      draggable
      onClick={(e) => act.click(index, e)}
      onDblClick={() => act.open(index)}
      onDragStart={(e) => startDrag(index, e)}
      onDragEnd={drag.end}
      onDragOver={target ? (e) => drag.over(e, target) : undefined}
      onDragLeave={target ? drag.leave : undefined}
      onDrop={target ? (e) => drag.drop(e, target) : undefined}
    >
      {children}
    </div>
  );
}

const isCut = (item: Item): boolean => (typeof item === "number" ? isCutFile(item) : isCutDir(item.id));

/** The open folder's subfolders and files, in the chosen view. */
export function Entries(): JSX.Element {
  const mode = s.view.value;
  const selection = s.selection.value;
  s.rowsVersion.value; // draw again when rows arrive
  matchesVersion.value; // and when it is known where they matched a search
  const table = mode === "details";
  const sections = sectionsFor(mode, s.dirs(), { ids: s.ids.value, groups: groups.value });
  const renaming = rn.target.value;
  const editing = (item: Item): boolean =>
    renaming?.where === "entries" &&
    renaming.id === keyOf(item) &&
    (renaming.kind === "file") === (typeof item === "number");
  const away = Boolean(s.location.value?.dir.unreachable); // a library folder that cannot be reached: all greyed out
  const dim = (item: Item): boolean => away || isCut(item);
  const renderItem = (item: Item, index: number): JSX.Element => (
    <Entry
      index={index}
      folder={typeof item === "number" ? undefined : item}
      cursor={index === selection.cursor}
      cut={dim(item)}
    >
      {cellFor(mode, { item, selected: has(selection, index), editing: editing(item), cut: dim(item) })}
    </Entry>
  );
  return (
    <div
      class={`files files--${mode}`}
      role={table ? "table" : undefined}
      aria-label={table ? t("files.label") : undefined}
      onKeyDown={onKeyDown}
      onClick={onClick}
      onMouseDown={onMiddleDown}
      onAuxClick={onAuxClick}
      onContextMenu={onContextMenu}
    >
      {table ? <DetailsHead /> : null}
      <VirtualGrid
        key={mode}
        sections={sections}
        itemKey={keyOf}
        renderItem={renderItem}
        listKey={s.generation.value}
        initialTop={s.startTop.value}
        onScroll={s.scrolled}
        onRange={(drawn) => wanted(sections, drawn)}
        cursor={selection.cursor}
        onMove={(index, event) => act.move(index, event.shiftKey)}
        role={table ? "rowgroup" : "list"}
        {...(table ? {} : { "aria-label": t("files.label") })}
      />
    </div>
  );
}
