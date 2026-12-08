import { fireEvent, render, screen } from "@testing-library/preact";
import { useState } from "preact/hooks";
import type { JSX } from "preact";
import { describe, expect, it, vi } from "vitest";
import { Heading } from "./Heading";

/** A group of a sidebar that keeps its fold, as the sidebar does. */
function Group(): JSX.Element {
  const [open, setOpen] = useState<boolean>(true);
  return (
    <>
      <Heading
        level={3}
        title="Sites"
        open={open}
        onToggle={setOpen}
        toggleLabel={open ? "Hide sites" : "Show sites"}
      />
      {open ? <p>Pixiv</p> : null}
    </>
  );
}

describe("Heading", () => {
  it("draws the title as a heading, and the words, count and line given", () => {
    const { container } = render(
      <Heading title="26 Nov 2026, 14:02 to 14:12" meta="Pixiv · Refs\Armor" count="37 files">
        A line under it
      </Heading>,
    );
    expect(screen.getByRole("heading", { level: 2, name: "26 Nov 2026, 14:02 to 14:12" })).toBeTruthy();
    expect(container.querySelector(".ap-heading__meta")?.textContent).toBe("Pixiv · Refs\\Armor");
    expect(container.querySelector(".ap-heading__count")?.textContent).toBe("37 files");
    expect(container.querySelector(".ap-heading__body")?.textContent).toBe("A line under it");
  });

  it("leaves out what is not given", () => {
    const { container } = render(<Heading title="3 copies of the same picture" />);
    expect(container.querySelector(".ap-heading__meta")).toBeNull();
    expect(container.querySelector(".ap-heading__count")).toBeNull();
    expect(container.querySelector(".ap-heading__body")).toBeNull();
    expect(container.querySelector(".ap-heading__end")).toBeNull();
  });

  it("is the heading tag of its level", () => {
    render(
      <>
        <Heading level={1} title="Appearance" />
        <Heading level={3} title="Tags in the results" />
        <Heading level={4} title="Today" count="38" />
      </>,
    );
    expect(screen.getByRole("heading", { level: 1, name: "Appearance" })).toBeTruthy();
    expect(screen.getByRole("heading", { level: 3, name: "Tags in the results" })).toBeTruthy();
    expect(screen.getByRole("heading", { level: 4, name: "Today" })).toBeTruthy();
    expect(screen.queryByRole("button")).toBeNull();
  });

  it("shows the count of level 4 as a count badge", () => {
    const { container } = render(<Heading level={4} title="Today" count="0" />);
    expect(container.querySelector(".ap-badge--count")?.textContent).toBe("0");
  });

  it("folds and opens its group from the chevron and title, one button that says whether it is open", () => {
    render(<Group />);
    const fold = screen.getByRole("button", { name: "Sites" });
    expect(fold.getAttribute("aria-expanded")).toBe("true");
    expect(fold.getAttribute("title")).toBe("Hide sites");
    expect(screen.getByRole("heading", { level: 3 }).contains(fold)).toBe(true);
    fireEvent.click(fold);
    expect(fold.getAttribute("aria-expanded")).toBe("false");
    expect(fold.getAttribute("title")).toBe("Show sites");
    expect(screen.queryByText("Pixiv")).toBeNull();
    fireEvent.click(fold);
    expect(screen.getByText("Pixiv")).toBeTruthy();
  });

  it("shows the summary only while folded, outside the fold", () => {
    const { rerender } = render(<Heading title="Metadata" open={false} onToggle={() => undefined} summary="JPEG" />);
    const summary = screen.getByText("JPEG");
    expect(screen.getByRole("button", { name: "Metadata" }).contains(summary)).toBe(false);
    rerender(<Heading title="Metadata" open onToggle={() => undefined} summary="JPEG" />);
    expect(screen.queryByText("JPEG")).toBeNull();
  });

  it("is a button as a whole at level 4 with onClick, and hands on the event", () => {
    const onClick = vi.fn<(event: MouseEvent) => void>();
    render(<Heading level={4} title="Today" count="38" note="Selected" tooltip="Select all" onClick={onClick} />);
    const header = screen.getByRole("button", { name: /Today/ });
    expect(header.textContent).toContain("38");
    expect(header.textContent).toContain("Selected");
    expect(header.getAttribute("title")).toBe("Select all");
    fireEvent.click(header, { ctrlKey: true });
    expect(onClick).toHaveBeenCalledOnce();
    expect(onClick.mock.calls[0]?.[0].ctrlKey).toBe(true);
  });

  it("draws no control inside itself when it is a button as a whole", () => {
    render(
      <Heading
        level={4}
        title="Today"
        action="Clear"
        onAction={vi.fn()}
        end={<button type="button">More</button>}
        onClick={vi.fn()}
      />,
    );
    expect(screen.getAllByRole("button")).toHaveLength(1);
  });

  it("takes the label's padding away when flush, at level 3 only", () => {
    const { container } = render(
      <>
        <Heading level={3} title="Camera" flush />
        <Heading level={2} title="Armor" flush />
      </>,
    );
    expect(container.querySelectorAll(".ap-heading--flush")).toHaveLength(1);
    expect(container.querySelector(".ap-heading--flush")?.classList.contains("ap-heading--l3")).toBe(true);
  });

  it("sticks when asked", () => {
    const { container } = render(<Heading level={4} title="Yesterday" sticky />);
    expect(container.querySelector(".ap-heading--sticky")).not.toBeNull();
  });

  it("keeps its one button and its end control apart from the fold", () => {
    const onToggle = vi.fn<(open: boolean) => void>();
    const onAction = vi.fn<() => void>();
    render(
      <Heading
        title="Metadata"
        onToggle={onToggle}
        action="Copy all"
        onAction={onAction}
        end={<button type="button">More</button>}
      />,
    );
    fireEvent.click(screen.getByRole("button", { name: "Copy all" }));
    expect(onAction).toHaveBeenCalledOnce();
    expect(onToggle).not.toHaveBeenCalled();
    expect(screen.getByRole("button", { name: "More" })).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Metadata" }));
    expect(onToggle).toHaveBeenCalledWith(false);
  });

  it("keeps its own fold with defaultOpen, starting as given", () => {
    const { container } = render(<Heading title="Sources" defaultOpen={false} />);
    const fold = screen.getByRole("button", { name: "Sources" });
    expect(fold.getAttribute("aria-expanded")).toBe("false");
    expect(container.querySelector(".is-closed")).not.toBeNull();
    fireEvent.click(fold);
    expect(fold.getAttribute("aria-expanded")).toBe("true");
  });

  it("keeps its title whole on one line with oneLine", () => {
    const { container } = render(
      <Heading level={3} flush oneLine title="Image similarity" note="SigLIP 2 so400m, on the graphics card" />,
    );
    expect(container.querySelector(".ap-heading")?.className).toContain("ap-heading--oneline");
  });
});
