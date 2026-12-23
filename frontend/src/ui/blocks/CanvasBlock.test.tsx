import { act, fireEvent, render, screen, waitFor } from "@testing-library/preact";
import { describe, expect, it, vi, type Mock } from "vitest";
import { drawBlocks, testHost } from "../../test/blockhost";
import { servedSrc } from "./CanvasBlock";
import type { CanvasAnswer, CanvasHost, Place } from "./host";
import type { CanvasBlock } from "./types";
import { ViewBlocks } from "./ViewBlocks";

const SRC = "/ext/source-lookup/component/compare/";
const INLINE = "/ext/fake/canvas/0123456789abcdef0123456789abcdef/";

/** A place's bridge whose doings are mocks. */
function testCanvas(more: Partial<CanvasHost> = {}): CanvasHost {
  return {
    from: "Source lookup",
    theme: "light",
    item: 0,
    call: vi.fn<CanvasHost["call"]>(() => Promise.resolve({ value: { name: "a.png" } })),
    tool: vi.fn<CanvasHost["tool"]>(() => Promise.resolve({ value: { image: "data:," } })),
    action: vi.fn<CanvasHost["action"]>(() => Promise.resolve({ value: null })),
    open: vi.fn<CanvasHost["open"]>(),
    toast: vi.fn<CanvasHost["toast"]>(),
    overgrown: vi.fn<CanvasHost["overgrown"]>(),
    ...more,
  };
}

/** A frame's window: the test DOM loads no page into a frame and gives it none, so a stand-in is put there, one per frame. */
function windowOf(frame: HTMLIFrameElement): Window {
  if (frame.contentWindow) return frame.contentWindow;
  const standIn: unknown = Object.create(window);
  Object.defineProperty(frame, "contentWindow", { value: standIn, configurable: true });
  if (!frame.contentWindow) throw new Error("the frame takes no window");
  return frame.contentWindow;
}

/** A canvas block drawn in a place, with its iframe and what the app posted into it. */
function drawCanvas(
  block: Partial<CanvasBlock> = {},
  canvas: CanvasHost | undefined = testCanvas(),
  place: Place = "viewer",
): { container: Element; frame: HTMLIFrameElement; posted: Mock; unmount: () => void } {
  const whole: CanvasBlock = { type: "canvas", component: "compare", src: SRC, height: 420, ...block };
  const { container, unmount } = drawBlocks([whole], testHost(place, { canvas }));
  const frame = container.querySelector("iframe");
  if (!frame) throw new Error("no frame is drawn");
  const posted = vi.fn();
  windowOf(frame).postMessage = posted;
  return { container, frame, posted, unmount };
}

/** The page's user activation as the test says it (the test DOM has none), from a click or key in the frame. */
function activate(frame: HTMLIFrameElement, isActive = true): void {
  Object.defineProperty(navigator, "userActivation", { value: { isActive }, configurable: true });
  frame.tabIndex = 0;
  frame.focus();
}

/** A message as the page hears it, from a window and an origin. */
function hear(data: unknown, source: Window | null, origin = "null"): void {
  act(() => {
    window.dispatchEvent(new MessageEvent("message", { data, source, origin }));
  });
}

describe("where a canvas loads from", () => {
  it("is the app's own route for a component or an inline document, and nothing else", () => {
    expect(servedSrc({ type: "canvas", src: SRC })).toBe(SRC);
    expect(servedSrc({ type: "canvas", src: INLINE })).toBe(INLINE);
    const others = [
      undefined,
      "",
      "https://example.org/x.html",
      "//example.org/ext/a/component/b/",
      "http://127.0.0.1:4100/ext/a/component/b/",
      "/ext/a/component/b/index.html",
      "/ext/a/component/b/../../../thumb/1",
      "/ext/a/component/b",
      "/ext/a/canvas/short/",
      "/ext/a/image/b/",
      "/thumb/12",
      "javascript:alert(1)",
      "data:text/html,<p>x</p>",
      "/ext/a/component/b/?x=1",
      "/ext/a/component/b/#x",
      " /ext/a/component/b/",
    ];
    for (const src of others) expect(servedSrc({ type: "canvas", ...(src === undefined ? {} : { src }) })).toBeNull();
  });

  it("draws the needs a newer app notice for any other address, and in a place with no bridge", () => {
    const evil = drawBlocks(
      [{ type: "canvas", component: "compare", src: "https://example.org/" }],
      testHost("viewer", { canvas: testCanvas() }),
    );
    expect(evil.container.querySelector("iframe")).toBeNull();
    expect(evil.container.textContent).toContain("needs a newer smidja explorer");
    const none = drawBlocks([{ type: "canvas", component: "compare", src: SRC }]);
    expect(none.container.querySelector("iframe")).toBeNull();
  });
});

