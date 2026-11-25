// The test DOM has no layout: every box is 0 by 0 and nothing ever resizes.
// This gives every element one size and stands in for ResizeObserver, so a
// component that measures itself can be tested.

import { afterEach, beforeEach, vi } from "vitest";

export interface FakeBox {
  width: number;
  height: number;
}

export interface FakeLayout {
  /** Gives every element a new size and tells whoever observes one. Call it inside `act`. */
  resize: (box: FakeBox) => void;
  /** How many observers are watching an element now. */
  observed: () => number;
  /** Puts the real DOM back. Call it after each test. */
  restore: () => void;
}

type SizeName = "clientWidth" | "clientHeight";

const watchers = new Set<FakeResizeObserver>();

class FakeResizeObserver implements ResizeObserver {
  private readonly targets = new Set<Element>();
  private readonly report: ResizeObserverCallback;

  constructor(report: ResizeObserverCallback) {
    this.report = report;
  }

  observe(target: Element): void {
    this.targets.add(target);
    watchers.add(this);
  }

  unobserve(target: Element): void {
    this.targets.delete(target);
    if (this.targets.size === 0) watchers.delete(this);
  }

  disconnect(): void {
    this.targets.clear();
    watchers.delete(this);
  }

  notify(): void {
    this.report([], this);
  }
}

function stubSize(name: SizeName, read: () => number): void {
  Object.defineProperty(HTMLElement.prototype, name, { configurable: true, get: read });
}

function restoreSize(name: SizeName, real: PropertyDescriptor | undefined): void {
  if (real) Object.defineProperty(HTMLElement.prototype, name, real);
  else Reflect.deleteProperty(HTMLElement.prototype, name);
}

/** Every element measures as `box` until `restore`; `ResizeObserver` is the fake one. */
export function fakeLayout(box: FakeBox): FakeLayout {
  const realWidth = Object.getOwnPropertyDescriptor(HTMLElement.prototype, "clientWidth");
  const realHeight = Object.getOwnPropertyDescriptor(HTMLElement.prototype, "clientHeight");
  let now: FakeBox = box;
  stubSize("clientWidth", () => now.width);
  stubSize("clientHeight", () => now.height);
  vi.stubGlobal("ResizeObserver", FakeResizeObserver);
  return {
    resize: (next: FakeBox): void => {
      now = next;
      [...watchers].forEach((w) => w.notify());
    },
    observed: (): number => watchers.size,
    restore: (): void => {
      restoreSize("clientWidth", realWidth);
      restoreSize("clientHeight", realHeight);
      vi.unstubAllGlobals();
      watchers.clear();
    },
  };
}

/** Every test of the file runs in a window of this size (by default 1200 by 800 px), as fakeLayout gives it. */
export function layoutEachTest(box: FakeBox = { width: 1200, height: 800 }): void {
  let layout: FakeLayout | undefined;
  beforeEach(() => {
    layout = fakeLayout(box);
  });
  afterEach(() => layout?.restore());
}
