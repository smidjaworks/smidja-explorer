// The viewer (design boards 3 and 35): the bar, then the stage over the
// strip beside the panel of the file. It lies over the browser, which stays
// as it was underneath. In full screen only the stage is left, on black,
// in the Graphite colours. The only markup written here is layout.

import type { JSX } from "preact";
import { commandFor, isTyping } from "../keymap";
import { togglePinned } from "../pins";
import * as v from "../viewer";
import * as vr from "../viewerreview";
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

/**
 * Tab walks the faces (board 213) only while the focus is on no control:
 * the viewer itself or the picture. On a button or a field it moves the
 * focus, so the bar and the panel can still be reached by keyboard.
 */
const tabMovesFocus = (event: KeyboardEvent): boolean =>
  event.target instanceof HTMLElement && event.target !== document.body && event.target.tabIndex >= 0;

/** A key of the viewer runs its command, and Ctrl+D pins the file; Space ticks the file in Review's group (board 57), A, R, 1 and 2 answer it (board 181). In the note, only Escape is the viewer's: it leaves the note. */
function onKey(event: KeyboardEvent): void {
  if (event.defaultPrevented || questionOpen() || pressesButton(event)) return; // a question on screen has the keys
  if (pinShown(event) || ticks(event) || answers(event)) return;
  const command = v.commandFor(event);
  if (command === undefined || (command === "nextFace" && tabMovesFocus(event))) return;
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
  if (commandFor("browser", event) !== "togglePin" || id === undefined || isTyping(event.target)) return false;
  event.preventDefault();
  void togglePinned([{ kind: "file", id }]);
  return true;
}

/** Space in the look-only viewer of Review ticks or unticks the file shown. Says whether the key was it. */
function ticks(event: KeyboardEvent): boolean {
  if (event.key !== " " || event.ctrlKey || event.altKey || isTyping(event.target) || !v.tickShown()) return false;
  event.preventDefault();
  return true;
}

/** A, R, 1 and 2 in the look-only viewer of Review answer the picture shown (board 181). Says whether the key was one. */
function answers(event: KeyboardEvent): boolean {
  const id = v.file();
  if (id === undefined || !v.looking() || v.list.value.from !== "review" || isTyping(event.target)) return false;
  if (!vr.keyAnswer(id, event)) return false;
  event.preventDefault();
  return true;
}

/** The viewer over the browser or the screen it was opened from, or nothing while it is closed. */
export function Viewer(): JSX.Element | null {
  const index = v.at.value;
  const id = index === null ? undefined : v.ids()[index];
  if (index === null || id === undefined) return null;
  return <OpenViewer id={id} index={index} />;
}

/** The open viewer. It takes the keyboard while it is open and gives it back after. */
function OpenViewer({ id, index }: OpenViewerProps): JSX.Element {
  const root = useTakesKeys(onKey, undefined, true);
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