describe("the canvas's frame", () => {
  it("is closed: scripts only, no referrer, the app's route with the theme, at the block's height", () => {
    const { container, frame } = drawCanvas({}, testCanvas({ theme: "dark" }));
    expect(frame.getAttribute("sandbox")).toBe("allow-scripts");
    expect(frame.getAttribute("referrerpolicy")).toBe("no-referrer");
    expect(frame.getAttribute("src")).toBe(`${SRC}?theme=dark`);
    expect(frame.getAttribute("title")).toBe("Source lookup's component");
    expect(container.querySelector<HTMLElement>(".ap-canvas")?.style.height).toBe("420px");
    expect(container.querySelector(".ap-canvas__from")?.textContent).toBe("Source lookup");
  });

  it("starts within the place's limit, and stops a resize at it with the warn line, told once", () => {
    const canvas = testCanvas();
    const { container, frame } = drawCanvas({ height: 420 }, canvas);
    const height = (): string | undefined => container.querySelector<HTMLElement>(".ap-canvas")?.style.height;
    hear({ type: "resize", height: 600 }, frame.contentWindow);
    expect(height()).toBe("600px");
    expect(container.querySelector(".ap-canvas__limit")).toBeNull();
    hear({ type: "resize", height: 980 }, frame.contentWindow);
    hear({ type: "resize", height: 1200 }, frame.contentWindow);
    expect(height()).toBe("720px");
    expect(container.querySelector(".ap-canvas__limit")).not.toBeNull();
    expect(canvas.overgrown).toHaveBeenCalledTimes(1);
    expect(canvas.overgrown).toHaveBeenCalledWith(980);
    hear({ type: "resize", height: 10 }, frame.contentWindow);
    expect(height()).toBe("40px");
    expect(container.querySelector(".ap-canvas__limit")).toBeNull();
  });

  it("takes a new height a patch gives, and keeps the component's own while the block's stays", () => {
    const host = testHost("viewer", { canvas: testCanvas() });
    const at = (height: number, data: string): CanvasBlock => ({
      type: "canvas",
      component: "compare",
      src: SRC,
      height,
      data,
    });
    const { container, rerender } = render(<ViewBlocks blocks={[at(420, "a")]} host={host} />);
    const height = (): string | undefined => container.querySelector<HTMLElement>(".ap-canvas")?.style.height;
    hear({ type: "resize", height: 600 }, windowOf(container.querySelector("iframe")!));
    rerender(<ViewBlocks blocks={[at(420, "b")]} host={host} />);
    expect(height()).toBe("600px");
    act(() => rerender(<ViewBlocks blocks={[at(300, "b")]} host={host} />));
    expect(height()).toBe("300px");
    act(() => rerender(<ViewBlocks blocks={[at(420, "b")]} host={host} viewCount={1} />));
    expect(height()).toBe("420px");
  });

  it("gives a tab 2,000 px", () => {
    const { container, frame } = drawCanvas({ height: 2000 }, testCanvas(), "tab");
    expect(container.querySelector<HTMLElement>(".ap-canvas")?.style.height).toBe("2000px");
    hear({ type: "resize", height: 2400 }, frame.contentWindow);
    expect(container.querySelector(".ap-canvas__limit")).not.toBeNull();
  });
});

