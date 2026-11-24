// The viewer (design board 5): the bar, then the stage over the strip beside
// the panel of the file. It lies over the browser, which stays as it was
// underneath. The only markup written here is layout.

import type { JSX } from "preact";
import { useEffect, useRef } from "preact/hooks";
import { asking } from "../deleting";
import { isTyping } from "../keymap";
import * as s from "../state";
import * as tagging from "../tagging";
import * as v from "../viewer";
import { Problem } from "./Problem";
import { ViewerBar } from "./ViewerBar";
import { ViewerInfo } from "./ViewerInfo";
import { ViewerStage } from "./ViewerStage";

export interface OpenViewerProps {
  /** The file shown. */
  id: number;
  /** Its position among the files of the folder. */
  index: number;
}

/** A key of the viewer runs its command. In the note, only Escape is the viewer's: it leaves the note. */
function onKey(event: KeyboardEvent): void {
  if (event.defaultPrevented || asking.value || tagging.describing.value) return; // a question on screen has the keys
  const command = v.commandFor(event);
  if (command === undefined) return;
  if (isTyping(event.target)) {
    if (command === "close" && event.target instanceof HTMLElement) event.target.blur();
    return;
  }
  event.preventDefault();
  v.run(command);
}

/** The viewer over the browser, or nothing while it is closed. */
export function Viewer(): JSX.Element | null {
  const index = v.at.value;
  const id = index === null ? undefined : s.ids.value[index];
  if (index === null || id === undefined) return null;
  return <OpenViewer id={id} index={index} />;
}

/** The open viewer. It takes the keyboard while it is open and gives it back after. */
function OpenViewer({ id, index }: OpenViewerProps): JSX.Element {
  const root = useRef<HTMLDivElement>(null);
  useEffect(() => {
    const before = document.activeElement;
    root.current!.focus();
    window.addEventListener("keydown", onKey);
    return () => {
      window.removeEventListener("keydown", onKey);
      if (before instanceof HTMLElement) before.focus();
    };
  }, []);
  return (
    <div class="viewer" ref={root} tabIndex={-1}>
      <ViewerBar id={id} index={index} />
      <Problem />
      <div class="viewer__body">
        <ViewerStage id={id} index={index} />
        <ViewerInfo id={id} />
      </div>
    </div>
  );
}
