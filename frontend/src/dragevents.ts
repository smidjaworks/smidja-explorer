// The drag events the page makes itself, on the element under the pointer.
// The web view is hosted by composition (ADR 0022) and sees no system drag:
// files dragged in from Explorer arrive as steps Go relays (filedrag.ts),
// and a drag inside the page is the page's own, by the pointer (pagedrag.ts).
// Both turn each step into the events the browser would have sent, so every
// drop target reads them as for any drag.

/** The element a drag event goes to at a point: above a disabled control, which takes no events. */
export function elementAt(x: number, y: number): Element | null {
  const el = document.elementFromPoint(x, y);
  return el?.closest(":disabled")?.parentElement ?? el;
}

/** Sends a drag event carrying `data` to an element, as the browser would; the event, to read what the page did with it. */
export function fireDrag(type: string, to: Element, init: DragEventInit, data: DataTransfer): DragEvent {
  const event = new DragEvent(type, { bubbles: true, cancelable: true, composed: true, ...init, dataTransfer: data });
  to.dispatchEvent(event);
  return event;
}
