// A drag inside the page, by the pointer (ADR 0022), on plain elements: a
// source that says what it carries and a target that takes it, Ctrl copying
// as dragging.ts does. What the page's own sources and targets do with it is
// in views/PageDrag.test.tsx.

import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import * as pagedrag from "./pagedrag";
import { actFlush } from "./test/flush";
import { key, moveTo, pointer, release, startDrag, stubDrag } from "./test/pointerdrag";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

/** The drag events an element heard, by type, with the keys and effect each carried. */
interface Heard {
  type: string;
  ctrl: boolean;
  shift: boolean;
  effect: string;
  text: string;
}

const heard: Heard[] = [];

function listen(el: Element, ...types: string[]): void {
  for (const type of types)
    el.addEventListener(type, (e) => {
      if (!(e instanceof DragEvent)) return;
      const d = e.dataTransfer;
      heard.push({
        type: `${el.id}:${type}`,
        ctrl: e.ctrlKey,
        shift: e.shiftKey,
        effect: d?.dropEffect ?? "",
        text: d?.getData("text/plain") ?? "",
      });
    });
}

const types = (): string[] => heard.map((h) => h.type);

let under: (el: Element | null) => void;
let source: HTMLElement;
let target: HTMLElement;
let other: HTMLElement;

beforeEach(() => {
  heard.length = 0;
  ({ under } = stubDrag());
  document.body.innerHTML = `<div id="source" draggable="true"><img id="pic" draggable="false"></div>
    <div id="target"></div><div id="other"></div><input id="field">`;
  const byId = (id: string): HTMLElement => {
    const el = document.getElementById(id);
    if (!el) throw new Error(id);
    return el;
  };
  source = byId("source");
  target = byId("target");
  other = byId("other");
  source.addEventListener("dragstart", (e) => {
    e.dataTransfer?.setData("text/plain", "knight");
    if (e.dataTransfer) e.dataTransfer.effectAllowed = "copyMove";
  });
  target.addEventListener("dragover", (e) => {
    e.preventDefault();
    if (e.dataTransfer) e.dataTransfer.dropEffect = e.ctrlKey ? "copy" : "move";
  });
  target.addEventListener("drop", (e) => e.preventDefault());
  listen(source, "dragstart", "dragend");
  listen(target, "dragenter", "dragover", "dragleave", "drop");
  listen(other, "dragenter", "dragleave");
  pagedrag.install();
});

afterEach(() => {
  pagedrag.reset();
  vi.unstubAllGlobals();
});

describe("a press on a drag source", () => {
  it("is not a drag until the pointer moves past the threshold, and its click goes through", async () => {
    pointer("pointerdown", 10, 10, {}, source);
    pointer("pointermove", 12, 11);
    await actFlush();
    expect(types()).toEqual([]);
    const clicked = vi.fn();
    source.addEventListener("click", clicked);
    pointer("pointerup", 12, 11);
    source.click();
    expect(clicked).toHaveBeenCalled();
  });

  it("is never a drag from a field, nor from an element that is not draggable", async () => {
    await startDrag(document.getElementById("field") ?? source);
    await startDrag(other);
    expect(pagedrag.dragging()).toBe(false);
    expect(types()).toEqual([]);
  });

  it("starts from an element inside the source, such as its picture, and the source says what it carries", async () => {
    under(target);
    await startDrag(document.getElementById("pic") ?? source);
    expect(pagedrag.dragging()).toBe(true);
    expect(types()).toEqual(["source:dragstart", "target:dragenter", "target:dragover"]);
    expect(heard[2]?.text).toBe("knight");
    expect(document.documentElement.dataset["pageDrag"]).toBe("move");
  });

  it("is no drag when the source refuses it in its dragstart", async () => {
    source.addEventListener("dragstart", (e) => e.preventDefault());
    await startDrag(source);
    expect(pagedrag.dragging()).toBe(false);
  });
});

