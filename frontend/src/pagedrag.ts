// Drags inside the page, by the pointer (ADR 0022). The web view is hosted
// by composition: a drag the browser starts becomes the system's drag (OLE),
// which nothing hands back to the page, so the page would see the start and
// the end and nothing between (docs/structure-analysis/drag.md). So no
// element starts one (style.css turns -webkit-user-drag off) and the page
// drags by itself: a press on a drag source (draggable="true") that moves a
// few pixels asks the source what it carries by a dragstart with a fresh
// DataTransfer, then sends dragenter, dragover, dragleave and drop to the
// element under the pointer and dragend to the source, as the browser would.
// No source or drop target knows the difference. The live Ctrl and Shift go
// in every event, and a change of them sends dragover again; Escape cancels
// before any other key handler hears it, and other keys wait; a list scrolls
// while the pointer is near its edge; the pointer's cursor says what a drop
// would do. Files dragged in from Explorer are another path: Go relays their
// steps (filedrag.ts), and nothing here touches them.

import { elementAt, fireDrag } from "./dragevents";

/** How far the pointer moves, in CSS pixels, before a press becomes a drag. */
export const THRESHOLD = 4;
/** How near a list's edge, in CSS pixels, the pointer scrolls it. */
export const EDGE = 32;
/** The most a list scrolls in one step, in CSS pixels. */
export const MOST_SCROLL = 20;
/** How often, in ms, a held drag says again where it is and scrolls, as the browser's does. */
export const EVERY = 50;

type Effect = "none" | "copy" | "move" | "link";

/** The keys held, as every drag event carries them. */
interface Keys {
  ctrlKey: boolean;
  shiftKey: boolean;
  altKey: boolean;
  metaKey: boolean;
}

/** A press on a drag source that has not moved far enough yet. */
interface Press {
  pointerId: number;
  source: Element;
  x: number;
  y: number;
}

/** The drag under way. */
interface Drag {
  pointerId: number;
  source: Element;
  /** What the source put in on dragstart. */
  data: DataTransfer;
  /** The element under the pointer, which had the last dragenter. */
  at: Element | null;
  /** What a drop there would do, as its last dragover said. */
  effect: Effect;
  x: number;
  y: number;
  keys: Keys;
  ticker: ReturnType<typeof setInterval>;
}

let press: Press | null = null;
let now: Drag | null = null;
/** The pointer of a drag cancelled while its button is still held: its release clicks nothing. */
let spent: number | null = null;
let swallowing = false;

/** Whether a drag inside the page is under way. */
export const dragging = (): boolean => now !== null;

const keysOf = (e: Keys): Keys => ({ ctrlKey: e.ctrlKey, shiftKey: e.shiftKey, altKey: e.altKey, metaKey: e.metaKey });

const sameKeys = (a: Keys, b: Keys): boolean =>
  a.ctrlKey === b.ctrlKey && a.shiftKey === b.shiftKey && a.altKey === b.altKey && a.metaKey === b.metaKey;

/** The drag source a press is on: the nearest draggable element, unless the press is in a field. */
function sourceOf(target: EventTarget | null): Element | null {
  if (!(target instanceof Element)) return null;
  if (target.closest("input, textarea, select, [contenteditable='true']")) return null;
  return target.closest("[draggable='true']");
}

/** The effects the source allows. */
function allowedOf(effectAllowed: string): readonly Effect[] {
  switch (effectAllowed) {
    case "none":
      return [];
    case "copy":
    case "move":
    case "link":
      return [effectAllowed];
    case "copyMove":
      return ["copy", "move"];
    case "copyLink":
      return ["copy", "link"];
    case "linkMove":
      return ["link", "move"];
    default:
      return ["copy", "move", "link"];
  }
}

/** The effect a dragover starts with, before the target says: Ctrl copies, else a move, as Windows does. */
function firstEffect(effectAllowed: string, keys: Keys): Effect {
  const allowed = allowedOf(effectAllowed);
  const order: readonly Effect[] = keys.ctrlKey && !keys.shiftKey ? ["copy", "move", "link"] : ["move", "copy", "link"];
  return order.find((e) => allowed.includes(e)) ?? "none";
}

/** The effect the target chose, if the source allows it. */
function chosen(data: DataTransfer | null, effectAllowed: string): Effect {
  const effect = data?.dropEffect ?? "none";
  return effect !== "none" && allowedOf(effectAllowed).includes(effect) ? effect : "none";
}

