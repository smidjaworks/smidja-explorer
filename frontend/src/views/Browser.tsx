// The browser (design board 2): the toolbar, then the folder tree beside the
// open folder, then the status line. Views connect state.ts to the
// components of ui/; the only markup written here is layout.

import type { JSX } from "preact";
import { run } from "../actions";
import { commandFor, isTyping, pinNumberFor } from "../keymap";
import * as outside from "../outside";
import { openNumbered } from "../pins";
import { open as settingsOpen } from "../settings";
import { duplicatesShown, historyShown, queueShown, reviewShown, tagMatchShown, tagsShown } from "../tabs";
import { compareShown, fileLogShown, modelsShown } from "../tabs";
import { batchesShown, lookalikesShown, similarShown } from "../tabs";
import { useWindowKey } from "../ui";
import { isOpen as viewerOpen } from "../viewer";
import { BatchMenu } from "./BatchMenu";
import { CollectionMenu } from "./Collections";
import { ContextMenu } from "./ContextMenu";
import { PinMenu } from "./PinMenu";
import { Folder } from "./Folder";
import { Problem } from "./Problem";
import { ViewMenu } from "./SavedViews";
import { ScopeStrip } from "./SearchStrip";
import { Sidebar } from "./Sidebar";
import { StatusLine } from "./StatusLine";
import { Toolbar } from "./Toolbar";
import { TreeMenu } from "./TreeMenu";
import { questionOpen } from "./takesKeys";

/** A tool is shown over the browser: the settings, the queue, the tag manager, the duplicates, the review, the history, the batches or the images for a tag. */
const toolShown = (): boolean =>
  settingsOpen.value ||
  queueShown() ||
  tagsShown() ||
  duplicatesShown() ||
  reviewShown() ||
  historyShown() ||
  fileLogShown() ||
  batchesShown() ||
  tagMatchShown() ||
  modelsShown() ||
  compareShown() ||
  lookalikesShown() ||
  similarShown() !== undefined;

/** Something lies over the browser and has the keys: the viewer, a tool, the keyboard help, or a question. */
const covered = (): boolean => viewerOpen() || toolShown() || questionOpen();

/** Ctrl+V over a tool, outside a text field and a question: a picture on the clipboard is searched with (board 72); the viewer keeps its keys. */
function pasteOverATool(event: KeyboardEvent): void {
  if (viewerOpen() || questionOpen() || commandFor(event) !== "paste" || !outside.pastesPicture()) return;
  event.preventDefault();
  void outside.paste();
}

/** A key of the key map runs its command, and Alt and a digit opens a pin, unless something nearer has used the key or the browser is covered. */
function onKey(event: KeyboardEvent): void {
  if (event.defaultPrevented || isTyping(event.target)) return;
  if (covered()) {
    pasteOverATool(event);
    return;
  }
  const pin = pinNumberFor(event);
  if (pin !== undefined) {
    event.preventDefault();
    openNumbered(pin);
    return;
  }
  const command = commandFor(event);
  if (command === undefined) return;
  event.preventDefault();
  run(command);
}

/** The browser: the toolbar, the tree beside the open folder, the status line. Out of reach while a screen is over it. */
export function Browser(): JSX.Element {
  useWindowKey(onKey); // the keys that work anywhere in the window
  return (
    <div class="window" inert={viewerOpen() || toolShown()}>
      <Toolbar />
      <ScopeStrip />
      <Problem />
      <div class="body">
        <Sidebar />
        <Folder />
      </div>
      <StatusLine />
      <ContextMenu />
      <TreeMenu />
      <PinMenu />
      <BatchMenu />
      <CollectionMenu />
      <ViewMenu />
    </div>
  );
}
