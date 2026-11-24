// The browser (design board 2): the toolbar, then the folder tree beside the
// open folder, then the status line. Views connect state.ts to the
// components of ui/; the only markup written here is layout.

import type { JSX } from "preact";
import { useEffect } from "preact/hooks";
import { run } from "../actions";
import { errorText } from "../i18n";
import { commandFor } from "../keymap";
import * as s from "../state";
import { Banner } from "../ui";
import { ContextMenu } from "./ContextMenu";
import { Folder } from "./Folder";
import { Notice } from "./Notice";
import { Sidebar } from "./Sidebar";
import { StatusLine } from "./StatusLine";
import { Toolbar } from "./Toolbar";

/** True while the keys go into a text: there Backspace deletes and Ctrl+A selects the text. */
function isTyping(target: EventTarget | null): boolean {
  if (target instanceof HTMLInputElement || target instanceof HTMLTextAreaElement) return true;
  return target instanceof HTMLElement && target.isContentEditable;
}

/** A key of the key map runs its command, unless something nearer has used the key. */
function onKey(event: KeyboardEvent): void {
  if (event.defaultPrevented || isTyping(event.target)) return;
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

/** The one screen: the toolbar, the tree beside the open folder, the status line. */
export function Browser(): JSX.Element {
  useKeyMap();
  return (
    <div class="window">
      <Toolbar />
      <Problem />
      <div class="body">
        <Sidebar />
        <Folder />
      </div>
      <StatusLine />
      <ContextMenu />
      <Notice />
    </div>
  );
}

/** The last thing that went wrong, until the next navigation clears it. */
function Problem(): JSX.Element | null {
  const err = s.problem.value;
  if (!err) return null;
  return (
    <div class="panel notice">
      <Banner tone="danger">{errorText(err)}</Banner>
    </div>
  );
}