/** A copy of what the source put in, for one event: every event gets its own, with the effect it starts with. */
function fresh(d: Drag, effect: Effect): DataTransfer {
  const out = new DataTransfer();
  for (const type of d.data.types) if (type !== "Files") out.setData(type, d.data.getData(type));
  out.effectAllowed = d.data.effectAllowed;
  out.dropEffect = effect;
  return out;
}

/** Sends one drag event of the drag to an element, at the pointer with the keys held. */
function send(d: Drag, type: string, to: Element, effect: Effect, more: DragEventInit = {}): DragEvent {
  return fireDrag(type, to, { clientX: d.x, clientY: d.y, ...d.keys, ...more }, fresh(d, effect));
}

/** The pointer's cursor over the whole page while a drag runs; none when it ends. */
function showCursor(effect: Effect | null): void {
  if (effect === null) delete document.documentElement.dataset["pageDrag"];
  else document.documentElement.dataset["pageDrag"] = effect;
}

/** Leaves the element the pointer left and enters the one it is over. */
function enter(d: Drag, at: Element | null): void {
  if (at === d.at) return;
  if (d.at) send(d, "dragleave", d.at, "none", { relatedTarget: at });
  if (at) send(d, "dragenter", at, firstEffect(d.data.effectAllowed, d.keys));
  d.at = at;
}

/** Says where the pointer is: the element under it is entered and asked what a drop there would do. */
function step(d: Drag): void {
  enter(d, elementAt(d.x, d.y));
  d.effect = "none";
  if (d.at) {
    const over = send(d, "dragover", d.at, firstEffect(d.data.effectAllowed, d.keys));
    if (over.defaultPrevented) d.effect = chosen(over.dataTransfer, d.data.effectAllowed);
  }
  showCursor(d.effect);
}

/** The scrolled box the element is in: the nearest with more to show than it has room for. */
function scrollerOf(el: Element | null): Element | null {
  for (let at = el; at; at = at.parentElement) {
    const style = getComputedStyle(at);
    const scrolls = (o: string): boolean => o === "auto" || o === "scroll" || o === "overlay";
    if (scrolls(style.overflowY) && at.scrollHeight > at.clientHeight) return at;
    if (scrolls(style.overflowX) && at.scrollWidth > at.clientWidth) return at;
  }
  return null;
}

/** How far to scroll along one side: towards the near edge, faster the nearer; nothing away from the edges. */
function pushOf(at: number, low: number, high: number): number {
  const reach = Math.min(EDGE, (high - low) / 2);
  if (at < low + reach) return -Math.ceil((MOST_SCROLL * (low + reach - at)) / reach);
  if (at > high - reach) return Math.ceil((MOST_SCROLL * (at - (high - reach))) / reach);
  return 0;
}

/** Scrolls the list under the pointer while the pointer is near its edge; whether it did. */
function scroll(d: Drag): boolean {
  const box = scrollerOf(d.at);
  if (!box) return false;
  const r = box.getBoundingClientRect();
  const dy = pushOf(d.y, r.top, r.bottom);
  const dx = pushOf(d.x, r.left, r.right);
  if (dx === 0 && dy === 0) return false;
  box.scrollTop += dy;
  box.scrollLeft += dx;
  return true;
}

/** A held drag: scrolls near an edge and says again where it is. */
function tick(): void {
  if (!now) return;
  scroll(now);
  step(now);
}

/** The press moved far enough: the source says what it carries, and the drag starts unless it refuses. */
function begin(p: Press, e: PointerEvent): void {
  press = null;
  const data = new DataTransfer();
  const init = { clientX: p.x, clientY: p.y, ...keysOf(e) };
  if (fireDrag("dragstart", p.source, init, data).defaultPrevented) return;
  const { pointerId, source } = p;
  const ticker = setInterval(tick, EVERY);
  const d: Drag = {
    pointerId,
    source,
    data,
    at: null,
    effect: "none",
    x: e.clientX,
    y: e.clientY,
    keys: keysOf(e),
    ticker,
  };
  now = d;
  showCursor("none");
  // After the source's own redraw, which a dragstart often asks for.
  queueMicrotask(() => {
    if (now === d) step(d);
  });
}

/** The drag ends: the source hears how, and the page forgets it. */
function end(d: Drag, effect: Effect): void {
  now = null;
  clearInterval(d.ticker);
  showCursor(null);
  send(d, "dragend", d.source, effect);
}

/** The drag is let go of without a drop: the place under the pointer is left. */
function cancel(d: Drag): void {
  if (d.at) send(d, "dragleave", d.at, "none", { relatedTarget: null });
  end(d, "none");
}

