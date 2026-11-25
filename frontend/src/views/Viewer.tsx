// The viewer (design boards 5 and 35): the bar, then the stage over the
// strip beside the panel of the file. It lies over the browser, which stays
// as it was underneath. In full screen only the stage is left, on black,
// in the Graphite colours. The only markup written here is layout.

import type { JSX } from "preact";
import { commandFor as browserCommandFor, isTyping } from "../keymap";
import { togglePinned } from "../pins";
import * as s from "../state";
import * as v from "../viewer";
import { cx } from "../ui/cx";
import { FullScreenBar } from "./FullScreenBar";
import { Problem } from "./Problem";
import { questionOpen, useTakesKeys } from "./takesKeys";
import { ViewerBar } from "./ViewerBar";
import { ViewerInfo } from "./ViewerInfo";
import { ViewerStage } from "./ViewerStage";

export interface OpenViewerProps {
  /** The file shown. */
  id: number;
  /** Its position among the files of the folder. */
  index: number;
}

/** Enter and Space on a button press the button; they are not the viewer's. */
const pressesButton = (event: KeyboardEvent): boolean =>
  (event.key === "Enter" || event.key === " ") && event.target instanceof HTMLButtonElement;

/** A key of the viewer runs its command, and Ctrl+D pins the file. In the note, only Escape is the viewer's: it leaves the note. */
function onKey(event: KeyboardEvent): void {
  if (event.defaultPrevented || questionOpen() || pressesButton(event)) return; // a question on screen has the keys
  if (pinShown(event)) return;
  const command = v.commandFor(event);
  if (command === undefined) return;
  if (isTyping(event.target)) {
    if (command === "back" && event.target instanceof HTMLElement) event.target.blur();
    return;
  }
  event.preventDefault();
  v.run(command);
}

/** Ctrl+D pins the file shown, or unpins it (board 34). Says whether the key was it. */
function pinShown(event: KeyboardEvent): boolean {
  const id = v.file();
  if (browserCommandFor(event) !== "togglePin" || id === undefined || isTyping(event.target)) return false;
  event.preventDefault();
  void togglePinned([{ kind: "file", id }]);
  return true;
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
  const root = useTakesKeys(onKey);
  const full = v.fullScreen.value;
  return (
    <div
      class={cx("viewer", full && "viewer--full-screen")}
      ref={root}
      tabIndex={-1}
      {...(full ? { "data-theme": "graphite" } : {})}
    >
      <ViewerBar id={id} index={index} />
      <Problem />
      <div class="viewer__body">
        <ViewerStage id={id} index={index} />
        <ViewerInfo id={id} />
      </div>
      {full ? <FullScreenBar id={id} index={index} /> : null}
    </div>
  );
}