describe("the drag", () => {
  it("leaves one element for the next, drops where the drop is taken, and tells the source", async () => {
    under(other);
    await startDrag(source);
    under(target);
    await moveTo(40, 40);
    await release(40, 40);
    expect(types()).toEqual([
      "source:dragstart",
      "other:dragenter",
      "other:dragleave",
      "target:dragenter",
      "target:dragover",
      "target:drop",
      "source:dragend",
    ]);
    expect(heard.find((h) => h.type === "target:drop")?.text).toBe("knight");
    expect(heard.at(-1)?.effect).toBe("move");
    expect(document.documentElement.dataset["pageDrag"]).toBeUndefined();
  });

  it("drops nothing where no drop is taken, and the pointer says no drop", async () => {
    under(other);
    await startDrag(source);
    expect(document.documentElement.dataset["pageDrag"]).toBe("none");
    await release(40, 40);
    expect(types()).toEqual(["source:dragstart", "other:dragenter", "other:dragleave", "source:dragend"]);
    expect(heard.at(-1)?.effect).toBe("none");
  });

  it("swallows the click its release makes, as after the browser's own drag", async () => {
    under(target);
    await startDrag(source);
    pointer("pointerup", 40, 40);
    const clicked = vi.fn();
    source.addEventListener("click", clicked);
    source.click();
    expect(clicked).not.toHaveBeenCalled();
    await actFlush();
    source.click();
    expect(clicked).toHaveBeenCalledTimes(1);
  });
});

describe("the keys held", () => {
  it("go in every event, and pressing or letting go of Ctrl says dragover again", async () => {
    under(target);
    await startDrag(source);
    expect(heard.at(-1)).toMatchObject({ type: "target:dragover", ctrl: false });
    key("keydown", "Control", { ctrlKey: true });
    expect(heard.at(-1)).toMatchObject({ type: "target:dragover", ctrl: true, effect: "copy" });
    expect(document.documentElement.dataset["pageDrag"]).toBe("copy");
    key("keyup", "Control");
    expect(heard.at(-1)).toMatchObject({ type: "target:dragover", ctrl: false, effect: "move" });
    key("keydown", "Shift", { shiftKey: true });
    expect(heard.at(-1)).toMatchObject({ type: "target:dragover", shift: true });
    await release(40, 40, { ctrlKey: true });
    expect(heard.find((h) => h.type === "target:drop")).toMatchObject({ ctrl: true, effect: "copy" });
  });
});

describe("Escape and the other keys during a drag", () => {
  it("Escape cancels it, before any other handler hears it, and the release drops nothing and clicks nothing", async () => {
    const windowKeys = vi.fn();
    window.addEventListener("keydown", windowKeys);
    under(target);
    await startDrag(source);
    const esc = key("keydown", "Escape");
    expect(esc.defaultPrevented).toBe(true);
    expect(windowKeys).not.toHaveBeenCalled();
    expect(pagedrag.dragging()).toBe(false);
    expect(types().slice(-2)).toEqual(["target:dragleave", "source:dragend"]);
    pointer("pointerup", 40, 40);
    const clicked = vi.fn();
    source.addEventListener("click", clicked);
    source.click();
    expect(clicked).not.toHaveBeenCalled();
    expect(types()).not.toContain("target:drop");
    window.removeEventListener("keydown", windowKeys);
  });

  it("other keys are held back while it runs, and heard again after", async () => {
    const windowKeys = vi.fn();
    window.addEventListener("keydown", windowKeys);
    under(target);
    await startDrag(source);
    key("keydown", "Delete");
    expect(windowKeys).not.toHaveBeenCalled();
    expect(pagedrag.dragging()).toBe(true);
    await release(40, 40);
    key("keydown", "Delete");
    expect(windowKeys).toHaveBeenCalledTimes(1);
    window.removeEventListener("keydown", windowKeys);
  });
});

describe("the drag ends without a drop", () => {
  const ends: [string, () => void][] = [
    ["pointercancel", () => pointer("pointercancel", 40, 40)],
    ["lostpointercapture", () => pointer("lostpointercapture", 40, 40)],
    ["the window's blur", () => window.dispatchEvent(new FocusEvent("blur"))],
    ["a move with no button held", () => pointer("pointermove", 41, 41, { buttons: 0 })],
  ];
  for (const [name, end] of ends) {
    it(`on ${name}`, async () => {
      under(target);
      await startDrag(source);
      end();
      expect(pagedrag.dragging()).toBe(false);
      expect(types().slice(-2)).toEqual(["target:dragleave", "source:dragend"]);
      expect(types()).not.toContain("target:drop");
    });
  }

  it("but not when an element inside the page loses the focus", async () => {
    under(target);
    await startDrag(source);
    target.dispatchEvent(new FocusEvent("blur"));
    expect(pagedrag.dragging()).toBe(true);
  });
});

