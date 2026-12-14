import { fireEvent, screen } from "@testing-library/preact";
import { afterEach, describe, expect, it, vi } from "vitest";
import { drawBlocks, testHost } from "../../test/blockhost";
import type { Block, ChartBlock, ImageBlock } from "./types";

const MAP: ImageBlock = {
  type: "image",
  id: "map",
  mime: "image/svg+xml",
  src: "/ext/similarity-map/image/s1.abc",
  width: 480,
  height: 300,
  alt: "Pictures laid out by likeness",
  caption: "Near is alike.",
  hotspots: [
    { shape: "rect", coords: [60, 60, 94, 86], label: "knight_01.jpg", ref: 101 },
    { shape: "rect", coords: [300, 70, 334, 96], label: "The armour group", action: "group", spot: 4 },
    { shape: "rect", coords: [10, 10, 20, 20], label: "Both", action: "pick", ref: 102 },
    { shape: "rect", coords: [30, 10, 40, 20], label: "Only a name" },
  ],
};

const spot = (name: string): HTMLElement => screen.getByRole("button", { name });

/** The stage measures 240 by 150 px at 10, 20: half the picture's size. */
function stageAt(): void {
  vi.spyOn(Element.prototype, "getBoundingClientRect").mockReturnValue({
    x: 10,
    y: 20,
    left: 10,
    top: 20,
    width: 240,
    height: 150,
    right: 250,
    bottom: 170,
    toJSON: () => ({}),
  });
}

afterEach(() => vi.restoreAllMocks());

describe("image", () => {
  it("draws the picture from the app's address, with its alt and caption, never as a newer notice", () => {
    const { container } = drawBlocks([MAP], testHost("tab"));
    expect(screen.getByRole("img", { name: "Pictures laid out by likeness" }).getAttribute("src")).toBe(
      "/ext/similarity-map/image/s1.abc",
    );
    expect(container.querySelector(".ap-imap__caption")?.textContent).toBe("Near is alike.");
    expect(container.textContent).not.toContain("newer");
  });

  it("draws a view straight from its JSON from the bytes it carries", () => {
    const inline: ImageBlock = { type: "image", mime: "image/png", data: "QUJD", width: 2, height: 2, alt: "Inline" };
    drawBlocks([inline]);
    expect(screen.getByRole("img", { name: "Inline" }).getAttribute("src")).toBe("data:image/png;base64,QUJD");
  });

  it("opens the file a hotspot names, and shows its thumbnail in the tooltip", () => {
    const host = testHost("tab");
    const { container } = drawBlocks([MAP], host);
    fireEvent.mouseEnter(spot("knight_01.jpg"));
    expect(container.querySelector(".ap-imap__tip")?.textContent).toBe("knight_01.jpg");
    expect(container.querySelector(".ap-imap__preview")).not.toBeNull();
    fireEvent.mouseLeave(spot("knight_01.jpg"));
    fireEvent.mouseEnter(spot("The armour group"));
    expect(container.querySelector(".ap-imap__preview")).toBeNull();
    fireEvent.click(spot("knight_01.jpg"));
    expect(host.openFile).toHaveBeenCalledWith(101);
    expect(host.press).not.toHaveBeenCalled();
  });

  it("sends a hotspot's action with its place in the tool's list; the action goes before the file", () => {
    const host = testHost("tab");
    drawBlocks([MAP], host);
    fireEvent.keyDown(spot("The armour group"), { key: "Enter" });
    expect(host.press).toHaveBeenLastCalledWith({ action: "group", values: { spot: 4 }, key: "group@spot1" });
    fireEvent.click(spot("Both"));
    expect(host.press).toHaveBeenLastCalledWith({ action: "pick", values: { spot: 2 }, key: "pick@spot2" });
    expect(host.openFile).not.toHaveBeenCalled();
    fireEvent.click(spot("Only a name"));
    expect(host.press).toHaveBeenCalledTimes(2);
  });

  it("sends nothing for a press outside the hotspots unless the image is clickable", () => {
    const host = testHost("tab");
    stageAt();
    drawBlocks([MAP], host);
    fireEvent.click(screen.getByRole("img", { name: "Pictures laid out by likeness" }), { clientX: 130, clientY: 95 });
    expect(host.press).not.toHaveBeenCalled();
  });

  it("sends a clickable image's action with the point in the picture's own pixels, not for a hotspot", () => {
    const host = testHost("tab");
    stageAt();
    drawBlocks([{ ...MAP, clickable: "here" }], host);
    fireEvent.click(screen.getByRole("img", { name: "Pictures laid out by likeness" }), { clientX: 130, clientY: 95 });
    expect(host.press).toHaveBeenLastCalledWith({ action: "here", values: {}, key: "here", point: { x: 240, y: 150 } });
    fireEvent.click(spot("The armour group"), { clientX: 130, clientY: 95 });
    expect(host.press).toHaveBeenLastCalledWith({ action: "group", values: { spot: 4 }, key: "group@spot1" });
    expect(host.press).toHaveBeenCalledTimes(2);
  });

  it("with zoom opens the picture whole from its button or a press on it, and closes it", () => {
    const host = testHost("tab");
    drawBlocks([{ ...MAP, zoom: true }], host);
    expect(screen.queryByRole("dialog")).toBeNull();
    fireEvent.click(screen.getByRole("button", { name: "View larger" }));
    const whole = screen.getByRole("dialog", { name: "Pictures laid out by likeness" });
    expect(whole.querySelector("img")?.getAttribute("src")).toBe("/ext/similarity-map/image/s1.abc");
    expect(screen.getByRole("radio", { name: "Fit" })).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Close" }));
    expect(screen.queryByRole("dialog")).toBeNull();
    fireEvent.click(screen.getByRole("img", { name: "Pictures laid out by likeness" }));
    expect(screen.getByRole("dialog")).toBeTruthy();
    expect(host.press).not.toHaveBeenCalled();
  });

  it("with zoom and clickable keeps the press on the picture for the point; only the button opens it whole", () => {
    const host = testHost("tab");
    stageAt();
    drawBlocks([{ ...MAP, zoom: true, clickable: "here" }], host);
    fireEvent.click(screen.getByRole("img", { name: "Pictures laid out by likeness" }), { clientX: 130, clientY: 95 });
    expect(screen.queryByRole("dialog")).toBeNull();
    expect(host.press).toHaveBeenCalledTimes(1);
    fireEvent.click(screen.getByRole("button", { name: "View larger" }));
    expect(screen.getByRole("dialog")).toBeTruthy();
    fireEvent.click(screen.getByRole("dialog"));
    expect(host.press).toHaveBeenCalledTimes(1);
  });

  it("has no zoom button without zoom", () => {
    drawBlocks([MAP], testHost("tab"));
    expect(screen.queryByRole("button", { name: "View larger" })).toBeNull();
  });

  it("does not send a point while that press waits", () => {
    const host = testHost("tab", { busy: new Set(["here"]) });
    stageAt();
    drawBlocks([{ ...MAP, clickable: "here" }], host);
    fireEvent.click(screen.getByRole("img", { name: "Pictures laid out by likeness" }), { clientX: 130, clientY: 95 });
    expect(host.press).not.toHaveBeenCalled();
  });
});

