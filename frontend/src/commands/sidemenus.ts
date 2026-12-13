// The commands of the sidebar's own things and of the small menus beside
// the lists: a pin (design board 34), a collection and a saved view (board
// 40), the Library folders' heading (board 90), a row of the Queue's lists
// (boards 95 and 108), a colour of the viewer's palette (board 79) and the
// tags picked in the tag manager (board 74). A key is written beside a
// command only where it does that same thing on the thing that has the
// focus.

import { table } from "./define";

/**
 * A pin (board 34): what a key does on the one that has the focus, then the
 * rest of its menu and of the menu of a pin whose folder or file is gone.
 * Enter is the row's own, a button; Ctrl+Shift+Up and Down are the list's,
 * which moves the row. Ctrl+Shift+C stays the browser's, the path of what
 * is selected, so Copy path has no key here.
 */
export const pin = table({
  rename: { label: "pins.menu.rename", keys: ["F2"] },
  unpin: { label: "pins.menu.unpin", keys: ["ctrl+d", "Delete"] },
  up: { label: "pins.menu.up", keys: ["ctrl+shift+ArrowUp"] },
  down: { label: "pins.menu.down", keys: ["ctrl+shift+ArrowDown"] },
  nsfw: { label: "nsfw.markDir", keys: ["shift+n"] }, // a pinned folder alone (board 232)
  previous: { label: "command.pin.previous", keys: ["ArrowUp"] },
  next: { label: "command.pin.next", keys: ["ArrowDown"] },
  // ---- the menu's own: no key of the map asks for them ----
  open: { label: "pins.menu.open", hint: "Enter" },
  newTab: { label: "pins.menu.newTab" },
  reveal: { label: "pins.menu.reveal" },
  copyPath: { label: "pins.menu.copyPath" },
  icon: { label: "pins.menu.icon" },
  lookAgain: { label: "pins.menu.lookAgain" },
  pointAt: { label: "pins.menu.pointAt" },
});

/** A collection of the sidebar (board 40). The keys beside its lines are the row's own: Enter on its button, F2 with whatever held, Ctrl+Shift+Up and Down by the list. */
export const collection = table({
  open: { label: "collections.menu.open", hint: "Enter" },
  newTab: { label: "collections.menu.newTab" },
  rename: { label: "collections.menu.rename", keys: ["F2"] },
  up: { label: "collections.menu.up", keys: ["ctrl+shift+ArrowUp"] }, // the list moves it
  down: { label: "collections.menu.down", keys: ["ctrl+shift+ArrowDown"] },
  export: { label: "collections.menu.export" },
  delete: { label: "collections.menu.delete" },
});

/** A saved view of the sidebar (board 40), and one whose folder is gone. The keys beside its lines are the row's own, as a collection's. */
export const savedView = table({
  open: { label: "views.menu.open", hint: "Enter" },
  newTab: { label: "views.menu.newTab" },
  rename: { label: "views.menu.rename", keys: ["F2"] },
  up: { label: "views.menu.up", keys: ["ctrl+shift+ArrowUp"] }, // the list moves it
  down: { label: "views.menu.down", keys: ["ctrl+shift+ArrowDown"] },
  delete: { label: "views.menu.delete" },
  lookAgain: { label: "views.menu.lookAgain" },
  wholeLibrary: { label: "views.menu.wholeLibrary" },
});

/** The menu of the sidebar's Library folders (board 90). Its import goes into the open folder or one chosen in the dialog; Ctrl+I is the browser's, into the folder selected, and nothing outside the library. */
export const libraryFolders = table({
  import: { label: "sidebar.library.import" },
  add: { label: "sidebar.library.add" },
  folders: { label: "sidebar.library.settings" },
});

/** The failed files of the Queue (boards 95 and 108), one row or the rows picked. Enter is the table's own. No key copies a path while the Queue is in front. */
export const queueFailed = table({
  open: { label: "action.open", hint: "Enter" },
  folder: { label: "action.showInFolder" },
  show: { label: "queue.picked.show" },
  copy: { label: "action.copyPath" },
  retry: { label: "done.tryAgain" },
});

/** The processed files of the Queue: the lines of the failed files, and Describe again on a description. */
export const queueDone = table({
  open: { label: "action.open", hint: "Enter" },
  folder: { label: "action.showInFolder" },
  show: { label: "queue.picked.show" },
  copy: { label: "action.copyPath" },
  retry: { label: "done.tryAgain" },
  again: { label: "description.menu.again" },
});

/** A colour of the viewer's palette (board 79): Enter is the swatch's own, a button; Ctrl+C on it copies its code. */
export const swatch = table({
  search: { label: "palette.menu.search", hint: "Enter" },
  copy: { label: "command.swatch.copy", keys: ["ctrl+c"] },
});

/** The tags picked in the tag manager (board 74). Escape is the tab's own: it clears the picks before it goes back. */
export const tagPicks = table({
  merge: { label: "command.tagPicks.merge" },
  clear: { label: "selection.clear", hint: "Escape" },
});