describe("a list under the pointer", () => {
  it("scrolls while the pointer is near its edge, and says again where the drag is", async () => {
    vi.useFakeTimers();
    const list = document.createElement("div");
    list.style.overflowY = "auto";
    Object.defineProperty(list, "scrollHeight", { value: 1000 });
    Object.defineProperty(list, "clientHeight", { value: 200 });
    list.getBoundingClientRect = () => new DOMRect(0, 0, 300, 200);
    list.append(target);
    document.body.append(list);
    under(target);
    pointer("pointerdown", 10, 100, {}, source);
    pointer("pointermove", 150, 100);
    await vi.advanceTimersByTimeAsync(pagedrag.EVERY);
    expect(list.scrollTop).toBe(0); // in the middle, it stays
    pointer("pointermove", 150, 195);
    const before = heard.length;
    await vi.advanceTimersByTimeAsync(pagedrag.EVERY * 3);
    expect(list.scrollTop).toBeGreaterThan(0);
    expect(heard.length).toBeGreaterThan(before);
    pointer("pointerup", 150, 195);
  });
});

describe("the browser's own drag", () => {
  /** style.css, as text. */
  const css = Object.values(
    import.meta.glob<string>("./style.css", { query: "?raw", import: "default", eager: true }),
  ).join("");

  it("never starts from a source, a picture or a link: style.css turns -webkit-user-drag off on each", () => {
    const rule = /\[draggable="true"\],\s*img,\s*a\s*\{\s*-webkit-user-drag:\s*none;/;
    expect(css).toMatch(rule);
    expect(css).toMatch(/\[draggable="true"\]\s*\{\s*touch-action:\s*none;/);
  });

  it("is cancelled should one start anyway, and the page's own dragstart passes", () => {
    const native = new Event("dragstart", { bubbles: true, cancelable: true });
    Object.defineProperty(native, "isTrusted", { value: true });
    source.dispatchEvent(native);
    expect(native.defaultPrevented).toBe(true);
    const own = new Event("dragstart", { bubbles: true, cancelable: true });
    source.dispatchEvent(own);
    expect(own.defaultPrevented).toBe(false);
  });
});

describe("Chromium's new DataTransfer(), which keeps no effect", () => {
  it("is not what a drag carries: the source's effectAllowed and the target's dropEffect hold, and the drop is made", async () => {
    const bare = new DataTransfer();
    bare.dropEffect = "move";
    expect(bare.dropEffect).toBe("none"); // as Chromium's own: a clipboard's
    under(target);
    await startDrag(source);
    expect(heard.at(-1)).toMatchObject({ type: "target:dragover", effect: "move" });
    await release(40, 40);
    expect(types()).toContain("target:drop");
    expect(heard.at(-1)).toMatchObject({ type: "source:dragend", effect: "move" });
  });
});

describe("files dragged in from Explorer", () => {
  it("keep their relay through Go, and an in-page drag never answers Go nor is taken for one", async () => {
    const api = await import("./api");
    const filedrag = await import("./filedrag");
    const at = { paths: ["C:\\pics\\knight.png"], types: ["image/png"], files: [], shift: false, ctrl: false };
    under(target);
    filedrag.step({ ...at, phase: api.DRAG_ENTER, x: 40, y: 40 });
    expect(pagedrag.dragging()).toBe(false);
    expect(types()).toEqual(["target:dragenter", "target:dragover"]);
    expect(api.fileDragTaken).toHaveBeenLastCalledWith(true);
    filedrag.step({ ...at, phase: api.DRAG_DROP, x: 40, y: 40 });
    expect(api.dropFilesAt).toHaveBeenCalledTimes(1);
    vi.mocked(api.fileDragTaken).mockClear();
    heard.length = 0;
    await startDrag(source);
    await release(40, 40);
    expect(types()).toContain("target:drop");
    expect(api.fileDragTaken).not.toHaveBeenCalled();
    expect(api.dropFilesAt).toHaveBeenCalledTimes(1);
    filedrag.reset();
  });
});
