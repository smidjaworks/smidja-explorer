// The keyboard help (design board 13): every key the app answers to, in the
// groups of the board, selecting by kind of list (board 113), and Mouse, the drags (board 104), and the search
// over them. The texts are in the catalogue, what each does under help.*
// and its key under key.*; this module holds only their order.

import { signal } from "@preact/signals";

export const groups = [
  { id: "move", rows: ["open", "up", "backForward", "address", "filter", "refresh", "pin", "openPin"] },
  { id: "tabs", rows: ["newTab", "closeTab", "stepTab", "middleClick"] },
  // How each kind of list picks (ADR 0060, board 113)
  { id: "grid", rows: ["cursor", "extend", "ctrlCursor", "groupStep", "toggle", "ctrlToggle", "all", "clear"] },
  {
    id: "table",
    rows: ["tableChoose", "tableRun", "tableFocus", "tableSpace", "tableToggle", "tableAll", "tableClear"],
  },
  { id: "ticks", rows: ["tickCursor", "tick", "tickRun", "tickAll", "tickOpen"] },
  {
    id: "files",
    rows: [
      "rename",
      "copyCutPaste",
      "delete",
      "newFolder",
      "importHere",
      "copyPath",
      "reveal",
      "undo",
      "redo",
      "favourite",
      "similar",
      "palette",
    ],
  },
  {
    id: "viewer",
    rows: [
      "stepImage",
      "stepSequence",
      "fitFull",
      "fill",
      "zoomStep",
      "zoom",
      "turn",
      "flipGrey",
      "fullScreen",
      "navigator",
      "faces",
      "tag",
      "confirmAll",
      "back",
    ],
  },
  {
    id: "view",
    rows: [
      "views",
      "size",
      "saveView",
      "settings",
      "review",
      "tags",
      "duplicates",
      "descriptions",
      "queue",
      "queueSection",
      "history",
      "quit",
    ],
  },
  // The drops, so they are found (board 104)
  { id: "mouse", rows: ["dragMove", "dragCopy", "dragIn", "dragInMove", "dragTag"] },
] as const;

export type Group = (typeof groups)[number];
export type GroupId = Group["id"];
export type Row = Group["rows"][number];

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
