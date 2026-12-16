// The commands of the tool tabs: what a key asks of each while its tab is
// in front. The tabs' own keys (./browser) work on all of them.

import { table } from "./define";

/** The Queue's sections (board 110): Ctrl+Up and Ctrl+Down move between them, as between date groups; F6 between the list of sections and the page. */
export const queue = table({
  "section.previous": { label: "command.queue.previous", keys: ["ctrl+ArrowUp"] },
  "section.next": { label: "command.queue.next", keys: ["ctrl+ArrowDown"] },
  "section.focus": { label: "command.queue.focus", keys: ["F6"] },
});

/** The review screen (board 4): its key hints, and find similar (board 71). The arrow keys move through the files in the grid itself. */
export const review = table({
  tick: { label: "review.keys.tick", keys: [" "] },
  confirm: { label: "review.keys.confirm", keys: ["a"] },
  reject: { label: "review.keys.reject", keys: ["r"] },
  nextGroup: { label: "command.review.nextGroup", keys: ["j"] },
  previousGroup: { label: "command.review.previousGroup", keys: ["k"] },
  open: { label: "review.keys.open", keys: ["Enter"] },
  similar: { label: "action.findSimilar", keys: ["shift+s"] },
  find: { label: "command.list.find", keys: ["ctrl+k"] },
  pickFirst: { label: "command.review.pickFirst", keys: ["1"] }, // a conflict's first candidate (board 152)
  pickSecond: { label: "command.review.pickSecond", keys: ["2"] },
});

/** The files of a group in Review, while one has the focus: the window's Ctrl+A does not hear it (board 109). */
export const reviewFiles = table({
  tickAll: { label: "review.keys.all", keys: ["ctrl+a"] },
});

/** Images for a tag (board 27), as Review's files (board 113, D5, board 134): tick the file under the cursor, tick every file, confirm or reject, open it, find similar. */
export const tagMatch = table({
  tick: { label: "review.keys.tick", keys: [" "] },
  tickAll: { label: "review.keys.all", keys: ["ctrl+a"] },
  confirm: { label: "review.keys.confirm", keys: ["a"] },
  reject: { label: "review.keys.reject", keys: ["r"] },
  open: { label: "review.keys.open", keys: ["Enter"] },
  similar: { label: "action.findSimilar", keys: ["shift+s"] },
});

/** The file log (board 62): Up and Down choose an entry, with whatever held. */
export const fileLog = table({
  previous: { label: "command.list.previous", keys: ["ArrowUp"] },
  next: { label: "command.list.next", keys: ["ArrowDown"] },
});

/** The Batches tab (board 52), with whatever held: Up and Down choose, Enter opens, Ctrl+Enter in a new tab, F2 renames; Ctrl+K finds, K alone is nothing. */
export const batches = table({
  previous: { label: "command.list.previous", keys: ["ArrowUp"] },
  next: { label: "command.list.next", keys: ["ArrowDown"] },
  open: { label: "batches.keys.open", keys: ["Enter"] },
  openTab: { label: "batches.keys.openTab", keys: ["ctrl+Enter"] },
  rename: { label: "batches.keys.rename", keys: ["F2"] },
  find: { label: "batches.keys.find", keys: ["ctrl+k"] },
});

/** The Descriptions tab's list (board 239), in Lines and in Cards: the two views, Enter reads, F2 reads with the field open, Ctrl+F (and Ctrl+K, as in the other tools) finds. Up and Down choose while the keys are not in the list itself. */
export const descriptions = table({
  previous: { label: "command.list.previous", keys: ["ArrowUp"] },
  next: { label: "command.list.next", keys: ["ArrowDown"] },
  read: { label: "descriptions.keys.read", keys: ["Enter"] },
  rename: { label: "descriptions.keys.edit", keys: ["F2"] },
  find: { label: "descriptions.keys.find", keys: ["ctrl+f", "ctrl+k"] },
  lines: { label: "descriptions.keys.lines", keys: ["ctrl+1"] },
  cards: { label: "descriptions.keys.cards", keys: ["ctrl+2"] },
});

/** The cards of the Descriptions tab, while the grid has the focus; in Lines the keys that pick are the table's own. */
export const descriptionCards = table({
  selectAll: { label: "help.all", keys: ["ctrl+a"] },
});

