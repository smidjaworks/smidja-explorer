// The keyboard help (design board 13): every key the app answers to, in the
// groups of the board, selecting by kind of list (board 113), and Mouse, the drags (board 104), then each
// tool's keys, and the search over them. What each row of the board's groups
// does is in the catalogue under help.*; a tool's rows are its commands'
// own labels. Every key is a binding of the registry of commands
// (commands.ts), written by the one formatter of key hints, so the help
// cannot say another key than the one that works. This module holds the
// rows' order and their commands.

import { signal } from "@preact/signals";
import { definition, hintKey, idsOf, keysOf, type CommandId, type PlainKey, type Scope } from "./commands";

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

/** A row named by its command's own label, as the menus name it: for what the board's groups have no help.* text for. */
export interface CommandRow {
  id: string;
  label: PlainKey;
  keys: readonly RowKey[];
}

/** A command's row, by the label of its table. */
function command<S extends Scope>(scope: S, id: CommandId<S>): CommandRow {
  return { id: `${scope}.${id}`, label: definition(scope, id).label, keys: [key(scope, id)] };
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
      row("panes", b("pane.next"), b("pane.previous")),
      row("filter", b("filter")),
      command("searchField", "sentence"),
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
      command("browser", "tags"),
      command("browser", "compare"),
      row("nsfw", b("nsfw")),
    ],
  },
  {
    id: "viewer",
    rows: [
      row("stepImage", v("previous"), v("next")),
      command("viewer", "first"),
      command("viewer", "last"),
      row("stepSequence", v("stepUp"), v("stepDown")),
      row("fit", keysOf("viewer", "fit")),
      row("full", v("full")),
      row("fill", v("fill")),
      row("zoomStep", v("zoomIn"), v("zoomOut")),
      said("zoom", "key.zoom"),
      row("turn", v("turnRight"), v("turnLeft")),
      row("flip", v("flipX"), v("flipY")),
      row("grey", v("grey")),
      row("fullScreen", ...keysOf("viewer", "fullScreen")),
      row("play", v("play")),
      row("seek", v("seekBack"), v("seekOn")),
      row("mute", v("mute")),
      row("subtitles", v("subtitles")),
      row("navigator", v("navigator")),
      row("faces", v("faces")),
      row("faceYes", v("faceYes")),
      row("faceNot", v("faceNot")),
      row("nextFace", v("nextFace")),
      row("tag", v("tag")),
      row("confirmAll", v("confirmAll")),
      command("viewer", "drawFace"),
      command("viewer", "favourite"),
      command("viewer", "nsfw"),
      command("viewer", "similar"),
      command("viewer", "palette"),
      command("viewer", "delete"),
      row("back", v("back")),
    ],
  },
  {
    id: "view",
    rows: [
      row("views", b("view.grid"), b("view.list"), b("view.details"), b("view.cards")),
      row("size", b("bigger"), b("smaller")),
      row("saveView", b("saveView")),
      command("tabs", "nsfw.show"),
      row("settings", tab("tab.settings")),
      row("review", tab("tab.review")),
      row("descriptions", tab("tab.descriptions")),
      row("tags", tab("tab.tags")),
      row("duplicates", tab("tab.duplicates")),
      row("queue", tab("tab.queue")),
      row("queueSection", key("queue", "section.previous"), key("queue", "section.next")),
      row("queueFocus", key("queue", "section.focus")),
      row("history", tab("tab.history")),
      row("extensions", tab("tab.extensions")),
      row("guide", key("guideKey", "open")),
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

/** The tools whose keys work while their tab is in front, in the order of the tabs, each with its title. */
const tools = {
  review: "help.group.review",
  tagMatch: "help.group.tagMatch",
  tagManager: "help.group.tagManager",
  faces: "help.group.faces",
  dupes: "help.group.dupes",
  lookalikes: "help.group.lookalikes",
  similar: "help.group.similar",
  compare: "help.group.compare",
  sequences: "help.group.sequences",
  batches: "help.group.batches",
  descriptions: "help.group.descriptions",
  descriptionsReading: "help.group.descriptionsReading",
  history: "help.group.history",
  fileLog: "help.group.fileLog",
  extensions: "help.group.extensions",
  settings: "help.group.settings",
  guide: "help.group.guide",
} as const satisfies Partial<Record<Scope, PlainKey>>;

export type ToolScope = keyof typeof tools;

/** A tool's rows: each command with a key, those of one label on one row (the four arrows that choose a copy). */
function toolRows(scope: ToolScope): CommandRow[] {
  const rows = new Map<PlainKey, CommandRow>();
  for (const id of idsOf(scope)) {
    const first = hintKey(scope, id);
    if (first === undefined) continue;
    const label = definition(scope, id).label;
    const had = rows.get(label);
    rows.set(label, { id: had?.id ?? `${scope}.${id}`, label, keys: [...(had?.keys ?? []), first] });
  }
  return [...rows.values()];
}

/** A tool's group: its title and its rows, from the registry's table. */
export interface ToolGroup {
  id: ToolScope;
  title: PlainKey;
  rows: readonly CommandRow[];
}

/** Every tool's keys, in the order of the tabs. */
export const toolGroups: readonly ToolGroup[] = Object.entries(tools).flatMap(([scope, title]) =>
  isTool(scope) ? [{ id: scope, title, rows: toolRows(scope) }] : [],
);

/** Whether a name is one of the tools of the help. */
function isTool(name: string): name is ToolScope {
  return Object.hasOwn(tools, name);
}

export type Group = (typeof groups)[number];
export type GroupId = Group["id"];
export type Row = Group["rows"][number] | CommandRow;

/** A group with the rows that are left after a search: one of the board's, or a tool's. */
export interface Found {
  id: GroupId | ToolScope;
  rows: readonly Row[];
}

/** Every group in the order of the list of Settings › Keyboard (board 216): the board's groups, then each tool's. */
export const allGroups: readonly Found[] = [...groups, ...toolGroups];

/** Whether a group's keys work everywhere, or only in its tool. */
export const isToolGroup = (id: Found["id"]): id is ToolScope => isTool(id);

/** The group last chosen in Settings › Keyboard, kept while the app runs; Move around at first. */
export const chosen = signal<Found["id"]>("move");

/** The group next to the one chosen, a step up or down the list; the same one at either end. */
export function stepGroup(from: Found["id"], step: 1 | -1): Found["id"] {
  const at = allGroups.findIndex((g) => g.id === from);
  return allGroups[Math.min(Math.max(at + step, 0), allGroups.length - 1)]?.id ?? from;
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
  return allGroups
    .map((group): Found => ({ id: group.id, rows: group.rows.filter(fits) }))
    .filter((group) => group.rows.length > 0);
}
