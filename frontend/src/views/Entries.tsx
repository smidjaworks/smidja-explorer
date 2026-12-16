// The entries of the open folder (its subfolders, then its files) in the
// chosen view. The four views share everything here: one virtualised list
// of two sections, the selection, the cursor and the keys. What differs is
// how a section is measured and how one entry is drawn.

import type { ComponentChildren, JSX } from "preact";
import * as act from "../actions";
import type { DirNode } from "../api";
import * as coll from "../collections";
import * as drag from "../dragging";
import { cx } from "../ui/cx";
import { groups } from "../grouping";
import * as fi from "../folderimport";
import { t } from "../i18n";
import * as rn from "../renaming";
import { visible } from "../onscreen";
import { needPalettes, palettesVersion } from "../palettes";
import { matchesVersion, needMatches } from "../searching";
import { needPersonMatches, personVersion } from "../personsearch";
import { cursorAlone, has, type Selection } from "../selection";
import * as s from "../state";
import * as rows from "../rows";
import * as viewmode from "../viewmode";
import * as sorting from "../sorting";
import * as filtering from "../filtering";
import {
  middleOf,
  sideOfMiddle,
  pointOf,
  useDrop,
  VirtualGrid,
  type DrawnRange,
  type DropProps,
  type GridOption,
  type GridSection,
} from "../ui";
import { CardCell, cardsSections } from "./CardsView";
import { DetailsHead, DetailsRow, detailsSections } from "./Details";
import { GridCell, gridSections } from "./GridView";
import { ListCell, listSections } from "./ListView";
import { CUT_NOTE, FOLDERS, isCutItem, type CellProps, type Files, type Item } from "./sections";

export interface EntryProps {
  index: number;
  /** The folder it is, which takes what is dropped on it; undefined for a file. */
  folder: DirNode | undefined;
  /** It was cut: dimmed until pasted. */
  cut: boolean;
  children: ComponentChildren;
}

function sectionsFor(mode: viewmode.ViewMode, dirs: readonly DirNode[], files: Files): GridSection<Item>[] {
  if (mode === "details") return detailsSections(dirs, files);
  if (mode === "cards") return cardsSections(dirs, files);
  return mode === "list" ? listSections(dirs, files) : gridSections(dirs, files);
}

/** One entry drawn as the view mode draws it: a row of the table, a line of the list, a card, or a tile. */
function cellFor(mode: viewmode.ViewMode, props: CellProps): JSX.Element {
  if (mode === "details") return <DetailsRow {...props} />;
  if (mode === "cards") return <CardCell {...props} />;
  return mode === "list" ? <ListCell {...props} /> : <GridCell {...props} />;
}

const keyOf = (item: Item): number => (typeof item === "number" ? item : item.id);

/** Asks for the rows of the files that are drawn, in whichever sections of files they are, and tells Go they are on screen. */
function wanted(sections: readonly GridSection<Item>[], drawn: readonly DrawnRange[]): void {
  const ids = drawn.flatMap(({ section, start, end }) => {
    const items = section === FOLDERS ? undefined : sections.find((x) => x.key === section)?.items;
    return (items ?? []).slice(start, end).filter((item) => typeof item === "number");
  });
  visible.show(ids);
  if (ids.length === 0) return;
  rows.need(ids);
  needMatches(ids);
  needPersonMatches(ids);
  needPalettes(ids);
}

/** The index of the entry an event happened in, or -1 outside every entry. */
function indexAt(target: EventTarget | null): number {
  const box = target instanceof Element ? target.closest<HTMLElement>("[data-index]") : null;
  return box ? Number(box.dataset["index"]) : -1;
}