/** Reading in the Descriptions tab (board 239): Left and Right walk the list, F2 edits, Ctrl+Enter saves and goes on, Enter opens the viewer, Escape goes back. */
export const descriptionsReading = table({
  previous: { label: "descriptions.keys.before", keys: ["ArrowLeft"] },
  next: { label: "descriptions.keys.next", keys: ["ArrowRight"] },
  rename: { label: "descriptions.keys.edit", keys: ["F2"] },
  saveNext: { label: "descriptions.keys.saveNext", keys: ["ctrl+Enter"] },
  open: { label: "descriptions.keys.open", keys: ["Enter"] },
  find: { label: "descriptions.keys.find", keys: ["ctrl+f", "ctrl+k"] },
  back: { label: "descriptions.keys.back", keys: ["Escape"] },
});

/** The History tab (board 62): Enter, with whatever held, shows the result of the import chosen; the rest of the chosen step's menu (boards 42 and 63) has no key. */
export const history = table({
  showResult: { label: "folderImport.result.show", keys: ["Enter"] },
  undoTo: { label: "history.undoTo" },
  fileLog: { label: "history.menu.fileLog" },
});

/** The tag manager: Ctrl+N alone is "New tag" (board 49, Q1); Ctrl+K finds. */
export const tagManager = table({
  newTag: { label: "tagman.new", keys: ["ctrl+n"] },
  find: { label: "command.list.find", keys: ["ctrl+k"] },
});

/**
 * The duplicates (boards 51 and 107): the keys move through the copies of
 * the group shown as in the browse grid (alone they pick the copy, with
 * Shift they stretch the run, with Ctrl they move the keys only), Ctrl+A
 * and Ctrl+Space pick, D (Don't remove), Delete and N answer the copies
 * picked, J and K step through the groups as in Review, M asks to move the
 * others, Shift+D keeps them all, Enter opens, Shift+S finds similar (board
 * 71). K is no answer here: it is previous on every answering screen.
 */
export const dupes = table({
  previousCopy: { label: "dupes.keys.choose", keys: ["ArrowLeft"] },
  nextCopy: { label: "dupes.keys.choose", keys: ["ArrowRight"] },
  copyAbove: { label: "dupes.keys.choose", keys: ["ArrowUp"] },
  copyBelow: { label: "dupes.keys.choose", keys: ["ArrowDown"] },
  "previousCopy.stretch": { label: "dupes.keys.run", keys: ["shift+ArrowLeft"] },
  "nextCopy.stretch": { label: "dupes.keys.run", keys: ["shift+ArrowRight"] },
  "copyAbove.stretch": { label: "dupes.keys.run", keys: ["shift+ArrowUp"] },
  "copyBelow.stretch": { label: "dupes.keys.run", keys: ["shift+ArrowDown"] },
  "previousCopy.keys": { label: "command.dupes.moveKeys", keys: ["ctrl+ArrowLeft"] },
  "nextCopy.keys": { label: "command.dupes.moveKeys", keys: ["ctrl+ArrowRight"] },
  "copyAbove.keys": { label: "command.dupes.moveKeys", keys: ["ctrl+ArrowUp"] },
  "copyBelow.keys": { label: "command.dupes.moveKeys", keys: ["ctrl+ArrowDown"] },
  pickAll: { label: "dupes.keys.all", keys: ["ctrl+a"] },
  togglePick: { label: "help.toggle", keys: [" ", "ctrl+ "] },
  keep: { label: "dupes.keys.keep", keys: ["d"] },
  bin: { label: "dupes.keys.bin", keys: ["Delete"] },
  notDuplicate: { label: "dupes.keys.notDuplicates", keys: ["n"] },
  nextGroup: { label: "command.review.nextGroup", keys: ["j"] },
  previousGroup: { label: "command.review.previousGroup", keys: ["k"] },
  moveOthers: { label: "dupes.keys.moveOthers", keys: ["m"] },
  keepAll: { label: "dupes.keepAll", keys: ["shift+d"] },
  keepOnly: { label: "command.dupes.keepOnly" }, // of the menu of the copies picked: no key
  open: { label: "review.keys.open", keys: ["Enter"] },
  similar: { label: "action.findSimilar", keys: ["shift+s"] },
  find: { label: "command.list.find", keys: ["ctrl+k"] },
});

