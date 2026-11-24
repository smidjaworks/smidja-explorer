import { fireEvent, render, screen } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { Tabs, type TabDrop } from "./Tabs";

describe("Tabs", () => {
  it("moves between tabs with the arrow keys and reports a click", () => {
    const onChange = vi.fn();
    render(
      <Tabs
        items={[
          { value: 1, label: "Refs" },
          { value: 2, label: "Downloads" },
        ]}
        value={1}
        onChange={onChange}
      />,
    );
    const [refs, downloads] = screen.getAllByRole("tab");
    refs?.focus();
    fireEvent.keyDown(refs ?? document.body, { key: "ArrowRight" });
    expect(document.activeElement).toBe(downloads);
    fireEvent.click(downloads ?? document.body);
    expect(onChange).toHaveBeenCalledWith(2);
  });

  it("marks a tab that takes drops and hands it the drag", () => {
    const drop: TabDrop = {
      attributes: { "data-file-drop-target": "", "data-drop-path": "C:\Art" },
      onDragOver: vi.fn(),
      onDragLeave: vi.fn(),
      onDrop: vi.fn(),
    };
    render(
      <Tabs
        items={[
          { value: 1, label: "Art", drop },
          { value: 2, label: "Settings" },
        ]}
        value={2}
      />,
    );
    const [art, settings] = screen.getAllByRole("presentation");
    expect(art?.getAttribute("data-drop-path")).toBe("C:\Art");
    expect(settings?.hasAttribute("data-file-drop-target")).toBe(false);
    fireEvent.dragOver(art ?? document.body);
    fireEvent.drop(art ?? document.body);
    expect(drop.onDragOver).toHaveBeenCalled();
    expect(drop.onDrop).toHaveBeenCalled();
  });
});
