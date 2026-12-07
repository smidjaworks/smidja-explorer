// The keyboard help (design board 13): every key the app answers to, in the
// groups of the board, selecting by kind of list (board 113), and Mouse, the drags (board 104), and the search
// over them. What each row does is in the catalogue under help.*; its keys
// are the bindings of the registry of commands (commands.ts), written by
// the one formatter of key hints, so the help cannot say another key than
// the one that works. This module holds the rows' order and their commands.

import { signal } from "@preact/signals";
import { hintKey, keysOf, type CommandId, type PlainKey, type Scope } from "./commands";

/** The keys of a row: each a binding of the registry, or several of which any one will do ("F or 0"). */
export type RowKey = string | readonly string[];

/** A row of the help: what it is (help.<id> in the catalogue), and its keys from the registry, or the catalogue's words for what no command has (the mouse, the keys of a list itself). */
export interface HelpRow<I extends string = string> {
  id: I;
  keys: readonly RowKey[];
  /** The catalogue's text for the keys, for a row no binding of the registry writes. */
  text?: PlainKey;
}

/** The key written beside a command: its binding in the registry. */
function key<S extends Scope>(scope: S, id: CommandId<S>): string {
  const found = hintKey(scope, id);
  if (found === undefined) throw new Error(`the key help names ${scope}/${id}, which has no key`);
  return found;
}

/** A row whose keys are bindings of the registry. */
const row = <const I extends string>(id: I, ...keys: RowKey[]): HelpRow<I> => ({ id, keys });

/** A row the catalogue writes the keys of. */
const said = <const I extends string>(id: I, text: PlainKey): HelpRow<I> => ({ id, keys: [], text });

const b = (id: CommandId<"browser">): string => key("browser", id);
const tab = (id: CommandId<"tabs">): string => key("tabs", id);
const v = (id: CommandId<"viewer">): string => key("viewer", id);

export const groups = [
  {
    id: "move",
    rows: [
      row("open", b("open")),
      row("up", b("up")),
      row("backForward", b("back"), b("forward")),
      row("address", b("address")),
      row("filter", b("filter")),
      row("refresh", b("refresh")),
      row("pin", b("togglePin")),
      said("openPin", "key.openPin"),
    ],
  },
  {
    id: "tabs",
    rows: [
      row("newTab", tab("tab.new")),
      row("closeTab", tab("tab.close")),
      row("stepTab", tab("tab.next"), tab("tab.previous")),
      said("middleClick", "key.middleClick"),
    ],
  },
  // How each kind of list picks (ADR 0060, board 113)
  {
    id: "grid",
    rows: [
      said("cursor", "key.cursor"),
      said("extend", "key.extend"),
      said("ctrlCursor", "key.ctrlCursor"),
      row("groupStep", b("groupPrevious"), b("groupNext")),
      said("toggle", "key.toggle"),
      said("ctrlToggle", "key.ctrlToggle"),
      row("all", b("selectAll")),
      row("clear", b("clearSelection")),
    ],
  },
  {
    id: "table",
    rows: [
      said("tableChoose", "key.tableChoose"),
      said("tableRun", "key.tableRun"),
      said("tableFocus", "key.tableFocus"),
      said("tableSpace", "key.tableSpace"),
      said("tableToggle", "key.tableToggle"),
      said("tableAll", "key.tableAll"),
      said("tableClear", "key.tableClear"),
    ],
  },
  {
    id: "ticks",
    rows: [
      said("tickCursor", "key.tickCursor"),
      said("tick", "key.tick"),
      said("tickRun", "key.tickRun"),
      said("tickAll", "key.tickAll"),
      said("tickOpen", "key.tickOpen"),
    ],
  },
  {
    id: "files",
    rows: [
      row("rename", b("rename")),
      row("copyCutPaste", b("copy"), b("cut"), b("paste")),
      row("delete", b("delete")),
      row("newFolder", b("newFolder")),
      row("importHere", b("importHere")),
      row("copyPath", b("copyPath")),
      row("reveal", b("reveal")),
      row("undo", tab("edit.undo")),
      row("redo", tab("edit.redo")),
      row("favourite", b("favourite")),
      row("similar", b("similar")),
      row("palette", b("palette")),
    ],
  },
  {
    id: "viewer",
    rows: [
      row("stepImage", v("previous"), v("next")),
      row("stepSequence", v("stepUp"), v("stepDown")),
      row("fitFull", keysOf("viewer", "fit"), v("full")),
      row("fill", v("fill")),
      row("zoomStep", v("zoomIn"), v("zoomOut")),
      said("zoom", "key.zoom"),
      row("turn", v("turnRight"), v("turnLeft")),
      row("flipGrey", v("flipX"), v("flipY"), v("grey")),
      row("fullScreen", ...keysOf("viewer", "fullScreen")),
      row("navigator", v("navigator")),
      row("faces", v("faces")),
      row("tag", v("tag")),
      row("confirmAll", v("confirmAll")),
      row("back", v("back")),
    ],
  },
  {
    id: "view",
    rows: [
      row("views", b("view.grid"), b("view.list"), b("view.details"), b("view.cards")),
      row("size", b("bigger"), b("smaller")),
      row("saveView", b("saveView")),
      row("settings", tab("tab.settings")),
      row("review", tab("tab.review")),
      row("tags", tab("tab.tags")),
      row("duplicates", tab("tab.duplicates")),
      row("descriptions", tab("tab.descriptions")),
      row("queue", tab("tab.queue")),
      row("queueSection", key("queue", "section.previous"), key("queue", "section.next")),
      row("queueFocus", key("queue", "section.focus")),
      row("history", tab("tab.history")),
      row("quit", tab("app.quit")),
    ],
  },
  // The drops, so they are found (board 104)
  {
    id: "mouse",
    rows: [
      said("dragMove", "key.dragMove"),
      said("dragCopy", "key.dragCopy"),
      said("dragIn", "key.dragIn"),
      said("dragInMove", "key.dragInMove"),
      said("dragTag", "key.dragTag"),
    ],
  },
] as const;

export type Group = (typeof groups)[number];
export type GroupId = Group["id"];
export type Row = Group["rows"][number];
export type RowId = Row["id"];

/** A group with the rows that are left after a search. */
export interface Found {
  id: GroupId;
  rows: readonly Row[];
}

/** True while the help is over the window. */
export const open = signal(false);

export const show = (): void => {
  open.value = true;
};

export const hide = (): void => {
  open.value = false;
};

export const toggle = (): void => {
  open.value = !open.value;
};

/** The groups with the rows whose texts hold the search, ignoring case; a group with none is left out. */
export function matching(search: string, texts: (row: Row) => readonly string[]): Found[] {
  const wanted = search.trim().toLowerCase();
  const fits = (row: Row): boolean => wanted === "" || texts(row).some((text) => text.toLowerCase().includes(wanted));
  return groups
    .map((group): Found => ({ id: group.id, rows: group.rows.filter(fits) }))
    .filter((group) => group.rows.length > 0);
}
