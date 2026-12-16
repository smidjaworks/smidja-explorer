// The commands of the menus that are on one thing: a folder of the tree
// (design board 26), and what every menu of a folder has for its subfolders
// and for importing (boards 54, 55, 90, 97 and 118). No key of a map asks
// for them, but for Shift N and F2 on a folder of the tree (board 232) and
// Shift S on a picture of an import's result.

import { table } from "./define";

/** A folder in the tree: a new tab, Explorer, the path, a pin (board 34), leaving it out of the library or taking a library folder off the list, and looking for changes. */
export const tree = table({
  newTab: { label: "tree.newTab" },
  reveal: { label: "action.reveal" },
  copyPath: { label: "action.copyPath" },
  pin: { label: "pins.menu.pin" },
  nsfw: { label: "nsfw.markDir", keys: ["shift+n"] }, // on the row that has the focus (board 232)
  exclude: { label: "tree.exclude" },
  remove: { label: "tree.remove" },
  lookAgain: { label: "tree.lookAgain" },
});

/** The row of the tree that has the focus: its folder renamed where it stands, the name a field in the row. */
export const treeRow = table({
  rename: { label: "action.rename", keys: ["F2"] },
});

/** A folder, in whichever menu it is: importing into it with tags, copying up from its subfolders, describing it, writing its metadata files. */
export const folder = table({
  importHere: { label: "folderImport.menu" }, // Ctrl+I is the browser's, into the folder selected or open
  copyUp: { label: "copyUp.menu" },
  describeDir: { label: "describeAsk.menu.dir" },
  metadataDir: { label: "metafiles.menu" },
  lookSequences: { label: "sequences.look.menu" }, // board 126
});

/** The first lines of every picture's menu (board 71), on the files of the screen it is opened on: Open, Find similar, Like this palette (board 80), Show in Explorer. The key beside one is the screen's own for the same (views/pictureLines.ts); Shift+S is also what a picture of the import's result answers while it has the focus. */
export const picture = table({
  open: { label: "action.open" },
  similar: { label: "action.findSimilar", keys: ["shift+s"] },
  palette: { label: "action.likePalette" },
  reveal: { label: "action.reveal" },
});

/** A tab of the window's strip (board 148): pin or unpin it, close it, close the other tabs, or those left or right of it. Ctrl+W is the tabs' own, and closes the tab in front. */
export const tab = table({
  pin: { label: "tabs.menu.pin" },
  unpin: { label: "tabs.menu.unpin" },
  close: { label: "tabs.menu.close" },
  closeOthers: { label: "tabs.menu.closeOthers" },
  closeLeft: { label: "tabs.menu.closeLeft" },
  closeRight: { label: "tabs.menu.closeRight" },
});
