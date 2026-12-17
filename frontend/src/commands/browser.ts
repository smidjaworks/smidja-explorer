// The commands of the browser (design board 13) and of every tab: the keys
// that work anywhere in the window, and what the context menu of the open
// folder runs.

import { table } from "./define";

/** The open folder and what is selected in it. The keys that move the cursor belong to the grid itself, and Enter and Space to the list of files. */
export const browser = table({
  back: { label: "toolbar.back", keys: ["alt+ArrowLeft", "Backspace"] },
  forward: { label: "toolbar.forward", keys: ["alt+ArrowRight"] },
  up: { label: "toolbar.up", keys: ["alt+ArrowUp"] },
  refresh: { label: "action.refresh", keys: ["F5"] },
  selectAll: { label: "help.all", keys: ["ctrl+a"] },
  clearSelection: { label: "help.clear", keys: ["Escape"] },
  copyPath: { label: "action.copyPath", keys: ["ctrl+shift+c"] },
  reveal: { label: "action.reveal", keys: ["ctrl+e"] },
  delete: { label: "action.recycle", keys: ["Delete"] },
  rename: { label: "action.rename", keys: ["F2"] },
  newFolder: { label: "action.newFolder", keys: ["ctrl+shift+n"] },
  importHere: { label: "folderImport.menu", keys: ["ctrl+i"] }, // import a folder here, with tags (board 90)
  cut: { label: "action.cut", keys: ["ctrl+x"] },
  copy: { label: "action.copy", keys: ["ctrl+c"] },
  paste: { label: "action.paste", keys: ["ctrl+v"] },
  pasteInto: { label: "action.pasteInto" },
  tags: { label: "tags.title", keys: ["t"] },
  filter: { label: "help.filter", keys: ["ctrl+k", "ctrl+f", "F3"], hint: "ctrl+k" },
  address: { label: "help.address", keys: ["ctrl+l"] },
  "pane.next": { label: "command.pane.next", keys: ["F6"] }, // the folder tree, the files, the toolbar, as Explorer's F6
  "pane.previous": { label: "command.pane.previous", keys: ["shift+F6"] },
  bigger: { label: "command.bigger", keys: ["ctrl+=", "ctrl++", "ctrl+shift++"], hint: "ctrl++" },
  smaller: { label: "command.smaller", keys: ["ctrl+-"] },
  "view.grid": { label: "view.grid", keys: ["ctrl+1"] },
  "view.list": { label: "view.list", keys: ["ctrl+2"] },
  "view.details": { label: "view.details", keys: ["ctrl+3"] },
  "view.cards": { label: "view.cards", keys: ["ctrl+4"] }, // after the three it had before Cards (board 115)
  groupPrevious: { label: "command.groupPrevious", keys: ["ctrl+ArrowUp"] },
  groupNext: { label: "command.groupNext", keys: ["ctrl+ArrowDown"] },
  togglePin: { label: "pins.menu.pin", keys: ["ctrl+d"] },
  favourite: { label: "action.favourite", keys: ["s"] },
  nsfw: { label: "nsfw.mark", keys: ["shift+n"] }, // the files or folders picked marked NSFW, or the marks off (board 232)
  saveView: { label: "help.saveView", keys: ["ctrl+s"] },
  similar: { label: "action.findSimilar", keys: ["shift+s"] }, // find similar (board 25); S alone is favourites (board 41)
  palette: { label: "action.likePalette", keys: ["shift+c"] }, // like this palette (board 80); Ctrl+Shift+C copies the path
  compare: { label: "comparePicked.open", keys: ["c"] }, // 2 to 4 picked side by side (board 220)
  // ---- the menu's own: no key of the map asks for them ----
  tagPicture: { label: "tagpic.use.menu" }, // the picture of a tag (board 231), done rarely
  open: { label: "action.open", hint: "Enter" }, // Enter is the list's
  openExternal: { label: "viewer.openExternal" }, // a file that opens in the viewer, in its own program instead (board 256)
  showInFolder: { label: "action.showInFolder" },
  toStart: { label: "action.toStart" },
  toEnd: { label: "action.toEnd" },
  recycle: { label: "action.recycle" }, // in a collection, where Delete takes the file out of it (board 41)
  makeSequence: { label: "command.makeSequence" },
  groupFiles: { label: "group.make" }, // board 257
  ungroupFiles: { label: "group.ungroup" },
  addToSequence: { label: "sequences.addTo.menu" }, // board 128
  explainSequence: { label: "sequences.explain.menu" }, // board 127
  suggest: { label: "action.suggestTags" },
  describe: { label: "action.describeNow" },
  metadataFiles: { label: "metafiles.menu" },
});

/** The search field's own keys (board 182): Enter is the field's, the line under the cursor or the text as typed; Shift+Enter searches by what the pictures show, the whole text a sentence. */
export const searchField = table({
  sentence: { label: "search.suggest.sentenceOff", keys: ["shift+Enter"] },
});

/**
 * The keys of the tabs, those that open the settings', the Descriptions
 * (board 96), the Queue's tab (board 110), Review, Tags, Duplicates and
 * History (board 130) and Extensions (board 223), Quit (board 33), and undo and redo (board 42). They
 * work on every tab, the settings' too.
 */
export const tabs = table({
  "tab.new": { label: "tabs.new", keys: ["ctrl+t"] },
  "tab.close": { label: "help.closeTab", keys: ["ctrl+w"] },
  "tab.next": { label: "command.tab.next", keys: ["ctrl+Tab"] },
  "tab.previous": { label: "command.tab.previous", keys: ["ctrl+shift+Tab"] },
  "tab.settings": { label: "help.settings", keys: ["ctrl+,"] },
  "tab.descriptions": { label: "help.descriptions", keys: ["ctrl+shift+d"] }, // Ctrl+D pins (board 34)
  "tab.queue": { label: "help.queue", keys: ["ctrl+j"] }, // as a browser's downloads (board 110)
  "tab.review": { label: "help.review", keys: ["ctrl+shift+r"] }, // the tools' keys (board 130)
  "tab.tags": { label: "help.tags", keys: ["ctrl+shift+t"] },
  "tab.duplicates": { label: "help.duplicates", keys: ["ctrl+shift+u"] }, // Ctrl+Shift+D is Descriptions
  "tab.history": { label: "help.history", keys: ["ctrl+h"] },
  "tab.extensions": { label: "help.extensions", keys: ["ctrl+shift+x"] }, // the Extensions tab (board 223, X4)
  "nsfw.show": { label: "settings.showNsfw", keys: ["ctrl+shift+h"] }, // files marked NSFW shown or hidden, from any tab (board 233)
  "app.quit": { label: "help.quit", keys: ["ctrl+q"] },
  "edit.undo": { label: "help.undo", keys: ["ctrl+z"], fields: true },
  "edit.redo": { label: "history.redo", keys: ["ctrl+y", "ctrl+shift+z"], fields: true },
});