/** The Extensions tab (boards 223 and 224): Ctrl+1, 2 and 3 go to Discover, Installed and Updates; Ctrl+F finds in Discover; Alt+Left goes back from an extension's page. */
export const extensions = table({
  discover: { label: "extab.keys.discover", keys: ["ctrl+1"] },
  installed: { label: "extab.keys.installed", keys: ["ctrl+2"] },
  updates: { label: "extab.keys.updates", keys: ["ctrl+3"] },
  find: { label: "extab.keys.find", keys: ["ctrl+f"] },
  back: { label: "extab.keys.back", keys: ["alt+ArrowLeft"] },
});

/**
 * The Sequences tab (board 125): Up and Down, or J and K as in Review,
 * choose a sequence, Left and Right a step; A and R answer as Review's
 * confirm and reject; N is Not a step of this for the step under the
 * keys (Delete is the recycle bin's alone); Enter opens the film.
 */
export const sequences = table({
  previous: { label: "sequences.keys.choose", keys: ["ArrowUp", "k"] },
  next: { label: "sequences.keys.choose", keys: ["ArrowDown", "j"] },
  previousStep: { label: "sequences.keys.step", keys: ["ArrowLeft"] },
  nextStep: { label: "sequences.keys.step", keys: ["ArrowRight"] },
  confirm: { label: "sequences.keys.confirm", keys: ["a"] },
  reject: { label: "sequences.keys.reject", keys: ["r"] },
  notStep: { label: "sequences.keys.notStep", keys: ["n"] },
  open: { label: "sequences.keys.film", keys: ["Enter"] },
  find: { label: "command.list.find", keys: ["ctrl+k"] },
});

/** The look-alike groups (board 11): select all, Space and Ctrl+Space pick the file under the cursor (board 113, D2), open the file, find similar, why it is here (board 64), Tags and favourites on the files picked (board 112). */
export const lookalikes = table({
  selectAll: { label: "help.all", keys: ["ctrl+a"] },
  toggle: { label: "help.toggle", keys: [" ", "ctrl+ "] },
  open: { label: "review.keys.open", keys: ["Enter", "shift+Enter", "alt+Enter", "alt+shift+Enter"] },
  similar: { label: "action.findSimilar", keys: ["shift+s"] },
  why: { label: "lookalikes.whyHere", keys: ["i", "shift+i"] },
  tags: { label: "tags.title", keys: ["t"] },
  favourite: { label: "action.favourite", keys: ["s"] },
  nsfw: { label: "nsfw.mark", keys: ["shift+n"] },
});

/**
 * The People tab (boards 163 and 212), as Review's keys: J and K choose a person or a
 * group; the arrows, Home and End move among the faces through Suggested
 * and Confirmed as one grid, with Shift ticking as they go; Space ticks the
 * face under the cursor and Ctrl+A every face of its part; A is the yes of
 * the part (Confirm), R its no (Reject, Not <name>, Not the same person); T
 * names the faces ticked; X marks the ticked, or the face under the cursor,
 * not a face; Enter opens the photo; Ctrl+K finds a person. A
 * group's More has Open the photos and Hide these faces; a hidden group,
 * Show again.
 */
export const faces = table({
  previous: { label: "faceview.keys.choose", keys: ["k"] },
  next: { label: "faceview.keys.choose", keys: ["j"] },
  left: { label: "faceview.keys.move", keys: ["ArrowLeft", "shift+ArrowLeft"] },
  right: { label: "faceview.keys.move", keys: ["ArrowRight", "shift+ArrowRight"] },
  up: { label: "faceview.keys.move", keys: ["ArrowUp", "shift+ArrowUp"] },
  down: { label: "faceview.keys.move", keys: ["ArrowDown", "shift+ArrowDown"] },
  first: { label: "faceview.keys.move", keys: ["Home"] },
  last: { label: "faceview.keys.move", keys: ["End"] },
  tick: { label: "review.keys.tick", keys: [" "] },
  tickAll: { label: "review.keys.all", keys: ["ctrl+a"] },
  name: { label: "faceview.keys.name", keys: ["t"] },
  yes: { label: "review.keys.confirm", keys: ["a"] },
  no: { label: "review.keys.reject", keys: ["r"] },
  notFace: { label: "faceview.keys.notFace", keys: ["x"] }, // not Delete: nothing is deleted (board 212, N2)
  open: { label: "faceview.keys.open", keys: ["Enter"] },
  find: { label: "command.list.find", keys: ["ctrl+k"] },
  // the lines of a group's More (board 151, section 13)
  openPhotos: { label: "faceview.openPhotos" },
  hide: { label: "faceview.hide" },
  show: { label: "faceview.show" },
  // the lines of the confirmed faces' More (board 163)
  someoneElse: { label: "faceview.someoneElse", hint: "t" },
  takeBack: { label: "faceview.takeBack" },
  findWith: { label: "faceview.findWith" },
  // a face's own menu in the row Marked not a face (board 212)
  isFace: { label: "faces.action.isFace" },
});

