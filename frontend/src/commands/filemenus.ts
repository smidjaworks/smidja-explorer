// The commands of the menus on one thing among the tags, the sidebar's
// headings, the batches and the pictures of a look-alike group: a tag
// (boards 27, 32 and 59), a heading (board 103), a batch (board 36), a file
// of a look-alike group (boards 64 and 112) and a suggested tag of the
// viewer's panel (board 39). No key of a map asks for them; a key written
// beside one is the key its thing answers itself while it has the focus.

import { table } from "./define";

/** A tag, in the sidebar and on a file: About this tag (board 111), the filter by it, the images for it, its pictures described, its description, the tag manager on it, shown first in the sidebar, left out of the most used (board 89). */
export const tag = table({
  about: { label: "tags.menu.about" },
  filter: { label: "tags.menu.filter" },
  find: { label: "tagmatch.find" },
  describePictures: { label: "describeAsk.menu.tag" },
  describe: { label: "tags.menu.describe" },
  pictureChoose: { label: "tagpic.choose" }, // a tag's picture (boards 230 and 231)
  pictureSquare: { label: "tagpic.square.change" },
  pictureOpen: { label: "tagpic.open" },
  pictureOff: { label: "tagpic.remove" },
  manage: { label: "tags.menu.manage" },
  pin: { label: "tags.menu.pin" },
  out: { label: "tags.menu.out" },
});

/** A heading of the sidebar (board 103): its section one place up or down among those shown, hidden, and Settings › Sidebar. */
export const sidebarSection = table({
  up: { label: "sidebar.section.up" },
  down: { label: "sidebar.section.down" },
  hide: { label: "command.sidebarSection.hide" },
  settings: { label: "sidebar.section.settings" },
});

/** A batch, in the sidebar and in the Batches tab (board 36): opened here or in a new tab, its label renamed or cleared. Enter and F2 are the Batches tab's, on the batch chosen there. */
export const batch = table({
  open: { label: "sources.menu.open" },
  openTab: { label: "sources.menu.openTab" },
  rename: { label: "sources.menu.rename" },
  clear: { label: "sources.menu.clear" },
});

/** The files picked in a look-alike group (boards 64 and 112): why one is here, at the menu (I, the tab's key, says it under the tile), the copies it stands for, and taken out of the group. */
export const lookalikeFile = table({
  why: { label: "lookalikes.whyHere" },
  copies: { label: "lookalikes.showCopies" },
  takeOut: { label: "lookalikes.takeOut" },
});

/** A suggested tag of the viewer's panel (board 39): confirmed, as Enter on its chip does (the chip is a button), rejected, as Backspace on it does (the chip's own key), its evidence, the tag manager on it, the review of the file. */
export const suggestion = table({
  confirm: { label: "viewer.suggest.menu.confirm", hint: "Enter" },
  reject: { label: "viewer.suggest.menu.reject", hint: "Backspace" },
  why: { label: "viewer.suggest.menu.why" },
  manage: { label: "tags.menu.manage" },
  review: { label: "viewer.suggest.review" },
});

/** A step of a sequence in the viewer's panel (board 117), by its file: open it, move it, take it out. Its roles are the menu's own. The keys beside the moves are the step list's own, while a step has the focus. */
export const sequenceStep = table({
  open: { label: "sequence.menu.open" },
  earlier: { label: "sequence.menu.earlier", hint: "ctrl+shift+ArrowUp" },
  later: { label: "sequence.menu.later", hint: "ctrl+shift+ArrowDown" },
  notStep: { label: "sequence.menu.notStep" },
});
