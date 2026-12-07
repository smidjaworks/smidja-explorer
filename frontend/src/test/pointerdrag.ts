// A drag inside the page, driven as the owner's pointer would (pagedrag.ts).
// happy-dom has no DragEvent and no DataTransfer, and no layout for
// elementFromPoint: these are given as Chromium makes them, and the element
// under the pointer is whatever the test puts there.

import { act } from "@testing-library/preact";
import { vi } from "vitest";

/** The items of a DataTransfer as Chromium lists them: a file by its type, a string by its format. */
class Items extends Array<{ kind: string; type: string }> {
  add(file: File): void {
    this.push({ kind: "file", type: file.type });
  }
}

/**
 * Chromium's DataTransfer made by `new DataTransfer()`: strings by format, files as "Files". It is a clipboard's,
 * not a drag's: effectAllowed and dropEffect read "none" whatever is written to them.
 */
export class ChromeDataTransfer {
  get dropEffect(): string {
    return "none";
  }
  set dropEffect(_: string) {
    // a clipboard's DataTransfer keeps no effect
  }
  get effectAllowed(): string {
    return "none";
  }
  set effectAllowed(_: string) {
    // nor what the source allows
  }
  readonly items = new Items();
  private readonly strings = new Map<string, string>();
  get types(): string[] {
    const files = this.items.some((i) => i.kind === "file") ? ["Files"] : [];
    return [...this.strings.keys(), ...files];
  }
  setData(format: string, data: string): void {
    if (!this.strings.has(format)) this.items.push({ kind: "string", type: format });
    this.strings.set(format, data);
  }
  getData(format: string): string {
    return this.strings.get(format) ?? "";
  }
}

/** A drag event with its data, as the browser makes them. */
export class ChromeDragEvent extends MouseEvent {
  readonly dataTransfer: unknown;
  constructor(type: string, init: MouseEventInit & { dataTransfer?: unknown }) {
    super(type, init);
    this.dataTransfer = init.dataTransfer ?? null;
  }
}

/** Gives the page Chromium's drag events and an element under the pointer; returns how to set that element. */
export function stubDrag(): { under: (el: Element | null) => void } {
  vi.stubGlobal("DataTransfer", ChromeDataTransfer);
  vi.stubGlobal("DragEvent", ChromeDragEvent);
  let at: Element | null = null;
  vi.spyOn(document, "elementFromPoint").mockImplementation(() => at);
  return {
    under: (el) => {
      at = el;
    },
  };
}

/** The keys held with a pointer event or a key. */
export interface Held {
  ctrlKey?: boolean;
  shiftKey?: boolean;
}

/** Sends a pointer event of the primary mouse button to an element (the window by default). */
export function pointer(type: string, x: number, y: number, more: PointerEventInit = {}, to?: Element): void {
  const init: PointerEventInit = {
    bubbles: true,
    cancelable: true,
    composed: true,
    pointerId: 1,
    pointerType: "mouse",
    isPrimary: true,
    button: 0,
    buttons: type === "pointerup" ? 0 : 1,
    clientX: x,
    clientY: y,
    ...more,
  };
  act(() => {
    (to ?? document.body).dispatchEvent(new PointerEvent(type, init));
  });
}

/** Lets the page redraw and the drag take its first step. */
export const settle = (): Promise<void> =>
  act(async () => {
    await Promise.resolve();
    await new Promise((r) => setTimeout(r, 0));
  });

/** Presses on `from`, moves past the threshold, and lets the drag start. */
export async function startDrag(from: Element, more: PointerEventInit = {}): Promise<void> {
  pointer("pointerdown", 10, 10, more, from);
  pointer("pointermove", 20, 20, more);
  await settle();
}

/** Moves the pointer of the drag to (x, y) over whatever is under it now, and lets the page redraw. */
export async function moveTo(x: number, y: number, more: PointerEventInit = {}): Promise<void> {
  pointer("pointermove", x, y, more);
  await settle();
}

/** Lets go of the button, and lets the page redraw. */
export async function release(x: number, y: number, more: PointerEventInit = {}): Promise<void> {
  pointer("pointerup", x, y, more);
  await settle();
}

/** Presses or lets go of a key in the window, as the system sends it. */
export function key(type: "keydown" | "keyup", name: string, held: Held = {}): KeyboardEvent {
  const event = new KeyboardEvent(type, { key: name, bubbles: true, cancelable: true, ...held });
  act(() => {
    (document.activeElement ?? document.body).dispatchEvent(event);
  });
  return event;
}