describe("the canvas's messages", () => {
  it("tells the component its data and the theme once it has loaded, not before", () => {
    const { frame, posted } = drawCanvas({ data: { ref: 7, item: "m1" } });
    expect(posted).not.toHaveBeenCalled();
    fireEvent.load(frame);
    expect(posted.mock.calls).toEqual([
      [{ type: "data", data: { ref: 7, item: "m1" } }, "*"],
      [{ type: "theme", mode: "light" }, "*"],
    ]);
  });

  it("hears only its own frame's window, of an opaque origin", () => {
    const canvas = testCanvas();
    const { frame } = drawCanvas({}, canvas);
    const other = document.createElement("iframe");
    document.body.append(other);
    hear({ type: "toast", text: "from the page itself" }, window);
    hear({ type: "toast", text: "from another frame" }, windowOf(other));
    hear({ type: "toast", text: "from no window" }, null);
    hear({ type: "toast", text: "from a real origin" }, frame.contentWindow, "https://example.org");
    expect(canvas.toast).not.toHaveBeenCalled();
    hear({ type: "toast", text: "from the component" }, frame.contentWindow);
    expect(canvas.toast).toHaveBeenCalledWith("from the component");
    other.remove();
  });

  it("hands a call, a tool call of its component, an action and an open to the place, and answers by id", async () => {
    const canvas = testCanvas();
    const { frame, posted } = drawCanvas({}, canvas);
    activate(frame);
    hear({ type: "call", id: 1, op: "file.detail", args: { ref: 7 } }, frame.contentWindow);
    hear({ type: "tool", id: 2, name: "match-preview", payload: { item: "m1" } }, frame.contentWindow);
    hear({ type: "action", id: "use", values: { item: "m1" } }, frame.contentWindow);
    hear({ type: "open", ref: 7 }, frame.contentWindow);
    expect(canvas.call).toHaveBeenCalledWith("file.detail", { ref: 7 });
    expect(canvas.tool).toHaveBeenCalledWith("compare", "match-preview", { item: "m1" });
    expect(canvas.action).toHaveBeenCalledWith("use", { item: "m1" });
    expect(canvas.open).toHaveBeenCalledWith(7);
    await waitFor(() => expect(posted).toHaveBeenCalledTimes(3));
    expect(posted.mock.calls).toContainEqual([{ type: "reply", id: 1, value: { name: "a.png" } }, "*"]);
    expect(posted.mock.calls).toContainEqual([{ type: "reply", id: "use", value: null }, "*"]);
  });

  it("opens a file only right after the owner's click or key in the frame", () => {
    const canvas = testCanvas();
    const { frame } = drawCanvas({}, canvas);
    hear({ type: "open", ref: 7 }, frame.contentWindow);
    activate(frame, false);
    hear({ type: "open", ref: 7 }, frame.contentWindow);
    expect(canvas.open).not.toHaveBeenCalled();
    activate(frame);
    frame.blur();
    hear({ type: "open", ref: 7 }, frame.contentWindow);
    expect(canvas.open).not.toHaveBeenCalled();
    activate(frame);
    hear({ type: "open", ref: 8 }, frame.contentWindow);
    expect(canvas.open).toHaveBeenCalledWith(8);
    Reflect.deleteProperty(navigator, "userActivation");
  });

  it("sends an action with the view's ticked files and rows, as a button's press", () => {
    const canvas = testCanvas();
    const whole: CanvasBlock = { type: "canvas", component: "compare", src: SRC };
    const { container } = drawBlocks(
      [
        { type: "files", refs: [101, 102], select: "many", open: false },
        {
          type: "table",
          id: "found",
          select: "many",
          columns: [{ id: "name", label: "Name" }],
          rows: [{ id: "r1", cells: { name: "One" } }],
        },
        whole,
      ],
      testHost("tab", { canvas }),
    );
    const frame = container.querySelector("iframe")!;
    fireEvent.click(screen.getByRole("checkbox", { name: "Pick knight_02.jpg" }));
    fireEvent.click(screen.getAllByRole("row")[1]!);
    hear({ type: "action", id: "use", values: { item: "m1" } }, windowOf(frame));
    expect(canvas.action).toHaveBeenLastCalledWith("use", { item: "m1", files: [102], items: ["r1"] });
    hear({ type: "action", id: "keep", values: { files: [5] } }, windowOf(frame));
    expect(canvas.action).toHaveBeenLastCalledWith("keep", { files: [5], items: ["r1"] });
  });

  it("passes a refusal on as its code", async () => {
    const denied = vi.fn<CanvasHost["call"]>(() => Promise.resolve<CanvasAnswer>({ error: "denied" }));
    const { frame, posted } = drawCanvas({}, testCanvas({ call: denied }));
    hear({ type: "call", id: 4, op: "tags.add", args: { refs: [7], names: ["pose"] } }, frame.contentWindow);
    await waitFor(() => expect(posted).toHaveBeenCalledWith({ type: "reply", id: 4, error: "denied" }, "*"));
  });

  it("drops the answer of an ask in flight when the block is taken away", async () => {
    let land: (a: CanvasAnswer) => void = () => undefined;
    const slow = vi.fn<CanvasHost["call"]>(() => new Promise<CanvasAnswer>((done) => (land = done)));
    const { frame, posted, unmount } = drawCanvas({}, testCanvas({ call: slow }));
    const from = frame.contentWindow;
    hear({ type: "call", id: 1, op: "search" }, from);
    unmount();
    land({ value: { files: [] } });
    await Promise.resolve();
    hear({ type: "toast", text: "after" }, from);
    expect(posted).not.toHaveBeenCalled();
  });

  it("takes the frame away when it loads a second time, and hears it no more", () => {
    const canvas = testCanvas();
    const { container, frame } = drawCanvas({}, canvas);
    const from = frame.contentWindow;
    fireEvent.load(frame);
    fireEvent.load(frame);
    expect(container.querySelector("iframe")).toBeNull();
    expect(container.textContent).toContain("Source lookup's component left its page and was closed");
    hear({ type: "toast", text: "from wherever it went" }, from);
    expect(canvas.toast).not.toHaveBeenCalled();
  });

  it("gives the focus back to the place on the frame's Escape, only from the frame", () => {
    const { container, frame } = drawCanvas();
    const elsewhere = document.createElement("input");
    document.body.append(elsewhere);
    elsewhere.focus();
    hear({ type: "escape" }, frame.contentWindow);
    expect(document.activeElement).toBe(elsewhere); // a component cannot take the focus
    elsewhere.remove();
    frame.tabIndex = 0;
    frame.focus();
    hear({ type: "escape" }, frame.contentWindow);
    expect(document.activeElement).toBe(container.querySelector(".xb-canvas"));
  });
});
