import { fireEvent, render, screen, type RenderResult } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { ImageMap, type ImageMapHotspot, type ImageMapProps } from "./ImageMap";

const SPOTS: readonly ImageMapHotspot[] = [
  { shape: "rect", coords: [60, 60, 94, 86], label: "cat-01.jpg", preview: 'center / cover url("/thumb/1")' },
  { shape: "poly", coords: [300, 70, 334, 70, 317, 96], label: "The armour group" },
];

function draw(more: Partial<ImageMapProps> = {}): RenderResult {
  return render(<ImageMap src="/ext/x/image/t" alt="A map" width={480} height={300} hotspots={SPOTS} {...more} />);
}

describe("ImageMap", () => {
  it("draws the picture on its stage with its alt and its caption", () => {
    const { container } = draw({ caption: "Near is alike." });
    const img = screen.getByRole("img", { name: "A map" });
    expect(img.getAttribute("src")).toBe("/ext/x/image/t");
    expect(container.querySelector(".ap-imap__stage > .ap-imap__img")).toBe(img);
    expect(container.querySelector(".ap-imap__caption")?.textContent).toBe("Near is alike.");
  });

  it("draws each hotspot as a button in the picture's own pixels, in its order", () => {
    const { container } = draw();
    const buttons = screen.getAllByRole("button");
    expect(buttons.map((b) => b.getAttribute("aria-label"))).toEqual(["cat-01.jpg", "The armour group"]);
    expect(buttons.every((b) => b.getAttribute("tabindex") === "0")).toBe(true);
    expect(container.querySelector(".ap-imap__layer")?.getAttribute("viewBox")).toBe("0 0 480 300");
    const rect = container.querySelector("rect");
    expect([
      rect?.getAttribute("x"),
      rect?.getAttribute("y"),
      rect?.getAttribute("width"),
      rect?.getAttribute("height"),
    ]).toEqual(["60", "60", "34", "26"]);
    expect(container.querySelector("polygon")?.getAttribute("points")).toBe("300,70 334,70 317,96");
  });

  it("presses a hotspot by a click, Enter and Space, and by no other key", () => {
    const onHotspot = vi.fn<(index: number) => void>();
    draw({ onHotspot });
    const [first, second] = screen.getAllByRole("button");
    if (!first || !second) throw new Error("no hotspots");
    fireEvent.click(first);
    fireEvent.keyDown(second, { key: "Enter" });
    fireEvent.keyDown(second, { key: " " });
    fireEvent.keyDown(second, { key: "a" });
    expect(onHotspot.mock.calls).toEqual([[0], [1], [1]]);
  });

  it("keeps a press on a hotspot from what holds the picture", () => {
    const outside = vi.fn<() => void>();
    render(
      <div onClick={outside}>
        <ImageMap src="/p" alt="A map" width={480} height={300} hotspots={SPOTS} />
      </div>,
    );
    const first = screen.getAllByRole("button")[0];
    if (!first) throw new Error("no hotspot");
    fireEvent.click(first);
    expect(outside).not.toHaveBeenCalled();
    fireEvent.click(screen.getByRole("img", { name: "A map" }));
    expect(outside).toHaveBeenCalledTimes(1);
  });

  it("opens the picture larger from its zoom button, last in the Tab order, or a press on it outside the hotspots", () => {
    const onZoom = vi.fn<() => void>();
    const onHotspot = vi.fn<(index: number) => void>();
    const { container } = draw({ zoomLabel: "View larger", onZoom, onHotspot });
    expect(container.querySelector(".ap-imap")?.classList.contains("is-zoom")).toBe(true);
    const buttons = screen.getAllByRole("button");
    expect(buttons.at(-1)?.getAttribute("aria-label")).toBe("View larger");
    fireEvent.click(screen.getByRole("button", { name: "View larger" }));
    expect(onZoom).toHaveBeenCalledTimes(1);
    fireEvent.click(screen.getByRole("img", { name: "A map" }));
    expect(onZoom).toHaveBeenCalledTimes(2);
    fireEvent.click(buttons[0] ?? document.body);
    expect(onHotspot).toHaveBeenCalledWith(0);
    expect(onZoom).toHaveBeenCalledTimes(2);
  });

  it("has no zoom button without a label", () => {
    draw({ onZoom: () => undefined });
    expect(screen.queryByRole("button", { name: "View larger" })).toBeNull();
  });

  it("names the hotspot under the pointer in a tooltip under it, with its preview", () => {
    const { container } = draw();
    expect(container.querySelector(".ap-imap__tip")).toBeNull();
    const first = screen.getAllByRole("button")[0];
    if (!first) throw new Error("no hotspot");
    fireEvent.mouseEnter(first);
    const tip = container.querySelector<HTMLElement>(".ap-imap__tip");
    expect(tip?.textContent).toBe("cat-01.jpg");
    expect(tip?.style.left).toBe("12.5%");
    expect(container.querySelector(".ap-imap__preview")).not.toBeNull();
    expect(first.getAttribute("class")).toContain("is-on");
    fireEvent.mouseLeave(first);
    expect(container.querySelector(".ap-imap__tip")).toBeNull();
  });

  it("names the hotspot with the focus, and lets go of it on blur", () => {
    const { container } = draw();
    const second = screen.getAllByRole("button")[1];
    if (!second) throw new Error("no hotspot");
    fireEvent.focus(second);
    expect(container.querySelector(".ap-imap__tip")?.textContent).toBe("The armour group");
    expect(container.querySelector(".ap-imap__preview")).toBeNull();
    expect(second.getAttribute("class")).toContain("is-on");
    fireEvent.blur(second);
    expect(container.querySelector(".ap-imap__tip")).toBeNull();
  });

  it("draws a board's hovered and focused hotspots as given", () => {
    const { container } = draw({ hovered: 0, focused: 1 });
    const [first, second] = screen.getAllByRole("button");
    expect(first?.getAttribute("class")).toBe("ap-imap__spot is-on");
    expect(second?.getAttribute("class")).toBe("ap-imap__spot is-on is-focus");
    expect(container.querySelector(".ap-imap__tip")?.textContent).toBe("cat-01.jpg");
  });

  it("without a picture draws the stage in its tone, named by the alt", () => {
    render(<ImageMap alt="A map" width={480} height={300} tone="#efede8" />);
    expect(screen.getByRole("img", { name: "A map" }).tagName).toBe("DIV");
  });
});
