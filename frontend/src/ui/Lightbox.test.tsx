import { fireEvent, render, screen, type RenderResult } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { Lightbox, type LightboxProps } from "./Lightbox";

function draw(more: Partial<LightboxProps> = {}): RenderResult {
  return render(
    <Lightbox
      src="/ext/x/image/t"
      alt="A map of 240 files"
      width={1600}
      height={900}
      fitLabel="Fit"
      actualLabel="100%"
      sizeLabel="Size of the picture"
      closeLabel="Close"
      onClose={() => undefined}
      {...more}
    />,
  );
}

const picture = (): HTMLElement => screen.getByRole("img", { name: "A map of 240 files" });
const stage = (c: Element): HTMLElement => {
  const el = c.querySelector<HTMLElement>(".ap-lightbox__stage");
  if (!el) throw new Error("no stage");
  return el;
};

describe("Lightbox", () => {
  it("opens fitted, named by its title, with the caption under the picture", () => {
    const { container } = draw({ title: "Similarity map", caption: "Near is alike." });
    expect(screen.getByRole("dialog").getAttribute("aria-label")).toBe("Similarity map");
    expect(picture().getAttribute("width")).toBeNull();
    expect(screen.getByRole("radio", { name: "Fit" }).getAttribute("aria-checked")).toBe("true");
    expect(container.querySelector(".ap-lightbox__caption")?.textContent).toBe("Near is alike.");
    expect(document.activeElement).toBe(stage(container));
  });

  it("turns to 100% and back by a press on the picture, the segments and the keys", () => {
    const { container } = draw();
    fireEvent.click(stage(container));
    expect(picture().getAttribute("width")).toBe("1600");
    expect(stage(container).classList.contains("is-actual")).toBe(true);
    fireEvent.keyDown(stage(container), { key: "f" });
    expect(picture().getAttribute("width")).toBeNull();
    fireEvent.keyDown(stage(container), { key: "1" });
    expect(picture().getAttribute("height")).toBe("900");
    fireEvent.click(screen.getByRole("radio", { name: "Fit" }));
    expect(stage(container).classList.contains("is-actual")).toBe(false);
    fireEvent.keyDown(stage(container), { key: "Enter" });
    expect(stage(container).classList.contains("is-actual")).toBe(true);
  });

  it("moves the picture by a drag at 100%, and a drag is not a press", () => {
    const { container } = draw({ actual: true });
    const el = stage(container);
    fireEvent.mouseDown(el, { button: 0, clientX: 100, clientY: 100 });
    fireEvent.mouseMove(el, { clientX: 60, clientY: 80 });
    expect(el.scrollLeft).toBe(40);
    expect(el.scrollTop).toBe(20);
    expect(el.classList.contains("is-panning")).toBe(true);
    fireEvent.mouseUp(el);
    const onActual = vi.fn<(actual: boolean) => void>();
    const other = draw({ actual: true, onActual });
    const second = other.container.querySelector<HTMLElement>(".ap-lightbox__stage");
    if (!second) throw new Error("no stage");
    fireEvent.mouseDown(second, { button: 0, clientX: 100, clientY: 100 });
    fireEvent.mouseMove(second, { clientX: 50, clientY: 100 });
    fireEvent.mouseUp(second);
    fireEvent.click(second);
    expect(onActual).not.toHaveBeenCalled();
  });

  it("closes by Close, Escape and a press on the ground around it", () => {
    const onClose = vi.fn<() => void>();
    draw({ onClose });
    fireEvent.click(screen.getByRole("button", { name: "Close" }));
    const dialog = screen.getByRole("dialog");
    fireEvent(dialog, new Event("cancel", { cancelable: true }));
    fireEvent.mouseDown(dialog);
    fireEvent.click(dialog);
    fireEvent.click(picture());
    expect(onClose).toHaveBeenCalledTimes(3);
  });

  it("stays open when a drag of the picture is let go outside it, and the next press works", () => {
    const onClose = vi.fn<() => void>();
    const { container } = draw({ onClose });
    const el = stage(container);
    fireEvent.click(el);
    fireEvent.mouseDown(el, { button: 0, clientX: 100, clientY: 100 });
    fireEvent.mouseMove(el, { clientX: 40, clientY: 100 });
    fireEvent.mouseLeave(el);
    fireEvent.click(screen.getByRole("dialog")); // where the browser sends the click of such a drag
    expect(onClose).not.toHaveBeenCalled();
    fireEvent.keyDown(el, { key: "f" });
    fireEvent.mouseDown(el, { button: 0 });
    fireEvent.click(el);
    expect(el.classList.contains("is-actual")).toBe(true);
  });
});
