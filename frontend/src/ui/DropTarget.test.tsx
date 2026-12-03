import { act, fireEvent, render, screen } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { DropTarget } from "./DropTarget";
import { WAILS_DROP_ACTIVE } from "./drop";

/** Lets the MutationObserver's records arrive and their redraw happen. */
const settle = async (): Promise<void> => {
  await act(async () => {
    await Promise.resolve();
  });
};

describe("DropTarget", () => {
  it("keeps its look until something it takes is over it, then draws the dashed outline inside its edge", () => {
    const { container, rerender } = render(<DropTarget>Characters</DropTarget>);
    const box = container.firstElementChild;
    expect(box?.className).toBe("ap-droptarget ap-drop ap-drop--inside");
    rerender(<DropTarget over>Characters</DropTarget>);
    expect(box?.className).toBe("ap-droptarget ap-drop is-over ap-drop--inside");
  });

  it("draws the outline beyond the edge of a field, or a dashed area that waits, as a span when asked", () => {
    const { container, rerender } = render(<DropTarget edge="outside" as="span" class="search-field" />);
    expect(container.firstElementChild?.tagName).toBe("SPAN");
    expect(container.firstElementChild?.className).toContain("ap-drop--outside search-field");
    rerender(<DropTarget edge="area" />);
    expect(container.firstElementChild?.className).toContain("ap-drop--area");
  });

  it("shows the veil with what the drop does and how to change it only while over", () => {
    const { rerender } = render(
      <DropTarget veil="Copy 14 items to Characters" how="Hold Shift to move them instead" />,
    );
    expect(screen.queryByText("Copy 14 items to Characters")).toBeNull();
    rerender(<DropTarget over veil="Copy 14 items to Characters" how="Hold Shift to move them instead" />);
    expect(screen.getByText("Copy 14 items to Characters").className).toBe("ap-drop__what");
    expect(screen.getByText("Hold Shift to move them instead").className).toBe("ap-drop__how");
  });

  it("hands the drag on to the screen", () => {
    const over = vi.fn<(e: DragEvent) => void>();
    const dropped = vi.fn<(e: DragEvent) => void>();
    const { container } = render(<DropTarget onDragOver={over} onDrop={dropped} />);
    const box = container.firstElementChild ?? document.body;
    fireEvent.dragOver(box);
    fireEvent.drop(box);
    expect(over).toHaveBeenCalledOnce();
    expect(dropped).toHaveBeenCalledOnce();
  });

  it("takes files from Explorer and is over while Wails marks it, keeping Wails' mark through the redraw", async () => {
    const files = { "data-file-drop-target": "", "data-drop-dir": "7" };
    const { container } = render(<DropTarget files={files} veil="Copy 2 files here" />);
    const box = container.firstElementChild;
    if (!(box instanceof HTMLElement)) throw new Error("no box");
    expect(box.getAttribute("data-drop-dir")).toBe("7");
    box.classList.add(WAILS_DROP_ACTIVE);
    await settle();
    expect(box.classList.contains("is-over")).toBe(true);
    expect(box.classList.contains(WAILS_DROP_ACTIVE)).toBe(true);
    expect(screen.getByText("Copy 2 files here")).toBeTruthy();
    box.classList.remove(WAILS_DROP_ACTIVE);
    await settle();
    expect(box.classList.contains("is-over")).toBe(false);
    expect(screen.queryByText("Copy 2 files here")).toBeNull();
  });
});
