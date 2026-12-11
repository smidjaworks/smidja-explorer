// The browser (design board 2): the toolbar, then the folder tree beside the
// open folder, then the status line. Views connect the state modules to the
// components of ui/; the only markup written here is layout.

import type { JSX } from "preact";
import { run } from "../actions";
import { commandFor, isTyping, pinNumberFor } from "../keymap";
import * as outside from "../outside";
import { openNumbered } from "../pins";
import { toolShown } from "../tabs";
import { useWindowKey } from "../ui";
import { isOpen as viewerOpen } from "../viewer";
import { isOpen as compareOpen } from "../compare";
import { BatchMenu } from "./BatchMenu";
import { CollectionMenu } from "./Collections";
import { ContextMenu } from "./ContextMenu";
import { PinMenu } from "./PinMenu";
import { Folder } from "./Folder";
import { Problem } from "./Problem";
import { ViewMenu } from "./SavedViews";
import { ScopeStrip } from "./SearchStrip";
import { Sidebar } from "./Sidebar";
import { Toolbar } from "./Toolbar";
import { TreeMenu } from "./TreeMenu";
import { questionOpen } from "./takesKeys";

/** Something lies over the browser and has the keys: the viewer, Compare, a tool, the keyboard help, or a question. */
const covered = (): boolean => viewerOpen() || compareOpen() || toolShown() || questionOpen();

/** Ctrl+V over a tool, outside a text field and a question: a picture on the clipboard is searched with (board 72); the viewer keeps its keys. */
function pasteOverATool(event: KeyboardEvent): void {
  if (viewerOpen() || questionOpen() || commandFor("browser", event) !== "paste" || !outside.pastesPicture()) return;
  event.preventDefault();
  void outside.paste();
}

/** F6 and Shift+F6 go round the tree, the files and the toolbar, from a field as well: the address field is the toolbar's stop. */
function paneKey(event: KeyboardEvent): boolean {
  const command = commandFor("browser", event);
  if (command !== "pane.next" && command !== "pane.previous") return false;
  event.preventDefault();
  run(command);
  return true;
}

/** A key of the key map runs its command, and Alt and a digit opens a pin, unless something nearer has used the key or the browser is covered. */
function onKey(event: KeyboardEvent): void {
  if (event.defaultPrevented || (!covered() && paneKey(event)) || isTyping(event.target)) return;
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
  const command = commandFor("browser", event);
  if (command === undefined) return;
  event.preventDefault();
  run(command);
}

/** The browser: the toolbar, the tree beside the open folder; its counts are on the window's status bar. Out of reach while a screen is over it. */
export function Browser(): JSX.Element {
  useWindowKey(onKey); // the keys that work anywhere in the window
  return (
    <div class="window" inert={viewerOpen() || compareOpen() || toolShown()}>
      <Toolbar />
      <ScopeStrip />
      <Problem />
      <div class="body">
        <Sidebar />
        <Folder />
      </div>
      <ContextMenu />
      <TreeMenu />
      <PinMenu />
      <BatchMenu />
      <CollectionMenu />
      <ViewMenu />
    </div>
  );
}
