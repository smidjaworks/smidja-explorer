// The browser (design board 2): the toolbar, then the folder tree beside the
// open folder, then the status line. Views connect state.ts to the
// components of ui/; the only markup written here is layout.

import type { JSX } from "preact";
import { useEffect } from "preact/hooks";
import { run } from "../actions";
import { commandFor, isTyping } from "../keymap";
import { open as settingsOpen } from "../settings";
import { queueShown } from "../tabs";
import { isOpen as viewerOpen } from "../viewer";
import { ContextMenu } from "./ContextMenu";
import { Folder } from "./Folder";
import { Notice } from "./Notice";
import { Problem } from "./Problem";
import { Sidebar } from "./Sidebar";
import { StatusLine } from "./StatusLine";
import { Toolbar } from "./Toolbar";
import { TreeMenu } from "./TreeMenu";
import { questionOpen } from "./takesKeys";

/** Something lies over the browser and has the keys: the viewer, the settings, the queue, or a question. */
const covered = (): boolean => viewerOpen() || settingsOpen.value || queueShown() || questionOpen();

/** A key of the key map runs its command, unless something nearer has used the key or the browser is covered. */
function onKey(event: KeyboardEvent): void {
  if (event.defaultPrevented || covered() || isTyping(event.target)) return;
  const command = commandFor(event);
  if (command === undefined) return;
  event.preventDefault();
  run(command);
}

/** The keys that work anywhere in the window. */
function useKeyMap(): void {
  useEffect(() => {
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, []);
}

/** The browser: the toolbar, the tree beside the open folder, the status line. Out of reach while a screen is over it. */
export function Browser(): JSX.Element {
  useKeyMap();
  return (
    <div class="window" inert={viewerOpen() || settingsOpen.value || queueShown()}>
      <Toolbar />
      <Problem />
      <div class="body">
        <Sidebar />
        <Folder />
      </div>
      <StatusLine />
      <ContextMenu />
      <TreeMenu />
      <Notice />
    </div>
  );
}
