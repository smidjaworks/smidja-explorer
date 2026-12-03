import { fireEvent, render, screen } from "@testing-library/preact";
import { afterEach, describe, expect, it, vi } from "vitest";
import { PropertyList } from "./PropertyList";

/** Makes every element report a height: more lines than it shows while clamped, all of them once not. */
function measure(): void {
  vi.spyOn(HTMLElement.prototype, "scrollHeight", "get").mockReturnValue(120);
  vi.spyOn(HTMLElement.prototype, "clientHeight", "get").mockImplementation(function (this: HTMLElement) {
    return this.classList.contains("is-clamped") ? 60 : 120;
  });
}

afterEach(() => {
  vi.restoreAllMocks();
});

describe("PropertyList", () => {
  it("pairs each label with its value", () => {
    render(<PropertyList items={[{ label: "Folder", value: "D:\\Refs", mono: true }]} />);
    expect(screen.getByText("Folder").tagName).toBe("DT");
    const value = screen.getByText("D:\\Refs");
    expect(value.closest("dd")?.classList.contains("ap-mono")).toBe(true);
  });

  it("clamps a long value and shows the rest from its button", () => {
    measure();
    render(<PropertyList moreLabel="Show all" items={[{ label: "parameters", value: "long text", clamp: 3 }]} />);
    const value = screen.getByText("long text");
    expect(value.classList.contains("is-clamped")).toBe(true);
    fireEvent.click(screen.getByRole("button", { name: "Show all" }));
    expect(value.classList.contains("is-clamped")).toBe(false);
    expect(screen.queryByRole("button")).toBeNull();
  });

  it("has no button for a value that fits", () => {
    render(<PropertyList moreLabel="Show all" items={[{ label: "Size", value: "2.4 MB", clamp: 3 }]} />);
    expect(screen.queryByRole("button")).toBeNull();
  });
});
