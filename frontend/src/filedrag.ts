// Files dragged in from Explorer (boards 23 and 72). The window's web view is
// hosted by composition (ADR 0022) and sees no drag from outside itself: Go
// takes the drag for it and sends each step (window.filedrag). Here each
// step becomes the drag events the page would have had, on the element
// under the pointer, carrying files of the names and types dragged: every
// drop target (a folder, the pins, the search field and its button, a tag
// or a medium, which reads the library's files Go named on entering) says
// what a drop there would do, as for any drag, and whether the place takes
// the files goes back to Go for the pointer. On the drop the label by the
// pointer goes, and Wails names the place, as for a drop it saw. A picture
// dragged from a web browser comes the same way, as one file of the name it
// would be saved under; only a folder takes it (board 136).

import * as api from "./api";
import * as drag from "./dragging";
import { say } from "./notice";
import * as tagdrop from "./tagdrop";
import { live } from "./live";

/** The drag from Explorer under way: the files it carries, the element the pointer is over, and the last answer sent to Go. */
interface Under {
  files: File[];
  at: Element | null;
  taken: boolean;
}

let now: Under | null = null;

/** The files of a drag, by name and type: the page reads only these, never their bytes. */
const filesOf = (paths: readonly string[], types: readonly string[]): File[] =>
  paths.map(
    (p, i) => new File([], p.slice(Math.max(p.lastIndexOf("\\"), p.lastIndexOf("/")) + 1), { type: types[i] ?? "" }),
  );

/** Where the pointer is in the page, in CSS pixels, from the window's pixels Go sends. */
function pagePoint(d: api.FileDragStep): { x: number; y: number } {
  const ratio = window.devicePixelRatio > 0 ? window.devicePixelRatio : 1;
  return { x: d.x / ratio, y: d.y / ratio };
}

/** The element a drag event goes to at a point: above a disabled control, which takes no events. */
function elementAt(x: number, y: number): Element | null {
  const el = document.elementFromPoint(x, y);
  return el?.closest(":disabled")?.parentElement ?? el;
}

/** Sends a drag event of the files to an element, as the browser would; the event, to read what the page did with it. */
function fire(type: string, to: Element, init: DragEventInit, files: readonly File[]): DragEvent {
  const data = new DataTransfer();
  data.effectAllowed = "copyMove";
  for (const f of files) data.items.add(f);
  const event = new DragEvent(type, { bubbles: true, cancelable: true, composed: true, ...init, dataTransfer: data });
  to.dispatchEvent(event);
  return event;
}

/** Tells Go when whether the place takes the files changes. */
function answer(under: Under, taken: boolean): void {
  if (under.taken === taken) return;
  under.taken = taken;
  void api.fileDragTaken(taken).catch(() => undefined);
}

/** The pointer moved: leave the element it left, enter the one it is over, and say there what a drop would do. */
function move(under: Under, d: api.FileDragStep): void {
  const { x, y } = pagePoint(d);
  const at = elementAt(x, y);
  const init: DragEventInit = { clientX: x, clientY: y, shiftKey: d.shift, ctrlKey: d.ctrl };
  if (at !== under.at) {
    if (under.at) fire("dragleave", under.at, { ...init, relatedTarget: at }, under.files);
    if (at) fire("dragenter", at, init, under.files);
    under.at = at;
  }
  if (!at) {
    answer(under, false);
    return;
  }
  const over = fire("dragover", at, init, under.files);
  answer(under, over.defaultPrevented && over.dataTransfer?.dropEffect !== "none");
}

/** The files left the window, not dropped. */
function leave(under: Under): void {
  if (under.at) fire("dragleave", under.at, { relatedTarget: null }, under.files);
  drag.end();
  api.endFileDrag();
  answer(under, false);
}

/** The files were let go: Wails names the place under the pointer and tells Go. */
function dropped(under: Under, d: api.FileDragStep): void {
  drag.end();
  const { x, y } = pagePoint(d);
  api.dropFilesAt(d.paths, x, y);
  answer(under, false);
}

/** One step of a drag from Explorer, or of a picture from a web browser, as Go sends it. */
export function step(d: api.FileDragStep): void {
  if (d.phase === api.DRAG_ENTER) {
    now = { files: filesOf(d.paths, d.types), at: null, taken: false };
    tagdrop.fromExplorer(d.files);
    drag.fromBrowser(d.web ? (d.paths[0] ?? "") : null);
  }
  const under = now;
  if (!under) return;
  if (d.phase === api.DRAG_LEAVE || d.phase === api.DRAG_DROP) {
    now = null;
    if (d.phase === api.DRAG_LEAVE) leave(under);
    else dropped(under, d);
    tagdrop.fromExplorer(null);
    return;
  }
  move(under, d);
}

let stop: (() => void) | null = null;

/** A picture from a web browser not saved (board 136): the toast says why. */
function refused(d: api.WebPictureDrop): void {
  say({ kind: "webRefused", reason: d.reason, host: d.values["host"] ?? "" });
}

/** Listens to the drags Go takes for the page, and to what became of a picture from a web browser. */
export function listen(): void {
  stop?.();
  const drags = api.onFileDrag(step);
  const pictures = api.onWebPicture(refused);
  stop = () => {
    drags();
    pictures();
  };
}

/** Stops listening and forgets the drag; for the tests. */
export function reset(): void {
  stop?.();
  stop = null;
  now = null;
  tagdrop.fromExplorer(null);
}

// Kept up to date with Go (live.ts).
live("filedrag", { listen });