/** A find similar tab (board 25): open the first file, select all, Space and Ctrl+Space pick the file under the cursor (board 113, D2), find again from those selected, like the palette of the first (board 80), Tags and favourites on the files picked (board 112); by layout, why the file under the cursor is here (board 221). */
export const similar = table({
  open: { label: "review.keys.open", keys: ["Enter", "shift+Enter"] },
  selectAll: { label: "help.all", keys: ["ctrl+a"] },
  toggle: { label: "help.toggle", keys: [" ", "ctrl+ "] },
  findAgain: { label: "action.findSimilar", keys: ["shift+s"] },
  palette: { label: "action.likePalette", keys: ["shift+c"] },
  why: { label: "similar.layout.whyHere", keys: ["i", "shift+i"] },
  tags: { label: "tags.title", keys: ["t"] },
  favourite: { label: "action.favourite", keys: ["s"] },
  nsfw: { label: "nsfw.mark", keys: ["shift+n"] },
});

/** The settings (board 176): Ctrl+F, or Ctrl+K as in every tool, into the search over the sections. */
export const settings = table({
  find: { label: "settings.search", keys: ["ctrl+f", "ctrl+k"], hint: "ctrl+f" },
});

/** The keyboard help (board 13): ? opens and closes it on every screen, with Shift or without, as the keyboard makes it. */
export const keysHelp = table({
  toggle: { label: "help.title", keys: ["?", "shift+?"] },
});

/** F1 on every screen, Windows' key for help: the Guide tab at the article for where you are (board 138, D3). */
export const guideKey = table({
  open: { label: "guide.keys.open", keys: ["F1"] },
});

/** The Guide tab (boards 139 and 141): Ctrl+F into its search, back and forward through what was read, Up and Down another article (or another result while searching), Enter opens the result, F3 and Shift+F3 through the matches. */
export const guide = table({
  find: { label: "guide.keys.find", keys: ["ctrl+f"] },
  back: { label: "guide.keys.back", keys: ["alt+ArrowLeft"] },
  forward: { label: "guide.keys.forward", keys: ["alt+ArrowRight"] },
  previous: { label: "guide.keys.another", keys: ["ArrowUp"] },
  next: { label: "guide.keys.another", keys: ["ArrowDown"] },
  open: { label: "guide.keys.openHit", keys: ["Enter"] },
  nextMatch: { label: "guide.keys.nextMatch", keys: ["F3"] },
  previousMatch: { label: "guide.keys.previousMatch", keys: ["shift+F3"] },
});

/** Compare (board 220): the pane before or after, the zoom of the active pane (with the others while together), together on or off, only the facts that differ, grey, the active file in the viewer, and back to the grid with the picked kept. */
export const compare = table({
  previous: { label: "comparePicked.keys.previous", keys: ["ArrowLeft"] },
  next: { label: "comparePicked.keys.next", keys: ["ArrowRight"] },
  fit: { label: "viewer.zoom.fit", keys: ["f", "0"] },
  fill: { label: "viewer.zoom.fill", keys: ["shift+f"] },
  full: { label: "viewer.zoom.full", keys: ["1"] },
  zoomIn: { label: "command.viewer.zoomIn", keys: ["+", "="] },
  zoomOut: { label: "command.viewer.zoomOut", keys: ["-"], hint: "−" }, // written with the minus sign
  together: { label: "comparePicked.together", keys: ["l"] },
  differ: { label: "comparePicked.onlyDiffer", keys: ["d"] },
  grey: { label: "viewer.grey", keys: ["g"] },
  open: { label: "comparePicked.openViewer", keys: ["Enter"] },
  back: { label: "comparePicked.back", keys: ["Escape"] },
});
