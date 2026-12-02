import { fireEvent, render, screen } from "@testing-library/preact";
import { useState } from "preact/hooks";
import type { JSX } from "preact";
import { describe, expect, it, vi } from "vitest";
import { Disclosure } from "./Disclosure";

/** A disclosure that keeps its own state, as a panel would. */
function Section(): JSX.Element {
  const [open, setOpen] = useState<boolean>(false);
  return (
    <Disclosure title="Metadata" open={open} onToggle={setOpen} summary="JPEG, 2.4 MB">
      <p>Camera</p>
    </Disclosure>
  );
}

describe("Disclosure", () => {
  it("opens and closes from its heading, which says whether it is open", () => {
    render(<Section />);
    const heading = screen.getByRole("button", { name: "Metadata" });
    expect(heading.getAttribute("aria-expanded")).toBe("false");
    expect(screen.queryByText("Camera")).toBeNull();
    expect(screen.getByText("JPEG, 2.4 MB")).toBeTruthy();
    fireEvent.click(heading);
    expect(heading.getAttribute("aria-expanded")).toBe("true");
    expect(screen.getByText("Camera")).toBeTruthy();
    expect(screen.queryByText("JPEG, 2.4 MB")).toBeNull();
    fireEvent.click(heading);
    expect(heading.getAttribute("aria-expanded")).toBe("false");
  });

  it("is a native button, so Enter and Space toggle it from the keyboard", () => {
    render(<Section />);
    const heading = screen.getByRole("button", { name: "Metadata" });
    expect(heading.tagName).toBe("BUTTON");
    expect(heading.getAttribute("type")).toBe("button");
  });

  it("keeps the summary out of the heading's button, so a narrow panel can put it below the title", () => {
    render(<Section />);
    const heading = screen.getByRole("button", { name: "Metadata" });
    const summary = screen.getByText("JPEG, 2.4 MB");
    expect(heading.contains(summary)).toBe(false);
    expect(heading.closest(".ap-heading__line")?.contains(summary)).toBe(true);
  });

  it("is a level 2 heading in a panel and level 3 in a sidebar", () => {
    const { rerender } = render(<Disclosure title="Metadata" open={false} onToggle={() => undefined} />);
    expect(screen.getByRole("heading", { level: 2, name: "Metadata" })).toBeTruthy();
    rerender(<Disclosure title="Metadata" level={3} open={false} onToggle={() => undefined} />);
    expect(screen.getByRole("heading", { level: 3, name: "Metadata" })).toBeTruthy();
  });

  it("keeps its one button apart from the heading", () => {
    const onToggle = vi.fn<(open: boolean) => void>();
    const onAction = vi.fn<() => void>();
    render(<Disclosure title="Metadata" open onToggle={onToggle} action="Copy all" onAction={onAction} />);
    fireEvent.click(screen.getByRole("button", { name: "Copy all" }));
    expect(onAction).toHaveBeenCalledOnce();
    expect(onToggle).not.toHaveBeenCalled();
    fireEvent.click(screen.getByRole("button", { name: "Metadata" }));
    expect(onToggle).toHaveBeenCalledWith(false);
  });

  it("at level 3 is a named section of a sidebar with its control at the right and the fold's tooltip", () => {
    render(
      <Disclosure
        title="To sort out"
        level={3}
        open
        onToggle={() => undefined}
        toggleLabel="Hide to sort out"
        end={<button type="button">More</button>}
      >
        <p>Duplicates</p>
      </Disclosure>,
    );
    const section = screen.getByRole("region", { name: "To sort out" });
    expect(section.classList.contains("ap-disclosure--l3")).toBe(true);
    expect(section.querySelector(".ap-disclosure__body")?.textContent).toBe("Duplicates");
    expect(screen.getByRole("button", { name: "To sort out" }).getAttribute("title")).toBe("Hide to sort out");
    expect(screen.getByRole("button", { name: "More" }).closest(".ap-heading__end")).not.toBeNull();
  });

  it("keeps its own state when not given open, closed at first unless defaultOpen", () => {
    render(
      <div>
        <Disclosure title="Closed">
          <p>Hidden body</p>
        </Disclosure>
        <Disclosure title="Open" defaultOpen>
          <p>Shown body</p>
        </Disclosure>
      </div>,
    );
    expect(screen.queryByText("Hidden body")).toBeNull();
    expect(screen.getByText("Shown body")).not.toBeNull();
    fireEvent.click(screen.getByRole("button", { name: "Closed" }));
    expect(screen.getByText("Hidden body")).not.toBeNull();
  });

  it("is a drop target as a whole with drop: the outline while over, a folded section open under the drag", () => {
    const over = vi.fn<(e: DragEvent) => void>();
    const { rerender } = render(
      <Disclosure
        title="Pinned"
        level={3}
        drop={{ over: false, onDragOver: over, files: { "data-file-drop-target": "" } }}
      >
        <p>Pins</p>
      </Disclosure>,
    );
    const section = screen.getByRole("region", { name: "Pinned" });
    expect(section.className).toBe("ap-disclosure ap-disclosure--l3 ap-drop");
    expect(section.hasAttribute("data-file-drop-target")).toBe(true);
    expect(screen.queryByText("Pins")).toBeNull();
    fireEvent.dragOver(section);
    expect(over).toHaveBeenCalledOnce();
    rerender(
      <Disclosure title="Pinned" level={3} drop={{ over: true, onDragOver: over }}>
        <p>Pins</p>
      </Disclosure>,
    );
    expect(section.className).toBe("ap-disclosure ap-disclosure--l3 is-open ap-drop is-over");
    expect(screen.getByText("Pins")).not.toBeNull();
  });
});
