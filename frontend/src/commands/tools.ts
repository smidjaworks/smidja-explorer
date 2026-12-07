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

/** The Descriptions tab (board 96): the keys of the Batches tab, on its own list. */
export const descriptions = table({
  previous: { label: "command.list.previous", keys: ["ArrowUp"] },
  next: { label: "command.list.next", keys: ["ArrowDown"] },
  open: { label: "descriptions.keys.open", keys: ["Enter"] },
  openTab: { label: "descriptions.keys.open", keys: ["ctrl+Enter"] }, // as Enter: the Batches tab's keys, and a picture has no tab of its own
  rename: { label: "descriptions.keys.edit", keys: ["F2"] },
  find: { label: "descriptions.keys.find", keys: ["ctrl+k"] },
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
 * and Ctrl+Space pick, K, Delete and N answer the copies picked, Enter
 * opens, Shift+S finds similar (board 71).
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
  keep: { label: "dupes.keys.keep", keys: ["k"] },
  bin: { label: "dupes.keys.bin", keys: ["Delete"] },
  notDuplicate: { label: "dupes.keys.notDuplicates", keys: ["n"] },
  keepOnly: { label: "command.dupes.keepOnly" }, // of the menu of the copies picked: no key
  open: { label: "review.keys.open", keys: ["Enter"] },
  similar: { label: "action.findSimilar", keys: ["shift+s"] },
  find: { label: "command.list.find", keys: ["ctrl+k"] },
});

/**
 * The Sequences tab (board 125): Up and Down, or J and K as in Review,
 * choose a sequence, Left and Right a step; A and R answer as Review's
 * confirm and reject; Delete is Not a step of this for the step under the
 * keys; Enter opens the film.
 */
export const sequences = table({
  previous: { label: "sequences.keys.choose", keys: ["ArrowUp", "k"] },
  next: { label: "sequences.keys.choose", keys: ["ArrowDown", "j"] },
  previousStep: { label: "sequences.keys.step", keys: ["ArrowLeft"] },
  nextStep: { label: "sequences.keys.step", keys: ["ArrowRight"] },
  confirm: { label: "sequences.keys.confirm", keys: ["a"] },
  reject: { label: "sequences.keys.reject", keys: ["r"] },
  notStep: { label: "sequences.keys.notStep", keys: ["Delete"] },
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
});

/**
 * The Faces tab (board 151): Up and Down, or J and K, choose a person or a
 * group; Left and Right move among the faces; Space and Ctrl+A select; T is
 * This is…, or Name… on a group with nothing selected; A says Yes to a face
 * the match suggests; R is Not the same person; Enter opens the photo, or a
 * group's photos with no face at the cursor. A group's More has Name…,
 * Open the photos and Hide these faces; a hidden group, Show again.
 */
export const faces = table({
  previous: { label: "faceview.keys.choose", keys: ["ArrowUp", "k"] },
  next: { label: "faceview.keys.choose", keys: ["ArrowDown", "j"] },
  previousFace: { label: "faceview.keys.move", keys: ["ArrowLeft"] },
  nextFace: { label: "faceview.keys.move", keys: ["ArrowRight"] },
  toggle: { label: "help.toggle", keys: [" ", "ctrl+ "] },
  selectAll: { label: "help.all", keys: ["ctrl+a"] },
  name: { label: "faceview.keys.name", keys: ["t"] },
  yes: { label: "faceview.keys.yes", keys: ["a"] },
  apart: { label: "faceview.keys.apart", keys: ["r"] },
  open: { label: "faceview.keys.open", keys: ["Enter"] },
  // the lines of a group's More (board 151, section 13): Enter opens the
  // group's photos while no face is at the cursor
  openPhotos: { label: "faceview.openPhotos", hint: "Enter" },
  hide: { label: "faceview.hide" },
  show: { label: "faceview.show" },
});

/** A find similar tab (board 25): open the first file, select all, Space and Ctrl+Space pick the file under the cursor (board 113, D2), find again from those selected, like the palette of the first (board 80), Tags and favourites on the files picked (board 112). */
export const similar = table({
  open: { label: "review.keys.open", keys: ["Enter", "shift+Enter"] },
  selectAll: { label: "help.all", keys: ["ctrl+a"] },
  toggle: { label: "help.toggle", keys: [" ", "ctrl+ "] },
  findAgain: { label: "action.findSimilar", keys: ["shift+s"] },
  palette: { label: "action.likePalette", keys: ["shift+c"] },
  tags: { label: "tags.title", keys: ["t"] },
  favourite: { label: "action.favourite", keys: ["s"] },
});

/** The keyboard help (board 13): ? opens and closes it on every screen, with Shift or without, as the keyboard makes it. */
export const keysHelp = table({
  toggle: { label: "help.title", keys: ["?", "shift+?"] },
});
