// The commands of the menus that are on one thing: a folder of the tree
// (design board 26), and what every menu of a folder has for its subfolders
// and for importing (boards 54, 55, 90, 97 and 118). No key of a map asks
// for them.

import { table } from "./define";

/** A folder in the tree: a new tab, Explorer, the path, a pin (board 34), leaving it out of the library or taking a library folder off the list, and looking for changes. */
export const tree = table({
  newTab: { label: "tree.newTab" },
  reveal: { label: "action.reveal" },
  copyPath: { label: "action.copyPath" },
  pin: { label: "pins.menu.pin" },
  exclude: { label: "tree.exclude" },
  remove: { label: "tree.remove" },
  lookAgain: { label: "tree.lookAgain" },
});

/** A folder, in whichever menu it is: importing into it with tags, copying up from its subfolders, describing it, writing its metadata files. */
export const folder = table({
  importHere: { label: "folderImport.menu" }, // Ctrl+I is the browser's, into the folder selected or open
  copyUp: { label: "copyUp.menu" },
  describeDir: { label: "describeAsk.menu.dir" },
  metadataDir: { label: "metafiles.menu" },
});
