import { fireEvent, render, screen } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { Breadcrumbs } from "./Breadcrumbs";

const PATH: readonly string[] = ["C:", "Users", "refs"];

function current(): (string | null)[] {
  return screen.getAllByRole("button").map((b) => b.getAttribute("aria-current"));
}

describe("Breadcrumbs", () => {
  it("draws one button for each part, in order", () => {
    render(<Breadcrumbs items={PATH} />);
    expect(screen.getAllByRole("button").map((b) => b.textContent)).toEqual(["C:", "Users", "refs"]);
  });

  it("marks only the last part as the current one", () => {
    render(<Breadcrumbs items={PATH} />);
    expect(current()).toEqual([null, null, "page"]);
  });

  it("marks the only part of a one-part path", () => {
    render(<Breadcrumbs items={["C:"]} />);
    expect(current()).toEqual(["page"]);
  });

  it("calls onNavigate with the position of the clicked part", () => {
    const onNavigate = vi.fn<(index: number) => void>();
    render(<Breadcrumbs items={PATH} onNavigate={onNavigate} />);
    fireEvent.click(screen.getByRole("button", { name: "Users" }));
    fireEvent.click(screen.getByRole("button", { name: "C:" }));
    expect(onNavigate.mock.calls).toEqual([[1], [0]]);
  });

  it("calls onNavigate for the current part too", () => {
    const onNavigate = vi.fn<(index: number) => void>();
    render(<Breadcrumbs items={PATH} onNavigate={onNavigate} />);
    fireEvent.click(screen.getByRole("button", { name: "refs" }));
    expect(onNavigate.mock.calls).toEqual([[2]]);
  });

  it("tells parts with the same name apart by position", () => {
    const onNavigate = vi.fn<(index: number) => void>();
    render(<Breadcrumbs items={["a", "a", "a"]} onNavigate={onNavigate} />);
    screen.getAllByRole("button").forEach((b) => fireEvent.click(b));
    expect(onNavigate.mock.calls).toEqual([[0], [1], [2]]);
  });

  it("names the landmark and shows the badge", () => {
    render(<Breadcrumbs items={PATH} badge="Library" aria-label="Path" />);
    const nav = screen.getByRole("navigation", { name: "Path" });
    expect(nav.textContent).toContain("Library");
  });
});