/** Enter opens the entry it was pressed on, else the one under the cursor; Space and Ctrl+Space select or clear it (board 113, D2). */
function onKeyDown(event: KeyboardEvent): void {
  if (event.altKey || event.metaKey) return;
  if (event.key === "Enter" && !event.ctrlKey) {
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

/**
 * A right click opens the menu of the entry under the pointer, or of the
 * folder on the empty part. The menu key or Shift+F10 is pressed on the
 * grid itself: it opens the menu of the entry under the cursor, at its tile,
 * as Explorer does.
 */
function onContextMenu(event: MouseEvent): void {
  event.preventDefault();
  const at = indexAt(event.target);
  const cursor = s.selection.value.cursor;
  if (at < 0 && event.button !== 2 && cursor >= 0) {
    act.openMenu(cursor, middleOf(event.currentTarget, `[data-index="${cursor}"]`) ?? pointOf(event));
    return;
  }
  act.openMenu(at, pointOf(event));
}

/** A drag starts on an entry: the selection goes, or this entry alone when it is not selected. */
function startDrag(index: number, event: DragEvent): void {
  if (!has(s.selection.value, index)) act.click(index, { ctrlKey: false, shiftKey: false });
  drag.begin(event, act.selectedItems());
}

// ---- a collection in "Your order" (board 40): a picture dragged to a new place ----

/** The line a drag over a file would drop at: before it, or after it when the pointer is past its middle. */
function reorderLineAt(event: DragEvent, index: number): number {
  const box = event.currentTarget instanceof Element ? event.currentTarget.getBoundingClientRect() : undefined;
  if (!box) return index;
  return sideOfMiddle(
    box,
    pointOf(event),
    viewmode.view.value === "grid" || viewmode.view.value === "cards" ? "x" : "y",
  ) > 0
    ? index + 1
    : index;
}

/** Files of the collection dragged over a file: the drop line shows where they would go. */
function onReorderOver(event: DragEvent, index: number): void {
  if (!drag.carriedItems()) return;
  drag.takeOver(event, "move");
  coll.reorderLine.value = reorderLineAt(event, index);
}

/** The drop: the files dragged take the place of the line, in the order they had. */
function onReorderDrop(event: DragEvent): void {
  const items = drag.carriedItems();
  const line = coll.reorderLine.value;
  coll.reorderLine.value = null;
  const id = filtering.filter.value.collection;
  if (!items || line === null || id === 0) return;
  event.preventDefault();
  drag.end();
  void coll.reorder(id, items.files, coll.reorderTo(s.ids.value, items.files, line));
}

/** The class of the drop line on an entry: before it, or after the last. */
function dropLineClass(index: number): string {
  const line = coll.reorderLine.value;
  if (line === null) return "";
  if (line === index) return " is-drop-before";
  return line === index + 1 && index === s.ids.value.length - 1 ? " is-drop-after" : "";
}

/** The drops an entry takes: in "Your order" a file takes the files of the collection; a folder takes what is dropped in it, Explorer's files too (a DropTarget, edge inside). */
function dropsOf(index: number, folder: DirNode | undefined): DropProps | undefined {
  if (!folder && sorting.yourOrder()) {
    return { onDragOver: (e) => onReorderOver(e, index), onDrop: onReorderDrop };
  }
  if (!folder) return undefined;
  const target = { id: folder.id, name: folder.name, library: fi.takesImport(folder) };
  return {
    files: drag.dropTarget({ id: folder.id }),
    onDragOver: (e) => drag.over(e, target),
    onDragLeave: drag.leave,
    onDrop: (e) => drag.drop(e, target),
  };
}

/** A drag ends: the drop line goes. */
function endDrag(): void {
  coll.reorderLine.value = null;
  drag.end();
}

/** One entry: what takes the clicks and the drags, and shows where the keyboard is. A folder takes drops; in "Your order" a file does. */
function Entry({ index, folder, cut, children }: EntryProps): JSX.Element {
  const drop = useDrop<HTMLDivElement>(dropsOf(index, folder));
  return (
    <div
      ref={drop.ref}
      {...drop.attributes}
      {...drop.handlers}
      class={cx("entry", cut && "is-cut", drop.classes) + dropLineClass(index)}
      data-index={index}
      draggable
      onClick={(e) => act.click(index, e)}
      onDblClick={() => act.open(index)}
      onDragStart={(e) => startDrag(index, e)}
      onDragEnd={endDrag}
    >
      {children}
    </div>
  );
}

const isCut = isCutItem;

/** The item at a place counted over all the sections. */
function itemAt(sections: readonly GridSection<Item>[], at: number): Item | undefined {
  let left = at;
  for (const section of sections) {
    if (left < section.items.length) return section.items[left];
    left -= section.items.length;
  }
  return undefined;
}

/** An entry's name: a folder's, or a file's once its row is read. */
const nameOf = (item: Item | undefined): string | undefined =>
  item === undefined ? undefined : typeof item === "number" ? rows.row(item)?.name : item.name;

/** How each entry is announced in the grid: by its name, chosen or not, and "Cut" while it waits to be pasted. */
function optionOf(sections: readonly GridSection<Item>[], selection: Selection): (at: number) => GridOption {
  return (at) => {
    const item = itemAt(sections, at);
    return {
      selected: has(selection, at),
      label: nameOf(item),
      describedBy: item !== undefined && isCut(item) ? CUT_NOTE : undefined,
    };
  };
}

/** How each entry is drawn in `mode`: its cell, selected, renamed, cut or gone as the folder and the selection say. */
function entryDrawer(mode: viewmode.ViewMode, selection: Selection): (item: Item, index: number) => JSX.Element {
  const renaming = rn.target.value;
  const editing = (item: Item): boolean =>
    renaming?.where === "entries" &&
    renaming.id === keyOf(item) &&
    (renaming.kind === "file") === (typeof item === "number");
  // A library folder that cannot be reached: its files are drawn gone, its folders dimmed (board 8).
  const away = Boolean(s.location.value?.dir.unreachable);
  const dim = (item: Item): boolean => isCut(item) || (away && typeof item !== "number");
  return (item, index) => (
    <Entry index={index} folder={typeof item === "number" ? undefined : item} cut={dim(item)}>
      {cellFor(mode, {
        item,
        selected: has(selection, index),
        editing: editing(item),
        cut: dim(item),
        gone: away,
        cursor: selection.cursor === index,
      })}
    </Entry>
  );
}

/** The open folder's subfolders and files, in the chosen view. */
export function Entries(): JSX.Element {
  const mode = viewmode.view.value;
  const selection = s.selection.value;
  void rows.rowsVersion.value; // draw again when rows arrive
  void matchesVersion.value; // and when it is known where they matched a search
  void personVersion.value; // and how they were found by a person searched (board 159)
  void palettesVersion.value; // and when their palettes arrive while a colour is searched
  const table = mode === "details";
  const sections = sectionsFor(mode, s.dirs(), { ids: s.ids.value, groups: groups.value });
  const renderItem = entryDrawer(mode, selection);
  return (
    <div
      class={`files grid-fill files--${mode}`}
      role={table ? "grid" : undefined}
      aria-label={table ? t("files.label") : undefined}
      aria-multiselectable={table ? true : undefined}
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
        listKey={rows.generation.value}
        initialTop={viewmode.startTop.value}
        onScroll={viewmode.scrolled}
        onRange={(drawn) => wanted(sections, drawn)}
        cursor={selection.cursor}
        onMove={act.moveByKey}
        role={table ? "rowgroup" : "listbox"}
        option={optionOf(sections, selection)}
        ring={!cursorAlone(selection)}
        {...(table ? {} : { "aria-label": t("files.label") })}
      />
      <span id={CUT_NOTE} hidden>
        {t("files.cut")}
      </span>
    </div>
  );
}
