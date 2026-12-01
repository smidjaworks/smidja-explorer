// The sources after a suggestion (board 60): three at most, the rest
// behind "N more", which opens Why as each chip does.

import { fireEvent, render, screen } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { SourceChips } from "./SourceChips";
import type { SourceItem } from "./sourceText";

const item = (label: string): SourceItem => ({ source: "tagger", label, detail: "", score: "", title: "" });
const five = ["a", "b", "c", "d", "e"].map(item);

describe("SourceChips", () => {
  it("shows three and the rest behind N more, which opens Why as a chip does", () => {
    const onWhy = vi.fn<() => void>();
    render(<SourceChips items={five} onWhy={onWhy} aria-label="Sources" />);
    const group = screen.getByRole("group", { name: "Sources" });
    expect([...group.querySelectorAll(".ap-source__label")].map((c) => c.textContent)).toEqual(["a", "b", "c"]);
    fireEvent.click(screen.getByRole("button", { name: "2 more" }));
    fireEvent.click(screen.getByRole("button", { name: "a" }));
    expect(onWhy).toHaveBeenCalledTimes(2);
  });

  it("shows every source when nothing opens Why, and nothing for none", () => {
    const { container } = render(<SourceChips items={five} aria-label="Sources" />);
    expect(container.querySelectorAll(".ap-source")).toHaveLength(5);
    expect(screen.queryByRole("button")).toBeNull();
    const empty = render(<SourceChips items={[]} aria-label="None" />);
    expect(empty.container.innerHTML).toBe("");
  });
});