const TIMELINE: ChartBlock = {
  type: "chart",
  kind: "bar",
  title: "Pictures added each week",
  y: { label: "Pictures" },
  series: [
    {
      name: "Added",
      points: [
        { x: "w44", y: 1200, action: "week" },
        { x: "w45", y: 340, ref: 101 },
        { x: "w46", y: 90 },
      ],
    },
  ],
};

const markAt = (c: Element, at: string): Element => {
  const found = c.querySelector(`[data-at="${at}"]`);
  if (!found) throw new Error(`no mark ${at}`);
  return found;
};

describe("chart", () => {
  it("draws the chart by the system's Chart, named by its title, each point read as series, x and value", () => {
    const { container } = drawBlocks([TIMELINE], testHost("tab"));
    expect(screen.getByRole("group", { name: "Pictures added each week" })).not.toBeNull();
    expect(container.querySelectorAll("rect.ap-chart__mark")).toHaveLength(3);
    expect(markAt(container, "0-0").getAttribute("aria-label")).toBe("Added, w44: 1,200");
    expect(container.querySelector(".ap-chart__axislabel")?.textContent).toBe("Pictures");
    expect(screen.getByRole("button", { name: "Show as table" })).not.toBeNull();
    expect(container.textContent).not.toContain("newer");
  });

  it("sends a point's action with its series, x and y, and opens the file another names", () => {
    const host = testHost("tab");
    const { container } = drawBlocks([TIMELINE], host);
    fireEvent.click(markAt(container, "0-0"));
    expect(host.press).toHaveBeenLastCalledWith({
      action: "week",
      values: { series: "Added", x: "w44", y: 1200 },
      key: "week@0-0",
    });
    fireEvent.keyDown(markAt(container, "0-1"), { key: "Enter" });
    expect(host.openFile).toHaveBeenCalledWith(101);
    fireEvent.click(markAt(container, "0-2"));
    expect(host.press).toHaveBeenCalledTimes(1);
    expect(host.openFile).toHaveBeenCalledTimes(1);
  });

  it("is named by the heading it stands under when it has no title", () => {
    const blocks: Block[] = [
      { type: "heading", text: "By week" },
      { type: "chart", kind: "line", series: [{ name: "s", points: [{ x: 1, y: 2 }] }] },
    ];
    drawBlocks(blocks, testHost("tab"));
    expect(screen.getByRole("group", { name: "By week" })).not.toBeNull();
  });

  it("writes a time axis as dates and shows the same numbers as a table", () => {
    const day = Date.UTC(2026, 11, 1, 12);
    const block: ChartBlock = {
      type: "chart",
      kind: "line",
      x: { label: "Day", type: "time" },
      series: [{ name: "Added", points: [{ x: day, y: 5 }] }],
    };
    const { container } = drawBlocks([block], testHost("tab"));
    expect(markAt(container, "0-0").getAttribute("aria-label")).toMatch(/^Added, .*2026.*: 5$/);
    fireEvent.click(screen.getByRole("button", { name: "Show as table" }));
    expect(container.querySelector("svg.ap-chart__svg")).toBeNull();
    expect(screen.getByText("Day")).not.toBeNull();
    expect(screen.getByText("Series")).not.toBeNull();
    expect(screen.getByText("Value")).not.toBeNull();
  });

  it("draws a heatmap with a series a row, and sends the cell's point", () => {
    const host = testHost("tab");
    const block: ChartBlock = {
      type: "chart",
      kind: "heatmap",
      x: { type: "category" },
      series: [
        { name: "new", points: [{ x: "Mon", y: 4 }] },
        {
          name: "old",
          points: [
            { x: "Mon", y: 2 },
            { x: "Tue", y: 1, action: "cell" },
          ],
        },
      ],
    };
    const { container } = drawBlocks([block], host);
    expect(markAt(container, "0-2").getAttribute("aria-label")).toBe("Tue, old: 1");
    fireEvent.click(markAt(container, "0-2"));
    expect(host.press).toHaveBeenLastCalledWith({
      action: "cell",
      values: { series: "old", x: "Tue", y: 1 },
      key: "cell@1-1",
    });
  });
});
