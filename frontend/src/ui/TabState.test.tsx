import { act, fireEvent, render, screen } from "@testing-library/preact";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { TAB_LOADING_DELAY_MS, TabState } from "./TabState";

describe("TabState", () => {
  beforeEach(() => {
    vi.useFakeTimers();
  });
  afterEach(() => {
    vi.useRealTimers();
  });

  it("says it is loading only once the load has taken 300 ms, so a quick one does not flash", () => {
    const { container } = render(<TabState title="Loading the duplicate groups…" />);
    expect(screen.queryByText("Loading the duplicate groups…")).toBeNull();
    expect(container.querySelector(".ap-tabstate--loading")?.getAttribute("role")).toBe("status");
    act(() => {
      vi.advanceTimersByTime(TAB_LOADING_DELAY_MS - 1);
    });
    expect(screen.queryByText("Loading the duplicate groups…")).toBeNull();
    act(() => {
      vi.advanceTimersByTime(1);
    });
    expect(screen.getByText("Loading the duplicate groups…").closest(".ap-status--idle")).toBeTruthy();
  });

  it("waits again when a new load starts", () => {
    const { rerender } = render(<TabState title="Loading…" />);
    act(() => {
      vi.advanceTimersByTime(TAB_LOADING_DELAY_MS);
    });
    rerender(<TabState state="empty" title="No duplicates found" />);
    rerender(<TabState title="Loading…" />);
    expect(screen.queryByText("Loading…")).toBeNull();
  });

  it("is a plain empty state with the tab's icon when there is nothing yet, its action clearing a filter", () => {
    const clear = vi.fn<() => void>();
    const { container } = render(
      <TabState state="empty" icon="images" title="No duplicates found" action="Clear the filter" onAction={clear}>
        Duplicates appear here once your folders are read.
      </TabState>,
    );
    expect(container.querySelector(".ap-tabstate--empty .ap-empty--plain")).toBeTruthy();
    expect(screen.getByText("Duplicates appear here once your folders are read.")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Clear the filter" }));
    expect(clear).toHaveBeenCalledOnce();
  });

  it("draws the lock and never a tone when the tab needs something first, whatever icon is given", () => {
    const open = vi.fn<() => void>();
    const { container } = render(
      <TabState
        state="needs"
        icon="images"
        title="Look-alike groups need the image similarity model"
        action="Open Models"
        onAction={open}
      >
        Download it in Models; look-alike groups appear once your images are read.
      </TabState>,
    );
    expect(container.querySelector(".ap-tabstate--needs")).toBeTruthy();
    expect(container.querySelector('[class*="danger"], [class*="warn"]')).toBeNull();
    expect(container.querySelectorAll("svg")).toHaveLength(1);
    fireEvent.click(screen.getByRole("button", { name: "Open Models" }));
    expect(open).toHaveBeenCalledOnce();
  });
});
