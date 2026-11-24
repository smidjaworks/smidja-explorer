import { fireEvent, render, screen } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { ListRow } from "./ListRow";

describe("ListRow", () => {
  it("draws a cell per value, numbers in count type when asked", () => {
    render(<ListRow cells={["a.png", { text: "3.1 MB", mono: true }, 12]} />);
    const cells = screen.getAllByRole("cell");
    expect(cells.map((c) => c.textContent)).toEqual(["a.png", "3.1 MB", "12"]);
    expect(cells[1]?.className).toBe("ap-mono");
    expect(screen.queryByRole("button")).toBeNull();
  });

  it("marks the selected row", () => {
    render(<ListRow selected cells={["a.png"]} />);
    const row = screen.getByRole("row");
    expect(row.getAttribute("aria-selected")).toBe("true");
    expect(row.className).toContain("is-selected");
  });

  it("draws the header's cells as column headers, plain text without onClick", () => {
    render(<ListRow header cells={["Name", "Size"]} />);
    expect(screen.getAllByRole("columnheader").map((c) => c.textContent)).toEqual(["Name", "Size"]);
    expect(screen.queryByRole("button")).toBeNull();
  });

  it("makes a header cell with onClick a button that calls it", () => {
    const byName = vi.fn<() => void>();
    const bySize = vi.fn<() => void>();
    render(<ListRow header cells={[{ text: "Name", onClick: byName }, "Kind", { text: "Size", onClick: bySize }]} />);
    expect(screen.getAllByRole("button").map((b) => b.textContent)).toEqual(["Name", "Size"]);
    fireEvent.click(screen.getByRole("button", { name: "Size" }));
    expect(bySize).toHaveBeenCalledTimes(1);
    expect(byName).not.toHaveBeenCalled();
  });

  it("says which column the table is sorted by, and which way", () => {
    render(<ListRow header cells={[{ text: "Name", sort: "descending", onClick: () => undefined }, "Size"]} />);
    const [name, size] = screen.getAllByRole("columnheader");
    expect(name?.getAttribute("aria-sort")).toBe("descending");
    expect(size?.hasAttribute("aria-sort")).toBe(false);
  });

  it("does not make a button of a cell outside the header", () => {
    render(<ListRow cells={[{ text: "a.png", onClick: () => undefined }]} />);
    expect(screen.queryByRole("button")).toBeNull();
  });
});