/** The button is released: a drop where a drop is taken, else nothing. */
function release(d: Drag): void {
  if (d.effect === "none" || !d.at) {
    cancel(d);
    return;
  }
  const drop = send(d, "drop", d.at, d.effect);
  end(d, drop.defaultPrevented ? chosen(drop.dataTransfer, d.data.effectAllowed) : "none");
}

/** The click the release of a drag would make clicks nothing, as after the browser's own drag. */
function swallowClick(): void {
  swallowing = true;
  setTimeout(() => (swallowing = false), 0);
}

function onDown(e: PointerEvent): void {
  if (now || e.button !== 0 || !e.isPrimary) return;
  const source = sourceOf(e.target);
  press = source ? { pointerId: e.pointerId, source, x: e.clientX, y: e.clientY } : null;
}

const held = (e: PointerEvent): boolean => (e.buttons & 1) === 1;

/** The pointer of the drag moved: the drag follows it, or ends when the button was let go where the page did not hear it. */
function follow(d: Drag, e: PointerEvent): void {
  if (!held(e)) {
    cancel(d);
    return;
  }
  e.preventDefault();
  d.x = e.clientX;
  d.y = e.clientY;
  d.keys = keysOf(e);
  step(d);
}

function onMove(e: PointerEvent): void {
  const d = now;
  if (d && e.pointerId === d.pointerId) {
    follow(d, e);
    return;
  }
  const p = press;
  if (!p || e.pointerId !== p.pointerId) return;
  if (!held(e)) press = null;
  else if (Math.hypot(e.clientX - p.x, e.clientY - p.y) >= THRESHOLD) begin(p, e);
}

function onUp(e: PointerEvent): void {
  if (press?.pointerId === e.pointerId) press = null;
  const d = now;
  if (d && e.pointerId === d.pointerId) {
    const keys = keysOf(e);
    if (!sameKeys(keys, d.keys)) {
      d.keys = keys; // the drop does what the place says for the keys held at the release
      step(d);
    }
    release(d);
    swallowClick();
  } else if (spent === e.pointerId) {
    spent = null;
    swallowClick();
  }
}

/** The pointer was taken away (the system's own drag, a touch cancelled, its capture lost): the drag ends without a drop. */
function onLost(e: PointerEvent): void {
  if (press?.pointerId === e.pointerId) press = null;
  if (now && e.pointerId === now.pointerId) cancel(now);
}

/** The window lost the focus: whatever was held is let go. An element losing it is not the window. */
function onBlur(e: FocusEvent): void {
  if (e.target instanceof Node) return;
  press = null;
  if (now) cancel(now);
}

/** While a drag runs every key is its own: Escape cancels it, Ctrl and Shift change what a drop would do, the rest wait. */
function onKey(e: KeyboardEvent): void {
  const d = now;
  if (!d) return;
  e.preventDefault();
  e.stopImmediatePropagation();
  if (e.type === "keydown" && e.key === "Escape") {
    spent = d.pointerId;
    cancel(d);
    return;
  }
  const keys = keysOf(e);
  if (sameKeys(keys, d.keys)) return;
  d.keys = keys;
  step(d);
}

function onClick(e: MouseEvent): void {
  if (!swallowing) return;
  swallowing = false;
  e.preventDefault();
  e.stopImmediatePropagation();
}

/** A drag the browser itself starts would go to the system and be lost: it never starts. The page's own events are not trusted, so they pass. */
function onNativeDragStart(e: DragEvent): void {
  if (e.isTrusted) e.preventDefault();
}

/** Listens on the window ahead of every other handler; the call that stops it. */
function on<K extends keyof WindowEventMap>(type: K, fn: (e: WindowEventMap[K]) => void): () => void {
  window.addEventListener(type, fn, true);
  return () => window.removeEventListener(type, fn, true);
}

let installed: (() => void)[] = [];

/** Listens for drags inside the page, ahead of every other handler. */
export function install(): void {
  if (installed.length > 0) return;
  installed = [
    on("pointerdown", onDown),
    on("pointermove", onMove),
    on("pointerup", onUp),
    on("pointercancel", onLost),
    on("lostpointercapture", onLost),
    on("keydown", onKey),
    on("keyup", onKey),
    on("click", onClick),
    on("dragstart", onNativeDragStart),
    on("blur", onBlur),
  ];
}

/** Stops listening and forgets any drag; for the tests. */
export function reset(): void {
  for (const stop of installed) stop();
  installed = [];
  if (now) clearInterval(now.ticker);
  now = null;
  press = null;
  spent = null;
  swallowing = false;
  showCursor(null);
}
